package e2e_test

import (
	"strings"
	"testing"
	"time"

	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/review/runstate"
)

func TestFollowingAReviewToACleanVerdict(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Simulator.Scenario(cleanScenario)
	session.Repository.Write("internal/added.go", "package internal\n")

	name := session.Begin()
	printed, failures, code := session.Socrates("watch", name)
	if code != 0 {
		t.Fatalf("socrates review watch of a clean review exited %d: %s\n%s", code, failures, printed)
	}
	for _, needed := range []string{"the run started", "the reviewer answered", string(runstate.Clean)} {
		if !strings.Contains(printed, needed) {
			t.Errorf("socrates review watch does not report %q:\n%s", needed, printed)
		}
	}
}

func TestAFollowerDoesNotOutliveTheRun(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Simulator.Scenario(slowScenario)
	session.Repository.Write("internal/added.go", "package internal\n")

	name := session.Begin()
	following := session.Starting("watch", name)

	run := session.WaitForTerminal(name)
	ended := time.Now()

	printed, failures, code := following.Wait()
	if run.State != runstate.Clean || code != 0 {
		t.Fatalf("a run that ended %s was followed to exit %d: %s\n%s", run.State, code, failures, printed)
	}
	if outlived := time.Since(ended); outlived > 10*time.Second {
		t.Errorf("the follower kept waiting for %s after the run reached %s", outlived, run.State)
	}
}

func TestWatchingImmediatelyAfterStartingARun(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Simulator.Scenario(slowScenario)
	session.Repository.Write("internal/added.go", "package internal\n")

	name := session.Begin()
	following := session.Starting("watch", name)

	printed, failures, code := following.Wait()
	if run := session.Run(name); run.State != runstate.Clean || code != 0 {
		t.Fatalf("a run that ended %s was followed from its start to exit %d: %s\n%s", run.State, code, failures, printed)
	}
	if !strings.Contains(printed, "the run started") {
		t.Errorf("a follower attached at the start missed the events that followed:\n%s", printed)
	}
}

func TestCancellingWhileFollowing(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Simulator.Scenario(slowScenario)
	session.Repository.Write("internal/added.go", "package internal\n")

	name := session.Begin()
	session.WaitFor(name, runstate.Reviewing)
	following := session.Starting("watch", name)

	if _, failures, code := session.Socrates("cancel", name); code != 0 {
		t.Fatalf("socrates review cancel exited %d: %s", code, failures)
	}

	printed, failures, code := following.Wait()
	if code != 2 {
		t.Fatalf("socrates review watch of a cancelled run exited %d, want 2: %s\n%s", code, failures, printed)
	}
	if !strings.Contains(printed, string(runstate.Cancelled)) {
		t.Errorf("socrates review watch does not say the run was cancelled:\n%s", printed)
	}
}

func lineSaying(printed, said string) string {
	for line := range strings.SplitSeq(printed, "\n") {
		if strings.Contains(line, said) {
			return line
		}
	}
	return ""
}
