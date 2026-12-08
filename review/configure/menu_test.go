package configure

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/refusal"
	"github.com/socrates-tools/socrates/internal/state"
	"github.com/socrates-tools/socrates/internal/testing/menu"
	"github.com/socrates-tools/socrates/review/agent"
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

func sitting(t *testing.T, held string) (*menu.Menu, string) {
	t.Helper()

	t.Setenv(state.HomeVariable, t.TempDir())
	path, err := config.Path()
	if err != nil {
		t.Fatalf("finding review's configuration: %v", err)
	}
	if held != "" {
		menu.Write(t, path, held)
	}
	return menu.Open(t, definitionAt(path)), path
}

func TestTheCursorMovesUpAndDownTheSettings(t *testing.T) {
	standing, _ := sitting(t, "")

	if first := strings.Fields(menu.Under(standing.Drawn()))[0]; first != everySettingReported[0] {
		t.Errorf("the menu opens on %s, and the first setting is %s", first, everySettingReported[0])
	}

	standing.Down()
	if moved := strings.Fields(menu.Under(standing.Drawn()))[0]; moved != everySettingReported[1] {
		t.Errorf("pressing down moved the cursor to %s, want %s", moved, everySettingReported[1])
	}

	standing.Up()
	if back := strings.Fields(menu.Under(standing.Drawn()))[0]; back != everySettingReported[0] {
		t.Errorf("pressing up moved the cursor to %s, want %s", back, everySettingReported[0])
	}

	standing.Quit()
	if !standing.Left() {
		t.Error("q did not leave the menu")
	}
}

func TestOpeningAndQuittingTheMenuWritesNoFile(t *testing.T) {
	standing, path := sitting(t, "")

	standing.Down()
	standing.Up()
	standing.Quit()

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("opening the menu and quitting created %s", path)
	}
	if standing.Failure() != nil || !standing.Left() {
		t.Errorf("quitting left %v with the menu still open: %v", standing.Failure(), !standing.Left())
	}
}

func TestTheMenuAndTheReportAgreeAboutWhatIsInForce(t *testing.T) {
	standing, path := sitting(t, "reviewer_cli: codex\ndiff_ceiling: 4096\n")

	loaded, err := config.LoadFrom(path)
	if err != nil {
		t.Fatalf("reading what is in force: %v", err)
	}
	drawn := standing.Drawn()
	for _, reported := range loaded.Settings() {
		value, source, found := menu.Row(drawn, reported.Key)
		if !found {
			t.Errorf("the menu lists no row for %s:\n%s", reported.Key, drawn)
			continue
		}
		if value != reported.Value || source != string(reported.Source) {
			t.Errorf("the menu says %s is %q as %s, and socrates review config says %q as %s", reported.Key, value, source, reported.Value, reported.Source)
		}
	}
}

func TestTheListOffersOnlyTheReviewerCLIsSocratesReviewDrives(t *testing.T) {
	standing, _ := sitting(t, "reviewer_cli: claude\n")

	drawn := standing.Open("reviewer_cli")

	for _, supported := range agent.SupportedNames() {
		if !strings.Contains(drawn, supported) {
			t.Errorf("the list offers no %s, and socrates review drives it:\n%s", supported, drawn)
		}
	}
	for _, unsupported := range agent.Unsupported() {
		if strings.Contains(drawn, unsupported.Name) {
			t.Errorf("the list offers %s, and a review refuses it:\n%s", unsupported.Name, drawn)
		}
	}
	if !strings.Contains(drawn, "in force") {
		t.Errorf("nothing in the list is marked as the one in force:\n%s", drawn)
	}
	if !strings.Contains(drawn, "use the default (follows the host a review begins from)") {
		t.Errorf("the default is not described as following the host:\n%s", drawn)
	}

	standing.Escape()
	if !strings.Contains(standing.Drawn(), everySettingReported[1]) {
		t.Errorf("escape did not come back to the settings:\n%s", standing.Drawn())
	}
}

func TestTheConfirmationNamesTheSettingTheValueAndThePath(t *testing.T) {
	standing, path := sitting(t, "")

	standing.Open("reviewer_cli")
	standing.Choose("codex")

	drawn := standing.Drawn()
	for _, named := range []string{"reviewer_cli", "codex", path} {
		if !strings.Contains(menu.AsOneLine(drawn), named) {
			t.Errorf("the confirmation names no %s:\n%s", named, drawn)
		}
	}
	if !strings.Contains(menu.AsOneLine(drawn), "next round of a run already going") {
		t.Errorf("the confirmation does not say what the change reaches:\n%s", drawn)
	}
	if value, source, found := menu.Row(drawn, "reviewer_cli"); !found || value != "codex" || source != string(config.Set) {
		t.Errorf("the menu came back reading %q as %s, want codex as set:\n%s", value, source, drawn)
	}
}

func TestACommentAboveAKeySurvivesAnUnrelatedSetting(t *testing.T) {
	held := "# the ceiling I chose, and why\ndiff_ceiling: 4096\n\n# I keep runs for three days\nrun_retention: 72h\n"
	standing, path := sitting(t, held)

	standing.Open("reviewer_cli")
	standing.Choose("codex")

	if after := menu.FileAt(t, path); after != held+"reviewer_cli: codex\n" {
		t.Errorf("the file now holds:\n%s\nand it held:\n%s", after, held)
	}
}

func TestTwoSettingsInOneSittingLeaveBothAndQuittingAfterOneLeavesThatOne(t *testing.T) {
	standing, path := sitting(t, "")

	standing.Open("reviewer_cli")
	standing.Choose("codex")
	if held := menu.FileAt(t, path); !strings.Contains(held, "reviewer_cli: codex") {
		t.Fatalf("the first setting was not written before the second was chosen: %q", held)
	}

	standing.Open("run_retention")
	standing.TypeValue("72h")
	standing.Quit()

	held := menu.FileAt(t, path)
	if !strings.Contains(held, "reviewer_cli: codex") || !strings.Contains(held, "run_retention: 72h") {
		t.Errorf("the file holds %q, and two settings were chosen in one sitting", held)
	}
}

func TestAValueIsWrittenEvenWhereTheNamedReviewerCLIIsNotInstalled(t *testing.T) {
	nothingInstalled := t.TempDir()
	t.Setenv("PATH", nothingInstalled)
	for _, one := range agent.SupportedNames() {
		if _, err := os.Stat(filepath.Join(nothingInstalled, one)); err == nil {
			t.Fatalf("%s is reachable from a directory holding nothing, so this test proves nothing", one)
		}
	}
	standing, path := sitting(t, "")

	standing.Open("reviewer_cli")
	standing.Choose(agent.SupportedNames()[0])

	if held := menu.FileAt(t, path); !strings.Contains(held, "reviewer_cli: "+agent.SupportedNames()[0]) {
		t.Errorf("the file holds %q, and installing a reviewer CLI after configuring it is a legitimate order to do things in", held)
	}
}

func TestASettingWithNoFixedValuesOpensAFieldHoldingTheValueInForce(t *testing.T) {
	standing, _ := sitting(t, "")

	drawn := standing.Open("agent_deadline")

	if !strings.Contains(drawn, "30m") {
		t.Errorf("the field does not hold the value in force:\n%s", drawn)
	}
	if strings.Contains(drawn, "choose") {
		t.Errorf("a setting with no fixed set of values offers a list to choose from:\n%s", drawn)
	}

	standing.Escape()
	if !strings.Contains(standing.Drawn(), everySettingReported[0]) {
		t.Errorf("escape did not come back to the settings:\n%s", standing.Drawn())
	}
}

func TestEverySettingWithNoFixedValuesOpensAFieldHoldingTheValueInForce(t *testing.T) {
	standing, path := sitting(t, "")
	loaded, err := config.LoadFrom(path)
	if err != nil {
		t.Fatalf("reading what is in force: %v", err)
	}
	reported := map[string]string{}
	for _, setting := range loaded.Settings() {
		reported[setting.Key] = setting.Value
	}

	typed := 0
	for _, key := range everySettingReported {
		drawn := standing.Open(key)
		if !menu.OffersAList(drawn) {
			typed++
			if field := menu.FieldIn(drawn); field != reported[key] {
				t.Errorf("the field for %s holds %q, and the value in force is %q", key, field, reported[key])
			}
		}
		standing.Escape()
	}

	if typed != len(everySettingReported)-1 {
		t.Errorf("%d settings opened a field, and all but reviewer_cli should have", typed)
	}
}

func TestAnEmptyFieldIsRefusedRatherThanTakenForTheDefault(t *testing.T) {
	held := "run_retention: 72h\n"
	standing, path := sitting(t, held)

	standing.Open("run_retention")
	standing.ClearField()
	standing.Enter()

	drawn := standing.Drawn()
	if !strings.Contains(drawn, "needs a value") {
		t.Fatalf("an emptied field was not refused:\n%s", drawn)
	}
	if !strings.Contains(drawn, "use the default") {
		t.Errorf("what was said does not point at the way back to the default:\n%s", drawn)
	}

	standing.Escape()
	standing.Quit()
	if after := menu.FileAt(t, path); after != held {
		t.Errorf("an emptied field left the file reading %q, and it was written as %q", after, held)
	}
}

func TestQuittingTheMenuIsAKeyChosenForIt(t *testing.T) {
	standing, _ := sitting(t, "")

	standing.Escape()
	if standing.Left() {
		t.Error("escape left the menu, and the key that quits is q")
	}
	if drawn := standing.Drawn(); !strings.Contains(drawn, everySettingReported[0]) {
		t.Errorf("escape took the settings off the screen:\n%s", drawn)
	}

	standing.Quit()
	if !standing.Left() || standing.Failure() != nil {
		t.Errorf("quitting with q left the menu open or failed: %v", standing.Failure())
	}
}

func TestASettingWithNoValueInForceOpensAnEmptyField(t *testing.T) {
	standing, _ := sitting(t, "reviewer_cli: codex\n")

	drawn := standing.Open("roles.reviewer.model")

	if field := menu.FieldIn(drawn); field != "" {
		t.Errorf("the field holds %q, and nothing states a value for roles.reviewer.model under codex:\n%s", field, drawn)
	}
}

func TestADurationASizeAndANameAreEachTypedAndWritten(t *testing.T) {
	standing, path := sitting(t, "")

	typed := []struct {
		key   string
		value string
	}{
		{key: "agent_deadline", value: "45m"},
		{key: "diff_ceiling", value: "8192"},
		{key: "roles.reviewer.model", value: "sonnet"},
		{key: "roles.reviewer.effort", value: "low"},
		{key: "guidance_ceiling", value: "8192"},
		{key: "log_ceiling", value: "2097152"},
		{key: "run_retention", value: "72h"},
	}
	for _, one := range typed {
		standing.Open(one.key)
		standing.TypeValue(one.value)
		if !strings.Contains(standing.Drawn(), one.key+" set to") {
			t.Fatalf("%s was not confirmed:\n%s", one.key, standing.Drawn())
		}
	}

	loaded, err := config.LoadFrom(path)
	if err != nil {
		t.Fatalf("the menu wrote a file the loader refuses: %v\n%s", err, menu.FileAt(t, path))
	}
	reported := map[string]config.Setting{}
	for _, setting := range loaded.Settings() {
		reported[setting.Key] = setting
	}
	for _, one := range typed {
		if reported[one.key].Value != one.value || reported[one.key].Source != config.Set {
			t.Errorf("%s reads %q as %s after %q was typed", one.key, reported[one.key].Value, reported[one.key].Source, one.value)
		}
	}
}

func TestNoListOfModelNamesIsOfferedAnywhere(t *testing.T) {
	shipped, _ := agent.Named(agent.DefaultVendor)
	standing, _ := sitting(t, "")

	drawn := standing.Open("roles.reviewer.model")

	if offered := menu.OptionsIn(drawn); len(offered) != 2 {
		t.Errorf("the model offers %v, and a shipped list of model names goes stale:\n%s", offered, drawn)
	}
	if !strings.Contains(drawn, shipped.Routing[agent.Reviewer].Model) {
		t.Errorf("the field does not hold the model in force:\n%s", drawn)
	}
}

func TestAValueTheLoaderRefusesIsRefusedBeforeTheFileIsTouched(t *testing.T) {
	held := "diff_ceiling: 4096\n"
	standing, path := sitting(t, held)

	standing.Open("diff_ceiling")
	standing.TypeValue("-1")

	drawn := standing.Drawn()
	if !strings.Contains(drawn, "negative") {
		t.Fatalf("a negative ceiling was not refused:\n%s", drawn)
	}
	if !strings.Contains(drawn, "diff_ceiling") {
		t.Errorf("the refusal does not name the setting:\n%s", drawn)
	}
	if after := menu.FileAt(t, path); after != held {
		t.Errorf("a value the loader refuses changed the file to %q", after)
	}
	if field := menu.FieldIn(drawn); field != "-1" {
		t.Errorf("the person was dropped out of the field, which now reads %q:\n%s", field, drawn)
	}

	standing.Escape()
	standing.Quit()
	if after := menu.FileAt(t, path); after != held {
		t.Errorf("the file reads %q after the refusal, and it was written as %q", after, held)
	}
}

func TestEscapingOutOfAFieldWritesNothing(t *testing.T) {
	held := "diff_ceiling: 4096\n"
	standing, path := sitting(t, held)

	standing.Open("diff_ceiling")
	standing.Type("9")
	standing.Escape()
	standing.Quit()

	if after := menu.FileAt(t, path); after != held {
		t.Errorf("escaping out of a field left %q, and the file was written as %q", after, held)
	}
}

func TestEverySettingOffersTheDefaultAndNamesIt(t *testing.T) {
	standing, _ := sitting(t, "")

	for _, key := range everySettingReported {
		drawn := standing.Open(key)

		if !slices.ContainsFunc(menu.OptionsIn(drawn), func(offered string) bool { return strings.HasPrefix(offered, "use the default") }) {
			t.Errorf("%s offers no way back to the default:\n%s", key, drawn)
		}
		if named := menu.DefaultNamedIn(drawn); named == "" {
			t.Errorf("%s offers the default without naming what it would fall back to:\n%s", key, drawn)
		}
		standing.Escape()
	}
}

func TestUsingTheDefaultLeavesAFileThatNoLongerNamesTheSetting(t *testing.T) {
	standing, path := sitting(t, "# the ceiling I chose\ndiff_ceiling: 4096\nrun_retention: 72h\n")

	standing.Open("run_retention")
	standing.Choose("use the default")

	drawn := standing.Drawn()
	if !strings.Contains(drawn, "now uses the default") {
		t.Errorf("the menu does not say the setting now uses the default:\n%s", drawn)
	}
	after := menu.FileAt(t, path)
	if strings.Contains(after, "run_retention") {
		t.Errorf("the file still names run_retention:\n%s", after)
	}
	if !strings.Contains(after, "# the ceiling I chose") || !strings.Contains(after, "diff_ceiling: 4096") {
		t.Errorf("the removal took something else with it:\n%s", after)
	}
	if strings.Contains(after, "336h") {
		t.Errorf("the current default was written into the file rather than left out:\n%s", after)
	}
	if _, source, found := menu.Row(drawn, "run_retention"); !found || source != string(config.Default) {
		t.Errorf("the menu came back reading %q for run_retention:\n%s", source, drawn)
	}
}

func TestUsingTheDefaultOnTheOnlySettingLeavesAFileNamingNothing(t *testing.T) {
	standing, path := sitting(t, "roles:\n  reviewer:\n    model: sonnet\n")

	standing.Open("roles.reviewer.model")
	standing.Choose("use the default")

	after := menu.FileAt(t, path)
	if strings.TrimSpace(after) != "" {
		t.Errorf("the file holds %q, and nothing is set any more", after)
	}
	for _, key := range everySettingReported {
		if strings.Contains(after, key) {
			t.Errorf("the file names %s, and nothing was set:\n%s", key, after)
		}
	}
}

func TestUsingTheDefaultOnASettingAlreadyDefaultSaysSoRatherThanFailing(t *testing.T) {
	held := "diff_ceiling: 4096\n"
	standing, path := sitting(t, held)

	standing.Open("run_retention")
	standing.Choose("use the default")

	drawn := standing.Drawn()
	if !strings.Contains(drawn, "already the default") {
		t.Fatalf("defaulting a setting that was already a default said nothing:\n%s", drawn)
	}
	if !strings.Contains(drawn, "run_retention") {
		t.Errorf("what was said names no setting:\n%s", drawn)
	}
	standing.Quit()
	if standing.Failure() != nil {
		t.Errorf("defaulting a setting that was already a default failed: %v", standing.Failure())
	}
	if after := menu.FileAt(t, path); after != held {
		t.Errorf("the file reads %q, and it was written as %q", after, held)
	}
}

func TestAWriteThatCannotHappenIsSaidRatherThanSwallowed(t *testing.T) {
	standing, path := sitting(t, "")
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatalf("creating %s: %v", directory, err)
	}
	if err := os.Chmod(directory, 0o555); err != nil {
		t.Fatalf("taking write permission off %s: %v", directory, err)
	}
	t.Cleanup(func() { _ = os.Chmod(directory, 0o755) })

	standing.Open("reviewer_cli")
	standing.Choose("codex")

	if !standing.Left() {
		t.Error("a write that could not happen left the menu open")
	}
	failure := standing.Failure()
	if failure == nil || !refusal.Is(failure) {
		t.Fatalf("a write that could not happen was not refused: %v", failure)
	}
	if !strings.Contains(failure.Error(), path) {
		t.Errorf("nothing said names the file that could not be written: %v", failure)
	}
	if strings.Contains(standing.Drawn(), "set to codex") {
		t.Errorf("socrates review said the setting was written and it was not:\n%s", standing.Drawn())
	}
}

func TestAFileThatWillNotParseOpensAndNamesTheLineThatIsWrong(t *testing.T) {
	held := "diff_ceiling: 4096\nreviewer_temperature: 0.5\nrun_retention: 72h\n"
	standing, path := sitting(t, held)

	drawn := standing.Drawn()
	if !strings.Contains(drawn, "reviewer_temperature") {
		t.Fatalf("the menu does not name the setting that cannot be read:\n%s", drawn)
	}
	if !strings.Contains(drawn, "line 2") {
		t.Errorf("the line named is not the one that is wrong:\n%s", drawn)
	}
	if !strings.Contains(drawn, "reset reviewer_temperature") {
		t.Errorf("the only offer is not resetting the setting to its default:\n%s", drawn)
	}

	standing.Quit()
	if after := menu.FileAt(t, path); after != held {
		t.Errorf("declining left the file reading %q, and it was written as %q", after, held)
	}
}

func TestResettingTheUnreadableSettingLeavesAFileTheLoaderAccepts(t *testing.T) {
	standing, path := sitting(t, "# the ceiling I chose\ndiff_ceiling: 4096\n\nreviewer_temperature: 0.5\nrun_retention: 72h\n")

	standing.Enter()
	if !strings.Contains(standing.Drawn(), everySettingReported[0]) {
		t.Fatalf("resetting did not bring the settings back:\n%s", standing.Drawn())
	}
	standing.Quit()

	after := menu.FileAt(t, path)
	if strings.Contains(after, "reviewer_temperature") {
		t.Errorf("the setting socrates review could not read is still there:\n%s", after)
	}
	for _, kept := range []string{"# the ceiling I chose", "diff_ceiling: 4096", "run_retention: 72h"} {
		if !strings.Contains(after, kept) {
			t.Errorf("%q was dropped along with the setting that was reset:\n%s", kept, after)
		}
	}
	if _, err := config.LoadFrom(path); err != nil {
		t.Errorf("the repaired file is still one the loader refuses: %v\n%s", err, after)
	}
}

func TestASurfaceBlockLeftInReviewsFileOpensNamingAgorasFile(t *testing.T) {
	standing, path := sitting(t, "# the ceiling I chose\ndiff_ceiling: 4096\nsurface:\n  bind: 127.0.0.1:18019\n  reached_at: http://localhost:18019/\n")
	agoras := filepath.Join(filepath.Dir(filepath.Dir(path)), "agora", "config.yaml")

	drawn := standing.Drawn()
	if !strings.Contains(menu.AsOneLine(drawn), agoras) {
		t.Errorf("the reason the file cannot be read does not name %s:\n%s", agoras, drawn)
	}
	if !strings.Contains(drawn, "line 3") {
		t.Errorf("the line named is not the one that opens the surface block:\n%s", drawn)
	}
	if !strings.Contains(drawn, "reset surface to its default") {
		t.Errorf("the offer is not resetting the whole surface block:\n%s", drawn)
	}

	standing.Enter()
	drawn = standing.Drawn()
	if !strings.Contains(menu.AsOneLine(drawn), "surface is no longer stated in "+path) {
		t.Errorf("resetting the surface block does not say it is gone from %s:\n%s", path, drawn)
	}
	if strings.Contains(drawn, "uses the default") {
		t.Errorf("resetting a block socrates review has no setting for says it uses a default:\n%s", drawn)
	}
	standing.Quit()

	after := menu.FileAt(t, path)
	for _, gone := range []string{"surface", "bind", "reached_at"} {
		if strings.Contains(after, gone) {
			t.Errorf("resetting the surface block left %q behind:\n%s", gone, after)
		}
	}
	for _, kept := range []string{"# the ceiling I chose", "diff_ceiling: 4096"} {
		if !strings.Contains(after, kept) {
			t.Errorf("%q was dropped along with the surface block:\n%s", kept, after)
		}
	}
	if _, err := os.Stat(agoras); err == nil {
		t.Errorf("resetting the surface block wrote %s, and nothing moves a person's settings for them", agoras)
	}
}
