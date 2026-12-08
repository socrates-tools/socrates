package command_test

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/exit"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/internal/testing/inprocess"
	"github.com/socrates-tools/socrates/internal/testing/source"
	"github.com/socrates-tools/socrates/review/skill"
)

func committedSkill(t *testing.T) string {
	t.Helper()

	path := filepath.Join(skillkit.ClaudeCode.SkillsDirectoryUnder(source.Root(t)), skill.Name, skillkit.FileName)
	held, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(held)
}

func userLevelPath(t *testing.T) string {
	t.Helper()

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("locating the home: %v", err)
	}
	return filepath.Join(skillkit.ClaudeCode.SkillsDirectoryUnder(home), skill.Name, skillkit.FileName)
}

func contentsOf(t *testing.T, path string) string {
	t.Helper()

	held, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(held)
}

func workingTree(t *testing.T, root string) map[string]string {
	t.Helper()

	found := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}

		relative, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		found[relative] = string(content)
		return nil
	})
	if err != nil {
		t.Fatalf("reading the working tree at %s: %v", root, err)
	}
	return found
}

func TestInstallingElsewhere(t *testing.T) {
	committed := committedSkill(t)
	inprocess.Here(t)
	target := t.TempDir()

	result := review(t, "skill", "--host", skillkit.ClaudeCode.Flag, "--to", target)
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates review skill --host claude --to exited %d: %s", result.Code, result.Failures)
	}

	elsewhere := filepath.Join(target, skill.Name, skillkit.FileName)
	if !strings.Contains(result.Out, elsewhere) {
		t.Errorf("socrates review skill --to does not say it wrote to %s:\n%s", elsewhere, result.Out)
	}
	if written := contentsOf(t, elsewhere); written != committed {
		t.Errorf("what was written to the named directory is not the skill:\n%s", written)
	}
	if _, err := os.Stat(userLevelPath(t)); !os.IsNotExist(err) {
		t.Errorf("socrates review skill --to also wrote %s", userLevelPath(t))
	}
}

func TestInstallingTheSkillWritesNothingInTheRepository(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Write("internal/added.go", "package internal\n")

	before := place.Repository.Status()
	tracked := workingTree(t, place.Repository.Root)

	result := review(t, "skill")
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates review skill exited %d: %s", result.Code, result.Failures)
	}

	if after := place.Repository.Status(); after != before {
		t.Errorf("git status changed:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if after := workingTree(t, place.Repository.Root); !maps.Equal(after, tracked) {
		t.Errorf("the working tree changed:\nbefore: %v\nafter: %v", tracked, after)
	}
	if strings.Contains(result.Out, place.Repository.Root) {
		t.Errorf("socrates review skill wrote inside the repository under review:\n%s", result.Out)
	}
}

func TestADirectoryThatCannotBeWritten(t *testing.T) {
	inprocess.Here(t)

	sealed := filepath.Join(t.TempDir(), "skills")
	if err := os.Mkdir(sealed, 0o500); err != nil {
		t.Fatalf("creating a directory nothing can write in: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(sealed, 0o700) })

	result := review(t, "skill", "--host", skillkit.ClaudeCode.Flag, "--to", sealed)
	if result.Code != exit.Unusable {
		t.Fatalf("socrates review skill --host claude --to a directory it cannot write exited %d, want 3: %s\n%s", result.Code, result.Failures, result.Out)
	}
	if !strings.Contains(result.Failures, sealed) {
		t.Errorf("the refusal does not name the directory: %s", result.Failures)
	}
	if !strings.Contains(result.Failures, "permission") {
		t.Errorf("the refusal does not say why the write did not happen: %s", result.Failures)
	}
	if entries, err := os.ReadDir(sealed); err != nil || len(entries) != 0 {
		t.Errorf("the refusal left %d entries in %s: %v", len(entries), sealed, err)
	}
}

func TestRegeneratingIsOneCommand(t *testing.T) {
	committed := committedSkill(t)
	inprocess.Here(t)
	target := t.TempDir()

	result := review(t, "skill", "--host", skillkit.ClaudeCode.Flag, "--to", target)
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates review skill --host claude --to exited %d: %s\n%s", result.Code, result.Failures, result.Out)
	}

	if contentsOf(t, filepath.Join(target, skill.Name, skillkit.FileName)) != committed {
		t.Error("the command the regeneration target runs does not reproduce the committed copy: run make skill")
	}
}

func TestBothSkillsAreInstalled(t *testing.T) {
	inprocess.Here(t)

	result := review(t, "skill")
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates review skill exited %d: %s\n%s", result.Code, result.Failures, result.Out)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("locating the home: %v", err)
	}
	for _, one := range skill.All() {
		path := filepath.Join(one.Host.SkillsDirectoryUnder(home), one.Name, skillkit.FileName)

		if !strings.Contains(result.Out, path) {
			t.Errorf("socrates review skill does not say it wrote %s:\n%s", path, result.Out)
		}
		if written := contentsOf(t, path); written != one.Rendered() {
			t.Errorf("what was installed at %s is not what the skill's source generates", path)
		}
	}
	if len(skill.All()) < 2 {
		t.Fatal("this repository states one skill, and a session reviewing somebody else's change reads a second one")
	}
}

func TestInputRedirectedFromAFileStillRefuses(t *testing.T) {
	inprocess.Here(t)

	result := reviewReading(t, "q\n", "configure")
	if result.Code != exit.Unusable {
		t.Fatalf("socrates review configure with input redirected exited %d, want %d", result.Code, exit.Unusable)
	}
	if !strings.Contains(result.Failures, "socrates review config") {
		t.Errorf("the refusal does not name the command that reads settings without a terminal: %s", result.Failures)
	}
}

func TestInstallingTwice(t *testing.T) {
	committed := committedSkill(t)
	inprocess.Here(t)

	first := review(t, "skill")
	if first.Code != exit.NothingAsked {
		t.Fatalf("socrates review skill exited %d: %s", first.Code, first.Failures)
	}

	second := review(t, "skill")
	if second.Code != exit.NothingAsked {
		t.Fatalf("socrates review skill run a second time exited %d: %s", second.Code, second.Failures)
	}
	if second.Out != first.Out {
		t.Errorf("the second installation says something else:\nfirst:\n%s\nsecond:\n%s", first.Out, second.Out)
	}
	if written := contentsOf(t, userLevelPath(t)); written != committed {
		t.Errorf("installing twice left something other than the skill at %s:\n%s", userLevelPath(t), written)
	}
}
