package surface_test

import (
	"bytes"
	"fmt"
	"image/png"
	"math"
	"net/http"
	"strings"
	"testing"

	"github.com/chromedp/chromedp/kb"
	"github.com/socrates-tools/socrates/agora/document"
	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/testing/browser"
)

const (
	catalogRoute         = "/catalog"
	dialogOpeners        = `Array.from(document.querySelectorAll('button.catalog-opener')).map((held) => held.id)`
	theCatalogIsDrawnFor = `ui-dialog`
)

func catalogued(t *testing.T) *reader {
	t.Helper()
	return cataloguedFor(t, theCatalogIsDrawnFor, ".catalog-state", 0, 0)
}

func cataloguedFor(t *testing.T, ready, painted string, width, height int64) *reader {
	t.Helper()

	shell, err := surface.CatalogShell()
	if err != nil {
		t.Fatalf("writing the catalog shell: %v", err)
	}
	page := readerOver(t, browser.Open(t), ready, painted)
	if width > 0 {
		page.Size(width, height)
	}
	return openingTheCatalogOn(t, page, shell)
}

func openingTheCatalogOn(t *testing.T, page *reader, shell string) *reader {
	t.Helper()

	served := servingInTheHomeAlreadySet(t, document.Document{Title: "a catalog"}, noIdleLimit)
	page.Intercepting(served.at(catalogRoute), browser.Fulfilling(http.StatusOK, "text/html", shell))
	page.Navigate(served.at(catalogRoute))
	page.drawn()
	page.settled()
	return page
}

func dialogOf(opener string) string {
	return fmt.Sprintf(`document.getElementById(document.getElementById(%q).dataset.opens)`, opener)
}

func isOpen(opener string) string {
	return dialogOf(opener) + `.isOpen === true`
}

func isClosed(opener string) string {
	return dialogOf(opener) + `.isOpen === false`
}

func isModal(opener string) string {
	return dialogOf(opener) + `.isModal`
}

func theCursorIsOn(opener string) string {
	return fmt.Sprintf(`document.activeElement === document.getElementById(%q)`, opener)
}

func eachDialogState(t *testing.T, page *reader, prove func(t *testing.T, opener string)) {
	t.Helper()

	var openers []string
	page.Evaluate(dialogOpeners, &openers)
	if len(openers) < 2 {
		t.Fatalf("the catalog offers %d openers, and the dialog has more than one state to open: %v", len(openers), openers)
	}
	for _, opener := range openers {
		t.Run(opener, func(t *testing.T) {
			prove(t, opener)
		})
	}
}

func TestTheCatalogOpensEachDialogStateAsAModal(t *testing.T) {
	// scenario: Pressing the opener of a dialog state in the catalog opens it as a modal
	t.Parallel()
	page := catalogued(t)

	eachDialogState(t, page, func(t *testing.T, opener string) {
		page.WaitFor(isClosed(opener))

		page.Click("#" + opener)

		page.WaitFor(isOpen(opener))
		page.WaitFor(isModal(opener))

		page.Press(kb.Escape)
		page.WaitFor(isClosed(opener))
	})
}

func TestTheCatalogClosesEachDialogStateOnEscapeAndReturnsTheCursor(t *testing.T) {
	// scenario: Escape closes a dialog state in the catalog and returns the cursor to its opener
	t.Parallel()
	page := catalogued(t)

	eachDialogState(t, page, func(t *testing.T, opener string) {
		page.Click("#" + opener)
		page.WaitFor(isOpen(opener))

		page.Press(kb.Escape)

		page.WaitFor(isClosed(opener))
		page.WaitFor(theCursorIsOn(opener))
	})
}

func TestTheCatalogClosesEachDialogStateOnAPressOnTheBackdropAndReturnsTheCursor(t *testing.T) {
	// scenario: A press on the backdrop closes a dialog state in the catalog and returns the cursor to its opener
	t.Parallel()
	page := catalogued(t)

	eachDialogState(t, page, func(t *testing.T, opener string) {
		page.Click("#" + opener)
		page.WaitFor(isOpen(opener))

		page.ClickAt(4, 4)

		page.WaitFor(isClosed(opener))
		page.WaitFor(theCursorIsOn(opener))
	})
}

func TestTheCatalogKeepsADialogStateOpenOnAPressInsideIt(t *testing.T) {
	// scenario: A press on the dialog's own padding in the catalog does not close it
	t.Parallel()
	page := catalogued(t)

	eachDialogState(t, page, func(t *testing.T, opener string) {
		page.Click("#" + opener)
		page.WaitFor(isOpen(opener))

		var padding struct{ X, Y float64 }
		page.Evaluate(`(() => {
  const box = `+dialogOf(opener)+`.querySelector('[slot="heading"]').getBoundingClientRect();
  return { X: box.left - 4, Y: box.top - 4 };
})()`, &padding)
		page.ClickAt(padding.X, padding.Y)

		page.WaitFor(isOpen(opener))
		page.Press(kb.Escape)
		page.WaitFor(isClosed(opener))
	})
}

func TestTheCatalogOpensADialogStateAgainAfterItWasClosed(t *testing.T) {
	// scenario: A dialog state in the catalog opens again after Escape closed it
	t.Parallel()
	page := catalogued(t)

	eachDialogState(t, page, func(t *testing.T, opener string) {
		page.Click("#" + opener)
		page.WaitFor(isOpen(opener))
		page.Press(kb.Escape)
		page.WaitFor(isClosed(opener))

		page.Click("#" + opener)

		page.WaitFor(isModal(opener))
		page.Press(kb.Escape)
		page.WaitFor(isClosed(opener))
	})
}

func TestTheCatalogPageStartsNoLiveStreamAndReachesOnlyItsOwnAssets(t *testing.T) {
	// scenario: The catalog draws the primitives with the page's own script and the page's features start only where there is a surface
	t.Parallel()
	page := catalogued(t)
	var openers []string
	page.Evaluate(dialogOpeners, &openers)

	if streams := page.Streams(); len(streams) != 0 {
		t.Errorf("the catalog opened the streams %v, and a page with no surface follows no exchange", streams)
	}
	for _, asked := range page.Requests() {
		if !strings.Contains(asked, "/assets/") && !strings.HasSuffix(asked, catalogRoute) && !strings.HasPrefix(asked, "blob:") {
			t.Errorf("the catalog requested %q, and it asks for nothing but itself, the bundle and the previews it draws from memory", asked)
		}
	}
}

func (r *reader) runOfTheColourAround(x, y int, colour string) (left, right int) {
	r.t.Helper()

	shot, err := png.Decode(bytes.NewReader(r.Screenshot()))
	if err != nil {
		r.t.Fatalf("reading what the page painted: %v", err)
	}
	var ground [3]int
	if _, err := fmt.Sscanf(colour, "rgb(%d, %d, %d)", &ground[0], &ground[1], &ground[2]); err != nil {
		r.t.Fatalf("reading the colour %q: %v", colour, err)
	}
	same := func(at int) bool {
		red, green, blue, _ := shot.At(at, y).RGBA()
		return int(red>>8) == ground[0] && int(green>>8) == ground[1] && int(blue>>8) == ground[2]
	}
	left, right = x, x
	for same(left-1) && left > 0 {
		left--
	}
	for same(right+1) && right < shot.Bounds().Max.X-1 {
		right++
	}
	return left, right + 1
}

func TestTheCatalogDrawsAnOpenDialogAsACardGroundOfFourEightyPixelsPaddedByTheCardsPad(t *testing.T) {
	// scenario: An open dialog state is drawn on the card's ground, 480px wide, with the card's padding between its edge and its heading
	t.Parallel()
	page := catalogued(t)

	eachDialogState(t, page, func(t *testing.T, opener string) {
		page.Click("#" + opener)
		page.WaitFor(isOpen(opener))

		var heading struct{ Left, Top float64 }
		page.Evaluate(`(() => {
  const box = `+dialogOf(opener)+`.querySelector('[slot="heading"]').getBoundingClientRect();
  return { Left: box.left, Top: box.top };
})()`, &heading)
		left, right := page.runOfTheColourAround(int(heading.Left), int(heading.Top)-4, page.pageColourOf("--surface-card"))

		if got := right - left; got < 479 || got > 481 {
			t.Errorf("the dialog is painted %dpx wide on the card's ground, want 480px", got)
		}
		if got, want := heading.Left-float64(left), page.pixelsOfToken("--card-pad"); math.Abs(got-want) > 1 {
			t.Errorf("the dialog pads its heading %vpx from its edge, want %vpx", got, want)
		}

		page.Press(kb.Escape)
		page.WaitFor(isClosed(opener))
	})
}
