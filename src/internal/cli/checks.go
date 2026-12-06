package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"speckeep/src/internal/config"
	"speckeep/src/internal/modules"
	"speckeep/src/internal/tasks"
)

type checkRunResult struct {
	Command  string `json:"command"`
	ExitCode int    `json:"exit_code"`
	Failed   bool   `json:"failed"`
	Output   string `json:"output,omitempty"`
	Skipped  bool   `json:"skipped,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

type checksPacket struct {
	Slug    string           `json:"slug"`
	Checks  []string         `json:"checks"`
	Results []checkRunResult `json:"results,omitempty"`
	Failed  bool             `json:"failed"`
}

func newChecksCmd() *cobra.Command {
	var (
		jsonOut bool
		run     bool
		quiet   bool
	)
	cmd := &cobra.Command{
		Use:   "checks <slug> [path]",
		Short: "List or run the checks a feature must keep passing",
		Long: `Merges, in order: command proofs recorded on the card, the "## Verify"
commands of each touched module's module-context/context.md, and workflow.checks from
.speckeep/speckeep.yaml.

Without --run it only prints them. With --run each command is executed directly
(no shell), so the same list works on Linux, macOS and Windows. Commands that
depend on shell syntax are reported instead of being guessed.`,
		Example: `  speckeep checks export-report .
  speckeep checks export-report . --run
  speckeep checks export-report . --json`,
		Args:          cobra.RangeArgs(1, 2),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) > 1 {
				root = args[1]
			}
			packet, err := buildChecksPacket(context.Background(), root, args[0], run)
			if err != nil {
				return err
			}
			if jsonOut {
				payload, err := json.MarshalIndent(packet, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
			} else {
				printChecks(cmd, packet, quiet)
			}
			if packet.Failed {
				return fmt.Errorf("checks failed")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&run, "run", false, "Execute the checks (no shell)")
	cmd.Flags().BoolVar(&quiet, "quiet", false, "With --run: ok/fail lines only, no output tails")
	return cmd
}

func buildChecksPacket(ctx context.Context, root, slug string, run bool) (checksPacket, error) {
	cfg, err := config.Load(ctx, root)
	if err != nil {
		return checksPacket{}, err
	}
	packet := checksPacket{Slug: slug}

	if path, err := taskFile(ctx, root, slug); err == nil {
		if doc, parseErr := tasks.Parse(path); parseErr == nil {
			for _, task := range doc.Tasks() {
				if command := commandFromProof(task.Proof); command != "" {
					packet.Checks = append(packet.Checks, command)
				}
			}
			for _, task := range doc.Tasks() {
				for _, touch := range task.Touches {
					module, modErr := modules.Resolve(root, touch)
					if modErr != nil || module.IsRoot() {
						continue
					}
					packet.Checks = append(packet.Checks, modules.VerifyCommands(root, module.ContextPath)...)
				}
			}
		}
	}
	packet.Checks = append(packet.Checks, cfg.Workflow.Checks...)
	packet.Checks = dedupeCommands(packet.Checks)

	if !run {
		return packet, nil
	}
	for _, command := range packet.Checks {
		result := runCheck(ctx, root, command)
		packet.Results = append(packet.Results, result)
		if result.Failed {
			packet.Failed = true
		}
	}
	return packet, nil
}

// runCheck executes one command without a shell. A command that needs a shell
// ("a && b", pipes, redirection) is not run: guessing its meaning across
// Windows and POSIX shells is worse than reporting it.
func runCheck(ctx context.Context, root, command string) checkRunResult {
	result := checkRunResult{Command: command}
	if needsShell(command) {
		result.Skipped = true
		result.Reason = "shell syntax; run it yourself or add a plain command"
		return result
	}
	fields := strings.Fields(command)
	if len(fields) == 0 {
		result.Skipped = true
		result.Reason = "empty command"
		return result
	}
	execCmd := exec.CommandContext(ctx, fields[0], fields[1:]...)
	execCmd.Dir = root
	output, err := execCmd.CombinedOutput()
	result.Output = tailLines(string(output), 20)
	if err != nil {
		result.Failed = true
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			result.ExitCode = -1
			result.Reason = err.Error()
		}
	}
	return result
}

func needsShell(command string) bool {
	return strings.ContainsAny(command, "|&;><")
}

func tailLines(text string, limit int) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if len(lines) <= limit {
		return strings.Join(lines, "\n")
	}
	return strings.Join(lines[len(lines)-limit:], "\n")
}

func printChecks(cmd *cobra.Command, packet checksPacket, quiet bool) {
	w := cmd.OutOrStdout()
	if len(packet.Checks) == 0 {
		fmt.Fprintln(w, "No checks: no command proofs, no module Verify section, no workflow.checks.")
		return
	}
	for _, command := range packet.Checks {
		fmt.Fprintln(w, command)
	}
	if len(packet.Results) == 0 {
		fmt.Fprintf(w, "\n%d checks (not run)\n", len(packet.Checks))
		return
	}
	fmt.Fprintln(w)
	for _, result := range packet.Results {
		switch {
		case result.Skipped:
			fmt.Fprintf(w, "skip  %s — %s\n", result.Command, result.Reason)
		case result.Failed:
			fmt.Fprintf(w, "fail  %s — exit %d\n", result.Command, result.ExitCode)
			if result.Output != "" && !quiet {
				fmt.Fprintln(w, indentBlock(result.Output))
			}
		default:
			fmt.Fprintf(w, "ok    %s\n", result.Command)
		}
	}
}

func indentBlock(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = "      " + line
	}
	return strings.Join(lines, "\n")
}
