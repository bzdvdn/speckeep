package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
	"speckeep/src/internal/tasks"
)

// taskFile resolves the file that holds a feature's task list: the card when
// it exists, otherwise tasks.md.
func taskFile(ctx context.Context, root, slug string) (string, error) {
	cfg, err := config.Load(ctx, root)
	if err != nil {
		return "", err
	}
	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		return "", err
	}
	if path, ok := featurepaths.ResolveTaskCard(specsDir, slug); ok {
		return path, nil
	}
	if path, ok := featurepaths.ResolveTasksOnly(specsDir, slug); ok {
		return path, nil
	}
	return "", fmt.Errorf("no card or tasks.md found for %s under %s", slug, specsDir)
}

func newTaskCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "task",
		Short: "Read and edit a feature's task list without hand-writing markdown",
		Long: `Deterministic task edits for agents. Every subcommand changes one task and
leaves the rest of the file untouched: line endings (LF or CRLF), a UTF-8 BOM,
indentation and unrelated sections survive.

A completed task must carry Proof:, and a command proof must state exit=0.`,
	}
	cmd.AddCommand(newTaskListCmd(), newTaskNextCmd(), newTaskShowCmd(), newTaskCloseCmd(), newTaskAddCmd(), newTaskReopenCmd(), newTaskDropCmd(), newTaskEditCmd())
	return cmd
}

func taskPathArgs(args []string) (slug, root string, err error) {
	if len(args) == 0 {
		return "", "", fmt.Errorf("slug is required")
	}
	slug = args[0]
	root = "."
	if len(args) > 1 {
		root = args[1]
	}
	return slug, root, nil
}

func newTaskListCmd() *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{
		Use:           "list <slug> [path]",
		Short:         "List the tasks of a card or tasks.md",
		Args:          cobra.RangeArgs(1, 2),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			slug, root, err := taskPathArgs(args)
			if err != nil {
				return err
			}
			path, err := taskFile(context.Background(), root, slug)
			if err != nil {
				return err
			}
			doc, err := tasks.Parse(path)
			if err != nil {
				return err
			}
			all := doc.Tasks()
			if jsonOut {
				payload, err := json.MarshalIndent(all, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}
			w := cmd.OutOrStdout()
			if len(all) == 0 {
				fmt.Fprintln(w, "No tasks.")
				return nil
			}
			for _, task := range all {
				box := "[ ]"
				if task.Done {
					box = "[x]"
				}
				line := fmt.Sprintf("%s %-6s %s", box, task.ID, task.Title)
				if len(task.Touches) > 0 {
					line += "  (touches: " + strings.Join(task.Touches, ", ") + ")"
				}
				fmt.Fprintln(w, line)
			}
			open := 0
			for _, task := range all {
				if !task.Done {
					open++
				}
			}
			fmt.Fprintf(w, "\n%d tasks, %d open\n", len(all), open)
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output tasks as JSON")
	return cmd
}

func newTaskCloseCmd() *cobra.Command {
	var (
		proof   string
		jsonOut bool
		dryRun  bool
	)
	cmd := &cobra.Command{
		Use:   "close <slug> <task-id> [path]",
		Short: "Mark a task done and record its proof",
		Long: `Marks one task [x] and writes its Proof: line. The proof is validated first:
code/test/doc need an existing path, command needs "exit=0", manual needs a
short description. Use the same value the card format uses:

  speckeep task close export-report T1.1 \
    --proof "code server/report_export/handler.go ExportHandler"`,
		Args:          cobra.RangeArgs(2, 3),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			id := args[1]
			root := "."
			if len(args) > 2 {
				root = args[2]
			}
			path, err := taskFile(context.Background(), root, slug)
			if err != nil {
				return err
			}
			doc, err := tasks.Parse(path)
			if err != nil {
				return err
			}
			task, err := doc.Find(id)
			if err != nil {
				return err
			}
			effective := strings.TrimSpace(proof)
			if effective == "" {
				if task.Proof == "" {
					return fmt.Errorf("task %s has no Proof: yet — pass --proof", id)
				}
				effective = task.Proof
			}
			if err := tasks.ValidateProof(root, effective); err != nil {
				return err
			}
			warnings := doc.OutsideScope(task.Touches)
			if !dryRun {
				if _, err := doc.Close(id, effective); err != nil {
					return err
				}
				if err := doc.Save(); err != nil {
					return err
				}
			}
			if jsonOut {
				payload, err := json.MarshalIndent(map[string]any{
					"slug":     slug,
					"path":     path,
					"task":     id,
					"proof":    effective,
					"dry_run":  dryRun,
					"applied":  !dryRun,
					"warnings": warnings,
				}, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}
			verb := "closed"
			if dryRun {
				verb = "would close"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s — Proof: %s\n", verb, id, effective)
			fmt.Fprintln(cmd.OutOrStdout(), path)
			printScopeWarnings(cmd, warnings)
			return nil
		},
	}
	cmd.Flags().StringVar(&proof, "proof", "", "Proof value, e.g. \"code internal/export/handler.go ExportHandler\"")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Validate without writing")
	return cmd
}

func newTaskAddCmd() *cobra.Command {
	var (
		touches []string
		proof   string
		jsonOut bool
		dryRun  bool
	)
	cmd := &cobra.Command{
		Use:   "add <slug> <title> [path]",
		Short: "Append a task in card format",
		Long: `Appends one task after the existing list, continuing the numbering of the
last phase. Touches: is required by the card checks and can be repeated:

  speckeep task add export-report "Cover the empty state" \
    --touches tests/report_export/ --proof "test tests/report_export/README.md"`,
		Args:          cobra.RangeArgs(2, 3),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			title := args[1]
			root := "."
			if len(args) > 2 {
				root = args[2]
			}
			if err := tasks.TouchesRequirement(touches); err != nil {
				return err
			}
			rawProof := []string{}
			if value := strings.TrimSpace(proof); value != "" {
				if err := tasks.ValidateProof(root, value); err != nil {
					return err
				}
				rawProof = strings.Fields(value)
			}
			path, err := taskFile(context.Background(), root, slug)
			if err != nil {
				return err
			}
			doc, err := tasks.Parse(path)
			if err != nil {
				return err
			}
			added, err := doc.Add(title, touches, rawProof)
			if err != nil {
				return err
			}
			warnings := doc.OutsideScope(added.Touches)
			if !dryRun {
				if err := doc.Save(); err != nil {
					return err
				}
			}
			if jsonOut {
				payload, err := json.MarshalIndent(map[string]any{
					"slug":     slug,
					"path":     path,
					"task":     added.ID,
					"title":    added.Title,
					"dry_run":  dryRun,
					"warnings": warnings,
				}, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "added %s — %s\n%s\n", added.ID, added.Title, path)
			printScopeWarnings(cmd, warnings)
			return nil
		},
	}
	cmd.Flags().StringArrayVar(&touches, "touches", nil, "Repo-relative path the task touches (repeatable)")
	cmd.Flags().StringVar(&proof, "proof", "", "Planned proof for the task")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Validate without writing")
	return cmd
}

func newTaskReopenCmd() *cobra.Command {
	var (
		jsonOut bool
		dryRun  bool
	)
	cmd := &cobra.Command{
		Use:           "reopen <slug> <task-id> [path]",
		Short:         "Reopen a task and drop its proof",
		Args:          cobra.RangeArgs(2, 3),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			id := args[1]
			root := "."
			if len(args) > 2 {
				root = args[2]
			}
			path, err := taskFile(context.Background(), root, slug)
			if err != nil {
				return err
			}
			doc, err := tasks.Parse(path)
			if err != nil {
				return err
			}
			if _, err := doc.Find(id); err != nil {
				return err
			}
			if !dryRun {
				if _, err := doc.Reopen(id); err != nil {
					return err
				}
				if err := doc.Save(); err != nil {
					return err
				}
			}
			if jsonOut {
				payload, err := json.MarshalIndent(map[string]any{
					"slug":    slug,
					"path":    path,
					"task":    id,
					"dry_run": dryRun,
				}, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}
			verb := "reopened"
			if dryRun {
				verb = "would reopen"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n%s\n", verb, id, path)
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Validate without writing")
	return cmd
}

// printScopeWarnings reports Touches: paths outside Scope In: at write time,
// so the agent fixes the declaration before check runs at the end.
func printScopeWarnings(cmd *cobra.Command, warnings []string) {
	for _, ref := range warnings {
		fmt.Fprintf(cmd.OutOrStdout(), "warning: Touches: %s is outside Scope In: — widen Scope In: or drop it\n", ref)
	}
}

func newTaskNextCmd() *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{
		Use:   "next <slug> [path]",
		Short: "Print the first open task only",
		Long: `The cheapest way to pick up work: one task instead of the whole list or card.
Use it in a loop, then close the task with ` + "`task close`" + `.`,
		Args:          cobra.RangeArgs(1, 2),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			slug, root, err := taskPathArgs(args)
			if err != nil {
				return err
			}
			path, err := taskFile(context.Background(), root, slug)
			if err != nil {
				return err
			}
			doc, err := tasks.Parse(path)
			if err != nil {
				return err
			}
			var next *tasks.Task
			open := 0
			for _, task := range doc.Tasks() {
				if task.Done {
					continue
				}
				open++
				if next == nil {
					current := task
					next = &current
				}
			}
			if jsonOut {
				payload, err := json.MarshalIndent(map[string]any{
					"slug": slug,
					"path": path,
					"open": open,
					"next": next,
				}, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}
			if next == nil {
				fmt.Fprintln(cmd.OutOrStdout(), "none — all tasks are closed")
				return nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", next.ID, next.Title)
			if len(next.Touches) > 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "touches: %s\n", strings.Join(next.Touches, ", "))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	return cmd
}

func newTaskShowCmd() *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{
		Use:           "show <slug> <task-id> [path]",
		Short:         "Print one task block without opening the card",
		Args:          cobra.RangeArgs(2, 3),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			id := args[1]
			root := "."
			if len(args) > 2 {
				root = args[2]
			}
			path, err := taskFile(context.Background(), root, slug)
			if err != nil {
				return err
			}
			doc, err := tasks.Parse(path)
			if err != nil {
				return err
			}
			task, err := doc.Find(id)
			if err != nil {
				return err
			}
			if jsonOut {
				payload, err := json.MarshalIndent(task, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}
			fmt.Fprintln(cmd.OutOrStdout(), strings.Join(doc.Lines[task.Line:task.End], "\n"))
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	return cmd
}

func newTaskDropCmd() *cobra.Command {
	var (
		reason  string
		jsonOut bool
		dryRun  bool
	)
	cmd := &cobra.Command{
		Use:   "drop <slug> <task-id> [path] --reason \"…\"",
		Short: "Remove a task that is no longer needed, and say why",
		Long: `Removes the task from ## Tasks, clears its id from ## Acceptance Coverage, and
records it under ## Dropped with a reason. A dropped task is not "done": it
never gets a fake Proof:. If an acceptance criterion loses its last task, the
command warns, and check keeps failing until the AC is updated or replaced.`,
		Args:          cobra.RangeArgs(2, 3),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			id := args[1]
			root := "."
			if len(args) > 2 {
				root = args[2]
			}
			if strings.TrimSpace(reason) == "" {
				return fmt.Errorf("--reason is required: a dropped task must say why")
			}
			path, err := taskFile(context.Background(), root, slug)
			if err != nil {
				return err
			}
			doc, err := tasks.Parse(path)
			if err != nil {
				return err
			}
			task, err := doc.Find(id)
			if err != nil {
				return err
			}
			_, empty, err := doc.Drop(id, reason)
			if err != nil {
				return err
			}
			if !dryRun {
				if err := doc.Save(); err != nil {
					return err
				}
			}
			if jsonOut {
				payload, err := json.MarshalIndent(map[string]any{
					"slug":     slug,
					"path":     path,
					"task":     id,
					"title":    task.Title,
					"reason":   strings.TrimSpace(reason),
					"dry_run":  dryRun,
					"applied":  !dryRun,
					"warnings": empty,
				}, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}
			verb := "dropped"
			if dryRun {
				verb = "would drop"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s — %s\n%s\n", verb, id, task.Title, path)
			for _, ac := range empty {
				fmt.Fprintf(cmd.OutOrStdout(), "warning: %s no longer maps to any task — update the AC or add a replacement\n", ac)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&reason, "reason", "", "Why the task is no longer needed (required)")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Validate without writing")
	return cmd
}

func newTaskEditCmd() *cobra.Command {
	var (
		title   string
		touches []string
		jsonOut bool
		dryRun  bool
	)
	cmd := &cobra.Command{
		Use:   "edit <slug> <task-id> [path] [--title \"…\"] [--touches <path>]",
		Short: "Reword a task or its Touches to match what shipped",
		Long: `Rewrites the task line without touching its checkbox, id, Proof: or
continuation lines. Use it during reconciliation so the card reads as what
shipped instead of the original plan.`,
		Args:          cobra.RangeArgs(2, 3),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			id := args[1]
			root := "."
			if len(args) > 2 {
				root = args[2]
			}
			titleSet := cmd.Flags().Changed("title")
			touchesSet := cmd.Flags().Changed("touches")
			if !titleSet && !touchesSet {
				return fmt.Errorf("nothing to edit: pass --title or --touches")
			}
			if touchesSet {
				if err := tasks.TouchesRequirement(touches); err != nil {
					return err
				}
			}
			path, err := taskFile(context.Background(), root, slug)
			if err != nil {
				return err
			}
			doc, err := tasks.Parse(path)
			if err != nil {
				return err
			}
			original, err := doc.Find(id)
			if err != nil {
				return err
			}
			var editTouches []string
			if touchesSet {
				editTouches = touches
			}
			updated, err := doc.Edit(id, title, editTouches)
			if err != nil {
				return err
			}
			warnings := doc.OutsideScope(updated.Touches)
			if !dryRun {
				if err := doc.Save(); err != nil {
					return err
				}
			}
			if jsonOut {
				payload, err := json.MarshalIndent(map[string]any{
					"slug":     slug,
					"path":     path,
					"task":     updated,
					"previous": original,
					"dry_run":  dryRun,
					"applied":  !dryRun,
					"warnings": warnings,
				}, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}
			verb := "edited"
			if dryRun {
				verb = "would edit"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s — %s\n%s\n", verb, id, updated.Title, path)
			printScopeWarnings(cmd, warnings)
			return nil
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "New task title")
	cmd.Flags().StringArrayVar(&touches, "touches", nil, "Replace Touches: with these paths (repeatable)")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Validate without writing")
	return cmd
}
