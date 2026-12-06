package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"speckeep/src/internal/workflow"
)

const fixCard = `# Fix me

Status: in-progress
Mode: card
Context: .speckeep/constitution.summary.md

## Goal
Let a user export a CSV.
Out: XLSX.

## Acceptance Criteria
- AC-001 Given rows When export Then a CSV downloads.

## Scope
- In: server/report_export/
- Out: server/report_filters/

## Tasks
- [ ] T1.1 Do it — Touches: server/report_export/handler.go, REPOSITORY_MAP.md

## Acceptance Coverage
- AC-001 -> T1.1
`

func writeFixFeature(t *testing.T, root, slug string) {
	t.Helper()
	specDir := filepath.Join(root, "specs", "active", slug)
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(specDir, "do.md"), []byte(fixCard), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "REPOSITORY_MAP.md"), []byte("# Map\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	moduleDir := filepath.Join(root, "server", "report_export")
	if err := os.MkdirAll(filepath.Join(moduleDir, "module-context", "changelog"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moduleDir, "handler.go"), []byte("package report_export\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moduleDir, "module-context", "context.md"), []byte("# Report Export\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The fragment belongs to another card, so this one still lacks history.
	fragment := "### 2026-12-06 — Something\n- Bullet.\n\nCard: another-feature\n"
	if err := os.WriteFile(filepath.Join(moduleDir, "module-context", "changelog", "2026-12-06-100000-something.md"), []byte(fragment), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFixDryRunReportsWithoutWriting(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeFixFeature(t, root, "fix-me")

	out, stderr, err := executeRoot(t, "fix", "fix-me", root, "--json")
	if err != nil {
		t.Fatalf("fix returned error: %v\nstderr: %s", err, stderr)
	}
	var report workflow.FixReport
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("decode fix: %v\n%s", err, out)
	}
	if !report.DryRun || report.Changed {
		t.Fatalf("dry-run must not change anything: %+v", report)
	}
	if !hasFixCode(report.Auto, "scope_missing_paths") {
		t.Fatalf("scope drift not reported: %+v", report.Auto)
	}
	if !hasFixCode(report.Auto, "baseline_missing") {
		t.Fatalf("missing baseline not reported: %+v", report.Auto)
	}
	if !hasFixCode(report.Manual, "history_missing") {
		t.Fatalf("missing history not reported: %+v", report.Manual)
	}

	card, err := os.ReadFile(filepath.Join(root, "specs", "active", "fix-me", "do.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(card), "Baseline:") {
		t.Fatalf("dry-run wrote a baseline:\n%s", card)
	}
}

func TestFixApplyRepairsScopeAndBaseline(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeFixFeature(t, root, "fix-me")

	out, stderr, err := executeRoot(t, "fix", "fix-me", root, "--apply", "--json")
	if err != nil {
		t.Fatalf("fix --apply returned error: %v\nstderr: %s", err, stderr)
	}
	var report workflow.FixReport
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("decode fix: %v\n%s", err, out)
	}
	if !report.Changed {
		t.Fatalf("apply reported no change: %+v", report)
	}

	cardPath := filepath.Join(root, "specs", "active", "fix-me", "do.md")
	card, err := os.ReadFile(cardPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(card), "Baseline: worktree:") {
		t.Fatalf("baseline not recorded:\n%s", card)
	}
	if !strings.Contains(string(card), "- In: server/report_export/, REPOSITORY_MAP.md") {
		t.Fatalf("scope not widened:\n%s", card)
	}
	if strings.Count(string(card), "REPOSITORY_MAP.md") != 2 {
		t.Fatalf("scope fix duplicated the path:\n%s", card)
	}

	checkOut, _, err := executeRoot(t, "check", "fix-me", root)
	if err != nil {
		t.Fatalf("check after fix returned error: %v", err)
	}
	if strings.Contains(checkOut, "touches_outside_scope") {
		t.Fatalf("scope warning survived the fix:\n%s", checkOut)
	}
}

func TestFixReportsBrokenProofWithReopen(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeFixFeature(t, root, "fix-me")
	card := strings.Replace(fixCard,
		"- [ ] T1.1 Do it — Touches: server/report_export/handler.go, REPOSITORY_MAP.md",
		"- [x] T1.1 Do it — Touches: server/report_export/handler.go\n      Proof: code server/report_export/missing.go ExportHandler", 1)
	if err := os.WriteFile(filepath.Join(root, "specs", "active", "fix-me", "do.md"), []byte(card), 0o644); err != nil {
		t.Fatal(err)
	}

	out, _, err := executeRoot(t, "fix", "fix-me", root, "--json")
	if err != nil {
		t.Fatalf("fix returned error: %v", err)
	}
	var report workflow.FixReport
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("decode fix: %v\n%s", err, out)
	}
	var found *workflow.FixAction
	for i := range report.Manual {
		if strings.HasPrefix(report.Manual[i].Code, "proof_") {
			found = &report.Manual[i]
			break
		}
	}
	if found == nil {
		t.Fatalf("broken proof not reported: %+v", report.Manual)
	}
	if found.Command != "speckeep task reopen fix-me T1.1" {
		t.Fatalf("unexpected fix command: %q", found.Command)
	}
}

func hasFixCode(actions []workflow.FixAction, code string) bool {
	for _, action := range actions {
		if action.Code == code {
			return true
		}
	}
	return false
}
