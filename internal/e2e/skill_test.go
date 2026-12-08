package e2e_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	designskill "github.com/socrates-tools/socrates/design/skill"
	implementskill "github.com/socrates-tools/socrates/implement/skill"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/internal/testing/source"
	"github.com/socrates-tools/socrates/review/skill"
)

func allSkills() []skillkit.Skill {
	return slices.Concat(skill.All(), designskill.All(), implementskill.All())
}

func committedSkill(t *testing.T, session *harness.Session) string {
	t.Helper()
	return session.File(filepath.Join(skillkit.ClaudeCode.SkillsDirectoryUnder(source.Root(t)), skill.Name, skillkit.FileName))
}

func userLevelPath(t *testing.T, session *harness.Session) string {
	t.Helper()

	home := session.UserHome
	if home == "" {
		t.Fatal("the harness left no home directory, so this test would write into the person's own")
	}
	return filepath.Join(skillkit.ClaudeCode.SkillsDirectoryUnder(home), skill.Name, skillkit.FileName)
}

func TestInstallingNamesThePath(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	path := userLevelPath(t, session)

	printed, failures, code := session.Socrates("skill")
	if code != 0 {
		t.Fatalf("socrates review skill exited %d: %s\n%s", code, failures, printed)
	}
	if !strings.Contains(printed, path) {
		t.Errorf("socrates review skill does not say where it wrote, and %s is where it did:\n%s", path, printed)
	}
	if written := session.File(path); written != committedSkill(t, session) {
		t.Errorf("what was installed at user level is not the skill this repository ships:\n%s", written)
	}
}
