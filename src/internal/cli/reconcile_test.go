package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTaskDropCleansCoverageAndRecordsReason(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)

	out, stderr, err := executeRoot(t, "task", "drop", "export-report", "T1.2", root, "--reason", "covered by T1.1")
	if err != nil {
		t.Fatalf("task drop returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(out, "dropped T1.2") {
		t.Fatalf("unexpected output: %s", out)
	}

	card, err := os.ReadFile(filepath.Join(root, "specs", "active", "export-report", "do.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(card)
	if strings.Contains(text, "- [ ] T1.2") {
		t.Fatalf("dropped task stayed in the list:\n%s", text)
	}
	if !strings.Contains(text, "- AC-001 -> T1.1\n") {
		t.Fatalf("coverage still references the dropped task:\n%s", text)
	}
	if !strings.Contains(text, "## Dropped") || !strings.Contains(text, "dropped: covered by T1.1") {
		t.Fatalf("drop reason not recorded:\n%s", text)
	}

	// check must not report an unknown task reference after the drop.
	checkOut, _, _ := executeRoot(t, "check", "export-report", root)
	if strings.Contains(checkOut, "unknown task ID") {
		t.Fatalf("check still references the dropped task:\n%s", checkOut)
	}
}

func TestTaskDropWarnsWhenAcceptanceLosesItsTasks(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)

	// T1.1 and T1.2 are the only tasks of AC-001.
	if _, _, err := executeRoot(t, "task", "drop", "export-report", "T1.1", root, "--reason", "replaced"); err != nil {
		t.Fatalf("first drop: %v", err)
	}
	out, _, err := executeRoot(t, "task", "drop", "export-report", "T1.2", root, "--reason", "replaced too")
	if err != nil {
		t.Fatalf("second drop: %v", err)
	}
	if !strings.Contains(out, "AC-001 no longer maps to any task") {
		t.Fatalf("drop must warn about the orphaned AC: %s", out)
	}

	checkOut, _, _ := executeRoot(t, "check", "export-report", root)
	if !strings.Contains(checkOut, "maps to no task") {
		t.Fatalf("check must refuse an AC without tasks:\n%s", checkOut)
	}
}

func TestTaskDropRequiresReason(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)

	if _, _, err := executeRoot(t, "task", "drop", "export-report", "T1.2", root, "--reason", "  "); err == nil {
		t.Fatal("drop without a reason must fail")
	}
}

func TestTaskEditRewordsToWhatShipped(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)

	out, stderr, err := executeRoot(t, "task", "edit", "export-report", "T1.2", root,
		"--title", "Wire the endpoint and validate the filter", "--touches", "server/report_export/handler.go")
	if err != nil {
		t.Fatalf("task edit returned error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(out, "Wire the endpoint") {
		t.Fatalf("unexpected output: %s", out)
	}

	card, err := os.ReadFile(filepath.Join(root, "specs", "active", "export-report", "do.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(card)
	if !strings.Contains(text, "- [x] T1.1 Serialize rows") {
		t.Fatalf("edit touched another task:\n%s", text)
	}
	if !strings.Contains(text, "- [ ] T1.2 Wire the endpoint and validate the filter — Touches: server/report_export/handler.go") {
		t.Fatalf("task not reworded:\n%s", text)
	}

	packet, _, err := executeRoot(t, "task", "edit", "export-report", "T1.2", root,
		"--title", "Wire it", "--json", "--dry-run")
	if err != nil {
		t.Fatalf("task edit --json returned error: %v", err)
	}
	var decoded struct {
		Task struct {
			ID      string   `json:"id"`
			Title   string   `json:"title"`
			Touches []string `json:"touches"`
		} `json:"task"`
	}
	if err := json.Unmarshal([]byte(packet), &decoded); err != nil {
		t.Fatalf("decode edit: %v\n%s", err, packet)
	}
	if decoded.Task.ID != "T1.2" || decoded.Task.Title != "Wire it" {
		t.Fatalf("unexpected edit packet: %+v", decoded.Task)
	}
}

func TestTaskEditNeedsAChange(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeOrientFeature(t, root, "export-report", true)

	if _, _, err := executeRoot(t, "task", "edit", "export-report", "T1.2", root); err == nil {
		t.Fatal("edit without flags must fail")
	}
}
