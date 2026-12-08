package e2e_test

import (
	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/socrates-tools/socrates/implement/config"
	"github.com/socrates-tools/socrates/implement/skill"
	"github.com/socrates-tools/socrates/internal/exit"
	"github.com/socrates-tools/socrates/internal/testing/harness"
)

func implementConfigurationPath(session *harness.Session) string {
	return filepath.Join(session.Root, "implement", "config.yaml")
}

func stateImplementConfiguration(t *testing.T, session *harness.Session, content string) {
	t.Helper()

	path := implementConfigurationPath(session)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating the configuration directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
}

func implementSettingsIn(t *testing.T, printed string) map[string][2]string {
	t.Helper()

	reported := map[string][2]string{}
	for line := range strings.SplitSeq(printed, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] != "default_branch" {
			fields = []string{fields[0], "", fields[1]}
		}
		if len(fields) != 3 {
			continue
		}
		reported[fields[0]] = [2]string{fields[1], fields[2]}
	}
	return reported
}

func TestImplementConfigWithNoFileReportsEverySettingAtItsDefault(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)

	printed, failures, code := session.Top("implement", "config")
	if code != exit.NothingAsked {
		t.Fatalf("socrates implement config with no file exited %d: %s", code, failures)
	}

	want := map[string][2]string{
		"concurrency":              {"4", string(config.Default)},
		"roles.implementer.model":  {"sonnet", string(config.Default)},
		"roles.implementer.effort": {"medium", string(config.Default)},

		"roles.implementer.codex.model":  {"", string(config.Default)},
		"roles.implementer.codex.effort": {"medium", string(config.Default)},

		"roles.advisor.model":        {"fable", string(config.Default)},
		"roles.advisor.effort":       {"medium", string(config.Default)},
		"roles.advisor.codex.model":  {"gpt-6.2-astra", string(config.Default)},
		"roles.advisor.codex.effort": {"medium", string(config.Default)},
	}
	if diff := cmp.Diff(want, implementSettingsIn(t, printed)); diff != "" {
		t.Errorf("what socrates implement config reports differs (-want +got):\n%s", diff)
	}
	if first := firstLine(printed); first != implementConfigurationPath(session) {
		t.Errorf("socrates implement config names %q, and the file under the stated home is %s", first, implementConfigurationPath(session))
	}
	if _, err := os.Stat(implementConfigurationPath(session)); !os.IsNotExist(err) {
		t.Errorf("socrates implement config created %s", implementConfigurationPath(session))
	}
}

func defaultBranchReported(t *testing.T, printed string) (string, bool) {
	t.Helper()

	for line := range strings.SplitSeq(printed, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == "default_branch" {
			return strings.Join(fields[1:len(fields)-1], " "), true
		}
	}
	return "", false
}

func TestImplementDefaultBranchSavesTheBranchForTheRepositoryAndConfigReportsItThere(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	session.Repository.Git("branch", "dev")

	printed, failures, code := session.Top("implement", "default-branch", "dev")
	if code != exit.NothingAsked {
		t.Fatalf("socrates implement default-branch dev exited %d: %s", code, failures)
	}
	if !strings.Contains(printed, session.Repository.Root) {
		t.Errorf("the confirmation does not name the repository: %q", printed)
	}

	written := session.File(implementConfigurationPath(session))
	if want := "default_branches:\n  " + session.Repository.Root + ": dev\n"; written != want {
		t.Errorf("the file holds:\n%s\nwant:\n%s", written, want)
	}

	reported, failures, code := session.Top("implement", "config")
	if code != exit.NothingAsked {
		t.Fatalf("socrates implement config exited %d: %s", code, failures)
	}
	if branch, present := defaultBranchReported(t, reported); !present || branch != "dev" {
		t.Errorf("config reports default_branch %q (present %v):\n%s", branch, present, reported)
	}
	if !strings.HasSuffix(strings.TrimSpace(lastLine(reported)), "set") {
		t.Errorf("the default branch is not reported as set:\n%s", reported)
	}
}

func lastLine(printed string) string {
	lines := strings.Split(strings.TrimSpace(printed), "\n")
	return lines[len(lines)-1]
}

func TestImplementSkillWritesTheSettingsInForceUnderAgentsToAndRecordsTheLastPlace(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	stateImplementConfiguration(t, session, "roles:\n  implementer:\n    model: opus\n    effort: max\n")
	first, second := t.TempDir(), t.TempDir()

	for _, directory := range []string{first, second} {
		if _, failures, code := session.Top("implement", "skill", "--host", skillkit.ClaudeCode.Flag, "--agents-to", directory); code != exit.NothingAsked {
			t.Fatalf("socrates implement skill --host claude --agents-to %s exited %d: %s", directory, code, failures)
		}
	}

	written := session.File(filepath.Join(second, skill.AgentFileName()))
	for _, want := range []string{"model: opus\n", "effort: max\n"} {
		if !strings.Contains(written, want) {
			t.Errorf("the definition does not state %q:\n%s", want, written)
		}
	}
	record := session.File(filepath.Join(session.Root, "implement", skill.RecordFile))
	if !strings.Contains(record, second) || strings.Contains(record, first) {
		t.Errorf("the record does not name only the last directory %s:\n%s", second, record)
	}
	if strings.Contains(session.File(implementConfigurationPath(session)), second) {
		t.Error("the configuration file names where the definition was installed")
	}
}
