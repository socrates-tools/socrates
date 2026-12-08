package command_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/socrates-tools/socrates/internal/dispatcher"
	"github.com/socrates-tools/socrates/internal/state"
	"github.com/socrates-tools/socrates/internal/testing/inprocess"
	"github.com/socrates-tools/socrates/review/dialogue"
	"github.com/socrates-tools/socrates/review/runlog"
	"github.com/socrates-tools/socrates/review/runstate"
	"github.com/socrates-tools/socrates/review/runstore"
)

const patchableFindings = `{"findings":[{"id":"f1","severity":"error","file":"internal/added.go","line":3,"description":"Answer returns zero for an empty document, which is the same answer as for a document of length zero.","action":"auto-fix"},{"id":"f2","severity":"warning","file":"internal/added.go","line":3,"description":"The retry loop never backs off.","action":"auto-fix"},{"id":"f3","severity":"info","file":"internal/added.go","line":1,"description":"This package now owns two spellings of one idea.","action":"no-op"}],"risk_level":"medium","risk_rationale":"one changed path answers wrongly without erroring"}`

const questionOnly = `{"findings":[{"id":"f1","severity":"error","file":"internal/added.go","line":3,"description":"This function does not look like something the product needs.","action":"ask-user"},{"id":"f2","severity":"info","file":"internal/added.go","line":1,"description":"This package now owns two spellings of one idea.","action":"no-op"}],"risk_level":"high","risk_rationale":"the change may not be wanted at all"}`

const questionOfIntent = `{"findings":[{"id":"f1","severity":"error","file":"internal/added.go","line":3,"description":"This function does not look like something the product needs.","action":"ask-user"},{"id":"f2","severity":"error","file":"internal/added.go","line":3,"description":"The guard is missing.","action":"auto-fix"},{"id":"f3","severity":"warning","file":"internal/added.go","line":3,"description":"The retry loop never backs off.","action":"auto-fix"}],"risk_level":"high","risk_rationale":"the change may not be wanted at all"}`

const escalatingFindings = `{"findings":[{"id":"f1","severity":"error","file":"internal/added.go","line":1,"description":"The added file answers wrongly for an empty input.","action":"no-op"},{"id":"f2","severity":"warning","file":"internal/added.go","line":1,"description":"The retry loop never backs off.","action":"auto-fix"},{"id":"f3","severity":"info","file":"internal/added.go","line":1,"description":"This package now owns two spellings of one idea."}],"risk_level":"medium","risk_rationale":"one changed path answers wrongly without erroring"}`

const nothingFound = `{"findings":[],"risk_level":"low","risk_rationale":"nothing here needs a person"}`

func review(t *testing.T, arguments ...string) inprocess.Result {
	t.Helper()
	return inprocess.Run(t, dispatcher.NewRootCommand, append([]string{"review"}, arguments...)...)
}

func reviewReading(t *testing.T, input string, arguments ...string) inprocess.Result {
	t.Helper()
	return inprocess.Reading(t, dispatcher.NewRootCommand, input, append([]string{"review"}, arguments...)...)
}

func store(t *testing.T) runstore.Store {
	t.Helper()

	runs, err := state.Runs()
	if err != nil {
		t.Fatalf("locating the runs: %v", err)
	}
	return runstore.New(runs)
}

func names(t *testing.T) []string {
	t.Helper()

	listed, err := store(t).Names()
	if err != nil {
		t.Fatalf("listing the runs: %v", err)
	}
	return listed
}

type onDisk struct {
	repository  string
	state       runstate.State
	findings    string
	reason      string
	nobodyToAsk bool
	notMyChange bool
	cli         string
	events      []runlog.Event
}

func record(t *testing.T, held onDisk) string {
	t.Helper()

	runs := store(t)
	created, err := runs.Create(runstore.Start{
		StartedAt:      time.Date(2026, 8, 19, 10, 15, 0, 0, time.UTC),
		RepositoryRoot: held.repository,
		Base:           "0000000000000000000000000000000000000000",
		Snapshot:       "1111111111111111111111111111111111111111",
		NobodyToAsk:    held.nobodyToAsk,
		NotMyChange:    held.notMyChange,
		ReviewerCLI:    held.cli,
	})
	if err != nil {
		t.Fatalf("creating a run: %v", err)
	}

	round, err := runs.CreateRound(created.Name, 1)
	if err != nil {
		t.Fatalf("creating the round: %v", err)
	}
	if held.findings != "" {
		if err := round.Write(round.FindingsPath(), held.findings); err != nil {
			t.Fatalf("writing the findings: %v", err)
		}
	}

	switch {
	case held.state.Terminal():
		reason := held.reason
		if reason == "" {
			reason = "a reviewer reported what it found"
		}
		if err := created.End(held.state, reason); err != nil {
			t.Fatalf("ending the run as %s: %v", held.state, err)
		}
	default:
		if err := created.Advance(held.state); err != nil {
			t.Fatalf("advancing the run to %s: %v", held.state, err)
		}
		if held.state == runstate.Reviewing {
			created.Reviewer = os.Getpid()
		}
	}
	if err := runs.Save(created); err != nil {
		t.Fatalf("saving the run: %v", err)
	}

	if len(held.events) > 0 {
		events, err := runlog.Open(filepath.Join(runs.Path(created.Name), runlog.FileName), 0)
		if err != nil {
			t.Fatalf("opening the event log: %v", err)
		}
		for _, event := range held.events {
			if err := events.Record(event); err != nil {
				t.Fatalf("recording an event: %v", err)
			}
		}
		if err := events.Close(); err != nil {
			t.Fatalf("closing the event log: %v", err)
		}
	}
	return created.Name
}

func responsesTo(t *testing.T, name string) dialogue.Responses {
	t.Helper()

	recorded, err := store(t).Round(name, 1).Responses()
	if err != nil {
		t.Fatalf("reading the responses: %v", err)
	}
	return recorded
}

func write(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
}

func configurationAt(t *testing.T) string {
	t.Helper()

	path, err := state.Review.Configuration()
	if err != nil {
		t.Fatalf("locating the configuration: %v", err)
	}
	return path
}
