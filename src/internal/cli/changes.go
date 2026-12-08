package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"speckeep/src/internal/config"
	"speckeep/src/internal/modules"
	"speckeep/src/internal/workflow"
)

type changesOwner struct {
	Module  string `json:"module"`
	Dir     string `json:"dir"`
	Created string `json:"created,omitempty"`
	Skipped bool   `json:"skipped,omitempty"`
}

type changesResult struct {
	Slug    string         `json:"slug"`
	DryRun  bool           `json:"dry_run"`
	Owners  []changesOwner `json:"owners,omitempty"`
	Created []string       `json:"created,omitempty"`
	Skipped []string       `json:"skipped,omitempty"`
}

func newChangesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "changes",
		Short: "Create module change fragments from a card's Touches",
	}
	cmd.AddCommand(newChangesNewCmd())
	return cmd
}

func newChangesNewCmd() *cobra.Command {
	var (
		dryRun  bool
		jsonOut bool
	)
	cmd := &cobra.Command{
		Use:   "new <slug> [path]",
		Short: "Create a stub fragment per touched owner that has none for this card",
		Long: `Reads the card or tasks.md, resolves each Touches: path to its owning module,
and writes one scaffold fragment per owner that has no Card: <slug> entry yet.
Root-owned paths use the .speckeep/changelog/ fallback.

The scaffold is a heading and a Card: link; fill the bullets with substance.
Existing fragments are never touched.`,
		Example: `  speckeep changes new export-report .
  speckeep changes new export-report . --dry-run
  speckeep changes new export-report . --json`,
		Args:          cobra.RangeArgs(1, 2),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) > 1 {
				root = args[1]
			}
			result, err := createChangeFragments(context.Background(), root, args[0], dryRun)
			if err != nil {
				return err
			}
			if jsonOut {
				payload, err := encodeJSON(result)
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(payload))
				return nil
			}
			w := cmd.OutOrStdout()
			if len(result.Created) == 0 && len(result.Owners) == 0 {
				fmt.Fprintln(w, "nothing to create: no touched module lacks a fragment")
				return nil
			}
			verb := "created"
			if dryRun {
				verb = "would create"
			}
			for _, owner := range result.Owners {
				if owner.Skipped {
					fmt.Fprintf(w, "skip  %s — fragment for this card exists\n", owner.Dir)
					continue
				}
				if owner.Created != "" {
					fmt.Fprintf(w, "%s %s\n", verb, owner.Created)
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show what would be created without writing")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	return cmd
}

func createChangeFragments(ctx context.Context, root, slug string, dryRun bool) (changesResult, error) {
	cfg, err := config.Load(ctx, root)
	if err != nil {
		return changesResult{}, err
	}
	specsDir, err := cfg.SpecsDir(root)
	if err != nil {
		return changesResult{}, err
	}
	scope, err := workflow.FeatureCodeScopeFor(ctx, cfg, root, slug)
	if err != nil {
		return changesResult{}, fmt.Errorf("read feature scope: %w", err)
	}
	title := featureTitle(root, specsDir, slug)
	result := changesResult{Slug: slug, DryRun: dryRun}

	type owner struct {
		module  string
		dir     string
		display string
	}
	var owners []owner
	seen := map[string]bool{}
	rootOwned := false
	for _, ref := range scope.Refs {
		module, resolveErr := modules.Resolve(root, ref)
		if resolveErr != nil || module.IsRoot() {
			rootOwned = true
			continue
		}
		if seen[module.Path] {
			continue
		}
		seen[module.Path] = true
		dir := changeHistoryDir(module)
		owners = append(owners, owner{module: module.Path, dir: dir, display: module.Path})
	}
	// Root is a fallback owner, not an extra owner: docs or README touched
	// alongside a module belong in that module's fragment.
	if rootOwned && len(owners) == 0 {
		owners = append(owners, owner{module: "", dir: filepath.Join(".speckeep", modules.HistoryDir), display: "root"})
	}

	for _, item := range owners {
		entry := changesOwner{Module: item.module, Dir: filepath.ToSlash(item.dir)}
		if hasCardFragment(filepath.Join(root, item.dir), slug) {
			entry.Skipped = true
			result.Owners = append(result.Owners, entry)
			result.Skipped = append(result.Skipped, entry.Dir)
			continue
		}
		name := changeFragmentName(filepath.Join(root, item.dir), slug)
		path := filepath.Join(item.dir, name)
		entry.Created = filepath.ToSlash(path)
		result.Owners = append(result.Owners, entry)
		result.Created = append(result.Created, entry.Created)
		if dryRun {
			continue
		}
		if err := os.MkdirAll(filepath.Join(root, item.dir), 0o755); err != nil {
			return result, err
		}
		body := fmt.Sprintf("### %s — %s\n\n- TODO: replace with 1–5 substance bullets\n\nCard: %s\n", time.Now().Format("2006-01-02"), title, slug)
		if err := os.WriteFile(filepath.Join(root, path), []byte(body), 0o644); err != nil {
			return result, err
		}
	}
	return result, nil
}

func changeHistoryDir(module modules.Module) string {
	if module.HistoryDir != "" {
		return module.HistoryDir
	}
	if module.Kind == modules.KindLegacyBundle {
		return filepath.ToSlash(filepath.Join(module.Path, ".agent", modules.HistoryDir))
	}
	if module.Kind == modules.KindLegacyFile {
		return filepath.ToSlash(filepath.Join(module.Path, modules.CanonicalDir, modules.HistoryDir))
	}
	return filepath.ToSlash(filepath.Join(module.Path, modules.CanonicalDir, modules.HistoryDir))
}

func changeFragmentName(dir, slug string) string {
	stamp := time.Now()
	for {
		name := stamp.Format("2006-01-02-150405") + "-" + slug + ".md"
		if _, err := os.Stat(filepath.Join(dir, name)); os.IsNotExist(err) {
			return name
		}
		stamp = stamp.Add(time.Second)
	}
}

func hasCardFragment(dir, slug string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	want := strings.ToLower(strings.TrimSpace(slug))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(strings.ToLower(trimmed), "card:") &&
				strings.ToLower(strings.TrimSpace(trimmed[len("card:"):])) == want {
				return true
			}
		}
	}
	return false
}
