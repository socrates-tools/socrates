package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	devtoolsbrowser "github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/log"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

const blockedByThePolicy = "has been blocked"

type Page struct {
	t        *testing.T
	Context  context.Context
	requests *recorded
	refused  *recorded
	streams  *recorded
	opened   *recorded
	rules    *rules
	width    int64
	height   int64
}

type recorded struct {
	mu       sync.Mutex
	reaching []string
	arrival  chan struct{}
}

func (r *recorded) note(url string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reaching = append(r.reaching, url)
	if r.arrival != nil {
		close(r.arrival)
		r.arrival = nil
	}
}

func (r *recorded) changed() <-chan struct{} {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.arrival == nil {
		r.arrival = make(chan struct{})
	}
	return r.arrival
}

func (r *recorded) all() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.reaching...)
}

func watching(t *testing.T, tab context.Context) *Page {
	t.Helper()

	page := &Page{t: t, Context: tab, requests: &recorded{}, refused: &recorded{}, streams: &recorded{}, opened: &recorded{}, rules: &rules{}}
	requested := chromedp.Events(tab, network.RequestWillBeSent)
	logged := chromedp.Events(tab, log.EntryAdded)
	streamed := chromedp.Events(tab, network.WebSocketCreated)
	upgraded := chromedp.Events(tab, network.WebSocketHandshakeResponseReceived)
	go func() {
		for held, err := range requested {
			if err != nil {
				return
			}
			page.requests.note(held.Request.URL)
		}
	}()
	go func() {
		for held, err := range logged {
			if err != nil {
				return
			}
			if held.Entry.Source == log.EntrySourceSecurity {
				page.refused.note(held.Entry.Text)
			}
		}
	}()
	go func() {
		for held, err := range streamed {
			if err != nil {
				return
			}
			page.streams.note(held.URL)
		}
	}()
	go func() {
		for held, err := range upgraded {
			if err != nil {
				return
			}
			page.opened.note(strconv.Itoa(int(held.Response.Status)))
		}
	}()
	return page
}

type Step = func(ctx context.Context, target *chromedp.Target) (chromedp.Void, error)

func Sending[P, R any](command cdp.Command[P, R], params P) Step {
	return func(ctx context.Context, target *chromedp.Target) (chromedp.Void, error) {
		_, err := cdp.Call(ctx, target, command, params)
		return chromedp.Void{}, err
	}
}

func (p *Page) OpenAlongside(t *testing.T) *Page {
	t.Helper()

	tab, releaseTab := chromedp.NewContext(p.Context)
	t.Cleanup(releaseTab)

	page := watching(t, tab)
	page.Do(
		Sending(network.Enable, network.EnableParams{}),
		Sending(log.Enable, cdp.Empty{}),
	)
	if p.width > 0 {
		page.Size(p.width, p.height)
	}
	return page
}

func (p *Page) Do(steps ...Step) {
	p.t.Helper()

	for _, step := range steps {
		if err := chromedp.Do(p.Context, step); err != nil {
			p.t.Fatalf("driving the page: %v", err)
		}
	}
}

func (p *Page) Navigate(address string) {
	p.t.Helper()
	p.Do(chromedp.Navigate(address), chromedp.WaitReady(chromedp.CSS("body")))
}

func (p *Page) Evaluate(expression string, into any, options ...chromedp.EvaluateOption) {
	p.t.Helper()

	if into == nil {
		if _, err := chromedp.Run(p.Context, chromedp.Evaluate[chromedp.Void](expression, options...)); err != nil {
			p.t.Fatalf("driving the page: %v", err)
		}
		return
	}
	returned, err := chromedp.Run(p.Context, chromedp.Evaluate[[]byte](expression, options...))
	if err != nil {
		p.t.Fatalf("driving the page: %v", err)
	}
	if len(returned) == 0 {
		returned = []byte("null")
	}
	if err := json.Unmarshal(returned, into); err != nil {
		p.t.Fatalf("reading what the page returned for %s: %v", expression, err)
	}
}

func AwaitingThePromise(asked *runtime.EvaluateParams) {
	asked.AwaitPromise = new(true)
}

func (p *Page) WaitFor(expression string) {
	p.t.Helper()

	if _, err := chromedp.Run(p.Context, chromedp.Poll[bool](expression)); err != nil {
		p.t.Fatalf("waiting for %s: %v", expression, err)
	}
}

func (p *Page) Reload() {
	p.t.Helper()
	p.Do(chromedp.Reload(), chromedp.WaitReady(chromedp.CSS("body")))
}

func (p *Page) Click(selector string) {
	p.t.Helper()
	p.Do(chromedp.Click(chromedp.CSS(selector), chromedp.NodeVisible))
}

func (p *Page) ClickAt(x, y float64) {
	p.t.Helper()
	p.Do(chromedp.MouseClickXY(x, y))
}

func (p *Page) Press(keys string) {
	p.t.Helper()
	p.Do(chromedp.KeyEvent(keys))
}

func (p *Page) Focus(selector string) {
	p.t.Helper()
	selected, err := json.Marshal(selector)
	if err != nil {
		p.t.Fatalf("writing the selector %q: %v", selector, err)
	}
	p.Evaluate(`document.querySelector(`+string(selected)+`).focus(); true`, nil)
}

func (p *Page) Write(selector, words string) {
	p.t.Helper()
	p.Focus(selector)
	p.Press(words)
}

func (p *Page) ContextID() cdp.BrowserContextID {
	return chromedp.FromContext(p.Context).BrowserContextID
}

func (p *Page) AllowTheClipboard() {
	p.t.Helper()

	for _, name := range []string{"clipboard-write", "clipboard-read"} {
		p.Do(Sending(devtoolsbrowser.SetPermission, devtoolsbrowser.SetPermissionParams{
			Permission:       &devtoolsbrowser.PermissionDescriptor{Name: name},
			Setting:          devtoolsbrowser.PermissionSettingGranted,
			BrowserContextID: p.ContextID(),
		}))
	}
}

func (p *Page) Screenshot() []byte {
	p.t.Helper()

	shot, err := chromedp.Run(p.Context, chromedp.CaptureScreenshot())
	if err != nil {
		p.t.Fatalf("capturing what the page painted: %v", err)
	}
	return shot
}

func (p *Page) Prefer(colourScheme string) {
	p.t.Helper()
	p.Do(Sending(emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{Features: []*emulation.MediaFeature{
		{Name: "prefers-color-scheme", Value: colourScheme},
	}}))
}

func (p *Page) Size(width, height int64) {
	p.t.Helper()
	p.width, p.height = width, height
	p.Do(chromedp.EmulateViewport(width, height))
}

func (p *Page) Resize(width, height int64) {
	p.t.Helper()
	p.Size(width, height)
	p.WaitFor(fmt.Sprintf(`window.innerWidth === %d && window.innerHeight === %d`, width, height))
	p.Evaluate(`new Promise((settled) => requestAnimationFrame(() => requestAnimationFrame(settled)))`, nil, AwaitingThePromise)
}

func (p *Page) WaitForTheStream() {
	p.t.Helper()

	upgraded := strconv.Itoa(http.StatusSwitchingProtocols)
	for {
		arrival := p.opened.changed()
		if slices.Contains(p.opened.all(), upgraded) {
			return
		}
		select {
		case <-p.Context.Done():
			p.t.Fatalf("the page never opened its stream: it asked for %v", p.streams.all())
		case <-arrival:
		}
	}
}

func (p *Page) Streams() []string {
	return p.streams.all()
}

func (p *Page) StreamHandshakes() []string {
	return p.opened.all()
}

func (p *Page) Requests() []string {
	return p.requests.all()
}

func (p *Page) Violations() []string {
	var held []string
	for _, said := range p.refused.all() {
		if strings.Contains(said, blockedByThePolicy) {
			held = append(held, said)
		}
	}
	return held
}

type Reply func(ctx context.Context, target *chromedp.Target, paused *fetch.EventRequestPaused) error

type rule struct {
	pattern string
	reply   Reply
}

type rules struct {
	mu      sync.Mutex
	held    []rule
	started bool
}

func (r *rules) replyTo(address string) (Reply, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, held := range slices.Backward(r.held) {
		if matches(held.pattern, address) {
			return held.reply, true
		}
	}
	return nil, false
}

func matches(pattern, address string) bool {
	if prefix, wildcard := strings.CutSuffix(pattern, "*"); wildcard {
		return strings.HasPrefix(address, prefix)
	}
	return pattern == address
}

func (p *Page) Intercepting(urlPattern string, reply Reply) {
	p.t.Helper()

	p.rules.mu.Lock()
	p.rules.held = append(p.rules.held, rule{pattern: urlPattern, reply: reply})
	patterns := make([]*fetch.RequestPattern, 0, len(p.rules.held))
	for _, held := range p.rules.held {
		patterns = append(patterns, &fetch.RequestPattern{URLPattern: held.pattern})
	}
	listen := !p.rules.started
	p.rules.started = true
	p.rules.mu.Unlock()

	if listen {
		paused := chromedp.Events(p.Context, fetch.RequestPaused)
		go func() {
			for held, err := range paused {
				if err != nil {
					return
				}
				go p.answer(&held)
			}
		}()
	}
	p.Do(Sending(fetch.Enable, fetch.EnableParams{Patterns: patterns}))
}

func (p *Page) answer(paused *fetch.EventRequestPaused) {
	reply, found := p.rules.replyTo(paused.Request.URL)
	run := func(ctx context.Context, target *chromedp.Target) error {
		if !found {
			_, err := cdp.Call(ctx, target, fetch.ContinueRequest, fetch.ContinueRequestParams{RequestID: paused.RequestID})
			return err
		}
		return reply(ctx, target, paused)
	}
	_ = chromedp.Do(p.Context, chromedp.Func(run))
}

func Refusing(status int64) Reply {
	return Fulfilling(status, "text/plain", "")
}

func Fulfilling(status int64, contentType, body string) Reply {
	return func(ctx context.Context, target *chromedp.Target, paused *fetch.EventRequestPaused) error {
		_, err := cdp.Call(ctx, target, fetch.FulfillRequest, fetch.FulfillRequestParams{
			RequestID:       paused.RequestID,
			ResponseCode:    status,
			ResponseHeaders: []*fetch.HeaderEntry{{Name: "Content-Type", Value: contentType}},
			Body:            []byte(body),
		})
		return err
	}
}

func LeftUnanswered() Reply {
	return func(context.Context, *chromedp.Target, *fetch.EventRequestPaused) error {
		return nil
	}
}
