package surface_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/google/go-cmp/cmp"
	"github.com/socrates-tools/socrates/agora/surface"
)

const askingNothingDocument = `{
  "title": "what was put right",
  "preamble": "what follows is what was seen and what was done about it",
  "source": [
    {"id": "c-1", "name": "the lock deleted itself", "severity": "error", "audience": "the author patches", "location": "internal/cache/read.go:41"},
    {"id": "c-2", "name": "the write counts twice", "severity": "warning", "audience": "the author patches", "location": "internal/cache/write.go:12"}
  ],
  "decisions": [
    {
      "id": "c-1",
      "question": "the lock deleted itself while another request held it",
      "meaning": "the deletion is gone, and the entry is dropped by whichever reader took it last",
      "evidence": [{
        "language": "go",
        "patch": "--- a/internal/cache/read.go\n+++ b/internal/cache/read.go\n@@ -39,3 +39,2 @@ func Read(key string) Entry {\n func Read(key string) Entry {\n-\tdelete(locks, key)\n \treturn store[key]\n }\n"
      }]
    },
    {
      "id": "c-2",
      "question": "the write counted itself twice",
      "meaning": "the metric is now incremented once, at the end of the write"
    }
  ]
}`

const optionsRead = `Array.from(document.querySelectorAll('.decision[data-decision="c-2"] .option .option-label')).map((held) => held.textContent.trim())`

const variedSeverityDocument = `{
  "title": "three things to settle",
  "decisions": [
    {
      "id": "d-1",
      "question": "an error needing a person",
      "severity": "error",
      "audience": "a person",
      "mode": "single-choice",
      "options": [
        {"label": "fix it", "command": "patch d-1"},
        {"label": "leave it", "command": "agree d-1", "recommended": true}
      ]
    },
    {
      "id": "d-2",
      "question": "a warning the author patches",
      "severity": "warning",
      "audience": "the author patches",
      "mode": "single-choice",
      "options": [
        {"label": "fix it", "command": "patch d-2", "recommended": true},
        {"label": "leave it", "command": "agree d-2"}
      ]
    },
    {
      "id": "d-3",
      "question": "an informational note",
      "severity": "info",
      "audience": "the author patches",
      "mode": "single-choice",
      "options": [
        {"label": "fix it", "command": "patch d-3"},
        {"label": "leave it", "command": "agree d-3", "recommended": true}
      ]
    }
  ]
}`

const noSeverityAnywhereDocument = `{
  "title": "an argument with no severity",
  "source": [
    {"id": "d-3", "name": "the third thing settled"},
    {"id": "d-1", "name": "the first thing settled"},
    {"id": "d-2", "name": "the second thing settled"}
  ],
  "decisions": [
    {"id": "d-3", "question": "the third question", "mode": "single-choice", "options": [{"label": "yes", "command": "agree d-3"}]},
    {"id": "d-1", "question": "the first question", "mode": "single-choice", "options": [{"label": "yes", "command": "agree d-1"}]},
    {"id": "d-2", "question": "the second question", "mode": "single-choice", "options": [{"label": "yes", "command": "agree d-2"}]}
  ]
}`

const optionsWithNoCommandDocument = `{
  "title": "one design question",
  "decisions": [
    {
      "id": "d-1",
      "question": "what should the surface be called",
      "meaning": "the vocabulary settles what the term means later",
      "mode": "single-choice",
      "options": [
        {"label": "the surface", "meaning": "what the loopback server is"},
        {"label": "the page", "meaning": "what a person reads"}
      ]
    }
  ]
}`

const nothingToAnswerDocument = `{
  "title": "nothing to settle",
  "preamble": "what follows is what was seen",
  "source": [
    {"id": "c-1", "name": "the read is unlocked", "severity": "warning", "audience": "the author patches", "location": "internal/cache/read.go:41"},
    {"id": "c-2", "name": "the write counts twice", "severity": "info", "audience": "the author patches", "location": "internal/cache/write.go:12"}
  ]
}`

const framing = `(() => {
  const surface = getComputedStyle(document.querySelector('.surface'));
  const heading = getComputedStyle(document.querySelector('.heading h1'));
  const entry = getComputedStyle(document.querySelector('.entry'));
  return {
    paper: getComputedStyle(document.body).backgroundColor,
    ink: getComputedStyle(document.body).color,
    family: getComputedStyle(document.body).fontFamily,
    width: surface.maxWidth,
    padding: surface.padding,
    title: heading.fontSize,
    entryFace: entry.backgroundColor,
    entryRule: entry.borderTopColor,
    entryText: entry.color,
  };
})()`

type framed struct {
	Paper     string `json:"paper"`
	Ink       string `json:"ink"`
	Family    string `json:"family"`
	Width     string `json:"width"`
	Padding   string `json:"padding"`
	Title     string `json:"title"`
	EntryFace string `json:"entryFace"`
	EntryRule string `json:"entryRule"`
	EntryText string `json:"entryText"`
}

func shownIn(decision, selector string) string {
	return fmt.Sprintf(`(document.querySelector('.decision[data-decision="%s"] %s') || {textContent: ""}).textContent`, decision, selector)
}

const namedAndUnnamed = `{
  "title": "two things to settle",
  "source": [
    {"id": "c-1", "name": "Item 1", "severity": "error", "audience": "needs a person", "location": "internal/cache/read.go:41"},
    {"id": "c-2", "severity": "warning", "audience": "can be patched", "location": "internal/cache/write.go:12"}
  ],
  "decisions": [
    {
      "id": "c-1",
      "name": "whatever the session felt like",
      "question": "should the cache be read before the lock is taken",
      "mode": "single-choice",
      "options": [{"label": "take the lock first", "meaning": "correctness first", "command": "patch c-1"}]
    },
    {
      "id": "c-2",
      "question": "which of these should the write path keep",
      "mode": "multiple-choice",
      "options": [{"label": "the write", "meaning": "what the caller asked for", "command": "keep c-2 write"}]
    }
  ]
}`

const longPreambleDocument = `{
  "title": "E2E for the task pane and API - step 1, settling the shape of the spec, the words, and the choices the strategy doc left open",
  "preamble": "This step settles the shape of the spec, the words, and the choices the strategy doc left open, while questions on test-data isolation wait for a code check that is still running.",
  "decisions": [
    {
      "id": "c-1",
      "question": "should the cache be read before the lock is taken",
      "mode": "single-choice",
      "options": [
        {"label": "take the lock first", "command": "patch c-1"},
        {"label": "leave it", "command": "agree c-1"}
      ]
    }
  ]
}`

const whereEachPartOfThePageEnds = `(() => {
  const right = (selector) => document.querySelector(selector).getBoundingClientRect().right;
  return { title: right('.heading h1'), status: right('.status'), cards: right('.decisions') };
})()`

type rightEdges struct {
	Title  float64 `json:"title"`
	Status float64 `json:"status"`
	Cards  float64 `json:"cards"`
}

func TestAnAnswerLeftInAControlIsSentWithoutAnyFurtherPress(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	page.Evaluate(chose("c-1", 0), nil)
	page.Evaluate(chose("c-1", 1), nil)
	page.Evaluate(chose("c-2", 2), nil)
	page.Evaluate(chose("c-2", 2), nil)
	page.Evaluate(chose("c-2", 0), nil)

	var ticked int
	page.Evaluate(`document.querySelectorAll('.choice[checked]').length`, &ticked)
	if ticked != 3 {
		t.Errorf("selecting, deselecting and reselecting left %d options ticked, want 3", ticked)
	}

	if delivered, arrived := held.awaiting(shortWindow); arrived {
		t.Errorf("choosing delivered an answer before any press at all: %+v", delivered)
	}

	page.Click(".send")
	page.WaitFor(`document.querySelector('.state').textContent.length > 0`)

	sent, arrived := held.awaiting(5 * time.Second)
	if !arrived {
		t.Fatal("sending delivered nothing at all")
	}
	if len(sent.Decisions) != 2 {
		t.Fatalf("what was left in the controls was sent as %d decisions, want the two that were chosen: %+v", len(sent.Decisions), sent.Decisions)
	}
}

func TestMultipleChoiceCarriesEveryTick(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	page.Evaluate(chose("c-2", 0), nil)
	page.Evaluate(chose("c-2", 1), nil)
	pressPastTheConfirmation(page, ".send")
	page.WaitFor(`document.querySelector('.state').textContent.length > 0`)

	delivered, arrived := held.awaiting(5 * time.Second)
	if !arrived {
		t.Fatal("a decision holding a selection was sent and nothing was delivered")
	}
	if len(delivered.Decisions) != 1 {
		t.Fatalf("sending carried %d decisions, want the one holding a selection: %+v", len(delivered.Decisions), delivered)
	}

	want := []string{"the write", "the metric", "the log line"}
	if diff := cmp.Diff(want, delivered.Decisions[0].Chosen); diff != "" {
		t.Errorf("what three ticks carried differs (-want +got):\n%s", diff)
	}
}

func TestAChangedSelectionReplacesTheEarlierOneWithNoSeparateStep(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	page.Evaluate(chose("c-1", 0), nil)
	page.Evaluate(chose("c-1", 1), nil)
	page.Evaluate(chose("c-2", 2), nil)
	pressPastTheConfirmation(page, ".send")
	page.WaitFor(`document.querySelector('.state').textContent.length > 0`)

	delivered, arrived := held.awaiting(5 * time.Second)
	if !arrived {
		t.Fatal("a changed selection was sent and nothing was delivered")
	}
	if len(delivered.Decisions) != 1 {
		t.Fatalf("changing a selection before sending delivered %d answers for one decision: %+v", len(delivered.Decisions), delivered)
	}

	want := []string{"agree c-1"}
	if diff := cmp.Diff(want, delivered.Decisions[0].Commands); diff != "" {
		t.Errorf("the answer delivered is not the later selection (-want +got):\n%s", diff)
	}
}

func TestADecisionWithNothingSelectedAndNothingTypedIsOmittedFromWhatTheCallerCollects(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	page.Evaluate(chose("c-2", 2), nil)
	page.Evaluate(chose("c-2", 0), nil)
	page.Evaluate(chose("c-2", 0), nil)

	var ticked int
	page.Evaluate(`document.querySelectorAll('.choice[checked]').length`, &ticked)
	if ticked != 0 {
		t.Fatalf("ticking and unticking a box left %d options ticked, want none", ticked)
	}

	pressPastTheConfirmation(page, ".send")
	page.WaitFor(`document.querySelector('.state').textContent.length > 0`)

	delivered, arrived := held.awaiting(5 * time.Second)
	if !arrived {
		t.Fatal("sending delivered nothing at all")
	}
	if len(delivered.Decisions) != 0 {
		t.Errorf("a decision with nothing selected and nothing typed was sent anyway: %+v", delivered.Decisions)
	}
}

func TestSendingShowsAReceiptAndPutsEveryControlReadOnly(t *testing.T) {
	t.Parallel()
	_, page := read(t, twoDecisionDocument)

	page.Evaluate(chose("c-1", 0), nil)
	page.Click(".send")
	page.WaitFor(`!document.querySelector('.receipt').hidden`)

	var said string
	page.Evaluate(`document.querySelector('.receipt').textContent`, &said)
	for _, wanted := range []string{"take the lock first", "the log line"} {
		if !strings.Contains(said, wanted) {
			t.Errorf("the receipt does not say %q, and it is meant to list what went:\n%s", wanted, said)
		}
	}

	var readOnly bool
	page.Evaluate(`Array.from(document.querySelectorAll('.choice, .decline, .words-field, .message-field, .send, .finish')).every((held) => held.disabled)`, &readOnly)
	if !readOnly {
		t.Error("sending left a control open to a further change")
	}

	var amendable bool
	page.Evaluate(`!document.querySelector('.amend').hidden && !document.querySelector('.amend').disabled`, &amendable)
	if !amendable {
		t.Error("sending without ending offers no way back")
	}
}

func TestAmendingReturnsTheControlsAndASecondSendReplacesTheFirst(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	page.Evaluate(chose("c-1", 0), nil)
	page.Click(".send")
	page.WaitFor(`!document.querySelector('.receipt').hidden`)

	page.Click(".amend")
	page.WaitFor(`document.querySelector('.receipt').hidden`)

	var readOnly bool
	page.Evaluate(`Array.from(document.querySelectorAll('.choice, .words-field, .message-field, .send, .finish')).some((held) => held.disabled)`, &readOnly)
	if readOnly {
		t.Error("amending left a control read only")
	}

	page.Evaluate(chose("c-1", 1), nil)
	page.Click(".send")
	page.WaitFor(`!document.querySelector('.receipt').hidden`)

	delivered, arrived := held.awaiting(5 * time.Second)
	if !arrived {
		t.Fatal("sending again after amending delivered nothing")
	}

	var commands []string
	for _, decided := range delivered.Decisions {
		if decided.ID == "c-1" {
			commands = decided.Commands
		}
	}
	if diff := cmp.Diff([]string{"agree c-1"}, commands); diff != "" {
		t.Errorf("what was collected for c-1 is not the amended answer, and a caller collects the last word (-want +got):\n%s", diff)
	}
}

func TestAConnectTimeUncollectedIsNotMistakenForACollection(t *testing.T) {
	t.Parallel()
	_, page := read(t, twoDecisionDocument)
	time.Sleep(150 * time.Millisecond)

	var said string
	page.Evaluate(`document.querySelector('.state').textContent`, &said)
	if strings.Contains(strings.ToLower(said), "gone") {
		t.Errorf("a page that never sent anything says %q, and the stream's own connect-time report is not a collection", said)
	}

	var hidden bool
	page.Evaluate(`document.querySelector('.receipt').hidden`, &hidden)
	if !hidden {
		t.Error("a page that never sent anything shows a receipt")
	}
}

func TestANewDocumentReplacesTheReceiptToo(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	page.Evaluate(chose("c-1", 0), nil)
	page.Click(".send")
	page.WaitFor(`!document.querySelector('.receipt').hidden`)

	held.serveAgain(oneDecisionReply)
	page.WaitFor(`!!document.querySelector('.decision[data-decision="c-3"]')`)

	var hidden bool
	page.Evaluate(`document.querySelector('.receipt').hidden`, &hidden)
	if !hidden {
		t.Error("a new document arrived and the receipt from the document before it is still showing")
	}

	var readOnly bool
	page.Evaluate(`Array.from(document.querySelectorAll('.choice, .words-field, .message-field, .send, .finish')).some((held) => held.disabled)`, &readOnly)
	if readOnly {
		t.Error("a new document arrived carrying a control the document before it left read only")
	}
}

func TestFinishingShowsAReceiptThatOffersNoWayBack(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	page.Evaluate(chose("c-1", 0), nil)
	page.Click(".finish")
	page.WaitFor(theSendWentThrough)

	if _, arrived := held.awaiting(5 * time.Second); !arrived {
		t.Fatal("finishing delivered nothing")
	}

	var hidden bool
	page.Evaluate(`document.querySelector('.receipt').hidden`, &hidden)
	if hidden {
		t.Error("finishing shows no receipt of what went")
	}

	var amendOffered bool
	page.Evaluate(`!document.querySelector('.amend').hidden`, &amendOffered)
	if amendOffered {
		t.Error("finishing offers a way back, and nothing further goes")
	}
}

func TestARerenderReachesAnOpenPage(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	var loads int
	page.Evaluate(`(window.__loads = (window.__loads || 0) + 1)`, &loads)

	held.serveAgain(oneDecisionReply)
	page.WaitFor(`!!document.querySelector('.decision[data-decision="c-3"]')`)

	var again int
	page.Evaluate(`window.__loads`, &again)
	if again != loads {
		t.Errorf("the page reloaded to show the reply: %d, then %d", loads, again)
	}

	var gone bool
	page.Evaluate(`!document.querySelector('.decision[data-decision="c-1"]')`, &gone)
	if !gone {
		t.Error("the page still holds a decision the new document does not")
	}
}

func TestANewDocumentReplacesEverySelectionEveryTypedWordAndTheMessageFieldAndNothingIsRestoredByIdentifier(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	page.Evaluate(chose("c-1", 0), nil)
	page.Write(inDecision("c-2", ".words-field"), "a note before the reply arrived")
	page.Write(".message-field", "one more look please")

	held.serveAgain(reusingIdentifierReply)
	page.WaitFor(`document.querySelector('.heading h1').textContent === 'an unrelated question reusing the identifier'`)

	var ticked int
	page.Evaluate(`document.querySelectorAll('.choice[checked]').length`, &ticked)
	if ticked != 0 {
		t.Errorf("a new document that reuses the identifier %q arrived with %d options selected, and the earlier answer was about a different question", "c-1", ticked)
	}

	var words, message string
	page.Evaluate(`(document.querySelector('.words-field') || {value: ""}).value`, &words)
	page.Evaluate(`document.querySelector('.message-field').value`, &message)
	if words != "" {
		t.Errorf("a new document arrived carrying the words %q a person wrote on the one before it", words)
	}
	if message != "" {
		t.Errorf("a new document arrived carrying the message %q a person wrote on the one before it", message)
	}

	pressPastTheConfirmation(page, ".send")
	page.WaitFor(`document.querySelector('.state').textContent.length > 0`)

	delivered, arrived := held.awaiting(5 * time.Second)
	if !arrived {
		t.Fatal("sending after a new document arrived delivered nothing")
	}
	if len(delivered.Decisions) != 0 {
		t.Errorf("an answer to the question a new document replaced was carried onto the card that reuses its identifier: %+v", delivered.Decisions)
	}
}

func TestWordsAloneOnADecisionAreACompleteAnswerAndComeBackWithTheWordsAndNoCommand(t *testing.T) {
	t.Parallel()
	const inTheirOwnWords = "leave it to whoever asked"

	held, page := read(t, twoDecisionDocument)

	page.Write(inDecision("c-1", ".words-field"), inTheirOwnWords)
	page.Evaluate(chose("c-2", 2), nil)
	pressPastTheConfirmation(page, ".send")
	page.WaitFor(`document.querySelector('.state').textContent.length > 0`)

	delivered, arrived := held.awaiting(5 * time.Second)
	if !arrived {
		t.Fatal("words alone on a decision delivered nothing at all")
	}
	if len(delivered.Decisions) != 1 {
		t.Fatalf("words alone on one decision came back as %d answers: %+v", len(delivered.Decisions), delivered.Decisions)
	}

	said := delivered.Decisions[0]
	if said.ID != "c-1" {
		t.Errorf("what came back is attached to %q, and the words were written on %q", said.ID, "c-1")
	}
	if said.Words != inTheirOwnWords {
		t.Errorf("the words came back as %q, want %q verbatim", said.Words, inTheirOwnWords)
	}
	if len(said.Chosen) != 0 || len(said.Commands) != 0 {
		t.Errorf("words alone came back carrying %v chosen and the commands %v, and a complete answer of words alone carries no command", said.Chosen, said.Commands)
	}
}

func TestEnterSubmitsTheForm(t *testing.T) {
	t.Parallel()
	held, page := read(t, oneDecisionDocument)

	page.do(chromedp.Click(chromedp.CSS(inDecision("c-1", ".choice")), chromedp.NodeVisible))
	page.do(chromedp.KeyEvent(kb.Enter))
	page.WaitFor(`document.querySelector('.state').textContent.length > 0`)

	delivered, arrived := held.awaiting(5 * time.Second)
	if !arrived {
		t.Fatal("pressing enter on a control that does not swallow it delivered nothing")
	}
	if delivered.Ended {
		t.Error("pressing enter reached the secondary press rather than the primary that is first in the document")
	}

	if violations := page.Violations(); len(violations) != 0 {
		t.Errorf("a real form navigation was attempted and blocked by the policy, and the submit handler is meant to prevent it: %v", violations)
	}
}

func TestTheBarSitsAtTheEndOfThePageRatherThanFixedToTheViewport(t *testing.T) {
	t.Parallel()
	_, page := read(t, twoDecisionDocument)
	page.Resize(360, 480)

	var positioned struct {
		Position  string `json:"position"`
		BelowFold bool   `json:"belowFold"`
		Last      bool   `json:"last"`
	}
	page.Evaluate(`(() => {
  const bar = document.querySelector('.bar')
  const style = getComputedStyle(bar)
  return {
    position: style.position,
    belowFold: bar.getBoundingClientRect().top > window.innerHeight,
    last: bar.parentElement === document.querySelector('form.exchange .composer') && bar.nextElementSibling === null && bar.parentElement.nextElementSibling === null,
  }
})()`, &positioned)

	if positioned.Position == "fixed" || positioned.Position == "sticky" {
		t.Errorf("the bar is positioned %q, and it sits in the normal flow of the page rather than fixed to the viewport", positioned.Position)
	}
	if !positioned.BelowFold {
		t.Error("the bar is visible without scrolling, and a page long enough to need scrolling was not given one")
	}
	if !positioned.Last {
		t.Error("the bar is not the last thing on the page")
	}
}

func TestAPageWhoseEveryDecisionAsksNothingShowsTheSameBarWithNoCounter(t *testing.T) {
	t.Parallel()
	normal := aSurface(t)
	normalPage := opening(t, normal.serve(twoDecisionDocument))

	var normalBar string
	normalPage.Evaluate(`document.querySelector('.bar').textContent.replace(/\s+/g, ' ').trim()`, &normalBar)

	held := aSurface(t)
	page := opening(t, held.serve(askingNothingDocument))

	var barText string
	page.Evaluate(`document.querySelector('.bar').textContent.replace(/\s+/g, ' ').trim()`, &barText)

	if barText != normalBar {
		t.Errorf("a page whose every decision asks nothing shows the bar as %q, and a page with something to choose shows %q", barText, normalBar)
	}
	if regexp.MustCompile(`\d`).MatchString(barText) {
		t.Errorf("the bar carries a digit, and there is no counter and no meter: %q", barText)
	}
}

func TestTheOptionTheCallerWouldTakeIsReadFirst(t *testing.T) {
	t.Parallel()
	_, page := read(t, twoDecisionDocument)

	var offered []string
	page.Evaluate(optionsRead, &offered)

	want := []string{"the log line", "the write", "the metric"}
	if diff := cmp.Diff(want, offered); diff != "" {
		t.Errorf("the options a person meets differ (-want +got):\n%s", diff)
	}

	var marked []string
	page.Evaluate(`Array.from(document.querySelectorAll('.option[data-recommended="yes"] .option-label')).map((held) => held.textContent.trim())`, &marked)
	if diff := cmp.Diff([]string{"the log line"}, marked); diff != "" {
		t.Errorf("what the page marks as the option the caller would take differs (-want +got):\n%s", diff)
	}
}

func TestRearrangingTheOptionsDoesNotRearrangeTheAnswer(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	pressPastTheConfirmation(page, ".send")
	page.WaitFor(`document.querySelector('.state').textContent.length > 0`)

	printed := held.printedByAPoll()
	if !strings.Contains(printed, "keep c-2 log") {
		t.Errorf("choosing the marked option handed the caller back:\n%s\nand the option carries the command %q", printed, "keep c-2 log")
	}
	for _, others := range []string{"keep c-2 write", "keep c-2 metric"} {
		if strings.Contains(printed, others) {
			t.Errorf("choosing the marked option handed back %q, which nobody chose:\n%s", others, printed)
		}
	}
	if !strings.Contains(printed, "the log line") {
		t.Errorf("what came back does not name the option in the words the person read:\n%s", printed)
	}
}

func TestTheRecommendationArrivesChosenAndADecisionMarkedNothingDoesNot(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	var ticked []string
	page.Evaluate(`Array.from(document.querySelectorAll('.choice[checked]')).map((held) => held.closest('.decision').dataset.decision + ':' + held.value)`, &ticked)
	if diff := cmp.Diff([]string{"c-2:2"}, ticked); diff != "" {
		t.Errorf("what arrives chosen before anybody touches the page differs (-want +got):\n%s", diff)
	}

	pressPastTheConfirmation(page, ".send")
	page.WaitFor(`document.querySelector('.state').textContent.length > 0`)

	delivered, arrived := held.awaiting(5 * time.Second)
	if !arrived {
		t.Fatal("sending delivered nothing at all")
	}
	if len(delivered.Decisions) != 1 || delivered.Decisions[0].ID != "c-2" {
		t.Fatalf("sending without touching anything carried %+v, want only the recommendation the document marked", delivered.Decisions)
	}
	if diff := cmp.Diff([]string{"the log line"}, delivered.Decisions[0].Chosen); diff != "" {
		t.Errorf("what the recommendation carried differs (-want +got):\n%s", diff)
	}
}

func TestARecommendationArrivesChosenWhateverItsSeverityOrAudience(t *testing.T) {
	t.Parallel()
	_, page := read(t, variedSeverityDocument)

	var ticked []string
	page.Evaluate(`Array.from(document.querySelectorAll('.choice[checked]')).map((held) => held.closest('.decision').dataset.decision)`, &ticked)

	want := []string{"d-1", "d-2", "d-3"}
	if diff := cmp.Diff(want, ticked); diff != "" {
		t.Errorf("which decisions arrive with their recommendation chosen differs (-want +got):\n%s", diff)
	}
}

func TestADocumentStatingNoSeverityAnywhereRendersCardsInTheOrderItListedThem(t *testing.T) {
	t.Parallel()
	_, page := read(t, noSeverityAnywhereDocument)

	var cards, listed []string
	page.Evaluate(`Array.from(document.querySelectorAll('.decision')).map((held) => held.dataset.decision)`, &cards)
	page.Evaluate(`Array.from(document.querySelectorAll('.entry .entry-name')).map((held) => held.textContent.trim())`, &listed)

	if diff := cmp.Diff([]string{"d-3", "d-1", "d-2"}, cards); diff != "" {
		t.Errorf("a document stating no severity anywhere did not render its decisions in the order it listed them (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"the third thing settled", "the first thing settled", "the second thing settled"}, listed); diff != "" {
		t.Errorf("a document stating no severity anywhere did not render its source entries in the order it listed them (-want +got):\n%s", diff)
	}
}

func TestChoosingNoneOfTheseClearsTheSelectionAndMovesToTheField(t *testing.T) {
	t.Parallel()
	_, page := read(t, twoDecisionDocument)

	page.Evaluate(chose("c-1", 0), nil)
	page.Evaluate(declined("c-1"), nil)

	var ticked int
	page.Evaluate(`document.querySelectorAll('.decision[data-decision="c-1"] .choice[checked]').length`, &ticked)
	if ticked != 0 {
		t.Errorf("choosing none of the options on c-1 left %d options ticked, want none", ticked)
	}

	var focused bool
	page.Evaluate(`document.activeElement === document.querySelector('.decision[data-decision="c-1"] .words-field')`, &focused)
	if !focused {
		t.Error("choosing none of the options does not move the cursor to the words field below it")
	}
}

func TestChoosingNoneOfTheseAndTypingSendsTheWordsAndNoCommand(t *testing.T) {
	t.Parallel()
	const inTheirOwnWords = "I would rather write my own answer here"

	held, page := read(t, twoDecisionDocument)

	page.Evaluate(chose("c-1", 0), nil)
	page.Evaluate(declined("c-1"), nil)
	page.Write(inDecision("c-1", ".words-field"), inTheirOwnWords)
	page.Evaluate(chose("c-2", 2), nil)

	pressPastTheConfirmation(page, ".send")
	page.WaitFor(`document.querySelector('.state').textContent.length > 0`)

	delivered, arrived := held.awaiting(5 * time.Second)
	if !arrived {
		t.Fatal("sending after declining every option and writing an answer delivered nothing")
	}
	if len(delivered.Decisions) != 1 || delivered.Decisions[0].ID != "c-1" {
		t.Fatalf("what was sent is %+v, want only the decision that was declined and answered in words", delivered.Decisions)
	}

	said := delivered.Decisions[0]
	if said.Words != inTheirOwnWords {
		t.Errorf("the words came back as %q, want %q verbatim", said.Words, inTheirOwnWords)
	}
	if len(said.Chosen) != 0 || len(said.Commands) != 0 {
		t.Errorf("declining every option and writing an answer came back carrying %v chosen and the commands %v", said.Chosen, said.Commands)
	}
}

func TestChoosingNoneOfTheseAndTypingNothingLeavesTheDecisionBlank(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	page.Evaluate(chose("c-1", 0), nil)
	page.Evaluate(declined("c-1"), nil)

	page.Click(".send")
	page.WaitFor(confirmationIsOpen)

	if delivered, arrived := held.awaiting(shortWindow); arrived {
		t.Fatalf("sending over a decision left blank by declining every option delivered an answer: %+v", delivered)
	}

	var said string
	page.Evaluate(whatTheConfirmationSays, &said)
	if !strings.Contains(said, "c-1") {
		t.Errorf("the confirmation does not name the decision declining every option left blank: %q", said)
	}
}

func TestAMultipleChoiceDecisionOffersNoWayToDeclineAndUntickingEveryBoxLeavesItBlank(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	var none int
	page.Evaluate(`document.querySelectorAll('.decision[data-decision="c-2"] .none').length`, &none)
	if none != 0 {
		t.Error("a multiple-choice decision renders a control for taking none of the options")
	}

	page.Evaluate(chose("c-1", 0), nil)
	page.Evaluate(chose("c-2", 2), nil)

	page.Click(".send")
	page.WaitFor(confirmationIsOpen)

	if delivered, arrived := held.awaiting(shortWindow); arrived {
		t.Fatalf("sending over a multiple-choice decision left blank by unticking every box delivered an answer: %+v", delivered)
	}

	var said string
	page.Evaluate(whatTheConfirmationSays, &said)
	if !strings.Contains(said, "c-2") {
		t.Errorf("the confirmation does not name the multiple-choice decision unticking every box left blank: %q", said)
	}
}

func TestAnAnnotationOnADecisionThatAskedNothingComesBack(t *testing.T) {
	t.Parallel()
	const inTheirOwnWords = "the second one reads better than the first did"

	held := aSurface(t)
	page := opening(t, held.serve(askingNothingDocument))

	page.Write(inDecision("c-1", ".words-field"), inTheirOwnWords)
	pressPastTheConfirmation(page, ".finish")
	page.WaitFor(theSendWentThrough)

	printed := held.printedByAPoll()

	var answered surface.Answered
	if err := json.Unmarshal([]byte(printed), &answered); err != nil {
		t.Fatalf("reading back what agora poll printed: %v\n%s", err, printed)
	}
	if len(answered.Decisions) != 1 {
		t.Fatalf("writing on one decision that asked nothing came back as %d answers:\n%s", len(answered.Decisions), printed)
	}

	said := answered.Decisions[0]
	if said.ID != "c-1" {
		t.Errorf("what came back is attached to %q, and it was written on %q", said.ID, "c-1")
	}
	if said.Words != inTheirOwnWords {
		t.Errorf("what the person wrote came back as %q, want %q verbatim", said.Words, inTheirOwnWords)
	}
	if len(said.Chosen) != 0 {
		t.Errorf("a decision that offered nothing came back with %v chosen", said.Chosen)
	}
	if len(said.Commands) != 0 {
		t.Errorf("a decision that offered nothing came back carrying the commands %v", said.Commands)
	}
}

func TestAPageOfCardsThatAskNothingOffersNoControls(t *testing.T) {
	t.Parallel()
	held := aSurface(t)
	page := opening(t, held.serve(askingNothingDocument))

	var cards []string
	page.Evaluate(`Array.from(document.querySelectorAll('.decision')).map((held) => held.dataset.decision)`, &cards)
	if diff := cmp.Diff([]string{"c-1", "c-2"}, cards); diff != "" {
		t.Errorf("what a document whose every decision asks nothing renders differs (-want +got):\n%s", diff)
	}

	var offered []string
	page.Evaluate(`Array.from(document.querySelectorAll('.decision .choice, .decision .options, .decision .options-legend')).map((held) => held.tagName + '.' + String(held.className))`, &offered)
	if len(offered) != 0 {
		t.Errorf("a page whose every card asks nothing offers %v, and there is nothing on any of them to choose among", offered)
	}

	var carried bool
	page.Evaluate(`Array.from(document.querySelectorAll('.decision')).every((held) => !!held.querySelector('.words-field'))`, &carried)
	if !carried {
		t.Error("a card that asks nothing carries no field for a person to write in")
	}
}

func TestADecisionWhoseOptionsAllCarryNoCommandIsServedAndRendered(t *testing.T) {
	t.Parallel()
	held := aSurface(t)
	page := opening(t, held.serve(optionsWithNoCommandDocument))

	var offered []string
	page.Evaluate(`Array.from(document.querySelectorAll('.decision[data-decision="d-1"] .choice')).map((held) => held.value)`, &offered)
	if diff := cmp.Diff([]string{"0", "1"}, offered); diff != "" {
		t.Errorf("options that carry no command do not render as controls to choose between (-want +got):\n%s", diff)
	}

	var none int
	page.Evaluate(`document.querySelectorAll('.decision[data-decision="d-1"] .none').length`, &none)
	if none != 1 {
		t.Errorf("a decision offering options that carry no command offers %d controls to take none of them, want 1", none)
	}

	page.Evaluate(chose("d-1", 1), nil)
	page.Click(".send")
	page.WaitFor(theSendWentThrough)

	printed := held.printedByAPoll()

	var answered surface.Answered
	if err := json.Unmarshal([]byte(printed), &answered); err != nil {
		t.Fatalf("reading back what agora poll printed: %v\n%s", err, printed)
	}
	if len(answered.Decisions) != 1 {
		t.Fatalf("choosing the one decision's option came back as %d answers:\n%s", len(answered.Decisions), printed)
	}

	decided := answered.Decisions[0]
	if diff := cmp.Diff([]string{"the page"}, decided.Chosen); diff != "" {
		t.Errorf("what was chosen came back differently (-want +got):\n%s", diff)
	}
	if len(decided.Commands) != 0 {
		t.Errorf("an option that carries no command came back carrying the commands %v", decided.Commands)
	}
}

func TestThePageSaysNobodyIsWaiting(t *testing.T) {
	t.Parallel()
	held := aSurface(t)
	page := openingNothingToAnswer(t, held.serve(nothingToAnswerDocument))

	var said string
	page.Evaluate(`document.querySelector('.nothing-said').textContent`, &said)
	for _, wanted := range []string{"nothing", "waiting"} {
		if !strings.Contains(strings.ToLower(said), wanted) {
			t.Errorf("a page with nothing to answer says %q, and it says there is nothing to answer and that nobody is waiting", said)
		}
	}

	var offered []string
	page.Evaluate(`Array.from(document.querySelectorAll('input, textarea, button, select, form, ui-button, ui-field')).map((held) => held.tagName + '.' + String(held.className))`, &offered)
	if len(offered) != 0 {
		t.Errorf("a page with nothing to answer offers %v, and there is nothing on it to answer and nothing to send", offered)
	}
}

func TestTheFrameIsTheSameFrame(t *testing.T) {
	t.Parallel()
	held := aSurface(t)
	asking := opening(t, held.serve(glancedDocument))

	var whenAsked framed
	asking.Evaluate(framing, &whenAsked)

	quiet := aSurface(t)
	reading := openingNothingToAnswer(t, quiet.serve(nothingToAnswerDocument))

	var whenRead framed
	reading.Evaluate(framing, &whenRead)

	if diff := cmp.Diff(whenAsked, whenRead); diff != "" {
		t.Errorf("a page that is read and a page that is answered are framed differently (-answered +read):\n%s", diff)
	}

	for _, preference := range []string{"light", "dark"} {
		reading.Prefer(preference)

		var weighed weighed
		reading.Evaluate(measuringTheContrast, &weighed)
		if weighed.Measured < 8 {
			t.Fatalf("under a %s preference only %d texts were measured on a page with nothing to answer", preference, weighed.Measured)
		}
		for _, failing := range weighed.Failing {
			t.Errorf("under a %s preference %s, and the floor the page is held to is %v", preference, failing, contrastFloor)
		}
	}
}

func TestAnEntryTakesThePersonToTheDecision(t *testing.T) {
	// scenario: An entry leads to the decision that covers it
	t.Parallel()
	held := aSurface(t)
	page := opening(t, held.serve(glancedDocument))

	var listed []string
	page.Evaluate(`Array.from(document.querySelectorAll('.entry .entry-name')).map((held) => held.textContent.trim())`, &listed)

	want := []string{"the read is unlocked", "the write counts twice", "the log line says nothing"}
	if diff := cmp.Diff(want, listed); diff != "" {
		t.Errorf("what a person sees at a glance differs (-want +got):\n%s", diff)
	}

	page.Click(`.entry a.entry-link`)
	page.WaitFor(`!!document.activeElement.closest('.decision')`)

	var reached landed
	page.Evaluate(whereTheCursorLanded, &reached)
	if reached.Decision != "c-1" {
		t.Errorf("following the entry arrived at %q, and the decision covering it is %q", reached.Decision, "c-1")
	}
	if reached.Control != "choice" {
		t.Errorf("following the entry left the cursor on a %q, and it lands on the card's first control", reached.Control)
	}
}

func TestADecisionIsShownUnderTheNameItsSourceGivesIt(t *testing.T) {
	t.Parallel()
	_, page := read(t, namedAndUnnamed)

	var named, unnamed string
	page.Evaluate(shownIn("c-1", ".name"), &named)
	page.Evaluate(shownIn("c-2", ".name"), &unnamed)

	if strings.TrimSpace(named) != "Item 1" {
		t.Errorf("a decision whose source names it is shown as %q, and the source named it %q", named, "Item 1")
	}
	if strings.TrimSpace(unnamed) != "c-2" {
		t.Errorf("a decision whose source names it nothing is shown as %q, and it has only its identifier to be shown under", unnamed)
	}
}

func TestEveryPartOfAStackedPageEndsWhereTheCardsEnd(t *testing.T) {
	t.Parallel()
	for _, window := range []struct {
		width   int
		aligned []string
	}{
		{width: 900, aligned: []string{"title", "status"}},
		{width: 600, aligned: []string{"title", "status"}},
	} {
		held := aSurface(t)
		page := openingSized(t, held.serve(longPreambleDocument), window.width, 1000)

		var edges rightEdges
		page.Evaluate(whereEachPartOfThePageEnds, &edges)

		ending := map[string]float64{"title": edges.Title, "status": edges.Status}
		for _, part := range window.aligned {
			if apart := edges.Cards - ending[part]; apart > 1 || apart < -1 {
				t.Errorf("in a window %dpx wide the %s ends at %vpx and the cards at %vpx, and the page has one right edge", window.width, part, ending[part], edges.Cards)
			}
		}
	}
}

var everyCommandTheDocumentCarries = []string{
	"patch c-1",
	"agree c-1",
	"keep c-2 write",
	"keep c-2 metric",
	"keep c-2 log",
}

func TestNoCommandReachesThePage(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	page.Evaluate(chose("c-1", 0), nil)

	var written string
	page.Evaluate(`document.documentElement.outerHTML`, &written)
	for _, command := range everyCommandTheDocumentCarries {
		if strings.Contains(written, command) {
			t.Errorf("the page carries the command %q, and the person reading it is not at a prompt", command)
		}
	}

	page.Click(".send")
	page.WaitFor(`document.querySelector('.state').textContent.length > 0`)

	delivered, arrived := held.awaiting(5 * time.Second)
	if !arrived {
		t.Fatal("a decision holding a selection was sent and nothing was delivered")
	}
	if diff := cmp.Diff([]string{"patch c-1"}, delivered.Decisions[0].Commands); diff != "" {
		t.Errorf("what the caller was handed back differs (-want +got):\n%s\nthe command is the caller's, and it still has to arrive", diff)
	}
}
