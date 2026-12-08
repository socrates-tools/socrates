package menu

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/socrates-tools/socrates/internal/settingsmenu"
)

const (
	width       = 100
	cursor      = "> "
	mostRows    = 40
	mostPresses = 40
	listHint    = "enter to choose"
)

var wrappedOnto = regexp.MustCompile(`\n *`)

type Menu struct {
	*settingsmenu.Sitting
	t *testing.T
}

func Open(t *testing.T, definition settingsmenu.Definition) *Menu {
	t.Helper()

	sitting, err := settingsmenu.Sit(definition, width)
	if err != nil {
		t.Fatalf("opening the menu: %v", err)
	}
	return &Menu{Sitting: sitting, t: t}
}

func (m *Menu) Down() {
	m.Press(tea.Key{Code: tea.KeyDown})
}

func (m *Menu) Up() {
	m.Press(tea.Key{Code: tea.KeyUp})
}

func (m *Menu) Enter() {
	m.Press(tea.Key{Code: tea.KeyEnter})
}

func (m *Menu) Escape() {
	m.Press(tea.Key{Code: tea.KeyEsc})
}

func (m *Menu) Quit() {
	m.Type("q")
}

func (m *Menu) Interrupt() {
	m.Press(tea.Key{Code: 'c', Mod: tea.ModCtrl})
}

func (m *Menu) MoveTo(named string) string {
	m.t.Helper()

	for range mostRows {
		drawn := m.Drawn()
		if strings.HasPrefix(Under(drawn), named) {
			return drawn
		}
		m.Down()
	}
	m.t.Fatalf("the cursor never reached %s, and the menu reads:\n%s", named, m.Drawn())
	return ""
}

func (m *Menu) Choose(label string) {
	m.t.Helper()

	for range mostRows {
		if strings.HasPrefix(Under(m.Drawn()), label) {
			m.Enter()
			return
		}
		m.Down()
	}
	m.t.Fatalf("the cursor never reached %q, and the menu reads:\n%s", label, m.Drawn())
}

func (m *Menu) TypeValue(value string) {
	m.t.Helper()

	m.ClearField()
	m.Type(value)
	m.Enter()
}

func (m *Menu) ClearField() {
	for range mostPresses {
		m.Press(tea.Key{Code: tea.KeyBackspace})
	}
}

func (m *Menu) Open(key string) string {
	m.t.Helper()

	m.MoveTo(key)
	m.Enter()
	return m.Drawn()
}

func Under(drawn string) string {
	for line := range strings.SplitSeq(drawn, "\n") {
		if after, marked := strings.CutPrefix(line, cursor); marked {
			return strings.TrimSpace(after)
		}
	}
	return ""
}

func Row(drawn, key string) (value, source string, found bool) {
	for line := range strings.SplitSeq(drawn, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == ">" {
			fields = fields[1:]
		}
		if len(fields) < 2 || fields[0] != key {
			continue
		}
		last := fields[len(fields)-1]
		if last != "set" && last != "default" {
			continue
		}
		return strings.Join(fields[1:len(fields)-1], " "), last, true
	}
	return "", "", false
}

func OptionsIn(drawn string) []string {
	var offered []string
	for line := range strings.SplitSeq(drawn, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "(") {
			continue
		}
		if after, marked := strings.CutPrefix(line, cursor); marked {
			offered = append(offered, strings.TrimSpace(after))
			continue
		}
		if strings.HasPrefix(line, "  ") {
			offered = append(offered, trimmed)
		}
	}
	return offered
}

func FieldIn(drawn string) string {
	return strings.TrimSuffix(Under(drawn), "_")
}

func DefaultNamedIn(drawn string) string {
	for _, offered := range OptionsIn(drawn) {
		if inside, is := strings.CutPrefix(offered, "use the default ("); is {
			return strings.TrimSuffix(inside, ")")
		}
	}
	return ""
}

func OffersAList(drawn string) bool {
	return strings.Contains(drawn, listHint)
}

func AsOneLine(drawn string) string {
	return wrappedOnto.ReplaceAllString(drawn, "")
}

func FileAt(t *testing.T, path string) string {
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

func Write(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating the directory of %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
}
