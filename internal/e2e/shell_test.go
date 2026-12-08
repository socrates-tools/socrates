package e2e_test

import (
	"github.com/chromedp/chromedp"
	"testing"
)

func openingAt(t *testing.T, document string, width, height int) *reader {
	t.Helper()
	held := standing(t)
	return opening(t, held.serve(document), chromedp.WindowSize(width, height))
}
