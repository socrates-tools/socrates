package skill_test

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/review/skill"
)

func TestProseNamingTheProductIsNotAnInvocation(t *testing.T) {
	common := []string{
		"agora end",
		"agora poll",
		"agora serve",
		"socrates-review begin",
		"socrates-review continue",
		"socrates-review findings",
		"socrates-review respond",
		"socrates-review status",
		"socrates-review watch",
	}

	for _, host := range []skillkit.Host{skillkit.ClaudeCode, skillkit.Codex} {
		var commands []string
		for _, named := range skillkit.Named(skill.For(host), skill.Namespaces) {
			attributed := named.Binary + " " + named.Command
			if !slices.Contains(commands, attributed) {
				commands = append(commands, attributed)
			}
		}
		slices.Sort(commands)

		if diff := cmp.Diff(common, commands); diff != "" {
			t.Errorf("the commands the skill is read to name on %s differ (-want +got):\n%s\na prose sentence about socrates is not an invocation, and an invocation is written as code", host.Name, diff)
		}
	}
}
