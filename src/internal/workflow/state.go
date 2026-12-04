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
	Slug           string `json:"slug"`
	Phase          string `json:"phase"`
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
		total, completed, open, err := taskCounts(tasksPath)
		if err != nil {
			return FeatureState{}, err
		}
		state.TasksTotal = total
		state.TasksCompleted = completed
		state.TasksOpen = open
	} else if state.CardExists {
		total, completed, open, err := taskCounts(cardPath)
		if err != nil {
			return FeatureState{}, err
		}
		state.TasksTotal = total
		state.TasksCompleted = completed
		state.TasksOpen = open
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
			if branch != expected && branch != "main" && branch != "master" {
				state.BranchMismatch = true
			}
			if state.CardExists && !state.SpecExists && branch != expected {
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
			state.Phase = "verify"
			state.ReadyFor = "verify"
			state.Blocked = true
		case state.VerifyExists && state.VerifyStatus == StatusConcerns:
			state.Phase = "verify"
			state.ReadyFor = "verify"
		case state.VerifyExists && state.VerifyStatus == StatusPass:
			state.ReadyFor = "archive"
		case state.VerifyExists && !hasValidVerify:
			state.Phase = "verify"
			state.ReadyFor = "verify"
		case !verifyRequired:
			state.ReadyFor = "archive"
		case !hasValidVerify:
			state.Phase = "verify"
			state.ReadyFor = "verify"
		default:
			state.Phase = "verify"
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
		state.Phase = "constitution"
		state.ReadyFor = "spec"
		state.Blocked = true
	case state.InspectExists && !hasValidInspect:
		state.Phase = "inspect"
		state.ReadyFor = "inspect"
		state.Blocked = true
	case state.InspectStatus == StatusBlocked:
		state.Phase = "inspect"
		state.ReadyFor = "inspect"
		state.Blocked = true
	case !state.PlanExists && !state.TasksExists:
		if hasValidInspect {
			state.Phase = "inspect"
		} else {
			state.Phase = "spec"
		}
		// Plan is opt-in for complex features; the default next step after
		// spec/inspect is tasks (express lane).
		state.ReadyFor = "tasks"
	case !state.TasksExists:
		if state.PlanExists {
			state.Phase = "plan"
		} else if hasValidInspect {
			state.Phase = "inspect"
		} else {
			state.Phase = "spec"
		}
		state.ReadyFor = "tasks"
	case state.TasksTotal == 0:
		// tasks.md exists but contains no checkboxes — treat as empty/incomplete
		if state.PlanExists {
			state.Phase = "plan"
		} else if hasValidInspect {
			state.Phase = "inspect"
		} else {
			state.Phase = "spec"
		}
		state.ReadyFor = "tasks"
	case state.TasksOpen > 0:
		state.Phase = "implement"
		state.ReadyFor = "implement"
	case state.VerifyExists && state.VerifyStatus == StatusBlocked:
		state.Phase = "verify"
		state.ReadyFor = "verify"
		state.Blocked = true
	case state.VerifyExists && state.VerifyStatus == StatusConcerns:
		state.Phase = "verify"
		state.ReadyFor = "verify"
	case state.VerifyExists && state.VerifyStatus == StatusPass:
		state.Phase = "verify"
		state.ReadyFor = "archive"
	case state.VerifyExists && !hasValidVerify:
		state.Phase = "verify"
		state.ReadyFor = "verify"
	case !verifyRequired:
		// Verify is optional: a complete task set is ready to archive,
		// unless a (non-pass) verify report explicitly vetoes it.
		state.Phase = "implement"
		state.ReadyFor = "archive"
	case !hasValidVerify:
		state.Phase = "verify"
		state.ReadyFor = "verify"
	default:
		state.Phase = "verify"
		state.ReadyFor = "verify"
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

func taskCounts(path string) (total int, completed int, open int, err error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("read tasks file: %w", err)
	}

	lines := regexp.MustCompile(`\r?\n`).Split(string(content), -1)
	for _, line := range lines {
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

	return total, completed, open, nil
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
	for _, name := range []string{"spec.md", "task.md", "inspect.md", "summary.md", "hotfix.md"} {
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
