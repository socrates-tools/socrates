package command_test

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/implement/skill"
	"github.com/socrates-tools/socrates/internal/exit"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/internal/testing/inprocess"
	"github.com/socrates-tools/socrates/internal/testing/source"
)

func filesUnder(t *testing.T, root string) map[string]string {
	t.Helper()

	found := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		found[filepath.ToSlash(relative)] = contentsOf(t, path)
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("reading what was written under %s: %v", root, err)
	}
	return found
}

func userHome(t *testing.T) string {
	t.Helper()

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("locating the home: %v", err)
	}
	return home
}

func TestImplementSkillWritesTheDefinitionUnderTheDefaultDirectoryAtTheDefaults(t *testing.T) {
	inprocess.Here(t)

	result := implement(t, "skill")
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates implement skill exited %d: %s", result.Code, result.Failures)
	}

	path := filepath.Join(skillkit.ClaudeCode.AgentsDirectoryUnder(userHome(t)), skill.AgentFileName())
	if !strings.Contains(result.Out, path) {
		t.Errorf("socrates implement skill does not say where it wrote, and %s is where it did:\n%s", path, result.Out)
	}
	if written := contentsOf(t, path); written != skill.DefaultDefinition() {
		t.Errorf("what was installed is not the definition at the defaults:\n%s", written)
	}
}

func TestImplementSkillWritesTheAdvisorBesideTheImplementerOnEachHostWithTheAdvisorSettingsInForce(t *testing.T) {
	place := inprocess.Here(t)
	stateConfiguration(t, place, "roles:\n  advisor:\n    model: opus\n    effort: max\n    codex:\n      model: gpt-5.5\n      effort: low\n")
	claudes, codexes := t.TempDir(), t.TempDir()

	for host, directory := range map[skillkit.Host]string{skillkit.ClaudeCode: claudes, skillkit.Codex: codexes} {
		result := implement(t, "skill", "--host", host.Flag, "--agents-to", directory)
		if result.Code != exit.NothingAsked {
			t.Fatalf("socrates implement skill --host %s exited %d: %s", host.Flag, result.Code, result.Failures)
		}
		for _, name := range []string{skill.AdvisorFileNameFor(host), skill.AgentFileNameFor(host)} {
			if !strings.Contains(result.Out, filepath.Join(directory, name)) {
				t.Errorf("socrates implement skill --host %s does not say it wrote %s:\n%s", host.Flag, name, result.Out)
			}
		}
	}

	advisor := contentsOf(t, filepath.Join(claudes, skill.AdvisorFileName()))
	for _, want := range []string{"model: opus\n", "effort: max\n", "background: true\n", "tools: Read, Grep, Glob, Bash, Write\n"} {
		if !strings.Contains(advisor, want) {
			t.Errorf("the advisor's definition does not state %q:\n%s", want, advisor)
		}
	}
	if implementer := contentsOf(t, filepath.Join(claudes, skill.AgentFileName())); implementer != skill.DefaultDefinition() {
		t.Errorf("an advisor setting changed the implementer's definition:\n%s", implementer)
	}
	role := contentsOf(t, filepath.Join(codexes, skill.AdvisorCodexRoleFileName()))
	for _, want := range []string{"model = \"gpt-5.5\"\n", "model_reasoning_effort = \"low\"\n"} {
		if !strings.Contains(role, want) {
			t.Errorf("the advisor's role does not state %q:\n%s", want, role)
		}
	}
	if implementer := contentsOf(t, filepath.Join(codexes, skill.CodexRoleFileName())); implementer != skill.DefaultCodexRole() {
		t.Errorf("an advisor setting changed the implementer's role:\n%s", implementer)
	}
}

func TestTheOverseerSkillIsInstalledAndTheCommittedCopyIsWhatItsSourceGenerates(t *testing.T) {
	committed := contentsOf(t, filepath.Join(skillkit.ClaudeCode.SkillsDirectoryUnder(source.Root(t)), skill.Name, skillkit.FileName))
	inprocess.Here(t)

	result := implement(t, "skill")
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates implement skill exited %d: %s\n%s", result.Code, result.Failures, result.Out)
	}

	path := filepath.Join(skillkit.ClaudeCode.SkillsDirectoryUnder(userHome(t)), skill.Name, skillkit.FileName)
	if !strings.Contains(result.Out, path) {
		t.Errorf("socrates implement skill does not say it wrote %s:\n%s", path, result.Out)
	}
	if written := contentsOf(t, path); written != skill.Document(skillkit.ClaudeCode) {
		t.Errorf("what was installed at %s is not what the skill's source generates", path)
	}
	if committed != skill.Document(skillkit.ClaudeCode) {
		t.Errorf("the committed copy of %s is not what its source generates: run make skill", skill.Name)
	}
}

func TestTheOverseerSkillIsInstalledBesideTheDefinitionUnderTheDirectoriesNamed(t *testing.T) {
	inprocess.Here(t)
	skills, agents := t.TempDir(), t.TempDir()

	result := implement(t, "skill", "--host", skillkit.ClaudeCode.Flag, "--to", skills, "--agents-to", agents)
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates implement skill exited %d: %s\n%s", result.Code, result.Failures, result.Out)
	}

	if written := contentsOf(t, filepath.Join(skills, skill.Name, skillkit.FileName)); written != skill.Document(skillkit.ClaudeCode) {
		t.Error("what was installed under --to is not what the skill's source generates")
	}
	if _, err := os.Stat(filepath.Join(agents, skill.AgentFileName())); err != nil {
		t.Errorf("the agent definition is not beside the skill under --agents-to: %v", err)
	}
}

func TestACodexHostWithAnAgentsDirectoryWritesTheRoleAndTheAdvisorsRoleThereAndNothingElse(t *testing.T) {
	inprocess.Here(t)
	agents := filepath.Join(t.TempDir(), "agents")

	result := implement(t, "skill", "--host", skillkit.Codex.Flag, "--agents-to", agents)
	if result.Code != exit.NothingAsked {
		t.Fatalf("socrates implement skill --host codex --agents-to exited %d: %s\n%s", result.Code, result.Failures, result.Out)
	}

	role := filepath.Join(agents, skill.CodexRoleFileName())
	if written := contentsOf(t, role); written != skill.DefaultCodexRole() {
		t.Errorf("what was installed at %s is not what the role's source generates", role)
	}
	if !strings.Contains(result.Out, role) {
		t.Errorf("socrates implement skill does not say it wrote %s:\n%s", role, result.Out)
	}
	advisor := filepath.Join(agents, skill.AdvisorCodexRoleFileName())
	if written := contentsOf(t, advisor); written != skill.DefaultAdvisorCodexRole() {
		t.Errorf("what was installed at %s is not what the advisor role's source generates", advisor)
	}
	if written := filesUnder(t, agents); len(written) != 2 {
		t.Errorf("--host codex --agents-to wrote %v, want the implementer's role and the advisor's alone", slices.Sorted(maps.Keys(written)))
	}
	claudes := filepath.Join(skillkit.ClaudeCode.AgentsDirectoryUnder(userHome(t)), skill.AgentFileName())
	if _, err := os.Stat(claudes); err == nil {
		t.Error("--host codex wrote Claude Code's agent definition")
	}
}
