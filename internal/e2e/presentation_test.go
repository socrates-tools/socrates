package e2e_test

import (
	"context"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/socrates-tools/socrates/internal/testing/browser"
	"strings"
	"testing"
)

const focused = `(() => {
  const held = document.activeElement;
  if (!held || held === document.body) return { tag: '', name: '', className: '' };
  const label = held.closest('label');
  const name = held.getAttribute('aria-label') || held.label || (label ? label.textContent.trim() : '') || held.textContent.trim();
  return { tag: held.tagName, name, className: String(held.className) };
})()`

type reached struct {
	Tag       string `json:"tag"`
	Name      string `json:"name"`
	ClassName string `json:"className"`
}

func TestADecisionCanBeAnsweredWithoutAPointer(t *testing.T) {
	t.Parallel()
	_, page := read(t, twoDecisionDocument)

	seen := map[string]bool{}
	for range 40 {
		page.do(chromedp.KeyEvent(kb.Tab))

		var held reached
		page.evaluate(focused, &held)
		if held.Tag == "" {
			continue
		}
		for _, named := range strings.Fields(held.ClassName) {
			seen[named] = true
			if strings.TrimSpace(held.Name) == "" {
				t.Errorf("the %s reached by keyboard carries no name a reader could hear", named)
			}
		}
	}

	for _, wanted := range []string{"choice", "words-field", "message-field", "send", "finish"} {
		if !seen[wanted] {
			t.Errorf("the %s cannot be reached by keyboard alone", wanted)
		}
	}

	page.do(chromedp.Focus(chromedp.CSS(within("c-1", ".choice"))), chromedp.KeyEvent(" "))

	var ticked bool
	page.evaluate(`document.querySelector('.decision[data-decision="c-1"] .choice').checked`, &ticked)
	if !ticked {
		t.Error("an option focused by keyboard cannot be chosen by keyboard")
	}
}

func TestRenderingNeedsNoNetwork(t *testing.T) {
	t.Parallel()
	held := standing(t)
	address := held.serve(twoDecisionDocument)

	page := readerOver(t, browser.Open(t), ".send", ".decision")
	page.Intercepting("*", resolvingOnlyTheSurface(originOf(t, address)))
	page.do(chromedp.Navigate(address), chromedp.WaitReady(chromedp.CSS("body")))
	page.drawn()
	page.settled()

	page.waitFor(`document.fonts.status === 'loaded'`)
	page.waitFor(aCodeBlockIsHighlighted)

	var read struct {
		Face      bool `json:"face"`
		Display   bool `json:"display"`
		Mono      bool `json:"mono"`
		Diff      bool `json:"diff"`
		Highlight int  `json:"highlight"`
	}
	page.evaluate(`({
  face: document.fonts.check('16px "Manrope"'),
  display: document.fonts.check('40px "Cinzel"'),
  mono: document.fonts.check('16px "JetBrains Mono"'),
  diff: Array.from(document.querySelectorAll('ui-diff-block')).some((block) => block.drawnHunks.some((hunk) => hunk.rows.some((row) => row.right.kind === 'added'))),
  highlight: Array.from(document.querySelectorAll('ui-code-block')).filter((block) => block.highlighted).length,
})`, &read)

	if !read.Face || !read.Display || !read.Mono {
		t.Errorf("with no name resolution the fonts did not render: %+v", read)
	}
	if !read.Diff {
		t.Error("with no name resolution the diff did not render")
	}
	if read.Highlight == 0 {
		t.Error("with no name resolution the highlighting did not render")
	}

	nothingLeftTheMachine(t, address, page.Requests())
}

const aCodeBlockIsHighlighted = `Array.from(document.querySelectorAll('ui-code-block')).some((block) => block.highlighted)`

func resolvingOnlyTheSurface(origin string) browser.Reply {
	return func(ctx context.Context, target *chromedp.Target, paused *fetch.EventRequestPaused) error {
		if strings.HasPrefix(paused.Request.URL, origin+"/") {
			_, err := cdp.Call(ctx, target, fetch.ContinueRequest, fetch.ContinueRequestParams{RequestID: paused.RequestID})
			return err
		}
		_, err := cdp.Call(ctx, target, fetch.FailRequest, fetch.FailRequestParams{RequestID: paused.RequestID, ErrorReason: network.ErrorReasonNameNotResolved})
		return err
	}
}
