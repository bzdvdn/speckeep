package workflow

import (
	"context"
	"os"
	"path/filepath"

	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
	"speckeep/src/internal/modules"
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

// ModulesMissingHistory lists touched modules without a fragment for the card.
// It is empty for features that have not finished their tasks yet, so check
// only nudges at the close.
func ModulesMissingHistory(ctx context.Context, cfg config.Config, root, slug string) []string {
	scope, err := FeatureCodeScopeFor(ctx, cfg, root, slug)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var missing []string
	for _, ref := range scope.Refs {
		module, resolveErr := modules.Resolve(root, ref)
		if resolveErr != nil || module.IsRoot() || seen[module.Path] {
			continue
		}
		seen[module.Path] = true
		if !moduleHasFragment(root, module, slug) {
			missing = append(missing, module.Path)
		}
	}
	return missing
}
