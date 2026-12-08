package surface_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
	"github.com/socrates-tools/socrates/internal/testing/browser"
)

const nothingToDecideDocument = `{
  "title": "nothing to settle",
  "preamble": "what follows is what was seen",
  "source": [
    {"id": "c-1", "name": "the read is unlocked", "severity": "warning", "audience": "the author patches", "location": "internal/cache/read.go:41"}
  ]
}`

func (r *reader) says(words string) bool {
	r.t.Helper()

	var held bool
	r.Evaluate(`document.querySelector('.surface').textContent.includes(`+jsonOf(r.t, words)+`)`, &held)
	return held
}

func TestADocumentWithNothingToDecideIsServed(t *testing.T) {
	held := aSurface(t)

	address := held.serve(nothingToDecideDocument)

	if code, _ := held.fetch(t, address); code != http.StatusOK {
		t.Fatalf("a document holding no decision was served with %d", code)
	}
	drawn := openingNothingToAnswer(t, address)
	for _, kept := range []string{"nothing to settle", "what follows is what was seen"} {
		if !drawn.says(kept) {
			t.Errorf("the page does not draw %q, and it draws what the document holds", kept)
		}
	}
}

func TestADocumentWrittenBeforeTheMarkStillServes(t *testing.T) {
	// scenario: A document that marks nothing is unaffected
	held := aSurface(t)

	address := held.serve(oneDecisionDocument)

	if code, _ := held.fetch(t, address); code != http.StatusOK {
		t.Fatalf("a document that marks nothing was served with %d", code)
	}

	drawn := opening(t, address)
	var marked bool
	drawn.Evaluate(`!!document.querySelector('.option-mark, [data-recommended]')`, &marked)
	if marked {
		t.Error("the page marks an option, and the document marked none")
	}

	var labels []string
	drawn.Evaluate(`Array.from(document.querySelectorAll('.decision .option .option-label'), (label) => label.textContent)`, &labels)
	if want := []string{"take the lock first", "leave it"}; !slices.Equal(labels, want) {
		t.Errorf("the options are drawn as %q, and the document listed them as %q", labels, want)
	}
}

func TestAPageInABrowserThatRunsNoScriptSaysItNeedsJavaScriptAndShowsNothingOfTheDocument(t *testing.T) {
	held := aSurface(t)
	address := held.serve(oneDecisionDocument)

	page := readerOver(t, browser.Open(t), ".send", ".decision")
	page.do(
		sending(emulation.SetScriptExecutionDisabled, emulation.SetScriptExecutionDisabledParams{Value: true}),
		chromedp.Navigate(address),
		chromedp.WaitReady(chromedp.CSS("body")),
	)

	var shown string
	page.Evaluate(`document.body.innerText.trim()`, &shown)
	if !strings.Contains(shown, "needs JavaScript") {
		t.Errorf("a page with script switched off shows %q, and it does not say it needs JavaScript", shown)
	}
	if lines := strings.Split(shown, "\n"); len(lines) != 1 {
		t.Errorf("a page with script switched off shows %d lines, want one: %q", len(lines), shown)
	}

	for _, kept := range []string{"one thing to settle", "what follows is what was seen", "should the cache be read before the lock is taken", "take the lock first", "correctness first"} {
		if strings.Contains(shown, kept) {
			t.Errorf("a page with script switched off shows %q, which only the document says", kept)
		}
	}

	var drawn bool
	page.Evaluate(`!!document.querySelector('.surface, .decision, ui-card, ui-choice')`, &drawn)
	if drawn {
		t.Error("a page with script switched off holds a piece of the surface, and it holds none")
	}
}
