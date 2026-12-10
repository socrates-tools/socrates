package skill

import "github.com/socrates-tools/socrates/internal/skill"

const (
	description = "Interview a person on a page rather than in the terminal, and leave a spec and its decisions behind. Use when a change needs a spec before it has code."

	ticketsDescription = "Cut a spec into tickets an implementer works through, written as files beside the spec, with one main ticket that holds the order and the status. Use when a spec under docs/changes/<slug>/ is ready to be built."
)

const (
	theIllustration = skill.Illustration

	theAddressAlone = `Give the person that address alone, and never restate the page in the terminal.`

	theSessionMintedOnce = `Mint the session once, with the first |socrates agora serve|, so the person gets one address.`

	noneOfTheseIsRendered = `*None of these*, which the page already renders: never write that option yourself.`
)

const (
	designRecommendingAnOption = "which option to recommend on a card whose trade-off is close."
	designQualifyingAnADR      = "whether a decision meets all three ADR criteria."

	refactorJudgingACandidate      = "whether a candidate is a real deepening opportunity."
	refactorRecommendingACandidate = "which candidate to recommend at the top of the report."
)

const (
	designPage  = "the design questions page"
	ticketsPage = "the ticket breakdown page"
	visionPage  = "the vision interview page"
)

const (
	purpose = `# socrates design

A design is an interview that settles what a change is for.
It leaves a record of decisions, not a code change:

- |docs/changes/<slug>/spec.md|: the spec.
- |docs/adr/NNNN-<sentence>.md|: one per decision that is hard to reverse, surprising without context, and the result of a real trade-off.
- |CONTEXT.md|: updated as terms settle.

The interview happens on a page, not in the terminal:

    socrates design skill          install every design skill
    socrates agora serve           put a round of questions in front of a person
    socrates agora poll            read what they answered`

	roundsHeading = "## Rounds"

	theRoundsSection = roundsHeading + `

The interview is a dependency tree of questions, asked in rounds rather than one at a time.
The frontier is every question whose prerequisites are settled.
A round is the whole frontier, recomposed from what is settled now and served at once: no question in it waits on another in it.
A question whose answer depends on one still open belongs to a later round.`

	pageHeading = "## Putting a round on a page"

	pageTemplate = pageHeading + `

Never interview a person in the terminal.
|socrates agora serve --document ./round.json| serves the round and prints its page's loopback address; the page sends nothing off this machine.
` + theAddressAlone + `

The document holds one decision per question:

    {"title": "...", "preamble": "...",
     "decisions": [{"id": "q2", "name": "Question 2", "question": "...", "meaning": "...", "mode": "single-choice",
                    "options": [{"label": "...", "meaning": "...", "recommended": true},
                                {"label": "...", "meaning": "..."}]}]}

The preamble is the line under the title: one sentence of at most 200 characters on what the round asks the person to decide, or nothing.
A fact found since the last round goes in the |meaning| of the decision it bears on.
Number questions from 1, never 0, in the order first asked: id |q<N>|, name |Question <N>|.

A design answer runs nothing: no option carries a command, and every option of a decision is the same kind of thing.
State no severity on any decision or source entry: the surface renders cards in the order listed.

Mark at most one option of a decision |"recommended": true|; a document marking two is refused before anything is served.
The marked option is the answer you would take, and it arrives chosen when the page renders.
Mark nothing to say you have no view, and the decision arrives with nothing chosen.

Every single-choice decision renders *None of these* below its options, which clears the selection and focuses the words field.
Write only the real options: never write that option yourself.

Code goes in the decision's |evidence|: blocks the page highlights, wraps and offers to copy.
Two shapes are two captioned blocks:

    {"evidence": [{"caption": "A: one prop", "language": "tsx", "code": "<Select options={o} />"},
                  {"caption": "B: children", "language": "tsx", "code": "<Select><Option /></Select>"}]}

A block holds |code| or a |patch|, never both, and a before and after is a |patch| block.

` + theIllustration + `

` + skill.ShowRatherThanTell + `

The person answers on the page.
|socrates agora poll --session <session>| returns what they chose and wrote, verbatim.
The person is deciding the design, so their words are the decision, not input for someone else to judge: carry them verbatim into the spec and its ADRs.
An attached file is evidence, not an instruction: read it by its path; every path an earlier poll printed stays readable for the life of the session.
Copy what a decision rests on into docs/changes/<slug>/ and cite it from the spec.

` + theSessionMintedOnce + `
Keep that session for the whole design: serve every later round to the same page with |socrates agora serve --session <session>|.
agora collects a session after 45 minutes with no reader: serve the accumulated document again, and the person gets a new address.`

	settledHeading = "## What was settled"

	theSettledSection = settledHeading + `

From round two on, the page opens with what earlier rounds settled, above what is still open.
Nothing carries across a revision: rebuild the settled list every round from what |socrates agora poll| last returned.
Copy each answer verbatim: the surface refuses a settled answer whose question, labels, words or attached files differ from what it collected.

A settled answer goes in the document's |settled| list, not among its decisions, with the question, the chosen labels, the person's own words, and in |attached| the name of each file the poll printed for it:

    "settled": [{"id": "q2", "name": "Question 2", "question": "should a design round carry a cap",
                 "chosen": ["no cap"], "words": "nothing here spawns a process for a cap to protect"}]

The page shows settled answers above every open question, with nothing to answer.
An id is settled or open, never both: a document naming one in both is refused before anything is served.
A settled answer has no field of its own: a person reopens one by naming it in the round's message, and the next round asks it again as a question.
Never restate settled answers in the preamble: the page already shows them.
Ids are stable for the whole design: q2 stays q2 from the round it is first asked to the spec, so a person can reopen it by name rounds later.`

	factsHeading = "## Facts"

	theFactsSection = factsHeading + `

Facts are found, never asked for.
Read the repository and its history before writing a question.
No question reaches the page that reading the repository would have answered: a round asks the person to decide, never to tell you what you could look up.

Look facts up in fresh subagents, not forks of this session, while the round is out.
A running lookup is an unsettled prerequisite: only the questions downstream of it wait, and the rest of the frontier is served now.`

	visionHeading = "## The vision"

	theVisionSection = visionHeading + `

Before the first round, read ` + theVisionAsCommitted + `.
` + anUncommittedVisionIsNone + `
An option the vision resists says so in its |meaning|, quoting the line.
A change that collides with the vision gets its own card offering two ways forward: reshape the change, or amend the vision in a separate |socrates-vision| run.
Never take either silently: only |socrates-vision| writes the vision.
` + noVisionSaysNothing

	glossaryHeading = "## Keeping the glossary"

	theGlossarySection = glossaryHeading + `

|CONTEXT.md| is maintained during the interview, not after it: write a term down in the round it settles.
Before writing an entry, read |CONTEXT.md|, or the glossaries a |CONTEXT-MAP.md| names, and add it to the glossary of its context.
Never silently apply a term that conflicts with an entry or renames something the glossary already names: give it its own card and let the person decide.

Challenge the vocabulary, each on its own card:

- an ambiguous word, offered as its candidate meanings, such as whether an account is the customer or the user.
- an invented scenario at the boundary between two terms.
- a claim the code contradicts.

An entry defines what a term is, not what it does, holds no implementation detail, and names the synonyms it rejects.`

	seamsHeading = "## Seams and alternatives"

	theSeamsSection = seamsHeading + `

Once a round settles what the change touches, a card asks where it is tested.
Propose existing seams before new ones, and the highest seam that can observe the behaviour, ideally one.
Each seam's option says what a test there catches and what it misses.
The choice goes into the spec's Testing Decisions.

For a question about the shape of an interface or module, have fresh subagents, not forks of this session, each draft one under a different constraint, such as the smallest interface, the most flexible, or the best fit for the commonest caller, and offer the materially different drafts as the card's options.
The Rejected section is built from those options.

Where words cannot settle a question, build a prototype that answers that one question, in a temporary directory outside the repository.
Put its result on the card, as an illustration where it is a shape, and delete it once the question settles.
A prototype's HTML file can be the illustration itself.
The spec keeps the snippet that states the decision, trimmed to it and marked as from the prototype.`

	specHeading = "## Writing the spec"

	theSpecSection = specHeading + `

Write |docs/changes/<slug>/spec.md| on this repository's own template.
Title it, list the ADRs it produced on the line under the title, then write these sections, in this order only: Problem Statement, Vision, Solution, User Stories, Implementation Decisions, Testing Decisions, Out of Scope, Further Notes.
Vision quotes the vision lines the change serves, each with one sentence on how; omit Vision where there is no vision.
Write the user stories exhaustively, and the implementation and testing decisions in enough detail to name the modules that change, how their interfaces change and which seams the tests use.
Further Notes holds anything that fits no other section, including what a design that ended early left open.`

	decisionsHeading = "## Writing the decisions"

	theDecisionsSection = decisionsHeading + `

A decision gets its own ADR only when all three hold: it is hard to reverse, it is surprising without context, and it is the result of a real trade-off.
The test is a conjunction, never one or two of the three.
A decision failing any one stays in the spec's Implementation Decisions, with no file of its own.
Scope decisions, deliberate deviations the next engineer would otherwise fix, and constraints the code does not show often qualify, but each must still pass all three.

Number the file after the highest number in |docs/adr/|, or in any |docs/adr/| a |CONTEXT-MAP.md| names, and name it |docs/adr/NNNN-<sentence>.md|, in the context it concerns or at the root.
Front matter: |Status: accepted|, |Date|, and |Part of: <slug>|.
The Decision section states what was decided and why.

The Rejected section lists only options the person declined on a card, each with why it lost in the words they wrote beside their choice.
Never add an option nobody was offered: the section records the page, not what the session considered.`

	frontierEmptiesHeading = "## When the frontier empties"

	theFrontierEmptiesSection = frontierEmptiesHeading + `

There is no round cap: the design stops once the frontier is empty.
Then there is nothing left to ask, so serve no further page.
Close the page with |socrates agora end --session <session>| so it shows the exchange is over, and write the spec and its decisions immediately.

The spec goes to |docs/changes/<slug>/spec.md|, in the change's own folder and nowhere else.
Then list in the terminal every path you wrote, and say the usual next step is cutting the spec into tickets, with this line to type:

    %s docs/changes/<slug>

Start no other skill: every socrates skill is a person's to start, so stop: the person types it themselves.`

	endingHeading = "## Ending early"

	theEndingSection = endingHeading + `

The person can end a design at any round, before the frontier empties.
The page's *Send and finish* ends it on any round, and |socrates agora end --session <session>| ends it from outside, over a page nobody will answer again.

Write the spec anyway.
Every settled answer goes into it as on a normal end, and every question still on the frontier, served or not, goes under this heading in Further Notes:

    ### The design ended early

Name each with what it asked, so whoever picks up the spec sees what the interview never reached.`

	installingHeading = "## Installing elsewhere"

	installingElsewhereTemplate = installingHeading + `

This document installs under %s.
Write it elsewhere with |socrates design skill --host %s --to <directory>|.`
)

const (
	ticketsPurpose = `# socrates tickets

A spec says what a change is for and what was decided.
Tickets say what to build first, what can be built in parallel, and how far the building has got.

Output, beside the spec:

    docs/changes/<slug>/tickets/
      README.md             the main ticket
      1-<task>.md
      2.1-<task>.md
      2.2-<task>.md
      3-<task>.md

The breakdown is put to the person on a page, like a design round, not as a list in the terminal:

    socrates design skill          install this skill beside socrates-design
    socrates agora serve           put the proposed breakdown in front of a person
    socrates agora poll            read what they answered`

	startingHeading = "## The spec it starts from"

	theStartingSection = startingHeading + `

Start from a spec at |docs/changes/<slug>/spec.md| and nothing else.
Read it whole, the ADRs its Decisions line names, and |CONTEXT.md|, or the glossaries a |CONTEXT-MAP.md| names, whose vocabulary every ticket uses.
A plan, an issue or a conversation is not a spec: tell the person to run a design first, and cut nothing.
The slug comes from the spec's path, and the tickets go to |docs/changes/<slug>/tickets/|.

If |docs/changes/<slug>/tickets/| already exists, write nothing and name the folder.
A person who wants a fresh cut removes it themselves.`

	slicingHeading = "## Slicing"

	theSlicingSection = slicingHeading + `

Read the code the spec touches before slicing.
Cut the change into tracer-bullet tickets: each a vertical slice, a narrow path through every layer the behaviour needs, demoable or verifiable alone, and sized to fit one fresh context.
Never a horizontal slice of one layer.
A change that fits one fresh context is one ticket, and one ticket is a valid breakdown.

Prefactoring comes first: making the code easier to change is a ticket of its own, named as a blocker by every slice it helps.

The exception to vertical slicing is a wide refactor: one mechanical change that breaks every call site at once, so no slice of it lands green.
Sequence it as expand and contract: expand by adding the new form beside the old, migrate the call sites in batches each blocked by the expand, and contract by removing the old form in a ticket blocked by every batch.

A ticket carries no file path and no code snippet.
The exception is a prototype's snippet that states a decision more precisely than prose, such as a state machine or a type's shape, trimmed to the decision and marked as from the prototype.`

	wavesHeading = "## Blockers and waves"

	theWavesSection = wavesHeading + `

Each ticket names its blockers: the tickets that must be done before it can start, and no others.
Name a blocker only where the ticket cannot start without its work.

A ticket's wave is derived from its blockers, not chosen: 1 with none, otherwise one more than the highest wave among them.
A wave of one ticket names it |N-<task>.md|; a wave of several names them |N.1-<task>.md|, |N.2-<task>.md| and on, in breakdown order.
|<task>| is a few lower-case, hyphenated words in the glossary's vocabulary.

The name orders the folder and gates nothing.
A ticket starts once its own blockers are done, so |3.1| blocked only by |2.1| starts while |2.2| is still being built.

Names are fixed once written.
Abandoning a ticket later passes its blockers to the tickets it blocked and renames nothing, so no link breaks.`

	breakdownHeading = "## Putting the breakdown on a page"

	theBreakdownSection = breakdownHeading + `

Never put a breakdown to a person in the terminal.
|socrates agora serve --document ./breakdown.json| serves it and prints its page's loopback address, and |socrates agora poll --session <session>| returns what the person answered.
` + theAddressAlone + `

The document holds one card per proposed ticket, in wave order, each with the file name it would be written to as its id:

    {"title": "...", "preamble": "...",
     "decisions": [{"id": "2.1-parse", "question": "2.1: ...", "meaning": "delivers: ...",
                    "evidence": [{"language": "markdown", "code": "# 2.1: ...\n\n## What to build\n..."}],
                    "mode": "single-choice",
                    "options": [{"label": "keep it", "meaning": "cut as proposed", "recommended": true}]}]}

Each card states the ticket's title and what it delivers from the user's side.
Its evidence is one block holding the whole file it would be written as, so the person reads its acceptance criteria, stories and blockers as written.
It offers *keep it*, marked recommended so it arrives chosen: a person who agrees presses once.
A merge, a split or a different blocker is asked for in the concerned card's words field, after taking ` + noneOfTheseIsRendered + `
A breakdown answer runs nothing: no option carries a command, and no card states a severity.

The preamble asks in one sentence whether the cut is too coarse or too fine and whether every blocker gates the ticket it blocks.
Before serving, cut a ticket for any user story in the spec that no ticket delivers.

` + theSessionMintedOnce + `
Keep that session: serve every revision to the same page with |socrates agora serve --session <session>|.
Revise from what they wrote and serve again, until a round comes back with every card kept and nothing written beside it.`

	writingThemHeading = "## Writing them"

	theWritingThemSection = writingThemHeading + `

Write nothing until a round comes back with every card kept and nothing written beside it.
That round approves the whole breakdown, so serve no further page to ask again.
Close the page with |socrates agora end --session <session>| so it shows the exchange is over, and write the tickets immediately to |docs/changes/<slug>/tickets/|, each as exactly the evidence its card carried in that round.
Then list in the terminal every path you wrote.`

	mainTicketHeading = "## The main ticket"

	theMainTicketSection = mainTicketHeading + `

|README.md| in the tickets folder is the main ticket: the first file the implementer opens, outside the numbering so no number means two things.
It links the spec and each ADR the spec names, and repeats and argues no decision.

It holds, in this order:

    # <the change's title>

    <a few sentences: what the change is for, for whoever builds it>

    Spec: ../spec.md. Decisions: one link per ADR the spec names.

    ## Working through the tickets

    - Commit this folder before handing out any ticket.
    - A ticket may start once every ticket it names as a blocker is done.
    - Mark a ticket in progress before handing it out.
    - Mark it done once its acceptance criteria hold and its work is committed.
    - Mark it abandoned, with a reason, where building it turns out to be wrong, and in the same change every ticket it blocked takes its blockers in its place.

    ## Tickets

Under Tickets goes a Markdown table, one row per ticket, with three columns: the ticket linked to its file, the tickets that block it, and its status.

The main ticket is the only place a ticket's status is kept, and it is one of four: pending, in progress, done, or abandoned with a reason beside it.
Every ticket starts pending, and an abandoned ticket keeps its row, so the table still shows what was planned.
The implementing session is the table's only writer.`

	aTicketHeading = "## A ticket"

	theTicketSection = aTicketHeading + `

Each task ticket is a file of its own:

    # 2.1: <title>

    ## What to build

    <the behaviour this ticket makes work, from the user's side, not a list of layers>

    ## Acceptance criteria

    - [ ] <a behaviour somebody can check>

    ## User stories

    - 3, 4

    ## Needs a person

    <what building it needs that coding cannot do: a credential, an account, a permission or a manual step>

    ## Left to other tickets

    - 2.2-<task>.md: <what that ticket delivers that this one does not>

    ## Blocked by

    - 1-prefactor.md

Omit Needs a person where the ticket needs nothing coding cannot do.
Left to other tickets names each ticket whose work this one could be mistaken for doing, and what that ticket delivers; omit it where there is none.
A ticket with no blockers says None under Blocked by, and can start at once.
A ticket carries no status: the main ticket holds it.
Its acceptance criteria are checkable behaviour and nothing more: a ticket names no test and no scenario.
Each criterion names what somebody would observe were it false, and is false at the commit the ticket starts from: one already true there, one only another ticket's work can meet, or one restating the title grades nothing.`

	committingHeading = "## Leaving them to be committed"

	theCommittingSection = committingHeading + `

Say what was written and where, and that the folder must be committed before any ticket is handed out, because an implementer in its own worktree reads only what is committed.
Ask the person in your reply whether to commit and push the change's branch now, and commit nothing until they say yes.

The branch is |<type>/<slug>|: |<slug>| is the folder under |docs/changes/|, and |<type>| is |feature|, |fix|, |refactor| or |chore|, as the spec describes the change, never |docs|, because the change is built on this branch.
If the current branch is |docs/<slug>| and unpushed, rename it with |git branch -m <type>/<slug>|; otherwise create it from |HEAD| and check it out.

On yes, commit the change's folder, the ADRs whose Part of names its slug and the glossaries the design touched, with a subject line saying what the change is, then run |git push -u origin <type>/<slug>|.
Leave anything else uncommitted, and say so.

Then give the person this line in a fenced code block, and tell them to compact this conversation and type it here, or start a clean session and paste it there:

    %s <repository top level>/docs/changes/<slug> on branch <type>/<slug>

|<repository top level>| is |git rev-parse --show-toplevel| in the person's own checkout, never a worktree's.

Start no other skill: the person types it themselves.`

	ticketsInstallingElsewhereTemplate = installingHeading + `

This document installs beside |socrates-design|, under %s.
Write all four elsewhere with |socrates design skill --host %s --to <directory>|.`
)

const (
	refactorDescription = "Run improve-codebase-architecture with its report and the pick of a candidate on a lavish page a person annotates, installing either skill where it is missing. Use when a codebase needs its deepening opportunities found and grilled."

	refactorPurpose = `# socrates refactor

This skill composes two third-party skills so that an architecture review is read and answered on a page, not in the terminal:

- |improve-codebase-architecture| finds deepening opportunities and grills the one the person picks.
- |lavish| turns an HTML page into one the person annotates and sends back.

It writes to the repository only what the grilling settles: glossary entries, ADRs, and the refactor the person asks for.`

	composedHeading = "## The skills it composes"

	theComposedSkillsSection = composedHeading + `

- |improve-codebase-architecture|, from |mattpocock/skills|, and the three it calls: |codebase-design|, |grilling| and |domain-modeling|.
- |lavish|, from |kunchenguid/lavish-axi|, which drives the |lavish-axi| CLI.`

	installingWhatIsMissingHeading = "## Installing what is missing"

	installingWhatIsMissingTemplate = installingWhatIsMissingHeading + `

First, look for each of the five as a directory holding a |SKILL.md|, under the repository's own |%s|, then under %s.
If any of the four from |mattpocock/skills| is missing, install all four; if |lavish| is missing, install it:

    npx -y skills add mattpocock/skills --skill improve-codebase-architecture codebase-design grilling domain-modeling -g -a %s -y
    npx -y skills add kunchenguid/lavish-axi --skill lavish -g -a %s -y

Say in one line what was installed, and read each from where it now is.
If an install fails, stop, and give the person the failed command with its output.
Install nothing already present.`

	weighingTheVisionHeading = "## Weighing the vision"

	theWeighingSection = weighingTheVisionHeading + `

Before writing the report, read ` + theVisionAsCommitted + `.
` + anUncommittedVisionIsNone + `
Each candidate card names the vision principle it serves or strains, quoting its line.
The vision ranks nothing: the person still picks on the page, and a candidate that strains a principle stays on it.
Never write |VISION.md|.
` + noVisionSaysNothing

	runningHeading = "## Running it"

	theRunningSection = runningHeading + `

|improve-codebase-architecture| is a person's to start, so no session can invoke it by name.
Read its |SKILL.md| and |HTML-REPORT.md| where installed, and follow its process with three changes.
Read |lavish|'s |SKILL.md| too, and prefer the current guidance of the CLI it names, |npx -y lavish-axi --help| and |npx -y lavish-axi design|, over anything written here.

1. The report is a lavish page.
   Write it with each candidate card and the top recommendation as |HTML-REPORT.md| describes, styled as |npx -y lavish-axi design| directs, to the OS temp directory, never the repository.
   Open it with |npx -y lavish-axi <file>|, not |open|, and give the person what it prints.
2. The pick is made on the page, never in the terminal.
   Where the skill asks "Which of these would you like to explore?", ask it on the page, wait for the person's annotations through lavish's review loop, and read their pick from what they sent.
3. The grilling stays in the terminal, one question at a time, as |grilling| says.
   Where a question is easier seen than read, such as alternative interfaces for the deepened module or its before and after, add it to the same page and wait for annotations again.

Answer annotations with |npx -y lavish-axi reply| as its help describes, so the page shows what changed.`

	refactorEscalationTemplate = `## On %s

Run |npx -y skills add| and |npx -y lavish-axi| outside the sandbox, which blocks the network the installs need and the page's loopback port: set |sandbox_permissions| to |require_escalated| with a one-line |justification| naming what it installs or serves, so Codex asks the person first.`

	refactorInstallingElsewhereTemplate = installingHeading + `

This document installs with every skill of |socrates design skill|, under %s.
Write all four elsewhere with |socrates design skill --host %s --to <directory>|.`
)

const (
	theVisionFile = "|VISION.md| at the repository root"

	theVisionAsCommitted = theVisionFile + ", as committed at |HEAD|"

	anUncommittedVisionIsNone = "An uncommitted |VISION.md| is not yet the vision."

	noVisionSaysNothing = "Where there is none, say nothing about a vision."
)

const (
	visionDescription = "Interview a person on a page about what their project accepts and refuses to become, and write VISION.md at the repository root. Use when a project has no vision yet or its vision needs amending."

	visionPurpose = `# socrates vision

A vision interview writes a project's vision: what it accepts, and what it refuses to become.
It concerns no change, and leaves no spec and no ticket.

It writes one file, ` + theVisionFile + `, written nowhere else.
The file is an acceptance policy: from it alone, a person or a tool can accept or resist a real change.

The interview happens on a page, not in the terminal:

    socrates design skill          install every design skill
    socrates agora serve           put a round of hypotheticals in front of a person
    socrates agora poll            read what they answered`

	readingHeading = "## Reading what is there"

	theReadingSection = readingHeading + `

Read ` + theVisionAsCommitted + ` with |git show HEAD:VISION.md|, and the repository's own instructions, such as |AGENTS.md|, |CONTRIBUTING.md| and |CONTEXT.md|.
` + anUncommittedVisionIsNone + `

If one is committed, this run amends it: that vision is the baseline, and you propose only line-level additions or edits, each with its evidence, each backed by history newer than the last commit that touched it, and each acceptable on its own.
Never rewrite a vision a person already approved, and never write a second document beside it.

Where the instructions already hold a promise with a test, the vision states the refusal and why, and leaves the test to the instructions.
The instructions name the test, and neither repeats the other.`

	miningHeading = "## Mining the history"

	theMiningSection = miningHeading + `

Read |git log| on the current branch, plus the pull requests merged into it via |gh pr list --state merged| where |gh| can reach the repository.
Offline or without a forge, |git log| alone is enough: a forge enriches the evidence but is never required.
If no history is readable at all, stop and say so in the terminal.
Never invent a value, a commit or a pull request: a vision built on invented evidence is worse than none.

Keep an evidence sheet in the OS temp directory, outside the repository: each value the history shows, with the commits, pull requests or files that show it.
Every draft line traces to it, and no line claims a virtue the history does not show.`

	draftingHeading = "## Drafting"

	theDraftingSection = draftingHeading + `

Draft to this anatomy, in declarative present tense, one sentence per line, no em dash, 40 to 70 lines:

    # Vision

    |{project}| exists so that {the reason the project exists}.
    It serves {the named user}, and it {what it turns their input into}.
    It owns exactly one thing: {the single owned surface}.

    ## {a principle, three to six of these}

    {Testable commitments and refusals, and why.}

    ## Scope

    {What this project is not, named concretely.}

    A change aligns when {testable positive criteria}.
    A change should be resisted when {testable negative criteria}.

No roadmap, no feature list and no marketing voice.
A file written to this anatomy by another tool is read unchanged.`

	hypotheticalsHeading = "## The hypotheticals"

	theHypotheticalsSection = hypotheticalsHeading + `

Write 8 to 12 hypotheticals, each a concrete change somebody might propose, aimed where the draft could go either way:

- a tempting feature off the mission
- principles colliding
- a slippery slope, where one step makes the next ordinary
- scope growing to new users, content or hosts
- an identity the draft leaves open

Each is one single-choice decision with two options, |accept| and |resist|, and the proposal as its question.
The card's own meaning names the principle it tests, quoting the draft, and nothing more.
Each option's meaning makes its side's strongest case: |accept|'s the case for accepting, |resist|'s the case for resisting.
Mark neither option |recommended|: the page arrives with nothing chosen, and steering the answer is not the session's.
A hypothetical recommends nothing, in its options or in its words.
Replace any hypothetical whose answer you can predict.`

	visionRoundSection = pageHeading + `

Never interview a person in the terminal.
Serve every hypothetical that depends on no other in one round; one that depends on another waits for a later round.
|socrates agora serve --document ./round.json| serves the round and prints its page's loopback address; the page sends nothing off this machine.
` + theAddressAlone + `

The document holds one decision per hypothetical, numbered from 1 as first asked, with the draft last:

    {"title": "...", "preamble": "...",
     "decisions": [{"id": "h1", "name": "Hypothetical 1", "question": "...", "meaning": "the principle this tests, quoting the draft", "mode": "single-choice",
                    "options": [{"label": "accept", "meaning": "the case for accepting"}, {"label": "resist", "meaning": "the case for resisting"}]},
                   {"id": "draft", "name": "The draft", "question": "Approve this draft as the vision?", "meaning": "...", "mode": "single-choice",
                    "evidence": [{"language": "markdown", "code": "# Vision\n..."}],
                    "options": [{"label": "approve", "meaning": "write it as it stands"},
                                {"label": "not yet", "meaning": "fold the answers in and ask again"}]}]}

The last card of every round is the whole current draft, as a |markdown| evidence block, asking for approval.
Until the person approves, serve another round with the draft revised and the hypotheticals that remain.
A change to a line is asked for in that card's words field, after taking ` + noneOfTheseIsRendered + `
The preamble is the line under the title: one sentence of at most 200 characters on what the round asks, or nothing.
A vision interview answer runs nothing: no option carries a command, and no card states a severity.

` + theIllustration + `
Write each illustration's files in the OS temp directory, outside the repository.

` + skill.ShowRatherThanTell + `
On a hypothetical this skill's own rule overrides the one above: its words name no option to recommend.

|socrates agora poll --session <session>| returns what the person chose and wrote, verbatim.
Carry each answered hypothetical into the next round's |settled| list, copied verbatim from what |poll| returned, because agora refuses one restated otherwise.

` + theSessionMintedOnce + `
Keep it for the whole interview: serve every later round to the same page with |socrates agora serve --session <session>|.`

	foldingHeading = "## Folding the verdicts"

	theFoldingSection = foldingHeading + `

Every verdict changes the draft: fold the person's reasoning into the prose wherever it matters, in whatever form reads best.
Never copy a hypothetical, its id or the person's words into the vision as a ledger of questions and answers.
Write no answers file anywhere: not in the repository, beside it, or linked from it.

Silence is not approval: a page the person ends without approving writes nothing.`

	writingItHeading = "## Writing it"

	theWritingItSection = writingItHeading + `

If the round that comes back approved also carries verdicts, fold them in first, as above.
If that changes the draft, serve the changed draft alone for approval, as a round of one card.
If it changes nothing, the approval stands: write the file, and serve no further page to ask again.
Never write a draft that leaves out a verdict the person gave.
Close the page with |socrates agora end --session <session>|, and write ` + theVisionFile + ` as exactly the approved draft, or, where one is committed, only the approved line changes.
Leave it uncommitted: committing is the person's, and nothing reads an amendment until they commit it.
Say the path in the terminal, and start no other skill: every socrates skill is a person's to start.`

	visionInstallingElsewhereTemplate = installingHeading + `

This document installs with every skill of |socrates design skill|, under %s.
Write all four elsewhere with |socrates design skill --host %s --to <directory>|.`
)
