package surface_test

import (
	"slices"
	"testing"

	"github.com/socrates-tools/socrates/agora/document"
	"github.com/socrates-tools/socrates/internal/testing/browser"
)

func TestADocumentThatMarksNothingIsUnaffected(t *testing.T) {
	t.Parallel()
	page, _ := openingThePage(t, document.Document{
		Title: "one thing to settle",
		Decisions: []document.Decision{{
			ID:       "c-1",
			Location: "internal/cache/read.go:41",
			Question: "should the cache be read before the lock is taken",
			Meaning:  "two callers arriving together read the same stale entry",
			Mode:     document.Many,
			Options: []document.Option{
				{Label: "take the lock first", Meaning: "correctness first", Command: "patch c-1"},
				{Label: "leave it", Meaning: "the staleness is acceptable", Command: `agree c-1 --reason "acceptable"`},
				{Label: "shard the map", Meaning: "contention matters", Command: "patch c-1 --shard"},
			},
		}},
	})

	var drawn struct {
		Labels      []string `json:"labels"`
		Recommended int      `json:"recommended"`
		Marks       int      `json:"marks"`
		Chosen      []string `json:"chosen"`
	}
	page.Evaluate(`({
  labels: Array.from(document.querySelectorAll('.option .option-label'), (held) => held.textContent.trim()),
  recommended: document.querySelectorAll('.option[data-recommended]').length,
  marks: document.querySelectorAll('.option .option-mark').length,
  chosen: Array.from(document.querySelectorAll('ui-choice'), (held) => held.checked ? held.value : '').filter(Boolean),
})`, &drawn)

	if want := []string{"take the lock first", "leave it", "shard the map"}; !slices.Equal(want, drawn.Labels) {
		t.Errorf("a document that marks nothing draws its options as %v, want the order it listed them %v", drawn.Labels, want)
	}
	if drawn.Recommended != 0 {
		t.Errorf("%d options are marked, and the document marked nothing", drawn.Recommended)
	}
	if drawn.Marks != 0 {
		t.Errorf("the page carries %d marks, and the document marked nothing", drawn.Marks)
	}
	if len(drawn.Chosen) != 0 {
		t.Errorf("the options %v arrive chosen, and the document marked nothing", drawn.Chosen)
	}
}

func TestAFixturePageMountsOnePrimitiveFromTheCommittedBundleWithoutAPolicyViolation(t *testing.T) {
	t.Parallel()
	page := openingAFixture(t, `<ui-button class="fixture-button">press</ui-button>`)

	var height float64
	page.Evaluate(`document.querySelector('.fixture-button').getBoundingClientRect().height`, &height)

	if height <= 0 {
		t.Errorf("a primitive mounted on the fixture page has height %v, so the bundle did not draw it", height)
	}
	if violations := page.Violations(); len(violations) != 0 {
		t.Errorf("the fixture page broke the policy: %v", violations)
	}
}

func TestAPageWhoseDocumentTheSurfaceRefusesSaysItCouldNotBeRead(t *testing.T) {
	t.Parallel()
	served := servingInTheHomeAlreadySet(t, twoDecisions(), noIdleLimit)
	page := browser.Open(t)
	page.Intercepting(served.under("/document*"), browser.Refusing(503))
	page.Navigate(served.under(""))

	page.WaitFor(`!!document.querySelector('.document-unread')`)
}
