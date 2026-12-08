package surface_test

import (
	"html"
	"os"
	"regexp"
	"testing"

	"github.com/socrates-tools/socrates/agora/document"
	"github.com/socrates-tools/socrates/internal/state"
	"github.com/socrates-tools/socrates/internal/testing/browser"
)

const noIdleLimit = 0

const (
	theFixtureRoute        = "/fixture"
	aCatalogFrameNoneDraws = "no-state-is-drawn-here"
	pageIsReady            = `!!document.querySelector('.send') && !!document.querySelector('.decision')`
)

func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "surface-home")
	if err != nil {
		panic(err)
	}
	if err := os.Setenv(state.HomeVariable, home); err != nil {
		panic(err)
	}
	code := browser.Run(m)
	_ = os.RemoveAll(home)
	os.Exit(code)
}

func openingThePage(t *testing.T, read document.Document) (*browser.Page, *standing) {
	t.Helper()

	served := servingInTheHomeAlreadySet(t, read, noIdleLimit)
	page := browser.Open(t)
	page.Navigate(served.under(""))
	page.WaitFor(pageIsReady)
	page.Evaluate(`new Promise((settled) => requestAnimationFrame(() => requestAnimationFrame(() => document.fonts.ready.then(settled))))`, nil, browser.AwaitingThePromise)
	return page, served
}

func openingAFixture(t *testing.T, markup string) *browser.Page {
	t.Helper()

	served := servingInTheHomeAlreadySet(t, document.Document{Title: "a fixture"}, noIdleLimit)
	page := browser.Open(t)
	page.Intercepting(served.at(theFixtureRoute), browser.Fulfilling(200, "text/html", fixtureAround(markup, policyOfTheShell(t, served))))
	page.Navigate(served.at(theFixtureRoute))
	page.WaitFor(`customElements.get('ui-button') !== undefined`)
	return page
}

var shellPolicyMeta = regexp.MustCompile(`<meta http-equiv="Content-Security-Policy" content="([^"]*)">`)

func policyOfTheShell(t *testing.T, served *standing) string {
	t.Helper()

	found := shellPolicyMeta.FindStringSubmatch(served.responseTo(t, served.under("")).body)
	if found == nil {
		t.Fatal("the shell the surface serves carries no Content-Security-Policy meta tag")
	}
	return html.UnescapeString(found[1])
}

func fixtureAround(markup, policy string) string {
	return `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="` + html.EscapeString(policy) + `">
<link rel="stylesheet" href="/assets/surface.css">
</head>
<body data-catalog-frame="` + aCatalogFrameNoneDraws + `">
` + markup + `
<script src="/assets/surface.js"></script>
</body>
</html>`
}
