package skill_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/implement/config"
	"github.com/socrates-tools/socrates/implement/skill"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/internal/state"
	"github.com/socrates-tools/socrates/internal/testing/source"
)

func statedAdvisor(model, effort string) config.Config {
	return config.Config{Roles: config.Roles{Advisor: config.Role{Model: model, Effort: effort}}}
}

func statedCodexAdvisor(model, effort string) config.Config {
	return config.Config{Roles: config.Roles{Advisor: config.Role{Codex: config.CodexRole{Model: model, Effort: effort}}}}
}

func TestTheAdvisorFilesAreNamedForTheAdvisorBesideTheImplementers(t *testing.T) {
	if got, want := skill.AdvisorFileName(), "socrates-advisor.md"; got != want {
		t.Errorf("the definition file is %s, want %s", got, want)
	}
	if got, want := skill.AdvisorCodexRoleFileName(), "socrates-advisor.toml"; got != want {
		t.Errorf("the role file is %s, want %s", got, want)
	}
	if skill.AdvisorFileNameFor(skillkit.ClaudeCode) != skill.AdvisorFileName() || skill.AdvisorFileNameFor(skillkit.Codex) != skill.AdvisorCodexRoleFileName() {
		t.Error("the advisor's file for a host is not the one that host reads")
	}
}

func TestTheAdvisorDefinitionAtTheDefaultsCarriesWhatTheSpecStates(t *testing.T) {
	fields := frontMatterOf(t, skill.DefaultAdvisorDefinition())

	for key, want := range map[string]string{
		"name":       skill.AdvisorName,
		"model":      "fable",
		"effort":     "medium",
		"background": "true",
		"tools":      "Read, Grep, Glob, Bash, Write",
	} {
		if fields[key] != want {
			t.Errorf("the advisor's definition states %s %q, want %q", key, fields[key], want)
		}
	}
	if fields["description"] == "" {
		t.Error("the advisor's definition states no description, and Claude Code requires one")
	}
	if _, carries := fields["disable-model-invocation"]; carries {
		t.Error("the advisor's definition carries disable-model-invocation, which belongs to a skill")
	}
}

func TestTheAdvisorDefinitionHoldsNoToolThatEdits(t *testing.T) {
	tools := strings.Split(frontMatterOf(t, skill.DefaultAdvisorDefinition())["tools"], ", ")

	if slices.Contains(tools, "Edit") || slices.Contains(tools, "NotebookEdit") {
		t.Errorf("the advisor's definition lists %v, and the advisor reads the code and writes only the rulings log", tools)
	}
}

func TestTheAdvisorDefinitionFollowsTheAdvisorSettingsAndChangesNothingInTheImplementers(t *testing.T) {
	stated := statedAdvisor("opus", "max")

	fields := frontMatterOf(t, skill.AdvisorDefinitionFor(stated))
	if fields["model"] != "opus" || fields["effort"] != "max" {
		t.Errorf("the advisor's definition states model %q and effort %q, want opus and max", fields["model"], fields["effort"])
	}
	if skill.DefinitionFor(stated) != skill.DefinitionFor(config.Config{}) {
		t.Error("an advisor setting changed the implementer's definition")
	}
	if skill.CodexRoleFor(stated) != skill.CodexRoleFor(config.Config{}) {
		t.Error("an advisor setting changed the implementer's Codex role")
	}
}

func TestTheImplementerSettingsChangeNothingInTheAdvisorsFiles(t *testing.T) {
	stated := config.Config{Roles: config.Roles{Implementer: config.Role{Model: "opus", Effort: "max", Codex: config.CodexRole{Model: "gpt-5.5", Effort: "low"}}}}

	if skill.AdvisorDefinitionFor(stated) != skill.DefaultAdvisorDefinition() {
		t.Error("an implementer setting changed the advisor's definition")
	}
	if skill.AdvisorCodexRoleFor(stated) != skill.DefaultAdvisorCodexRole() {
		t.Error("an implementer setting changed the advisor's Codex role")
	}
}

func TestTheAdvisorsInstructionsStateWhatItReadsAndWritesAndWhomItAnswers(t *testing.T) {
	document := skill.DefaultAdvisorDefinition()

	for _, promise := range []string{
		"You advise one change",
		"you answer implementers, and only implementers, never the overseer",
		"word for word",
		"Read the change and the code, and read them only",
		"the spec, the tickets, the ADRs the spec names, the glossaries",
		"VISION.md as committed at HEAD where there is one",
		"the notes, the rulings log, the repository at the change's branch and the asking implementer's worktree",
		"Change nothing in the repository",
		"Write nothing but the rulings log",
		"<notes>/<slug>-rulings.md beside the notes, outside the repository",
		"names the ticket and the implementer that asked, the question, the ruling, the lines it rests on, a confidence, and whether it is a one-way door",
		"Where the person answers a question you referred, the overseer relays the answer to you, and you record it in the log as a ruling the person gave",
		"Where the overseer overturns a ruling, she relays the overturn to you, and you record it in the log beside the ruling it overturns",
	} {
		if !strings.Contains(document, promise) {
			t.Errorf("the advisor's instructions do not say %q", promise)
		}
	}
}

func TestTheAdvisorsInstructionsRouteQuestionsByTheirKind(t *testing.T) {
	document := skill.DefaultAdvisorDefinition()

	for _, promise := range []string{
		"Rule on a question with two readings of the ticket, the spec or the ADRs that change visible behaviour or touch what another ticket builds",
		"Rule on a name on a shared surface, such as a setting key, a glossary word or a flag",
		"Refer to the person a product decision the spec does not make and no ADR settles",
		"Refer to the person a one-way door the spec does not name",
		"say why it is the person's",
		"Rule on nothing that is local to the implementer's code and that any capable engineer would pick the same way, or that the repository's own standards already settle: say so, and the implementer decides",
		"Work the vision resists, and what coding cannot fix, such as a credential or a permission, are the overseer's to take to the person: say so and rule on nothing",
	} {
		if !strings.Contains(document, promise) {
			t.Errorf("the advisor's instructions do not say %q", promise)
		}
	}
}

func TestTheAdvisorsInstructionsRecordAConfidenceAndGateNothingOnIt(t *testing.T) {
	document := skill.DefaultAdvisorDefinition()

	for _, promise := range []string{
		"Record a confidence between 0 and 1 in each ruling, for the hand-back",
		"Nothing gates on it: refer a question by what it is about and never because you are unsure",
	} {
		if !strings.Contains(document, promise) {
			t.Errorf("the advisor's instructions do not say %q", promise)
		}
	}
}

func TestTheAdvisorNamesNoSocratesCommandInEitherFile(t *testing.T) {
	for name, document := range map[string]string{
		"definition": skill.DefaultAdvisorDefinition(),
		"role":       skill.DefaultAdvisorCodexRole(),
	} {
		if found := aSocratesCommand().FindString(document); found != "" {
			t.Errorf("the advisor's %s names %q, and the advisor runs no socrates command", name, found)
		}
	}
}

func TestTheAdvisorIsHeldToACeilingOfItsOwnOnEachHost(t *testing.T) {
	for _, host := range skillkit.Hosts() {
		held := false
		for _, one := range skill.WithAgentFiles() {
			if one.Name == skill.AdvisorName && one.Host == host {
				held = one.Ceiling > 0
			}
		}
		if !held {
			t.Errorf("no ceiling holds the advisor's file for %s", host.Name)
		}
	}
	for _, violation := range skillkit.CeilingViolations(skill.WithAgentFiles()) {
		t.Error(violation)
	}
}

func TestTheAdvisorCodexRoleHoldsOnlyTheKeysCodexAccepts(t *testing.T) {
	for name, document := range map[string]string{
		"at the defaults":  skill.DefaultAdvisorCodexRole(),
		"with a model set": skill.AdvisorCodexRole("gpt-5.5", "low"),
	} {
		t.Run(name, func(t *testing.T) {
			for key := range roleRead(t, document) {
				if !slices.Contains(keysCodexAccepts, key) {
					t.Errorf("the role holds %q, and Codex refuses a role file holding a key it does not know", key)
				}
			}
		})
	}
}

func TestTheAdvisorCodexRoleAtTheDefaultsNamesItselfAndCarriesTheAstraModelAtMedium(t *testing.T) {
	read := roleRead(t, skill.DefaultAdvisorCodexRole())

	if read["name"] != skill.AdvisorName {
		t.Errorf("the role names itself %v, want %q", read["name"], skill.AdvisorName)
	}
	if read["description"] == "" || read["description"] == nil {
		t.Error("the role states no description, and Codex requires one")
	}
	if read["model"] != "gpt-6.2-astra" || read["model_reasoning_effort"] != "medium" {
		t.Errorf("the role states model %v and effort %v, want gpt-6.2-astra and medium", read["model"], read["model_reasoning_effort"])
	}
}

func TestTheAdvisorCodexRoleFollowsTheAdvisorsCodexSettingsAndIgnoresClaudeCodes(t *testing.T) {
	read := roleRead(t, skill.AdvisorCodexRoleFor(statedCodexAdvisor("gpt-5.5", "xhigh")))
	if read["model"] != "gpt-5.5" || read["model_reasoning_effort"] != "xhigh" {
		t.Errorf("the role states model %v and effort %v, want gpt-5.5 and xhigh", read["model"], read["model_reasoning_effort"])
	}

	read = roleRead(t, skill.AdvisorCodexRoleFor(statedAdvisor("opus", "max")))
	if read["model"] != "gpt-6.2-astra" || read["model_reasoning_effort"] != "medium" {
		t.Errorf("Claude Code's advisor settings reached the role: %v at %v", read["model"], read["model_reasoning_effort"])
	}
}

func TestTheAdvisorCodexRolesInstructionsAreTheDefinitionsInstructions(t *testing.T) {
	instructions, _ := roleRead(t, skill.DefaultAdvisorCodexRole())["developer_instructions"].(string)
	_, claudes, found := strings.Cut(skill.DefaultAdvisorDefinition(), "---\n\n")
	if !found {
		t.Fatal("the advisor's definition has no body after its front matter")
	}

	if strings.TrimSpace(instructions) != strings.TrimSpace(claudes) {
		t.Errorf("the role's instructions are not the definition's:\n%s\n---\n%s", instructions, claudes)
	}
}

func TestTheCommittedAdvisorCopiesMatchWhatIsRenderedAtTheDefaults(t *testing.T) {
	for path, want := range map[string]string{
		filepath.Join(skillkit.ClaudeCode.AgentsDirectoryUnder(source.Root(t)), skill.AdvisorFileName()):     skill.DefaultAdvisorDefinition(),
		filepath.Join(skillkit.Codex.AgentsDirectoryUnder(source.Root(t)), skill.AdvisorCodexRoleFileName()): skill.DefaultAdvisorCodexRole(),
	} {
		committed, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s is not readable, and it is the copy this repository ships: %v. Run make skill to write it", path, err)
		}
		if string(committed) != want {
			t.Errorf("%s is not what the advisor's source generates: run make skill to rewrite it", path)
		}
	}
}

func TestInstallingTheAdvisorWritesItBesideTheImplementerWithTheSettingsInForce(t *testing.T) {
	t.Setenv(state.HomeVariable, t.TempDir())

	for host, check := range map[skillkit.Host]func(string){
		skillkit.ClaudeCode: func(written string) {
			if fields := frontMatterOf(t, written); fields["model"] != "opus" || fields["effort"] != "low" {
				t.Errorf("the advisor's definition states model %q and effort %q, want opus and low", fields["model"], fields["effort"])
			}
		},
		skillkit.Codex: func(written string) {
			if read := roleRead(t, written); read["model"] != "gpt-5.5" || read["model_reasoning_effort"] != "low" {
				t.Errorf("the advisor's role states %v and %v, want gpt-5.5 and low", read["model"], read["model_reasoning_effort"])
			}
		},
	} {
		t.Run(host.Name, func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "agents")
			stated := config.Config{Roles: config.Roles{Advisor: config.Role{Model: "opus", Effort: "low", Codex: config.CodexRole{Model: "gpt-5.5", Effort: "low"}}}}
			implementer, err := skill.Install(host, directory, stated)
			if err != nil {
				t.Fatalf("installing the implementer: %v", err)
			}

			path, err := skill.InstallAdvisor(host, directory, stated)
			if err != nil {
				t.Fatalf("installing the advisor: %v", err)
			}

			if want := filepath.Join(directory, skill.AdvisorFileNameFor(host)); path != want {
				t.Errorf("installing wrote %s, want %s", path, want)
			}
			if filepath.Dir(path) != filepath.Dir(implementer) {
				t.Errorf("the advisor is in %s, and the implementer in %s", filepath.Dir(path), filepath.Dir(implementer))
			}
			written, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("reading what was written: %v", err)
			}
			check(string(written))
			if recorded, installed, err := skill.Recorded(host); err != nil || !installed || recorded != directory {
				t.Errorf("the record holds %q (installed %v, error %v), want %q where both were written", recorded, installed, err, directory)
			}
		})
	}
}

func installedBoth(t *testing.T, host skillkit.Host) string {
	t.Helper()

	directory := filepath.Join(t.TempDir(), "agents")
	if _, err := skill.Install(host, directory, config.Config{}); err != nil {
		t.Fatalf("installing the implementer: %v", err)
	}
	if _, err := skill.InstallAdvisor(host, directory, config.Config{}); err != nil {
		t.Fatalf("installing the advisor: %v", err)
	}
	return directory
}

func TestReinstallingTheAdvisorWritesItAgainWhereItWasInstalledAndLeavesTheImplementerByteForByte(t *testing.T) {
	for host, check := range map[skillkit.Host]func(string){
		skillkit.ClaudeCode: func(written string) {
			if fields := frontMatterOf(t, written); fields["model"] != "haiku" || fields["effort"] != "max" {
				t.Errorf("the advisor's definition states model %q and effort %q, want haiku and max", fields["model"], fields["effort"])
			}
		},
		skillkit.Codex: func(written string) {
			if read := roleRead(t, written); read["model"] != "gpt-5.5" || read["model_reasoning_effort"] != "max" {
				t.Errorf("the advisor's role states %v and %v, want gpt-5.5 and max", read["model"], read["model_reasoning_effort"])
			}
		},
	} {
		t.Run(host.Name, func(t *testing.T) {
			t.Setenv(state.HomeVariable, t.TempDir())
			directory := installedBoth(t, host)
			implementerPath := filepath.Join(directory, skill.AgentFileNameFor(host))
			implementerAtInstall, _ := os.ReadFile(implementerPath)
			stated := config.Config{Roles: config.Roles{Advisor: config.Role{Model: "haiku", Effort: "max", Codex: config.CodexRole{Model: "gpt-5.5", Effort: "max"}}}}

			path, rewrote, err := skill.ReinstallAdvisor(host, stated)
			if err != nil || !rewrote {
				t.Fatalf("reinstalling the advisor wrote %v with error %v", rewrote, err)
			}

			if want := filepath.Join(directory, skill.AdvisorFileNameFor(host)); path != want {
				t.Errorf("reinstalling wrote %s, want %s", path, want)
			}
			written, _ := os.ReadFile(path)
			check(string(written))
			if implementerNow, _ := os.ReadFile(implementerPath); string(implementerNow) != string(implementerAtInstall) {
				t.Error("reinstalling the advisor changed the implementer's file")
			}
		})
	}
}

func TestReinstallingTheAdvisorWritesNothingWhereNothingWasInstalled(t *testing.T) {
	t.Setenv(state.HomeVariable, t.TempDir())

	if _, rewrote, err := skill.ReinstallAdvisor(skillkit.ClaudeCode, config.Config{}); err != nil || rewrote {
		t.Errorf("reinstalling the advisor wrote something (%v, error %v) where nothing was installed", rewrote, err)
	}
}

func TestReinstallingTheAdvisorWritesNothingWhereOnlyTheImplementerWasInstalled(t *testing.T) {
	t.Setenv(state.HomeVariable, t.TempDir())
	directory := filepath.Join(t.TempDir(), "agents")
	if _, err := skill.Install(skillkit.ClaudeCode, directory, config.Config{}); err != nil {
		t.Fatalf("installing the implementer: %v", err)
	}

	path, rewrote, err := skill.ReinstallAdvisor(skillkit.ClaudeCode, config.Config{})
	if err != nil || rewrote {
		t.Errorf("reinstalling the advisor wrote %v (error %v) where its file was never written", rewrote, err)
	}
	if _, err := os.Stat(filepath.Join(directory, skill.AdvisorFileName())); !os.IsNotExist(err) || path != "" {
		t.Errorf("an advisor appeared at %q beside an old install: %v", path, err)
	}
}

func TestReinstallingTheImplementerLeavesTheAdvisorByteForByte(t *testing.T) {
	t.Setenv(state.HomeVariable, t.TempDir())
	directory := installedBoth(t, skillkit.ClaudeCode)
	advisorAtInstall, _ := os.ReadFile(filepath.Join(directory, skill.AdvisorFileName()))

	if _, rewrote, err := skill.Reinstall(skillkit.ClaudeCode, stated("haiku", "max")); err != nil || !rewrote {
		t.Fatalf("reinstalling the implementer wrote %v with error %v", rewrote, err)
	}

	if advisorNow, _ := os.ReadFile(filepath.Join(directory, skill.AdvisorFileName())); string(advisorNow) != string(advisorAtInstall) {
		t.Error("reinstalling the implementer changed the advisor's file")
	}
}
