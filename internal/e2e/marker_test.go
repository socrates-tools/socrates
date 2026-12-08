package e2e_test

import (
	"testing"

	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/review/reviewer"
)

func TestTheReviewersEnvironmentIsMarked(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Repository.Write("internal/added.go", "package internal\n")

	name := session.Begin()
	session.WaitForTerminal(name)

	marker := session.Simulator.OnlyInvocation().Environment[reviewer.RunMarker]
	if marker != name {
		t.Errorf("the reviewer's environment carries %s=%q, want the run %q", reviewer.RunMarker, marker, name)
	}
}
