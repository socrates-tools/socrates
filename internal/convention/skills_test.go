package convention_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	designskill "github.com/socrates-tools/socrates/design/skill"
	implementskill "github.com/socrates-tools/socrates/implement/skill"
	"github.com/socrates-tools/socrates/internal/convention"
	"github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/internal/testing/source"
	reviewskill "github.com/socrates-tools/socrates/review/skill"
)

func TestEverySocratesSkillAnyNamespaceShipsIsInvokedByAPersonOnly(t *testing.T) {
	invocable, err := convention.SkillsAModelCouldInvoke(source.Root(t))
	if err != nil {
		t.Fatalf("reading the committed skills: %v", err)
	}

	for _, one := range invocable {
		t.Errorf("%s for %s does not hold that host's person-only switch, so a model could start it", one.Name, one.Host.Name)
	}
}

func writeCommittedSkill(t *testing.T, root string, host skill.Host, name, document string) {
	t.Helper()
	directory := filepath.Join(host.SkillsDirectoryUnder(root), name)
	writePackaged(t, filepath.Join(directory, skill.FileName), document)
	if host.PolicyFile != "" && document != "" {
		writePackaged(t, filepath.Join(directory, host.PolicyFile), skill.PolicyDocument)
	}
}

func everyHostHoldsNothing(t *testing.T, root string) {
	t.Helper()
	for _, host := range skill.Hosts() {
		if err := os.MkdirAll(host.SkillsDirectoryUnder(root), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func TestASkillOfAnyNamespaceWithoutTheFieldIsReported(t *testing.T) {
	root := t.TempDir()
	everyHostHoldsNothing(t, root)
	writeCommittedSkill(t, root, skill.ClaudeCode, "socrates-new", "---\nname: socrates-new\ndescription: x\n---\n\n# body\n")
	writeCommittedSkill(t, root, skill.ClaudeCode, "socrates-held", skill.FrontMatter(skill.ClaudeCode, "socrates-held", "x")+"\n")

	invocable, err := convention.SkillsAModelCouldInvoke(root)
	if err != nil {
		t.Fatalf("reading the committed skills: %v", err)
	}
	if len(invocable) != 1 || invocable[0].Name != "socrates-new" || invocable[0].Host != skill.ClaudeCode {
		t.Fatalf("the check reported %v, want only socrates-new for Claude Code", invocable)
	}
}

func TestACodexSkillWithoutItsPolicyIsReportedAndOneWithItIsNot(t *testing.T) {
	root := t.TempDir()
	everyHostHoldsNothing(t, root)
	writeCommittedSkill(t, root, skill.Codex, "socrates-held", skill.FrontMatter(skill.Codex, "socrates-held", "x")+"\n")
	writeCommittedSkill(t, root, skill.Codex, "socrates-open", skill.FrontMatter(skill.Codex, "socrates-open", "x")+"\n")
	if err := os.Remove(filepath.Join(skill.Codex.SkillsDirectoryUnder(root), "socrates-open", skill.Codex.PolicyFile)); err != nil {
		t.Fatal(err)
	}

	invocable, err := convention.SkillsAModelCouldInvoke(root)
	if err != nil {
		t.Fatalf("reading the committed skills: %v", err)
	}
	if len(invocable) != 1 || invocable[0].Name != "socrates-open" || invocable[0].Host != skill.Codex {
		t.Fatalf("the check reported %v, want only socrates-open for Codex", invocable)
	}
}

func TestTheFieldInTheBodyOfASkillDoesNotCountAsFrontMatter(t *testing.T) {
	root := t.TempDir()
	everyHostHoldsNothing(t, root)
	writeCommittedSkill(t, root, skill.ClaudeCode, "socrates-body", "---\nname: socrates-body\n---\n\n"+skill.ClaudeCode.PersonOnlyField+"\n")

	invocable, err := convention.SkillsAModelCouldInvoke(root)
	if err != nil {
		t.Fatalf("reading the committed skills: %v", err)
	}
	if len(invocable) != 1 {
		t.Fatalf("the check reported %v, want socrates-body", invocable)
	}
}

func TestASkillOutsideTheSocratesNamesIsLeftAlone(t *testing.T) {
	root := t.TempDir()
	everyHostHoldsNothing(t, root)
	for _, host := range skill.Hosts() {
		writeCommittedSkill(t, root, host, "release", "---\nname: release\n---\n")
	}

	invocable, err := convention.SkillsAModelCouldInvoke(root)
	if err != nil {
		t.Fatalf("reading the committed skills: %v", err)
	}
	if len(invocable) != 0 {
		t.Fatalf("the check reported %v", invocable)
	}
}

func TestAHostWhoseSkillsCannotBeReadFailsTheCheckRatherThanPassingIt(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(skill.ClaudeCode.SkillsDirectoryUnder(root), 0o755); err != nil {
		t.Fatal(err)
	}

	if _, err := convention.SkillsAModelCouldInvoke(root); err == nil {
		t.Fatal("a root with no skills directory for Codex was read as holding nothing a model could invoke")
	}
}

func shippedSkills() []skill.Skill {
	return slices.Concat(reviewskill.All(), designskill.All(), implementskill.All())
}

func shippedSkillsThatServeAPage() []skill.Skill {
	var serving []skill.Skill
	for _, one := range shippedSkills() {
		if strings.Contains(one.Rendered(), "socrates agora serve") {
			serving = append(serving, one)
		}
	}
	return serving
}

func TestEveryHostsFrontMatterCarriesItsOwnKeysAndNoOthers(t *testing.T) {
	for _, one := range shippedSkills() {
		front, _, found := strings.Cut(strings.TrimPrefix(one.Rendered(), "---\n"), "\n---\n")
		if !found {
			t.Fatalf("%s for %s has no front matter", one.Name, one.Host.Name)
		}

		var keys []string
		for _, line := range strings.Split(front, "\n") {
			key, _, _ := strings.Cut(line, ":")
			keys = append(keys, key)
		}

		want := []string{"name", "description"}
		if one.Host.PersonOnlyField != "" {
			key, _, _ := strings.Cut(one.Host.PersonOnlyField, ":")
			want = append(want, key)
		}
		if !slices.Equal(keys, want) {
			t.Errorf("%s for %s has front matter keys %v, want %v", one.Name, one.Host.Name, keys, want)
		}
	}
}

func TestEveryCodexRenderingThatServesAPageEscalatesServePollAndEnd(t *testing.T) {
	var checked int
	for _, one := range shippedSkillsThatServeAPage() {
		if one.Host != skill.Codex {
			continue
		}
		checked++
		for _, want := range []string{"sandbox_permissions", "require_escalated", "socrates agora serve", "socrates agora poll", "socrates agora end", "justification"} {
			if !strings.Contains(one.Rendered(), want) {
				t.Errorf("%s for Codex serves a page and does not say %q", one.Name, want)
			}
		}
	}
	if checked != 5 {
		t.Errorf("%d Codex renderings serve a page, want the five design, tickets, vision, review and review handover", checked)
	}
}

func TestEveryCodexRenderingThatDelegatesStartsAgentsWithSpawnAgentAndCollectsThemWithWaitAgent(t *testing.T) {
	delegating := 0
	for _, one := range shippedSkillsThatServeAPage() {
		if one.Host != skill.Codex || !strings.Contains(one.Rendered(), "subagent") {
			continue
		}
		delegating++
		for _, want := range []string{"spawn_agent", "wait_agent", "answer the person between"} {
			if !strings.Contains(one.Rendered(), want) {
				t.Errorf("%s for Codex sends work to a subagent and does not say %q", one.Name, want)
			}
		}
	}
	if delegating == 0 {
		t.Error("no Codex rendering sends work to a subagent, so this check would pass forever")
	}
}

func TestNoClaudeCodeRenderingNamesCodexsEscalationOrAgentCalls(t *testing.T) {
	for _, one := range shippedSkills() {
		if one.Host != skill.ClaudeCode {
			continue
		}
		for _, unsaid := range []string{"require_escalated", "spawn_agent", "wait_agent"} {
			if strings.Contains(one.Rendered(), unsaid) {
				t.Errorf("%s for Claude Code names %q, which is Codex's", one.Name, unsaid)
			}
		}
	}
}

func TestNoCodexRenderingThatServesAPageDescribesBackgroundWork(t *testing.T) {
	for _, one := range shippedSkillsThatServeAPage() {
		if one.Host == skill.Codex && strings.Contains(strings.ToLower(one.Rendered()), "background") {
			t.Errorf("%s for Codex describes work in the background, which is Claude Code's", one.Name)
		}
	}
}

func TestEveryCodexRenderingThatServesAPageTellsTheSessionToInvokeNoSkill(t *testing.T) {
	for _, one := range shippedSkillsThatServeAPage() {
		if one.Host == skill.Codex && !strings.Contains(one.Rendered(), "Invoke no skill") {
			t.Errorf("%s for Codex does not tell the session to invoke no skill", one.Name)
		}
	}
}
