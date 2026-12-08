package e2e_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/review/dialogue"
	"github.com/socrates-tools/socrates/review/prompt"
	"github.com/socrates-tools/socrates/review/report"
	"github.com/socrates-tools/socrates/review/runstate"
)

const answeredWrongly = "package internal\n\nfunc Answer(document string) int {\n\treturn len(document)\n}\n"

const answeredBetter = "package internal\n\nfunc Answer(document string) int {\n\tif document == \"\" {\n\t\treturn -1\n\t}\n\treturn len(document)\n}\n"

const patchableFindings = `{"findings":[{"id":"f1","severity":"error","file":"internal/added.go","line":3,"description":"Answer returns zero for an empty document, which is the same answer as for a document of length zero.","action":"auto-fix"},{"id":"f2","severity":"warning","file":"internal/added.go","line":3,"description":"The retry loop never backs off.","action":"auto-fix"},{"id":"f3","severity":"info","file":"internal/added.go","line":1,"description":"This package now owns two spellings of one idea.","action":"no-op"}],"risk_level":"medium","risk_rationale":"one changed path answers wrongly without erroring"}`

const nothingFoundAgain = `{"findings":[],"risk_level":"low","risk_rationale":"the patches answer what the first round found"}`

const foundAgain = `{"findings":[{"id":"g1","severity":"error","file":"internal/added.go","line":3,"description":"The rejected finding is still true of the code as it stands.","action":"auto-fix"}],"risk_level":"medium","risk_rationale":"what the author rejected is still there"}`

const unanswerableFinding = `{"findings":[{"id":"f1","severity":"error","file":"internal/added.go","line":3,"description":"The change takes away a behaviour the importer depends on, and nothing here can put it back.","action":"no-op"},{"id":"f2","severity":"warning","file":"internal/added.go","line":3,"description":"The retry loop never backs off.","action":"auto-fix"},{"id":"f3","severity":"info","file":"internal/added.go","line":1,"description":"This package now owns two spellings of one idea.","action":"no-op"}],"risk_level":"high","risk_rationale":"what holds the change is not something a patch closes"}`

const questionOnly = `{"findings":[{"id":"f1","severity":"error","file":"internal/added.go","line":3,"description":"This function does not look like something the product needs.","action":"ask-user"},{"id":"f2","severity":"info","file":"internal/added.go","line":1,"description":"This package now owns two spellings of one idea.","action":"no-op"}],"risk_level":"high","risk_rationale":"the change may not be wanted at all"}`

const questionAtTheCap = `{"findings":[{"id":"g1","severity":"error","file":"internal/added.go","line":3,"description":"The patch answers minus one for an empty document, and it is not clear the product wants a sentinel here at all.","action":"ask-user"}],"risk_level":"high","risk_rationale":"what the patch chose is a product decision nobody has made"}`

const questionOfIntent = `{"findings":[{"id":"f1","severity":"error","file":"internal/added.go","line":3,"description":"This function does not look like something the product needs.","action":"ask-user"},{"id":"f2","severity":"error","file":"internal/added.go","line":3,"description":"The guard is missing.","action":"auto-fix"},{"id":"f3","severity":"warning","file":"internal/added.go","line":3,"description":"The retry loop never backs off.","action":"auto-fix"}],"risk_level":"high","risk_rationale":"the change may not be wanted at all"}`

func dialogueScenario(first, second string) string {
	return "responses:\n  - when: \"" + prompt.ProvenanceHeading + "\"\n    structured: '" + second +
		"'\ndefault:\n  structured: '" + first + "'\n"
}

func parkedRun(t *testing.T, session *harness.Session, scenario string) string {
	t.Helper()

	session.Simulator.Scenario(scenario)
	session.Repository.Write("internal/added.go", answeredWrongly)

	name := session.Begin("--intent", "count the characters of a document")
	session.WaitFor(name, runstate.AwaitingResponse)
	return name
}

func respond(t *testing.T, session *harness.Session, arguments ...string) string {
	t.Helper()

	printed, failures, code := session.Socrates(append([]string{"respond"}, arguments...)...)
	if code != 4 {
		t.Fatalf("socrates review respond %s exited %d: %s\n%s", strings.Join(arguments, " "), code, failures, printed)
	}
	return printed
}

func TestTheDialogueJourney(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	name := parkedRun(t, session, dialogueScenario(patchableFindings, nothingFoundAgain))

	t.Run("A parked run is not finished", func(t *testing.T) {
		for _, command := range []string{"status", "findings"} {
			printed, failures, code := session.Socrates(command, name)
			if code != 4 {
				t.Errorf("socrates %s of a parked run exited %d, want 4: %s", command, code, failures)
			}
			for _, verdict := range []string{string(runstate.Clean), string(runstate.Escalated), string(runstate.Failed)} {
				if strings.Contains(printed, "verdict: "+verdict) {
					t.Errorf("socrates %s of a parked run printed a verdict:\n%s", command, printed)
				}
			}
		}
	})

	t.Run("A parked run has nothing left to tear down", func(t *testing.T) {
		if _, err := os.Stat(snapshotWorktree(session, name)); !os.IsNotExist(err) {
			t.Errorf("the round's worktree is still at %s when the run reads parked: the next round checks out that exact path, and socrates review continue races the teardown", snapshotWorktree(session, name))
		}
	})

	t.Run("A parked run holds no process identifiers", func(t *testing.T) {
		recorded := session.Recorded(name)
		if recorded.Reviewer != 0 || recorded.Agent != 0 {
			t.Errorf("a parked run records reviewer %d and agent %d, and both processes have exited: cancelling it later would signal whatever holds those numbers by then", recorded.Reviewer, recorded.Agent)
		}
	})

	t.Run("The rules arrive with the findings", func(t *testing.T) {
		printed, _, _ := session.Socrates("findings", name)
		for _, rule := range report.ResponseRules() {
			if !strings.Contains(printed, rule) {
				t.Errorf("socrates review findings does not carry the rule %q:\n%s", rule, printed)
			}
		}
	})

	session.Repository.Write("internal/added.go", answeredBetter)
	respond(t, session, name, "--finding", "f1", "--fixed", "--note", "an empty document now answers minus one")
	printed := respond(t, session, name, "--finding", "f2", "--rejected", "--reason", "there is no retry loop in this function at all")

	if !strings.Contains(printed, "a response can address") {
		t.Errorf("socrates review respond does not say the round is answered:\n%s", printed)
	}

	t.Run("Continuing when everything is answered", func(t *testing.T) {
		out, failures, code := session.Socrates("continue", name, "--wait")
		if code != 0 {
			t.Fatalf("socrates review continue --wait exited %d: %s\n%s", code, failures, out)
		}
		if !strings.Contains(out, string(runstate.Clean)) {
			t.Errorf("the second round did not end the run clean:\n%s", out)
		}
	})

	run := session.Run(name)
	if run.State != runstate.Clean {
		t.Fatalf("the run ended as %s: %s", run.State, reason(run))
	}

	invocations := session.Simulator.Invocations()
	if len(invocations) != 2 {
		t.Fatalf("the reviewer was invoked %d times across two rounds, want twice", len(invocations))
	}

	t.Run("The claims travel explicitly", func(t *testing.T) {
		delivered := invocations[1].Prompt
		block, present := prompt.BodyOf(prompt.Sections(delivered), prompt.PriorHeading)
		if !present {
			t.Fatalf("the second round was given no prior-round block:\n%s", delivered)
		}
		for _, carried := range []string{
			"f1", "Answer returns zero for an empty document",
			"f2", "The retry loop never backs off.",
			"an empty document now answers minus one",
			"there is no retry loop in this function at all",
		} {
			if !strings.Contains(block, carried) {
				t.Errorf("the prior-round block does not carry %q:\n%s", carried, block)
			}
		}
		if strings.Count(delivered, "there is no retry loop in this function at all") != 1 {
			t.Error("the author's claim reached the reviewer outside the labelled block")
		}
	})

	t.Run("A second round is permitted", func(t *testing.T) {
		if _, err := os.Stat(session.Round(name, 2).PromptPath()); err != nil {
			t.Errorf("the second round kept no prompt: %v", err)
		}
	})
}

func TestTheRejectionRefusedJourney(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	name := parkedRun(t, session, dialogueScenario(patchableFindings, foundAgain))

	respond(t, session, name, "--finding", "f1", "--fixed")
	respond(t, session, name, "--finding", "f2", "--rejected", "--reason", "the retry loop is bounded by the caller's deadline")

	out, failures, code := session.Socrates("continue", name, "--wait")
	if code != 1 {
		t.Fatalf("socrates review continue --wait exited %d where the second round found something blocking: %s\n%s", code, failures, out)
	}

	run := session.Run(name)

	t.Run("A third round is not", func(t *testing.T) {
		if run.State != runstate.Escalated {
			t.Fatalf("the second round left the run %s, want escalated: %s", run.State, reason(run))
		}
		if !strings.Contains(reason(run), "cap") {
			t.Errorf("the verdict does not say the round cap was reached: %q", reason(run))
		}
		if _, err := os.Stat(session.Round(name, 3).Directory); !os.IsNotExist(err) {
			t.Error("a third round was started")
		}
	})

	t.Run("A disputed finding may be found again", func(t *testing.T) {
		second, present, err := findingsOf(session, name, 2)
		if err != nil || !present {
			t.Fatalf("reading the second round's findings: %v", err)
		}
		if len(second.Findings) != 1 || second.Findings[0].ID != "g1" {
			t.Fatalf("the second round reported %+v", second.Findings)
		}
		if !strings.Contains(second.Findings[0].Description, "still true of the code") {
			t.Errorf("the second round did not report the disputed finding again: %q", second.Findings[0].Description)
		}
	})

	t.Run("An escalated run keeps everything", func(t *testing.T) {
		for _, path := range []string{
			session.Round(name, 1).PromptPath(),
			session.Round(name, 1).StreamPath(),
			session.Round(name, 1).FindingsPath(),
			session.Round(name, 1).ResponsesPath(),
			session.Round(name, 2).PromptPath(),
			session.Round(name, 2).StreamPath(),
			session.Round(name, 2).FindingsPath(),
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
	})
}

func TestTheAuthorEditsBetweenRounds(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	name := parkedRun(t, session, dialogueScenario(patchableFindings, nothingFoundAgain))

	base := session.Recorded(name).Base
	firstSnapshot := session.Recorded(name).Snapshot

	session.Repository.Write("internal/added.go", answeredBetter)
	session.Repository.Write("internal/added_test.go", "package internal\n\nfunc TestAnEmptyDocument(t *testing.T) {}\n")
	respond(t, session, name, "--finding", "f1", "--fixed", "--note", "an empty document now answers minus one")
	respond(t, session, name, "--finding", "f2", "--fixed", "--note", "there was no loop, so nothing to back off")

	if _, failures, code := session.Socrates("continue", name, "--wait"); code != 0 {
		t.Fatalf("socrates review continue --wait exited %d: %s", code, failures)
	}

	run := session.Recorded(name)
	first, hasFirst := run.Reviewed(1)
	second, hasSecond := run.Reviewed(2)
	if !hasFirst || !hasSecond {
		t.Fatalf("the run records %+v, want one entry per round", run.Reviews)
	}

	t.Run("Each round records what it reviewed", func(t *testing.T) {
		if first.Snapshot != firstSnapshot {
			t.Errorf("the first round records the snapshot %s, want %s", first.Snapshot, firstSnapshot)
		}
		if second.Snapshot == first.Snapshot {
			t.Error("the working tree changed between the rounds and both rounds record the same snapshot")
		}
	})

	t.Run("The base does not move between rounds", func(t *testing.T) {
		if first.Base != base || second.Base != base {
			t.Errorf("the rounds record the bases %s and %s, want %s", first.Base, second.Base, base)
		}
	})

	t.Run("The second round sees the patches", func(t *testing.T) {
		if held := session.Repository.Contents(second.Snapshot, "internal/added.go"); held != strings.TrimSpace(answeredBetter) {
			t.Errorf("the second round's snapshot does not hold the patched file:\n%s", held)
		}
		delivered := session.Simulator.Invocations()[1].Prompt
		if !strings.Contains(delivered, "+\t\treturn -1") {
			t.Errorf("the second round was not shown the patch as a diff:\n%s", delivered)
		}
	})

	t.Run("The second round sees the whole change", func(t *testing.T) {
		delivered := session.Simulator.Invocations()[1].Prompt
		for _, carried := range []string{base, second.Snapshot, "internal/added.go", "internal/added_test.go", "+func Answer(document string) int {"} {
			if !strings.Contains(delivered, carried) {
				t.Errorf("the second round's prompt does not carry %q:\n%s", carried, delivered)
			}
		}
	})

	t.Run("Two rounds, two directories", func(t *testing.T) {
		for _, path := range []string{
			session.Round(name, 1).PromptPath(),
			session.Round(name, 1).FindingsPath(),
			session.Round(name, 1).StreamPath(),
			session.Round(name, 1).ResponsesPath(),
			session.Round(name, 2).PromptPath(),
			session.Round(name, 2).FindingsPath(),
			session.Round(name, 2).StreamPath(),
		} {
			if _, err := os.Stat(path); err != nil {
				t.Errorf("%s is missing: %v", path, err)
			}
		}
		if _, err := os.Stat(session.Round(name, 2).ResponsesPath()); !os.IsNotExist(err) {
			t.Error("the first round's responses were written under the second round")
		}
		if first := session.File(session.Round(name, 1).PromptPath()); strings.Contains(first, prompt.PriorHeading) {
			t.Error("the first round's prompt was overwritten by the second round's")
		}
	})
}

func TestRespondRefusesWhatItCannotRecord(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	name := parkedRun(t, session, dialogueScenario(patchableFindings, nothingFoundAgain))

	t.Run("A rejection with no reason", func(t *testing.T) {
		for _, blank := range []string{"", "   "} {
			_, failures, code := session.Socrates("respond", name, "--finding", "f1", "--rejected", "--reason", blank)
			if code != 3 {
				t.Errorf("a rejection reasoned %q exited %d, want 3", blank, code)
			}
			if !strings.Contains(failures, "claim") {
				t.Errorf("the refusal does not say a rejection is a claim: %s", failures)
			}
			if _, err := os.Stat(session.Round(name, 1).ResponsesPath()); !os.IsNotExist(err) {
				t.Error("a rejection with no reason stored something")
			}
		}
	})

	t.Run("A flag that does not apply to the answer", func(t *testing.T) {
		for _, attempt := range []struct {
			named     string
			arguments []string
			names     string
		}{
			{named: "a fix reasoned", arguments: []string{"--fixed", "--reason", "I moved the guard above the loop"}, names: "--note"},
			{named: "a rejection noted", arguments: []string{"--rejected", "--note", "the loop is bounded by the caller's deadline"}, names: "--reason"},
			{named: "a decision noted", arguments: []string{"--decided", "--note", "Vic said to leave the endpoint alone"}, names: "--reason"},
			{named: "a fix and a decision at once", arguments: []string{"--fixed", "--decided", "--reason", "Vic said to leave it"}, names: "--decided"},
			{named: "no answer at all", arguments: []string{"--reason", "Vic said to leave it"}, names: "--decided"},
		} {
			_, failures, code := session.Socrates(append([]string{"respond", name, "--finding", "f1"}, attempt.arguments...)...)
			if code != 3 {
				t.Errorf("%s exited %d, want 3: what the author said would have been dropped without a word", attempt.named, code)
			}
			if !strings.Contains(failures, attempt.names) {
				t.Errorf("the refusal of %s does not name %s: %s", attempt.named, attempt.names, failures)
			}
			if _, err := os.Stat(session.Round(name, 1).ResponsesPath()); !os.IsNotExist(err) {
				t.Errorf("%s stored something", attempt.named)
			}
		}
	})

	t.Run("A reason is read only where it is asked for", func(t *testing.T) {
		_, failures, code := session.SocratesReading("bytes nobody meant as a reason", "respond", name, "--finding", "f1", "--rejected")
		if code != 3 {
			t.Fatalf("a rejection with no reason and a pipe on standard input exited %d, want 3: %s", code, failures)
		}
		if !strings.Contains(failures, "claim") {
			t.Errorf("the refusal does not say a rejection is a claim: %s", failures)
		}
		if _, err := os.Stat(session.Round(name, 1).ResponsesPath()); !os.IsNotExist(err) {
			t.Error("a rejection with no reason stored what was on standard input as the author's claim")
		}
	})

	t.Run("A response to a finding that does not exist", func(t *testing.T) {
		_, failures, code := session.Socrates("respond", name, "--finding", "f9", "--fixed")
		if code != 3 {
			t.Errorf("responding to a finding the round never produced exited %d, want 3", code)
		}
		if !strings.Contains(failures, "f9") {
			t.Errorf("the refusal does not name the identifier: %s", failures)
		}
		if _, err := os.Stat(session.Round(name, 1).ResponsesPath()); !os.IsNotExist(err) {
			t.Error("a response to a finding that does not exist stored something")
		}
	})

	t.Run("Changing a response", func(t *testing.T) {
		respond(t, session, name, "--finding", "f1", "--rejected", "--reason", "zero is the right answer for an empty document")
		printed := respond(t, session, name, "--finding", "f1", "--fixed", "--note", "on reflection the reviewer was right")

		if !strings.Contains(printed, "replaced") {
			t.Errorf("socrates review respond does not say that an earlier response was replaced:\n%s", printed)
		}

		recorded := readResponses(t, session, name)
		answer, _ := recorded.For("f1")
		if answer.Resolution != dialogue.Fixed {
			t.Errorf("the later response is %q, want %q", answer.Resolution, dialogue.Fixed)
		}
		if len(recorded.Recorded) != 2 {
			t.Errorf("the run holds %d responses, so the change of mind is not visible", len(recorded.Recorded))
		}
		if !strings.Contains(session.File(session.Round(name, 1).ResponsesPath()), "zero is the right answer") {
			t.Error("the response that was replaced is gone from the record")
		}
	})
}

func snapshotWorktree(session *harness.Session, name string) string {
	return filepath.Join(session.Store.Path(name), "worktree")
}

func readResponses(t *testing.T, session *harness.Session, name string) dialogue.Responses {
	t.Helper()

	recorded, err := session.Round(name, 1).Responses()
	if err != nil {
		t.Fatalf("reading the responses of %s: %v", name, err)
	}
	return recorded
}

func findingsOf(session *harness.Session, name string, round int) (findingsDocument, bool, error) {
	content, err := os.ReadFile(session.Round(name, round).FindingsPath())
	if err != nil {
		return findingsDocument{}, false, err
	}

	var document findingsDocument
	if err := json.Unmarshal(content, &document); err != nil {
		return findingsDocument{}, false, err
	}
	return document, true, nil
}

type findingsDocument struct {
	Findings []struct {
		ID          string `json:"id"`
		Description string `json:"description"`
	} `json:"findings"`
}
