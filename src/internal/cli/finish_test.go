package cli

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"speckeep/src/internal/archivepath"
	"speckeep/src/internal/config"
	"speckeep/src/internal/gitutil"
)

func setupFinishRepo(t *testing.T, slug string, withProof bool) (string, string) {
	t.Helper()

	root := t.TempDir()
	if _, _, err := executeRoot(t, "init", root, "--lang", "en", "--shell", "sh"); err != nil {
		t.Fatalf("init returned error: %v", err)
	}
	if err := runGit(root, "config", "user.email", "test@example.com"); err != nil {
		t.Fatalf("git config email: %v", err)
	}
	if err := runGit(root, "config", "user.name", "Test"); err != nil {
		t.Fatalf("git config name: %v", err)
	}
	if err := gitutil.CommitAll(context.Background(), root, "init"); err != nil {
		t.Fatalf("initial commit: %v", err)
	}

	target, err := gitutil.CurrentBranch(context.Background(), root)
	if err != nil {
		t.Fatalf("CurrentBranch: %v", err)
	}
	if err := runGit(root, "checkout", "-b", "feature/"+slug); err != nil {
		t.Fatalf("create feature branch: %v", err)
	}

	specDir := ensureSpecDir(t, root, slug)
	specContent := "# " + slug + "\n\n## Goal\nx\n\n## Requirements\n- RQ-001 x\n\n## Acceptance Criteria\n### AC-001 Demo\n- Given x\n- When y\n- Then z\n"
	if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte(specContent), 0o644); err != nil {
		t.Fatalf("WriteFile(spec): %v", err)
	}
	tasksContent := "# Tasks\n\n## Phase 1\n- [x] T1.1 implement demo — Touches: src/\n  Proof: code src/demo.go Demo\n\n## Acceptance Coverage\n- AC-001 -> T1.1\n"
	if !withProof {
		tasksContent = "# Tasks\n\n## Phase 1\n- [x] T1.1 implement demo — Touches: src/\n\n## Acceptance Coverage\n- AC-001 -> T1.1\n"
	}
	if err := os.WriteFile(filepath.Join(specDir, "tasks.md"), []byte(tasksContent), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks): %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatalf("MkdirAll(src): %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "demo.go"), []byte("package main\n\nfunc Demo() {}\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(demo.go): %v", err)
	}
	if err := gitutil.CommitAll(context.Background(), root, "feature: "+slug); err != nil {
		t.Fatalf("feature commit: %v", err)
	}

	return root, target
}

func TestFinishArchivesMergesAndDeletesBranch(t *testing.T) {
	root, target := setupFinishRepo(t, "demo", true)

	stdout, stderr, err := executeRoot(t, "finish", "demo", root)
	if err != nil {
		t.Fatalf("finish returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "Finished demo") {
		t.Fatalf("unexpected finish output: %s", stdout)
	}

	current, err := gitutil.CurrentBranch(context.Background(), root)
	if err != nil {
		t.Fatalf("CurrentBranch: %v", err)
	}
	if current != target {
		t.Fatalf("expected current branch %s, got %s", target, current)
	}
	exists, err := gitutil.BranchExists(context.Background(), root, "feature/demo")
	if err != nil {
		t.Fatalf("BranchExists: %v", err)
	}
	if exists {
		t.Fatalf("expected feature/demo to be deleted")
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	specsDir, _ := cfg.SpecsDir(root)
	archiveDir, _ := cfg.ArchiveDir(root)
	if _, err := os.Stat(filepath.Join(specsDir, "demo", "spec.md")); !os.IsNotExist(err) {
		t.Fatalf("expected active spec to be archived, stat err=%v", err)
	}
	snapshots, snapErr := archivepath.FindSnapshots(archiveDir, "demo")
	if snapErr != nil || len(snapshots) != 1 {
		t.Fatalf("expected one archive snapshot, snapshots=%v err=%v", snapshots, snapErr)
	}
	summary, err := os.ReadFile(filepath.Join(snapshots[0].Dir, "summary.md"))
	if err != nil {
		t.Fatalf("read summary: %v", err)
	}
	if strings.Contains(string(summary), "- path:") {
		t.Fatalf("summary must not store its own path:\n%s", summary)
	}
	if _, err := os.Stat(filepath.Join(root, "src", "demo.go")); err != nil {
		t.Fatalf("expected merged code on target: %v", err)
	}
}

func TestFinishDryRunMakesNoChanges(t *testing.T) {
	root, _ := setupFinishRepo(t, "demo", true)

	stdout, stderr, err := executeRoot(t, "finish", "demo", root, "--dry-run")
	if err != nil {
		t.Fatalf("finish --dry-run returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "Dry run") {
		t.Fatalf("unexpected dry-run output: %s", stdout)
	}
	exists, _ := gitutil.BranchExists(context.Background(), root, "feature/demo")
	if !exists {
		t.Fatalf("dry-run must not delete the feature branch")
	}
	cfg, _ := config.Load(context.Background(), root)
	specsDir, _ := cfg.SpecsDir(root)
	if _, err := os.Stat(filepath.Join(specsDir, "demo", "spec.md")); err != nil {
		t.Fatalf("dry-run must not archive the feature: %v", err)
	}
}

func TestFinishRefusesDirtyWorktree(t *testing.T) {
	root, _ := setupFinishRepo(t, "demo", true)
	if err := os.WriteFile(filepath.Join(root, "dirty.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile(dirty): %v", err)
	}

	_, stderr, err := executeRoot(t, "finish", "demo", root)
	if err == nil {
		t.Fatalf("expected finish to refuse a dirty worktree")
	}
	if !strings.Contains(stderr, "worktree has uncommitted changes") {
		t.Fatalf("unexpected stderr: %s", stderr)
	}
}

func TestFinishRefusesMissingProof(t *testing.T) {
	root, _ := setupFinishRepo(t, "demo", false)

	_, stderr, err := executeRoot(t, "finish", "demo", root)
	if err == nil {
		t.Fatalf("expected finish to refuse missing Proof")
	}
	if !strings.Contains(stderr, "without Proof") {
		t.Fatalf("unexpected stderr: %s", stderr)
	}
}

func TestFinishAbortsMergeConflictAndKeepsBranch(t *testing.T) {
	root, target := setupFinishRepo(t, "demo", true)

	if err := runGit(root, "checkout", target); err != nil {
		t.Fatalf("checkout target: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatalf("MkdirAll(target src): %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "demo.go"), []byte("package main\n\nfunc Demo() { /* target */ }\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(target demo.go): %v", err)
	}
	if err := gitutil.CommitAll(context.Background(), root, "target change"); err != nil {
		t.Fatalf("target commit: %v", err)
	}
	if err := runGit(root, "checkout", "feature/demo"); err != nil {
		t.Fatalf("checkout feature: %v", err)
	}

	_, stderr, err := executeRoot(t, "finish", "demo", root)
	if err == nil {
		t.Fatalf("expected finish to fail on merge conflict")
	}
	if !strings.Contains(stderr, "merge failed") {
		t.Fatalf("unexpected stderr: %s", stderr)
	}
	current, _ := gitutil.CurrentBranch(context.Background(), root)
	if current != "feature/demo" {
		t.Fatalf("expected conflict abort to return to feature/demo, got %s", current)
	}
	exists, _ := gitutil.BranchExists(context.Background(), root, "feature/demo")
	if !exists {
		t.Fatalf("conflict must keep the feature branch")
	}
}

func TestFinishAfterManualArchive(t *testing.T) {
	root, target := setupFinishRepo(t, "demo", true)

	if _, stderr, err := executeRoot(t, "archive", "demo", root); err != nil {
		t.Fatalf("archive returned error: %v\nstderr: %s", err, stderr)
	}
	if err := gitutil.CommitAll(context.Background(), root, "chore: archive demo"); err != nil {
		t.Fatalf("archive commit: %v", err)
	}

	if _, stderr, err := executeRoot(t, "finish", "demo", root); err != nil {
		t.Fatalf("finish after archive returned error: %v\nstderr: %s", err, stderr)
	}
	current, _ := gitutil.CurrentBranch(context.Background(), root)
	if current != target {
		t.Fatalf("expected current branch %s, got %s", target, current)
	}
	exists, _ := gitutil.BranchExists(context.Background(), root, "feature/demo")
	if exists {
		t.Fatalf("expected feature/demo to be deleted")
	}
}

func TestFinishKeepBranch(t *testing.T) {
	root, _ := setupFinishRepo(t, "demo", true)

	if _, stderr, err := executeRoot(t, "finish", "demo", root, "--keep-branch"); err != nil {
		t.Fatalf("finish --keep-branch returned error: %v\nstderr: %s", err, stderr)
	}
	exists, _ := gitutil.BranchExists(context.Background(), root, "feature/demo")
	if !exists {
		t.Fatalf("--keep-branch must keep feature/demo")
	}
}

func TestFinishRequiresFeatureBranchCheckedOut(t *testing.T) {
	root, target := setupFinishRepo(t, "demo", true)
	if err := runGit(root, "checkout", target); err != nil {
		t.Fatalf("checkout target: %v", err)
	}

	_, stderr, err := executeRoot(t, "finish", "demo", root)
	if err == nil {
		t.Fatalf("expected finish to require the feature branch")
	}
	if !strings.Contains(stderr, "switch to feature/demo") {
		t.Fatalf("unexpected stderr: %s", stderr)
	}
}

func TestFinishRequiresGitRepository(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeMinimalFeature(t, root, "demo")

	_, stderr, err := executeRoot(t, "finish", "demo", root)
	if err == nil {
		t.Fatalf("expected finish to require git")
	}
	if !strings.Contains(stderr, "requires a git repository") {
		t.Fatalf("unexpected stderr: %s", stderr)
	}
}

func TestFinishRejectsMissingTarget(t *testing.T) {
	root, _ := setupFinishRepo(t, "demo", true)

	_, stderr, err := executeRoot(t, "finish", "demo", root, "--into", "missing")
	if err == nil {
		t.Fatalf("expected finish to reject a missing target")
	}
	if !strings.Contains(stderr, "target branch missing does not exist") {
		t.Fatalf("unexpected stderr: %s", stderr)
	}
}

func TestCheckShowsFinishAltForArchiveReadyFeature(t *testing.T) {
	root, _ := setupFinishRepo(t, "demo", true)

	stdout, _, err := executeRoot(t, "check", "demo", root, "--json")
	if err != nil {
		t.Fatalf("check --json returned error: %v", err)
	}
	var payload struct {
		NextCommand string `json:"next_command"`
		AltCommand  string `json:"alt_command"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("parse check json: %v\n%s", err, stdout)
	}
	if payload.NextCommand != "speckeep archive demo ." {
		t.Fatalf("next_command = %q, want speckeep archive demo .", payload.NextCommand)
	}
	if payload.AltCommand != "speckeep finish demo ." {
		t.Fatalf("alt_command = %q, want speckeep finish demo .", payload.AltCommand)
	}

	text, _, err := executeRoot(t, "check", "demo", root)
	if err != nil {
		t.Fatalf("check returned error: %v", err)
	}
	if !strings.Contains(text, "alt:      speckeep finish demo .") {
		t.Fatalf("expected finish alt in check output, got %s", text)
	}
}

func TestFinishMergesIntoNamedBranch(t *testing.T) {
	root, target := setupFinishRepo(t, "demo", true)
	if err := runGit(root, "branch", "dev", target); err != nil {
		t.Fatalf("create dev branch: %v", err)
	}

	stdout, stderr, err := executeRoot(t, "finish", "demo", root, "--into", "dev")
	if err != nil {
		t.Fatalf("finish --into dev returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "merged into dev") {
		t.Fatalf("expected output to mention dev merge, got %s", stdout)
	}
	current, _ := gitutil.CurrentBranch(context.Background(), root)
	if current != "dev" {
		t.Fatalf("expected current branch dev, got %s", current)
	}
	exists, _ := gitutil.BranchExists(context.Background(), root, "feature/demo")
	if exists {
		t.Fatalf("expected feature/demo to be deleted")
	}
}

func addStackedFeature(t *testing.T, root, slug string) {
	t.Helper()
	specDir := ensureSpecDir(t, root, slug)
	specContent := "# " + slug + "\n\n## Goal\nx\n\n## Requirements\n- RQ-001 x\n\n## Acceptance Criteria\n### AC-001 Demo\n- Given x\n- When y\n- Then z\n"
	if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte(specContent), 0o644); err != nil {
		t.Fatal(err)
	}
	tasksContent := "# Tasks\n\n## Phase 1\n- [x] T1.1 implement " + slug + "\n  Proof: code src/" + slug + ".go Demo\n\n## Acceptance Coverage\n- AC-001 -> T1.1\n"
	if err := os.WriteFile(filepath.Join(specDir, "tasks.md"), []byte(tasksContent), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", slug+".go"), []byte("package main\n\nfunc Demo() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := gitutil.CommitAll(context.Background(), root, "feature: "+slug); err != nil {
		t.Fatalf("feature commit: %v", err)
	}
}

func TestFinishStackMergesIntoNearestParent(t *testing.T) {
	root := t.TempDir()
	if _, _, err := executeRoot(t, "init", root, "--lang", "en", "--shell", "sh"); err != nil {
		t.Fatalf("init returned error: %v", err)
	}
	if err := runGit(root, "config", "user.email", "test@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := runGit(root, "config", "user.name", "Test"); err != nil {
		t.Fatal(err)
	}
	if err := gitutil.CommitAll(context.Background(), root, "init"); err != nil {
		t.Fatal(err)
	}

	for _, step := range []struct{ branch, slug string }{
		{"feature/catalog", "catalog"},
		{"feature/knowledge", "knowledge"},
		{"feature/agent", "agent"},
	} {
		if err := runGit(root, "checkout", "-b", step.branch); err != nil {
			t.Fatalf("checkout %s: %v", step.branch, err)
		}
		addStackedFeature(t, root, step.slug)
	}

	stdout, stderr, err := executeRoot(t, "finish", "agent", root, "--stack", "--json")
	if err != nil {
		t.Fatalf("finish --stack returned error: %v\nstderr: %s", err, stderr)
	}
	var result FinishResult
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, stdout)
	}
	if result.TargetBranch != "feature/knowledge" {
		t.Fatalf("target = %s, want feature/knowledge", result.TargetBranch)
	}
	if result.NextCommand != "speckeep finish knowledge . --stack" {
		t.Fatalf("next command = %q", result.NextCommand)
	}

	current, err := gitutil.CurrentBranch(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if current != "feature/knowledge" {
		t.Fatalf("current branch = %s, want feature/knowledge", current)
	}
	exists, _ := gitutil.BranchExists(context.Background(), root, "feature/agent")
	if exists {
		t.Fatalf("feature/agent must be deleted after a stack merge")
	}
	if _, err := os.Stat(filepath.Join(root, "src", "agent.go")); err != nil {
		t.Fatalf("agent work must be merged into the parent branch: %v", err)
	}
}

func TestFinishCommitScopesDirtyWorktree(t *testing.T) {
	root, target := setupFinishRepo(t, "demo", true)
	if err := os.WriteFile(filepath.Join(root, "src", "demo.go"), []byte("package main\n\nfunc Demo() {}\n\nfunc Extra() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".opencode"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".opencode", "tooling.json"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, stderr, err := executeRoot(t, "finish", "demo", root, "--commit")
	if err == nil {
		t.Fatal("finish --commit must refuse unmapped tooling changes")
	}
	if !strings.Contains(stderr, "outside the feature scope") || !strings.Contains(stderr, ".opencode/tooling.json") {
		t.Fatalf("unexpected error: %s", stderr)
	}
	exists, _ := gitutil.BranchExists(context.Background(), root, "feature/demo")
	if !exists {
		t.Fatal("failed scoped commit must keep the feature branch")
	}

	stdout, stderr, err := executeRoot(t, "finish", "demo", root, "--commit", "--allow-unmapped")
	if err != nil {
		t.Fatalf("finish --commit --allow-unmapped returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "outside the feature scope") {
		t.Fatalf("allowed unmapped changes must still warn: %s", stdout)
	}
	current, _ := gitutil.CurrentBranch(context.Background(), root)
	if current != target {
		t.Fatalf("expected merge into %s, on %s", target, current)
	}
	if _, err := os.Stat(filepath.Join(root, "src", "demo.go")); err != nil {
		t.Fatalf("feature code missing after merge: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".opencode", "tooling.json")); err != nil {
		t.Fatalf("allowed tooling file missing after merge: %v", err)
	}
}

func TestFinishCommitDryRunListsScopedFiles(t *testing.T) {
	root, _ := setupFinishRepo(t, "demo", true)
	if err := os.WriteFile(filepath.Join(root, "src", "demo.go"), []byte("package main\n\nfunc Demo() {}\n\nfunc Extra() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, err := executeRoot(t, "finish", "demo", root, "--commit", "--dry-run")
	if err != nil {
		t.Fatalf("finish --commit --dry-run returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "would commit") || !strings.Contains(stdout, "src/demo.go") {
		t.Fatalf("dry-run must list the scoped commit: %s", stdout)
	}
	if _, err := os.Stat(filepath.Join(root, "src", "demo.go")); err != nil {
		t.Fatalf("dry-run must not touch files: %v", err)
	}
	if clean, _ := gitutil.WorktreeClean(context.Background(), root); clean {
		t.Fatal("dry-run must not commit the dirty worktree")
	}
}

func TestFinishAllowUnmappedRequiresCommit(t *testing.T) {
	root, _ := setupFinishRepo(t, "demo", true)
	if _, _, err := executeRoot(t, "finish", "demo", root, "--allow-unmapped"); err == nil {
		t.Fatal("--allow-unmapped without --commit must fail")
	}
}

func gitOutput(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestFinishCommitKeepsArchiveInFeatureCommit(t *testing.T) {
	root, target := setupFinishRepo(t, "demo", true)
	before := len(strings.Split(gitOutput(t, root, "rev-list", target), "\n"))
	if err := os.WriteFile(filepath.Join(root, "src", "demo.go"), []byte("package main\n\nfunc Demo() {}\n\nfunc Extra() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, stderr, err := executeRoot(t, "finish", "demo", root, "--commit"); err != nil {
		t.Fatalf("finish --commit returned error: %v\nstderr: %s", err, stderr)
	}
	log := gitOutput(t, root, "log", "--format=%s", target)
	if strings.Contains(log, "chore: archive demo") {
		t.Fatalf("archive must not be a separate commit:\n%s", log)
	}
	if !strings.Contains(log, "feat: demo") {
		t.Fatalf("feature+archive commit missing:\n%s", log)
	}
	if before != 1 {
		t.Fatalf("unexpected starting history: %d commits", before)
	}
	// The setup already created one feature commit; finish adds the commit that
	// now carries code+archive, plus the merge commit.
	after := len(strings.Split(gitOutput(t, root, "rev-list", target), "\n"))
	if after-before != 3 {
		t.Fatalf("expected the setup commit plus one code+archive commit and one merge, got %d", after-before)
	}
}

func TestFinishSquashMakesOneCommit(t *testing.T) {
	root, target := setupFinishRepo(t, "demo", true)
	before := len(strings.Split(gitOutput(t, root, "rev-list", target), "\n"))

	stdout, stderr, err := executeRoot(t, "finish", "demo", root, "--squash")
	if err != nil {
		t.Fatalf("finish --squash returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "squashed into") {
		t.Fatalf("unexpected output: %s", stdout)
	}
	after := len(strings.Split(gitOutput(t, root, "rev-list", target), "\n"))
	if after-before != 1 {
		t.Fatalf("squash must add exactly one commit, got %d", after-before)
	}
	log := gitOutput(t, root, "log", "--format=%s", "-1", target)
	if !strings.Contains(log, "feat: demo") {
		t.Fatalf("squash commit message missing: %s", log)
	}
	exists, _ := gitutil.BranchExists(context.Background(), root, "feature/demo")
	if exists {
		t.Fatal("feature branch must be deleted after squash")
	}
	cfg, _ := config.Load(context.Background(), root)
	archiveDir, _ := cfg.ArchiveDir(root)
	if snapshots, err := archivepath.FindSnapshots(archiveDir, "demo"); err != nil || len(snapshots) != 1 {
		t.Fatalf("expected archive snapshot: %v %v", snapshots, err)
	}
}
