package surface_test

import (
	"slices"
	"testing"
	"time"

	"github.com/chromedp/cdproto/network"
	cdppage "github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/socrates-tools/socrates/internal/testing/browser"
)

const (
	lostSaying     = "Lost the connection"
	disconnected   = "Disconnected"
	reconnectLimit = 15 * time.Second
)

func (r *reader) goOffline(offline bool, reaching string) {
	r.t.Helper()

	r.Do(browser.Sending(network.EmulateNetworkConditionsByRule, network.EmulateNetworkConditionsByRuleParams{
		MatchedNetworkConditions: []*network.Conditions{{
			URLPattern:         reaching,
			Offline:            offline,
			DownloadThroughput: -1,
			UploadThroughput:   -1,
		}},
	}))
}

const keepEveryStreamOpened = `
	window.streamsOpened = []
	const Original = window.WebSocket
	window.WebSocket = class extends Original {
		constructor(...asked) {
			super(...asked)
			window.streamsOpened.push(this)
		}
	}`

func (r *reader) keepingItsStreams() {
	r.t.Helper()

	var address string
	r.Evaluate(`location.href`, &address)
	r.do(
		sending(cdppage.AddScriptToEvaluateOnNewDocument, cdppage.AddScriptToEvaluateOnNewDocumentParams{Source: keepEveryStreamOpened}),
		chromedp.Navigate(address),
		chromedp.WaitReady(chromedp.CSS("body")),
	)
	r.drawn()
	r.settled()
	r.WaitFor(`window.streamsOpened.length > 0 && window.streamsOpened.every((stream) => stream.readyState === WebSocket.OPEN)`)
}

func (r *reader) loseTheConnection() {
	r.t.Helper()

	r.goOffline(true, "http://127.0.0.1:*/*")
	r.Evaluate(`window.streamsOpened.forEach((stream) => stream.close()); true`, nil)
	r.WaitFor(`document.querySelector('.state').textContent.includes('` + lostSaying + `')`)
	r.goOffline(true, "")
}

func (r *reader) regainTheConnection() {
	r.t.Helper()
	r.goOffline(false, "")
}

func (r *reader) shortenEveryWaitToReconnect() {
	r.t.Helper()

	r.Evaluate(`
		window.waitsAsked = []
		const original = window.setTimeout.bind(window)
		window.setTimeout = (run, milliseconds, ...rest) => {
			if ([1000, 2000, 4000, 8000, 16000, 30000].includes(milliseconds)) {
				window.waitsAsked.push(milliseconds)
				return original(run, 0, ...rest)
			}
			return original(run, milliseconds, ...rest)
		}
		true`, nil)
}

func TestAPageWhoseSurfaceComesBackKeepsSayingWhereASentAnswerStands(t *testing.T) {
	// scenario: A page whose status was Sent returns to Sent when the surface comes back
	_, page := read(t, twoDecisionDocument)
	page.keepingItsStreams()

	page.Evaluate(chose("c-1", 0), nil)
	page.Click(".send")
	page.WaitFor(`document.querySelector('.status-said').textContent === 'Sent, waiting for a reply'`)
	sentSaying := page.stateSays()
	reconnected := len(page.Streams()) + 1

	page.loseTheConnection()
	page.WaitFor(`document.querySelector('.status-said').textContent === '` + disconnected + `'`)
	page.regainTheConnection()

	deadline := time.Now().Add(reconnectLimit)
	for len(page.Streams()) < reconnected && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	page.WaitFor(`document.querySelector('.status-said').textContent === 'Sent, waiting for a reply'`)

	if said := page.stateSays(); said != sentSaying {
		t.Errorf("the page says %q once the surface is back, want what it said before, %q", said, sentSaying)
	}
}

func TestAPageThatKeepsLosingTheSurfaceWaitsAStartingNearASecondDoublingToAboutThirtySeconds(t *testing.T) {
	// scenario: A page reconnects with a backoff that starts near a second and doubles to a cap near thirty seconds
	held, page := read(t, twoDecisionDocument)
	page.WaitForTheStream()
	page.shortenEveryWaitToReconnect()

	held.server.Stop()

	var asked []int
	for deadline := time.Now().Add(reconnectLimit); len(asked) < 8 && time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		page.Evaluate(`window.waitsAsked.slice(0, 8)`, &asked)
	}
	want := []int{1000, 2000, 4000, 8000, 16000, 30000, 30000, 30000}
	if !slices.Equal(asked, want) {
		t.Errorf("the page waited %v milliseconds between tries, want %v", asked, want)
	}
}
