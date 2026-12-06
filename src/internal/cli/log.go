package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"speckeep/src/internal/archivepath"
	"speckeep/src/internal/config"
	"speckeep/src/internal/modules"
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
		verbose bool
		limit   int
	)

	cmd := &cobra.Command{
		Use:   "log [path]",
		Short: "Show the project history: module change fragments and archive closes",
		Long: `Read-only chronological view. Reads per-module module-context/changelog/*.md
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
			printLog(cmd, entries, verbose)
			return nil
		},
	}
	cmd.Flags().StringVar(&since, "since", "", "Only entries on/after this date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&slug, "slug", "", "Only entries for this feature slug")
	cmd.Flags().StringVar(&module, "module", "", "Only module fragments under this path")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	cmd.Flags().IntVar(&limit, "limit", 50, "Maximum entries to print (0 = all)")
	cmd.Flags().BoolVar(&verbose, "verbose", false, "Expand grouped fragments of one card")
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
		if !isHistoryPath(rel) {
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
	module := moduleOfHistoryPath(rel)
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

func printLog(cmd *cobra.Command, entries []logEntry, verbose bool) {
	w := cmd.OutOrStdout()
	if len(entries) == 0 {
		fmt.Fprintln(w, "No history entries.")
		return
	}
	for _, group := range groupLogEntries(entries) {
		if len(group) == 1 {
			printLogEntry(w, group[0])
			continue
		}
		// One change may touch several owners; Card: ties the fragments
		// together, so a human sees one change, not N lookalikes.
		fmt.Fprintf(w, "%s  %-20s  %-7s  %d fragments (%s)", group[0].Date, group[0].Slug, group[0].Kind, len(group), logOwners(group))
		if group[0].Title != "" {
			fmt.Fprintf(w, "  %s", group[0].Title)
		}
		fmt.Fprintln(w)
		if verbose {
			for _, entry := range group {
				owner := entry.Module
				if owner == "" {
					owner = "root"
				}
				fmt.Fprintf(w, "    %s: %s — %s\n", owner, entry.Title, entry.Path)
			}
		}
	}
	fmt.Fprintf(w, "\n%d entries\n", len(entries))
}

func printLogEntry(w io.Writer, entry logEntry) {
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

// groupLogEntries folds change fragments that share a Card: into one group,
// keeping the newest-first order of their first appearance. Archive closes and
// fragments without a Card stay single.
func groupLogEntries(entries []logEntry) [][]logEntry {
	var groups [][]logEntry
	index := map[string]int{}
	for _, entry := range entries {
		if entry.Kind == "change" && entry.Card != "" {
			key := "card:" + entry.Card
			if at, ok := index[key]; ok {
				groups[at] = append(groups[at], entry)
				continue
			}
			index[key] = len(groups)
		}
		groups = append(groups, []logEntry{entry})
	}
	return groups
}

func logOwners(group []logEntry) string {
	seen := map[string]bool{}
	var owners []string
	for _, entry := range group {
		owner := entry.Module
		if owner == "" {
			owner = "root"
		}
		if seen[owner] {
			continue
		}
		seen[owner] = true
		owners = append(owners, owner)
	}
	return strings.Join(owners, ", ")
}

// isHistoryPath reports whether a fragment lives in a module bundle changelog
// (current or legacy layout) or in the project-level .speckeep fallback.
func isHistoryPath(rel string) bool {
	rel = strings.TrimPrefix(rel, "./")
	if strings.HasPrefix(rel, ".speckeep/"+modules.HistoryDir+"/") {
		return true
	}
	for _, dir := range []string{modules.CanonicalDir, modules.LegacyBundleDir} {
		segment := dir + "/" + modules.HistoryDir + "/"
		if strings.HasPrefix(rel, segment) || strings.Contains(rel, "/"+segment) {
			return true
		}
	}
	return false
}

// moduleOfHistoryPath returns the module path for a fragment, "" for a bundle
// at the project root and for the .speckeep fallback.
func moduleOfHistoryPath(rel string) string {
	for _, dir := range []string{modules.CanonicalDir, modules.LegacyBundleDir} {
		segment := dir + "/" + modules.HistoryDir + "/"
		if strings.HasPrefix(rel, segment) {
			return ""
		}
		if idx := strings.Index(rel, "/"+segment); idx >= 0 {
			return rel[:idx]
		}
	}
	return ""
}
