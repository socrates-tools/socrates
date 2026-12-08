package e2e_test

import (
	"github.com/socrates-tools/socrates/internal/exit"
	"strings"
	"testing"
	"time"
)

const shortWindow = 500 * time.Millisecond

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

const oneDecisionReply = `{
  "title": "one thing left",
  "preamble": "the earlier answers were taken",
  "decisions": [
    {
      "id": "c-3",
      "question": "is the lock the right shape",
      "meaning": "one mutex for the whole map",
      "mode": "single-choice",
      "options": [
        {"label": "yes", "meaning": "good enough", "command": "agree c-3"},
        {"label": "shard it", "meaning": "contention matters", "command": "patch c-3"}
      ]
    }
  ]
}`

func read(t *testing.T, document string) (*surfaced, *reader) {
	t.Helper()

	held := standing(t)
	address := held.serve(document)
	return held, opening(t, address)
}

func TestSendingWithoutEndingKeepsThePageOpen(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	page.evaluate(chose("c-1", 0), nil)
	page.write(".message-field", "one more look please")
	page.click(".send")
	page.waitFor(`!document.querySelector('.receipt').hidden`)

	var said string
	page.evaluate(`document.querySelector('.state').textContent`, &said)
	if !strings.Contains(strings.ToLower(said), "waiting") {
		t.Errorf("sending without ending does not say it is waiting for a reply: %q", said)
	}

	var amendable bool
	page.evaluate(`!document.querySelector('.amend').hidden && !document.querySelector('.amend').disabled`, &amendable)
	if !amendable {
		t.Error("sending without ending offers no way back, and a misclick has nowhere to go")
	}

	delivered, arrived := held.awaiting(5 * time.Second)
	if !arrived {
		t.Fatal("sending without ending delivered nothing")
	}
	if delivered.Ended {
		t.Error("sending without ending reports the exchange as over")
	}
	if delivered.Message != "one more look please" {
		t.Errorf("the message a person wrote came back as %q", delivered.Message)
	}

	held.serveAgain(oneDecisionReply)
	page.waitFor(`!!document.querySelector('.decision[data-decision="c-3"]')`)

	var title string
	page.evaluate(`document.querySelector('.heading h1').textContent`, &title)
	if title != "one thing left" {
		t.Errorf("the page did not take up the reply: it heads with %q", title)
	}
}

func TestTheWayBackIsWithdrawnOnceTheCallerCollectsAndThePageSaysSo(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	page.evaluate(chose("c-1", 0), nil)
	page.click(".send")
	page.waitFor(`!document.querySelector('.receipt').hidden`)

	var waiting string
	page.evaluate(`document.querySelector('.state').textContent`, &waiting)
	if !strings.Contains(strings.ToLower(waiting), "waiting") {
		t.Errorf("the page does not say it is waiting for a reply before the caller collects: %q", waiting)
	}

	var amendable bool
	page.evaluate(`!document.querySelector('.amend').hidden`, &amendable)
	if !amendable {
		t.Fatal("the way back is not offered before the caller collects")
	}

	if _, failures, code := held.poll(); code != exit.NothingAsked {
		t.Fatalf("agora poll exited %d: %s", code, failures)
	}

	page.waitFor(`document.querySelector('.amend').hidden`)

	var said string
	page.evaluate(`document.querySelector('.state').textContent`, &said)
	if !strings.Contains(strings.ToLower(said), "gone") {
		t.Errorf("the page does not say the answer has gone once the caller collects: %q", said)
	}
	if strings.Contains(strings.ToLower(said), "waiting") {
		t.Errorf("the page still says it is waiting after the caller collected: %q", said)
	}
}

func TestEndingClosesTheExchange(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)

	page.evaluate(chose("c-1", 0), nil)
	page.click(".finish")
	page.waitFor(theSendWentThrough)

	delivered, arrived := held.awaiting(5 * time.Second)
	if !arrived {
		t.Fatal("finishing delivered nothing")
	}
	if !delivered.Ended {
		t.Error("finishing does not report the exchange as over")
	}

	var said string
	page.evaluate(`document.querySelector('.state').textContent`, &said)
	if !strings.Contains(strings.ToLower(said), "over") {
		t.Errorf("the page does not say the exchange is over: %q", said)
	}

	var accepting bool
	page.evaluate(`Array.from(document.querySelectorAll('ui-button, ui-field, .choice')).some((held) => !held.disabled)`, &accepting)
	if accepting {
		t.Error("a closed exchange still accepts an answer")
	}
}

const glancedDocument = `{
  "title": "one thing to settle",
  "preamble": "what follows is what was seen",
  "source": [
    {"id": "c-1", "name": "the read is unlocked", "severity": "error", "audience": "needs a person", "location": "internal/cache/read.go:41"},
    {"id": "c-2", "name": "the write counts twice", "severity": "warning", "audience": "the author patches", "location": "internal/cache/write.go:12"},
    {"id": "c-3", "name": "the log line says nothing", "severity": "info", "audience": "the author patches", "location": "internal/cache/read.go:80"}
  ],
  "decisions": [
    {
      "id": "c-1",
      "question": "should the cache be read before the lock is taken",
      "meaning": "two callers arriving together read the same stale entry",
      "mode": "single-choice",
      "options": [
        {"label": "take the lock first", "meaning": "correctness first", "command": "patch c-1"},
        {"label": "leave it", "meaning": "acceptable here", "command": "agree c-1"}
      ]
    }
  ]
}`
