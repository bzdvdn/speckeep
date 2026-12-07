package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const orientCard = `# Export report as CSV

Status: in-progress
Mode: card
Context: .speckeep/constitution.summary.md, REPOSITORY_MAP.md, server/report_export/module-context/context.md

## Goal
Let a user export the current filtered report view as CSV.
Out: XLSX export.

## Acceptance Criteria
- AC-001 Given rows When export Then a CSV downloads.

## Scope
- In: server/report_export/, tests/report_export/
- Out: server/report_filters/

## Tasks
- [x] T1.1 Serialize rows — Touches: server/report_export/handler.go
      Proof: code server/report_export/handler.go ExportHandler
- [ ] T1.2 Cover the empty state — Touches: tests/report_export/

## Acceptance Coverage
- AC-001 -> T1.1, T1.2
`

func writeOrientFeature(t *testing.T, root, slug string, withModule bool) {
	t.Helper()
	specDir := filepath.Join(root, "specs", "active", slug)
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(specDir, "do.md"), []byte(orientCard), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "tests", "report_export"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "REPOSITORY_MAP.md"), []byte("# Map\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !withModule {
		return
	}
	moduleDir := filepath.Join(root, "server", "report_export")
	if err := os.MkdirAll(filepath.Join(moduleDir, "module-context", "changelog"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moduleDir, "handler.go"), []byte("package report_export\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	contextBody := "# Report Export\n\n## Verify\n- go test ./server/report_export/...\n"
	if err := os.WriteFile(filepath.Join(moduleDir, "module-context", "context.md"), []byte(contextBody), 0o644); err != nil {
		t.Fatal(err)
	}
	fragment := "### 2026-12-06 — CSV export\n- Toolbar requests a CSV.\n\nCard: " + slug + "\n"
	if err := os.WriteFile(filepath.Join(moduleDir, "module-context", "changelog", "2026-12-06-140409-csv-export.md"), []byte(fragment), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTaskCloseAndListRoundTrip(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)

	stdout, stderr, err := executeRoot(t, "task", "close", "export-report", "T1.2", root, "--proof", "chore REPOSITORY_MAP.md")
	if err != nil {
		t.Fatalf("task close returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "closed T1.2") {
		t.Fatalf("unexpected close output: %s", stdout)
	}

	card, err := os.ReadFile(filepath.Join(root, "specs", "active", "export-report", "do.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(card), "- [x] T1.2 Cover the empty state") {
		t.Fatalf("task not closed:\n%s", card)
	}
	if !strings.Contains(string(card), "Proof: chore REPOSITORY_MAP.md") {
		t.Fatalf("proof not written:\n%s", card)
	}
	if strings.Count(string(card), "- [x]") != 2 {
		t.Fatalf("close touched another task:\n%s", card)
	}

	listing, _, err := executeRoot(t, "task", "list", "export-report", root, "--json")
	if err != nil {
		t.Fatalf("task list returned error: %v", err)
	}
	var parsed []struct {
		ID   string `json:"id"`
		Done bool   `json:"done"`
	}
	if err := json.Unmarshal([]byte(listing), &parsed); err != nil {
		t.Fatalf("decode task list: %v\n%s", err, listing)
	}
	if len(parsed) != 2 || !parsed[1].Done {
		t.Fatalf("unexpected task list: %+v", parsed)
	}
}

func TestTaskCloseRejectsUnprovableTask(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)

	_, _, err := executeRoot(t, "task", "close", "export-report", "T1.2", root, "--proof", "command exit=1 false")
	if err == nil {
		t.Fatal("non-zero exit proof must be rejected")
	}
	_, _, err = executeRoot(t, "task", "close", "export-report", "T1.2", root, "--proof", "code server/report_export/missing.go Handler")
	if err == nil {
		t.Fatal("proof with a missing path must be rejected")
	}
}

func TestTaskAddContinuesThePhase(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)

	stdout, stderr, err := executeRoot(t, "task", "add", "export-report", "Refresh the map", root,
		"--touches", "REPOSITORY_MAP.md", "--proof", "doc REPOSITORY_MAP.md")
	if err != nil {
		t.Fatalf("task add returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "T1.3") {
		t.Fatalf("expected T1.3, got: %s", stdout)
	}
	if !strings.Contains(stdout, "outside Scope In:") {
		t.Fatalf("out-of-scope Touches must warn at write time: %s", stdout)
	}

	packet, _, err := executeRoot(t, "task", "add", "export-report", "Another map edit", root,
		"--touches", "REPOSITORY_MAP.md", "--json", "--dry-run")
	if err != nil {
		t.Fatalf("task add --json returned error: %v", err)
	}
	var decoded struct {
		Warnings []string `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(packet), &decoded); err != nil {
		t.Fatalf("decode task add: %v\n%s", err, packet)
	}
	if len(decoded.Warnings) != 1 || decoded.Warnings[0] != "REPOSITORY_MAP.md" {
		t.Fatalf("unexpected warnings: %+v", decoded.Warnings)
	}
}

func TestResumePointsAtTheFirstOpenTask(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)

	packetOut, stderr, err := executeRoot(t, "resume", "export-report", root, "--json")
	if err != nil {
		t.Fatalf("resume returned error: %v\nstderr: %s", err, stderr)
	}
	var packet struct {
		Slug string `json:"slug"`
		Open int    `json:"open"`
		Next struct {
			ID      string   `json:"id"`
			Touches []string `json:"touches"`
		} `json:"next"`
		Checks []string `json:"checks"`
	}
	if err := json.Unmarshal([]byte(packetOut), &packet); err != nil {
		t.Fatalf("decode resume: %v\n%s", err, packetOut)
	}
	if packet.Slug != "export-report" || packet.Open != 1 || packet.Next.ID != "T1.2" {
		t.Fatalf("unexpected resume packet: %+v", packet)
	}
	if len(packet.Next.Touches) != 1 || packet.Next.Touches[0] != "tests/report_export/" {
		t.Fatalf("next task touches: %+v", packet.Next.Touches)
	}
	if !containsString(packet.Checks, "go test ./server/report_export/...") {
		t.Fatalf("module Verify command missing from checks: %+v", packet.Checks)
	}

	text, _, err := executeRoot(t, "resume", "export-report", root)
	if err != nil {
		t.Fatalf("resume text returned error: %v", err)
	}
	if !strings.Contains(text, "next: T1.2") {
		t.Fatalf("text resume missing next task:\n%s", text)
	}
}

func TestWhereExplainsAPath(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)

	// Windows separators must resolve to the same module.
	out, stderr, err := executeRoot(t, "where", `server\report_export\handler.go`, root, "--json")
	if err != nil {
		t.Fatalf("where returned error: %v\nstderr: %s", err, stderr)
	}
	var packet wherePacket
	if err := json.Unmarshal([]byte(out), &packet); err != nil {
		t.Fatalf("decode where: %v\n%s", err, out)
	}
	if packet.Module != "server/report_export" || packet.Context != "server/report_export/module-context/context.md" {
		t.Fatalf("unexpected module resolution: %+v", packet)
	}
	if len(packet.History) != 1 {
		t.Fatalf("expected one history fragment, got %+v", packet.History)
	}
	if len(packet.Active) != 1 || packet.Active[0].Slug != "export-report" {
		t.Fatalf("expected the active owner, got %+v", packet.Active)
	}
	if !containsString(packet.Active[0].Tasks, "T1.1") {
		t.Fatalf("expected T1.1 among owners, got %+v", packet.Active[0].Tasks)
	}

	// A directory query must still list the features touching files inside it.
	dirOut, _, err := executeRoot(t, "where", "server/report_export", root, "--json")
	if err != nil {
		t.Fatalf("where dir returned error: %v", err)
	}
	var dirPacket wherePacket
	if err := json.Unmarshal([]byte(dirOut), &dirPacket); err != nil {
		t.Fatalf("decode where dir: %v\n%s", err, dirOut)
	}
	if len(dirPacket.Active) != 1 || dirPacket.Active[0].Slug != "export-report" {
		t.Fatalf("directory query lost its owners: %+v", dirPacket.Active)
	}
}

func TestChecksMergesSourcesAndRunsPlainCommands(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)
	overrideVerify(t, root, "server/report_export", "go version")

	out, stderr, err := executeRoot(t, "checks", "export-report", root, "--json", "--run")
	if err != nil {
		t.Fatalf("checks --run returned error: %v\nstderr: %s", err, stderr)
	}
	var packet checksPacket
	if err := json.Unmarshal([]byte(out), &packet); err != nil {
		t.Fatalf("decode checks: %v\n%s", err, out)
	}
	if !containsString(packet.Checks, "go version") {
		t.Fatalf("module Verify command missing: %+v", packet.Checks)
	}
	if packet.Failed {
		t.Fatalf("checks reported failure: %+v", packet.Results)
	}
}

func TestRunCheckSkipsShellSyntax(t *testing.T) {
	result := runCheck(context.Background(), t.TempDir(), "go test ./... | tee out.txt", checkRunOptions{}, 1)
	if !result.Skipped || result.Failed {
		t.Fatalf("shell-dependent command must be skipped, got %+v", result)
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

// overrideVerify rewrites a module's Verify section so a test can run a
// command that exists on every platform.
func overrideVerify(t *testing.T, root, modulePath, command string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(modulePath), "module-context", "context.md")
	body := "# Module\n\n## Verify\n- " + command + "\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A manual proof must name a real artifact; otherwise trace reads the rest of
// the sentence ("clicked") as a path.
func TestManualProofResolvesToAFileInTrace(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "manual-check.md"), []byte("# check\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, stderr, err := executeRoot(t, "task", "close", "export-report", "T1.2", root,
		"--proof", "manual docs/manual-check.md clicked in Safari"); err != nil {
		t.Fatalf("manual proof with a path must be accepted: %v\nstderr: %s", err, stderr)
	}

	out, stderr, err := executeRoot(t, "trace", "export-report", root, "--files")
	if err != nil {
		t.Fatalf("trace returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(out, "docs/manual-check.md") {
		t.Fatalf("trace lost the manual artifact:\n%s", out)
	}
	if strings.Contains(out, "clicked") {
		t.Fatalf("trace read the note as a path:\n%s", out)
	}
}

func TestTaskFileResolvesPackageTasks(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	specDir := filepath.Join(root, "specs", "active", "pkg")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatal(err)
	}
	tasks := "# Tasks\n\n## Tasks\n- [ ] T1.1 Ship it — Touches: server/export/\n\n## Acceptance Coverage\n- AC-001 -> T1.1\n"
	if err := os.WriteFile(filepath.Join(specDir, "tasks.md"), []byte(tasks), 0o644); err != nil {
		t.Fatal(err)
	}
	path, err := taskFile(context.Background(), root, "pkg")
	if err != nil {
		t.Fatalf("taskFile returned error: %v", err)
	}
	if filepath.Base(path) != "tasks.md" {
		t.Fatalf("unexpected task file: %s", path)
	}

	out, _, err := executeRoot(t, "resume", "pkg", root, "--json")
	if err != nil {
		t.Fatalf("resume returned error: %v", err)
	}
	var packet struct {
		Open int `json:"open"`
		Next struct {
			ID string `json:"id"`
		} `json:"next"`
	}
	if err := json.Unmarshal([]byte(out), &packet); err != nil {
		t.Fatalf("decode resume: %v\n%s", err, out)
	}
	if packet.Open != 1 || packet.Next.ID != "T1.1" {
		t.Fatalf("package tasks not picked up by resume: %+v", packet)
	}
}

func TestChecksLogWritesReproducibleArtifacts(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)
	overrideVerify(t, root, "server/report_export", "go version")

	out, stderr, err := executeRoot(t, "checks", "export-report", root, "--run", "--log", "proof", "--json")
	if err != nil {
		t.Fatalf("checks --run --log returned error: %v\nstderr: %s", err, stderr)
	}
	var packet checksPacket
	if err := json.Unmarshal([]byte(out), &packet); err != nil {
		t.Fatalf("decode checks: %v\n%s", err, out)
	}
	if len(packet.Results) != 1 || packet.Results[0].Log == "" {
		t.Fatalf("result must name its log: %+v", packet.Results)
	}
	dir := filepath.Join(root, filepath.FromSlash(packet.Results[0].Log))
	for _, name := range []string{"command.txt", "stdout.log", "stderr.log", "exit.txt", "meta.json"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("missing %s in %s: %v", name, dir, err)
		}
	}
	command, _ := os.ReadFile(filepath.Join(dir, "command.txt"))
	if strings.TrimSpace(string(command)) != "go version" {
		t.Fatalf("unexpected command log: %s", command)
	}
	exit, _ := os.ReadFile(filepath.Join(dir, "exit.txt"))
	if strings.TrimSpace(string(exit)) != "0" {
		t.Fatalf("unexpected exit log: %s", exit)
	}
}
