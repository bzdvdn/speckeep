package cli

import (
	"testing"

	"speckeep/src/internal/workflow"
)

// TestPromptsNextCommandsMatchStateMachine guards the 2.0 contract between the
// CLI state machine and the active skills. Legacy phase prompts are reference
// files and are intentionally excluded.
func TestPromptsNextCommandsMatchStateMachine(t *testing.T) {
	cases := []struct {
		name  string
		state workflow.FeatureState
		want  string
	}{
		{name: "do", state: workflow.FeatureState{ReadyFor: "do", Slug: "<slug>"}, want: "/spk-do <slug>"},
		{name: "inspect", state: workflow.FeatureState{ReadyFor: "inspect", Slug: "<slug>"}, want: "/spk-audit intent <slug>"},
		{name: "tasks", state: workflow.FeatureState{ReadyFor: "tasks", Slug: "<slug>"}, want: "/spk-package <slug>"},
		{name: "package implement", state: workflow.FeatureState{ReadyFor: "implement", SpecExists: true, Slug: "<slug>"}, want: "/spk-package <slug>"},
		{name: "card implement", state: workflow.FeatureState{ReadyFor: "implement", CardExists: true, Slug: "<slug>"}, want: "/spk-do <slug>"},
		{name: "verify", state: workflow.FeatureState{ReadyFor: "verify", Slug: "<slug>"}, want: "/spk-audit evidence <slug>"},
		{name: "archive", state: workflow.FeatureState{ReadyFor: "archive", Slug: "<slug>"}, want: "speckeep archive <slug> ."},
	}

	for _, tc := range cases {
		if got := nextCommand(tc.state); got != tc.want {
			t.Errorf("%s: nextCommand = %q, want %q", tc.name, got, tc.want)
		}
	}
}
