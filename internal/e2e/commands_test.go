package e2e_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/exit"
	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/review/runstate"
)

func TestTheDesignNamespaceTypedBarePrintsHelpAndStartsNothing(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	before := session.Repository.Status()

	printed, failures, code := session.Top("design")
	if code != exit.NothingAsked {
		t.Fatalf("socrates design exited %d: %s", code, failures)
	}
	if !strings.Contains(printed, "Available Commands:") {
		t.Errorf("socrates design printed no help:\n%s", printed)
	}
	if names := session.Names(); len(names) != 0 {
		t.Errorf("typing the design namespace bare started a run: %v", names)
	}
	if after := session.Repository.Status(); after != before {
		t.Errorf("typing the design namespace bare changed the repository under review:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func TestTheTopLevelOffersNothingAWorkflowOwns(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)

	for _, arguments := range [][]string{
		{"begin"},
		{"serve"},
		{"poll"},
		{"status"},
		{"findings"},
	} {
		printed, failures, code := session.Top(arguments...)
		if code != exit.Unusable {
			t.Errorf("socrates %s exited %d, want the usage code: %s%s", strings.Join(arguments, " "), code, printed, failures)
		}
		if strings.TrimSpace(printed) != "" {
			t.Errorf("socrates %s printed %q, so something started", strings.Join(arguments, " "), printed)
		}
		if !strings.Contains(failures, arguments[0]) {
			t.Errorf("the refusal does not name %q: %s", arguments[0], failures)
		}
	}

	if names := session.Names(); len(names) != 0 {
		t.Errorf("a top-level workflow verb started a run: %v", names)
	}
}

func commandsIn(help string) []string {
	var listed []string
	inside := false

	for line := range strings.SplitSeq(help, "\n") {
		if strings.HasPrefix(line, "Available Commands:") {
			inside = true
			continue
		}
		if !inside {
			continue
		}
		if strings.TrimSpace(line) == "" {
			break
		}
		listed = append(listed, strings.Fields(line)[0])
	}

	slices.Sort(listed)
	return listed
}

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

func TestWaitingReturnsTheVerdict(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Simulator.Scenario(cleanScenario)
	session.Repository.Write("internal/added.go", "package internal\n")

	printed, failures, code := session.Socrates("begin", "--wait")
	if code != exit.NothingAsked {
		t.Fatalf("socrates review begin --wait exited %d: %s\n%s", code, failures, printed)
	}
	if !strings.Contains(printed, string(runstate.Clean)) {
		t.Errorf("socrates review begin --wait does not report the verdict:\n%s", printed)
	}

	run := session.Run(firstLine(printed))
	if run.State != runstate.Clean {
		t.Errorf("the run is %s after socrates review begin --wait returned zero", run.State)
	}
}

func TestStartingIsNotAVerdict(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Simulator.Scenario(escalatingScenario)
	session.Repository.Write("internal/added.go", "package internal\n")

	printed, failures, code := session.Socrates("begin")
	if code != exit.NothingAsked {
		t.Fatalf("socrates review begin exited %d for a run that later escalates: %s", code, failures)
	}

	run := session.WaitForTerminal(firstLine(printed))
	if run.State != runstate.Escalated {
		t.Fatalf("the run ended as %s, want escalated: %s", run.State, reason(run))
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

func TestCancellingATerminalRunChangesNothing(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Simulator.Scenario(cleanScenario)
	session.Repository.Write("internal/added.go", "package internal\n")

	name := session.Begin()
	before := session.WaitForTerminal(name)

	printed, failures, code := session.Socrates("cancel", name)
	if code != exit.NothingAsked {
		t.Fatalf("socrates review cancel of a finished run exited %d: %s", code, failures)
	}
	if !strings.Contains(printed, string(before.State)) {
		t.Errorf("socrates review cancel does not say the run had already finished as %s:\n%s", before.State, printed)
	}

	after := session.Recorded(name)
	if after.State != before.State {
		t.Errorf("cancelling a %s run made it %s", before.State, after.State)
	}
}

func TestNoConfigurationFileIsCreated(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Simulator.Scenario(cleanScenario)
	session.Repository.Write("internal/added.go", "package internal\n")

	name := session.Begin()
	run := session.WaitForTerminal(name)
	if run.State != runstate.Clean {
		t.Fatalf("the run ended as %s with no configuration file present: %s", run.State, reason(run))
	}

	path := configurationPath(t, session)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("socrates created %s", path)
	}
}

func TestTheReviewerModelIsWhatTheConfigurationSays(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Simulator.Scenario(cleanScenario)
	session.Repository.Write("internal/added.go", "package internal\n")

	path := configurationPath(t, session)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating the configuration directory: %v", err)
	}
	if err := os.WriteFile(path, []byte("roles:\n  reviewer:\n    model: sonnet\n    effort: low\n"), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}

	name := session.Begin()
	session.WaitForTerminal(name)

	invocation := session.Simulator.OnlyInvocation()
	if invocation.Model != "sonnet" {
		t.Errorf("the reviewer was invoked with the model %q, want the configured one", invocation.Model)
	}
	if invocation.Effort != "low" {
		t.Errorf("the reviewer was invoked with the effort %q, want the configured one", invocation.Effort)
	}
}

func TestTheRepositoryIsNeverWrittenTo(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Simulator.Scenario(escalatingScenario)
	session.Repository.Write("internal/added.go", "package internal\n")

	before := session.Repository.Status()
	tracked := workingTree(t, session.Repository.Root)

	name := session.Begin()
	run := session.WaitForTerminal(name)
	if run.State != runstate.Escalated {
		t.Fatalf("the run ended as %s: %s", run.State, reason(run))
	}

	if after := session.Repository.Status(); after != before {
		t.Errorf("git status changed:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if after := workingTree(t, session.Repository.Root); !maps.Equal(after, tracked) {
		t.Errorf("the working tree changed:\nbefore: %v\nafter: %v", tracked, after)
	}
	for path := range workingTree(t, session.Repository.Root) {
		if strings.Contains(strings.ToLower(path), "socrates") || strings.Contains(path, "socrates") {
			t.Errorf("socrates left %s inside the repository", path)
		}
	}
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
