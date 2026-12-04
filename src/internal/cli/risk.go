package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
)

func newRiskCmd() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "risk <slug> [path]",
		Short: "Assess feature risk and recommend the card or package lane",
		Long: `Analyze a feature and recommend the lane it needs: one do.md card or a full package.

The assessment reads spec.md when a package exists, otherwise the do.md card.

Examples:
  speckeep risk my-feature
  speckeep risk my-feature --json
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

			risk := assessRisk(root, slug, cfg)

			if jsonOutput {
				payload, err := json.MarshalIndent(struct {
					Slug string `json:"slug"`
					RiskAssessment
				}{Slug: slug, RiskAssessment: risk}, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}

			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Risk Assessment: %s\n\n", slug)
			fmt.Fprintf(out, "Overall risk level: %s\n\n", risk.Level)

			fmt.Fprintf(out, "Risk factors:\n")
			for _, factor := range risk.Factors {
				fmt.Fprintf(out, "  [%s] %s (score: %d/10)\n", factor.Level, factor.Name, factor.Score)
				if factor.Reason != "" {
					fmt.Fprintf(out, "         %s\n", factor.Reason)
				}
			}

			fmt.Fprintf(out, "\nTotal score: %d/50\n", risk.TotalScore)
			fmt.Fprintf(out, "Recommended lane: %s\n", risk.RecommendedLane)
			if risk.RecommendedLane == "package" {
				fmt.Fprintf(out, "\nThis needs /spk-package: spec.md + tasks.md, plus plan.md when the design is real.\n")
			} else {
				fmt.Fprintf(out, "\nOne do.md card is enough; escalate to /spk-package if contracts, data, or several modules are involved.\n")
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output the assessment as JSON")
	return cmd
}

type RiskFactor struct {
	Name   string `json:"name"`
	Score  int    `json:"score"`
	Level  string `json:"level"`
	Reason string `json:"reason,omitempty"`
}

type RiskAssessment struct {
	Level           string       `json:"level"`
	TotalScore      int          `json:"total_score"`
	RecommendedLane string       `json:"recommended_lane"`
	Factors         []RiskFactor `json:"factors"`
}

// assessRisk prefers the package spec when present and falls back to the card,
// so a 2.0 feature is never reported as "spec not created".
func assessRisk(root, slug string, cfg config.Config) RiskAssessment {
	specsDir, _ := cfg.SpecsDir(root)

	docPath, docLabel := resolveRiskDoc(specsDir, slug)

	factors := []RiskFactor{
		assessComplexity(docPath, docLabel),
		assessSecurityImpact(docPath, docLabel),
		assessDataChanges(specsDir, slug),
		assessAPIChanges(specsDir, slug),
		assessDependencies(docPath, docLabel),
	}

	totalScore := 0
	for i := range factors {
		factors[i].Level = riskLevel(factors[i].Score)
		totalScore += factors[i].Score
	}

	level := "low"
	if totalScore > 15 {
		level = "medium"
	}
	if totalScore > 30 {
		level = "high"
	}

	lane := "card"
	if totalScore > 20 {
		lane = "package"
	}

	return RiskAssessment{
		Level:           level,
		TotalScore:      totalScore,
		RecommendedLane: lane,
		Factors:         factors,
	}
}

func riskLevel(score int) string {
	switch {
	case score > 6:
		return "high"
	case score > 3:
		return "medium"
	default:
		return "low"
	}
}

func resolveRiskDoc(specsDir, slug string) (path, label string) {
	if specPath, ok := featurepaths.ResolveSpec(specsDir, slug); ok && fileExists(specPath) {
		return specPath, "Spec"
	}
	if cardPath, ok := featurepaths.ResolveTaskCard(specsDir, slug); ok && fileExists(cardPath) {
		return cardPath, "Card"
	}
	return featurepaths.Spec(specsDir, slug), "Spec"
}

func assessComplexity(docPath, docLabel string) RiskFactor {
	if !fileExists(docPath) {
		return RiskFactor{Name: "Complexity", Score: 5, Reason: docLabel + " not yet created, assuming medium complexity"}
	}

	content, err := os.ReadFile(docPath)
	if err != nil {
		return RiskFactor{Name: "Complexity", Score: 5, Reason: "Cannot read " + strings.ToLower(docLabel)}
	}

	acceptanceCount := strings.Count(string(content), "AC-")
	requirementCount := strings.Count(string(content), "RQ-")

	total := acceptanceCount + requirementCount
	if total == 0 {
		return RiskFactor{Name: "Complexity", Score: 3, Reason: "No acceptance criteria or requirements found"}
	}
	if total > 10 {
		return RiskFactor{Name: "Complexity", Score: 8, Reason: fmt.Sprintf("High complexity: %d criteria/requirements", total)}
	}
	if total > 5 {
		return RiskFactor{Name: "Complexity", Score: 5, Reason: fmt.Sprintf("Medium complexity: %d criteria/requirements", total)}
	}
	return RiskFactor{Name: "Complexity", Score: 2, Reason: fmt.Sprintf("Low complexity: %d criteria/requirements", total)}
}

func assessSecurityImpact(docPath, docLabel string) RiskFactor {
	if !fileExists(docPath) {
		return RiskFactor{Name: "Security Impact", Score: 3, Reason: docLabel + " not yet created"}
	}

	content, err := os.ReadFile(docPath)
	if err != nil {
		return RiskFactor{Name: "Security Impact", Score: 3}
	}

	securityKeywords := []string{"auth", "permission", "token", "password", "secret", "encrypt", "access control", "CORS", "CSRF"}
	found := 0
	for _, keyword := range securityKeywords {
		if strings.Contains(strings.ToLower(string(content)), keyword) {
			found++
		}
	}

	if found > 2 {
		return RiskFactor{Name: "Security Impact", Score: 8, Reason: fmt.Sprintf("Security-related: %d keywords found", found)}
	}
	if found > 0 {
		return RiskFactor{Name: "Security Impact", Score: 5, Reason: fmt.Sprintf("Some security concerns: %d keywords found", found)}
	}
	return RiskFactor{Name: "Security Impact", Score: 1, Reason: "No obvious security concerns"}
}

func assessDataChanges(specsDir, slug string) RiskFactor {
	dataModelPath := featurepaths.DataModel(specsDir, slug)
	if !fileExists(dataModelPath) {
		dataModelPath = featurepaths.LegacyDataModel(specsDir, slug)
	}

	if !fileExists(dataModelPath) {
		return RiskFactor{Name: "Data Changes", Score: 3, Reason: "Data model not yet created"}
	}

	content, err := os.ReadFile(dataModelPath)
	if err != nil {
		return RiskFactor{Name: "Data Changes", Score: 3}
	}

	entityCount := strings.Count(string(content), "DM-")
	if entityCount > 5 {
		return RiskFactor{Name: "Data Changes", Score: 8, Reason: fmt.Sprintf("Many entities: %d", entityCount)}
	}
	if entityCount > 0 {
		return RiskFactor{Name: "Data Changes", Score: 4, Reason: fmt.Sprintf("Some entities: %d", entityCount)}
	}
	return RiskFactor{Name: "Data Changes", Score: 1, Reason: "No data model changes"}
}

func assessAPIChanges(specsDir, slug string) RiskFactor {
	contractsDir := featurepaths.ContractsDir(specsDir, slug)
	if !dirExists(contractsDir) {
		contractsDir = featurepaths.LegacyContractsDir(specsDir, slug)
	}

	if !dirExists(contractsDir) {
		return RiskFactor{Name: "API Changes", Score: 2, Reason: "No contracts directory"}
	}

	entries, err := os.ReadDir(contractsDir)
	if err != nil {
		return RiskFactor{Name: "API Changes", Score: 2}
	}

	apiCount := 0
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
			apiCount++
		}
	}

	if apiCount > 2 {
		return RiskFactor{Name: "API Changes", Score: 7, Reason: fmt.Sprintf("Multiple API contracts: %d", apiCount)}
	}
	if apiCount > 0 {
		return RiskFactor{Name: "API Changes", Score: 4, Reason: fmt.Sprintf("Some API contracts: %d", apiCount)}
	}
	return RiskFactor{Name: "API Changes", Score: 1, Reason: "No API changes"}
}

func assessDependencies(docPath, docLabel string) RiskFactor {
	if !fileExists(docPath) {
		return RiskFactor{Name: "Dependencies", Score: 3, Reason: docLabel + " not yet created"}
	}

	content, err := os.ReadFile(docPath)
	if err != nil {
		return RiskFactor{Name: "Dependencies", Score: 3}
	}

	depKeywords := []string{"external", "third-party", "integration", "API", "webhook", "service"}
	found := 0
	for _, keyword := range depKeywords {
		if strings.Contains(strings.ToLower(string(content)), keyword) {
			found++
		}
	}

	if found > 2 {
		return RiskFactor{Name: "Dependencies", Score: 7, Reason: fmt.Sprintf("Many external dependencies: %d keywords", found)}
	}
	if found > 0 {
		return RiskFactor{Name: "Dependencies", Score: 4, Reason: fmt.Sprintf("Some external dependencies: %d keywords", found)}
	}
	return RiskFactor{Name: "Dependencies", Score: 1, Reason: "No external dependencies"}
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}
