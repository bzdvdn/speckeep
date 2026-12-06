package workflow

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
	"speckeep/src/internal/modules"
	"speckeep/src/internal/tasks"
	"speckeep/src/internal/trace"
)

// FixAction is one diagnosed drift item.
type FixAction struct {
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Auto    bool     `json:"auto"`
	Applied bool     `json:"applied,omitempty"`
	Command string   `json:"command,omitempty"`
	Paths   []string `json:"paths,omitempty"`
}

// FixReport is the result of a `speckeep fix` run.
type FixReport struct {
	Slug    string      `json:"slug"`
	DryRun  bool        `json:"dry_run"`
	Changed bool        `json:"changed"`
	Auto    []FixAction `json:"auto,omitempty"`
	Manual  []FixAction `json:"manual,omitempty"`
}

// FixFeature diagnoses the safe drift around a feature and, when apply is set,
// repairs only declaration-level items: Scope In: entries that already list a
// real Touches path, and a stale or missing worktree baseline. Everything that
// would invent content or rewrite evidence stays manual.
func FixFeature(ctx context.Context, root, slug string, apply bool) (FixReport, error) {
	cfg, err := config.Load(ctx, root)
	if err != nil {
		return FixReport{}, err
	}
	if state, stateErr := State(ctx, root, slug); stateErr == nil && state.Archived {
		return FixReport{}, fmt.Errorf("feature %s is already archived — nothing to fix", slug)
	}
	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		return FixReport{}, err
	}
	cardPath, ok := featurepaths.ResolveTaskCard(specsDir, slug)
	if !ok {
		if tasksPath, _ := featurepaths.ResolveTasksOnly(specsDir, slug); fileExists(tasksPath) {
			cardPath, ok = tasksPath, true
		}
	}
	if !ok {
		return FixReport{}, fmt.Errorf("no card or tasks.md found for %s", slug)
	}
	doc, err := tasks.Parse(cardPath)
	if err != nil {
		return FixReport{}, err
	}

	report := FixReport{Slug: slug, DryRun: !apply}
	text := strings.Join(doc.Lines, "\n")
	refs := uniqueStrings(extractTouchesRefs(text))

	// Scope drift: a Touches: path that Scope In: does not name yet.
	outside := doc.OutsideScope(refs)
	if len(outside) > 0 {
		action := FixAction{
			Code:    "scope_missing_paths",
			Message: fmt.Sprintf("Touches: paths outside Scope In: %s", strings.Join(outside, ", ")),
			Auto:    true,
			Paths:   outside,
		}
		if apply {
			if added := addScopePaths(doc, outside); len(added) > 0 {
				action.Applied = true
				action.Message = fmt.Sprintf("added %s to Scope In:", strings.Join(added, ", "))
			}
		}
		report.Auto = append(report.Auto, action)
	}

	// Baseline drift: only worktree baselines can be recomputed honestly. A
	// commit SHA or branch is the human's statement, not ours.
	if baseline, line := docBaseline(doc); naiveWorktreeBaseline(baseline) && len(refs) > 0 {
		digest, digestErr := worktreeDigest(root, refs)
		if digestErr == nil {
			value := worktreeBaselinePrefix + digest
			stale := baseline != "" && baseline != value
			missing := baseline == ""
			if stale || missing {
				code, message := "baseline_stale", "worktree baseline is out of date"
				if missing && line < 0 {
					code, message = "baseline_missing", "card has no Baseline: line"
				}
				action := FixAction{Code: code, Message: message, Auto: true}
				if apply {
					setBaseline(doc, value)
					action.Applied = true
					action.Message += " — recorded " + shortDigest(value)
				}
				report.Auto = append(report.Auto, action)
			}
		}
	}

	// History: a touched module without a fragment for this card.
	for _, module := range modulesForRefs(root, refs) {
		if moduleHasFragment(root, module, slug) {
			continue
		}
		report.Manual = append(report.Manual, FixAction{
			Code:    "history_missing",
			Message: fmt.Sprintf("module %s has no module-context/changelog/ fragment for this card", module.Path),
			Command: "/spk-module-changes " + slug,
		})
	}

	// Evidence that no longer points anywhere.
	if entries, traceErr := trace.ParseTasks(ctx, root, slug); traceErr == nil {
		for _, entry := range entries {
			for _, problem := range trace.CheckEntry(root, entry) {
				report.Manual = append(report.Manual, FixAction{
					Code:    "proof_" + problem.Kind,
					Message: problem.Message,
					Command: fmt.Sprintf("speckeep task reopen %s %s", slug, entry.TaskID),
				})
			}
		}
	}

	// Branch policy and readiness are reported, never rewritten.
	if state, stateErr := State(ctx, root, slug); stateErr == nil {
		if state.BranchMismatch {
			report.Manual = append(report.Manual, FixAction{
				Code:    "branch_mismatch",
				Message: fmt.Sprintf("on %s, expected feature/%s", state.CurrentBranch, slug),
				Command: "git switch -c feature/" + slug,
			})
		}
	}
	// Section readiness applies to the one-pass card; tasks.md in the package
	// lane has no Goal/Acceptance sections of its own.
	if missing := missingCardSections(cfg, text); len(missing) > 0 && strings.HasSuffix(cardPath, "do.md") {
		report.Manual = append(report.Manual, FixAction{
			Code:    "card_sections_missing",
			Message: "card is missing " + strings.Join(missing, ", "),
		})
	}

	report.Manual = sortActions(report.Manual)
	if apply && doc.Modified {
		if err := doc.Save(); err != nil {
			return report, err
		}
		report.Changed = true
	}
	return report, nil
}

func naiveWorktreeBaseline(value string) bool {
	return value == "" || strings.HasPrefix(value, worktreeBaselinePrefix)
}

func docBaseline(doc *tasks.Document) (string, int) {
	for i, line := range doc.Lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "Baseline:") {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, "Baseline:")), i
		}
	}
	return "", -1
}

// addScopePaths appends refs to the In: line of the Scope section. It returns
// the refs it actually added.
func addScopePaths(doc *tasks.Document, refs []string) []string {
	heading := -1
	for i, line := range doc.Lines {
		if tasks.IsScopeHeading(line) {
			heading = i
			break
		}
	}
	if heading < 0 {
		return nil
	}
	for i := heading + 1; i < len(doc.Lines); i++ {
		trimmedLine := doc.Lines[i]
		trimmed := strings.TrimSpace(trimmedLine)
		if strings.HasPrefix(trimmed, "#") {
			return nil
		}
		candidate := strings.TrimSpace(strings.TrimLeft(trimmed, "-*"))
		if len(candidate) < 3 || !strings.EqualFold(candidate[:3], "in:") {
			continue
		}
		existing := strings.ToLower(trimmedLine)
		var added []string
		for _, ref := range refs {
			if strings.Contains(existing, strings.ToLower(strings.TrimSuffix(ref, "/"))) {
				continue
			}
			added = append(added, ref)
		}
		if len(added) == 0 {
			return nil
		}
		doc.Lines[i] = strings.TrimRight(trimmedLine, " ,") + ", " + strings.Join(added, ", ")
		doc.Modified = true
		return added
	}
	return nil
}

func setBaseline(doc *tasks.Document, value string) {
	for i, line := range doc.Lines {
		if strings.HasPrefix(strings.TrimSpace(line), "Baseline:") {
			doc.Lines[i] = "Baseline: " + value
			doc.Modified = true
			return
		}
	}
	for i, line := range doc.Lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		rest := append([]string{}, doc.Lines[i+1:]...)
		doc.Lines = append(doc.Lines[:i+1], append([]string{"Baseline: " + value}, rest...)...)
		doc.Modified = true
		return
	}
}

func shortDigest(value string) string {
	value = strings.TrimPrefix(value, worktreeBaselinePrefix)
	if len(value) > 12 {
		value = value[:12]
	}
	return worktreeBaselinePrefix + value
}

func modulesForRefs(root string, refs []string) []modules.Module {
	var out []modules.Module
	seen := map[string]bool{}
	for _, ref := range refs {
		module, err := modules.Resolve(root, ref)
		if err != nil || module.IsRoot() || seen[module.Path] {
			continue
		}
		seen[module.Path] = true
		out = append(out, module)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func moduleHasFragment(root string, module modules.Module, slug string) bool {
	if module.HistoryDir == "" {
		return false
	}
	return hasFragmentCard(filepath.Join(root, filepath.FromSlash(module.HistoryDir)), slug)
}

func hasFragmentCard(historyDir, slug string) bool {
	entries, err := os.ReadDir(historyDir)
	if err != nil {
		return false
	}
	want := strings.ToLower(strings.TrimSpace(slug))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(historyDir, entry.Name()))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			trimmed := strings.TrimSpace(line)
			lower := strings.ToLower(trimmed)
			if !strings.HasPrefix(lower, "card:") {
				continue
			}
			if strings.ToLower(strings.TrimSpace(trimmed[len("card:"):])) == want {
				return true
			}
		}
	}
	return false
}

func missingCardSections(cfg config.Config, text string) []string {
	goal, acceptance, scope, tasksHeading, _ := cardSections(cfg.Language.Docs)
	var missing []string
	for _, section := range []string{goal, acceptance, scope, tasksHeading} {
		if !hasHeading(text, section) || strings.TrimSpace(markdownSection(text, section)) == "" {
			missing = append(missing, section)
		}
	}
	return missing
}

func sortActions(actions []FixAction) []FixAction {
	sort.Slice(actions, func(i, j int) bool { return actions[i].Code < actions[j].Code })
	return actions
}
