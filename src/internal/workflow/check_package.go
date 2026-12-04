package workflow

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"speckeep/src/internal/config"
	"speckeep/src/internal/gitutil"
)

// CheckPackageReady validates the one package entry before it starts: the
// package prompt, spec/tasks templates, constitution, and (when a slug is
// supplied) the expected feature branch. Package work is always branch-first.
func CheckPackageReady(ctx context.Context, cfg config.Config, root, slug string) (CheckResult, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return CheckResult{}, err
	}
	result := CheckResult{}
	checkFile(&result, cfg.Project.ConstitutionFile, absFromRoot(root, cfg.Project.ConstitutionFile))
	checkFile(&result, joinDisplay(cfg.Paths.TemplatesDir, "spec.md"), absFromRoot(root, joinDisplay(cfg.Paths.TemplatesDir, "spec.md")))
	checkFile(&result, joinDisplay(cfg.Paths.TemplatesDir, "tasks.md"), absFromRoot(root, joinDisplay(cfg.Paths.TemplatesDir, "tasks.md")))
	checkFile(&result, joinDisplay(cfg.Paths.TemplatesDir, "prompts", "package.md"), absFromRoot(root, joinDisplay(cfg.Paths.TemplatesDir, "prompts", "package.md")))
	checkFile(&result, joinDisplay(cfg.Paths.TemplatesDir, "prompts", "implement.md"), absFromRoot(root, joinDisplay(cfg.Paths.TemplatesDir, "prompts", "implement.md")))
	checkOptionalFile(&result, "REPOSITORY_MAP.md", absFromRoot(root, "REPOSITORY_MAP.md"),
		"no REPOSITORY_MAP.md — run /spk-repo-map before package work")

	if strings.TrimSpace(slug) != "" {
		expectedBranch := "feature/" + strings.TrimSpace(slug)
		branch, branchErr := gitutil.CurrentBranch(context.Background(), root)
		if branchErr != nil {
			result.AddWarn("git branch check skipped (git not available)")
		} else if branch == "HEAD" {
			result.AddError(fmt.Sprintf("detached HEAD: switch/create %s before package work", expectedBranch))
		} else if branch != expectedBranch {
			result.AddError(fmt.Sprintf("expected to be on branch %s, got %s", expectedBranch, branch))
		} else {
			result.AddOK(fmt.Sprintf("on branch %s (ok for package)", branch))
		}
	}
	return result, nil
}
