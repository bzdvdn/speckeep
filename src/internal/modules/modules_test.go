package modules

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVerifyCommandsStripsBackticks(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "server", "export", "module-context")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "# Export\n\n## Verify\n- `go test ./server/export/...`\n- ``go vet ./...``\n\n```bash\ngo build ./...\n```\n"
	if err := os.WriteFile(filepath.Join(dir, "context.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	commands := VerifyCommands(root, "server/export/module-context/context.md")
	want := []string{"go test ./server/export/...", "go vet ./...", "go build ./..."}
	if len(commands) != len(want) {
		t.Fatalf("unexpected commands: %#v", commands)
	}
	for i, command := range want {
		if commands[i] != command {
			t.Fatalf("command %d = %q, want %q", i, commands[i], command)
		}
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestResolvePrefersCanonicalLayout(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "server", "export", "module-context", "context.md"), "# Export\n")
	writeFile(t, filepath.Join(root, "server", "export", ".agent", "context.md"), "# Legacy\n")

	module, err := Resolve(root, "server/export/handler.go")
	if err != nil {
		t.Fatal(err)
	}
	if module.Kind != KindBundle || module.Legacy {
		t.Fatalf("canonical bundle must win: %+v", module)
	}
	if module.ContextPath != "server/export/module-context/context.md" {
		t.Fatalf("unexpected context path: %s", module.ContextPath)
	}
}

func TestResolveReadsLegacyLayouts(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "legacy", ".agent", "context.md"), "# Legacy\n")
	writeFile(t, filepath.Join(root, "old", "CONTEXT.md"), "# Old\n")

	bundle, err := Resolve(root, "legacy/thing.go")
	if err != nil {
		t.Fatal(err)
	}
	if bundle.Kind != KindLegacyBundle || !bundle.Legacy {
		t.Fatalf("legacy .agent not resolved: %+v", bundle)
	}

	file, err := Resolve(root, "old/thing.go")
	if err != nil {
		t.Fatal(err)
	}
	if file.Kind != KindLegacyFile || !file.Legacy {
		t.Fatalf("legacy CONTEXT.md not resolved: %+v", file)
	}
}

func TestMigrateLegacyMovesBundleAndKeepsHistory(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "server", "export", ".agent", "context.md"), "# Export\n")
	writeFile(t, filepath.Join(root, "server", "export", ".agent", "changelog", "2026-12-06-120000-ship.md"), "### Ship\n")

	moves, warnings, err := MigrateLegacy(root, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(moves) != 1 || len(warnings) != 0 {
		t.Fatalf("unexpected dry-run: %+v %+v", moves, warnings)
	}
	if _, err := os.Stat(filepath.Join(root, "server", "export", ".agent")); err != nil {
		t.Fatalf("dry-run moved the bundle: %v", err)
	}

	moves, _, err = MigrateLegacy(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(moves) != 1 || moves[0].To != "server/export/module-context" {
		t.Fatalf("unexpected moves: %+v", moves)
	}
	if _, err := os.Stat(filepath.Join(root, "server", "export", "module-context", "context.md")); err != nil {
		t.Fatalf("contract not moved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "server", "export", "module-context", "changelog", "2026-12-06-120000-ship.md")); err != nil {
		t.Fatalf("history not moved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "server", "export", ".agent")); !os.IsNotExist(err) {
		t.Fatalf("legacy dir still exists, err=%v", err)
	}
}

func TestMigrateLegacyNeverMerges(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "server", "export", ".agent", "context.md"), "# Legacy\n")
	writeFile(t, filepath.Join(root, "server", "export", "module-context", "context.md"), "# Canonical\n")

	moves, warnings, err := MigrateLegacy(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(moves) != 0 || len(warnings) != 1 {
		t.Fatalf("conflict must be warned and skipped: %+v %+v", moves, warnings)
	}
	if _, err := os.Stat(filepath.Join(root, "server", "export", ".agent")); err != nil {
		t.Fatalf("conflicting legacy bundle must stay for a human: %v", err)
	}
	if data, _ := os.ReadFile(filepath.Join(root, "server", "export", "module-context", "context.md")); string(data) != "# Canonical\n" {
		t.Fatalf("canonical contract was overwritten: %s", data)
	}
}

func TestVerifyCommandsStripsTrailingExplanation(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "server", "export", "module-context", "context.md"),
		"# Export\n\n## Verify\n- `go test ./server/export/...` — unit tests\n- `go vet ./...`\n")
	commands := VerifyCommands(root, "server/export/module-context/context.md")
	want := []string{"go test ./server/export/...", "go vet ./..."}
	if len(commands) != len(want) {
		t.Fatalf("unexpected commands: %#v", commands)
	}
	for i, command := range want {
		if commands[i] != command {
			t.Fatalf("command %d = %q, want %q", i, commands[i], command)
		}
	}
}
