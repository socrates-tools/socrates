package prompt

import (
	"strconv"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/review/findings"
	"github.com/socrates-tools/socrates/review/testquality"
)

func deliveredSection(t *testing.T, heading string) string {
	t.Helper()

	request := smallChange()
	request.Intent = "add a function"
	body, present := BodyOf(Sections(Build(request).Text), heading)
	if !present {
		t.Fatalf("the delivered prompt has no %q section", heading)
	}
	return body
}

func testQualityInstruction(t *testing.T) string {
	t.Helper()

	body := deliveredSection(t, TestQualityHeading)
	rule := strings.TrimSpace(testquality.Rule)
	if !strings.HasPrefix(body, rule) {
		t.Fatalf("the test-quality section does not open with the shared rule:\n%s", body)
	}
	instruction := strings.TrimSpace(strings.TrimPrefix(body, rule))
	if instruction == "" {
		t.Fatal("the test-quality section carries the rule and nothing telling the reviewer to act on it")
	}
	return instruction
}

func TestTheReviewerIsToldToReportWhatTheRuleForbids(t *testing.T) {
	instruction := testQualityInstruction(t)

	for _, required := range []string{"Report every test this change adds", "implementation source"} {
		if !strings.Contains(instruction, required) {
			t.Errorf("the instruction beside the test-quality rule does not carry %q:\n%s", required, instruction)
		}
	}
}

func TestTheReportingDutyIsBoundedToTheChange(t *testing.T) {
	instruction := testQualityInstruction(t)

	for _, required := range []string{"already in the repository", "where this change touches it", "repository-wide cleanup"} {
		if !strings.Contains(instruction, required) {
			t.Errorf("the instruction beside the test-quality rule does not carry %q:\n%s", required, instruction)
		}
	}
}

func intentObligation(t *testing.T) string {
	t.Helper()
	return deliveredSection(t, IntentHeading)
}

func actionNeedingAPerson(t *testing.T) findings.Action {
	t.Helper()

	var asking []findings.Action
	for _, action := range findings.Actions() {
		document := findings.Document{Findings: []findings.Finding{{Action: action}}}
		if document.NeedsAPerson() {
			asking = append(asking, action)
		}
	}
	if len(asking) != 1 {
		t.Fatalf("the classifier reads %v as needing a person, and the obligation names one action", asking)
	}
	return asking[0]
}

func TestAContradictionIsReportedAndLeftToAPerson(t *testing.T) {
	obligation := intentObligation(t)

	for _, required := range []string{
		"omits a behaviour the intent names",
		"carries a behaviour the intent rules out",
		"naming the part of the intent it contradicts and the code that contradicts it",
		"not the author's to settle alone",
	} {
		if !strings.Contains(obligation, required) {
			t.Errorf("the intent section does not carry %q:\n%s", required, obligation)
		}
	}

	asking := actionNeedingAPerson(t)
	if !strings.Contains(obligation, string(asking)) {
		t.Errorf("the obligation does not ask for %q, which is the action the classifier reads as needing a person:\n%s", asking, obligation)
	}
}

func TestAnOtherwiseCleanChangeIsNotAnExemption(t *testing.T) {
	obligation := intentObligation(t)

	if !strings.Contains(obligation, "even where nothing else about the change is wrong") {
		t.Errorf("the obligation does not say a contradiction is reported from an otherwise clean change:\n%s", obligation)
	}
}

func TestAnUnstatedThingIsNotAContradiction(t *testing.T) {
	obligation := intentObligation(t)

	for _, required := range []string{"What the intent does not mention is not something it ruled out", "not a contradiction"} {
		if !strings.Contains(obligation, required) {
			t.Errorf("the obligation does not carry %q:\n%s", required, obligation)
		}
	}
}

func deliveredReviewingRules(t *testing.T) []string {
	t.Helper()
	return strings.Split(deliveredSection(t, ReviewingHeading), "\n\n")
}

func durableFixRule(t *testing.T) string {
	t.Helper()

	for _, rule := range deliveredReviewingRules(t) {
		if strings.Contains(rule, "fixes a bug") {
			return rule
		}
	}
	t.Fatal("the reviewing section says nothing about a change that fixes a bug")
	return ""
}

func TestTheReviewerIsAskedWhichClaimTheFixMakes(t *testing.T) {
	rule := durableFixRule(t)

	for _, required := range []string{"durable fix", "containment the author stated as a containment"} {
		if !strings.Contains(rule, required) {
			t.Errorf("the reviewing rule about a bug fix does not carry %q:\n%s", required, rule)
		}
	}
}

func TestADurableFixIsTracedPastTheSymptom(t *testing.T) {
	rule := durableFixRule(t)

	for _, required := range []string{"failing sequence", "invariant", "sibling paths", "shared state", "still reachable"} {
		if !strings.Contains(rule, required) {
			t.Errorf("the reviewing rule about a bug fix does not carry %q:\n%s", required, rule)
		}
	}
}

func TestTheEvidenceBarIsTheOneTheRestOfThePromptSets(t *testing.T) {
	rule := durableFixRule(t)

	for _, required := range []string{"the source shows", "not a defect for being a containment"} {
		if !strings.Contains(rule, required) {
			t.Errorf("the reviewing rule about a bug fix does not carry %q:\n%s", required, rule)
		}
	}
}

func TestTheClampIsReadFirst(t *testing.T) {
	// scenario: Every rule reaches the reviewer
	rules := deliveredReviewingRules(t)

	const clamp = "Do not infer a systemic flaw from code shape, duplication or architectural preference alone. Report a design problem only where you can name a concrete reachable path, a violated invariant, or an immediately competing owner of the same meaning."
	clamped, durable := -1, -1
	for position, rule := range rules {
		if strings.Contains(rule, clamp) {
			clamped = position
		}
		if strings.Contains(rule, "still reachable") {
			durable = position
		}
	}

	if clamped < 0 {
		t.Fatalf("the anti-astronaut clamp no longer reaches the reviewer:\n%s", strings.Join(rules, "\n\n"))
	}
	if durable >= 0 && clamped > durable {
		t.Errorf("the clamp is delivered after the rule that asks about sibling paths, and it is there to be read first:\n%s", strings.Join(rules, "\n\n"))
	}
}

func TestAPromptWithNoGuidanceCarriesNoFramingSentence(t *testing.T) {
	delivered := Build(smallChange()).Text

	if strings.Contains(delivered, "It adds to the rules above and withdraws none of them") {
		t.Errorf("a prompt with no guidance carries the framing sentence of the guidance section:\n%s", delivered)
	}
}

func TestTheSectionSaysWhatTheGuidanceCannotDo(t *testing.T) {
	// scenario: The section is framed as the project's, not as socrates'
	request := smallChange()
	request.Guidance = "Comments are not written in this repository, so a missing one is not a finding.\n"

	stated, present := BodyOf(Sections(Build(request).Text), GuidanceHeading)
	if !present {
		t.Fatalf("the delivered prompt has no %q section", GuidanceHeading)
	}
	for _, required := range []string{
		"The project wrote it, not socrates",
		"nobody has checked it against the code",
		"It adds to the rules above and withdraws none of them",
		"does not decide a finding's severity",
		"does not decide a finding's action",
		"does not decide whether a finding is reported",
	} {
		if !strings.Contains(stated, required) {
			t.Errorf("the guidance section does not state %q:\n%s", required, stated)
		}
	}
}

func TestAGeneratedChangeKeepsTheWholePromptUnderTheDefaultCeiling(t *testing.T) {
	var generated strings.Builder
	for line := range 6000 {
		generated.WriteString("+var Generated" + strconv.Itoa(line) + " = \"a line nobody wrote by hand\"\n")
	}
	request := smallChange()
	request.Ceiling = DefaultCeiling
	request.Diff = generated.String()
	if len(request.Diff) <= DefaultCeiling {
		t.Fatalf("the generated change is %d bytes, which is under the %d byte ceiling", len(request.Diff), DefaultCeiling)
	}

	delivered := Build(request)

	if delivered.Diff != Read {
		t.Errorf("the diff is delivered as %q, want %q", delivered.Diff, Read)
	}
	if strings.Contains(delivered.Text, "var Generated5999") {
		t.Error("the delivered prompt carries a diff that is over the ceiling")
	}
	if len(delivered.Text) > DefaultCeiling {
		t.Errorf("the delivered prompt is %d bytes, over the %d byte ceiling it was meant to respect", len(delivered.Text), DefaultCeiling)
	}
}
