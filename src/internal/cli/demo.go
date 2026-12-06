package cli

import (
	"context"
	"strings"

	"github.com/spf13/cobra"
	"speckeep/src/internal/agents"
	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
	"speckeep/src/internal/project"
	"speckeep/src/internal/workflow"
)

func newDemoCmd() *cobra.Command {
	var shell string
	var agentTargets []string

	cmd := &cobra.Command{
		Use:   "demo [path]",
		Short: "Create a demo workspace with pre-populated example artifacts",
		Long: `Create a demo workspace at the given path (default: ./speckeep-demo).

The demo workspace contains a worked 2.0 task card (export-report) at the
implement level: specs/active/export-report/do.md has Goal, acceptance
criteria, tasks, and Proof entries on the closed tasks. Two tasks stay open on
purpose so /spk-do, speckeep check, and trace can be explored immediately.
The demo also includes REPOSITORY_MAP.md and a module module-context/ bundle (context + changelog).`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "./speckeep-demo"
			if len(args) == 1 {
				root = args[0]
			}

			result, err := project.Demo(root, project.DemoOptions{
				Shell:        shell,
				AgentTargets: agentTargets,
			})
			if err != nil {
				return err
			}
			// The demo repo has no commits, so a commit-SHA baseline would be
			// unresolvable. Record the worktree snapshot instead.
			if cfg, cfgErr := config.Load(context.Background(), result.RootAbs); cfgErr == nil {
				if specsDir, specsErr := cfg.SpecsDir(result.RootAbs); specsErr == nil {
					if cardPath, ok := featurepaths.ResolveTaskCard(specsDir, result.ExampleSlug); ok {
						_, _ = workflow.SnapshotCardBaseline(result.RootAbs, cardPath)
					}
				}
			}

			w := cmd.OutOrStdout()
			printPanel(w, "speckeep demo", []string{
				"path: " + result.RootAbs,
				"script type: " + result.Shell,
				"agent targets: " + formatTargets(result.AgentTargets),
				"example card: " + result.ExampleSlug,
			})

			if len(result.Created) > 0 {
				var lines []string
				for _, p := range result.Created {
					lines = append(lines, stylePath(w, p))
				}
				printPanel(w, "Created Demo Artifacts", lines)
			}

			printPanel(w, "Try It", []string{
				styleCmd(w, "cd "+result.RootAbs),
				styleCmd(w, "speckeep dashboard ."),
				styleCmd(w, "speckeep check "+result.ExampleSlug+" ."),
				styleCmd(w, "speckeep trace "+result.ExampleSlug+" ."),
				styleCmd(w, "speckeep trace "+result.ExampleSlug+" . --files"),
				"agent flow:",
				"  " + styleCmd(w, "/spk-do "+result.ExampleSlug) + "             (continue the card)",
				"  " + styleCmd(w, "/spk-audit evidence "+result.ExampleSlug) + "  (optional)",
				"  " + styleCmd(w, "/spk-module-context server/report_export") + "  (context)",
			})

			return nil
		},
	}

	cmd.Flags().StringVar(&shell, "shell", "sh", "shell for generated workflow scripts: sh or powershell")
	cmd.Flags().StringSliceVar(&agentTargets, "agents", nil, "generate agent command files for one or more targets: "+agents.TargetOptionsText()+", all")

	return cmd
}

func formatTargets(targets []string) string {
	if len(targets) == 0 {
		return "none"
	}
	return strings.Join(targets, ", ")
}
