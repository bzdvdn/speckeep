package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
	"speckeep/src/internal/project"
	"speckeep/src/internal/workflow"
)

func newContextCmd() *cobra.Command {
	var jsonOutput bool
	var projectMode bool

	cmd := &cobra.Command{
		Use:   "context <slug> [path]",
		Short: "Show context budget for a feature or for the whole project",
		Long: `Display how many tokens each phase loads for a feature.
With --project it reports the always-on footprint and the prompt sizes of the
workspace, so a team can compare its context cost with another workflow.

Examples:
  speckeep context my-feature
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

			contextInfo := calculateContextBudget(root, slug, state, cfg)

			if jsonOutput {
				payload := contextReport{
					Slug:        slug,
					Phase:       state.Phase,
					Phases:      contextInfo.Phases,
					TotalTokens: totalContextTokens(contextInfo),
				}
				encoded, err := json.MarshalIndent(payload, "", "  ")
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
			fmt.Fprintf(cmd.OutOrStdout(), "Recommended limit: 50000 tokens (OpenSpec-style)\n")

			if totalTokens > 50000 {
				fmt.Fprintf(cmd.OutOrStdout(), "\n⚠️  WARNING: Context exceeds 50KB limit\n")
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output the context budget as JSON")
	cmd.Flags().BoolVar(&projectMode, "project", false, "Report the always-on block and prompt footprint instead of one feature")
	return cmd
}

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

	if jsonOutput {
		encoded, err := json.MarshalIndent(budget, "", "  ")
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

// readManagedAgentsBlock returns the SpecKeep-managed block, or the whole file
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
