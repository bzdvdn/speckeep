package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"speckeep/src/internal/project"
)

func printInitOutput(w io.Writer, result project.InitResult) {
	color := useColor(w)

	agentTargets := "none"
	if len(result.AgentTargets) > 0 {
		agentTargets = strings.Join(result.AgentTargets, ", ")
	}

	fmt.Fprintf(w, "Selected script type: %s\n", result.Shell)
	fmt.Fprintf(w, "Configured languages: docs=%s agent=%s comments=%s\n", result.DocsLang, result.AgentLang, result.CommentsLang)
	if result.SpecsDir != "" || result.ArchiveDir != "" {
		fmt.Fprintf(w, "Configured paths: constitution=%s specs=%s archive=%s\n", result.ConstitutionFile, result.SpecsDir, result.ArchiveDir)
	}
	fmt.Fprintf(w, "enabled agent targets: %s\n\n", agentTargets)

	fmt.Fprintln(w, "Initialize SpecKeep Project")
	steps := initSteps(result)
	for i, step := range steps {
		last := i == len(steps)-1
		printStepLine(w, step, last, color)
	}
	fmt.Fprintln(w)

	if color {
		fmt.Fprintln(w, styleOK(w, "Project ready."))
	} else {
		fmt.Fprintln(w, "Project ready.")
	}
	fmt.Fprintln(w)

	printPanel(w, "Agent Folder Security", []string{
		"Some agents may store credentials, auth tokens, or other private artifacts",
		"inside project-level agent folders (e.g. " + stylePath(w, ".claude/") + ", " + stylePath(w, ".cursor/") + ", " + stylePath(w, ".kilocode/") + ").",
		"Consider adding them (or parts of them) to .gitignore to prevent leaks.",
	})

	printPanel(w, "Next Steps", []string{
		"1. You're already in the project directory.",
		"2. Start using slash commands with your AI agent:",
		"   2.1 " + styleCmd(w, "/spk-constitution") + "  - Establish project principles",
		"   2.2 " + styleCmd(w, "/spk-do") + "             - Default: one task → one do.md card",
		"   2.3 " + styleCmd(w, "/spk-package") + "        - Escalation for multi-surface/risky work",
	})

	printPanel(w, "Optional Skills", []string{
		styleCmd(w, "/spk-audit") + " (optional)       - independent intent/evidence/diff check",
		styleCmd(w, "/spk-grill") + " (optional)      - pre-flight design interview",
		styleCmd(w, "/spk-repo-map") + " (optional)    - navigation index",
		styleCmd(w, "/spk-module-context") + " <path> - module `module-context/context.md`",
	})

	if suggestions := moduleSuggestions(result.RootAbs, result.SpecsDir, result.ArchiveDir); len(suggestions) > 0 {
		lines := []string{"Optional: capture a contract and history for the modules you work in:"}
		for _, module := range suggestions {
			lines = append(lines, "  "+styleCmd(w, "/spk-module-context "+module))
		}
		printPanel(w, "Module Context", lines)
	}

	printPanel(w, "Useful CLI Commands", []string{
		styleCmd(w, "speckeep doctor .") + "        - workspace health check",
		styleCmd(w, "speckeep list-specs .") + "    - list active specs",
		styleCmd(w, "speckeep check <slug> .") + "  - feature status",
		styleCmd(w, "speckeep dashboard .") + "     - visual dashboard",
	})
}

type initStep struct {
	Label  string
	Status string // ok, kept, updated, skipped
	Detail string
}

func initSteps(result project.InitResult) []initStep {
	createdCount := len(result.Created)
	keptCount := len(result.Kept)

	templateDetail := fmt.Sprintf("%d created, %d kept", createdCount, keptCount)

	agentsStatus := "skipped"
	agentsDetail := "no targets"
	if len(result.AgentTargets) > 0 {
		agentsStatus = "ok"
		agentsDetail = strings.Join(result.AgentTargets, ", ")
	}

	agentsSnippetStatus := "kept"
	if result.AgentsSnippetChanged {
		agentsSnippetStatus = "updated"
	}

	gitStatus := result.GitRepoStatus
	if gitStatus == "" {
		gitStatus = "ok"
	}

	return []initStep{
		{Label: "Ensure .speckeep directory structure", Status: "ok"},
		{Label: "Install managed templates", Status: "ok", Detail: templateDetail},
		{Label: "Link SpecKeep block in AGENTS.md", Status: agentsSnippetStatus},
		{Label: "Generate agent target artifacts", Status: agentsStatus, Detail: agentsDetail},
		{Label: "Initialize git repository", Status: gitStatus},
		{Label: "Finalize", Status: "ok", Detail: "project ready"},
	}
}

func printStepLine(w io.Writer, step initStep, last bool, color bool) {
	connector := "├─"
	if last {
		connector = "└─"
	}

	status := renderStepStatus(step.Status, color)
	suffix := renderStepSuffix(step.Status, step.Detail)
	fmt.Fprintf(w, "  %s %s %s (%s)\n", connector, status, step.Label, suffix)
}

func renderStepStatus(status string, color bool) string {
	switch status {
	case "ok":
		return colorize("●", ansiGreen, color)
	case "updated":
		return colorize("●", ansiCyan, color)
	case "kept":
		return colorize("●", ansiYellow, color)
	case "skipped":
		return colorize("○", ansiGray, color)
	case "initialized":
		return colorize("●", ansiGreen, color)
	default:
		return colorize("●", ansiGreen, color)
	}
}

func renderStepSuffix(status string, detail string) string {
	label := status
	if status == "initialized" {
		label = "ok"
	}
	if detail == "" {
		return label
	}
	return label + ": " + detail
}

// moduleSuggestions names top-level folders that look like modules: a manifest
// at their root, or a manifest at the project root itself. It never suggests a
// module that already has a bundle.
func moduleSuggestions(root, specsDir, archiveDir string) []string {
	if root == "" {
		return nil
	}
	manifests := []string{"go.mod", "package.json", "pyproject.toml", "Cargo.toml", "pom.xml", "build.gradle", "build.gradle.kts"}
	hasManifest := func(dir string) bool {
		for _, name := range manifests {
			if info, err := os.Stat(filepath.Join(dir, name)); err == nil && !info.IsDir() {
				return true
			}
		}
		matches, _ := filepath.Glob(filepath.Join(dir, "*.csproj"))
		return len(matches) > 0
	}
	hasBundle := func(dir string) bool {
		for _, rel := range []string{
			filepath.Join("module-context", "context.md"),
			filepath.Join(".agent", "context.md"),
		} {
			if info, err := os.Stat(filepath.Join(dir, rel)); err == nil && !info.IsDir() {
				return true
			}
		}
		return false
	}

	var out []string
	if hasManifest(root) && !hasBundle(root) {
		out = append(out, ".")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return out
	}
	skip := map[string]bool{
		".git": true, ".speckeep": true, "node_modules": true, "vendor": true,
		"dist": true, "build": true, "coverage": true, "bin": true,
	}
	for _, entry := range entries {
		if !entry.IsDir() || skip[entry.Name()] || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		if filepath.ToSlash(dir) == filepath.ToSlash(specsDir) || filepath.ToSlash(dir) == filepath.ToSlash(archiveDir) {
			continue
		}
		if hasBundle(dir) || !hasManifest(dir) {
			continue
		}
		out = append(out, entry.Name())
	}
	sort.Strings(out)
	if len(out) > 3 {
		out = out[:3]
	}
	return out
}
