package doctor

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"speckeep/src/internal/modules"
)

// Keep the topology map small: with module bundles the contract belongs in
// module-context/context.md (≤60 lines); a repo without bundles may need up
// to 120 lines before it is worth splitting into modules.
const (
	mapLineBudgetWithBundles    = 60
	mapLineBudgetWithoutBundles = 120
)

// mapFindings warns when REPOSITORY_MAP.md grew into a file inventory.
func mapFindings(root string) []Finding {
	path := filepath.Join(root, "REPOSITORY_MAP.md")
	content, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	lines := 0
	for _, line := range strings.Split(string(content), "\n") {
		if strings.TrimSpace(line) != "" {
			lines++
		}
	}
	if hasModuleBundle(root) {
		if lines <= mapLineBudgetWithBundles {
			return nil
		}
		return []Finding{{
			Level: "warning",
			Message: fmt.Sprintf("REPOSITORY_MAP.md has %d non-empty lines with module bundles present — keep topology (≤60) and move per-file details into module-context/context.md",
				lines),
		}}
	}
	if lines <= mapLineBudgetWithoutBundles {
		return nil
	}
	return []Finding{{
		Level: "warning",
		Message: fmt.Sprintf("REPOSITORY_MAP.md has %d non-empty lines — keep topology (≤120) without module bundles, or split into modules with module-context/context.md",
			lines),
	}}
}

func hasModuleBundle(root string) bool {
	found := false
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || found {
			return nil
		}
		if !entry.IsDir() {
			return nil
		}
		name := entry.Name()
		switch name {
		case ".git", "node_modules", "vendor", "dist", "build", "coverage":
			return filepath.SkipDir
		case modules.CanonicalDir, modules.LegacyBundleDir:
			if _, statErr := os.Stat(filepath.Join(path, modules.ContextFile)); statErr == nil {
				found = true
				return filepath.SkipAll
			}
		}
		return nil
	})
	return found
}
