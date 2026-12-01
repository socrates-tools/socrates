package skill_test

import (
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/design/skill"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
)

const readVisionHeading = "## The vision"

func TestTheDesignReadsTheVisionAsCommittedAtHeadBeforeTheFirstRound(t *testing.T) {
	for _, host := range skillkit.Hosts() {
		section := sectionOf(t, skill.Document(host), readVisionHeading)

		for _, said := range []string{
			"Before the first round, read `VISION.md` at the repository root, as committed at `HEAD`",
			"An uncommitted `VISION.md` is not yet the vision.",
		} {
			if !strings.Contains(section, said) {
				t.Errorf("the vision section on %v does not say %q, so a design may open on a vision nobody committed:\n%s", host, said, section)
			}
		}
	}
}

func TestTheVisionSectionComesAfterTheFactsAndBeforeTheGlossary(t *testing.T) {
	document := skill.Document(skillkit.ClaudeCode)

	facts := strings.Index(document, factsHeading)
	vision := strings.Index(document, readVisionHeading)
	glossary := strings.Index(document, glossaryHeading)
	if facts < 0 || vision < 0 || glossary < 0 {
		t.Fatalf("the skill is missing one of %q, %q or %q", factsHeading, readVisionHeading, glossaryHeading)
	}
	if facts > vision || vision > glossary {
		t.Error("the vision section is not between the facts section and the glossary section")
	}
}

func TestAnOptionTheVisionResistsSaysSoInItsMeaningQuotingTheLine(t *testing.T) {
	for _, host := range skillkit.Hosts() {
		section := sectionOf(t, skill.Document(host), readVisionHeading)

		if !strings.Contains(section, "A card whose option the vision resists says so in that option's `meaning`, quoting the line.") {
			t.Errorf("the vision section on %v does not mark a resisted option in its meaning, quoting the line:\n%s", host, section)
		}
	}
}

func TestACollisionWithTheVisionIsACardOfItsOwnOfferingReshapeOrAmendAndIsNeverAppliedSilently(t *testing.T) {
	for _, host := range skillkit.Hosts() {
		section := sectionOf(t, skill.Document(host), readVisionHeading)

		for _, said := range []string{
			"A change that collides with the vision gets a card of its own",
			"reshape the change",
			"amend the vision in a separate `socrates-vision` run",
			"Neither way forward is ever taken silently.",
		} {
			if !strings.Contains(section, said) {
				t.Errorf("the vision section on %v does not say %q, so a collision may be decided without the person:\n%s", host, said, section)
			}
		}
	}
}

func TestTheDesignSkillNeverWritesTheVision(t *testing.T) {
	for _, host := range skillkit.Hosts() {
		section := sectionOf(t, skill.Document(host), readVisionHeading)

		if !strings.Contains(section, "Only `socrates-vision` writes the vision.") {
			t.Errorf("the vision section on %v does not leave the writing to socrates-vision:\n%s", host, section)
		}
	}
}

func TestWhereThereIsNoVisionTheDesignSaysNothingAboutOne(t *testing.T) {
	for _, host := range skillkit.Hosts() {
		section := sectionOf(t, skill.Document(host), readVisionHeading)

		if !strings.Contains(section, "Where there is none, say nothing about a vision.") {
			t.Errorf("the vision section on %v does not say to stay silent where there is no vision:\n%s", host, section)
		}
	}
}

func TestTheSpecSectionPutsVisionBetweenProblemStatementAndSolution(t *testing.T) {
	for _, host := range skillkit.Hosts() {
		spec := sectionOf(t, skill.Document(host), specHeading)

		problem := strings.Index(spec, "Problem Statement")
		vision := strings.Index(spec, "Vision")
		solution := strings.Index(spec, "Solution")
		if problem < 0 || vision < 0 || solution < 0 {
			t.Fatalf("the spec section on %v does not name Problem Statement, Vision and Solution:\n%s", host, spec)
		}
		if problem > vision || vision > solution {
			t.Errorf("the spec section on %v does not name Vision between Problem Statement and Solution:\n%s", host, spec)
		}
	}
}

func TestTheSpecSectionQuotesTheLinesTheChangeServesAndLeavesVisionOutWhereThereIsNoVision(t *testing.T) {
	for _, host := range skillkit.Hosts() {
		spec := sectionOf(t, skill.Document(host), specHeading)

		for _, said := range []string{
			"quotes the lines of the vision the change serves, each with one sentence on how",
			"leave Vision out where there is no vision",
		} {
			if !strings.Contains(spec, said) {
				t.Errorf("the spec section on %v does not say %q:\n%s", host, said, spec)
			}
		}
	}
}

func TestTheFrontierEmptiesSectionNamesNoVisionSkill(t *testing.T) {
	for _, host := range skillkit.Hosts() {
		section := sectionOf(t, skill.Document(host), frontierEmptiesHeading)

		if strings.Contains(section, skill.VisionName) {
			t.Errorf("the frontier section on %v names %s, and a written spec starts no other skill:\n%s", host, skill.VisionName, section)
		}
	}
}
