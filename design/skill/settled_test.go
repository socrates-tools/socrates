package skill_test

import (
	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/design/skill"
)

const settledHeading = "## What was settled"

func TestTheSkillStatesRoundTwoOpensWithWhatWasSettled(t *testing.T) {
	document := skill.Document(skillkit.ClaudeCode)

	for _, said := range []string{
		"From round two on, the page opens with what earlier rounds settled, above what is still open",
		"Nothing carries across a revision: rebuild the settled list every round",
	} {
		if !strings.Contains(document, said) {
			t.Errorf("the skill does not say %q, so a session has no rule for opening a later round with what is already settled", said)
		}
	}
}

func TestTheSkillSaysASettledAnswerCopiesTheNamesOfItsAttachments(t *testing.T) {
	// scenario: A settled answer had files attached
	for _, host := range []skillkit.Host{skillkit.ClaudeCode, skillkit.Codex} {
		settled := sectionOf(t, skill.Document(host), settledHeading)

		for _, said := range []string{
			"`attached`",
			"the name of each file the poll printed for it",
		} {
			if !strings.Contains(settled, said) {
				t.Errorf("the settled section on %v does not say %q, so a revision settling an answer with files is refused:\n%s", host, said, settled)
			}
		}
	}
}

func TestTheSkillStatesASettledAnswerGoesInTheSettledListRatherThanAmongTheDecisions(t *testing.T) {
	settled := sectionOf(t, skill.Document(skillkit.ClaudeCode), settledHeading)

	for _, said := range []string{
		"A settled answer goes in the document's `settled` list, not among its decisions",
		"with the question, the chosen labels, the person's own words",
		"An id is settled or open, never both",
		"Copy each answer verbatim",
	} {
		if !strings.Contains(settled, said) {
			t.Errorf("the settled section does not say %q:\n%s", said, settled)
		}
	}

	for _, field := range []string{`"settled":`, `"chosen":`, `"words":`} {
		if !strings.Contains(settled, field) {
			t.Errorf("the settled section's own example carries no %s, and it is the shape a session writes:\n%s", field, settled)
		}
	}
	lowered := strings.ToLower(settled)
	for _, field := range []string{`"options"`, `"mode"`, `"decisions"`} {
		if strings.Contains(lowered, field) {
			t.Errorf("the settled section's own example carries %s, and a settled answer is not a decision:\n%s", field, settled)
		}
	}
}

func TestTheSkillStatesASettledAnswerIsReopenedThroughTheMessage(t *testing.T) {
	settled := sectionOf(t, skill.Document(skillkit.ClaudeCode), settledHeading)

	for _, said := range []string{
		"A settled answer has no field of its own",
		"a person reopens one by naming it in the round's message",
		"the next round asks it again as a question",
	} {
		if !strings.Contains(settled, said) {
			t.Errorf("the settled section does not say %q, so a design with no field on a settled answer would be a ratchet:\n%s", said, settled)
		}
	}
}

func TestTheSkillLeavesWhatWasSettledOutOfThePreamble(t *testing.T) {
	settled := sectionOf(t, skill.Document(skillkit.ClaudeCode), settledHeading)

	if !strings.Contains(settled, "Never restate settled answers in the preamble") {
		t.Errorf("the settled section does not keep what was settled out of the preamble, so the line under the title repeats the block below it:\n%s", settled)
	}
	if strings.Contains(settled, "per settled question into the preamble") {
		t.Errorf("the settled section still carries a line per settled question into the preamble:\n%s", settled)
	}
}

func TestTheSkillStatesIdentifiersAreStableForTheLifeOfTheDesign(t *testing.T) {
	settled := sectionOf(t, skill.Document(skillkit.ClaudeCode), settledHeading)

	for _, said := range []string{
		"Ids are stable for the whole design",
		"q2 stays q2 from the round it is first asked to the spec",
		"a person can reopen it by name rounds later",
	} {
		if !strings.Contains(settled, said) {
			t.Errorf("the settled section does not say %q, so a session has no reason to keep an identifier from round to round:\n%s", said, settled)
		}
	}
}

func TestTheSkillStatesThePageReadsWhatWasSettledFirstWhereverItIsListed(t *testing.T) {
	settled := sectionOf(t, skill.Document(skillkit.ClaudeCode), settledHeading)

	if !strings.Contains(settled, "The page shows settled answers above every open question, with nothing to answer") {
		t.Errorf("the settled section does not say the page reads what was settled first:\n%s", settled)
	}
	if strings.Contains(settled, "the position you list it in is the position it renders in") {
		t.Errorf("the settled section still says list order places a settled card, and what was settled is no longer a card:\n%s", settled)
	}
}

func TestTheSettledSectionComesAfterThePageSectionAndBeforeFacts(t *testing.T) {
	document := skill.Document(skillkit.ClaudeCode)

	page := strings.Index(document, pageHeading)
	settled := strings.Index(document, settledHeading)
	facts := strings.Index(document, factsHeading)
	if page < 0 || settled < 0 || facts < 0 {
		t.Fatalf("the skill is missing one of %q, %q or %q", pageHeading, settledHeading, factsHeading)
	}
	if page >= settled || settled >= facts {
		t.Error("the settled section is not stated after the page section and before the facts section")
	}
}
