package config_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/socrates-tools/socrates/implement/config"
	"github.com/socrates-tools/socrates/internal/refusal"
	"github.com/socrates-tools/socrates/internal/state"
)

func TestNoConfigurationFile(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "socrates", "config.yaml")

	loaded, err := config.LoadFrom(path)
	if err != nil {
		t.Fatalf("loading an absent configuration file: %v", err)
	}
	if diff := cmp.Diff(config.Config{}, loaded); diff != "" {
		t.Errorf("an absent configuration file is not the defaults (-want +got):\n%s", diff)
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatalf("reading %s: %v", directory, err)
	}
	if len(entries) != 0 {
		t.Errorf("loading an absent configuration file created %v", entries)
	}
}

func TestAnEmptyFileIsTheDefaults(t *testing.T) {
	loaded, err := config.LoadFrom(write(t, ""))
	if err != nil {
		t.Fatalf("loading an empty configuration file: %v", err)
	}
	if diff := cmp.Diff(config.Config{}, loaded); diff != "" {
		t.Errorf("an empty configuration file is not the defaults (-want +got):\n%s", diff)
	}
}

func TestEverySettingIsRead(t *testing.T) {
	loaded, err := config.LoadFrom(write(t, `concurrency: 2
roles:
  implementer:
    model: claude-opus-4-1
    effort: max
    codex:
      model: gpt-5.5
      effort: ultra
  advisor:
    model: opus
    effort: max
    codex:
      model: gpt-5.5
      effort: ultra
`))
	if err != nil {
		t.Fatalf("loading a configuration file naming every setting: %v", err)
	}

	reported := valuesOf(loaded.Settings())
	want := map[string]string{
		"concurrency":                    "2",
		"roles.implementer.model":        "claude-opus-4-1",
		"roles.implementer.effort":       "max",
		"roles.implementer.codex.model":  "gpt-5.5",
		"roles.implementer.codex.effort": "ultra",
		"roles.advisor.model":            "opus",
		"roles.advisor.effort":           "max",
		"roles.advisor.codex.model":      "gpt-5.5",
		"roles.advisor.codex.effort":     "ultra",
	}
	if diff := cmp.Diff(want, reported); diff != "" {
		t.Errorf("what the file states is not what is in force (-want +got):\n%s", diff)
	}
}

func TestAValueOutOfRangeIsRefusedNamingTheFile(t *testing.T) {
	for name, content := range map[string]string{
		"a concurrency of zero":               "concurrency: 0\n",
		"a negative concurrency":              "concurrency: -3\n",
		"a fractional concurrency":            "concurrency: 2.5\n",
		"an effort that is unknown":           "roles:\n  implementer:\n    effort: extreme\n",
		"a model with a space in it":          "roles:\n  implementer:\n    model: \"claude opus\"\n",
		"a codex effort that is unknown":      "roles:\n  implementer:\n    codex:\n      effort: extreme\n",
		"a claude code effort codex has only": "roles:\n  implementer:\n    effort: ultra\n",
		"a codex model with a space in it":    "roles:\n  implementer:\n    codex:\n      model: \"gpt 5\"\n",
		"an advisor effort that is unknown":   "roles:\n  advisor:\n    effort: extreme\n",
		"an advisor effort codex has only":    "roles:\n  advisor:\n    effort: ultra\n",
		"an advisor model with a space in it": "roles:\n  advisor:\n    model: \"claude opus\"\n",
		"an advisor codex effort unknown":     "roles:\n  advisor:\n    codex:\n      effort: extreme\n",
		"an advisor codex model with a space": "roles:\n  advisor:\n    codex:\n      model: \"gpt 5\"\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := write(t, content)

			_, err := config.LoadFrom(path)
			if !refusal.Is(err) {
				t.Fatalf("loading %s returned %v, want a refusal", name, err)
			}
			if !strings.Contains(err.Error(), path) {
				t.Errorf("the refusal reads %q, without naming %s", err, path)
			}
		})
	}
}

func TestAFieldTheFileDoesNotHaveIsRefusedNamingTheFile(t *testing.T) {
	for name, content := range map[string]string{
		"a top-level field":         "parallelism: 3\n",
		"a role that is not":        "roles:\n  reviewer:\n    model: sonnet\n",
		"a field of the role":       "roles:\n  implementer:\n    temperature: 1\n",
		"a field of the codex role": "roles:\n  implementer:\n    codex:\n      temperature: 1\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := write(t, content)

			_, err := config.LoadFrom(path)
			if !refusal.Is(err) {
				t.Fatalf("loading %s returned %v, want a refusal", name, err)
			}
			if !strings.Contains(err.Error(), path) {
				t.Errorf("the refusal reads %q, without naming %s", err, path)
			}
		})
	}
}

func TestAFileThatWillNotParseIsRefusedNamingTheFile(t *testing.T) {
	path := write(t, "roles: [not a mapping\n")

	_, err := config.LoadFrom(path)
	if !refusal.Is(err) || !strings.Contains(err.Error(), path) {
		t.Errorf("loading a file that does not parse returned %v, want a refusal naming %s", err, path)
	}
}

func TestTheConfigurationSitsInImplementsOwnDirectoryUnderTheStatedHome(t *testing.T) {
	root := t.TempDir()
	t.Setenv(state.HomeVariable, root)

	path, err := config.Path()
	if err != nil {
		t.Fatalf("resolving the configuration file: %v", err)
	}
	if want := filepath.Join(root, "implement", "config.yaml"); path != want {
		t.Errorf("the configuration file is %s, want %s", path, want)
	}
}

func TestEverySettingIsReportedInTheOrderTheFileIsWritten(t *testing.T) {
	var keys []string
	for _, setting := range (config.Config{}).Settings() {
		keys = append(keys, setting.Key)
	}
	want := []string{"concurrency", "roles.implementer.model", "roles.implementer.effort", "roles.implementer.codex.model", "roles.implementer.codex.effort", "roles.advisor.model", "roles.advisor.effort", "roles.advisor.codex.model", "roles.advisor.codex.effort"}
	if diff := cmp.Diff(want, keys); diff != "" {
		t.Errorf("what socrates implement reports differs from what the file holds (-want +got):\n%s", diff)
	}
}

func TestWithNoFileAtAllEverySettingIsADefault(t *testing.T) {
	for _, setting := range (config.Config{}).Settings() {
		if setting.Source != config.Default {
			t.Errorf("%s reads as %s with no configuration file at all", setting.Key, setting.Source)
		}
		if setting.Default != setting.Value {
			t.Errorf("%s reports the value %q and the default %q, and nothing is set", setting.Key, setting.Value, setting.Default)
		}
	}
}

func TestOnlyWhatTheFileStatesReadsAsSet(t *testing.T) {
	loaded, err := config.LoadFrom(write(t, "concurrency: 7\n"))
	if err != nil {
		t.Fatalf("loading a configuration file naming one setting: %v", err)
	}

	set := map[string]string{}
	for _, setting := range loaded.Settings() {
		if setting.Source == config.Set {
			set[setting.Key] = setting.Value
		}
	}
	if diff := cmp.Diff(map[string]string{"concurrency": "7"}, set); diff != "" {
		t.Errorf("what reads as set differs from what the file states (-want +got):\n%s", diff)
	}
}

func TestASetSettingStillCarriesTheDefaultItWouldFallBackTo(t *testing.T) {
	loaded, err := config.LoadFrom(write(t, "concurrency: 7\n"))
	if err != nil {
		t.Fatalf("loading a configuration file naming one setting: %v", err)
	}
	for _, setting := range loaded.Settings() {
		if setting.Key == "concurrency" && setting.Default != strconv.Itoa(config.DefaultConcurrency) {
			t.Errorf("concurrency carries the default %q, and the package states %d", setting.Default, config.DefaultConcurrency)
		}
	}
}

func TestEveryReportedDefaultIsTheOneItsOwnerStates(t *testing.T) {
	drifted := defaultsThatDrifted((config.Config{}).Settings())
	for _, one := range drifted {
		t.Error(one)
	}
}

func TestADefaultWrittenOutRatherThanReadFromItsOwnerIsCaught(t *testing.T) {
	hardcoded := []config.Setting{{Key: "concurrency", Value: "5", Source: config.Default}}

	drifted := defaultsThatDrifted(hardcoded)
	if len(drifted) != 1 || !strings.Contains(drifted[0], "concurrency") {
		t.Errorf("a concurrency written out as 5 rather than read from its owner reports %v", drifted)
	}
}

func TestTheDefaultsAreTheOnesTheSpecStates(t *testing.T) {
	if config.DefaultConcurrency != 4 || config.DefaultModel != "sonnet" || config.DefaultEffort != "medium" || config.DefaultCodexEffort != "medium" {
		t.Errorf("the defaults are %d, %s, %s and %s, and ADR 105 states 4, sonnet, medium and medium", config.DefaultConcurrency, config.DefaultModel, config.DefaultEffort, config.DefaultCodexEffort)
	}
}

func TestEachHostsEffortOffersValuesAndEachModelAlsoTakesAFullIdentifierTyped(t *testing.T) {
	offering := map[string]bool{
		"roles.implementer.effort":       true,
		"roles.implementer.model":        true,
		"roles.implementer.codex.effort": true,
		"roles.advisor.model":            true,
		"roles.advisor.effort":           true,
		"roles.advisor.codex.effort":     true,
	}
	typeable := map[string]bool{"roles.implementer.model": true, "roles.implementer.codex.model": true, "roles.advisor.model": true, "roles.advisor.codex.model": true}
	for _, setting := range (config.Config{}).Settings() {
		if offered := len(setting.Choices) > 0; offered != offering[setting.Key] {
			t.Errorf("%s offers %v", setting.Key, setting.Choices)
		}
		if setting.Typeable != typeable[setting.Key] {
			t.Errorf("%s is typeable %v", setting.Key, setting.Typeable)
		}
	}
	if diff := cmp.Diff([]string{"sonnet", "opus", "haiku", "fable", "inherit"}, config.ModelAliases()); diff != "" {
		t.Errorf("the model aliases offered differ (-want +got):\n%s", diff)
	}
	want := []string{"low", "medium", "high", "xhigh", "max"}
	if diff := cmp.Diff(want, config.Efforts()); diff != "" {
		t.Errorf("the efforts offered differ from the ones the spec states (-want +got):\n%s", diff)
	}
	wantCodex := []string{"none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra"}
	if diff := cmp.Diff(wantCodex, config.CodexEfforts()); diff != "" {
		t.Errorf("the Codex efforts offered differ from the ones the spec states (-want +got):\n%s", diff)
	}
}

func TestWithNoCodexSettingsTheCodexImplementerHasNoModelAndTheDefaultEffort(t *testing.T) {
	role := (config.Config{}).CodexImplementer()

	if role.Model != "" || role.Effort != "medium" {
		t.Errorf("the Codex implementer is %+v, want no model and effort medium", role)
	}
}

func TestTheCodexImplementerCarriesWhatTheFileStatesAndNothingOfClaudeCodes(t *testing.T) {
	loaded, err := config.LoadFrom(write(t, "roles:\n  implementer:\n    model: opus\n    effort: max\n    codex:\n      model: gpt-5.5\n"))
	if err != nil {
		t.Fatalf("loading: %v", err)
	}

	if role := loaded.CodexImplementer(); role.Model != "gpt-5.5" || role.Effort != "medium" {
		t.Errorf("the Codex implementer is %+v, want gpt-5.5 at medium", role)
	}
	if role := loaded.Implementer(); role.Model != "opus" || role.Effort != "max" {
		t.Errorf("Claude Code's implementer is %+v, want opus at max", role)
	}
}

func TestTheAdvisorDefaultsAreTheOnesTheSpecStates(t *testing.T) {
	advisor, codexAdvisor := (config.Config{}).Advisor(), (config.Config{}).CodexAdvisor()

	if advisor.Model != "fable" || advisor.Effort != "medium" {
		t.Errorf("the advisor is %+v, want fable at medium", advisor)
	}
	if codexAdvisor.Model != "gpt-6.2-astra" || codexAdvisor.Effort != "medium" {
		t.Errorf("the Codex advisor is %+v, want gpt-6.2-astra at medium", codexAdvisor)
	}
}

func TestTheAdvisorCarriesWhatTheFileStatesAndChangesNothingOfTheImplementer(t *testing.T) {
	loaded, err := config.LoadFrom(write(t, "roles:\n  advisor:\n    model: opus\n    codex:\n      effort: low\n"))
	if err != nil {
		t.Fatalf("loading: %v", err)
	}

	if role := loaded.Advisor(); role.Model != "opus" || role.Effort != "medium" {
		t.Errorf("the advisor is %+v, want opus at medium", role)
	}
	if role := loaded.CodexAdvisor(); role.Model != "gpt-6.2-astra" || role.Effort != "low" {
		t.Errorf("the Codex advisor is %+v, want gpt-6.2-astra at low", role)
	}
	if role := loaded.Implementer(); role.Model != config.DefaultModel || role.Effort != config.DefaultEffort {
		t.Errorf("the implementer is %+v, and it holds the defaults where only the advisor is set", role)
	}
}

func TestAnAdvisorEffortOutsideItsHostsEffortsIsRefusedNamingIt(t *testing.T) {
	for name, one := range map[string]struct{ content, key string }{
		"claude code": {"roles:\n  advisor:\n    effort: ultra\n", "roles.advisor.effort"},
		"codex":       {"roles:\n  advisor:\n    codex:\n      effort: extreme\n", "roles.advisor.codex.effort"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := config.LoadFrom(write(t, one.content))

			if err == nil || !strings.Contains(err.Error(), one.key) {
				t.Errorf("the refusal reads %v, without naming %s", err, one.key)
			}
		})
	}
}

func TestEveryCodexEffortTheSpecNamesIsAccepted(t *testing.T) {
	for _, effort := range []string{"none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra"} {
		content := "roles:\n  implementer:\n    codex:\n      effort: " + effort + "\n"
		if _, err := config.LoadFrom(write(t, content)); err != nil {
			t.Errorf("a Codex effort of %s is refused: %v", effort, err)
		}
	}
}

func defaultsThatDrifted(reported []config.Setting) []string {
	owners := map[string]string{
		"concurrency":                    strconv.Itoa(config.DefaultConcurrency),
		"roles.implementer.model":        config.DefaultModel,
		"roles.implementer.effort":       config.DefaultEffort,
		"roles.implementer.codex.model":  "",
		"roles.implementer.codex.effort": config.DefaultCodexEffort,
		"roles.advisor.model":            config.DefaultAdvisorModel,
		"roles.advisor.effort":           config.DefaultAdvisorEffort,
		"roles.advisor.codex.model":      config.DefaultAdvisorCodexModel,
		"roles.advisor.codex.effort":     config.DefaultAdvisorCodexEffort,
	}

	var drifted []string
	for _, setting := range reported {
		if setting.Source != config.Default {
			continue
		}
		owned, known := owners[setting.Key]
		if !known {
			drifted = append(drifted, setting.Key+" is reported and no package owns a default for it")
			continue
		}
		if setting.Value != owned {
			drifted = append(drifted, setting.Key+" reports "+strconv.Quote(setting.Value)+", and its owning package states "+strconv.Quote(owned))
		}
	}
	return drifted
}

func valuesOf(settings []config.Setting) map[string]string {
	values := map[string]string{}
	for _, setting := range settings {
		values[setting.Key] = setting.Value
	}
	return values
}

func write(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
	return path
}

func settingsAsReported(loaded config.Config) map[string][2]string {
	reported := map[string][2]string{}
	for _, setting := range loaded.Settings() {
		reported[setting.Key] = [2]string{setting.Value, string(setting.Source)}
	}
	return reported
}

func TestImplementConfigReportsAnImplementerEffortOfHighAsSetNotAsTheDefault(t *testing.T) {
	loaded, err := config.LoadFrom(write(t, "roles:\n  implementer:\n    effort: high\n    codex:\n      effort: high\n"))
	if err != nil {
		t.Fatalf("loading: %v", err)
	}

	reported := settingsAsReported(loaded)
	for _, key := range []string{"roles.implementer.effort", "roles.implementer.codex.effort"} {
		if want := [2]string{"high", string(config.Set)}; reported[key] != want {
			t.Errorf("%s is reported as %v, want %v", key, reported[key], want)
		}
	}

	atTheDefault, err := config.LoadFrom(write(t, "roles:\n  implementer:\n    effort: "+config.DefaultEffort+"\n"))
	if err != nil {
		t.Fatalf("loading: %v", err)
	}
	if got, want := settingsAsReported(atTheDefault)["roles.implementer.effort"], [2]string{config.DefaultEffort, string(config.Set)}; got != want {
		t.Errorf("an effort a person wrote that equals the default is reported as %v, want %v", got, want)
	}
}

func TestImplementConfigReportsWhatAPersonWroteAsSet(t *testing.T) {
	loaded, err := config.LoadFrom(write(t, "concurrency: 2\nroles:\n  implementer:\n    effort: max\n    codex:\n      model: gpt-5.5\n  advisor:\n    effort: high\n    codex:\n      model: gpt-5.5\n"))
	if err != nil {
		t.Fatalf("loading: %v", err)
	}

	want := map[string][2]string{
		"concurrency":              {"2", string(config.Set)},
		"roles.implementer.model":  {"sonnet", string(config.Default)},
		"roles.implementer.effort": {"max", string(config.Set)},

		"roles.implementer.codex.model":  {"gpt-5.5", string(config.Set)},
		"roles.implementer.codex.effort": {"medium", string(config.Default)},

		"roles.advisor.model":        {"fable", string(config.Default)},
		"roles.advisor.effort":       {"high", string(config.Set)},
		"roles.advisor.codex.model":  {"gpt-5.5", string(config.Set)},
		"roles.advisor.codex.effort": {"medium", string(config.Default)},
	}
	if diff := cmp.Diff(want, settingsAsReported(loaded)); diff != "" {
		t.Errorf("what is reported differs (-want +got):\n%s", diff)
	}
}

func TestImplementReadsNothingFromReviewsFile(t *testing.T) {
	root := t.TempDir()
	t.Setenv(state.HomeVariable, root)
	reviews := filepath.Join(root, "review", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(reviews), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(reviews, []byte("diff_ceiling: 4096\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	loaded, err := config.Load()
	if err != nil {
		t.Fatalf("loading implement's configuration beside review's file: %v", err)
	}

	for key, reported := range settingsAsReported(loaded) {
		if reported[1] != string(config.Default) {
			t.Errorf("%s reads as %s while only review's file states anything", key, reported[1])
		}
	}
}
