package agent_test

import (
	"context"
	"testing"

	"github.com/socrates-tools/socrates/internal/testing/simulator"
	"github.com/socrates-tools/socrates/review/agent"
	"github.com/socrates-tools/socrates/review/findings"
)

func TestOneScenarioEveryVendor(t *testing.T) {
	for _, journey := range []struct {
		named        string
		scenario     string
		findings     int
		answeringAll bool
	}{
		{named: "a reviewer that found nothing", scenario: "default:\n  structured: '{\"findings\":[],\"risk_level\":\"low\",\"risk_rationale\":\"one small file\"}'\n", findings: 0, answeringAll: true},
		{named: "a reviewer that found something blocking", scenario: "default:\n  structured: '{\"findings\":[{\"id\":\"f1\",\"severity\":\"error\",\"file\":\"internal/added.go\",\"line\":1,\"description\":\"the change takes away a behaviour the importer depends on, and nothing here can put it back\",\"action\":\"no-op\"}],\"risk_level\":\"high\",\"risk_rationale\":\"what holds the change is not something a patch closes\"}'\n", findings: 1, answeringAll: true},
		{named: "a reviewer that asks a person", scenario: "default:\n  structured: '{\"findings\":[{\"id\":\"f1\",\"severity\":\"warning\",\"file\":\"internal/added.go\",\"line\":1,\"description\":\"whether this feature is wanted is not something a patch settles\",\"action\":\"ask-user\"}],\"risk_level\":\"medium\",\"risk_rationale\":\"one open question\"}'\n", findings: 1, answeringAll: true},
		{named: "a reviewer that answered without a document", scenario: "default:\n  behaviour: no-structured-output\n"},
		{named: "a reviewer whose document violates the schema", scenario: "default:\n  behaviour: schema-violation\n"},
		{named: "a reviewer that reported a failure", scenario: "default:\n  behaviour: error-result\n"},
	} {
		t.Run(journey.named, func(t *testing.T) {
			for _, vendor := range agent.Supported() {
				t.Run(vendor.Name, func(t *testing.T) {
					simulated := simulator.InstallFor(t, vendor)
					simulated.Scenario(journey.scenario)
					reviewing, err := agent.New(vendor.Name, agent.Options{})
					if err != nil {
						t.Fatalf("constructing the %s agent: %v", vendor.Name, err)
					}

					asked := request()
					asked.Dir, asked.Scratch = t.TempDir(), t.TempDir()
					answer, ran := reviewing.Run(context.Background(), asked)

					if len(simulated.Invocations()) == 0 {
						t.Errorf("%s under %s started no reviewer", journey.named, vendor.Name)
					}
					if !journey.answeringAll {
						if ran == nil {
							t.Fatalf("%s under %s completed a review", journey.named, vendor.Name)
						}
						return
					}
					if ran != nil {
						t.Fatalf("%s under %s failed: %v", journey.named, vendor.Name, ran)
					}
					document, err := findings.Parse(answer.Structured)
					if err != nil {
						t.Fatalf("%s under %s answered a document the schema refuses: %v", journey.named, vendor.Name, err)
					}
					if len(document.Findings) != journey.findings {
						t.Errorf("%s under %s reported %d findings, want %d", journey.named, vendor.Name, len(document.Findings), journey.findings)
					}
				})
			}
		})
	}
}
