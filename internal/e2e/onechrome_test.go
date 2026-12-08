package e2e_test

import (
	"fmt"
	"testing"

	"github.com/socrates-tools/socrates/internal/testing/browser"
)

func TestTheRunStartsOneChromeHoweverManyPagesItOpens(t *testing.T) {
	held := standing(t)
	address := held.serve(twoDecisionDocument)

	t.Run("pages", func(t *testing.T) {
		for number := range 3 {
			t.Run(fmt.Sprintf("page %d", number), func(t *testing.T) {
				t.Parallel()
				opening(t, address)
			})
		}
	})

	if launched := browser.Launches(); launched != 1 {
		t.Errorf("%d Chromes were started for the run, want 1 shared by every page", launched)
	}
}
