package browser_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"syscall"
	"testing"

	"github.com/socrates-tools/socrates/internal/testing/browser"
)

func TestMain(m *testing.M) {
	os.Exit(browser.Run(m))
}

func anOrigin(t *testing.T) string {
	t.Helper()

	served := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/answered" {
			_, _ = writer.Write([]byte("answered"))
			return
		}
		writer.Header().Set("Content-Type", "text/html")
		_, _ = writer.Write([]byte("<!doctype html><body>a page</body>"))
	}))
	t.Cleanup(served.Close)
	return served.URL
}

func TestTwoTestsRunningInParallelGetContextsThatShareNoStorage(t *testing.T) {
	origin := anOrigin(t)
	written := make(chan struct{})

	t.Run("one writes", func(t *testing.T) {
		t.Parallel()
		defer close(written)
		page := browser.Open(t)
		page.Navigate(origin)
		page.Evaluate(`localStorage.setItem('who', 'the first')`, nil)
	})
	t.Run("another reads", func(t *testing.T) {
		t.Parallel()
		page := browser.Open(t)
		page.Navigate(origin)
		<-written

		var found *string
		page.Evaluate(`localStorage.getItem('who')`, &found)
		if found != nil {
			t.Errorf("a context of its own read %q written by another test's context", *found)
		}
	})
}

func TestOneChromeIsStartedForThePackageHoweverManyTestsRun(t *testing.T) {
	origin := anOrigin(t)

	t.Run("group", func(t *testing.T) {
		for number := range 4 {
			t.Run(fmt.Sprintf("test %d", number), func(t *testing.T) {
				t.Parallel()
				browser.Open(t).Navigate(origin)
			})
		}
	})

	if launched := browser.SharedLaunches(); launched != 1 {
		t.Errorf("%d browsers were started for the package, want 1", launched)
	}
}

func TestEveryBrowserProcessThePackageStartsIsGoneWhenItIsClosed(t *testing.T) {
	launched, err := browser.Launch()
	if err != nil {
		t.Fatalf("launching: %v", err)
	}
	process, err := os.FindProcess(launched.ProcessID())
	if err != nil {
		t.Fatalf("finding the browser process: %v", err)
	}

	launched.Close()

	if err := process.Signal(syscall.Signal(0)); !errors.Is(err, os.ErrProcessDone) {
		t.Errorf("the browser process still answers after the browser was closed: %v", err)
	}
}

func TestARequestTheBrowserInterceptsIsRefusedWithTheStatusItIsGiven(t *testing.T) {
	t.Parallel()
	origin := anOrigin(t)
	page := browser.Open(t)
	page.Navigate(origin)
	page.Intercepting(origin+"/answered", browser.Refusing(503))

	var status int
	page.Evaluate(`fetch('/answered').then((response) => response.status)`, &status, browser.AwaitingThePromise)

	if status != 503 {
		t.Errorf("an intercepted request was answered with %d, want 503", status)
	}
}

func TestARequestTheBrowserLeavesUnansweredNeverArrives(t *testing.T) {
	t.Parallel()
	origin := anOrigin(t)
	page := browser.Open(t)
	page.Navigate(origin)
	page.Intercepting(origin+"/answered", browser.LeftUnanswered())

	var outcome string
	page.Evaluate(`(() => {
  const waiting = new AbortController();
  setTimeout(() => waiting.abort(), 500);
  return fetch('/answered', { signal: waiting.signal }).then(() => 'answered', (refusal) => refusal.name);
})()`, &outcome, browser.AwaitingThePromise)

	if outcome != "AbortError" {
		t.Errorf("a request left unanswered ended as %q, want it to be still waiting when the page gave up", outcome)
	}
}

func TestARequestNoInterceptionNamesReachesTheServer(t *testing.T) {
	t.Parallel()
	origin := anOrigin(t)
	page := browser.Open(t)
	page.Navigate(origin)
	page.Intercepting(origin+"/elsewhere", browser.Refusing(503))

	var body string
	page.Evaluate(`fetch('/answered').then((response) => response.text())`, &body, browser.AwaitingThePromise)

	if body != "answered" {
		t.Errorf("a request nothing intercepted came back as %q, want what the server said", body)
	}
}

func TestAViewportGivenToOnePageIsNotGivenToAnotherContextButIsKeptByATabOpenedAlongsideIt(t *testing.T) {
	t.Parallel()
	origin := anOrigin(t)

	wide := browser.Open(t)
	wide.Size(1100, 700)
	wide.Navigate(origin)
	narrow := browser.Open(t)
	narrow.Size(500, 400)
	narrow.Navigate(origin)
	beside := wide.OpenAlongside(t)
	beside.Navigate(origin)

	for name, held := range map[string]struct {
		page *browser.Page
		want float64
	}{"the wide page": {wide, 1100}, "the narrow page": {narrow, 500}, "a tab opened beside the wide page": {beside, 1100}} {
		var width float64
		held.page.Evaluate(`window.innerWidth`, &width)
		if width != held.want {
			t.Errorf("%s is %vpx wide, want %vpx", name, width, held.want)
		}
	}
}
