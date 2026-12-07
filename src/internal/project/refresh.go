package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
	"speckeep/src/internal/agents"
	"speckeep/src/internal/config"
	"speckeep/src/internal/templates"
)

const (
	// AgentsBlockStart and AgentsBlockEnd delimit the managed guide block.
	// Exported so other packages (context --project) never re-hardcode them.
	AgentsBlockStart = "<!-- speckeep:start -->"
	AgentsBlockEnd   = "<!-- speckeep:end -->"
)

type RefreshOptions struct {
	DefaultLang      string
	DocsLang         string
	AgentLang        string
	CommentsLang     string
	Shell            string
	AgentTargets     []string
	DryRun           bool
	ConstitutionFile string
	SpecsRoot        string
	SpecsDir         string
	ArchiveDir       string
}

type RefreshResult struct {
	DryRun    bool     `json:"dry_run"`
	Created   []string `json:"created,omitempty"`
	Updated   []string `json:"updated,omitempty"`
	Rewritten []string `json:"rewritten,omitempty"`
	Unchanged []string `json:"unchanged,omitempty"`
	Removed   []string `json:"removed,omitempty"`
	Messages  []string `json:"messages,omitempty"`
}

func Refresh(root string, options RefreshOptions) (RefreshResult, error) {
	root, cfg, err := loadInitializedProject(root)
	if err != nil {
		return RefreshResult{}, err
	}

	result := RefreshResult{DryRun: options.DryRun}
	previousConstitutionFile := cfg.Project.ConstitutionFile
	previousSpecsDir := cfg.Paths.SpecsDir
	previousArchiveDir := cfg.Paths.ArchiveDir

	languages, shell, agentTargets, err := resolveRefreshSettings(cfg, options)
	if err != nil {
		return RefreshResult{}, err
	}
	languages.AgentTargets = agentTargets
	languages.Shell = shell

	cfg.Language.Default = languages.Default
	cfg.Language.Docs = languages.Docs
	cfg.Language.Agent = languages.Agent
	cfg.Language.Comments = languages.Comments
	cfg.Runtime.Shell = shell
	cfg.Scripts = config.ScriptDefaultsForShell(shell)
	cfg.Agents.Targets = agentTargets

	if strings.TrimSpace(options.ConstitutionFile) != "" {
		value := strings.TrimSpace(options.ConstitutionFile)
		if filepath.IsAbs(value) {
			return RefreshResult{}, fmt.Errorf("constitution-file must be a relative path, got %q", value)
		}
		cfg.Project.ConstitutionFile = value
	}

	resolvedSpecsDir, resolvedArchiveDir, err := resolveSpecsRoot(options.SpecsRoot, options.SpecsDir, options.ArchiveDir)
	if err != nil {
		return RefreshResult{}, err
	}

	if strings.TrimSpace(resolvedSpecsDir) != "" {
		value := strings.TrimSpace(resolvedSpecsDir)
		if filepath.IsAbs(value) {
			return RefreshResult{}, fmt.Errorf("specs-dir must be a relative path, got %q", value)
		}
		cfg.Paths.SpecsDir = filepath.ToSlash(filepath.Clean(value))
	}

	if strings.TrimSpace(resolvedArchiveDir) != "" {
		value := strings.TrimSpace(resolvedArchiveDir)
		if filepath.IsAbs(value) {
			return RefreshResult{}, fmt.Errorf("archive-dir must be a relative path, got %q", value)
		}
		cfg.Paths.ArchiveDir = filepath.ToSlash(filepath.Clean(value))
	}
	applyLegacyDefaultLayoutTargets(&cfg, options)

	if err := moveDirIfRequested(root, "specs", previousSpecsDir, cfg.Paths.SpecsDir, options.DryRun, &result); err != nil {
		return RefreshResult{}, err
	}
	if err := moveDirIfRequested(root, "archive", previousArchiveDir, cfg.Paths.ArchiveDir, options.DryRun, &result); err != nil {
		return RefreshResult{}, err
	}
	if err := moveConstitutionIfRequested(root, previousConstitutionFile, cfg.Project.ConstitutionFile, options.DryRun, &result); err != nil {
		return RefreshResult{}, err
	}
	if err := migrateLegacyNestedPlanLayout(root, cfg.Paths.SpecsDir, options.DryRun, &result); err != nil {
		return RefreshResult{}, err
	}
	if err := ensureLayoutGitkeeps(root, cfg, options.DryRun, &result); err != nil {
		return RefreshResult{}, err
	}

	if err := syncConfig(root, cfg, options.DryRun, &result); err != nil {
		return RefreshResult{}, err
	}

	draftspecDir, err := cfg.DraftspecDir(root)
	if err != nil {
		return RefreshResult{}, err
	}
	templateFiles, err := templates.Files(languages)
	if err != nil {
		return RefreshResult{}, err
	}
	for _, file := range templateFiles {
		if file.TargetPath == "speckeep.yaml" || file.TargetPath == "constitution.md" {
			continue
		}
		target := filepath.Join(draftspecDir, file.TargetPath)
		if err := syncManagedFile(root, target, file.Content, file.Mode, options.DryRun, &result); err != nil {
			return RefreshResult{}, err
		}
	}

	templatesDir, err := cfg.TemplatesDir(root)
	if err != nil {
		return RefreshResult{}, err
	}
	agentsPath := filepath.Join(root, cfg.Agents.AgentsFile)
	snippetPath := filepath.Join(templatesDir, "agents-core.md")
	if err := syncAgentsSnippet(root, agentsPath, snippetPath, options.DryRun, &result); err != nil {
		return RefreshResult{}, err
	}

	if err := syncAgentFiles(root, agentTargets, languages.Agent, shell, options.DryRun, &result); err != nil {
		return RefreshResult{}, err
	}
	if err := removeDisabledAgentArtifacts(root, agentTargets, options.DryRun, &result); err != nil {
		return RefreshResult{}, err
	}
	if err := removeOldPrefixAgentArtifacts(root, shell, options.DryRun, &result); err != nil {
		return RefreshResult{}, err
	}
	if err := removeLegacyManagedArtifacts(root, options.DryRun, &result); err != nil {
		return RefreshResult{}, err
	}

	result.Messages = buildRefreshMessages(result)
	return result, nil
}

func moveConstitutionIfRequested(root, previousPath, newPath string, dryRun bool, result *RefreshResult) error {
	previousPath = strings.TrimSpace(previousPath)
	newPath = strings.TrimSpace(newPath)
	if previousPath == "" || newPath == "" || previousPath == newPath {
		return nil
	}

	src := filepath.Clean(filepath.Join(root, previousPath))
	dst := filepath.Clean(filepath.Join(root, newPath))

	if !fileExists(src) {
		result.Messages = append(result.Messages, fmt.Sprintf("warning: constitution not found at %s; nothing to move", rel(root, src)))
		return nil
	}
	if fileExists(dst) {
		result.Messages = append(result.Messages, fmt.Sprintf("warning: constitution already exists at %s; leaving %s in place", rel(root, dst), rel(root, src)))
		return nil
	}

	result.Messages = append(result.Messages, fmt.Sprintf("move constitution: %s → %s", rel(root, src), rel(root, dst)))
	if dryRun {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.Rename(src, dst); err == nil {
		return nil
	}

	// Cross-device fallback: copy+remove.
	content, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.WriteFile(dst, content, 0o644); err != nil {
		return err
	}
	return os.Remove(src)
}

func moveDirIfRequested(root, label, previousPath, newPath string, dryRun bool, result *RefreshResult) error {
	previousPath = strings.TrimSpace(previousPath)
	newPath = strings.TrimSpace(newPath)
	if previousPath == "" || newPath == "" || previousPath == newPath {
		return nil
	}
	if filepath.IsAbs(previousPath) || filepath.IsAbs(newPath) {
		return fmt.Errorf("%s path must be relative (got %q → %q)", label, previousPath, newPath)
	}

	src := filepath.Clean(filepath.Join(root, filepath.FromSlash(previousPath)))
	dst := filepath.Clean(filepath.Join(root, filepath.FromSlash(newPath)))

	if !dirExists(src) {
		result.Messages = append(result.Messages, fmt.Sprintf("warning: %s directory not found at %s; nothing to move", label, rel(root, src)))
		return nil
	}
	if dirExists(dst) {
		return fmt.Errorf("%s directory already exists at %s; refusing to overwrite", label, rel(root, dst))
	}

	result.Messages = append(result.Messages, fmt.Sprintf("move %s dir: %s → %s", label, rel(root, src), rel(root, dst)))
	if dryRun {
		return nil
	}

	if isSubpath(dst, src) {
		return moveDirContentsIntoChild(src, dst)
	}

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.Rename(src, dst); err == nil {
		return nil
	}

	// Cross-device fallback: copy+remove.
	if err := copyDir(src, dst); err != nil {
		return err
	}
	return os.RemoveAll(src)
}

func ensureLayoutGitkeeps(root string, cfg config.Config, dryRun bool, result *RefreshResult) error {
	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		return err
	}
	archiveDir, err := cfg.ArchiveDir(root)
	if err != nil {
		return err
	}
	for _, dir := range []string{specsDir, archiveDir} {
		path := filepath.Join(dir, gitkeepName)
		if fileExists(path) {
			recordRefreshAction(result, "unchanged", rel(root, path))
			continue
		}
		recordRefreshAction(result, "created", rel(root, path))
		if dryRun {
			continue
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func applyLegacyDefaultLayoutTargets(cfg *config.Config, options RefreshOptions) {
	if strings.TrimSpace(options.SpecsDir) == "" && strings.TrimSpace(cfg.Paths.SpecsDir) == "specs" {
		cfg.Paths.SpecsDir = "specs/active"
	}
	if strings.TrimSpace(options.ArchiveDir) == "" && strings.TrimSpace(cfg.Paths.ArchiveDir) == "archive" {
		cfg.Paths.ArchiveDir = "specs/archived"
	}
}

func migrateLegacyNestedPlanLayout(root, specsDir string, dryRun bool, result *RefreshResult) error {
	specsRoot := filepath.Join(root, filepath.FromSlash(specsDir))
	entries, err := os.ReadDir(specsRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		slugDir := filepath.Join(specsRoot, entry.Name())
		legacyPlanDir := filepath.Join(slugDir, "plan")
		planEntries, err := os.ReadDir(legacyPlanDir)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}

		for _, planEntry := range planEntries {
			src := filepath.Join(legacyPlanDir, planEntry.Name())
			dst := filepath.Join(slugDir, planEntry.Name())
			if planEntry.IsDir() {
				if planEntry.Name() != "contracts" {
					continue
				}
				if err := migrateLegacyNestedContracts(root, src, dst, dryRun, result); err != nil {
					return err
				}
				continue
			}
			if err := migrateLegacyNestedArtifact(root, src, dst, dryRun, result); err != nil {
				return err
			}
		}

		if dryRun {
			continue
		}
		if err := removeEmptyDir(filepath.Join(legacyPlanDir, "contracts")); err != nil && !os.IsNotExist(err) {
			return err
		}
		if err := removeEmptyDir(legacyPlanDir); err != nil && !os.IsNotExist(err) {
			return err
		}
	}

	return nil
}

func migrateLegacyNestedContracts(root, srcDir, dstDir string, dryRun bool, result *RefreshResult) error {
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if err := migrateLegacyNestedArtifact(root, filepath.Join(srcDir, entry.Name()), filepath.Join(dstDir, entry.Name()), dryRun, result); err != nil {
			return err
		}
	}
	return nil
}

func migrateLegacyNestedArtifact(root, src, dst string, dryRun bool, result *RefreshResult) error {
	if fileExists(dst) {
		srcContent, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		dstContent, err := os.ReadFile(dst)
		if err != nil {
			return err
		}
		if !bytes.Equal(srcContent, dstContent) {
			return fmt.Errorf("legacy nested artifact differs from canonical file: %s -> %s", rel(root, src), rel(root, dst))
		}
		recordRefreshAction(result, "removed", rel(root, src))
		if dryRun {
			return nil
		}
		return os.Remove(src)
	}

	recordRefreshAction(result, "rewritten", rel(root, dst))
	recordRefreshAction(result, "removed", rel(root, src))
	if dryRun {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.Rename(src, dst)
}

func isSubpath(path, parent string) bool {
	relPath, err := filepath.Rel(parent, path)
	if err != nil {
		return false
	}
	if relPath == "." {
		return false
	}
	return !strings.HasPrefix(relPath, ".."+string(filepath.Separator)) && relPath != ".."
}

func moveDirContentsIntoChild(src, dst string) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}

	dstBase := filepath.Base(dst)
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Name() == dstBase {
			continue
		}
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())
		if err := movePath(srcPath, dstPath, entry.IsDir()); err != nil {
			return err
		}
	}

	return nil
}

func movePath(src, dst string, isDir bool) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.Rename(src, dst); err == nil {
		return nil
	}

	if isDir {
		if err := copyDir(src, dst); err != nil {
			return err
		}
		return os.RemoveAll(src)
	}

	content, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if err := os.WriteFile(dst, content, info.Mode()&os.ModePerm); err != nil {
		return err
	}
	return os.Remove(src)
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func removeEmptyDir(path string) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return nil
	}
	return os.Remove(path)
}

// pruneEmptySkillDir removes the now-empty `<target>/skills/spk-*` (or
// `sdd`) directory after its SKILL.md was deleted. It intentionally keeps the
// parent skills directory and ignores non-skill files.
func pruneEmptySkillDir(root, relPath string) {
	if !strings.HasSuffix(filepath.ToSlash(relPath), "/SKILL.md") {
		return
	}
	_ = removeEmptyDir(filepath.Join(root, filepath.Dir(filepath.FromSlash(relPath))))
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to copy symlink at %s", path)
		}

		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, relPath)
		if entry.IsDir() {
			return os.MkdirAll(target, info.Mode()&os.ModePerm)
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, content, info.Mode()&os.ModePerm)
	})
}

func resolveRefreshSettings(cfg config.Config, options RefreshOptions) (templates.LanguageSettings, string, []string, error) {
	defaultLang := cfg.Language.Default
	if strings.TrimSpace(options.DefaultLang) != "" {
		defaultLang = strings.TrimSpace(options.DefaultLang)
	}
	docsLang := cfg.Language.Docs
	if strings.TrimSpace(options.DocsLang) != "" {
		docsLang = strings.TrimSpace(options.DocsLang)
	}
	agentLang := cfg.Language.Agent
	if strings.TrimSpace(options.AgentLang) != "" {
		agentLang = strings.TrimSpace(options.AgentLang)
	}
	commentsLang := cfg.Language.Comments
	if strings.TrimSpace(options.CommentsLang) != "" {
		commentsLang = strings.TrimSpace(options.CommentsLang)
	}

	languages, err := templates.ResolveLanguageSettings(defaultLang, docsLang, agentLang, commentsLang)
	if err != nil {
		return templates.LanguageSettings{}, "", nil, err
	}

	shell := cfg.Runtime.Shell
	if strings.TrimSpace(options.Shell) != "" {
		shell = strings.TrimSpace(options.Shell)
	}
	shell, err = config.NormalizeShell(shell)
	if err != nil {
		return templates.LanguageSettings{}, "", nil, err
	}

	targets := cfg.Agents.Targets
	if len(options.AgentTargets) > 0 {
		targets = options.AgentTargets
	}
	// Always re-normalize (even when targets came straight from the saved
	// config) so a deprecated target left over in speckeep.yaml quietly
	// drops out of the config on refresh instead of persisting forever.
	targets, err = agents.NormalizeTargets(targets)
	if err != nil {
		return templates.LanguageSettings{}, "", nil, err
	}

	return languages, shell, targets, nil
}

func syncConfig(root string, cfg config.Config, dryRun bool, result *RefreshResult) error {
	content, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal speckeep config: %w", err)
	}
	path, err := cfg.ConfigPath(root)
	if err != nil {
		return err
	}
	return syncManagedFile(root, path, string(content), 0o644, dryRun, result)
}

func syncManagedFile(root, path, content string, mode os.FileMode, dryRun bool, result *RefreshResult) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	current, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		recordRefreshAction(result, "created", rel(root, path))
		if dryRun {
			return nil
		}
		return os.WriteFile(path, []byte(content), mode)
	case err != nil:
		return err
	}

	if bytes.Equal(current, []byte(content)) {
		recordRefreshAction(result, "unchanged", rel(root, path))
		return nil
	}

	recordRefreshAction(result, "updated", rel(root, path))
	if dryRun {
		return nil
	}
	return os.WriteFile(path, []byte(content), mode)
}

func syncAgentsSnippet(root, path, snippetPath string, dryRun bool, result *RefreshResult) error {
	snippetBytes, err := os.ReadFile(snippetPath)
	if err != nil {
		return err
	}
	block := renderManagedAgentsBlock(string(snippetBytes))

	current, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		recordRefreshAction(result, "created", rel(root, path))
		if dryRun {
			return nil
		}
		return os.WriteFile(path, []byte(block), 0o644)
	case err != nil:
		return err
	}

	updated := upsertManagedAgentsBlock(string(current), block)
	if updated == string(current) {
		recordRefreshAction(result, "unchanged", rel(root, path))
		return nil
	}

	recordRefreshAction(result, "updated", rel(root, path))
	if dryRun {
		return nil
	}
	return os.WriteFile(path, []byte(updated), 0o644)
}

func renderManagedAgentsBlock(snippet string) string {
	trimmed := strings.TrimSpace(snippet)
	return AgentsBlockStart + "\n" + trimmed + "\n" + AgentsBlockEnd + "\n"
}

func upsertManagedAgentsBlock(current, block string) string {
	start := strings.Index(current, AgentsBlockStart)
	end := strings.Index(current, AgentsBlockEnd)
	if start >= 0 && end > start {
		end += len(AgentsBlockEnd)
		updated := current[:start] + block + current[end:]
		return normalizeTrailingWhitespace(updated)
	}

	for _, legacy := range []struct {
		start string
		end   string
	}{
		{start: "<!-- draftspec:start -->", end: "<!-- draftspec:end -->"},
	} {
		legacyStart := strings.Index(current, legacy.start)
		legacyEnd := strings.Index(current, legacy.end)
		if legacyStart >= 0 && legacyEnd > legacyStart {
			legacyEnd += len(legacy.end)
			updated := current[:legacyStart] + block + current[legacyEnd:]
			return normalizeTrailingWhitespace(updated)
		}
	}

	for _, header := range []string{"## speckeep", "## SpecKeep", "## Draftspec"} {
		if legacy := strings.Index(current, header); legacy >= 0 {
			updated := current[:legacy] + block
			return normalizeTrailingWhitespace(updated)
		}
	}

	if strings.TrimSpace(current) == "" {
		return block
	}

	updated := strings.TrimRight(current, "\n") + "\n\n" + block
	return normalizeTrailingWhitespace(updated)
}

func normalizeTrailingWhitespace(content string) string {
	return strings.TrimRight(content, "\n") + "\n"
}

func syncAgentFiles(root string, targets []string, language string, shell string, dryRun bool, result *RefreshResult) error {
	files, err := agents.Files(targets, language, shell)
	if err != nil {
		return err
	}
	for _, file := range files {
		target := filepath.Join(root, filepath.FromSlash(file.Path))
		if err := syncManagedFile(root, target, file.Content, file.Mode, dryRun, result); err != nil {
			return err
		}
	}
	return nil
}

func removeOldPrefixAgentArtifacts(root, shell string, dryRun bool, result *RefreshResult) error {
	commands := agents.DefaultCommands(shell)
	oldPaths := append(agents.LegacyPrefixPaths(commands), agents.LegacyCommandWrapperPaths(commands)...)
	oldPaths = append(oldPaths, agents.LegacySkillPhasePaths(commands)...)
	oldPaths = append(oldPaths, agents.LegacySurfacePaths()...)
	oldPaths = append(oldPaths, agents.LegacyOpenCodeCommandPaths(commands)...)
	oldPaths = append(oldPaths, agents.LegacyAmazonQSkillPaths(commands)...)
	oldPaths = append(oldPaths, agents.LegacyContinueSkillPaths(commands)...)
	seen := make(map[string]struct{})
	for _, relPath := range oldPaths {
		normalized := filepath.FromSlash(relPath)
		if _, dup := seen[normalized]; dup {
			continue
		}
		seen[normalized] = struct{}{}
		fullPath := filepath.Join(root, normalized)
		if _, err := os.Stat(fullPath); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		recordRefreshAction(result, "removed", rel(root, fullPath))
		if dryRun {
			continue
		}
		if err := os.Remove(fullPath); err != nil {
			return err
		}
		pruneEmptySkillDir(root, relPath)
	}
	if !dryRun {
		pruneEmptyOpenCodeCommandsDir(root)
	}
	return nil
}

func removeDisabledAgentArtifacts(root string, enabled []string, dryRun bool, result *RefreshResult) error {
	enabledSet := make(map[string]struct{}, len(enabled))
	for _, target := range enabled {
		enabledSet[target] = struct{}{}
	}

	for _, target := range agents.SupportedTargets() {
		if _, ok := enabledSet[target]; ok {
			continue
		}
		paths, err := agents.PathsForTarget(target)
		if err != nil {
			return err
		}
		paths = append(paths, agents.LegacySurfacePathsForTarget(target)...)
		for _, relPath := range paths {
			fullPath := filepath.Join(root, filepath.FromSlash(relPath))
			if _, err := os.Stat(fullPath); errors.Is(err, os.ErrNotExist) {
				continue
			} else if err != nil {
				return err
			}
			recordRefreshAction(result, "removed", rel(root, fullPath))
			if dryRun {
				continue
			}
			if err := os.Remove(fullPath); err != nil {
				return err
			}
			pruneEmptySkillDir(root, relPath)
		}
	}
	return nil
}

var legacyPromptFiles = []string{
	"spec.md", "propose.md", "inspect.md", "plan.md", "tasks.md",
	"implement.md", "verify.md", "converge.md", "challenge.md", "scope.md",
	"research.md", "diagnose.md", "hotfix.md", "handoff.md", "resume.md",
	"recap.md", "rollback.md",
}

func removeLegacyManagedArtifacts(root string, dryRun bool, result *RefreshResult) error {
	legacyPaths := append([]string{
		filepath.ToSlash(filepath.Join(".speckeep", "templates", "prompts", "archive.md")),
		filepath.ToSlash(filepath.Join(".speckeep", "templates", "agents-snippet.md")),
	}, agents.LegacyArchivePaths()...)
	for _, name := range legacyPromptFiles {
		legacyPaths = append(legacyPaths, filepath.ToSlash(filepath.Join(".speckeep", "templates", "prompts", name)))
	}

	for _, relPath := range legacyPaths {
		fullPath := filepath.Join(root, filepath.FromSlash(relPath))
		if _, err := os.Stat(fullPath); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		recordRefreshAction(result, "removed", rel(root, fullPath))
		if dryRun {
			continue
		}
		if err := os.Remove(fullPath); err != nil {
			return err
		}
	}

	return nil
}

func recordRefreshAction(result *RefreshResult, action string, path string) {
	switch action {
	case "created":
		result.Created = append(result.Created, path)
	case "updated":
		result.Updated = append(result.Updated, path)
	case "rewritten":
		result.Rewritten = append(result.Rewritten, path)
	case "unchanged":
		result.Unchanged = append(result.Unchanged, path)
	case "removed":
		result.Removed = append(result.Removed, path)
	}
}

func buildRefreshMessages(result RefreshResult) []string {
	var messages []string
	prefix := ""
	if result.DryRun {
		prefix = "would "
	}
	for _, path := range result.Created {
		messages = append(messages, prefix+"create "+path)
	}
	for _, path := range result.Updated {
		messages = append(messages, prefix+"update "+path)
	}
	for _, path := range result.Rewritten {
		messages = append(messages, prefix+"rewrite "+path)
	}
	for _, path := range result.Removed {
		messages = append(messages, prefix+"remove "+path)
	}
	for _, path := range result.Unchanged {
		messages = append(messages, "unchanged "+path)
	}
	return messages
}

func (r RefreshResult) MarshalJSON() ([]byte, error) {
	type alias RefreshResult
	return json.Marshal(alias(r))
}
