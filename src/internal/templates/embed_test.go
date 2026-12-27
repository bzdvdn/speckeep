package templates

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// agentOnlyAssets are agent instructions authored in English only. Everything
// else under lang/ru is a project artifact template and keeps a RU counterpart.
var agentOnlyAssets = []string{
	"templates/agents-core.md",
	"templates/agents-snippet.md",
	"templates/commands.md",
	"templates/modes.md",
	"templates/prompts/audit.md",
	"templates/prompts/constitution.md",
	"templates/prompts/do.md",
	"templates/prompts/glossary.md",
	"templates/prompts/grill.md",
	"templates/prompts/module-changes.md",
	"templates/prompts/module-context.md",
	"templates/prompts/package.md",
	"templates/prompts/repo-map.md",
}

func TestLanguageAssetSetsMatch(t *testing.T) {
	enFiles := languageAssetSet(t, "en")
	ruFiles := languageAssetSet(t, "ru")

	if len(enFiles) == 0 {
		t.Fatal("expected English language assets to be non-empty")
	}
	if len(ruFiles) == 0 {
		t.Fatal("expected Russian language assets to be non-empty")
	}

	agentOnly := make(map[string]bool, len(agentOnlyAssets))
	for _, file := range agentOnlyAssets {
		agentOnly[file] = true
	}
	var expectedRU []string
	for _, file := range enFiles {
		if agentOnly[file] {
			if !containsString(ruFiles, file) {
				continue
			}
			t.Errorf("agent instruction asset %s must not be localized under lang/ru", file)
			continue
		}
		expectedRU = append(expectedRU, file)
	}
	if !reflect.DeepEqual(expectedRU, ruFiles) {
		t.Fatalf("language artifact asset sets differ\n\nexpected ru: %v\n\nactual ru: %v", expectedRU, ruFiles)
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func TestFilesBuildForSupportedLanguages(t *testing.T) {
	testCases := []struct {
		name     string
		settings LanguageSettings
	}{
		{
			name: "english",
			settings: LanguageSettings{
				Default:  "en",
				Docs:     "en",
				Agent:    "en",
				Comments: "en",
				Shell:    "sh",
			},
		},
		{
			name: "russian",
			settings: LanguageSettings{
				Default:  "ru",
				Docs:     "ru",
				Agent:    "ru",
				Comments: "ru",
				Shell:    "sh",
			},
		},
		{
			name: "mixed",
			settings: LanguageSettings{
				Default:  "en",
				Docs:     "ru",
				Agent:    "en",
				Comments: "ru",
				Shell:    "sh",
			},
		},
		{
			name: "powershell",
			settings: LanguageSettings{
				Default:  "en",
				Docs:     "en",
				Agent:    "en",
				Comments: "en",
				Shell:    "powershell",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			files, err := Files(tc.settings)
			if err != nil {
				t.Fatalf("Files() returned error: %v", err)
			}
			if len(files) == 0 {
				t.Fatal("expected generated file set to be non-empty")
			}

			targets := make(map[string]struct{}, len(files))
			for _, file := range files {
				if file.TargetPath == "" {
					t.Fatal("expected file target path to be non-empty")
				}
				if file.Content == "" {
					t.Fatalf("expected generated content for %s to be non-empty", file.TargetPath)
				}
				targets[file.TargetPath] = struct{}{}
			}

			requiredFiles := []string{
				"speckeep.yaml",
				"constitution.md",
				"templates/spec.md",
				"templates/do.md",
				"templates/plan.md",
				"templates/research.md",
				"templates/tasks.md",
				"templates/data-model.md",
				"templates/inspect.md",
				"templates/verify.md",
				"templates/archive/summary.md",
				"templates/constitution-summary.md",
				"templates/agents-core.md",
				"rules.md",
				"templates/prompts/do.md",
				"templates/modes.md",
				"templates/prompts/package.md",
				"templates/prompts/audit.md",
				"templates/prompts/grill.md",
				"templates/prompts/repo-map.md",
				"templates/prompts/module-context.md",
				"templates/prompts/module-changes.md",
				"templates/prompts/constitution.md",
				"templates/prompts/glossary.md",
			}
			ext := ".sh"
			if tc.settings.Shell == "powershell" {
				ext = ".ps1"
			}
			requiredFiles = append(requiredFiles,
				"scripts/run-speckeep"+ext,
				"scripts/check-ready"+ext,
				"scripts/verify-task-state"+ext,
				"scripts/inspect-spec"+ext,
				"scripts/trace"+ext,
			)
			for _, required := range requiredFiles {
				if _, ok := targets[required]; !ok {
					t.Fatalf("expected generated file set to include %s", required)
				}
			}
		})
	}
}

func TestPromptContentAppliesShellPlaceholders(t *testing.T) {
	for _, language := range []string{"en", "ru"} {
		t.Run(language, func(t *testing.T) {
			shContent, err := PromptContent(language, "do", "sh")
			if err != nil {
				t.Fatalf("PromptContent(sh) returned error: %v", err)
			}
			if !strings.Contains(shContent, "run-speckeep.sh") {
				t.Fatalf("sh prompt must reference run-speckeep.sh, got:\n%s", shContent)
			}

			psContent, err := PromptContent(language, "do", "powershell")
			if err != nil {
				t.Fatalf("PromptContent(powershell) returned error: %v", err)
			}
			if !strings.Contains(psContent, "run-speckeep.ps1") {
				t.Fatalf("powershell prompt must reference run-speckeep.ps1, got:\n%s", psContent)
			}
			if strings.Contains(psContent, "run-speckeep.sh") {
				t.Fatalf("powershell prompt must not reference run-speckeep.sh, got:\n%s", psContent)
			}
		})
	}
}

func TestShellScriptReplacementCoversGeneratedScripts(t *testing.T) {
	replacements := scriptReplacements("powershell")
	for _, name := range shellScriptNames {
		got, ok := replacements[name+".sh"]
		if !ok {
			t.Fatalf("missing shell replacement for generated script %s.sh", name)
		}
		if want := name + ".ps1"; got != want {
			t.Fatalf("replacement for %s.sh = %q, want %q", name, got, want)
		}
	}
}

func TestInspectSpecScriptResolvesSlugViaConfig(t *testing.T) {
	files, err := Files(LanguageSettings{
		Default:  "en",
		Docs:     "en",
		Agent:    "en",
		Comments: "en",
		Shell:    "sh",
	})
	if err != nil {
		t.Fatalf("Files() returned error: %v", err)
	}
	content := fileContentByTarget(t, files, "scripts/inspect-spec.sh")
	if !strings.Contains(content, "specs_dir") {
		t.Fatalf("expected inspect-spec.sh to reference specs_dir for non-default layouts")
	}
	if !strings.Contains(content, "<spec-file|slug>") {
		t.Fatalf("expected inspect-spec.sh usage to accept slug\ncontent:\n%s", content)
	}
	if !strings.Contains(content, `spec_path="$(CDPATH= cd -- "$(dirname -- "$input")" && pwd)/$(basename -- "$input")"`) {
		t.Fatalf("expected inspect-spec.sh to absolutize CWD-relative spec paths\ncontent:\n%s", content)
	}

	psFiles, err := Files(LanguageSettings{
		Default:  "en",
		Docs:     "en",
		Agent:    "en",
		Comments: "en",
		Shell:    "powershell",
	})
	if err != nil {
		t.Fatalf("Files(powershell) returned error: %v", err)
	}
	psContent := fileContentByTarget(t, psFiles, "scripts/inspect-spec.ps1")
	if !strings.Contains(psContent, "$specPath = (Resolve-Path -LiteralPath $specPath).Path") {
		t.Fatalf("expected inspect-spec.ps1 to absolutize CWD-relative spec paths\ncontent:\n%s", psContent)
	}
}

func TestLanguageTemplatesUseShellPlaceholder(t *testing.T) {
	for _, target := range []string{
		"templates/agents-snippet.md",
		"templates/commands.md",
		"templates/modes.md",
		"templates/prompts/do.md",
		"templates/prompts/package.md",
		"templates/prompts/audit.md",
		"templates/prompts/grill.md",
		"templates/prompts/repo-map.md",
		"templates/prompts/module-context.md",
		"templates/prompts/constitution.md",
		"templates/prompts/glossary.md",
	} {
		content, err := localizedFileContent("en", target)
		if err != nil {
			t.Fatalf("en/%s: %v", target, err)
		}
		for _, ext := range []string{".sh", ".ps1"} {
			if strings.Contains(content, ext) {
				t.Fatalf("en/%s hardcodes %s; use [SCRIPT_EXT] instead", target, ext)
			}
		}
	}
}

func TestPromptScriptRefsResolveToGeneratedWrappers(t *testing.T) {
	refRe := regexp.MustCompile(`scripts/([a-z0-9-]+)\[SCRIPT_EXT\]`)
	targets := []string{
		"templates/agents-snippet.md",
		"templates/commands.md",
		"templates/prompts/do.md",
		"templates/prompts/package.md",
		"templates/prompts/audit.md",
		"templates/prompts/grill.md",
		"templates/prompts/repo-map.md",
		"templates/prompts/module-context.md",
		"templates/prompts/constitution.md",
		"templates/prompts/glossary.md",
	}

	for _, language := range []string{"en"} {
		for _, target := range targets {
			content, err := localizedFileContent(language, target)
			if err != nil {
				t.Fatalf("%s/%s: %v", language, target, err)
			}
			refs := refRe.FindAllStringSubmatch(content, -1)
			for _, shell := range []string{"sh", "powershell"} {
				ext := ".sh"
				if shell == "powershell" {
					ext = ".ps1"
				}
				files, err := Files(LanguageSettings{
					Default:  language,
					Docs:     language,
					Agent:    language,
					Comments: language,
					Shell:    shell,
				})
				if err != nil {
					t.Fatalf("%s/%s: Files(%s) returned error: %v", language, target, shell, err)
				}
				existing := make(map[string]struct{}, len(files))
				for _, file := range files {
					existing[file.TargetPath] = struct{}{}
				}
				for _, ref := range refs {
					want := "scripts/" + ref[1] + ext
					if _, ok := existing[want]; !ok {
						t.Fatalf("%s/%s references %s, but %s is not generated for shell %s", language, target, ref[0], want, shell)
					}
				}
			}
		}
	}
}

func TestGeneratedFilesResolveScriptExtPlaceholder(t *testing.T) {
	for _, shell := range []string{"sh", "powershell"} {
		files, err := Files(LanguageSettings{
			Default:  "en",
			Docs:     "en",
			Agent:    "en",
			Comments: "en",
			Shell:    shell,
		})
		if err != nil {
			t.Fatalf("%s: Files() returned error: %v", shell, err)
		}
		for _, file := range files {
			if strings.Contains(file.Content, "[SCRIPT_EXT]") {
				t.Fatalf("%s: %s still contains unresolved [SCRIPT_EXT]", shell, file.TargetPath)
			}
		}
	}
}

func TestPowerShellGeneratedFilesHaveNoShellScriptRefs(t *testing.T) {
	files, err := Files(LanguageSettings{
		Default:  "en",
		Docs:     "en",
		Agent:    "en",
		Comments: "en",
		Shell:    "powershell",
	})
	if err != nil {
		t.Fatalf("Files() returned error: %v", err)
	}

	for _, file := range files {
		for _, name := range shellScriptNames {
			stale := name + ".sh"
			if strings.Contains(file.Content, stale) {
				t.Fatalf("%s still references %s in a powershell project", file.TargetPath, stale)
			}
		}
	}
}

func TestWrapperScriptsUseMatchingRunnerAndCommand(t *testing.T) {
	expected := map[string]string{
		"run-speckeep":       "",
		"inspect-spec":       "__internal inspect-spec",
		"check-constitution": "__internal check-constitution",
		"check-ready":        "__internal check-ready",
		"archive-feature":    " archive ",
		"trace":              " trace ",
		"verify-task-state":  "__internal verify-task-state",
		"list-open-tasks":    "__internal list-open-tasks",
		"link-agents":        "__internal link-agents",
		"list-specs":         "__internal list-specs",
		"show-spec":          "__internal show-spec",
	}

	for _, shell := range []string{"sh", "powershell"} {
		ext := ".sh"
		if shell == "powershell" {
			ext = ".ps1"
		}
		files, err := Files(LanguageSettings{
			Default:  "en",
			Docs:     "en",
			Agent:    "en",
			Comments: "en",
			Shell:    shell,
		})
		if err != nil {
			t.Fatalf("%s: Files() returned error: %v", shell, err)
		}
		runner := "run-speckeep" + ext
		for name, command := range expected {
			if name == "run-speckeep" {
				continue
			}
			content := fileContentByTarget(t, files, "scripts/"+name+ext)
			if !strings.Contains(content, runner) {
				t.Fatalf("%s: scripts/%s%s must delegate through %s", shell, name, ext, runner)
			}
			if !strings.Contains(content, command) {
				t.Fatalf("%s: scripts/%s%s must invoke %q", shell, name, ext, command)
			}
		}
	}
}

func TestTraceScriptPinsRootDir(t *testing.T) {
	files, err := Files(LanguageSettings{
		Default:  "en",
		Docs:     "en",
		Agent:    "en",
		Comments: "en",
		Shell:    "sh",
	})
	if err != nil {
		t.Fatalf("Files() returned error: %v", err)
	}
	content := fileContentByTarget(t, files, "scripts/trace.sh")
	if !strings.Contains(content, "ROOT_DIR") {
		t.Fatalf("expected trace.sh to pin ROOT_DIR so it can run from any cwd")
	}
}

func TestReportTemplatesIncludeMetadataFrontmatter(t *testing.T) {
	files, err := Files(LanguageSettings{
		Default:  "en",
		Docs:     "en",
		Agent:    "en",
		Comments: "en",
		Shell:    "sh",
	})
	if err != nil {
		t.Fatalf("Files() returned error: %v", err)
	}

	testCases := []struct {
		target string
		want   []string
	}{
		{
			target: "templates/inspect.md",
			want: []string{
				"report_type: inspect",
				"slug: <slug>",
				"status: pass",
				"generated_at: <YYYY-MM-DD>",
			},
		},
		{
			target: "templates/verify.md",
			want: []string{
				"report_type: verify",
				"slug: <slug>",
				"status: pass",
				"generated_at: <YYYY-MM-DD>",
			},
		},
	}

	for _, tc := range testCases {
		content := fileContentByTarget(t, files, tc.target)
		for _, snippet := range tc.want {
			if !strings.Contains(content, snippet) {
				t.Fatalf("expected %s to contain %q", tc.target, snippet)
			}
		}
	}
}

func TestGeneratedAgentSnippetMentionsDraftspecLauncher(t *testing.T) {
	files, err := Files(LanguageSettings{
		Default:  "en",
		Docs:     "en",
		Agent:    "en",
		Comments: "en",
		Shell:    "powershell",
	})
	if err != nil {
		t.Fatalf("Files() returned error: %v", err)
	}

	content := fileContentByTarget(t, files, "rules.md")
	requiredSnippets := []string{
		"./.speckeep/scripts/run-speckeep.ps1",
	}
	for _, snippet := range requiredSnippets {
		if !strings.Contains(content, snippet) {
			t.Fatalf("expected agents snippet to contain %q", snippet)
		}
	}
}

func TestCoreTemplatesPreferDetailedButTightArtifacts(t *testing.T) {
	files, err := Files(LanguageSettings{
		Default:  "en",
		Docs:     "en",
		Agent:    "en",
		Comments: "en",
		Shell:    "sh",
	})
	if err != nil {
		t.Fatalf("Files() returned error: %v", err)
	}

	testCases := []struct {
		target string
		want   []string
	}{
		{
			target: "templates/spec.md",
			want: []string{
				"Context: .speckeep/constitution.summary.md",
				"## Primary User Flow",
				"who benefits, what changes for them",
				"Evidence:",
			},
		},
		{
			target: "templates/plan.md",
			want: []string{
				"Tradeoff:",
				"## Rollout and Compatibility",
				"proof that the result will be observable",
			},
		},
		{
			target: "templates/tasks.md",
			want: []string{
				"Goal: establish the minimum structure",
				"Goal: deliver the primary feature behavior",
				"Separate validation work from broad implementation work",
			},
		},
		{
			target: "templates/data-model.md",
			want: []string{
				"Source of truth:",
				"Failure or consistency notes:",
				"## State Transitions",
			},
		},
	}

	for _, tc := range testCases {
		content := fileContentByTarget(t, files, tc.target)
		for _, snippet := range tc.want {
			if !strings.Contains(content, snippet) {
				t.Fatalf("expected %s to contain %q", tc.target, snippet)
			}
		}
	}
}

func TestInspectHelperScriptsDelegateToInternalCLI(t *testing.T) {
	testCases := []struct {
		name   string
		shell  string
		target string
		want   []string
	}{
		{name: "sh", shell: "sh", target: "scripts/inspect-spec.sh", want: []string{"run-speckeep.sh", "__internal inspect-spec --root \"$ROOT_DIR\""}},
		{name: "powershell", shell: "powershell", target: "scripts/inspect-spec.ps1", want: []string{"run-speckeep.ps1", "__internal inspect-spec --root $RootDir"}},
		{name: "sh-archive", shell: "sh", target: "scripts/archive-feature.sh", want: []string{"run-speckeep.sh", "archive \"$slug\" \"$ROOT_DIR\""}},
		{name: "powershell-archive", shell: "powershell", target: "scripts/archive-feature.ps1", want: []string{"run-speckeep.ps1", "archive $slug $RootDir"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			files, err := Files(LanguageSettings{
				Default:  "en",
				Docs:     "en",
				Agent:    "en",
				Comments: "en",
				Shell:    tc.shell,
			})
			if err != nil {
				t.Fatalf("Files() returned error: %v", err)
			}

			content := fileContentByTarget(t, files, tc.target)
			for _, snippet := range tc.want {
				if !strings.Contains(content, snippet) {
					t.Fatalf("expected %s to contain %q", tc.target, snippet)
				}
			}
		})
	}
}

func TestReadinessScriptsDelegateToInternalCLI(t *testing.T) {
	testCases := []struct {
		name   string
		shell  string
		target string
		want   []string
	}{
		{
			name:   "sh check ready",
			shell:  "sh",
			target: "scripts/check-ready.sh",
			want: []string{
				"run-speckeep.sh",
				"__internal check-ready \"$PHASE\" --root \"$ROOT_DIR\"",
			},
		},
		{
			name:   "powershell check ready",
			shell:  "powershell",
			target: "scripts/check-ready.ps1",
			want: []string{
				"run-speckeep.ps1",
				"__internal check-ready $Phase --root $RootDir",
			},
		},
		{
			name:   "powershell verify task state",
			shell:  "powershell",
			target: "scripts/verify-task-state.ps1",
			want: []string{
				"run-speckeep.ps1",
				"__internal verify-task-state --root $RootDir",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			files, err := Files(LanguageSettings{
				Default:  "en",
				Docs:     "en",
				Agent:    "en",
				Comments: "en",
				Shell:    tc.shell,
			})
			if err != nil {
				t.Fatalf("Files() returned error: %v", err)
			}

			content := fileContentByTarget(t, files, tc.target)
			for _, snippet := range tc.want {
				if !strings.Contains(content, snippet) {
					t.Fatalf("expected %s to contain %q", tc.target, snippet)
				}
			}
		})
	}
}

func TestUtilityScriptsDelegateToCLIBackends(t *testing.T) {
	testCases := []struct {
		name   string
		shell  string
		target string
		want   []string
	}{
		{
			name:   "sh list-open-tasks",
			shell:  "sh",
			target: "scripts/list-open-tasks.sh",
			want:   []string{"run-speckeep.sh", "__internal list-open-tasks --root \"$ROOT_DIR\""},
		},
		{
			name:   "sh list-specs",
			shell:  "sh",
			target: "scripts/list-specs.sh",
			want:   []string{"run-speckeep.sh", "__internal list-specs --root \"$ROOT_DIR\""},
		},
		{
			name:   "sh show-spec",
			shell:  "sh",
			target: "scripts/show-spec.sh",
			want:   []string{"run-speckeep.sh", "__internal show-spec --root \"$ROOT_DIR\""},
		},
		{
			name:   "sh link-agents",
			shell:  "sh",
			target: "scripts/link-agents.sh",
			want:   []string{"run-speckeep.sh", "__internal link-agents --root \"$ROOT_DIR\""},
		},
		{
			name:   "powershell list-specs",
			shell:  "powershell",
			target: "scripts/list-specs.ps1",
			want:   []string{"run-speckeep.ps1", "__internal list-specs --root $RootDir"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			files, err := Files(LanguageSettings{
				Default:  "en",
				Docs:     "en",
				Agent:    "en",
				Comments: "en",
				Shell:    tc.shell,
			})
			if err != nil {
				t.Fatalf("Files() returned error: %v", err)
			}

			content := fileContentByTarget(t, files, tc.target)
			for _, snippet := range tc.want {
				if !strings.Contains(content, snippet) {
					t.Fatalf("expected %s to contain %q", tc.target, snippet)
				}
			}
		})
	}
}

func TestPromptReferencesToTemplatesExist(t *testing.T) {
	files, err := Files(LanguageSettings{
		Default:  "en",
		Docs:     "en",
		Agent:    "en",
		Comments: "en",
		Shell:    "sh",
	})
	if err != nil {
		t.Fatalf("Files() returned error: %v", err)
	}

	existing := make(map[string]bool, len(files))
	for _, f := range files {
		existing[f.TargetPath] = true
	}

	// Prompts point at the artifact skeleton via `.speckeep/templates/<name>.md`;
	// that reference must resolve to a real embedded template or the phase has no
	// format authority and silently degrades. Keep this contract in sync on rename.
	refRe := regexp.MustCompile(`\.speckeep/templates/([A-Za-z0-9_.\-/]+\.md)`)
	for _, f := range files {
		if !strings.HasPrefix(f.TargetPath, "templates/prompts/") {
			continue
		}
		for _, m := range refRe.FindAllStringSubmatch(f.Content, -1) {
			target := "templates/" + m[1]
			if !existing[target] {
				t.Errorf("%s references missing template %s", f.TargetPath, target)
			}
		}
	}
}

func TestRepoAgentsMdTracksSnippetCanon(t *testing.T) {
	files, err := Files(LanguageSettings{
		Default:  "en",
		Docs:     "en",
		Agent:    "en",
		Comments: "en",
		Shell:    "sh",
	})
	if err != nil {
		t.Fatalf("Files() returned error: %v", err)
	}
	snippet := fileContentByTarget(t, files, "rules.md")

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to resolve caller information")
	}
	repoRoot := filepath.Join(filepath.Dir(filename), "..", "..", "..")
	agentsBytes, err := os.ReadFile(filepath.Join(repoRoot, "AGENTS.md"))
	if err != nil {
		t.Fatalf("read repo AGENTS.md: %v", err)
	}
	agentsMd := string(agentsBytes)

	// AGENTS.md locates the cross-phase canon inside the snippet; that pointer
	// must resolve to a snippet that really carries the claimed canonical topics.
	// The repo guide names the embedded source; generated workspaces name the
	// extracted copy — either pointer is valid, both must be present somewhere.
	if !strings.Contains(agentsMd, ".speckeep/templates/agents-snippet.md") &&
		!strings.Contains(agentsMd, "templates/agents-snippet.md") {
		t.Error("repo AGENTS.md must point at agents-snippet.md as the single source of truth")
	}
	for _, topic := range []string{"End block", "Verify gate policy"} {
		if !strings.Contains(snippet, topic) {
			t.Errorf("agents-snippet.md no longer carries the canonical %q that AGENTS.md points to", topic)
		}
	}

	// Hard invariants both top-level rule sources must agree on; drift here means
	// agent guidance and human-facing rules silently diverge.
	for _, invariant := range []string{"workflow.verify", "feature/<slug>"} {
		if !strings.Contains(agentsMd, invariant) {
			t.Errorf("repo AGENTS.md lost shared invariant %q", invariant)
		}
		if !strings.Contains(snippet, invariant) {
			t.Errorf("agents-snippet.md lost shared invariant %q", invariant)
		}
	}

	// 2.0 lanes: the card lane is the default, package is the escalation, and
	// archive closes both. Both sources must name all three.
	lanes := []string{"/spk-do", "/spk-package", "archive"}
	for _, src := range []struct {
		name string
		text string
	}{
		{name: "repo AGENTS.md", text: agentsMd},
		{name: "agents-snippet.md", text: snippet},
	} {
		for _, lane := range lanes {
			if !strings.Contains(src.text, lane) {
				t.Errorf("%s lost the %q lane", src.name, lane)
			}
		}
	}
}

func fileContentByTarget(t *testing.T, files []File, target string) string {
	t.Helper()

	for _, file := range files {
		if file.TargetPath == target {
			return file.Content
		}
	}

	t.Fatalf("expected generated file set to include %s", target)
	return ""
}

func languageAssetSet(t *testing.T, language string) []string {
	t.Helper()

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to resolve caller information")
	}

	root := filepath.Join(filepath.Dir(filename), "assets", "lang", language)
	var files []string

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatalf("walk language assets for %s: %v", language, err)
	}

	sort.Strings(files)
	return files
}

// TestAgentInstructionsEnglishOnly guards the split: project artifacts follow
// docs language, while agent instructions stay English and carry the reply and
// artifact-language rule.
func TestAgentInstructionsEnglishOnly(t *testing.T) {
	enFiles, err := Files(LanguageSettings{Default: "en", Docs: "en", Agent: "en", Comments: "en", Shell: "sh"})
	if err != nil {
		t.Fatalf("en Files: %v", err)
	}
	ruFiles, err := Files(LanguageSettings{Default: "ru", Docs: "ru", Agent: "ru", Comments: "ru", Shell: "sh"})
	if err != nil {
		t.Fatalf("ru Files: %v", err)
	}
	for _, target := range []string{"rules.md", "templates/commands.md", "templates/modes.md", "templates/prompts/do.md", "templates/prompts/package.md"} {
		if got, want := fileContentByTarget(t, ruFiles, target), fileContentByTarget(t, enFiles, target); got != want {
			t.Errorf("ru settings must generate English agent instruction %s", target)
		}
	}

	core := fileContentByTarget(t, ruFiles, "templates/agents-core.md")
	for _, want := range []string{"Reply in Russian.", "Write project artifacts in Russian", "code comments in Russian"} {
		if !strings.Contains(core, want) {
			t.Errorf("ru core missing %q:\n%s", want, core)
		}
	}
	cardTemplate := fileContentByTarget(t, ruFiles, "templates/do.md")
	if !strings.Contains(cardTemplate, "## Goal") || !strings.Contains(cardTemplate, "1–2 строки") {
		t.Errorf("ru settings must keep Russian artifact prose under canonical English headings:\n%s", cardTemplate)
	}
}

// TestArtifactHeadingsMatchAcrossLanguages keeps section headings canonical:
// RU templates translate prose only, never the heading structure.
func TestArtifactHeadingsMatchAcrossLanguages(t *testing.T) {
	for _, rel := range []string{
		"constitution.md",
		"templates/do.md", "templates/spec.md", "templates/tasks.md", "templates/plan.md",
		"templates/constitution.md", "templates/research.md", "templates/data-model.md",
		"templates/inspect.md", "templates/verify.md", "templates/quickstart.md",
		"templates/archive/summary.md", "templates/contracts/api.md", "templates/contracts/events.md",
	} {
		en, err := localizedFileContent("en", rel)
		if err != nil {
			t.Fatalf("en/%s: %v", rel, err)
		}
		ru, err := localizedFileContent("ru", rel)
		if err != nil {
			t.Fatalf("ru/%s: %v", rel, err)
		}
		enHeadings := markdownHeadings(en)
		ruHeadings := markdownHeadings(ru)
		if !reflect.DeepEqual(enHeadings, ruHeadings) {
			t.Errorf("%s headings differ:\nen: %v\nru: %v", rel, enHeadings, ruHeadings)
		}
	}
}

func markdownHeadings(text string) []string {
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "### ") {
			out = append(out, line)
		}
	}
	return out
}

// TestContextFootprintBudgets guards the always-on and per-phase prompt
// footprint. AGENTS.md (agents-snippet) is loaded every session, and the core
// phase prompts are loaded once per phase; silent growth here is the main
// regression risk for token usage.
func TestContextFootprintBudgets(t *testing.T) {
	// Per-prompt ceilings stop one phase from hiding growth behind another.
	// Values are the current size plus ~8%; raise them only with a deliberate
	// trade-off, not to make a test pass.
	perPrompt := map[string]map[string]int{
		"en": {
			"do": 4250, "package": 3950, "audit": 3250, "grill": 2900,
			"repo-map": 3100, "module-context": 3900, "module-changes": 2100, "constitution": 3700, "glossary": 2400,
		},
	}
	// Backstop on the whole surface, so broad growth is caught even when every
	// prompt stays under its own ceiling.
	totalBudget := map[string]int{"en": 29000}
	rulesBudget := map[string]int{"en": 4000}

	for lang, prompts := range perPrompt {
		total := 0
		for name, max := range prompts {
			content, err := localizedFileContent(lang, "templates/prompts/"+name+".md")
			if err != nil {
				t.Fatalf("%s prompt %s: %v", lang, name, err)
			}
			if len(content) > max {
				t.Errorf("%s/%s prompt is %d bytes, over budget %d", lang, name, len(content), max)
			}
			total += len(content)
		}
		if total > totalBudget[lang] {
			t.Errorf("%s core prompts total %d bytes, over budget %d — dedupe against rules.md", lang, total, totalBudget[lang])
		}

		rules, err := localizedFileContent(lang, "templates/agents-snippet.md")
		if err != nil {
			t.Fatalf("%s rules: %v", lang, err)
		}
		if len(rules) > rulesBudget[lang] {
			t.Errorf("%s rules.md is %d bytes, over budget %d", lang, len(rules), rulesBudget[lang])
		}
	}
}

// TestStartupPackBudgets caps what an agent loads before the first edit: the
// always-on block plus the lane prompt. rules.md is an on-demand reference, so
// it is intentionally not part of this budget.
func TestStartupPackBudgets(t *testing.T) {
	budgets := map[string]map[string]int{
		"en": {"do": 6800, "package": 6500, "audit": 5900},
	}
	summary, err := os.ReadFile(filepath.Join("assets", "demo", "constitution.summary.md"))
	if err != nil {
		t.Fatalf("read demo summary: %v", err)
	}
	for lang, lanes := range budgets {
		core, err := localizedFileContent(lang, "templates/agents-core.md")
		if err != nil {
			t.Fatalf("%s agents-core: %v", lang, err)
		}
		alwaysOn := len(core) + len(summary) + len("<!-- speckeep:start -->\n<!-- speckeep:end -->\n") + 2
		for lane, max := range lanes {
			prompt, err := localizedFileContent(lang, "templates/prompts/"+lane+".md")
			if err != nil {
				t.Fatalf("%s prompt %s: %v", lang, lane, err)
			}
			size := alwaysOn + len(prompt)
			if size > max {
				t.Errorf("%s startup pack (%s) is %d bytes, over budget %d — keep always-on + lane prompt lean", lang, lane, size, max)
			}
		}
	}
}

// TestAlwaysOnFootprintBudget caps the two files every session pays for: the
// managed AGENTS.md block and the constitution summary.
func TestAlwaysOnFootprintBudget(t *testing.T) {
	budgets := map[string]int{"en": 2600}
	summary, err := os.ReadFile(filepath.Join("assets", "demo", "constitution.summary.md"))
	if err != nil {
		t.Fatalf("read demo summary: %v", err)
	}
	for lang, max := range budgets {
		core, err := localizedFileContent(lang, "templates/agents-core.md")
		if err != nil {
			t.Fatalf("%s agents-core: %v", lang, err)
		}
		size := len(core) + len(summary) + len("<!-- speckeep:start -->\n<!-- speckeep:end -->\n") + 2
		if size > max {
			t.Errorf("%s always-on footprint is %d bytes, over budget %d — trim core or summary", lang, size, max)
		}
	}
}

// TestDemoSummaryStaysTight keeps the shipped example on the strict format:
// project-specific rules only, imperative bullets, explicit checks.
func TestDemoSummaryStaysTight(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("assets", "demo", "constitution.summary.md"))
	if err != nil {
		t.Fatalf("read demo summary: %v", err)
	}
	text := string(content)
	if words := len(strings.Fields(text)); words > 120 {
		t.Errorf("demo summary is %d words, over 120", words)
	}
	for _, want := range []string{"Purpose:", "MUST", "MUST NOT", "Checks:", "Languages:"} {
		if !strings.Contains(text, want) {
			t.Errorf("demo summary missing %q", want)
		}
	}
}

// TestAgentsSnippetRoutesTasksToDo guards the default entry point: an
// ordinary task request must route to the one-pass card, not to a package.
func TestAgentsSnippetRoutesTasksToDo(t *testing.T) {
	want := "default entry"
	// Package work must still route to /spk-package on hard signals, and plan
	// remains opt-in rather than the default.
	designNeeds := []string{"several features", "opt-in"}
	content, err := localizedFileContent("en", "templates/agents-snippet.md")
	if err != nil {
		t.Fatalf("agents-snippet: %v", err)
	}
	if !strings.Contains(content, "/spk-do") {
		t.Error("agents-snippet must route tasks to /spk-do")
	}
	if !strings.Contains(content, want) {
		t.Errorf("agents-snippet must call /spk-do the %q", want)
	}
	for _, needle := range designNeeds {
		if !strings.Contains(content, needle) {
			t.Errorf("agents-snippet must route design-heavy ideas to /spk-package (%q missing)", needle)
		}
	}
}

// TestArchiveReadyPromptsOfferFinishAlt keeps the local-close alternative in
// every active prompt that suggests archive: archive stays primary, finish is
// the explicit alt for local merge.
func TestArchiveReadyPromptsOfferFinishAlt(t *testing.T) {
	prompts := []string{"do", "package", "audit"}
	for _, name := range prompts {
		content, err := localizedFileContent("en", "templates/prompts/"+name+".md")
		if err != nil {
			t.Fatalf("prompt %s: %v", name, err)
		}
		for _, want := range []string{"speckeep archive <slug>", "speckeep finish <slug>"} {
			if !strings.Contains(content, want) {
				t.Errorf("%s.md missing %q", name, want)
			}
		}
	}
}

// TestCloseGuidanceMentionsFinishTargetBranch keeps the agent guidance explicit
// about merging into a user-named branch (e.g. --into dev).
func TestCloseGuidanceMentionsFinishTargetBranch(t *testing.T) {
	for _, target := range []string{"templates/agents-snippet.md", "templates/commands.md"} {
		content, err := localizedFileContent("en", target)
		if err != nil {
			t.Fatalf("en/%s: %v", target, err)
		}
		if !strings.Contains(content, "--into") {
			t.Errorf("en/%s must mention --into for a user-named target branch", target)
		}
	}
}

// TestPromptContracts guards the meaning of the core phase prompts: required
// sections, safety anchors, final routing commands, and per-prompt budgets.
// It catches both accidental rule removal during compression and silent growth.
// TestGrillPromptContract guards the optional pre-spec interview: design-tree
// rounds, a hard cap, no artifacts by default, and a clear next lane.
func TestGrillPromptContract(t *testing.T) {
	type contract struct {
		lang     string
		max      int
		required []string
	}
	contracts := []contract{
		{
			lang: "en", max: 3000,
			required: []string{
				"frontier", "Recommended", "3 rounds / 12 questions",
				"no spec, tasks, or code", "Do not create `grill.md`",
				"Stop if", "Ready for: /spk-do <slug>", "Ready for: /spk-package <slug>",
			},
		},
	}
	for _, tc := range contracts {
		content, err := localizedFileContent(tc.lang, "templates/prompts/grill.md")
		if err != nil {
			t.Fatalf("%s grill prompt: %v", tc.lang, err)
		}
		if len(content) > tc.max {
			t.Errorf("%s grill prompt is %d bytes, over budget %d", tc.lang, len(content), tc.max)
		}
		for _, want := range tc.required {
			if !strings.Contains(content, want) {
				t.Errorf("%s grill prompt missing %q", tc.lang, want)
			}
		}
	}
}

// TestPackageAndAuditPromptContracts keeps the 2.0 consolidation honest: one
// package entry and one audit skill, not a second phase surface.
func TestPackageAndAuditPromptContracts(t *testing.T) {
	cases := []struct {
		lang  string
		pkg   []string
		audit []string
	}{
		{
			lang:  "en",
			pkg:   []string{"single package entry", "Do not create a task card", "spec.md", "tasks.md", "/spk-audit evidence", "**Checkpoint**", "explicit yes", "Do not commit", "speckeep finish"},
			audit: []string{"intent", "evidence", "diff", "loop", "scope", "pass | concerns | blocked", "No diff"},
		},
	}
	for _, tc := range cases {
		pkgContent, err := localizedFileContent(tc.lang, "templates/prompts/package.md")
		if err != nil {
			t.Fatalf("%s package prompt: %v", tc.lang, err)
		}
		for _, want := range tc.pkg {
			if !strings.Contains(pkgContent, want) {
				t.Errorf("%s package prompt missing %q", tc.lang, want)
			}
		}
		auditContent, err := localizedFileContent(tc.lang, "templates/prompts/audit.md")
		if err != nil {
			t.Fatalf("%s audit prompt: %v", tc.lang, err)
		}
		for _, want := range tc.audit {
			if !strings.Contains(auditContent, want) {
				t.Errorf("%s audit prompt missing %q", tc.lang, want)
			}
		}
	}
}

// TestRulesKeepSafetyAnchors keeps the canonical rules honest after compression:
// proof, don't-invent, no test weakening, and secret handling must survive in
// either the always-on core or the on-demand rules.
func TestRulesKeepSafetyAnchors(t *testing.T) {
	cases := map[string][]string{
		"en": {"Proof:", "Don't invent", "weaken a failing test", "git commit", "speckeep finish"},
	}
	for lang, wants := range cases {
		rules, err := localizedFileContent(lang, "templates/agents-snippet.md")
		if err != nil {
			t.Fatalf("%s rules: %v", lang, err)
		}
		core, err := localizedFileContent(lang, "templates/agents-core.md")
		if err != nil {
			t.Fatalf("%s core: %v", lang, err)
		}
		combined := rules + core
		for _, want := range wants {
			if !strings.Contains(combined, want) {
				t.Errorf("%s rules/core lost safety anchor %q", lang, want)
			}
		}
	}
}

// TestAgentsCoreStaysLean guards the split: AGENTS.md is a navigator, the full
// rules live in .speckeep/rules.md and are loaded on demand.
func TestAgentsCoreStaysLean(t *testing.T) {
	budgets := map[string]int{"en": 1950}
	for lang, max := range budgets {
		content, err := localizedFileContent(lang, "templates/agents-core.md")
		if err != nil {
			t.Fatalf("%s agents-core: %v", lang, err)
		}
		if len(content) > max {
			t.Errorf("%s agents-core is %d bytes, over budget %d", lang, len(content), max)
		}
		for _, want := range []string{"Proof:", ".speckeep/rules.md", "/spk-repo-map", "Blockers"} {
			if !strings.Contains(content, want) {
				t.Errorf("%s agents-core missing %q", lang, want)
			}
		}
	}
}

// TestConstitutionInterview guards the constitution lane: project-specific
// agent rules are extracted by one interview round and live in the constitution,
// not in a separate rules file.
func TestConstitutionInterview(t *testing.T) {
	cases := map[string][]string{
		"en": {"Interview first", "recommended answer", "\"skip\"", "do not re-interview", "never propose a separate rules file", "≤120 words", "`Checks:`"},
	}
	for lang, wants := range cases {
		content, err := localizedFileContent(lang, "templates/prompts/constitution.md")
		if err != nil {
			t.Fatalf("%s constitution prompt: %v", lang, err)
		}
		for _, want := range wants {
			if !strings.Contains(content, want) {
				t.Errorf("%s constitution prompt missing %q", lang, want)
			}
		}
	}
}

// TestCardPromptApprovalGate keeps the soft plan default and the opt-in hard
// stop honest: the card prints its plan, and only `workflow.approvals: all`
// waits for an explicit yes before code.
func TestCardPromptApprovalGate(t *testing.T) {
	cases := map[string][]string{
		"en": {"workflow.approvals: package", "workflow.approvals: all", "receipt", "explicit yes", "Do not commit", "speckeep finish", "Ready for: /spk-do"},
	}
	for lang, wants := range cases {
		content, err := localizedFileContent(lang, "templates/prompts/do.md")
		if err != nil {
			t.Fatalf("%s do prompt: %v", lang, err)
		}
		for _, want := range wants {
			if !strings.Contains(content, want) {
				t.Errorf("%s do prompt missing %q", lang, want)
			}
		}
		snippet, err := localizedFileContent(lang, "templates/agents-snippet.md")
		if err != nil {
			t.Fatalf("%s snippet: %v", lang, err)
		}
		if !strings.Contains(snippet, "workflow.approvals: all") {
			t.Errorf("%s agents-snippet must define workflow.approvals", lang)
		}
	}
}

// TestActivePromptsUseOnlyCurrentCommands guards the 2.0 skill surface: the
// active prompts may reference do/package/audit/grill/context skills, but never
// the removed 1.x phase commands. Legacy prompts are reference files and are
// intentionally excluded.
func TestActivePromptsUseOnlyCurrentCommands(t *testing.T) {
	active := []string{"do", "package", "audit", "grill", "repo-map", "module-context", "module-changes", "constitution", "glossary"}
	banned := regexp.MustCompile(`/spk-(spec|propose|plan|tasks|implement|verify|inspect|converge|challenge|scope|hotfix|diagnose|research|handoff|resume|recap|rollback)\b`)
	for _, name := range active {
		content, err := localizedFileContent("en", "templates/prompts/"+name+".md")
		if err != nil {
			t.Fatalf("en/%s: %v", name, err)
		}
		if match := banned.FindString(content); match != "" {
			t.Errorf("en/%s references removed phase command %s", name, match)
		}
	}
}
