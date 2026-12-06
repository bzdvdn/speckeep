package agents

import (
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"speckeep/src/internal/templates"
)

func expectedPathsForTarget(target string, commands []CommandDefinition) []string {
	base := targetSkillDirs[target]
	paths := []string{}
	for _, cmd := range commands {
		paths = append(paths, base+"/spk-"+cmd.Name+"/SKILL.md")
	}
	if flat, ok := targetFlatCommandDirs[target]; ok {
		for _, cmd := range commands {
			paths = append(paths, flat.dir+"/spk-"+cmd.Name+".md")
		}
	}
	if target == "gemini" {
		for _, cmd := range commands {
			paths = append(paths, ".gemini/commands/spk-"+cmd.Name+".toml")
		}
	}
	if target == "aider" {
		paths = append(paths, ".aider/CONVENTIONS.md")
	}
	sort.Strings(paths)
	return paths
}

func shellWrapperRefs(ext string) []string {
	names := []string{
		"run-speckeep",
		"inspect-spec",
		"check-constitution",
		"check-ready",
		"archive-feature",
		"trace",
		"verify-task-state",
		"list-open-tasks",
		"link-agents",
		"list-specs",
		"show-spec",
	}
	refs := make([]string, 0, len(names))
	for _, name := range names {
		refs = append(refs, name+ext)
	}
	return refs
}

func frontmatterName(content string) string {
	if !strings.HasPrefix(content, "---\n") {
		return ""
	}
	for _, line := range strings.Split(content, "\n")[1:] {
		if line == "---" {
			break
		}
		if strings.HasPrefix(line, "name:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "name:"))
		}
	}
	return ""
}

// TestAgentArtifactMatrix is the golden matrix: for every supported target
// crossed with both languages and both shells, the generated file set must
// match exactly, and the per-file invariants must hold. This is the guard
// against target drift introduced by the skills-first / flat-command /
// skills-only changes.
func TestAgentArtifactMatrix(t *testing.T) {
	commands := DefaultCommands("sh")

	legacy := map[string]struct{}{}
	legacyLists := [][]string{
		LegacyPrefixPaths(commands),
		LegacyCommandWrapperPaths(commands),
		LegacySkillPhasePaths(commands),
		LegacyOpenCodeCommandPaths(commands),
	}
	for _, list := range legacyLists {
		for _, p := range list {
			legacy[filepath.ToSlash(p)] = struct{}{}
		}
	}

	for _, target := range SupportedTargets() {
		for _, lang := range []string{"en", "ru"} {
			for _, shell := range []string{"sh", "powershell"} {
				name := target + "/" + lang + "/" + shell
				files, err := FilesForTarget(target, lang, shell)
				if err != nil {
					t.Fatalf("%s: FilesForTarget error: %v", name, err)
				}

				byPath := make(map[string]string, len(files))
				got := make([]string, 0, len(files))
				for _, f := range files {
					if _, dup := byPath[f.Path]; dup {
						t.Fatalf("%s: duplicate generated path %s", name, f.Path)
					}
					byPath[f.Path] = f.Content
					got = append(got, f.Path)
					if f.Content == "" {
						t.Fatalf("%s: empty content for %s", name, f.Path)
					}
					if _, bad := legacy[f.Path]; bad {
						t.Fatalf("%s: generated a legacy artifact %s", name, f.Path)
					}
					if strings.HasPrefix(f.Path, ".opencode/commands/") {
						t.Fatalf("%s: opencode must be skills-only, got %s", name, f.Path)
					}
					if shell == "powershell" {
						for _, stale := range shellWrapperRefs(".sh") {
							if strings.Contains(f.Content, stale) {
								t.Fatalf("%s: %s still references %s in a powershell project", name, f.Path, stale)
							}
						}
					} else {
						for _, stale := range shellWrapperRefs(".ps1") {
							if strings.Contains(f.Content, stale) {
								t.Fatalf("%s: %s still references %s in a sh project", name, f.Path, stale)
							}
						}
					}
				}
				sort.Strings(got)
				want := expectedPathsForTarget(target, commands)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s: generated paths mismatch\n got: %v\nwant: %v", name, got, want)
				}

				base := targetSkillDirs[target]
				for _, cmd := range commands {
					path := base + "/spk-" + cmd.Name + "/SKILL.md"
					content := byPath[path]
					if got := frontmatterName(content); got != "spk-"+cmd.Name {
						t.Fatalf("%s: %s name=%q, want spk-%s", name, path, got, cmd.Name)
					}
					advertised := strings.Contains(content, "check-ready")
					if advertised != hasReadyCheck(cmd.Name) {
						t.Fatalf("%s: %s readiness advertised=%v, hasCheck=%v", name, path, advertised, hasReadyCheck(cmd.Name))
					}
					if hasReadyCheck(cmd.Name) && !strings.Contains(content, checkReadyScript(shell)+" "+cmd.Name) {
						t.Fatalf("%s: %s must reference %s %s", name, path, checkReadyScript(shell), cmd.Name)
					}
				}

				if flat, ok := targetFlatCommandDirs[target]; ok {
					for _, cmd := range commands {
						path := flat.dir + "/spk-" + cmd.Name + ".md"
						content := byPath[path]
						if strings.HasPrefix(content, "---") {
							t.Fatalf("%s: flat command %s must not carry skill frontmatter", name, path)
						}
						if !strings.Contains(content, flat.invokePrefix+"spk-"+cmd.Name) {
							t.Fatalf("%s: flat command %s missing invocation", name, path)
						}
					}
				}
			}
		}
	}
}

// TestSkillFootprintBudgets keeps generated skills lean: the root sdd skill
// stays a router, and each phase skill may add only a small scaffolding on top
// of its inlined prompt body (frontmatter, readiness line, source pointer).
func TestSkillFootprintBudgets(t *testing.T) {
	const scaffoldingBudget = 700

	for _, lang := range []string{"en", "ru"} {
		files, err := FilesForTarget("claude", lang, "sh")
		if err != nil {
			t.Fatalf("%s: FilesForTarget returned error: %v", lang, err)
		}
		byPath := make(map[string]string, len(files))
		for _, f := range files {
			byPath[f.Path] = f.Content
		}

		for _, cmd := range DefaultCommands("sh") {
			path := ".claude/skills/spk-" + cmd.Name + "/SKILL.md"
			content := byPath[path]
			if content == "" {
				t.Fatalf("%s: phase skill %s missing", lang, path)
			}
			body, err := templates.PromptContent(lang, cmd.Name, "sh")
			if err != nil {
				t.Fatalf("%s: PromptContent(%s): %v", lang, cmd.Name, err)
			}
			if limit := len(body) + scaffoldingBudget; len(content) > limit {
				t.Errorf("%s %s is %d bytes, over budget %d (prompt %d + %d scaffolding)", lang, path, len(content), limit, len(body), scaffoldingBudget)
			}
		}
	}
}

// TestSurfaceHasNoRootRouter guards the 2.0 surface: there is no composite
// sdd router; do is the default entry and each skill is independent.
func TestSurfaceHasNoRootRouter(t *testing.T) {
	for _, lang := range []string{"en", "ru"} {
		files, err := FilesForTarget("claude", lang, "sh")
		if err != nil {
			t.Fatalf("%s: FilesForTarget returned error: %v", lang, err)
		}
		for _, f := range files {
			if strings.Contains(f.Path, "/sdd/") {
				t.Fatalf("%s: sdd router must not be generated, got %s", lang, f.Path)
			}
		}
	}
}

// TestSurfaceKeepsCoreAndContextSkills locks the 2.0 surface: do/package/audit
// are the flow, grill is pre-flight, and context/governance stay first-class.
func TestSurfaceKeepsCoreAndContextSkills(t *testing.T) {
	commands := DefaultCommands("sh")
	names := make(map[string]bool, len(commands))
	for _, cmd := range commands {
		names[cmd.Name] = true
	}
	for _, want := range []string{
		"do", "package", "audit", "grill",
		"repo-map", "module-context", "module-changes", "constitution", "glossary",
	} {
		if !names[want] {
			t.Errorf("2.0 surface is missing %q", want)
		}
	}
}

// TestDoMarkedAsDefaultEntry keeps the do command description aligned with the
// routing rule: agents pick the one-pass card for ordinary tasks.
func TestDoMarkedAsDefaultEntry(t *testing.T) {
	var do *CommandDefinition
	for i := range DefaultCommands("sh") {
		cmd := DefaultCommands("sh")[i]
		if cmd.Name == "do" {
			do = &cmd
			break
		}
	}
	if do == nil {
		t.Fatal("do command not found")
	}
	for _, want := range []string{"Default one-pass", "task card"} {
		if !strings.Contains(do.Description, want) {
			t.Errorf("do description %q missing %q", do.Description, want)
		}
	}

	files, err := FilesForTarget("claude", "en", "sh")
	if err != nil {
		t.Fatalf("FilesForTarget returned error: %v", err)
	}
	for _, f := range files {
		if f.Path == ".claude/skills/spk-do/SKILL.md" {
			if !strings.Contains(f.Content, "Default one-pass") {
				t.Errorf("generated spk-do skill must advertise the default entry in its frontmatter")
			}
			return
		}
	}
	t.Fatal("generated spk-do skill not found")
}
