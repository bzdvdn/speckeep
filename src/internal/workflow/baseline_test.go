package workflow

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnapshotCardBaselineTracksTouchedFiles(t *testing.T) {
	root := t.TempDir()
	cardPath := filepath.Join(root, "specs", "active", "demo", "do.md")
	if err := os.MkdirAll(filepath.Dir(cardPath), 0o755); err != nil {
		t.Fatal(err)
	}
	card := `# Demo

Baseline: HEAD

## Tasks
- [x] T1.1 demo — Touches: src/demo.go, src/**
      Proof: code src/demo.go Demo
`
	if err := os.WriteFile(cardPath, []byte(card), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "demo.go"), []byte("package demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	digest, err := SnapshotCardBaseline(root, cardPath)
	if err != nil {
		t.Fatalf("SnapshotCardBaseline: %v", err)
	}
	updated, err := os.ReadFile(cardPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(updated), "Baseline: worktree:"+digest) {
		t.Fatalf("card baseline not rewritten:\n%s", updated)
	}

	if err := os.WriteFile(filepath.Join(root, "src", "demo.go"), []byte("package demo\n\nfunc Demo() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	next, err := SnapshotCardBaseline(root, cardPath)
	if err != nil {
		t.Fatal(err)
	}
	if next == digest {
		t.Fatalf("digest must change after a touched file changes")
	}
}

func TestReplaceBaselineLineInsertsWhenMissing(t *testing.T) {
	got := replaceBaselineLine("# Title\n\n## Goal\nx\n", "worktree:abc")
	if !strings.Contains(got, "# Title\nBaseline: worktree:abc") {
		t.Fatalf("missing baseline not inserted:\n%s", got)
	}
}
