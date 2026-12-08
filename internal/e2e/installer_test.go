package e2e_test

import (
	"bytes"
	"os"
	"strings"
	"testing"

	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/internal/testing/installer"
	"github.com/socrates-tools/socrates/internal/testing/source"
)

func assertInstalled(t *testing.T, done installer.Installation, real []byte) {
	t.Helper()

	if done.Code != 0 {
		t.Fatalf("the installer exited %d:\n%s\n%s", done.Code, done.Failures, done.Printed)
	}
	placed, err := os.ReadFile(done.Binary())
	if err != nil {
		t.Fatalf("the installer placed no binary at %s: %v", done.Binary(), err)
	}
	if !bytes.Equal(placed, real) {
		t.Fatalf("the binary at %s is not the one from this machine's archive", done.Binary())
	}

	written := writtenUnder(t, done.Home)
	for _, one := range allSkills() {
		if written[installedKey(one.Host, one.Name)] != one.Rendered() {
			t.Errorf("the installer left %s out for %s, or installed something other than what its source generates", one.Name, one.Host.Name)
		}
		if one.Host.PolicyFile != "" && written[installedPolicyKey(one.Host, one.Name)] != skillkit.PolicyDocument {
			t.Errorf("the installer left %s out of %s's rendering of %s", one.Host.PolicyFile, one.Host.Name, one.Name)
		}
	}
	for _, host := range skillkit.Hosts() {
		if _, held := written[installedAgentKey(host)]; !held {
			t.Errorf("the installer left the implementer's agent file out for %s", host.Name)
		}
	}
	if !strings.Contains(done.Printed, done.Binary()) {
		t.Errorf("the installer does not say where the binary went:\n%s", done.Printed)
	}
}

func TestTheInstallerPlacesTheArchiveForTheMachineAndEverySkill(t *testing.T) {
	t.Parallel()

	real, err := os.ReadFile(source.Shared(t, "./cmd/socrates"))
	if err != nil {
		t.Fatal(err)
	}
	on := installer.Standard()
	served := installer.Serve(t, on.Pair, real)

	assertInstalled(t, installer.Run(t, installer.ToolsFor(t, on), served), real)
}
