package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
	"speckeep/src/internal/config"
	"speckeep/src/internal/gitutil"
	"speckeep/src/internal/workflow"
)

type checkResult struct {
	Slug          string                  `json:"slug"`
	Phase         string                  `json:"phase"`
	Verdict       string                  `json:"verdict"`
	NextCommand   string                  `json:"next_command,omitempty"`
	AltCommand    string                  `json:"alt_command,omitempty"`
	NextAction    string                  `json:"next_action,omitempty"`
	AltAction     string                  `json:"alt_action,omitempty"`
	Blocked       bool                    `json:"blocked"`
	Artifacts     checkArtifacts          `json:"artifacts"`
	CheckSummary  *checkFindingSummary    `json:"check_summary,omitempty"`
	CheckFindings []workflow.CheckFinding `json:"check_findings,omitempty"`
}

type checkArtifacts struct {
	Spec    checkArtifact `json:"spec"`
	Card    checkArtifact `json:"card"`
	Inspect checkArtifact `json:"inspect"`
	Plan    checkArtifact `json:"plan"`
	Tasks   checkArtifact `json:"tasks"`
	Verify  checkArtifact `json:"verify"`
}

type checkArtifact struct {
	Present bool   `json:"present"`
	Detail  string `json:"detail,omitempty"`
}

type checkAllResult struct {
	Blocked  bool          `json:"blocked"`
	Features []checkResult `json:"features"`
}

type checkFindingSummary struct {
	Errors            int            `json:"errors"`
	Warnings          int            `json:"warnings"`
	ErrorCategories   map[string]int `json:"error_categories,omitempty"`
	WarningCategories map[string]int `json:"warning_categories,omitempty"`
}

func newCheckCmd() *cobra.Command {
	var jsonOutput bool
	var allFeatures bool
	var brief bool

	cmd := &cobra.Command{
		Use:   "check <slug> [path]",
		Short: "Check feature readiness and show next action",
		// The check command is often used for scripting/agents. When it exits non-zero
		// (blocked), it must not append usage text to stdout/stderr, especially in --json mode.
		SilenceUsage:  true,
		SilenceErrors: true,
		Args: func(cmd *cobra.Command, args []string) error {
			all, _ := cmd.Flags().GetBool("all")
			if all {
				if len(args) > 1 {
					_ = cmd.Usage()
					return fmt.Errorf("accepts at most 1 arg (path) when --all is set, received %d", len(args))
				}
				return nil
			}
			if len(args) < 1 || len(args) > 2 {
				_ = cmd.Usage()
				return fmt.Errorf("accepts 1 or 2 args (slug [path]), received %d", len(args))
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if allFeatures {
				root := "."
				if len(args) == 1 {
					root = args[0]
				}
				return runCheckAll(cmd, root, jsonOutput, brief)
			}

			root := "."
			if len(args) == 2 {
				root = args[1]
			}

			cfg, err := config.Load(context.Background(), root)
			if err != nil {
				return err
			}

			state, err := workflow.State(context.Background(), root, args[0])
			if err != nil {
				return err
			}

			result, err := buildCheckResult(context.Background(), cfg, root, state)
			if err != nil {
				return err
			}

			if jsonOutput {
				payload, err := encodeJSON(result)
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				if result.Blocked {
					return newExitError(1, "")
				}
				return nil
			}

			if brief && !jsonOutput {
				printCheckBrief(cmd, state, result)
			} else {
				printCheck(cmd, state, result, cfg.Workflow.VerifyRequired())
			}
			if result.Blocked {
				return newExitError(1, "")
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "output as JSON; exits with code 1 when blocked")
	cmd.Flags().BoolVar(&allFeatures, "all", false, "check all features; exits with code 1 if any are blocked")
	cmd.Flags().BoolVar(&brief, "brief", false, "one line per feature plus up to three findings (agents)")
	return cmd
}

func runCheckAll(cmd *cobra.Command, root string, jsonOutput, brief bool) error {
	states, err := workflow.States(context.Background(), root)
	if err != nil {
		return err
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		return err
	}

	results := make([]checkResult, 0, len(states))
	anyBlocked := false
	for _, state := range states {
		r, err := buildCheckResult(context.Background(), cfg, root, state)
		if err != nil {
			return err
		}
		results = append(results, r)
		if r.Blocked {
			anyBlocked = true
		}
	}

	if jsonOutput {
		payload, err := json.MarshalIndent(checkAllResult{Blocked: anyBlocked, Features: results}, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), string(payload))
		if anyBlocked {
			return newExitError(1, "")
		}
		return nil
	}

	if brief && !jsonOutput {
		printCheckAllBrief(cmd, states, results)
	} else {
		printCheckAll(cmd, states, results)
	}
	if anyBlocked {
		return newExitError(1, "")
	}
	return nil
}

func buildCheckResult(ctx context.Context, cfg config.Config, root string, state workflow.FeatureState) (checkResult, error) {
	result := checkResult{
		Slug:    state.Slug,
		Phase:   state.Phase,
		Blocked: state.Blocked,
		Artifacts: checkArtifacts{
			Spec:    checkArtifact{Present: state.SpecExists},
			Card:    checkArtifact{Present: state.CardExists},
			Inspect: checkArtifact{Present: state.InspectExists},
			Plan:    checkArtifact{Present: state.PlanExists},
			Tasks:   checkArtifact{Present: state.TasksExists},
			Verify:  checkArtifact{Present: state.VerifyExists},
		},
	}

	if state.InspectExists && state.InspectStatus != "" {
		result.Artifacts.Inspect.Detail = state.InspectStatus
	}

	if state.TasksExists {
		result.Artifacts.Tasks.Detail = fmt.Sprintf("%d/%d done", state.TasksCompleted, state.TasksTotal)
	}
	if state.CardExists {
		result.Artifacts.Card.Detail = fmt.Sprintf("%d/%d done", state.TasksCompleted, state.TasksTotal)
	}

	if state.VerifyExists && state.VerifyStatus != "" {
		result.Artifacts.Verify.Detail = state.VerifyStatus
	}

	result.NextCommand = nextCommand(state)
	result.AltCommand = finishAltCommand(ctx, root, state)
	result.NextAction = actionForCommand(result.NextCommand)
	result.AltAction = actionForCommand(result.AltCommand)

	constitutionCheck, err := workflow.CheckConstitutionPresent(cfg, root)
	if err != nil {
		return checkResult{}, err
	}
	if constitutionCheck.Failed {
		result.Blocked = true
		result.NextCommand = "/spk-constitution"
		result.NextAction = "constitution"
		result.AltCommand = ""
		result.AltAction = ""
		result.Verdict = "blocked"
		result.CheckFindings = constitutionCheck.Findings
		result.CheckSummary = summarizeCheckFindings(constitutionCheck.Findings)
		return result, nil
	}

	phaseResult, err := phaseCheckResult(ctx, cfg, root, state)
	if err != nil {
		return checkResult{}, err
	}
	if phaseResult.Failed {
		result.Blocked = true
	}

	if result.Blocked {
		result.Verdict = "blocked"
		// A failing gate must not advertise a close; lane steps stay useful.
		if result.NextAction == "archive" || result.NextAction == "finish" {
			result.NextCommand = ""
			result.NextAction = ""
		}
		result.AltCommand = ""
		result.AltAction = ""
	} else {
		result.Verdict = "ready"
	}
	if len(phaseResult.Findings) > 0 {
		result.CheckFindings = phaseResult.Findings
	}
	if !state.Archived && state.TasksTotal > 0 && state.TasksOpen == 0 {
		if missing := workflow.ModulesMissingHistory(ctx, cfg, root, state.Slug); len(missing) > 0 {
			result.CheckFindings = append(result.CheckFindings, workflow.CheckFinding{
				Code:     "module_history_missing",
				Severity: workflow.SeverityWarning,
				Category: workflow.CategoryConsistency,
				Message:  "no module-context/changelog fragment for: " + strings.Join(missing, ", ") + " — run speckeep changes new " + state.Slug,
			})
		}
	}
	if summary := summarizeCheckFindings(result.CheckFindings); summary != nil {
		result.CheckSummary = summary
	}

	return result, nil
}

func nextCommand(state workflow.FeatureState) string {
	if state.BranchMismatch && state.CardExists && !state.SpecExists {
		return "git switch feature/" + state.Slug
	}
	switch state.ReadyFor {
	case "do":
		return "/spk-do " + state.Slug
	case "inspect":
		return "/spk-audit intent " + state.Slug
	case "tasks":
		return "/spk-package " + state.Slug
	case "implement":
		if state.CardExists && !state.SpecExists {
			return "/spk-do " + state.Slug
		}
		return "/spk-package " + state.Slug
	case "verify":
		return "/spk-audit evidence " + state.Slug
	case "archive":
		return "speckeep archive " + state.Slug + " ."
	default:
		return ""
	}
}

func actionForCommand(command string) string {
	switch {
	case strings.HasPrefix(command, "speckeep archive"):
		return "archive"
	case strings.HasPrefix(command, "speckeep finish"):
		return "finish"
	case strings.HasPrefix(command, "/spk-do"):
		return "do"
	case strings.HasPrefix(command, "/spk-package"):
		return "package"
	case strings.HasPrefix(command, "/spk-audit"):
		return "audit"
	case strings.HasPrefix(command, "/spk-constitution"):
		return "constitution"
	default:
		return ""
	}
}

func finishAltCommand(ctx context.Context, root string, state workflow.FeatureState) string {
	if state.Archived || state.Blocked || state.ReadyFor != "archive" {
		return ""
	}
	if !gitutil.IsRepository(ctx, root) {
		return ""
	}
	branch := "feature/" + state.Slug
	if state.HotfixExists && !state.SpecExists {
		branch = "hotfix/" + state.Slug
	}
	exists, err := gitutil.BranchExists(ctx, root, branch)
	if err != nil || !exists {
		return ""
	}
	current, err := gitutil.CurrentBranch(ctx, root)
	if err != nil || current != branch {
		return ""
	}
	if _, err := gitutil.DefaultTargetBranch(ctx, root); err != nil {
		return ""
	}
	clean, err := gitutil.WorktreeClean(ctx, root)
	if err != nil || !clean {
		return ""
	}
	return "speckeep finish " + state.Slug + " ."
}

func printCheck(cmd *cobra.Command, state workflow.FeatureState, result checkResult, verifyRequired bool) {
	w := cmd.OutOrStdout()

	nextLine := "-"
	if result.NextCommand != "" {
		nextLine = styleCmd(w, result.NextCommand)
	}
	verdictLine := styleOK(w, "ready")
	if result.Blocked {
		verdictLine = styleError(w, "blocked")
	}

	panel := []string{
		"feature: " + state.Slug,
		"phase: " + strings.ToUpper(state.Phase),
		"verdict: " + verdictLine,
		"next: " + nextLine,
	}
	if result.AltCommand != "" {
		panel = append(panel, "alt: "+styleCmd(w, result.AltCommand))
	}
	if result.NextAction == "archive" {
		reply := "archive"
		if result.AltAction == "finish" {
			reply += " | finish"
		}
		panel = append(panel, "reply: "+reply)
	}
	printPanel(w, "speckeep check", panel)

	artifactLines := []string{}
	if state.CardExists && !state.SpecExists {
		artifactLines = append(artifactLines,
			"card: "+artifactLine(w, state.CardExists, taskDetail(state)),
			"verify: "+verifyArtifactLine(w, state.VerifyExists, state.VerifyStatus, verifyRequired),
		)
	} else {
		artifactLines = append(artifactLines,
			"spec: "+artifactLine(w, state.SpecExists, ""),
			"inspect: "+artifactLine(w, state.InspectExists, state.InspectStatus),
			"plan: "+artifactLine(w, state.PlanExists, ""),
			"tasks: "+artifactLine(w, state.TasksExists, taskDetail(state)),
			"verify: "+verifyArtifactLine(w, state.VerifyExists, state.VerifyStatus, verifyRequired),
		)
	}
	printPanel(w, "Artifacts", artifactLines)

	if state.SpecExists && !state.PlanExists && !state.TasksExists && state.Phase != "archive" {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "hint:     plan.md is optional — /spk-package continues from spec.md; use plan only for design-heavy work")
	}
	if state.SpecExists && state.TasksExists && state.TasksTotal > 10 {
		phaseNote := ""
		if state.TasksPhases > 1 {
			phaseNote = fmt.Sprintf(" in %d phases", state.TasksPhases)
		}
		fmt.Fprintln(w)
		fmt.Fprintf(w, "hint:     %d tasks%s — normal package size; split only by independent deliverable\n", state.TasksTotal, phaseNote)
	}
	if state.Archived {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "hint:     feature is already archived — nothing to do")
	}
	if !state.Archived && !result.Blocked && state.TasksExists && state.TasksTotal > 0 && state.TasksOpen == 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "hint:     feature looks closeable — run `/spk-audit loop` (fast loop) or `speckeep guard .` (CI gate)")
	}
	if !state.Archived && !result.Blocked && state.CardExists && !state.SpecExists && state.TasksTotal > 0 && state.TasksOpen == 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "hint:     card looks closeable — run `speckeep archive "+state.Slug+" .`")
	}

	if state.BranchMismatch {
		printPanel(w, "Branch Mismatch", []string{
			"current: " + state.CurrentBranch,
			"expected: feature/" + state.Slug,
		})
	}

	// Keep stable lines for grep/tests and scripting.
	fmt.Fprintln(w)
	fmt.Fprintf(w, "verdict:  %s\n", result.Verdict)
	if result.NextCommand != "" {
		fmt.Fprintf(w, "next:     %s\n", result.NextCommand)
	}
	if result.AltCommand != "" {
		fmt.Fprintf(w, "alt:      %s\n", result.AltCommand)
	}
	if result.NextAction == "archive" {
		reply := "archive"
		if result.AltAction == "finish" {
			reply += " | finish"
		}
		fmt.Fprintf(w, "reply:    %s\n", reply)
	}
	if result.CheckSummary != nil && (result.CheckSummary.Errors > 0 || result.CheckSummary.Warnings > 0) {
		fmt.Fprintf(w, "checks:   %s\n", renderCheckSummary(*result.CheckSummary))
	}
	if len(result.CheckFindings) > 0 {
		for _, line := range topFindingLines(result.CheckFindings, 3) {
			fmt.Fprintf(w, "detail:   %s\n", line)
		}
	}

	if state.InspectLegacy {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "warning:  inspect report is at legacy path — run `speckeep feature repair "+state.Slug+"`")
	}
}

func taskDetail(state workflow.FeatureState) string {
	if !state.TasksExists && !state.CardExists {
		return ""
	}
	tasksDetail := fmt.Sprintf("%d/%d done", state.TasksCompleted, state.TasksTotal)
	if state.TasksOpen > 0 {
		tasksDetail += fmt.Sprintf("  (%d open)", state.TasksOpen)
	}
	if state.TasksPhases > 1 {
		tasksDetail += fmt.Sprintf(" · %d phases", state.TasksPhases)
	}
	return tasksDetail
}

func artifactLine(w io.Writer, present bool, detail string) string {
	if !present {
		return styleError(w, "missing")
	}

	parts := []string{styleOK(w, "✓")}
	if detail != "" {
		parts = append(parts, " ", styleMuted(w, detail))
	}
	return strings.Join(parts, "")
}

func verifyArtifactLine(w io.Writer, present bool, detail string, verifyRequired bool) string {
	if !present {
		if !verifyRequired {
			return styleMuted(w, "optional")
		}
		return styleError(w, "missing")
	}
	return artifactLine(w, true, detail)
}

func printCheckAll(cmd *cobra.Command, states []workflow.FeatureState, results []checkResult) {
	w := cmd.OutOrStdout()

	if len(results) == 0 {
		printPanel(w, "speckeep check --all", []string{"no features found"})
		return
	}

	blockedCount := 0
	for i, r := range results {
		_ = states[i]
		if r.Blocked {
			blockedCount++
		}
	}

	if blockedCount > 0 {
		printPanel(w, "speckeep check --all", []string{
			fmt.Sprintf("verdict: %s", styleError(w, fmt.Sprintf("%d of %d features blocked", blockedCount, len(results)))),
		})
	} else {
		printPanel(w, "speckeep check --all", []string{
			fmt.Sprintf("verdict: %s", styleOK(w, fmt.Sprintf("all %d features ready", len(results)))),
		})
	}

	slugWidth := visibleRuneLen("feature")
	phaseWidth := visibleRuneLen("phase")
	for _, r := range results {
		if l := visibleRuneLen(r.Slug); l > slugWidth {
			slugWidth = l
		}
		if l := visibleRuneLen(r.Phase); l > phaseWidth {
			phaseWidth = l
		}
	}

	header := fmt.Sprintf("%s  %s  %-8s  %s",
		padRightVisible("feature", slugWidth),
		padRightVisible("phase", phaseWidth),
		"verdict",
		"next",
	)
	fmt.Fprintln(w, header)
	fmt.Fprintln(w, fmt.Sprintf("%s  %s  %-8s  %s",
		strings.Repeat("-", slugWidth),
		strings.Repeat("-", phaseWidth),
		"-------",
		"----",
	))

	for _, r := range results {
		verdict := styleOK(w, "ready")
		if r.Blocked {
			verdict = styleError(w, "blocked")
		}
		next := r.NextCommand
		if next != "" {
			next = styleCmd(w, next)
		}
		fmt.Fprintf(w, "%s  %s  %-8s  %s\n",
			padRightVisible(r.Slug, slugWidth),
			padRightVisible(r.Phase, phaseWidth),
			padRightVisible(verdict, 8),
			next,
		)
	}
	fmt.Fprintln(w)
}

func phaseCheckResult(ctx context.Context, cfg config.Config, root string, state workflow.FeatureState) (workflow.CheckResult, error) {
	switch state.ReadyFor {
	case "inspect":
		return workflow.CheckInspectReady(ctx, cfg, root, state.Slug)
	case "tasks":
		return workflow.CheckTasksReady(ctx, cfg, root, state.Slug)
	case "implement":
		return workflow.CheckImplementReady(ctx, cfg, root, state.Slug)
	case "verify":
		return workflow.CheckVerifyReady(ctx, cfg, root, state.Slug)
	case "archive":
		if state.CardExists && !state.SpecExists {
			return workflow.CheckCardReady(ctx, cfg, root, state.Slug, true)
		}
		return workflow.ValidateArchiveReady(ctx, cfg, root, state.Slug, "completed", "")
	default:
		return workflow.CheckResult{}, nil
	}
}

func summarizeCheckFindings(findings []workflow.CheckFinding) *checkFindingSummary {
	if len(findings) == 0 {
		return nil
	}

	summary := &checkFindingSummary{
		ErrorCategories:   map[string]int{},
		WarningCategories: map[string]int{},
	}
	for _, finding := range findings {
		switch finding.Severity {
		case workflow.SeverityError:
			summary.Errors++
			summary.ErrorCategories[string(finding.Category)]++
		case workflow.SeverityWarning:
			summary.Warnings++
			summary.WarningCategories[string(finding.Category)]++
		}
	}
	if summary.Errors == 0 && summary.Warnings == 0 {
		return nil
	}
	if len(summary.ErrorCategories) == 0 {
		summary.ErrorCategories = nil
	}
	if len(summary.WarningCategories) == 0 {
		summary.WarningCategories = nil
	}
	return summary
}

func renderCheckSummary(summary checkFindingSummary) string {
	parts := make([]string, 0, 2)
	if summary.Errors > 0 {
		parts = append(parts, fmt.Sprintf("errors=%d", summary.Errors))
	}
	if summary.Warnings > 0 {
		parts = append(parts, fmt.Sprintf("warnings=%d", summary.Warnings))
	}
	if cats := renderCategoryCounts(summary.ErrorCategories); cats != "" {
		parts = append(parts, "error_categories="+cats)
	}
	if cats := renderCategoryCounts(summary.WarningCategories); cats != "" {
		parts = append(parts, "warning_categories="+cats)
	}
	return strings.Join(parts, "  ")
}

func renderCategoryCounts(counts map[string]int) string {
	if len(counts) == 0 {
		return ""
	}
	order := []string{"structure", "traceability", "ambiguity", "consistency", "readiness"}
	parts := make([]string, 0, len(counts))
	for _, key := range order {
		if counts[key] > 0 {
			parts = append(parts, fmt.Sprintf("%s=%d", key, counts[key]))
		}
	}
	for key, count := range counts {
		known := false
		for _, ordered := range order {
			if key == ordered {
				known = true
				break
			}
		}
		if !known {
			parts = append(parts, fmt.Sprintf("%s=%d", key, count))
		}
	}
	return strings.Join(parts, ",")
}

func topFindingLines(findings []workflow.CheckFinding, limit int) []string {
	lines := make([]string, 0, limit)
	for _, finding := range findings {
		if finding.Severity != workflow.SeverityError && finding.Severity != workflow.SeverityWarning {
			continue
		}
		line := string(finding.Severity) + " [" + string(finding.Category) + "] " + finding.Message
		if len(finding.Refs) > 0 {
			line += " (" + strings.Join(finding.Refs, ", ") + ")"
		}
		lines = append(lines, line)
		if len(lines) == limit {
			break
		}
	}
	return lines
}

// printCheckBrief is the agent-facing shape: one line with the verdict, task
// progress and the next command, then at most three findings. It exists so a
// check loop does not spend a screen of panels on every pass.
func printCheckBrief(cmd *cobra.Command, state workflow.FeatureState, result checkResult) {
	w := cmd.OutOrStdout()
	line := fmt.Sprintf("%s  %s  %d/%d", state.Slug, result.Verdict, state.TasksCompleted, state.TasksTotal)
	if result.NextCommand != "" {
		line += "  next: " + result.NextCommand
	}
	fmt.Fprintln(w, line)
	for _, finding := range topFindingLines(result.CheckFindings, 3) {
		fmt.Fprintf(w, "  %s\n", finding)
	}
}

func printCheckAllBrief(cmd *cobra.Command, states []workflow.FeatureState, results []checkResult) {
	w := cmd.OutOrStdout()
	for i, result := range results {
		state := workflow.FeatureState{}
		if i < len(states) {
			state = states[i]
		}
		line := fmt.Sprintf("%s  %s  %d/%d", result.Slug, result.Verdict, state.TasksCompleted, state.TasksTotal)
		if result.NextCommand != "" {
			line += "  next: " + result.NextCommand
		}
		fmt.Fprintln(w, line)
	}
}
