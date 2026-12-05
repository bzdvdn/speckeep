package workflow

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
	"speckeep/src/internal/gitutil"
)

type FeatureState struct {
	Slug string `json:"slug"`
	// Phase is the user-facing 2.0 lane: do, card, package, hotfix, archive.
	// ReadyFor is the next internal step and is mapped to a skill by the CLI.
	Phase string `json:"phase"`
	// Card fields are canonical for the one-pass /spk-do lane.
	SpecExists     bool   `json:"spec_exists"`
	CardExists     bool   `json:"card_exists"`
	HotfixExists   bool   `json:"hotfix_exists"`
	InspectExists  bool   `json:"inspect_exists"`
	PlanExists     bool   `json:"plan_exists"`
	TasksExists    bool   `json:"tasks_exists"`
	VerifyExists   bool   `json:"verify_exists"`
	Archived       bool   `json:"archived"`
	InspectPath    string `json:"inspect_path,omitempty"`
	InspectLegacy  bool   `json:"inspect_legacy,omitempty"`
	VerifyPath     string `json:"verify_path,omitempty"`
	InspectStatus  string `json:"inspect_status,omitempty"`
	VerifyStatus   string `json:"verify_status,omitempty"`
	TasksTotal     int    `json:"tasks_total"`
	TasksCompleted int    `json:"tasks_completed"`
	TasksOpen      int    `json:"tasks_open"`
	TasksPhases    int    `json:"tasks_phases"`
	CardPath       string `json:"card_path,omitempty"`
	ReadyFor       string `json:"ready_for,omitempty"`
	Blocked        bool   `json:"blocked"`
	CurrentBranch  string `json:"current_branch,omitempty"`
	BranchMismatch bool   `json:"branch_mismatch,omitempty"`
}

var checkboxPattern = regexp.MustCompile(`^\s*- \[([ x])\]`)

func State(ctx context.Context, root, slug string) (FeatureState, error) {
	if slug == "" {
		return FeatureState{}, ErrSlugEmpty
	}

	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		return FeatureState{}, err
	}

	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		return FeatureState{}, err
	}
	archiveDir, err := cfg.ArchiveDir(root)
	if err != nil {
		return FeatureState{}, err
	}

	specPath, _ := featurepaths.ResolveSpec(specsDir, slug)
	cardPath, cardExists := featurepaths.ResolveTaskCard(specsDir, slug)
	hotfixPath, _ := featurepaths.ResolveHotfix(specsDir, slug)
	inspectPath, inspectLegacyFlat := featurepaths.ResolveInspect(specsDir, slug)
	legacyInspectPath := featurepaths.Inspect(specsDir, slug)
	planPath, _ := featurepaths.ResolvePlan(specsDir, slug)
	tasksPath, _ := featurepaths.ResolveTasksOnly(specsDir, slug)
	verifyPath, _ := featurepaths.ResolveVerify(specsDir, slug)
	archiveSlugDir := filepath.Join(archiveDir, slug)

	state := FeatureState{
		Slug:         slug,
		SpecExists:   fileExists(specPath),
		CardExists:   cardExists,
		CardPath:     cardPath,
		HotfixExists: fileExists(hotfixPath),
		PlanExists:   fileExists(planPath),
		TasksExists:  fileExists(tasksPath),
		VerifyPath:   verifyPath,
	}
	state.InspectExists, state.InspectPath, state.InspectLegacy = existingInspectReportPath(inspectPath, legacyInspectPath)
	if state.InspectExists && inspectLegacyFlat && state.InspectPath == inspectPath {
		state.InspectLegacy = true
	}
	state.VerifyExists = fileExists(verifyPath)

	if state.TasksExists {
		total, completed, open, phases, err := taskCounts(tasksPath)
		if err != nil {
			return FeatureState{}, err
		}
		state.TasksTotal = total
		state.TasksCompleted = completed
		state.TasksOpen = open
		state.TasksPhases = phases
	} else if state.CardExists {
		total, completed, open, phases, err := taskCounts(cardPath)
		if err != nil {
			return FeatureState{}, err
		}
		state.TasksTotal = total
		state.TasksCompleted = completed
		state.TasksOpen = open
		state.TasksPhases = phases
	}

	state.Archived = archiveExists(archiveSlugDir)
	state.InspectStatus, _ = reportStatus(ctx, state.InspectPath)
	state.VerifyStatus, _ = reportStatus(ctx, state.VerifyPath)

	if branch, err := gitutil.CurrentBranch(context.Background(), root); err == nil {
		state.CurrentBranch = branch
		if !state.Archived && (state.SpecExists || state.HotfixExists || state.CardExists) {
			expected := "feature/" + slug
			if !state.SpecExists && state.HotfixExists {
				expected = "hotfix/" + slug
			}
			if branch != expected {
				state.BranchMismatch = true
			}
		}
	}

	inferLifecycle(&state, cfg.Workflow.VerifyRequired())

	return state, nil
}

func States(ctx context.Context, root string) ([]FeatureState, error) {
	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		return nil, err
	}

	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		return nil, err
	}
	archiveDir, err := cfg.ArchiveDir(root)
	if err != nil {
		return nil, err
	}

	slugSet := map[string]struct{}{}
	collectSpecSlugs(slugSet, specsDir)
	collectDirSlugs(slugSet, archiveDir)

	slugs := make([]string, 0, len(slugSet))
	for slug := range slugSet {
		slugs = append(slugs, slug)
	}
	sort.Strings(slugs)

	results := make([]FeatureState, 0, len(slugs))
	for _, slug := range slugs {
		state, err := State(ctx, root, slug)
		if err != nil {
			return nil, err
		}
		results = append(results, state)
	}

	return results, nil
}

// inferLifecycle collapses the old phase chain into the 2.0 lanes:
// do (nothing yet), card, package, hotfix, archive. Package artifacts
// (spec/plan/tasks/verify/inspect) still drive internal readiness, but they
// are not user-facing phases and are mapped to /spk-package or /spk-audit.
func inferLifecycle(state *FeatureState, verifyRequired bool) {
	hasValidInspect := state.InspectExists && ValidStatus(state.InspectStatus)
	hasValidVerify := state.VerifyExists && ValidStatus(state.VerifyStatus)

	switch {
	case state.Archived:
		state.Phase = "archive"
	case state.CardExists && !state.SpecExists && !state.HotfixExists:
		state.Phase = "card"
		switch {
		case state.TasksTotal == 0 || state.TasksOpen > 0:
			state.ReadyFor = "implement"
		case state.VerifyExists && state.VerifyStatus == StatusBlocked:
			state.Phase = "package"
			state.ReadyFor = "verify"
			state.Blocked = true
		case state.VerifyExists && state.VerifyStatus == StatusConcerns:
			state.Phase = "package"
			state.ReadyFor = "verify"
		case state.VerifyExists && state.VerifyStatus == StatusPass:
			state.ReadyFor = "archive"
		case state.VerifyExists && !hasValidVerify:
			state.Phase = "package"
			state.ReadyFor = "verify"
		case !verifyRequired:
			state.ReadyFor = "archive"
		case !hasValidVerify:
			state.Phase = "package"
			state.ReadyFor = "verify"
		default:
			state.Phase = "package"
			state.ReadyFor = "verify"
		}
	case !state.SpecExists && state.HotfixExists:
		state.Phase = "hotfix"
		switch {
		case !hasValidVerify:
			state.ReadyFor = "hotfix"
		case state.VerifyStatus == StatusBlocked:
			state.ReadyFor = "hotfix"
			state.Blocked = true
		default:
			state.ReadyFor = "archive"
		}
	case !state.SpecExists:
		state.Phase = "do"
		state.ReadyFor = "do"
	case state.InspectExists && !hasValidInspect:
		state.Phase = "package"
		state.ReadyFor = "inspect"
		state.Blocked = true
	case state.InspectStatus == StatusBlocked:
		state.Phase = "package"
		state.ReadyFor = "inspect"
		state.Blocked = true
	case !state.TasksExists || state.TasksTotal == 0:
		// Plan is opt-in and does not gate the package lane.
		state.Phase = "package"
		state.ReadyFor = "tasks"
	case state.TasksOpen > 0:
		state.Phase = "package"
		state.ReadyFor = "implement"
	case state.VerifyExists && state.VerifyStatus == StatusBlocked:
		state.Phase = "package"
		state.ReadyFor = "verify"
		state.Blocked = true
	case state.VerifyExists && state.VerifyStatus == StatusConcerns:
		state.Phase = "package"
		state.ReadyFor = "verify"
	case state.VerifyExists && state.VerifyStatus == StatusPass:
		state.Phase = "package"
		state.ReadyFor = "archive"
	case state.VerifyExists && !hasValidVerify:
		state.Phase = "package"
		state.ReadyFor = "verify"
	case !verifyRequired:
		// Verify is optional: a complete task set is ready to archive,
		// unless a (non-pass) verify report explicitly vetoes it.
		state.Phase = "package"
		state.ReadyFor = "archive"
	case !hasValidVerify:
		state.Phase = "package"
		state.ReadyFor = "verify"
	default:
		state.Phase = "package"
		state.ReadyFor = "verify"
	}

	if state.CardExists && !state.SpecExists && !state.HotfixExists && !state.Archived {
		state.Phase = "card"
	}
	if state.BranchMismatch && !state.Archived {
		state.Blocked = true
	}
}

func reportStatus(ctx context.Context, path string) (string, error) {
	if path == "" || !fileExists(path) {
		return "", nil
	}

	report, err := ParseReport(ctx, path)
	if err != nil {
		return "", err
	}
	return report.Status, nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func archiveExists(path string) bool {
	entries, err := os.ReadDir(path)
	if err != nil {
		return false
	}
	return len(entries) > 0
}

var phaseHeadingPattern = regexp.MustCompile(`^##\s+(?i:phase|фаза|этап)\s*№?\s*[0-9]+`)

func taskCounts(path string) (total int, completed int, open int, phases int, err error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("read tasks file: %w", err)
	}

	lines := regexp.MustCompile(`\r?\n`).Split(string(content), -1)
	for _, line := range lines {
		if phaseHeadingPattern.MatchString(line) {
			phases++
		}
		match := checkboxPattern.FindStringSubmatch(line)
		if len(match) == 0 {
			continue
		}
		total++
		if match[1] == "x" {
			completed++
		}
		if match[1] == " " {
			open++
		}
	}

	return total, completed, open, phases, nil
}

func existingInspectReportPath(canonicalPath, legacyPath string) (bool, string, bool) {
	switch {
	case fileExists(canonicalPath):
		return true, canonicalPath, false
	case fileExists(legacyPath):
		return true, legacyPath, true
	default:
		return false, canonicalPath, false
	}
}

func collectSpecSlugs(slugSet map[string]struct{}, dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if entry.IsDir() {
			if specDirHasArtifacts(filepath.Join(dir, entry.Name())) {
				slugSet[entry.Name()] = struct{}{}
			}
			continue
		}
		name := entry.Name()
		if slug, ok := legacySpecArtifactSlug(name); ok {
			slugSet[slug] = struct{}{}
		}
	}
}

func specDirHasArtifacts(dir string) bool {
	for _, name := range []string{"spec.md", "do.md", "task.md", "inspect.md", "summary.md", "hotfix.md"} {
		if fileExists(filepath.Join(dir, name)) {
			return true
		}
	}
	return false
}

func legacySpecArtifactSlug(name string) (string, bool) {
	if !strings.HasSuffix(name, ".md") {
		return "", false
	}
	switch {
	case strings.HasSuffix(name, ".inspect.md"):
		return strings.TrimSuffix(name, ".inspect.md"), true
	case strings.HasSuffix(name, ".summary.md"):
		return strings.TrimSuffix(name, ".summary.md"), true
	case strings.HasSuffix(name, ".hotfix.md"):
		return strings.TrimSuffix(name, ".hotfix.md"), true
	default:
		return strings.TrimSuffix(name, ".md"), true
	}
}

func collectDirSlugs(slugSet map[string]struct{}, dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		slugSet[entry.Name()] = struct{}{}
	}
}
