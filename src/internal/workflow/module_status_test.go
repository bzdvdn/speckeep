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
	module := filepath.Join(root, "server", "export", ".agent")
	if err := os.MkdirAll(module, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(module, "context.md"), []byte("# Export\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	noContext, missing := ModuleCloseHints(context.Background(), cfg, root, "hints")
	if len(noContext) != 0 {
		t.Fatalf("unexpected missing context: %#v", noContext)
	}
	if !missing {
		t.Fatal("expected a missing fragment for the module")
	}

	history := filepath.Join(module, "changelog")
	if err := os.MkdirAll(history, 0o755); err != nil {
		t.Fatal(err)
	}
	fragment := "### 2026-12-06 — Ship\n- Bullet.\n\nCard: hints\n"
	if err := os.WriteFile(filepath.Join(history, "2026-12-06-120000-ship.md"), []byte(fragment), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, missing := ModuleCloseHints(context.Background(), cfg, root, "hints"); missing {
		t.Fatal("fragment with the card link must satisfy the hint")
	}
}

func TestModuleCloseHintsReportsLegacyBundle(t *testing.T) {
	root, cfg := setupHintProject(t)
	module := filepath.Join(root, "legacy")
	if err := os.MkdirAll(filepath.Join(module, ".agent", "changelog"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(module, "CONTEXT.md"), []byte("# Legacy\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	noContext, _ := ModuleCloseHints(context.Background(), cfg, root, "hints")
	found := false
	for _, path := range noContext {
		if path == "legacy" {
			found = true
		}
	}
	if !found {
		t.Fatalf("legacy module with history must be reported, got %#v", noContext)
	}
}
