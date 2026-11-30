package skill

const (
	noSuchBinary  = "the skill names %s %s, and this repository builds no binary called %s"
	noSuchCommand = "the skill names %s %s, and %s offers no such command"
	noSuchFlag    = "the skill names %s %s %s, and that command offers no such flag"

	skillOnAHost = "%s on %s"

	theSkillIsTooLarge   = "the skill renders %d bytes and its ceiling is %d: every session that reads it reads all of it, so move the reasoning for a rule into docs/adr/ rather than raising this"
	theSkillHasNoCeiling = "%s states no ceiling, so nothing bounds what every session that reads it reads"

	theTargetCannotBeWritten = "the skill could not be written to %s: %s. Name a directory you can write with %s --host <host> --to"

	installedForAPerson = "the %s skill is at %s, and only a person starts it, by typing %s"

	aDirectoryNeedsAHost = "--%s names a directory, and the directory holds one host's rendering. Choose whose with --%s, as %s"
	noSuchHost           = "--%s %q names no host. Use %s"

	hostFlagStated = "--%s %s"
	hostFlagsJoin  = " or "

	hostUsage = "write only the rendering for this host, %s, to its own directory, instead of every host's"

	locationUnderAVariable = "|$%s/%s|, or |~/%s| where it is unset"
	locationUnderTheHome   = "|~/%s|"

	noHomeDirectory = "the skill installs under a home directory by default, and none could be found: %s. Name a directory to write it to with %s --host and --to"
)

const (
	guidanceHeading = "## On %s"

	escalatesThePage = `Run |socrates agora serve|, |socrates agora poll| and |socrates agora end| outside the sandbox, which denies the loopback port the page is served on: call each with |sandbox_permissions| set to |require_escalated| and a one-line |justification| naming the page, which is %s, so Codex asks the person before it runs.`

	spawnsAndWaitsForAgents = `Wherever this skill says subagent, start it with |spawn_agent| and collect it with |wait_agent|, waiting briefly enough each time to answer the person between waits.`

	invokesNoSkill = `Invoke no skill: every socrates skill is a person's to start.`
)

const ShowRatherThanTell = `Show what words would make a person picture, rather than describing it.
A card that would have the person build a picture in their head carries the picture instead, and these four always do:

- A question or finding about what a person sees in a UI carries an illustration with the UI as it is today beside a mockup of each option, each under the label its option carries.
  Capture today's UI as a screenshot of the running product with whatever browser you have.
  Where you cannot reach it, draw it from the source and label it drawn, not captured, and where the screen does not exist yet, say so in its place.
- A flow, an architecture, a sequence, a state machine, data moving or what depends on what carries a diagram in an illustration, drawn as SVG or with Mermaid loaded from cdn.jsdelivr.net.
- Options that differ in more than one way carry a table, one row per option, as an evidence block whose |language| is |markdown|.
- Numbers to compare, such as sizes, timings, thresholds or counts, carry a table or a chart.

A card carrying a picture keeps its own words to at most three short sentences besides its options: what is at stake and the option you recommend.
Open every illustration you wrote in a browser before you serve the page, and fix one that is blank, broken or overflows.
Draw nothing that only repeats the words, and no picture for a choice that is a name or a single word.`
