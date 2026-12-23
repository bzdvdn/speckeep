package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
	"speckeep/src/internal/modules"
	"speckeep/src/internal/project"
	"speckeep/src/internal/tasks"
	"speckeep/src/internal/workflow"
)

func newContextCmd() *cobra.Command {
	var jsonOutput bool
	var projectMode bool
	var sessionMode bool
	var checkBudget bool
	var maxTokens int

	cmd := &cobra.Command{
		Use:           "context <slug> [path]",
		Short:         "Show context budget for a feature or for the whole project",
		SilenceUsage:  true,
		SilenceErrors: true,
		Long: `Display how many tokens each phase loads for a feature.
With --project it reports the always-on footprint, startup pack and prompt sizes
of the workspace, so a team can compare its context cost with another workflow.
With --session it estimates what one agent session loads: always-on block,
summary, rules, lane prompt, map, glossary, touched module contexts, history and
feature artifacts. --session --check exits 1 when the limit is exceeded.

Examples:
  speckeep context my-feature
  speckeep context my-feature --session
  speckeep context my-feature --session --check
  speckeep context my-feature --json
  speckeep context --project .
  speckeep context --project . --json
`,
		Args: func(cmd *cobra.Command, args []string) error {
			if projectMode {
				return cobra.MaximumNArgs(1)(cmd, args)
			}
			return cobra.RangeArgs(1, 2)(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if projectMode {
				if len(args) == 1 {
					root = args[0]
				}
				return runProjectContext(cmd, root, jsonOutput)
			}
			if len(args) == 2 {
				root = args[1]
			}
			slug := args[0]

			cfg, err := config.Load(context.Background(), root)
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}

			state, err := workflow.State(context.Background(), root, slug)
			if err != nil {
				return fmt.Errorf("get feature state: %w", err)
			}

			if sessionMode {
				if maxTokens <= 0 {
					maxTokens = defaultSessionTokenBudget
				}
				return runSessionContext(cmd, root, slug, state, cfg, maxTokens, checkBudget, jsonOutput)
			}

			contextInfo := calculateContextBudget(root, slug, state, cfg)

			if jsonOutput {
				payload := contextReport{
					Slug:        slug,
					Phase:       state.Phase,
					Phases:      contextInfo.Phases,
					TotalTokens: totalContextTokens(contextInfo),
				}
				encoded, err := encodeJSON(payload)
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(encoded))
				return nil
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Context Budget for: %s\n", slug)
			fmt.Fprintf(cmd.OutOrStdout(), "Phase: %s\n\n", state.Phase)

			totalTokens := 0
			for _, phase := range contextInfo.Phases {
				tokens := phase.EstimatedTokens
				status := "✓"
				if !phase.Exists {
					status = " "
					tokens = 0
				}
				fmt.Fprintf(cmd.OutOrStdout(), "[%s] %-20s %6d tokens  %s\n", status, phase.Name, tokens, phase.Path)
				totalTokens += tokens
			}

			fmt.Fprintf(cmd.OutOrStdout(), "\nTotal active context: %d tokens\n", totalTokens)
			fmt.Fprintf(cmd.OutOrStdout(), "Recommended limit: %d tokens; session budget: `speckeep context <slug> --session`\n", defaultSessionTokenBudget)

			if totalTokens > defaultSessionTokenBudget {
				fmt.Fprintf(cmd.OutOrStdout(), "\n⚠️  WARNING: feature artifacts exceed %d tokens — move detail out of default reads\n", defaultSessionTokenBudget)
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output the context budget as JSON")
	cmd.Flags().BoolVar(&projectMode, "project", false, "Report the always-on block, startup pack and prompt footprint instead of one feature")
	cmd.Flags().BoolVar(&sessionMode, "session", false, "Estimate the context one agent session loads for this feature")
	cmd.Flags().BoolVar(&checkBudget, "check", false, "With --session: exit 1 when the session context exceeds --max-tokens")
	cmd.Flags().IntVar(&maxTokens, "max-tokens", defaultSessionTokenBudget, "With --session: session context limit in tokens")
	return cmd
}

const defaultSessionTokenBudget = 16000

type projectEntry struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Bytes  int    `json:"bytes"`
	Tokens int    `json:"tokens"`
}

type projectBudget struct {
	Root          string         `json:"root"`
	AlwaysOn      []projectEntry `json:"always_on"`
	OnDemand      []projectEntry `json:"on_demand"`
	AlwaysOnBytes int            `json:"always_on_bytes"`
	AlwaysOnTok   int            `json:"always_on_tokens"`
	LargestPrompt int            `json:"largest_prompt_tokens"`
	Startup       []startupLane  `json:"startup,omitempty"`
}

type startupLane struct {
	Lane   string `json:"lane"`
	Prompt string `json:"prompt"`
	Bytes  int    `json:"bytes"`
	Tokens int    `json:"tokens"`
}

func runProjectContext(cmd *cobra.Command, root string, jsonOutput bool) error {
	if abs, err := filepath.Abs(root); err == nil {
		root = abs
	}
	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	draftspecDir, err := cfg.DraftspecDir(root)
	if err != nil {
		return err
	}
	templatesDir, err := cfg.TemplatesDir(root)
	if err != nil {
		return err
	}

	agentsPath := filepath.Join(root, cfg.Agents.AgentsFile)
	block, hasBlock := readManagedAgentsBlock(agentsPath)
	budget := projectBudget{Root: root}
	add := func(list *[]projectEntry, name, path string, data []byte) {
		entry := projectEntry{Name: name, Path: relPath(root, path), Bytes: len(data), Tokens: roughTokens(len(data))}
		*list = append(*list, entry)
	}

	blockName := "AGENTS.md managed block"
	if !hasBlock {
		blockName = "AGENTS.md (no managed block)"
	}
	add(&budget.AlwaysOn, blockName, agentsPath, block)
	summaryPath := filepath.Join(draftspecDir, "constitution.summary.md")
	if data, err := os.ReadFile(summaryPath); err == nil {
		add(&budget.AlwaysOn, "constitution.summary.md", summaryPath, data)
	}
	for _, entry := range budget.AlwaysOn {
		budget.AlwaysOnBytes += entry.Bytes
		budget.AlwaysOnTok += entry.Tokens
	}

	addOnDemand := func(name, path string) {
		if data, err := os.ReadFile(path); err == nil {
			add(&budget.OnDemand, name, path, data)
		}
	}
	addOnDemand("rules.md", filepath.Join(draftspecDir, "rules.md"))
	addOnDemand("commands.md", filepath.Join(templatesDir, "commands.md"))
	promptDir := filepath.Join(templatesDir, "prompts")
	if entries, err := os.ReadDir(promptDir); err == nil {
		for _, entry := range entries {
			if entry.IsDir() || filepath.Ext(entry.Name()) != ".md" {
				continue
			}
			addOnDemand("prompts/"+entry.Name(), filepath.Join(promptDir, entry.Name()))
		}
	}
	for _, entry := range budget.OnDemand {
		if strings.HasPrefix(entry.Name, "prompts/") && entry.Tokens > budget.LargestPrompt {
			budget.LargestPrompt = entry.Tokens
		}
	}
	onDemandBytes := map[string]int{}
	for _, entry := range budget.OnDemand {
		onDemandBytes[entry.Name] = entry.Bytes
	}
	for _, lane := range []struct {
		name, prompt string
	}{
		{"card (/spk-do)", "do.md"},
		{"package (/spk-package)", "package.md"},
		{"audit (/spk-audit)", "audit.md"},
	} {
		promptBytes := onDemandBytes["prompts/"+lane.prompt]
		if promptBytes == 0 {
			continue
		}
		bytes := budget.AlwaysOnBytes + promptBytes
		budget.Startup = append(budget.Startup, startupLane{
			Lane:   lane.name,
			Prompt: lane.prompt,
			Bytes:  bytes,
			Tokens: roughTokens(bytes),
		})
	}

	if jsonOutput {
		encoded, err := encodeJSON(budget)
		if err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), string(encoded))
		return nil
	}

	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "Project Context Budget: %s\n\n", budget.Root)
	fmt.Fprintln(out, "Always-on (every session):")
	printProjectEntries(out, budget.AlwaysOn)
	fmt.Fprintf(out, "Total always-on: %d B  ~%d tokens\n\n", budget.AlwaysOnBytes, budget.AlwaysOnTok)
	fmt.Fprintln(out, "Startup pack (always-on + lane prompt; rules load on demand):")
	for _, entry := range budget.Startup {
		fmt.Fprintf(out, "  %-24s %6d B  ~%d tokens\n", entry.Lane, entry.Bytes, entry.Tokens)
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out, "On demand:")
	printProjectEntries(out, budget.OnDemand)
	fmt.Fprintf(out, "Largest prompt: ~%d tokens\n", budget.LargestPrompt)
	return nil
}

func printProjectEntries(out io.Writer, entries []projectEntry) {
	for _, entry := range entries {
		fmt.Fprintf(out, "  %-28s %6d B  ~%d tokens\n", entry.Name, entry.Bytes, entry.Tokens)
	}
}

// readManagedAgentsBlock returns the speckeep-managed block, or the whole file
// when the markers are missing (older or hand-written entries).
func readManagedAgentsBlock(path string) ([]byte, bool) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	start := bytes.Index(content, []byte(project.AgentsBlockStart))
	end := bytes.Index(content, []byte(project.AgentsBlockEnd))
	if start < 0 || end <= start {
		return content, false
	}
	end += len(project.AgentsBlockEnd)
	return content[start:end], true
}

func roughTokens(size int) int {
	return (size + 3) / 4
}

// contextReport is the machine-readable shape of `speckeep context --json`.
type contextReport struct {
	Slug        string         `json:"slug"`
	Phase       string         `json:"phase"`
	Phases      []PhaseContext `json:"phases"`
	TotalTokens int            `json:"total_tokens"`
}

func totalContextTokens(info ContextBudget) int {
	total := 0
	for _, phase := range info.Phases {
		total += phase.EstimatedTokens
	}
	return total
}

type PhaseContext struct {
	Name            string `json:"name"`
	Path            string `json:"path"`
	Exists          bool   `json:"exists"`
	EstimatedTokens int    `json:"estimated_tokens"`
	Description     string `json:"description"`
}

type ContextBudget struct {
	Phases []PhaseContext
}

func calculateContextBudget(root, slug string, state workflow.FeatureState, cfg config.Config) ContextBudget {
	specsDir, _ := cfg.SpecsDir(root)
	draftspecDir, _ := cfg.DraftspecDir(root)

	specPath, _ := featurepaths.ResolveSpec(specsDir, slug)
	cardPath, _ := featurepaths.ResolveTaskCard(specsDir, slug)
	inspectPath, _ := featurepaths.ResolveInspect(specsDir, slug)
	planPath, _ := featurepaths.ResolvePlan(specsDir, slug)
	tasksPath, _ := featurepaths.ResolveTasks(specsDir, slug)
	dataModelPath, _ := featurepaths.ResolveDataModel(specsDir, slug)
	constitutionSummaryPath := filepath.Join(draftspecDir, "constitution.summary.md")

	budget := ContextBudget{
		Phases: []PhaseContext{
			{
				Name:            "Constitution Summary",
				Path:            relPath(root, constitutionSummaryPath),
				Exists:          fileExists(constitutionSummaryPath),
				EstimatedTokens: estimateTokens(constitutionSummaryPath),
				Description:     "Compact policy context reused across phases",
			},
			{
				Name:            "Spec",
				Path:            relPath(root, specPath),
				Exists:          state.SpecExists,
				EstimatedTokens: estimateTokens(specPath),
				Description:     "Feature requirements and acceptance criteria",
			},
			{
				Name:            "Task Card",
				Path:            relPath(root, cardPath),
				Exists:          state.CardExists,
				EstimatedTokens: estimateTokens(cardPath),
				Description:     "One-pass task card: goal, acceptance, tasks, proof",
			},
			{
				Name:            "Inspect Report",
				Path:            relPath(root, inspectPath),
				Exists:          state.InspectExists,
				EstimatedTokens: estimateTokens(inspectPath),
				Description:     "Quality gate verification",
			},
			{
				Name:            "Plan",
				Path:            relPath(root, planPath),
				Exists:          state.PlanExists,
				EstimatedTokens: estimateTokens(planPath),
				Description:     "Implementation decisions and surfaces",
			},
			{
				Name:            "Tasks",
				Path:            relPath(root, tasksPath),
				Exists:          state.TasksExists,
				EstimatedTokens: estimateTokens(tasksPath),
				Description:     "Task breakdown with AC coverage",
			},
			{
				Name:            "Data Model",
				Path:            relPath(root, dataModelPath),
				Exists:          fileExists(dataModelPath),
				EstimatedTokens: estimateTokens(dataModelPath),
				Description:     "Entity definitions",
			},
		},
	}

	// A card carries its tasks inside do.md; the separate Tasks row would
	// point at the same file while reporting it as absent.
	if state.CardExists && !state.TasksExists {
		filtered := make([]PhaseContext, 0, len(budget.Phases))
		for _, phase := range budget.Phases {
			if phase.Name == "Tasks" {
				continue
			}
			filtered = append(filtered, phase)
		}
		budget.Phases = filtered
	}

	return budget
}

type sessionEntry struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Bytes  int    `json:"bytes"`
	Tokens int    `json:"tokens"`
}

type sessionBudget struct {
	Slug        string         `json:"slug"`
	Phase       string         `json:"phase"`
	Entries     []sessionEntry `json:"entries"`
	TotalBytes  int            `json:"total_bytes"`
	TotalTokens int            `json:"total_tokens"`
	LimitTokens int            `json:"limit_tokens"`
	OverBudget  bool           `json:"over_budget"`
}

func runSessionContext(cmd *cobra.Command, root, slug string, state workflow.FeatureState, cfg config.Config, maxTokens int, checkBudget, jsonOutput bool) error {
	if abs, err := filepath.Abs(root); err == nil {
		root = abs
	}
	budget, err := buildSessionBudget(context.Background(), root, slug, state, cfg, maxTokens)
	if err != nil {
		return err
	}
	if jsonOutput {
		encoded, err := encodeJSON(budget)
		if err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), string(encoded))
	} else {
		out := cmd.OutOrStdout()
		fmt.Fprintf(out, "Session Context Budget: %s (phase %s)\n\n", slug, state.Phase)
		for _, entry := range budget.Entries {
			fmt.Fprintf(out, "  %-38s %6d B  ~%d tokens  %s\n", entry.Name, entry.Bytes, entry.Tokens, entry.Path)
		}
		fmt.Fprintf(out, "\nTotal session context: %d B  ~%d tokens (limit %d)\n", budget.TotalBytes, budget.TotalTokens, budget.LimitTokens)
		if budget.OverBudget {
			fmt.Fprintf(out, "WARNING: over budget by %d tokens — trim module contexts/card or move detail out of default reads\n", budget.TotalTokens-budget.LimitTokens)
		}
	}
	if checkBudget && budget.OverBudget {
		return newExitError(1, fmt.Sprintf("session context %d tokens exceeds limit %d", budget.TotalTokens, budget.LimitTokens))
	}
	return nil
}

func buildSessionBudget(ctx context.Context, root, slug string, state workflow.FeatureState, cfg config.Config, maxTokens int) (sessionBudget, error) {
	budget := sessionBudget{Slug: slug, Phase: state.Phase, LimitTokens: maxTokens}
	seenPaths := map[string]bool{}
	addFile := func(name, path string) {
		if strings.TrimSpace(path) == "" {
			return
		}
		abs := path
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(root, filepath.FromSlash(path))
		}
		abs, err := filepath.Abs(abs)
		if err != nil || seenPaths[abs] {
			return
		}
		data, err := os.ReadFile(abs)
		if err != nil {
			return
		}
		seenPaths[abs] = true
		entry := sessionEntry{Name: name, Path: relPath(root, abs), Bytes: len(data), Tokens: roughTokens(len(data))}
		budget.Entries = append(budget.Entries, entry)
		budget.TotalBytes += entry.Bytes
		budget.TotalTokens += entry.Tokens
	}

	draftspecDir, err := cfg.DraftspecDir(root)
	if err != nil {
		return sessionBudget{}, err
	}
	templatesDir, err := cfg.TemplatesDir(root)
	if err != nil {
		return sessionBudget{}, err
	}
	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		return sessionBudget{}, err
	}

	agentsPath := filepath.Join(root, cfg.Agents.AgentsFile)
	if block, ok := readManagedAgentsBlock(agentsPath); ok || len(block) > 0 {
		addBytes := func(name, path string, data []byte) {
			abs, err := filepath.Abs(path)
			if err != nil || len(data) == 0 || seenPaths[abs] {
				return
			}
			seenPaths[abs] = true
			entry := sessionEntry{Name: name, Path: relPath(root, abs), Bytes: len(data), Tokens: roughTokens(len(data))}
			budget.Entries = append(budget.Entries, entry)
			budget.TotalBytes += entry.Bytes
			budget.TotalTokens += entry.Tokens
		}
		addBytes("always-on (AGENTS.md block)", agentsPath, block)
	}
	addFile("constitution.summary.md", filepath.Join(draftspecDir, "constitution.summary.md"))
	addFile("rules.md (reference)", filepath.Join(draftspecDir, "rules.md"))

	lanePrompt := "do.md"
	if state.Phase == "package" {
		lanePrompt = "package.md"
	}
	addFile("lane prompt (prompts/"+lanePrompt+")", filepath.Join(templatesDir, "prompts", lanePrompt))
	addFile("REPOSITORY_MAP.md", filepath.Join(root, "REPOSITORY_MAP.md"))
	addFile("glossary.md", filepath.Join(draftspecDir, "glossary.md"))

	if path, err := taskFile(ctx, root, slug); err == nil {
		if doc, parseErr := tasks.Parse(path); parseErr == nil {
			seenModules := map[string]bool{}
			for _, task := range doc.Tasks() {
				for _, touch := range task.Touches {
					module, resolveErr := modules.Resolve(root, touch)
					if resolveErr != nil || module.IsRoot() || seenModules[module.Path] {
						continue
					}
					seenModules[module.Path] = true
					if module.ContextPath != "" {
						addFile("module context ("+module.Path+")", module.ContextPath)
					}
					if fragment := latestModuleFragment(root, module.Path); fragment != "" {
						addFile("module history ("+module.Path+")", fragment)
					}
				}
			}
		}
	}

	if cardPath, ok := featurepaths.ResolveTaskCard(specsDir, slug); ok && state.CardExists {
		addFile("feature card (do.md)", cardPath)
	} else {
		if specPath, ok := featurepaths.ResolveSpec(specsDir, slug); ok {
			addFile("spec.md", specPath)
		}
		if tasksPath, ok := featurepaths.ResolveTasksOnly(specsDir, slug); ok {
			addFile("tasks.md", tasksPath)
		}
		if planPath, ok := featurepaths.ResolvePlan(specsDir, slug); ok {
			addFile("plan.md", planPath)
		}
		if dataModelPath, ok := featurepaths.ResolveDataModel(specsDir, slug); ok {
			addFile("data-model.md", dataModelPath)
		}
	}

	budget.OverBudget = budget.LimitTokens > 0 && budget.TotalTokens > budget.LimitTokens
	return budget, nil
}

func estimateTokens(path string) int {
	if !fileExists(path) {
		return 0
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return 0
	}

	// Rough and deliberately simple: ~4 bytes per token. Keep the feature and
	// project views on the same scale.
	return roughTokens(len(content))
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
