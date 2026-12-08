package e2e_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/exit"
	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/review/config"
)

var everySettingReported = []string{
	"reviewer_cli",
	"roles.reviewer.model",
	"roles.reviewer.effort",
	"diff_ceiling",
	"guidance_ceiling",
	"agent_deadline",
	"log_ceiling",
	"run_retention",
}

func TestWithNoConfigurationFileEverySettingReportsItsDefault(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)

	printed, failures, code := session.Socrates("config")
	if code != exit.NothingAsked {
		t.Fatalf("socrates review config with no configuration file exited %d: %s", code, failures)
	}

	reported := settingsIn(t, printed)
	for _, key := range everySettingReported {
		setting, present := reported[key]
		if !present {
			t.Errorf("socrates review config reports nothing for %s:\n%s", key, printed)
			continue
		}
		if setting.Source != config.Default {
			t.Errorf("%s reads as %s with no configuration file at all", key, setting.Source)
		}
	}
	if _, err := os.Stat(configurationPath(t, session)); !os.IsNotExist(err) {
		t.Errorf("socrates review config created %s", configurationPath(t, session))
	}
}

func stateConfiguration(t *testing.T, session *harness.Session, content string) {
	t.Helper()

	path := configurationPath(t, session)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating the configuration directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
}

func settingsIn(t *testing.T, printed string) map[string]config.Setting {
	t.Helper()

	reported := map[string]config.Setting{}
	for line := range strings.SplitSeq(printed, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		source := config.Source(fields[len(fields)-1])
		if source != config.Set && source != config.Default {
			continue
		}
		reported[fields[0]] = config.Setting{Key: fields[0], Value: strings.Join(fields[1:len(fields)-1], " "), Source: source}
	}
	if len(reported) == 0 {
		t.Fatalf("socrates review config reported no setting at all:\n%s", printed)
	}
	return reported
}
