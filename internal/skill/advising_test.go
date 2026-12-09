package skill_test

import (
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/skill"
)

func TestClaudeCodeIsToldToConsultTheAdvisorWhenUnsureOrTheProblemIsComplex(t *testing.T) {
	// scenario: A Claude Code session unsure of its own decision consults its advisor
	got := skill.ClaudeCode.Advising("which option to recommend.", "whether a decision earns an ADR.")

	for _, want := range []string{"## Consulting the advisor", "/advisor fable", "carry on without one", "your confidence in a decision of your own is low", "genuinely complex", "- which option to recommend.", "- whether a decision earns an ADR.", "never an answer you record as the person's"} {
		if !strings.Contains(got, want) {
			t.Errorf("Claude Code's advising does not say %q:\n%s", want, got)
		}
	}
}

func TestCodexIsToldNothingAboutAnAdvisor(t *testing.T) {
	// scenario: Codex has no advisor model to consult
	if got := skill.Codex.Advising("which option to recommend."); got != "" {
		t.Errorf("Codex is told about an advisor it does not have:\n%s", got)
	}
}
