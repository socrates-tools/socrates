package skill_test

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/design/skill"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
)

const (
	readingHeading    = "## Reading what is there"
	miningHeading     = "## Mining the history"
	draftingHeading   = "## Drafting"
	hypotheticalsHead = "## The hypotheticals"
	foldingHeading    = "## Folding the verdicts"
	writingItHeading  = "## Writing it"
)

func visionRenderings(t *testing.T) []skillkit.Skill {
	t.Helper()
	var renderings []skillkit.Skill
	for _, one := range skill.All() {
		if one.Name == skill.VisionName {
			renderings = append(renderings, one)
		}
	}
	if len(renderings) != len(skillkit.Hosts()) {
		t.Fatalf("design renders %s for %d hosts, want one per host", skill.VisionName, len(skillkit.Hosts()))
	}
	return renderings
}

func visionSaysEach(t *testing.T, heading, why string, said ...string) {
	t.Helper()
	for _, one := range visionRenderings(t) {
		section := sectionOf(t, one.Rendered(), heading)
		for _, want := range said {
			if !strings.Contains(section, want) {
				t.Errorf("the %s section of %s for %s does not say %q, so %s:\n%s", heading, one.Name, one.Host.Name, want, why, section)
			}
		}
	}
}

func TestTheVisionSkillIsInstalledForBothHostsAndOnlyAPersonCanStartIt(t *testing.T) {
	for _, one := range visionRenderings(t) {
		directory := t.TempDir()
		written, err := skillkit.Install(directory, []skillkit.Skill{one}, skillkit.Dispatcher+" design skill")
		if err != nil {
			t.Fatalf("installing %s for %s: %v", one.Name, one.Host.Name, err)
		}
		if len(written) != 1 || written[0].Name != skill.VisionName {
			t.Fatalf("installing wrote %v, want %s", written, skill.VisionName)
		}
		if !one.Host.PersonOnly(filepath.Dir(written[0].Path)) {
			t.Errorf("%s for %s can be started by a model", one.Name, one.Host.Name)
		}
	}
}

func TestTheVisionSkillNamesVISIONmdAtTheRepositoryRootAsTheOneFileItWritesAndNoOtherLocation(t *testing.T) {
	// scenario: A vision is written to VISION.md at the repository root and nowhere else
	visionSaysEach(t, writingItHeading, "a vision could be written somewhere nothing reads it",
		"`VISION.md` at the repository root",
	)
	for _, one := range visionRenderings(t) {
		for _, other := range []string{"STRATEGY.md", ".socrates/", "VISION-ANSWERS.md", "docs/vision", "vision.md"} {
			if strings.Contains(one.Rendered(), other) {
				t.Errorf("%s for %s names %q, and the vision lives in one place", one.Name, one.Host.Name, other)
			}
		}
		if !strings.Contains(one.Rendered(), "written nowhere else") {
			t.Errorf("%s for %s does not say the vision is written nowhere else", one.Name, one.Host.Name)
		}
	}
}

func TestTheVisionSkillMinesGitLogAddsMergedPullRequestsThroughGhAndStopsWithoutHistory(t *testing.T) {
	// scenario: A repository with no forge is mined from git log alone, and one with no history stops the interview
	visionSaysEach(t, miningHeading, "a session could invent the values it is meant to find",
		"`git log`",
		"`gh pr list --state merged`",
		"where `gh` can reach the repository",
		"`git log` alone is enough",
		"Where no history is readable at all, stop and say so",
		"Never invent",
		"evidence sheet outside the repository",
	)
}

func TestTheVisionSkillDraftsToTheAnatomyOfAnAcceptancePolicy(t *testing.T) {
	visionSaysEach(t, draftingHeading, "a draft could be a list of virtues",
		"exists so that",
		"It owns exactly one thing",
		"three to six of these",
		"## Scope",
		"A change aligns when",
		"A change should be resisted when",
		"40 to 70 lines",
		"one sentence per line",
	)
}

func TestTheVisionSkillAsksForEightToTwelveHypotheticalsEachAcceptOrResistWithNeitherRecommended(t *testing.T) {
	// scenario: A hypothetical arrives with nothing chosen for the person
	visionSaysEach(t, hypotheticalsHead, "the page could steer the person",
		"8 to 12 hypotheticals",
		"single-choice decision with two options",
		"`accept` and `resist`",
		"Mark neither option `recommended`",
		"A hypothetical recommends nothing, in its options or in its words",
		"Replace any hypothetical whose answer you can predict",
	)
	for _, one := range visionRenderings(t) {
		if strings.Contains(one.Rendered(), `"recommended": true`) {
			t.Errorf("%s for %s writes a recommended option into a document it composes", one.Name, one.Host.Name)
		}
	}
}

func TestTheVisionSkillServesEveryIndependentHypotheticalInOneRoundWithTheDraftAsTheLastCardAskingForApproval(t *testing.T) {
	// scenario: A round carries every independent hypothetical and ends on the current draft
	visionSaysEach(t, pageHeading, "a person could be asked one hypothetical at a time, or never see what their answers changed",
		"every hypothetical that depends on no other in one round",
		"waits for a later round",
		"The last card of every round is the current draft",
		`"language": "markdown"`,
		"approve",
		"Not approved means",
		"serve another round",
		"Mint the session once",
		"socrates agora serve --session",
	)
}

func TestTheVisionSkillFoldsVerdictsIntoProseAndWritesNoAnswersFileAnywhere(t *testing.T) {
	// scenario: The person's reasoning is folded into the vision and no answers file is left behind
	visionSaysEach(t, foldingHeading, "the vision could become a ledger of questions and answers",
		"fold the person's reasoning into the prose",
		"Never copy a hypothetical, its identifier or the person's words into the vision",
		"Write no answers file anywhere",
	)
}

func TestTheVisionSkillProposesOnlyLineLevelChangesWithEvidenceWhereAVisionIsCommittedAtHEAD(t *testing.T) {
	// scenario: A second run amends a committed vision rather than rewriting it
	visionSaysEach(t, readingHeading, "a second run could rewrite a vision the person already approved",
		"`VISION.md` at the repository root, as committed at `HEAD`",
		"`git show HEAD:VISION.md`",
		"only line-level additions or edits are proposed",
		"each backed by history newer than the last commit that touched it",
		"each acceptable on its own",
		"An uncommitted `VISION.md` is not yet the vision",
	)
}

func TestTheVisionSkillStatesARefusalAndWhyAndLeavesAPromisesTestToTheInstructions(t *testing.T) {
	// scenario: A promise the instructions already hold with a test is stated in the vision without the test
	visionSaysEach(t, readingHeading, "a promise could be written twice and drift",
		"already hold a promise with a test",
		"the vision states the refusal and why",
		"leaves the test to those instructions",
	)
}

func TestTheVisionSkillLeavesTheFileUncommittedAndStartsNoOtherSkill(t *testing.T) {
	// scenario: An approved vision is written, left for the person to commit, and nothing else starts
	visionSaysEach(t, writingItHeading, "a vision could be committed for a person or lead into another skill",
		"Leave it uncommitted",
		"committing is the person's",
		"Say the path in the terminal",
		"start no other skill",
	)
	for _, one := range visionRenderings(t) {
		for _, other := range skill.All() {
			if other.Name != skill.VisionName && strings.Contains(one.Rendered(), other.Name) {
				t.Errorf("%s for %s names %s, and every socrates skill is a person's to start", one.Name, one.Host.Name, other.Name)
			}
		}
	}
}

func TestTheVisionSkillWritesNothingWhereThePersonEndsTheInterviewUnapproved(t *testing.T) {
	visionSaysEach(t, foldingHeading, "silence or an abandoned page could become approval",
		"Silence is not approval",
		"writes nothing",
	)
}

func TestEveryVisionRenderingTellsTheSessionToShowRatherThanTellOnce(t *testing.T) {
	// scenario: A hypothetical about a screen shows it rather than describing it
	rule := strings.ReplaceAll(skillkit.ShowRatherThanTell, skillkit.InlineCodeMarker, skillkit.CodeMarker)

	for _, one := range visionRenderings(t) {
		document := one.Rendered()
		page := sectionOf(t, document, pageHeading)

		if counted := strings.Count(document, rule); counted != 1 {
			t.Errorf("%s for %s states the rule to show rather than tell %d times, want once in the page section", one.Name, one.Host.Name, counted)
		}
		if !strings.Contains(page, rule) {
			t.Errorf("%s for %s does not carry the rule to show rather than tell in its page section", one.Name, one.Host.Name)
		}
	}
}

func TestTheVisionSkillCarriesNoWordOfASpecOrATicket(t *testing.T) {
	spec := regexp.MustCompile(`(?i)\b(spec|tickets?)\b`)
	for _, one := range visionRenderings(t) {
		purposeEnds := strings.Index(one.Rendered(), "\n## ")
		purpose := one.Rendered()[:purposeEnds]
		if !strings.Contains(purpose, "leaves no spec and no ticket") {
			t.Errorf("%s for %s does not say it leaves no spec and no ticket", one.Name, one.Host.Name)
		}
		if found := spec.FindAllString(strings.Replace(one.Rendered(), "leaves no spec and no ticket", "", 1), -1); len(found) != 0 {
			t.Errorf("%s for %s says %v beyond the one sentence that it leaves none, so it reads as a design", one.Name, one.Host.Name, found)
		}
	}
}

func TestTheVisionSkillPutsEachSidesCaseInThatOptionsMeaningAndKeepsTheCardsMeaningToThePrinciple(t *testing.T) {
	// scenario: A hypothetical's picture and its card carry no recommendation and no case for either side
	visionSaysEach(t, hypotheticalsHead, "a card's words could argue a side the person has not chosen",
		"The card's own meaning names the principle it tests, quoting the draft, and nothing more",
		"Each option's meaning carries its side's case, as strongly as that side can be made",
		"`accept`'s meaning the case for accepting, `resist`'s the case for resisting",
		"A hypothetical recommends nothing, in its options or in its words",
	)
	for _, one := range visionRenderings(t) {
		hypotheticals := sectionOf(t, one.Rendered(), hypotheticalsHead)
		for _, retired := range []string{"its words state what is at stake and the case for each side", "states the case for accepting it and the case for resisting it"} {
			if strings.Contains(hypotheticals, retired) {
				t.Errorf("%s for %s still puts both cases in the card's words with %q", one.Name, one.Host.Name, retired)
			}
		}
	}
}

func TestTheVisionSkillsExampleHypotheticalCarriesEachCaseInItsOptionAndThePrincipleInTheCard(t *testing.T) {
	// scenario: The example document shows where each side's case goes
	visionSaysEach(t, pageHeading, "a session copies the example it is shown",
		`"question": "...", "meaning": "the principle this tests, quoting the draft", "mode": "single-choice"`,
		`{"label": "accept", "meaning": "the case for accepting"}`,
		`{"label": "resist", "meaning": "the case for resisting"}`,
	)
}

func TestTheVisionSkillTeachesTheIllustrationFieldWrittenOutsideTheRepository(t *testing.T) {
	// scenario: A hypothetical about a screen names an HTML file drawn in a sandboxed frame
	visionSaysEach(t, pageHeading, "the rule to show asks for illustrations and a session would guess the field",
		`{"illustration": {"path": "q3.html"}}`,
		"an HTML file you write and name by path",
		"drawn in a sandboxed frame",
		"cannot reach the page or write into the answer",
		"Write each illustration's files outside the repository, in the OS temp directory",
	)
}

func TestTheVisionAndTheDesignSkillsTeachTheIllustrationInTheSameWords(t *testing.T) {
	// scenario: The illustration field is taught once, so the two skills cannot drift
	for _, host := range skillkit.Hosts() {
		design := sectionOf(t, skill.Document(host), pageHeading)
		var vision string
		for _, one := range visionRenderings(t) {
			if one.Host.Name == host.Name {
				vision = sectionOf(t, one.Rendered(), pageHeading)
			}
		}
		taught := design[strings.Index(design, "A decision may also carry one illustration"):strings.Index(design, "An illustration never draws code")]
		if len(taught) < 200 {
			t.Fatalf("the design skill's teaching of the illustration was not found:\n%s", design)
		}
		if !strings.Contains(vision, taught) {
			t.Errorf("the vision skill for %s does not teach the illustration in the design skill's words:\n%s", host.Name, taught)
		}
	}
}

func TestAnApprovingRoundThatAlsoCarriesVerdictsFoldsThemInBeforeAnythingIsWritten(t *testing.T) {
	// scenario: A person answers hypotheticals and approves in the same round
	visionSaysEach(t, writingItHeading, "a draft could be written that leaves out the verdicts given beside the approval",
		"Where the round that comes back approved also carries verdicts, fold them in first",
		"Where that changes the draft, serve the changed draft alone for approval",
		"Where it changes nothing, the approval stands and the file is written",
		"Never write a draft that leaves out verdicts the person gave",
	)
}
