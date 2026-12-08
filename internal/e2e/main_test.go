package e2e_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/socrates-tools/socrates/internal/testing/browser"
	"github.com/socrates-tools/socrates/internal/testing/source"
)

func TestMain(m *testing.M) {
	os.Exit(source.RunSharingBuildsAround(func() int {
		code := browser.Run(m)
		if launched := browser.Launches(); launched > 1 && code == 0 {
			fmt.Fprintf(os.Stderr, "%d Chromes were started during the run, want 1 shared by every page\n", launched)
			return 1
		}
		return code
	}))
}
