package reviewer_test

import (
	"context"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/review/agent"
	"github.com/socrates-tools/socrates/review/dialogue"
	"github.com/socrates-tools/socrates/review/report"
	"github.com/socrates-tools/socrates/review/reviewer"
	"github.com/socrates-tools/socrates/review/runlog"
	"github.com/socrates-tools/socrates/review/runstate"
	"github.com/socrates-tools/socrates/review/runstore"
)

const (
	foundAgain         = `{"findings":[{"id":"g1","severity":"error","file":"internal/added.go","line":3,"description":"The rejected finding is still true of the code as it stands.","action":"auto-fix"}],"risk_level":"medium","risk_rationale":"what the author rejected is still there"}`
	questionAtTheCap   = `{"findings":[{"id":"g1","severity":"error","file":"internal/added.go","line":3,"description":"The patch answers minus one for an empty document, and it is not clear the product wants a sentinel here at all.","action":"ask-user"}],"risk_level":"high","risk_rationale":"what the patch chose is a product decision nobody has made"}`
	questionOfIntent   = `{"findings":[{"id":"f1","severity":"error","file":"internal/added.go","line":3,"description":"This function does not look like something the product needs.","action":"ask-user"},{"id":"f2","severity":"error","file":"internal/added.go","line":3,"description":"The guard is missing.","action":"auto-fix"},{"id":"f3","severity":"warning","file":"internal/added.go","line":3,"description":"The retry loop never backs off.","action":"auto-fix"}],"risk_level":"high","risk_rationale":"the change may not be wanted at all"}`
	escalatingFindings = `{"findings":[{"id":"f1","severity":"error","file":"internal/added.go","line":1,"description":"The added file answers wrongly for an empty input.","action":"no-op"},{"id":"f2","severity":"warning","file":"internal/added.go","line":1,"description":"The retry loop never backs off.","action":"auto-fix"},{"id":"f3","severity":"info","file":"internal/added.go","line":1,"description":"This package now owns two spellings of one idea."}],"risk_level":"medium","risk_rationale":"one changed path answers wrongly without erroring"}`
	questionOnly       = `{"findings":[{"id":"f1","severity":"error","file":"internal/added.go","line":3,"description":"This function does not look like something the product needs.","action":"ask-user"},{"id":"f2","severity":"info","file":"internal/added.go","line":1,"description":"This package now owns two spellings of one idea.","action":"no-op"}],"risk_level":"high","risk_rationale":"the change may not be wanted at all"}`
	informationalOnly  = `{"findings":[{"id":"g1","severity":"info","file":"internal/added.go","line":1,"description":"This package now owns two spellings of one idea.","action":"no-op"}],"risk_level":"low","risk_rationale":"nothing the patches introduced holds the change"}`
)

func reasonOf(run *runstore.Run) string {
	if run.Verdict == nil {
		return "no verdict"
	}
	return run.Verdict.Reason
}

func (s *scene) parked(first, second string) string {
	s.t.Helper()

	s.answering(first)
	if second != "" {
		s.answering(second)
	}
	s.intent = whatTheIntentAsked
	s.changed(answeredWrongly)
	run := s.begin()
	if parked := s.supervise(run.Name); parked.State != runstate.AwaitingResponse {
		s.t.Fatalf("the first round left the run %s, want it parked", parked.State)
	}
	return run.Name
}

func (s *scene) statusOf(name string) report.Status {
	s.t.Helper()

	status, err := report.StatusOf(s.store, name)
	if err != nil {
		s.t.Fatalf("reading the status of the run: %v", err)
	}
	return status
}

func TestTheRejectionAcceptedJourney(t *testing.T) {
	s := newScene(t)
	name := s.parked(patchableFindings, nothingFound)

	s.responding(name,
		rejected("f1", "an empty document is length zero, and zero is the right answer for it"),
		rejected("f2", "there is no retry loop in this function at all"))
	if _, err := s.continuing(name); err != nil {
		t.Fatalf("continuing after two rejections: %v", err)
	}
	run := s.supervise(name)

	if run.State != runstate.Clean {
		t.Fatalf("a second reviewer that accepted both rejections left the run %s: %s", run.State, reasonOf(run))
	}
	second, present, err := s.store.Round(name, 2).Findings()
	if err != nil || !present || len(second.Findings) != 0 {
		t.Errorf("the second round reported %d findings (%v, %v), want none", len(second.Findings), present, err)
	}
	first, err := os.ReadFile(s.store.Round(name, 1).FindingsPath())
	if err != nil || !strings.Contains(string(first), "The retry loop never backs off.") {
		t.Errorf("the first round's findings were overwritten by the second round: %v", err)
	}
}

func TestAParkedRunCanStillBeCancelled(t *testing.T) {
	s := newScene(t)
	name := s.parked(patchableFindings, nothingFound)
	s.responding(name, fixed("f1", ""))

	if _, err := reviewer.Cancel(context.Background(), s.store, name); err != nil {
		t.Fatalf("cancelling a parked run: %v", err)
	}

	run := s.load(name)
	if run.State != runstate.Cancelled {
		t.Fatalf("cancelling a parked run left it %s", run.State)
	}
	if _, err := os.Stat(run.Worktree); !os.IsNotExist(err) {
		t.Error("the snapshot worktree survived the cancellation")
	}
	round := s.store.Round(name, 1)
	for _, path := range []string{round.PromptPath(), round.FindingsPath(), round.ResponsesPath()} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("cancelling a parked run removed %s: %v", path, err)
		}
	}
}

func TestCancellingATerminalRunChangesNothing(t *testing.T) {
	s := newScene(t).answering(nothingFound).changed("package internal\n")
	name := s.begin().Name
	ended := s.supervise(name)
	if ended.State != runstate.Clean {
		t.Fatalf("the run ended %s, want clean", ended.State)
	}

	cancelled, err := reviewer.Cancel(context.Background(), s.store, name)
	if err != nil {
		t.Fatalf("cancelling a run that had ended: %v", err)
	}

	if cancelled.State != runstate.Clean {
		t.Errorf("cancelling a clean run left it %s", cancelled.State)
	}
	if after := s.load(name); after.State != runstate.Clean || reasonOf(after) != reasonOf(ended) {
		t.Errorf("cancelling a clean run changed its record: %s, %q", after.State, reasonOf(after))
	}
}

func TestARoundWithNothingPatchedStillSnapshots(t *testing.T) {
	s := newScene(t)
	name := s.parked(patchableFindings, nothingFound)
	s.responding(name, rejected("f1", "zero is the right answer for an empty document"), rejected("f2", "there is no retry loop in this function at all"))

	before := s.place.Repository.Status()
	if _, err := s.continuing(name); err != nil {
		t.Fatalf("continuing with nothing patched: %v", err)
	}
	s.supervise(name)
	if after := s.place.Repository.Status(); after != before {
		t.Errorf("the repository changed:\nbefore:\n%s\nafter:\n%s", before, after)
	}

	second, present := s.load(name).Reviewed(2)
	if !present || second.Snapshot == "" {
		t.Fatalf("the second round recorded no snapshot: %+v", s.load(name).Reviews)
	}
	if !strings.Contains(s.delivered[1].prompt, second.Snapshot) {
		t.Errorf("the second round's reviewer was not anchored to the second round's snapshot:\n%s", s.delivered[1].prompt)
	}
}

func TestNoSessionIsCarried(t *testing.T) {
	s := newScene(t)
	name := s.parked(patchableFindings, nothingFound)
	s.responding(name, fixed("f1", ""), fixed("f2", ""))
	if _, err := s.continuing(name); err != nil {
		t.Fatalf("continuing: %v", err)
	}
	s.supervise(name)

	first, second := s.delivered[0], s.delivered[1]
	said := strings.ToLower(second.prompt)
	for _, referring := range []string{"resume", "conversation", "your earlier session", "the previous session", "continue where"} {
		if strings.Contains(said, referring) {
			t.Errorf("the second round's prompt refers to %q", referring)
		}
	}
	if strings.Contains(second.prompt, first.prompt) {
		t.Error("the second round's prompt carries the first round's prompt")
	}
}

func TestNothingLeftToReviewEndsTheRunWithoutPassingIt(t *testing.T) {
	s := newScene(t)
	name := s.parked(patchableFindings, nothingFound)
	s.responding(name, fixed("f1", "I took the function out"), fixed("f2", "it went with the function"))
	s.place.Repository.Delete(theChangesFilePath)

	if _, err := s.continuing(name); err != nil {
		t.Fatalf("continuing with the change reverted: %v", err)
	}

	run := s.load(name)
	if run.State != runstate.Failed {
		t.Errorf("continuing with the change reverted ended the run %s, and no reviewer read the round: %s", run.State, reasonOf(run))
	}
	if strings.Contains(reasonOf(run), "HEAD") {
		t.Errorf("the recorded reason names HEAD, and what was compared is the run's base: %q", reasonOf(run))
	}
	if !strings.Contains(reasonOf(run), "no reviewer read this round") {
		t.Errorf("the recorded reason does not say that nobody read the round: %q", reasonOf(run))
	}
	if len(s.delivered) != 1 {
		t.Errorf("a second reviewer was invoked for a tree holding nothing to review: %d invocations", len(s.delivered))
	}
	reported, err := report.FindingsOf(s.store, name)
	if err != nil {
		t.Fatalf("reading the findings: %v", err)
	}
	if printed := strings.Join(reported.Lines(), "\n"); !strings.Contains(printed, "no review completed") {
		t.Errorf("what a person reads does not say that no review completed:\n%s", printed)
	}
}

func TestRecordingAResponseWritesNothingInTheRepository(t *testing.T) {
	s := newScene(t)
	name := s.parked(patchableFindings, nothingFound)

	before := s.place.Repository.Status()
	tracked := workingFiles(t, s.place.Repository.Root)

	s.responding(name, fixed("f1", ""), rejected("f2", "there is no retry loop in this function at all"))
	if _, err := s.continuing(name); err != nil {
		t.Fatalf("continuing: %v", err)
	}
	s.supervise(name)

	if after := s.place.Repository.Status(); after != before {
		t.Errorf("git status changed:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	after := workingFiles(t, s.place.Repository.Root)
	if !maps.Equal(after, tracked) {
		t.Errorf("the working tree changed:\nbefore: %v\nafter: %v", tracked, after)
	}
	for path := range after {
		if strings.Contains(strings.ToLower(path), "socrates") {
			t.Errorf("socrates left %s inside the repository", path)
		}
	}
}

func workingFiles(t *testing.T, root string) map[string]string {
	t.Helper()

	found := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		relative, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		found[relative] = string(content)
		return nil
	})
	if err != nil {
		t.Fatalf("reading the working tree at %s: %v", root, err)
	}
	return found
}

func TestTheBaseStillExistsWhenThePersonHasMovedOn(t *testing.T) {
	s := newScene(t)
	name := s.parked(patchableFindings, nothingFound)

	base := s.load(name).Base
	s.responding(name, fixed("f1", ""), fixed("f2", ""))
	s.changed(answeredBetter)
	s.place.Repository.Commit("the author committed while the run waited")
	if s.place.Repository.Head() == base {
		t.Fatal("the person's commit did not move HEAD")
	}

	if _, err := s.continuing(name); err != nil {
		t.Fatalf("continuing after the person committed: %v", err)
	}
	s.supervise(name)

	second, present := s.load(name).Reviewed(2)
	if !present || second.Base != base {
		t.Fatalf("the second round records the base %q, want the run's original base %s", second.Base, base)
	}
	if !strings.Contains(s.delivered[1].prompt, "+func Answer(document string) int {") {
		t.Errorf("the second round was diffed against something later than the original base:\n%s", s.delivered[1].prompt)
	}
}

func TestABaseThatHasGoneFailsTheRound(t *testing.T) {
	// scenario: The base still exists when the person has moved on
	s := newScene(t)
	name := s.parked(patchableFindings, nothingFound)

	base := s.load(name).Base
	s.responding(name, fixed("f1", ""), fixed("f2", ""))

	repository := s.place.Repository
	repository.Git("checkout", "--quiet", "--orphan", "rewritten")
	repository.Git("add", "--all")
	repository.Git("commit", "--quiet", "--message", "a history the original base is not in")
	repository.Git("branch", "--delete", "--force", "main")
	repository.Git("reflog", "expire", "--expire=now", "--expire-unreachable=now", "--all")
	repository.Git("gc", "--prune=now", "--quiet")
	if exec.Command("git", "-C", repository.Root, "cat-file", "-e", base+"^{commit}").Run() == nil {
		t.Skipf("the base %s is still in the repository, so there is nothing to report as gone", base)
	}

	_, err := s.continuing(name)

	if err == nil || !strings.Contains(err.Error(), base) {
		t.Errorf("continuing with a base that has gone failed with %v, want an error naming %s", err, base)
	}
	run := s.load(name)
	if run.State != runstate.Failed {
		t.Errorf("a round whose base has gone left the run %s", run.State)
	}
	if !strings.Contains(reasonOf(run), base) {
		t.Errorf("the verdict does not name the base that has gone: %q", reasonOf(run))
	}
}

func TestACleanSecondRoundDoesNotNameTheCap(t *testing.T) {
	s := newScene(t)
	name := s.parked(patchableFindings, informationalOnly)

	s.changed(answeredBetter)
	s.responding(name, fixed("f1", "an empty document now answers minus one"), rejected("f2", "there is no retry loop in this function at all"))
	if _, err := s.continuing(name); err != nil {
		t.Fatalf("a second round that found nothing blocking: %v", err)
	}
	run := s.supervise(name)

	if run.State != runstate.Clean {
		t.Fatalf("the run ended %s: %s", run.State, reasonOf(run))
	}
	if strings.Contains(reasonOf(run), "cap") {
		t.Errorf("a clean run's verdict names the round cap: %q", reasonOf(run))
	}
}

func TestALeftoverWorktreeDoesNotStopTheNextRound(t *testing.T) {
	s := newScene(t)
	name := s.parked(patchableFindings, nothingFound)

	s.changed(answeredBetter)
	s.responding(name, fixed("f1", "an empty document now answers minus one"), rejected("f2", "there is no retry loop in this function at all"))
	leftover := filepath.Join(s.store.Path(name), "worktree")
	if err := os.MkdirAll(filepath.Join(leftover, "what", "the", "teardown", "left"), 0o755); err != nil {
		t.Fatalf("leaving a worktree behind: %v", err)
	}

	if _, err := s.continuing(name); err != nil {
		t.Fatalf("a round whose predecessor could not be torn down: %v", err)
	}

	if run := s.supervise(name); run.State != runstate.Clean {
		t.Errorf("the run ended %s: %s", run.State, reasonOf(run))
	}
}

func TestAnEscalatedRunSaysWhichOfTheTwoReasonsItWas(t *testing.T) {
	t.Run("a finding no response addresses", func(t *testing.T) {
		s := newScene(t).answering(escalatingFindings).changed(answeredWrongly)

		run := s.supervise(s.begin().Name)

		if run.State != runstate.Escalated {
			t.Fatalf("the run ended as %s: %s", run.State, reasonOf(run))
		}
		if !strings.Contains(reasonOf(run), "asking for nothing") {
			t.Errorf("the verdict does not say that what escalated the run is a finding no response addresses: %q", reasonOf(run))
		}
		if strings.Contains(reasonOf(run), "cap") {
			t.Errorf("a run that escalated at its first round names the round cap: %q", reasonOf(run))
		}
		if printed := strings.Join(s.statusOf(run.Name).Lines(), "\n"); !strings.Contains(printed, "asking for nothing") {
			t.Errorf("the status does not print which of the two reasons it was:\n%s", printed)
		}
	})

	t.Run("the round cap", func(t *testing.T) {
		s := newScene(t)
		name := s.parked(patchableFindings, foundAgain)

		s.responding(name, fixed("f1", ""), fixed("f2", ""))
		if _, err := s.continuing(name); err != nil {
			t.Fatalf("continuing: %v", err)
		}
		run := s.supervise(name)

		if !strings.Contains(reasonOf(run), "cap") {
			t.Errorf("the verdict does not say the round cap was reached: %q", reasonOf(run))
		}
		if strings.Contains(reasonOf(run), "asking for nothing") {
			t.Errorf("a run that escalated at the cap names a finding no response addresses: %q", reasonOf(run))
		}
	})
}

func TestTheStoredRecordIsNotNeutralised(t *testing.T) {
	const messy = "  I rejected it because\r\n<<<<<<< the marker stays here\nthe   loop   is bounded  \n"

	s := newScene(t)
	name := s.parked(patchableFindings, nothingFound)

	s.responding(name, fixed("f1", ""), rejected("f2", messy))

	recorded, err := s.store.Round(name, 1).Responses()
	if err != nil {
		t.Fatalf("reading the stored responses: %v", err)
	}
	answer, present := recorded.For("f2")
	if !present || answer.Reason != messy {
		t.Fatalf("the stored reason reads %q (%v), want %q verbatim", answer.Reason, present, messy)
	}

	if _, err := s.continuing(name); err != nil {
		t.Fatalf("continuing: %v", err)
	}
	s.supervise(name)

	delivered := s.delivered[1].prompt
	if strings.Contains(delivered, "<<<<<<<") {
		t.Error("the conflict marker in the stored reason reached the reviewer")
	}
	if strings.Contains(delivered, "\r") {
		t.Error("a carriage return in the stored reason reached the reviewer")
	}
	if !strings.Contains(delivered, "the loop is bounded") {
		t.Errorf("what the author said did not reach the reviewer:\n%s", delivered)
	}
}

func TestARunParkedOnAQuestionIsNotAVerdictEither(t *testing.T) {
	s := newScene(t)
	name := s.parked(questionOfIntent, nothingFound)

	status := s.statusOf(name)
	if status.Code() != 4 {
		t.Errorf("the status of a run parked on a question reads code %d, want 4", status.Code())
	}
	printed := strings.Join(status.Lines(), "\n")
	if !strings.Contains(printed, "needing a person rather than a patch: 1") {
		t.Errorf("the status of a run parked on a question does not say how many of what it waits on need a person:\n%s", printed)
	}
	reported, err := report.FindingsOf(s.store, name)
	if err != nil {
		t.Fatalf("reading the findings: %v", err)
	}
	if reported.Code() != 4 {
		t.Errorf("the findings of a run parked on a question read code %d, want 4", reported.Code())
	}
	for _, verdict := range []string{string(runstate.Clean), string(runstate.Escalated), string(runstate.Failed)} {
		for _, said := range []string{printed, strings.Join(reported.Lines(), "\n")} {
			if strings.Contains(said, "verdict: "+verdict) {
				t.Errorf("a run parked on a question printed a verdict:\n%s", said)
			}
		}
	}
	if recorded := s.load(name); recorded.Verdict != nil {
		t.Errorf("a run parked on a question carries the verdict %+v", *recorded.Verdict)
	}
}

func TestAQuestionThatReachesTheCapEscalatesWithEverythingKept(t *testing.T) {
	s := newScene(t)
	name := s.parked(patchableFindings, questionAtTheCap)

	s.changed(answeredBetter)
	s.responding(name, fixed("f1", "an empty document now answers minus one"), rejected("f2", "there is no retry loop in this function at all"))
	if _, err := s.continuing(name); err != nil {
		t.Fatalf("continuing: %v", err)
	}
	run := s.supervise(name)

	if run.State != runstate.Escalated || run.State.Code() != 1 {
		t.Fatalf("a question at the final permitted round left the run %s", run.State)
	}
	if !strings.Contains(reasonOf(run), "cap") {
		t.Errorf("the verdict does not say the round cap was reached: %q", reasonOf(run))
	}

	reported, err := report.FindingsOf(s.store, name)
	if err != nil {
		t.Fatalf("reading the findings: %v", err)
	}
	if printed := strings.Join(reported.Lines(), "\n"); !strings.Contains(printed, "g1") || !strings.Contains(printed, "needs a person") {
		t.Errorf("the question is not handed to the person:\n%s", printed)
	}
	if _, err := reviewer.Respond(s.store, name, dialogue.Response{Finding: "g1", Resolution: dialogue.Decided, Reason: "Vic decided the sentinel stays"}, nil); err == nil {
		t.Error("answering a run that ran out of rounds was accepted")
	}

	for _, path := range []string{
		s.store.Round(name, 1).PromptPath(),
		s.store.Round(name, 1).FindingsPath(),
		s.store.Round(name, 1).ResponsesPath(),
		s.store.Round(name, 2).PromptPath(),
		s.store.Round(name, 2).FindingsPath(),
	} {
		written, err := os.Stat(path)
		if err != nil {
			t.Errorf("%s is not readable after the run escalated: %v", path, err)
			continue
		}
		if written.Size() == 0 {
			t.Errorf("%s is empty", path)
		}
	}
}

func TestARoundThatWaitsOnNobodyIsHandedOverAndNotWaitedOn(t *testing.T) {
	for _, driven := range []struct {
		named string
		state runstate.State
		first string
	}{
		{"a clean run", runstate.Clean, nothingFound},
		{"a parked round the author answers alone", runstate.AwaitingResponse, patchableFindings},
	} {
		t.Run(driven.named, func(t *testing.T) {
			s := newScene(t).answering(driven.first).changed(answeredWrongly)
			s.intent = whatTheIntentAsked

			run := s.supervise(s.begin().Name)

			if run.State != driven.state {
				t.Fatalf("%s left the run %s, want %s", driven.named, run.State, driven.state)
			}
			reported, err := report.FindingsOf(s.store, run.Name)
			if err != nil {
				t.Fatalf("reading the findings: %v", err)
			}
			if said := strings.Join(reported.Lines(), "\n"); strings.Contains(said, "awaits a person") {
				t.Errorf("%s is reported as one that waits on a person:\n%s", driven.named, said)
			}
			if reported.AwaitsAPerson {
				t.Errorf("%s is reported as one that waits on a person in what a session reads as data", driven.named)
			}
		})
	}
}

func TestARunThatEndedWithoutAResultIsHandedOverAsNothing(t *testing.T) {
	t.Run("a run that failed", func(t *testing.T) {
		s := newScene(t).answering("not a document at all").changed(answeredWrongly)

		run := s.supervise(s.begin().Name)

		if run.State != runstate.Failed {
			t.Fatalf("a reviewer that answered nothing usable left the run %s, want failed", run.State)
		}
		reported, err := report.FindingsOf(s.store, run.Name)
		if err != nil {
			t.Fatalf("reading the findings: %v", err)
		}
		if said := strings.Join(reported.Lines(), "\n"); !strings.Contains(said, "no review completed") {
			t.Errorf("what the session reads about a failed run does not say that no review completed:\n%s", said)
		}
	})

	t.Run("a run stopped after a round that completed a review", func(t *testing.T) {
		s := newScene(t)
		name := s.parked(questionOfIntent, nothingFound)

		if _, err := reviewer.Cancel(context.Background(), s.store, name); err != nil {
			t.Fatalf("somebody stopping the review: %v", err)
		}

		if stopped := s.load(name); stopped.State != runstate.Cancelled {
			t.Fatalf("the cancelled run reads as %s", stopped.State)
		}
		if printed := strings.Join(s.statusOf(name).Lines(), "\n"); !strings.Contains(printed, string(runstate.Cancelled)) {
			t.Errorf("what the session reads about a cancelled run does not say it was stopped:\n%s", printed)
		}
	})
}

func TestStatusStaysSmallWhenTheReviewerIsLoud(t *testing.T) {
	quiet := newScene(t).answering(nothingFound).changed("package internal\n")
	quietName := quiet.supervise(quiet.begin().Name).Name

	loud := newScene(t).answering(nothingFound).changed("package internal\n")
	loudName := loud.supervise(loud.begin().Name).Name
	events, err := runlog.Open(filepath.Join(loud.store.Path(loudName), runlog.FileName), 0)
	if err != nil {
		t.Fatalf("opening the log of the loud run: %v", err)
	}
	for count := range 60 {
		if err := events.Record(runlog.Event{Kind: "agent-event", Subject: loudName, Fields: map[string]any{"count": count}}); err != nil {
			t.Fatalf("recording a noisy event: %v", err)
		}
	}
	if err := events.Close(); err != nil {
		t.Fatalf("closing the log: %v", err)
	}

	printedLines := func(status report.Status) int { return len(strings.Split(strings.Join(status.Lines(), "\n"), "\n")) }
	if got, want := printedLines(loud.statusOf(loudName)), printedLines(quiet.statusOf(quietName)); got != want {
		t.Errorf("the status printed %d lines for a loud reviewer and %d for a quiet one", got, want)
	}
}

func TestACleanReviewerPassesTheCheck(t *testing.T) {
	s := newScene(t).answering(escalatingFindings).changed(answeredWrongly)

	run := s.supervise(s.begin().Name)

	if told := s.told(run.Name); strings.Contains(told, "wrote to the snapshot worktree") {
		t.Errorf("a reviewer that wrote nothing was recorded as having written: %s", told)
	}
	if strings.Contains(reasonOf(run), "wrote to the snapshot worktree") {
		t.Errorf("a reviewer that wrote nothing was reported as having written: %q", reasonOf(run))
	}
	if run.State != runstate.Escalated {
		t.Fatalf("the run ended as %s, want the verdict the findings imply: %s", run.State, reasonOf(run))
	}
}

func TestAReviewerThatCreatedAFileFailsTheRound(t *testing.T) {
	s := newScene(t).answering(nothingFound).changed("package internal\n")
	s.afterAnswering = func(request agent.Request) {
		inside := filepath.Join(request.Dir, "internal")
		_ = os.Chmod(inside, 0o755)
		_ = os.WriteFile(filepath.Join(inside, "reviewer-notes.md"), []byte("some thoughts\n"), 0o644)
	}

	run := s.supervise(s.begin().Name)

	if run.State != runstate.Failed {
		t.Fatalf("a reviewer that created a file ended the run as %s: %s", run.State, reasonOf(run))
	}
	if !strings.Contains(reasonOf(run), "internal/reviewer-notes.md") {
		t.Errorf("the failure reads %q, without naming the created path", reasonOf(run))
	}
}
