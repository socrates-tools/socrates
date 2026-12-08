package e2e_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/testing/source"
)

const (
	saysUncommitted = "uncommitted changes"
	aReleaseTag     = "v9.9.9"
)

func TestTheBuildSaysWhichCommitItCameFrom(t *testing.T) {
	t.Parallel()
	root := requireMake(t)

	commit := gitSaid(t, root, "rev-parse", "--short=7", "HEAD")
	uncommitted := gitSaid(t, root, "status", "--porcelain") != ""

	printed := versionOf(t, made(t, root))
	if !strings.Contains(printed, commit) {
		t.Errorf("socrates version says %q, which does not name the commit %s it was built from", printed, commit)
	}
	if said := strings.Contains(printed, saysUncommitted); said != uncommitted {
		t.Errorf("socrates version says the tree held uncommitted changes: %t, want %t: %q", said, uncommitted, printed)
	}
	if strings.Count(printed, "\n") != 0 {
		t.Errorf("socrates version printed more than one line:\n%s", printed)
	}
}

func TestATaggedBuildReportsItsVersion(t *testing.T) {
	t.Parallel()
	root := requireMake(t)
	tagged := aCopyOfTheSource(t, root)
	gitSaid(t, tagged, "tag", aReleaseTag)

	printed := versionOf(t, made(t, tagged))
	if !strings.Contains(printed, aReleaseTag) {
		t.Errorf("a binary built from a commit tagged %s reports %q, which names no release", aReleaseTag, printed)
	}
	if commit := gitSaid(t, tagged, "rev-parse", "--short=7", "HEAD"); !strings.Contains(printed, commit) {
		t.Errorf("a binary built from a tagged commit stopped naming the commit %s: %q", commit, printed)
	}
	if strings.Contains(printed, saysUncommitted) {
		t.Errorf("a binary built from a clean tagged tree says the tree held uncommitted changes: %q", printed)
	}
}

func requireMake(t *testing.T) string {
	t.Helper()

	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make is not on PATH, and the stamp is the Makefile's")
	}
	return source.Root(t)
}

func made(t *testing.T, root string, overrides ...string) string {
	t.Helper()

	binary := filepath.Join(t.TempDir(), "socrates")
	arguments := append([]string{"build", "BINARY=" + binary}, overrides...)

	command := exec.Command("make", arguments...)
	command.Dir = root
	command.Env = append(os.Environ(), source.Toolchain()...)

	var failures bytes.Buffer
	command.Stderr = &failures
	if err := command.Run(); err != nil {
		t.Fatalf("make %s: %v: %s", strings.Join(arguments, " "), err, failures.String())
	}
	return binary
}

func versionOf(t *testing.T, binary string) string {
	t.Helper()

	command := exec.Command(binary, "version")
	command.Dir = t.TempDir()

	var out, failures bytes.Buffer
	command.Stdout = &out
	command.Stderr = &failures
	if err := command.Run(); err != nil {
		t.Fatalf("%s version: %v: %s", binary, err, failures.String())
	}
	return strings.TrimSpace(out.String())
}

func gitSaid(t *testing.T, root string, arguments ...string) string {
	t.Helper()

	command := exec.Command("git", arguments...)
	command.Dir = root

	var out, failures bytes.Buffer
	command.Stdout = &out
	command.Stderr = &failures
	if err := command.Run(); err != nil {
		t.Fatalf("git %s in %s: %v: %s", strings.Join(arguments, " "), root, err, failures.String())
	}
	return strings.TrimSpace(out.String())
}

func aCopyOfTheSource(t *testing.T, root string) string {
	t.Helper()

	directory := t.TempDir()
	listed := gitSaid(t, root, "ls-files", "-z", "--cached", "--others", "--exclude-standard")

	copied := 0
	for relative := range strings.SplitSeq(listed, "\x00") {
		if relative == "" {
			continue
		}

		from := filepath.Join(root, filepath.FromSlash(relative))
		held, err := os.ReadFile(from)
		if err != nil {
			continue
		}
		mode, err := os.Stat(from)
		if err != nil {
			t.Fatalf("reading the mode of %s: %v", relative, err)
		}

		to := filepath.Join(directory, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			t.Fatalf("making room for %s: %v", relative, err)
		}
		if err := os.WriteFile(to, held, mode.Mode().Perm()); err != nil {
			t.Fatalf("writing %s: %v", relative, err)
		}
		copied++
	}
	if copied == 0 {
		t.Fatalf("nothing was copied out of %s, so what is built there is not this source", root)
	}

	gitSaid(t, directory, "-c", "init.defaultBranch=main", "init", "--quiet")
	gitSaid(t, directory, "add", "--all")
	gitSaid(t, directory, "-c", "user.name=A Person", "-c", "user.email=person@example.com", "commit", "--quiet", "-m", "the committed tree")
	return directory
}
