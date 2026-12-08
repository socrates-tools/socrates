package e2e_test

import (
	"testing"
	"time"

	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/review/runstate"
)

const (
	nothingToReport = `
default:
  structured: '{"findings":[],"risk_level":"low","risk_rationale":"one small file"}'
`
	somethingBlocking = `
default:
  structured: '{"findings":[{"id":"f1","severity":"error","file":"internal/added.go","line":1,"description":"the change takes away a behaviour the importer depends on, and nothing here can put it back","action":"no-op"}],"risk_level":"high","risk_rationale":"what holds the change is not something a patch closes"}'
`
	askingAPerson = `
default:
  structured: '{"findings":[{"id":"f1","severity":"warning","file":"internal/added.go","line":1,"description":"whether this feature is wanted is not something a patch settles","action":"ask-user"}],"risk_level":"medium","risk_rationale":"one open question"}'
`
	noDocumentAtAll = `
default:
  behaviour: no-structured-output
`
	violatingTheSchema = `
default:
  behaviour: schema-violation
`
	failingOutright = `
default:
  behaviour: error-result
`
)

func TestOneScenarioEveryVendor(t *testing.T) {
	t.Parallel()
	for _, journey := range []struct {
		named    string
		scenario string
		reaches  runstate.State
	}{
		{named: "a reviewer that found nothing", scenario: nothingToReport, reaches: runstate.Clean},
		{named: "a reviewer that reported a failure", scenario: failingOutright, reaches: runstate.Failed},
	} {
		t.Run(journey.named, func(t *testing.T) {
			t.Parallel()
			harness.EachVendor(t, func(t *testing.T, session *harness.Session) {
				session.Simulator.Scenario(journey.scenario)
				session.Repository.Write("internal/added.go", "package internal\n")

				name := session.Begin()
				run := session.WaitFor(name, journey.reaches)

				if run.State != journey.reaches {
					t.Fatalf("%s under %s ended %s, want %s: %s", journey.named, session.Vendor.Name, run.State, journey.reaches, run.Verdict.Reason)
				}

				if invocations := session.Simulator.Invocations(); len(invocations) == 0 {
					t.Errorf("%s under %s started no reviewer", journey.named, session.Vendor.Name)
				}
			})
		})
	}
}

func TestATeardownReapsEveryVendorsWorkersByProcessGroup(t *testing.T) {
	t.Parallel()
	harness.EachVendor(t, func(t *testing.T, session *harness.Session) {
		session.Simulator.Scenario(`
default:
  child_command: ["sleep", "600"]
  structured: '{"findings":[],"risk_level":"low","risk_rationale":"one small file"}'
`)
		session.Repository.Write("internal/added.go", "package internal\n")

		name := session.Begin()
		session.WaitFor(name, runstate.Clean)

		left, found := session.Simulator.WaitForChild(10 * time.Second)
		if !found {
			t.Fatalf("the simulator for %s left no worker behind, so nothing is being reaped", session.Vendor.Name)
		}
		waitUntilReaped(t, left.Child, childOfTheReviewer)
	})
}
