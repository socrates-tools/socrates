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

	escalatesThePage = `For |socrates agora serve|, |socrates agora poll| and |socrates agora end|, set |sandbox_permissions| to |require_escalated| with a |justification| naming %s.`

	spawnsAndWaitsForAgents = `Use |spawn_agent| and short |wait_agent| or |wait| calls so you can answer the person between waits.`

	invokesNoSkill = `Invoke no skill: every socrates skill is a person's to start.`
)

const CodexReviewerLaunch = `Run |socrates review begin| and |socrates review continue| outside the sandbox with |require_escalated| and a |justification|.`

const (
	advisingHeading = "## Consulting the advisor"

	advisingPreamble = `Where this session has an advisor model, which the person sets with |/advisor fable|, consult it whenever your confidence in a decision of your own is low or the problem is genuinely complex, such as:`

	advisingMoment = "- %s"

	advisingWeighed = `Where none is configured, carry on without one.
Its advice is input you weigh, never an answer you record as the person's.`
)

const Illustration = `A decision may carry one illustration: an HTML file you write, named by path in a field of its own:

    {"illustration": {"path": "q3.html"}}

A relative path resolves against the document's folder, or the working directory when the document is piped in.
It renders in a sandboxed frame on the card: its scripts run but cannot reach the page or write into the answer.
The frame grows to fit the drawing and can expand to fill the window.
Put the files it references inside its folder, 16 MiB at most in total: HTML, CSS, JavaScript, JSON, SVG, PNG, JPEG, WebP, GIF, WOFF or WOFF2.
A reference outside the folder, a missing file, an unserved type or a total over the cap refuses the document, naming the decision and the file.
It may load scripts, styles and fonts from cdnjs.cloudflare.com, cdn.jsdelivr.net and unpkg.com only, and sends nothing anywhere.
Load /assets/tokens.css as a stylesheet to match the page.
Never draw code as an illustration on its own; code may appear inside a drawn screen or layout.`

const ShowRatherThanTell = `Show, don't tell: where words would make the person picture something, the card carries the picture.
These always do:

- A question or finding about what a person sees in a UI: an illustration of today's UI beside a mockup of each option, each under its option's label.
  Capture today's UI as a screenshot of the running product with any browser you have.
  If you cannot reach it, draw it from source and label it drawn, not captured; if the screen does not exist yet, say so in its place.
- A flow, architecture, sequence, state machine, data flow or dependency graph: a diagram in an illustration, as SVG or Mermaid loaded from cdn.jsdelivr.net.
- Options that differ on more than one axis: a table, one row per option, as an evidence block with |language| |markdown|.
- Numbers to compare, such as sizes, timings, thresholds or counts: a table or a chart.

A card with a picture keeps its own words to at most three short sentences besides its options: what is at stake and the option you recommend.
Open every illustration you wrote in a browser before serving, and fix any that is blank, broken or overflows.
Draw nothing that only repeats the words, and no picture for a choice that is a name or a single word.`
