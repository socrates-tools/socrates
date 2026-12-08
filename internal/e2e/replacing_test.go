package e2e_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/process"
	"github.com/socrates-tools/socrates/internal/testing/source"
)

const (
	olderCommit    = "0000000"
	olderBuildFlag = "-X github.com/socrates-tools/socrates/internal/version.commit=" + olderCommit
)

func anOlderBuild(t *testing.T) string {
	t.Helper()
	return source.SharedLinkedWith(t, "./cmd/socrates", olderBuildFlag)
}

func (s *surfaced) servesFromTheOlderBuild() {
	s.t.Helper()
	s.binary = anOlderBuild(s.t)
}

func (s *surfaced) servesFromThisBuild() {
	s.t.Helper()
	s.binary = source.Shared(s.t, "./cmd/socrates")
}

func (s *surfaced) whoStandsAt(address string) surface.Identity {
	s.t.Helper()

	identity, err := surface.Ask(address).Identify(context.Background())
	if err != nil {
		s.t.Fatalf("asking %s who stands there: %v", address, err)
	}
	return identity
}

func untilTheProcessHasExited(t *testing.T, pid int) {
	t.Helper()

	deadline := time.Now().Add(listeningWait)
	for process.Alive(pid) {
		if time.Now().After(deadline) {
			t.Fatalf("the process %d of the replaced surface is still running", pid)
		}
		time.Sleep(listeningPoll)
	}
}

func TestASurfaceOfAnotherBuildHoldingNoSessionIsReplacedByTheBuildThatRanServe(t *testing.T) {
	t.Parallel()
	held := standing(t)
	held.bindsAPortNothingElseWillTake()

	held.servesFromTheOlderBuild()
	held.serve(oneDecisionDocument)
	replaced := held.record()
	held.end(held.opened)
	if told := held.whoStandsAt(held.bind); told.Commit != olderCommit {
		t.Fatalf("the surface standing was linked from the commit %q, and the test stands one from %q", told.Commit, olderCommit)
	}

	held.servesFromThisBuild()
	printed := held.serve(nothingToDecideDocument)

	if want := "http://" + held.bind + surface.SessionPrefix; !strings.HasPrefix(printed, want) {
		t.Errorf("agora serve printed %q, and the page is served from %s", printed, held.bind)
	}
	if told := held.whoStandsAt(held.bind); told.Commit == olderCommit {
		t.Errorf("the page is still drawn by the build linked from %q", told.Commit)
	}
	untilTheProcessHasExited(t, replaced.Process)
	if now := held.record(); now.Process == replaced.Process || now.Token == replaced.Token {
		t.Errorf("what the surface is reached with is still %+v, so nothing was started in place of the replaced surface", now)
	}

	if code, _ := fetched(t, printed); code != http.StatusOK {
		t.Errorf("the page agora serve printed was answered with %d", code)
	}
	if !openingNothingToAnswer(t, printed).says("nothing to settle") {
		t.Error("the page agora serve printed does not draw the document served")
	}
}
