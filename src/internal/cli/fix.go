package cli

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"speckeep/src/internal/workflow"
)

func newFixCmd() *cobra.Command {
	var (
		apply   bool
		jsonOut bool
		brief   bool
	)
	cmd := &cobra.Command{
		Use:   "fix <slug> [path]",
		Short: "Diagnose and safely repair drift around a feature",
		Long: `Read-only by default. It reports declaration drift and repairs only what is
safe to rewrite:

  - Touches: paths missing from Scope In: (added to the list)
  - a missing or stale worktree baseline (recomputed with speckeep baseline)

Evidence, history fragments, branch policy and missing card sections are
reported with the command that fixes them; they are never invented here.`,
		Example: `  speckeep fix export-report .
  speckeep fix export-report . --apply
  speckeep fix export-report . --json`,
		Args:          cobra.RangeArgs(1, 2),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) > 1 {
				root = args[1]
			}
			report, err := workflow.FixFeature(context.Background(), root, args[0], apply)
			if err != nil {
				return err
			}
			if jsonOut {
				payload, err := json.MarshalIndent(report, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}
			if brief {
				fmt.Fprintf(cmd.OutOrStdout(), "%s: %d auto, %d manual\n", report.Slug, len(report.Auto), len(report.Manual))
				return nil
			}
			printFix(cmd, report)
			return nil
		},
	}
	cmd.Flags().BoolVar(&apply, "apply", false, "Apply the safe fixes (scope list, worktree baseline)")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&brief, "brief", false, "One line: auto and manual counts")
	return cmd
}

func printFix(cmd *cobra.Command, report workflow.FixReport) {
	w := cmd.OutOrStdout()
	mode := "dry-run"
	if report.DryRun {
		mode = "dry-run — pass --apply to write the safe fixes"
	} else {
		mode = "apply"
	}
	fmt.Fprintf(w, "slug: %s\tmode: %s\n", report.Slug, mode)
	if len(report.Auto) == 0 && len(report.Manual) == 0 {
		fmt.Fprintln(w, "nothing to fix")
		return
	}
	if len(report.Auto) > 0 {
		fmt.Fprintln(w, "\nfixable:")
		for _, action := range report.Auto {
			mark := " "
			if action.Applied {
				mark = "✓"
			}
			fmt.Fprintf(w, "  %s [%s] %s\n", mark, action.Code, action.Message)
		}
	}
	if len(report.Manual) > 0 {
		fmt.Fprintln(w, "\nmanual:")
		for _, action := range report.Manual {
			line := fmt.Sprintf("  - [%s] %s", action.Code, action.Message)
			if action.Command != "" {
				line += " — `" + action.Command + "`"
			}
			fmt.Fprintln(w, line)
		}
	}
	if !report.DryRun {
		fmt.Fprintf(w, "\napplied: %v\n", report.Changed)
	}
}
