package e2e_test

import "testing"

const everyBadgeAdoptsTheSharedStylesheet = `(() => {
  const badges = Array.from(document.querySelectorAll('ui-badge'));
  return badges.length > 0 && badges.every((badge) => badge.shadowRoot !== null && badge.shadowRoot.adoptedStyleSheets.length > 0);
})()`

const afterTwoFrames = `new Promise((settled) => requestAnimationFrame(() => requestAnimationFrame(settled)))`

func TestThePageAdoptsTheSharedStylesheetInEveryBadgeWithoutAPolicyViolation(t *testing.T) {
	// scenario: The page's badges adopt the one shared sheet and the page's policy blocks nothing
	t.Parallel()
	_, page := read(t, glancedDocument)

	page.waitFor(everyBadgeAdoptsTheSharedStylesheet)
	page.evaluate(afterTwoFrames, nil, awaitingThePromise)

	if violations := page.violations(); len(violations) != 0 {
		t.Errorf("the page's policy blocked %v while the badges adopted the shared stylesheet", violations)
	}
}
