package skill_test

import (
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/skill"
)

func TestClaudeCodeIsToldToConsultTheAdvisorWhenUnsureOrTheProblemIsComplex(t *testing.T) {
	// scenario: A Claude Code session unsure of its own decision consults its advisor
	got := skill.ClaudeCode.Advising("which option to recommend.", "whether a decision earns an ADR.")

	for _, want := range []string{"## Consulting the advisor", "a fresh subagent on |fable|, not a fork", "the decision, options and files to read", "edit nothing", "Without |fable|, carry on", "your confidence in a decision of your own is low", "genuinely complex", "- which option to recommend.", "- whether a decision earns an ADR.", "never an answer you record as the person's"} {
		if !strings.Contains(got, want) {
			t.Errorf("Claude Code's advising does not say %q:\n%s", want, got)
		}
	}
}

func TestNoAdviceDependsOnTheAdvisorClaudeCodeTurnsOff(t *testing.T) {
	// scenario: Claude Code turns its own advisor off and a session can still ask for advice
	got := skill.ClaudeCode.Advising("which option to recommend.")

	for _, gone := range []string{"/advisor", "advisor model", "configured"} {
		if strings.Contains(got, gone) {
			t.Errorf("Claude Code's advising still leans on its built-in advisor, saying %q:\n%s", gone, got)
		}
	}
}

func TestCodexIsToldNothingAboutAnAdvisor(t *testing.T) {
	// scenario: Codex has no advisor model to consult
	if got := skill.Codex.Advising("which option to recommend."); got != "" {
		t.Errorf("Codex is told about an advisor it does not have:\n%s", got)
	}
}
