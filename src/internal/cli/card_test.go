package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"speckeep/src/internal/archivepath"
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
	if err := os.WriteFile(filepath.Join(specDir, "do.md"), []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(do.md) returned error: %v", err)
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
	if !strings.Contains(stdout, "reply:    archive") {
		t.Fatalf("completed card should offer the archive reply hint, got:\n%s", stdout)
	}

	if _, stderr, err := executeRoot(t, "archive", "demo", root, "--status", "completed"); err != nil {
		t.Fatalf("archive card returned error: %v\nstderr: %s", err, stderr)
	}
	if snapshots, err := archivepath.FindSnapshots(filepath.Join(root, "specs", "archived"), "demo"); err != nil || len(snapshots) != 1 {
		t.Fatalf("expected card archive snapshot, snapshots=%v err=%v", snapshots, err)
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

func TestCheckBlocksWithoutConstitution(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeCardFeature(t, root, "demo", completedCard)
	if err := os.Remove(filepath.Join(root, "CONSTITUTION.md")); err != nil {
		t.Fatalf("remove constitution: %v", err)
	}

	stdout, _, err := executeRoot(t, "check", "demo", root)
	if err == nil {
		t.Fatalf("expected check to block without a constitution, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "constitution") || !strings.Contains(stdout, "/spk-constitution") {
		t.Fatalf("expected a constitution finding, got:\n%s", stdout)
	}
}

func TestArchiveBlocksWithoutConstitution(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeCardFeature(t, root, "demo", completedCard)
	if err := os.Remove(filepath.Join(root, "CONSTITUTION.md")); err != nil {
		t.Fatalf("remove constitution: %v", err)
	}

	_, stderr, err := executeRoot(t, "archive", "demo", root, "--status", "completed")
	if err == nil {
		t.Fatal("expected archive to block without a constitution")
	}
	if !strings.Contains(stderr, "constitution") {
		t.Fatalf("expected a constitution error, got: %s", stderr)
	}
}

func TestGuardBlocksWithoutConstitution(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	if err := os.Remove(filepath.Join(root, "CONSTITUTION.md")); err != nil {
		t.Fatalf("remove constitution: %v", err)
	}

	stdout, _, err := executeRoot(t, "guard", root)
	if err == nil {
		t.Fatalf("expected guard to block without a constitution, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "constitution") || !strings.Contains(stdout, "/spk-constitution") {
		t.Fatalf("expected a constitution finding, got:\n%s", stdout)
	}
}

func TestCheckCardJSONOffersCloseActions(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeCardFeature(t, root, "demo", completedCard)

	stdout, _, err := executeRoot(t, "check", "demo", root, "--json")
	if err != nil {
		t.Fatalf("check --json returned error: %v", err)
	}
	var payload struct {
		NextAction string `json:"next_action"`
		AltAction  string `json:"alt_action"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("decode check json: %v\n%s", err, stdout)
	}
	if payload.NextAction != "archive" {
		t.Fatalf("next_action = %q, want archive\n%s", payload.NextAction, stdout)
	}
	if payload.AltAction != "" && payload.AltAction != "finish" {
		t.Fatalf("alt_action = %q, want empty or finish", payload.AltAction)
	}
}

func TestActionForCommandMapsCloseIntents(t *testing.T) {
	cases := map[string]string{
		"speckeep archive demo .":  "archive",
		"speckeep finish demo .":   "finish",
		"/spk-do demo":             "do",
		"/spk-package demo":        "package",
		"/spk-audit evidence demo": "audit",
		"/spk-constitution":        "constitution",
	}
	for command, want := range cases {
		if got := actionForCommand(command); got != want {
			t.Errorf("actionForCommand(%q) = %q, want %q", command, got, want)
		}
	}
}

func TestBaselineSilencesStaleEvidenceUntilTouchedFileChanges(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeCardFeature(t, root, "demo", completedCard)

	if _, stderr, err := executeRoot(t, "baseline", "demo", root); err != nil {
		t.Fatalf("baseline returned error: %v\nstderr: %s", err, stderr)
	}
	card, err := os.ReadFile(filepath.Join(root, "specs", "active", "demo", "do.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(card), "Baseline: worktree:") {
		t.Fatalf("card baseline not recorded:\n%s", card)
	}

	stdout, _, err := executeRoot(t, "check", "demo", root)
	if err != nil {
		t.Fatalf("check returned error: %v", err)
	}
	if strings.Contains(stdout, "worktree baseline") {
		t.Fatalf("fresh baseline must not report stale evidence:\n%s", stdout)
	}

	if err := os.WriteFile(filepath.Join(root, "demo.go"), []byte("package demo\n\nfunc Demo() string { return \"changed\" }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout, _, err = executeRoot(t, "check", "demo", root)
	if err != nil {
		t.Fatalf("check returned error: %v", err)
	}
	if !strings.Contains(stdout, "worktree baseline") {
		t.Fatalf("changed touched file must report stale evidence:\n%s", stdout)
	}

	if _, stderr, err := executeRoot(t, "baseline", "demo", root); err != nil {
		t.Fatalf("baseline rerun returned error: %v\nstderr: %s", err, stderr)
	}
	stdout, _, err = executeRoot(t, "check", "demo", root)
	if err != nil {
		t.Fatalf("check returned error: %v", err)
	}
	if strings.Contains(stdout, "worktree baseline") {
		t.Fatalf("re-baselined card must not report stale evidence:\n%s", stdout)
	}
}
