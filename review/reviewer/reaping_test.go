package reviewer_test

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/socrates-tools/socrates/internal/process"
	"github.com/socrates-tools/socrates/review/agent"
	"github.com/socrates-tools/socrates/review/reviewer"
	"github.com/socrates-tools/socrates/review/runlog"
	"github.com/socrates-tools/socrates/review/runstate"
)

type holdingAgent struct {
	recorder runlog.Recorder
	pid      int
	started  chan<- struct{}
	release  <-chan struct{}
}

func (a holdingAgent) Run(context.Context, agent.Request) (agent.Response, error) {
	if err := a.recorder.Record(runlog.Event{Kind: agent.EventStarted, Fields: map[string]any{"process": a.pid}}); err != nil {
		return agent.Response{}, err
	}
	close(a.started)
	<-a.release
	return agent.Response{}, context.Canceled
}

func aProcessInItsOwnGroup(t *testing.T) (*exec.Cmd, <-chan struct{}) {
	t.Helper()

	command := exec.Command("sleep", "120")
	process.Detach(command)
	if err := command.Start(); err != nil {
		t.Fatalf("starting a process to be reaped: %v", err)
	}
	gone := make(chan struct{})
	go func() {
		_ = command.Wait()
		close(gone)
	}()
	t.Cleanup(func() { _ = process.KillGroup(command.Process.Pid) })
	return command, gone
}

func TestReapingHappensOnCancellation(t *testing.T) {
	s := newScene(t).changed("package internal\n")
	name := s.begin().Name

	supervisor, supervisorGone := aProcessInItsOwnGroup(t)
	agentProcess, agentGone := aProcessInItsOwnGroup(t)
	started, release := make(chan struct{}), make(chan struct{})
	s.process = supervisor.Process.Pid
	s.newAgent = func(recorder runlog.Recorder) agent.Agent {
		return holdingAgent{recorder: recorder, pid: agentProcess.Process.Pid, started: started, release: release}
	}

	supervised := make(chan error, 1)
	go func() { supervised <- s.supervising(name) }()
	<-started

	if held := s.load(name); held.Agent != agentProcess.Process.Pid || held.Reviewer != supervisor.Process.Pid {
		t.Fatalf("the run names the agent %d and the reviewer %d, want %d and %d, so cancelling it reaches no process", held.Agent, held.Reviewer, agentProcess.Process.Pid, supervisor.Process.Pid)
	}

	stopped, err := reviewer.Cancel(context.Background(), s.store, name)
	if err != nil {
		t.Fatalf("cancelling the run: %v", err)
	}
	if stopped.State != runstate.Cancelled {
		t.Errorf("the cancelled run reads as %s", stopped.State)
	}

	for what, gone := range map[string]<-chan struct{}{"agent": agentGone, "reviewer": supervisorGone} {
		select {
		case <-gone:
		case <-time.After(10 * time.Second):
			t.Errorf("the %s is still running after the run was cancelled", what)
		}
	}
	close(release)
	<-supervised
}

func TestTheWorktreeCanBeRemovedAfterTheRound(t *testing.T) {
	s := newScene(t).answering(nothingFound).changed("package internal\n")
	name := s.begin().Name

	worktree := s.load(name).Worktree
	if worktree == "" {
		t.Fatal("the run records no worktree")
	}

	run := s.supervise(name)

	if _, err := os.Stat(worktree); err == nil {
		t.Errorf("%s is still on disk after the round ended as %s", worktree, run.State)
	}
	if listed := s.place.Repository.Worktrees(); strings.Contains(listed, worktree) {
		t.Errorf("git worktree list still names %s:\n%s", worktree, listed)
	}
}
