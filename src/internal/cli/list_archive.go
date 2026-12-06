package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
	"speckeep/src/internal/archivepath"
	"speckeep/src/internal/config"
)

type archiveEntry struct {
	Slug       string `json:"slug"`
	Status     string `json:"status"`
	Reason     string `json:"reason,omitempty"`
	ArchivedAt string `json:"archived_at"`
	Snapshot   string `json:"snapshot"`
	Goal       string `json:"goal,omitempty"`
}

type archiveSummaryFrontmatter struct {
	ReportType string `yaml:"report_type"`
	Slug       string `yaml:"slug"`
	Status     string `yaml:"status"`
	Reason     string `yaml:"reason"`
	ArchivedAt string `yaml:"archived_at"`
}

func newListArchiveCmd() *cobra.Command {
	var (
		filterStatus string
		since        string
		jsonOutput   bool
		verbose      bool
	)

	cmd := &cobra.Command{
		Use:   "list-archive [path]",
		Short: "List archived features",
		Long: `List archived features from the configured archive directory.

Shows one entry per slug (most recent snapshot). Use --status to filter
by archive status, and --since to filter by date.`,
		Example: `  speckeep list-archive .
  speckeep list-archive . --status deferred
  speckeep list-archive . --since 2026-01-01
  speckeep list-archive . --json`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) == 1 {
				root = args[0]
			}

			var sinceTime time.Time
			if since != "" {
				t, err := time.Parse("2006-01-02", since)
				if err != nil {
					return fmt.Errorf("invalid --since date %q: use YYYY-MM-DD format", since)
				}
				sinceTime = t
			}

			entries, err := loadArchiveEntries(root, filterStatus, sinceTime)
			if err != nil {
				return err
			}

			if jsonOutput {
				payload, err := json.MarshalIndent(entries, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}

			printArchiveList(cmd, entries, filterStatus, since, verbose)
			return nil
		},
	}

	cmd.Flags().StringVar(&filterStatus, "status", "", "Filter by status: completed, superseded, abandoned, rejected, deferred")
	cmd.Flags().StringVar(&since, "since", "", "Filter by archive date (YYYY-MM-DD)")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&verbose, "verbose", false, "Add the archived goal to the table")

	return cmd
}

func loadArchiveEntries(root, filterStatus string, since time.Time) ([]archiveEntry, error) {
	cfg, err := config.Load(context.Background(), root)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	archiveDir, err := cfg.ArchiveDir(root)
	if err != nil {
		return nil, err
	}

	snapshots, err := archivepath.ListSnapshots(archiveDir)
	if err != nil {
		return nil, err
	}

	// Keep the newest snapshot per slug (ListSnapshots is sorted by date).
	latest := map[string]archivepath.Snapshot{}
	for _, snapshot := range snapshots {
		latest[snapshot.Slug] = snapshot
	}

	var entries []archiveEntry
	for slug, snapshot := range latest {
		entry := parseArchiveSummary(filepath.Join(snapshot.Dir, "summary.md"), slug, snapshot.Date)

		if filterStatus != "" && entry.Status != filterStatus {
			continue
		}
		if !since.IsZero() {
			datePart := snapshot.Date
			if len(datePart) > 10 {
				datePart = datePart[:10]
			}
			if entryDate, err := time.Parse("2006-01-02", datePart); err == nil && entryDate.Before(since) {
				continue
			}
		}
		entries = append(entries, entry)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Snapshot > entries[j].Snapshot
	})
	return entries, nil
}

func parseArchiveSummary(path, slug, snapshot string) archiveEntry {
	entry := archiveEntry{Slug: slug, Snapshot: snapshot, ArchivedAt: snapshot}
	content, err := os.ReadFile(path)
	if err != nil {
		return entry
	}

	raw := string(content)
	if strings.HasPrefix(raw, "---\n") {
		rest := strings.TrimPrefix(raw, "---\n")
		if end := strings.Index(rest, "\n---\n"); end >= 0 {
			var fm archiveSummaryFrontmatter
			if err := yaml.Unmarshal([]byte(rest[:end]), &fm); err == nil {
				entry.Status = fm.Status
				entry.Reason = fm.Reason
			}
		}
	}
	for _, line := range strings.Split(raw, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "- goal: ") {
			entry.Goal = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "- goal: "))
			break
		}
	}
	return entry
}

func printArchiveList(cmd *cobra.Command, entries []archiveEntry, filterStatus, since string, verbose bool) {
	w := cmd.OutOrStdout()

	if len(entries) == 0 {
		label := "archive"
		if filterStatus != "" {
			label = filterStatus + " archive"
		}
		fmt.Fprintf(w, "No entries in %s.\n", label)
		return
	}

	// Column widths
	slugW, statusW, dateW, reasonW := 4, 6, 11, 6
	for _, e := range entries {
		if l := utf8.RuneCountInString(e.Slug); l > slugW {
			slugW = l
		}
		if l := utf8.RuneCountInString(e.Status); l > statusW {
			statusW = l
		}
		if l := utf8.RuneCountInString(e.ArchivedAt); l > dateW {
			dateW = l
		}
		if l := utf8.RuneCountInString(e.Reason); l > reasonW {
			reasonW = l
		}
	}

	header := fmt.Sprintf("%-*s  %-*s  %-*s  %s",
		slugW, "SLUG",
		statusW, "STATUS",
		dateW, "ARCHIVED_AT",
		"REASON",
	)
	if verbose {
		header = fmt.Sprintf("%-*s  %s", slugW+statusW+dateW+reasonW+8, header, "GOAL")
	}
	sep := strings.Repeat("─", slugW+statusW+dateW+reasonW+8)

	fmt.Fprintln(w, styleMuted(w, header))
	fmt.Fprintln(w, styleMuted(w, sep))

	for _, e := range entries {
		statusStyled := e.Status
		switch e.Status {
		case "completed":
			statusStyled = styleOK(w, e.Status)
		case "deferred":
			statusStyled = styleWarn(w, e.Status)
		case "abandoned", "rejected":
			statusStyled = styleError(w, e.Status)
		}

		row := fmt.Sprintf("%-*s  %s%s  %-*s  %s",
			slugW, e.Slug,
			statusStyled,
			strings.Repeat(" ", statusW-utf8.RuneCountInString(e.Status)),
			dateW, e.ArchivedAt,
			styleMuted(w, e.Reason),
		)
		if verbose {
			row += "  " + e.Goal
		}
		fmt.Fprintln(w, row)
	}

	fmt.Fprintf(w, "\n%d archived feature(s)", len(entries))
	if filterStatus != "" {
		fmt.Fprintf(w, " [status: %s]", filterStatus)
	}
	if since != "" {
		fmt.Fprintf(w, " [since: %s]", since)
	}
	fmt.Fprintln(w)
}
