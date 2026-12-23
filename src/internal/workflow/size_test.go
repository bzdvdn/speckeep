package workflow

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"speckeep/src/internal/config"
)

func TestInspectCardWarnsWhenCardIsOversized(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "specs", "active", "demo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	b.WriteString("# Demo\n\n## Goal\nDemo goal.\n\n## Acceptance Criteria\n- AC-001 Given x When y Then z.\n\n## Scope\n- In: demo.go\n- Out: nothing\n\n## Tasks\n- [ ] T1.1 Do it — Touches: demo.go\n\n## Acceptance Coverage\n- AC-001 -> T1.1\n\n")
	b.WriteString(strings.Repeat("filler line\n", 110))
	if err := os.WriteFile(filepath.Join(dir, "do.md"), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := InspectCard(context.Background(), config.Default(), root, "specs/active/demo/do.md")
	if err != nil {
		t.Fatalf("InspectCard returned error: %v", err)
	}
	found := false
	for _, finding := range result.Findings {
		if finding.Code == "card_oversized" {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing card_oversized warning: %+v", result.Findings)
	}
}
