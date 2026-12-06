package archivepath

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSnapshotDirCanonicalAndCollision(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, 12, 6, 18, 12, 30, 0, time.UTC)

	dir, date, err := NewSnapshotDir(root, "demo", now)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "2026-12-06", "demo"); dir != want || date != "2026-12-06" {
		t.Fatalf("dir=%s date=%s", dir, date)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	dir, date, err = NewSnapshotDir(root, "demo", now)
	if err != nil {
		t.Fatal(err)
	}
	if date != "2026-12-06-181230" {
		t.Fatalf("collision date = %q", date)
	}
	if filepath.Base(filepath.Dir(dir)) != date {
		t.Fatalf("collision dir = %s", dir)
	}
}

func TestListSnapshotsReadsBothLayouts(t *testing.T) {
	root := t.TempDir()
	mk := func(parts ...string) {
		dir := filepath.Join(append([]string{root}, parts...)...)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "summary.md"), []byte("# s\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// legacy: slug/date
	mk("legacy", "2026-01-01")
	// canonical: date/slug + timestamp/slug
	mk("2026-02-02", "fresh")
	mk("2026-02-02-120000", "fresh")

	snapshots, err := ListSnapshots(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshots) != 3 {
		t.Fatalf("snapshots = %+v", snapshots)
	}
	if !snapshots[0].Legacy || snapshots[0].Slug != "legacy" {
		t.Fatalf("first snapshot = %+v", snapshots[0])
	}
	latest, err := LatestSnapshot(root, "fresh")
	if err != nil || latest == nil {
		t.Fatalf("latest fresh: %v %v", latest, err)
	}
	if latest.Date != "2026-02-02-120000" {
		t.Fatalf("latest date = %q", latest.Date)
	}
	if !HasSnapshot(root, "legacy") || HasSnapshot(root, "missing") {
		t.Fatal("HasSnapshot mismatch")
	}
	if !HasLegacyLayout(root) {
		t.Fatal("expected legacy layout")
	}
}

func TestRemoveSnapshotCleansDateDir(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "2026-03-03", "demo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "summary.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	latest, _ := LatestSnapshot(root, "demo")
	if latest == nil {
		t.Fatal("expected snapshot")
	}
	if err := RemoveSnapshot(root, *latest); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "2026-03-03")); !os.IsNotExist(err) {
		t.Fatalf("date dir should be removed, err=%v", err)
	}
	if _, err := os.Stat(root); err != nil {
		t.Fatalf("archive root must stay: %v", err)
	}
}

func writeSnapshot(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "summary.md"), []byte("# Summary\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateLegacyLayoutMovesSnapshots(t *testing.T) {
	root := t.TempDir()
	writeSnapshot(t, filepath.Join(root, "export-report", "2026-12-01"))
	writeSnapshot(t, filepath.Join(root, "old", "2026-11-30"))

	moves, err := MigrateLegacyLayout(root, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(moves) != 2 {
		t.Fatalf("expected 2 moves, got %+v", moves)
	}
	if _, err := os.Stat(filepath.Join(root, "export-report", "2026-12-01")); err != nil {
		t.Fatalf("dry-run moved files: %v", err)
	}

	moves, err = MigrateLegacyLayout(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(moves) != 2 {
		t.Fatalf("expected 2 moves, got %+v", moves)
	}
	if !IsSnapshotDir(filepath.Join(root, "2026-12-01", "export-report")) {
		t.Fatal("canonical snapshot missing")
	}
	if !IsSnapshotDir(filepath.Join(root, "2026-11-30", "old")) {
		t.Fatal("second canonical snapshot missing")
	}
	if _, err := os.Stat(filepath.Join(root, "export-report")); !os.IsNotExist(err) {
		t.Fatalf("empty legacy slug dir must be removed, err=%v", err)
	}
	if HasLegacyLayout(root) {
		t.Fatal("legacy layout reported after migration")
	}
}

func TestMigrateLegacyLayoutNeverOverwrites(t *testing.T) {
	root := t.TempDir()
	writeSnapshot(t, filepath.Join(root, "2026-12-06", "demo"))
	legacy := filepath.Join(root, "demo", "2026-12-06")
	writeSnapshot(t, legacy)
	stamp := time.Date(2026, 12, 6, 9, 30, 0, 0, time.Local)
	if err := os.Chtimes(legacy, stamp, stamp); err != nil {
		t.Fatal(err)
	}

	if _, err := MigrateLegacyLayout(root, false); err != nil {
		t.Fatal(err)
	}
	if !IsSnapshotDir(filepath.Join(root, "2026-12-06", "demo")) {
		t.Fatal("existing canonical snapshot was damaged")
	}
	found := false
	for _, snapshot := range mustSnapshots(t, root) {
		if snapshot.Legacy {
			continue
		}
		if snapshot.Slug == "demo" && snapshot.Date != "2026-12-06" {
			found = true
		}
	}
	if !found {
		t.Fatalf("collision snapshot was not moved to a timestamp directory: %+v", mustSnapshots(t, root))
	}
}

func mustSnapshots(t *testing.T, root string) []Snapshot {
	t.Helper()
	snapshots, err := ListSnapshots(root)
	if err != nil {
		t.Fatal(err)
	}
	return snapshots
}
