package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
	"speckeep/src/internal/workflow"
)

type BaselineResult struct {
	Slug     string `json:"slug"`
	Card     string `json:"card"`
	Baseline string `json:"baseline"`
}

func newBaselineCmd() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "baseline <slug> [path]",
		Short: "Snapshot the card's Touches as a worktree baseline",
		Long: `Record the current working-tree contents of every path the card declares in
Touches: as 'Baseline: worktree:<digest>'.

Use it after proof in the do-lane, where the agent does not commit: check then
reports stale_evidence only when a touched file really changed since the
snapshot. Re-run baseline after re-running proof.

A commit SHA in Baseline: keeps the commit-based comparison.`,
		Example: `  speckeep baseline export-report .
  speckeep baseline export-report . --json`,
		SilenceUsage: true,
		Args:         cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) == 2 {
				root = args[1]
			}
			root, err := filepath.Abs(root)
			if err != nil {
				return err
			}
			cfg, err := config.Load(context.Background(), root)
			if err != nil {
				return err
			}
			specsDir, err := cfg.SpecsDir(root)
			if err != nil {
				return err
			}
			cardPath, ok := featurepaths.ResolveTaskCard(specsDir, args[0])
			if !ok {
				return fmt.Errorf("no task card for %s; baseline applies to the do-lane (speckeep check %s)", args[0], args[0])
			}
			digest, err := workflow.SnapshotCardBaseline(root, cardPath)
			if err != nil {
				return err
			}
			display, _ := filepath.Rel(root, cardPath)
			result := BaselineResult{Slug: args[0], Card: filepath.ToSlash(display), Baseline: "worktree:" + digest}
			if jsonOutput {
				payload, err := json.MarshalIndent(result, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}
			printPanel(cmd.OutOrStdout(), "speckeep baseline", []string{
				"slug: " + result.Slug,
				"card: " + stylePath(cmd.OutOrStdout(), result.Card),
				"baseline: " + result.Baseline,
			})
			fmt.Fprintf(cmd.OutOrStdout(), "\n%s Recorded worktree baseline; check reports stale_evidence only after a touched file changes.\n", styleOK(cmd.OutOrStdout(), "✓"))
			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	return cmd
}
