package e2e_test

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/exit"
)

func (s *surfaced) twoPages() (string, string, string, string) {
	s.t.Helper()

	firstAddress := s.serve(twoDecisionDocument)
	first := s.opened
	secondAddress := s.serve(oneDecisionDocument)
	second := s.opened

	if first == second {
		s.t.Fatalf("two documents served without naming a session landed on the same page, %q", first)
	}
	return firstAddress, first, secondAddress, second
}

func fetched(t *testing.T, address string) (int, string) {
	t.Helper()

	answered, err := http.Get(address)
	if err != nil {
		t.Fatalf("reaching %s: %v", address, err)
	}
	defer func() { _ = answered.Body.Close() }()

	said, err := io.ReadAll(answered.Body)
	if err != nil {
		t.Fatalf("reading what %s said: %v", address, err)
	}
	return answered.StatusCode, string(said)
}

func TestASessionIsMintedAndTheAddressHoldsIt(t *testing.T) {
	t.Parallel()
	held := standing(t)

	address := held.serve(oneDecisionDocument)
	bound := held.record().Address

	if want := "http://" + bound + surface.SessionPrefix; !strings.HasPrefix(address, want) {
		t.Fatalf("agora serve printed %q, and the address holding a page begins %q", address, want)
	}
	if held.opened == "" {
		t.Fatal("agora serve printed an address holding no session")
	}

	code, _ := fetched(t, address)
	if code != http.StatusOK {
		t.Fatalf("the page at the address agora serve printed answered with %d", code)
	}
	if !opening(t, address).says("should the cache be read before the lock is taken") {
		t.Error("the page at the address agora serve printed does not draw the document that was served")
	}
}

func TestASessionIsNamedToPollIt(t *testing.T) {
	t.Parallel()
	const onTheSecondPage = "this one is the second page"

	held := standing(t)
	_, first, _, second := held.twoPages()

	held.answerOn(second, surface.Sent{
		Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}, Words: onTheSecondPage}},
	})

	printed, failures, code := held.run("poll", "--session", second)
	if code != exit.NothingAsked {
		t.Fatalf("agora poll --session exited %d: %s", code, failures)
	}
	if !strings.Contains(printed, onTheSecondPage) {
		t.Errorf("agora poll on the session that was answered printed:\n%s", printed)
	}

	if delivered, arrived := held.awaitingOn(first, shortWindow); arrived {
		t.Errorf("polling the other session reported what was answered on the second: %+v", delivered)
	}
}

func TestStoppingIsTheServerNotASession(t *testing.T) {
	t.Parallel()
	held := standing(t)
	held.bindsAPortNothingElseWillTake()
	firstAddress, _, secondAddress, _ := held.twoPages()
	bound := held.record().Address

	if _, failures, code := held.run("stop"); code != exit.NothingAsked {
		t.Fatalf("agora stop exited %d: %s", code, failures)
	}
	untilThePortIsFree(t, bound)

	for _, address := range []string{firstAddress, secondAddress} {
		answered, err := http.Get(address)
		if err == nil {
			_ = answered.Body.Close()
			t.Errorf("%s still answers after the server was stopped", address)
		}
	}
}

func TestTwoSessionsAreServedAtOnceAndNeitherDisturbsTheOther(t *testing.T) {
	t.Parallel()
	held := standing(t)
	firstAddress, first, secondAddress, second := held.twoPages()

	firstPage := opening(t, firstAddress)
	secondPage := opening(t, secondAddress)

	secondPage.evaluate(chose("c-1", 0), nil)
	secondPage.click(".finish")
	secondPage.waitFor(theSendWentThrough)

	delivered, arrived := held.awaitingOn(second, 5*time.Second)
	if !arrived {
		t.Fatal("answering on the second page delivered nothing")
	}
	if diff := cmp.Diff([]string{"patch c-1"}, delivered.Decisions[0].Commands); diff != "" {
		t.Errorf("what the second page delivered differs (-want +got):\n%s", diff)
	}

	var live bool
	firstPage.evaluate(`!document.querySelector('.send').disabled`, &live)
	if !live {
		t.Fatal("answering on one page closed the other")
	}

	firstPage.evaluate(chose("c-1", 0), nil)
	firstPage.click(".send")
	firstPage.waitFor(`document.querySelector('.state').textContent.length > 0`)

	stillOpen, arrived := held.awaitingOn(first, 5*time.Second)
	if !arrived {
		t.Fatal("the page nobody had touched no longer answers")
	}
	if stillOpen.Ended {
		t.Error("finishing on one page reported the other as over")
	}

	nothingLeftTheMachine(t, firstAddress, firstPage.requests.all())
	nothingLeftTheMachine(t, secondAddress, secondPage.requests.all())
}
