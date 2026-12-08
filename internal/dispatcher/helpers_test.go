package dispatcher_test

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	designskill "github.com/socrates-tools/socrates/design/skill"
	implementskill "github.com/socrates-tools/socrates/implement/skill"
	"github.com/socrates-tools/socrates/internal/dispatcher"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/internal/testing/inprocess"
	"github.com/socrates-tools/socrates/review/skill"
)

func socrates(t *testing.T, arguments ...string) inprocess.Result {
	t.Helper()
	return inprocess.Run(t, dispatcher.NewRootCommand, arguments...)
}

func allSkills() []skillkit.Skill {
	return slices.Concat(skill.All(), designskill.All(), implementskill.All())
}

func userHome(t *testing.T) string {
	t.Helper()

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("locating the home: %v", err)
	}
	return home
}

func installedKey(host skillkit.Host, name string) string {
	return filepath.ToSlash(filepath.Join(host.SkillsDirectory, name, skillkit.FileName))
}

func installedAgentKey(host skillkit.Host) string {
	return filepath.ToSlash(filepath.Join(host.AgentsDirectory, implementskill.AgentFileNameFor(host)))
}

func installedPolicyKey(host skillkit.Host, name string) string {
	return filepath.ToSlash(filepath.Join(host.SkillsDirectory, name, host.PolicyFile))
}

func hostRoots() []string {
	var roots []string
	for _, host := range skillkit.Hosts() {
		for _, directory := range []string{host.SkillsDirectory, host.AgentsDirectory} {
			if root := filepath.Dir(directory); !slices.Contains(roots, root) {
				roots = append(roots, root)
			}
		}
	}
	return roots
}

func writtenIn(t *testing.T, root string) map[string]string {
	t.Helper()

	written := map[string]string{}
	walked := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		written[filepath.ToSlash(relative)] = string(content)
		return nil
	})
	if walked != nil && !os.IsNotExist(walked) {
		t.Fatalf("reading what was written under %s: %v", root, walked)
	}
	return written
}

func writtenUnder(t *testing.T, home string) map[string]string {
	t.Helper()

	written := map[string]string{}
	for _, relativeRoot := range hostRoots() {
		for path, content := range writtenIn(t, filepath.Join(home, relativeRoot)) {
			written[filepath.ToSlash(filepath.Join(relativeRoot, path))] = content
		}
	}
	return written
}

func installsATarget(t *testing.T, namespace string) bool {
	t.Helper()

	help := socrates(t, namespace, "skill", "--help")
	return help.Code == 0 && strings.Contains(help.Out, "\n      --to ")
}

func sortedKeys(written map[string]string) []string {
	return slices.Sorted(maps.Keys(written))
}
