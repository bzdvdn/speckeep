package cli

import "github.com/spf13/cobra"

func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "speckeep",
		Short: "A lightweight project context kit for development agents and humans",
		Long: `speckeep — specification-driven development kit for agents and humans

Default lane: /spk-do — one do.md card (Goal/AC/tasks/proof), then speckeep check and archive.
Package lane (escalation): /spk-package — spec + tasks + implement for multi-module, contract/data/security, cross-service, or unclear work.
Audit (on demand): /spk-audit — intent, evidence, diff, loop, scope, or challenge.
The constitution is mandatory: check, guard, and archive block without it.

Quick start:
  speckeep init . --lang en --shell sh --agents codex
  speckeep doctor .
  speckeep demo ./speckeep-demo --agents claude

For agents:
  /spk-constitution          — create or update the constitution
  /spk-do <slug>             — default: one task → do.md card
  /spk-package <slug>        — escalation: spec + tasks + implement
  /spk-audit <mode> <slug>   — intent | evidence | diff | loop | scope | challenge
  /spk-grill <idea>          — resolve the design tree before writing anything
  /spk-repo-map              — navigation index (REPOSITORY_MAP.md)
  /spk-module-context <path> — module contract (<path>/module-context/context.md)
  /spk-glossary              — shared domain language (.speckeep/glossary.md)

Close by replying archive (default) or finish (local merge); check prints both.

CLI commands:
  speckeep doctor .                      — workspace health check
  speckeep list-specs .                  — list active features
  speckeep check <slug> . [--json]       — feature readiness and next command
  speckeep check . --all                 — all features table
  speckeep guard .                       — CI gate: fail unless every feature is closeable
  speckeep dashboard .                   — visual dashboard
  speckeep status <slug> . [--json]      — compact state packet
  speckeep context <slug> .              — per-artifact context budget
  speckeep baseline <slug> .             — snapshot card Touches as the proof baseline
  speckeep archive <slug> . [--compact]  — archive a closeable feature
  speckeep finish <slug> . [--stack]     — archive + merge --no-ff + delete local branch
  speckeep trace <slug> . --files        — changed files mapped to tasks
  speckeep task close <slug> <id> .      — mark a task done with a validated Proof
  speckeep resume <slug> . [--json]      — smallest packet to continue the feature
  speckeep where <path> .                — module, history, owners, checks for a path
  speckeep checks <slug> . [--run]       — list or run the feature's checks
  speckeep fix <slug> . [--apply]        — diagnose drift and repair the safe parts
  speckeep trace --file <path> .         — which feature changed a file
  speckeep log .                         — history: module fragments + archive closes
  speckeep changes new <slug> .          — scaffold fragments for touched owners
  speckeep feature <slug> .              — detailed view for one feature
  speckeep features .                    — workflow table for all features
  speckeep risk <slug> . [--json]        — card or package recommendation
  speckeep converge <slug> .             — cheap closing loop (exit 1 on gaps)
  speckeep schema .                      — lane model and artifact preset
  speckeep demo [path]                   — worked example workspace
  speckeep explore .                     — exploration workspace before a card
  speckeep refresh .                     — update managed templates/scripts/skills
  speckeep self check|upgrade            — manage the speckeep binary
  speckeep import <openspec|speckit> .   — migrate feature packages
  speckeep export <slug> . --output f.md — export artifacts
  speckeep list-archive [path]           — list archived features

Documentation:
  README.md — overview and examples
  docs/en/ or docs/ru/ — extended documentation`,
		Version: Version,
	}

	cmd.SetHelpTemplate(`{{speckeepBanner .}}{{with (or .Long .Short)}}{{. | trimTrailingWhitespaces}}

{{end}}{{if or .Runnable .HasSubCommands}}{{.UsageString}}{{end}}`)

	cmd.SetHelpCommand(newHelpCmd())

	cmd.PersistentFlags().BoolVar(&jsonPretty, "pretty", false, "indent JSON output (compact by default)")

	cmd.AddCommand(newInitCmd())
	cmd.AddCommand(newRefreshCmd())
	cmd.AddCommand(newAddAgentCmd())
	cmd.AddCommand(newListAgentsCmd())
	cmd.AddCommand(newRemoveAgentCmd())
	cmd.AddCommand(newCleanupAgentsCmd())
	cmd.AddCommand(newDoctorCmd())
	cmd.AddCommand(newStatusCmd())
	cmd.AddCommand(newDashboardCmd())
	cmd.AddCommand(newFeatureCmd())
	cmd.AddCommand(newFeaturesCmd())
	cmd.AddCommand(newMigrateCmd())
	cmd.AddCommand(newListSpecsCmd())
	cmd.AddCommand(newShowSpecCmd())
	cmd.AddCommand(newCheckCmd())
	cmd.AddCommand(newTraceCmd())
	cmd.AddCommand(newDemoCmd())
	cmd.AddCommand(newExportCmd())
	cmd.AddCommand(newExploreCmd())
	cmd.AddCommand(newContextCmd())
	cmd.AddCommand(newSchemaCmd())
	cmd.AddCommand(newRiskCmd())
	cmd.AddCommand(newInternalCmd())
	cmd.AddCommand(newBaselineCmd())
	cmd.AddCommand(newLogCmd())
	cmd.AddCommand(newTaskCmd())
	cmd.AddCommand(newResumeCmd())
	cmd.AddCommand(newWhereCmd())
	cmd.AddCommand(newChecksCmd())
	cmd.AddCommand(newChangesCmd())
	cmd.AddCommand(newFixCmd())
	cmd.AddCommand(newArchiveCmd())
	cmd.AddCommand(newFinishCmd())
	cmd.AddCommand(newListArchiveCmd())
	cmd.AddCommand(newConvergeCmd())
	cmd.AddCommand(newGuardCmd())
	cmd.AddCommand(newImportCmd())
	cmd.AddCommand(newSelfCmd())

	return cmd
}
