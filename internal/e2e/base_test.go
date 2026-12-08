package e2e_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/socrates-tools/socrates/internal/exit"
	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/review/prompt"
	"github.com/socrates-tools/socrates/review/runstate"
)

const theBranchesOwnWork = "package internal\n\nfunc Added(document string) int {\n\treturn len(document)\n}\n"

func aBranchAndATrunkThatMoved(t *testing.T, session *harness.Session) string {
	t.Helper()

	repository := session.Repository
	repository.Write("shared/trunk.go", "package shared\n\nconst What = \"the trunk when the branch left it\"\n")
	forked := repository.Commit("what the trunk had when the branch left it")

	repository.Git("switch", "--quiet", "--create", "feature")
	repository.Write("internal/added.go", theBranchesOwnWork)
	repository.Commit("the branch's own committed work")

	repository.Git("switch", "--quiet", "main")
	repository.Write("shared/trunk.go", "package shared\n\nconst What = \"what the trunk did afterwards\"\n")
	repository.Write("shared/moved.go", "package shared\n\nfunc Moved() {}\n")
	repository.Commit("the trunk moved on")

	repository.Git("switch", "--quiet", "feature")
	return forked
}

func TestANamedBaseReviewsTheBranchesOwnWork(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Simulator.Scenario(cleanScenario)

	forked := aBranchAndATrunkThatMoved(t, session)
	session.Repository.Write("internal/uncommitted.go", "package internal\n\nfunc Uncommitted() {}\n")

	name := session.Begin("--base", "main", "--intent", "count the characters of a document")
	run := session.WaitFor(name, runstate.Clean)

	if run.Base != forked {
		t.Errorf("the run is based on %s, want the fork point %s: the diff would report every file the trunk changed as one the branch deleted", run.Base, forked)
	}

	delivered := session.Simulator.OnlyInvocation().Prompt
	sections := prompt.Sections(delivered)

	touched, present := prompt.BodyOf(sections, prompt.ChangedHeading)
	if !present {
		t.Fatalf("the reviewer was told nothing about which files the change touches:\n%s", delivered)
	}
	want := []string{"- internal/added.go", "- internal/uncommitted.go"}
	if diff := cmp.Diff(want, strings.Split(strings.TrimSpace(touched), "\n")); diff != "" {
		t.Errorf("the files the reviewer was told the change touches differ (-want +got):\n%s", diff)
	}

	change, present := prompt.BodyOf(sections, prompt.ChangeHeading)
	if !present {
		t.Fatalf("the reviewer was given no diff:\n%s", delivered)
	}
	for _, own := range []string{"func Added(document string) int", "func Uncommitted()"} {
		if !strings.Contains(change, own) {
			t.Errorf("the diff the reviewer was given does not hold %q, which the branch wrote:\n%s", own, change)
		}
	}
	for _, theTrunks := range []string{"shared/moved.go", "the trunk when the branch left it"} {
		if strings.Contains(change, theTrunks) {
			t.Errorf("the diff the reviewer was given holds %q, which is the trunk's work rather than the branch's:\n%s", theTrunks, change)
		}
	}
}

func TestANamedBaseIsPinnedForTheWholeRun(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Simulator.Scenario(dialogueScenario(patchableFindings, nothingFoundAgain))

	forked := aBranchAndATrunkThatMoved(t, session)
	session.Repository.Write("internal/added.go", answeredWrongly)

	name := session.Begin("--base", "main", "--intent", "count the characters of a document")
	session.WaitFor(name, runstate.AwaitingResponse)

	session.Repository.Write("internal/added.go", answeredBetter)
	respond(t, session, name, "--finding", "f1", "--fixed", "--note", "an empty document now answers minus one")
	respond(t, session, name, "--finding", "f2", "--rejected", "--reason", "there is no retry loop in this function at all")
	session.Repository.Commit("the author committed the patches while the run waited")

	if _, failures, code := session.Socrates("continue", name, "--wait"); code != exit.NothingAsked {
		t.Fatalf("socrates review continue --wait exited %d: %s", code, failures)
	}

	second, present := session.Recorded(name).Reviewed(2)
	if !present {
		t.Fatal("the run records no second round")
	}
	if second.Base != forked {
		t.Errorf("the second round is diffed against %s, want the fork point the run began with, %s", second.Base, forked)
	}

	delivered := session.Simulator.Invocations()[1].Prompt
	if !strings.Contains(delivered, "+func Answer(document string) int {") {
		t.Errorf("the second round was diffed against the commit the author made rather than against the run's base:\n%s", delivered)
	}
}
