package cli

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
	"speckeep/src/internal/archivepath"
	"speckeep/src/internal/config"
	"speckeep/src/internal/modules"
	"speckeep/src/internal/project"
	"speckeep/src/internal/workflow"
)

func newMigrateCmd() *cobra.Command {
	var dryRun bool
	var jsonOutput bool
	var copyWorkspace bool
	var archiveLayout bool
	var moduleLayout bool

	cmd := &cobra.Command{
		Use:   "migrate [path]",
		Short: "Migrate safe legacy speckeep artifacts to canonical paths",
		Args:  cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			switch {
			case len(args) == 1:
				switch args[0] {
				case "archive-layout":
					archiveLayout = true
				case "module-layout":
					moduleLayout = true
				default:
					root = args[0]
				}
			case len(args) == 2:
				switch args[0] {
				case "archive-layout":
					archiveLayout = true
				case "module-layout":
					moduleLayout = true
				default:
					return fmt.Errorf("unknown migrate mode %q: use archive-layout or module-layout", args[0])
				}
				root = args[1]
			}

			if archiveLayout {
				return migrateArchiveLayout(cmd, root, dryRun, jsonOutput)
			}
			if moduleLayout {
				return migrateModuleLayout(cmd, root, dryRun, jsonOutput)
			}

			result, err := workflow.MigrateProject(context.Background(), root, dryRun, copyWorkspace)
			if err != nil {
				return err
			}

			if result.Changed && !dryRun {
				if _, refreshErr := project.Refresh(root, project.RefreshOptions{}); refreshErr != nil {
					result.Warnings = append(result.Warnings, fmt.Sprintf("refresh after migration failed: %v", refreshErr))
				}
			}

			if jsonOutput {
				payload, err := encodeJSON(result)
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}

			fmt.Fprintf(cmd.OutOrStdout(), "dry_run: %t\n", result.DryRun)
			fmt.Fprintf(cmd.OutOrStdout(), "changed: %t\n", result.Changed)
			for _, repair := range result.Results {
				fmt.Fprintf(cmd.OutOrStdout(), "slug: %s\n", repair.Slug)
				for _, action := range repair.Actions {
					fmt.Fprintf(cmd.OutOrStdout(), "action: %s\n", action)
				}
				for _, warning := range repair.Warnings {
					fmt.Fprintf(cmd.OutOrStdout(), "warning: %s\n", warning)
				}
			}
			for _, warning := range result.Warnings {
				fmt.Fprintf(cmd.OutOrStdout(), "warning: %s\n", warning)
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show migrations without applying them")
	cmd.Flags().BoolVar(&copyWorkspace, "copy", false, "Copy legacy .draftspec workspace into .speckeep instead of moving it (when applicable)")
	cmd.Flags().BoolVar(&archiveLayout, "archive-layout", false, "Move legacy <slug>/<date> snapshots to <date>/<slug>")
	cmd.Flags().BoolVar(&moduleLayout, "module-layout", false, "Move legacy .agent/ module bundles to module-context/")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output migration result as JSON")
	return cmd
}

// migrateArchiveLayout is a single-purpose migration: it never touches feature
// artifacts, only the archive directory layout.
func migrateArchiveLayout(cmd *cobra.Command, root string, dryRun, jsonOutput bool) error {
	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		return err
	}
	archiveDir, err := cfg.ArchiveDir(root)
	if err != nil {
		return err
	}
	moves, err := archivepath.MigrateLegacyLayout(archiveDir, dryRun)
	if err != nil {
		return err
	}
	payload := struct {
		DryRun  bool               `json:"dry_run"`
		Changed bool               `json:"changed"`
		Moves   []archivepath.Move `json:"moves,omitempty"`
	}{DryRun: dryRun, Changed: len(moves) > 0, Moves: moves}
	if jsonOutput {
		encoded, err := encodeJSON(payload)
		if err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), string(encoded))
		return nil
	}
	w := cmd.OutOrStdout()
	fmt.Fprintf(w, "dry_run: %t\n", dryRun)
	fmt.Fprintf(w, "changed: %t\n", payload.Changed)
	for _, move := range moves {
		fmt.Fprintf(w, "move: %s -> %s\n", move.From, move.To)
	}
	if len(moves) == 0 {
		fmt.Fprintln(w, "archive already uses <date>/<slug>")
	}
	return nil
}

// migrateModuleLayout moves legacy .agent/ bundles to module-context/. It never
// merges: a module that already has module-context/ is reported and skipped.
func migrateModuleLayout(cmd *cobra.Command, root string, dryRun, jsonOutput bool) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	moves, warnings, err := modules.MigrateLegacy(root, dryRun)
	if err != nil {
		return err
	}
	payload := struct {
		DryRun   bool           `json:"dry_run"`
		Changed  bool           `json:"changed"`
		Moves    []modules.Move `json:"moves,omitempty"`
		Warnings []string       `json:"warnings,omitempty"`
	}{DryRun: dryRun, Changed: len(moves) > 0, Moves: moves, Warnings: warnings}
	if jsonOutput {
		encoded, err := encodeJSON(payload)
		if err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), string(encoded))
		return nil
	}
	w := cmd.OutOrStdout()
	fmt.Fprintf(w, "dry_run: %t\n", dryRun)
	fmt.Fprintf(w, "changed: %t\n", payload.Changed)
	for _, move := range moves {
		fmt.Fprintf(w, "move: %s -> %s\n", move.From, move.To)
	}
	for _, warning := range warnings {
		fmt.Fprintf(w, "warning: %s\n", warning)
	}
	if len(moves) == 0 && len(warnings) == 0 {
		fmt.Fprintln(w, "no legacy .agent/ bundles found")
	}
	return nil
}
