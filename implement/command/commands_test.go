package command_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/dispatcher"
	"github.com/socrates-tools/socrates/internal/exit"
	"github.com/socrates-tools/socrates/internal/testing/inprocess"
)

func implement(t *testing.T, arguments ...string) inprocess.Result {
	t.Helper()
	return inprocess.Run(t, dispatcher.NewRootCommand, append([]string{"implement"}, arguments...)...)
}

func implementReading(t *testing.T, input string, arguments ...string) inprocess.Result {
	t.Helper()
	return inprocess.Reading(t, dispatcher.NewRootCommand, input, append([]string{"implement"}, arguments...)...)
}

func configurationPath(place *inprocess.Place) string {
	return filepath.Join(place.Root, "implement", "config.yaml")
}

func stateConfiguration(t *testing.T, place *inprocess.Place, content string) {
	t.Helper()

	path := configurationPath(place)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating the configuration directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
}

func contentsOf(t *testing.T, path string) string {
	t.Helper()

	held, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(held)
}

func defaultBranchReported(printed string) (string, bool) {
	for line := range strings.SplitSeq(printed, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == "default_branch" {
			return strings.Join(fields[1:len(fields)-1], " "), true
		}
	}
	return "", false
}

func TestTheTopLevelHelpListsImplementAndImplementHelpListsWhatItHolds(t *testing.T) {
	inprocess.Here(t)

	top := inprocess.Run(t, dispatcher.NewRootCommand, "--help")
	if top.Code != exit.NothingAsked || !strings.Contains(top.Out, "implement") {
		t.Errorf("socrates --help exited %d and reads %q%s, without listing implement", top.Code, top.Out, top.Failures)
	}

	own := implement(t, "--help")
	if own.Code != exit.NothingAsked || !strings.Contains(own.Out, "\n  config ") {
		t.Errorf("socrates implement --help exited %d and reads %q%s, without listing config", own.Code, own.Out, own.Failures)
	}
}

func TestImplementConfigRefusesAValueOutOfRangeAndAFieldItDoesNotHaveNamingTheFile(t *testing.T) {
	for name, content := range map[string]string{
		"a concurrency of zero":           "concurrency: 0\n",
		"an unknown effort":               "roles:\n  implementer:\n    effort: extreme\n",
		"an unknown Codex effort":         "roles:\n  implementer:\n    codex:\n      effort: extreme\n",
		"an unknown advisor effort":       "roles:\n  advisor:\n    effort: extreme\n",
		"an unknown advisor Codex effort": "roles:\n  advisor:\n    codex:\n      effort: extreme\n",
		"an unknown field":                "parallelism: 3\n",
	} {
		t.Run(name, func(t *testing.T) {
			place := inprocess.Here(t)
			stateConfiguration(t, place, content)

			result := implement(t, "config")
			if result.Code != exit.Unusable {
				t.Fatalf("socrates implement config with %s exited %d, want %d", name, result.Code, exit.Unusable)
			}
			if !strings.Contains(result.Failures, configurationPath(place)) {
				t.Errorf("the refusal does not name the file: %s", result.Failures)
			}
			if result.Out != "" {
				t.Errorf("socrates implement config reported settings while the file is refused:\n%s", result.Out)
			}
		})
	}
}

func TestImplementDefaultBranchRefusesABranchTheRepositoryDoesNotHoldAndLeavesTheFileAlone(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Git("tag", "release")
	held := "# mine\nconcurrency: 2\n"
	stateConfiguration(t, place, held)

	for _, branch := range []string{"nowhere", "release", "origin/dev"} {
		result := implement(t, "default-branch", branch)
		if result.Code != exit.Unusable {
			t.Errorf("saving %q exited %d, want %d", branch, result.Code, exit.Unusable)
		}
		if !strings.Contains(result.Failures, branch) || !strings.Contains(result.Failures, "local or remote-tracking") {
			t.Errorf("the refusal of %q does not say what a repository holds: %s", branch, result.Failures)
		}
		if now := contentsOf(t, configurationPath(place)); now != held {
			t.Errorf("a refused save touched the file:\n%s", now)
		}
	}
}

func TestInABareRepositoryDefaultBranchIsRefusedNamingTheMainWorktreeItLacks(t *testing.T) {
	place := inprocess.Here(t)
	bare := filepath.Join(t.TempDir(), "bare.git")
	place.Repository.Git("clone", "--quiet", "--bare", place.Repository.Root, bare)
	t.Chdir(bare)

	result := implement(t, "default-branch", "main")
	if result.Code != exit.Unusable || !strings.Contains(result.Failures, "main worktree") {
		t.Errorf("default-branch in a bare repository exited %d with %q", result.Code, result.Failures)
	}
}

func TestOutsideARepositoryDefaultBranchIsRefusedNamingWhatItNeedsAndConfigReportsNoDefaultBranch(t *testing.T) {
	place := inprocess.Outside(t)

	result := implement(t, "default-branch", "main")
	if result.Code != exit.Unusable {
		t.Errorf("default-branch outside a repository exited %d, want %d", result.Code, exit.Unusable)
	}
	if !strings.Contains(result.Failures, "inside a git repository") {
		t.Errorf("the refusal does not name what it needs: %s", result.Failures)
	}
	if _, err := os.Stat(configurationPath(place)); !os.IsNotExist(err) {
		t.Errorf("a refused save created the file")
	}

	reported := implement(t, "config")
	if reported.Code != exit.NothingAsked {
		t.Fatalf("config outside a repository exited %d: %s", reported.Code, reported.Failures)
	}
	if _, present := defaultBranchReported(reported.Out); present {
		t.Errorf("config outside a repository reports a default_branch:\n%s", reported.Out)
	}
}

func TestImplementConfigureTakesNoArguments(t *testing.T) {
	inprocess.Here(t)

	result := implement(t, "configure", "extra")
	if result.Code != exit.Unusable || !strings.Contains(result.Failures, "socrates implement configure") || !strings.Contains(result.Failures, "extra") {
		t.Errorf("an argument exited %d with %q", result.Code, result.Failures)
	}
}

func TestImplementConfigureWithNoTerminalRefusesNamingImplementConfigAndWritesNothing(t *testing.T) {
	place := inprocess.Here(t)

	result := implementReading(t, "q\n", "configure")
	if result.Code != exit.Unusable {
		t.Fatalf("socrates implement configure with no terminal exited %d, want %d:\n%s%s", result.Code, exit.Unusable, result.Out, result.Failures)
	}
	if !strings.Contains(result.Failures, "socrates implement config") {
		t.Errorf("the refusal does not name the command that reads settings without a terminal: %s", result.Failures)
	}
	if _, err := os.Stat(configurationPath(place)); !os.IsNotExist(err) {
		t.Errorf("a refused socrates implement configure created %s", configurationPath(place))
	}
}
