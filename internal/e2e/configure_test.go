package e2e_test

import (
	"os"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/exit"
	"github.com/socrates-tools/socrates/internal/testing/harness"
	"github.com/socrates-tools/socrates/review/config"
)

func TestTheMenuListsEverySettingWithTheValueInForce(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)

	menu := session.SocratesInATerminal("configure")
	drawn := menu.Await(everySettingReported[len(everySettingReported)-1])

	for _, key := range everySettingReported {
		if !strings.Contains(drawn, key) {
			t.Errorf("the menu names nothing for %s:\n%s", key, drawn)
		}
	}
	if !strings.Contains(drawn, string(config.Default)) {
		t.Errorf("the menu says of no setting that its value is a default:\n%s", drawn)
	}

	menu.Type("q")
	_, code := menu.Wait()
	if code != exit.NothingAsked {
		t.Errorf("quitting the menu exited %d, want %d", code, exit.NothingAsked)
	}
}

func TestChoosingAReviewerCLIWritesAFileHoldingOnlyThatSetting(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	path := configurationPath(t, session)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		t.Fatalf("clearing the configuration the harness wrote: %v", err)
	}

	menu := session.SocratesInATerminal("configure")
	menu.Await(everySettingReported[0])
	menu.MoveTo("reviewer_cli")
	menu.Type(harness.Enter)
	menu.Await("use the default")

	chooseOption(t, menu, "codex")
	menu.Await("codex")
	menu.Type("q")
	menu.Wait()

	if held := fileAt(t, path); held != "reviewer_cli: codex\n" {
		t.Errorf("the file holds %q, want only the setting that was chosen", held)
	}
}

func TestWithNoTerminalConfigureRefusesAndWritesNothing(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	path := configurationPath(t, session)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		t.Fatalf("clearing the configuration the harness wrote: %v", err)
	}

	printed, failures, code := session.Socrates("configure")
	if code != exit.Unusable {
		t.Fatalf("socrates review configure with no terminal exited %d, want %d:\n%s%s", code, exit.Unusable, printed, failures)
	}
	if !strings.Contains(failures, "socrates review config") {
		t.Errorf("the refusal does not name the command that reads settings without a terminal: %s", failures)
	}
	for _, library := range []string{"bubbletea", "charm", "tea", "ultraviolet"} {
		if strings.Contains(strings.ToLower(failures), library) {
			t.Errorf("the refusal names %s, which is a dependency the person never chose: %s", library, failures)
		}
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("a refused socrates review configure created %s", path)
	}
}

func chooseOption(t *testing.T, menu *harness.Terminal, label string) {
	t.Helper()

	for range 20 {
		drawn := menu.AwaitSettling()
		if strings.HasPrefix(harness.Under(drawn), label) {
			menu.Type(harness.Enter)
			return
		}
		menu.Type(harness.Down)
	}
	t.Fatalf("the cursor never reached %q, and the screen reads:\n%s", label, menu.Drawn())
}

func typeValue(menu *harness.Terminal, value string) {
	menu.Type(strings.Repeat("\x7f", 40))
	menu.AwaitSettling()
	menu.Type(value)
	menu.AwaitSettling()
	menu.Type(harness.Enter)
}

func fileAt(t *testing.T, path string) string {
	t.Helper()

	held, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(held)
}
