// Package archivepath owns the archive snapshot layout.
//
// Canonical layout (written by new archives):
//
//	specs/archived/2026-12-06/<slug>/...
//	specs/archived/2026-12-06-181230/<slug>/...   (second close of the same slug in a day)
//
// Legacy layout stays readable:
//
//	specs/archived/<slug>/2026-12-06/...
//
// All readers go through this package so both layouts behave the same.
package archivepath

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	// DateLayout is the canonical directory name for one archive day.
	DateLayout = "2006-01-02"
	// TimestampLayout is used when the same slug is archived twice in a day.
	TimestampLayout = "2006-01-02-150405"
)

var canonicalDirPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}(-\d{6})?$`)

// Snapshot is one archived feature directory.
type Snapshot struct {
	Slug   string
	Date   string // sortable directory name: YYYY-MM-DD or YYYY-MM-DD-HHMMSS
	Dir    string
	Legacy bool
}

// IsCanonicalDir reports whether a top-level archive entry is a date directory.
func IsCanonicalDir(name string) bool {
	return canonicalDirPattern.MatchString(name)
}

// NewSnapshotDir returns a fresh snapshot directory for slug, creating none of
// it. Canonical layout is <date>/<slug>; if that already exists, a timestamp
// directory is used so an earlier snapshot is never overwritten.
func NewSnapshotDir(archiveDir, slug string, now time.Time) (string, string, error) {
	day := now.Format(DateLayout)
	dir := filepath.Join(archiveDir, day, slug)
	if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		return dir, day, nil
	}
	stamp := now.Format(TimestampLayout)
	dir = filepath.Join(archiveDir, stamp, slug)
	for i := 2; ; i++ {
		if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
			return dir, stamp, nil
		}
		dir = filepath.Join(archiveDir, fmt.Sprintf("%s-%d", stamp, i), slug)
	}
}

// FindSnapshots returns every snapshot for slug in both layouts, newest last.
func FindSnapshots(archiveDir, slug string) ([]Snapshot, error) {
	all, err := ListSnapshots(archiveDir)
	if err != nil {
		return nil, err
	}
	var out []Snapshot
	for _, snapshot := range all {
		if snapshot.Slug == slug {
			out = append(out, snapshot)
		}
	}
	return out, nil
}

// LatestSnapshot returns the newest snapshot for slug, or nil.
func LatestSnapshot(archiveDir, slug string) (*Snapshot, error) {
	snapshots, err := FindSnapshots(archiveDir, slug)
	if err != nil || len(snapshots) == 0 {
		return nil, err
	}
	return &snapshots[len(snapshots)-1], nil
}

// HasSnapshot reports whether slug has any archive snapshot.
func HasSnapshot(archiveDir, slug string) bool {
	snapshots, err := FindSnapshots(archiveDir, slug)
	return err == nil && len(snapshots) > 0
}

// ListSnapshots walks both layouts and returns snapshots sorted by Date.
func ListSnapshots(archiveDir string) ([]Snapshot, error) {
	entries, err := os.ReadDir(archiveDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var out []Snapshot
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		top := entry.Name()
		if IsCanonicalDir(top) {
			slugs, err := os.ReadDir(filepath.Join(archiveDir, top))
			if err != nil {
				continue
			}
			for _, slugEntry := range slugs {
				if !slugEntry.IsDir() {
					continue
				}
				out = append(out, Snapshot{
					Slug: slugEntry.Name(),
					Date: top,
					Dir:  filepath.Join(archiveDir, top, slugEntry.Name()),
				})
			}
			continue
		}
		// Legacy: <slug>/<date>/
		dates, err := os.ReadDir(filepath.Join(archiveDir, top))
		if err != nil {
			continue
		}
		for _, dateEntry := range dates {
			if !dateEntry.IsDir() || !IsCanonicalDir(dateEntry.Name()) {
				continue
			}
			out = append(out, Snapshot{
				Slug:   top,
				Date:   dateEntry.Name(),
				Dir:    filepath.Join(archiveDir, top, dateEntry.Name()),
				Legacy: true,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date < out[j].Date
		}
		return out[i].Slug < out[j].Slug
	})
	return out, nil
}

// HasLegacyLayout reports whether the archive still contains slug/date dirs.
func HasLegacyLayout(archiveDir string) bool {
	snapshots, err := ListSnapshots(archiveDir)
	if err != nil {
		return false
	}
	for _, snapshot := range snapshots {
		if snapshot.Legacy {
			return true
		}
	}
	return false
}

// RemoveSnapshot deletes one snapshot and any now-empty date directories,
// stopping at the archive root.
func RemoveSnapshot(archiveDir string, snapshot Snapshot) error {
	if err := os.RemoveAll(snapshot.Dir); err != nil {
		return err
	}
	RemoveEmptyParents(archiveDir, snapshot.Dir)
	return nil
}

// RemoveEmptyParents removes empty directories above dir, stopping at root.
func RemoveEmptyParents(root, dir string) {
	root = filepath.Clean(root)
	parent := filepath.Dir(filepath.Clean(dir))
	for parent != root && strings.HasPrefix(parent, root+string(os.PathSeparator)) {
		entries, err := os.ReadDir(parent)
		if err != nil || len(entries) > 0 {
			return
		}
		if err := os.Remove(parent); err != nil {
			return
		}
		parent = filepath.Dir(parent)
	}
}

// Relative returns a slash path for messages.
func Relative(archiveDir, dir string) string {
	rel, err := filepath.Rel(archiveDir, dir)
	if err != nil {
		return filepath.ToSlash(dir)
	}
	return filepath.ToSlash(rel)
}

// IsSnapshotDir reports whether a path looks like an archive snapshot (has a
// summary.md), useful for tests and migration checks.
func IsSnapshotDir(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, "summary.md")); err != nil {
		return false
	}
	return true
}

// LegacyDirs returns legacy <slug> directories for the migration command.
func LegacyDirs(archiveDir string) ([]string, error) {
	entries, err := os.ReadDir(archiveDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var out []string
	for _, entry := range entries {
		if entry.IsDir() && !IsCanonicalDir(entry.Name()) {
			out = append(out, filepath.Join(archiveDir, entry.Name()))
		}
	}
	sort.Strings(out)
	return out, nil
}

// NormalizeDate returns a sortable date string for a snapshot dir name.
func NormalizeDate(name string) string {
	if IsCanonicalDir(name) {
		return name
	}
	return strings.TrimSpace(name)
}

// Move is one archive layout migration.
type Move struct {
	Slug string `json:"slug"`
	Date string `json:"date"`
	From string `json:"from"`
	To   string `json:"to"`
}

// MigrateLegacyLayout moves every <slug>/<date> snapshot to <date>/<slug>.
// Existing target directories are never overwritten: a collision gets a
// <date>-HHMMSS name derived from the source mtime, so earlier history keeps
// its own directory and stays sorted.
func MigrateLegacyLayout(archiveDir string, dryRun bool) ([]Move, error) {
	snapshots, err := ListSnapshots(archiveDir)
	if err != nil {
		return nil, err
	}
	planned := map[string]bool{}
	var moves []Move
	for _, snapshot := range snapshots {
		if !snapshot.Legacy {
			continue
		}
		target := uniqueSnapshotTarget(archiveDir, snapshot, planned)
		planned[target] = true
		moves = append(moves, Move{
			Slug: snapshot.Slug,
			Date: snapshot.Date,
			From: Relative(archiveDir, snapshot.Dir),
			To:   Relative(archiveDir, target),
		})
		if dryRun {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return moves, fmt.Errorf("create %s: %w", filepath.Dir(target), err)
		}
		if err := os.Rename(snapshot.Dir, target); err != nil {
			return moves, fmt.Errorf("move %s: %w", snapshot.Dir, err)
		}
		RemoveEmptyParents(archiveDir, snapshot.Dir)
	}
	if !dryRun {
		removeEmptyLegacyDirs(archiveDir)
	}
	sort.Slice(moves, func(i, j int) bool {
		if moves[i].Date != moves[j].Date {
			return moves[i].Date < moves[j].Date
		}
		return moves[i].Slug < moves[j].Slug
	})
	return moves, nil
}

func uniqueSnapshotTarget(archiveDir string, snapshot Snapshot, planned map[string]bool) string {
	target := filepath.Join(archiveDir, snapshot.Date, snapshot.Slug)
	if !pathTaken(target, planned) {
		return target
	}
	day := snapshot.Date
	if len(day) > 10 {
		day = day[:10]
	}
	start := time.Now()
	if info, err := os.Stat(snapshot.Dir); err == nil {
		start = info.ModTime()
	}
	if len(snapshot.Date) > 11 {
		if parsed, err := time.Parse("150405", snapshot.Date[11:]); err == nil {
			start = time.Date(start.Year(), start.Month(), start.Day(), parsed.Hour(), parsed.Minute(), parsed.Second(), 0, start.Location())
		}
	}
	for i := 0; ; i++ {
		stamp := day + "-" + start.Add(time.Duration(i)*time.Second).Format("150405")
		candidate := filepath.Join(archiveDir, stamp, snapshot.Slug)
		if !pathTaken(candidate, planned) {
			return candidate
		}
	}
}

func pathTaken(path string, planned map[string]bool) bool {
	if planned[path] {
		return true
	}
	_, err := os.Stat(path)
	return err == nil
}

func removeEmptyLegacyDirs(archiveDir string) {
	dirs, err := LegacyDirs(archiveDir)
	if err != nil {
		return
	}
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			continue
		}
		_ = os.Remove(dir)
	}
}
