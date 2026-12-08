package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeChangeFeature(t *testing.T, root, slug string) {
	t.Helper()
	specDir := filepath.Join(root, "specs", "active", slug)
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatal(err)
	}
	card := "# Export CSV\n\n## Goal\nShip it.\nOut: nothing.\n\n## Acceptance Criteria\n- AC-001 Given a When b Then c.\n\n## Scope\n- In: server/export/, REPOSITORY_MAP.md\n- Out: none.\n\n## Tasks\n- [ ] T1.1 Ship — Touches: server/export/handler.go, REPOSITORY_MAP.md\n\n## Acceptance Coverage\n- AC-001 -> T1.1\n"
	if err := os.WriteFile(filepath.Join(specDir, "do.md"), []byte(card), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "server", "export", "module-context"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "server", "export", "module-context", "context.md"), []byte("# Export\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "server", "export", "handler.go"), []byte("package export\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "REPOSITORY_MAP.md"), []byte("# Map\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestChangesNewCreatesModuleFragmentOnly(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeChangeFeature(t, root, "export-report")

	out, stderr, err := executeRoot(t, "changes", "new", "export-report", root, "--json")
	if err != nil {
		t.Fatalf("changes new returned error: %v\nstderr: %s", err, stderr)
	}
	var result struct {
		Created []string `json:"created"`
		Skipped []string `json:"skipped"`
	}
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("decode changes: %v\n%s", err, out)
	}
	if len(result.Created) != 1 {
		t.Fatalf("expected one module fragment, got %+v", result.Created)
	}
	for _, path := range result.Created {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			t.Fatalf("read fragment %s: %v", path, err)
		}
		if !strings.Contains(string(data), "Card: export-report") {
			t.Fatalf("fragment lost the card link:\n%s", data)
		}
	}
	if !strings.HasPrefix(result.Created[0], "server/export/module-context/changelog/") && !strings.HasPrefix(result.Created[1], "server/export/module-context/changelog/") {
		t.Fatalf("module fragment missing: %+v", result.Created)
	}
	if strings.Contains(result.Created[0], ".speckeep/changelog/") {
		t.Fatalf("root/docs touched alongside a module must not create a root fragment: %+v", result.Created)
	}

	again, _, err := executeRoot(t, "changes", "new", "export-report", root, "--json")
	if err != nil {
		t.Fatalf("second run returned error: %v", err)
	}
	var second struct {
		Created []string `json:"created"`
		Skipped []string `json:"skipped"`
	}
	if err := json.Unmarshal([]byte(again), &second); err != nil {
		t.Fatal(err)
	}
	if len(second.Created) != 0 || len(second.Skipped) != 1 {
		t.Fatalf("second run must only skip: %+v", second)
	}
}

func TestChangesNewDryRunWritesNothing(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeChangeFeature(t, root, "export-report")

	out, _, err := executeRoot(t, "changes", "new", "export-report", root, "--dry-run", "--json")
	if err != nil {
		t.Fatalf("changes new --dry-run returned error: %v", err)
	}
	if !strings.Contains(out, "module-context/changelog") {
		t.Fatalf("dry-run must list the planned fragment: %s", out)
	}
	if _, err := os.Stat(filepath.Join(root, "server", "export", "module-context", "changelog")); !os.IsNotExist(err) {
		t.Fatalf("dry-run created a history dir, err=%v", err)
	}
}

func TestCheckWarnsAboutMissingModuleHistoryAtClose(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	writeChangeFeature(t, root, "export-report")
	// Close the only task so check reaches the close nudge.
	if _, stderr, err := executeRoot(t, "task", "close", "export-report", "T1.1", root, "--proof", "code server/export/handler.go"); err != nil {
		t.Fatalf("task close returned error: %v\nstderr: %s", err, stderr)
	}
	if err := os.WriteFile(filepath.Join(root, ".speckeep", "constitution.md"), []byte("# Constitution\n\nMUST ship.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, _, _ := executeRoot(t, "check", "export-report", root, "--json")
	if !strings.Contains(out, "module_history_missing") {
		t.Fatalf("check must nudge missing module history at close: %s", out)
	}
}

func TestChangesNewRootOnlyWhenNoModule(t *testing.T) {
	root := t.TempDir()
	initTestProject(t, root)
	specDir := filepath.Join(root, "specs", "active", "docs-only")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		t.Fatal(err)
	}
	card := "# Docs only\n\n## Goal\nx\nOut: y.\n\n## Acceptance Criteria\n- AC-001 Given a When b Then c.\n\n## Scope\n- In: README.md, Makefile\n- Out: none.\n\n## Tasks\n- [ ] T1.1 Ship — Touches: README.md, Makefile\n\n## Acceptance Coverage\n- AC-001 -> T1.1\n"
	if err := os.WriteFile(filepath.Join(specDir, "do.md"), []byte(card), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# readme\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "Makefile"), []byte("all:\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, _, err := executeRoot(t, "changes", "new", "docs-only", root, "--json")
	if err != nil {
		t.Fatalf("changes new returned error: %v", err)
	}
	var result struct {
		Created []string `json:"created"`
	}
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Created) != 1 || !strings.HasPrefix(result.Created[0], ".speckeep/changelog/") {
		t.Fatalf("module-less change must use the root fallback: %+v", result.Created)
	}
}
