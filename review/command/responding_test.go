package command_test

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/exit"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/internal/testing/inprocess"
	"github.com/socrates-tools/socrates/review/dialogue"
	"github.com/socrates-tools/socrates/review/report"
	"github.com/socrates-tools/socrates/review/runstate"
	"github.com/socrates-tools/socrates/review/skill"
)

const screenshotBytes = "\x89PNG\r\n\x1a\nwhat the person saw on their screen"

func parked(t *testing.T, place *inprocess.Place, findings string) string {
	t.Helper()
	return record(t, onDisk{repository: place.Repository.Root, state: runstate.AwaitingResponse, findings: findings})
}

func respond(t *testing.T, arguments ...string) string {
	t.Helper()

	result := review(t, append([]string{"respond"}, arguments...)...)
	if result.Code != exit.Working {
		t.Fatalf("socrates review respond %s exited %d: %s\n%s", strings.Join(arguments, " "), result.Code, result.Failures, result.Out)
	}
	return result.Out
}

func refuse(t *testing.T, arguments ...string) string {
	t.Helper()

	result := review(t, arguments...)
	if result.Code != exit.Unusable {
		t.Fatalf("socrates review %s exited %d, want a refusal: %s\n%s", strings.Join(arguments, " "), result.Code, result.Failures, result.Out)
	}
	return result.Failures
}

func attachable(t *testing.T, name, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	write(t, path, content)
	return path
}

func TestRespondingIsOneFindingAtATime(t *testing.T) {
	place := inprocess.Here(t)
	name := parked(t, place, patchableFindings)

	t.Run("One finding per invocation", func(t *testing.T) {
		documented := review(t, "respond", "--help")
		if documented.Code != exit.NothingAsked {
			t.Fatalf("socrates review respond --help exited %d", documented.Code)
		}
		for line := range strings.SplitSeq(documented.Out, "\n") {
			fields := strings.Fields(line)
			for position, field := range fields {
				if !strings.HasPrefix(field, "--") || position+1 >= len(fields) {
					continue
				}
				if field == "--attach" {
					continue
				}
				if fields[position+1] == "stringArray" || fields[position+1] == "stringSlice" {
					t.Errorf("socrates review respond takes several values for %s: %s", field, line)
				}
			}
		}

		respond(t, name, "--finding", "f1", "--finding", "f2", "--fixed")
		if recorded := responsesTo(t, name); len(recorded.Recorded) != 1 {
			t.Errorf("naming two findings in one invocation recorded %d responses: %+v", len(recorded.Recorded), recorded)
		}

		failures := refuse(t, "respond", "f1", "f2", "--fixed")
		if !strings.Contains(failures, "--finding") {
			t.Errorf("the refusal does not say that the one finding is named with a flag: %s", failures)
		}
	})

	t.Run("A reason from standard input", func(t *testing.T) {
		const reason = "The first line of why this finding is wrong.\nThe second line, which a shell would have eaten.\n"

		result := reviewReading(t, reason, "respond", name, "--finding", "f1", "--rejected", "--reason", "-")
		if result.Code != exit.Working {
			t.Fatalf("socrates review respond reading its reason from standard input exited %d: %s\n%s", result.Code, result.Failures, result.Out)
		}

		answer, present := responsesTo(t, name).For("f1")
		if !present {
			t.Fatalf("nothing was stored against f1")
		}
		if answer.Reason != reason {
			t.Errorf("the reason reads %q, want %q verbatim", answer.Reason, reason)
		}
	})
}

func TestADecisionsReasonFromStandardInput(t *testing.T) {
	const decided = "Vic decided the function stays.\nThe migration reads it, and nothing else does.\n"

	place := inprocess.Here(t)
	name := parked(t, place, questionOfIntent)

	result := reviewReading(t, decided, "respond", name, "--finding", "f1", "--decided", "--reason", "-")
	if result.Code != exit.Working {
		t.Fatalf("socrates review respond --decided reading its reason from standard input exited %d: %s\n%s", result.Code, result.Failures, result.Out)
	}

	answer, present := responsesTo(t, name).For("f1")
	if !present {
		t.Fatalf("nothing was stored against f1")
	}
	if answer.Resolution != dialogue.Decided {
		t.Errorf("f1 is recorded as %q, want %q", answer.Resolution, dialogue.Decided)
	}
	if answer.Reason != decided {
		t.Errorf("what the person decided reads %q, want %q verbatim", answer.Reason, decided)
	}

	t.Run("A reason is read only where it is asked for", func(t *testing.T) {
		refused := reviewReading(t, "bytes nobody meant as a reason", "respond", name, "--finding", "f1", "--decided")
		if refused.Code != exit.Unusable {
			t.Fatalf("a decision with no reason and a pipe on standard input exited %d, want 3: %s", refused.Code, refused.Failures)
		}
		if !strings.Contains(refused.Failures, "claim") {
			t.Errorf("the refusal does not say a decision is a claim: %s", refused.Failures)
		}
		if again := responsesTo(t, name); len(again.Recorded) != 1 {
			t.Errorf("the run holds %d responses, so what was on standard input was stored as the person's decision", len(again.Recorded))
		}
	})
}

func TestChangingADecisionKeepsWhatWasSaidFirst(t *testing.T) {
	// scenario: Changing a response
	place := inprocess.Here(t)
	name := parked(t, place, questionOfIntent)

	respond(t, name, "--finding", "f1", "--decided", "--reason", "Vic said to take the function out")
	printed := respond(t, name, "--finding", "f1", "--decided", "--reason", "Vic changed their mind, and the function stays")

	if !strings.Contains(printed, "replaced") {
		t.Errorf("socrates review respond does not say that an earlier decision was replaced:\n%s", printed)
	}

	recorded := responsesTo(t, name)
	if len(recorded.Recorded) != 2 {
		t.Errorf("the run holds %d responses, so the change of mind is not visible", len(recorded.Recorded))
	}
	answer, _ := recorded.For("f1")
	if answer.Reason != "Vic changed their mind, and the function stays" {
		t.Errorf("the decision the next reviewer receives reads %q", answer.Reason)
	}
	held, err := os.ReadFile(store(t).Round(name, 1).ResponsesPath())
	if err != nil {
		t.Fatalf("reading the responses: %v", err)
	}
	if !strings.Contains(string(held), "take the function out") {
		t.Error("the decision that was replaced is gone from the record")
	}
}

func TestRespondingToARunThatIsNotAwaitingResponses(t *testing.T) {
	place := inprocess.Here(t)
	name := record(t, onDisk{repository: place.Repository.Root, state: runstate.Clean, findings: nothingFound})

	failures := refuse(t, "respond", name, "--finding", "f1", "--fixed")
	if !strings.Contains(failures, string(runstate.Clean)) {
		t.Errorf("the refusal does not name the run's state: %s", failures)
	}
	if _, err := os.Stat(store(t).Round(name, 1).ResponsesPath()); !os.IsNotExist(err) {
		t.Error("a response was stored against a clean run")
	}
}

func TestAnEscalatedRunTakesNoResponse(t *testing.T) {
	// scenario: Responding to a run that is not awaiting responses
	place := inprocess.Here(t)
	name := record(t, onDisk{repository: place.Repository.Root, state: runstate.Escalated, findings: escalatingFindings})

	readable := review(t, "findings", name)
	if readable.Code != exit.SomethingAsked {
		t.Errorf("socrates review findings of an escalated run exited %d, want 1", readable.Code)
	}
	for _, rule := range report.ResponseRules() {
		if strings.Contains(readable.Out, rule) {
			t.Errorf("an escalated run offered its findings for a response:\n%s", readable.Out)
		}
	}

	failures := refuse(t, "respond", name, "--finding", "f2", "--fixed")
	if !strings.Contains(failures, string(runstate.Escalated)) {
		t.Errorf("the refusal does not name the run's state: %s", failures)
	}
	if _, err := os.Stat(store(t).Round(name, 1).ResponsesPath()); !os.IsNotExist(err) {
		t.Error("a response was stored against a run that escalated")
	}
}

func TestTheIntentQuestionJourney(t *testing.T) {
	// scenario: A question about intent stops the loop at once
	place := inprocess.Here(t)
	name := parked(t, place, questionOfIntent)

	status := review(t, "status", name)
	if status.Code != exit.Working {
		t.Fatalf("a round holding a question of intent exited %d: %s\n%s", status.Code, status.Failures, status.Out)
	}

	readable := review(t, "findings", name)
	for _, handed := range []string{"f1", "f2", "f3"} {
		if !strings.Contains(readable.Out, handed) {
			t.Errorf("the person was not handed %s:\n%s", handed, readable.Out)
		}
	}
	for _, rule := range report.ResponseRules() {
		if !strings.Contains(readable.Out, rule) {
			t.Errorf("a run parked on a question does not carry the rule %q:\n%s", rule, readable.Out)
		}
	}

	refused := refuse(t, "respond", name, "--finding", "f1", "--fixed")
	if !strings.Contains(refused, string(dialogue.Decided)) {
		t.Errorf("the refusal does not name the resolution that applies: %s", refused)
	}
	if _, err := os.Stat(store(t).Round(name, 1).ResponsesPath()); !os.IsNotExist(err) {
		t.Error("a patch claimed against a question stored something")
	}
}

func TestContinuingTooEarly(t *testing.T) {
	place := inprocess.Here(t)
	name := parked(t, place, patchableFindings)

	result := review(t, "continue", name)
	if result.Code != exit.Unusable {
		t.Errorf("socrates review continue with nothing answered exited %d, want 3: %s", result.Code, result.Failures)
	}
	for _, named := range []string{"f1", "f2"} {
		if !strings.Contains(result.Failures, named) {
			t.Errorf("the refusal does not name %s: %s", named, result.Failures)
		}
	}
	if _, err := os.Stat(store(t).Round(name, 2).Directory); !os.IsNotExist(err) {
		t.Error("a second round was started with nothing answered")
	}
	if run, err := store(t).Load(name); err != nil || run.State != runstate.AwaitingResponse {
		t.Errorf("refusing to continue moved the run to %v (%v)", run, err)
	}
}

func TestContinuingWithAQuestionUnanswered(t *testing.T) {
	place := inprocess.Here(t)
	name := parked(t, place, questionOfIntent)

	respond(t, name, "--finding", "f2", "--fixed", "--note", "the guard is above the loop now")
	respond(t, name, "--finding", "f3", "--rejected", "--reason", "there is no retry loop in this function at all")

	result := review(t, "continue", name)
	if result.Code != exit.Unusable {
		t.Fatalf("continuing with the question unanswered exited %d, want 3: %s", result.Code, result.Failures)
	}
	if !strings.Contains(result.Failures, "f1") {
		t.Errorf("the refusal does not name the finding that asks a person: %s", result.Failures)
	}
	if !strings.Contains(result.Failures, "person") {
		t.Errorf("the refusal does not say that a person is what is waited on: %s", result.Failures)
	}
	if _, err := os.Stat(store(t).Round(name, 2).Directory); !os.IsNotExist(err) {
		t.Error("a second round was started with the question unanswered")
	}
	if run, err := store(t).Load(name); err != nil || run.State != runstate.AwaitingResponse {
		t.Errorf("refusing to continue moved the run to %v (%v)", run, err)
	}
}

func TestAParkedRoundWaitsOnAQuestionAndOnAPatch(t *testing.T) {
	place := inprocess.Here(t)
	name := parked(t, place, questionOfIntent)

	waiting := review(t, "status", name)
	for _, said := range []string{"unanswered: 3", "needing a person rather than a patch: 1"} {
		if !strings.Contains(waiting.Out, said) {
			t.Errorf("the status does not say %q, so a caller cannot tell what the round waits on:\n%s", said, waiting.Out)
		}
	}

	if refused := review(t, "continue", name); refused.Code != exit.Unusable {
		t.Errorf("continuing with nothing answered exited %d: %s", refused.Code, refused.Failures)
	}

	respond(t, name, "--finding", "f1", "--decided", "--reason", "Vic decided the function stays")
	if refused := review(t, "continue", name); refused.Code != exit.Unusable {
		t.Errorf("continuing with the question answered and the patches unanswered exited %d: %s", refused.Code, refused.Failures)
	}

	respond(t, name, "--finding", "f2", "--fixed", "--note", "the guard is above the read now")
	if refused := review(t, "continue", name); refused.Code != exit.Unusable {
		t.Errorf("continuing with one patchable finding still unanswered exited %d: %s", refused.Code, refused.Failures)
	}
	respond(t, name, "--finding", "f3", "--rejected", "--reason", "there is no retry loop in this function at all")

	if answered := review(t, "status", name); !strings.Contains(answered.Out, "unanswered: 0") {
		t.Errorf("the status does not report zero unanswered once every finding has an answer:\n%s", answered.Out)
	}
}

func TestTheLoopStopsWhereTheSkillSaysToStop(t *testing.T) {
	ran := func(t *testing.T, arguments ...string) []skillkit.Invocation {
		t.Helper()

		var invoked []skillkit.Invocation
		command := arguments[0]
		invoked = append(invoked, skillkit.Invocation{Binary: skill.Name, Command: command})
		for _, argument := range arguments[1:] {
			if strings.HasPrefix(argument, "--") {
				invoked = append(invoked, skillkit.Invocation{Binary: skill.Name, Command: command, Flag: argument})
			}
		}
		return invoked
	}
	namedBySkill := func(t *testing.T, invoked []skillkit.Invocation) {
		t.Helper()

		named := skillkit.Named(skill.All(), skill.Namespaces)
		for _, one := range invoked {
			if !slices.Contains(named, one) {
				t.Errorf("the journey ran %s %s %s, which the skill does not name, so it is not the loop the skill describes", one.Binary, one.Command, one.Flag)
			}
		}
	}

	t.Run(string(runstate.Escalated), func(t *testing.T) {
		place := inprocess.Here(t)
		name := record(t, onDisk{repository: place.Repository.Root, state: runstate.Escalated, findings: escalatingFindings})
		var invoked []skillkit.Invocation

		status := review(t, "status", name)
		invoked = append(invoked, ran(t, "status", name)...)
		if status.Code != exit.SomethingAsked {
			t.Fatalf("socrates review status of an escalated run exited %d, want 1", status.Code)
		}

		reported := review(t, "findings", name)
		invoked = append(invoked, ran(t, "findings", name)...)
		for _, handed := range []string{"f1", "f2", "f3"} {
			if !strings.Contains(reported.Out, handed) {
				t.Errorf("the person is not handed %s:\n%s", handed, reported.Out)
			}
		}
		answered := review(t, "respond", name, "--finding", "f2", "--fixed")
		invoked = append(invoked, ran(t, "respond", name, "--finding", "f2", "--fixed")...)
		if answered.Code != exit.Unusable {
			t.Errorf("answering an escalated run exited %d, and the skill says to hand these to the person and stop: %s", answered.Code, answered.Failures)
		}

		namedBySkill(t, invoked)
	})

	t.Run(string(runstate.Failed), func(t *testing.T) {
		place := inprocess.Here(t)
		name := record(t, onDisk{repository: place.Repository.Root, state: runstate.Failed, reason: "no review completed: the reviewer returned nothing"})
		var invoked []skillkit.Invocation

		status := review(t, "status", name)
		invoked = append(invoked, ran(t, "status", name)...)
		if status.Code != exit.Failed {
			t.Fatalf("socrates review status of a failed run exited %d, want 2", status.Code)
		}
		reported := review(t, "findings", name)
		invoked = append(invoked, ran(t, "findings", name)...)
		if !strings.Contains(reported.Out, "no review completed") {
			t.Errorf("what the loop reads about a failed run does not say that no review completed:\n%s", reported.Out)
		}

		namedBySkill(t, invoked)
	})

	t.Run(string(runstate.AwaitingResponse), func(t *testing.T) {
		place := inprocess.Here(t)
		name := parked(t, place, patchableFindings)
		var invoked []skillkit.Invocation

		status := review(t, "status", name)
		invoked = append(invoked, ran(t, "status", name)...)
		if status.Code != exit.Working {
			t.Fatalf("socrates review status of a parked run exited %d, want 4", status.Code)
		}
		continued := review(t, "continue", name)
		invoked = append(invoked, ran(t, "continue", name)...)
		if continued.Code != exit.Unusable {
			t.Errorf("continuing with nothing answered exited %d, and the skill says every finding that can be patched needs an answer first: %s", continued.Code, continued.Failures)
		}
		if again := review(t, "status", name); !strings.Contains(again.Out, string(runstate.AwaitingResponse)) {
			t.Errorf("the run moved on its own, and only an answer ends a parked round:\n%s", again.Out)
		}

		namedBySkill(t, invoked)
	})
}

func TestASettlementIsRefusedOnARunThatHasSomebodyToAsk(t *testing.T) {
	place := inprocess.Here(t)
	name := parked(t, place, questionOnly)

	refused := refuse(t, "respond", name, "--finding", "f1", "--settled", "--reason", "the function stays")
	if !strings.Contains(refused, "--decided") {
		t.Errorf("the refusal does not name --decided as what the finding takes: %s", refused)
	}

	respond(t, name, "--finding", "f1", "--decided", "--reason", "Vic said the function stays")
	answer, present := responsesTo(t, name).For("f1")
	if !present || string(answer.Resolution) != "decided" {
		t.Errorf("a decision on a run with somebody to ask is recorded as %+v, want decided", answer)
	}

	if status := review(t, "status", name); strings.Contains(status.Out, "nobody to ask") {
		t.Errorf("the status of a run begun without --nobody-to-ask says nobody is there to ask:\n%s", status.Out)
	}
}

func TestForwardingIsRefusedOnMyOwnChange(t *testing.T) {
	place := inprocess.Here(t)
	name := parked(t, place, patchableFindings)

	refused := refuse(t, "respond", name, "--finding", "f1", "--forwarded")
	if !strings.Contains(refused, "--not-my-change") {
		t.Errorf("the refusal does not name the flag that says a change is somebody else's: %s", refused)
	}
}

func TestAnAttachmentIsAcceptedWithEveryResolutionButForwarded(t *testing.T) {
	place := inprocess.Here(t)
	name := record(t, onDisk{repository: place.Repository.Root, state: runstate.AwaitingResponse, findings: patchableFindings, notMyChange: true})
	picture := attachable(t, "shown.png", screenshotBytes)

	for finding, resolution := range map[string][]string{
		"f1": {"--rejected", "--reason", "the reviewer misread it"},
		"f2": {"--dropped", "--reason", "true and not worth raising"},
	} {
		result := review(t, append([]string{"respond", name, "--finding", finding, "--attach", picture}, resolution...)...)
		if result.Code != exit.Working {
			t.Errorf("respond %s %s --attach exited %d: %s\n%s", finding, resolution[0], result.Code, result.Failures, result.Out)
		}
	}

	t.Run("A forward with an attachment is refused naming why and records nothing", func(t *testing.T) {
		round := store(t).Round(name, 1)
		before, _ := os.ReadFile(round.ResponsesPath())
		refused := refuse(t, "respond", name, "--finding", "f3", "--forwarded", "--attach", picture)
		for _, named := range []string{"forward", "pull request", "file"} {
			if !strings.Contains(refused, named) {
				t.Errorf("the refusal does not name %q: %s", named, refused)
			}
		}
		if after, _ := os.ReadFile(round.ResponsesPath()); string(after) != string(before) {
			t.Errorf("a refused forward recorded something:\n%s", after)
		}
		copies, _ := filepath.Glob(filepath.Join(round.Directory, "attachments", "*", "*"))
		if len(copies) != 2 {
			t.Errorf("the refused forward left %d copies where two were recorded: %v", len(copies), copies)
		}
	})
}

func TestAnAttachmentThatCannotBeRecordedIsRefused(t *testing.T) {
	place := inprocess.Here(t)
	name := parked(t, place, patchableFindings)

	t.Run("An eleventh --attach is refused naming the ceiling", func(t *testing.T) {
		arguments := []string{"respond", name, "--finding", "f2", "--rejected", "--reason", "no retry loop here"}
		for position := range 11 {
			arguments = append(arguments, "--attach", attachable(t, "f"+strconv.Itoa(position)+".txt", "x"))
		}
		refused := refuse(t, arguments...)
		if !strings.Contains(refused, "10") {
			t.Errorf("the refusal does not name the ceiling of ten: %s", refused)
		}
		if _, err := os.Stat(store(t).Round(name, 1).ResponsesPath()); !os.IsNotExist(err) {
			t.Error("a refused response was recorded")
		}
	})

	t.Run("A path that does not exist is refused naming it", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "never-written.png")
		refused := refuse(t, "respond", name, "--finding", "f2", "--rejected", "--reason", "no retry loop here", "--attach", missing)
		if !strings.Contains(refused, missing) {
			t.Errorf("the refusal does not name %s: %s", missing, refused)
		}
		if _, err := os.Stat(store(t).Round(name, 1).ResponsesPath()); !os.IsNotExist(err) {
			t.Error("a refused response was recorded")
		}
	})
}

func TestAResponseThatCannotBeWrittenLeavesNoCopyBehind(t *testing.T) {
	place := inprocess.Here(t)
	name := parked(t, place, patchableFindings)
	picture := attachable(t, "shown.png", screenshotBytes)
	round := store(t).Round(name, 1)

	if err := os.Mkdir(round.ResponsesPath(), 0o755); err != nil {
		t.Fatalf("making the responses document unwritable: %v", err)
	}
	result := review(t, "respond", name, "--finding", "f2", "--rejected", "--reason", "no retry loop here", "--attach", picture)
	if result.Code == exit.NothingAsked || result.Code == exit.Working {
		t.Fatalf("respond exited %d where the response could not be written", result.Code)
	}

	copies, _ := filepath.Glob(filepath.Join(round.Directory, "attachments", "*", "*"))
	if len(copies) != 0 {
		t.Errorf("the failed response left %v behind", copies)
	}
}

func TestRespondRefusesWhatItCannotRecord(t *testing.T) {
	place := inprocess.Here(t)
	name := parked(t, place, patchableFindings)

	storedNothing := func(t *testing.T, what string) {
		t.Helper()
		if _, err := os.Stat(store(t).Round(name, 1).ResponsesPath()); !os.IsNotExist(err) {
			t.Errorf("%s stored something", what)
		}
	}

	t.Run("A rejection with no reason", func(t *testing.T) {
		for _, blank := range []string{"", "   "} {
			failures := refuse(t, "respond", name, "--finding", "f1", "--rejected", "--reason", blank)
			if !strings.Contains(failures, "claim") {
				t.Errorf("the refusal does not say a rejection is a claim: %s", failures)
			}
			storedNothing(t, "a rejection with no reason")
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
			failures := refuse(t, append([]string{"respond", name, "--finding", "f1"}, attempt.arguments...)...)
			if !strings.Contains(failures, attempt.names) {
				t.Errorf("the refusal of %s does not name %s: %s", attempt.named, attempt.names, failures)
			}
			storedNothing(t, attempt.named)
		}
	})

	t.Run("A rejection with no reason and a pipe on standard input", func(t *testing.T) {
		refused := reviewReading(t, "bytes nobody meant as a reason", "respond", name, "--finding", "f1", "--rejected")
		if refused.Code != exit.Unusable {
			t.Fatalf("exited %d, want 3: %s", refused.Code, refused.Failures)
		}
		if !strings.Contains(refused.Failures, "claim") {
			t.Errorf("the refusal does not say a rejection is a claim: %s", refused.Failures)
		}
		storedNothing(t, "what was on standard input")
	})

	t.Run("A response to a finding that does not exist", func(t *testing.T) {
		failures := refuse(t, "respond", name, "--finding", "f9", "--fixed")
		if !strings.Contains(failures, "f9") {
			t.Errorf("the refusal does not name the identifier: %s", failures)
		}
		storedNothing(t, "a response to a finding that does not exist")
	})
}
