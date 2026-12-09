package skill_test

import (
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/design/skill"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
)

func TestTheDesignAndRefactorSkillsConsultTheAdvisorOnClaudeCodeOnly(t *testing.T) {
	// scenario: A design session unsure which option to recommend consults its advisor
	for _, rendering := range []struct {
		name    string
		of      func(skillkit.Host) string
		moments []string
	}{
		{name: "socrates-design", of: skill.Document, moments: []string{"which option to recommend on a card whose trade-off is close", "whether a decision meets all three ADR criteria"}},
		{name: "socrates-refactor", of: skill.RefactorDocument, moments: []string{"whether a candidate is a real deepening opportunity", "which candidate to recommend"}},
	} {
		claude := rendering.of(skillkit.ClaudeCode)
		for _, want := range append([]string{"## Consulting the advisor"}, rendering.moments...) {
			if !strings.Contains(claude, want) {
				t.Errorf("%s for Claude Code does not say %q", rendering.name, want)
			}
		}
		if strings.Contains(strings.ToLower(rendering.of(skillkit.Codex)), "advisor") {
			t.Errorf("%s for Codex names an advisor Codex does not have", rendering.name)
		}
	}
}
