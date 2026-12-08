package command_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/exit"
	"github.com/socrates-tools/socrates/internal/state"
)

func TestTheSurfaceOffersNothingBeyondTheFour(t *testing.T) {
	place := here(t)

	result := place.run("--help")
	if result.Code != exit.NothingAsked {
		t.Fatalf("agora --help exited %d: %s", result.Code, result.Failures)
	}

	var offered []string
	inside := false
	for line := range strings.SplitSeq(result.Out, "\n") {
		if strings.HasPrefix(line, "Available Commands:") {
			inside = true
			continue
		}
		if !inside {
			continue
		}
		if strings.TrimSpace(line) == "" {
			break
		}
		offered = append(offered, strings.Fields(line)[0])
	}
	slices.Sort(offered)

	want := []string{"end", "poll", "serve", "stop"}
	if !slices.Equal(want, offered) {
		t.Errorf("the surface offers %v beside the help the command library brings, want %v", offered, want)
	}

	for _, absent := range []string{"publish", "export", "share", "annotate", "open", "screenshot"} {
		if strings.Contains(strings.ToLower(result.Out), absent) {
			t.Errorf("the surface names %q, and it answers a decision and sends", absent)
		}
	}
}

func TestAgoraTypedBarePrintsHelpAndStartsNothing(t *testing.T) {
	place := here(t)

	result := place.run()
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates agora exited %d: %s", result.Code, result.Failures)
	}
	if !strings.Contains(result.Out, "Available Commands:") {
		t.Errorf("socrates agora printed no help:\n%s", result.Out)
	}
	place.startedNoSurface("typing the namespace bare")
}

func TestADocumentWithNothingAtAllIsRefused(t *testing.T) {
	place := here(t)

	result := place.serving(nothingAtAllDocument, "--address", aPortTheOperatingSystemChooses)
	if result.Code == exit.NothingAsked {
		t.Fatalf("a document holding nothing at all was served at %q", result.Out)
	}
	if !strings.Contains(result.Failures, "hold nothing") {
		t.Errorf("refusing a document holding nothing at all does not say the page would hold nothing: %s", result.Failures)
	}
	place.startedNoSurface("a document holding nothing")
}

func TestAWildcardBindIsRefusedByTheBinary(t *testing.T) {
	// scenario: A wildcard bind is refused rather than quietly narrowed
	place := here(t)

	result := place.serving(oneDecisionDocument, "--address", "0.0.0.0:0")
	if result.Code == exit.NothingAsked {
		t.Fatalf("agora serve bound every interface and printed %q", result.Out)
	}
	if !strings.Contains(result.Failures, "0.0.0.0:0") {
		t.Errorf("refusing a wildcard bind does not name it: %s", result.Failures)
	}
	place.startedNoSurface("a wildcard bind")
}

func TestServeRefusesADocumentMarkingTwoOptions(t *testing.T) {
	// scenario: A document marking two options is refused before serving
	place := here(t)

	result := place.serving(twoRecommendedDocument, "--address", aPortTheOperatingSystemChooses)
	if result.Code == exit.NothingAsked {
		t.Fatalf("a document marking two options was served at %q", result.Out)
	}
	if !strings.Contains(result.Failures, "c-1") {
		t.Errorf("refusing a document marking two options does not name the decision: %s", result.Failures)
	}
	place.startedNoSurface("a document marking two options")
}

func TestServeRefusesAPreambleThatRestatesEveryEarlierAnswer(t *testing.T) {
	// scenario: A round's page would open on a wall of text under its title
	place := here(t)

	result := place.serving(recapPreambleDocument, "--address", aPortTheOperatingSystemChooses)
	if result.Code == exit.NothingAsked {
		t.Fatalf("a document whose preamble restates every earlier answer was served at %q", result.Out)
	}
	for _, said := range []string{"preamble", "200", "one sentence"} {
		if !strings.Contains(result.Failures, said) {
			t.Errorf("refusing a preamble too long for the line under the title does not say %q: %s", said, result.Failures)
		}
	}
	place.startedNoSurface("a preamble too long")
}

func TestServeRefusesEvidenceWrittenAsAnObject(t *testing.T) {
	// scenario: A skill installed from an earlier release still writes the object
	place := here(t)

	result := place.serving(evidenceDocument(`{"language": "go", "code": "x := 1\n"}`), "--address", aPortTheOperatingSystemChooses)
	if result.Code == exit.NothingAsked {
		t.Fatalf("a document whose evidence is an object was served at %q", result.Out)
	}
	for _, said := range []string{"q-1", "list of blocks", "install the skill again"} {
		if !strings.Contains(result.Failures, said) {
			t.Errorf("refusing evidence written as an object does not say %q: %s", said, result.Failures)
		}
	}
	if strings.TrimSpace(result.Out) != "" {
		t.Errorf("refusing evidence written as an object printed %q, and an address would say it was served", result.Out)
	}
	place.startedNoSurface("evidence written as an object")
}

func TestARelativeHomeIsRefusedByTheSurfaceToo(t *testing.T) {
	// scenario: A relative home is refused
	place := here(t)
	relative := filepath.Join("somewhere", "below")
	t.Setenv(state.HomeVariable, relative)

	result := place.serving(oneDecisionDocument, "--address", aPortTheOperatingSystemChooses)
	if result.Code == exit.NothingAsked {
		t.Fatalf("a surface was served at %q with a relative home", result.Out)
	}
	if !strings.Contains(result.Failures, state.HomeVariable) || !strings.Contains(result.Failures, relative) {
		t.Errorf("the refusal reads %q, without naming the variable and the path", result.Failures)
	}
	if _, err := os.Stat(filepath.Join(place.folder, relative)); err == nil {
		t.Error("the surface read the relative home as a path below where it was run")
	}
}

func TestTheVariableThatMovedTheSurfacesOwnHomeIsRefused(t *testing.T) {
	place := here(t)
	moved := t.TempDir()
	t.Setenv(surface.RetiredHomeVariable, moved)

	result := place.serving(oneDecisionDocument, "--address", aPortTheOperatingSystemChooses)
	if result.Code == exit.NothingAsked {
		t.Fatalf("a surface was served at %q while %s was still set", result.Out, surface.RetiredHomeVariable)
	}
	if !strings.Contains(result.Failures, surface.RetiredHomeVariable) || !strings.Contains(result.Failures, state.HomeVariable) {
		t.Errorf("the refusal reads %q, and it names the variable that moved the surface's home and the one that replaced it", result.Failures)
	}
	if instruction := "set " + state.HomeVariable + " instead"; !strings.Contains(result.Failures, instruction) {
		t.Errorf("the refusal reads %q, and it tells the person to %q", result.Failures, instruction)
	}
	if !strings.Contains(result.Failures, "root") {
		t.Errorf("the refusal reads %q, and it names the brand's root %s moves", result.Failures, state.HomeVariable)
	}
	if strings.Contains(result.Failures, "both binaries") {
		t.Errorf("the refusal reads %q, and the suite is one binary", result.Failures)
	}
	place.startedNoSurface("a retired home variable")
	if entries, err := os.ReadDir(moved); err != nil || len(entries) != 0 {
		t.Errorf("the home that variable states holds %v, and it is read by nothing", entries)
	}
}

func illustrated(t *testing.T) string {
	t.Helper()
	return strings.Replace(oneDecisionDocument, `"mode": "single-choice",`, `"mode": "single-choice", "illustration": {"path": "q3.html"},`, 1)
}

const drawing = `<!doctype html><html><body><p>a drawing the person is shown</p></body></html>`

const drawingWithTheHeightScript = `<!doctype html><html><body><p>a drawing the person is shown</p><script src="/assets/height.js"></script></body></html>`

func TestADocumentOnStandardInputResolvesTheIllustrationAgainstTheWorkingDirectory(t *testing.T) {
	// scenario: A document piped on standard input resolves the path against the working directory
	held := here(t).stands()
	if err := os.WriteFile(filepath.Join(held.folder, "q3.html"), []byte(drawing), 0o644); err != nil {
		t.Fatalf("writing the drawing: %v", err)
	}

	address := held.serve(illustrated(t))

	code, served := fetched(t, address+"/illustrations/c-1/q3.html")
	if code != 200 || served != drawingWithTheHeightScript {
		t.Errorf("the drawing in the working directory was answered with %d and %q, want the file with the height script added", code, served)
	}
}

func TestADocumentReadFromAFileResolvesTheIllustrationBesideIt(t *testing.T) {
	// scenario: A document naming an illustration by a path relative to its own folder is served
	held := here(t).stands()

	beside := t.TempDir()
	if err := os.WriteFile(filepath.Join(beside, "q3.html"), []byte(drawing), 0o644); err != nil {
		t.Fatalf("writing the drawing: %v", err)
	}
	if err := os.WriteFile(filepath.Join(beside, "document.json"), []byte(illustrated(t)), 0o644); err != nil {
		t.Fatalf("writing the document: %v", err)
	}

	result := held.run("serve", "--document", filepath.Join(beside, "document.json"), "--address", aPortTheOperatingSystemChooses)
	if result.Code != exit.NothingAsked {
		t.Fatalf("agora serve exited %d: %s", result.Code, result.Failures)
	}

	code, served := fetched(t, strings.TrimSpace(result.Out)+"/illustrations/c-1/q3.html")
	if code != 200 || served != drawingWithTheHeightScript {
		t.Errorf("the drawing beside the document file was answered with %d and %q, want the file with the height script added", code, served)
	}
}
