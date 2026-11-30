package skill_test

import (
	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/review/skill"
)

func TestEveryRenderingTellsTheSessionToShowRatherThanTellOnceBesideTheIllustration(t *testing.T) {
	// scenario: A finding about a screen shows it rather than describing it
	rule := strings.ReplaceAll(skillkit.ShowRatherThanTell, skillkit.InlineCodeMarker, skillkit.CodeMarker)

	for _, host := range skillkit.Hosts() {
		for name, document := range map[string]string{
			"review":   skill.Document(host),
			"handover": skill.HandoverDocument(host),
		} {
			if counted := strings.Count(document, rule); counted != 1 {
				t.Errorf("the %s rendering of the %s skill states the rule to show rather than tell %d times, want once", host.Flag, name, counted)
			}

			mechanism := strings.Index(document, "A decision may also carry one illustration")
			ruled := strings.Index(document, rule)
			rest := strings.Index(document, "Give every finding in the round a card of its own.")
			if mechanism < 0 || ruled < mechanism || rest < ruled {
				t.Errorf("the %s rendering of the %s skill does not state the rule between the illustration and the cards, so a session reads how to draw apart from when it must", host.Flag, name)
			}

			for _, retired := range []string{"Draw a diagram only where", "not otherwise", "show them it rather than describing it"} {
				if strings.Contains(document, retired) {
					t.Errorf("the %s rendering of the %s skill still says %q, which tells a session to describe what it could show", host.Flag, name, retired)
				}
			}
		}
	}
}

func TestTheBarPointsAtTheRuleRatherThanRestatingIt(t *testing.T) {
	var pointing []string
	for line := range strings.SplitSeq(skill.PageBar, "\n") {
		if strings.Contains(line, "Show what words would make a person picture") {
			pointing = append(pointing, line)
		}
	}
	if len(pointing) != 1 || !strings.Contains(pointing[0], "by the rule") {
		t.Errorf("the bar carries %d lines pointing at the rule to show rather than tell, want one: %v", len(pointing), pointing)
	}
	if strings.Contains(strings.ToLower(skill.PageBar), "diagram") {
		t.Error("the bar says something of its own about diagrams, and two statements of when to draw drift")
	}
}

func TestTheSkillNamesTheIllustrationAsAnHTMLFileDrawnInASandboxedFrame(t *testing.T) {
	// scenario: Both skills stop teaching the fragment
	document := skill.Document(skillkit.ClaudeCode)
	page := strings.ToLower(sectionOf(t, document, pageHeading))

	for _, said := range []string{
		"a decision may also carry one illustration",
		"beside the evidence rather than inside it",
		`"illustration": {"path": "q3.html"}`,
		"an illustration is an html file you write and name by path",
		"drawn in a sandboxed frame",
	} {
		if !strings.Contains(page, strings.ToLower(said)) {
			t.Errorf("the page section does not say %q, so nothing says how an illustration reaches the page:\n%s", said, page)
		}
	}

	for _, retired := range []string{"fragment", "markup", "allowlist", `"stylesheet"`} {
		if strings.Contains(strings.ToLower(document), retired) {
			t.Errorf("the skill still mentions %q, and an illustration is an HTML file named by path", retired)
		}
	}
}

func TestTheSkillTeachesWhatAnIllustrationBringsAndWhatIsRefused(t *testing.T) {
	// scenario: Both skills teach the drawn illustration
	page := strings.ToLower(sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading))

	for _, said := range []string{
		"write the files it references beside it",
		"16 mib at most in all",
		"html, css, javascript, json, svg, png, jpeg, webp, gif, woff or woff2",
		"a reference outside the file's folder, a missing file, a type not served or a total over the cap refuses the document, naming the decision and the file",
		"cdnjs.cloudflare.com, cdn.jsdelivr.net and unpkg.com",
		"sends nothing anywhere",
		"/assets/tokens.css",
		"the frame grows to its drawing and can be expanded to fill the window",
	} {
		if !strings.Contains(page, said) {
			t.Errorf("the page section does not say %q, so a drawing could be written that agora refuses or cannot show:\n%s", said, page)
		}
	}
}

func TestAFindingAboutAScreenShowsTheBaseTheChangeAndEachFix(t *testing.T) {
	// scenario: A UI finding is drawn as the base beside the change and each fix
	page := strings.ToLower(sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading))

	for _, said := range []string{
		"for a finding about a screen, the ui as it is today is the base of the change",
		"what the change draws and a mockup of each fix the finding offers",
		"save the screenshots beside the html file",
		"socrates review captures nothing itself",
	} {
		if !strings.Contains(page, said) {
			t.Errorf("the page section does not say %q, so a finding about a screen is described instead of shown:\n%s", said, page)
		}
	}
}

func TestThePageSendsNothingBeyondThisMachineAndNoLongerSaysItReachesNowhere(t *testing.T) {
	// scenario: The network promise is restated everywhere it was stated
	for name, document := range map[string]string{
		"review":   skill.Document(skillkit.ClaudeCode),
		"handover": skill.HandoverDocument(skillkit.ClaudeCode),
	} {
		if !strings.Contains(document, "The page is served on this machine and sends nothing beyond it.") {
			t.Errorf("the %s skill does not promise that the page sends nothing beyond this machine", name)
		}
		if strings.Contains(document, "reaches nowhere") {
			t.Errorf("the %s skill still says the page reaches nowhere beyond this machine, and a drawing may load from three CDNs", name)
		}
	}
}
