package project

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"speckeep/src/internal/config"
	"speckeep/src/internal/workflow"
)

func TestInitializeCreatesWorkspaceAndAgentTargets(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:      false,
		DefaultLang:  "en",
		Shell:        "sh",
		AgentTargets: []string{"claude", "cursor"},
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}

	if got, want := cfg.Language.Docs, "en"; got != want {
		t.Fatalf("docs language = %q, want %q", got, want)
	}
	if got, want := strings.Join(cfg.Agents.Targets, ","), "claude,cursor"; got != want {
		t.Fatalf("agent targets = %q, want %q", got, want)
	}
	if got, want := cfg.Runtime.Shell, "sh"; got != want {
		t.Fatalf("shell = %q, want %q", got, want)
	}

	required := []string{
		filepath.Join(root, ".speckeep", "speckeep.yaml"),
		filepath.Join(root, "CONSTITUTION.md"),
		filepath.Join(root, ".speckeep", "scripts", "run-speckeep.sh"),
		filepath.Join(root, "AGENTS.md"),
		filepath.Join(root, "specs", "active", ".gitkeep"),
		filepath.Join(root, "specs", "archived", ".gitkeep"),
		filepath.Join(root, ".claude", "skills", "spk-do", "SKILL.md"),
		filepath.Join(root, ".cursor", "skills", "spk-do", "SKILL.md"),
	}
	for _, path := range required {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected %s to exist: %v", path, err)
		}
	}

	agentsContent, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("ReadFile(AGENTS.md) returned error: %v", err)
	}
	if !strings.Contains(string(agentsContent), "<!-- speckeep:start -->") {
		t.Fatalf("expected AGENTS.md to contain managed speckeep block, got %q", string(agentsContent))
	}
}

func TestAddRemoveAndCleanupAgents(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:      false,
		DefaultLang:  "en",
		Shell:        "sh",
		AgentTargets: []string{"claude"},
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	_, err = AddAgents(root, AddAgentsOptions{Targets: []string{"cursor"}})
	if err != nil {
		t.Fatalf("AddAgents returned error: %v", err)
	}

	cursorPath := filepath.Join(root, ".cursor", "skills", "spk-do", "SKILL.md")
	if _, err := os.Stat(cursorPath); err != nil {
		t.Fatalf("expected cursor agent file after AddAgents: %v", err)
	}

	_, err = RemoveAgents(root, RemoveAgentsOptions{Targets: []string{"cursor"}})
	if err != nil {
		t.Fatalf("RemoveAgents returned error: %v", err)
	}

	if _, err := os.Stat(cursorPath); !os.IsNotExist(err) {
		t.Fatalf("expected cursor agent file to be removed, got err=%v", err)
	}

	if err := os.MkdirAll(filepath.Dir(cursorPath), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(cursorPath, []byte("orphan"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	result, err := CleanupAgents(root)
	if err != nil {
		t.Fatalf("CleanupAgents returned error: %v", err)
	}
	if len(result.Messages) == 0 || !strings.Contains(strings.Join(result.Messages, "\n"), "removed orphaned agent artifact") {
		t.Fatalf("expected cleanup message, got %v", result.Messages)
	}
	if _, err := os.Stat(cursorPath); !os.IsNotExist(err) {
		t.Fatalf("expected orphaned cursor file to be removed, got err=%v", err)
	}

	list, err := ListAgents(root)
	if err != nil {
		t.Fatalf("ListAgents returned error: %v", err)
	}
	if got, want := strings.Join(list.Targets, ","), "claude"; got != want {
		t.Fatalf("enabled targets = %q, want %q", got, want)
	}
}

func TestCleanupAgentsNoop(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	result, err := CleanupAgents(root)
	if err != nil {
		t.Fatalf("CleanupAgents returned error: %v", err)
	}
	if len(result.Messages) != 1 || result.Messages[0] != "no orphaned agent artifacts found" {
		t.Fatalf("unexpected cleanup messages: %v", result.Messages)
	}
}

func TestInitializeWithPowerShellGeneratesPS1Scripts(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "powershell",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	required := []string{
		filepath.Join(root, ".speckeep", "scripts", "run-speckeep.ps1"),
		filepath.Join(root, ".speckeep", "scripts", "check-ready.ps1"),
		filepath.Join(root, ".speckeep", "scripts", "verify-task-state.ps1"),
	}
	for _, path := range required {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected %s to exist: %v", path, err)
		}
	}
}

func TestInitializeGeneratesReadinessScriptsWithTraceabilityChecks(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	testCases := []struct {
		path string
		want []string
	}{
		{
			path: filepath.Join(root, ".speckeep", "scripts", "check-ready.sh"),
			want: []string{
				"run-speckeep.sh",
				`__internal check-ready "$PHASE"`,
			},
		},
	}

	for _, tc := range testCases {
		content, err := os.ReadFile(tc.path)
		if err != nil {
			t.Fatalf("ReadFile(%s) returned error: %v", tc.path, err)
		}
		for _, want := range tc.want {
			if !strings.Contains(string(content), want) {
				t.Fatalf("expected %s to contain %q", tc.path, want)
			}
		}
	}
}

func TestInitializeGeneratesDraftspecLauncher(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	launcherPath := filepath.Join(root, ".speckeep", "scripts", "run-speckeep.sh")
	content, err := os.ReadFile(launcherPath)
	if err != nil {
		t.Fatalf("ReadFile(%s) returned error: %v", launcherPath, err)
	}

	for _, want := range []string{"SPECKEEP_BIN", "speckeep CLI not found", "add speckeep to PATH"} {
		if !strings.Contains(string(content), want) {
			t.Fatalf("expected %s to contain %q", launcherPath, want)
		}
	}
}

func TestRefreshUpdatesManagedFilesWithoutTouchingAuthoredArtifacts(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:      false,
		DefaultLang:  "en",
		Shell:        "sh",
		AgentTargets: []string{"claude"},
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	constitutionPath := filepath.Join(root, "CONSTITUTION.md")
	customConstitution := "# custom constitution\n"
	if err := os.WriteFile(constitutionPath, []byte(customConstitution), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	promptPath := filepath.Join(root, ".speckeep", "templates", "prompts", "do.md")
	if err := os.WriteFile(promptPath, []byte("stale prompt"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	agentPath := filepath.Join(root, ".claude", "skills", "spk-do", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(agentPath), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(agentPath, []byte("stale agent file"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	agentsPath := filepath.Join(root, "AGENTS.md")
	if err := os.WriteFile(agentsPath, []byte("Project notes\n\n## SpecKeep\nold guidance\n"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	result, err := Refresh(root, RefreshOptions{
		Shell:        "powershell",
		AgentTargets: []string{"claude"},
	})
	if err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	if len(result.Updated) == 0 {
		t.Fatal("expected refresh to update managed files")
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	if got, want := cfg.Runtime.Shell, "powershell"; got != want {
		t.Fatalf("shell = %q, want %q", got, want)
	}

	constitutionContent, err := os.ReadFile(constitutionPath)
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}
	if string(constitutionContent) != customConstitution {
		t.Fatalf("constitution content was unexpectedly changed: %q", string(constitutionContent))
	}

	promptContent, err := os.ReadFile(promptPath)
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}
	if string(promptContent) == "stale prompt" {
		t.Fatal("expected refresh to overwrite managed prompt file")
	}

	if _, err := os.Stat(filepath.Join(root, ".speckeep", "scripts", "check-ready.ps1")); err != nil {
		t.Fatalf("expected refreshed powershell script to exist: %v", err)
	}

	agentContent, err := os.ReadFile(agentPath)
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}
	if string(agentContent) == "stale agent file" {
		t.Fatal("expected refresh to overwrite managed agent file")
	}

	agentsContent, err := os.ReadFile(agentsPath)
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}
	if !strings.Contains(string(agentsContent), "<!-- speckeep:start -->") {
		t.Fatalf("expected AGENTS.md to contain managed speckeep block, got %q", string(agentsContent))
	}
}

func TestRefreshReplacesLegacySkillSurface(t *testing.T) {
	root := t.TempDir()
	if _, err := Initialize(root, InitOptions{
		InitGit:      false,
		DefaultLang:  "en",
		Shell:        "sh",
		AgentTargets: []string{"claude"},
	}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	legacyFiles := []string{
		".claude/skills/sdd/SKILL.md",
		".claude/skills/spk-spec/SKILL.md",
		".claude/skills/spk-verify/SKILL.md",
		".claude/commands/spk.spec.md",
		".windsurf/workflows/spk-spec.md",
		".speckeep/templates/prompts/spec.md",
		".speckeep/templates/prompts/verify.md",
	}
	for _, relPath := range legacyFiles {
		full := filepath.Join(root, filepath.FromSlash(relPath))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("MkdirAll(%s): %v", relPath, err)
		}
		if err := os.WriteFile(full, []byte("legacy\n"), 0o644); err != nil {
			t.Fatalf("WriteFile(%s): %v", relPath, err)
		}
	}

	if _, err := Refresh(root, RefreshOptions{
		Shell:        "sh",
		AgentTargets: []string{"claude"},
	}); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}

	for _, relPath := range legacyFiles {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(relPath))); !os.IsNotExist(err) {
			t.Errorf("legacy artifact %s should be removed", relPath)
		}
	}
	for _, dir := range []string{".claude/skills/sdd", ".claude/skills/spk-spec", ".claude/skills/spk-verify"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(dir))); !os.IsNotExist(err) {
			t.Errorf("empty legacy skill dir %s should be pruned", dir)
		}
	}
	for _, relPath := range []string{
		".claude/skills/spk-do/SKILL.md",
		".claude/skills/spk-package/SKILL.md",
		".claude/skills/spk-audit/SKILL.md",
		".claude/skills/spk-grill/SKILL.md",
		".claude/skills/spk-repo-map/SKILL.md",
		".claude/skills/spk-module-context/SKILL.md",
		".claude/skills/spk-constitution/SKILL.md",
		".claude/skills/spk-glossary/SKILL.md",
	} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(relPath))); err != nil {
			t.Errorf("expected 2.0 skill %s after refresh: %v", relPath, err)
		}
	}
}

func TestRefreshSelfHealsDeprecatedContinueTarget(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:      false,
		DefaultLang:  "en",
		Shell:        "sh",
		AgentTargets: []string{"claude"},
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	// Simulate a project whose speckeep.yaml predates "continue" being
	// dropped as a supported target.
	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	cfg.Agents.Targets = append(cfg.Agents.Targets, "continue")
	if err := config.Save(context.Background(), root, cfg); err != nil {
		t.Fatalf("config.Save returned error: %v", err)
	}

	stalePath := filepath.Join(root, ".continue", "skills", "sdd", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(stalePath), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(stalePath, []byte("stale"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	if _, err := Refresh(root, RefreshOptions{}); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}

	if _, err := os.Stat(stalePath); !os.IsNotExist(err) {
		t.Fatalf("expected stale .continue/skills file to be removed, stat err: %v", err)
	}

	after, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	for _, target := range after.Agents.Targets {
		if target == "continue" {
			t.Fatalf("expected \"continue\" to be dropped from saved config, got %#v", after.Agents.Targets)
		}
	}
}

func TestRefreshRestoresGitkeepMarkers(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specsMarker := filepath.Join(root, "specs", "active", ".gitkeep")
	archiveMarker := filepath.Join(root, "specs", "archived", ".gitkeep")
	for _, path := range []string{specsMarker, archiveMarker} {
		if err := os.Remove(path); err != nil {
			t.Fatalf("Remove(%s) returned error: %v", path, err)
		}
	}

	if _, err := Refresh(root, RefreshOptions{}); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}

	for _, path := range []string{specsMarker, archiveMarker} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected %s to be restored: %v", path, err)
		}
	}
}

func TestRefreshDryRunDoesNotWriteChanges(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	promptPath := filepath.Join(root, ".speckeep", "templates", "prompts", "do.md")
	if err := os.WriteFile(promptPath, []byte("stale prompt"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	result, err := Refresh(root, RefreshOptions{DryRun: true, Shell: "powershell"})
	if err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	if !result.DryRun {
		t.Fatal("expected dry-run refresh result")
	}
	if len(result.Updated) == 0 && len(result.Created) == 0 {
		t.Fatal("expected dry-run refresh to report pending changes")
	}

	content, err := os.ReadFile(promptPath)
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}
	if string(content) != "stale prompt" {
		t.Fatalf("expected dry-run not to change managed file, got %q", string(content))
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	if got, want := cfg.Runtime.Shell, "sh"; got != want {
		t.Fatalf("shell after dry-run = %q, want %q", got, want)
	}
}

func TestRefreshRemovesLegacyArchiveArtifacts(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:      false,
		DefaultLang:  "en",
		Shell:        "sh",
		AgentTargets: []string{"claude"},
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	legacyPrompt := filepath.Join(root, ".speckeep", "templates", "prompts", "archive.md")
	if err := os.MkdirAll(filepath.Dir(legacyPrompt), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(legacyPrompt, []byte("legacy archive prompt"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	legacyAgent := filepath.Join(root, ".claude", "commands", "speckeep.archive.md")
	if err := os.MkdirAll(filepath.Dir(legacyAgent), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(legacyAgent, []byte("legacy archive workflow"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	result, err := Refresh(root, RefreshOptions{})
	if err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}

	if _, err := os.Stat(legacyPrompt); !os.IsNotExist(err) {
		t.Fatalf("expected legacy archive prompt to be removed, got err=%v", err)
	}
	if _, err := os.Stat(legacyAgent); !os.IsNotExist(err) {
		t.Fatalf("expected legacy archive agent artifact to be removed, got err=%v", err)
	}
	if got := strings.Join(result.Removed, "\n"); !strings.Contains(got, ".speckeep/templates/prompts/archive.md") || !strings.Contains(got, ".claude/commands/speckeep.archive.md") {
		t.Fatalf("expected refresh removed list to mention legacy archive artifacts, got %v", result.Removed)
	}
}

func TestRefreshDryRunAfterInitializeDoesNotReportAgentsDrift(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
		AgentTargets: []string{
			"codex",
		},
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	result, err := Refresh(root, RefreshOptions{DryRun: true})
	if err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}

	for _, path := range result.Updated {
		if path == "AGENTS.md" {
			t.Fatalf("did not expect AGENTS.md drift immediately after initialize, got updated=%v", result.Updated)
		}
	}
}

func TestRefreshMigratesLegacyNestedPlanLayout(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specsDir := filepath.Join(root, "specs", "active", "demo")
	legacyPlanDir := filepath.Join(specsDir, "plan")
	if err := os.MkdirAll(filepath.Join(legacyPlanDir, "contracts"), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(specsDir, "spec.md"), []byte("# Demo\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(legacyPlanDir, "plan.md"), []byte("# Plan\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(plan) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(legacyPlanDir, "tasks.md"), []byte("# Tasks\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(legacyPlanDir, "verify.md"), []byte("# Verify\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(verify) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(legacyPlanDir, "contracts", "api.md"), []byte("# API\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(contract) returned error: %v", err)
	}

	result, err := Refresh(root, RefreshOptions{})
	if err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	if len(result.Rewritten) == 0 || len(result.Removed) == 0 {
		t.Fatalf("expected refresh to migrate legacy nested plan artifacts, got %+v", result)
	}

	for _, path := range []string{
		filepath.Join(specsDir, "plan.md"),
		filepath.Join(specsDir, "tasks.md"),
		filepath.Join(specsDir, "verify.md"),
		filepath.Join(specsDir, "contracts", "api.md"),
	} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected migrated artifact %s to exist: %v", path, err)
		}
	}
	if _, err := os.Stat(legacyPlanDir); !os.IsNotExist(err) {
		t.Fatalf("expected legacy nested plan dir to be removed, got err=%v", err)
	}
}

func TestRefreshAutoMigratesLegacyDefaultLayout(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
		SpecsDir:    "specs",
		ArchiveDir:  "archive",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specPath := filepath.Join(root, "specs", "demo", "spec.md")
	if err := os.MkdirAll(filepath.Dir(specPath), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(specPath, []byte("# Demo\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}

	archiveMarker := filepath.Join(root, "archive", ".keep")
	if err := os.MkdirAll(filepath.Dir(archiveMarker), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(archiveMarker, []byte("keep"), 0o644); err != nil {
		t.Fatalf("WriteFile(archive marker) returned error: %v", err)
	}

	_, err = Refresh(root, RefreshOptions{})
	if err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	if got, want := cfg.Paths.SpecsDir, "specs/active"; got != want {
		t.Fatalf("specs_dir=%q, want %q", got, want)
	}
	if got, want := cfg.Paths.ArchiveDir, "specs/archived"; got != want {
		t.Fatalf("archive_dir=%q, want %q", got, want)
	}

	if _, err := os.Stat(filepath.Join(root, "specs", "demo")); !os.IsNotExist(err) {
		t.Fatalf("expected legacy specs/demo to be moved away, got err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "archive")); !os.IsNotExist(err) {
		t.Fatalf("expected legacy archive dir to be moved away, got err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "specs", "active", "demo", "spec.md")); err != nil {
		t.Fatalf("expected migrated spec to exist, got err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "specs", "archived", ".keep")); err != nil {
		t.Fatalf("expected migrated archive marker to exist, got err=%v", err)
	}
}

func TestRefreshDryRunDoesNotAutoMigrateLegacyDefaultLayout(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
		SpecsDir:    "specs",
		ArchiveDir:  "archive",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specPath := filepath.Join(root, "specs", "demo", "spec.md")
	if err := os.MkdirAll(filepath.Dir(specPath), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(specPath, []byte("# Demo\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}

	_, err = Refresh(root, RefreshOptions{DryRun: true})
	if err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	if got, want := cfg.Paths.SpecsDir, "specs"; got != want {
		t.Fatalf("specs_dir=%q after dry-run, want %q", got, want)
	}
	if got, want := cfg.Paths.ArchiveDir, "archive"; got != want {
		t.Fatalf("archive_dir=%q after dry-run, want %q", got, want)
	}

	if _, err := os.Stat(filepath.Join(root, "specs", "demo", "spec.md")); err != nil {
		t.Fatalf("expected legacy spec to remain in place, got err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "specs", "active")); !os.IsNotExist(err) {
		t.Fatalf("did not expect specs/active to be created on dry-run, got err=%v", err)
	}
}

func TestDemoCreatesTaskCardArtifactsUnderActiveSpecs(t *testing.T) {
	root := filepath.Join(t.TempDir(), "demo-workspace")

	result, err := Demo(root, DemoOptions{Shell: "sh"})
	if err != nil {
		t.Fatalf("Demo returned error: %v", err)
	}

	if got, want := result.ExampleSlug, "export-report"; got != want {
		t.Fatalf("ExampleSlug=%q, want %q", got, want)
	}

	required := []string{
		filepath.Join(root, "CONSTITUTION.md"),
		filepath.Join(root, "REPOSITORY_MAP.md"),
		filepath.Join(root, "specs", "active", "export-report", "do.md"),
		filepath.Join(root, "server", "report_export", "handler.go"),
		filepath.Join(root, "server", "report_export", "module-context", "context.md"),
		filepath.Join(root, "server", "report_filters", "parser.go"),
	}
	for _, path := range required {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected %s to exist: %v", path, err)
		}
	}

	if _, err := os.Stat(filepath.Join(root, ".speckeep", "specs", "export-report", "spec.md")); !os.IsNotExist(err) {
		t.Fatalf("expected legacy demo path not to exist, got err=%v", err)
	}
}

func TestDemoCardPassesCardReadiness(t *testing.T) {
	root := filepath.Join(t.TempDir(), "demo-workspace")
	if _, err := Demo(root, DemoOptions{Shell: "sh"}); err != nil {
		t.Fatalf("Demo returned error: %v", err)
	}
	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	result, err := workflow.CheckCardReady(context.Background(), cfg, root, "export-report", false)
	if err != nil {
		t.Fatalf("CheckCardReady: %v", err)
	}
	if result.Failed {
		t.Fatalf("demo card is not card-ready: failed=%v\n%s", result.Failed, strings.Join(result.Lines, "\n"))
	}
}

func TestRefreshCanMoveSpecsAndArchiveDirsAndUpdateConfig(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
		SpecsDir:    ".speckeep/specs",
		ArchiveDir:  ".speckeep/archive",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specPath := filepath.Join(root, ".speckeep", "specs", "demo", "spec.md")
	if err := os.MkdirAll(filepath.Dir(specPath), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(specPath, []byte("# Demo\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}

	archiveMarker := filepath.Join(root, ".speckeep", "archive", ".keep")
	if err := os.MkdirAll(filepath.Dir(archiveMarker), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(archiveMarker, []byte("keep"), 0o644); err != nil {
		t.Fatalf("WriteFile(archive marker) returned error: %v", err)
	}

	_, err = Refresh(root, RefreshOptions{
		SpecsDir:   "specs",
		ArchiveDir: "archive",
	})
	if err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	if got, want := cfg.Paths.SpecsDir, "specs"; got != want {
		t.Fatalf("specs_dir=%q, want %q", got, want)
	}
	if got, want := cfg.Paths.ArchiveDir, "archive"; got != want {
		t.Fatalf("archive_dir=%q, want %q", got, want)
	}

	if _, err := os.Stat(filepath.Join(root, ".speckeep", "specs")); !os.IsNotExist(err) {
		t.Fatalf("expected old specs dir to be moved away, got err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".speckeep", "archive")); !os.IsNotExist(err) {
		t.Fatalf("expected old archive dir to be moved away, got err=%v", err)
	}

	movedSpec := filepath.Join(root, "specs", "demo", "spec.md")
	if _, err := os.Stat(movedSpec); err != nil {
		t.Fatalf("expected moved spec to exist, got err=%v", err)
	}

	movedArchiveMarker := filepath.Join(root, "archive", ".keep")
	if _, err := os.Stat(movedArchiveMarker); err != nil {
		t.Fatalf("expected moved archive marker to exist, got err=%v", err)
	}
}

func TestRefreshDryRunDoesNotMoveSpecsOrArchiveDirsOrUpdateConfig(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
		SpecsDir:    ".speckeep/specs",
		ArchiveDir:  ".speckeep/archive",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specPath := filepath.Join(root, ".speckeep", "specs", "demo", "spec.md")
	if err := os.MkdirAll(filepath.Dir(specPath), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(specPath, []byte("# Demo\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}

	_, err = Refresh(root, RefreshOptions{
		DryRun:     true,
		SpecsDir:   "specs",
		ArchiveDir: "archive",
	})
	if err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	if got, want := cfg.Paths.SpecsDir, ".speckeep/specs"; got != want {
		t.Fatalf("specs_dir=%q after dry-run, want %q", got, want)
	}
	if got, want := cfg.Paths.ArchiveDir, ".speckeep/archive"; got != want {
		t.Fatalf("archive_dir=%q after dry-run, want %q", got, want)
	}

	if _, err := os.Stat(filepath.Join(root, ".speckeep", "specs", "demo", "spec.md")); err != nil {
		t.Fatalf("expected spec to remain in old location, got err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "specs")); !os.IsNotExist(err) {
		t.Fatalf("did not expect new specs dir to be created on dry-run, got err=%v", err)
	}
}

func TestInitializeWithSpecsRoot(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
		SpecsRoot:   "docs/specs",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	if got, want := cfg.Paths.SpecsDir, "docs/specs/active"; got != want {
		t.Fatalf("specs_dir = %q, want %q", got, want)
	}
	if got, want := cfg.Paths.ArchiveDir, "docs/specs/archived"; got != want {
		t.Fatalf("archive_dir = %q, want %q", got, want)
	}
	for _, rel := range []string{
		filepath.Join("docs", "specs", "active", ".gitkeep"),
		filepath.Join("docs", "specs", "archived", ".gitkeep"),
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Fatalf("expected %s to exist: %v", rel, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "specs", "active")); !os.IsNotExist(err) {
		t.Fatalf("default specs/active should not be created when --specs-root is used, stat err=%v", err)
	}
}

func TestInitializeSpecsRootExactOverrides(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
		SpecsRoot:   "docs/specs",
		SpecsDir:    "custom/active",
		ArchiveDir:  "custom/archive",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	if got, want := cfg.Paths.SpecsDir, "custom/active"; got != want {
		t.Fatalf("specs_dir = %q, want %q", got, want)
	}
	if got, want := cfg.Paths.ArchiveDir, "custom/archive"; got != want {
		t.Fatalf("archive_dir = %q, want %q", got, want)
	}
}

func TestInitializeRejectsAbsoluteSpecsRoot(t *testing.T) {
	root := t.TempDir()

	_, err := Initialize(root, InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
		SpecsRoot:   filepath.Join(root, "docs", "specs"),
	})
	if err == nil {
		t.Fatal("expected absolute --specs-root to be rejected")
	}
	if !strings.Contains(err.Error(), "specs-root must be a relative path") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRefreshWithSpecsRoot(t *testing.T) {
	root := t.TempDir()

	if _, err := Initialize(root, InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	if _, err := Refresh(root, RefreshOptions{SpecsRoot: "docs/specs"}); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	if got, want := cfg.Paths.SpecsDir, "docs/specs/active"; got != want {
		t.Fatalf("specs_dir = %q, want %q", got, want)
	}
	if got, want := cfg.Paths.ArchiveDir, "docs/specs/archived"; got != want {
		t.Fatalf("archive_dir = %q, want %q", got, want)
	}
	for _, rel := range []string{
		filepath.Join("docs", "specs", "active", ".gitkeep"),
		filepath.Join("docs", "specs", "archived", ".gitkeep"),
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Fatalf("expected %s to exist: %v", rel, err)
		}
	}
}

func TestInitSplitsAgentsCoreAndRules(t *testing.T) {
	root := t.TempDir()

	if _, err := Initialize(root, InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	rulesPath := filepath.Join(root, ".speckeep", "rules.md")
	rules, err := os.ReadFile(rulesPath)
	if err != nil {
		t.Fatalf("expected .speckeep/rules.md: %v", err)
	}
	if !strings.Contains(string(rules), "Verify gate policy") {
		t.Fatal("rules.md must carry the full cross-phase rules")
	}

	agentsPath := filepath.Join(root, "AGENTS.md")
	agents, err := os.ReadFile(agentsPath)
	if err != nil {
		t.Fatalf("ReadFile(AGENTS.md) returned error: %v", err)
	}
	if !strings.Contains(string(agents), ".speckeep/rules.md") {
		t.Fatal("AGENTS.md must point at .speckeep/rules.md")
	}
	if strings.Contains(string(agents), "Verify gate policy") {
		t.Fatal("AGENTS.md should keep only the core block; full rules live in rules.md")
	}
}

func TestInitWithRussianDocsUsesEnglishAgentInstructions(t *testing.T) {
	root := t.TempDir()

	if _, err := Initialize(root, InitOptions{InitGit: false, DefaultLang: "ru", Shell: "sh", AgentTargets: []string{"claude"}}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	rules, err := os.ReadFile(filepath.Join(root, ".speckeep", "rules.md"))
	if err != nil {
		t.Fatalf("read rules.md: %v", err)
	}
	if !strings.Contains(string(rules), "default entry") || strings.Contains(string(rules), "дефолтный вход") {
		t.Fatalf("rules.md must be English for ru docs:\n%s", rules)
	}
	prompt, err := os.ReadFile(filepath.Join(root, ".speckeep", "templates", "prompts", "do.md"))
	if err != nil {
		t.Fatalf("read do prompt: %v", err)
	}
	if !strings.Contains(string(prompt), "Choose the level") {
		t.Fatalf("do prompt must be English for ru docs:\n%s", prompt)
	}
	cardTemplate, err := os.ReadFile(filepath.Join(root, ".speckeep", "templates", "do.md"))
	if err != nil {
		t.Fatalf("read do template: %v", err)
	}
	if !strings.Contains(string(cardTemplate), "## Goal") || !strings.Contains(string(cardTemplate), "1–2 строки") {
		t.Fatalf("do template must keep Russian prose under English headings for ru docs:\n%s", cardTemplate)
	}
	agents, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("read AGENTS.md: %v", err)
	}
	for _, want := range []string{"Reply in Russian.", "Write project artifacts in Russian"} {
		if !strings.Contains(string(agents), want) {
			t.Fatalf("AGENTS.md missing %q:\n%s", want, agents)
		}
	}
	skill, err := os.ReadFile(filepath.Join(root, ".claude", "skills", "spk-do", "SKILL.md"))
	if err != nil {
		t.Fatalf("read skill: %v", err)
	}
	if !strings.Contains(string(skill), "speckeep check <slug> --brief") {
		t.Fatalf("ru project skill must use the English brief gate:\n%s", skill)
	}
}

func TestRefreshRemovesLegacyAgentsSnippet(t *testing.T) {
	root := t.TempDir()

	if _, err := Initialize(root, InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	legacy := filepath.Join(root, ".speckeep", "templates", "agents-snippet.md")
	if err := os.WriteFile(legacy, []byte("old full snippet"), 0o644); err != nil {
		t.Fatalf("WriteFile(legacy snippet) returned error: %v", err)
	}

	if _, err := Refresh(root, RefreshOptions{Shell: "sh"}); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatalf("expected legacy agents-snippet.md to be removed, stat err=%v", err)
	}
}
