package command_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/exit"
)

const shortWindow = 500 * time.Millisecond

func TestAPageNobodyAnsweredExitsTheCodeForSomethingAsked(t *testing.T) {
	// scenario: A session is named to poll it, and nobody has answered it
	place := here(t)

	const session = "a-page-nobody-answered"
	nobodyAnswers := standingIn(t, thisBuild(t), func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get(surface.TokenHeader) == "" {
			t.Errorf("agora poll asked for %q carrying no token", request.URL.Path)
		}
		writer.WriteHeader(http.StatusNoContent)
	})
	place.writeRecord(surface.Record{Address: nobodyAnswers.address(), Token: "a-token-this-surface-never-checks"})

	result := place.run("poll", "--session", session)
	if result.Code != exit.SomethingAsked {
		t.Fatalf("agora poll on a page nobody answered exited %d, want %d: %s%s", result.Code, exit.SomethingAsked, result.Out, result.Failures)
	}
	if !strings.Contains(result.Out, "nobody answered") {
		t.Errorf("agora poll on a page nobody answered does not say so: %s", result.Out)
	}
	if want := []string{"GET /sessions/" + session + "/answer"}; !cmp.Equal(want, nobodyAnswers.asked()) {
		t.Errorf("agora poll asked for %v, and what waits on an answer is %v", nobodyAnswers.asked(), want)
	}
}

func TestAPollNamingNoSessionIsRefused(t *testing.T) {
	// scenario: A session is named to poll it
	held := here(t).stands()
	held.serve(oneDecisionDocument)

	for _, command := range []string{"poll", "end"} {
		t.Run(command, func(t *testing.T) {
			result := held.run(command)
			if result.Code == exit.NothingAsked {
				t.Fatalf("agora %s naming no session succeeded: %s", command, result.Out)
			}
			if !strings.Contains(result.Failures, "pass --session with the session") {
				t.Errorf("refusing agora %s naming no session does not tell the person to pass the flag: %s", command, result.Failures)
			}
		})
	}
}

func TestStopNamesNoSession(t *testing.T) {
	// scenario: Stopping is the server, not a session
	held := here(t).stands()
	held.serve(oneDecisionDocument)

	result := held.run("stop", "--session", held.opened)
	if result.Code == exit.NothingAsked {
		t.Fatalf("agora stop took a session: %s", result.Out)
	}
	if !strings.Contains(result.Failures, "session") {
		t.Errorf("refusing agora stop --session does not name the flag it does not offer: %s", result.Failures)
	}
}

func TestServingAgainOntoAnEndedExchangeYieldsAnAnswerablePage(t *testing.T) {
	held := here(t).stands()
	held.serve(oneDecisionDocument)

	held.answer(surface.Sent{Ends: true})
	if _, arrived := held.awaiting(5 * time.Second); !arrived {
		t.Fatal("ending without answering delivered nothing")
	}

	address := held.serveOnto(held.opened, oneDecisionReply)
	if want := thePageAt("http://"+held.server.Address(), held.opened); address != want {
		t.Fatalf("serving a document again printed %q, want %q", address, want)
	}

	held.answer(surface.Sent{Decisions: []surface.Choice{{ID: "c-3", Chosen: []int{1}}}})

	delivered, arrived := held.awaiting(5 * time.Second)
	if !arrived {
		t.Fatal("an answer sent to the address the caller was handed back was not delivered")
	}
	if diff := cmp.Diff([]string{"patch c-3"}, delivered.Decisions[0].Commands); diff != "" {
		t.Errorf("what the caller was handed back differs (-want +got):\n%s", diff)
	}
}

func TestServingAgainWhileTheExchangeIsOpenIsUnchanged(t *testing.T) {
	held := here(t).stands()
	first := held.serve(oneDecisionDocument)

	again := held.serveOnto(held.opened, oneDecisionReply)
	if again != first {
		t.Errorf("serving a new document to an open surface printed %q, and the surface it was written to is at %q", again, first)
	}

	held.answer(surface.Sent{Decisions: []surface.Choice{{ID: "c-3", Chosen: []int{0}}}})

	delivered, arrived := held.awaiting(5 * time.Second)
	if !arrived {
		t.Fatal("an answer sent after a new document reached an open surface was not delivered")
	}
	if delivered.Ended {
		t.Error("serving a new document to an open surface reports the exchange as over")
	}
	if diff := cmp.Diff([]string{"agree c-3"}, delivered.Decisions[0].Commands); diff != "" {
		t.Errorf("what came back was not resolved against the document the surface took up (-want +got):\n%s", diff)
	}
}

func TestACollectedAnswerIsWrittenToTheSessionBeforePollPrintsIt(t *testing.T) {
	const inTheirOwnWords = "leave it, the cache is rebuilt hourly"

	held := here(t).stands()
	held.serve(oneDecisionDocument)
	held.answer(surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{1}, Words: inTheirOwnWords}}})

	result := held.poll()
	if result.Code != exit.NothingAsked {
		t.Fatalf("agora poll exited %d: %s", result.Code, result.Failures)
	}

	written, err := os.ReadFile(filepath.Join(held.surfaceHome(), "sessions", held.opened, "answers", "1", "answer.json"))
	if err != nil {
		t.Fatalf("the session holds no answer once agora poll printed one: %v", err)
	}
	var kept, handed surface.Answered
	if err := json.Unmarshal(written, &kept); err != nil {
		t.Fatalf("reading the answer the session holds: %v", err)
	}
	if err := json.Unmarshal([]byte(result.Out), &handed); err != nil {
		t.Fatalf("reading what agora poll printed: %v", err)
	}
	if diff := cmp.Diff(handed, kept); diff != "" {
		t.Errorf("the session holds otherwise than agora poll printed (-printed +held):\n%s", diff)
	}
}

func TestPollLastOnASessionNothingWasCollectedFromIsRefusedWithoutWaiting(t *testing.T) {
	held := here(t).stands()
	held.serve(oneDecisionDocument)
	held.answer(surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}}}})

	started := time.Now()
	result := held.poll("--last")
	if result.Code != exit.Unusable {
		t.Fatalf("agora poll --last before anything was collected exited %d, want %d: %s%s", result.Code, exit.Unusable, result.Out, result.Failures)
	}
	if took := time.Since(started); took > shortWindow {
		t.Errorf("agora poll --last took %s, and it never waits", took)
	}
	if !strings.Contains(result.Failures, "socrates agora poll --session "+held.opened) {
		t.Errorf("the refusal does not say how to wait for an answer: %s", result.Failures)
	}

	if delivered, arrived := held.awaiting(shortWindow); !arrived || delivered.Decisions[0].ID != "c-1" {
		t.Errorf("agora poll --last collected the answer it was not handed: %+v", delivered)
	}
}

func TestPollLastReadsTheAnswerOnceTheSurfaceHasStopped(t *testing.T) {
	const inTheirOwnWords = "the surface is gone and this is not"

	held := here(t).stands()
	held.serve(oneDecisionDocument)
	held.answer(surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}, Words: inTheirOwnWords}}})
	if result := held.poll(); result.Code != exit.NothingAsked {
		t.Fatalf("agora poll exited %d: %s", result.Code, result.Failures)
	}
	if result := held.run("stop"); result.Code != exit.NothingAsked {
		t.Fatalf("agora stop exited %d: %s", result.Code, result.Failures)
	}
	held.server.Wait()

	result := held.poll("--last")
	if result.Code != exit.NothingAsked {
		t.Fatalf("agora poll --last with no surface standing exited %d: %s", result.Code, result.Failures)
	}
	if !strings.Contains(result.Out, inTheirOwnWords) {
		t.Errorf("agora poll --last with no surface standing printed:\n%s", result.Out)
	}
}

func TestEndingADesignSessionFromTheCommandLineLeavesNothingForTheSessionToPoll(t *testing.T) {
	held := here(t).stands()
	held.serve(twoOpenDesignQuestionsDocument)

	held.end(held.opened)

	if delivered, arrived := held.awaiting(shortWindow); arrived {
		t.Fatalf("closing a design session from the command line without an answer delivered one anyway: %+v", delivered)
	}
	exchange, holdsIt := held.server.Exchange(held.opened)
	if !holdsIt || !exchange.Over() {
		t.Error("closing a design session from the command line left its exchange open")
	}
}

func TestAServeSettlingACollectedAnswerInWordsThePersonNeverWroteIsRefusedAndNamesWhatWasCollected(t *testing.T) {
	const inTheirOwnWords = "leave it, the cache is rebuilt hourly"
	const paraphrased = `{
  "title": "one thing left",
  "settled": [
    {"id": "c-1", "question": "should the cache be read before the lock is taken", "chosen": ["leave it"], "words": "leave it, since the cache is rebuilt every hour"}
  ],
  "decisions": [
    {"id": "c-3", "question": "is the lock the right shape", "mode": "single-choice", "options": [{"label": "yes", "command": "agree c-3"}]}
  ]
}`

	held := here(t).stands()
	held.serve(oneDecisionDocument)
	held.answer(surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{1}, Words: inTheirOwnWords}}})
	if result := held.poll(); result.Code != exit.NothingAsked {
		t.Fatalf("agora poll exited %d: %s", result.Code, result.Failures)
	}

	result := held.serving(paraphrased, "--address", aPortTheOperatingSystemChooses, "--session", held.opened)
	if result.Code != exit.Failed {
		t.Fatalf("agora serve exited %d for a settled answer the person never wrote, want %d: %s", result.Code, exit.Failed, result.Failures)
	}
	for _, named := range []string{"c-1", "words", inTheirOwnWords, "agora poll"} {
		if !strings.Contains(result.Failures, named) {
			t.Errorf("the refusal does not name %q:\n%s", named, result.Failures)
		}
	}
}
