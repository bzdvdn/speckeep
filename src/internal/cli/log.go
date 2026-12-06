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

	"github.com/spf13/cobra"
	"speckeep/src/internal/archivepath"
	"speckeep/src/internal/config"
)

type logEntry struct {
	Date   string `json:"date"`
	Slug   string `json:"slug"`
	Kind   string `json:"kind"` // change | archive
	Module string `json:"module,omitempty"`
	Status string `json:"status,omitempty"`
	Title  string `json:"title"`
	Card   string `json:"card,omitempty"`
	Path   string `json:"path"`
	sort   string
}

func newLogCmd() *cobra.Command {
	var (
		since   string
		slug    string
		module  string
		jsonOut bool
		limit   int
	)

	cmd := &cobra.Command{
		Use:   "log [path]",
		Short: "Show the project history: module change fragments and archive closes",
		Long: `Read-only chronological view. Reads per-module .agent/changelog/*.md
fragments and archived feature summaries; nothing is written.

Use it instead of a shared CHANGELOG file: unique fragment names never conflict
on parallel branches.`,
		Example: `  speckeep log .
  speckeep log . --since 2026-11-01
  speckeep log . --slug export-report --json
  speckeep log . --module server/report_export`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) == 1 {
				root = args[0]
			}
			if abs, err := filepath.Abs(root); err == nil {
				root = abs
			}
			entries, err := collectLog(context.Background(), root, since, slug, module)
			if err != nil {
				return err
			}
			if limit > 0 && len(entries) > limit {
				entries = entries[:limit]
			}
			if jsonOut {
				encoded, err := json.MarshalIndent(entries, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(encoded))
				return nil
			}
			printLog(cmd, entries)
			return nil
		},
	}
	cmd.Flags().StringVar(&since, "since", "", "Only entries on/after this date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&slug, "slug", "", "Only entries for this feature slug")
	cmd.Flags().StringVar(&module, "module", "", "Only module fragments under this path")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	cmd.Flags().IntVar(&limit, "limit", 50, "Maximum entries to print (0 = all)")
	return cmd
}

func collectLog(ctx context.Context, root, since, slug, module string) ([]logEntry, error) {
	var entries []logEntry
	var sinceTime time.Time
	if since != "" {
		parsed, err := time.Parse("2006-01-02", since)
		if err != nil {
			return nil, fmt.Errorf("invalid --since date %q: use YYYY-MM-DD", since)
		}
		sinceTime = parsed
	}
	keep := func(entry logEntry) bool {
		if slug != "" && entry.Slug != slug {
			return false
		}
		if module != "" && !strings.HasPrefix(entry.Module, strings.Trim(module, "/")) {
			return false
		}
		if !sinceTime.IsZero() {
			date, err := time.Parse("2006-01-02", entry.Date)
			if err == nil && date.Before(sinceTime) {
				return false
			}
		}
		return true
	}

	fragments, err := collectModuleFragments(root)
	if err != nil {
		return nil, err
	}
	for _, entry := range fragments {
		if keep(entry) {
			entries = append(entries, entry)
		}
	}

	cfg, err := config.Load(ctx, root)
	if err == nil {
		if archiveDir, cfgErr := cfg.ArchiveDir(root); cfgErr == nil {
			snapshots, snapErr := archivepath.ListSnapshots(archiveDir)
			if snapErr == nil {
				for _, snapshot := range snapshots {
					summary := parseArchiveSummary(filepath.Join(snapshot.Dir, "summary.md"), snapshot.Slug, snapshot.Date)
					date := snapshot.Date
					if len(date) > 10 {
						date = date[:10]
					}
					entry := logEntry{
						Date:   date,
						Slug:   snapshot.Slug,
						Kind:   "archive",
						Status: summary.Status,
						Title:  summary.Goal,
						Path:   filepath.ToSlash(snapshot.Dir),
						sort:   date + "-000000-" + snapshot.Slug,
					}
					if entry.Title == "" {
						entry.Title = summary.Reason
					}
					if keep(entry) {
						entries = append(entries, entry)
					}
				}
			}
		}
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].sort != entries[j].sort {
			return entries[i].sort > entries[j].sort
		}
		return entries[i].Slug < entries[j].Slug
	})
	return entries, nil
}

func collectModuleFragments(root string) ([]logEntry, error) {
	var entries []logEntry
	skipDirs := map[string]bool{".git": true, "node_modules": true, "vendor": true, "dist": true, "build": true, "coverage": true}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if path != root && (skipDirs[name] || (strings.HasPrefix(name, ".") && name != ".agent" && name != ".speckeep")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		if filepath.Base(filepath.Dir(path)) != "changelog" {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if !strings.Contains(rel, ".agent/changelog/") && !strings.HasPrefix(rel, ".speckeep/changelog/") {
			return nil
		}
		entry, ok := parseFragment(rel, path)
		if ok {
			entries = append(entries, entry)
		}
		return nil
	})
	return entries, err
}

func parseFragment(rel, path string) (logEntry, bool) {
	name := strings.TrimSuffix(filepath.Base(path), ".md")
	if len(name) < 19 || name[4] != '-' || name[7] != '-' || name[10] != '-' || name[17] != '-' {
		return logEntry{}, false
	}
	date := name[:10]
	slug := name[18:]
	content, err := os.ReadFile(path)
	if err != nil {
		return logEntry{}, false
	}
	title := slug
	card := ""
	for _, line := range strings.Split(string(content), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "### ") {
			heading := strings.TrimSpace(strings.TrimPrefix(trimmed, "###"))
			if idx := strings.Index(heading, "—"); idx >= 0 {
				title = strings.TrimSpace(heading[idx+len("—"):])
			}
		}
		if strings.HasPrefix(trimmed, "Card:") {
			card = strings.TrimSpace(strings.TrimPrefix(trimmed, "Card:"))
		}
	}
	module := ""
	if idx := strings.Index(rel, "/.agent/changelog/"); idx >= 0 {
		module = rel[:idx]
	}
	return logEntry{
		Date:   date,
		Slug:   slug,
		Kind:   "change",
		Module: module,
		Title:  title,
		Card:   card,
		Path:   rel,
		sort:   name,
	}, true
}

func printLog(cmd *cobra.Command, entries []logEntry) {
	w := cmd.OutOrStdout()
	if len(entries) == 0 {
		fmt.Fprintln(w, "No history entries.")
		return
	}
	for _, entry := range entries {
		line := fmt.Sprintf("%s  %-20s  %-7s", entry.Date, entry.Slug, entry.Kind)
		if entry.Module != "" {
			line += "  " + entry.Module
		}
		if entry.Status != "" {
			line += "  (" + entry.Status + ")"
		}
		if entry.Title != "" {
			line += "  " + entry.Title
		}
		fmt.Fprintln(w, line)
	}
	fmt.Fprintf(w, "\n%d entries\n", len(entries))
}
