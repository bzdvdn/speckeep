package cli

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"speckeep/src/internal/archivepath"
	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
	"speckeep/src/internal/workflow"
)

var acLinePattern = regexp.MustCompile(`AC-[0-9][0-9][0-9]`)

// cleanupArchiveDir removes a failed snapshot and any date directory it left.
func cleanupArchiveDir(archiveDir, snapshotDir string) {
	_ = os.RemoveAll(snapshotDir)
	archivepath.RemoveEmptyParents(archiveDir, snapshotDir)
}

// featureDigest extracts the human goal and acceptance criteria from the card
// (do.md) or the package spec.
func featureDigest(cfg config.Config, root, slug string) (string, []string, []string) {
	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		return "", nil, nil
	}
	source, ok := featurepaths.ResolveTaskCard(specsDir, slug)
	if !ok {
		if specPath, specOK := featurepaths.ResolveSpec(specsDir, slug); specOK {
			source, ok = specPath, true
		}
	}
	if !ok {
		return "", nil, nil
	}
	content, err := os.ReadFile(source)
	if err != nil {
		return "", nil, nil
	}
	text := string(content)
	return goalFromMarkdown(text), acceptanceLines(text), droppedLines(text)
}

func goalFromMarkdown(text string) string {
	inGoal := false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			heading := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(trimmed, "##")))
			inGoal = heading == "goal" || heading == "цель"
			continue
		}
		if !inGoal {
			continue
		}
		value := strings.TrimSpace(strings.TrimLeft(trimmed, "-*"))
		if value == "" || strings.HasPrefix(strings.ToLower(value), "out:") {
			continue
		}
		return value
	}
	return ""
}

func acceptanceLines(text string) []string {
	var out []string
	seen := map[string]bool{}
	inAcceptance := false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			heading := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(trimmed, "##")))
			inAcceptance = strings.HasPrefix(heading, "acceptance criteria") || strings.HasPrefix(heading, "критерии")
			continue
		}
		if !inAcceptance || !acLinePattern.MatchString(line) {
			continue
		}
		value := strings.TrimSpace(strings.TrimLeft(trimmed, "-*"))
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

func generateArchiveSummary(path, slug, status, reason string, state workflow.FeatureState, files []string, cfg config.Config, compact bool, branch, headSHA, goal string, acs, dropped []string) error {
	var sb strings.Builder

	sb.WriteString("---\n")
	sb.WriteString("report_type: archive_summary\n")
	sb.WriteString(fmt.Sprintf("slug: %s\n", slug))
	sb.WriteString(fmt.Sprintf("status: %s\n", status))
	if reason != "" {
		sb.WriteString(fmt.Sprintf("reason: %s\n", reason))
	}
	sb.WriteString(fmt.Sprintf("docs_language: %s\n", cfg.Language.Docs))
	sb.WriteString(fmt.Sprintf("archived_at: %s\n", time.Now().Format(time.RFC3339)))
	sb.WriteString(fmt.Sprintf("goal: %s\n", yamlScalar(goal)))
	if compact {
		sb.WriteString("mode: compact\n")
	}
	sb.WriteString("---\n\n")

	sb.WriteString(fmt.Sprintf("# Archive Summary: %s\n\n", slug))
	sb.WriteString(fmt.Sprintf("- archived_at: %s\n", time.Now().Format("2006-01-02")))
	sb.WriteString(fmt.Sprintf("- status: %s\n", status))
	if reason != "" {
		sb.WriteString(fmt.Sprintf("- reason: %s\n", reason))
	}
	if goal != "" {
		sb.WriteString(fmt.Sprintf("- goal: %s\n", goal))
	}
	sb.WriteString("\n")

	sb.WriteString("## What shipped\n\n")
	if len(acs) == 0 {
		sb.WriteString("- See the archived artifacts for details.\n")
	} else {
		for _, ac := range acs {
			sb.WriteString(fmt.Sprintf("- %s\n", ac))
		}
	}
	sb.WriteString("\n")

	if len(dropped) > 0 {
		sb.WriteString("## Dropped\n\n")
		for _, entry := range dropped {
			sb.WriteString(fmt.Sprintf("- %s\n", entry))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Status\n\n")
	sb.WriteString(fmt.Sprintf("- tasks: %d/%d completed\n", state.TasksCompleted, state.TasksTotal))
	if state.VerifyExists {
		sb.WriteString(fmt.Sprintf("- verify: %s\n", state.VerifyStatus))
	} else {
		sb.WriteString("- verify: skipped (optional)\n")
	}
	sb.WriteString("\n")

	sb.WriteString("## Snapshot\n\n")
	// The snapshot path is the directory summary.md lives in; storing it
	// would go stale after migrate --archive-layout.
	if compact {
		sb.WriteString("- mode: compact — summary.md + `snapshot.sha` git pointer\n")
		if branch != "" {
			sb.WriteString(fmt.Sprintf("- branch: `%s`\n", branch))
		}
		if headSHA != "" {
			sb.WriteString(fmt.Sprintf("- sha: `%s`\n", headSHA))
		}
		sb.WriteString("- note: artifact history lives in git; restore uses `speckeep archive --restore` (git show)\n")
	} else {
		sb.WriteString("- mode: move-based (active files removed after archive)\n")
	}
	sb.WriteString("\n")

	sb.WriteString("## Evidence\n\n")
	if state.VerifyExists {
		sb.WriteString("See verify.md for detailed verification evidence.\n")
	} else {
		artifact := "`Proof:` lines of tasks.md"
		if state.CardExists && !state.SpecExists {
			artifact = "`Proof:` lines of do.md"
		}
		sb.WriteString("Verify phase skipped (optional); evidence is in the " + artifact + ".\n")
	}
	sb.WriteString("\n")

	sb.WriteString("## Contents\n\n")
	for _, f := range files {
		sb.WriteString(fmt.Sprintf("- %s\n", f))
	}
	sb.WriteString("\n")

	return os.WriteFile(path, []byte(sb.String()), 0o644)
}

func yamlScalar(value string) string {
	if value == "" {
		return `""`
	}
	return fmt.Sprintf("%q", value)
}

// droppedLines reads the ## Dropped section of a card so the archive summary
// keeps the reasons instead of silently losing work that was not shipped.
func droppedLines(text string) []string {
	var out []string
	inSection := false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			title := strings.ToLower(strings.TrimSpace(strings.TrimLeft(trimmed, "#")))
			inSection = strings.HasPrefix(title, "dropped") || strings.HasPrefix(title, "отброшено") || strings.HasPrefix(title, "снято")
			continue
		}
		if !inSection {
			continue
		}
		value := strings.TrimSpace(strings.TrimLeft(trimmed, "-*"))
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}
