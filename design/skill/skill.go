package skill

import (
	"fmt"

	"github.com/socrates-tools/socrates/internal/skill"
)

const (
	Name    = "socrates-design"
	Surface = "agora"
)

var (
	Ceilings         = skill.Ceilings{skill.ClaudeCode: 15720, skill.Codex: 16219}
	TicketsCeilings  = skill.Ceilings{skill.ClaudeCode: 10596, skill.Codex: 10929}
	RefactorCeilings = skill.Ceilings{skill.ClaudeCode: 3950, skill.Codex: 4150}
	VisionCeilings   = skill.Ceilings{skill.ClaudeCode: 10880, skill.Codex: 11212}
)

var Namespaces = map[string]string{
	"design": Name,
	"agora":  Surface,
}

func Binaries() []string {
	return []string{Name, Surface}
}

func Document(host skill.Host) string {
	return assembled(skill.FrontMatter(host, Name, description), purpose, host.Guidance(designPage, true), theRoundsSection, pageTemplate, theSettledSection, theFactsSection,
		theVisionSection, theGlossarySection, theSeamsSection, theSpecSection, theDecisionsSection, fmt.Sprintf(theFrontierEmptiesSection, host.Starts(TicketsName)), theEndingSection, installingElsewhere(host))
}

func assembled(parts ...string) string {
	return skill.Assembled(parts...)
}

func installingElsewhere(host skill.Host) string {
	return fmt.Sprintf(installingElsewhereTemplate, host.SkillsLocation(), host.Flag)
}

func For(host skill.Host) []skill.Skill {
	return []skill.Skill{
		{Name: Name, Host: host, Document: Document, Ceiling: Ceilings.For(host)},
		{Name: TicketsName, Host: host, Document: TicketsDocument, Ceiling: TicketsCeilings.For(host)},
		{Name: RefactorName, Host: host, Document: RefactorDocument, Ceiling: RefactorCeilings.For(host)},
		{Name: VisionName, Host: host, Document: VisionDocument, Ceiling: VisionCeilings.For(host)},
	}
}

func All() []skill.Skill {
	var every []skill.Skill
	for _, host := range skill.Hosts() {
		every = append(every, For(host)...)
	}
	return every
}
