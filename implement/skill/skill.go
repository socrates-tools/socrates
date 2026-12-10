package skill

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/socrates-tools/socrates/implement/config"
	"github.com/socrates-tools/socrates/internal/refusal"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
)

const (
	Name = "socrates-implement"

	AdvisorName = "socrates-advisor"

	AgentName           = "socrates-implementer"
	AgentFileSuffix     = ".md"
	CodexRoleFileSuffix = ".toml"
)

var (
	OverseerCeilings = skillkit.Ceilings{skillkit.ClaudeCode: 15959, skillkit.Codex: 16687}
	AgentCeilings    = skillkit.Ceilings{skillkit.ClaudeCode: 2227, skillkit.Codex: 2245}
	AdvisorCeilings  = skillkit.Ceilings{skillkit.ClaudeCode: 2593, skillkit.Codex: 2599}
)

var Namespaces = map[string]string{"implement": Name, "review": "socrates-review"}

func Binaries() []string {
	return []string{Name}
}

func Document(host skillkit.Host) string {
	wording := wordingFor(host)
	parts := []string{skillkit.FrontMatter(host, Name, description), purpose, hostSection(host), theWritesNoCodeSection,
		fmt.Sprintf(startingSection, wording.noun, wording.verb), theDefaultBranchSection, theChangesBranchSection, theFrontierSection,
		fmt.Sprintf(worktreesSection, wording.startsTheImplementer), fmt.Sprintf(theAdvisorSection, wording.startsTheAdvisor), theReviewSection,
		fmt.Sprintf(landingSection, wording.runsTheVerification), theStatusSection, theResumingSection,
		fmt.Sprintf(personSection, wording.implementersRun), fmt.Sprintf(theLastReadSection, host.Flag, wording.runsTheReview), installingElsewhere(host)}
	return skillkit.Assembled(parts...)
}

type hostWording struct {
	noun, verb, startsTheImplementer, startsTheAdvisor, runsTheVerification, implementersRun, runsTheReview string
}

func wordingFor(host skillkit.Host) hostWording {
	if host == skillkit.Codex {
		return hostWording{codexNoun, codexVerb, codexStartsTheImplementer, codexStartsTheAdvisor, codexRunsTheVerification, codexImplementersRun, codexRunsTheReview}
	}
	return hostWording{claudeCodeNoun, claudeCodeVerb, claudeCodeStartsTheImplementer, claudeCodeStartsTheAdvisor, claudeCodeRunsTheVerification, claudeCodeImplementersRun, claudeCodeRunsTheReview}
}

func hostSection(host skillkit.Host) string {
	if host != skillkit.Codex {
		return ""
	}
	return fmt.Sprintf(codexSection, host.Delegation)
}

func installingElsewhere(host skillkit.Host) string {
	return fmt.Sprintf(installingElsewhereTemplate, host.SkillsLocation(), AgentKind(host), host.AgentsLocation(), host.Flag)
}

func AgentKind(host skillkit.Host) string {
	return agentKinds[host]
}

func For(host skillkit.Host) []skillkit.Skill {
	return []skillkit.Skill{{Name: Name, Host: host, Document: Document, Ceiling: OverseerCeilings.For(host)}}
}

func All() []skillkit.Skill {
	var every []skillkit.Skill
	for _, host := range skillkit.Hosts() {
		every = append(every, For(host)...)
	}
	return every
}

func AgentFileName() string {
	return AgentName + AgentFileSuffix
}

func CodexRoleFileName() string {
	return AgentName + CodexRoleFileSuffix
}

func AgentFileNameFor(host skillkit.Host) string {
	if host == skillkit.Codex {
		return CodexRoleFileName()
	}
	return AgentFileName()
}

func AdvisorFileName() string {
	return AdvisorName + AgentFileSuffix
}

func AdvisorCodexRoleFileName() string {
	return AdvisorName + CodexRoleFileSuffix
}

func AdvisorFileNameFor(host skillkit.Host) string {
	if host == skillkit.Codex {
		return AdvisorCodexRoleFileName()
	}
	return AdvisorFileName()
}

func Definition(model, effort string) string {
	return definition(AgentName, agentDescription, model, effort, "", standingInstructions)
}

func AdvisorDefinition(model, effort string) string {
	return definition(AdvisorName, advisorDescription, model, effort, advisorTools, advisorInstructions)
}

func definition(name, description, model, effort, tools, instructions string) string {
	front := "---\n" +
		"name: " + name + "\n" +
		"description: " + description + "\n" +
		"model: " + model + "\n" +
		"effort: " + effort + "\n" +
		"background: true\n"
	if tools != "" {
		front += "tools: " + tools + "\n"
	}
	return front + "---\n\n" + instructions + "\n"
}

func CodexRole(model, effort string) string {
	return codexRole(AgentName, agentDescription, model, effort, standingInstructions)
}

func AdvisorCodexRole(model, effort string) string {
	return codexRole(AdvisorName, advisorDescription, model, effort, advisorInstructions)
}

func codexRole(name, description, model, effort, instructions string) string {
	lines := []string{
		"name = " + strconv.Quote(name),
		"description = " + strconv.Quote(description),
	}
	if model != "" {
		lines = append(lines, "model = "+strconv.Quote(model))
	}
	lines = append(lines,
		"model_reasoning_effort = "+strconv.Quote(effort),
		"developer_instructions = '''",
		instructions,
		"'''",
	)
	return strings.Join(lines, "\n") + "\n"
}

func DefaultDefinition() string {
	return Definition(config.DefaultModel, config.DefaultEffort)
}

func DefaultCodexRole() string {
	return CodexRole("", config.DefaultCodexEffort)
}

func DefaultAdvisorDefinition() string {
	return AdvisorDefinition(config.DefaultAdvisorModel, config.DefaultAdvisorEffort)
}

func DefaultAdvisorCodexRole() string {
	return AdvisorCodexRole(config.DefaultAdvisorCodexModel, config.DefaultAdvisorCodexEffort)
}

func AdvisorDefinitionFor(stated config.Config) string {
	role := stated.Advisor()
	return AdvisorDefinition(role.Model, role.Effort)
}

func AdvisorCodexRoleFor(stated config.Config) string {
	role := stated.CodexAdvisor()
	return AdvisorCodexRole(role.Model, role.Effort)
}

func DefinitionFor(stated config.Config) string {
	role := stated.Implementer()
	return Definition(role.Model, role.Effort)
}

func CodexRoleFor(stated config.Config) string {
	role := stated.CodexImplementer()
	return CodexRole(role.Model, role.Effort)
}

func AgentsDirectory(host skillkit.Host) (string, error) {
	if stated := host.ConfigurationStated(); stated != "" {
		return filepath.Join(stated, filepath.Base(host.AgentsDirectory)), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", refusal.Wrapping(err, noHomeDirectory, err)
	}
	return AgentsDirectoryUnder(host, home), nil
}

func AgentsDirectoryUnder(host skillkit.Host, home string) string {
	return host.AgentsDirectoryUnder(home)
}

func defaultAgentFor(host skillkit.Host) string {
	if host == skillkit.Codex {
		return DefaultCodexRole()
	}
	return DefaultDefinition()
}

func defaultAdvisorFor(host skillkit.Host) string {
	if host == skillkit.Codex {
		return DefaultAdvisorCodexRole()
	}
	return DefaultAdvisorDefinition()
}

func WithAgentFiles() []skillkit.Skill {
	every := All()
	for _, host := range skillkit.Hosts() {
		every = append(every,
			skillkit.Skill{Name: AgentName, Host: host, Document: defaultAgentFor, Ceiling: AgentCeilings.For(host)},
			skillkit.Skill{Name: AdvisorName, Host: host, Document: defaultAdvisorFor, Ceiling: AdvisorCeilings.For(host)})
	}
	return every
}

func agentFor(host skillkit.Host, stated config.Config) string {
	if host == skillkit.Codex {
		return CodexRoleFor(stated)
	}
	return DefinitionFor(stated)
}

func advisorFor(host skillkit.Host, stated config.Config) string {
	if host == skillkit.Codex {
		return AdvisorCodexRoleFor(stated)
	}
	return AdvisorDefinitionFor(stated)
}

func writeAgent(host skillkit.Host, directory string, stated config.Config) (string, error) {
	return writeFile(directory, AgentFileNameFor(host), agentFor(host, stated))
}

func writeAdvisor(host skillkit.Host, directory string, stated config.Config) (string, error) {
	return writeFile(directory, AdvisorFileNameFor(host), advisorFor(host, stated))
}

func writeFile(directory, name, content string) (string, error) {
	path := filepath.Join(directory, name)

	if err := os.MkdirAll(directory, 0o755); err != nil {
		return "", refusal.Wrapping(err, theDefinitionCannotBeWritten, path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", refusal.Wrapping(err, theDefinitionCannotBeWritten, path, err)
	}
	return path, nil
}

func Install(host skillkit.Host, directory string, stated config.Config) (string, error) {
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return "", refusal.Wrapping(err, theTargetCannotBeMadeAbsolute, directory, err)
	}

	path, err := writeAgent(host, absolute, stated)
	if err != nil {
		return "", err
	}
	if err := Record(host, absolute); err != nil {
		return "", err
	}
	return path, nil
}

func InstallAdvisor(host skillkit.Host, directory string, stated config.Config) (string, error) {
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return "", refusal.Wrapping(err, theTargetCannotBeMadeAbsolute, directory, err)
	}
	return writeAdvisor(host, absolute, stated)
}

func Reinstall(host skillkit.Host, stated config.Config) (string, bool, error) {
	directory, installed, err := Recorded(host)
	if err != nil || !installed {
		return "", false, err
	}
	path, err := writeAgent(host, directory, stated)
	return path, err == nil, err
}

func ReinstallAdvisor(host skillkit.Host, stated config.Config) (string, bool, error) {
	directory, installed, err := Recorded(host)
	if err != nil || !installed {
		return "", false, err
	}
	if _, err := os.Stat(filepath.Join(directory, AdvisorFileNameFor(host))); errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	} else if err != nil {
		return "", false, refusal.Wrapping(err, theDefinitionCannotBeWritten, directory, err)
	}
	path, err := writeAdvisor(host, directory, stated)
	return path, err == nil, err
}
