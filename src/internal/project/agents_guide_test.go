package project

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestAgentsGuideMatchesRepo guards the hand-written repo guide against the
// two failure modes we already hit: paths that no longer exist after a layout
// change, and 1.x wording that survived a 2.0 workflow switch.
func TestAgentsGuideMatchesRepo(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if os.IsNotExist(err) {
		t.Skip("AGENTS.md is not part of this checkout")
	}
	if err != nil {
		t.Fatalf("read AGENTS.md: %v", err)
	}
	guide := string(content)

	for _, want := range []string{"/spk-do", "/spk-package", "/spk-audit", "Proof:", "archive", "feature/<slug>", "hotfix/<slug>"} {
		if !strings.Contains(guide, want) {
			t.Errorf("AGENTS.md must describe 2.0 workflow, missing %q", want)
		}
	}
	for _, stale := range []string{"v0.5.1", "inspect.md` (must be `pass`)", "constitution → spec → inspect"} {
		if strings.Contains(guide, stale) {
			t.Errorf("AGENTS.md still carries 1.x wording %q", stale)
		}
	}

	// Generated or local-only paths that must not be presented as repo content.
	generated := map[string]bool{
		".speckeep/":       true,
		"bin/speckeep":     true,
		".speckeep/specs/": true,
	}
	pathPattern := regexp.MustCompile("`([^`]+)`")
	for _, match := range pathPattern.FindAllStringSubmatch(guide, -1) {
		token := strings.TrimSuffix(match[1], "/")
		if !strings.Contains(token, "/") || strings.ContainsAny(token, "<>{}*") {
			continue
		}
		if !hasRepoPrefix(token) || generated[token] || generated[token+"/"] {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, token)); err != nil {
			t.Errorf("AGENTS.md points at missing path %q: %v", token, err)
		}
	}
}

func hasRepoPrefix(token string) bool {
	for _, prefix := range []string{"src/", "docs/", "demo/", "specs/", ".speckeep/", "bin/"} {
		if strings.HasPrefix(token, prefix) {
			return true
		}
	}
	return false
}
