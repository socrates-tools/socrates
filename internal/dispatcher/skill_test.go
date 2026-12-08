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
	"github.com/socrates-tools/socrates/internal/convention"
	"github.com/socrates-tools/socrates/internal/dispatcher"
	"github.com/socrates-tools/socrates/internal/exit"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/internal/testing/inprocess"
	"github.com/socrates-tools/socrates/review/skill"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func TestOneCommandWritesEveryHostsRenderingWhateverIsOnPath(t *testing.T) {
	place := inprocess.Outside(t)
	t.Setenv("PATH", t.TempDir())

	result := socrates(t, "skill")
	if result.Code != 0 {
		t.Fatalf("socrates skill exited %d: %s\n%s", result.Code, result.Failures, result.Out)
	}

	written := writtenUnder(t, userHome(t))
	for _, one := range allSkills() {
		if written[installedKey(one.Host, one.Name)] != one.Rendered() {
			t.Errorf("socrates skill with no codex on PATH did not write %s for %s as the package renders it", one.Name, one.Host.Name)
		}
		if one.Host.PolicyFile != "" && written[installedPolicyKey(one.Host, one.Name)] != skillkit.PolicyDocument {
			t.Errorf("socrates skill did not write %s beside %s for %s", one.Host.PolicyFile, one.Name, one.Host.Name)
		}
	}
	if len(written) == 0 {
		t.Errorf("socrates skill wrote nothing under the home, and %s is where state is kept", place.Root)
	}
}

func TestOneCommandWritesTheCodexRoleUnderCodexHomeWhereItIsSetAndUnderTheHomeWhereItIsNot(t *testing.T) {
	place := inprocess.Outside(t)

	if result := socrates(t, "implement", "skill"); result.Code != 0 {
		t.Fatalf("socrates implement skill exited %d: %s\n%s", result.Code, result.Failures, result.Out)
	}
	unset := filepath.Join(userHome(t), skillkit.Codex.AgentsDirectory, implementskill.CodexRoleFileName())
	if written := readFile(t, unset); written != implementskill.DefaultCodexRole() {
		t.Errorf("with CODEX_HOME unset the role under ~/.codex/agents is not what the package renders:\n%s", written)
	}

	stated := filepath.Join(t.TempDir(), "not", "yet", "there")
	t.Setenv("CODEX_HOME", stated)
	result := socrates(t, "implement", "skill")
	if result.Code != 0 {
		t.Fatalf("socrates implement skill with CODEX_HOME exited %d: %s\n%s", result.Code, result.Failures, result.Out)
	}
	path := filepath.Join(stated, "agents", implementskill.CodexRoleFileName())
	if !strings.Contains(result.Out, path) {
		t.Errorf("socrates implement skill does not say it wrote %s:\n%s", path, result.Out)
	}
	if written := readFile(t, path); written != implementskill.DefaultCodexRole() {
		t.Errorf("with CODEX_HOME set the role under it is not what the package renders:\n%s", written)
	}
	record := readFile(t, filepath.Join(place.Root, "implement", implementskill.RecordFile))
	if !strings.Contains(record, filepath.Join(stated, "agents")) {
		t.Errorf("the record does not name the Codex agents directory under CODEX_HOME:\n%s", record)
	}
}

func TestOneCommandWritesClaudeCodesRenderingsUnderClaudeConfigDirWhereItIsSetAndNothingUnderTheHome(t *testing.T) {
	place := inprocess.Outside(t)
	stated := filepath.Join(t.TempDir(), "not", "yet", "there")
	t.Setenv("CLAUDE_CONFIG_DIR", stated)

	result := socrates(t, "skill")
	if result.Code != 0 {
		t.Fatalf("socrates skill with CLAUDE_CONFIG_DIR exited %d: %s\n%s", result.Code, result.Failures, result.Out)
	}

	for _, one := range allSkills() {
		if one.Host != skillkit.ClaudeCode {
			continue
		}
		path := filepath.Join(stated, "skills", one.Name, skillkit.FileName)
		if written := readFile(t, path); written != one.Rendered() {
			t.Errorf("with CLAUDE_CONFIG_DIR set %s is not what the package renders for Claude Code", path)
		}
		if !strings.Contains(result.Out, path) {
			t.Errorf("socrates skill does not say it wrote %s:\n%s", path, result.Out)
		}
	}

	agent := filepath.Join(stated, "agents", implementskill.AgentFileName())
	if written := readFile(t, agent); written != implementskill.DefaultDefinition() {
		t.Errorf("with CLAUDE_CONFIG_DIR set %s is not what the package renders", agent)
	}
	if !strings.Contains(result.Out, agent) {
		t.Errorf("socrates skill does not say it wrote %s:\n%s", agent, result.Out)
	}

	if left := writtenIn(t, filepath.Join(userHome(t), filepath.Dir(skillkit.ClaudeCode.SkillsDirectory))); len(left) != 0 {
		t.Errorf("with CLAUDE_CONFIG_DIR set socrates skill still wrote under ~/.claude: %v", sortedKeys(left))
	}

	record := readFile(t, filepath.Join(place.Root, "implement", implementskill.RecordFile))
	if !strings.Contains(record, filepath.Join(stated, "agents")) {
		t.Errorf("the record does not name the Claude Code agents directory under CLAUDE_CONFIG_DIR:\n%s", record)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()

	held, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(held)
}

func TestOneCommandRefusesAnArgument(t *testing.T) {
	inprocess.Outside(t)

	result := socrates(t, "skill", "review")
	if result.Code == 0 {
		t.Fatalf("socrates skill review exited 0:\n%s", result.Out)
	}
	if !strings.Contains(result.Failures, `"review"`) {
		t.Errorf("socrates skill review does not name the argument it refused:\n%s", result.Failures)
	}
	if written := writtenUnder(t, userHome(t)); len(written) != 0 {
		t.Errorf("socrates skill review wrote %v though it was refused", sortedKeys(written))
	}
}

func TestAHostAloneWritesOnlyThatHostsRenderingToItsOwnDirectory(t *testing.T) {
	for _, host := range skillkit.Hosts() {
		t.Run(host.Flag, func(t *testing.T) {
			inprocess.Outside(t)

			for _, namespace := range []string{"design", "review", "implement"} {
				if result := socrates(t, namespace, "skill", "--host", host.Flag); result.Code != 0 {
					t.Fatalf("socrates %s skill --host %s exited %d: %s\n%s", namespace, host.Flag, result.Code, result.Failures, result.Out)
				}
			}

			written := writtenUnder(t, userHome(t))
			for path := range written {
				if !strings.HasPrefix(path, filepath.ToSlash(host.SkillsDirectory)+"/") && !strings.HasPrefix(path, filepath.ToSlash(host.AgentsDirectory)+"/") {
					t.Errorf("--host %s wrote %s, which is not under that host's directories", host.Flag, path)
				}
			}
			for _, one := range allSkills() {
				if one.Host != host {
					continue
				}
				if written[installedKey(host, one.Name)] != one.Rendered() {
					t.Errorf("--host %s did not write %s as the package renders it", host.Flag, one.Name)
				}
			}
		})
	}
}

func TestEverySkillAnyNamespaceInstallsIsInvokedByAPersonOnly(t *testing.T) {
	inprocess.Outside(t)

	installing := 0
	for _, tool := range convention.Tools {
		if !installsATarget(t, tool.Namespace) {
			continue
		}

		for _, host := range skillkit.Hosts() {
			directory := t.TempDir()
			result := socrates(t, tool.Namespace, "skill", "--host", host.Flag, "--to", directory)
			if result.Code != 0 {
				t.Fatalf("socrates %s skill --host %s exited %d: %s\n%s", tool.Namespace, host.Flag, result.Code, result.Failures, result.Out)
			}

			installedHere := 0
			walked := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() || entry.Name() != skillkit.FileName {
					return err
				}
				installedHere++
				if !host.PersonOnly(filepath.Dir(path)) {
					t.Errorf("socrates %s skill --host %s installed %s without %s's person-only switch, so a model could start it", tool.Namespace, host.Flag, path, host.Name)
				}
				return nil
			})
			if walked != nil {
				t.Fatalf("reading what socrates %s skill installed: %v", tool.Namespace, walked)
			}
			if installedHere == 0 {
				t.Errorf("socrates %s skill --host %s offers an install and wrote no %s", tool.Namespace, host.Flag, skillkit.FileName)
			}
			installing += installedHere
		}
	}

	if installing == 0 {
		t.Fatal("no namespace offers a skill command, so this check would pass forever")
	}
}

func allNamespaces() map[string]string {
	combined := map[string]string{}
	maps.Copy(combined, skill.Namespaces)
	maps.Copy(combined, designskill.Namespaces)
	maps.Copy(combined, implementskill.Namespaces)
	return combined
}

func offeredBy(command *cobra.Command) map[string][]string {
	offered := map[string][]string{}
	for _, operation := range command.Commands() {
		operation.InitDefaultHelpFlag()
		var flags []string
		operation.LocalFlags().VisitAll(func(flag *pflag.Flag) { flags = append(flags, "--"+flag.Name) })
		slices.Sort(flags)
		offered[operation.Name()] = flags
	}
	return offered
}

func everySurface(t *testing.T) map[string]map[string][]string {
	t.Helper()

	code := exit.NothingAsked
	root := dispatcher.NewRootCommand(&code)
	namespaces := map[string]*cobra.Command{}
	for _, namespace := range root.Commands() {
		namespaces[namespace.Name()] = namespace
	}
	for _, tool := range convention.Tools {
		if namespaces[tool.Namespace] == nil {
			t.Fatalf("the dispatcher mounts no %s", tool.Namespace)
		}
	}

	return map[string]map[string][]string{
		skill.Name:          offeredBy(namespaces["review"]),
		skill.Surface:       offeredBy(namespaces["agora"]),
		designskill.Name:    offeredBy(namespaces["design"]),
		implementskill.Name: offeredBy(namespaces["implement"]),
	}
}

func TestEveryCommandNamedIsReal(t *testing.T) {
	named := skillkit.Named(allSkills(), allNamespaces())
	if len(named) < 6 {
		t.Fatalf("the skills name %d invocations, and a check that matched almost nothing would pass forever: %v", len(named), named)
	}

	attributed := map[string]int{}
	for _, invocation := range named {
		attributed[invocation.Binary]++
	}
	for _, binary := range slices.Concat(skill.Binaries(), designskill.Binaries(), implementskill.Binaries()) {
		if attributed[binary] == 0 {
			t.Errorf("the skills name nothing of %s, and a binary nothing is attributed to is a binary this check never reads", binary)
		}
	}

	for _, absent := range skillkit.Unavailable(allSkills(), allNamespaces(), everySurface(t)) {
		t.Error(absent)
	}
}
