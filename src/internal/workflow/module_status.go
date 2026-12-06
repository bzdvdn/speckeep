package workflow

import (
	"context"
	"os"
	"path/filepath"

	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
)

// ModuleCloseHints reports bundle work that the close just made visible:
// modules that keep history without a bundle contract, and whether any touched
// module still lacks a fragment for this card. Both are hints, never gates.
func ModuleCloseHints(ctx context.Context, cfg config.Config, root, slug string) (noContext []string, missingFragment bool) {
	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		return nil, false
	}
	cardPath, ok := featurepaths.ResolveTaskCard(specsDir, slug)
	if !ok {
		if tasksPath, tasksOK := featurepaths.ResolveTasksOnly(specsDir, slug); tasksOK {
			cardPath, ok = tasksPath, true
		}
	}
	if !ok {
		return nil, false
	}
	content, err := os.ReadFile(cardPath)
	if err != nil {
		return nil, false
	}
	refs := uniqueStrings(extractTouchesRefs(string(content)))
	for _, module := range modulesForRefs(root, refs) {
		if module.Legacy || module.ContextPath == "" {
			noContext = append(noContext, module.Path)
		} else if info, statErr := os.Stat(filepath.Join(root, filepath.FromSlash(module.ContextPath))); statErr != nil || info.IsDir() {
			noContext = append(noContext, module.Path)
		}
		if !moduleHasFragment(root, module, slug) {
			missingFragment = true
		}
	}
	return noContext, missingFragment
}
