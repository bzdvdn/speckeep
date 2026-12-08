package cli

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"speckeep/src/internal/config"
	"speckeep/src/internal/gitutil"
	"speckeep/src/internal/workflow"
)

// FinishResult is the machine-readable outcome of `speckeep finish`.
type FinishResult struct {
	Slug             string   `json:"slug"`
	FeatureBranch    string   `json:"feature_branch"`
	TargetBranch     string   `json:"target_branch"`
	ArchiveDir       string   `json:"archive_dir,omitempty"`
	ArchiveFiles     []string `json:"archive_files,omitempty"`
	Archived         bool     `json:"archived"`
	ArchiveCommitted bool     `json:"archive_committed"`
	Merged           bool     `json:"merged"`
	BranchDeleted    bool     `json:"branch_deleted"`
	DryRun           bool     `json:"dry_run,omitempty"`
	Stack            bool     `json:"stack,omitempty"`
	StackParent      string   `json:"stack_parent,omitempty"`
	PlannedActions   []string `json:"planned_actions,omitempty"`
	Squashed         bool     `json:"squashed,omitempty"`
	Committed        bool     `json:"committed,omitempty"`
	CommitPaths      []string `json:"commit_paths,omitempty"`
	Unmapped         []string `json:"unmapped,omitempty"`
	NextCommand      string   `json:"next_command,omitempty"`
}

func newFinishCmd() *cobra.Command {
	var (
		intoBranch    string
		featureBranch string
		keepBranch    bool
		dryRun        bool
		stack         bool
		squash        bool
		commitDirty   bool
		allowUnmapped bool
		jsonOutput    bool
	)

	cmd := &cobra.Command{
		Use:   "finish <slug> [path]",
		Short: "Archive, merge into the base branch, and delete the local feature branch",
		Long: `Archive a completed feature, merge its branch into the base branch with
--no-ff, and delete the local feature branch.

This is the local-merge close. Use ` + "`speckeep archive`" + ` when merging via a pull
request, or for deferred/abandoned features.

Preconditions:
  - the feature is archive-ready (all [x] tasks carry Proof:, verify policy met)
  - the current branch is the feature/hotfix branch
  - the worktree is clean
  - the target branch exists (--into, default: main, then master)

With --stack the target is the nearest ancestor branch (the parent of a stacked
feature) instead of main/master.

Never pushes and never deletes a remote branch.`,
		Example: `  speckeep finish my-feature .
  speckeep finish my-feature . --into main
  speckeep finish my-feature . --keep-branch
  speckeep finish my-feature . --stack
  speckeep finish my-feature . --dry-run
  speckeep finish my-feature . --json`,
		SilenceUsage: true,
		Args:         cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) == 2 {
				root = args[1]
			}

			result, err := finishFeature(context.Background(), root, args[0], intoBranch, featureBranch, keepBranch, dryRun, stack, squash, commitDirty, allowUnmapped)
			if err != nil {
				return err
			}

			if jsonOutput {
				payload, err := encodeJSON(result)
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}

			printFinishResult(cmd, result)
			return nil
		},
	}

	cmd.Flags().StringVar(&intoBranch, "into", "", "Target branch (default: main, then master)")
	cmd.Flags().StringVar(&featureBranch, "branch", "", "Feature/hotfix branch (default: feature/<slug> or hotfix/<slug>)")
	cmd.Flags().BoolVar(&keepBranch, "keep-branch", false, "Keep the local feature branch after merging")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show the plan and validate preconditions without changing anything")
	cmd.Flags().BoolVar(&stack, "stack", false, "Merge into the nearest ancestor feature branch instead of main/master")
	cmd.Flags().BoolVar(&squash, "squash", false, "Squash the feature into one commit on the target branch (no merge commit)")
	cmd.Flags().BoolVar(&commitDirty, "commit", false, "Commit only the feature's Touches and artifacts before archiving; unmapped changes are refused")
	cmd.Flags().BoolVar(&allowUnmapped, "allow-unmapped", false, "With --commit, also commit changes outside the feature scope")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")

	return cmd
}

func finishFeature(ctx context.Context, root, slug, intoBranch, featureBranch string, keepBranch, dryRun, stack, squash, commitDirty, allowUnmapped bool) (FinishResult, error) {
	if allowUnmapped && !commitDirty {
		return FinishResult{}, fmt.Errorf("--allow-unmapped requires --commit")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return FinishResult{}, err
	}

	cfg, err := config.Load(ctx, root)
	if err != nil {
		return FinishResult{}, err
	}
	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		return FinishResult{}, err
	}
	title := featureTitle(root, specsDir, slug)

	state, err := workflow.State(ctx, root, slug)
	if err != nil {
		return FinishResult{}, err
	}

	if !gitutil.IsRepository(ctx, root) {
		return FinishResult{}, fmt.Errorf("speckeep finish requires a git repository")
	}

	if featureBranch == "" {
		if state.HotfixExists && !state.SpecExists {
			featureBranch = "hotfix/" + slug
		} else {
			featureBranch = "feature/" + slug
		}
	}
	exists, err := gitutil.BranchExists(ctx, root, featureBranch)
	if err != nil {
		return FinishResult{}, err
	}
	if !exists {
		return FinishResult{}, fmt.Errorf("feature branch %s does not exist", featureBranch)
	}

	current, err := gitutil.CurrentBranch(ctx, root)
	if err != nil {
		return FinishResult{}, err
	}
	if current != featureBranch {
		return FinishResult{}, fmt.Errorf("current branch is %s; switch to %s before running speckeep finish", current, featureBranch)
	}

	if stack && intoBranch != "" {
		return FinishResult{}, fmt.Errorf("use either --stack or --into, not both")
	}
	if intoBranch == "" {
		if stack {
			intoBranch, err = gitutil.StackParent(ctx, root, featureBranch)
		} else {
			intoBranch, err = gitutil.DefaultTargetBranch(ctx, root)
		}
		if err != nil {
			return FinishResult{}, err
		}
	}
	if intoBranch == featureBranch {
		return FinishResult{}, fmt.Errorf("target branch must differ from the feature branch (%s)", featureBranch)
	}
	exists, err = gitutil.BranchExists(ctx, root, intoBranch)
	if err != nil {
		return FinishResult{}, err
	}
	if !exists {
		return FinishResult{}, fmt.Errorf("target branch %s does not exist", intoBranch)
	}

	result := FinishResult{
		Slug:          slug,
		FeatureBranch: featureBranch,
		TargetBranch:  intoBranch,
		DryRun:        dryRun,
		Stack:         stack,
	}
	if stack {
		result.StackParent = intoBranch
	}

	var (
		commitScope workflow.FeatureCodeScope
		commitPlan  finishCommitPlan
	)
	if commitDirty {
		scope, scopeErr := workflow.FeatureCodeScopeFor(ctx, cfg, root, slug)
		if scopeErr != nil {
			return result, scopeErr
		}
		commitScope = scope
		plan, planErr := buildFinishCommitPlan(ctx, cfg, root, slug, scope)
		if planErr != nil {
			return result, planErr
		}
		if len(plan.Unmapped) > 0 && !allowUnmapped {
			return result, formatFinishCommitError(plan)
		}
		commitPlan = plan
		paths := append([]string{}, plan.Paths...)
		if allowUnmapped {
			paths = append(paths, plan.Unmapped...)
		}
		result.CommitPaths = paths
		result.Unmapped = plan.Unmapped
		if dryRun && len(paths) > 0 {
			result.PlannedActions = append(result.PlannedActions,
				fmt.Sprintf("commit %d files with code and archive: %s", len(paths), summarizePaths(paths)))
		}
	}

	clean, err := gitutil.WorktreeClean(ctx, root)
	if err != nil {
		return result, err
	}
	if !clean && !commitDirty {
		return result, fmt.Errorf("worktree has uncommitted changes; commit or stash them, or rerun with --commit to commit only the feature scope")
	}

	needArchive := state.SpecExists || state.HotfixExists || state.CardExists
	if !needArchive && !state.Archived {
		return FinishResult{}, fmt.Errorf("no active spec, hotfix, or task card and no archive found for %s", slug)
	}

	if needArchive {
		check, err := workflow.ValidateArchiveReady(ctx, cfg, root, slug, "completed", "")
		if err != nil {
			return FinishResult{}, err
		}
		if check.Failed {
			var gaps []string
			for _, line := range check.Lines {
				if strings.HasPrefix(line, "ERROR: ") {
					gaps = append(gaps, strings.TrimPrefix(line, "ERROR: "))
				}
			}
			return FinishResult{}, fmt.Errorf("archive readiness failed: %s", strings.Join(gaps, "; "))
		}
	}

	if dryRun {
		if needArchive {
			result.PlannedActions = append(result.PlannedActions, "archive "+slug+" and commit the archive snapshot")
		}
		if squash {
			result.PlannedActions = append(result.PlannedActions,
				fmt.Sprintf("squash %s into one commit on %s", featureBranch, intoBranch))
		} else {
			result.PlannedActions = append(result.PlannedActions,
				fmt.Sprintf("merge %s into %s with --no-ff", featureBranch, intoBranch))
		}
		if !keepBranch {
			result.PlannedActions = append(result.PlannedActions, "delete local branch "+featureBranch)
		}
		result.NextCommand = finishNextCommand(intoBranch)
		return result, nil
	}

	if needArchive {
		archiveResult, err := archiveFeature(root, slug, "completed", "", false, false, !commitDirty)
		if err != nil {
			return result, err
		}
		result.Archived = true
		result.ArchiveDir = archiveResult.ArchiveDir
		result.ArchiveFiles = archiveResult.Files

		if commitDirty {
			plan, planErr := buildFinishCommitPlan(ctx, cfg, root, slug, commitScope)
			if planErr != nil {
				return result, planErr
			}
			if commitPlan.Message != "" {
				plan.Message = commitPlan.Message
			}
			if len(plan.Unmapped) > 0 && !allowUnmapped {
				return result, formatFinishCommitError(plan)
			}
			paths := append([]string{}, plan.Paths...)
			if allowUnmapped {
				paths = append(paths, plan.Unmapped...)
			}
			if len(paths) == 0 {
				return result, fmt.Errorf("archive produced no tracked changes (is the archive directory ignored?); archive and merge manually")
			}
			if err := gitutil.CommitPaths(ctx, root, plan.Message, paths); err != nil {
				return result, fmt.Errorf("scoped commit failed: %w (commit the code and archive manually, then rerun speckeep finish)", err)
			}
			result.CommitPaths = paths
			result.Committed = true
			result.ArchiveCommitted = true
		} else {
			clean, err = gitutil.WorktreeClean(ctx, root)
			if err != nil {
				return result, err
			}
			if clean {
				return result, fmt.Errorf("archive produced no tracked changes (is the archive directory ignored?); archive and merge manually")
			}
			if err := gitutil.CommitAll(ctx, root, "chore: archive "+slug); err != nil {
				return result, fmt.Errorf("archive created but commit failed: %w (commit the archive changes manually, then rerun speckeep finish)", err)
			}
			result.ArchiveCommitted = true
		}
	}

	if err := gitutil.Checkout(ctx, root, intoBranch); err != nil {
		return result, err
	}
	if squash {
		if err := gitutil.MergeSquash(ctx, root, featureBranch); err != nil {
			_ = gitutil.AbortMerge(ctx, root)
			_ = gitutil.Checkout(ctx, root, featureBranch)
			return result, fmt.Errorf("squash merge failed; feature branch was kept: %w", err)
		}
		if err := gitutil.CommitStaged(ctx, root, "feat: "+title); err != nil {
			return result, fmt.Errorf("squash merge staged but commit failed: %w", err)
		}
		result.Squashed = true
		result.Merged = true
	} else {
		if err := gitutil.MergeNoFF(ctx, root, featureBranch); err != nil {
			_ = gitutil.AbortMerge(ctx, root)
			_ = gitutil.Checkout(ctx, root, featureBranch)
			return result, fmt.Errorf("merge failed and was aborted; feature branch was kept: %w", err)
		}
		result.Merged = true
	}

	if !keepBranch {
		var err error
		if squash {
			err = gitutil.DeleteBranchForce(ctx, root, featureBranch)
		} else {
			err = gitutil.DeleteBranch(ctx, root, featureBranch)
		}
		if err != nil {
			return result, fmt.Errorf("merged into %s, but could not delete local branch %s: %w", intoBranch, featureBranch, err)
		}
		result.BranchDeleted = true
	}

	result.NextCommand = finishNextCommand(intoBranch)
	return result, nil
}

// finishNextCommand suggests the next stack step when the merge target is
// another feature branch; otherwise it returns the default lane.
func finishNextCommand(target string) string {
	for _, prefix := range []string{"feature/", "hotfix/"} {
		if strings.HasPrefix(target, prefix) {
			return "speckeep finish " + strings.TrimPrefix(target, prefix) + " . --stack"
		}
	}
	return "/spk-do"
}

func printFinishResult(cmd *cobra.Command, result FinishResult) {
	w := cmd.OutOrStdout()

	printPanel(w, "speckeep finish", []string{
		"slug: " + result.Slug,
		"feature_branch: " + result.FeatureBranch,
		"target_branch: " + result.TargetBranch,
	})
	if result.Stack {
		printPanel(w, "Stack", []string{"stack_parent: " + result.StackParent})
	}
	if result.ArchiveDir != "" {
		printPanel(w, "Archive", []string{"archive_dir: " + stylePath(w, result.ArchiveDir)})
	}
	if len(result.CommitPaths) > 0 {
		verdict := "committed"
		if result.DryRun {
			verdict = "would commit"
		}
		printPanel(w, "Commit", []string{
			fmt.Sprintf("%s %d file(s): %s", verdict, len(result.CommitPaths), summarizePaths(result.CommitPaths)),
		})
	}
	if len(result.Unmapped) > 0 {
		fmt.Fprintf(w, "%s %d change(s) outside the feature scope were included\n", styleWarn(w, "!"), len(result.Unmapped))
	}
	if result.DryRun {
		fmt.Fprintln(w)
		for _, action := range result.PlannedActions {
			fmt.Fprintln(w, "- would "+action)
		}
		fmt.Fprintf(w, "\n%s Dry run: no changes made\n", styleOK(w, "✓"))
		return
	}

	parts := []string{}
	if result.ArchiveCommitted {
		parts = append(parts, "archived")
	}
	if result.Squashed {
		parts = append(parts, "squashed into "+result.TargetBranch)
	} else if result.Merged {
		parts = append(parts, "merged into "+result.TargetBranch)
	}
	if result.BranchDeleted {
		parts = append(parts, "deleted "+result.FeatureBranch)
	}
	fmt.Fprintf(w, "\n%s Finished %s: %s\n", styleOK(w, "✓"), result.Slug, strings.Join(parts, "; "))
	if result.NextCommand != "" {
		fmt.Fprintf(w, "Next: %s\n", styleCmd(w, result.NextCommand))
	}
}

func summarizePaths(paths []string) string {
	const max = 6
	if len(paths) <= max {
		return strings.Join(paths, ", ")
	}
	return strings.Join(paths[:max], ", ") + fmt.Sprintf(" (+%d more)", len(paths)-max)
}
