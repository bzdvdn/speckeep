package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
	"speckeep/src/internal/config"
	"speckeep/src/internal/status"
	"speckeep/src/internal/workflow"
)

// nextResult is the one-line, script-friendly view of a feature: what to run
// next and what stands in the way.
type nextResult struct {
	Slug     string   `json:"slug"`
	Phase    string   `json:"phase"`
	Open     int      `json:"open"`
	Next     string   `json:"next"`
	Blocked  bool     `json:"blocked"`
	Blockers []string `json:"blockers"`
}

func newStatusCmd() *cobra.Command {
	var jsonOutput bool
	var nextOnly bool
	var brief bool

	cmd := &cobra.Command{
		Use:     "status <slug> [path]",
		Short:   "Show feature workflow status for one slug",
		Long:    "Shows the current workflow phase and artifact readiness for a single feature.",
		Example: "  speckeep status export-report .\n  speckeep status export-report . --json\n  speckeep status export-report . --next --json\n  speckeep status export-report . --brief",
		// Scripts read the --next line even when the feature is blocked.
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) == 2 {
				root = args[1]
			}

			if nextOnly {
				line, blocked, err := statusNextLine(context.Background(), root, args[0])
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), line)
				if blocked {
					return newExitError(1, "")
				}
				return nil
			}

			result, err := status.Check(context.Background(), root, args[0])
			if err != nil {
				return err
			}

			if jsonOutput {
				payload, err := json.MarshalIndent(result, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}

			w := cmd.OutOrStdout()
			next := statusNextText(w, result)
			if brief {
				fmt.Fprintf(w, "%s  %s  %d/%d  next: %s\n", result.Slug, result.Phase, result.TasksCompleted, result.TasksTotal, next)
				return nil
			}
			blocked := styleOK(w, "false")
			if result.Blocked {
				blocked = styleError(w, "true")
			}

			printPanel(w, "speckeep status", []string{
				"slug: " + result.Slug,
				"phase: " + result.Phase,
				"ready_for: " + result.ReadyFor,
				"blocked: " + blocked,
				"next: " + next,
			})

			printPanel(w, "Artifacts", []string{
				"spec: " + boolArtifact(w, result.SpecExists),
				"card: " + boolArtifact(w, result.CardExists),
				"inspect: " + boolArtifact(w, result.InspectExists),
				"plan: " + boolArtifact(w, result.PlanExists),
				"tasks: " + boolArtifact(w, result.TasksExists),
				"verify: " + boolArtifact(w, result.VerifyExists),
				"archived: " + boolArtifact(w, result.Archived),
			})

			if result.TasksExists || result.CardExists {
				printPanel(w, "Tasks", []string{
					fmt.Sprintf("total: %d", result.TasksTotal),
					fmt.Sprintf("completed: %d", result.TasksCompleted),
					fmt.Sprintf("open: %d", result.TasksOpen),
				})
			}

			if result.InspectPath != "" || result.VerifyPath != "" {
				lines := []string{}
				if result.InspectPath != "" {
					lines = append(lines, "inspect_path: "+stylePath(w, result.InspectPath))
				}
				if result.VerifyPath != "" {
					lines = append(lines, "verify_path: "+stylePath(w, result.VerifyPath))
				}
				printPanel(w, "Paths", lines)
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&brief, "brief", false, "One line: slug, phase, task progress, next command")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output feature status as JSON")
	cmd.Flags().BoolVar(&nextOnly, "next", false, "Print one compact JSON line: slug, phase, open, next, blockers")
	return cmd
}

// statusNextLine builds the single-line status packet used by scripts and
// agents. It reuses the check pipeline so the next command matches `check`.
func statusNextLine(ctx context.Context, root, slug string) (string, bool, error) {
	cfg, err := config.Load(ctx, root)
	if err != nil {
		return "", false, err
	}
	state, err := workflow.State(ctx, root, slug)
	if err != nil {
		return "", false, err
	}
	check, err := buildCheckResult(ctx, cfg, root, state)
	if err != nil {
		return "", false, err
	}

	blockers := []string{}
	seen := map[string]bool{}
	addBlocker := func(message string) {
		message = strings.TrimSpace(message)
		if message == "" || seen[message] {
			return
		}
		seen[message] = true
		blockers = append(blockers, message)
	}
	for _, finding := range check.CheckFindings {
		if finding.Severity == workflow.SeverityError {
			addBlocker(finding.Message)
		}
	}
	if state.BranchMismatch {
		addBlocker(fmt.Sprintf("branch mismatch: current %s, expected feature/%s", state.CurrentBranch, state.Slug))
	}

	next := check.NextCommand
	if next == "" && check.Blocked {
		next = "-"
	}
	payload := nextResult{
		Slug:     check.Slug,
		Phase:    check.Phase,
		Open:     state.TasksOpen,
		Next:     next,
		Blocked:  check.Blocked,
		Blockers: blockers,
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", false, err
	}
	return string(encoded), check.Blocked, nil
}

func boolArtifact(w io.Writer, present bool) string {
	if present {
		return styleOK(w, "present")
	}
	return styleError(w, "missing")
}

// statusNextText maps a ready_for step to the command a human or agent runs
// next. Shared by the panel and --brief so they cannot disagree.
func statusNextText(w io.Writer, result status.Result) string {
	if result.ReadyFor == "" {
		return "-"
	}
	switch {
	case result.ReadyFor == "do":
		return styleCmd(w, "/spk-do "+result.Slug)
	case result.CardExists && !result.SpecExists && result.ReadyFor == "implement":
		return styleCmd(w, "/spk-do "+result.Slug)
	case result.ReadyFor == "inspect":
		return styleCmd(w, "/spk-audit intent "+result.Slug)
	case result.ReadyFor == "tasks":
		return styleCmd(w, "/spk-package "+result.Slug)
	case result.ReadyFor == "implement":
		return styleCmd(w, "/spk-package "+result.Slug)
	case result.ReadyFor == "verify":
		return styleCmd(w, "/spk-audit evidence "+result.Slug)
	case result.ReadyFor == "archive":
		return styleCmd(w, "speckeep archive "+result.Slug+" .")
	default:
		return styleCmd(w, "/spk-"+result.ReadyFor+" "+result.Slug)
	}
}
