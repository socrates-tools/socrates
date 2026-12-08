package socrates_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/testing/installer"
)

const (
	skillsMarker   = "skills-installed"
	skillsWritten  = "the skills the installed binary writes\n"
	stubbedVersion = "socrates stub"
)

var stubBinary = []byte("#!/bin/sh\ncase \"$1\" in\nskill) printf '" + strings.TrimSuffix(skillsWritten, "\n") + "\\n' > \"$HOME/" + skillsMarker + "\" ;;\nversion) echo '" + stubbedVersion + "' ;;\nesac\n")

func servedRelease(t *testing.T, pair string) *installer.Release {
	t.Helper()
	return installer.Serve(t, pair, stubBinary)
}

func assertInstalled(t *testing.T, done installer.Installation, served *installer.Release) {
	t.Helper()

	if done.Code != 0 {
		t.Fatalf("the installer exited %d:\n%s\n%s", done.Code, done.Failures, done.Printed)
	}
	placed, err := os.ReadFile(done.Binary())
	if err != nil {
		t.Fatalf("the installer placed no binary at %s: %v", done.Binary(), err)
	}
	if !bytes.Equal(placed, served.Binary) {
		t.Fatalf("the binary at %s is not the one from this machine's archive", done.Binary())
	}
	if written, err := os.ReadFile(filepath.Join(done.Home, skillsMarker)); err != nil || string(written) != skillsWritten {
		t.Errorf("the installer did not run socrates skill with the binary it placed: %q, %v", written, err)
	}
	if !strings.Contains(done.Printed, done.Binary()) || !strings.Contains(done.Printed, stubbedVersion) {
		t.Errorf("the installer does not say where the binary went and which version it is:\n%s", done.Printed)
	}
}

func assertNothingInstalled(t *testing.T, done installer.Installation) {
	t.Helper()

	if done.Code == 0 {
		t.Fatalf("the installer exited 0:\n%s", done.Printed)
	}
	if _, err := os.Stat(done.Binary()); !os.IsNotExist(err) {
		t.Errorf("the installer refused and still placed %s", done.Binary())
	}
	if _, err := os.Stat(filepath.Join(done.Home, skillsMarker)); !os.IsNotExist(err) {
		t.Errorf("the installer refused and still installed skills")
	}
}

func TestTheInstallerPlacesTheArchiveForEveryMachineTheReleaseCarries(t *testing.T) {
	t.Parallel()

	for _, on := range installer.Machines() {
		t.Run(on.Kernel+"_"+on.Hardware, func(t *testing.T) {
			t.Parallel()
			served := servedRelease(t, on.Pair)
			assertInstalled(t, installer.Run(t, installer.ToolsFor(t, on), served), served)
		})
	}
}

func TestTheInstallerRefusesAMachineTheReleaseCarriesNoArchiveFor(t *testing.T) {
	t.Parallel()
	served := servedRelease(t, installer.Standard().Pair)
	on := installer.Standard()
	on.Kernel, on.Hardware = "FreeBSD", "amd64"

	done := installer.Run(t, installer.ToolsFor(t, on), served)

	assertNothingInstalled(t, done)
	for _, named := range []string{"freebsd/amd64", "linux/amd64", "darwin/arm64"} {
		if !strings.Contains(done.Failures, named) {
			t.Errorf("the refusal does not name %s:\n%s", named, done.Failures)
		}
	}
}

func TestTheInstallerRefusesAnArchiveWhoseChecksumDoesNotMatch(t *testing.T) {
	t.Parallel()
	served := servedRelease(t, installer.Standard().Pair)
	path := filepath.Join(served.Latest(), "socrates_"+installer.ReleasedVersion+"_"+installer.Standard().Pair+".tar.gz")
	if err := os.WriteFile(path, installer.ArchiveHolding(t, []byte("#!/bin/sh\nexit 0\n")), 0o644); err != nil {
		t.Fatal(err)
	}

	done := installer.Run(t, installer.ToolsFor(t, installer.Standard()), served)

	assertNothingInstalled(t, done)
	if !strings.Contains(done.Failures, "checksum") {
		t.Errorf("the refusal does not say the checksum did not match:\n%s", done.Failures)
	}
}

func TestTheInstallerChecksWithShasumWhereSha256sumIsAbsent(t *testing.T) {
	t.Parallel()
	on := installer.Standard()
	on.ChecksumTool = "shasum"
	served := servedRelease(t, on.Pair)

	assertInstalled(t, installer.Run(t, installer.ToolsFor(t, on), served), served)
}

func TestTheInstallerRefusesWhereCurlIsAbsent(t *testing.T) {
	t.Parallel()
	served := servedRelease(t, installer.Standard().Pair)
	on := installer.Standard()
	on.Fetcher = ""

	done := installer.Run(t, installer.ToolsFor(t, on), served)

	assertNothingInstalled(t, done)
	if !strings.Contains(done.Failures, "curl is not on PATH") || strings.Contains(done.Failures, "wget") {
		t.Errorf("the refusal does not name curl alone as what is missing:\n%s", done.Failures)
	}
}

func TestTheInstallerCreatesTheDirectoryAndSaysWhenItIsNotOnPath(t *testing.T) {
	t.Parallel()
	served := servedRelease(t, installer.Standard().Pair)

	done := installer.Run(t, installer.ToolsFor(t, installer.Standard()), served)

	assertInstalled(t, done, served)
	if !strings.Contains(done.Printed, "not on your PATH") || !strings.Contains(done.Printed, `export PATH="`+done.InstallDir+`:$PATH"`) {
		t.Errorf("the installer does not say %s is not on PATH, and how to add it:\n%s", done.InstallDir, done.Printed)
	}
}

func TestTheInstallerPlacesTheBinaryWhereSOCRATES_INSTALL_DIRSaysAndSaysNothingOfAPathThatHoldsIt(t *testing.T) {
	t.Parallel()
	served := servedRelease(t, installer.Standard().Pair)
	tools := installer.ToolsFor(t, installer.Standard())
	named := filepath.Join(t.TempDir(), "elsewhere", "bin")

	done := installer.Run(t, tools, served, "PATH="+named+":"+tools, "SOCRATES_INSTALL_DIR="+named)
	if done.Code != 0 {
		t.Fatalf("the installer exited %d:\n%s", done.Code, done.Failures)
	}

	if placed, err := os.ReadFile(filepath.Join(named, "socrates")); err != nil || !bytes.Equal(placed, served.Binary) {
		t.Fatalf("the binary is not at %s: %v", named, err)
	}
	if _, err := os.Stat(filepath.Join(done.Home, filepath.FromSlash(installer.DefaultInstallSuffix), "socrates")); !os.IsNotExist(err) {
		t.Error("the installer also placed the binary in the default directory")
	}
	if strings.Contains(done.Printed, "not on your PATH") {
		t.Errorf("the installer says a directory on PATH is not on it:\n%s", done.Printed)
	}
}

func TestTheInstallerInstallsTheReleaseSOCRATES_VERSIONNames(t *testing.T) {
	t.Parallel()
	served := servedRelease(t, installer.Standard().Pair)
	if err := os.RemoveAll(served.Latest()); err != nil {
		t.Fatal(err)
	}

	done := installer.Run(t, installer.ToolsFor(t, installer.Standard()), served, "SOCRATES_VERSION="+installer.PinnedTag)

	assertInstalled(t, done, served)
}

func TestRunningTheInstallerAgainReplacesTheBinaryAndTheSkills(t *testing.T) {
	t.Parallel()
	served := servedRelease(t, installer.Standard().Pair)
	tools := installer.ToolsFor(t, installer.Standard())

	first := installer.Run(t, tools, served)
	assertInstalled(t, first, served)
	if err := os.WriteFile(filepath.Join(first.Home, skillsMarker), []byte("an older skill\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	older := first.Binary() + ".older"
	if err := os.WriteFile(older, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(older, first.Binary()); err != nil {
		t.Fatal(err)
	}

	assertInstalled(t, installer.RunIn(t, first.Home, tools, served), served)
}

func TestTheInstallerVerifiesTheSignatureWhereCosignIsOnPath(t *testing.T) {
	t.Parallel()
	served := servedRelease(t, installer.Standard().Pair)
	tools := installer.ToolsFor(t, installer.Standard())
	called := filepath.Join(t.TempDir(), "cosign-arguments")
	installer.WriteTool(t, tools, "cosign", "printf '%s\\n' \"$@\" > "+called+"\n")

	done := installer.Run(t, tools, served)

	assertInstalled(t, done, served)
	arguments, err := os.ReadFile(called)
	if err != nil {
		t.Fatalf("cosign is on PATH and the installer never ran it: %v", err)
	}
	for _, wanted := range []string{"verify-blob", "--bundle", installer.ChecksumsBundle + "\n", "--certificate-identity-regexp", "https://github.com/socrates-tools/socrates/", "--certificate-oidc-issuer", "https://token.actions.githubusercontent.com"} {
		if !strings.Contains(string(arguments), wanted) {
			t.Errorf("the installer ran cosign without %s:\n%s", wanted, arguments)
		}
	}
}

func TestTheInstallerRefusesASignatureThatDoesNotVerify(t *testing.T) {
	t.Parallel()
	served := servedRelease(t, installer.Standard().Pair)
	tools := installer.ToolsFor(t, installer.Standard())
	installer.WriteTool(t, tools, "cosign", "exit 1\n")

	done := installer.Run(t, tools, served)

	assertNothingInstalled(t, done)
	if !strings.Contains(done.Failures, "signature") {
		t.Errorf("the refusal does not say the signature did not verify:\n%s", done.Failures)
	}
}

func TestTheInstallerVerifiesAnEarlierReleaseByTheNameItsSignatureWasPublishedUnder(t *testing.T) {
	t.Parallel()
	served := servedRelease(t, installer.Standard().Pair)
	if err := os.Rename(filepath.Join(served.Latest(), installer.ChecksumsBundle), filepath.Join(served.Latest(), installer.EarlierBundle)); err != nil {
		t.Fatal(err)
	}
	tools := installer.ToolsFor(t, installer.Standard())
	called := filepath.Join(t.TempDir(), "cosign-arguments")
	installer.WriteTool(t, tools, "cosign", "printf '%s\\n' \"$@\" > "+called+"\n")

	done := installer.Run(t, tools, served)

	assertInstalled(t, done, served)
	arguments, err := os.ReadFile(called)
	if err != nil {
		t.Fatalf("cosign is on PATH and the installer never ran it: %v", err)
	}
	if !strings.Contains(string(arguments), installer.EarlierBundle+"\n") {
		t.Errorf("the installer did not verify against %s, the name an earlier release published its signature under:\n%s", installer.EarlierBundle, arguments)
	}
}
