package doctor

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"speckeep/src/internal/modules"
)

// moduleBundleFindings reports bundle inconsistencies: a legacy .agent/ bundle
// that should move to module-context/, a bundle with history but no contract,
// two bundles in one module, and history directories whose name is not read
// (changelogs instead of changelog). It is deterministic: no guessing about
// whether a folder "should" be a module.
func moduleBundleFindings(root string) []Finding {
	var findings []Finding
	skip := map[string]bool{
		".git": true, "node_modules": true, "vendor": true, "dist": true,
		"build": true, "coverage": true, ".venv": true, "venv": true,
	}
	type bundle struct {
		canonical bool
		legacy    bool
		history   bool
		context   bool
	}
	bundles := map[string]*bundle{}
	var plural []string

	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !entry.IsDir() {
			return nil
		}
		name := entry.Name()
		if path != root && (skip[name] || (strings.HasPrefix(name, ".") && name != modules.LegacyBundleDir && name != ".speckeep")) {
			return filepath.SkipDir
		}
		switch name {
		case "changelogs":
			plural = append(plural, path)
		case modules.LegacyBundleDir, modules.CanonicalDir:
			moduleDir := filepath.Dir(path)
			item := bundles[moduleDir]
			if item == nil {
				item = &bundle{}
				bundles[moduleDir] = item
			}
			if name == modules.CanonicalDir {
				item.canonical = true
			} else {
				item.legacy = true
			}
			if _, statErr := os.Stat(filepath.Join(path, modules.ContextFile)); statErr == nil {
				item.context = true
			}
			if info, statErr := os.Stat(filepath.Join(path, modules.HistoryDir)); statErr == nil && info.IsDir() {
				item.history = true
			}
		}
		return nil
	})

	sort.Strings(plural)
	for _, path := range plural {
		findings = append(findings, Finding{
			Level:   "warning",
			Message: fmt.Sprintf("%s is not read by speckeep log — rename it to %s", relSlash(root, path), modules.HistoryDir),
		})
	}

	moduleDirs := make([]string, 0, len(bundles))
	for dir := range bundles {
		moduleDirs = append(moduleDirs, dir)
	}
	sort.Strings(moduleDirs)
	for _, moduleDir := range moduleDirs {
		item := bundles[moduleDir]
		rel := relSlash(root, moduleDir)
		switch {
		case item.legacy && item.canonical:
			findings = append(findings, Finding{
				Level:   "warning",
				Message: fmt.Sprintf("module %s has both %s/ and %s/ — remove one; %s/ is canonical", rel, modules.LegacyBundleDir, modules.CanonicalDir, modules.CanonicalDir),
			})
		case item.legacy:
			findings = append(findings, Finding{
				Level:   "warning",
				Message: fmt.Sprintf("module %s uses the legacy %s/ bundle — run speckeep migrate --module-layout", rel, modules.LegacyBundleDir),
			})
		case item.history && !item.context:
			findings = append(findings, Finding{
				Level:   "warning",
				Message: fmt.Sprintf("module %s has %s/%s/ but no %s/%s — run /spk-module-context %s", rel, modules.CanonicalDir, modules.HistoryDir, modules.CanonicalDir, modules.ContextFile, contextHint(rel)),
			})
		}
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
