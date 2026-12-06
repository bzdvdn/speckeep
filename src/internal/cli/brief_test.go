package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestCheckBriefSkipsPanels(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)

	out, _, err := executeRoot(t, "check", "export-report", root, "--brief")
	// A blocked feature still prints the one line; only the exit code differs.
	if err != nil && !strings.Contains(err.Error(), "exit") {
		// ExitError is expected when the constitution is absent.
		if !containsExitError(err) {
			t.Fatalf("check --brief returned error: %v", err)
		}
	}
	if strings.Contains(out, "║") {
		t.Fatalf("brief output must not draw panels:\n%s", out)
	}
	if !strings.Contains(out, "export-report") || !strings.Contains(out, "next:") {
		t.Fatalf("brief output missing slug or next command:\n%s", out)
	}
	if strings.Count(strings.TrimSpace(out), "\n") > 3 {
		t.Fatalf("brief output is too long:\n%s", out)
	}
}

func TestStatusBriefIsOneLine(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)

	out, stderr, err := executeRoot(t, "status", "export-report", root, "--brief")
	if err != nil {
		t.Fatalf("status --brief returned error: %v\nstderr: %s", err, stderr)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected one line, got %d:\n%s", len(lines), out)
	}
	for _, want := range []string{"export-report", "next:"} {
		if !strings.Contains(lines[0], want) {
			t.Fatalf("brief line missing %q: %s", want, lines[0])
		}
	}
}

func TestWhereBriefIsOneLine(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)

	out, _, err := executeRoot(t, "where", "server/report_export/handler.go", root, "--brief")
	if err != nil {
		t.Fatalf("where --brief returned error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected one line, got %d:\n%s", len(lines), out)
	}
	if !strings.Contains(lines[0], "module: server/report_export") || !strings.Contains(lines[0], "checks: 1") {
		t.Fatalf("brief line missing module or checks: %s", lines[0])
	}
}

func TestFixBriefCounts(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeFixFeature(t, root, "fix-me")

	out, _, err := executeRoot(t, "fix", "fix-me", root, "--brief")
	if err != nil {
		t.Fatalf("fix --brief returned error: %v", err)
	}
	if !strings.Contains(out, "2 auto") || !strings.Contains(out, "1 manual") {
		t.Fatalf("unexpected brief counts: %s", out)
	}
}

func TestTaskNextAndShow(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)

	out, _, err := executeRoot(t, "task", "next", "export-report", root)
	if err != nil {
		t.Fatalf("task next returned error: %v", err)
	}
	if !strings.HasPrefix(strings.TrimSpace(out), "T1.2 ") {
		t.Fatalf("task next must name the first open task: %s", out)
	}
	if strings.Contains(out, "T1.1") {
		t.Fatalf("task next leaked another task: %s", out)
	}

	packet, _, err := executeRoot(t, "task", "next", "export-report", root, "--json")
	if err != nil {
		t.Fatalf("task next --json returned error: %v", err)
	}
	var decoded struct {
		Next struct {
			ID string `json:"id"`
		} `json:"next"`
		Open int `json:"open"`
	}
	if err := json.Unmarshal([]byte(packet), &decoded); err != nil {
		t.Fatalf("decode task next: %v\n%s", err, packet)
	}
	if decoded.Next.ID != "T1.2" || decoded.Open != 1 {
		t.Fatalf("unexpected next packet: %+v", decoded)
	}

	block, _, err := executeRoot(t, "task", "show", "export-report", "T1.2", root)
	if err != nil {
		t.Fatalf("task show returned error: %v", err)
	}
	if !strings.Contains(block, "- [ ] T1.2 Cover the empty state") {
		t.Fatalf("task show lost the block:\n%s", block)
	}
	if strings.Contains(block, "T1.1") || strings.Contains(block, "Acceptance Coverage") {
		t.Fatalf("task show must print one block only:\n%s", block)
	}
}

func TestPrintChecksQuietHidesTails(t *testing.T) {
	packet := checksPacket{
		Slug:   "demo",
		Checks: []string{"go test ./..."},
		Results: []checkRunResult{{
			Command:  "go test ./...",
			ExitCode: 1,
			Failed:   true,
			Output:   "--- FAIL: TestThing\nboom",
		}},
	}
	var loud bytes.Buffer
	loudCmd := &cobra.Command{}
	loudCmd.SetOut(&loud)
	printChecks(loudCmd, packet, false)
	if !strings.Contains(loud.String(), "boom") {
		t.Fatalf("non-quiet output must keep the tail:\n%s", loud.String())
	}

	var quiet bytes.Buffer
	quietCmd := &cobra.Command{}
	quietCmd.SetOut(&quiet)
	printChecks(quietCmd, packet, true)
	if strings.Contains(quiet.String(), "boom") {
		t.Fatalf("quiet output must drop the tail:\n%s", quiet.String())
	}
	if !strings.Contains(quiet.String(), "fail  go test ./...") {
		t.Fatalf("quiet output must keep the verdict:\n%s", quiet.String())
	}
}

func containsExitError(err error) bool {
	type exitCoder interface{ ExitCode() int }
	_, ok := err.(exitCoder)
	return ok
}
