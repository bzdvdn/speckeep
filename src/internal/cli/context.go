package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
	"speckeep/src/internal/workflow"
)

func newContextCmd() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "context <slug> [path]",
		Short: "Show context budget for a feature",
		Long: `Display how many tokens each phase loads for a feature.
Helps teams optimize context usage and identify phases that consume too much.

Examples:
  speckeep context my-feature
  speckeep context my-feature --json
`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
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
	return cmd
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

	words := len(strings.Fields(string(content)))

	avgTokensPerWord := 1.3
	return int(float64(words) * avgTokensPerWord)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
