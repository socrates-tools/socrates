package e2e_test

import (
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/review/prompt"
	"github.com/socrates-tools/socrates/review/vision"
)

const aVision = `A change should be resisted when it sends a line of the reviewed code beyond this machine.
A change should be resisted when it adds a second way to do what one command already does.`

func TestAVisionCommittedAtTheBaseReachesTheReviewerInASectionOfItsOwn(t *testing.T) {
	// scenario: A vision at the base is carried
	t.Parallel()
	session := harness.Start(t)
	commitTheGuide(session, aGuide)
	commitTheVision(session, aVision)
	session.Repository.Write("internal/added.go", "package internal\n")

	name := session.Begin()
	session.WaitForTerminal(name)

	stated := visionSection(t, session)
	for _, carried := range []string{
		"sends a line of the reviewed code beyond this machine",
		"adds a second way to do what one command already does",
	} {
		if !strings.Contains(stated, carried) {
			t.Errorf("the vision section does not carry %q:\n%s", carried, stated)
		}
	}
	if guided := guidanceSection(t, session); strings.Contains(guided, "sends a line of the reviewed code") {
		t.Errorf("the vision reached the reviewer inside the guide's section:\n%s", guided)
	}
}

func commitTheVision(session *harness.Session, text string) {
	session.Repository.Write(vision.Path, text)
	session.Repository.Git("add", vision.Path)
	session.Repository.Git("commit", "--quiet", "--message", "what this project refuses to become")
}

func visionSection(t *testing.T, session *harness.Session) string {
	t.Helper()

	invocations := session.Simulator.Invocations()
	if len(invocations) == 0 {
		t.Fatal("the reviewer was never invoked")
	}

	sections := prompt.Sections(invocations[len(invocations)-1].Prompt)
	body, present := prompt.BodyOf(sections, prompt.VisionHeading)
	if !present {
		t.Fatalf("the delivered prompt has no %q section: %v", prompt.VisionHeading, prompt.Headings(sections))
	}
	return body
}
