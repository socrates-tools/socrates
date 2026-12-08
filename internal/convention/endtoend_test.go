package convention_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/socrates-tools/socrates/internal/convention"
	"github.com/socrates-tools/socrates/internal/testing/source"
)

func TestEndToEndHoldsNoMoreTestsThanItsCeiling(t *testing.T) {
	count, err := convention.CountEndToEndTests(source.Root(t))
	if err != nil {
		t.Fatalf("counting the end-to-end tests: %v", err)
	}
	if count.Total > convention.MostEndToEndTests {
		t.Errorf("internal/e2e holds %d tests and the ceiling is %d: a test belongs there only as a journey a person takes, per ADR 106, so test it where it lives or say why in the commit that raises convention.MostEndToEndTests", count.Total, convention.MostEndToEndTests)
	}
}

func TestEndToEndHoldsNoMoreBrowserTestsThanItsCeiling(t *testing.T) {
	count, err := convention.CountEndToEndTests(source.Root(t))
	if err != nil {
		t.Fatalf("counting the end-to-end tests that reach a browser: %v", err)
	}
	if count.ReachingABrowser > convention.MostBrowserTests {
		t.Errorf("%d tests in internal/e2e reach a browser and the ceiling is %d: test what the page does in its own package, per ADR 106, or say why in the commit that raises convention.MostBrowserTests", count.ReachingABrowser, convention.MostBrowserTests)
	}
}

func TestATestReachesABrowserThroughEveryHelperThatEndsInALaunch(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, convention.EndToEndTests)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"launch_test.go": `package e2e_test

import "github.com/chromedp/chromedp"

func browsing() { chromedp.NewExecAllocator(nil) }
func opening() { browsing() }
func (s *surfaced) serving() { opening() }
func read() { s := &surfaced{}; s.serving() }
`,
		"tests_test.go": `package e2e_test

import "testing"

func TestMain(m *testing.M) {}
func TestThroughAChain(t *testing.T) { read() }
func TestThroughAClosure(t *testing.T) { t.Run("x", func(t *testing.T) { opening() }) }
func TestWithoutABrowser(t *testing.T) {}
`,
		"shared_test.go": `package e2e_test

import (
	"testing"

	"github.com/socrates-tools/socrates/internal/testing/browser"
)

func TestThroughTheSharedBrowser(t *testing.T) { browser.Open(t) }
`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	count, err := convention.CountEndToEndTests(root)
	if err != nil {
		t.Fatalf("counting: %v", err)
	}

	if count.Total != 4 {
		t.Errorf("counted %d tests, want 4 with TestMain left out", count.Total)
	}
	if count.ReachingABrowser != 3 {
		t.Errorf("counted %d tests reaching a browser, want 3: one through a chain, one through a closure, one through the shared browser package", count.ReachingABrowser)
	}
}
