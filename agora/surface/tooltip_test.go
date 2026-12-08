package surface_test

import (
	"bytes"
	"fmt"
	"github.com/socrates-tools/socrates/internal/testing/browser"
	"image/png"
	"testing"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
)

const (
	tooltipAnchors  = `Array.from(document.querySelectorAll('button.catalog-anchor')).map((held) => held.id)`
	scrollableFloor = `const floor = document.createElement('div'); floor.style.height = '4000px'; document.body.appendChild(floor); window.scrollTo(0, 0);`
)

func tooltipOf(anchor string) string {
	return fmt.Sprintf(`document.getElementById(document.getElementById(%q).dataset.tooltip)`, anchor)
}

func isShown(anchor string) string {
	return fmt.Sprintf(`(() => { const tip = %s; return !tip.hidden && tip.getBoundingClientRect().height > 0; })()`, tooltipOf(anchor))
}

func isHidden(anchor string) string {
	return tooltipOf(anchor) + `.hidden === true`
}

func saysTheTitleAndHintOf(anchor string) string {
	return fmt.Sprintf(`(() => {
  const held = document.getElementById(%q);
  const tip = %s;
  return tip.heading === held.dataset.title && tip.hint === (held.dataset.hint || '');
})()`, anchor, tooltipOf(anchor))
}

func hoverOver(page *reader, anchor string) {
	page.t.Helper()
	page.Evaluate(fmt.Sprintf(`document.getElementById(%q).scrollIntoView({ block: 'center' }); new Promise((settled) => requestAnimationFrame(() => requestAnimationFrame(settled)))`, anchor), nil, browser.AwaitingThePromise)
	var centre struct{ X, Y float64 }
	page.Evaluate(fmt.Sprintf(`(() => { const box = document.getElementById(%q).getBoundingClientRect(); return { X: box.left + box.width / 2, Y: box.top + box.height / 2 }; })()`, anchor), &centre)
	page.do(sending(input.DispatchMouseEvent, input.DispatchMouseEventParams{Type: input.DispatchMouseEventTypeMouseMoved, X: centre.X, Y: centre.Y}))
}

func leaveTheAnchors(page *reader) {
	page.t.Helper()
	page.do(sending(input.DispatchMouseEvent, input.DispatchMouseEventParams{Type: input.DispatchMouseEventTypeMouseMoved, X: 1, Y: 1}))
}

func eachTooltipState(t *testing.T, page *reader, prove func(t *testing.T, anchor string)) {
	t.Helper()

	var anchors []string
	page.Evaluate(tooltipAnchors, &anchors)
	if len(anchors) < 2 {
		t.Fatalf("the catalog offers %d anchors for a tooltip, and the tooltip has more than one state to draw: %v", len(anchors), anchors)
	}
	for _, anchor := range anchors {
		t.Run(anchor, func(t *testing.T) {
			prove(t, anchor)
		})
	}
}

func TestTheCatalogShowsEachTooltipStateOnHoverAndHidesItWhenTheCursorLeaves(t *testing.T) {
	// scenario: A tooltip in the catalog shows what its anchor says while the cursor is over the anchor
	t.Parallel()
	page := catalogued(t)

	eachTooltipState(t, page, func(t *testing.T, anchor string) {
		page.WaitFor(isHidden(anchor))

		hoverOver(page, anchor)

		page.WaitFor(isShown(anchor))
		page.WaitFor(saysTheTitleAndHintOf(anchor))

		leaveTheAnchors(page)
		page.WaitFor(isHidden(anchor))
	})
}

func TestTheCatalogShowsEachTooltipStateOnFocusAndHidesItWhenTheCursorLeaves(t *testing.T) {
	// scenario: A tooltip in the catalog shows what its anchor says while the anchor has the keyboard cursor
	t.Parallel()
	page := catalogued(t)
	page.do(sending(emulation.SetFocusEmulationEnabled, emulation.SetFocusEmulationEnabledParams{Enabled: true}))

	eachTooltipState(t, page, func(t *testing.T, anchor string) {
		page.do(chromedp.Focus(chromedp.CSS("#" + anchor)))

		page.WaitFor(isShown(anchor))
		page.WaitFor(saysTheTitleAndHintOf(anchor))

		page.Evaluate(`document.activeElement.blur()`, nil)
		page.WaitFor(isHidden(anchor))
	})
}

func TestTheCatalogHidesEachTooltipStateOnScrollWhileTheCursorIsOnlyOverItsAnchor(t *testing.T) {
	// scenario: A tooltip in the catalog shown by hover hides as soon as the page scrolls
	t.Parallel()
	page := catalogued(t)
	page.Evaluate(scrollableFloor, nil)

	eachTooltipState(t, page, func(t *testing.T, anchor string) {
		hoverOver(page, anchor)
		page.WaitFor(isShown(anchor))

		page.Evaluate(`window.scrollBy(0, 1)`, nil)

		page.WaitFor(isHidden(anchor))

		page.Evaluate(`window.scrollTo(0, 0)`, nil)
		leaveTheAnchors(page)
	})
}

func TestTheCatalogKeepsEachTooltipStateWithTheFocusedAnchorWhenThePageScrolls(t *testing.T) {
	// scenario: A tooltip in the catalog shown by focus follows its anchor when the page scrolls
	t.Parallel()
	page := catalogued(t)
	page.do(sending(emulation.SetFocusEmulationEnabled, emulation.SetFocusEmulationEnabledParams{Enabled: true}))
	page.Evaluate(scrollableFloor, nil)

	eachTooltipState(t, page, func(t *testing.T, anchor string) {
		page.do(chromedp.Focus(chromedp.CSS("#" + anchor)))
		page.WaitFor(isShown(anchor))

		page.Evaluate(`window.scrollBy(0, 40)`, nil)

		page.WaitFor(isShown(anchor))
		page.WaitFor(fmt.Sprintf(`(() => {
  const tip = %s;
  const box = document.getElementById(%q).getBoundingClientRect();
  return Math.abs(parseFloat(tip.style.top) - (box.top - 8)) < 1;
})()`, tooltipOf(anchor), anchor))

		page.Evaluate(`document.activeElement.blur(); window.scrollTo(0, 0)`, nil)
	})
}

func TestTheCatalogShowsTheTipOfAPrimitiveCarryingADataTitleOnHoverAndOnFocusAndHidesItOnLeavingAndOnScroll(t *testing.T) {
	// scenario: A data-title on a primitive's own element shows the tooltip as it does on a plain element, on hover and on focus, and hides it on leaving and on scroll
	t.Parallel()
	page := catalogued(t)
	page.do(sending(emulation.SetFocusEmulationEnabled, emulation.SetFocusEmulationEnabledParams{Enabled: true}))
	page.Evaluate(scrollableFloor, nil)
	badge := badgeOf(badgeExplainedKey)
	tip := `document.querySelector('.tooltip')`
	shownWith := `(() => { const tip = ` + tip + `; return !tip.hidden && tip.getBoundingClientRect().height > 0 && tip.heading === ` + jsonOf(t, catalogBadgeTitleSaid) + ` && tip.hint === ` + jsonOf(t, catalogBadgeHintSaid) + `; })()`
	hidden := tip + `.hidden === true`
	hover := func() {
		page.Evaluate(`document.querySelector(`+jsonOf(t, badge)+`).scrollIntoView({ block: 'center' }); new Promise((settled) => requestAnimationFrame(() => requestAnimationFrame(settled)))`, nil, browser.AwaitingThePromise)
		var centre struct{ X, Y float64 }
		page.Evaluate(`(() => { const box = document.querySelector(`+jsonOf(t, badge)+`).getBoundingClientRect(); return { X: box.left + box.width / 2, Y: box.top + box.height / 2 }; })()`, &centre)
		page.do(sending(input.DispatchMouseEvent, input.DispatchMouseEventParams{Type: input.DispatchMouseEventTypeMouseMoved, X: centre.X, Y: centre.Y}))
	}

	hover()
	page.WaitFor(shownWith)
	page.Evaluate(`window.scrollBy(0, 1)`, nil)
	page.WaitFor(hidden)
	page.Evaluate(`window.scrollTo(0, 0)`, nil)
	leaveTheAnchors(page)

	page.do(chromedp.Focus(chromedp.CSS(badge)))
	page.WaitFor(shownWith)
	page.WaitFor(`(() => {
  const box = document.querySelector(` + jsonOf(t, badge) + `).getBoundingClientRect();
  return Math.abs(parseFloat(` + tip + `.style.top) - (box.top - 8)) < 1;
})()`)
	page.Evaluate(`window.scrollBy(0, 40)`, nil)
	page.WaitFor(shownWith)
	page.WaitFor(`(() => {
  const box = document.querySelector(` + jsonOf(t, badge) + `).getBoundingClientRect();
  return Math.abs(parseFloat(` + tip + `.style.top) - (box.top - 8)) < 1;
})()`)

	page.Evaluate(`document.activeElement.blur()`, nil)
	page.WaitFor(hidden)
}

func (r *reader) progressColourAt(selector string, fraction float64) string {
	r.t.Helper()

	r.Evaluate(`document.querySelector(`+jsonOf(r.t, selector)+`).scrollIntoView({ block: 'center' }); new Promise((settled) => requestAnimationFrame(() => requestAnimationFrame(settled)))`, nil, browser.AwaitingThePromise)
	var box struct{ Left, Top, Width, Height float64 }
	r.Evaluate(`(() => { const box = document.querySelector(`+jsonOf(r.t, selector)+`).getBoundingClientRect(); return { Left: box.left, Top: box.top, Width: box.width, Height: box.height }; })()`, &box)
	shot, err := png.Decode(bytes.NewReader(r.Screenshot()))
	if err != nil {
		r.t.Fatalf("reading what the page painted: %v", err)
	}
	red, green, blue, _ := shot.At(int(box.Left+box.Width*fraction), int(box.Top+box.Height/2)).RGBA()
	return fmt.Sprintf("rgb(%d, %d, %d)", red>>8, green>>8, blue>>8)
}

func TestTheCatalogPaintsAProgressBarsDoneShareInTheAccentAndTheRestInTheTrackColour(t *testing.T) {
	// scenario: A progress bar state paints the share done in the accent and the share left in the track's colour
	t.Parallel()
	page := catalogued(t)
	accent := page.pageColourOf("--accent")
	track := page.pageColourOf("--surface-track")

	for _, state := range []struct {
		key        string
		done, left []float64
	}{
		{"nothing-done", nil, []float64{0.1, 0.5, 0.9}},
		{"partly-done", []float64{0.1, 0.4}, []float64{0.6, 0.9}},
		{"all-done", []float64{0.1, 0.5, 0.9}, nil},
	} {
		t.Run(state.key, func(t *testing.T) {
			bar := stateOf("ui-progress-bar", state.key) + " ui-progress-bar"
			for _, at := range state.done {
				if got := page.progressColourAt(bar, at); got != accent {
					t.Errorf("at %v of the bar it is %s, want the accent %s", at, got, accent)
				}
			}
			for _, at := range state.left {
				if got := page.progressColourAt(bar, at); got != track {
					t.Errorf("at %v of the bar it is %s, want the track's %s", at, got, track)
				}
			}
		})
	}
}

func TestTheCatalogMovesTheProgressBarWhenItsValueIsSet(t *testing.T) {
	// scenario: Setting the value of a progress bar in the catalog moves its bar
	t.Parallel()
	page := catalogued(t)
	bar := `[data-primitive="ui-progress-bar"] ui-progress-bar`
	accent := page.pageColourOf("--accent")

	var before struct{ Value, Max float64 }
	page.Evaluate(`(() => { const bar = document.querySelector(`+jsonOf(t, bar)+`); return { Value: bar.value, Max: bar.max }; })()`, &before)
	if page.progressColourAt(bar, 0.9) == accent {
		t.Fatalf("the first bar the catalog draws is already done to %v of %v, so this proves nothing", before.Value, before.Max)
	}

	page.Evaluate(`(async () => { const bar = document.querySelector(`+jsonOf(t, bar)+`); bar.value = bar.max; await bar.updateComplete; })()`, nil, browser.AwaitingThePromise)
	page.WaitFor(`document.querySelector(` + jsonOf(t, bar) + `).value === document.querySelector(` + jsonOf(t, bar) + `).max`)

	page.Evaluate(`new Promise((settled) => setTimeout(settled, 400))`, nil, browser.AwaitingThePromise)
	if got := page.progressColourAt(bar, 0.9); got != accent {
		t.Errorf("setting a progress bar to its maximum leaves %s at nine tenths of it, want the accent %s", got, accent)
	}
}
