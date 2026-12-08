package e2e_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/implement/config"
	"github.com/socrates-tools/socrates/implement/skill"
	"github.com/socrates-tools/socrates/internal/exit"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/internal/testing/harness"
)

const implementConcurrencyKey = "concurrency"

func openImplementMenu(session *harness.Session) *harness.Terminal {
	menu := session.TopInATerminal("implement", "configure")
	menu.Await("roles.implementer.effort")
	return menu
}

func installedDefinitionIn(t *testing.T, session *harness.Session) string {
	t.Helper()

	directory := t.TempDir()
	if _, failures, code := session.Top("implement", "skill", "--host", skillkit.ClaudeCode.Flag, "--agents-to", directory); code != exit.NothingAsked {
		t.Fatalf("socrates implement skill exited %d: %s", code, failures)
	}
	return filepath.Join(directory, skill.AgentFileName())
}

func TestImplementConfigureWritesAConfirmedConcurrencyAndConfigReportsItAsSet(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	path := implementConfigurationPath(session)

	menu := openImplementMenu(session)
	menu.MoveTo(implementConcurrencyKey)
	menu.Type(harness.Enter)
	menu.Await("use the default")
	typeValue(menu, "2")
	menu.Await(path)
	menu.Type("q")
	if _, code := menu.Wait(); code != exit.NothingAsked {
		t.Errorf("quitting the menu exited %d, want %d", code, exit.NothingAsked)
	}

	if held := fileAt(t, path); held != "concurrency: 2\n" {
		t.Errorf("the file holds %q, want only the setting that was confirmed", held)
	}
	printed, failures, code := session.Top("implement", "config")
	if code != exit.NothingAsked {
		t.Fatalf("socrates implement config exited %d: %s", code, failures)
	}
	if reported := implementSettingsIn(t, printed)[implementConcurrencyKey]; reported != [2]string{"2", string(config.Set)} {
		t.Errorf("socrates implement config reports concurrency as %v after the menu set it", reported)
	}
}

func TestImplementConfigureRewritesTheInstalledDefinitionAtOnceForAModelAndAnEffort(t *testing.T) {
	t.Parallel()
	session := harness.Start(t)
	path := implementConfigurationPath(session)
	definition := installedDefinitionIn(t, session)

	menu := openImplementMenu(session)
	menu.MoveTo("roles.implementer.model")
	menu.Type(harness.Enter)
	menu.Await("use the default")
	chooseOption(t, menu, "opus")
	menu.Await(path)
	if written := session.File(definition); !strings.Contains(written, "model: opus\n") {
		t.Errorf("the definition does not state the model that was confirmed:\n%s", written)
	}

	menu.MoveTo("roles.implementer.effort")
	menu.Type(harness.Enter)
	menu.Await("use the default")
	chooseOption(t, menu, "max")
	drawn := menu.AwaitSettling()
	menu.Type("q")
	menu.Wait()

	written := session.File(definition)
	for _, want := range []string{"model: opus\n", "effort: max\n"} {
		if !strings.Contains(written, want) {
			t.Errorf("the definition does not state %q:\n%s", want, written)
		}
	}
	if !strings.Contains(drawn, definition) {
		t.Errorf("the menu does not say which definition it rewrote:\n%s", drawn)
	}
	if held := fileAt(t, path); !strings.Contains(held, "model: opus") || !strings.Contains(held, "effort: max") {
		t.Errorf("the file holds %q", held)
	}
}
