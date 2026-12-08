package command_test

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/design/skill"
	"github.com/socrates-tools/socrates/internal/dispatcher"
	"github.com/socrates-tools/socrates/internal/exit"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/internal/testing/inprocess"
	"github.com/socrates-tools/socrates/internal/testing/source"
)

func design(t *testing.T, arguments ...string) inprocess.Result {
	t.Helper()
	return inprocess.Run(t, dispatcher.NewRootCommand, append([]string{"design"}, arguments...)...)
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
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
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

func TestTheDesignNamespaceTypedBarePrintsHelpAndStartsNothing(t *testing.T) {
	place := inprocess.Here(t)
	before := place.Repository.Status()

	result := design(t)
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates design exited %d: %s", result.Code, result.Failures)
	}
	if !strings.Contains(result.Out, "Available Commands:") {
		t.Errorf("socrates design printed no help:\n%s", result.Out)
	}
	if after := place.Repository.Status(); after != before {
		t.Errorf("typing the design namespace bare changed the repository:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if entries, err := os.ReadDir(place.Root); err != nil || len(entries) != 0 {
		t.Errorf("typing the design namespace bare wrote %v under the root", entries)
	}
}

func TestBothDesignSkillsAreInstalled(t *testing.T) {
	root := source.Root(t)
	committed := func(one skillkit.Skill) string {
		return contentsOf(t, filepath.Join(one.Host.SkillsDirectoryUnder(root), one.Name, skillkit.FileName))
	}
	inprocess.Here(t)

	result := design(t, "skill")
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates design skill exited %d: %s\n%s", result.Code, result.Failures, result.Out)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("locating the home: %v", err)
	}
	for _, one := range skill.All() {
		path := filepath.Join(one.Host.SkillsDirectoryUnder(home), one.Name, skillkit.FileName)

		if !strings.Contains(result.Out, path) {
			t.Errorf("socrates design skill does not say it wrote %s:\n%s", path, result.Out)
		}
		if written := contentsOf(t, path); written != one.Rendered() {
			t.Errorf("what was installed at %s is not what the skill's source generates", path)
		}
		if committed(one) != one.Rendered() {
			t.Errorf("the committed copy of %s is not what its source generates: run make skill", one.Name)
		}
	}
	if len(skill.All()) < 2 {
		t.Fatal("design states one skill, and a spec is cut into tickets by a second one")
	}
}

func TestInstallingDesignNamesThePath(t *testing.T) {
	committed := contentsOf(t, filepath.Join(skillkit.ClaudeCode.SkillsDirectoryUnder(source.Root(t)), skill.Name, skillkit.FileName))
	inprocess.Here(t)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("locating the home: %v", err)
	}
	path := filepath.Join(skillkit.ClaudeCode.SkillsDirectoryUnder(home), skill.Name, skillkit.FileName)

	result := design(t, "skill")
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates design skill exited %d: %s\n%s", result.Code, result.Failures, result.Out)
	}
	if !strings.Contains(result.Out, path) {
		t.Errorf("socrates design skill does not say where it wrote, and %s is where it did:\n%s", path, result.Out)
	}
	if written := contentsOf(t, path); written != committed {
		t.Errorf("what was installed at user level is not the skill this repository ships:\n%s", written)
	}
}

func TestInstallingDesignWritesNothingInTheRepository(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Write("internal/added.go", "package internal\n")

	before := place.Repository.Status()
	tracked := workingTree(t, place.Repository.Root)

	result := design(t, "skill")
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates design skill exited %d: %s", result.Code, result.Failures)
	}

	if after := place.Repository.Status(); after != before {
		t.Errorf("git status changed:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if after := workingTree(t, place.Repository.Root); !maps.Equal(after, tracked) {
		t.Errorf("the working tree changed:\nbefore: %v\nafter: %v", tracked, after)
	}
	if strings.Contains(result.Out, place.Repository.Root) {
		t.Errorf("socrates design skill wrote inside the repository:\n%s", result.Out)
	}
}

func TestAHostWithADirectoryWritesThatHostsRenderingThereAndNothingElse(t *testing.T) {
	inprocess.Here(t)
	directory := t.TempDir()

	result := design(t, "skill", "--host", skillkit.Codex.Flag, "--to", directory)
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates design skill --host codex --to exited %d: %s\n%s", result.Code, result.Failures, result.Out)
	}

	written := map[string]string{}
	err := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, relErr := filepath.Rel(directory, path)
		if relErr != nil {
			return relErr
		}
		written[filepath.ToSlash(relative)] = contentsOf(t, path)
		return nil
	})
	if err != nil {
		t.Fatalf("reading what was written under %s: %v", directory, err)
	}

	for _, one := range skill.All() {
		if one.Host != skillkit.Codex {
			continue
		}
		if written[filepath.ToSlash(filepath.Join(one.Name, skillkit.FileName))] != one.Rendered() {
			t.Errorf("--host codex --to did not write Codex's rendering of %s", one.Name)
		}
		if written[filepath.ToSlash(filepath.Join(one.Name, skillkit.Codex.PolicyFile))] != skillkit.PolicyDocument {
			t.Errorf("--host codex --to did not write the policy beside %s", one.Name)
		}
	}
	if len(written) != 8 {
		t.Errorf("--host codex --to wrote %v, want four skills and a policy beside each", slices.Sorted(maps.Keys(written)))
	}

	home, homeErr := os.UserHomeDir()
	if homeErr != nil {
		t.Fatalf("locating the home: %v", homeErr)
	}
	if entries, err := os.ReadDir(filepath.Join(home, filepath.Dir(skillkit.Codex.SkillsDirectory))); err == nil && len(entries) != 0 {
		t.Errorf("--host codex --to wrote %v under the home", entries)
	}
}

func TestInstallingDesignTwice(t *testing.T) {
	committed := contentsOf(t, filepath.Join(skillkit.ClaudeCode.SkillsDirectoryUnder(source.Root(t)), skill.Name, skillkit.FileName))
	inprocess.Here(t)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("locating the home: %v", err)
	}
	path := filepath.Join(skillkit.ClaudeCode.SkillsDirectoryUnder(home), skill.Name, skillkit.FileName)

	first := design(t, "skill")
	if first.Code != exit.NothingAsked {
		t.Fatalf("socrates design skill exited %d: %s", first.Code, first.Failures)
	}

	second := design(t, "skill")
	if second.Code != exit.NothingAsked {
		t.Fatalf("socrates design skill run a second time exited %d: %s", second.Code, second.Failures)
	}
	if second.Out != first.Out {
		t.Errorf("the second installation says something else:\nfirst:\n%s\nsecond:\n%s", first.Out, second.Out)
	}
	if written := contentsOf(t, path); written != committed {
		t.Errorf("installing twice left something other than the skill at %s:\n%s", path, written)
	}
}
