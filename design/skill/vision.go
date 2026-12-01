package skill

import (
	"fmt"

	"github.com/socrates-tools/socrates/internal/skill"
)

const VisionName = "socrates-vision"

func VisionDocument(host skill.Host) string {
	return assembled(skill.FrontMatter(host, VisionName, visionDescription), visionPurpose, host.Guidance(visionPage, false), theReadingSection, theMiningSection, theDraftingSection, theHypotheticalsSection,
		visionRoundSection, theFoldingSection, theWritingItSection, visionInstallingElsewhere(host))
}

func visionInstallingElsewhere(host skill.Host) string {
	return fmt.Sprintf(visionInstallingElsewhereTemplate, host.SkillsLocation(), host.Flag)
}
