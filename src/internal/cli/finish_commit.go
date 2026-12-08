package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"speckeep/src/internal/config"
	"speckeep/src/internal/gitutil"
	"speckeep/src/internal/workflow"
)

// finishCommitPlan is the scoped pre-commit that makes a dirty worktree
// closeable: only feature files are allowed by default, everything else is
// reported and needs --allow-unmapped.
type finishCommitPlan struct {
	Paths    []string
	Unmapped []string
	Tooling  []string
	Message  string
}

var finishToolingPrefixes = []string{".opencode/", ".speckeep/", ".claude/", ".cursor/"}

func planFinishCommit(ctx context.Context, cfg config.Config, root, slug string) (finishCommitPlan, error) {
	scope, err := workflow.FeatureCodeScopeFor(ctx, cfg, root, slug)
	if err != nil {
		return finishCommitPlan{}, err
	}
	return buildFinishCommitPlan(ctx, cfg, root, slug, scope)
}

func buildFinishCommitPlan(ctx context.Context, cfg config.Config, root, slug string, scope workflow.FeatureCodeScope) (finishCommitPlan, error) {
	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		return finishCommitPlan{}, err
	}
	archiveDir, err := cfg.ArchiveDir(root)
	if err != nil {
		return finishCommitPlan{}, err
	}
	archiveRel, relErr := filepath.Rel(root, archiveDir)
	if relErr != nil {
		archiveRel = archiveDir
	}
	archivePrefix := filepath.ToSlash(archiveRel)
	dirty, err := gitutil.DirtyPaths(ctx, root)
	if err != nil {
		return finishCommitPlan{}, err
	}

	specsRel, relErr := filepath.Rel(root, specsDir)
	if relErr != nil {
		specsRel = specsDir
	}
	featureDir := filepath.ToSlash(filepath.Join(specsRel, slug))
	inScope := func(path string) bool {
		path = filepath.ToSlash(path)
		if path == featureDir || strings.HasPrefix(path, featureDir+"/") {
			return true
		}
		if archivePrefix != "" && (path == archivePrefix || strings.HasPrefix(path, archivePrefix+"/")) {
			return true
		}
		for _, prefix := range scope.Prefixes {
			if strings.HasPrefix(path, prefix) {
				return true
			}
		}
		for _, allowed := range scope.FilesOK {
			if path == allowed {
				return true
			}
		}
		for _, file := range scope.Files {
			if path == file {
				return true
			}
		}
		for _, ref := range scope.Refs {
			ref = filepath.ToSlash(strings.TrimSuffix(ref, "/"))
			if strings.ContainsAny(ref, "*?[") {
				if ok, _ := filepath.Match(ref, path); ok {
					return true
				}
				continue
			}
			if path == ref || strings.HasPrefix(path, ref+"/") {
				return true
			}
		}
		return false
	}

	plan := finishCommitPlan{Message: "feat: " + featureTitle(root, specsDir, slug)}
	for _, entry := range dirty {
		path := filepath.ToSlash(entry.Path)
		if inScope(path) {
			plan.Paths = append(plan.Paths, path)
			continue
		}
		plan.Unmapped = append(plan.Unmapped, path)
		for _, prefix := range finishToolingPrefixes {
			if strings.HasPrefix(path, prefix) || path == strings.TrimSuffix(prefix, "/") {
				plan.Tooling = append(plan.Tooling, path)
				break
			}
		}
		if path == "AGENTS.md" {
			plan.Tooling = append(plan.Tooling, path)
		}
	}
	return plan, nil
}

func featureTitle(root, specsDir, slug string) string {
	for _, name := range []string{"do.md", "spec.md", "tasks.md"} {
		content, err := readFirstHeading(filepath.Join(specsDir, slug, name))
		if err == nil && content != "" {
			return content
		}
	}
	return slug
}

func readFirstHeading(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, "# ")), nil
		}
	}
	return "", nil
}

func formatFinishCommitError(plan finishCommitPlan) error {
	if len(plan.Unmapped) == 0 {
		return nil
	}
	lines := []string{
		"worktree has changes outside the feature scope:",
	}
	for _, path := range plan.Unmapped {
		label := ""
		for _, tooling := range plan.Tooling {
			if tooling == path {
				label = " (tooling)"
				break
			}
		}
		lines = append(lines, "  "+path+label)
	}
	lines = append(lines,
		"commit or stash them, or rerun with --allow-unmapped to include them",
	)
	return fmt.Errorf("%s", strings.Join(lines, "\n"))
}
