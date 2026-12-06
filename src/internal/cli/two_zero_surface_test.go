package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const cardMissingProof = `# Demo card

Status: in-progress
Mode: card
Context: REPOSITORY_MAP.md, constitution
Baseline: HEAD

## Goal
Demo card works end to end.

## Acceptance Criteria
- AC-001 Given a demo card When checked Then it is archive-ready.

## Tasks
- [x] T1.1 Do the thing — Touches: demo.go

## Acceptance Coverage
- AC-001 -> T1.1
`

func TestCheckCardProofMessageNamesCardFile(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeCardFeature(t, root, "demo", cardMissingProof)

	stdout, stderr, err := executeRoot(t, "check", "demo", root)
	if err == nil {
		t.Fatalf("check should block a closed task without Proof, stdout:\n%s", stdout)
	}
	combined := stdout + stderr
	if !strings.Contains(combined, "do.md") {
		t.Fatalf("message must name the card file, got:\n%s", combined)
	}
	if strings.Contains(combined, "line to tasks.md") {
		t.Fatalf("message must not point a card at tasks.md, got:\n%s", combined)
	}
	if strings.Contains(combined, "next:     speckeep archive") || strings.Contains(combined, "reply:") {
		t.Fatalf("a blocked check must not advertise a close intent, got:\n%s", combined)
	}
}

func TestExportKeepsArtifactPathWithRelativeRoot(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeCardFeature(t, root, "demo", completedCard)

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd returned error: %v", err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatalf("Chdir returned error: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	stdout, _, err := executeRoot(t, "export", "demo", ".")
	if err != nil {
		t.Fatalf("export returned error: %v", err)
	}
	if !strings.Contains(stdout, "do.md") {
		t.Fatalf("export must keep the artifact path, got:\n%s", stdout)
	}
	if strings.Contains(stdout, "<!-- Task Card:  -->") {
		t.Fatalf("export lost the artifact path, got:\n%s", stdout)
	}
}

func TestRiskReadsTheCardAndRecommendsItsLane(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeCardFeature(t, root, "demo", completedCard)

	stdout, _, err := executeRoot(t, "risk", "demo", root, "--json")
	if err != nil {
		t.Fatalf("risk --json returned error: %v", err)
	}

	var payload struct {
		RecommendedLane string `json:"recommended_lane"`
		Factors         []struct {
			Reason string `json:"reason"`
		} `json:"factors"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("decode risk json: %v\n%s", err, stdout)
	}
	if payload.RecommendedLane != "card" {
		t.Fatalf("recommended_lane = %q, want card\n%s", payload.RecommendedLane, stdout)
	}
	for _, factor := range payload.Factors {
		if strings.Contains(factor.Reason, "Spec not yet created") {
			t.Fatalf("card feature reported as missing a spec: %+v", payload.Factors)
		}
	}
}

func TestSchemaDescribesLanes(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)

	stdout, _, err := executeRoot(t, "schema", root)
	if err != nil {
		t.Fatalf("schema returned error: %v", err)
	}
	if !strings.Contains(stdout, "do (card)") {
		t.Fatalf("schema must show the card artifact, got:\n%s", stdout)
	}
	if strings.Contains(stdout, "inspect (optional)") {
		t.Fatalf("schema must not advertise retired phases, got:\n%s", stdout)
	}
}

func TestFeatureAndFeaturesShowTheCard(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeCardFeature(t, root, "demo", completedCard)

	featureOut, _, err := executeRoot(t, "feature", "demo", root)
	if err != nil {
		t.Fatalf("feature returned error: %v", err)
	}
	if !strings.Contains(featureOut, "card: true") {
		t.Fatalf("feature view must show the card, got:\n%s", featureOut)
	}

	featuresOut, _, err := executeRoot(t, "features", root)
	if err != nil {
		t.Fatalf("features returned error: %v", err)
	}
	if !strings.Contains(featuresOut, "card") {
		t.Fatalf("features table must include the card column, got:\n%s", featuresOut)
	}
}

func TestContextReportsCardTasksOnce(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeCardFeature(t, root, "demo", completedCard)

	stdout, _, err := executeRoot(t, "context", "demo", root)
	if err != nil {
		t.Fatalf("context returned error: %v", err)
	}
	if !strings.Contains(stdout, "Task Card") {
		t.Fatalf("context must show the card, got:\n%s", stdout)
	}
	if strings.Contains(stdout, "Tasks ") {
		t.Fatalf("context must not repeat a separate Tasks row for a card, got:\n%s", stdout)
	}
}

func TestGuardTreatsArchivedFeaturesAsClosed(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeCardFeature(t, root, "demo", completedCard)

	if _, _, err := executeRoot(t, "archive", "demo", root); err != nil {
		t.Fatalf("archive returned error: %v", err)
	}

	stdout, _, err := executeRoot(t, "guard", root)
	if err != nil {
		t.Fatalf("guard must pass once the only feature is archived, got error %v\n%s", err, stdout)
	}
	if !strings.Contains(stdout, "pass") || !strings.Contains(stdout, "no active features") {
		t.Fatalf("guard verdict should be pass with no active features, got:\n%s", stdout)
	}
}

func TestContextProjectReportsAlwaysOnFootprint(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)

	stdout, _, err := executeRoot(t, "context", "--project", root)
	if err != nil {
		t.Fatalf("context --project returned error: %v", err)
	}
	for _, want := range []string{"Always-on", "rules.md", "Total always-on", "prompts/do.md"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("context --project missing %q, got:\n%s", want, stdout)
		}
	}

	jsonOut, _, err := executeRoot(t, "context", "--project", root, "--json")
	if err != nil {
		t.Fatalf("context --project --json returned error: %v", err)
	}
	var payload struct {
		AlwaysOnTokens int `json:"always_on_tokens"`
		OnDemand       []struct {
			Name string `json:"name"`
		} `json:"on_demand"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &payload); err != nil {
		t.Fatalf("decode context project json: %v\n%s", err, jsonOut)
	}
	if payload.AlwaysOnTokens <= 0 {
		t.Fatalf("always_on_tokens = %d, want > 0", payload.AlwaysOnTokens)
	}
	foundRules := false
	for _, entry := range payload.OnDemand {
		if entry.Name == "rules.md" {
			foundRules = true
		}
	}
	if !foundRules {
		t.Fatalf("on_demand must include rules.md, got %+v", payload.OnDemand)
	}
}

func TestCheckMarksArchivedFeature(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeCardFeature(t, root, "demo", completedCard)

	if _, _, err := executeRoot(t, "archive", "demo", root); err != nil {
		t.Fatalf("archive returned error: %v", err)
	}
	stdout, _, err := executeRoot(t, "check", "demo", root)
	if err != nil {
		t.Fatalf("check returned error: %v", err)
	}
	if !strings.Contains(stdout, "already archived") {
		t.Fatalf("check must say the feature is already archived, got:\n%s", stdout)
	}
	if strings.Contains(stdout, "card looks closeable") {
		t.Fatalf("archived feature must not advertise a close, got:\n%s", stdout)
	}
}

func TestLogReadsModuleFragments(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	dir := filepath.Join(root, "server", "report_export", "module-context", "changelog")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	fragment := "### 2026-12-06 — CSV export\n- The toolbar reads the export flag.\n\nCard: export-report\n"
	if err := os.WriteFile(filepath.Join(dir, "2026-12-06-140409-csv-export.md"), []byte(fragment), 0o644); err != nil {
		t.Fatal(err)
	}

	stdout, _, err := executeRoot(t, "log", root)
	if err != nil {
		t.Fatalf("log returned error: %v", err)
	}
	for _, want := range []string{"csv-export", "server/report_export", "CSV export"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("log missing %q, got:\n%s", want, stdout)
		}
	}

	jsonOut, _, err := executeRoot(t, "log", root, "--json")
	if err != nil {
		t.Fatalf("log --json returned error: %v", err)
	}
	var entries []struct {
		Slug   string `json:"slug"`
		Module string `json:"module"`
		Card   string `json:"card"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &entries); err != nil {
		t.Fatalf("decode log json: %v\n%s", err, jsonOut)
	}
	if len(entries) != 1 || entries[0].Slug != "csv-export" || entries[0].Module != "server/report_export" || entries[0].Card != "export-report" {
		t.Fatalf("unexpected log entries: %+v", entries)
	}
}
