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
	moduleHistory := filepath.Join(root, "server", "export", "module-context", "changelog")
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
	for _, want := range []string{"server/export/module-context/changelog", ".speckeep/changelog"} {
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
	if err := os.MkdirAll(filepath.Join(root, "server", "export", "module-context"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "server", "export", "module-context", "context.md"), []byte("# Export\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".speckeep", "constitution.md"), []byte("# Constitution\n\nMUST ship.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, stderr, err := executeRoot(t, "archive", "hinted", root, "--status", "completed")
	if err != nil {
		t.Fatalf("archive returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(out, "no module-context/changelog fragment for this close — run /spk-module-changes hinted") {
		t.Fatalf("archive must hint the missing module history:\n%s", out)
	}
}

func TestMigrateArchiveLayout(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	legacy := filepath.Join(root, "specs", "archived", "demo", "2026-01-02")
	if err := os.MkdirAll(legacy, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "summary.md"), []byte("# Summary\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	dry, _, err := executeRoot(t, "migrate", root, "--archive-layout", "--dry-run", "--json")
	if err != nil {
		t.Fatalf("migrate dry-run returned error: %v", err)
	}
	if !strings.Contains(dry, "\"changed\": true") || !strings.Contains(dry, "demo/2026-01-02") {
		t.Fatalf("unexpected dry-run payload: %s", dry)
	}
	if _, err := os.Stat(legacy); err != nil {
		t.Fatalf("dry-run moved the snapshot: %v", err)
	}

	out, stderr, err := executeRoot(t, "migrate", root, "--archive-layout")
	if err != nil {
		t.Fatalf("migrate returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(out, "move: demo/2026-01-02 -> 2026-01-02/demo") {
		t.Fatalf("unexpected migrate output: %s", out)
	}
	if _, err := os.Stat(filepath.Join(root, "specs", "archived", "2026-01-02", "demo", "summary.md")); err != nil {
		t.Fatalf("snapshot not moved: %v", err)
	}

	doctorOut, _, err := executeRoot(t, "doctor", root)
	if err != nil {
		t.Fatalf("doctor returned error: %v", err)
	}
	if strings.Contains(doctorOut, "legacy <slug>/<date>") {
		t.Fatalf("doctor still reports the legacy layout:\n%s", doctorOut)
	}
}

func TestMigrateModuleLayout(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	legacy := filepath.Join(root, "server", "export", ".agent")
	if err := os.MkdirAll(filepath.Join(legacy, "changelog"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "context.md"), []byte("# Export\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "changelog", "2026-12-06-120000-ship.md"), []byte("### Ship\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	dry, _, err := executeRoot(t, "migrate", root, "--module-layout", "--dry-run", "--json")
	if err != nil {
		t.Fatalf("migrate dry-run returned error: %v", err)
	}
	if !strings.Contains(dry, "\"changed\": true") || !strings.Contains(dry, "server/export/module-context") {
		t.Fatalf("unexpected dry-run payload: %s", dry)
	}

	out, stderr, err := executeRoot(t, "migrate", root, "--module-layout")
	if err != nil {
		t.Fatalf("migrate returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(out, "move: server/export/.agent -> server/export/module-context") {
		t.Fatalf("unexpected migrate output: %s", out)
	}
	if _, err := os.Stat(filepath.Join(root, "server", "export", "module-context", "changelog", "2026-12-06-120000-ship.md")); err != nil {
		t.Fatalf("history not moved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "server", "export", ".agent")); !os.IsNotExist(err) {
		t.Fatalf("legacy dir still exists, err=%v", err)
	}

	doctorOut, _, err := executeRoot(t, "doctor", root)
	if err != nil {
		t.Fatalf("doctor returned error: %v", err)
	}
	if strings.Contains(doctorOut, "legacy .agent/ bundle") {
		t.Fatalf("doctor still reports the legacy bundle:\n%s", doctorOut)
	}
}
