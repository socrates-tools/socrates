package surface_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	devtoolspage "github.com/chromedp/cdproto/page"
	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/testing/browser"
)

const recordingEveryElementTheBundleRegisters = `(() => {
  const register = customElements.define.bind(customElements);
  window.__registered = [];
  customElements.define = (name, constructor, options) => {
    window.__registered.push(name);
    register(name, constructor, options);
  };
})()`

const primitivesTheCatalogDraws = `Array.from(document.querySelectorAll('[data-primitive]')).map((held) => held.dataset.primitive)`

func primitivesAmong(registered []string) []string {
	var primitives []string
	for _, name := range registered {
		if strings.HasPrefix(name, "ui-") {
			primitives = append(primitives, name)
		}
	}
	slices.Sort(primitives)
	return primitives
}

func registeredButNotDrawn(registered, drawn []string) []string {
	var found []string
	for _, name := range primitivesAmong(registered) {
		if !slices.Contains(drawn, name) {
			found = append(found, fmt.Sprintf("the library registers <%s>, and the catalog draws no state of it", name))
		}
	}
	return found
}

func drawnButNotRegistered(registered, drawn []string) []string {
	var found []string
	for _, name := range drawn {
		if !slices.Contains(registered, name) {
			found = append(found, fmt.Sprintf("the catalog draws <%s>, and the library registers no such element", name))
		}
	}
	return found
}

func catalogRegisteringWhatTheBundleDefines(t *testing.T) (page *reader, registered, drawn []string) {
	t.Helper()

	shell, err := surface.CatalogShell()
	if err != nil {
		t.Fatalf("writing the catalog shell: %v", err)
	}
	page = readerOver(t, browser.Open(t), ".catalog-state", ".catalog-state")
	page.Do(browser.Sending(devtoolspage.AddScriptToEvaluateOnNewDocument, devtoolspage.AddScriptToEvaluateOnNewDocumentParams{Source: recordingEveryElementTheBundleRegisters}))
	openingTheCatalogOn(t, page, shell)
	page.WaitFor(`Array.isArray(window.__registered) && window.__registered.includes('ui-dialog')`)
	page.Evaluate(`window.__registered`, &registered)
	page.Evaluate(primitivesTheCatalogDraws, &drawn)
	return page, registered, drawn
}

func TestEveryPrimitiveTheLibraryRegistersIsDrawnInTheCatalog(t *testing.T) {
	// scenario: A primitive the library registers has a section in the catalog the page draws
	t.Parallel()
	_, registered, drawn := catalogRegisteringWhatTheBundleDefines(t)

	if len(primitivesAmong(registered)) == 0 {
		t.Fatal("the bundle registered no primitive, and the catalog has nothing to be compared with")
	}
	for _, found := range registeredButNotDrawn(registered, drawn) {
		t.Error(found)
	}
}

func TestTheCatalogDrawsNoPrimitiveTheLibraryDoesNotRegister(t *testing.T) {
	// scenario: A section of the catalog names an element the library registers
	t.Parallel()
	_, registered, drawn := catalogRegisteringWhatTheBundleDefines(t)

	for _, found := range drawnButNotRegistered(registered, drawn) {
		t.Error(found)
	}
}

const primitivesAmongThoseDrawnLackingAShadowRoot = `(async () => {
  const lacking = [];
  for (const name of window.__registered.filter((registered) => registered.startsWith('ui-'))) {
    const drawn = document.createElement(name);
    document.body.append(drawn);
    await (drawn.updateComplete ?? Promise.resolve());
    if (drawn.shadowRoot === null) lacking.push(name);
    drawn.remove();
  }
  return lacking.sort();
})()`

func TestEveryPrimitiveTheLibraryRegistersDrawsInAShadowRootOfItsOwn(t *testing.T) {
	// scenario: A primitive the library registers is drawn inside a shadow root of its own
	t.Parallel()
	page, registered, _ := catalogRegisteringWhatTheBundleDefines(t)
	if len(primitivesAmong(registered)) == 0 {
		t.Fatal("the bundle registered no primitive, and there is nothing to draw")
	}

	var lacking []string
	page.Evaluate(primitivesAmongThoseDrawnLackingAShadowRoot, &lacking, browser.AwaitingThePromise)

	if len(lacking) != 0 {
		t.Errorf("the primitives %v are drawn without a shadow root, so what the page styles reaches into them", lacking)
	}
}
