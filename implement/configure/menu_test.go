package configure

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
	"github.com/socrates-tools/socrates/internal/testing/gitrepo"
	"github.com/socrates-tools/socrates/internal/testing/menu"
)

const (
	concurrencyKey        = "concurrency"
	implementerModelRow   = "roles.implementer.model"
	implementerEffortRow  = "roles.implementer.effort"
	implementerCodexModel = "roles.implementer.codex.model"
	implementerCodexEffor = "roles.implementer.codex.effort"
	advisorModelRow       = "roles.advisor.model"
	advisorEffortRow      = "roles.advisor.effort"
	advisorCodexModelRow  = "roles.advisor.codex.model"
	advisorCodexEffortRow = "roles.advisor.codex.effort"
)

type agentFiles struct {
	implementer string
	advisor     string
}

func configurationAt(t *testing.T, held string) string {
	t.Helper()

	t.Setenv(state.HomeVariable, t.TempDir())
	path, err := config.Path()
	if err != nil {
		t.Fatalf("finding implement's configuration: %v", err)
	}
	if held != "" {
		menu.Write(t, path, held)
	}
	return path
}

func openedOn(t *testing.T, path, repository string) *menu.Menu {
	t.Helper()
	return menu.Open(t, definitionAt(path, repository))
}

func installed(t *testing.T, path string, host skillkit.Host) agentFiles {
	t.Helper()

	stated, err := config.LoadFrom(path)
	if err != nil {
		t.Fatalf("reading what is in force: %v", err)
	}
	directory := t.TempDir()
	if _, err := skill.Install(host, directory, stated); err != nil {
		t.Fatalf("installing the %s definition: %v", host.Flag, err)
	}
	if _, err := skill.InstallAdvisor(host, directory, stated); err != nil {
		t.Fatalf("installing the %s advisor: %v", host.Flag, err)
	}
	return agentFiles{
		implementer: filepath.Join(directory, skill.AgentFileNameFor(host)),
		advisor:     filepath.Join(directory, skill.AdvisorFileNameFor(host)),
	}
}

func aRepository(t *testing.T) (*gitrepo.Repository, string) {
	t.Helper()

	repository := gitrepo.New(t)
	resolved, err := filepath.EvalSymlinks(repository.Root)
	if err != nil {
		t.Fatalf("resolving %s: %v", repository.Root, err)
	}
	return repository, resolved
}

func offered(drawn string) []string {
	return menu.OptionsIn(drawn)
}

func offersNamed(drawn, name string) bool {
	return slices.ContainsFunc(offered(drawn), func(row string) bool {
		fields := strings.Fields(row)
		return len(fields) > 0 && fields[0] == name
	})
}

func TestImplementConfigureDrawsTheSameSettingsConfigReports(t *testing.T) {
	path := configurationAt(t, "concurrency: 2\nroles:\n  implementer:\n    effort: max\n")
	loaded, err := config.LoadFrom(path)
	if err != nil {
		t.Fatalf("reading what is in force: %v", err)
	}

	drawn := openedOn(t, path, "").Drawn()

	for _, reported := range loaded.SettingsIn("") {
		value, source, found := menu.Row(drawn, reported.Key)
		if !found || value != reported.Value || source != string(reported.Source) {
			t.Errorf("the menu says %q as %s for %s, and socrates implement config says %q as %s:\n%s", value, source, reported.Key, reported.Value, reported.Source, drawn)
		}
	}
}

func TestImplementConfigureOffersTheModelAliasesAndTakesAFullIdentifierToo(t *testing.T) {
	path := configurationAt(t, "")
	standing := openedOn(t, path, "")

	drawn := standing.Open(implementerModelRow)
	for _, alias := range config.ModelAliases() {
		if !strings.Contains(drawn, alias) {
			t.Errorf("the model list offers no %s:\n%s", alias, drawn)
		}
	}

	for range config.ModelAliases() {
		standing.Down()
	}
	standing.TypeValue("claude-opus-4-1-20250805")

	if held := menu.FileAt(t, path); !strings.Contains(held, "model: claude-opus-4-1-20250805") {
		t.Errorf("the file holds %q, and a full identifier was typed", held)
	}
}

func TestImplementConfigureWithNoDefinitionInstalledWritesTheSettingAndSaysHowTheDefinitionIsWritten(t *testing.T) {
	path := configurationAt(t, "")
	standing := openedOn(t, path, "")

	standing.Open(implementerEffortRow)
	standing.Choose("low")

	if drawn := standing.Drawn(); !strings.Contains(drawn, "socrates implement skill") {
		t.Errorf("the menu does not say which command writes the definition:\n%s", drawn)
	}
	if held := menu.FileAt(t, path); !strings.Contains(held, "effort: low") {
		t.Errorf("the file holds %q, and the setting is written whether or not a definition is installed", held)
	}
	recorded, err := skill.RecordPath()
	if err != nil {
		t.Fatalf("finding the record: %v", err)
	}
	if _, err := os.Stat(recorded); !os.IsNotExist(err) {
		t.Errorf("the menu recorded an installation: %v", err)
	}
}

func TestImplementConfigureUsingTheDefaultRemovesTheLineAndAnEmptiedBlockGoesWithItsLastSetting(t *testing.T) {
	path := configurationAt(t, "# kept\nconcurrency: 2\nroles:\n  implementer:\n    effort: max\n")
	standing := openedOn(t, path, "")

	standing.Open(implementerEffortRow)
	standing.Choose("use the default")

	if held := menu.FileAt(t, path); held != "# kept\nconcurrency: 2\n" {
		t.Errorf("the file holds %q, want the emptied roles block gone and the rest kept", held)
	}
}

func TestImplementConfigureRefusesAValueTheLoaderRefusesBeforeTheFileIsTouched(t *testing.T) {
	held := "concurrency: 2\n"
	path := configurationAt(t, held)
	standing := openedOn(t, path, "")

	standing.Open(concurrencyKey)
	standing.TypeValue("0")

	if drawn := standing.Drawn(); !strings.Contains(drawn, "positive whole number") {
		t.Errorf("a concurrency of 0 was not refused:\n%s", drawn)
	}
	standing.Escape()
	standing.Quit()

	if after := menu.FileAt(t, path); after != held {
		t.Errorf("the file holds %q after a refused value, and it held %q", after, held)
	}
}

func TestImplementConfigureOutsideARepositoryOffersNoDefaultBranch(t *testing.T) {
	path := configurationAt(t, "")

	drawn := openedOn(t, path, "").Drawn()

	if strings.Contains(drawn, "default_branch") {
		t.Errorf("the menu offers a default branch where there is no repository:\n%s", drawn)
	}
}

func TestImplementConfigureInsideARepositoryRemembersItsDefaultBranchAndRemovingItLeavesOtherRepositoriesAlone(t *testing.T) {
	path := configurationAt(t, "default_branches:\n  /elsewhere/other.repo: main\n")
	repository, here := aRepository(t)
	repository.Git("branch", "dev")
	standing := openedOn(t, path, here)

	standing.Open("default_branch")
	standing.TypeValue("dev")
	drawn := standing.Drawn()
	if value, source, found := menu.Row(drawn, "default_branch"); !found || value != "dev" || source != string(config.Set) {
		t.Errorf("the menu came back reading %q as %s for default_branch:\n%s", value, source, drawn)
	}
	held := menu.FileAt(t, path)
	if !strings.Contains(held, here+": dev") || !strings.Contains(held, "/elsewhere/other.repo: main") {
		t.Errorf("the file holds %q after remembering a branch", held)
	}

	standing.Open("default_branch")
	standing.Choose("use the default")
	if !strings.Contains(standing.Drawn(), "now uses the default") {
		t.Errorf("removing the branch was not confirmed:\n%s", standing.Drawn())
	}

	if after := menu.FileAt(t, path); after != "default_branches:\n  /elsewhere/other.repo: main\n" {
		t.Errorf("the file holds %q after the entry was removed, want only the other repository's", after)
	}
}

func TestImplementConfigureRefusesABranchTheRepositoryDoesNotHoldBeforeTheFileIsTouched(t *testing.T) {
	path := configurationAt(t, "")
	_, here := aRepository(t)
	standing := openedOn(t, path, here)

	standing.Open("default_branch")
	standing.TypeValue("nonesuch")

	drawn := standing.Drawn()
	if !strings.Contains(strings.Join(strings.Fields(drawn), " "), "holds no local or remote-tracking branch") {
		t.Fatalf("a branch the repository does not hold was not refused:\n%s", drawn)
	}
	if !strings.Contains(drawn, "nonesuch") {
		t.Errorf("the refusal does not name the branch:\n%s", drawn)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("a refused branch created %s", path)
	}
}

func TestImplementConfigureOffersACodexModelTakingATypedIdentifierOrTheDefaultAndACodexEffortOfferingCodexsEfforts(t *testing.T) {
	standing := openedOn(t, configurationAt(t, ""), "")

	model := standing.Open(implementerCodexModel)
	standing.Escape()
	effort := standing.Open(implementerCodexEffor)

	rows := offered(model)
	if len(rows) != 2 || rows[1] != "use the default" {
		t.Errorf("the Codex model row offers %v, want a typed identifier and use the default", rows)
	}
	for _, each := range config.CodexEfforts() {
		if !offersNamed(effort, each) {
			t.Errorf("the Codex effort row offers no %s:\n%s", each, effort)
		}
	}
}

func TestImplementConfigureRewritesTheInstalledCodexRoleAtOnceAndLeavesClaudeCodesDefinitionAlone(t *testing.T) {
	path := configurationAt(t, "")
	claude := installed(t, path, skillkit.ClaudeCode)
	codex := installed(t, path, skillkit.Codex)
	atInstall := menu.FileAt(t, claude.implementer)
	standing := openedOn(t, path, "")

	standing.Open(implementerCodexModel)
	standing.TypeValue("gpt-5.5")
	if written := menu.FileAt(t, codex.implementer); !strings.Contains(written, "model = \"gpt-5.5\"\n") {
		t.Errorf("the role does not state the Codex model that was confirmed:\n%s", written)
	}

	standing.Open(implementerCodexEffor)
	standing.Choose("ultra")

	written := menu.FileAt(t, codex.implementer)
	for _, want := range []string{"model = \"gpt-5.5\"\n", "model_reasoning_effort = \"ultra\"\n"} {
		if !strings.Contains(written, want) {
			t.Errorf("the role does not state %q:\n%s", want, written)
		}
	}
	if !strings.Contains(menu.AsOneLine(standing.Drawn()), codex.implementer) {
		t.Errorf("the menu does not say which role it rewrote:\n%s", standing.Drawn())
	}
	if menu.FileAt(t, claude.implementer) != atInstall {
		t.Error("confirming a Codex setting rewrote Claude Code's definition")
	}
}

func TestImplementConfigureUsingTheDefaultForTheCodexModelTakesTheModelLineOutOfTheRole(t *testing.T) {
	path := configurationAt(t, "roles:\n  implementer:\n    codex:\n      model: gpt-5.5\n")
	codex := installed(t, path, skillkit.Codex)
	if !strings.Contains(menu.FileAt(t, codex.implementer), "model = \"gpt-5.5\"") {
		t.Fatalf("the role installed from the file does not state its model:\n%s", menu.FileAt(t, codex.implementer))
	}
	standing := openedOn(t, path, "")

	standing.Open(implementerCodexModel)
	standing.Choose("use the default")

	if strings.Contains(menu.FileAt(t, codex.implementer), "\nmodel = ") {
		t.Errorf("the role still carries a model line:\n%s", menu.FileAt(t, codex.implementer))
	}
	if held := menu.FileAt(t, path); strings.Contains(held, "gpt-5.5") {
		t.Errorf("the file still holds the model: %q", held)
	}
}

func TestImplementConfigureRewritesTheInstalledClaudeCodeDefinitionAndLeavesTheCodexRoleAlone(t *testing.T) {
	path := configurationAt(t, "")
	claude := installed(t, path, skillkit.ClaudeCode)
	codex := installed(t, path, skillkit.Codex)
	atInstall := menu.FileAt(t, codex.implementer)
	standing := openedOn(t, path, "")

	standing.Open(implementerModelRow)
	standing.Choose("opus")

	if !strings.Contains(menu.FileAt(t, claude.implementer), "model: opus\n") {
		t.Errorf("the definition was not rewritten:\n%s", menu.FileAt(t, claude.implementer))
	}
	if menu.FileAt(t, codex.implementer) != atInstall {
		t.Error("confirming a Claude Code setting rewrote the Codex role")
	}
}

func TestImplementConfigureWithNoCodexRoleInstalledWritesTheSettingAndNamesSocratesImplementSkill(t *testing.T) {
	path := configurationAt(t, "")
	installed(t, path, skillkit.ClaudeCode)
	standing := openedOn(t, path, "")

	standing.Open(implementerCodexEffor)
	standing.Choose("low")

	drawn := standing.Drawn()
	if !strings.Contains(drawn, "socrates implement skill") || !strings.Contains(drawn, "Codex") {
		t.Errorf("the menu does not say which command writes the Codex role:\n%s", drawn)
	}
	if held := menu.FileAt(t, path); !strings.Contains(held, "effort: low") {
		t.Errorf("the file holds %q, and the setting is written whether or not a role is installed", held)
	}
}

func TestImplementConfigureShowsTheAdvisorsFourSettingsEachWithItsValueInForce(t *testing.T) {
	path := configurationAt(t, "roles:\n  advisor:\n    effort: max\n")

	drawn := openedOn(t, path, "").Drawn()

	for key, want := range map[string][2]string{
		advisorModelRow:       {"fable", string(config.Default)},
		advisorEffortRow:      {"max", string(config.Set)},
		advisorCodexModelRow:  {"gpt-6.2-astra", string(config.Default)},
		advisorCodexEffortRow: {"medium", string(config.Default)},
	} {
		value, source, found := menu.Row(drawn, key)
		if !found || value != want[0] || source != want[1] {
			t.Errorf("the menu says %q as %s for %s, want %s as %s:\n%s", value, source, key, want[0], want[1], drawn)
		}
	}
}

func TestImplementConfigureOffersTheAdvisorsModelAliasesAndATypedIdentifierAndEachHostsEfforts(t *testing.T) {
	standing := openedOn(t, configurationAt(t, ""), "")
	offeredFor := func(key string) string {
		drawn := standing.Open(key)
		standing.Escape()
		return drawn
	}

	model, effort := offeredFor(advisorModelRow), offeredFor(advisorEffortRow)
	codexModel, codexEffort := offeredFor(advisorCodexModelRow), offeredFor(advisorCodexEffortRow)

	for _, alias := range config.ModelAliases() {
		if !offersNamed(model, alias) {
			t.Errorf("the advisor's model list offers no %s:\n%s", alias, model)
		}
	}
	if !strings.Contains(model, "type") {
		t.Errorf("the advisor's model list takes no typed identifier:\n%s", model)
	}
	if rows := offered(codexModel); len(rows) != 2 || !strings.HasPrefix(rows[1], "use the default") {
		t.Errorf("the advisor's Codex model row offers %v, want a typed identifier and use the default", rows)
	}
	for _, each := range config.Efforts() {
		if !offersNamed(effort, each) {
			t.Errorf("the advisor's effort row offers no %s:\n%s", each, effort)
		}
	}
	for _, each := range config.CodexEfforts() {
		if !offersNamed(codexEffort, each) {
			t.Errorf("the advisor's Codex effort row offers no %s:\n%s", each, codexEffort)
		}
	}
}

func TestImplementConfigureRewritesTheInstalledAdvisorDefinitionAtOnceAndLeavesEveryOtherAgentFileByteForByte(t *testing.T) {
	path := configurationAt(t, "")
	claude := installed(t, path, skillkit.ClaudeCode)
	codex := installed(t, path, skillkit.Codex)
	implementerAtInstall, roleAtInstall, advisorRoleAtInstall := menu.FileAt(t, claude.implementer), menu.FileAt(t, codex.implementer), menu.FileAt(t, codex.advisor)
	standing := openedOn(t, path, "")

	standing.Open(advisorModelRow)
	standing.Choose("opus")
	standing.Open(advisorEffortRow)
	standing.Choose("max")

	written := menu.FileAt(t, claude.advisor)
	for _, want := range []string{"model: opus\n", "effort: max\n"} {
		if !strings.Contains(written, want) {
			t.Errorf("the advisor's definition does not state %q:\n%s", want, written)
		}
	}
	drawn := menu.AsOneLine(standing.Drawn())
	if !strings.Contains(drawn, claude.advisor) || !strings.Contains(drawn, "advisor") {
		t.Errorf("the menu does not say which advisor definition it rewrote:\n%s", drawn)
	}
	if menu.FileAt(t, claude.implementer) != implementerAtInstall {
		t.Error("confirming an advisor setting rewrote the implementer's definition")
	}
	if menu.FileAt(t, codex.implementer) != roleAtInstall || menu.FileAt(t, codex.advisor) != advisorRoleAtInstall {
		t.Error("confirming a Claude Code advisor setting rewrote a Codex role")
	}
}

func TestImplementConfigureRewritesTheInstalledAdvisorCodexRoleAtOnceAndLeavesEveryOtherAgentFileByteForByte(t *testing.T) {
	path := configurationAt(t, "")
	claude := installed(t, path, skillkit.ClaudeCode)
	codex := installed(t, path, skillkit.Codex)
	implementerAtInstall, advisorAtInstall, roleAtInstall := menu.FileAt(t, claude.implementer), menu.FileAt(t, claude.advisor), menu.FileAt(t, codex.implementer)
	standing := openedOn(t, path, "")

	standing.Open(advisorCodexModelRow)
	standing.TypeValue("gpt-5.5")
	standing.Open(advisorCodexEffortRow)
	standing.Choose("ultra")

	written := menu.FileAt(t, codex.advisor)
	for _, want := range []string{"model = \"gpt-5.5\"\n", "model_reasoning_effort = \"ultra\"\n"} {
		if !strings.Contains(written, want) {
			t.Errorf("the advisor's role does not state %q:\n%s", want, written)
		}
	}
	if !strings.Contains(menu.AsOneLine(standing.Drawn()), codex.advisor) {
		t.Errorf("the menu does not say which advisor role it rewrote:\n%s", standing.Drawn())
	}
	if menu.FileAt(t, codex.implementer) != roleAtInstall {
		t.Error("confirming an advisor Codex setting rewrote the implementer's role")
	}
	if menu.FileAt(t, claude.implementer) != implementerAtInstall || menu.FileAt(t, claude.advisor) != advisorAtInstall {
		t.Error("confirming a Codex advisor setting rewrote a Claude Code definition")
	}
}

func TestImplementConfigureUsingTheDefaultForTheAdvisorsCodexModelPutsAstraBackInTheRole(t *testing.T) {
	path := configurationAt(t, "roles:\n  advisor:\n    codex:\n      model: gpt-5.5\n")
	codex := installed(t, path, skillkit.Codex)
	standing := openedOn(t, path, "")

	standing.Open(advisorCodexModelRow)
	standing.Choose("use the default")

	if !strings.Contains(menu.FileAt(t, codex.advisor), "model = \"gpt-6.2-astra\"\n") {
		t.Errorf("the advisor's role does not state the default model:\n%s", menu.FileAt(t, codex.advisor))
	}
	if held := menu.FileAt(t, path); strings.Contains(held, "gpt-5.5") {
		t.Errorf("the file still holds the model: %q", held)
	}
}

func TestImplementConfigureConfirmingAnImplementerRowLeavesBothAdvisorFilesByteForByte(t *testing.T) {
	path := configurationAt(t, "")
	claude := installed(t, path, skillkit.ClaudeCode)
	codex := installed(t, path, skillkit.Codex)
	advisorAtInstall, advisorRoleAtInstall := menu.FileAt(t, claude.advisor), menu.FileAt(t, codex.advisor)
	standing := openedOn(t, path, "")

	for key, choice := range map[string]string{implementerModelRow: "opus", implementerEffortRow: "max"} {
		standing.Open(key)
		standing.Choose(choice)
	}
	standing.Open(implementerCodexEffor)
	standing.Choose("low")

	if !strings.Contains(menu.FileAt(t, claude.implementer), "model: opus\n") || !strings.Contains(menu.FileAt(t, codex.implementer), "model_reasoning_effort = \"low\"\n") {
		t.Fatal("the implementer's files were not rewritten, so the test proves nothing")
	}
	if menu.FileAt(t, claude.advisor) != advisorAtInstall {
		t.Error("confirming an implementer setting rewrote the advisor's definition")
	}
	if menu.FileAt(t, codex.advisor) != advisorRoleAtInstall {
		t.Error("confirming an implementer setting rewrote the advisor's role")
	}
}

func TestImplementConfigureWithNoAdvisorInstalledWritesTheSettingAndNamesSocratesImplementSkill(t *testing.T) {
	for name, key := range map[string]string{"Claude Code": advisorEffortRow, "Codex": advisorCodexEffortRow} {
		t.Run(name, func(t *testing.T) {
			path := configurationAt(t, "")
			standing := openedOn(t, path, "")

			standing.Open(key)
			standing.Choose("low")

			drawn := standing.Drawn()
			if !strings.Contains(drawn, "socrates implement skill") || !strings.Contains(drawn, "advisor") {
				t.Errorf("the menu does not say which command writes the advisor:\n%s", drawn)
			}
			if held := menu.FileAt(t, path); !strings.Contains(held, "effort: low") {
				t.Errorf("the file holds %q, and the setting is written whether or not an advisor is installed", held)
			}
		})
	}
}

func TestImplementConfigureWithTheImplementerInstalledButNoAdvisorWritesNoAdvisorAndNamesSocratesImplementSkill(t *testing.T) {
	path := configurationAt(t, "")
	claude := installed(t, path, skillkit.ClaudeCode)
	if err := os.Remove(claude.advisor); err != nil {
		t.Fatalf("removing the advisor to stand for an install from before it existed: %v", err)
	}
	standing := openedOn(t, path, "")

	standing.Open(advisorEffortRow)
	standing.Choose("low")

	if !strings.Contains(standing.Drawn(), "socrates implement skill") {
		t.Errorf("the menu does not say which command writes the advisor:\n%s", standing.Drawn())
	}
	if _, err := os.Stat(claude.advisor); !os.IsNotExist(err) {
		t.Errorf("confirming an advisor row wrote %s where no advisor was installed: %v", claude.advisor, err)
	}
}
