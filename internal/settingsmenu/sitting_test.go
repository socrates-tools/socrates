package settingsmenu

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func twoSettings(path string) Definition {
	definition := fakeDefinition(path)
	definition.Settings = func(string) ([]Setting, error) {
		return []Setting{
			{Key: "mode", Value: "plain", Source: "default", Default: "plain", Choices: []string{"plain", "fancy"}},
			{Key: "ceiling", Value: "4096", Source: "default"},
		}, nil
	}
	return definition
}

func press(sitting *Sitting, codes ...rune) {
	for _, code := range codes {
		sitting.Press(tea.Key{Code: code})
	}
}

func TestTheCursorWrapsAroundTheSettingsInBothDirections(t *testing.T) {
	sitting, err := Sit(twoSettings(filepath.Join(t.TempDir(), "config.yaml")), 80)
	if err != nil {
		t.Fatalf("opening the menu: %v", err)
	}

	press(sitting, tea.KeyUp)
	if !strings.Contains(sitting.Drawn(), "> ceiling") {
		t.Errorf("up from the first setting did not wrap to the last:\n%s", sitting.Drawn())
	}
	press(sitting, tea.KeyDown)
	if !strings.Contains(sitting.Drawn(), "> mode") {
		t.Errorf("down from the last setting did not wrap to the first:\n%s", sitting.Drawn())
	}
}

func TestInterruptingLeavesTheMenuFromTheListAndFromAChoice(t *testing.T) {
	interrupt := tea.Key{Code: 'c', Mod: tea.ModCtrl}

	listed, err := Sit(twoSettings(filepath.Join(t.TempDir(), "config.yaml")), 80)
	if err != nil {
		t.Fatalf("opening the menu: %v", err)
	}
	listed.Press(interrupt)
	if !listed.Left() {
		t.Error("ctrl+c did not leave the list of settings")
	}

	choosing, err := Sit(twoSettings(filepath.Join(t.TempDir(), "config.yaml")), 80)
	if err != nil {
		t.Fatalf("opening the menu: %v", err)
	}
	press(choosing, tea.KeyEnter)
	choosing.Press(interrupt)
	if !choosing.Left() {
		t.Error("ctrl+c did not leave a setting's choices")
	}
}

func TestEscapeInTheListOfSettingsDoesNotLeaveTheMenu(t *testing.T) {
	sitting, err := Sit(twoSettings(filepath.Join(t.TempDir(), "config.yaml")), 80)
	if err != nil {
		t.Fatalf("opening the menu: %v", err)
	}

	press(sitting, tea.KeyEsc)

	if sitting.Left() {
		t.Error("escape left a menu whose key to quit is q")
	}
}

func TestAChoiceIsWrittenAndTheDefinitionsSentenceFollowsIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	sitting, err := Sit(twoSettings(path), 200)
	if err != nil {
		t.Fatalf("opening the menu: %v", err)
	}

	press(sitting, tea.KeyEnter, tea.KeyDown, tea.KeyEnter)

	held, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading what the menu wrote: %v", err)
	}
	if string(held) != "mode: fancy\n" {
		t.Errorf("the file holds %q, want only the choice", held)
	}
	drawn := sitting.Drawn()
	if !strings.Contains(drawn, "mode set to fancy in "+path) || !strings.Contains(drawn, "Read from now on.") {
		t.Errorf("the menu does not confirm the choice and say when it is read:\n%s", drawn)
	}
}

func TestAValueTheDefinitionsValidatorRefusesIsRefusedBeforeTheFileIsTouchedAndStaysInTheField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	definition := twoSettings(path)
	definition.Validate = func(setting Setting, value string) error {
		return errors.New(setting.Key + " refuses " + value)
	}
	sitting, err := Sit(definition, 200)
	if err != nil {
		t.Fatalf("opening the menu: %v", err)
	}

	press(sitting, tea.KeyDown, tea.KeyEnter)
	sitting.Type("7")
	press(sitting, tea.KeyEnter)

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("a refused value created %s", path)
	}
	drawn := sitting.Drawn()
	if !strings.Contains(drawn, "ceiling refuses 40967") || !strings.Contains(drawn, "> 40967_") {
		t.Errorf("the refusal is not said beside the field still holding what was typed:\n%s", drawn)
	}
}

func TestAWriteThatFailsEndsTheSittingWithTheFailureForItsCaller(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "config.yaml")
	sitting, err := Sit(twoSettings(path), 80)
	if err != nil {
		t.Fatalf("opening the menu: %v", err)
	}
	if err := os.Chmod(directory, 0o555); err != nil {
		t.Fatalf("taking write permission off %s: %v", directory, err)
	}
	t.Cleanup(func() { _ = os.Chmod(directory, 0o755) })

	press(sitting, tea.KeyEnter, tea.KeyDown, tea.KeyEnter)

	if !sitting.Left() || sitting.Failure() == nil {
		t.Errorf("a write that could not happen left the sitting open (%v) with failure %v", !sitting.Left(), sitting.Failure())
	}
}
