package command_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/socrates-tools/socrates/internal/exit"
	"github.com/socrates-tools/socrates/internal/testing/gitrepo"
	"github.com/socrates-tools/socrates/internal/testing/inprocess"
	"github.com/socrates-tools/socrates/review/agent"
	"github.com/socrates-tools/socrates/review/runlog"
	"github.com/socrates-tools/socrates/review/runstate"
)

func event(kind, subject string, fields map[string]any) runlog.Event {
	return runlog.Event{At: time.Date(2026, 8, 19, 10, 15, 0, 0, time.UTC), Kind: kind, Subject: subject, Fields: fields}
}

func aRunThatEnded(subject string, state runstate.State, reason string) []runlog.Event {
	return []runlog.Event{
		event("run-started", subject, map[string]any{"repository": "r", "snapshot": "1111111111111111", "base": "0000000000000000"}),
		event("agent-started", "reviewer", map[string]any{"model": "opus", "effort": "high", "process": 1}),
		event("agent-completed", "reviewer", map[string]any{"model": "opus", "input_tokens": 10, "output_tokens": 5}),
		event("run-ended", subject, map[string]any{"state": string(state), "reason": reason}),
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

func flagsIn(help string) []string {
	var offered []string
	inside := false

	for line := range strings.SplitSeq(help, "\n") {
		if strings.HasPrefix(line, "Flags:") {
			inside = true
			continue
		}
		if !inside {
			continue
		}
		if strings.TrimSpace(line) == "" {
			break
		}
		for _, word := range strings.Fields(line) {
			if strings.HasPrefix(word, "--") {
				offered = append(offered, strings.TrimSuffix(word, ","))
				break
			}
		}
	}

	slices.Sort(offered)
	return offered
}

func lineSaying(printed, said string) string {
	for line := range strings.SplitSeq(printed, "\n") {
		if strings.Contains(line, said) {
			return line
		}
	}
	return ""
}

func TestTheCommandSurfaceIsWhatItSays(t *testing.T) {
	inprocess.Here(t)

	result := review(t, "--help")
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates review --help exited %d: %s", result.Code, result.Failures)
	}

	listed := commandsIn(result.Out)
	want := []string{"begin", "cancel", "config", "configure", "continue", "findings", "logs", "respond", "skill", "status", "watch"}
	if !slices.Equal(listed, want) {
		t.Errorf("socrates review lists %v, want %v", listed, want)
	}

	for _, forbidden := range []string{"commit", "push", "pr", "pull-request", "merge", "land", "ci", "test", "lint", "verify"} {
		if slices.Contains(listed, forbidden) {
			t.Errorf("socrates lists %q, which lands or verifies a change", forbidden)
		}
	}
}

func TestANamespaceTypedBarePrintsHelpAndStartsNothing(t *testing.T) {
	inprocess.Here(t)

	result := review(t)
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates review exited %d: %s", result.Code, result.Failures)
	}
	if !strings.Contains(result.Out, "Available Commands:") {
		t.Errorf("socrates review printed no help:\n%s", result.Out)
	}
	if listed := names(t); len(listed) != 0 {
		t.Errorf("typing the namespace bare started a run: %v", listed)
	}
}

func TestTheOldVerbIsRefusedAsAnUnknownCommand(t *testing.T) {
	// scenario: review is gone entirely, and is refused as an unknown command
	place := inprocess.Here(t)
	place.Repository.Write("internal/added.go", "package internal\n")

	result := review(t, "review")
	if result.Code != exit.Unusable {
		t.Fatalf("socrates review review exited %d, want the usage code %d: %s%s", result.Code, exit.Unusable, result.Out, result.Failures)
	}
	if strings.TrimSpace(result.Out) != "" {
		t.Errorf("the refused command printed %q, so something started", result.Out)
	}
	if !strings.Contains(result.Failures, "review") {
		t.Errorf("the refusal does not name %q: %s", "review", result.Failures)
	}
	if listed := names(t); len(listed) != 0 {
		t.Errorf("the refusal created the run directories %v", listed)
	}
}

func TestAUsageErrorIsNotAVerdictFromTheCommand(t *testing.T) {
	inprocess.Here(t)

	result := review(t, "status", "20200101T000000Z-deadbeef")
	if result.Code != exit.Unusable {
		t.Errorf("socrates review status of a run that does not exist exited %d, want %d", result.Code, exit.Unusable)
	}
	if !strings.Contains(result.Failures, "20200101T000000Z-deadbeef") {
		t.Errorf("the refusal does not name the run asked for: %s", result.Failures)
	}
	for _, verdict := range []string{string(runstate.Clean), string(runstate.Escalated), string(runstate.Failed)} {
		if strings.Contains(result.Out, verdict) {
			t.Errorf("a usage error printed the verdict %q:\n%s", verdict, result.Out)
		}
	}
}

func TestTheBareCommandFindsThisRepositorysRun(t *testing.T) {
	place := inprocess.Here(t)
	here := record(t, onDisk{repository: place.Repository.Root, state: runstate.Clean, findings: nothingFound})

	elsewhere := gitrepo.Isolated(t)
	there := record(t, onDisk{repository: elsewhere.Root, state: runstate.Escalated, findings: escalatingFindings})
	if here == there {
		t.Fatalf("both repositories produced the run %s", here)
	}

	t.Chdir(elsewhere.Root)
	result := review(t, "status")
	if result.Code != exit.SomethingAsked {
		t.Fatalf("socrates review status in the second repository exited %d: %s", result.Code, result.Failures)
	}
	if !strings.Contains(result.Out, there) {
		t.Errorf("socrates review status in the second repository reported %q, want the run %s", result.Out, there)
	}
	if strings.Contains(result.Out, here) {
		t.Errorf("socrates review status in the second repository reported the first repository's run:\n%s", result.Out)
	}
}

func TestARepositoryWithNoRuns(t *testing.T) {
	inprocess.Here(t)
	untouched := gitrepo.Isolated(t)
	t.Chdir(untouched.Root)

	result := review(t, "status")
	if result.Code != exit.Unusable {
		t.Errorf("socrates review status in a repository that has never been reviewed exited %d, want 3", result.Code)
	}
	if !strings.Contains(result.Failures, untouched.Root) {
		t.Errorf("the refusal does not name the repository: %s", result.Failures)
	}
	if strings.TrimSpace(result.Out) != "" {
		t.Errorf("socrates review status printed a report for a repository with no runs:\n%s", result.Out)
	}
}

func TestAnIdentifierWinsOverTheDefault(t *testing.T) {
	place := inprocess.Here(t)
	name := record(t, onDisk{repository: place.Repository.Root, state: runstate.Clean, findings: nothingFound})

	elsewhere := gitrepo.Isolated(t)
	t.Chdir(elsewhere.Root)
	result := review(t, "status", name)
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates review status of a named run exited %d from another repository: %s", result.Code, result.Failures)
	}
	if !strings.Contains(result.Out, name) {
		t.Errorf("socrates review status reported %q, want the run %s", result.Out, name)
	}
}

func TestEachVerdictHasItsOwnCodeFromTheCommand(t *testing.T) {
	for _, verdict := range []struct {
		state    runstate.State
		findings string
		code     int
	}{
		{state: runstate.Clean, findings: nothingFound, code: exit.NothingAsked},
		{state: runstate.Escalated, findings: escalatingFindings, code: exit.SomethingAsked},
		{state: runstate.Failed, code: exit.Failed},
		{state: runstate.Reviewing, code: exit.Working},
		{state: runstate.AwaitingResponse, findings: patchableFindings, code: exit.Working},
	} {
		t.Run(string(verdict.state), func(t *testing.T) {
			place := inprocess.Here(t)
			name := record(t, onDisk{repository: place.Repository.Root, state: verdict.state, findings: verdict.findings, reason: "no review completed"})

			if got := review(t, "status", name); got.Code != verdict.code {
				t.Errorf("socrates review status of a %s run exited %d, want %d", verdict.state, got.Code, verdict.code)
			}
			if got := review(t, "findings", name); got.Code != verdict.code {
				t.Errorf("socrates review findings of a %s run exited %d, want %d", verdict.state, got.Code, verdict.code)
			}
		})
	}
}

func TestMachineReadableOnRequest(t *testing.T) {
	place := inprocess.Here(t)
	name := record(t, onDisk{repository: place.Repository.Root, state: runstate.Escalated, findings: escalatingFindings})

	result := review(t, "status", "--json", name)
	if result.Code != exit.SomethingAsked {
		t.Fatalf("socrates review status --json exited %d: %s", result.Code, result.Failures)
	}

	var status struct {
		Run      string `json:"run"`
		State    string `json:"state"`
		Round    int    `json:"round"`
		Findings struct {
			Total          int `json:"total"`
			NeedingAPerson int `json:"needing_a_person"`
		} `json:"findings"`
	}
	if err := json.Unmarshal([]byte(result.Out), &status); err != nil {
		t.Fatalf("socrates review status --json printed something other than one JSON object: %v:\n%s", err, result.Out)
	}
	if status.Run != name || status.State != string(runstate.Escalated) || status.Round != 1 {
		t.Errorf("the object reads %+v", status)
	}
	if status.Findings.Total != 3 || status.Findings.NeedingAPerson != 1 {
		t.Errorf("the counts read %+v", status.Findings)
	}
	if strings.Count(strings.TrimSpace(result.Out), "\n") != 0 {
		t.Errorf("socrates review status --json printed more than one line:\n%s", result.Out)
	}
}

func TestFollowingAReviewToAnEscalation(t *testing.T) {
	place := inprocess.Here(t)
	name := record(t, onDisk{repository: place.Repository.Root, state: runstate.Escalated, findings: escalatingFindings, events: aRunThatEnded("n", runstate.Escalated, "a reviewer reported what it found")})

	result := review(t, "watch", name)
	if result.Code != exit.SomethingAsked {
		t.Fatalf("socrates review watch of an escalating review exited %d, want 1: %s\n%s", result.Code, result.Failures, result.Out)
	}
	for _, needed := range []string{string(runstate.Escalated), "for the person"} {
		if !strings.Contains(result.Out, needed) {
			t.Errorf("socrates review watch does not report %q:\n%s", needed, result.Out)
		}
	}
}

func TestEveryVerdictIsFollowedToItsOwnCode(t *testing.T) {
	for _, verdict := range []struct {
		state    runstate.State
		findings string
	}{
		{state: runstate.Clean, findings: nothingFound},
		{state: runstate.Escalated, findings: escalatingFindings},
		{state: runstate.Failed},
		{state: runstate.Cancelled},
	} {
		t.Run(string(verdict.state), func(t *testing.T) {
			place := inprocess.Here(t)
			name := record(t, onDisk{repository: place.Repository.Root, state: verdict.state, findings: verdict.findings, reason: "ended", events: aRunThatEnded("n", verdict.state, "ended")})

			followed := review(t, "watch", name)
			reported := review(t, "status", name)
			if followed.Code != reported.Code {
				t.Errorf("the follower of a %s run exited %d and its own status exited %d: %s\n%s", verdict.state, followed.Code, reported.Code, followed.Failures, followed.Out)
			}
			if !strings.Contains(followed.Out, string(verdict.state)) {
				t.Errorf("the follower does not report the run as %s:\n%s", verdict.state, followed.Out)
			}
		})
	}
}

func TestAFollowerStopsWhereTheRoundStops(t *testing.T) {
	place := inprocess.Here(t)
	name := record(t, onDisk{
		repository: place.Repository.Root,
		state:      runstate.AwaitingResponse,
		findings:   patchableFindings,
		events: []runlog.Event{
			event("run-started", "n", map[string]any{"repository": "r", "snapshot": "1111111", "base": "0000000"}),
			event("round-parked", "n", map[string]any{"round": 1, "patchable": 2, "needing_a_person": 0}),
		},
	})

	result := review(t, "watch", name)
	if result.Code != exit.Working {
		t.Fatalf("socrates review watch of a parked round exited %d, want 4: %s\n%s", result.Code, result.Failures, result.Out)
	}
	for _, needed := range []string{string(runstate.AwaitingResponse), "is waiting on you", "unanswered"} {
		if !strings.Contains(result.Out, needed) {
			t.Errorf("socrates review watch does not report %q for a parked round:\n%s", needed, result.Out)
		}
	}
	if parked := lineSaying(result.Out, "is waiting on you"); strings.Contains(parked, "person") {
		t.Errorf("a round parked on patches alone reports a person to answer it: %q", parked)
	}
}

func TestAFollowerSaysAQuestionIsWhatTheRoundWaitsOn(t *testing.T) {
	place := inprocess.Here(t)
	name := record(t, onDisk{
		repository: place.Repository.Root,
		state:      runstate.AwaitingResponse,
		findings:   questionOnly,
		events: []runlog.Event{
			event("run-started", "n", map[string]any{"repository": "r", "snapshot": "1111111", "base": "0000000"}),
			event("round-parked", "n", map[string]any{"round": 1, "patchable": 0, "needing_a_person": 1}),
		},
	})

	result := review(t, "watch", name)
	if result.Code != exit.Working {
		t.Fatalf("socrates review watch of a round parked on a question exited %d, want 4: %s\n%s", result.Code, result.Failures, result.Out)
	}
	parked := lineSaying(result.Out, "is waiting on you")
	if parked == "" {
		t.Fatalf("socrates review watch reports no parked round:\n%s", result.Out)
	}
	if !strings.Contains(parked, "1 need a person") {
		t.Errorf("the one line a follower prints for a round parked on a question alone does not say what it waits on: %q", parked)
	}
}

func TestReadingAFinishedRun(t *testing.T) {
	place := inprocess.Here(t)
	events := aRunThatEnded("n", runstate.Escalated, "a reviewer reported what it found")
	name := record(t, onDisk{repository: place.Repository.Root, state: runstate.Escalated, findings: escalatingFindings, events: events})

	result := review(t, "logs", name)
	if result.Code != exit.SomethingAsked {
		t.Fatalf("socrates review logs of an escalated run exited %d, want 1: %s", result.Code, result.Failures)
	}
	if lines := strings.Count(strings.TrimSpace(result.Out), "\n") + 1; lines < len(events) {
		t.Errorf("socrates review logs printed %d lines for %d events:\n%s", lines, len(events), result.Out)
	}
	if !strings.Contains(result.Out, string(runstate.Escalated)) {
		t.Errorf("socrates review logs does not report the verdict:\n%s", result.Out)
	}
}

func TestReadingARunStillInProgress(t *testing.T) {
	place := inprocess.Here(t)
	name := record(t, onDisk{
		repository: place.Repository.Root,
		state:      runstate.Reviewing,
		events:     []runlog.Event{event("run-started", "n", map[string]any{"repository": "r", "snapshot": "1111111", "base": "0000000"})},
	})

	started := time.Now()
	result := review(t, "logs", name)
	if result.Code != exit.Working {
		t.Fatalf("socrates review logs of a run still reviewing exited %d, want 4: %s\n%s", result.Code, result.Failures, result.Out)
	}
	if waited := time.Since(started); waited > 5*time.Second {
		t.Errorf("socrates review logs waited %s for a run that had not finished", waited)
	}
	if !strings.Contains(result.Out, string(runstate.Reviewing)) {
		t.Errorf("socrates review logs does not say the run is still working:\n%s", result.Out)
	}
}

func TestAReviewThatReallyFailedStillReadsAsOne(t *testing.T) {
	place := inprocess.Here(t)
	name := record(t, onDisk{
		repository: place.Repository.Root,
		state:      runstate.Failed,
		reason:     "no review completed: the reviewer failed",
		events: []runlog.Event{
			event("run-started", "n", map[string]any{"repository": "r", "snapshot": "1111111", "base": "0000000"}),
			event("agent-failed", "reviewer", map[string]any{"reason": "the reviewer returned nothing"}),
			event("run-ended", "n", map[string]any{"state": "failed", "reason": "no review completed: the reviewer failed"}),
		},
	})

	logged := review(t, "logs", name)
	if logged.Code != exit.Failed {
		t.Errorf("socrates review logs of a failed run exited %d, want %d", logged.Code, exit.Failed)
	}
	if !strings.Contains(logged.Out, "the reviewer failed") {
		t.Errorf("socrates review logs does not say the reviewer failed:\n%s", logged.Out)
	}
	if reported := review(t, "findings", name); !strings.Contains(reported.Out, "no review completed") {
		t.Errorf("socrates review findings of a failed run does not say no review completed:\n%s", reported.Out)
	}
}

func TestNeitherCommandGrowsTheOthersFlag(t *testing.T) {
	inprocess.Here(t)

	for command, want := range map[string][]string{
		"status": {"--help", "--json"},
		"watch":  {"--help"},
		"logs":   {"--help"},
	} {
		result := review(t, command, "--help")
		if result.Code != exit.NothingAsked {
			t.Fatalf("socrates %s --help exited %d: %s", command, result.Code, result.Failures)
		}
		if offered := flagsIn(result.Out); !slices.Equal(offered, want) {
			t.Errorf("socrates %s offers %v, want %v", command, offered, want)
		}
	}
}

func TestAllThreeAgreeAboutTheRun(t *testing.T) {
	place := inprocess.Here(t)
	name := record(t, onDisk{repository: place.Repository.Root, state: runstate.Escalated, findings: escalatingFindings, events: aRunThatEnded("n", runstate.Escalated, "a reviewer reported what it found")})

	codes := map[string]int{}
	for _, command := range []string{"status", "watch", "logs"} {
		result := review(t, command, name)
		codes[command] = result.Code
		if !strings.Contains(result.Out, string(runstate.Escalated)) {
			t.Errorf("socrates %s does not report the run as escalated: %s\n%s", command, result.Failures, result.Out)
		}
	}

	if codes["status"] != codes["watch"] || codes["status"] != codes["logs"] {
		t.Errorf("the three commands exited %v for one run", codes)
	}
}

func TestAFinishedRunStaysReadableUnderAnyConfiguration(t *testing.T) {
	unsupported := agent.Unsupported()
	if len(unsupported) == 0 {
		t.Fatal("every stated reviewer CLI is supported, so nothing exercises the refusal")
	}

	place := inprocess.Here(t)
	name := record(t, onDisk{repository: place.Repository.Root, state: runstate.Escalated, findings: escalatingFindings, events: aRunThatEnded("n", runstate.Escalated, "a reviewer reported what it found")})
	write(t, configurationAt(t), "reviewer_cli: "+unsupported[0].Name+"\n")

	for _, arguments := range [][]string{
		{"status", name},
		{"findings", name},
		{"logs", name},
	} {
		result := review(t, arguments...)
		if result.Code == exit.Unusable {
			t.Errorf("socrates review %s was refused under an unsupported reviewer CLI, and it neither spawns nor reaps: %s", strings.Join(arguments, " "), result.Failures)
		}
		if strings.TrimSpace(result.Out) == "" {
			t.Errorf("socrates review %s printed nothing under an unsupported reviewer CLI: %s", strings.Join(arguments, " "), result.Failures)
		}
	}
}

func TestTheSurfaceDoesNotGrow(t *testing.T) {
	place := inprocess.Here(t)

	listed := review(t, "--help")
	for _, command := range commandsIn(listed.Out) {
		if namesAPage(command) {
			t.Errorf("socrates offers %s, and socrates renders, publishes and stores nothing", command)
		}
		help := review(t, command, "--help")
		for _, flag := range flagsIn(help.Out) {
			if namesAPage(flag) {
				t.Errorf("socrates %s offers %s, and socrates renders, publishes and stores nothing", command, flag)
			}
		}
	}

	name := record(t, onDisk{repository: place.Repository.Root, state: runstate.Escalated, findings: escalatingFindings})
	recorded, err := os.ReadFile(filepath.Join(store(t).Path(name), "run.json"))
	if err != nil {
		t.Fatalf("reading what the run recorded: %v", err)
	}
	var read map[string]any
	if err := json.Unmarshal(recorded, &read); err != nil {
		t.Fatalf("reading back what the run recorded: %v", err)
	}
	for field := range read {
		if namesAPage(field) {
			t.Errorf("the run records %q, and a link socrates neither made nor can refresh is a field that goes stale", field)
		}
	}
}

func namesAPage(named string) bool {
	for _, page := range []string{"page", "artifact", "html", "publish", "render"} {
		if strings.Contains(strings.ToLower(named), page) {
			return true
		}
	}
	return false
}
