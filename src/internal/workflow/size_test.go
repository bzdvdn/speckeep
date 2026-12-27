package workflow

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"speckeep/src/internal/config"
)

func TestLegacyRussianHeadingsStillParse(t *testing.T) {
	for _, tc := range []struct{ canonical, legacy string }{
		{"Goal", "Цель"},
		{"Acceptance Criteria", "Критерии приемки"},
		{"Acceptance Coverage", "Покрытие критериев приемки"},
		{"Implementation Surfaces", "Реализационные поверхности"},
		{"Implementation Surfaces", "Поверхности реализации"},
		{"Purpose", "Назначение"},
	} {
		content := "# Doc\n\n## " + tc.legacy + "\nlegacy body\n"
		if !hasHeading(content, tc.canonical) {
			t.Errorf("hasHeading(%q) should accept legacy %q", tc.canonical, tc.legacy)
		}
		if got := strings.TrimSpace(markdownSection(content, tc.canonical)); got != "legacy body" {
			t.Errorf("markdownSection(%q) = %q, want legacy body", tc.canonical, got)
		}
	}
}

func TestLegacyRussianCardStillPassesInspect(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "specs", "active", "legacy")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	card := "# Экспорт\n\nStatus: in-progress\nMode: card\nContext: REPOSITORY_MAP.md\n\n" +
		"## Цель\nЭкспортировать строки.\nOut: XLSX.\n\n" +
		"## Критерии приемки\n- AC-001 Given строки When экспорт Then CSV скачан.\n\n" +
		"## Границы\n- In: server/export/\n- Out: фильтры\n\n" +
		"## Задачи\n- [ ] T1.1 Сделать экспорт — Touches: server/export/export.go\n\n" +
		"## Покрытие критериев приемки\n- AC-001 -> T1.1\n"
	if err := os.WriteFile(filepath.Join(dir, "do.md"), []byte(card), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := InspectCard(context.Background(), config.Default(), root, "specs/active/legacy/do.md")
	if err != nil {
		t.Fatalf("InspectCard: %v", err)
	}
	for _, finding := range result.Findings {
		if finding.Code == "required_section_missing" && finding.Severity == SeverityError {
			t.Fatalf("legacy Russian headings were not accepted: %+v", finding)
		}
	}
}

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
