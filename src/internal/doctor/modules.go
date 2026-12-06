package doctor

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// moduleBundleFindings reports bundle inconsistencies: history without a
// contract, and history directories whose name speckeep does not read
// (changelogs instead of changelog). It is deterministic: no guessing about
// whether a folder "should" be a module.
func moduleBundleFindings(root string) []Finding {
	var findings []Finding
	skip := map[string]bool{
		".git": true, "node_modules": true, "vendor": true, "dist": true,
		"build": true, "coverage": true, ".venv": true, "venv": true,
	}
	var historyModules []string
	var plural []string

	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !entry.IsDir() {
			return nil
		}
		name := entry.Name()
		if path != root && (skip[name] || (strings.HasPrefix(name, ".") && name != ".agent" && name != ".speckeep")) {
			return filepath.SkipDir
		}
		switch name {
		case "changelogs":
			plural = append(plural, path)
		case "changelog":
			if filepath.Base(filepath.Dir(path)) == ".agent" {
				historyModules = append(historyModules, filepath.Dir(filepath.Dir(path)))
				return filepath.SkipDir
			}
		}
		return nil
	})

	sort.Strings(plural)
	for _, path := range plural {
		rel := relSlash(root, path)
		findings = append(findings, Finding{
			Level:   "warning",
			Message: fmt.Sprintf("%s is not read by speckeep log — rename it to changelog", rel),
		})
	}

	sort.Strings(historyModules)
	for _, moduleDir := range historyModules {
		bundle := filepath.Join(moduleDir, ".agent")
		rel := relSlash(root, moduleDir)
		if _, err := os.Stat(filepath.Join(bundle, "context.md")); err == nil {
			continue
		}
		legacy := filepath.Join(moduleDir, "CONTEXT.md")
		message := fmt.Sprintf("module %s has .agent/changelog/ but no .agent/context.md — run /spk-module-context %s", rel, contextHint(rel))
		if _, err := os.Stat(legacy); err == nil {
			message = fmt.Sprintf("module %s keeps history next to a legacy CONTEXT.md — run /spk-module-context %s to write the bundle", rel, contextHint(rel))
		}
		findings = append(findings, Finding{Level: "warning", Message: message})
	}
	return findings
}

func contextHint(rel string) string {
	if rel == "." {
		return "."
	}
	return rel
}

func relSlash(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	if rel == "." {
		return "."
	}
	return filepath.ToSlash(rel)
}
