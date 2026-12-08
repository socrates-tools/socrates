package surface_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/domdebugger"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/google/go-cmp/cmp"
)

const twoDecisionDocument = `{
  "title": "two things to settle",
  "preamble": "what follows is what was seen",
  "decisions": [
    {
      "id": "c-1",
      "question": "should the cache be read before the lock is taken",
      "meaning": "two callers arriving together read the same stale entry",
      "mode": "single-choice",
      "options": [
        {"label": "take the lock first", "meaning": "correctness first", "command": "patch c-1"},
        {"label": "leave it", "meaning": "acceptable here", "command": "agree c-1"}
      ],
      "evidence": [
        {
          "language": "go",
          "code": "entry, held := cache.Read(key)\nif held {\n\treturn entry\n}\n"
        },
        {
          "language": "go",
          "patch": "--- a/internal/cache/write.go\n+++ b/internal/cache/write.go\n@@ -10,3 +10,4 @@ func Write(key string, entry Entry) {\n func Write(key string, entry Entry) {\n-\tstore[key] = entry\n+\tmu.Lock()\n+\tstore[key] = entry\n }\n"
        }
      ]
    },
    {
      "id": "c-2",
      "question": "which of these should the write path keep",
      "meaning": "the write path does three things and one of them is what the caller asked for",
      "mode": "multiple-choice",
      "options": [
        {"label": "the write", "meaning": "what the caller asked for", "command": "keep c-2 write"},
        {"label": "the metric", "meaning": "counted nowhere else", "command": "keep c-2 metric"},
        {"label": "the log line", "meaning": "one line per write", "command": "keep c-2 log", "recommended": true}
      ]
    }
  ]
}`

type revisions struct {
	t       *testing.T
	held    *standing
	page    *reader
	reached int
}

func (r *reader) listenersOn(expression string, subtree bool) []string {
	r.t.Helper()

	var held []string
	r.do(chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
		evaluated, err := cdp.Call(ctx, target, runtime.Evaluate, runtime.EvaluateParams{Expression: expression})
		if err != nil {
			return err
		}
		if evaluated.Result == nil || evaluated.Result.ObjectID == "" {
			return fmt.Errorf("%s names no object on the page", expression)
		}
		asked := domdebugger.GetEventListenersParams{ObjectID: evaluated.Result.ObjectID}
		if subtree {
			asked.Depth = new(int64(-1))
		}
		answered, err := cdp.Call(ctx, target, domdebugger.GetEventListeners, asked)
		if err != nil {
			return err
		}
		for _, listener := range answered.Listeners {
			held = append(held, fmt.Sprintf("%s capture=%t", listener.Type, listener.UseCapture))
		}
		return nil
	}))
	slices.Sort(held)
	return held
}

func (r *reader) listenersOfThePage() map[string][]string {
	r.t.Helper()

	return map[string][]string{
		"window":   r.listenersOn("window", false),
		"document": r.listenersOn("document", false),
		"body":     r.listenersOn("document.body", false),
	}
}

type reached struct {
	Tag       string `json:"tag"`
	Name      string `json:"name"`
	ClassName string `json:"className"`
}

func TestSeveralRevisionsInARowLeaveNoListenerOfAnEarlierSurfaceOnThePage(t *testing.T) {
	// scenario: After several revisions in a row, the page holds no listener left from an earlier surface
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	page.Evaluate(`window.firstSurface = document.querySelector('.surface')`, nil)
	standing := page.listenersOfThePage()
	if got := page.listenersOn("window.firstSurface", true); len(got) == 0 {
		t.Fatal("the first surface holds no listener at all, so a listener it left behind could not be seen")
	}

	for revision := 2; revision <= 6; revision++ {
		revised := strings.Replace(twoDecisionDocument, "two things to settle", fmt.Sprintf("revision %d", revision), 1)
		held.serveAgain(revised)
		page.WaitFor(fmt.Sprintf(`document.body.dataset.revision === '%d'`, revision))
		page.WaitFor(fmt.Sprintf(`document.title === 'revision %d'`, revision))
	}

	if diff := cmp.Diff(standing, page.listenersOfThePage()); diff != "" {
		t.Errorf("the window, the document and the body hold other listeners after six revisions than after the first page (-first +sixth):\n%s", diff)
	}
	if left := page.listenersOn("window.firstSurface", true); len(left) != 0 {
		t.Errorf("the first surface still holds %d listeners after it was replaced, and nothing released them: %v", len(left), left)
	}
}
