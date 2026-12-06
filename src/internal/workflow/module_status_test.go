package workflow

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"speckeep/src/internal/config"
	"speckeep/src/internal/project"
)

func setupHintProject(t *testing.T) (string, config.Config) {
	t.Helper()
	root := t.TempDir()
	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		t.Fatal(err)
	}
	featureDir := filepath.Join(specsDir, "hints")
	if err := os.MkdirAll(featureDir, 0o755); err != nil {
		t.Fatal(err)
	}
	card := "# Card\n\n## Tasks\n- [ ] T1.1 Ship — Touches: server/export/handler.go, legacy/thing.go\n\n## Acceptance Coverage\n- AC-001 -> T1.1\n"
	if err := os.WriteFile(filepath.Join(featureDir, "do.md"), []byte(card), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, cfg
}

func TestModuleCloseHintsReportsMissingHistory(t *testing.T) {
	root, cfg := setupHintProject(t)
	bundle := filepath.Join(root, "server", "export", "module-context")
	if err := os.MkdirAll(bundle, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bundle, "context.md"), []byte("# Export\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	noContext, legacy, missing := ModuleCloseHints(context.Background(), cfg, root, "hints")
	if len(noContext) != 0 || len(legacy) != 0 {
		t.Fatalf("unexpected layout hints: %#v %#v", noContext, legacy)
	}
	if !missing {
		t.Fatal("expected a missing fragment for the module")
	}

	history := filepath.Join(bundle, "changelog")
	if err := os.MkdirAll(history, 0o755); err != nil {
		t.Fatal(err)
	}
	fragment := "### 2026-12-06 — Ship\n- Bullet.\n\nCard: hints\n"
	if err := os.WriteFile(filepath.Join(history, "2026-12-06-120000-ship.md"), []byte(fragment), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, missing := ModuleCloseHints(context.Background(), cfg, root, "hints"); missing {
		t.Fatal("fragment with the card link must satisfy the hint")
	}
}

func TestModuleCloseHintsReportsLegacyAgentBundle(t *testing.T) {
	root, cfg := setupHintProject(t)
	legacyDir := filepath.Join(root, "legacy", ".agent")
	if err := os.MkdirAll(filepath.Join(legacyDir, "changelog"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyDir, "context.md"), []byte("# Legacy\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, legacy, _ := ModuleCloseHints(context.Background(), cfg, root, "hints")
	if len(legacy) != 1 || legacy[0].Path != "legacy" || legacy[0].Kind != ".agent" {
		t.Fatalf("legacy .agent bundle not reported: %#v", legacy)
	}
}

func TestModuleCloseHintsReportsLegacyContextFile(t *testing.T) {
	root, cfg := setupHintProject(t)
	if err := os.MkdirAll(filepath.Join(root, "server", "export"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "server", "export", "CONTEXT.md"), []byte("# Export\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "legacy"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "legacy", "CONTEXT.md"), []byte("# Legacy\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, legacy, _ := ModuleCloseHints(context.Background(), cfg, root, "hints")
	kinds := map[string]string{}
	for _, module := range legacy {
		kinds[module.Path] = module.Kind
	}
	if kinds["legacy"] != "CONTEXT.md" || kinds["server/export"] != "CONTEXT.md" {
		t.Fatalf("legacy CONTEXT.md not reported: %#v", legacy)
	}
}
