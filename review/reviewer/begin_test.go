package reviewer_test

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/review/agent"
	"github.com/socrates-tools/socrates/review/basefile"
	"github.com/socrates-tools/socrates/review/guidance"
	"github.com/socrates-tools/socrates/review/reviewer"
	"github.com/socrates-tools/socrates/review/runstate"
	"github.com/socrates-tools/socrates/review/vision"
)

const (
	aGuide  = "Comments are not written in this repository, so a missing one is not a finding.\nA test that only greps a generated file is worthless here even where it passes.\n"
	aVision = "A change should be resisted when it sends a line of the reviewed code beyond this machine.\nA change should be resisted when it adds a second way to do what one command already does.\n"
)

const aVisionThatNeutralisesToNothing = "## #\n<<<<<<<\n=======\n>>>>>>>\n#\n"

func TestAChangeThatEditsTheVisionIsToldItAmendsItAndTheNextReviewCarriesTheAmendment(t *testing.T) {
	// scenario: A change that edits the vision is told so
	s := newScene(t).committed(vision.Path, "What the base commit refuses to become.\n", "what this project refuses to become")
	s.place.Repository.Write(vision.Path, "What the change would rather the project accepted.\n")
	s.changed("package internal\n")

	run := s.begin()

	if run.Vision != basefile.Carried {
		t.Errorf("the run records the vision as %q, want %q", run.Vision, basefile.Carried)
	}
	if !slices.Contains(s.kinds(run.Name), reviewer.EventVisionAmended) {
		t.Errorf("a change that edits the vision recorded %v, without %s", s.kinds(run.Name), reviewer.EventVisionAmended)
	}
	told := s.told(run.Name)
	for _, named := range []string{vision.Path, "amends the vision", "as it stands at the base commit", "the next review carries the amendment"} {
		if !strings.Contains(told, named) {
			t.Errorf("what a person reads does not say %q:\n%s", named, told)
		}
	}
}

func TestAChangeThatDeletesTheVisionIsToldItRemovesItAndTheNextReviewCarriesNone(t *testing.T) {
	// scenario: A change that deletes the vision is not told it amends it
	s := newScene(t).committed(vision.Path, "What the base commit refuses to become.\n", "what this project refuses to become")
	s.place.Repository.Delete(vision.Path)
	s.changed("package internal\n")

	run := s.begin()

	if run.Vision != basefile.Carried {
		t.Errorf("the run records the vision as %q, want %q", run.Vision, basefile.Carried)
	}
	kinds := s.kinds(run.Name)
	if !slices.Contains(kinds, reviewer.EventVisionRemoved) || slices.Contains(kinds, reviewer.EventVisionAmended) {
		t.Errorf("a change that deletes the vision recorded %v, want %s and not %s", kinds, reviewer.EventVisionRemoved, reviewer.EventVisionAmended)
	}
	told := s.told(run.Name)
	for _, named := range []string{vision.Path, "removes the vision", "as it stands at the base commit", "the next review carries none"} {
		if !strings.Contains(told, named) {
			t.Errorf("what a person reads does not say %q:\n%s", named, told)
		}
	}
	for _, refused := range []string{"amends the vision", "carries the amendment"} {
		if strings.Contains(told, refused) {
			t.Errorf("a change that deletes the vision was told it %q:\n%s", refused, told)
		}
	}
}

func TestAChangeThatEditsAVisionThatNeutralisesToNothingIsToldNothingAboutIt(t *testing.T) {
	// scenario: A base vision that neutralises to empty text is no vision and says nothing
	s := newScene(t).committed(vision.Path, aVisionThatNeutralisesToNothing, "what this project refuses to become")
	s.place.Repository.Write(vision.Path, "What the change would rather the project accepted.\n")
	s.changed("package internal\n")

	run := s.begin()

	if run.Vision != basefile.None {
		t.Errorf("the run records the vision as %q, want %q", run.Vision, basefile.None)
	}
	told := s.told(run.Name)
	if strings.Contains(told, "the vision") || strings.Contains(told, vision.Path) {
		t.Errorf("a change editing a vision that neutralises to nothing was told something about it:\n%s", told)
	}
}

func TestAChangeThatLeavesTheVisionAloneIsToldNothingAboutIt(t *testing.T) {
	s := newScene(t).committed(vision.Path, aVision, "what this project refuses to become")
	s.changed("package internal\n")

	run := s.begin()

	told := s.told(run.Name)
	if strings.Contains(told, "amends the vision") || strings.Contains(told, vision.Path) {
		t.Errorf("a change that leaves the vision alone was told something about it:\n%s", told)
	}
}

func TestAVisionOnlyInTheChangeIsNotCarriedAndThePersonIsToldTheChangeAmendsIt(t *testing.T) {
	// scenario: A vision only in the change governs the next review
	s := newScene(t)
	s.place.Repository.Write(vision.Path, aVision)
	s.changed("package internal\n")

	run := s.begin()

	if run.State == runstate.Failed {
		t.Fatalf("a change that adds a vision failed the review: %v", run.Verdict)
	}
	if run.Vision != basefile.OnlyInTheChange {
		t.Errorf("the run records the vision as %q, want %q", run.Vision, basefile.OnlyInTheChange)
	}
	told := s.told(run.Name)
	for _, named := range []string{vision.Path, "amends the vision", "the next review carries it"} {
		if !strings.Contains(told, named) {
			t.Errorf("what a person reads does not say %q:\n%s", named, told)
		}
	}
}

func TestAVisionOverTheCeilingIsNotCarriedAndThePersonIsToldItsSizeAndTheCeiling(t *testing.T) {
	// scenario: An oversized vision is never shortened
	oversized := strings.Repeat("a refusal nobody needs stated twice\n", 1+basefile.DefaultCeiling/36)
	s := newScene(t).committed(vision.Path, oversized, "what this project refuses to become")
	s.changed("package internal\n")

	run := s.begin()

	if run.State == runstate.Failed {
		t.Fatalf("a vision over the ceiling failed the review: %v", run.Verdict)
	}
	if run.Vision != basefile.OverTheCeiling {
		t.Errorf("the run records the vision as %q, want %q", run.Vision, basefile.OverTheCeiling)
	}
	told := s.told(run.Name)
	for _, named := range []string{vision.Path, strconv.Itoa(len(oversized)), strconv.Itoa(basefile.DefaultCeiling), "the next review carries it"} {
		if !strings.Contains(told, named) {
			t.Errorf("what a person reads does not say %q:\n%s", named, told)
		}
	}
}

func TestARepositoryWithNoVisionSaysNothingAboutOne(t *testing.T) {
	// scenario: With no vision, nothing is said
	s := newScene(t).committed(guidance.Path, aGuide, "how this project is reviewed")
	s.changed("package internal\n")

	run := s.begin()

	if run.Vision != basefile.None {
		t.Errorf("the run records the vision as %q, want %q", run.Vision, basefile.None)
	}
	told := s.told(run.Name)
	for _, named := range []string{vision.Path, "the vision", "a vision"} {
		if strings.Contains(told, named) {
			t.Errorf("a repository with no vision was told something about one (%q):\n%s", named, told)
		}
	}
}

func TestTheGuideAndTheVisionAreEachHeldToTheCeilingOnTheirOwn(t *testing.T) {
	// scenario: Two files under a ceiling apiece are both carried
	guide := strings.Repeat("a convention the base commit states\n", 20)
	refusals := strings.Repeat("a refusal the base commit states\n", 20)
	ceiling := max(len(guide), len(refusals)) + 8
	if len(guide)+len(refusals) <= ceiling {
		t.Fatalf("the two files are %d bytes together, which is not over the %d byte ceiling this test needs them over", len(guide)+len(refusals), ceiling)
	}
	s := newScene(t).committed(guidance.Path, guide, "how this project is reviewed").committed(vision.Path, refusals, "what this project refuses to become")
	s.ceiling = int64(ceiling)
	s.changed("package internal\n")

	run := s.begin()

	if run.ReviewGuide != basefile.Carried || run.Vision != basefile.Carried {
		t.Errorf("the run records the guide as %q and the vision as %q, want both %q", run.ReviewGuide, run.Vision, basefile.Carried)
	}
}

func TestAVisionOverTheCeilingLeavesTheGuideCarried(t *testing.T) {
	s := newScene(t).committed(guidance.Path, aGuide, "how this project is reviewed").committed(vision.Path, strings.Repeat("a refusal nobody needs stated twice\n", 40), "what this project refuses to become")
	s.ceiling = int64(len(aGuide) + 16)
	s.changed("package internal\n")

	run := s.begin()

	if run.ReviewGuide != basefile.Carried || run.Vision != basefile.OverTheCeiling {
		t.Errorf("the run records the guide as %q and the vision as %q, want %q and %q", run.ReviewGuide, run.Vision, basefile.Carried, basefile.OverTheCeiling)
	}
}

func TestAGuideOverTheCeilingIsNotCarriedAndTheReviewStillRuns(t *testing.T) {
	oversized := strings.Repeat("a convention nobody needs stated twice\n", 1+basefile.DefaultCeiling/38)
	s := newScene(t).committed(guidance.Path, oversized, "how this project is reviewed")
	s.changed("package internal\n")

	run := s.begin()

	if run.State == runstate.Failed {
		t.Fatalf("a guide over the ceiling failed the review: %v", run.Verdict)
	}
	if run.ReviewGuide != basefile.OverTheCeiling {
		t.Errorf("the run records the guide as %q, want %q", run.ReviewGuide, basefile.OverTheCeiling)
	}
}

func TestAGuideOverTheCeilingIsReportedToThePerson(t *testing.T) {
	oversized := strings.Repeat("a convention nobody needs stated twice\n", 1+basefile.DefaultCeiling/38)
	s := newScene(t).committed(guidance.Path, oversized, "how this project is reviewed")
	s.changed("package internal\n")

	run := s.begin()

	told := s.told(run.Name)
	for _, named := range []string{guidance.Path, strconv.Itoa(len(oversized)), strconv.Itoa(basefile.DefaultCeiling)} {
		if !strings.Contains(told, named) {
			t.Errorf("what a person reads does not say %q:\n%s", named, told)
		}
	}
	if !slices.Contains(s.kinds(run.Name), reviewer.EventGuidanceOverTheCeiling) {
		t.Errorf("a guide over the ceiling recorded %v, without %s", s.kinds(run.Name), reviewer.EventGuidanceOverTheCeiling)
	}
}

func TestGuidanceCarriedIsRecorded(t *testing.T) {
	s := newScene(t).committed(guidance.Path, aGuide, "how this project is reviewed")
	s.changed("package internal\n")

	run := s.begin()

	if run.ReviewGuide != basefile.Carried {
		t.Errorf("the run records the guide as %q, want %q", run.ReviewGuide, basefile.Carried)
	}
	if stored := s.load(run.Name); stored.ReviewGuide != basefile.Carried {
		t.Errorf("the stored run records the guide as %q, want %q", stored.ReviewGuide, basefile.Carried)
	}
}

func TestAGuideThatNeutralisesToNothingIsNoGuidance(t *testing.T) {
	s := newScene(t).committed(guidance.Path, aVisionThatNeutralisesToNothing, "how this project is reviewed")
	s.changed("package internal\n")

	run := s.begin()

	if run.ReviewGuide != basefile.None {
		t.Errorf("the run records the guide as %q, want %q", run.ReviewGuide, basefile.None)
	}
}

func TestAGuideTheChangeRemovesIsNotAGuideItAdds(t *testing.T) {
	s := newScene(t).committed(guidance.Path, aGuide, "how this project is reviewed")
	s.place.Repository.Delete(guidance.Path)
	s.changed("package internal\n")

	run := s.begin()

	if run.ReviewGuide != basefile.Carried {
		t.Errorf("the run records the guide as %q, want %q: the base carried it", run.ReviewGuide, basefile.Carried)
	}
	if slices.Contains(s.kinds(run.Name), reviewer.EventGuidanceUnread) {
		t.Errorf("a change that deletes the guide was told it adds one: %v", s.kinds(run.Name))
	}
}

func TestANewlyWrittenGuideIsReportedToThePerson(t *testing.T) {
	s := newScene(t)
	s.place.Repository.Write(guidance.Path, aGuide)
	s.changed("package internal\n")

	run := s.begin()

	if run.ReviewGuide != basefile.OnlyInTheChange {
		t.Errorf("the run records the guide as %q, want %q", run.ReviewGuide, basefile.OnlyInTheChange)
	}
	if !slices.Contains(s.kinds(run.Name), reviewer.EventGuidanceUnread) {
		t.Errorf("a guide only the change holds recorded %v, without %s", s.kinds(run.Name), reviewer.EventGuidanceUnread)
	}
	told := s.told(run.Name)
	if !strings.Contains(told, guidance.Path) {
		t.Errorf("what a person reads does not name %s for a guide only the change holds:\n%s", guidance.Path, told)
	}
}

func TestARepositoryWithNoGuideDeclaresNone(t *testing.T) {
	s := newScene(t)
	s.changed("package internal\n")

	run := s.begin()

	if run.ReviewGuide != basefile.None {
		t.Errorf("the run records the guide as %q, want %q", run.ReviewGuide, basefile.None)
	}
}

func TestTheCeilingIsThePersonsToStateNotTheRepositorys(t *testing.T) {
	guide := strings.Repeat("a convention\n", 200)
	s := newScene(t).committed(guidance.Path, guide, "how this project is reviewed")
	s.place.Repository.Write(".socrates/config.yaml", "guidance_ceiling: 1\n")
	s.place.Repository.Write("socrates.yaml", "guidance_ceiling: 1\n")
	s.changed("package internal\n")

	s.ceiling = int64(len(guide) - 1)
	if lowered := s.begin(); lowered.ReviewGuide != basefile.OverTheCeiling {
		t.Errorf("the person lowered the ceiling under the guide and the run records %q", lowered.ReviewGuide)
	}

	s.ceiling = int64(len(guide))
	if raised := s.begin(); raised.ReviewGuide != basefile.Carried {
		t.Errorf("the person raised the ceiling over the guide and the run records %q", raised.ReviewGuide)
	}
}

func TestTheReviewersEnvironmentIsMarked(t *testing.T) {
	s := newScene(t).changed("package internal\n")
	marked := filepath.Join(t.TempDir(), "marker")
	script := "#!/bin/sh\nprintf '%s' \"$" + reviewer.RunMarker + "\" > '" + marked + "'\n"
	if err := os.WriteFile(s.binary, []byte(script), 0o755); err != nil {
		t.Fatalf("writing the supervisor that records what it is started with: %v", err)
	}

	run := s.begin()

	var held []byte
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		held, _ = os.ReadFile(marked)
		if len(held) > 0 {
			break
		}
	}
	if string(held) != run.Name {
		t.Errorf("the reviewer's environment carries %s=%q, want the run %q", reviewer.RunMarker, held, run.Name)
	}
}

func TestAHostWithNoReviewerCLISetDecidesWhichReviewerRuns(t *testing.T) {
	for _, begun := range []struct {
		named    string
		host     string
		reviewer string
	}{
		{"begin --host codex records codex", skill.Codex.Flag, "codex"},
		{"begin --host claude records claude", skill.ClaudeCode.Flag, "claude"},
		{"begin with no host records claude", "", "claude"},
	} {
		t.Run(begun.named, func(t *testing.T) {
			s := newScene(t).changed("package internal\n")

			run, err := reviewer.Begin(t.Context(), reviewer.Beginning{
				Directory:       s.place.Repository.Root,
				Store:           s.store,
				Binary:          s.binary,
				StartedAt:       time.Now(),
				Retention:       aDayOfRetention,
				GuidanceCeiling: basefile.DefaultCeiling,
				Host:            begun.host,
			})
			if err != nil {
				t.Fatalf("beginning a review from the host %q: %v", begun.host, err)
			}

			if run.ReviewerCLI != begun.reviewer {
				t.Errorf("the run records the reviewer CLI %q, want %q", run.ReviewerCLI, begun.reviewer)
			}
			if stored := s.load(run.Name); stored.ReviewerCLI != begun.reviewer {
				t.Errorf("the stored run records the reviewer CLI %q, want %q", stored.ReviewerCLI, begun.reviewer)
			}
		})
	}
}

func TestAReviewerCLISocratesDoesNotKnowIsRefusedByName(t *testing.T) {
	s := newScene(t).changed("package internal\n")

	_, err := reviewer.Begin(t.Context(), reviewer.Beginning{
		Directory:       s.place.Repository.Root,
		Store:           s.store,
		Binary:          s.binary,
		StartedAt:       time.Now(),
		Retention:       aDayOfRetention,
		GuidanceCeiling: basefile.DefaultCeiling,
		ReviewerCLI:     "a-cli-nobody-wrote",
	})

	if err == nil {
		t.Fatal("a reviewer CLI socrates does not know was accepted")
	}
	if !strings.Contains(err.Error(), "a-cli-nobody-wrote") {
		t.Errorf("the refusal reads %q, without naming what was configured", err)
	}
	for _, supported := range agent.SupportedNames() {
		if !strings.Contains(err.Error(), supported) {
			t.Errorf("the refusal reads %q, without naming %s, which socrates does drive", err, supported)
		}
	}
	if names, listErr := s.store.Names(); listErr != nil || len(names) != 0 {
		t.Errorf("the refusal created the run directories %v (%v)", names, listErr)
	}
}
