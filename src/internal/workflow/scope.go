package workflow

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
	"speckeep/src/internal/modules"
)

// FeatureCodeScope describes what a feature is allowed to change: its declared
// Touches (raw refs and resolved files), plus the module bundles it touches.
// A scoped commit uses it to separate feature work from unrelated dirt.
type FeatureCodeScope struct {
	Refs     []string `json:"refs,omitempty"`
	Files    []string `json:"files,omitempty"`
	Prefixes []string `json:"prefixes,omitempty"`
	FilesOK  []string `json:"files_ok,omitempty"`
}

// FeatureCodeScopeFor reads the card or tasks.md and resolves its scope.
func FeatureCodeScopeFor(ctx context.Context, cfg config.Config, root, slug string) (FeatureCodeScope, error) {
	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		return FeatureCodeScope{}, err
	}
	source, ok := featurepaths.ResolveTaskCard(specsDir, slug)
	if !ok {
		if tasksPath, _ := featurepaths.ResolveTasksOnly(specsDir, slug); fileExists(tasksPath) {
			source, ok = tasksPath, true
		}
	}
	if !ok {
		return FeatureCodeScope{}, os.ErrNotExist
	}
	content, err := os.ReadFile(source)
	if err != nil {
		return FeatureCodeScope{}, err
	}
	refs := uniqueStrings(extractTouchesRefs(string(content)))
	scope := FeatureCodeScope{Refs: refs}
	if files, err := expandBaselinePaths(root, refs); err == nil {
		scope.Files = files
	}
	seen := map[string]bool{}
	for _, ref := range refs {
		module, err := modules.Resolve(root, ref)
		if err != nil || module.ContextPath == "" {
			continue
		}
		contextDir := filepath.ToSlash(filepath.Dir(module.ContextPath))
		if strings.HasSuffix(contextDir, "/"+modules.CanonicalDir) || contextDir == modules.CanonicalDir {
			if !seen[contextDir] {
				seen[contextDir] = true
				scope.Prefixes = append(scope.Prefixes, contextDir+"/")
			}
		} else {
			scope.FilesOK = append(scope.FilesOK, module.ContextPath)
		}
		if module.HistoryDir != "" && !seen[module.HistoryDir] {
			seen[module.HistoryDir] = true
			scope.Prefixes = append(scope.Prefixes, module.HistoryDir+"/")
		}
	}
	return scope, nil
}
