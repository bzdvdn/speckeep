package doctor

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	specLineBudget          = 80
	cardLineBudget          = 120
	cardByteBudget          = 6 * 1024
	moduleContextLineBudget = 70
	glossaryLineBudget      = 120
)

// sizeFindings enforces token budgets on live artifacts, not only templates.
// Warnings are signals: `speckeep check` stays the close gate, while CI can
// still read doctor's JSON output.
func sizeFindings(root, draftspecDir, specsDir string) []Finding {
	var findings []Finding

	if data, err := os.ReadFile(filepath.Join(draftspecDir, "glossary.md")); err == nil {
		if lines := nonEmptyLineCount(string(data)); lines > glossaryLineBudget {
			findings = append(findings, Finding{
				Level: "warning",
				Message: fmt.Sprintf("glossary.md has %d non-empty lines — target ≤%d; cut stale or unused terms",
					lines, glossaryLineBudget),
			})
		}
	}

	var contexts []string
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			switch entry.Name() {
			case ".git", "node_modules", "vendor", "dist", "build", "coverage":
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Name() != "context.md" || filepath.Base(filepath.Dir(path)) != "module-context" {
			return nil
		}
		contexts = append(contexts, path)
		return nil
	})
	sort.Strings(contexts)
	for _, path := range contexts {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if lines := nonEmptyLineCount(string(data)); lines > moduleContextLineBudget {
			findings = append(findings, Finding{
				Level: "warning",
				Message: fmt.Sprintf("module context %s has %d non-empty lines — keep it ≤%d; move detail to Key files or split the module",
					relDisplay(root, path), lines, moduleContextLineBudget),
			})
		}
	}

	activeDir := specsDir
	if _, err := os.Stat(activeDir); err != nil {
		activeDir = filepath.Join(specsDir, "active")
	}
	entries, err := os.ReadDir(activeDir)
	if err != nil {
		return findings
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		slugDir := filepath.Join(activeDir, entry.Name())
		if data, err := os.ReadFile(filepath.Join(slugDir, "do.md")); err == nil {
			lines := nonEmptyLineCount(string(data))
			if lines > cardLineBudget || len(data) > cardByteBudget {
				findings = append(findings, Finding{
					Level: "warning",
					Message: fmt.Sprintf("task card %s is %d lines / %.1f KB — target ≤%d lines / 6 KB; split the deliverable or trim the card",
						relDisplay(root, filepath.Join(slugDir, "do.md")), lines, float64(len(data))/1024, cardLineBudget),
				})
			}
		}
		if data, err := os.ReadFile(filepath.Join(slugDir, "spec.md")); err == nil {
			if lines := nonEmptyLineCount(string(data)); lines > specLineBudget {
				findings = append(findings, Finding{
					Level: "warning",
					Message: fmt.Sprintf("spec %s has %d non-empty lines — keep specs ≤%d lines; move detail to tasks or plan",
						relDisplay(root, filepath.Join(slugDir, "spec.md")), lines, specLineBudget),
				})
			}
		}
	}
	return findings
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

func relDisplay(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}
