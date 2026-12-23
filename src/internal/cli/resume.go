package cli

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"speckeep/src/internal/config"
	"speckeep/src/internal/modules"
	"speckeep/src/internal/tasks"
	"speckeep/src/internal/workflow"
)

type resumeTask struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Touches []string `json:"touches,omitempty"`
	Proof   string   `json:"proof,omitempty"`
}

type resumePacket struct {
	Slug        string      `json:"slug"`
	Phase       string      `json:"phase"`
	ReadyFor    string      `json:"ready_for,omitempty"`
	Branch      string      `json:"branch,omitempty"`
	BranchWrong bool        `json:"branch_mismatch,omitempty"`
	Open        int         `json:"open"`
	Total       int         `json:"total"`
	Goal        string      `json:"goal,omitempty"`
	Out         string      `json:"out,omitempty"`
	Acceptance  []string    `json:"acceptance,omitempty"`
	Next        *resumeTask `json:"next,omitempty"`
	Module      string      `json:"module,omitempty"`
	Context     string      `json:"context,omitempty"`
	Contexts    []string    `json:"contexts,omitempty"`
	History     string      `json:"history,omitempty"`
	Histories   []string    `json:"histories,omitempty"`
	Checks      []string    `json:"checks,omitempty"`
	Blockers    []string    `json:"blockers,omitempty"`
}

func newResumeCmd() *cobra.Command {
	var (
		jsonOut bool
		limit   int
	)
	cmd := &cobra.Command{
		Use:   "resume <slug> [path]",
		Short: "Print the smallest packet needed to continue a feature",
		Long: `A read-only pointer for the next pass: the first open task, only its Touches
paths, the module contract and last history fragment, the checks to run, and the
blockers. It replaces re-reading the card, map and spec at the start of every
pass. Nothing is written.

This is a CLI command, not the retired resume skill.`,
		Example: `  speckeep resume export-report .
  speckeep resume export-report . --json`,
		Args:          cobra.RangeArgs(1, 2),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) > 1 {
				root = args[1]
			}
			packet, err := buildResumePacket(context.Background(), root, args[0], limit)
			if err != nil {
				return err
			}
			if jsonOut {
				payload, err := encodeJSON(packet)
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}
			printResume(cmd, packet)
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	cmd.Flags().IntVar(&limit, "history", 1, "How many module history fragments to name (0 = none)")
	return cmd
}

func buildResumePacket(ctx context.Context, root, slug string, historyLimit int) (resumePacket, error) {
	cfg, err := config.Load(ctx, root)
	if err != nil {
		return resumePacket{}, err
	}
	state, err := workflow.State(ctx, root, slug)
	if err != nil {
		return resumePacket{}, err
	}
	packet := resumePacket{
		Slug:        state.Slug,
		Phase:       state.Phase,
		ReadyFor:    state.ReadyFor,
		Branch:      state.CurrentBranch,
		BranchWrong: state.BranchMismatch,
		Open:        state.TasksOpen,
		Total:       state.TasksTotal,
	}
	if state.Archived {
		packet.Blockers = append(packet.Blockers, "feature is already archived")
	}
	if state.BranchMismatch {
		packet.Blockers = append(packet.Blockers, fmt.Sprintf("branch mismatch: on %s, expected feature/%s", state.CurrentBranch, state.Slug))
	}

	var allTouches []string
	if path, err := taskFile(ctx, root, slug); err == nil {
		if doc, parseErr := tasks.Parse(path); parseErr == nil {
			all := doc.Tasks()
			packet.Total = len(all)
			packet.Open = 0
			for _, task := range all {
				allTouches = append(allTouches, task.Touches...)
				if task.Done {
					continue
				}
				packet.Open++
				if packet.Next == nil {
					packet.Next = &resumeTask{ID: task.ID, Title: task.Title, Touches: task.Touches, Proof: task.Proof}
				}
			}
			for _, task := range all {
				if task.Proof != "" {
					if command := commandFromProof(task.Proof); command != "" {
						packet.Checks = append(packet.Checks, command)
					}
				}
			}
		}
	}

	var focus []string
	if packet.Next != nil {
		focus = packet.Next.Touches
	}
	resolved := modulesForTouches(root, focus)
	if len(resolved) == 0 {
		// A task may touch only tests or docs, which usually belong to no
		// module. Fall back to every module the card touches so the packet
		// still names the contract and the checks.
		resolved = modulesForTouches(root, allTouches)
	}
	if len(resolved) > 0 {
		packet.Module = resolved[0].Path
		for _, owner := range resolved {
			if owner.ContextPath != "" {
				packet.Contexts = appendUniqueStrings(packet.Contexts, owner.ContextPath)
			}
			if historyLimit > 0 && owner.HistoryDir != "" {
				if fragment := latestModuleFragment(root, owner.Path); fragment != "" {
					packet.Histories = appendUniqueStrings(packet.Histories, fragment)
				}
			}
			packet.Checks = append(packet.Checks, modules.VerifyCommands(root, owner.ContextPath)...)
		}
		if len(packet.Contexts) > 0 {
			packet.Context = packet.Contexts[0]
		}
		if len(packet.Histories) > 0 {
			packet.History = packet.Histories[0]
		}
	}
	if packet.Next != nil {
		brief := workflow.NextTaskBrief(cfg, root, slug, packet.Next.ID)
		packet.Goal = brief.Goal
		packet.Out = brief.Out
		packet.Acceptance = brief.Acceptance
	}
	packet.Checks = append(packet.Checks, cfg.Workflow.Checks...)
	packet.Checks = dedupeCommands(packet.Checks)

	if check, checkErr := buildCheckResult(ctx, cfg, root, state); checkErr == nil {
		for _, finding := range check.CheckFindings {
			if finding.Severity == workflow.SeverityError {
				packet.Blockers = append(packet.Blockers, finding.Message)
			}
		}
	}
	packet.Blockers = dedupeCommands(packet.Blockers)
	return packet, nil
}

// modulesForTouches resolves every touched path to its module and drops the
// project-root fallback, so a task touching tests/ and server/export/ still
// names the module that owns the behaviour.
func modulesForTouches(root string, touches []string) []modules.Module {
	var out []modules.Module
	seen := map[string]bool{}
	for _, touch := range touches {
		module, err := modules.Resolve(root, touch)
		if err != nil || module.IsRoot() || seen[module.Path] {
			continue
		}
		seen[module.Path] = true
		out = append(out, module)
	}
	return out
}

// commandFromProof turns "command exit=0 go test ./..." into the command.
func commandFromProof(proof string) string {
	fields := strings.Fields(proof)
	if len(fields) < 3 || !strings.EqualFold(fields[0], "command") {
		return ""
	}
	if !strings.HasPrefix(fields[1], "exit=") {
		return ""
	}
	return strings.Join(fields[2:], " ")
}

func dedupeCommands(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

func appendUniqueStrings(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

// latestModuleFragment returns the newest changelog fragment of a module.
func latestModuleFragment(root, modulePath string) string {
	entries, err := collectModuleFragments(root)
	if err != nil {
		return ""
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].sort > entries[j].sort })
	for _, entry := range entries {
		if entry.Module == modulePath {
			return entry.Path
		}
	}
	return ""
}

func printResume(cmd *cobra.Command, packet resumePacket) {
	w := cmd.OutOrStdout()
	next := "none — all tasks are closed"
	if packet.Next != nil {
		next = packet.Next.ID + " — " + packet.Next.Title
	}
	branch := packet.Branch
	if branch == "" {
		branch = "-"
	} else if packet.BranchWrong {
		branch += " (mismatch)"
	}
	fmt.Fprintf(w, "slug: %s\tphase: %s\tbranch: %s\n", packet.Slug, packet.Phase, branch)
	if packet.Goal != "" {
		fmt.Fprintf(w, "goal: %s\n", packet.Goal)
	}
	if packet.Out != "" {
		fmt.Fprintf(w, "out: %s\n", packet.Out)
	}
	fmt.Fprintf(w, "next: %s\n", next)
	fmt.Fprintf(w, "open: %d/%d\n", packet.Open, packet.Total)
	if len(packet.Acceptance) > 0 {
		fmt.Fprintf(w, "acceptance: %s\n", strings.Join(packet.Acceptance, " | "))
	}
	if packet.Next != nil && len(packet.Next.Touches) > 0 {
		fmt.Fprintf(w, "touches: %s\n", strings.Join(packet.Next.Touches, ", "))
	}
	if packet.Next != nil && packet.Next.Proof != "" {
		fmt.Fprintf(w, "proof-plan: %s\n", packet.Next.Proof)
	}
	if len(packet.Contexts) > 0 {
		fmt.Fprintf(w, "context: %s\n", strings.Join(packet.Contexts, ", "))
	} else if packet.Context != "" {
		fmt.Fprintf(w, "context: %s\n", packet.Context)
	}
	if len(packet.Histories) > 0 {
		fmt.Fprintf(w, "history: %s\n", strings.Join(packet.Histories, ", "))
	} else if packet.History != "" {
		fmt.Fprintf(w, "history: %s\n", packet.History)
	}
	if len(packet.Checks) > 0 {
		fmt.Fprintf(w, "checks: %s\n", strings.Join(packet.Checks, " | "))
	}
	if len(packet.Blockers) == 0 {
		fmt.Fprintln(w, "blockers: -")
	} else {
		fmt.Fprintf(w, "blockers: %s\n", strings.Join(packet.Blockers, " | "))
	}
}
