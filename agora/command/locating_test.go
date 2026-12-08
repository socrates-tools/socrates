package command_test

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/exit"
)

func TestAServeWhosePortSomethingElseHoldsIsRefused(t *testing.T) {
	// scenario: The default bind is a fixed loopback port
	place := here(t)
	taken := aHeldAddress(t)

	result := place.serving(oneDecisionDocument, "--address", taken)
	if result.Code == exit.NothingAsked {
		t.Fatalf("agora serve took a port something else holds and printed %q", result.Out)
	}
	if !strings.Contains(result.Failures, taken) {
		t.Errorf("refusing a port something else holds does not name it: %s", result.Failures)
	}
	if !strings.Contains(result.Failures, "--address") {
		t.Errorf("refusing a port something else holds does not name the flag that moves it: %s", result.Failures)
	}
	place.startedNoSurface(taken)
}

func TestAStrangerOnThePortIsNotMistakenForTheSurface(t *testing.T) {
	// scenario: The default bind is a fixed loopback port
	place := here(t)
	stranger := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) { writer.WriteHeader(http.StatusOK) }))
	t.Cleanup(stranger.Close)
	bound := strings.TrimPrefix(stranger.URL, "http://")
	place.writeRecord(surface.Record{Address: bound, Token: "a-token-no-surface-was-started-with", Process: 1})

	result := place.serving(oneDecisionDocument, "--address", bound)
	if result.Code == exit.NothingAsked {
		t.Fatalf("agora served at %q with a stranger holding the port it remembered", result.Out)
	}
	if !strings.Contains(result.Failures, bound) || !strings.Contains(result.Failures, "--address") {
		t.Errorf("what agora said is %q, and it names neither the port nor the flag that moves it", result.Failures)
	}
	if strings.Contains(result.Failures, "asked by whoever started it") {
		t.Errorf("agora reported a stranger on its port as a question of permission: %s", result.Failures)
	}
	place.startedNoSurface("a stranger on the port")
}

func TestAnotherAgorasSurfaceIsNotMistakenForThisOne(t *testing.T) {
	// scenario: The default bind is a fixed loopback port
	place := here(t)
	foreign := place.anotherRootHolds()
	place.writeRecord(surface.Record{Address: foreign.address(), Token: "a-token-no-surface-was-started-with", Process: 1})

	result := place.serving(oneDecisionDocument, "--address", foreign.address())
	if result.Code == exit.NothingAsked {
		t.Fatalf("agora served at %q on a port another agora holds", result.Out)
	}
	for _, named := range []string{foreign.address(), "--address", anotherRoot(thisBuild(t)).Root} {
		if !strings.Contains(result.Failures, named) {
			t.Errorf("what agora said is %q, and it does not name %q", result.Failures, named)
		}
	}
	if strings.Contains(result.Failures, "asked by whoever started it") {
		t.Errorf("agora reported another agora on its port as a question of permission: %s", result.Failures)
	}
	if asked := foreign.asked(); len(asked) != 0 {
		t.Errorf("a refused serve went on to ask the other agora for %v", asked)
	}
}

func recordNamingAnAddressNothingAnswersAt(held *standing) {
	held.t.Helper()

	open := held.record()
	open.Address = aHeldAddressNobodyAnswers(held.t)
	held.writeRecord(open)
}

func TestAServeFindsTheSurfaceOnThePortWhateverTheRecordNames(t *testing.T) {
	// scenario: A record naming an address where nothing answers does not stop serve
	held := here(t).stands()
	held.configure("bind: " + held.server.Address() + "\n")
	held.serve(oneDecisionDocument)
	first := held.opened
	recordNamingAnAddressNothingAnswersAt(held)

	result := held.serving(nothingToDecideDocument)
	if result.Code != exit.NothingAsked {
		t.Fatalf("agora serve exited %d beside a record naming an address where nothing answers: %s", result.Code, result.Failures)
	}
	if !strings.HasPrefix(result.Out, "http://"+held.server.Address()+surface.SessionPrefix) {
		t.Errorf("agora serve printed %q, and the surface stands on %s", result.Out, held.server.Address())
	}
	if held.opened = theSessionIn(t, strings.TrimSpace(result.Out)); held.opened == first {
		t.Error("serving a second document onto the surface standing reused the first session")
	}
}

func TestAStopStopsTheSurfaceOnThePortWhateverTheRecordNames(t *testing.T) {
	// scenario: socrates agora stop stops the surface standing on the port
	held := here(t).stands()
	held.configure("bind: " + held.server.Address() + "\n")
	held.serve(oneDecisionDocument)
	recordNamingAnAddressNothingAnswersAt(held)

	if result := held.run("stop"); result.Code != exit.NothingAsked {
		t.Fatalf("agora stop exited %d beside a record naming an address where nothing answers: %s", result.Code, result.Failures)
	}
	held.server.Wait()
	untilThePortIsFree(t, held.server.Address())
}

func untilThePortIsFree(t *testing.T, address string) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for {
		listener, err := net.Listen("tcp", address)
		if err == nil {
			_ = listener.Close()
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the port %s is still held after the surface was stopped", address)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestAServeUnderOneRootRefusesAPortAnotherRootsSurfaceHolds(t *testing.T) {
	// scenario: A port held by an agora surface of another root is refused and named
	place := here(t)
	owner := place.anotherRootHolds()
	place.configure("bind: " + owner.address() + "\n")

	result := place.serving(oneDecisionDocument)
	if result.Code == exit.NothingAsked {
		t.Fatalf("a serve under another root was served at %q beside a surface holding %s", result.Out, owner.address())
	}
	for _, named := range []string{anotherRoot(thisBuild(t)).Root, owner.address(), surface.BindField, surface.AddressOption} {
		if !strings.Contains(result.Failures, named) {
			t.Errorf("refusing a port another root's surface holds does not name %q: %s", named, result.Failures)
		}
	}
	place.startedNoSurface("a port held by another root")
	if asked := owner.asked(); len(asked) != 0 {
		t.Errorf("the other root's surface was asked for %v by a refused serve", asked)
	}
}

func TestARefusedServeLeavesTheLiveSurfaceOfThisRootReachable(t *testing.T) {
	// scenario: A refusal for another root's port does not forget this root's live surface
	mine := here(t).stands()
	mine.serve(oneDecisionDocument)
	recorded := mine.record()
	owner := mine.anotherRootHolds()
	mine.configure("bind: " + owner.address() + "\n")

	result := mine.serving(oneDecisionDocument)
	if result.Code == exit.NothingAsked {
		t.Fatalf("a serve was answered at %q beside another root holding %s", result.Out, owner.address())
	}
	if !strings.Contains(result.Failures, anotherRoot(thisBuild(t)).Root) {
		t.Errorf("the refusal does not name the root holding the port: %s", result.Failures)
	}

	if after := mine.record(); after != recorded {
		t.Errorf("a refused serve changed what this root's live surface is reached with: %+v became %+v", recorded, after)
	}
	mine.answer(surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}, Words: "go on"}}})
	if polled := mine.poll(); polled.Code != exit.NothingAsked || !strings.Contains(polled.Out, "patch c-1") {
		t.Errorf("agora poll exited %d and printed %q, so it did not reach the live surface: %s", polled.Code, polled.Out, polled.Failures)
	}
	mine.end(mine.opened)
	if stopped := mine.run("stop"); stopped.Code != exit.NothingAsked {
		t.Errorf("agora stop exited %d, so it did not reach the live surface: %s", stopped.Code, stopped.Failures)
	}
}
