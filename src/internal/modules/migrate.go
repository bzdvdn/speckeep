package modules

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// Move is one module bundle layout migration.
type Move struct {
	Module string `json:"module"`
	From   string `json:"from"`
	To     string `json:"to"`
}

// MigrateLegacy moves every legacy .agent/ bundle to module-context/. A module
// that already has module-context/ is reported as a warning and left alone:
// merging two contracts automatically is worse than asking.
func MigrateLegacy(root string, dryRun bool) ([]Move, []string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, nil, err
	}
	var (
		moves    []Move
		warnings []string
	)
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if !entry.IsDir() {
			return nil
		}
		name := entry.Name()
		if path != root && (name == ".git" || name == "node_modules" || name == "vendor" || name == "dist") {
			return filepath.SkipDir
		}
		if name != LegacyBundleDir {
			return nil
		}
		moduleDir := filepath.Dir(path)
		if !isFile(filepath.Join(path, ContextFile)) && !isDir(filepath.Join(path, HistoryDir)) {
			return filepath.SkipDir
		}
		target := filepath.Join(moduleDir, CanonicalDir)
		relModule := rel(root, moduleDir)
		if relModule == "" {
			relModule = "."
		}
		if _, statErr := os.Stat(target); statErr == nil {
			warnings = append(warnings, fmt.Sprintf("module %s already has %s/ — leaving %s/ untouched", relModule, CanonicalDir, LegacyBundleDir))
			return filepath.SkipDir
		}
		moves = append(moves, Move{
			Module: relModule,
			From:   rel(root, path),
			To:     rel(root, target),
		})
		if dryRun {
			return filepath.SkipDir
		}
		if err := os.Rename(path, target); err != nil {
			if errors.Is(err, os.ErrPermission) {
				return fmt.Errorf("cannot move %s: the directory is in use — close it and retry", path)
			}
			return fmt.Errorf("move %s: %w", path, err)
		}
		return filepath.SkipDir
	})
	if err != nil {
		return moves, warnings, err
	}
	sort.Slice(moves, func(i, j int) bool { return moves[i].Module < moves[j].Module })
	return moves, warnings, nil
}
