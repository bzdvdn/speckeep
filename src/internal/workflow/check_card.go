package workflow

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"speckeep/src/internal/config"
	"speckeep/src/internal/gitutil"
)

// cardSections returns the section headings used by the one-file task card.
// The card intentionally reuses the spec's Goal/Acceptance vocabulary so the
// same AC/Proof parsers keep working, without requiring a separate spec.md.
func cardSections(language string) (goal, acceptance, scope, tasks, coverage string) {
	if strings.EqualFold(strings.TrimSpace(language), "ru") {
		return "Цель", "Критерии приемки", "Границы", "Задачи", "Покрытие критериев приемки"
	}
	return "Goal", "Acceptance Criteria", "Scope", "Tasks", "Acceptance Coverage"
}

// InspectCard validates the structure and traceability of do.md.
func InspectCard(ctx context.Context, cfg config.Config, root, cardPath string) (CheckResult, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return CheckResult{}, err
	}
	cardDisplay, cardAbs := resolveUserPath(root, cardPath)
	result := CheckResult{}
	if !fileExists(cardAbs) {
		result.AddError(fmt.Sprintf("task card not found: %s", cardDisplay))
		return result, nil
	}
	content, err := os.ReadFile(cardAbs)
	if err != nil {
		return CheckResult{}, fmt.Errorf("read task card %s: %w", cardDisplay, err)
	}
	text := string(content)
	goal, acceptance, scope, tasks, coverage := cardSections(cfg.Language.Docs)

	checkRequiredHeading(&result, text, goal)
	checkRequiredHeading(&result, text, acceptance)
	checkRequiredHeading(&result, text, tasks)
	checkRequiredHeading(&result, text, coverage)

	// Definition of Ready: a completed card must say what it does, what it
	// explicitly does not do, and stay narrow enough to verify in one pass.
	// Goal/Scope/Out are errors, so `archive completed` cannot land an unready
	// card; parking with a non-completed status still bypasses these checks.
	if hasHeading(text, goal) && strings.TrimSpace(markdownSection(text, goal)) == "" {
		result.AddStructuredError("card_goal_missing", CategoryReadiness, "card",
			"card Goal is empty — state the outcome in one or two lines")
	}
	scopeBody := markdownSection(text, scope)
	if !hasHeading(text, scope) || strings.TrimSpace(scopeBody) == "" {
		result.AddStructuredError("card_scope_missing", CategoryReadiness, "card",
			"card has no Scope — add In/Out before closing")
	} else if !strings.Contains(strings.ToLower(scopeBody), "out:") {
		result.AddStructuredError("card_out_of_scope_missing", CategoryReadiness, "card",
			"Scope has no Out: line — name what this task does not do")
	}

	if needsClarificationPattern.MatchString(text) {
		result.AddStructuredError("needs_clarification_marker", CategoryReadiness, "card",
			"task card contains unresolved [NEEDS CLARIFICATION] markers")
	}

	acceptanceBody := markdownSection(text, acceptance)
	if strings.TrimSpace(acceptanceBody) == "" {
		result.AddError("empty acceptance criteria section")
	} else {
		for _, marker := range []string{"Given", "When", "Then"} {
			if strings.Contains(acceptanceBody, marker) {
				result.AddOK(marker + " marker found")
			} else {
				result.AddError("missing " + marker + " marker in acceptance criteria")
			}
		}
	}

	acceptanceIDs := ExtractUniqueMatches(acceptanceBody, `AC-[0-9][0-9][0-9]`)
	if len(acceptanceIDs) == 0 {
		result.AddStructuredError("acceptance_ids_missing", CategoryTraceability, "card",
			"task card has no stable acceptance IDs (AC-*)")
	} else {
		result.AddStructuredOK("acceptance_ids_present", CategoryTraceability, "card",
			fmt.Sprintf("acceptance IDs found: %d", len(acceptanceIDs)))
	}

	tasksBody := markdownSection(text, tasks)
	taskIDs := extractTaskDefinitionIDs(text)
	if len(taskIDs) == 0 {
		result.AddStructuredError("task_ids_missing", CategoryTraceability, "card",
			"task card has no stable task IDs (T<phase>.<index>)")
	} else if len(taskIDs) > 10 {
		result.AddStructuredWarn("task_card_oversized", CategoryReadiness, "card",
			fmt.Sprintf("task card has %d tasks; split it or promote to a package", len(taskIDs)))
	}
	if strings.TrimSpace(tasksBody) == "" {
		result.AddError("empty tasks section")
	}
	if hasDuplicateTaskDefinitionIDs(text) {
		result.AddStructuredWarn("duplicate_task_ids", CategoryTraceability, "card",
			"task card contains duplicate task IDs")
	}
	if touches := uniqueStrings(extractTouchesRefs(text)); len(touches) > 8 {
		result.AddStructuredWarn("card_touches_wide", CategoryReadiness, "card",
			fmt.Sprintf("card touches %d paths; split it when the diff keeps growing", len(touches)))
	}
	if missing := countTasksWithoutTouches(text); missing > 0 {
		result.AddStructuredWarn("task_touches_missing", CategoryTraceability, "card",
			fmt.Sprintf("%d task(s) have no Touches: field", missing))
	}

	coverageBody := markdownSection(text, coverage)
	coverageIDs := map[string]struct{}{}
	for _, id := range ExtractUniqueMatches(coverageBody, `AC-[0-9][0-9][0-9]\s*(?:->|→)`) {
		coverageIDs[trimCoverageArrowSuffix(id)] = struct{}{}
	}
	taskIDSet := map[string]struct{}{}
	for _, id := range taskIDs {
		taskIDSet[id] = struct{}{}
	}
	acceptanceSet := map[string]struct{}{}
	for _, id := range acceptanceIDs {
		acceptanceSet[id] = struct{}{}
		if _, ok := coverageIDs[id]; !ok {
			result.AddStructuredError("acceptance_not_covered", CategoryTraceability, cardDisplay,
				fmt.Sprintf("acceptance criterion %s is not covered by tasks", id), id)
		}
	}
	for _, id := range ExtractUniqueMatches(coverageBody, `AC-[0-9][0-9][0-9]`) {
		if _, ok := acceptanceSet[id]; !ok {
			result.AddStructuredError("unknown_acceptance_reference", CategoryTraceability, cardDisplay,
				fmt.Sprintf("coverage references unknown acceptance criterion %s", id), id)
		}
	}
	for _, id := range ExtractUniqueMatches(coverageBody, `T[0-9]+\.[0-9]+`) {
		if _, ok := taskIDSet[id]; !ok {
			result.AddStructuredError("unknown_task_reference", CategoryTraceability, cardDisplay,
				fmt.Sprintf("coverage references unknown task ID %s", id), id)
		}
	}
	if len(coverageIDs) > 0 {
		result.AddOK(fmt.Sprintf("acceptance coverage entries: %d", len(coverageIDs)))
	}

	baseline := cardBaseline(text)
	if isHexSHA(baseline) && gitutil.IsRepository(ctx, root) {
		if touches := extractTouchesRefs(text); len(touches) > 0 {
			if changed, err := gitutil.DiffPaths(ctx, root, baseline, touches); err == nil && len(changed) > 0 {
				result.AddStructuredWarn("stale_evidence", CategoryTraceability, cardDisplay,
					fmt.Sprintf("touched files changed since baseline %s: %s — re-run proof or update Baseline",
						baseline, strings.Join(changed, ", ")))
			}
		}
	}

	lines := strings.Count(text, "\n") + 1
	if lines > 120 {
		result.AddStructuredWarn("card_too_large", CategoryReadiness, "card",
			fmt.Sprintf("task card is %d lines; split it or promote to a package", lines))
	}
	return result, nil
}

func cardBaseline(text string) string {
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "Baseline:") {
			continue
		}
		return strings.TrimSpace(strings.TrimPrefix(trimmed, "Baseline:"))
	}
	return ""
}

func isHexSHA(value string) bool {
	if len(value) < 7 || len(value) > 40 {
		return false
	}
	for _, r := range value {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F') {
			continue
		}
		return false
	}
	return true
}

// CheckCardReady validates a task card and the proof/scope evidence around it.
// requireComplete is false while the card still has open tasks (implement),
// and true for converge/verify/archive readiness.
func CheckCardReady(ctx context.Context, cfg config.Config, root, slug string, requireComplete bool) (CheckResult, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return CheckResult{}, err
	}
	result := CheckResult{}
	cardDisplay, cardAbs := resolveCardDisplayPath(root, cfg.Paths.SpecsDir, slug)
	templateDisplay := joinDisplay(cfg.Paths.TemplatesDir, "do.md")
	promptDisplay := joinDisplay(cfg.Paths.TemplatesDir, "prompts", "do.md")
	constitutionResult, _ := CheckConstitutionPresent(cfg, root)
	result.Merge(constitutionResult)
	checkFile(&result, cardDisplay, cardAbs)
	checkFile(&result, templateDisplay, absFromRoot(root, templateDisplay))
	checkFile(&result, promptDisplay, absFromRoot(root, promptDisplay))
	if result.Failed {
		return result, nil
	}

	inspectResult, err := InspectCard(ctx, cfg, root, cardDisplay)
	if err != nil {
		return CheckResult{}, err
	}
	result.Merge(inspectResult)

	taskStateResult, summary, err := VerifyTaskState(ctx, cfg, root, slug)
	if err != nil {
		return CheckResult{}, err
	}
	result.Merge(taskStateResult)
	if requireComplete && summary.Open > 0 {
		result.AddError("one or more card tasks remain open — complete them before closing")
	}

	proofResult, err := CheckProofs(ctx, cfg, root, slug)
	if err != nil {
		return CheckResult{}, err
	}
	result.Merge(proofResult)

	content, err := os.ReadFile(cardAbs)
	if err != nil {
		return CheckResult{}, fmt.Errorf("read task card %s: %w", cardDisplay, err)
	}
	checkTouchesFilesExist(&result, root, cardDisplay, string(content))
	checkTraceDrift(ctx, &result, root, slug)

	if requireComplete && !result.Failed {
		result.AddOK("task card is complete: tasks, proof, scope, and coverage are consistent")
	}
	return result, nil
}

// cardExists reports whether a feature is a task-card work item rather than a
// spec/tasks package.
func cardExists(root, specsDir, slug string) bool {
	_, abs := resolveCardDisplayPath(root, specsDir, slug)
	return fileExists(abs)
}

// CheckDoReady validates the one-pass lane before a card exists: constitution,
// card template, do prompt, and the expected feature branch when a slug is
// supplied. REPOSITORY_MAP.md is a warning, not a blocker, so a brownfield
// repo can start immediately and pay context debt as it goes.
func CheckDoReady(ctx context.Context, cfg config.Config, root, slug string) (CheckResult, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return CheckResult{}, err
	}
	result := CheckResult{}
	constitutionResult, _ := CheckConstitutionPresent(cfg, root)
	result.Merge(constitutionResult)
	checkFile(&result, joinDisplay(cfg.Paths.TemplatesDir, "do.md"), absFromRoot(root, joinDisplay(cfg.Paths.TemplatesDir, "do.md")))
	checkFile(&result, joinDisplay(cfg.Paths.TemplatesDir, "prompts", "do.md"), absFromRoot(root, joinDisplay(cfg.Paths.TemplatesDir, "prompts", "do.md")))
	checkOptionalFile(&result, "REPOSITORY_MAP.md", absFromRoot(root, "REPOSITORY_MAP.md"),
		"no REPOSITORY_MAP.md — run /spk-repo-map when navigation becomes expensive")

	if strings.TrimSpace(slug) != "" {
		expectedBranch := "feature/" + strings.TrimSpace(slug)
		branch, err := gitutil.CurrentBranch(context.Background(), root)
		if err != nil {
			result.AddWarn("git branch check skipped (git not available)")
		} else if branch == "HEAD" {
			result.AddError(fmt.Sprintf("detached HEAD: switch/create %s before starting a card", expectedBranch))
		} else if branch != expectedBranch {
			result.AddError(fmt.Sprintf("expected to be on branch %s, got %s (create it before writing a card)", expectedBranch, branch))
		} else {
			result.AddOK(fmt.Sprintf("on branch %s (ok for do)", branch))
		}
	}
	return result, nil
}
