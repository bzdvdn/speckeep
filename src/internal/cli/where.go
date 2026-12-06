package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"speckeep/src/internal/archivepath"
	"speckeep/src/internal/config"
	"speckeep/src/internal/featurepaths"
	"speckeep/src/internal/modules"
	"speckeep/src/internal/tasks"
)

type wherePacket struct {
	Path        string       `json:"path"`
	Module      string       `json:"module"`
	Context     string       `json:"context,omitempty"`
	Legacy      bool         `json:"legacy,omitempty"`
	History     []string     `json:"history,omitempty"`
	Map         string       `json:"map,omitempty"`
	Active      []whereOwner `json:"active,omitempty"`
	Archived    []whereOwner `json:"archived,omitempty"`
	Tests       []string     `json:"tests,omitempty"`
	Verify      []string     `json:"verify,omitempty"`
	Suggestions []string     `json:"suggestions,omitempty"`
}

type whereOwner struct {
	Slug  string   `json:"slug"`
	Tasks []string `json:"tasks,omitempty"`
}

func newWhereCmd() *cobra.Command {
	var (
		jsonOut     bool
		withArchive bool
		brief       bool
	)
	cmd := &cobra.Command{
		Use:   "where <path> [root]",
		Short: "Explain a path: its module, contract, history, owners and checks",
		Long: `Read-only orientation for one file or directory. Resolves the module boundary
(.agent/context.md, or a legacy CONTEXT.md), lists its history fragments and the
active features that touch the path, and points at the checks to run. Test
locations are marked as guesses, never as facts.`,
		Example: `  speckeep where server/report_export/handler.go
  speckeep where src\export . --json`,
		Args:          cobra.RangeArgs(1, 2),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) > 1 {
				root = args[1]
			}
			packet, err := buildWherePacket(context.Background(), root, args[0], withArchive)
			if err != nil {
				return err
			}
			if jsonOut {
				payload, err := json.MarshalIndent(packet, "", "  ")
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}
			if brief {
				printWhereBrief(cmd, packet)
				return nil
			}
			printWhere(cmd, packet)
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	cmd.Flags().BoolVar(&withArchive, "archived", false, "Also list archived features that touched the path")
	cmd.Flags().BoolVar(&brief, "brief", false, "One line: module, owners, check count")
	return cmd
}

func buildWherePacket(ctx context.Context, root, target string, withArchive bool) (wherePacket, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return wherePacket{}, err
	}
	rel, err := relativePath(absRoot, target)
	if err != nil {
		return wherePacket{}, err
	}
	packet := wherePacket{Path: rel}

	module, err := modules.Resolve(absRoot, target)
	if err != nil {
		return wherePacket{}, err
	}
	packet.Module = module.Path
	packet.Context = module.ContextPath
	packet.Legacy = module.Legacy
	if module.HistoryDir != "" {
		fragments, _ := collectModuleFragments(absRoot)
		sort.Slice(fragments, func(i, j int) bool { return fragments[i].sort > fragments[j].sort })
		for _, fragment := range fragments {
			if fragment.Module == module.Path {
				packet.History = append(packet.History, fragment.Path)
				if len(packet.History) == 3 {
					break
				}
			}
		}
	}
	packet.Verify = modules.VerifyCommands(absRoot, module.ContextPath)

	if data, readErr := os.ReadFile(filepath.Join(absRoot, "REPOSITORY_MAP.md")); readErr == nil {
		if module.Path == "" || strings.Contains(string(data), module.Path) {
			packet.Map = "REPOSITORY_MAP.md"
		}
	}

	cfg, cfgErr := config.Load(ctx, absRoot)
	if cfgErr != nil {
		return packet, nil
	}
	specsDir, err := cfg.SpecsDir(absRoot)
	if err != nil {
		return packet, nil
	}
	packet.Active = ownersOf(specsDir, absRoot, rel)
	if withArchive {
		if archiveDir, archiveErr := cfg.ArchiveDir(absRoot); archiveErr == nil {
			packet.Archived = archivedOwners(archiveDir, absRoot, rel)
		}
	}
	packet.Tests = guessTests(absRoot, module.Path, rel)

	if module.Path == "" {
		packet.Suggestions = append(packet.Suggestions,
			fmt.Sprintf("no module bundle above %s — run /spk-module-context %s", rel, dirOf(rel)))
	} else if module.ContextPath == "" {
		packet.Suggestions = append(packet.Suggestions,
			fmt.Sprintf("module %s has no module-context/context.md — run /spk-module-context %s", module.Path, module.Path))
	}
	if len(packet.History) == 0 && module.Path != "" {
		packet.Suggestions = append(packet.Suggestions,
			fmt.Sprintf("module %s has no module-context/changelog/ fragments yet — see /spk-module-changes", module.Path))
	}
	return packet, nil
}

// ownersOf lists active features whose Touches: mention the path.
func ownersOf(specsDir, root, rel string) []whereOwner {
	out := ownersOfTasks(specsDir, root, rel)
	seen := map[string]bool{}
	for _, owner := range out {
		seen[owner.Slug] = true
	}
	entries, err := os.ReadDir(specsDir)
	if err != nil {
		return out
	}
	for _, entry := range entries {
		if !entry.IsDir() || seen[entry.Name()] {
			continue
		}
		specPath := filepath.Join(specsDir, entry.Name(), "spec.md")
		data, readErr := os.ReadFile(specPath)
		if readErr != nil {
			continue
		}
		for _, ref := range touchesRefs(string(data)) {
			value := strings.TrimSuffix(strings.ReplaceAll(strings.Trim(ref, "`"), "\\", "/"), "/")
			if touchCovers(value, rel) {
				out = append(out, whereOwner{Slug: entry.Name()})
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Slug < out[j].Slug })
	return out
}

// archivedOwners does the same for archived snapshots, where the card lives
// inside a date-first (or legacy) directory.
func archivedOwners(archiveDir, root, rel string) []whereOwner {
	snapshots, err := archivepath.ListSnapshots(archiveDir)
	if err != nil {
		return nil
	}
	var out []whereOwner
	for _, snapshot := range snapshots {
		var ids []string
		if path, ok := featurepaths.ResolveTaskCard(filepath.Dir(snapshot.Dir), snapshot.Slug); ok {
			if doc, parseErr := tasks.Parse(path); parseErr == nil {
				for _, task := range doc.Tasks() {
					for _, touch := range task.Touches {
						value := strings.TrimSuffix(strings.ReplaceAll(touch, "\\", "/"), "/")
						if touchCovers(value, rel) {
							ids = append(ids, task.ID)
							break
						}
					}
				}
			}
		}
		if len(ids) == 0 {
			for _, name := range []string{"do.md", "spec.md"} {
				data, readErr := os.ReadFile(filepath.Join(snapshot.Dir, name))
				if readErr != nil {
					continue
				}
				for _, ref := range touchesRefs(string(data)) {
					value := strings.TrimSuffix(strings.ReplaceAll(strings.Trim(ref, "`"), "\\", "/"), "/")
					if touchCovers(value, rel) {
						out = append(out, whereOwner{Slug: snapshot.Slug})
						goto next
					}
				}
			}
			continue
		}
		out = append(out, whereOwner{Slug: snapshot.Slug, Tasks: ids})
	next:
	}
	return out
}

func touchCovers(touch, rel string) bool {
	if rel == "" || rel == "." {
		return true
	}
	if strings.ContainsAny(touch, "*?[") {
		if ok, _ := path.Match(touch, rel); ok {
			return true
		}
	}
	// Either the touch names this path (or a parent of it), or the query is a
	// directory and the touch lives inside it.
	return rel == touch || strings.HasPrefix(rel, touch+"/") || strings.HasPrefix(touch, rel+"/")
}

func guessTests(root, modulePath, rel string) []string {
	var out []string
	if modulePath != "" {
		dir := filepath.Join(root, filepath.FromSlash(modulePath))
		if entries, err := os.ReadDir(dir); err == nil {
			for _, entry := range entries {
				if strings.HasSuffix(entry.Name(), "_test.go") {
					out = append(out, modulePath)
					break
				}
			}
		}
		base := path.Base(modulePath)
		for _, candidate := range []string{"tests/" + base, "test/" + base} {
			if info, err := os.Stat(filepath.Join(root, filepath.FromSlash(candidate))); err == nil && info.IsDir() {
				out = append(out, candidate)
				break
			}
		}
	}
	return out
}

func relativePath(root, target string) (string, error) {
	abs := target
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(root, filepath.FromSlash(strings.ReplaceAll(target, "\\", "/")))
	}
	resolved, err := filepath.Abs(abs)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, resolved)
	if err != nil {
		return filepath.ToSlash(target), nil
	}
	return filepath.ToSlash(rel), nil
}

func dirOf(rel string) string {
	dir := path.Dir(rel)
	if dir == "." {
		return "."
	}
	return dir
}

func printWhere(cmd *cobra.Command, packet wherePacket) {
	w := cmd.OutOrStdout()
	module := packet.Module
	if module == "" {
		module = "(project root)"
	}
	fmt.Fprintf(w, "path:    %s\n", packet.Path)
	fmt.Fprintf(w, "module:  %s\n", module)
	if packet.Context != "" {
		context := packet.Context
		switch {
		case strings.HasSuffix(packet.Context, "/.agent/context.md"):
			context += " (legacy .agent/ bundle)"
		case strings.HasSuffix(packet.Context, "/CONTEXT.md"):
			context += " (legacy CONTEXT.md)"
		}
		fmt.Fprintf(w, "context: %s\n", context)
	}
	if len(packet.History) > 0 {
		fmt.Fprintf(w, "history: %s\n", strings.Join(packet.History, ", "))
	}
	if packet.Map != "" {
		fmt.Fprintf(w, "map:     %s\n", packet.Map)
	}
	if len(packet.Active) > 0 {
		fmt.Fprintf(w, "active:  %s\n", ownerLine(packet.Active))
	}
	if len(packet.Archived) > 0 {
		fmt.Fprintf(w, "archive: %s\n", ownerLine(packet.Archived))
	}
	if len(packet.Tests) > 0 {
		fmt.Fprintf(w, "tests:   %s (guess)\n", strings.Join(packet.Tests, ", "))
	}
	if len(packet.Verify) > 0 {
		fmt.Fprintf(w, "verify:  %s\n", strings.Join(packet.Verify, " | "))
	}
	for _, suggestion := range packet.Suggestions {
		fmt.Fprintf(w, "hint:    %s\n", suggestion)
	}
}

func ownerLine(owners []whereOwner) string {
	parts := make([]string, 0, len(owners))
	for _, owner := range owners {
		line := owner.Slug
		if len(owner.Tasks) > 0 {
			line += " (" + strings.Join(owner.Tasks, ", ") + ")"
		}
		parts = append(parts, line)
	}
	return strings.Join(parts, ", ")
}

// ownersOfTasks returns owners by scanning cards with the task parser, so an
// owner line can include the exact task ids that touch the path.
func ownersOfTasks(specsDir, root, rel string) []whereOwner {
	entries, err := os.ReadDir(specsDir)
	if err != nil {
		return nil
	}
	var out []whereOwner
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		slug := entry.Name()
		path, ok := featurepaths.ResolveTaskCard(specsDir, slug)
		if !ok {
			continue
		}
		doc, parseErr := tasks.Parse(path)
		if parseErr != nil {
			continue
		}
		var ids []string
		for _, task := range doc.Tasks() {
			for _, touch := range task.Touches {
				value := strings.ReplaceAll(touch, "\\", "/")
				value = strings.TrimSuffix(value, "/")
				if touchCovers(value, rel) {
					ids = append(ids, task.ID)
					break
				}
			}
		}
		if len(ids) > 0 {
			out = append(out, whereOwner{Slug: slug, Tasks: ids})
		}
	}
	return out
}

var touchesLine = regexp.MustCompile(`(?i)Touches?:[ \t]*(.+)`)

// touchesRefs extracts Touches: declarations from a spec or card body.
func touchesRefs(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		match := touchesLine.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		raw := match[1]
		if idx := strings.Index(strings.ToLower(raw), "proof:"); idx >= 0 {
			raw = raw[:idx]
		}
		for _, part := range strings.Split(raw, ",") {
			if value := strings.TrimSpace(strings.Trim(part, "`")); value != "" {
				out = append(out, value)
			}
		}
	}
	return out
}

func printWhereBrief(cmd *cobra.Command, packet wherePacket) {
	w := cmd.OutOrStdout()
	module := packet.Module
	if module == "" {
		module = "(root)"
	}
	line := packet.Path + "  module: " + module
	if len(packet.Active) > 0 {
		line += "  active: " + ownerLine(packet.Active)
	}
	if len(packet.Verify) > 0 {
		line += fmt.Sprintf("  checks: %d", len(packet.Verify))
	}
	if packet.Context == "" {
		line += "  (no context — /spk-module-context " + dirOf(packet.Path) + ")"
	}
	fmt.Fprintln(w, line)
}
