package workflow

import (
	"os"
	"regexp"
	"strings"

	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
)

// TaskBrief is the slice of a card or package needed to start the next task
// without opening the whole artifact: the Goal, the Out line, and the
// acceptance criteria mapped to the task by Acceptance Coverage.
type TaskBrief struct {
	Goal       string   `json:"goal,omitempty"`
	Out        string   `json:"out,omitempty"`
	Acceptance []string `json:"acceptance,omitempty"`
}

var (
	briefACPattern   = regexp.MustCompile(`AC-[0-9][0-9][0-9]`)
	briefTaskPattern = regexp.MustCompile(`T[0-9]+\.[0-9]+`)
)

// NextTaskBrief reads the feature's card (do.md) or package (spec.md +
// tasks.md) and extracts the context for taskID. Missing files return an
// empty brief; the caller keeps the rest of the resume packet.
func NextTaskBrief(cfg config.Config, root, slug, taskID string) TaskBrief {
	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		return TaskBrief{}
	}

	goal, acceptance, _, _, coverage := cardSections(cfg.Language.Docs)
	for _, path := range []string{
		featurepaths.DoCard(specsDir, slug),
		featurepaths.LegacyTaskCard(specsDir, slug),
	} {
		if data, err := os.ReadFile(path); err == nil {
			return parseNextTaskBrief(string(data), goal, acceptance, coverage, taskID)
		}
	}

	sections := docsSections(cfg.Language.Docs)
	var specText, tasksText string
	for _, path := range []string{
		featurepaths.Spec(specsDir, slug),
		featurepaths.LegacySpec(specsDir, slug),
	} {
		if data, err := os.ReadFile(path); err == nil {
			specText = string(data)
			break
		}
	}
	for _, path := range []string{
		featurepaths.Tasks(specsDir, slug),
		featurepaths.LegacyTasks(specsDir, slug),
	} {
		if data, err := os.ReadFile(path); err == nil {
			tasksText = string(data)
			break
		}
	}
	return parseNextTaskBriefParts(
		markdownSection(specText, sections.Goal),
		markdownSection(specText, sections.Acceptance),
		markdownSection(tasksText, sections.Coverage),
		taskID,
	)
}

func parseNextTaskBrief(text, goalSection, acceptanceSection, coverageSection, taskID string) TaskBrief {
	return parseNextTaskBriefParts(
		markdownSection(text, goalSection),
		markdownSection(text, acceptanceSection),
		markdownSection(text, coverageSection),
		taskID,
	)
}

func parseNextTaskBriefParts(goalBody, acceptanceBody, coverageBody, taskID string) TaskBrief {
	brief := TaskBrief{}

	var goalLines []string
	for _, line := range strings.Split(normalizeMarkdown(goalBody), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		lower := strings.ToLower(trimmed)
		if strings.HasPrefix(lower, "out:") || strings.HasPrefix(lower, "out of scope:") {
			if idx := strings.Index(trimmed, ":"); idx >= 0 {
				brief.Out = strings.TrimSpace(trimmed[idx+1:])
			}
			continue
		}
		goalLines = append(goalLines, trimmed)
	}
	brief.Goal = strings.Join(goalLines, " ")

	acMap := map[string]string{}
	var acOrder []string
	for _, line := range strings.Split(normalizeMarkdown(acceptanceBody), "\n") {
		trimmed := strings.TrimSpace(line)
		trimmed = strings.TrimPrefix(trimmed, "- ")
		trimmed = strings.TrimPrefix(trimmed, "* ")
		ids := briefACPattern.FindAllString(trimmed, -1)
		if len(ids) == 0 {
			continue
		}
		if _, exists := acMap[ids[0]]; !exists {
			acMap[ids[0]] = strings.TrimSpace(trimmed)
			acOrder = append(acOrder, ids[0])
		}
	}

	taskACs := map[string]bool{}
	hasCoverage := false
	for _, line := range strings.Split(normalizeMarkdown(coverageBody), "\n") {
		arrow := strings.Index(line, "->")
		if arrow < 0 {
			arrow = strings.Index(line, "→")
		}
		if arrow < 0 {
			continue
		}
		hasCoverage = true
		acIDs := briefACPattern.FindAllString(line[:arrow], -1)
		taskIDs := briefTaskPattern.FindAllString(line[arrow:], -1)
		for _, id := range taskIDs {
			if id != taskID {
				continue
			}
			for _, ac := range acIDs {
				taskACs[ac] = true
			}
		}
	}

	if len(taskACs) > 0 {
		for _, id := range acOrder {
			if taskACs[id] {
				brief.Acceptance = append(brief.Acceptance, acMap[id])
			}
		}
	} else if !hasCoverage {
		for _, id := range acOrder {
			brief.Acceptance = append(brief.Acceptance, acMap[id])
		}
	}
	return brief
}
