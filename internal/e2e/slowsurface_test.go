package e2e_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

func (s *surfaced) standsInFor(answering http.HandlerFunc) {
	s.t.Helper()

	s.serve(oneDecisionDocument)
	reached := s.record()
	identity := s.whoStandsAt(reached.Address)
	if _, failures, code := s.run("stop"); code != exit.NothingAsked {
		s.t.Fatalf("agora stop exited %d: %s", code, failures)
	}
	untilTheProcessHasExited(s.t, reached.Process)

	standIn := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == surface.IdentityRoute {
			writer.Header().Set("content-type", "application/json")
			_ = json.NewEncoder(writer).Encode(identity)
			return
		}
		answering(writer, request)
	}))
	s.t.Cleanup(standIn.Close)

	reached.Address = strings.TrimPrefix(standIn.URL, "http://")
	written, err := json.Marshal(reached)
	if err != nil {
		s.t.Fatalf("writing down where the stand-in is reached: %v", err)
	}
	if err := os.WriteFile(filepath.Join(s.surfaceHome(), "surface.json"), written, 0o600); err != nil {
		s.t.Fatalf("recording the stand-in as the surface: %v", err)
	}
}

func TestASurfaceSlowToOpenASessionOnABusyMachineIsStillReached(t *testing.T) {
	t.Parallel()
	held := standing(t)
	held.standsInFor(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != surface.SessionPrefix {
			http.NotFound(writer, request)
			return
		}
		time.Sleep(longerThanABusyMachineOnceWaited)
		writer.Header().Set("content-type", "application/json")
		_ = json.NewEncoder(writer).Encode(surface.Opened{Session: theSessionTheStandInOpens})
	})

	printed, failures, code := held.reading(oneDecisionDocument, held.serving()...)

	if code != exit.NothingAsked {
		t.Fatalf("agora serve exited %d against a surface that answered after %v: %s", code, longerThanABusyMachineOnceWaited, failures)
	}
	if !strings.HasSuffix(strings.TrimSpace(printed), surface.SessionPrefix+theSessionTheStandInOpens) {
		t.Errorf("agora serve printed %q, and the session the slow surface opened is %s", printed, theSessionTheStandInOpens)
	}
}

func TestASurfaceThatNeverAnswersIsGivenUpOnWithinTheBound(t *testing.T) {
	t.Parallel()
	held := standing(t)
	released := make(chan struct{})
	held.standsInFor(func(writer http.ResponseWriter, request *http.Request) {
		<-released
	})
	t.Cleanup(func() { close(released) })

	began := time.Now()
	_, failures, code := held.reading(oneDecisionDocument, held.serving()...)
	waited := time.Since(began)

	if code == exit.NothingAsked {
		t.Fatal("agora serve reported a page served by a surface that never answered")
	}
	if !strings.Contains(failures, "reaching the surface") {
		t.Errorf("agora serve said %q, and a surface that never answers is one it could not reach", failures)
	}
	if waited > 2*surface.ReachTimeout {
		t.Errorf("agora serve waited %v on a surface that never answered, and it gives up after %v", waited, surface.ReachTimeout)
	}
}
