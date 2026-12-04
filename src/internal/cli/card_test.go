package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const completedCard = `# Demo card

Status: in-progress
Mode: card
Context: REPOSITORY_MAP.md, constitution
Baseline: HEAD

## Goal
Demo card works end to end.
Out: no other behavior.

## Acceptance Criteria
- AC-001 Given a demo card When checked Then it is archive-ready.

## Scope
- In: demo.go
- Out: other files.

## Tasks
- [x] T1.1 Implement demo — Touches: demo.go
      Proof: code demo.go Demo
- [x] T1.2 Verify demo — Touches: demo.go
      Proof: test demo.go Demo

## Acceptance Coverage
- AC-001 -> T1.1, T1.2
`

func writeCardFeature(t *testing.T, root, slug, content string) {
	t.Helper()
	specDir := ensureSpecDir(t, root, slug)
	if err := os.WriteFile(filepath.Join(specDir, "task.md"), []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(task.md) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "demo.go"), []byte("package demo\n\nfunc Demo() string { return \"ok\" }\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(demo.go) returned error: %v", err)
	}
}

func TestCheckAndArchiveTaskCard(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeCardFeature(t, root, "demo", completedCard)

	stdout, stderr, err := executeRoot(t, "check", "demo", root)
	if err != nil {
		t.Fatalf("check card returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "phase: CARD") {
		t.Fatalf("check should report card phase, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "card:") {
		t.Fatalf("check should report the card artifact, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "verdict:  ready") {
		t.Fatalf("completed card should be ready, got:\n%s", stdout)
	}

	if _, stderr, err := executeRoot(t, "archive", "demo", root, "--status", "completed"); err != nil {
		t.Fatalf("archive card returned error: %v\nstderr: %s", err, stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "specs", "archived", "demo")); err != nil {
		t.Fatalf("expected card archive snapshot: %v", err)
	}
}

func TestCheckBlocksCardWithoutCoverage(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeCardFeature(t, root, "demo", `# Demo

## Goal
Demo.

## Acceptance Criteria
- AC-001 Given a card When checked Then coverage is required.

## Tasks
- [ ] T1.1 Implement demo — Touches: demo.go
`)
	stdout, _, err := executeRoot(t, "check", "demo", root)
	if err == nil {
		t.Fatalf("expected check to block a card without coverage, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "not covered") && !strings.Contains(stdout, "Acceptance Coverage") {
		t.Fatalf("expected a coverage finding, got:\n%s", stdout)
	}
}
