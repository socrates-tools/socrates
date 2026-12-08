package command_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/exit"
)

func (s *standIn) askedToRetire() bool {
	return slices.Contains(s.asked(), "POST "+surface.RetireRoute)
}

func TestASurfaceOfAnotherBuildHoldingASessionIsReusedAndTheSessionStillAnswers(t *testing.T) {
	// scenario: a surface holding a session is reused and the session still answers
	held := here(t).stands()
	first := held.serve(oneDecisionDocument)
	firstSession := held.opened
	older := held.olderBuildInFrontOf(held.server)
	standingSurface := held.record()

	printed := held.serve(nothingToDecideDocument)

	if want := "http://" + older.address() + surface.SessionPrefix; !strings.HasPrefix(printed, want) {
		t.Errorf("agora serve printed %q, and the surface holding the session stands at %s", printed, older.address())
	}
	if now := held.record(); now != standingSurface {
		t.Errorf("a surface holding a session was replaced: it was %+v and is %+v", standingSurface, now)
	}
	if !older.askedToRetire() {
		t.Error("serve never asked the surface of another build to let go, so it did not weigh replacing it")
	}
	if !slices.Contains(held.server.Holds(), firstSession) {
		t.Errorf("the surface holding a session no longer holds %s: %v (first printed %s)", firstSession, held.server.Holds(), first)
	}

	held.answerOn(firstSession, surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}, Words: "go on"}}})
	held.opened = firstSession
	if polled := held.poll(); polled.Code != exit.NothingAsked || !strings.Contains(polled.Out, "patch c-1") {
		t.Errorf("the session already there answered with exit %d and %q: %s", polled.Code, polled.Out, polled.Failures)
	}
}

func TestASurfaceOfTheSameBuildIsReusedWhetherOrNotItHoldsASession(t *testing.T) {
	held := here(t).stands()
	held.serve(oneDecisionDocument)
	standingSurface := held.record()
	held.end(held.opened)

	held.serve(nothingToDecideDocument)
	if now := held.record(); now != standingSurface {
		t.Errorf("a surface of this build was replaced: it was %+v and is %+v", standingSurface, now)
	}
	select {
	case <-held.server.Stopping():
		t.Error("a surface of this build was told to stop")
	default:
	}
}

func TestAServeNamingASessionNeverReplacesTheSurfaceHoldingIt(t *testing.T) {
	held := here(t).stands()
	held.serve(oneDecisionDocument)
	older := held.olderBuildInFrontOf(held.server)
	standingSurface := held.record()
	held.end(held.opened)

	held.serveOnto(held.opened, nothingToDecideDocument)

	if now := held.record(); now != standingSurface {
		t.Errorf("a serve naming a session on a surface of another build replaced it: it was %+v and is %+v", standingSurface, now)
	}
	if older.askedToRetire() {
		t.Error("a serve naming a session on a surface of another build asked it to let go")
	}
}

func TestASurfaceOfAnotherBuildThatDoesNotLetGoOfThePortIsRefusedAsAPortHeldBySomethingElse(t *testing.T) {
	place := here(t)
	stubborn := standingIn(t, anotherBuild(thisBuild(t)), func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == surface.RetireRoute {
			writer.WriteHeader(http.StatusNoContent)
			return
		}
		http.NotFound(writer, request)
	})
	place.writeRecord(surface.Record{Address: stubborn.address(), Token: "the-control-token", Process: 1})

	started := time.Now()
	result := place.serving(oneDecisionDocument, "--address", stubborn.address())
	if result.Code == exit.NothingAsked {
		t.Fatalf("a port that was never let go was served at %q", result.Out)
	}
	for _, named := range []string{stubborn.address(), surface.BindField, surface.AddressOption} {
		if !strings.Contains(result.Failures, named) {
			t.Errorf("refusing a port that is never let go does not name %q: %s", named, result.Failures)
		}
	}
	if waited := time.Since(started); waited > 30*time.Second {
		t.Errorf("serve waited %s for a port that was never let go, and the wait is bounded", waited)
	}
}

func anotherBuild(identity surface.Identity) surface.Identity {
	identity.Commit = olderCommit
	return identity
}
