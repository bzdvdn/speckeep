package agents

import (
	"strings"
	"testing"
)

func TestPhaseSkillLanguageIsAlwaysEnglish(t *testing.T) {
	en, err := FilesForTarget("claude", "en", "sh")
	if err != nil {
		t.Fatalf("en FilesForTarget: %v", err)
	}
	ru, err := FilesForTarget("claude", "ru", "sh")
	if err != nil {
		t.Fatalf("ru FilesForTarget: %v", err)
	}
	enByPath := map[string]string{}
	for _, file := range en {
		enByPath[file.Path] = file.Content
	}
	if len(ru) != len(en) {
		t.Fatalf("ru file count %d != en %d", len(ru), len(en))
	}
	for _, file := range ru {
		if enByPath[file.Path] != file.Content {
			t.Errorf("skill %s must be identical for ru and en agent language", file.Path)
		}
	}
}

func TestPhaseSkillUsesBriefGateAndInlinedPrompt(t *testing.T) {
	for _, lang := range []string{"en", "ru"} {
		files, err := FilesForTarget("claude", lang, "sh")
		if err != nil {
			t.Fatalf("%s: FilesForTarget: %v", lang, err)
		}
		byPath := map[string]string{}
		for _, file := range files {
			byPath[file.Path] = file.Content
		}
		for _, name := range []string{"do", "package"} {
			content := byPath[".claude/skills/spk-"+name+"/SKILL.md"]
			if content == "" {
				t.Fatalf("%s: missing skill %s", lang, name)
			}
			for _, want := range []string{"speckeep check <slug> --brief", ".speckeep/templates/prompts/"} {
				if !strings.Contains(content, want) {
					t.Errorf("%s spk-%s missing %q", lang, name, want)
				}
			}
			if strings.Contains(content, "Source:") || strings.Contains(content, "Источник:") {
				t.Errorf("%s spk-%s still uses a bare Source pointer", lang, name)
			}
		}
	}
}
