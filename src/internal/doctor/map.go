package doctor

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"speckeep/src/internal/modules"
)

// mapLineBudget is the soft ceiling for REPOSITORY_MAP.md when the project
// uses module bundles. It is a signal, not a gate: a large map costs tokens on
// every session while the details already belong to a module contract.
const mapLineBudget = 80

// mapFindings warns when REPOSITORY_MAP.md grew into a file inventory while
// module contexts exist to hold those details.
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
	if lines <= mapLineBudget {
		return nil
	}
	if !hasModuleBundle(root) {
		return nil
	}
	return []Finding{{
		Level: "warning",
		Message: fmt.Sprintf("REPOSITORY_MAP.md has %d non-empty lines with module bundles present — keep topology (≤60) and move per-file details into module-context/context.md",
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
