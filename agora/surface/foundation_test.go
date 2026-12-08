package surface_test

import "testing"

func TestAPrimitiveNotYetDefinedPaintsNothingUntilTheBundleDefinesIt(t *testing.T) {
	// scenario: A ui- element written to the page before its definition is hidden, and is shown the moment it is defined
	t.Parallel()
	page := catalogued(t)

	page.Evaluate(`(() => {
  const pending = document.createElement('ui-pending-primitive');
  pending.textContent = 'unstyled words';
  document.body.append(pending);
})()`, nil)

	var before string
	page.Evaluate(`getComputedStyle(document.querySelector('ui-pending-primitive')).display`, &before)
	if before != "none" {
		t.Errorf("an undefined primitive is displayed as %q, want none so that no unstyled slotted text flashes", before)
	}

	page.Evaluate(`customElements.define('ui-pending-primitive', class extends HTMLElement {})`, nil)

	var after string
	page.Evaluate(`getComputedStyle(document.querySelector('ui-pending-primitive')).display`, &after)
	if after == "none" {
		t.Error("a primitive stays hidden after the bundle defines it")
	}
}
