package workflow

import (
	"context"
	"os"
	"path/filepath"

	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
)

// LegacyModule is a module that still uses a pre-module-context layout.
type LegacyModule struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}

// ModuleCloseHints reports bundle work that the close just made visible:
// modules without a contract, modules on a legacy layout, and whether any
// touched module still lacks a fragment for this card. All are hints.
func ModuleCloseHints(ctx context.Context, cfg config.Config, root, slug string) (noContext []string, legacy []LegacyModule, missingFragment bool) {
	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		return nil, nil, false
	}
	cardPath, ok := featurepaths.ResolveTaskCard(specsDir, slug)
	if !ok {
		if tasksPath, _ := featurepaths.ResolveTasksOnly(specsDir, slug); fileExists(tasksPath) {
			cardPath, ok = tasksPath, true
		}
	}
	if !ok {
		return nil, nil, false
	}
	content, err := os.ReadFile(cardPath)
	if err != nil {
		return nil, nil, false
	}
	refs := uniqueStrings(extractTouchesRefs(string(content)))
	for _, module := range modulesForRefs(root, refs) {
		if module.ContextPath == "" {
			noContext = append(noContext, module.Path)
			continue
		}
		if info, statErr := os.Stat(filepath.Join(root, filepath.FromSlash(module.ContextPath))); statErr != nil || info.IsDir() {
			noContext = append(noContext, module.Path)
			continue
		}
		if module.Legacy {
			legacy = append(legacy, LegacyModule{Path: module.Path, Kind: module.Kind})
		}
		if !moduleHasFragment(root, module, slug) {
			missingFragment = true
		}
	}
	return noContext, legacy, missingFragment
}
