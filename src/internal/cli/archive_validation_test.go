package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"speckeep/src/internal/archivepath"
	"speckeep/src/internal/config"
)

func TestArchiveCommandRequiresReasonForNonCompletedStatuses(t *testing.T) {
	root := t.TempDir()

	_, stderr, err := executeRoot(t, "archive", "demo", root, "--status", "deferred")
	if err == nil {
		t.Fatalf("expected archive command to return an error")
	}
	if !strings.Contains(stderr, "archive reason is required for non-completed statuses") {
		t.Fatalf("unexpected stderr: %s", stderr)
	}
}

func TestArchiveCommandRejectsInvalidStatus(t *testing.T) {
	root := t.TempDir()

	_, stderr, err := executeRoot(t, "archive", "demo", root, "--status", "bogus")
	if err == nil {
		t.Fatalf("expected archive command to return an error")
	}
	if !strings.Contains(stderr, "invalid archive status: bogus") {
		t.Fatalf("unexpected stderr: %s", stderr)
	}
}

func TestArchiveCommandAllowsCompletedWithoutReason(t *testing.T) {
	root := t.TempDir()

	_, stderr, err := executeRoot(t, "archive", "demo", root, "--status", "completed")
	if err == nil {
		t.Fatalf("expected archive command to return an error")
	}
	if strings.Contains(stderr, "archive reason is required") {
		t.Fatalf("did not expect a reason validation error, got: %s", stderr)
	}
	if !strings.Contains(stderr, "no spec, hotfix, or task card found for demo") {
		t.Fatalf("unexpected stderr: %s", stderr)
	}
}

func TestArchiveAllowsWithoutVerifyWhenOptional(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeMinimalFeature(t, root, "demo")

	_, stderr, err := executeRoot(t, "archive", "demo", root, "--status", "completed")
	if err != nil {
		t.Fatalf("expected archive to succeed without verify.md, got: %v\nstderr: %s", err, stderr)
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	archiveDir, err := cfg.ArchiveDir(root)
	if err != nil {
		t.Fatalf("cfg.ArchiveDir returned error: %v", err)
	}
	snapshots, err := archivepath.FindSnapshots(archiveDir, "demo")
	if err != nil || len(snapshots) != 1 {
		t.Fatalf("expected one archive snapshot for demo, got snapshots=%v err=%v", snapshots, err)
	}
}

func TestArchiveRequiresVerifyWhenConfiguredRequired(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	cfg.Workflow.Verify = "required"
	if err := config.Save(context.Background(), root, cfg); err != nil {
		t.Fatalf("config.Save returned error: %v", err)
	}

	writeMinimalFeature(t, root, "demo")

	_, stderr, err := executeRoot(t, "archive", "demo", root, "--status", "completed")
	if err == nil {
		t.Fatalf("expected archive to require verify.md, but it succeeded")
	}
	if !strings.Contains(stderr, "verify.md not found - run verify before archiving") {
		t.Fatalf("unexpected stderr: %s", stderr)
	}
}

func TestArchiveBlocksOnNonPassVerifyReport(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	specDir := writeMinimalFeature(t, root, "demo")

	verifyContent := "---\nreport_type: verify\nslug: demo\nstatus: concerns\ngenerated_at: 2026-08-13\n---\n# Verify Report: demo\n"
	if err := os.WriteFile(filepath.Join(specDir, "verify.md"), []byte(verifyContent), 0o644); err != nil {
		t.Fatalf("WriteFile(verify) returned error: %v", err)
	}

	_, stderr, err := executeRoot(t, "archive", "demo", root, "--status", "completed")
	if err == nil {
		t.Fatalf("expected archive to block on a non-pass verify report")
	}
	if !strings.Contains(stderr, "verify status is concerns - fix before archiving") {
		t.Fatalf("unexpected stderr: %s", stderr)
	}
}

func initTestProject(t *testing.T, root string) {
	t.Helper()
	if _, _, err := executeRoot(t, "init", root, "--git=false", "--lang", "en", "--shell", "sh"); err != nil {
		t.Fatalf("init returned error: %v", err)
	}
}

func writeMinimalFeature(t *testing.T, root, slug string) string {
	t.Helper()
	specDir := ensureSpecDir(t, root, slug)
	if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte("# "+slug+"\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}
	return specDir
}

func TestArchiveCompletedBlocksWhenClosedTaskHasNoProof(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	specDir := ensureSpecDir(t, root, "demo")
	if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte("# demo\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(specDir, "tasks.md"), []byte("# Tasks\n\n## Phase 1\n- [x] T1.1 done without proof\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks) returned error: %v", err)
	}

	_, stderr, err := executeRoot(t, "archive", "demo", root, "--status", "completed")
	if err == nil {
		t.Fatalf("expected completed archive to block on missing Proof")
	}
	if !strings.Contains(stderr, "without Proof") {
		t.Fatalf("unexpected stderr: %s", stderr)
	}
}

func TestArchiveDeferredDoesNotRequireProof(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	specDir := ensureSpecDir(t, root, "demo")
	if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte("# demo\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(specDir, "tasks.md"), []byte("# Tasks\n\n## Phase 1\n- [x] T1.1 deferred work\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks) returned error: %v", err)
	}

	if _, stderr, err := executeRoot(t, "archive", "demo", root, "--status", "deferred", "--reason", "parked"); err != nil {
		t.Fatalf("deferred archive should not require Proof, got: %v\nstderr: %s", err, stderr)
	}
}

func TestArchiveNonCompletedStatusesAllowIncompleteWork(t *testing.T) {
	for _, status := range []string{"deferred", "superseded", "abandoned", "rejected"} {
		t.Run(status, func(t *testing.T) {
			root := t.TempDir()
			initTestProject(t, root)
			specDir := ensureSpecDir(t, root, "demo")
			if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte("# demo\n"), 0o644); err != nil {
				t.Fatalf("WriteFile(spec) returned error: %v", err)
			}
			if err := os.WriteFile(filepath.Join(specDir, "tasks.md"), []byte("# Tasks\n\n## Phase 1\n- [ ] T1.1 still open\n"), 0o644); err != nil {
				t.Fatalf("WriteFile(tasks) returned error: %v", err)
			}

			if _, stderr, err := executeRoot(t, "archive", "demo", root, "--status", status, "--reason", "parked"); err != nil {
				t.Fatalf("%s archive should allow open tasks, got: %v\nstderr: %s", status, err, stderr)
			}

			cfg, err := config.Load(context.Background(), root)
			if err != nil {
				t.Fatalf("config.Load returned error: %v", err)
			}
			archiveDir, _ := cfg.ArchiveDir(root)
			if snapshots, err := archivepath.FindSnapshots(archiveDir, "demo"); err != nil || len(snapshots) != 1 {
				t.Fatalf("expected one archive snapshot for %s, snapshots=%v err=%v", status, snapshots, err)
			}
		})
	}
}

func TestArchiveDeferredIgnoresNonPassVerify(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	specDir := writeMinimalFeature(t, root, "demo")
	verifyContent := "---\nreport_type: verify\nslug: demo\nstatus: concerns\ngenerated_at: 2026-08-13\n---\n# Verify Report: demo\n"
	if err := os.WriteFile(filepath.Join(specDir, "verify.md"), []byte(verifyContent), 0o644); err != nil {
		t.Fatalf("WriteFile(verify) returned error: %v", err)
	}

	if _, stderr, err := executeRoot(t, "archive", "demo", root, "--status", "deferred", "--reason", "parked"); err != nil {
		t.Fatalf("deferred archive should ignore a non-pass verify, got: %v\nstderr: %s", err, stderr)
	}
}

func TestArchiveWritesHumanSummaryAndChangelog(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeMinimalFeature(t, root, "demo")

	if _, _, err := executeRoot(t, "archive", "demo", root, "--status", "deferred", "--reason", "parked"); err != nil {
		t.Fatalf("archive returned error: %v", err)
	}
	archiveDir, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	arch, err := archiveDir.ArchiveDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(arch, "CHANGELOG.md")); !os.IsNotExist(err) {
		t.Fatalf("archive must not keep a shared root CHANGELOG.md, err=%v", err)
	}

	snapshot, _ := archivepath.LatestSnapshot(arch, "demo")
	if snapshot == nil {
		t.Fatal("expected snapshot")
	}
	summary, err := os.ReadFile(filepath.Join(snapshot.Dir, "summary.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(summary), "## What shipped") || !strings.Contains(string(summary), "- status: deferred") {
		t.Fatalf("summary is not human-readable:\n%s", summary)
	}
}
