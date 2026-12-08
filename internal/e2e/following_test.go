package e2e_test

import (
	"strings"
	"testing"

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
