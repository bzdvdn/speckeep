package workflow

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"speckeep/src/internal/config"
	"speckeep/src/internal/project"
)

// The 2.0 package lane is self-contained: refresh removes the legacy
// implement.md prompt, so the readiness gate must not require it.
func TestCheckPackageReadyDoesNotRequireImplementPrompt(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	if _, err := project.Refresh(root, project.RefreshOptions{}); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".speckeep", "templates", "prompts", "implement.md")); !os.IsNotExist(err) {
		t.Fatalf("refresh must keep implement.md removed, err=%v", err)
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	result, err := CheckPackageReady(context.Background(), cfg, root, "")
	if err != nil {
		t.Fatalf("CheckPackageReady returned error: %v", err)
	}
	for _, finding := range result.Findings {
		if strings.Contains(finding.Message, "implement.md") {
			t.Fatalf("package readiness still requires implement.md: %+v", finding)
		}
	}
}
