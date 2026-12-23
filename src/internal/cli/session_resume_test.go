package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const twoModuleCard = `# Export filtered rows

Status: in-progress
Mode: card
Context: REPOSITORY_MAP.md
Baseline: HEAD

## Goal
Export filtered rows as CSV.
Out: scheduled exports.

## Acceptance Criteria
- AC-001 Given rows When export Then a CSV downloads.
- AC-002 Given an empty report When export Then an empty CSV downloads.

## Scope
- In: server/alpha/, server/beta/
- Out: scheduled exports.

## Tasks
- [ ] T1.1 Wire both modules — Touches: server/alpha/a.go, server/beta/b.go
      Proof: command exit=0 go test ./server/...

## Acceptance Coverage
- AC-001 -> T1.1
`

func writeTwoModuleFeature(t *testing.T, root string) {
	t.Helper()
	writeCardFeature(t, root, "export-report", twoModuleCard)
	for _, name := range []string{"alpha", "beta"} {
		dir := filepath.Join(root, "server", name)
		if err := os.MkdirAll(filepath.Join(dir, "module-context", "changelog"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".go"), []byte("package "+name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		contextBody := "# " + name + "\n\n## Verify\n- go test ./server/" + name + "/...\n"
		if err := os.WriteFile(filepath.Join(dir, "module-context", "context.md"), []byte(contextBody), 0o644); err != nil {
			t.Fatal(err)
		}
		fragment := "### 2026-12-06 — change\n- Something changed.\n\nCard: export-report\n"
		if err := os.WriteFile(filepath.Join(dir, "module-context", "changelog", "2026-12-06-140409-"+name+".md"), []byte(fragment), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestResumeIncludesBriefAndAllModuleContexts(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeTwoModuleFeature(t, root)

	out, stderr, err := executeRoot(t, "resume", "export-report", root, "--json")
	if err != nil {
		t.Fatalf("resume --json returned error: %v\nstderr: %s", err, stderr)
	}
	var packet struct {
		Goal       string   `json:"goal"`
		Out        string   `json:"out"`
		Acceptance []string `json:"acceptance"`
		Context    string   `json:"context"`
		Contexts   []string `json:"contexts"`
		Histories  []string `json:"histories"`
		Checks     []string `json:"checks"`
		Next       struct {
			ID    string `json:"id"`
			Proof string `json:"proof"`
		} `json:"next"`
	}
	if err := json.Unmarshal([]byte(out), &packet); err != nil {
		t.Fatalf("decode resume: %v\n%s", err, out)
	}
	if packet.Goal != "Export filtered rows as CSV." {
		t.Fatalf("goal = %q", packet.Goal)
	}
	if packet.Out != "scheduled exports." {
		t.Fatalf("out = %q", packet.Out)
	}
	if len(packet.Acceptance) != 1 || !strings.Contains(packet.Acceptance[0], "AC-001") {
		t.Fatalf("acceptance = %+v", packet.Acceptance)
	}
	if packet.Next.ID != "T1.1" || !strings.Contains(packet.Next.Proof, "exit=0") {
		t.Fatalf("next task = %+v", packet.Next)
	}
	if len(packet.Contexts) != 2 || len(packet.Histories) != 2 {
		t.Fatalf("expected both modules, got contexts=%+v histories=%+v", packet.Contexts, packet.Histories)
	}
	if packet.Context == "" || len(packet.Checks) < 2 {
		t.Fatalf("missing context/checks: %+v checks=%+v", packet.Context, packet.Checks)
	}

	text, _, err := executeRoot(t, "resume", "export-report", root)
	if err != nil {
		t.Fatalf("resume text returned error: %v", err)
	}
	for _, want := range []string{"goal: Export filtered rows", "out: scheduled exports.", "acceptance: AC-001", "proof-plan: command exit=0", "context:"} {
		if !strings.Contains(text, want) {
			t.Fatalf("text resume missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "acceptance:") && strings.Contains(text, "acceptance: AC-002") {
		t.Fatalf("text resume leaked an AC not mapped to the next task:\n%s", text)
	}
	var acceptanceLine string
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "acceptance:") {
			acceptanceLine = line
		}
	}
	if !strings.Contains(acceptanceLine, "AC-001") || strings.Contains(acceptanceLine, "AC-002") {
		t.Fatalf("unexpected acceptance line: %q", acceptanceLine)
	}
}

func TestResumePackageReadsAcceptanceFromSpec(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	specDir := filepath.Join(root, "specs", "active", "pkg")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatal(err)
	}
	spec := "# Catalog\n\n## Goal\nShip item creation.\n\n## Acceptance Criteria\n- AC-001 Given a valid item When posted Then 201.\n- AC-002 Given a duplicate When posted Then 409.\n"
	if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	tasks := "# Tasks\n\n## Tasks\n- [ ] T1.1 Add create — Touches: server/catalog/\n\n## Acceptance Coverage\n- AC-001 -> T1.1\n"
	if err := os.WriteFile(filepath.Join(specDir, "tasks.md"), []byte(tasks), 0o644); err != nil {
		t.Fatal(err)
	}

	out, _, err := executeRoot(t, "resume", "pkg", root, "--json")
	if err != nil {
		t.Fatalf("resume package returned error: %v", err)
	}
	var packet struct {
		Goal       string   `json:"goal"`
		Acceptance []string `json:"acceptance"`
		Next       struct {
			ID string `json:"id"`
		} `json:"next"`
	}
	if err := json.Unmarshal([]byte(out), &packet); err != nil {
		t.Fatalf("decode resume: %v\n%s", err, out)
	}
	if packet.Next.ID != "T1.1" || packet.Goal != "Ship item creation." {
		t.Fatalf("unexpected package brief: %+v", packet)
	}
	if len(packet.Acceptance) != 1 || !strings.Contains(packet.Acceptance[0], "AC-001") {
		t.Fatalf("acceptance = %+v", packet.Acceptance)
	}
}

func TestContextSessionBudgetAndCheck(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)

	out, stderr, err := executeRoot(t, "context", "export-report", root, "--session", "--json")
	if err != nil {
		t.Fatalf("context --session returned error: %v\nstderr: %s", err, stderr)
	}
	var budget sessionBudget
	if err := json.Unmarshal([]byte(out), &budget); err != nil {
		t.Fatalf("decode session budget: %v\n%s", err, out)
	}
	if budget.TotalTokens <= 0 || budget.OverBudget {
		t.Fatalf("unexpected session budget: %+v", budget)
	}
	names := map[string]bool{}
	for _, entry := range budget.Entries {
		names[entry.Name] = true
	}
	for _, want := range []string{"always-on (AGENTS.md block)", "lane prompt (prompts/do.md)", "module context (server/report_export)", "feature card (do.md)"} {
		if !names[want] {
			t.Fatalf("session budget missing entry %q: %+v", want, budget.Entries)
		}
	}

	text, _, err := executeRoot(t, "context", "export-report", root, "--session")
	if err != nil {
		t.Fatalf("context --session text returned error: %v", err)
	}
	if !strings.Contains(text, "Total session context:") {
		t.Fatalf("missing total line:\n%s", text)
	}

	_, _, err = executeRoot(t, "context", "export-report", root, "--session", "--check", "--max-tokens", "10")
	if err == nil {
		t.Fatal("context --session --check must fail over budget")
	}
	if !strings.Contains(err.Error(), "exceeds limit") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestContextProjectReportsStartupPack(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)

	out, _, err := executeRoot(t, "context", "--project", root)
	if err != nil {
		t.Fatalf("context --project returned error: %v", err)
	}
	for _, want := range []string{"Startup pack", "card (/spk-do)", "package (/spk-package)", "audit (/spk-audit)"} {
		if !strings.Contains(out, want) {
			t.Fatalf("context --project missing %q:\n%s", want, out)
		}
	}

	jsonOut, _, err := executeRoot(t, "context", "--project", root, "--json")
	if err != nil {
		t.Fatalf("context --project --json returned error: %v", err)
	}
	var payload projectBudget
	if err := json.Unmarshal([]byte(jsonOut), &payload); err != nil {
		t.Fatalf("decode project budget: %v\n%s", err, jsonOut)
	}
	if len(payload.Startup) != 3 {
		t.Fatalf("startup lanes = %+v", payload.Startup)
	}
	for _, lane := range payload.Startup {
		if lane.Bytes <= 0 || lane.Tokens <= 0 {
			t.Fatalf("empty startup lane: %+v", lane)
		}
	}
}
