package workflow

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"speckeep/src/internal/config"
)

func writeDorCard(t *testing.T, root, body string) {
	t.Helper()
	dir := filepath.Join(root, "specs", "active", "demo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "do.md"), []byte(body), 0o644); err != nil {
		t.Fatalf("WriteFile(do.md) returned error: %v", err)
	}
}

func hasFinding(result CheckResult, code string) bool {
	for _, finding := range result.Findings {
		if finding.Code == code {
			return true
		}
	}
	return false
}

func TestCardDefinitionOfReadyWarnings(t *testing.T) {
	base := `# Demo card

Status: in-progress
Mode: card

## Goal
Ship the export.

## Acceptance Criteria
- AC-001 Given rows When export Then a CSV downloads.

## Tasks
- [ ] T1.1 Do it — Touches: src/export.go

## Acceptance Coverage
- AC-001 -> T1.1
`

	cases := []struct {
		name  string
		card  string
		code  string
		extra string
	}{
		{
			name: "missing scope",
			card: base,
			code: "card_scope_missing",
		},
		{
			name: "scope without out",
			card: base + "\n## Scope\n- In: src/export.go\n",
			code: "card_out_of_scope_missing",
		},
		{
			name: "touches outside scope",
			card: `# Demo card

Status: in-progress
Mode: card

## Goal
Ship the export.

## Acceptance Criteria
- AC-001 Given rows When export Then a CSV downloads.

## Scope
- In: src/export/
- Out: src/filters/

## Tasks
- [ ] T1.1 Touch outside — Touches: src/filters/f.go

## Acceptance Coverage
- AC-001 -> T1.1
`,
			code: "touches_outside_scope",
		},
	}

	cfg := config.Default()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeDorCard(t, root, tc.card)
			result, err := InspectCard(context.Background(), cfg, root, "specs/active/demo/do.md")
			if err != nil {
				t.Fatalf("InspectCard returned error: %v", err)
			}
			found := false
			for _, finding := range result.Findings {
				if finding.Code != tc.code {
					continue
				}
				found = true
				if tc.code != "touches_outside_scope" && finding.Severity != SeverityError {
					t.Fatalf("%s must be an error, got %s", tc.code, finding.Severity)
				}
			}
			if !found {
				t.Fatalf("expected finding %q, got %+v", tc.code, result.Findings)
			}
		})
	}
}

func TestCardHasNoTaskOrLineLimits(t *testing.T) {
	tasks := ""
	for i := 1; i <= 15; i++ {
		tasks += "- [ ] T1." + strconv.Itoa(i) + " Small step — Touches: src/export/x.go\n"
	}
	card := `# Large but coherent

Status: in-progress
Mode: card

## Goal
Ship the export.

## Acceptance Criteria
- AC-001 Given rows When export Then a CSV downloads.

## Scope
- In: src/export/
- Out: src/filters/

## Tasks
` + tasks + `
## Acceptance Coverage
- AC-001 -> T1.1
`
	root := t.TempDir()
	writeDorCard(t, root, card)
	result, err := InspectCard(context.Background(), config.Default(), root, "specs/active/demo/do.md")
	if err != nil {
		t.Fatalf("InspectCard returned error: %v", err)
	}
	for _, code := range []string{"task_card_oversized", "card_too_large", "card_touches_wide"} {
		if hasFinding(result, code) {
			t.Fatalf("card must not have a %s limit, got %+v", code, result.Findings)
		}
	}
}

func TestCardContextPrefersConstitutionSummary(t *testing.T) {
	card := `# Demo card

Status: in-progress
Mode: card
Context: REPOSITORY_MAP.md, CONSTITUTION.md
Baseline: HEAD

## Goal
Ship it.

## Acceptance Criteria
- AC-001 Given x When y Then z.

## Scope
- In: src/
- Out: none

## Tasks
- [ ] T1.1 Do it — Touches: src/x.go

## Acceptance Coverage
- AC-001 -> T1.1
`
	root := t.TempDir()
	writeDorCard(t, root, card)
	if err := os.MkdirAll(filepath.Join(root, ".speckeep"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".speckeep", "constitution.summary.md"), []byte("Purpose: x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := InspectCard(context.Background(), config.Default(), root, "specs/active/demo/do.md")
	if err != nil {
		t.Fatal(err)
	}
	if !hasFinding(result, "full_constitution_reference") {
		t.Fatalf("expected full_constitution_reference, got %+v", result.Findings)
	}

	card = strings.Replace(card, "CONSTITUTION.md", ".speckeep/constitution.summary.md", 1)
	writeDorCard(t, root, card)
	result, err = InspectCard(context.Background(), config.Default(), root, "specs/active/demo/do.md")
	if err != nil {
		t.Fatal(err)
	}
	if hasFinding(result, "full_constitution_reference") {
		t.Fatalf("summary context must not warn, got %+v", result.Findings)
	}
}
