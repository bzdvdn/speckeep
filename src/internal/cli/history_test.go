package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDroppedLinesFeedTheArchiveSummary(t *testing.T) {
	card := "# Card\n\n## Tasks\n- [ ] T1.1 One\n\n## Dropped\n- T1.4 Cover the empty state — dropped: covered by T1.1\n"
	dropped := droppedLines(card)
	if len(dropped) != 1 || !strings.Contains(dropped[0], "covered by T1.1") {
		t.Fatalf("unexpected dropped lines: %#v", dropped)
	}
}

func TestLogGroupsFragmentsByCard(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	moduleHistory := filepath.Join(root, "server", "export", ".agent", "changelog")
	projectHistory := filepath.Join(root, ".speckeep", "changelog")
	for _, dir := range []string{moduleHistory, projectHistory} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(dir, name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(moduleHistory, "2026-12-06-120000-multi.md", "### 2026-12-06 — Module part\n- A.\n\nCard: multi\n")
	write(projectHistory, "2026-12-06-120000-multi.md", "### 2026-12-06 — Project part\n- B.\n\nCard: multi\n")
	write(projectHistory, "2026-12-05-100000-single.md", "### 2026-12-05 — Single change\n- C.\n\nCard: single\n")

	out, stderr, err := executeRoot(t, "log", root)
	if err != nil {
		t.Fatalf("log returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(out, "2 fragments (") || !strings.Contains(out, "server/export") || !strings.Contains(out, "root") {
		t.Fatalf("fragments of one card were not grouped:\n%s", out)
	}
	grouped := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "multi") {
			grouped++
		}
	}
	if grouped != 1 {
		t.Fatalf("expected one line for the multi-owner card, got %d:\n%s", grouped, out)
	}

	verbose, _, err := executeRoot(t, "log", root, "--verbose")
	if err != nil {
		t.Fatalf("log --verbose returned error: %v", err)
	}
	for _, want := range []string{"server/export/.agent/changelog", ".speckeep/changelog"} {
		if !strings.Contains(verbose, want) {
			t.Fatalf("verbose log missing %q:\n%s", want, verbose)
		}
	}

	jsonOut, _, err := executeRoot(t, "log", root, "--json")
	if err != nil {
		t.Fatalf("log --json returned error: %v", err)
	}
	var entries []struct {
		Card string `json:"card"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &entries); err != nil {
		t.Fatalf("decode log: %v\n%s", err, jsonOut)
	}
	if len(entries) != 3 {
		t.Fatalf("JSON must stay flat: got %d entries", len(entries))
	}
}

func TestArchivePrintsModuleHistoryHints(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	specDir := filepath.Join(root, "specs", "active", "hinted")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatal(err)
	}
	card := `# Hinted

Status: in-progress
Mode: card
Context: .speckeep/constitution.summary.md

## Goal
Ship it.
Out: nothing.

## Acceptance Criteria
- AC-001 Given a When b Then c.

## Scope
- In: server/export/
- Out: none.

## Tasks
- [x] T1.1 Ship — Touches: server/export/handler.go
      Proof: code server/export/handler.go Handler
- [x] T1.2 Cover it — Touches: server/export/handler.go
      Proof: code server/export/handler.go Handler

## Acceptance Coverage
- AC-001 -> T1.1, T1.2
`
	if err := os.WriteFile(filepath.Join(specDir, "do.md"), []byte(card), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "server", "export"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "server", "export", "handler.go"), []byte("package export\n\nfunc Handler() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "server", "export", ".agent"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "server", "export", ".agent", "context.md"), []byte("# Export\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".speckeep", "constitution.md"), []byte("# Constitution\n\nMUST ship.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, stderr, err := executeRoot(t, "archive", "hinted", root, "--status", "completed")
	if err != nil {
		t.Fatalf("archive returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(out, "no .agent/changelog fragment for this close — run /spk-module-changes hinted") {
		t.Fatalf("archive must hint the missing module history:\n%s", out)
	}
}
