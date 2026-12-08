package e2e_test

import (
	"fmt"
	"strings"
	"testing"
)

func aDrawingOfHeight(rows int) string {
	return fmt.Sprintf(`<!doctype html>
<html><head><style>body { margin: 0; } .row { height: 100px; }</style></head>
<body>
<div id="rows">%s</div>
<script>
window.addEventListener('message', (event) => {
  if (event.data === 'grow') {
    const row = document.createElement('div');
    row.className = 'row';
    document.getElementById('rows').append(row);
  }
  if (event.data === 'lie') {
    for (const lie of ['640', {height: 640}, [640], null, true, NaN, Infinity, -Infinity, -1, 'tall']) parent.postMessage(lie, '*');
  }
  parent.postMessage({ type: 'report', inner: window.innerHeight, scroll: document.documentElement.scrollHeight }, '*');
});
</script>
</body></html>`, strings.Repeat(`<div class="row"></div>`, rows))
}

func (r *reader) waitForTheFrameToBe(height float64) {
	r.t.Helper()
	r.waitFor(fmt.Sprintf(`Math.abs(%s.getBoundingClientRect().height - %v) < 1`, frameOfC1, height))
}

func (r *reader) askTheDrawingHowItStands(message string) map[string]any {
	r.t.Helper()

	r.evaluate(`window.__stood = null; if (!window.__watching) {
  window.__watching = true;
  window.addEventListener('message', (event) => {
    if (event.source === `+frameOfC1+`.contentWindow && event.data && event.data.type === 'report') window.__stood = event.data;
  });
} true`, nil)
	r.evaluate(frameOfC1+`.contentWindow.postMessage('`+message+`', '*'); true`, nil)
	r.waitFor(`window.__stood !== null`)

	var stood map[string]any
	r.evaluate(`window.__stood`, &stood)
	return stood
}

func aPageDrawing(t *testing.T, rows int) *reader {
	t.Helper()

	held := standing(t)
	aDrawing(t, held, "rows.html", aDrawingOfHeight(rows))
	return opening(t, held.serve(illustrating(t, oneDecisionDocument, "rows.html")))
}

func TestADrawingThatGrowsAfterLoadingGrowsItsFrame(t *testing.T) {
	// scenario: A drawing that grows after loading, such as by a script adding rows, grows its frame
	t.Parallel()
	page := aPageDrawing(t, 2)
	page.narrow(1280, 900)
	page.waitForTheFrameToBe(200)

	page.askTheDrawingHowItStands("grow")
	page.waitForTheFrameToBe(300)

	page.askTheDrawingHowItStands("grow")
	page.waitForTheFrameToBe(400)
}
