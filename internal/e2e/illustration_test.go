package e2e_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

const probingDrawing = `<!doctype html>
<html><body>
<p id="total">$1,240.00</p>
<script>
document.getElementById('total').dataset.ran = 'yes';
const probe = 'PROBEURL';
const attempt = async (result, name, work) => {
  try { result[name] = await work(); } catch (error) { result[name] = 'threw ' + error.name; }
};
const report = async () => {
  const result = { ran: document.getElementById('total').dataset.ran, text: document.getElementById('total').textContent };
  await attempt(result, 'parentDocument', () => { parent.document.title; return 'read'; });
  await attempt(result, 'token', () => parent.document.body.dataset.token);
  await attempt(result, 'cookie', () => document.cookie);
  await attempt(result, 'localStorage', () => localStorage.getItem('x'));
  await attempt(result, 'sessionStorage', () => sessionStorage.getItem('x'));
  await attempt(result, 'fetch', async () => { await fetch(probe + '/probe/fetch'); return 'fetched'; });
  await attempt(result, 'socket', () => new Promise((resolve) => {
    const socket = new WebSocket(probe.replace('http', 'ws') + '/probe/socket');
    socket.onopen = () => resolve('opened');
    socket.onerror = () => resolve('errored');
    setTimeout(() => resolve('silent'), 1500);
  }));
  await attempt(result, 'beacon', () => String(navigator.sendBeacon(probe + '/probe/beacon', 'x')));
  await attempt(result, 'form', () => {
    const form = document.createElement('form');
    form.method = 'post';
    form.action = probe + '/probe/form';
    document.body.append(form);
    form.submit();
    return 'submitted';
  });
  await attempt(result, 'navigate', () => { top.location = probe + '/probe/navigated'; return 'navigated'; });
  await attempt(result, 'popup', () => (window.open(probe + '/probe/popup') === null ? 'blocked' : 'opened'));
  await new Promise((resolve) => setTimeout(resolve, 400));
  result.admitted = String(window.fromAdmitted);
  result.elsewhere = String(window.fromElsewhere);
  return result;
};
let reporting = null;
window.addEventListener('message', async () => { reporting ||= report(); parent.postMessage(await reporting, '*'); });
</script>
</body></html>`

var drawingThatReports = strings.Replace(probingDrawing, "PROBEURL", "http://127.0.0.1:1", 1)

const frameOfC1 = `document.querySelector('.decision[data-decision="c-1"] iframe.drawing')`

func (s *standIn) record(request *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hosts = append(s.hosts, request.Host+request.URL.Path)
}

func aProbedDrawing(t *testing.T, held *surfaced, name string) *standIn {
	t.Helper()

	reached := &standIn{}
	elsewhere := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		reached.record(request)
		writer.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(elsewhere.Close)

	aDrawing(t, held, name, strings.Replace(probingDrawing, "PROBEURL", elsewhere.URL, 1))
	return reached
}

func aDrawing(t *testing.T, held *surfaced, name, contents string) {
	t.Helper()

	path := filepath.Join(held.where, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("making the folder of %s: %v", name, err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("writing the drawing %s: %v", name, err)
	}
}

func illustrating(t *testing.T, base, path string) string {
	t.Helper()

	var written map[string]any
	if err := json.Unmarshal([]byte(base), &written); err != nil {
		t.Fatalf("reading the document: %v", err)
	}
	written["decisions"].([]any)[0].(map[string]any)["illustration"] = map[string]any{"path": path}

	raw, err := json.Marshal(written)
	if err != nil {
		t.Fatalf("writing the document: %v", err)
	}
	return string(raw)
}

func (r *reader) askTheDrawing() map[string]any {
	r.t.Helper()

	r.evaluate(`window.__reports = []; window.addEventListener('message', (event) => {
  if (event.source === `+frameOfC1+`.contentWindow && typeof event.data === 'object') window.__reports.push(event.data);
}); true`, nil)
	r.waitFor(`(() => { ` + frameOfC1 + `.contentWindow.postMessage('report', '*'); return window.__reports.length > 0; })()`)

	var reports []map[string]any
	r.evaluate(`window.__reports`, &reports)
	return reports[0]
}

func TestADrawingIsShownOnItsCardWithItsOwnScriptHavingRun(t *testing.T) {
	// scenario: A document naming an illustration by a path relative to its own folder is served
	t.Parallel()
	held := standing(t)
	aDrawing(t, held, "drawings/q3.html", drawingThatReports)

	page := opening(t, held.serve(illustrating(t, oneDecisionDocument, "drawings/q3.html")))
	page.waitFor(frameOfC1 + `.getBoundingClientRect().height > 0`)

	var framed struct {
		Sandbox string  `json:"sandbox"`
		Width   float64 `json:"width"`
		Height  float64 `json:"height"`
	}
	page.evaluate(`({ sandbox: `+frameOfC1+`.getAttribute('sandbox'), width: `+frameOfC1+`.getBoundingClientRect().width, height: `+frameOfC1+`.getBoundingClientRect().height })`, &framed)
	if framed.Sandbox != "allow-scripts" {
		t.Errorf("the frame is sandboxed with %q, want allow-scripts alone", framed.Sandbox)
	}
	if framed.Width < 100 || framed.Height <= 0 {
		t.Errorf("the frame is drawn %vx%v, so the card shows no drawing", framed.Width, framed.Height)
	}

	reported := page.askTheDrawing()
	if reported["ran"] != "yes" || reported["text"] != "$1,240.00" {
		t.Errorf("the drawing reports %v, want its own script to have run over its own markup", reported)
	}
}

func TestADrawingsScriptCannotReachThePageOrAnythingOutside(t *testing.T) {
	// scenario: A drawing's script cannot read the page, send anything out or move the page
	t.Parallel()
	held := standing(t)
	probed := aProbedDrawing(t, held, "q3.html")
	address := held.serve(illustrating(t, oneDecisionDocument, "q3.html"))
	page := opening(t, address)

	reported := page.askTheDrawing()

	for _, reads := range []string{"parentDocument", "token", "cookie", "localStorage", "sessionStorage"} {
		if reported[reads] != "threw SecurityError" {
			t.Errorf("the drawing's attempt to read %s came back %v, want a SecurityError", reads, reported[reads])
		}
	}
	if fetched, _ := reported["fetch"].(string); !strings.HasPrefix(fetched, "threw") {
		t.Errorf("the drawing's fetch came back %v, want a refusal", reported["fetch"])
	}
	if reported["socket"] == "opened" {
		t.Error("the drawing opened a socket")
	}
	if reported["popup"] != "blocked" {
		t.Errorf("the drawing's popup came back %v, want blocked", reported["popup"])
	}

	if asked := probed.reached(); len(asked) != 0 {
		t.Errorf("something reached %v on the drawing's behalf, and nothing a drawing holds may leave it", asked)
	}

	var where string
	page.evaluate(`location.href`, &where)
	if where != address {
		t.Errorf("the drawing moved the page to %q from %q", where, address)
	}
	var kept bool
	page.evaluate(`!!`+frameOfC1, &kept)
	if !kept {
		t.Error("the drawing took its own card away")
	}
}

type standIn struct {
	mu    sync.Mutex
	hosts []string
}

func (s *standIn) reached() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.hosts)
}
