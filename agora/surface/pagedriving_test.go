package surface_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/chromedp"
	"github.com/socrates-tools/socrates/agora/document"
	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/testing/browser"
)

type reader struct {
	*browser.Page
	t       *testing.T
	ready   string
	painted string
}

func aSurface(t *testing.T) *standing {
	t.Helper()

	home, err := surface.Home()
	if err != nil {
		t.Fatalf("resolving where the surface writes: %v", err)
	}
	server, err := surface.Serve(aPortTheOperatingSystemChooses, noIdleLimit)
	if err != nil {
		t.Fatalf("serving: %v", err)
	}
	t.Cleanup(server.Stop)
	return &standing{t: t, where: t.TempDir(), server: server, home: home}
}

func (s *standing) serve(raw string) string {
	s.t.Helper()
	return s.serveFrom(raw, s.where)
}

func (s *standing) serveFrom(raw, folder string) string {
	s.t.Helper()

	read, err := document.Read([]byte(raw))
	if err != nil {
		s.t.Fatalf("reading the document to serve: %v", err)
	}
	opened, err := s.server.Open(read, []byte(raw), folder)
	if err != nil {
		s.t.Fatalf("opening a session on the surface: %v", err)
	}
	s.session, s.token = opened.Session, opened.Token
	return s.under("")
}

func (s *standing) serveAgain(raw string) string {
	s.t.Helper()
	return s.serveOnto(s.session, raw)
}

func (s *standing) serveOnto(session, raw string) string {
	s.t.Helper()

	read, err := document.Read([]byte(raw))
	if err != nil {
		s.t.Fatalf("reading the document to serve: %v", err)
	}
	if err := s.server.Revise(session, read, []byte(raw), ""); err != nil {
		s.t.Fatalf("serving a new document onto session %s: %v", session, err)
	}
	return s.at(surface.SessionPrefix + session)
}

func (s *standing) record() surface.Record {
	return surface.Record{Address: s.server.Address(), Token: s.server.Control()}
}

func (s *standing) awaiting(within time.Duration) (surface.Answered, bool) {
	s.t.Helper()
	return s.awaitingOn(s.session, within)
}

func (s *standing) awaitingOn(session string, within time.Duration) (surface.Answered, bool) {
	s.t.Helper()

	read, arrived, err := surface.Reach(s.record()).Await(context.Background(), session, within)
	if err != nil {
		s.t.Fatalf("waiting on the surface: %v", err)
	}
	return read, arrived
}

func (s *standing) end(session string) {
	s.t.Helper()

	if err := surface.Reach(s.record()).End(context.Background(), session); err != nil {
		s.t.Fatalf("ending session %s: %v", session, err)
	}
}

func (s *standing) polledAnswer() surface.Answered {
	s.t.Helper()

	answered, arrived := s.awaiting(5 * time.Second)
	if !arrived {
		s.t.Fatal("waiting on the surface collected nothing")
	}
	return answered
}

func read(t *testing.T, raw string) (*standing, *reader) {
	t.Helper()

	held := aSurface(t)
	return held, opening(t, held.serve(raw))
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
	held.Navigate(address)
	held.drawn()
	held.settled()
	return held
}

func openingAt(t *testing.T, raw string, width, height int) *reader {
	t.Helper()

	held := aSurface(t)
	page := readerOver(t, browser.Open(t), ".send", ".decision")
	page.Size(int64(width), int64(height))
	page.Navigate(held.serve(raw))
	page.drawn()
	page.settled()
	return page
}

func readerOver(t *testing.T, page *browser.Page, ready, painted string) *reader {
	t.Helper()
	return &reader{Page: page, t: t, ready: ready, painted: painted}
}

func (r *reader) drawn() {
	r.t.Helper()
	r.WaitFor("!!document.querySelector('" + r.ready + "')")
	r.Evaluate(`new Promise((settled) => requestAnimationFrame(() => requestAnimationFrame(() => document.fonts.ready.then(settled))))`, nil, browser.AwaitingThePromise)
}

func (r *reader) settled() {
	r.t.Helper()
	r.WaitFor("!!document.querySelector('" + r.painted + "') && !!window.getComputedStyle(document.body).backgroundColor")
}

func (r *reader) says(words string) bool {
	r.t.Helper()

	var held bool
	r.Evaluate(`document.querySelector('.surface').textContent.includes(`+jsonOf(r.t, words)+`)`, &held)
	return held
}

func chose(decision string, option int) string {
	return fmt.Sprintf(`document.querySelector('.decision[data-decision="%s"] .choice[value="%d"]').click()`, decision, option)
}

func declined(decision string) string {
	return fmt.Sprintf(`document.querySelector('.decision[data-decision="%s"] .decline').click()`, decision)
}

func inDecision(decision, selector string) string {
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

func (r *reader) do(actions ...chromedp.Action[chromedp.Void]) {
	r.t.Helper()

	if err := chromedp.Do(r.Context, actions...); err != nil {
		r.t.Fatalf("driving the page: %v", err)
	}
}

func sending[P, R any](command cdp.Command[P, R], params P) chromedp.Action[chromedp.Void] {
	return chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
		_, err := cdp.Call(ctx, target, command, params)
		return err
	})
}

func asWritten(t *testing.T, document sketch) string {
	t.Helper()

	raw, err := json.Marshal(document)
	if err != nil {
		t.Fatalf("writing the document: %v", err)
	}
	return string(raw)
}

func openingAlongside(t *testing.T, first *reader, address string) *reader {
	t.Helper()

	held := readerOver(t, first.Page.OpenAlongside(t), first.ready, first.painted)
	held.Navigate(address)
	held.drawn()
	held.settled()
	return held
}

type sketch = map[string]any

func (s *standing) surfaceHome() string {
	return s.home
}

func openingSized(t *testing.T, address string, width, height int) *reader {
	t.Helper()
	return openingForSized(t, address, ".send", ".decision", width, height)
}

func openingNothingToAnswerSized(t *testing.T, address string, width, height int) *reader {
	t.Helper()
	return openingForSized(t, address, ".nothing-said", ".nothing-said", width, height)
}

func openingForSized(t *testing.T, address, ready, painted string, width, height int) *reader {
	t.Helper()

	held := readerOver(t, browser.Open(t), ready, painted)
	held.Size(int64(width), int64(height))
	held.Navigate(address)
	held.drawn()
	held.settled()
	return held
}

func (s *standing) printedByAPoll() string {
	s.t.Helper()

	written, err := json.MarshalIndent(s.polledAnswer(), "", "  ")
	if err != nil {
		s.t.Fatalf("writing what a poll collected: %v", err)
	}
	return string(written)
}
