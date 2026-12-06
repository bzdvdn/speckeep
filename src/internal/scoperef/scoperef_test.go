package scoperef

import "testing"

func TestInParsesInLine(t *testing.T) {
	body := `- In: server/report_export/, ` + "`tests/report_export/`" + `
- Out: server/report_filters/`
	refs := In(body)
	if len(refs) != 2 || refs[0] != "server/report_export" || refs[1] != "tests/report_export" {
		t.Fatalf("unexpected refs: %#v", refs)
	}
}

func TestInIgnoresOtherLines(t *testing.T) {
	if refs := In("- Out: server/x\n\nprose"); refs != nil {
		t.Fatalf("expected nil, got %#v", refs)
	}
}

func TestCovers(t *testing.T) {
	cases := []struct {
		ref, entry string
		ok         bool
	}{
		{"server/export/handler.go", "server/export", true},
		{"server/export", "server/export", true},
		{"server/exporter/main.go", "server/export", false},
		{"tests/x/a_test.go", "tests/x/**", true},
		{`server\export\handler.go`, "server/export", true},
		{"server/export/handler.go", "", false},
	}
	for _, tc := range cases {
		if got := Covers(tc.ref, tc.entry); got != tc.ok {
			t.Fatalf("Covers(%q, %q) = %v, want %v", tc.ref, tc.entry, got, tc.ok)
		}
	}
}

func TestOutside(t *testing.T) {
	outside := Outside(
		[]string{"server/export/handler.go", "REPOSITORY_MAP.md"},
		[]string{"server/export"},
	)
	if len(outside) != 1 || outside[0] != "REPOSITORY_MAP.md" {
		t.Fatalf("unexpected outside: %#v", outside)
	}
}
