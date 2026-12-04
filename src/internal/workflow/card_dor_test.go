package workflow

import (
	"context"
	"os"
	"path/filepath"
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
			name: "wide touches",
			card: `# Demo card

Status: in-progress
Mode: card

## Goal
Ship the export.

## Acceptance Criteria
- AC-001 Given rows When export Then a CSV downloads.

## Scope
- In: src/

## Tasks
- [ ] T1.1 Touch many — Touches: a.go, b.go, c.go, d.go, e.go, f.go, g.go, h.go, i.go

## Acceptance Coverage
- AC-001 -> T1.1
`,
			code: "card_touches_wide",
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
				if tc.code != "card_touches_wide" && finding.Severity != SeverityError {
					t.Fatalf("%s must be an error, got %s", tc.code, finding.Severity)
				}
			}
			if !found {
				t.Fatalf("expected finding %q, got %+v", tc.code, result.Findings)
			}
		})
	}
}
