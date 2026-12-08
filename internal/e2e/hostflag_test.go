package e2e_test

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/convention"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/internal/testing/harness"
)

func TestADirectoryFlagWithoutAHostIsRefusedNamingHostBeforeAnythingIsWritten(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)

	for _, tool := range convention.Tools {
		if !installsATarget(t, session, tool.Namespace) {
			continue
		}

		flags := []string{skillkit.ToFlag}
		if tool.Namespace == "implement" {
			flags = append(flags, skillkit.AgentsToFlag)
		}
		for _, flag := range flags {
			directory := t.TempDir()
			printed, failures, code := session.Top(tool.Namespace, "skill", "--"+flag, directory)
			if code == 0 {
				t.Fatalf("socrates %s skill --%s exited 0 without --host:\n%s", tool.Namespace, flag, printed)
			}
			if !strings.Contains(failures, "--host") || !strings.Contains(failures, "--"+flag) {
				t.Errorf("socrates %s skill --%s without --host did not name both flags:\n%s", tool.Namespace, flag, failures)
			}
			if entries, _ := filepath.Glob(filepath.Join(directory, "*")); len(entries) != 0 {
				t.Errorf("socrates %s skill --%s without --host wrote %v", tool.Namespace, flag, entries)
			}
			if written := writtenUnder(t, session.UserHome); len(written) != 0 {
				t.Errorf("socrates %s skill --%s without --host wrote %v under the home", tool.Namespace, flag, slices.Sorted(maps.Keys(written)))
			}
		}
	}
}
