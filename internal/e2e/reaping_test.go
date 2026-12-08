package e2e_test

import (
	"testing"
	"time"

	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/review/runstate"
)

const (
	childOfTheReviewer = "child the reviewer spawned"
	theReviewer        = "reviewer"
)

func TestAChildThatOutlivesTheAgentIsKilled(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Simulator.Scenario("default:\n  child_command: [sleep, \"120\"]\n")
	session.Repository.Write("internal/added.go", "package internal\n")

	name := session.Begin()
	run := session.WaitForTerminal(name)
	if run.State != runstate.Clean {
		t.Fatalf("the run ended as %s: %s", run.State, reason(run))
	}

	waitUntilReaped(t, session.Simulator.OnlyInvocation().Child, childOfTheReviewer)
}

func waitUntilTheRunNamesItsAgent(t *testing.T, session *harness.Session, name string) {
	t.Helper()

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if session.Recorded(name).Agent != 0 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}

	t.Fatalf("the run %s never named its agent, so cancelling it reaches no process", name)
}

func waitUntilReaped(t *testing.T, pid int, named string) {
	t.Helper()

	if pid == 0 {
		t.Fatalf("no %s was recorded, so this test reaches no process", named)
	}
	if !waitUntilGone(pid) {
		t.Errorf("the %s, %d, is still running", named, pid)
	}
}
