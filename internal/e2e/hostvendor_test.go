package e2e_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/review/agent"
	"github.com/socrates-tools/socrates/review/runstate"
)

func startWithNoReviewerCLISet(t *testing.T, vendor agent.Vendor) *harness.Session {
	t.Helper()

	session := harness.StartFor(t, vendor)
	if err := os.Remove(filepath.Join(session.Home, "config.yaml")); err != nil && !os.IsNotExist(err) {
		t.Fatalf("leaving reviewer_cli unset: %v", err)
	}
	session.Repository.Write("internal/added.go", "package internal\n")
	return session
}

func TestAHostWithNoReviewerCLISetDecidesWhichReviewerRuns(t *testing.T) {
	t.Parallel()

	codex, _ := agent.Named("codex")
	for _, begun := range []struct {
		named     string
		simulates agent.Vendor
		arguments []string
		reviewer  string
	}{
		{"begin --host codex spawns codex", codex, []string{"--host", skillkit.Codex.Flag}, "codex"},
		{"begin --host claude spawns claude", agent.TheDefault(), []string{"--host", skillkit.ClaudeCode.Flag}, "claude"},
		{"begin with no host spawns claude", agent.TheDefault(), nil, "claude"},
	} {
		t.Run(begun.named, func(t *testing.T) {
			t.Parallel()
			session := startWithNoReviewerCLISet(t, begun.simulates)

			name := session.Begin(begun.arguments...)
			run := session.WaitForTerminal(name)

			if run.ReviewerCLI != begun.reviewer {
				t.Errorf("the run records the reviewer CLI %q, want %q (%s)", run.ReviewerCLI, begun.reviewer, run.State)
			}
			if invocations := session.Simulator.Invocations(); len(invocations) != 1 {
				t.Errorf("the %s simulator was invoked %d times, want once", begun.reviewer, len(invocations))
			}
		})
	}
}

func TestEveryRoundOfARunIsReviewedByTheCLIItsFirstRoundWas(t *testing.T) {
	t.Parallel()

	codex, _ := agent.Named("codex")
	for _, given := range [][]string{
		{"--host", skillkit.Codex.Flag},
		{"--host", skillkit.ClaudeCode.Flag},
		nil,
	} {
		t.Run("continue "+strings.Join(given, " "), func(t *testing.T) {
			t.Parallel()
			session := startWithNoReviewerCLISet(t, codex)
			session.Simulator.Scenario(dialogueScenario(patchableFindings, nothingFoundAgain))
			session.Repository.Write("internal/added.go", answeredWrongly)

			name := session.Begin("--host", skillkit.Codex.Flag, "--intent", "count the characters of a document")
			session.WaitFor(name, runstate.AwaitingResponse)
			respond(t, session, name, "--finding", "f1", "--fixed")
			respond(t, session, name, "--finding", "f2", "--rejected", "--reason", "the retry loop is bounded by the caller's deadline")

			arguments := append([]string{"continue", name, "--wait"}, given...)
			if out, failures, code := session.Socrates(arguments...); code != 0 {
				t.Fatalf("socrates review %s exited %d: %s\n%s", strings.Join(arguments, " "), code, failures, out)
			}

			run := session.Run(name)
			if run.ReviewerCLI != "codex" {
				t.Errorf("the run records the reviewer CLI %q after a continue, want codex", run.ReviewerCLI)
			}
			if invocations := session.Simulator.Invocations(); len(invocations) != 2 {
				t.Errorf("the codex simulator was invoked %d times across two rounds, want twice", len(invocations))
			}
		})
	}
}
