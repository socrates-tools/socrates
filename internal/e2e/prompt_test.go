package e2e_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/review/prompt"
	"github.com/socrates-tools/socrates/review/testquality"
)

func TestThePromptIsOnDisk(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Repository.Write("internal/added.go", "package internal\n\nfunc Added() int {\n\treturn 1\n}\n")

	name := session.Begin("--intent", "add a function")
	session.WaitForTerminal(name)

	kept := session.File(session.Round(name, 1).PromptPath())
	delivered := session.Simulator.OnlyInvocation().Prompt

	if kept != delivered {
		t.Errorf("what the round kept is not what the reviewer was given (-kept +delivered):\n%s", cmp.Diff(kept, delivered))
	}
	if kept == "" {
		t.Error("the round kept an empty prompt")
	}
}

func TestEveryRuleReachesTheReviewer(t *testing.T) {
	// scenario: Assertions are made on the delivered prompt
	t.Parallel()
	session := harness.Start(t)
	session.Repository.Write("internal/added.go", "package internal\n\nfunc Added() int {\n\treturn 1\n}\n")

	name := session.Begin("--intent", "add a function")
	session.WaitForTerminal(name)

	delivered := session.Simulator.OnlyInvocation().Prompt

	rules := []struct {
		rule   string
		needle string
	}{
		{rule: "counterexample tracing", needle: "construct at least one concrete input or state and trace it through the code"},
		{rule: "a full pass", needle: "do not stop at the first valid finding"},
		{rule: "the anti-astronaut clamp", needle: "Do not infer a systemic flaw from code shape, duplication or architectural preference alone"},
		{rule: "a concrete path for a design finding", needle: "concrete reachable path"},
		{rule: "no test running", needle: "Do not run tests"},
		{rule: "no deterministic-tool findings", needle: "Do not report styling, formatting, linting, compilation or type-checking issues"},
		{rule: "anchoring", needle: "one-indexed line"},
		{rule: "emptiness", needle: "return an empty findings array"},
		{rule: "the action definitions", needle: "When in doubt the action is"},
		{rule: "the test-quality rule", needle: strings.TrimSpace(testquality.Rule)},
		{rule: "whether the bug is still reachable", needle: "Ask whether the bug is still reachable"},
	}

	for _, required := range rules {
		if !strings.Contains(delivered, required.needle) {
			t.Errorf("the delivered prompt does not carry %s", required.rule)
		}
	}
}

func TestASmallChangeCarriesItsDiff(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Repository.Write("internal/added.go", "package internal\n\nfunc Added() int {\n\treturn 1\n}\n")

	name := session.Begin()
	run := session.WaitForTerminal(name)

	if run.Diff != prompt.Inlined {
		t.Errorf("the run records the diff as %q, want %q", run.Diff, prompt.Inlined)
	}

	delivered := session.Simulator.OnlyInvocation().Prompt
	for _, carried := range []string{"diff --git a/internal/added.go b/internal/added.go", "+func Added() int {", "+\treturn 1"} {
		if !strings.Contains(delivered, carried) {
			t.Errorf("the delivered prompt does not carry %q:\n%s", carried, delivered)
		}
	}
}
