package command_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/exit"
)

func illustratedBy(t *testing.T, path string) string {
	t.Helper()

	var written map[string]any
	if err := json.Unmarshal([]byte(oneDecisionDocument), &written); err != nil {
		t.Fatalf("reading the document: %v", err)
	}
	written["decisions"].([]any)[0].(map[string]any)["illustration"] = map[string]any{"path": path}

	raw, err := json.Marshal(written)
	if err != nil {
		t.Fatalf("writing the document: %v", err)
	}
	return string(raw)
}

func aFileInTheWorkingDirectory(t *testing.T, place *place, name, contents string) {
	t.Helper()

	path := filepath.Join(place.folder, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("making the folder of %s: %v", name, err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("writing %s: %v", name, err)
	}
}

func TestAnIllustrationThatIsMissingOrNotHTMLIsRefusedBeforeAnythingIsServed(t *testing.T) {
	// scenario: A path that does not exist, or names a file that is not HTML, is refused
	for _, refused := range []struct {
		named string
		path  string
	}{
		{"a path that does not exist", "missing/q3.html"},
		{"a file that is not HTML", "notes.txt"},
	} {
		t.Run(refused.named, func(t *testing.T) {
			place := here(t)
			aFileInTheWorkingDirectory(t, place, "notes.txt", "words")

			result := place.serving(illustratedBy(t, refused.path))

			if result.Code == exit.NothingAsked {
				t.Fatalf("a document naming %s was served at %q", refused.named, strings.TrimSpace(result.Out))
			}
			for _, named := range []string{"c-1", refused.path} {
				if !strings.Contains(result.Failures, named) {
					t.Errorf("refusing %s does not name %q: %s", refused.named, named, result.Failures)
				}
			}
			place.startedNoSurface(refused.named)
		})
	}
}

func TestADocumentCarryingAFragmentOrAStylesheetIsRefusedBeforeAnythingIsServed(t *testing.T) {
	// scenario: A document carrying fragment or stylesheet is refused naming the field
	for field, put := range map[string]func(map[string]any){
		"fragment": func(written map[string]any) {
			written["decisions"].([]any)[0].(map[string]any)["fragment"] = map[string]any{"markup": "<p>drawn</p>"}
		},
		"stylesheet": func(written map[string]any) { written["stylesheet"] = ".panel{color:#222}" },
	} {
		t.Run(field, func(t *testing.T) {
			held := here(t).stands()

			var written map[string]any
			if err := json.Unmarshal([]byte(oneDecisionDocument), &written); err != nil {
				t.Fatalf("reading the document: %v", err)
			}
			put(written)
			raw, err := json.Marshal(written)
			if err != nil {
				t.Fatalf("writing the document: %v", err)
			}

			result := held.serving(string(raw), "--address", held.server.Address())

			if result.Code == exit.NothingAsked {
				t.Fatalf("a document carrying %s was served at %q", field, strings.TrimSpace(result.Out))
			}
			if !strings.Contains(result.Failures, field) {
				t.Errorf("refusing a document carrying %s does not name the field: %s", field, result.Failures)
			}
			if opened := held.server.Holds(); len(opened) != 0 {
				t.Errorf("a refused document opened the sessions %v on a surface that was standing", opened)
			}
		})
	}
}

func TestADrawingReferencingAFileOutsideItsFolderIsRefusedBeforeAnythingIsServed(t *testing.T) {
	// scenario: A reference such as ../secret.png is refused naming the decision and the reference
	place := here(t)
	aFileInTheWorkingDirectory(t, place, "secret.png", "not a picture")
	aFileInTheWorkingDirectory(t, place, "drawings/q3.html", `<img src="../secret.png">`)

	result := place.serving(illustratedBy(t, "drawings/q3.html"))

	if result.Code == exit.NothingAsked {
		t.Fatalf("a drawing reaching outside its folder was served at %q", strings.TrimSpace(result.Out))
	}
	for _, named := range []string{"c-1", "../secret.png"} {
		if !strings.Contains(result.Failures, named) {
			t.Errorf("the refusal does not name %q: %s", named, result.Failures)
		}
	}
	place.startedNoSurface("a drawing reaching outside its folder")
}
