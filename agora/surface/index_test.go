package surface_test

import (
	"strings"
	"testing"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
	"github.com/google/go-cmp/cmp"
)

func indexAfter(t *testing.T, page *reader) indexed {
	t.Helper()

	var read indexed
	page.Evaluate(whatTheIndexSays, &read)
	if diff := cmp.Diff(read.Cards, read.Entries); diff != "" {
		t.Errorf("the index and the cards disagree about what is answered (-cards +index):\n%s", diff)
	}
	return read
}

const glancedDocument = `{
  "title": "one thing to settle",
  "preamble": "what follows is what was seen",
  "source": [
    {"id": "c-1", "name": "the read is unlocked", "severity": "error", "audience": "needs a person", "location": "internal/cache/read.go:41"},
    {"id": "c-2", "name": "the write counts twice", "severity": "warning", "audience": "the author patches", "location": "internal/cache/write.go:12"},
    {"id": "c-3", "name": "the log line says nothing", "severity": "info", "audience": "the author patches", "location": "internal/cache/read.go:80"}
  ],
  "decisions": [
    {
      "id": "c-1",
      "question": "should the cache be read before the lock is taken",
      "meaning": "two callers arriving together read the same stale entry",
      "mode": "single-choice",
      "options": [
        {"label": "take the lock first", "meaning": "correctness first", "command": "patch c-1"},
        {"label": "leave it", "meaning": "acceptable here", "command": "agree c-1"}
      ]
    }
  ]
}`

const focused = `(() => {
  const held = document.activeElement;
  if (!held || held === document.body) return { tag: '', name: '', className: '' };
  const label = held.closest('label');
  const name = held.getAttribute('aria-label') || held.label || (label ? label.textContent.trim() : '') || held.textContent.trim();
  return { tag: held.tagName, name, className: String(held.className) };
})()`

const whereTheExchangeStands = `(() => {
  const status = document.querySelector('.status');
  const sends = document.querySelector('.sends');
  return {
    status: status.dataset.status,
    said: status.textContent.trim(),
    presses: getComputedStyle(sends).display !== 'none',
  };
})()`

type standingOf struct {
	Status  string `json:"status"`
	Said    string `json:"said"`
	Presses bool   `json:"presses"`
}

const theSendWentThrough = `document.querySelector('.send').disabled === true && !document.querySelector('.receipt').hidden`

const settledDocument = `{
  "title": "one question left",
  "settled": [
    {"id": "q1", "question": "what should the loopback server be called", "chosen": ["the surface"]}
  ],
  "decisions": [
    {"id": "q2", "question": "should the glossary gain an entry today", "mode": "single-choice",
     "options": [{"label": "write it now", "meaning": "the term is settled"}, {"label": "wait", "meaning": "batch it"}]}
  ]
}`

const quotedIdentifierDocument = `{
  "title": "one thing to settle",
  "decisions": [
    {"id": "a\"b\\c", "question": "should the cache be read before the lock is taken", "mode": "single-choice",
     "options": [{"label": "take the lock first", "meaning": "correctness first"}, {"label": "leave it", "meaning": "acceptable here"}],
     "evidence": [{"language": "go", "code": "if held {\n\treturn entry\n}\n"}]}
  ]
}`

const aCodeBlockIsHighlighted = `Array.from(document.querySelectorAll('ui-code-block')).some((block) => block.highlighted)`

const whereTheBarAndTheCardSit = `(() => {
  const bar = document.querySelector('.topbar').getBoundingClientRect();
  const status = document.querySelector('.status').getBoundingClientRect();
  const card = document.querySelector('.decision[data-decision="c-2"]').getBoundingClientRect();
  return { barBottom: bar.bottom, statusTop: status.top, statusBottom: status.bottom, cardTop: card.top, height: window.innerHeight, scrolled: window.scrollY };
})()`

type sitting struct {
	BarBottom    float64 `json:"barBottom"`
	StatusTop    float64 `json:"statusTop"`
	StatusBottom float64 `json:"statusBottom"`
	CardTop      float64 `json:"cardTop"`
	Height       float64 `json:"height"`
	Scrolled     float64 `json:"scrolled"`
}

const whatTheIndexSays = `(() => ({
  said: document.querySelector('.progress-said').textContent.replace(/\s+/g, ' ').trim(),
  bar: document.querySelector('.progress-bar').value,
  entries: Object.fromEntries(Array.from(document.querySelectorAll('a.entry-link')).map((held) => [held.dataset.decision, held.querySelector('.answered').dataset.answered])),
  cards: Object.fromEntries(Array.from(document.querySelectorAll('.decision')).map((held) => [held.dataset.decision, held.querySelector('.attribution .answered').dataset.answered])),
}))()`

type indexed struct {
	Said    string            `json:"said"`
	Bar     float64           `json:"bar"`
	Entries map[string]string `json:"entries"`
	Cards   map[string]string `json:"cards"`
}

func TestTheIndexCountsADecisionAsThePersonAnswersIt(t *testing.T) {
	t.Parallel()
	_, page := read(t, twoDecisionDocument)

	arrived := indexAfter(t, page)
	if arrived.Said != "1 of 2 answered" || arrived.Bar != 1 {
		t.Errorf("a page whose one recommendation arrives chosen says %q with the bar at %v, want 1 of 2", arrived.Said, arrived.Bar)
	}
	if diff := cmp.Diff(map[string]string{"c-1": "no", "c-2": "yes"}, arrived.Cards); diff != "" {
		t.Errorf("what arrives answered differs (-want +got):\n%s", diff)
	}

	page.Evaluate(chose("c-1", 0), nil)
	if chosen := indexAfter(t, page); chosen.Said != "2 of 2 answered" || chosen.Cards["c-1"] != "yes" {
		t.Errorf("choosing an option leaves the index saying %q and c-1 marked %q", chosen.Said, chosen.Cards["c-1"])
	}

	page.Evaluate(chose("c-2", 2), nil)
	if unticked := indexAfter(t, page); unticked.Said != "1 of 2 answered" || unticked.Cards["c-2"] != "no" {
		t.Errorf("unticking the only box leaves the index saying %q and c-2 marked %q", unticked.Said, unticked.Cards["c-2"])
	}

	page.Write(inDecision("c-2", ".words-field"), "only the write")
	if written := indexAfter(t, page); written.Said != "2 of 2 answered" || written.Cards["c-2"] != "yes" {
		t.Errorf("words alone leave the index saying %q and c-2 marked %q, and words alone are an answer", written.Said, written.Cards["c-2"])
	}

	page.Evaluate(declined("c-1"), nil)
	if declined := indexAfter(t, page); declined.Said != "1 of 2 answered" || declined.Cards["c-1"] != "no" {
		t.Errorf("taking none of the options leaves the index saying %q and c-1 marked %q, and taking none alone answers nothing", declined.Said, declined.Cards["c-1"])
	}
}

func TestAMarkSaysWhatItMeansWhileItHasTheCursor(t *testing.T) {
	t.Parallel()
	_, page := read(t, glancedDocument)
	page.do(sending(emulation.SetFocusEmulationEnabled, emulation.SetFocusEmulationEnabledParams{Enabled: true}))

	var before tipped
	page.Evaluate(whatTheTipSays, &before)
	if before.Shown {
		t.Fatalf("the page opens with a mark's meaning showing: %q", before.Said)
	}

	page.do(chromedp.Focus(chromedp.CSS(inDecision("c-1", ".mark.severity"))))

	var focused tipped
	page.Evaluate(whatTheTipSays, &focused)
	if !focused.Shown || !strings.Contains(focused.Said, "Severity:") {
		t.Errorf("a severity mark with the cursor on it shows %+v, and it says what the severity means", focused)
	}

	page.Focus(inDecision("c-1", ".words-field"))

	var left tipped
	page.Evaluate(whatTheTipSays, &left)
	if left.Shown {
		t.Errorf("a mark's meaning is still showing after the cursor left it: %q", left.Said)
	}
}

func TestTheHeaderSaysWhereTheExchangeStands(t *testing.T) {
	t.Parallel()
	_, page := read(t, twoDecisionDocument)
	page.Evaluate(chose("c-1", 0), nil)

	var open standingOf
	page.Evaluate(whereTheExchangeStands, &open)
	if open != (standingOf{Status: "open", Said: "Open", Presses: true}) {
		t.Errorf("an open page stands as %+v", open)
	}

	page.Click(".send")
	page.WaitFor(`!document.querySelector('.receipt').hidden`)

	var sent standingOf
	page.Evaluate(whereTheExchangeStands, &sent)
	if sent != (standingOf{Status: "sent", Said: "Sent, waiting for a reply", Presses: false}) {
		t.Errorf("a page that sent and waits stands as %+v, and the presses give way to the way back", sent)
	}

	page.Click(".amend")
	page.WaitFor(`document.querySelector('.receipt').hidden`)
	page.Click(".finish")
	page.WaitFor(theSendWentThrough)

	var over standingOf
	page.Evaluate(whereTheExchangeStands, &over)
	if over != (standingOf{Status: "over", Said: "Exchange over", Presses: false}) {
		t.Errorf("a page that finished stands as %+v", over)
	}
}

func TestWhatWasSettledArrivesFoldedAndOpensFromItsHeadingOrTheIndex(t *testing.T) {
	t.Parallel()
	_, page := read(t, settledDocument)

	const answersShown = `document.querySelector('.settled-answer').checkVisibility()`
	const headingShown = `document.querySelector('.settled-summary').checkVisibility()`

	var shown bool
	page.Evaluate(headingShown, &shown)
	if !shown {
		t.Fatal("the heading of what was settled is not shown, and a person could not open it")
	}
	page.Evaluate(answersShown, &shown)
	if shown {
		t.Fatal("what was settled arrives unfolded, and it arrives folded while a question is still open")
	}

	page.Click(".settled-summary")
	page.Evaluate(answersShown, &shown)
	if !shown {
		t.Error("pressing the heading of what was settled left it folded")
	}

	page.Click(".settled-summary")
	page.Evaluate(answersShown, &shown)
	if shown {
		t.Error("pressing the heading of what was settled again left it showing")
	}

	page.Click(".settled-link")
	page.WaitFor(answersShown)
}

func TestTheIndexLinkToWhatWasSettledIsNotLeftUnderTheTopBarWhenItIsScrolledToTheTopOfTheWindow(t *testing.T) {
	t.Parallel()
	_, page := read(t, settledDocument)

	page.Click(".settled-summary")
	page.Evaluate(`document.querySelector('.settled-link').scrollIntoView({ block: 'start' })`, nil)

	var covered bool
	page.Evaluate(`(() => {
		const link = document.querySelector('.settled-link')
		const box = link.getBoundingClientRect()
		const hit = document.elementFromPoint(box.x + box.width / 2, box.y + box.height / 2)
		return !link.contains(hit)
	})()`, &covered)
	if covered {
		t.Error("the link to what was settled, scrolled to the top of the window, sits under the top bar and a press on it lands on the bar")
	}
}

func TestAnIdentifierHoldingAQuoteLeavesThePageWorking(t *testing.T) {
	t.Parallel()
	_, page := read(t, quotedIdentifierDocument)

	page.WaitFor(aCodeBlockIsHighlighted)
	page.Evaluate(`document.querySelector('.choice').click()`, nil)

	if chosen := indexAfter(t, page); chosen.Said != "1 of 1 answered" {
		t.Errorf("choosing an option on a decision whose identifier holds a quote leaves the index saying %q", chosen.Said)
	}

	page.Click(".send")
	page.WaitFor(`!document.querySelector('.receipt').hidden`)

	var said string
	page.Evaluate(`document.querySelector('.receipt-decisions').textContent`, &said)
	if !strings.Contains(said, "take the lock first") {
		t.Errorf("the receipt for a decision whose identifier holds a quote says %q, and it names what was chosen", said)
	}
}

func TestTheStatusStaysInViewAsThePageScrolls(t *testing.T) {
	t.Parallel()
	_, page := read(t, twoDecisionDocument)

	page.Evaluate(`window.scrollTo(0, document.documentElement.scrollHeight)`, nil)

	var read sitting
	page.Evaluate(whereTheBarAndTheCardSit, &read)
	if read.Scrolled == 0 {
		t.Fatal("the page did not scroll, and a page that cannot scroll says nothing about what stays in view")
	}
	if read.StatusTop < 0 || read.StatusBottom > read.Height {
		t.Errorf("scrolled to the end, the status sits at %v to %v in a window %v high, and it stays in view", read.StatusTop, read.StatusBottom, read.Height)
	}
}

func TestAnEntryLandsTheCardClearOfTheBar(t *testing.T) {
	t.Parallel()
	_, page := read(t, twoDecisionDocument)
	page.do(sending(emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{Features: []*emulation.MediaFeature{{Name: "prefers-reduced-motion", Value: "reduce"}}}))

	page.Evaluate(`window.scrollTo(0, document.documentElement.scrollHeight)`, nil)
	page.Evaluate(`document.querySelector('a.entry-link[data-decision="c-2"]').click()`, nil)
	page.WaitFor(`document.activeElement.closest('.decision')?.dataset.decision === 'c-2'`)

	var read sitting
	page.Evaluate(whereTheBarAndTheCardSit, &read)
	if read.CardTop < read.BarBottom {
		t.Errorf("following the entry left the card's top at %vpx, under the bar that ends at %vpx", read.CardTop, read.BarBottom)
	}
	if read.CardTop > read.Height/2 {
		t.Errorf("following the entry left the card's top at %vpx in a window %v high, and it brings the card to the top", read.CardTop, read.Height)
	}
}
