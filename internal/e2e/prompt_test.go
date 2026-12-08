package e2e_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/socrates-tools/socrates/internal/testing/harness"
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
