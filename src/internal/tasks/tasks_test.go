package tasks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const cardBody = `# Export report as CSV

## Tasks
- [x] T1.1 Serialize the filtered rows as CSV — Touches: server/report_export/handler.go
      Proof: code server/report_export/handler.go ExportHandler
- [ ] T1.2 Wire the export endpoint — Touches: server/report_export/handler.go
- [ ] T1.3 Add the toolbar button — Touches: client/report_table_toolbar/README.md

## Acceptance Coverage
- AC-001 -> T1.1, T1.2, T1.3
`

func writeTemp(t *testing.T, body, newline string, bom bool) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "do.md")
	content := strings.ReplaceAll(body, "\n", newline)
	if bom {
		content = "\ufeff" + content
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestParseReadsTasksAndProof(t *testing.T) {
	doc, err := Parse(writeTemp(t, cardBody, "\n", false))
	if err != nil {
		t.Fatal(err)
	}
	all := doc.Tasks()
	if len(all) != 3 {
		t.Fatalf("expected 3 tasks, got %d: %+v", len(all), all)
	}
	first := all[0]
	if !first.Done || first.ID != "T1.1" || first.Proof != "code server/report_export/handler.go ExportHandler" {
		t.Fatalf("unexpected first task: %+v", first)
	}
	if first.Title != "Serialize the filtered rows as CSV" {
		t.Fatalf("title not separated from Touches: %q", first.Title)
	}
	if len(first.Touches) != 1 || first.Touches[0] != "server/report_export/handler.go" {
		t.Fatalf("unexpected touches: %+v", first.Touches)
	}
	if all[1].Proof != "" || all[1].Done {
		t.Fatalf("second task should be open and unproven: %+v", all[1])
	}
}

func TestCloseAddsProofAndKeepsEverythingElse(t *testing.T) {
	path := writeTemp(t, cardBody, "\n", false)
	doc, err := Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Close("T1.2", "test server/report_export/handler_test.go TestExport"); err != nil {
		t.Fatal(err)
	}
	if err := doc.Save(); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	if !strings.Contains(text, "- [x] T1.2 Wire the export endpoint") {
		t.Fatalf("checkbox not set:\n%s", text)
	}
	if !strings.Contains(text, "      Proof: test server/report_export/handler_test.go TestExport") {
		t.Fatalf("proof line not inserted with the author's indentation:\n%s", text)
	}
	if strings.Count(text, "- [x]") != 2 {
		t.Fatalf("close must not touch other tasks:\n%s", text)
	}
	if !strings.Contains(text, "## Acceptance Coverage") {
		t.Fatalf("unrelated sections must survive:\n%s", text)
	}
}

func TestClosePreservesCRLFAndBOM(t *testing.T) {
	path := writeTemp(t, cardBody, "\r\n", true)
	doc, err := Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Newline != "\r\n" || !doc.BOM {
		t.Fatalf("line endings/BOM not detected: newline=%q bom=%v", doc.Newline, doc.BOM)
	}
	if _, err := doc.Close("T1.3", "manual checked in the browser"); err != nil {
		t.Fatal(err)
	}
	if err := doc.Save(); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(content), "\ufeff") {
		t.Fatal("BOM was dropped")
	}
	if strings.Contains(strings.ReplaceAll(string(content), "\r\n", ""), "\n") {
		t.Fatal("a bare LF appeared in a CRLF file")
	}
	if !strings.Contains(string(content), "- [x] T1.3") {
		t.Fatalf("task not closed:\n%s", content)
	}
}

func TestReopenDropsProof(t *testing.T) {
	doc, err := Parse(writeTemp(t, cardBody, "\n", false))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Reopen("T1.1"); err != nil {
		t.Fatal(err)
	}
	text := strings.Join(doc.Lines, "\n")
	if strings.Contains(text, "Proof: code") {
		t.Fatalf("reopened task kept its proof:\n%s", text)
	}
	if !strings.Contains(text, "- [ ] T1.1 Serialize") {
		t.Fatalf("checkbox not cleared:\n%s", text)
	}
}

func TestAddContinuesNumberingAndPhase(t *testing.T) {
	doc, err := Parse(writeTemp(t, cardBody, "\n", false))
	if err != nil {
		t.Fatal(err)
	}
	added, err := doc.Add("Cover the empty state", []string{"tests/report_export/"}, []string{"test tests/report_export/README.md"})
	if err != nil {
		t.Fatal(err)
	}
	if added.ID != "T1.4" {
		t.Fatalf("expected T1.4, got %s", added.ID)
	}
	text := strings.Join(doc.Lines, "\n")
	if !strings.Contains(text, "- [ ] T1.4 Cover the empty state — Touches: tests/report_export/") {
		t.Fatalf("task not added in card style:\n%s", text)
	}
	if !strings.Contains(text, "Proof: test tests/report_export/README.md") {
		t.Fatalf("proof not added:\n%s", text)
	}
	if strings.Index(text, "T1.4") > strings.Index(text, "## Acceptance Coverage") {
		t.Fatalf("task must be added before the next section:\n%s", text)
	}
}

func TestValidateProof(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "server", "export"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "server", "export", "handler.go"), []byte("package export\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"README.md", "check.md"} {
		if err := os.WriteFile(filepath.Join(root, "docs", name), []byte("# doc\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "Makefile"), []byte("tidy:\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		proof string
		ok    bool
	}{
		{"code server/export/handler.go ExportHandler", true},
		{`code server\export\handler.go ExportHandler`, true},
		{"code server/export/missing.go Handler", false},
		{"test server/export/", false},
		{"command exit=0 go test ./server/export/...", true},
		{"command exit=1 go test ./server/export/...", false},
		{"command go test ./server/export/...", false},
		{"docs docs/README.md", true},
		{"chore Makefile tidy", true},
		{"manual docs/check.md clicked the toolbar in Safari", true},
		{"manual clicked the toolbar in Safari", false},
		{"nonsense", false},
		{"", false},
	}
	for _, tc := range cases {
		err := ValidateProof(root, tc.proof)
		if tc.ok && err != nil {
			t.Fatalf("proof %q should be valid: %v", tc.proof, err)
		}
		if !tc.ok && err == nil {
			t.Fatalf("proof %q should be rejected", tc.proof)
		}
	}
}

func TestScopeInAndOutsideScope(t *testing.T) {
	body := "# Card\n\n" +
		"## Scope\n" +
		"- In: server/report_export/, `tests/report_export/`\n" +
		"- Out: server/report_filters/\n\n" +
		"## Tasks\n" +
		"- [ ] T1.1 One — Touches: server/report_export/handler.go\n"
	doc, err := Parse(writeTemp(t, body, "\n", false))
	if err != nil {
		t.Fatal(err)
	}
	scope := doc.ScopeIn()
	if len(scope) != 2 {
		t.Fatalf("unexpected scope: %#v", scope)
	}
	outside := doc.OutsideScope([]string{"server/report_export/handler.go", "REPOSITORY_MAP.md"})
	if len(outside) != 1 || outside[0] != "REPOSITORY_MAP.md" {
		t.Fatalf("unexpected outside: %#v", outside)
	}
}

func TestOutsideScopeIsSilentWithoutScopeSection(t *testing.T) {
	body := "# Tasks\n- [ ] T1.1 One — Touches: x/y.go\n"
	doc, err := Parse(writeTemp(t, body, "\n", false))
	if err != nil {
		t.Fatal(err)
	}
	if outside := doc.OutsideScope([]string{"x/y.go"}); outside != nil {
		t.Fatalf("tasks.md without Scope must not warn: %#v", outside)
	}
}

func TestScopeHeadingAcceptsRussian(t *testing.T) {
	body := "# Карточка\n\n## Границы\n- In: server/export\n\n## Задачи\n"
	doc, err := Parse(writeTemp(t, body, "\n", false))
	if err != nil {
		t.Fatal(err)
	}
	if scope := doc.ScopeIn(); len(scope) != 1 || scope[0] != "server/export" {
		t.Fatalf("unexpected russian scope: %#v", scope)
	}
}

func TestDropRemovesTaskCoverageAndRecordsReason(t *testing.T) {
	body := "# Card\n\n## Scope\n- In: a/, b/\n\n## Tasks\n" +
		"- [x] T1.1 One — Touches: a/x.go\n      Proof: code a/x.go X\n" +
		"- [ ] T1.2 Two — Touches: b/y.go\n" +
		"- [ ] T1.3 Three — Touches: b/z.go\n\n" +
		"## Acceptance Coverage\n- AC-001 -> T1.1, T1.2\n- AC-002 -> T1.3\n"
	doc, err := Parse(writeTemp(t, body, "\n", false))
	if err != nil {
		t.Fatal(err)
	}
	_, empty, err := doc.Drop("T1.2", "covered by T1.1")
	if err != nil {
		t.Fatal(err)
	}
	if len(empty) != 0 {
		t.Fatalf("AC-001 still has T1.1, unexpected empty: %#v", empty)
	}
	text := strings.Join(doc.Lines, "\n")
	if strings.Contains(text, "- [ ] T1.2 Two") {
		t.Fatalf("dropped task stayed in the list:\n%s", text)
	}
	if !strings.Contains(text, "- AC-001 -> T1.1\n") {
		t.Fatalf("coverage not cleaned:\n%s", text)
	}
	if !strings.Contains(text, "## Dropped") || !strings.Contains(text, "- T1.2 Two — dropped: covered by T1.1") {
		t.Fatalf("drop not recorded:\n%s", text)
	}
}

func TestDropWarnsWhenAcceptanceLosesItsTasks(t *testing.T) {
	body := "# Card\n\n## Tasks\n- [ ] T1.1 One — Touches: a/x.go\n\n## Acceptance Coverage\n- AC-001 -> T1.1\n- AC-002 -> T1.1\n"
	doc, err := Parse(writeTemp(t, body, "\n", false))
	if err != nil {
		t.Fatal(err)
	}
	_, empty, err := doc.Drop("T1.1", "not needed")
	if err != nil {
		t.Fatal(err)
	}
	if len(empty) != 2 || empty[0] != "AC-001" || empty[1] != "AC-002" {
		t.Fatalf("expected both ACs to lose their tasks, got %#v", empty)
	}
}

func TestDropRequiresReason(t *testing.T) {
	doc, err := Parse(writeTemp(t, "# Card\n\n## Tasks\n- [ ] T1.1 One — Touches: a/x.go\n", "\n", false))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := doc.Drop("T1.1", "  "); err == nil {
		t.Fatal("drop without a reason must fail")
	}
}

func TestEditRewritesTitleAndTouchesOnly(t *testing.T) {
	body := "# Card\n\n## Tasks\n- [x] T1.1 Planned title — Touches: a/x.go\n      Proof: code a/x.go X\n"
	doc, err := Parse(writeTemp(t, body, "\n", false))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Edit("T1.1", "Shipped title", []string{"a/x.go", "b/y.go"}); err != nil {
		t.Fatal(err)
	}
	text := strings.Join(doc.Lines, "\n")
	if !strings.Contains(text, "- [x] T1.1 Shipped title — Touches: a/x.go, b/y.go") {
		t.Fatalf("title/touches not rewritten:\n%s", text)
	}
	if !strings.Contains(text, "Proof: code a/x.go X") {
		t.Fatalf("proof was lost:\n%s", text)
	}
}

func TestDropPreservesCRLF(t *testing.T) {
	body := "# Card\r\n\r\n## Tasks\r\n- [ ] T1.1 One — Touches: a/x.go\r\n\r\n## Acceptance Coverage\r\n- AC-001 -> T1.1\r\n"
	path := writeTemp(t, body, "\r\n", false)
	doc, err := Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := doc.Drop("T1.1", "not needed"); err != nil {
		t.Fatal(err)
	}
	if err := doc.Save(); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ReplaceAll(string(content), "\r\n", ""), "\n") {
		t.Fatal("a bare LF appeared in a CRLF file")
	}
	if !strings.Contains(string(content), "## Dropped") {
		t.Fatalf("dropped section missing:\n%s", content)
	}
}
