package trace

import (
	"os"
	"path/filepath"
	"sort"

	"speckeep/src/internal/archivepath"
)

// ArchivedChangeSet is a changes.json loaded from one archive snapshot.
type ArchivedChangeSet struct {
	Slug    string
	Date    string
	Path    string
	Changes ChangeSet
}

// ArchivedSnapshotsWithoutChanges lists archive snapshots that predate
// change attribution and can be backfilled by `speckeep trace rebuild`.
func ArchivedSnapshotsWithoutChanges(archiveDir string) ([]string, error) {
	snapshots, err := archivepath.ListSnapshots(archiveDir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, snapshot := range snapshots {
		if _, err := os.Stat(filepath.Join(snapshot.Dir, "changes.json")); err == nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(snapshot.Dir, "summary.md")); err != nil {
			continue
		}
		out = append(out, archivepath.Relative(archiveDir, snapshot.Dir))
	}
	sort.Strings(out)
	return out, nil
}

// ArchivedChangeSets reads archived change sets for one slug, or for all
// slugs when slug is empty. Snapshots without changes.json are skipped.
func ArchivedChangeSets(archiveDir, slug string) ([]ArchivedChangeSet, error) {
	snapshots, err := archivepath.ListSnapshots(archiveDir)
	if err != nil {
		return nil, err
	}
	var out []ArchivedChangeSet
	for _, snapshot := range snapshots {
		if slug != "" && snapshot.Slug != slug {
			continue
		}
		path := filepath.Join(snapshot.Dir, "changes.json")
		changes, err := ReadChanges(path)
		if err != nil {
			continue
		}
		out = append(out, ArchivedChangeSet{
			Slug:    snapshot.Slug,
			Date:    snapshot.Date,
			Path:    path,
			Changes: changes,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Slug != out[j].Slug {
			return out[i].Slug < out[j].Slug
		}
		return out[i].Date > out[j].Date
	})
	return out, nil
}
