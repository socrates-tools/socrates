package e2e_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/socrates-tools/socrates/internal/process"
	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/review/runstate"
)

func TestTheCommandReturnsWhileTheReviewRuns(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Simulator.Scenario("default:\n  events: 40\n  interval: 60ms\n")
	session.Repository.Write("internal/added.go", "package internal\n")

	started := time.Now()
	out, failures, code := session.Socrates("begin", "--intent", "add a thing")
	if code != 0 {
		t.Fatalf("socrates review begin exited %d: %s", code, failures)
	}
	returned := time.Since(started)

	name, _, _ := strings.Cut(strings.TrimSpace(out), "\n")
	if name == "" {
		t.Fatal("socrates review begin printed no run identifier")
	}

	run := session.WaitFor(name, runstate.Reviewing)
	if run.Reviewer == 0 {
		t.Fatal("the run records no reviewer process")
	}
	if !process.Alive(run.Reviewer) {
		t.Errorf("the reviewer %d is not running, so the command did not return early", run.Reviewer)
	}
	if returned > 20*time.Second {
		t.Errorf("socrates review begin took %s to return", returned)
	}

	t.Run("the reviewer holds none of the invoking terminal's streams", func(t *testing.T) {
		for _, descriptor := range []string{"0", "1", "2"} {
			held, err := os.Readlink(filepath.Join("/proc", strconv.Itoa(run.Reviewer), "fd", descriptor))
			if err != nil {
				t.Skipf("this machine does not report what the reviewer holds open: %v", err)
			}
			if strings.Contains(held, "/dev/pts/") || strings.Contains(held, "/dev/tty") {
				t.Errorf("the reviewer holds the terminal on descriptor %s: %s", descriptor, held)
			}
		}
	})

	session.WaitForTerminal(name)
}
