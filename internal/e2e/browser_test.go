package e2e_test

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/socrates-tools/socrates/internal/testing/browser"
	"net/url"
	"strings"
	"testing"
)

type reader struct {
	*browser.Page
	t       *testing.T
	context context.Context
	ready   string
	painted string
}

func opening(t *testing.T, address string) *reader {
	t.Helper()
	return openingFor(t, address, ".send", ".decision")
}

func openingNothingToAnswer(t *testing.T, address string) *reader {
	t.Helper()
	return openingFor(t, address, ".nothing-said", ".nothing-said")
}

func openingFor(t *testing.T, address, ready, painted string) *reader {
	t.Helper()

	held := readerOver(t, browser.Open(t), ready, painted)
	held.do(chromedp.Navigate(address), chromedp.WaitReady(chromedp.CSS("body")))
	held.drawn()
	held.settled()
	return held
}

func readerOver(t *testing.T, page *browser.Page, ready, painted string) *reader {
	t.Helper()
	return &reader{Page: page, t: t, context: page.Context, ready: ready, painted: painted}
}

func openingAlongside(t *testing.T, first *reader, address string) *reader {
	t.Helper()

	held := readerOver(t, first.OpenAlongside(t), first.ready, first.painted)
	held.do(chromedp.Navigate(address), chromedp.WaitReady(chromedp.CSS("body")))
	held.drawn()
	held.settled()
	return held
}

func sending[P, R any](command cdp.Command[P, R], params P) chromedp.Action[chromedp.Void] {
	return chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
		_, err := cdp.Call(ctx, target, command, params)
		return err
	})
}

func (r *reader) do(actions ...chromedp.Action[chromedp.Void]) {
	r.t.Helper()

	if err := chromedp.Do(r.context, actions...); err != nil {
		r.t.Fatalf("driving the page: %v", err)
	}
}

func (r *reader) drawn() {
	r.t.Helper()
	r.waitFor("!!document.querySelector('" + r.ready + "')")
	r.evaluate(`new Promise((settled) => requestAnimationFrame(() => requestAnimationFrame(() => document.fonts.ready.then(settled))))`, nil, awaitingThePromise)
}

func (r *reader) settled() {
	r.t.Helper()
	r.waitFor("!!document.querySelector('" + r.painted + "') && !!window.getComputedStyle(document.body).backgroundColor")
}

func (r *reader) click(selector string) {
	r.t.Helper()
	r.do(chromedp.Click(chromedp.CSS(selector), chromedp.NodeVisible))
}

func (r *reader) clickAt(x, y float64) {
	r.t.Helper()
	r.do(chromedp.MouseClickXY(x, y))
}

func (r *reader) focus(selector string) {
	r.t.Helper()
	r.evaluate(`document.querySelector(`+jsonOf(r.t, selector)+`).focus(); true`, nil)
}

func (r *reader) write(selector, words string) {
	r.t.Helper()
	r.focus(selector)
	r.do(chromedp.KeyEvent(words))
}

func (r *reader) evaluate(expression string, into any, options ...chromedp.EvaluateOption) {
	r.t.Helper()

	if into == nil {
		if _, err := chromedp.Run(r.context, chromedp.Evaluate[chromedp.Void](expression, options...)); err != nil {
			r.t.Fatalf("driving the page: %v", err)
		}
		return
	}
	returned, err := chromedp.Run(r.context, chromedp.Evaluate[[]byte](expression, options...))
	if err != nil {
		r.t.Fatalf("driving the page: %v", err)
	}
	if len(returned) == 0 {
		returned = []byte("null")
	}
	if err := json.Unmarshal(returned, into); err != nil {
		r.t.Fatalf("reading what the page returned for %s: %v", expression, err)
	}
}

func awaitingThePromise(asked *runtime.EvaluateParams) {
	asked.AwaitPromise = new(true)
}

func (r *reader) waitFor(expression string) {
	r.t.Helper()

	if _, err := chromedp.Run(r.context, chromedp.Poll[bool](expression)); err != nil {
		r.t.Fatalf("waiting for %s: %v", expression, err)
	}
}

func (r *reader) says(words string) bool {
	r.t.Helper()

	var held bool
	r.evaluate(`document.querySelector('.surface').textContent.includes(`+jsonOf(r.t, words)+`)`, &held)
	return held
}

func (r *reader) narrow(width, height int64) {
	r.t.Helper()
	r.do(chromedp.EmulateViewport(width, height))
	r.waitFor(fmt.Sprintf(`window.innerWidth === %d && window.innerHeight === %d`, width, height))
	r.evaluate(`new Promise((settled) => requestAnimationFrame(() => requestAnimationFrame(settled)))`, nil, awaitingThePromise)
}

func chose(decision string, option int) string {
	return fmt.Sprintf(`document.querySelector('.decision[data-decision="%s"] .choice[value="%d"]').click()`, decision, option)
}

func within(decision, selector string) string {
	return fmt.Sprintf(`.decision[data-decision="%s"] %s`, decision, selector)
}

func reachedThePage(decision string) string {
	return fmt.Sprintf(`!!document.querySelector('.decision[data-decision="%s"]')`, decision)
}

func nothingLeftTheMachine(t *testing.T, address string, reaching []string) {
	t.Helper()

	origin := originOf(t, address)
	for _, asked := range reaching {
		if !strings.HasPrefix(asked, origin+"/") && !strings.HasPrefix(asked, "data:") {
			t.Errorf("the page requested %q, and every request it issues resolves to the surface itself", asked)
		}
	}
	if len(reaching) < 3 {
		t.Errorf("the page issued %d requests, and a check that saw almost nothing would pass forever: %v", len(reaching), reaching)
	}
}

func originOf(t *testing.T, address string) string {
	t.Helper()

	read, err := url.Parse(address)
	if err != nil {
		t.Fatalf("reading the address the page was served at: %v", err)
	}
	return read.Scheme + "://" + read.Host
}

func jsonOf(t *testing.T, value string) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}
