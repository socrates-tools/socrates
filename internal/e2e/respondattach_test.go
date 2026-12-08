package e2e_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/review/prompt"
	"github.com/socrates-tools/socrates/review/runstate"
)

const screenshotBytes = "\x89PNG\r\n\x1a\nwhat the person saw on their screen"

func attachable(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
	return path
}

func TestAnAttachedFileReachesTheNextRoundsReviewer(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	name := parkedRun(t, session, dialogueScenario(patchableFindings, nothingFoundAgain))

	screenshot := attachable(t, "retry.png", screenshotBytes)
	trace := attachable(t, "trace.txt", "the trace the person captured")

	respond(t, session, name, "--finding", "f1", "--fixed", "--attach", screenshot, "--attach", trace)
	respond(t, session, name, "--finding", "f2", "--rejected", "--reason", "there is no retry loop in this function at all", "--attach", screenshot)

	recorded, err := session.Round(name, 1).Responses()
	if err != nil {
		t.Fatalf("reading the responses back: %v", err)
	}
	rejection, _ := recorded.For("f2")
	fix, _ := recorded.For("f1")

	t.Run("The copy survives the original being deleted", func(t *testing.T) {
		if err := os.Remove(screenshot); err != nil {
			t.Fatalf("deleting the original: %v", err)
		}
		if len(rejection.Attachments) != 1 {
			t.Fatalf("the rejection records %+v", rejection.Attachments)
		}
		if held := session.File(rejection.Attachments[0].Path); held != screenshotBytes {
			t.Errorf("the copy holds %q", held)
		}
		if len(fix.Attachments) != 2 || session.File(fix.Attachments[1].Path) != "the trace the person captured" {
			t.Errorf("the fix records %+v", fix.Attachments)
		}
	})

	out, failures, code := session.Socrates("continue", name, "--wait")
	if code != 0 {
		t.Fatalf("socrates review continue --wait exited %d: %s\n%s", code, failures, out)
	}
	if run := session.Run(name); run.State != runstate.Clean {
		t.Fatalf("the run ended as %s: %s", run.State, reason(run))
	}

	t.Run("The next round's prompt names each file's path and type for its finding", func(t *testing.T) {
		invocations := session.Simulator.Invocations()
		if len(invocations) != 2 {
			t.Fatalf("the reviewer was invoked %d times, want twice", len(invocations))
		}
		block, present := prompt.BodyOf(prompt.Sections(invocations[1].Prompt), prompt.PriorHeading)
		if !present {
			t.Fatalf("the second round was given no prior-round block:\n%s", invocations[1].Prompt)
		}
		for _, carried := range []string{
			rejection.Attachments[0].Path, "image/png",
			fix.Attachments[0].Path, fix.Attachments[1].Path, "text/plain",
		} {
			if !strings.Contains(block, carried) {
				t.Errorf("the prior-round block does not carry %q:\n%s", carried, block)
			}
		}
	})
}
