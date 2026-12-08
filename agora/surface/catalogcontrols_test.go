package surface_test

import (
	"bytes"
	"fmt"
	"github.com/socrates-tools/socrates/internal/testing/browser"
	"image/png"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/google/go-cmp/cmp"
)

const (
	catalogCopiesThis  = "Copy this exactly\n\tas it was written, with a trailing space "
	theOwnerOffersThis = "what an owner offered instead"
	somethingElseHeld  = "something else entirely"
	anIdlePressWindow  = 400 * time.Millisecond
)

func stateOf(primitive, key string) string {
	return fmt.Sprintf(`[data-primitive="%s"] [data-state="%s"]`, primitive, key)
}

func countPresses(page *reader, within string) {
	page.Evaluate(`(() => {
  const held = document.querySelector(`+jsonOf(page.t, within)+`);
  held.__presses = 0;
  held.addEventListener('click', () => { held.__presses += 1; });
  return true;
})()`, nil)
}

func pressesIn(page *reader, within string) int {
	var counted int
	page.Evaluate(`document.querySelector(`+jsonOf(page.t, within)+`).__presses`, &counted)
	return counted
}

func TestTheCatalogPressesEveryEnabledButtonStateWithThePointer(t *testing.T) {
	// scenario: Pressing an enabled button state in the catalog is one press
	t.Parallel()
	page := catalogued(t)

	for _, key := range []string{"primary", "raised", "secondary", "quiet", "link"} {
		t.Run(key, func(t *testing.T) {
			state := stateOf("ui-button", key)
			countPresses(page, state)

			page.Click(state + " ui-button")

			if got := pressesIn(page, state); got != 1 {
				t.Errorf("pressing the %s button counted %d presses, want 1", key, got)
			}
		})
	}
}

func TestTheCatalogPressesAButtonWithTheKeyboard(t *testing.T) {
	// scenario: Enter and Space on a focused button state in the catalog each press it once
	t.Parallel()
	page := catalogued(t)

	state := stateOf("ui-button", "primary")
	countPresses(page, state)
	page.Evaluate(`document.querySelector('`+state+` ui-button').focus()`, nil)

	page.Press(kb.Enter)
	page.Press(" ")

	if got := pressesIn(page, state); got != 2 {
		t.Errorf("Enter and Space on a focused button counted %d presses, want 2", got)
	}
}

func TestTheCatalogDoesNotPressADisabledButton(t *testing.T) {
	// scenario: A disabled button state in the catalog takes no press
	t.Parallel()
	page := catalogued(t)

	state := stateOf("ui-button", "disabled")
	countPresses(page, state)
	var disabled bool
	page.Evaluate(`document.querySelector('`+state+` ui-button').disabled`, &disabled)
	page.Evaluate(`document.querySelector('`+state+` ui-button').click()`, nil)

	if !disabled {
		t.Error("the disabled state draws a button that is not disabled")
	}
	if got := pressesIn(page, state); got != 0 {
		t.Errorf("a disabled button counted %d presses, want none", got)
	}
}

func TestTheCatalogTakesTypingInAnEnabledField(t *testing.T) {
	// scenario: Typing into an enabled field state in the catalog fills it and tells the page on every key
	t.Parallel()
	page := catalogued(t)

	state := stateOf("ui-field", "empty")
	page.Evaluate(`(() => {
  const control = document.querySelector('`+state+` ui-field');
  window.__typed = 0;
  control.addEventListener('input', () => { window.__typed += 1; });
  return true;
})()`, nil)

	page.Write(state+" ui-field", "in my own words")

	var held struct {
		Value string `json:"value"`
		Typed int    `json:"typed"`
	}
	page.Evaluate(`({ value: document.querySelector('`+state+` ui-field').value, typed: window.__typed })`, &held)
	if held.Value != "in my own words" {
		t.Errorf("the field holds %q after typing, want what was typed", held.Value)
	}
	if held.Typed != len("in my own words") {
		t.Errorf("the field announced %d inputs for %d keys", held.Typed, len("in my own words"))
	}
}

func (r *reader) inkInsideTheWritingOf(selector string) int {
	r.t.Helper()

	r.Evaluate(`document.querySelector(`+jsonOf(r.t, selector)+`).scrollIntoView({ block: 'center' }); new Promise((settled) => requestAnimationFrame(() => requestAnimationFrame(settled)))`, nil, browser.AwaitingThePromise)
	var box struct{ Left, Top, Width, Height float64 }
	r.Evaluate(`(() => { const box = document.querySelector(`+jsonOf(r.t, selector)+`).getBoundingClientRect(); return { Left: box.left, Top: box.top, Width: box.width, Height: box.height }; })()`, &box)

	shot, err := png.Decode(bytes.NewReader(r.Screenshot()))
	if err != nil {
		r.t.Fatalf("reading what the page painted: %v", err)
	}
	left, top, right, bottom := int(box.Left)+8, int(box.Top+box.Height)-56, int(box.Left+box.Width)-28, int(box.Top+box.Height)-14
	red, green, blue, _ := shot.At(left, top).RGBA()
	inked := 0
	for x := left; x < right; x++ {
		for y := top; y < bottom; y++ {
			r2, g2, b2, _ := shot.At(x, y).RGBA()
			if abs(int(r2>>8)-int(red>>8))+abs(int(g2>>8)-int(green>>8))+abs(int(b2>>8)-int(blue>>8)) > 60 {
				inked++
			}
		}
	}
	return inked
}

func TestTheCatalogShowsAFieldsPlaceholderUntilSomethingIsTyped(t *testing.T) {
	// scenario: A field state that carries a placeholder draws words in its writing area while empty and draws none once a space is typed
	t.Parallel()
	page := catalogued(t)

	state := stateOf("ui-field", "placeholder") + " ui-field"
	before := page.inkInsideTheWritingOf(state)

	page.Write(state, " ")
	page.Evaluate(`document.activeElement.blur(); true`, nil)

	after := page.inkInsideTheWritingOf(state)
	if before == 0 || after != 0 {
		t.Errorf("the writing area held %d inked pixels before typing and %d after a space, want some and then none", before, after)
	}
}

func TestTheCatalogTakesNoTypingInADisabledField(t *testing.T) {
	// scenario: A disabled field state in the catalog cannot be focused and holds nothing
	t.Parallel()
	page := catalogued(t)

	state := stateOf("ui-field", "disabled")
	var held struct {
		Disabled bool   `json:"disabled"`
		Focused  bool   `json:"focused"`
		Value    string `json:"value"`
	}
	page.Evaluate(`(() => {
  const control = document.querySelector('`+state+` ui-field');
  control.focus();
  return { disabled: control.disabled, focused: document.activeElement === control, value: control.value };
})()`, &held)

	if !held.Disabled || held.Focused || held.Value != "" {
		t.Errorf("the disabled field is %+v, want disabled, unfocusable and empty", held)
	}
}

func TestTheCatalogCopiesWhatACopyControlHoldsExactlyAsItWasWritten(t *testing.T) {
	// scenario: Pressing a copy control state that holds text puts that text on the clipboard exactly
	t.Parallel()
	page := catalogued(t)
	page.mayCopy()
	page.clipboardHolds(somethingElseHeld)

	page.Click(stateOf("ui-copy", "resting") + " ui-copy")
	page.WaitFor(`navigator.clipboard.readText().then((held) => held !== ` + jsonOf(t, somethingElseHeld) + `)`)

	if diff := cmp.Diff(catalogCopiesThis, page.onTheClipboard()); diff != "" {
		t.Errorf("the clipboard does not hold the text the control holds (-want +got):\n%s", diff)
	}
}

func TestTheCatalogCopiesWhatAnOwnerOffersWhenTheControlHoldsNothing(t *testing.T) {
	// scenario: A copy control that holds no text copies what a listener above it offers
	t.Parallel()
	page := catalogued(t)
	page.mayCopy()
	page.clipboardHolds(somethingElseHeld)
	page.Evaluate(`document.addEventListener('copyrequested', (event) => { event.detail.text = `+jsonOf(t, theOwnerOffersThis)+`; }); true`, nil)

	page.Click(stateOf("ui-copy", "offering-nothing") + " ui-copy")
	page.WaitFor(`navigator.clipboard.readText().then((held) => held !== ` + jsonOf(t, somethingElseHeld) + `)`)

	if diff := cmp.Diff(theOwnerOffersThis, page.onTheClipboard()); diff != "" {
		t.Errorf("the clipboard does not hold what the owner offered (-want +got):\n%s", diff)
	}
}

func TestTheCatalogCopiesNothingWhenNobodyOffersAnyText(t *testing.T) {
	// scenario: A copy control that holds no text and meets no owner leaves the clipboard and itself alone
	t.Parallel()
	page := catalogued(t)
	page.mayCopy()
	page.clipboardHolds(somethingElseHeld)

	page.Click(stateOf("ui-copy", "offering-nothing") + " ui-copy")
	page.do(chromedp.Sleep(anIdlePressWindow))

	var confirmed bool
	page.Evaluate(`document.querySelector('`+stateOf("ui-copy", "offering-nothing")+` ui-copy').dataset.copied !== undefined`, &confirmed)
	if confirmed {
		t.Error("the control confirmed a copy it never made")
	}
	if diff := cmp.Diff(somethingElseHeld, page.onTheClipboard()); diff != "" {
		t.Errorf("the clipboard changed though nothing was offered (-want +got):\n%s", diff)
	}
}

func TestTheCatalogConfirmsACopyWhereItWasPressedAndThenRests(t *testing.T) {
	// scenario: A copy control confirms the copy in its title and its live status, then returns to rest
	t.Parallel()
	page := catalogued(t)
	page.mayCopy()
	control := stateOf("ui-copy", "resting") + " ui-copy"

	page.Click(control)
	page.WaitFor(`document.querySelector('` + control + `').dataset.copied === 'yes'`)

	var confirmed string
	page.Evaluate(`document.querySelector('`+control+`').dataset.title`, &confirmed)
	if confirmed != "Copied" {
		t.Errorf("after the copy the title says %q, want Copied", confirmed)
	}

	page.WaitFor(`document.querySelector('` + control + `').dataset.copied === undefined && document.querySelector('` + control + `').dataset.title === 'Copy code'`)
}

func TestTheCatalogSaysACopyFailedWhenTheClipboardRefuses(t *testing.T) {
	// scenario: A copy control whose clipboard refuses says it could not copy
	t.Parallel()
	page := catalogued(t)
	page.Evaluate(`navigator.clipboard.writeText = () => Promise.reject(new Error('refused')); true`, nil)
	control := stateOf("ui-copy", "resting") + " ui-copy"

	page.Click(control)
	page.WaitFor(`document.querySelector('` + control + `').dataset.failed === 'yes'`)

	var held struct {
		Title  string `json:"title"`
		Copied bool   `json:"copied"`
	}
	page.Evaluate(`({ title: document.querySelector('`+control+`').dataset.title, copied: document.querySelector('`+control+`').dataset.copied !== undefined })`, &held)
	if held.Title != "Could not copy" || held.Copied {
		t.Errorf("after the refusal the control is %+v, want it to say Could not copy and not claim a copy", held)
	}
}

func TestTheCatalogShowsTheTipOfACopyControlAgainWhenItsTitleChanges(t *testing.T) {
	// scenario: A copy control tells the page when its title changes, once for the confirmation and once for the rest
	t.Parallel()
	page := catalogued(t)
	page.mayCopy()
	control := stateOf("ui-copy", "resting") + " ui-copy"
	page.Evaluate(`window.__retitled = []; document.addEventListener('retitled', (event) => { window.__retitled.push(event.target.dataset.title); }); true`, nil)

	page.Click(control)
	page.WaitFor(`window.__retitled.length === 2`)

	var titles []string
	page.Evaluate(`window.__retitled`, &titles)
	if diff := cmp.Diff([]string{"Copied", "Copy code"}, titles); diff != "" {
		t.Errorf("the titles announced differ (-want +got):\n%s", diff)
	}
}

func TestTheCatalogExpandsAnExpandControlAndAnnouncesIt(t *testing.T) {
	// scenario: Pressing an expand control state at rest sets it expanded and announces expanded once
	t.Parallel()
	page := catalogued(t)

	state := stateOf("ui-expand", "resting")
	page.Evaluate(`window.__expanding = []; document.addEventListener('expanded', () => { window.__expanding.push('expanded'); }); document.addEventListener('collapsed', () => { window.__expanding.push('collapsed'); }); true`, nil)

	page.Click(state + " ui-expand")

	var held struct {
		Expanded string   `json:"expanded"`
		Heard    []string `json:"heard"`
	}
	page.Evaluate(`({ expanded: String(document.querySelector('`+state+` ui-expand').expanded), heard: window.__expanding })`, &held)
	if held.Expanded != "true" || cmp.Diff([]string{"expanded"}, held.Heard) != "" {
		t.Errorf("after the press the control is expanded=%q and the page heard %v, want true and one expanded", held.Expanded, held.Heard)
	}
}

func TestTheCatalogCollapsesAnExpandedExpandControlWhenItIsPressedAgain(t *testing.T) {
	// scenario: Pressing an expand control state that arrives expanded collapses it and announces collapsed once
	t.Parallel()
	page := catalogued(t)

	state := stateOf("ui-expand", "expanded")
	var arrives string
	page.Evaluate(`String(document.querySelector('`+state+` ui-expand').expanded)`, &arrives)
	page.Evaluate(`window.__expanding = []; document.addEventListener('collapsed', () => { window.__expanding.push('collapsed'); }); true`, nil)

	page.Click(state + " ui-expand")

	var held struct {
		Expanded string   `json:"expanded"`
		Heard    []string `json:"heard"`
	}
	page.Evaluate(`({ expanded: String(document.querySelector('`+state+` ui-expand').expanded), heard: window.__expanding })`, &held)
	if arrives != "true" {
		t.Errorf("the expanded state arrives expanded=%q, want true", arrives)
	}
	if held.Expanded != "false" || cmp.Diff([]string{"collapsed"}, held.Heard) != "" {
		t.Errorf("after the press the control is expanded=%q and the page heard %v, want false and one collapsed", held.Expanded, held.Heard)
	}
}

func TestTheCatalogExpandsAnExpandControlWithTheKeyboard(t *testing.T) {
	// scenario: Enter on a focused expand control state at rest expands it
	t.Parallel()
	page := catalogued(t)

	state := stateOf("ui-expand", "resting")
	page.Evaluate(`document.querySelector('`+state+` ui-expand').focus()`, nil)

	page.Press(kb.Enter)

	var expanded string
	page.Evaluate(`String(document.querySelector('`+state+` ui-expand').expanded)`, &expanded)
	if expanded != "true" {
		t.Errorf("Enter on the focused control left it expanded=%q, want true", expanded)
	}
}

func TestTheCatalogReturnsTheCursorToAnExpandControlItsOwnerCollapses(t *testing.T) {
	// scenario: Collapsing an expanded expand control by its method returns the cursor to it
	t.Parallel()
	page := catalogued(t)

	state := stateOf("ui-expand", "expanded")
	page.Evaluate(`document.querySelector('`+state+` ui-expand').collapse(); true`, nil)

	var held struct {
		Expanded string `json:"expanded"`
		Focused  bool   `json:"focused"`
	}
	page.Evaluate(`({ expanded: String(document.querySelector('`+state+` ui-expand').expanded), focused: document.activeElement === document.querySelector('`+state+` ui-expand') })`, &held)
	if held.Expanded != "false" || !held.Focused {
		t.Errorf("after collapse() the control is %+v, want aria-expanded=false and the cursor on it", held)
	}
}
