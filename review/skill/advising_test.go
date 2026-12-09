package skill_test

import (
	"strings"
	"testing"

	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/review/skill"
)

func TestBothReviewSkillsConsultTheAdvisorOnClaudeCodeOnly(t *testing.T) {
	// scenario: A review session unsure whether a finding is wrong consults its advisor
	for _, rendering := range []struct {
		name    string
		of      func(skillkit.Host) string
		moments []string
	}{
		{name: "socrates-review", of: skill.Document, moments: []string{"whether a finding is wrong enough to reject", "whether a fix addresses the cause"}},
		{name: "socrates-review-handover", of: skill.HandoverDocument, moments: []string{"whether a finding is worth raising"}},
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
