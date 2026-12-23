package doctor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"speckeep/src/internal/config"
	"speckeep/src/internal/project"
)

func doctorSpecsDir(t *testing.T, root string) string {
	t.Helper()
	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	dir, err := cfg.SpecsDir(root)
	if err != nil {
		t.Fatalf("cfg.SpecsDir returned error: %v", err)
	}
	return dir
}

func TestCheckHealthyWorkspace(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	if len(result.Findings) == 0 {
		t.Fatal("expected findings, got none")
	}
	if result.Findings[len(result.Findings)-1].Level != "ok" {
		t.Fatalf("last finding level = %q, want ok", result.Findings[len(result.Findings)-1].Level)
	}
}

func TestCheckUninitializedProjectReportsSingleError(t *testing.T) {
	root := filepath.Join(t.TempDir(), "nested", "empty")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	if len(result.Findings) != 1 {
		t.Fatalf("expected exactly 1 finding, got %d: %+v", len(result.Findings), result.Findings)
	}
	finding := result.Findings[0]
	if finding.Level != "error" {
		t.Fatalf("finding level = %q, want error", finding.Level)
	}
	if !strings.Contains(finding.Message, "not initialized") {
		t.Fatalf("finding message = %q, want mention of not initialized", finding.Message)
	}
	for _, finding := range result.Findings {
		if strings.Contains(finding.Message, "missing") {
			t.Fatalf("unexpected missing-file finding on uninitialized project: %+v", finding)
		}
	}
}

func TestCheckWarnsOnDeprecatedSpeckeepCommands(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	agentsPath := filepath.Join(root, "AGENTS.md")
	content, err := os.ReadFile(agentsPath)
	if err != nil {
		t.Fatalf("ReadFile(AGENTS.md) returned error: %v", err)
	}
	text := string(content) + "\nLegacy `/speckeep.archive` unused.\n"
	if err := os.WriteFile(agentsPath, []byte(text), 0o644); err != nil {
		t.Fatalf("WriteFile(AGENTS.md) returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	var found bool
	for _, finding := range result.Findings {
		if finding.Level == "warning" && strings.Contains(finding.Message, "deprecated /speckeep.* commands") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected deprecated /speckeep.* commands warning, got %+v", result.Findings)
	}
}

func TestCheckDoesNotWarnOnSpeckeepYamlConfigPath(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	for _, finding := range result.Findings {
		if strings.Contains(finding.Message, "deprecated /speckeep.* commands") {
			t.Fatalf("unexpected /speckeep warning on clean workspace: %+v", result.Findings)
		}
	}
}

func TestCheckAllowsPlanWithoutInspect(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specDir := filepath.Join(doctorSpecsDir(t, root), "demo")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(specDir) returned error: %v", err)
	}
	specPath := filepath.Join(specDir, "spec.md")
	if err := os.WriteFile(specPath, []byte("# Demo\n\n## Goal\nx\n\n## Requirements\n- RQ-001 x\n\n## Acceptance Criteria\n### AC-001 Demo\n- **Given** x\n- **When** y\n- **Then** z\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}

	planDir := filepath.Join(doctorSpecsDir(t, root), "demo", "plan")
	if err := os.MkdirAll(planDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(planDir) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(planDir, "plan.md"), []byte("# Demo Plan\n\n- DEC-001 x\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(plan) returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	for _, finding := range result.Findings {
		if finding.Level == "error" && strings.Contains(finding.Message, "mandatory inspect report") {
			t.Fatalf("plan must not require an inspect report (inspect is optional), got %+v", result.Findings)
		}
	}
}

func TestCheckWarnsAboutLegacyNestedSkillPhaseFile(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	legacyPath := filepath.Join(root, ".claude", "skills", "sdd", "phases", "spec.md")
	if err := os.MkdirAll(filepath.Dir(legacyPath), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(legacyPath, []byte("legacy nested phase file"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	var found bool
	for _, finding := range result.Findings {
		if finding.Level == "warning" && strings.Contains(finding.Message, "not directly slash-invocable") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected legacy nested skill phase warning, got %+v", result.Findings)
	}
}

func TestCheckWarnsAboutLegacyContinueSkillPath(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	legacyPath := filepath.Join(root, ".continue", "skills", "sdd", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(legacyPath), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(legacyPath, []byte("legacy .continue/skills root"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	var found bool
	for _, finding := range result.Findings {
		if finding.Level == "warning" && strings.Contains(finding.Message, "no longer a supported speckeep target") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected legacy .continue/skills warning, got %+v", result.Findings)
	}
}

func TestCheckWarnsAboutLegacyAmazonQSkillPath(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"amazonq"}})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	legacyPath := filepath.Join(root, ".q", "skills", "sdd", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(legacyPath), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(legacyPath, []byte("legacy .q/skills root"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	var found bool
	for _, finding := range result.Findings {
		if finding.Level == "warning" && strings.Contains(finding.Message, ".amazonq/, not .q/") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected legacy .q/skills warning, got %+v", result.Findings)
	}
}

func TestCheckWarnsAboutOrphanedAgentArtifact(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude", "cursor"}})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	_, err = project.RemoveAgents(root, project.RemoveAgentsOptions{Targets: []string{"cursor"}})
	if err != nil {
		t.Fatalf("RemoveAgents returned error: %v", err)
	}

	orphanPath := filepath.Join(root, ".cursor", "rules", "speckeep-inspect.mdc")
	if err := os.MkdirAll(filepath.Dir(orphanPath), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(orphanPath, []byte("orphan"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	var foundWarning bool
	for _, finding := range result.Findings {
		if finding.Level == "warning" && (strings.Contains(finding.Message, "deprecated /speckeep.* agent artifact") || strings.Contains(finding.Message, "orphaned agent artifact") || strings.Contains(finding.Message, "AGENTS.md still references deprecated")) {
			foundWarning = true
			break
		}
	}
	if !foundWarning {
		t.Fatalf("expected orphaned artifact warning, got %+v", result.Findings)
	}
}

func TestCheckWarnsAboutLegacyArchiveArtifacts(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}})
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
	if err := os.WriteFile(legacyAgent, []byte("legacy archive command"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	var foundPromptWarning bool
	var foundAgentWarning bool
	for _, finding := range result.Findings {
		if finding.Level == "warning" && strings.Contains(finding.Message, "legacy archive prompt") {
			foundPromptWarning = true
		}
		if finding.Level == "warning" && strings.Contains(finding.Message, "legacy archive agent artifact") {
			foundAgentWarning = true
		}
	}
	if !foundPromptWarning || !foundAgentWarning {
		t.Fatalf("expected legacy archive warnings, got %+v", result.Findings)
	}
}

func TestCheckErrorsWhenRequiredFileIsMissing(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	missingPath := filepath.Join(root, "CONSTITUTION.md")
	if err := os.Remove(missingPath); err != nil {
		t.Fatalf("Remove returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	if len(result.Findings) == 0 || result.Findings[0].Level != "error" {
		t.Fatalf("expected first finding to be error, got %+v", result.Findings)
	}

	var foundMissing bool
	for _, finding := range result.Findings {
		if finding.Level == "error" && strings.Contains(finding.Message, "missing") && strings.Contains(finding.Message, "CONSTITUTION.md") {
			foundMissing = true
			break
		}
	}
	if !foundMissing {
		t.Fatalf("expected missing constitution error, got %+v", result.Findings)
	}
}

func TestCheckHealthyPowerShellWorkspace(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "powershell"})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	if result.Findings[len(result.Findings)-1].Level != "ok" {
		t.Fatalf("last finding level = %q, want ok", result.Findings[len(result.Findings)-1].Level)
	}
}

func TestCheckErrorsOnUnsupportedShell(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	cfg.Runtime.Shell = "fish"
	if err := config.Save(context.Background(), root, cfg); err != nil {
		t.Fatalf("config.Save returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	var found bool
	for _, finding := range result.Findings {
		if finding.Level == "error" && strings.Contains(finding.Message, "unsupported shell") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected unsupported shell error, got %+v", result.Findings)
	}
}

func TestCheckWarnsWhenConstitutionHasPlaceholders(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	var found bool
	for _, finding := range result.Findings {
		if finding.Level == "warning" && strings.Contains(finding.Message, "unfilled placeholder") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected unfilled placeholder warning after init, got %+v", result.Findings)
	}
}

func TestCheckNoPlaceholderWarnWhenConstitutionIsFilled(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	constitutionPath := filepath.Join(root, "CONSTITUTION.md")
	filled := "# My Project Constitution\n\n## Purpose\nBuild a great product.\n\n## Core Principles\n\n### Simplicity\nKeep it simple.\n\n## Constraints\nNo magic.\n\n## Decision Priorities\n- Correctness first\n\n## Key Quality Dimensions\n- Tested\n\n## Language Policy\n- Documentation language: English\n- Agent interaction language: English\n- Code comment language: English\n\n## Development Workflow\nUse feature branches.\n\n## Governance\nConstitution is authoritative.\n\n## Exceptions Protocol\nRecord deviations explicitly.\n\n## Last Updated\n2026-04-03\n"
	if err := os.WriteFile(constitutionPath, []byte(filled), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	for _, finding := range result.Findings {
		if finding.Level == "warning" && strings.Contains(finding.Message, "unfilled placeholder") {
			t.Fatalf("unexpected unfilled placeholder warning when constitution is filled: %+v", result.Findings)
		}
	}
}

func TestCheckWarnsDuplicateStableIDsAcrossSpecs(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specsDir := doctorSpecsDir(t, root)
	specA := "# Feature A\n\n## Goal\nDo A.\n\n## Requirements\n- RQ-001 x\n\n## Acceptance Criteria\n### AC-001 A\n- **Given** x\n- **When** y\n- **Then** z\n"
	specB := "# Feature B\n\n## Goal\nDo B.\n\n## Requirements\n- RQ-001 y\n\n## Acceptance Criteria\n### AC-001 B\n- **Given** a\n- **When** b\n- **Then** c\n"

	if err := os.MkdirAll(filepath.Join(specsDir, "feature-a"), 0o755); err != nil {
		t.Fatalf("MkdirAll(feature-a) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(specsDir, "feature-a", "spec.md"), []byte(specA), 0o644); err != nil {
		t.Fatalf("WriteFile(feature-a) returned error: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(specsDir, "feature-b"), 0o755); err != nil {
		t.Fatalf("MkdirAll(feature-b) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(specsDir, "feature-b", "spec.md"), []byte(specB), 0o644); err != nil {
		t.Fatalf("WriteFile(feature-b) returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	var foundAC, foundRQ bool
	for _, finding := range result.Findings {
		if finding.Level == "warning" && strings.Contains(finding.Message, "AC-001") && strings.Contains(finding.Message, "multiple specs") {
			foundAC = true
		}
		if finding.Level == "warning" && strings.Contains(finding.Message, "RQ-001") && strings.Contains(finding.Message, "multiple specs") {
			foundRQ = true
		}
	}
	if !foundAC {
		t.Fatalf("expected AC-001 duplicate warning, got %+v", result.Findings)
	}
	if !foundRQ {
		t.Fatalf("expected RQ-001 duplicate warning, got %+v", result.Findings)
	}
}

func TestCheckWarnsOnDeprecatedLegacyMarkers(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	codePath := filepath.Join(root, "pkg", "demo", "demo.go")
	if err := os.MkdirAll(filepath.Dir(codePath), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(codePath, []byte("package demo\n\n// @sk-task T4.1: Archived implementation (AC-001)\n"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	var found bool
	for _, finding := range result.Findings {
		if finding.Level == "warning" && strings.Contains(finding.Message, "deprecated traceability marker") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected deprecated traceability marker warning, got %+v", result.Findings)
	}
}

func TestCheckDoesNotWarnOnValidProofEntry(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	codePath := filepath.Join(root, "src", "export.go")
	if err := os.MkdirAll(filepath.Dir(codePath), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(codePath, []byte("package export\n\nfunc RunExport() {}\n"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	specDir := filepath.Join(root, "specs", "active", "demo")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(specDir) returned error: %v", err)
	}
	tasksContent := "# Tasks\n\n- [x] T1.1 Implement export. Touches: src/export.go\n      Proof: code src/export.go RunExport\n"
	if err := os.WriteFile(filepath.Join(specDir, "tasks.md"), []byte(tasksContent), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks) returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	for _, finding := range result.Findings {
		if !strings.Contains(finding.Message, "orphaned proof entry") &&
			!strings.Contains(finding.Message, "missing file") &&
			!strings.Contains(finding.Message, "anchor ") && !strings.Contains(finding.Message, "deprecated traceability marker") {
			if strings.Contains(finding.Message, "proof") || strings.Contains(finding.Message, "anchor") {
				t.Fatalf("unexpected traceability finding: %+v", finding)
			}
		}
	}
}

func TestCheckWarnsWhenSpecgateEntrypointCannotBeResolved(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", "")
	t.Setenv("SPECKEEP_BIN", "")

	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	var foundWarning bool
	for _, finding := range result.Findings {
		if finding.Level == "warning" && strings.Contains(finding.Message, "set SPECKEEP_BIN") && strings.Contains(finding.Message, "add speckeep to PATH") {
			foundWarning = true
			break
		}
	}
	if !foundWarning {
		t.Fatalf("expected missing entrypoint warning, got %+v", result.Findings)
	}
}

func TestCheckDoesNotWarnMissingConstitutionSummaryWhenNoActiveSpecsAndCustomPaths(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:          false,
		DefaultLang:      "en",
		Shell:            "sh",
		SpecsDir:         ".speckeep/specifications",
		ArchiveDir:       ".speckeep/artifacts/archive",
		ConstitutionFile: "docs/project-constitution.md",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	for _, finding := range result.Findings {
		if finding.Level == "warning" && strings.Contains(finding.Message, "constitution.summary.md not found") {
			t.Fatalf("unexpected constitution summary warning with no active specs: %+v", result.Findings)
		}
	}
}

func TestCheckUsesWorkspaceConstitutionSummaryPathForCustomConstitutionFile(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:          false,
		DefaultLang:      "en",
		Shell:            "sh",
		SpecsDir:         ".speckeep/specifications",
		ArchiveDir:       ".speckeep/artifacts/archive",
		ConstitutionFile: "docs/project-constitution.md",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	customSpecsDir, err := cfg.SpecsDir(root)
	if err != nil {
		t.Fatalf("cfg.SpecsDir returned error: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(customSpecsDir, "demo"), 0o755); err != nil {
		t.Fatalf("MkdirAll(spec dir) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(customSpecsDir, "demo", "spec.md"), []byte("# Demo\n\n## Goal\nx\n\n## Requirements\n- RQ-001 x\n\n## Acceptance Criteria\n### AC-001 Demo\n- **Given** x\n- **When** y\n- **Then** z\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, ".speckeep", "constitution.summary.md"), []byte("## Purpose\n- x\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(summary) returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	for _, finding := range result.Findings {
		if finding.Level == "warning" && strings.Contains(finding.Message, "constitution.summary.md not found") {
			t.Fatalf("unexpected constitution summary warning when workspace summary exists: %+v", result.Findings)
		}
	}
}

func TestCheckWarnsAboutLegacyDefaultLayout(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
		SpecsDir:    "specs",
		ArchiveDir:  "archive",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	var found bool
	for _, finding := range result.Findings {
		if finding.Level == "warning" && strings.Contains(finding.Message, "legacy default layout") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected legacy layout warning, got %+v", result.Findings)
	}
}

func TestCheckWarnsAboutMixedLayout(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
		SpecsDir:    "specs",
		ArchiveDir:  "specs/archived",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	var found bool
	for _, finding := range result.Findings {
		if finding.Level == "warning" && strings.Contains(finding.Message, "mixed old/new feature layout") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected mixed layout warning, got %+v", result.Findings)
	}
}

func TestCheckErrorsOnLegacyNestedPlanLayout(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	legacyPlanDir := filepath.Join(doctorSpecsDir(t, root), "demo", "plan")
	if err := os.MkdirAll(legacyPlanDir, 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(legacyPlanDir, "plan.md"), []byte("# Demo Plan\n"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	var found bool
	for _, finding := range result.Findings {
		if finding.Level == "error" && strings.Contains(finding.Message, "legacy nested plan layout still present") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected legacy nested plan layout error, got %+v", result.Findings)
	}
}

func TestCheckRejectsUnknownApprovalsValue(t *testing.T) {
	root := t.TempDir()

	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		t.Fatalf("config.Load returned error: %v", err)
	}
	cfg.Workflow.Approvals = "sometimes"
	if err := config.Save(context.Background(), root, cfg); err != nil {
		t.Fatalf("config.Save returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	found := false
	for _, finding := range result.Findings {
		if finding.Level == "error" && strings.Contains(finding.Message, "workflow.approvals") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected an error about workflow.approvals, got %+v", result.Findings)
	}
}

func TestCheckReportsMissingCardTemplate(t *testing.T) {
	root := t.TempDir()

	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	cardTemplate := filepath.Join(root, ".speckeep", "templates", "do.md")
	if err := os.Remove(cardTemplate); err != nil {
		t.Fatalf("Remove(do.md) returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}

	found := false
	for _, finding := range result.Findings {
		if finding.Level == "error" && strings.Contains(finding.Message, "do.md") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected an error about the missing card template, got %+v", result.Findings)
	}
}

func TestCheckReportsMissingRulesFile(t *testing.T) {
	root := t.TempDir()

	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	if err := os.Remove(filepath.Join(root, ".speckeep", "rules.md")); err != nil {
		t.Fatalf("Remove(rules.md) returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	found := false
	for _, finding := range result.Findings {
		if finding.Level == "error" && strings.Contains(finding.Message, "rules.md") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected an error about the missing rules file, got %+v", result.Findings)
	}
	hinted := false
	for _, finding := range result.Findings {
		if finding.Level == "error" && strings.Contains(finding.Message, "rules.md") && strings.Contains(finding.Message, "speckeep refresh") {
			hinted = true
			break
		}
	}
	if !hinted {
		t.Fatalf("missing managed file should point at speckeep refresh, got %+v", result.Findings)
	}
}

func TestCheckWarnsWhenAgentsLacksRulesPointer(t *testing.T) {
	root := t.TempDir()

	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("## SpecKeep\n\nUse /spk-repo-map for navigation.\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(AGENTS.md) returned error: %v", err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	found := false
	for _, finding := range result.Findings {
		if finding.Level == "warning" && strings.Contains(finding.Message, ".speckeep/rules.md") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected a warning about the missing rules pointer, got %+v", result.Findings)
	}
}

func TestCheckWarnsAboutHistoryWithoutContext(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	history := filepath.Join(root, "server", "export", "module-context", "changelog")
	if err := os.MkdirAll(history, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(history, "2026-12-06-120000-change.md"), []byte("### 2026-12-06 — change\n- Bullet.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	if !hasFinding(result, "warning", "has module-context/changelog/ but no module-context/context.md") {
		t.Fatalf("missing bundle warning: %+v", result.Findings)
	}
}

func TestCheckWarnsAboutLegacyAgentBundle(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	legacy := filepath.Join(root, "server", "export", ".agent")
	if err := os.MkdirAll(filepath.Join(legacy, "changelog"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "context.md"), []byte("# Export\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	if !hasFinding(result, "warning", "uses the legacy .agent/ bundle") {
		t.Fatalf("missing legacy bundle warning: %+v", result.Findings)
	}
	if !hasFinding(result, "warning", "speckeep migrate --module-layout") {
		t.Fatalf("legacy warning must name the migration: %+v", result.Findings)
	}
}

func TestCheckWarnsAboutDuplicateBundles(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	module := filepath.Join(root, "server", "export")
	for _, dir := range []string{".agent", "module-context"} {
		if err := os.MkdirAll(filepath.Join(module, dir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(module, dir, "context.md"), []byte("# Export\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	if !hasFinding(result, "warning", "has both .agent/ and module-context/") {
		t.Fatalf("missing duplicate warning: %+v", result.Findings)
	}
}

func TestCheckWarnsAboutPluralChangelogs(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".speckeep", "changelogs"), 0o755); err != nil {
		t.Fatal(err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	if !hasFinding(result, "warning", "rename it to changelog") {
		t.Fatalf("missing plural warning: %+v", result.Findings)
	}
}

func hasFinding(result Result, level, substring string) bool {
	for _, finding := range result.Findings {
		if finding.Level == level && strings.Contains(finding.Message, substring) {
			return true
		}
	}
	return false
}

func writeMap(t *testing.T, root string, lines int) {
	t.Helper()
	var sb strings.Builder
	sb.WriteString("# Repository Map\n\n## Modules & Context\n")
	for i := 0; i < lines; i++ {
		sb.WriteString("- `src/file")
		sb.WriteString(string(rune('a' + i%26)))
		sb.WriteString(".go` — file inventory line\n")
	}
	if err := os.WriteFile(filepath.Join(root, "REPOSITORY_MAP.md"), []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCheckWarnsAboutOversizedMapWithBundles(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "server", "export", "module-context"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "server", "export", "module-context", "context.md"), []byte("# Export\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeMap(t, root, 90)

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	if !hasFinding(result, "warning", "move per-file details into module-context/context.md") {
		t.Fatalf("missing map footprint warning: %+v", result.Findings)
	}
}

func TestCheckAcceptsCompactMap(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "server", "export", "module-context"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "server", "export", "module-context", "context.md"), []byte("# Export\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeMap(t, root, 30)

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	if hasFinding(result, "warning", "REPOSITORY_MAP.md has") {
		t.Fatalf("compact map must not warn: %+v", result.Findings)
	}
}

func TestCheckAcceptsLargeMapWithoutBundles(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	writeMap(t, root, 100)

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	if hasFinding(result, "warning", "REPOSITORY_MAP.md has") {
		t.Fatalf("a repo without bundles may need a larger map: %+v", result.Findings)
	}
}

func TestCheckWarnsAboutOversizedMapWithoutBundles(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	writeMap(t, root, 140)

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	if !hasFinding(result, "warning", "keep topology (≤120)") {
		t.Fatalf("missing map footprint warning without bundles: %+v", result.Findings)
	}
}

func TestCheckWarnsAboutOversizedArtifacts(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "server", "export", "module-context"), 0o755); err != nil {
		t.Fatal(err)
	}
	longLines := func(prefix string, n int) []byte {
		return []byte(strings.Repeat(prefix+"\n", n))
	}
	if err := os.WriteFile(filepath.Join(root, "server", "export", "module-context", "context.md"), longLines("context line", 75), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".speckeep", "glossary.md"), longLines("- term", 125), 0o644); err != nil {
		t.Fatal(err)
	}
	slugDir := filepath.Join(root, "specs", "active", "demo")
	if err := os.MkdirAll(slugDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slugDir, "do.md"), longLines("card line", 125), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slugDir, "spec.md"), longLines("spec line", 85), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	for _, want := range []string{
		"glossary.md has",
		"module context server/export/module-context/context.md has",
		"task card specs/active/demo/do.md is",
		"spec specs/active/demo/spec.md has",
	} {
		if !hasFinding(result, "warning", want) {
			t.Errorf("missing artifact size warning %q: %+v", want, result.Findings)
		}
	}
}

func TestCheckWarnsAboutArchiveWithoutGoal(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	snapshot := filepath.Join(root, "specs", "archived", "2026-01-02", "demo")
	if err := os.MkdirAll(snapshot, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "---\nslug: demo\nstatus: completed\ngoal: \"\"\n---\n\n# Archive Summary: demo\n"
	if err := os.WriteFile(filepath.Join(snapshot, "summary.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	if !hasFinding(result, "warning", "has no goal in summary.md") {
		t.Fatalf("missing goal warning: %+v", result.Findings)
	}
}

func TestCheckAcceptsArchiveWithGoal(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh", AgentTargets: []string{"claude"}}); err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	snapshot := filepath.Join(root, "specs", "archived", "2026-01-02", "demo")
	if err := os.MkdirAll(snapshot, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "---\nslug: demo\nstatus: completed\ngoal: \"Ship the export\"\n---\n\n# Archive Summary: demo\n"
	if err := os.WriteFile(filepath.Join(snapshot, "summary.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	if hasFinding(result, "warning", "has no goal in summary.md") {
		t.Fatalf("goal must satisfy the check: %+v", result.Findings)
	}
}
