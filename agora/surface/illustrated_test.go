package surface_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/chromedp/chromedp"
	"github.com/socrates-tools/socrates/internal/testing/browser"
)

const reportingTheDrawing = `window.addEventListener('message', (event) => {
  if (event.source !== parent) return;
  parent.postMessage(REPORT, '*');
});`

func aDrawingReporting(body, report string) string {
	return `<!doctype html><html><body>` + body + `<script>` + strings.Replace(reportingTheDrawing, "REPORT", report, 1) + `</script></body></html>`
}

func (r *reader) askTheDrawing() map[string]any {
	r.t.Helper()

	r.Evaluate(`window.__reports = []; window.addEventListener('message', (event) => {
  if (event.source === `+frameOfC1+`.contentWindow && typeof event.data === 'object') window.__reports.push(event.data);
}); true`, nil)
	r.WaitFor(`(() => { ` + frameOfC1 + `.contentWindow.postMessage('report', '*'); return window.__reports.length > 0; })()`)

	var reports []map[string]any
	r.Evaluate(`window.__reports`, &reports)
	return reports[0]
}

func TestADrawingLoadsAScriptFromAnAdmittedOriginAndNotFromAnyOther(t *testing.T) {
	// scenario: A drawing loads a script from an admitted CDN origin and is refused one from another
	var mu sync.Mutex
	var asked []string
	cdn := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		mu.Lock()
		asked = append(asked, request.Host)
		mu.Unlock()

		writer.Header().Set("content-type", "text/javascript")
		if strings.HasPrefix(request.Host, "cdnjs.cloudflare.com") {
			_, _ = io.WriteString(writer, `window.fromAdmitted = 'loaded';`)
			return
		}
		_, _ = io.WriteString(writer, `window.fromElsewhere = 'loaded';`)
	}))
	t.Cleanup(cdn.Close)
	port := cdn.Listener.Addr().(*net.TCPAddr).Port

	held := aSurface(t)
	aDrawing(t, held, "q3.html", `<!doctype html><html><body><p id="total">drawn</p>
<script src="https://cdnjs.cloudflare.com/lib.js"></script>
<script src="https://cdn.not-admitted.test/lib.js"></script>
<script>
window.addEventListener('message', (event) => {
  if (event.source !== parent) return;
  parent.postMessage({ admitted: String(window.fromAdmitted), elsewhere: String(window.fromElsewhere) }, '*');
});
</script></body></html>`)
	address := held.serve(illustrating(t, oneDecisionDocument, "q3.html"))

	own, err := browser.Launch(
		chromedp.IgnoreCertErrors,
		chromedp.Flag("host-resolver-rules", fmt.Sprintf("MAP cdnjs.cloudflare.com 127.0.0.1:%[1]d, MAP cdn.not-admitted.test 127.0.0.1:%[1]d, MAP * ~NOTFOUND, EXCLUDE 127.0.0.1", port)),
	)
	if err != nil {
		t.Fatalf("starting a browser that resolves the two origins to the stand-in: %v", err)
	}
	t.Cleanup(own.Close)

	page := readerOver(t, own.Open(t), ".send", ".decision")
	page.Navigate(address)
	page.drawn()
	page.settled()

	reported := page.askTheDrawing()

	if reported["admitted"] != "loaded" {
		t.Errorf("the script from an admitted origin did not load: %v", reported)
	}
	if reported["elsewhere"] != "undefined" {
		t.Errorf("the script from an origin that is not admitted loaded: %v", reported)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, host := range asked {
		if strings.HasPrefix(host, "cdn.not-admitted.test") {
			t.Errorf("the browser asked %s for a script, and a policy that refuses it asks nothing", host)
		}
	}
	if !slices.ContainsFunc(asked, func(host string) bool { return strings.HasPrefix(host, "cdnjs.cloudflare.com") }) {
		t.Errorf("the stand-in for the admitted origin was never asked: %v", asked)
	}
}

func TestTheIllustrationRouteOpenedOnItsOwnStillRunsTheDrawingSandboxed(t *testing.T) {
	// scenario: Opening the illustration route on its own still runs the drawing sandboxed
	held := aSurface(t)
	aDrawing(t, held, "q3.html", `<!doctype html><body><p id="total">on its own</p><script>
let kept = 'readable';
try { localStorage.getItem('x'); } catch (error) { kept = error.name; }
document.getElementById('total').dataset.storage = kept;
document.getElementById('total').dataset.origin = window.origin;
</script></body>`)
	address := held.serve(illustrating(t, oneDecisionDocument, "q3.html"))

	page := openingFor(t, address+"/illustrations/c-1/q3.html", "#total", "#total")

	var read struct {
		Storage string `json:"storage"`
		Origin  string `json:"origin"`
	}
	page.Evaluate(`({ storage: document.getElementById('total').dataset.storage, origin: document.getElementById('total').dataset.origin })`, &read)

	if read.Storage != "SecurityError" || read.Origin != "null" {
		t.Errorf("the drawing opened on its own ran with storage %q and origin %q, want the sandbox's SecurityError and the opaque origin", read.Storage, read.Origin)
	}
}

func TestServingTheSameDocumentAgainShowsTheEditedDrawing(t *testing.T) {
	// scenario: Editing the HTML file and serving the same document again shows the edited drawing
	held := aSurface(t)
	drawn := func(total string) string {
		return aDrawingReporting(`<p id="total">`+total+`</p>`, `{ text: document.getElementById('total').textContent }`)
	}
	aDrawing(t, held, "q3.html", drawn("$1,240.00"))
	document := illustrating(t, oneDecisionDocument, "q3.html")

	page := opening(t, held.serve(document))
	if reported := page.askTheDrawing(); reported["text"] != "$1,240.00" {
		t.Fatalf("the first drawing reports %v", reported)
	}

	aDrawing(t, held, "q3.html", drawn("$9,999.00"))
	held.serveAgain(document)
	page.WaitFor(`document.body.dataset.revision === '2'`)

	if reported := page.askTheDrawing(); reported["text"] != "$9,999.00" {
		t.Errorf("after serving again the drawing reports %v, want the edited file", reported["text"])
	}
}

const drawingWithItsFiles = `<!doctype html>
<html><head>
<link rel="stylesheet" href="css/site.css">
</head><body>
<div class="shots"><img id="before" src="shots/before.png" alt="before"><img id="after" src="shots/after.png" alt="after"></div>
<p id="imported">imported</p>
<p id="backed">backed</p>
<script>
const loaded = (image) => new Promise((resolve) => { image.onload = () => resolve(image.naturalWidth); image.onerror = () => resolve(0); if (image.complete) resolve(image.naturalWidth); });
const backgroundOf = (id) => new Promise((resolve) => {
  const named = getComputedStyle(document.getElementById(id)).backgroundImage;
  const address = named.slice(named.indexOf('"') + 1, named.lastIndexOf('"'));
  const image = new Image();
  image.onload = () => resolve(image.naturalWidth);
  image.onerror = () => resolve(0);
  image.src = address;
});
window.addEventListener('message', async () => {
  parent.postMessage({
    before: await loaded(document.getElementById('before')),
    after: await loaded(document.getElementById('after')),
    appliedColour: getComputedStyle(document.getElementById('backed')).color,
    importedColour: getComputedStyle(document.getElementById('imported')).color,
    backgroundWidth: await backgroundOf('backed'),
  }, '*');
});
</script>
</body></html>`

func aScreenshot(t *testing.T, held *standing, name string, shade color.RGBA) {
	t.Helper()

	picture := image.NewRGBA(image.Rect(0, 0, 160, 100))
	for x := range 160 {
		for y := range 100 {
			picture.Set(x, y, shade)
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, picture); err != nil {
		t.Fatalf("encoding the screenshot %s: %v", name, err)
	}

	path := filepath.Join(held.where, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("making the folder of %s: %v", name, err)
	}
	if err := os.WriteFile(path, encoded.Bytes(), 0o644); err != nil {
		t.Fatalf("writing the screenshot %s: %v", name, err)
	}
}

func TestADrawingShowsItsTwoScreenshotsAndAppliesTheStylesheetItLinks(t *testing.T) {
	// scenario: A drawing showing two PNG screenshots side by side, referenced relatively, renders both on its card
	// scenario: A stylesheet the HTML links, its url background and its import are all copied and applied
	held := aSurface(t)
	aScreenshot(t, held, "drawings/shots/before.png", color.RGBA{R: 200, A: 255})
	aScreenshot(t, held, "drawings/shots/after.png", color.RGBA{G: 200, A: 255})
	aScreenshot(t, held, "drawings/img/backdrop.png", color.RGBA{B: 200, A: 255})
	aDrawing(t, held, "drawings/q3.html", drawingWithItsFiles)
	aDrawing(t, held, "drawings/css/site.css", `@import "imported.css"; #backed { color: rgb(1, 2, 3); background: url("../img/backdrop.png") }`)
	aDrawing(t, held, "drawings/css/imported.css", `#imported { color: rgb(4, 5, 6) }`)

	page := opening(t, held.serve(illustrating(t, oneDecisionDocument, "drawings/q3.html")))
	reported := page.askTheDrawing()

	for _, shown := range []string{"before", "after"} {
		if width, _ := reported[shown].(float64); width != 160 {
			t.Errorf("the %s screenshot is %v pixels wide in the frame, want 160", shown, reported[shown])
		}
	}
	if reported["appliedColour"] != "rgb(1, 2, 3)" {
		t.Errorf("the linked stylesheet painted %v, want rgb(1, 2, 3)", reported["appliedColour"])
	}
	if reported["importedColour"] != "rgb(4, 5, 6)" {
		t.Errorf("the imported stylesheet painted %v, want rgb(4, 5, 6)", reported["importedColour"])
	}
	if width, _ := reported["backgroundWidth"].(float64); width != 160 {
		t.Errorf("the stylesheet's url background is %v pixels wide, want 160", reported["backgroundWidth"])
	}
}
