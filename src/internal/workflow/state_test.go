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

func testSpecsDir(t *testing.T, root string) string {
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

func TestStateInfersLifecycleAndReportStatuses(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	state, err := State(context.Background(), root, "demo")
	if err != nil {
		t.Fatalf("State returned error: %v", err)
	}
	if state.Phase != "do" || state.ReadyFor != "do" || state.Blocked {
		t.Fatalf("unexpected initial state: %+v", state)
	}

	specDir := filepath.Join(testSpecsDir(t, root), "demo")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(specDir) returned error: %v", err)
	}
	specPath := filepath.Join(specDir, "spec.md")
	if err := os.WriteFile(specPath, []byte("# Demo\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}

	state, err = State(context.Background(), root, "demo")
	if err != nil {
		t.Fatalf("State returned error: %v", err)
	}
	if state.Phase != "package" || state.ReadyFor != "tasks" {
		t.Fatalf("unexpected state after creating spec (plan is optional, tasks is next): %+v", state)
	}

	inspectPath := filepath.Join(specDir, "inspect.md")
	inspectInvalid := "# Inspect Report: demo\n\n## Verdict\n\n(no status)\n"
	if err := os.WriteFile(inspectPath, []byte(inspectInvalid), 0o644); err != nil {
		t.Fatalf("WriteFile(inspect invalid) returned error: %v", err)
	}

	state, err = State(context.Background(), root, "demo")
	if err != nil {
		t.Fatalf("State returned error: %v", err)
	}
	if state.Phase != "package" || state.ReadyFor != "inspect" || !state.Blocked {
		t.Fatalf("expected invalid inspect report to block package, got %+v", state)
	}

	inspectContent := "---\nreport_type: inspect\nslug: demo\nstatus: concerns\ndocs_language: en\ngenerated_at: 2026-03-31\n---\n# Inspect Report: demo\n\n## Verdict\n\n- status: concerns\n"
	if err := os.WriteFile(inspectPath, []byte(inspectContent), 0o644); err != nil {
		t.Fatalf("WriteFile(inspect) returned error: %v", err)
	}

	state, err = State(context.Background(), root, "demo")
	if err != nil {
		t.Fatalf("State returned error: %v", err)
	}
	if state.Phase != "package" || state.ReadyFor != "tasks" {
		t.Fatalf("unexpected inspect state (plan is optional, tasks is next): %+v", state)
	}
	if state.InspectStatus != StatusConcerns {
		t.Fatalf("InspectStatus = %q, want %q", state.InspectStatus, StatusConcerns)
	}
}

func TestInferLifecycleEmptyTasksFile(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specDir := filepath.Join(testSpecsDir(t, root), "demo")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(specDir) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte("# Demo\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}
	inspectContent := "---\nreport_type: inspect\nslug: demo\nstatus: pass\ndocs_language: en\ngenerated_at: 2026-03-31\n---\n## Verdict\n\n- status: pass\n"
	if err := os.WriteFile(filepath.Join(specDir, "inspect.md"), []byte(inspectContent), 0o644); err != nil {
		t.Fatalf("WriteFile(inspect) returned error: %v", err)
	}
	planDir := filepath.Join(specDir, "plan")
	if err := os.MkdirAll(planDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(planDir) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(planDir, "plan.md"), []byte("# Plan\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(plan) returned error: %v", err)
	}
	// tasks.md with no checkboxes (only headings)
	if err := os.WriteFile(filepath.Join(planDir, "tasks.md"), []byte("# Tasks\n\n## Phase 1\n\nNo tasks defined yet.\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks) returned error: %v", err)
	}

	state, err := State(context.Background(), root, "demo")
	if err != nil {
		t.Fatalf("State returned error: %v", err)
	}
	if state.TasksTotal != 0 {
		t.Fatalf("expected TasksTotal=0, got %d", state.TasksTotal)
	}
	if state.Phase != "package" || state.ReadyFor != "tasks" {
		t.Fatalf("expected phase=package readyFor=tasks for empty tasks file, got phase=%s readyFor=%s", state.Phase, state.ReadyFor)
	}
}

func TestStateTreatsInvalidVerifyReportAsNotVerified(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specDir := filepath.Join(testSpecsDir(t, root), "demo")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(specDir) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte("# Demo\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}
	inspectContent := "---\nreport_type: inspect\nslug: demo\nstatus: pass\ndocs_language: en\ngenerated_at: 2026-03-31\n---\n## Verdict\n\n- status: pass\n"
	if err := os.WriteFile(filepath.Join(specDir, "inspect.md"), []byte(inspectContent), 0o644); err != nil {
		t.Fatalf("WriteFile(inspect) returned error: %v", err)
	}

	planDir := filepath.Join(specDir, "plan")
	if err := os.MkdirAll(planDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(planDir) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(planDir, "plan.md"), []byte("# Plan\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(plan) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(planDir, "tasks.md"), []byte("- [x] T1.1 done\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks) returned error: %v", err)
	}

	// Create an invalid verify report (missing status).
	if err := os.WriteFile(filepath.Join(planDir, "verify.md"), []byte("# Verify Report: demo\n\n## Verdict\n\n(no status)\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(verify invalid) returned error: %v", err)
	}

	state, err := State(context.Background(), root, "demo")
	if err != nil {
		t.Fatalf("State returned error: %v", err)
	}
	if state.Phase != "package" || state.ReadyFor != "verify" {
		t.Fatalf("expected invalid verify report to require verify, got %+v", state)
	}
}

func TestInferLifecycleSubTaskCheckboxes(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specDir := filepath.Join(testSpecsDir(t, root), "demo")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(specDir) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte("# Demo\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}
	inspectContent := "---\nreport_type: inspect\nslug: demo\nstatus: pass\ndocs_language: en\ngenerated_at: 2026-03-31\n---\n## Verdict\n\n- status: pass\n"
	if err := os.WriteFile(filepath.Join(specDir, "inspect.md"), []byte(inspectContent), 0o644); err != nil {
		t.Fatalf("WriteFile(inspect) returned error: %v", err)
	}
	planDir := filepath.Join(specDir, "plan")
	if err := os.MkdirAll(planDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(planDir) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(planDir, "plan.md"), []byte("# Plan\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(plan) returned error: %v", err)
	}
	// T1.1 has two indented sub-tasks; parent is still open
	tasksContent := "# Tasks\n\n## Phase 1\n- [ ] T1.1 main task\n  - [x] T1.1.1 sub-task done\n  - [ ] T1.1.2 sub-task open\n"
	if err := os.WriteFile(filepath.Join(planDir, "tasks.md"), []byte(tasksContent), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks) returned error: %v", err)
	}

	state, err := State(context.Background(), root, "demo")
	if err != nil {
		t.Fatalf("State returned error: %v", err)
	}
	// total = 3 (parent + 2 sub-tasks), completed = 1, open = 2
	if state.TasksTotal != 3 {
		t.Fatalf("expected TasksTotal=3, got %d", state.TasksTotal)
	}
	if state.TasksCompleted != 1 {
		t.Fatalf("expected TasksCompleted=1, got %d", state.TasksCompleted)
	}
	if state.TasksOpen != 2 {
		t.Fatalf("expected TasksOpen=2, got %d", state.TasksOpen)
	}
	if state.Phase != "package" {
		t.Fatalf("expected phase=package, got %s", state.Phase)
	}
}

// Express mode: a small feature closed from spec.md + tasks.md, without plan.md.
func TestInferLifecycleExpressModeWithoutPlan(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specDir := filepath.Join(testSpecsDir(t, root), "demo")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(specDir) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte("# Demo\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}
	// No plan.md, no data-model.md — only tasks.md.
	tasksOpen := "# Tasks\n\n## Phase 1\n- [ ] T1.1 open\n"
	if err := os.WriteFile(filepath.Join(specDir, "tasks.md"), []byte(tasksOpen), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks open) returned error: %v", err)
	}

	state, err := State(context.Background(), root, "demo")
	if err != nil {
		t.Fatalf("State returned error: %v", err)
	}
	if state.PlanExists {
		t.Fatalf("expected PlanExists=false, got true")
	}
	if state.Phase != "package" || state.ReadyFor != "implement" {
		t.Fatalf("expected express mode phase=package readyFor=implement, got phase=%s readyFor=%s", state.Phase, state.ReadyFor)
	}

	// All tasks complete and verify optional -> ready to archive without a plan.
	tasksDone := "# Tasks\n\n## Phase 1\n- [x] T1.1 done\n  Proof: code src/demo.go Demo\n"
	if err := os.WriteFile(filepath.Join(specDir, "tasks.md"), []byte(tasksDone), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks done) returned error: %v", err)
	}
	state, err = State(context.Background(), root, "demo")
	if err != nil {
		t.Fatalf("State returned error: %v", err)
	}
	if state.ReadyFor != "archive" {
		t.Fatalf("expected express mode to reach archive-ready, got readyFor=%s phase=%s", state.ReadyFor, state.Phase)
	}
}

func TestInferLifecycleBranchMismatchBlocks(t *testing.T) {
	// Test inferLifecycle directly: BranchMismatch must set Blocked=true.
	state := FeatureState{
		Slug:           "demo",
		SpecExists:     true,
		InspectExists:  true,
		InspectStatus:  StatusPass,
		PlanExists:     true,
		TasksExists:    true,
		TasksTotal:     1,
		TasksCompleted: 1,
		TasksOpen:      0,
		VerifyExists:   true,
		VerifyStatus:   StatusPass,
		BranchMismatch: true,
		Archived:       false,
	}
	inferLifecycle(&state, false)
	if !state.Blocked {
		t.Fatalf("expected Blocked=true when BranchMismatch=true, got Blocked=%v", state)
	}
}

func TestInferLifecycleBranchMismatchDoesNotBlockArchived(t *testing.T) {
	// Archived features must not be blocked even if BranchMismatch is set.
	state := FeatureState{
		Slug:           "demo",
		Archived:       true,
		BranchMismatch: true,
	}
	inferLifecycle(&state, false)
	if state.Blocked {
		t.Fatalf("expected Blocked=false for archived feature, got Blocked=%v", state)
	}
}

func TestValidateProjectFindsSemanticWorkflowProblems(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specDir := filepath.Join(testSpecsDir(t, root), "demo")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(specDir) returned error: %v", err)
	}
	specPath := filepath.Join(specDir, "spec.md")
	specContent := "# Demo\n\n## Goal\nx\n\n## Requirements\n- RQ-001 x\n\n## Acceptance Criteria\n### AC-001 Demo\n- **Given** x\n- **When** y\n- **Then** z\n"
	if err := os.WriteFile(specPath, []byte(specContent), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}

	inspectPath := filepath.Join(specDir, "inspect.md")
	inspectContent := "---\nreport_type: inspect\nslug: wrong-slug\nstatus: blocked\ndocs_language: en\ngenerated_at: 2026-03-31\n---\n# Inspect Report: demo\n\n## Verdict\n\n- status: blocked\n"
	if err := os.WriteFile(inspectPath, []byte(inspectContent), 0o644); err != nil {
		t.Fatalf("WriteFile(inspect) returned error: %v", err)
	}

	planDir := filepath.Join(testSpecsDir(t, root), "demo", "plan")
	if err := os.MkdirAll(planDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(planDir) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(planDir, "plan.md"), []byte("# Demo Plan\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(plan) returned error: %v", err)
	}

	findings, err := ValidateProject(context.Background(), root)
	if err != nil {
		t.Fatalf("ValidateProject returned error: %v", err)
	}

	var foundMismatch bool
	var foundBlocked bool
	for _, finding := range findings {
		if finding.Level == "error" && strings.Contains(finding.Message, "metadata slug mismatch") {
			foundMismatch = true
		}
		if finding.Level == "error" && strings.Contains(finding.Message, "downstream artifacts exist after blocked inspect") {
			foundBlocked = true
		}
	}
	if !foundMismatch || !foundBlocked {
		t.Fatalf("expected semantic findings, got %+v", findings)
	}
}

func TestValidateProjectFindsPlanTasksAndVerifyCoherenceProblems(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specDir := filepath.Join(testSpecsDir(t, root), "demo")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(specDir) returned error: %v", err)
	}
	specPath := filepath.Join(specDir, "spec.md")
	specContent := "# Demo\n\n## Goal\nx\n\n## Requirements\n- RQ-001 x\n\n## Acceptance Criteria\n### AC-001 Demo\n- Given x\n- When y\n- Then z\n\n### AC-002 Demo\n- Given a\n- When b\n- Then c\n"
	if err := os.WriteFile(specPath, []byte(specContent), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}

	inspectPath := filepath.Join(specDir, "inspect.md")
	inspectContent := "---\nreport_type: inspect\nslug: demo\nstatus: pass\ndocs_language: en\ngenerated_at: 2026-03-31\n---\n# Inspect Report: demo\n\n## Verdict\n\n- status: pass\n\n## Errors\n\n- none\n\n## Warnings\n\n- none\n\n## Questions\n\n- none\n"
	if err := os.WriteFile(inspectPath, []byte(inspectContent), 0o644); err != nil {
		t.Fatalf("WriteFile(inspect) returned error: %v", err)
	}

	planDir := filepath.Join(testSpecsDir(t, root), "demo", "plan")
	if err := os.MkdirAll(planDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(planDir) returned error: %v", err)
	}
	planContent := "# Demo Plan\n\n## Acceptance Approach\n- AC-001 -> implementation path\n\n## Implementation Strategy\n- DEC-001 x\n"
	if err := os.WriteFile(filepath.Join(planDir, "plan.md"), []byte(planContent), 0o644); err != nil {
		t.Fatalf("WriteFile(plan) returned error: %v", err)
	}

	tasksContent := "# Demo Tasks\n\n## Phase 1: Foundation\n- [x] T1.1 done\n- [ ] T1.2 open\n\n## Acceptance Coverage\n- AC-001 -> T1.1\n- AC-003 -> T9.9\n"
	if err := os.WriteFile(filepath.Join(planDir, "tasks.md"), []byte(tasksContent), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks) returned error: %v", err)
	}

	verifyContent := "---\nreport_type: verify\nslug: demo\nstatus: pass\ndocs_language: en\ngenerated_at: 2026-03-31\n---\n# Verify Report: demo\n\n## Verdict\n\n- status: pass\n\n## Errors\n\n- unresolved bug still present\n"
	if err := os.WriteFile(filepath.Join(planDir, "verify.md"), []byte(verifyContent), 0o644); err != nil {
		t.Fatalf("WriteFile(verify) returned error: %v", err)
	}

	findings, err := ValidateProject(context.Background(), root)
	if err != nil {
		t.Fatalf("ValidateProject returned error: %v", err)
	}

	wantSubstrings := []string{
		"plan does not reference acceptance criterion AC-002",
		"acceptance coverage references unknown acceptance criterion AC-003",
		"acceptance coverage references unknown task ID T9.9",
		"acceptance criterion AC-002 is not covered by tasks",
		"verify report says pass but still lists errors",
		"verify report says pass while open tasks remain",
	}
	for _, want := range wantSubstrings {
		var found bool
		for _, finding := range findings {
			if strings.Contains(finding.Message, want) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected finding containing %q, got %+v", want, findings)
		}
	}
}

func TestValidateProjectFindsVerifyTraceabilityAndArchiveReadinessProblems(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specDir := filepath.Join(testSpecsDir(t, root), "demo")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(specDir) returned error: %v", err)
	}
	specPath := filepath.Join(specDir, "spec.md")
	specContent := "# Demo\n\n## Goal\nx\n\n## Requirements\n- RQ-001 x\n\n## Acceptance Criteria\n### AC-001 Demo\n- Given x\n- When y\n- Then z\n"
	if err := os.WriteFile(specPath, []byte(specContent), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}

	inspectPath := filepath.Join(specDir, "inspect.md")
	inspectContent := "---\nreport_type: inspect\nslug: demo\nstatus: pass\ndocs_language: en\ngenerated_at: 2026-03-31\n---\n# Inspect Report: demo\n\n## Verdict\n\n- status: pass\n\n## Errors\n\n- none\n\n## Warnings\n\n- none\n\n## Questions\n\n- none\n"
	if err := os.WriteFile(inspectPath, []byte(inspectContent), 0o644); err != nil {
		t.Fatalf("WriteFile(inspect) returned error: %v", err)
	}

	planDir := filepath.Join(testSpecsDir(t, root), "demo", "plan")
	if err := os.MkdirAll(planDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(planDir) returned error: %v", err)
	}

	tasksContent := "# Demo Tasks\n\n## Phase 1: Foundation\n- [x] T1.1 done\n\n## Acceptance Coverage\n- AC-001 -> T1.1\n"
	if err := os.WriteFile(filepath.Join(planDir, "tasks.md"), []byte(tasksContent), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks) returned error: %v", err)
	}

	verifyContent := "---\nreport_type: verify\nslug: demo\nstatus: concerns\ndocs_language: en\ngenerated_at: 2026-03-31\n---\n# Verify Report: demo\n\n## Verdict\n\n- status: concerns\n- archive_readiness: safe\n\n## Checks\n\n- task_state: completed=1, open=0\n\n## Errors\n\n- none\n\n## Warnings\n\n- none\n\n## Questions\n\n- none\n\n## Next Step\n\n- safe to archive\n"
	if err := os.WriteFile(filepath.Join(planDir, "verify.md"), []byte(verifyContent), 0o644); err != nil {
		t.Fatalf("WriteFile(verify) returned error: %v", err)
	}

	findings, err := ValidateProject(context.Background(), root)
	if err != nil {
		t.Fatalf("ValidateProject returned error: %v", err)
	}

	wantSubstrings := []string{
		"verify report says concerns but still marks archive_readiness safe",
		"verify report is missing Not Verified section",
		"verify report does not reference any task IDs",
		"verify report does not reference any acceptance criteria",
	}
	for _, want := range wantSubstrings {
		var found bool
		for _, finding := range findings {
			if strings.Contains(finding.Message, want) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected finding containing %q, got %+v", want, findings)
		}
	}
}

func TestValidateFeatureReturnsOnlyFindingsForRequestedSlug(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	alphaDir := filepath.Join(testSpecsDir(t, root), "alpha")
	if err := os.MkdirAll(alphaDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(alphaDir) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(alphaDir, "spec.md"), []byte("# Alpha\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(alpha) returned error: %v", err)
	}
	betaDir := filepath.Join(testSpecsDir(t, root), "beta")
	if err := os.MkdirAll(betaDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(betaDir) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(betaDir, "spec.md"), []byte("# Beta\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(beta) returned error: %v", err)
	}

	findings, err := ValidateFeature(context.Background(), root, "alpha")
	if err != nil {
		t.Fatalf("ValidateFeature returned error: %v", err)
	}
	if len(findings) == 0 {
		t.Fatal("expected findings for alpha")
	}
	for _, finding := range findings {
		if slug := FindingSlug(finding); slug != "" && slug != "alpha" {
			t.Fatalf("expected only alpha findings, got %+v", findings)
		}
	}
}

func TestValidateProjectFindsVerifyChecksSectionProblems(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize: %v", err)
	}

	specDir := filepath.Join(testSpecsDir(t, root), "demo")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	specContent := "# Demo\n\n## Goal\nx\n\n## Requirements\n- RQ-001 x\n\n## Acceptance Criteria\n### AC-001 Demo\n- Given x\n- When y\n- Then z\n"
	if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte(specContent), 0o644); err != nil {
		t.Fatalf("WriteFile(spec): %v", err)
	}

	inspectContent := "---\nreport_type: inspect\nslug: demo\nstatus: pass\ndocs_language: en\ngenerated_at: 2026-03-31\n---\n# Inspect Report: demo\n\n## Verdict\n\n- status: pass\n\n## Errors\n\n- none\n"
	if err := os.WriteFile(filepath.Join(specDir, "inspect.md"), []byte(inspectContent), 0o644); err != nil {
		t.Fatalf("WriteFile(inspect): %v", err)
	}

	planDir := filepath.Join(testSpecsDir(t, root), "demo", "plan")
	if err := os.MkdirAll(planDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	tasksContent := "# Tasks\n\n## Phase 1\n- [x] T1.1 done\n\n## Acceptance Coverage\n- AC-001 -> T1.1\n"
	if err := os.WriteFile(filepath.Join(planDir, "tasks.md"), []byte(tasksContent), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks): %v", err)
	}

	// Verify report with no ## Checks section at all
	verifyNoChecks := "---\nreport_type: verify\nslug: demo\nstatus: pass\ndocs_language: en\ngenerated_at: 2026-03-31\n---\n# Verify Report: demo\n\n## Verdict\n\n- status: pass\n- archive_readiness: safe\n\n## Errors\n\n- none\n\n## Not Verified\n\n- none\n\n## Next Step\n\n- safe to archive\n"
	if err := os.WriteFile(filepath.Join(planDir, "verify.md"), []byte(verifyNoChecks), 0o644); err != nil {
		t.Fatalf("WriteFile(verify): %v", err)
	}

	findings, err := ValidateProject(context.Background(), root)
	if err != nil {
		t.Fatalf("ValidateProject: %v", err)
	}

	found := false
	for _, f := range findings {
		if strings.Contains(f.Message, "verify report is missing Checks section") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected 'verify report is missing Checks section' finding, got %+v", findings)
	}
}

func TestValidateProjectFindsVerifyPerACEvidenceProblems(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize: %v", err)
	}

	specDir := filepath.Join(testSpecsDir(t, root), "demo")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	// Spec with two ACs
	specContent := "# Demo\n\n## Goal\nx\n\n## Requirements\n- RQ-001 x\n\n## Acceptance Criteria\n### AC-001 First\n- Given x\n- When y\n- Then z\n\n### AC-002 Second\n- Given a\n- When b\n- Then c\n"
	if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte(specContent), 0o644); err != nil {
		t.Fatalf("WriteFile(spec): %v", err)
	}

	inspectContent := "---\nreport_type: inspect\nslug: demo\nstatus: pass\ndocs_language: en\ngenerated_at: 2026-03-31\n---\n# Inspect Report: demo\n\n## Verdict\n\n- status: pass\n\n## Errors\n\n- none\n"
	if err := os.WriteFile(filepath.Join(specDir, "inspect.md"), []byte(inspectContent), 0o644); err != nil {
		t.Fatalf("WriteFile(inspect): %v", err)
	}

	planDir := filepath.Join(testSpecsDir(t, root), "demo", "plan")
	if err := os.MkdirAll(planDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	tasksContent := "# Tasks\n\n## Phase 1\n- [x] T1.1 done\n- [x] T1.2 done\n\n## Acceptance Coverage\n- AC-001 -> T1.1\n- AC-002 -> T1.2\n"
	if err := os.WriteFile(filepath.Join(planDir, "tasks.md"), []byte(tasksContent), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks): %v", err)
	}

	// Verify report with ## Checks present, AC-001 referenced but AC-002 missing evidence
	verifyContent := "---\nreport_type: verify\nslug: demo\nstatus: pass\ndocs_language: en\ngenerated_at: 2026-03-31\n---\n# Verify Report: demo\n\n## Verdict\n\n- status: pass\n- archive_readiness: safe\n\n## Checks\n\n- task_state: completed=2, open=0\n- acceptance_evidence:\n  - AC-001 -> confirmed via T1.1\n- implementation_alignment:\n  - handler.go matches task description\n\n## Errors\n\n- none\n\n## Not Verified\n\n- none\n\n## Next Step\n\n- safe to archive\n"
	if err := os.WriteFile(filepath.Join(planDir, "verify.md"), []byte(verifyContent), 0o644); err != nil {
		t.Fatalf("WriteFile(verify): %v", err)
	}

	findings, err := ValidateProject(context.Background(), root)
	if err != nil {
		t.Fatalf("ValidateProject: %v", err)
	}

	found := false
	for _, f := range findings {
		if strings.Contains(f.Message, "no evidence line for AC-002") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected evidence finding for AC-002, got %+v", findings)
	}
	// AC-001 should NOT trigger a warning since it has evidence
	for _, f := range findings {
		if strings.Contains(f.Message, "no evidence line for AC-001") {
			t.Fatalf("unexpected evidence warning for AC-001 (it should be covered), got %+v", findings)
		}
	}
}

// TestValidateProjectAllowsPlanOptionalExpressMode guards the express lane:
// spec.md + tasks.md without plan.md must not be reported as an error, since
// plan is opt-in for design-heavy work.
func TestValidateProjectAllowsPlanOptionalExpressMode(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specDir := filepath.Join(testSpecsDir(t, root), "demo")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(specDir) returned error: %v", err)
	}
	specContent := "# Demo\n\n## Goal\nx\n\n## Requirements\n- RQ-001 x\n\n## Acceptance Criteria\n### AC-001 Demo\n- Given x\n- When y\n- Then z\n"
	if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte(specContent), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}
	tasksContent := "# Tasks\n\n## Phase 1: Foundation\n- [ ] T1.1 Do x — outcome: y; Touches: src/demo.go\n\n## Surface Map\n| src/demo.go | T1.1 |\n\n## Acceptance Coverage\n- AC-001 -> T1.1\n"
	if err := os.WriteFile(filepath.Join(specDir, "tasks.md"), []byte(tasksContent), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks) returned error: %v", err)
	}

	findings, err := ValidateProject(context.Background(), root)
	if err != nil {
		t.Fatalf("ValidateProject returned error: %v", err)
	}
	for _, finding := range findings {
		if finding.Level != "error" {
			continue
		}
		if strings.Contains(finding.Message, "without matching plan") {
			t.Fatalf("express mode (no plan.md) must not be an error, got: %s", finding.Message)
		}
		if strings.Contains(finding.Message, "mandatory inspect report") {
			t.Fatalf("plan must not require inspect, got: %s", finding.Message)
		}
	}
}

// TestEmptyTasksWithoutPlanDoesNotReportPlanPhase guards the plan-optional
// express lane: an empty tasks.md without plan.md must not look like a plan
// phase, because plan is opt-in.
func TestEmptyTasksWithoutPlanDoesNotReportPlanPhase(t *testing.T) {
	root := t.TempDir()

	_, err := project.Initialize(root, project.InitOptions{
		InitGit:     false,
		DefaultLang: "en",
		Shell:       "sh",
	})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}

	specDir := filepath.Join(testSpecsDir(t, root), "demo")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(specDir) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte("# Demo\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(specDir, "tasks.md"), []byte("# Tasks\n\n## Phase 1\n\nNo tasks defined yet.\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks) returned error: %v", err)
	}

	state, err := State(context.Background(), root, "demo")
	if err != nil {
		t.Fatalf("State returned error: %v", err)
	}
	if state.Phase == "plan" {
		t.Fatalf("empty tasks without plan.md must not report phase=plan (plan is opt-in), got %+v", state)
	}
	if state.ReadyFor != "tasks" {
		t.Fatalf("expected ready_for=tasks, got %+v", state)
	}
}

func TestStateCountsTaskPhases(t *testing.T) {
	root := t.TempDir()
	_, err := project.Initialize(root, project.InitOptions{InitGit: false, DefaultLang: "en", Shell: "sh"})
	if err != nil {
		t.Fatalf("Initialize returned error: %v", err)
	}
	specDir := filepath.Join(testSpecsDir(t, root), "demo")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(specDir) returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(specDir, "spec.md"), []byte("# Demo\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(spec) returned error: %v", err)
	}
	tasks := `# Tasks

## Phase Contract
- contract notes are not a phase

## Phase 1: Foundation
- [ ] T1.1 one

## Phase 2: Core
- [ ] T2.1 two

## Фаза 3: Проверка
- [ ] T3.1 three
`
	if err := os.WriteFile(filepath.Join(specDir, "tasks.md"), []byte(tasks), 0o644); err != nil {
		t.Fatalf("WriteFile(tasks) returned error: %v", err)
	}

	state, err := State(context.Background(), root, "demo")
	if err != nil {
		t.Fatalf("State returned error: %v", err)
	}
	if state.TasksTotal != 3 {
		t.Fatalf("TasksTotal = %d, want 3", state.TasksTotal)
	}
	if state.TasksPhases != 3 {
		t.Fatalf("TasksPhases = %d, want 3 (Phase Contract must not count)", state.TasksPhases)
	}
}
