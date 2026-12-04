package agents

type CommandDefinition struct {
	Name        string
	Description string
	PromptPath  string
	Extras      []string
	Optional    bool
	Category    string
}

// coreCommandOrder is the 2.0 default skill surface. Legacy phase prompts
// remain generated as files (package/audit/do reference them), but they are no
// longer top-level skills.
var coreCommandOrder = []string{
	"do",
	"package",
	"audit",
	"grill",
	"repo-map",
	"module-context",
	"constitution",
	"glossary",
}

// DefaultCommands returns the 2.0 skill surface: the flow, pre-flight, and
// durable-context skills. Legacy phase commands are intentionally not
// generated; AllCommands still exposes them for cleanup/tests.
func DefaultCommands(shell string) []CommandDefinition {
	all := allCommands(shell)
	byName := make(map[string]CommandDefinition, len(all))
	for _, cmd := range all {
		byName[cmd.Name] = cmd
	}
	out := make([]CommandDefinition, 0, len(coreCommandOrder))
	for _, name := range coreCommandOrder {
		if cmd, ok := byName[name]; ok {
			out = append(out, cmd)
		}
	}
	return out
}

// AllCommands returns every known command, including legacy phase aliases.
// Only cleanup/migration paths should iterate it; generation uses
// DefaultCommands.
func AllCommands(shell string) []CommandDefinition {
	return allCommands(shell)
}

func allCommands(shell string) []CommandDefinition {
	normalizedShell := normalizeShell(shell)

	return []CommandDefinition{
		{
			Name:        "do",
			Description: "Default one-pass lane: one task card, proof, and gate; no spec/tasks unless escalated",
			PromptPath:  ".speckeep/templates/prompts/do.md",
			Extras:      []string{scriptPath("check-ready", normalizedShell) + " do"},
			Category:    "workflow",
		},
		{
			Name:        "package",
			Description: "Package lane: multi-surface/risky work → spec + tasks + implement (+ optional audit)",
			PromptPath:  ".speckeep/templates/prompts/package.md",
			Extras:      nil,
			Category:    "workflow",
		},
		{
			Name:        "audit",
			Description: "Independent audit in one skill: intent, evidence, diff, loop, scope",
			PromptPath:  ".speckeep/templates/prompts/audit.md",
			Extras:      nil,
			Optional:    true,
			Category:    "workflow",
		},
		{
			Name:        "constitution",
			Description: "Create or update the project constitution",
			PromptPath:  ".speckeep/templates/prompts/constitution.md",
			Extras:      []string{scriptPath("check-ready", normalizedShell) + " constitution"},
			Category:    "workflow",
		},
		{
			Name:        "spec",
			Description: "Package internal: create/update one full spec (prefer /spk-package)",
			PromptPath:  ".speckeep/templates/prompts/spec.md",
			Extras:      []string{scriptPath("check-ready", normalizedShell) + " spec"},
			Category:    "workflow",
		},
		{
			Name:        "propose",
			Description: "Package internal: idea → spec + tasks (prefer /spk-package)",
			PromptPath:  ".speckeep/templates/prompts/propose.md",
			Extras:      []string{scriptPath("check-ready", normalizedShell) + " propose"},
			Category:    "workflow",
		},
		{
			Name:        "inspect",
			Description: "Legacy audit mode: inspect intent/clarity (prefer /spk-audit intent)",
			PromptPath:  ".speckeep/templates/prompts/inspect.md",
			Extras: []string{
				scriptPath("check-ready", normalizedShell) + " inspect",
				scriptPath("inspect-spec", normalizedShell),
			},
			Category: "workflow",
		},
		{
			Name:        "plan",
			Description: "Optional design artifacts for one feature (design-heavy work only)",
			PromptPath:  ".speckeep/templates/prompts/plan.md",
			Extras:      []string{scriptPath("check-ready", normalizedShell) + " plan"},
			Category:    "workflow",
		},
		{
			Name:        "research",
			Description: "Optional technical research: investigate a question and write a cited research.md",
			PromptPath:  ".speckeep/templates/prompts/research.md",
			Extras:      nil,
			Optional:    true,
			Category:    "workflow",
		},
		{
			Name:        "tasks",
			Description: "Create or update tasks for one feature",
			PromptPath:  ".speckeep/templates/prompts/tasks.md",
			Extras:      []string{scriptPath("check-ready", normalizedShell) + " tasks"},
			Category:    "workflow",
		},
		{
			Name:        "implement",
			Description: "Implement one feature from tasks",
			PromptPath:  ".speckeep/templates/prompts/implement.md",
			Extras: []string{
				scriptPath("check-ready", normalizedShell) + " implement",
				scriptPath("list-open-tasks", normalizedShell),
			},
			Category: "workflow",
		},
		{
			Name:        "verify",
			Description: "Legacy audit mode: verify AC/proof (prefer /spk-audit evidence)",
			PromptPath:  ".speckeep/templates/prompts/verify.md",
			Extras: []string{
				scriptPath("check-ready", normalizedShell) + " verify",
				scriptPath("verify-task-state", normalizedShell),
			},
			Category: "workflow",
		},
		{
			Name:        "converge",
			Description: "Legacy audit mode: fast closing loop (prefer /spk-audit loop)",
			PromptPath:  ".speckeep/templates/prompts/converge.md",
			Extras:      []string{scriptPath("check-ready", normalizedShell) + " converge"},
			Optional:    true,
			Category:    "workflow",
		},
		{
			Name:        "handoff",
			Description: "Generate a session handoff document for one feature",
			PromptPath:  ".speckeep/templates/prompts/handoff.md",
			Extras:      []string{scriptPath("list-open-tasks", normalizedShell)},
			Category:    "workflow",
		},
		{
			Name:        "resume",
			Description: "Minimal in-session resume: state packet + next task, then hand over to the phase skill",
			PromptPath:  ".speckeep/templates/prompts/resume.md",
			Extras:      []string{scriptPath("list-open-tasks", normalizedShell)},
			Optional:    true,
			Category:    "workflow",
		},
		{
			Name:        "challenge",
			Description: "Legacy audit mode: adversarial review (prefer /spk-audit challenge)",
			PromptPath:  ".speckeep/templates/prompts/challenge.md",
			Extras:      nil,
			Optional:    true,
			Category:    "workflow",
		},
		{
			Name:        "grill",
			Description: "Optional pre-flight: resolve the design tree and recommend do or package",
			PromptPath:  ".speckeep/templates/prompts/grill.md",
			Extras:      nil,
			Optional:    true,
			Category:    "workflow",
		},
		{
			Name:        "scope",
			Description: "Legacy audit mode: scope boundary check (prefer /spk-audit scope)",
			PromptPath:  ".speckeep/templates/prompts/scope.md",
			Extras:      nil,
			Optional:    true,
			Category:    "workflow",
		},
		{
			Name:        "glossary",
			Description: "Create or update the shared domain-language glossary",
			PromptPath:  ".speckeep/templates/prompts/glossary.md",
			Extras:      nil,
			Optional:    true,
			Category:    "workflow",
		},
		{
			Name:        "recap",
			Description: "Project-level overview of all active features and their current phase",
			PromptPath:  ".speckeep/templates/prompts/recap.md",
			Extras:      []string{scriptPath("list-specs", normalizedShell)},
			Optional:    true,
			Category:    "workflow",
		},
		{
			Name:        "hotfix",
			Description: "Create emergency fix outside the standard phase chain",
			PromptPath:  ".speckeep/templates/prompts/hotfix.md",
			Extras:      nil,
			Optional:    true,
			Category:    "workflow",
		},
		{
			Name:        "diagnose",
			Description: "Optional bug diagnosis loop: reproduce, minimize, hypothesize, instrument, fix, regression-test",
			PromptPath:  ".speckeep/templates/prompts/diagnose.md",
			Extras:      nil,
			Optional:    true,
			Category:    "workflow",
		},
		{
			Name:        "repo-map",
			Description: "Update REPOSITORY_MAP.md navigation index",
			PromptPath:  ".speckeep/templates/prompts/repo-map.md",
			Extras:      nil,
			Optional:    true,
			Category:    "workflow",
		},
		{
			Name:        "module-context",
			Description: "Document a module: write/refresh CONTEXT.md for a folder (purpose, how it works, contracts)",
			PromptPath:  ".speckeep/templates/prompts/module-context.md",
			Extras:      nil,
			Optional:    true,
			Category:    "workflow",
		},
		{
			Name:        "rollback",
			Description: "Roll back completed tasks for a feature, returning them to unfinished state",
			PromptPath:  ".speckeep/templates/prompts/rollback.md",
			Extras:      []string{scriptPath("list-open-tasks", normalizedShell)},
			Optional:    true,
			Category:    "workflow",
		},
	}
}
