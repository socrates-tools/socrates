package e2e_test

import (
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/review/guidance"
	"github.com/socrates-tools/socrates/review/prompt"
)

const aGuide = `Comments are not written in this repository, so a missing one is not a finding.
A test that only greps a generated file is worthless here even where it passes.`

func TestAProjectsGuidanceReachesTheReviewer(t *testing.T) {
	// scenario: The guidance is its own section
	t.Parallel()
	session := harness.Start(t)
	commitTheGuide(session, aGuide)
	session.Repository.Write("internal/added.go", "package internal\n\nfunc Added() int {\n\treturn 1\n}\n")

	name := session.Begin()
	session.WaitForTerminal(name)

	stated := guidanceSection(t, session)
	for _, carried := range []string{"Comments are not written in this repository", "only greps a generated file is worthless here"} {
		if !strings.Contains(stated, carried) {
			t.Errorf("the guidance section does not carry %q:\n%s", carried, stated)
		}
	}
}

func commitTheGuide(session *harness.Session, guide string) {
	session.Repository.Write(guidance.Path, guide)
	session.Repository.Git("add", guidance.Path)
	session.Repository.Git("commit", "--quiet", "--message", "a guide for whoever reviews this")
}

func guidanceSection(t *testing.T, session *harness.Session) string {
	t.Helper()

	invocations := session.Simulator.Invocations()
	if len(invocations) == 0 {
		t.Fatal("the reviewer was never invoked")
	}

	sections := prompt.Sections(invocations[len(invocations)-1].Prompt)
	body, present := prompt.BodyOf(sections, prompt.GuidanceHeading)
	if !present {
		t.Fatalf("the delivered prompt has no %q section: %v", prompt.GuidanceHeading, prompt.Headings(sections))
	}
	return body
}
