package skill_test

import (
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/skill"
)

func TestTheRuleToShowRatherThanTellNamesEveryMust(t *testing.T) {
	// scenario: A page shows what words would make a person picture
	rule := strings.ToLower(skill.ShowRatherThanTell)

	for _, required := range []struct {
		named  string
		stated []string
	}{
		{named: "the default", stated: []string{"show what words would make a person picture", "build a picture in their head"}},
		{named: "a UI shown as it is today beside each option", stated: []string{"what a person sees in a ui", "the ui as it is today beside a mockup of each option", "under the label its option carries", "screenshot of the running product"}},
		{named: "a UI that cannot be captured or does not exist", stated: []string{"label it drawn, not captured", "the screen does not exist yet, say so in its place"}},
		{named: "a diagram for a flow or an architecture", stated: []string{"a flow, an architecture, a sequence, a state machine", "carries a diagram", "mermaid loaded from cdn.jsdelivr.net"}},
		{named: "a table for options that differ in more than one way", stated: []string{"differ in more than one way carry a table", "one row per option", "markdown"}},
		{named: "a table or a chart for numbers", stated: []string{"numbers to compare", "a table or a chart"}},
		{named: "few words beside a picture", stated: []string{"at most three short sentences"}},
		{named: "looking at every illustration before serving", stated: []string{"open every illustration you wrote in a browser before you serve the page"}},
		{named: "no decoration", stated: []string{"draw nothing that only repeats the words", "a choice that is a name"}},
	} {
		t.Run(required.named, func(t *testing.T) {
			for _, stated := range required.stated {
				if !strings.Contains(rule, stated) {
					t.Errorf("the rule does not say %q, so a page can fall back to words where %s", stated, required.named)
				}
			}
		})
	}
}
