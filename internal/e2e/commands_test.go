package e2e_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/exit"
	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/review/runstate"
)

func TestTheDefaultDoesNotBlock(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Simulator.Scenario(slowScenario)
	session.Repository.Write("internal/added.go", "package internal\n")

	printed, failures, code := session.Socrates("begin")
	if code != exit.NothingAsked {
		t.Fatalf("socrates review begin exited %d: %s", code, failures)
	}

	name := firstLine(printed)
	if !strings.Contains(printed, "socrates review status "+name) {
		t.Errorf("socrates review begin does not say how to follow the run:\n%s", printed)
	}

	run := session.WaitFor(name, runstate.Reviewing)
	if run.State.Terminal() {
		t.Fatalf("the run was already %s when socrates review begin returned", run.State)
	}

	_, _, statusCode := session.Socrates("status", name)
	if statusCode != exit.Working {
		t.Errorf("socrates review status of a running review exited %d, want %d", statusCode, exit.Working)
	}
}

func TestCancellingStopsEverything(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Simulator.Scenario(slowScenario)
	session.Repository.Write("internal/added.go", "package internal\n")

	name := session.Begin()
	session.WaitFor(name, runstate.Reviewing)
	started := session.Recorded(name)

	printed, failures, code := session.Socrates("cancel", name)
	if code != exit.NothingAsked {
		t.Fatalf("socrates review cancel exited %d: %s", code, failures)
	}
	if !strings.Contains(printed, name) {
		t.Errorf("socrates review cancel does not name the run it stopped:\n%s", printed)
	}

	run := session.Recorded(name)
	if run.State != runstate.Cancelled {
		t.Fatalf("the run is %s after being cancelled", run.State)
	}
	if _, err := os.Stat(started.Worktree); !os.IsNotExist(err) {
		t.Errorf("the worktree at %s survived the cancellation", started.Worktree)
	}
	waitForDeath(t, name, started.Reviewer, started.Agent)
}

func workingTree(t *testing.T, root string) map[string]string {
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

func configurationPath(t *testing.T, session *harness.Session) string {
	t.Helper()

	if session.Home == "" {
		t.Fatal("the harness left socrates no home of its own, so this test would read the person's own configuration")
	}
	return filepath.Join(session.Home, "config.yaml")
}
