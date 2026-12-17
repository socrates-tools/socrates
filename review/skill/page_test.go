package skill_test

import (
	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/review/skill"
)

const (
	pageHeading      = "## Serving the page"
	cleanHeading     = "### clean"
	failedHeading    = "### failed"
	escalatedHeading = "### escalated"
	parkedHeading    = "### awaiting-response"
	cancelledHeading = "### cancelled"
	waitingStep      = "poll " + inlineCode + "socrates review status"
)

var branchesThatHaveAResult = []string{cleanHeading, escalatedHeading, parkedHeading}

var branchesThatHaveNone = []string{failedHeading, cancelledHeading}

func TestTheBarIsStatedOnceAndRenderedFromThere(t *testing.T) {
	document := skill.Document(skillkit.ClaudeCode)

	if !strings.Contains(document, skill.PageBar) {
		t.Fatalf("the skill does not render the bar its source states:\n%s", skill.PageBar)
	}
	for line := range strings.SplitSeq(skill.PageBar, "\n") {
		stated := strings.TrimSpace(line)
		if stated == "" {
			continue
		}
		if counted := strings.Count(document, stated); counted != 1 {
			t.Errorf("the skill states %q %d times, and two copies of a bar drift", stated, counted)
		}
	}
}

func TestTheBarNamesEachWayThePageFailsAPerson(t *testing.T) {
	bar := strings.ToLower(skill.PageBar)

	for _, required := range []struct {
		named  string
		stated []string
	}{
		{named: "getting to the point", stated: []string{"get to the point", "length is not thoroughness"}},
		{named: "plain english about impact", stated: []string{"plain english", "what the finding means for the change"}},
		{named: "an option said in the words of the thing being built", stated: []string{"what each option gets the person", "words of the thing being built", "without opening the code"}},
		{named: "saying which option you would take, and marking one and no other", stated: []string{"which option you would take", "marking that option and no other"}},
		{named: "an example where a finding is purely technical", stated: []string{"purely technical", "example"}},
		{named: "showing what words would make a person picture", stated: []string{"show, don't tell", "by the rule"}},
		{named: "restraint about tokens", stated: []string{"spend tokens"}},
		{named: "a preamble of one short sentence or none", stated: []string{"preamble", "one sentence", "200 characters", "or nothing"}},
	} {
		t.Run(required.named, func(t *testing.T) {
			for _, stated := range required.stated {
				if !strings.Contains(bar, stated) {
					t.Errorf("the bar does not say %q, and that is how a page fails a person by %s", stated, required.named)
				}
			}
		})
	}
}

func TestTheBarIsStatedBeforeTheBranchesThatReferToIt(t *testing.T) {
	document := skill.Document(skillkit.ClaudeCode)

	bar := strings.Index(document, skill.PageBar)
	if bar < 0 {
		t.Fatal("the skill does not state the bar at all")
	}
	for _, branch := range branchesThatHaveAResult {
		at := strings.Index(document, branch)
		if at < 0 {
			t.Fatalf("the skill has no %s branch", branch)
		}
		if bar > at {
			t.Errorf("the bar is stated after %s, so the branch sends a session to make a page it has not been told how to make", branch)
		}
	}

	for _, branch := range branchesThatHaveAResult {
		if strings.Contains(sectionOf(t, document, branch), "Length is not thoroughness") {
			t.Errorf("%s restates the bar, and the copy in front of the session is the one that gets softened", branch)
		}
	}
}

func TestEveryBranchThatHasAResultSaysToServeThePage(t *testing.T) {
	document := skill.Document(skillkit.ClaudeCode)

	for _, branch := range branchesThatHaveAResult {
		section := strings.ToLower(sectionOf(t, document, branch))
		if !strings.Contains(section, "page") {
			t.Errorf("%s says nothing about a page, and every round that reached a result is handed over as one:\n%s", branch, section)
		}
		for _, said := range []string{"socrates agora serve", "address"} {
			if !strings.Contains(section, said) {
				t.Errorf("%s does not say %q, so the page it drafts is never put in front of anybody:\n%s", branch, said, section)
			}
		}
	}

	for _, branch := range branchesThatHaveNone {
		section := strings.ToLower(sectionOf(t, document, branch))
		if strings.Contains(section, "page") {
			t.Errorf("%s names a page, and no review completed there, so the page would hold the one line socrates already printed:\n%s", branch, section)
		}
	}

	t.Run("The clean branch drafts inline", func(t *testing.T) {
		clean := strings.ToLower(sectionOf(t, document, cleanHeading))
		for _, said := range []string{"draft it here, in this session", "nothing follows a run that is over"} {
			if !strings.Contains(clean, said) {
				t.Errorf("the clean branch does not say %q, so nothing says why the drafting is not delegated:\n%s", said, clean)
			}
		}
		if strings.Contains(clean, "delegate") {
			t.Errorf("the clean branch delegates, and a fresh subagent costs its own start-up where nothing follows:\n%s", clean)
		}
	})

	t.Run("The escalated branch drafts inline", func(t *testing.T) {
		escalated := strings.ToLower(sectionOf(t, document, escalatedHeading))
		for _, said := range []string{"draft it here, in this session", "for the same reason", "nothing follows an escalated run"} {
			if !strings.Contains(escalated, said) {
				t.Errorf("the escalated branch does not say %q, so nothing says why the drafting is not delegated:\n%s", said, escalated)
			}
		}
		if strings.Contains(escalated, "delegate") {
			t.Errorf("the escalated branch delegates, and a fresh subagent costs its own start-up where nothing follows:\n%s", escalated)
		}
	})

	t.Run("The parked branch delegates", func(t *testing.T) {
		parked := strings.ToLower(sectionOf(t, document, parkedHeading))
		for _, said := range []string{
			"delegate",
			"subagent",
			"whichever of the two it holds",
			"read again on every turn that follows",
			"what costs you is the finding prose rather than who answers it",
			"socrates review findings --json",
			"the document and a sentence",
		} {
			if !strings.Contains(parked, said) {
				t.Errorf("the parked branch does not say %q, so the drafting lands in the context that is about to patch:\n%s", said, parked)
			}
		}
	})

	t.Run("The driving session owns the surface", func(t *testing.T) {
		parked := strings.ToLower(sectionOf(t, document, parkedHeading))
		for _, said := range []string{"serve that document yourself", "socrates agora poll", "would exit owning the surface"} {
			if !strings.Contains(parked, said) {
				t.Errorf("the parked branch does not say %q, so the delegate is left owning a surface it is about to exit:\n%s", said, parked)
			}
		}
	})
}

func TestTheSkillSaysWhichBranchesWait(t *testing.T) {
	document := skill.Document(skillkit.ClaudeCode)
	page := strings.ToLower(sectionOf(t, document, pageHeading))

	for _, said := range []string{
		`prints a line beginning "awaits a person"`,
		"where that line is present, wait for the person",
		"where it is absent, hand over the address and get on with the work",
	} {
		if !strings.Contains(page, said) {
			t.Errorf("the page section does not say %q, so a session waits on every page or on none:\n%s", said, page)
		}
	}

	if parked := sectionOf(t, document, parkedHeading); !strings.Contains(parked, "socrates agora poll") {
		t.Errorf("the parked branch does not say to wait on the page when findings await a person:\n%s", parked)
	}
	if clean := strings.ToLower(sectionOf(t, document, cleanHeading)); strings.Contains(clean, "socrates agora poll") {
		t.Errorf("the clean branch waits on the page, and it stops a session for an answer nobody was asked for:\n%s", clean)
	}
}

func TestEscalatedPagesShowFindingsWithoutResponseControls(t *testing.T) {
	for _, document := range []string{skill.Document(skillkit.ClaudeCode), skill.HandoverDocument(skillkit.ClaudeCode)} {
		escalated := sectionOf(t, document, escalatedHeading)
		for _, instruction := range []string{"Show each finding and its classification", "Omit decision controls and response commands", "socrates agora serve", "socrates agora end --session"} {
			if !strings.Contains(escalated, instruction) {
				t.Errorf("the escalated branch omits %q:\n%s", instruction, escalated)
			}
		}
		if strings.Contains(escalated, "socrates agora poll") {
			t.Errorf("the escalated branch waits on a closed run:\n%s", escalated)
		}
	}
}

func TestTheSessionDoesNotDecideTheConditionItself(t *testing.T) {
	page := sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading)

	if !strings.Contains(page, "awaits a person") {
		t.Error("the skill does not name the line socrates prints, so a session has to decide for itself which rounds wait on a person")
	}
	for _, invented := range []string{"unanswered", "escalated", "awaiting-response", "count of"} {
		if strings.Contains(strings.ToLower(page), invented) {
			t.Errorf("the page section names %q, which is a condition of its own over what socrates already decided:\n%s", invented, page)
		}
	}
}

func TestARoundTheAuthorAnswersAloneGetsAPageNobodyWaitsOn(t *testing.T) {
	parked := sectionOf(t, skill.Document(skillkit.ClaudeCode), parkedHeading)

	for _, said := range []string{
		"Hand the round over as a page whichever of the two it holds",
		"where it says nothing, get on with the patching and leave the page for them",
	} {
		if !strings.Contains(parked, said) {
			t.Errorf("the parked branch does not say %q, so a round the author answers alone reaches nobody or stops the loop:\n%s", said, parked)
		}
	}
	for _, said := range []string{"socrates review respond", "socrates review continue"} {
		if !strings.Contains(parked, said) {
			t.Errorf("the parked branch no longer says %q", said)
		}
	}
}

func TestARoundWithNothingToAnswerIsStillARoundInFull(t *testing.T) {
	page := sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading)

	for _, said := range []string{
		"every finding is still a card, none carries an option",
		"nobody waits on the page",
		"Such a page states what was found and what was done about it",
	} {
		if !strings.Contains(page, said) {
			t.Errorf("the page section does not say %q, so a round with nothing to answer is handed over as less than the round:\n%s", said, page)
		}
	}
	for _, withdrawn := range []string{
		"the document holds no decision at all",
		"a short list",
	} {
		if strings.Contains(page, withdrawn) {
			t.Errorf("the page section still says %q, and every finding in the round is a card:\n%s", withdrawn, page)
		}
	}
}

func TestThePageIsNotInThePollingLoop(t *testing.T) {
	document := skill.Document(skillkit.ClaudeCode)

	step := stepOf(t, document, waitingStep)
	if strings.Contains(strings.ToLower(step), "page") {
		t.Errorf("the step a session runs in a loop names a page, and a page is made once after the run has stopped moving:\n%s", step)
	}
	if counted := strings.Count(document, "socrates review watch"); counted != 1 {
		t.Errorf("the skill names socrates review watch %d times, want once", counted)
	}
}

func TestAControlCarriesItsCommandAndShowsItToNobody(t *testing.T) {
	page := strings.ToLower(sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading))

	for _, said := range []string{
		"carries the command it becomes",
		"nothing is recorded until you run it here",
		"shows that command to nobody",
		"offer no option whose command you cannot name",
	} {
		if !strings.Contains(page, said) {
			t.Errorf("the page section does not say %q, so a control can take a decision whose destination nobody can see:\n%s", said, page)
		}
	}
	if strings.Contains(page, "names the command it becomes") {
		t.Errorf("the page section still says a control names the command it becomes, and the person reading it is not at a prompt:\n%s", page)
	}
}

func TestTheSkillSaysHowAnAnswerReachesTheRun(t *testing.T) {
	page := strings.ToLower(sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading))

	for _, said := range []string{"the person answers on the page", "socrates agora poll", "socrates review respond", "their own words"} {
		if !strings.Contains(page, said) {
			t.Errorf("the page section does not say %q, so an answer given on the page reaches no run:\n%s", said, page)
		}
	}
	if !strings.Contains(page, "do not ask them here for a decision they have already made there") {
		t.Errorf("the page section does not forbid asking the person to say again here what they answered there:\n%s", page)
	}
}

func TestAPageIsServedLocallyAndPublishedNowhere(t *testing.T) {
	page := strings.ToLower(sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading))

	if !strings.Contains(page, "socrates agora serve") {
		t.Errorf("the page section names no local surface to serve the page with:\n%s", page)
	}
	for _, elsewhere := range []string{"artifact", "upload", "publish", "host", "link", "claude.ai", "https://"} {
		if strings.Contains(page, elsewhere) {
			t.Errorf("the page section names %q, and a document quoting the code it was written about leaves this machine for nowhere:\n%s", elsewhere, page)
		}
	}
}

func TestADecisionIsStillThePersonsToMake(t *testing.T) {
	document := skill.Document(skillkit.ClaudeCode)
	parked := sectionOf(t, document, parkedHeading)

	if !strings.Contains(parked, "You do not answer such a finding on your own behalf.") {
		t.Errorf("the branch holding a finding a person answers does not say the session answers none of them itself:\n%s", parked)
	}

	page := strings.ToLower(sectionOf(t, document, pageHeading))
	for _, permitted := range []string{"answer it yourself", "decide it yourself", "on their behalf"} {
		if strings.Contains(page, permitted) {
			t.Errorf("the page section says %q, and a decision arriving through a surface is no more the session's than one arriving here:\n%s", permitted, page)
		}
	}
}

func TestTheSkillSaysThePageAndTheTerminalUseTheSameIdentifiers(t *testing.T) {
	page := strings.ToLower(sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading))

	for _, said := range []string{"identifier", "severity", "audience", "f3", "socrates review findings --json"} {
		if !strings.Contains(page, said) {
			t.Errorf("the page section does not say %q, so a person naming a finding leaves the session guessing which one", said)
		}
	}
}

func TestThePageSaysWhatChoosingAnOptionMeansForTheChange(t *testing.T) {
	page := strings.ToLower(sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading))

	for _, said := range []string{
		"name each decision from its identifier",
		"never title it yourself",
		"what choosing each option means for the change",
		"nothing about what you will type",
	} {
		if !strings.Contains(page, said) {
			t.Errorf("the page section does not say %q, so the person is handed the reviewer's filing system and the session's typing:\n%s", said, page)
		}
	}
}

const recommendingLine = "Say which option you would take, if any, by marking that option and no other."

func TestTheSkillNamesTheMarkWhereItNamesTheDocument(t *testing.T) {
	page := sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading)

	shape, _, found := strings.Cut(page, "The person answers on the page")
	if !found {
		t.Fatalf("the page section no longer shows the shape of a document before saying how it is answered:\n%s", page)
	}
	if !strings.Contains(shape, `"recommended": true`) {
		t.Errorf("the shape a session copies carries no marked option, so nothing it copies recommends anything:\n%s", shape)
	}
}

func TestTheSkillSaysOneOptionCarriesIt(t *testing.T) {
	page := strings.ToLower(sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading))

	for _, said := range []string{"at most one", "refused before anything is served"} {
		if !strings.Contains(page, said) {
			t.Errorf("the page section does not say %q, so a session may mark two options and learn that only from a failure:\n%s", said, page)
		}
	}
}

func TestTheSkillSaysTheMarkedOptionArrivesSelected(t *testing.T) {
	page := strings.ToLower(sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading))

	for _, said := range []string{"reads that option first", "in words", "arrives selected", "taking none of them"} {
		if !strings.Contains(page, said) {
			t.Errorf("the page section does not say %q, so what marking an option does is left to be guessed:\n%s", said, page)
		}
	}
}

func TestWhenToRecommendIsStatedOnce(t *testing.T) {
	document := skill.Document(skillkit.ClaudeCode)

	if counted := strings.Count(document, recommendingLine); counted != 1 {
		t.Fatalf("the skill states %q %d times, want once, and the bar is where it belongs", recommendingLine, counted)
	}

	beside := strings.Replace(sectionOf(t, document, pageHeading), skill.PageBar, "", 1)
	for _, judged := range []string{
		"which option you would take",
		"looks equally likely",
		"where you would take one",
	} {
		if strings.Contains(beside, judged) {
			t.Errorf("the page section says %q beside the bar, and the judgement about when to recommend is the bar's:\n%s", judged, beside)
		}
	}
}

func TestEveryFindingInTheRoundIsACard(t *testing.T) {
	page := strings.ToLower(sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading))

	for _, said := range []string{
		"give every finding in the round a card of its own",
		"shorten none, reduce none to a list, omit none",
		"the person signs off on the whole round",
		"signs off on the whole round, not on what survived triage",
	} {
		if !strings.Contains(page, said) {
			t.Errorf("the page section does not say %q, so a finding the person never sees in full is a line somebody else wrote:\n%s", said, page)
		}
	}
	for _, owned := range []string{
		"rather than prose you write",
		"every entry of it, whether or not a decision cites that entry",
		"retype none of them",
	} {
		if strings.Contains(page, owned) {
			t.Errorf("the page section restates %q, and the surface owns how the source reaches the page:\n%s", owned, page)
		}
	}
}

func TestAResolvedFindingIsStatedRatherThanAsked(t *testing.T) {
	page := strings.ToLower(sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading))

	for _, said := range []string{
		"a finding you have already resolved on a card that states something rather than one that asks anything",
		"what the finding was and what resolved it",
		"carries the diff where the diff is what makes the resolution clear",
		"carries no options",
	} {
		if !strings.Contains(page, said) {
			t.Errorf("the page section does not say %q, so a finding already put right reads as one still owed an answer:\n%s", said, page)
		}
	}
}

func TestEvidenceIsAListAndAFindingShowingCodeAndAPatchPassesTwoBlocks(t *testing.T) {
	for name, document := range map[string]string{
		"review":   skill.Document(skillkit.ClaudeCode),
		"handover": skill.HandoverDocument(skillkit.ClaudeCode),
	} {
		page := strings.ToLower(sectionOf(t, document, pageHeading))

		for _, said := range []string{
			`"evidence": [{"language": "python", "code": "..."}, {"patch": "..."}]`,
			`"evidence": [{"patch": "..."}]`,
			"a finding showing code and a patch passes two blocks",
		} {
			if !strings.Contains(page, said) {
				t.Errorf("the %s skill does not say %q, so a reviewer writes evidence as an object agora refuses:\n%s", name, said, page)
			}
		}
		if strings.Contains(page, `"evidence": {`) {
			t.Errorf("the %s skill still writes evidence as an object", name)
		}
	}
}

func TestTheReasonForOfferingNoOptionsIsGiven(t *testing.T) {
	page := strings.ToLower(sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading))

	for _, said := range []string{
		"a control that changes nothing reads as a question the person still has to answer",
		"something is still expected of them",
		"carries no options and states no mode",
		"still carries the field a person writes in",
	} {
		if !strings.Contains(page, said) {
			t.Errorf("the page section does not say %q, so the rule about a settled card is one a session can talk itself out of:\n%s", said, page)
		}
	}
}

func TestForegroundingSurvivesWithoutDemotingAnything(t *testing.T) {
	page := strings.ToLower(sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading))

	for _, said := range []string{
		"the order the cards arrive in and the absence of controls",
		"most severe first and informational last",
		"the first card they meet",
		"shorten none, reduce none to a list, omit none",
	} {
		if !strings.Contains(page, said) {
			t.Errorf("the page section does not say %q, so foregrounding is bought by demoting a finding:\n%s", said, page)
		}
	}
}

func sectionOf(t *testing.T, document, heading string) string {
	t.Helper()

	_, after, found := strings.Cut(document, heading)
	if !found {
		t.Fatalf("the skill has no %s section", heading)
	}

	depth := strings.Count(strings.Fields(heading)[0], "#")
	for line := range strings.SplitSeq(after, "\n") {
		if !strings.HasPrefix(line, "#") {
			continue
		}
		if strings.Count(strings.Fields(line)[0], "#") > depth {
			continue
		}
		if next := strings.Index(after, "\n"+line); next >= 0 {
			return after[:next]
		}
	}
	return after
}

func stepOf(t *testing.T, document, named string) string {
	t.Helper()

	at := strings.Index(document, named)
	if at < 0 {
		t.Fatalf("the skill has no step naming %q", named)
	}

	start := strings.LastIndex(document[:at], "\n3.")
	if start < 0 {
		t.Fatalf("the step naming %q is not numbered", named)
	}
	end := strings.Index(document[start+1:], "\n4.")
	if end < 0 {
		t.Fatalf("the step naming %q does not end", named)
	}
	return document[start : start+1+end]
}

func TestTheSkillSaysToCarryTheSessionFromServeToPoll(t *testing.T) {
	page := sectionOf(t, skill.Document(skillkit.ClaudeCode), pageHeading)

	for _, said := range []string{
		"socrates agora serve --document ./round.json" + inlineCode + " prints the loopback address of its page",
		"socrates agora poll --session",
		"the session at the end of the address",
	} {
		if !strings.Contains(page, said) {
			t.Errorf("the page section does not say %q, so a session polls a surface holding more than one page and is told about none of them:\n%s", said, page)
		}
	}
}

func TestALaterRoundReachesThePageThePersonAlreadyHas(t *testing.T) {
	document := skill.Document(skillkit.ClaudeCode)
	page := sectionOf(t, document, pageHeading)

	for _, said := range []string{
		"Keep that session for the whole review",
		"the page they already have",
		"socrates agora serve --session",
		"you hand over no second address",
	} {
		if !strings.Contains(page, said) {
			t.Errorf("the page section does not say %q, so a second round a person reads is served as a page of its own and the first goes stale:\n%s", said, page)
		}
	}

	if counted := strings.Count(document, "Keep that session for the whole review"); counted != 1 {
		t.Errorf("the skill says to keep the session %d times, want once, where the session is already stated", counted)
	}

	for _, branch := range branchesThatHaveAResult {
		section := sectionOf(t, document, branch)
		if !strings.Contains(section, "unless an earlier round of this run already gave them one") {
			t.Errorf("%s says to hand over the address with no condition on it, and a branch reached as the second round hands over a second address:\n%s", branch, section)
		}
	}
}

func TestTheSessionIsStatedOnceRatherThanOnEveryBranch(t *testing.T) {
	document := skill.Document(skillkit.ClaudeCode)

	if counted := strings.Count(document, "socrates agora poll --session"); counted != 1 {
		t.Errorf("the skill says how the session reaches socrates agora poll %d times, want once, and the copy a session reads first is the one that gets softened", counted)
	}
	for _, branch := range []string{escalatedHeading, parkedHeading} {
		if strings.Contains(sectionOf(t, document, branch), "socrates agora poll --session") {
			t.Errorf("%s restates how the session reaches socrates agora poll, and it is stated once where the page is described", branch)
		}
	}
}
