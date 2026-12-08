package command_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/exit"
)

const (
	longerThanABusyMachineOnceWaited = 3 * time.Second
	theSessionTheStandInOpens        = "a-session-opened-slowly"
)

func (p *place) aSurfaceStandsInFor(answering http.HandlerFunc) {
	p.t.Helper()

	stood := standingIn(p.t, thisBuild(p.t), answering)
	p.writeRecord(surface.Record{Address: stood.address(), Token: "a-token-the-stand-in-never-checks", Process: 1})
}

func TestASurfaceSlowToOpenASessionOnABusyMachineIsStillReached(t *testing.T) {
	place := here(t)
	place.aSurfaceStandsInFor(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != surface.SessionPrefix {
			http.NotFound(writer, request)
			return
		}
		time.Sleep(longerThanABusyMachineOnceWaited)
		writer.Header().Set("content-type", "application/json")
		_ = json.NewEncoder(writer).Encode(surface.Opened{Session: theSessionTheStandInOpens})
	})

	result := place.serving(oneDecisionDocument, "--address", aPortTheOperatingSystemChooses)

	if result.Code != exit.NothingAsked {
		t.Fatalf("agora serve exited %d against a surface that answered after %v: %s", result.Code, longerThanABusyMachineOnceWaited, result.Failures)
	}
	if !strings.HasSuffix(strings.TrimSpace(result.Out), surface.SessionPrefix+theSessionTheStandInOpens) {
		t.Errorf("agora serve printed %q, and the session the slow surface opened is %s", result.Out, theSessionTheStandInOpens)
	}
}

func TestASurfaceThatNeverAnswersIsGivenUpOnWithinTheBound(t *testing.T) {
	place := here(t)
	released := make(chan struct{})
	place.aSurfaceStandsInFor(func(http.ResponseWriter, *http.Request) {
		<-released
	})
	t.Cleanup(func() { close(released) })

	began := time.Now()
	result := place.serving(oneDecisionDocument, "--address", aPortTheOperatingSystemChooses)
	waited := time.Since(began)

	if result.Code == exit.NothingAsked {
		t.Fatal("agora serve reported a page served by a surface that never answered")
	}
	if !strings.Contains(result.Failures, "reaching the surface") {
		t.Errorf("agora serve said %q, and a surface that never answers is one it could not reach", result.Failures)
	}
	if waited > 2*surface.ReachTimeout {
		t.Errorf("agora serve waited %v on a surface that never answered, and it gives up after %v", waited, surface.ReachTimeout)
	}
}
