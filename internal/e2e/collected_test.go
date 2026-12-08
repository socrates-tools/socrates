package e2e_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/exit"
)

const aPollThatWaitedWouldStillBeWaiting = 10 * time.Second

func TestAnAnswerOnePollPrintedIsPrintedAgainByPollLast(t *testing.T) {
	t.Parallel()
	const inTheirOwnWords = "take the lock, and say why in the commit"

	held := standing(t)
	held.serve(oneDecisionDocument)
	held.answer(surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}, Words: inTheirOwnWords}}})

	first, failures, code := held.poll()
	if code != exit.NothingAsked {
		t.Fatalf("agora poll exited %d: %s", code, failures)
	}
	if !strings.Contains(first, inTheirOwnWords) {
		t.Fatalf("agora poll did not print what the person wrote:\n%s", first)
	}

	started := time.Now()
	again, failures, code := held.poll("--last")
	if code != exit.NothingAsked {
		t.Fatalf("agora poll --last exited %d: %s", code, failures)
	}
	if took := time.Since(started); took > aPollThatWaitedWouldStillBeWaiting {
		t.Errorf("agora poll --last took %s, and it never waits", took)
	}
	if diff := cmp.Diff(first, again); diff != "" {
		t.Errorf("agora poll --last printed otherwise than the poll that collected the answer (-collected +again):\n%s", diff)
	}
}

func TestPollLastPrintsTheSecondAnswerCollectedAndNotTheFirstWithNoSurfaceRunning(t *testing.T) {
	t.Parallel()
	const inRoundOne = "the first round, in my own words"
	const inRoundTwo = "the second round, in my own words"

	held := standing(t)
	held.serve(oneDecisionDocument)
	for _, words := range []string{inRoundOne, inRoundTwo} {
		held.answer(surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}, Words: words}}})
		if _, failures, code := held.poll(); code != exit.NothingAsked {
			t.Fatalf("agora poll exited %d: %s", code, failures)
		}
	}
	if _, failures, code := held.run("stop"); code != exit.NothingAsked {
		t.Fatalf("agora stop exited %d: %s", code, failures)
	}

	printed, failures, code := held.poll("--last")
	if code != exit.NothingAsked {
		t.Fatalf("agora poll --last with no surface standing exited %d: %s", code, failures)
	}
	if !strings.Contains(printed, inRoundTwo) || strings.Contains(printed, inRoundOne) {
		t.Errorf("agora poll --last printed:\n%s\nwant the second answer alone", printed)
	}
}
