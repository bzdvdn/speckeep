package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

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
	Log      string `json:"log,omitempty"`
}

type checksPacket struct {
	Slug    string           `json:"slug"`
	Checks  []string         `json:"checks"`
	Results []checkRunResult `json:"results,omitempty"`
	LogDir  string           `json:"log_dir,omitempty"`
	Failed  bool             `json:"failed"`
}

type checkRunOptions struct {
	LogDir  string
	Timeout time.Duration
	Env     []string
}

func newChecksCmd() *cobra.Command {
	var (
		jsonOut bool
		run     bool
		quiet   bool
		logDir  string
		timeout time.Duration
		envVars []string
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
			if logDir != "" && !run {
				return fmt.Errorf("--log requires --run")
			}
			opts := checkRunOptions{LogDir: logDir, Timeout: timeout, Env: envVars}
			packet, err := buildChecksPacket(context.Background(), root, args[0], run, opts)
			if err != nil {
				return err
			}
			if jsonOut {
				payload, err := encodeJSON(packet)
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
	cmd.Flags().StringVar(&logDir, "log", "", "With --run: save command, stdout, stderr, exit and meta under this directory")
	cmd.Flags().DurationVar(&timeout, "timeout", 0, "With --run: per-check timeout (0 = none)")
	cmd.Flags().StringArrayVar(&envVars, "env", nil, "With --run: extra environment variable KEY=VALUE (repeatable)")
	return cmd
}

func buildChecksPacket(ctx context.Context, root, slug string, run bool, opts checkRunOptions) (checksPacket, error) {
	cfg, err := config.Load(ctx, root)
	if err != nil {
		return checksPacket{}, err
	}
	packet := checksPacket{Slug: slug, LogDir: opts.LogDir}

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
	for i, command := range packet.Checks {
		result := runCheck(ctx, root, command, opts, i+1)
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
func runCheck(ctx context.Context, root, command string, opts checkRunOptions, index int) checkRunResult {
	result := checkRunResult{Command: command}
	if needsShell(command) {
		result.Skipped = true
		result.Reason = "shell syntax; run it yourself or add a plain command"
		return finishCheckLog(root, command, result, opts, index, "", "", time.Now())
	}
	fields := strings.Fields(command)
	if len(fields) == 0 {
		result.Skipped = true
		result.Reason = "empty command"
		return finishCheckLog(root, command, result, opts, index, "", "", time.Now())
	}

	runCtx := ctx
	cancel := func() {}
	if opts.Timeout > 0 {
		runCtx, cancel = context.WithTimeout(ctx, opts.Timeout)
	}
	defer cancel()

	execCmd := exec.CommandContext(runCtx, fields[0], fields[1:]...)
	execCmd.Dir = root
	if len(opts.Env) > 0 {
		execCmd.Env = append(os.Environ(), opts.Env...)
	}
	var stdout, stderr, combined bytes.Buffer
	execCmd.Stdout = io.MultiWriter(&combined, &stdout)
	execCmd.Stderr = io.MultiWriter(&combined, &stderr)
	started := time.Now()
	err := execCmd.Run()

	result.Output = tailLines(strings.TrimSpace(combined.String()), 20)
	if err != nil {
		result.Failed = true
		if runCtx.Err() == context.DeadlineExceeded {
			result.ExitCode = -1
			result.Reason = "timeout after " + opts.Timeout.String()
		} else if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			result.ExitCode = -1
			result.Reason = err.Error()
		}
	}
	result = finishCheckLog(root, command, result, opts, index, stdout.String(), stderr.String(), started)
	if result.ExitCode == 0 && !result.Skipped {
		result.Output = ""
	}
	return result
}

type checkLogMeta struct {
	Command    string   `json:"command"`
	ExitCode   int      `json:"exit_code"`
	Cwd        string   `json:"cwd"`
	StartedAt  string   `json:"started_at"`
	DurationMS int64    `json:"duration_ms"`
	Timeout    string   `json:"timeout,omitempty"`
	EnvKeys    []string `json:"env_keys,omitempty"`
	Skipped    bool     `json:"skipped,omitempty"`
	Reason     string   `json:"reason,omitempty"`
}

func finishCheckLog(root, command string, result checkRunResult, opts checkRunOptions, index int, stdout, stderr string, started time.Time) checkRunResult {
	if opts.LogDir == "" {
		return result
	}
	dir := opts.LogDir
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	dir = filepath.Join(dir, fmt.Sprintf("%02d-%s", index, safeCheckName(command)))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		result.Skipped = true
		result.Reason = "cannot create log dir: " + err.Error()
		return result
	}
	write := func(name, body string) {
		_ = os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644)
	}
	write("command.txt", command+"\n")
	write("stdout.log", stdout)
	write("stderr.log", stderr)
	write("exit.txt", fmt.Sprintf("%d\n", result.ExitCode))
	meta := checkLogMeta{
		Command:    command,
		ExitCode:   result.ExitCode,
		Cwd:        root,
		StartedAt:  started.Format(time.RFC3339),
		DurationMS: time.Since(started).Milliseconds(),
		Skipped:    result.Skipped,
		Reason:     result.Reason,
	}
	if opts.Timeout > 0 {
		meta.Timeout = opts.Timeout.String()
	}
	for _, entry := range opts.Env {
		if name, _, ok := strings.Cut(entry, "="); ok {
			meta.EnvKeys = append(meta.EnvKeys, name)
		}
	}
	if encoded, err := encodeJSON(meta); err == nil {
		write("meta.json", string(encoded)+"\n")
	}
	if rel, err := filepath.Rel(root, dir); err == nil && !strings.HasPrefix(rel, "..") {
		result.Log = filepath.ToSlash(rel)
	} else {
		result.Log = filepath.ToSlash(dir)
	}
	return result
}

func safeCheckName(command string) string {
	var out strings.Builder
	for _, r := range strings.ToLower(command) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			out.WriteRune(r)
		default:
			out.WriteRune('-')
		}
		if out.Len() >= 40 {
			break
		}
	}
	value := strings.Trim(out.String(), "-")
	if value == "" {
		value = "check"
	}
	return value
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
	if packet.LogDir != "" {
		fmt.Fprintf(w, "logs: %s\n", packet.LogDir)
	}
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
