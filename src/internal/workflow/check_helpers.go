package workflow

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"speckeep/src/internal/featurepaths"
)

func resolveUserPath(root, value string) (string, string) {
	display := filepath.ToSlash(strings.TrimSpace(value))
	if filepath.IsAbs(value) {
		return display, value
	}
	return display, filepath.Join(root, filepath.FromSlash(value))
}

func joinDisplay(parts ...string) string {
	return filepath.ToSlash(filepath.Join(parts...))
}

func absFromRoot(root, rel string) string {
	if filepath.IsAbs(rel) {
		return rel
	}
	return filepath.Join(root, filepath.FromSlash(rel))
}

func resolveSpecDisplayPath(root, specsDir, slug string) (string, string) {
	display := joinDisplay(specsDir, slug, "spec.md")
	abs := absFromRoot(root, display)
	if fileExists(abs) {
		return display, abs
	}
	legacyDisplay := joinDisplay(specsDir, slug+".md")
	legacyAbs := absFromRoot(root, legacyDisplay)
	if fileExists(legacyAbs) {
		return legacyDisplay, legacyAbs
	}
	return display, abs
}

func resolveHotfixDisplayPath(root, specsDir, slug string) (string, string) {
	display := joinDisplay(specsDir, slug, "hotfix.md")
	abs := absFromRoot(root, display)
	if fileExists(abs) {
		return display, abs
	}
	legacyDisplay := joinDisplay(specsDir, slug+".hotfix.md")
	legacyAbs := absFromRoot(root, legacyDisplay)
	if fileExists(legacyAbs) {
		return legacyDisplay, legacyAbs
	}
	return display, abs
}

func resolveInspectDisplayPath(root, specsDir, slug string) (string, string) {
	display := joinDisplay(specsDir, slug, "inspect.md")
	abs := absFromRoot(root, display)
	if fileExists(abs) {
		return display, abs
	}
	legacyDisplay := joinDisplay(specsDir, slug+".inspect.md")
	legacyAbs := absFromRoot(root, legacyDisplay)
	if fileExists(legacyAbs) {
		return legacyDisplay, legacyAbs
	}
	return display, abs
}

func resolvePlanDisplayPath(root, specsDir, slug string) (string, string) {
	return resolveFeatureArtifactPath(root, featurepaths.Plan(specsDir, slug), featurepaths.LegacyPlan(specsDir, slug))
}

func resolveTasksDisplayPath(root, specsDir, slug string) (string, string) {
	display, abs := resolveFeatureArtifactPath(root, featurepaths.Tasks(specsDir, slug), featurepaths.LegacyTasks(specsDir, slug))
	if fileExists(abs) {
		return display, abs
	}
	cardDisplay := filepath.ToSlash(featurepaths.DoCard(specsDir, slug))
	cardAbs := absFromRoot(root, cardDisplay)
	if fileExists(cardAbs) {
		return cardDisplay, cardAbs
	}
	legacyDisplay := filepath.ToSlash(featurepaths.LegacyTaskCard(specsDir, slug))
	legacyAbs := absFromRoot(root, legacyDisplay)
	if fileExists(legacyAbs) {
		return legacyDisplay, legacyAbs
	}
	return cardDisplay, cardAbs
}

func resolveCardDisplayPath(root, specsDir, slug string) (string, string) {
	cardDisplay := filepath.ToSlash(featurepaths.DoCard(specsDir, slug))
	cardAbs := absFromRoot(root, cardDisplay)
	if fileExists(cardAbs) {
		return cardDisplay, cardAbs
	}
	legacyDisplay := filepath.ToSlash(featurepaths.LegacyTaskCard(specsDir, slug))
	legacyAbs := absFromRoot(root, legacyDisplay)
	if fileExists(legacyAbs) {
		return legacyDisplay, legacyAbs
	}
	return cardDisplay, cardAbs
}

func resolveDataModelDisplayPath(root, specsDir, slug string) (string, string) {
	return resolveFeatureArtifactPath(root, featurepaths.DataModel(specsDir, slug), featurepaths.LegacyDataModel(specsDir, slug))
}

func resolveContractsDisplayPath(root, specsDir, slug string) (string, string) {
	return resolveFeatureArtifactDirPath(root, featurepaths.ContractsDir(specsDir, slug), featurepaths.LegacyContractsDir(specsDir, slug))
}

func resolveFeatureArtifactPath(root, canonicalPath, legacyPath string) (string, string) {
	canonicalDisplay := filepath.ToSlash(canonicalPath)
	canonicalAbs := absFromRoot(root, canonicalDisplay)
	if fileExists(canonicalAbs) {
		return canonicalDisplay, canonicalAbs
	}
	legacyDisplay := filepath.ToSlash(legacyPath)
	legacyAbs := absFromRoot(root, legacyDisplay)
	if fileExists(legacyAbs) {
		return legacyDisplay, legacyAbs
	}
	return canonicalDisplay, canonicalAbs
}

func resolveFeatureArtifactDirPath(root, canonicalPath, legacyPath string) (string, string) {
	canonicalDisplay := filepath.ToSlash(canonicalPath)
	canonicalAbs := absFromRoot(root, canonicalDisplay)
	if isDir(canonicalAbs) {
		return canonicalDisplay, canonicalAbs
	}
	legacyDisplay := filepath.ToSlash(legacyPath)
	legacyAbs := absFromRoot(root, legacyDisplay)
	if isDir(legacyAbs) {
		return legacyDisplay, legacyAbs
	}
	return canonicalDisplay, canonicalAbs
}

func checkFile(result *CheckResult, displayPath, absolutePath string) {
	if fileExists(absolutePath) {
		result.AddStructuredOK("file_present", CategoryReadiness, displayPath, displayPath)
		return
	}
	result.AddStructuredError("file_missing", CategoryReadiness, displayPath, fmt.Sprintf("missing %s", displayPath))
}

func checkOptionalFile(result *CheckResult, displayPath, absolutePath, missingMsg string) {
	if fileExists(absolutePath) {
		result.AddStructuredOK("file_present", CategoryReadiness, displayPath, displayPath)
		return
	}
	result.AddStructuredWarn("optional_file_missing", CategoryReadiness, displayPath, missingMsg)
}

func checkPattern(result *CheckResult, content, pattern, label string) {
	if regexp.MustCompile(pattern).FindStringIndex(content) != nil {
		result.AddStructuredOK("pattern_present", CategoryStructure, "", label)
		return
	}
	result.AddStructuredError("pattern_missing", CategoryStructure, "", label)
}

func checkHeading(result *CheckResult, content, section, label string) {
	if hasHeading(content, section) {
		result.AddStructuredOK("pattern_present", CategoryStructure, "", label)
		return
	}
	result.AddStructuredError("pattern_missing", CategoryStructure, "", label)
}

// legacySectionAliases maps canonical English headings to the old localized
// headings kept in pre-2.2 Russian artifacts. New files always use the
// canonical English heading; the aliases only keep existing cards/specs
// readable during `check`.
var legacySectionAliases = map[string][]string{
	"Goal":                    {"Цель"},
	"Acceptance Criteria":     {"Критерии приемки"},
	"Scope":                   {"Границы"},
	"Tasks":                   {"Задачи"},
	"Acceptance Coverage":     {"Покрытие критериев приемки"},
	"Context":                 {"Контекст"},
	"Requirements":            {"Требования"},
	"Assumptions":             {"Допущения"},
	"Open Questions":          {"Открытые вопросы"},
	"Non-Goals":               {"Вне scope"},
	"Purpose":                 {"Назначение"},
	"Core Principles":         {"Ключевые принципы"},
	"Non-Negotiable Rules":    {"Непересматриваемые правила"},
	"Constraints":             {"Ограничения"},
	"Tech Stack":              {"Технологический стек"},
	"Core Architecture":       {"Основная архитектура"},
	"Language Policy":         {"Языковая политика"},
	"Development Workflow":    {"Процесс разработки"},
	"Repository Map Policy":   {"Политика Repository Map"},
	"Governance":              {"Управление"},
	"Constitution Metadata":   {"Метаданные конституции"},
	"Last Updated":            {"Последнее обновление"},
	"Implementation Surfaces": {"Реализационные поверхности", "Поверхности реализации"},
	"Research Questions":      {"Вопросы исследования (Research Questions)"},
	"Primary User Flow":       {"Основной сценарий"},
	"Dependencies":            {"Зависимости"},
	"Success Criteria":        {"Критерии успеха"},
	"Edge Cases":              {"Краевые случаи"},
	"Preconditions":           {"Предусловия"},
	"Steps":                   {"Шаги"},
	"Expected Results":        {"Ожидаемые результаты"},
	"Failure Signals":         {"Сигналы сбоя"},
	"Entities":                {"Сущности"},
	"Relationships":           {"Связи"},
	"Derived Rules":           {"Производные правила"},
	"State Transitions":       {"Переходы состояний"},
	"Out of Scope":            {"Вне scope"},
	"Spec":                    {"Спецификация"},
	"Reason":                  {"Причина"},
	"Outcome":                 {"Результат"},
	"Follow-up":               {"Продолжение"},
	"Recommendations":         {"Рекомендации"},
	"Next Steps":              {"Следующие шаги"},
	"Data and Contracts":      {"Данные и контракты"},
	"Constitution Compliance": {"Соответствие конституции"},
	"Implementation Context":  {"Контекст реализации"},
}

func hasExactHeading(content, section string) bool {
	content = normalizeMarkdown(content)
	return strings.Contains(content, "\n## "+section+"\n") || strings.HasPrefix(content, "## "+section+"\n") || strings.HasSuffix(content, "\n## "+section)
}

func hasHeading(content, section string) bool {
	if hasExactHeading(content, section) {
		return true
	}
	for _, alias := range legacySectionAliases[section] {
		if hasExactHeading(content, alias) {
			return true
		}
	}
	return false
}

// normalizeMarkdown removes CRLF and lone CR so headings and sections parse
// the same on Windows checkouts and on files edited by Windows tools.
func normalizeMarkdown(content string) string {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	return strings.ReplaceAll(content, "\r", "\n")
}

func checkRequiredHeading(result *CheckResult, content, section string) {
	if hasHeading(content, section) {
		result.AddStructuredOK("required_section_present", CategoryStructure, "spec", section, section)
	} else {
		result.AddStructuredError("required_section_missing", CategoryStructure, "spec", fmt.Sprintf("missing required section: %s", section), section)
	}
}

func checkOptionalHeading(result *CheckResult, content, section string) {
	if hasHeading(content, section) {
		result.AddStructuredOK("optional_section_present", CategoryStructure, "spec", section, section)
	} else {
		result.AddStructuredWarn("optional_section_missing", CategoryStructure, "spec", fmt.Sprintf("missing section: %s", section), section)
	}
}

func nonEmptyLineCount(text string) int {
	lines := 0
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) != "" {
			lines++
		}
	}
	return lines
}

func markdownSection(content, section string) string {
	if body, ok := markdownSectionExact(content, section); ok {
		return body
	}
	for _, alias := range legacySectionAliases[section] {
		if body, ok := markdownSectionExact(content, alias); ok {
			return body
		}
	}
	return ""
}

func markdownSectionExact(content, section string) (string, bool) {
	lines := strings.Split(normalizeMarkdown(content), "\n")
	var captured []string
	inSection := false
	found := false
	target := "## " + section
	for _, line := range lines {
		if line == target {
			inSection = true
			found = true
			continue
		}
		if inSection && strings.HasPrefix(line, "## ") {
			break
		}
		if inSection {
			captured = append(captured, line)
		}
	}
	return strings.Join(captured, "\n"), found
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}
