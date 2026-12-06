package agents

type CommandDefinition struct {
	Name        string
	Description string
	PromptPath  string
	Extras      []string
	Optional    bool
	Category    string
}

// coreCommandOrder is the 2.0 default skill surface. Legacy phase names remain
// only for cleanup of 1.x workspaces.
var coreCommandOrder = []string{
	"do",
	"package",
	"audit",
	"grill",
	"repo-map",
	"module-context",
	"module-changes",
	"constitution",
	"glossary",
}

// legacyCommandNames are the removed 1.x phase commands. They are not
// generated; the paths are used by refresh/doctor to clean old workspaces.
var legacyCommandNames = []string{
	"spec",
	"propose",
	"inspect",
	"plan",
	"tasks",
	"implement",
	"verify",
	"converge",
	"handoff",
	"resume",
	"challenge",
	"scope",
	"research",
	"diagnose",
	"hotfix",
	"recap",
	"rollback",
}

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

// AllCommands returns the active commands plus synthetic legacy names used by
// cleanup/migration paths. Legacy entries have no PromptPath.
func AllCommands(shell string) []CommandDefinition {
	all := allCommands(shell)
	for _, name := range legacyCommandNames {
		all = append(all, CommandDefinition{Name: name, Category: "legacy"})
	}
	return all
}

func allCommands(shell string) []CommandDefinition {
	normalizedShell := normalizeShell(shell)

	return []CommandDefinition{
		{
			Name:        "do",
			Description: "Default one-pass lane: one do.md task card, proof, and gate; no spec/tasks unless escalated",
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
			Name:        "grill",
			Description: "Optional pre-flight: resolve the design tree and recommend do or package",
			PromptPath:  ".speckeep/templates/prompts/grill.md",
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
			Name:        "repo-map",
			Description: "Update REPOSITORY_MAP.md navigation index",
			PromptPath:  ".speckeep/templates/prompts/repo-map.md",
			Extras:      nil,
			Optional:    true,
			Category:    "workflow",
		},
		{
			Name:        "module-context",
			Description: "Document a module: write/refresh module-context/context.md for a folder (purpose, how it works, contracts)",
			PromptPath:  ".speckeep/templates/prompts/module-context.md",
			Extras:      nil,
			Optional:    true,
			Category:    "workflow",
		},
		{
			Name:        "module-changes",
			Description: "Write or repair per-module change fragments in module-context/changelog",
			PromptPath:  ".speckeep/templates/prompts/module-changes.md",
			Extras:      nil,
			Optional:    true,
			Category:    "workflow",
		},
	}
}
