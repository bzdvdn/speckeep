package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
	"speckeep/src/internal/gitutil"
	"speckeep/src/internal/trace"
	"speckeep/src/internal/workflow"
)

type ArchiveResult struct {
	Slug       string   `json:"slug"`
	Status     string   `json:"status"`
	Reason     string   `json:"reason"`
	ArchivedAt string   `json:"archived_at"`
	ArchiveDir string   `json:"archive_dir"`
	Mode       string   `json:"mode"`
	Files      []string `json:"files,omitempty"`
	Restored   []string `json:"restored,omitempty"`
	Warning    string   `json:"warning,omitempty"`
	Error      string   `json:"error,omitempty"`
}

func newArchiveCmd() *cobra.Command {
	var (
		status        string
		reason        string
		copyMode      bool
		compact       bool
		restore       bool
		committedOnly bool
		jsonOutput    bool
	)

	cmd := &cobra.Command{
		Use:   "archive <slug> [path]",
		Short: "Archive or restore a feature",
		Long: `Archive a completed feature to the configured archive directory or restore from archive.

Archive mode (default):
  - Copies all feature artifacts to <archive_dir>/<slug>/<YYYY-MM-DD>/
  - Generates archive summary.md from the feature state
  - Removes active files (unless --copy)

Compact mode (--compact):
  - Stores only summary.md + snapshot.sha (git branch + commit pointer)
  - Keeps the archive lean: the full history already lives in git
  - Restore re-creates artifacts from git with 'git show'
  - Requires a git repository and a clean worktree

Restore mode (--restore):
  - Restores the latest archive snapshot back to the active specs directory
  - Removes the archive entry after successful restore`,
		Example: `  speckeep archive my-feature .
  speckeep archive my-feature . --status completed --reason "AC covered"
  speckeep archive my-feature . --copy --status deferred
  speckeep archive my-feature . --compact
  speckeep archive my-feature . --restore`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) == 2 {
				root = args[1]
			}
			slug := args[0]

			if restore {
				result, err := restoreFeature(root, slug)
				if err != nil {
					return err
				}
				return outputArchiveResult(cmd, result, jsonOutput)
			}

			result, err := archiveFeature(root, slug, status, reason, copyMode, compact, committedOnly)
			if err != nil {
				return err
			}
			return outputArchiveResult(cmd, result, jsonOutput)
		},
	}

	cmd.Flags().StringVar(&status, "status", "completed", "Archive status: completed, superseded, abandoned, rejected, deferred")
	cmd.Flags().StringVar(&reason, "reason", "", "Reason for archiving")
	cmd.Flags().BoolVar(&copyMode, "copy", false, "Keep originals after archiving (copy-only mode)")
	cmd.Flags().BoolVar(&compact, "compact", false, "Store summary.md + git pointer only (requires a git repo)")
	cmd.Flags().BoolVar(&committedOnly, "committed-only", false, "changes.json from committed history only (default includes worktree changes)")
	cmd.Flags().BoolVar(&restore, "restore", false, "Restore from archive instead of archiving")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")

	return cmd
}

func archiveFeature(root, slug, status, reason string, copyMode, compact, committedOnly bool) (ArchiveResult, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return ArchiveResult{}, err
	}
	status = strings.ToLower(strings.TrimSpace(status))
	reason = strings.TrimSpace(reason)

	result := ArchiveResult{
		Slug:   slug,
		Status: status,
		Reason: reason,
		Mode:   "move",
	}
	if copyMode {
		result.Mode = "copy"
	}
	if compact {
		result.Mode = "compact"
	}

	switch status {
	case "completed", "superseded", "abandoned", "rejected", "deferred":
	default:
		return result, fmt.Errorf("invalid archive status: %s", status)
	}
	if status != "completed" && reason == "" {
		return result, fmt.Errorf("archive reason is required for non-completed statuses")
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		return result, fmt.Errorf("load config: %w", err)
	}

	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		return result, err
	}
	archiveDir, err := cfg.ArchiveDir(root)
	if err != nil {
		return result, err
	}

	// Check preconditions
	state, err := workflow.State(context.Background(), root, slug)
	if err != nil {
		return result, fmt.Errorf("get feature state: %w", err)
	}

	if !state.SpecExists && !state.HotfixExists && !state.CardExists {
		return result, fmt.Errorf("no spec, hotfix, or task card found for %s", slug)
	}

	constitutionCheck, err := workflow.CheckConstitutionPresent(cfg, root)
	if err != nil {
		return result, fmt.Errorf("check constitution: %w", err)
	}
	if constitutionCheck.Failed {
		var gaps []string
		for _, line := range constitutionCheck.Lines {
			if strings.HasPrefix(line, "ERROR: ") {
				gaps = append(gaps, strings.TrimPrefix(line, "ERROR: "))
			}
		}
		return result, fmt.Errorf("archive blocked: %s", strings.Join(gaps, "; "))
	}
	if state.BranchMismatch {
		return result, fmt.Errorf("archive blocked: current branch is %s; expected feature/%s", state.CurrentBranch, slug)
	}

	// Only completed archives require a finished, proven feature. Non-completed
	// statuses (deferred/abandoned/rejected/superseded) may park incomplete work.
	if status == "completed" {
		if state.CardExists && !state.SpecExists {
			cardResult, cardErr := workflow.CheckCardReady(context.Background(), cfg, root, slug, true)
			if cardErr != nil {
				return result, fmt.Errorf("check task card: %w", cardErr)
			}
			if cardResult.Failed {
				var gaps []string
				for _, line := range cardResult.Lines {
					if strings.HasPrefix(line, "ERROR: ") {
						gaps = append(gaps, strings.TrimPrefix(line, "ERROR: "))
					}
				}
				return result, fmt.Errorf("archive blocked by task card gaps: %s", strings.Join(gaps, "; "))
			}
		}
		if !state.VerifyExists {
			if cfg.Workflow.VerifyRequired() {
				return result, fmt.Errorf("verify.md not found - run verify before archiving")
			}
		} else if state.VerifyStatus != workflow.StatusPass {
			return result, fmt.Errorf("verify status is %s - fix before archiving", state.VerifyStatus)
		}

		if state.TasksOpen > 0 {
			return result, fmt.Errorf("%d tasks still open - complete before archiving", state.TasksOpen)
		}

		proofResult, proofErr := workflow.CheckProofs(context.Background(), cfg, root, slug)
		if proofErr != nil {
			return result, fmt.Errorf("check proofs: %w", proofErr)
		}
		if proofResult.Failed {
			var gaps []string
			for _, line := range proofResult.Lines {
				if strings.HasPrefix(line, "ERROR: ") {
					gaps = append(gaps, strings.TrimPrefix(line, "ERROR: "))
				}
			}
			return result, fmt.Errorf("archive blocked by evidence gaps: %s", strings.Join(gaps, "; "))
		}
	}

	if compact {
		if !gitutil.IsRepository(context.Background(), root) {
			return result, fmt.Errorf("--compact requires a git repository (full history is the archive)")
		}
		clean, cleanErr := gitutil.WorktreeClean(context.Background(), root)
		if cleanErr != nil {
			return result, fmt.Errorf("check worktree for --compact: %w", cleanErr)
		}
		if !clean {
			return result, fmt.Errorf("--compact requires a clean worktree: it stores a git pointer, not artifact copies, so uncommitted artifacts would be lost. Commit the feature files first, or archive without --compact")
		}
	}

	// Create archive directory
	dateStr := time.Now().Format("2006-01-02")
	slugArchiveDir := filepath.Join(archiveDir, slug, dateStr)
	if err := os.MkdirAll(slugArchiveDir, 0755); err != nil {
		return result, fmt.Errorf("create archive dir: %w", err)
	}

	var branch, headSHA string
	if gitutil.IsRepository(context.Background(), root) {
		branch, _ = gitutil.CurrentBranch(context.Background(), root)
		headSHA, _ = gitutil.Head(context.Background(), root)
	}

	// Pin the base commit so change attribution survives merges.
	archiveMeta, metaErr := trace.ResolveBase(context.Background(), root, specsDir, slug)
	if metaErr != nil {
		os.RemoveAll(slugArchiveDir)
		return result, fmt.Errorf("resolve trace base: %w", metaErr)
	}
	if err := trace.WriteArchiveMetaFile(filepath.Join(slugArchiveDir, "trace-meta.json"), trace.ArchiveMeta{
		Meta:    archiveMeta,
		HeadSHA: headSHA,
		Branch:  branch,
	}); err != nil {
		os.RemoveAll(slugArchiveDir)
		return result, fmt.Errorf("write trace meta: %w", err)
	}
	result.Files = append(result.Files, "trace-meta.json")

	var gitPaths []string
	recordGitPath := func(src string) {
		if rel, relErr := filepath.Rel(root, src); relErr == nil {
			gitPaths = append(gitPaths, filepath.ToSlash(rel))
		}
	}
	if compact {
		if !gitutil.IsRepository(context.Background(), root) {
			os.RemoveAll(slugArchiveDir)
			return result, fmt.Errorf("--compact requires a git repository (full history is the archive)")
		}
		if branch == "" {
			branch, err = gitutil.CurrentBranch(context.Background(), root)
			if err != nil {
				os.RemoveAll(slugArchiveDir)
				return result, fmt.Errorf("resolve branch for compact archive: %w", err)
			}
		}
		if headSHA == "" {
			headSHA, err = gitutil.Head(context.Background(), root)
			if err != nil {
				os.RemoveAll(slugArchiveDir)
				return result, fmt.Errorf("resolve HEAD for compact archive: %w", err)
			}
		}
	}

	// Copy spec artifacts
	specFiles := []string{
		featurepaths.Spec(specsDir, slug),
		featurepaths.DoCard(specsDir, slug),
		featurepaths.LegacyTaskCard(specsDir, slug),
		featurepaths.Inspect(specsDir, slug),
		featurepaths.Hotfix(specsDir, slug),
	}

	specArchiveDir := filepath.Join(slugArchiveDir, "specs", slug)
	if !compact {
		if err := os.MkdirAll(specArchiveDir, 0755); err != nil {
			return result, err
		}
	}

	for _, src := range specFiles {
		if _, err := os.Stat(src); err == nil {
			result.Files = append(result.Files, "specs/"+slug+"/"+filepath.Base(src))
			recordGitPath(src)
			if !compact {
				dst := filepath.Join(specArchiveDir, filepath.Base(src))
				if err := copyFile(src, dst); err != nil {
					return result, fmt.Errorf("copy %s: %w", src, err)
				}
			}
		}
	}

	// Copy plan artifacts
	planFiles := []string{
		"plan.md",
		"tasks.md",
		"data-model.md",
		"research.md",
		"verify.md",
	}

	planSourceDir := featurepaths.SpecDir(specsDir, slug)
	planArchiveDir := filepath.Join(slugArchiveDir, "plan")

	for _, name := range planFiles {
		src := filepath.Join(planSourceDir, name)
		if _, err := os.Stat(src); err == nil {
			result.Files = append(result.Files, "plan/"+name)
			recordGitPath(src)
			if !compact {
				if err := os.MkdirAll(planArchiveDir, 0755); err != nil {
					return result, err
				}
				dst := filepath.Join(planArchiveDir, name)
				if err := copyFile(src, dst); err != nil {
					return result, fmt.Errorf("copy %s: %w", src, err)
				}
			}
		}
	}

	// Copy contracts if exist
	contractsSourceDir, _ := featurepaths.ResolveContractsDir(specsDir, slug)
	contractsArchiveDir := filepath.Join(planArchiveDir, "contracts")
	if entries, err := os.ReadDir(contractsSourceDir); err == nil && len(entries) > 0 {
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
				continue
			}
			src := filepath.Join(contractsSourceDir, entry.Name())
			result.Files = append(result.Files, "plan/contracts/"+entry.Name())
			recordGitPath(src)
			if !compact {
				if err := os.MkdirAll(contractsArchiveDir, 0755); err != nil {
					return result, err
				}
				dst := filepath.Join(contractsArchiveDir, entry.Name())
				if err := copyFile(src, dst); err != nil {
					return result, fmt.Errorf("copy contracts/%s: %w", entry.Name(), err)
				}
			}
		}
	}

	// Record the actual footprint of the feature for durable traceability.
	var changes trace.ChangeSet
	if committedOnly {
		changes, err = trace.BuildChangesCommitted(context.Background(), root, slug)
	} else {
		changes, err = trace.BuildChanges(context.Background(), root, slug)
	}
	if err != nil {
		os.RemoveAll(slugArchiveDir)
		return result, fmt.Errorf("build changes: %w", err)
	}
	if err := trace.WriteChanges(filepath.Join(slugArchiveDir, "changes.json"), changes); err != nil {
		os.RemoveAll(slugArchiveDir)
		return result, fmt.Errorf("write changes: %w", err)
	}
	result.Files = append(result.Files, "changes.json")
	if changes.Worktree {
		result.Warning = "changes.json includes uncommitted worktree changes"
	} else if changes.Dirty {
		result.Warning = "working tree had uncommitted changes; changes.json records committed history only (use --committed-only to silence)"
	}

	// Generate summary.md
	summaryPath := filepath.Join(slugArchiveDir, "summary.md")
	if err := generateArchiveSummary(summaryPath, slug, status, reason, state, result.Files, cfg, compact, branch, headSHA); err != nil {
		return result, fmt.Errorf("generate summary: %w", err)
	}
	result.Files = append([]string{"summary.md"}, result.Files...)

	// Compact mode records a git pointer instead of artifact copies.
	if compact {
		// The pointer contract depends on committed artifacts: refuse to skip
		// copies when any archived file is not in the recorded commit.
		for _, gitPath := range gitPaths {
			if _, err := gitutil.FileAt(context.Background(), root, headSHA, gitPath); err != nil {
				os.RemoveAll(slugArchiveDir)
				return result, fmt.Errorf("--compact requires committed artifacts (git show %s:%s failed) — commit feature files first or archive without --compact", headSHA, gitPath)
			}
		}
		if err := writeSnapshotPointer(slugArchiveDir, branch, headSHA, gitPaths); err != nil {
			return result, err
		}
	}

	// Remove active files if not copy mode
	if !copyMode {
		// Remove spec artifacts
		for _, src := range specFiles {
			if _, err := os.Stat(src); err == nil {
				if err := os.Remove(src); err != nil {
					return result, fmt.Errorf("remove %s: %w", src, err)
				}
			}
		}
		// Remove entire feature dir (specs/<slug>/) — includes plan/ subdir
		featureDir := featurepaths.SpecDir(specsDir, slug)
		if err := os.RemoveAll(featureDir); err != nil {
			return result, fmt.Errorf("remove feature dir: %w", err)
		}
	}

	result.ArchivedAt = dateStr
	result.ArchiveDir = slugArchiveDir

	return result, nil
}

func restoreFeature(root, slug string) (ArchiveResult, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return ArchiveResult{}, err
	}
	result := ArchiveResult{
		Slug: slug,
		Mode: "restore",
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		return result, fmt.Errorf("load config: %w", err)
	}

	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		return result, err
	}
	archiveDir, err := cfg.ArchiveDir(root)
	if err != nil {
		return result, err
	}

	slugArchiveDir := filepath.Join(archiveDir, slug)
	entries, err := os.ReadDir(slugArchiveDir)
	if err != nil {
		return result, fmt.Errorf("read archive dir: %w", err)
	}
	if len(entries) == 0 {
		return result, fmt.Errorf("no archive snapshots found for %s", slug)
	}

	// Find most recent snapshot
	var latestSnapshot string
	for _, entry := range entries {
		if entry.IsDir() {
			if latestSnapshot == "" || entry.Name() > latestSnapshot {
				latestSnapshot = entry.Name()
			}
		}
	}
	if latestSnapshot == "" {
		return result, fmt.Errorf("no dated snapshot found in archive")
	}

	snapshotDir := filepath.Join(slugArchiveDir, latestSnapshot)

	// Compact snapshots store a git pointer instead of artifact copies.
	if IsCompactSnapshot(snapshotDir) {
		return restoreCompactSnapshot(root, slug, snapshotDir, specsDir, latestSnapshot)
	}

	// Check for existing active files
	specPath := featurepaths.Spec(specsDir, slug)
	featureDir := featurepaths.SpecDir(specsDir, slug)
	if _, err := os.Stat(specPath); err == nil {
		return result, fmt.Errorf("active spec already exists for %s - delete first or use different slug", slug)
	}
	if _, err := os.Stat(featureDir); err == nil {
		return result, fmt.Errorf("active feature directory already exists for %s - delete first", slug)
	}

	// Restore specs
	specArchiveDir := filepath.Join(snapshotDir, "specs", slug)
	if entries, err := os.ReadDir(specArchiveDir); err == nil {
		specTargetDir := filepath.Dir(specPath)
		if err := os.MkdirAll(specTargetDir, 0755); err != nil {
			return result, err
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			src := filepath.Join(specArchiveDir, entry.Name())
			dst := filepath.Join(specTargetDir, entry.Name())
			if err := copyFile(src, dst); err != nil {
				return result, fmt.Errorf("restore spec/%s: %w", entry.Name(), err)
			}
			result.Restored = append(result.Restored, "specs/"+slug+"/"+entry.Name())
		}
	}

	// Restore plan
	planArchiveDir := filepath.Join(snapshotDir, "plan")
	if entries, err := os.ReadDir(planArchiveDir); err == nil {
		if err := os.MkdirAll(featureDir, 0755); err != nil {
			return result, err
		}
		for _, entry := range entries {
			src := filepath.Join(planArchiveDir, entry.Name())
			dst := filepath.Join(featureDir, entry.Name())
			if entry.IsDir() {
				if entry.Name() == "contracts" {
					contractsSrc := filepath.Join(planArchiveDir, "contracts")
					contractsDst := filepath.Join(featureDir, "contracts")
					if err := os.MkdirAll(contractsDst, 0755); err != nil {
						return result, err
					}
					contractFiles, _ := os.ReadDir(contractsSrc)
					for _, cf := range contractFiles {
						if !cf.IsDir() {
							cfs := filepath.Join(contractsSrc, cf.Name())
							cfd := filepath.Join(contractsDst, cf.Name())
							if err := copyFile(cfs, cfd); err != nil {
								return result, fmt.Errorf("restore contracts/%s: %w", cf.Name(), err)
							}
							result.Restored = append(result.Restored, "specs/"+slug+"/contracts/"+cf.Name())
						}
					}
				}
				continue
			}
			if err := copyFile(src, dst); err != nil {
				return result, fmt.Errorf("restore plan/%s: %w", entry.Name(), err)
			}
			result.Restored = append(result.Restored, "specs/"+slug+"/"+entry.Name())
		}
	}

	// Restore trace metadata so attribution keeps working after restore.
	if content, err := os.ReadFile(filepath.Join(snapshotDir, "trace-meta.json")); err == nil {
		if err := os.MkdirAll(featureDir, 0o755); err != nil {
			return result, err
		}
		dst := filepath.Join(featureDir, "trace-meta.json")
		if err := os.WriteFile(dst, content, 0o644); err != nil {
			return result, fmt.Errorf("restore trace-meta.json: %w", err)
		}
		result.Restored = append(result.Restored, "specs/"+slug+"/trace-meta.json")
	}

	// Remove archive snapshot after successful restore
	if err := os.RemoveAll(snapshotDir); err != nil {
		return result, fmt.Errorf("remove archive snapshot: %w", err)
	}

	// Remove slug archive dir if empty
	remaining, _ := os.ReadDir(slugArchiveDir)
	if len(remaining) == 0 {
		os.Remove(slugArchiveDir)
	}

	result.ArchivedAt = latestSnapshot

	return result, nil
}

// restoreCompactSnapshot re-creates a compact-archived feature from git using
// the recorded branch/commit pointer and repo-relative file list.
func restoreCompactSnapshot(root, slug, snapshotDir, specsDir, snapshotDate string) (ArchiveResult, error) {
	result := ArchiveResult{
		Slug:       slug,
		Mode:       "restore",
		ArchivedAt: snapshotDate,
	}
	content, err := os.ReadFile(filepath.Join(snapshotDir, "snapshot.sha"))
	if err != nil {
		return result, fmt.Errorf("read snapshot pointer: %w", err)
	}
	var sha string
	var gitPaths []string
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "sha:"):
			sha = strings.TrimSpace(strings.TrimPrefix(line, "sha:"))
		case strings.HasPrefix(line, "file:"):
			gitPaths = append(gitPaths, strings.TrimSpace(strings.TrimPrefix(line, "file:")))
		}
	}
	if sha == "" {
		return result, fmt.Errorf("snapshot.sha has no commit pointer")
	}
	if len(gitPaths) == 0 {
		return result, fmt.Errorf("snapshot.sha lists no files to restore")
	}
	for _, gitPath := range gitPaths {
		data, err := gitutil.FileAt(context.Background(), root, sha, gitPath)
		if err != nil {
			return result, err
		}
		target := filepath.Join(root, filepath.FromSlash(gitPath))
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return result, err
		}
		if err := os.WriteFile(target, data, 0644); err != nil {
			return result, fmt.Errorf("restore %s: %w", gitPath, err)
		}
		result.Restored = append(result.Restored, gitPath)
	}
	if content, err := os.ReadFile(filepath.Join(snapshotDir, "trace-meta.json")); err == nil {
		featureDir := filepath.Join(specsDir, slug)
		if err := os.MkdirAll(featureDir, 0o755); err != nil {
			return result, err
		}
		if err := os.WriteFile(filepath.Join(featureDir, "trace-meta.json"), content, 0o644); err != nil {
			return result, fmt.Errorf("restore trace-meta.json: %w", err)
		}
		if rel, relErr := filepath.Rel(root, filepath.Join(featureDir, "trace-meta.json")); relErr == nil {
			result.Restored = append(result.Restored, filepath.ToSlash(rel))
		}
	}
	if err := os.RemoveAll(snapshotDir); err != nil {
		return result, fmt.Errorf("remove compact snapshot: %w", err)
	}
	slugArchiveDir := filepath.Dir(snapshotDir)
	remaining, _ := os.ReadDir(slugArchiveDir)
	if len(remaining) == 0 {
		os.Remove(slugArchiveDir)
	}
	return result, nil
}

func generateArchiveSummary(path, slug, status, reason string, state workflow.FeatureState, files []string, cfg config.Config, compact bool, branch, headSHA string) error {
	var sb strings.Builder

	sb.WriteString("---\n")
	sb.WriteString("report_type: archive_summary\n")
	sb.WriteString(fmt.Sprintf("slug: %s\n", slug))
	sb.WriteString(fmt.Sprintf("status: %s\n", status))
	if reason != "" {
		sb.WriteString(fmt.Sprintf("reason: %s\n", reason))
	}
	sb.WriteString(fmt.Sprintf("docs_language: %s\n", cfg.Language.Docs))
	sb.WriteString(fmt.Sprintf("archived_at: %s\n", time.Now().Format("2006-01-02T15:04:05Z")))
	if compact {
		sb.WriteString("mode: compact\n")
	}
	sb.WriteString("---\n\n")

	sb.WriteString(fmt.Sprintf("# Archive Summary: %s\n\n", slug))

	sb.WriteString("## Status\n\n")
	sb.WriteString(fmt.Sprintf("- status: %s\n", status))
	if reason != "" {
		sb.WriteString(fmt.Sprintf("- reason: %s\n", reason))
	}
	sb.WriteString(fmt.Sprintf("- tasks: %d/%d completed\n", state.TasksCompleted, state.TasksTotal))
	if state.VerifyExists {
		sb.WriteString(fmt.Sprintf("- verify: %s\n", state.VerifyStatus))
	} else {
		sb.WriteString("- verify: skipped (optional)\n")
	}
	sb.WriteString("\n")

	sb.WriteString("## Snapshot\n\n")
	sb.WriteString(fmt.Sprintf("- path: `%s`\n", filepath.Dir(path)))
	if compact {
		sb.WriteString("- mode: compact — summary.md + `snapshot.sha` git pointer\n")
		if branch != "" {
			sb.WriteString(fmt.Sprintf("- branch: `%s`\n", branch))
		}
		if headSHA != "" {
			sb.WriteString(fmt.Sprintf("- sha: `%s`\n", headSHA))
		}
		sb.WriteString("- note: artifact history lives in git; restore uses `speckeep archive --restore` (git show)\n")
	} else {
		sb.WriteString("- mode: move-based (active files removed after archive)\n")
	}
	sb.WriteString("\n")

	sb.WriteString("## Contents\n\n")
	for _, f := range files {
		sb.WriteString(fmt.Sprintf("- %s\n", f))
	}
	sb.WriteString("\n")

	sb.WriteString("## Evidence\n\n")
	if state.VerifyExists {
		sb.WriteString("See verify.md for detailed verification evidence.\n")
	} else {
		artifact := "`Proof:` lines of tasks.md"
		if state.CardExists && !state.SpecExists {
			artifact = "`Proof:` lines of do.md"
		}
		sb.WriteString("Verify phase skipped (optional); evidence is in the " + artifact + ".\n")
	}
	sb.WriteString("\n")

	return os.WriteFile(path, []byte(sb.String()), 0644)
}

// writeSnapshotPointer stores the git pointer for a compact archive so that
// restore can re-create the artifacts from git instead of copies.
func writeSnapshotPointer(slugArchiveDir, branch, sha string, files []string) error {
	var sb strings.Builder
	sb.WriteString("kind: compact\n")
	sb.WriteString(fmt.Sprintf("branch: %s\n", branch))
	sb.WriteString(fmt.Sprintf("sha: %s\n", sha))
	for _, f := range files {
		if f == "summary.md" || f == "snapshot.sha" {
			continue
		}
		sb.WriteString(fmt.Sprintf("file: %s\n", f))
	}
	return os.WriteFile(filepath.Join(slugArchiveDir, "snapshot.sha"), []byte(sb.String()), 0644)
}

// IsCompactSnapshot reports whether an archive snapshot uses the git-pointer layout.
func IsCompactSnapshot(snapshotDir string) bool {
	_, err := os.Stat(filepath.Join(snapshotDir, "snapshot.sha"))
	return err == nil
}

func copyFile(src, dst string) error {
	content, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	return os.WriteFile(dst, content, 0644)
}

func outputArchiveResult(cmd *cobra.Command, result ArchiveResult, jsonOutput bool) error {
	if jsonOutput {
		payload, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), string(payload))
		return nil
	}

	w := cmd.OutOrStdout()

	if result.Mode == "restore" {
		printPanel(w, "speckeep archive --restore", []string{
			"slug: " + result.Slug,
			"restored_from: " + result.ArchivedAt,
		})
		if len(result.Restored) > 0 {
			printPanel(w, "Restored Files", result.Restored)
		}
		fmt.Fprintf(w, "\n%s Restored: run `speckeep check %s` for the next step\n", styleOK(w, "✓"), result.Slug)
	} else {
		printPanel(w, "speckeep archive", []string{
			"slug: " + result.Slug,
			"status: " + result.Status,
			"mode: " + result.Mode,
			"archive_dir: " + stylePath(w, result.ArchiveDir),
		})
		if result.Reason != "" {
			printPanel(w, "Reason", []string{result.Reason})
		}
		if len(result.Files) > 0 {
			printPanel(w, "Archived Files", result.Files)
		}
		if result.Warning != "" {
			fmt.Fprintf(w, "\n%s Warning: %s\n", styleWarn(w, "!"), result.Warning)
		}
		fmt.Fprintf(w, "\n%s Feature archived successfully\n", styleOK(w, "✓"))
	}

	return nil
}
