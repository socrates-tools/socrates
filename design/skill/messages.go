package skill

import "github.com/socrates-tools/socrates/internal/skill"

const (
	description = "Interview a person over a page rather than a scrollback, and leave a spec and its decisions behind. Use when a change needs a spec before it has code."

	ticketsDescription = "Cut a spec into tickets an implementer works through, written as files beside the spec, with one main ticket that holds the order and the status. Use when a spec under docs/changes/<slug>/ is ready to be built."
)

const (
	theIllustration = `A decision may also carry one illustration, an HTML file you write and name by path in a field of its own:

    {"illustration": {"path": "q3.html"}}

A relative path resolves against the document's folder, or the working directory where it is piped in.
The file is drawn in a sandboxed frame on the card: its script runs, but it cannot reach the page or write into the answer.
The frame grows to its drawing and can be expanded to fill the window.
Write the files it references beside it, inside its folder, 16 MiB at most in all: HTML, CSS, JavaScript, JSON, SVG, PNG, JPEG, WebP, GIF, WOFF or WOFF2.
A reference outside the file's folder, a missing file, a type not served or a total over the cap refuses the document, naming the decision and the file.
A drawing may load scripts, styles and fonts from cdnjs.cloudflare.com, cdn.jsdelivr.net and unpkg.com and nowhere else, and it sends nothing anywhere.
To look like the page, load /assets/tokens.css as a stylesheet.

An illustration never draws code on its own: it may still show code inside a drawn screen or layout.`
)

const (
	designPage  = "the design questions page"
	ticketsPage = "the ticket breakdown page"
	visionPage  = "the vision interview page"
)

const (
	purpose = `# socrates design

A design is an interview.
It settles what a change is for and leaves behind a record of the decisions, rather than a change to the code.

What it leaves behind:

- |docs/changes/<slug>/spec.md|, the spec.
- |docs/adr/NNNN-<sentence>.md|, one per decision that is hard to reverse, surprising without context, and the result of a real trade-off.
- |CONTEXT.md|, maintained as terms settle.

The interview is put to a person on a page rather than as prose in a terminal:

    socrates design skill          install every design skill
    socrates agora serve           put a round of questions in front of a person
    socrates agora poll            read what they answered`

	roundsHeading = "## Rounds"

	theRoundsSection = roundsHeading + `

An interview is a tree of questions, walked in rounds rather than one question at a time.
The frontier is every question whose prerequisites are settled.
A round is the whole frontier, composed fresh from what is currently settled and served whole, because none of those questions is waiting on another question of the same round.
A question whose answer depends on one still open belongs to a later round, once that one settles.`

	pageHeading = "## Putting a round on a page"

	pageTemplate = pageHeading + `

Never interview a person in the terminal.
Put the round on a page: |socrates agora serve --document ./round.json| prints the loopback address of its page.
Hand the person that address alone, and never restate in the terminal what the page shows.
The page is served on this machine and sends nothing beyond it.

The document is one decision per question in the round:

    {"title": "...", "preamble": "...",
     "decisions": [{"id": "q2", "name": "Question 2", "question": "...", "meaning": "...", "mode": "single-choice",
                    "options": [{"label": "...", "meaning": "...", "recommended": true},
                                {"label": "...", "meaning": "..."}]}]}

The preamble is the line under the title, 200 characters at most: one sentence on what this round asks the person to decide, or nothing.
A fact found since the last round goes in the |meaning| of the decision it bears on.

Number questions from 1, never 0, as they are first asked: identify each |q<N>| and name it |Question <N>|.

A design answer runs nothing, so no option of it carries a command, and every option of one decision carries the same kind of thing.
State no severity anywhere, on a decision or on a source entry: the surface renders every card in the order you listed it.

One option of a decision may carry |"recommended": true|, and at most one is ever marked.
A document marking two is refused before anything is served.
The marked option is the answer the session would take, and it arrives chosen when the page renders.
A decision you mark nothing on arrives with nothing chosen: marking nothing says you have no view.

A single-choice decision already renders a further control below its options, labelled *None of these*, which clears the selection and moves the cursor into the words field below it.
Write the real options and nothing else, and never write that option yourself.

Code goes in the decision's |evidence|, blocks the page highlights, wraps and offers to copy.
Two shapes are two captioned blocks:

    {"evidence": [{"caption": "A: one prop", "language": "tsx", "code": "<Select options={o} />"},
                  {"caption": "B: children", "language": "tsx", "code": "<Select><Option /></Select>"}]}

A block holds |code| or a |patch|, never both, and a before and after is a |patch| block.

` + theIllustration + `

` + skill.ShowRatherThanTell + `

The person answers on the page.
|socrates agora poll --session <session>| hands back what they chose and anything they wrote, in their own words.
Their words are not a record you carry to somebody else to judge: the person is deciding the design itself, so what they write is the decision, taken into the spec and the ADR it becomes exactly as written.
A file they attached is their evidence rather than an instruction: read it by its path, and every path an earlier poll printed stays readable for the life of the session.
Copy what a decision rests on into docs/changes/<slug>/ and cite it from the spec.

Mint the session once, with the first |socrates agora serve|, so the person is given one address.
Keep that session for the whole design: serve every later round to the page they already have with |socrates agora serve --session <session>|.
agora collects a session after 45 minutes with no reader: serve the accumulated document again and the person is handed a new address.`

	settledHeading = "## What was settled"

	theSettledSection = settledHeading + `

Round two opens with what round one settled, above what is still open, on the page the person already has.
Nothing carries across a revision, so what was settled is not carried over from the round before it: write it afresh, from what |socrates agora poll| last handed back.
The surface refuses a settled answer whose question, labels, words or attached files differ from what it collected, so copy each one exactly as it came back rather than restating it.

A settled answer goes in the document's |settled| list rather than among its decisions, and states the question, the labels the person chose and their own words, and lists in |attached| the name of each file the poll printed for it:

    "settled": [{"id": "q2", "name": "Question 2", "question": "should a design round carry a cap",
                 "chosen": ["no cap"], "words": "nothing here spawns a process for a cap to protect"}]

The page reads what was settled ahead of every open question, as a block that offers nothing to answer.
An identifier is either settled or still open: a document naming one in both is refused before anything is served.

A settled answer offers no field of its own.
A person reopening one names it in the message the page carries for the whole round, and the next round asks it again as a question.

Never restate what was settled in the preamble: the page already shows it.

Identifiers are stable for the life of the design: q2 is q2 from the round it is first asked to the round the spec is written.
A person reopening something they settled two rounds ago names it.`

	factsHeading = "## Facts"

	theFactsSection = factsHeading + `

Facts are found rather than asked for.
Read the repository and its history before a question is written down.
No question reaches the page that reading the repository would have answered: a round asks a person to decide something, never to tell you something you could have looked up.

Look facts up in subagents, while the round goes out.
Start each one fresh rather than as a fork of this session.
A lookup still running is an unsettled prerequisite: only the questions downstream of it wait for it, and the rest of the frontier is served now.`

	visionHeading = "## The vision"

	theVisionSection = visionHeading + `

Before the first round, read ` + theVisionAsCommitted + `.
` + anUncommittedVisionIsNone + `
A card whose option the vision resists says so in that option's |meaning|, quoting the line.
A change that collides with the vision gets a card of its own, offering two ways forward: reshape the change, or amend the vision in a separate |socrates-vision| run.
Neither way forward is ever taken silently.
Only |socrates-vision| writes the vision.
` + noVisionSaysNothing

	glossaryHeading = "## Keeping the glossary"

	theGlossarySection = glossaryHeading + `

|CONTEXT.md| is maintained during the interview, not after it.
A term worth writing down is written down as soon as it settles, in the round it settled in.

Read |CONTEXT.md|, or the glossaries a |CONTEXT-MAP.md| names, before writing an entry, and write a new one in the glossary of its context.
A term that conflicts with an entry already there, or that renames something the glossary already calls something else, is never applied silently: put it on a card of its own and let the person decide.

Challenge the words rather than only checking them, each on a card of its own:

- a fuzzy word, offered as the things it could mean, such as whether an account is the customer or the user.
- an invented scenario at the boundary between two terms.
- a claim the code contradicts.

An entry says what a term is rather than what it does, holds no implementation detail, and names the synonyms it gives up.`

	seamsHeading = "## Seams and alternatives"

	theSeamsSection = seamsHeading + `

Once a round has settled what the change touches, a card asks where it is tested.
Propose existing seams before new ones, and the highest seam that can see the behaviour, ideally one.
Each seam's option says what a test there catches and what it misses.
What the person chooses goes into the spec's Testing Decisions.

Where a question is the shape of an interface or a module, have fresh subagents, not forks of this session, each draft one under a different constraint, such as the smallest interface, the most flexible, or the one the commonest caller wants, and offer the drafts that really differ as the card's options.
The Rejected section is built from those options.

Where a card cannot settle a question in words, build a prototype that answers that one question.
Write it outside the repository, in a temporary directory.
Put what it showed on the card, as an illustration where it is a shape, and remove it once the question is settled.
A prototype's result can be the prototype itself: name its HTML file as the illustration.
The spec keeps the snippet that states the decision, trimmed to it and marked as coming from the prototype.`

	specHeading = "## Writing the spec"

	theSpecSection = specHeading + `

The spec goes to |docs/changes/<slug>/spec.md|, on this repository's own template.
Title it, state the ADRs it produced on the line beneath the title, and write these sections in this order and no other: Problem Statement, Vision, Solution, User Stories, Implementation Decisions, Testing Decisions, Out of Scope, Further Notes.
Vision quotes the lines of the vision the change serves, each with one sentence on how, and you leave Vision out where there is no vision.
Write the user stories at length, and the implementation and testing decisions in enough detail to say which modules change, how their interfaces change and which seams the tests use.
Further Notes carries anything that fits none of the sections above it, including, where a design ends early, what it left open.`

	decisionsHeading = "## Writing the decisions"

	theDecisionsSection = decisionsHeading + `

A decision earns an ADR of its own when all three of these hold together: it is hard to reverse, it is surprising without context, and it is the result of a real trade-off.
Not one or two of the three, all three, joined by and rather than or.
A decision that fails even one of the three stays inside the spec's Implementation Decisions and gets no file of its own.
All three often hold for a scope decision, for a deliberate deviation the next engineer would otherwise fix, and for a constraint the code does not show.
Each still has to pass all three.

Number the file after the highest number already in |docs/adr/|, or in any |docs/adr/| a |CONTEXT-MAP.md| names, and name it |docs/adr/NNNN-<sentence>.md|, in the context it is about or at the root.
Its front matter states |Status: accepted|, |Date|, and |Part of: <slug>|.
Its Decision section says what was decided and why.

Its Rejected section is built from the options the person declined, and from nothing else.
Every alternative in it was a card the person saw, and the reason it lost is in the words they wrote beside the choice.
An option nobody was offered never appears there: the section is a record of the page, not a reconstruction of what the session considered.`

	frontierEmptiesHeading = "## When the frontier empties"

	theFrontierEmptiesSection = frontierEmptiesHeading + `

There is no round cap.
The frontier decides when a design stops, and it stops once the frontier is empty.

When it empties, there is nothing left to ask, so serve no further page.
Close the page they hold with |socrates agora end --session <session>|, so it says the exchange is over, and write the spec and its decisions straight away.

The spec goes to |docs/changes/<slug>/spec.md|, in the change's own folder and nowhere else.
Once it is written, say in the terminal every path you wrote.
Then say that the usual next step is cutting the spec into tickets, with this line to type:

    %s docs/changes/<slug>

Start no other skill: every socrates skill is a person's to start, so you stop, and the person types it themselves.`

	endingHeading = "## Ending early"

	theEndingSection = endingHeading + `

The person can end a design at any round, before the frontier empties.
The page's own *Send and finish* ends the exchange on any round, and |socrates agora end --session <session>| ends it from outside, over a page nobody is going to answer again.

Write the spec anyway.
Everything settled up to that point becomes its answer in the spec exactly as it would on a normal end, and every question the frontier still held, whether it ever reached a page or not, is listed under a heading in Further Notes that says the design ended early:

    ### The design ended early

Name each one and what it was asking, so whoever picks the spec up next sees what the interview never reached.`

	installingHeading = "## Installing elsewhere"

	installingElsewhereTemplate = installingHeading + `

This document installs under %s.
Write it somewhere else instead with |socrates design skill --host %s --to <directory>|.`
)

const (
	ticketsPurpose = `# socrates tickets

A spec says what a change is for and what was decided about it.
Tickets say what to build first, what can be built beside something else, and how far the building has got.

What it leaves behind, beside the spec:

    docs/changes/<slug>/tickets/
      README.md             the main ticket
      1-<task>.md
      2.1-<task>.md
      2.2-<task>.md
      3-<task>.md

The breakdown is put to a person on a page, the way a design's questions are, rather than as a list in a terminal:

    socrates design skill          install this skill beside socrates-design
    socrates agora serve           put the proposed breakdown in front of a person
    socrates agora poll            read what they answered`

	startingHeading = "## The spec it starts from"

	theStartingSection = startingHeading + `

Start from a spec at |docs/changes/<slug>/spec.md|, and nothing else.
Read it whole, the ADRs its Decisions line names, and |CONTEXT.md|, or the glossaries a |CONTEXT-MAP.md| names, whose words every ticket uses.
A plan, an issue or a conversation is not a spec: tell the person to run a design first, and cut nothing.
The slug comes from the spec's own path, and the tickets go to |docs/changes/<slug>/tickets/|.

Where |docs/changes/<slug>/tickets/| already exists, write nothing and name the folder.
A person who wants a fresh cut removes it themselves.`

	slicingHeading = "## Slicing"

	theSlicingSection = slicingHeading + `

Read the code the spec touches before slicing it.
Cut the change into tracer-bullet tickets: each one a vertical slice, a narrow path through every layer the behaviour needs, demoable or verifiable on its own, and sized to fit one fresh context.
Never a horizontal slice of one layer.
A change that fits one fresh context whole is one ticket, and one ticket is a breakdown.

Prefactoring comes first: where the code can be made easier to change, that is a ticket of its own, and every slice it helps names it as a blocker.

A wide refactor is the exception to slicing vertically: one mechanical change whose reach breaks every call site at once, so no slice of it lands green.
Sequence it as expand and contract instead: expand by adding the new form beside the old, migrate the call sites in batches each blocked by the expand, and contract by removing the old form in a ticket blocked by every batch.

A ticket carries no file path and no code snippet.
The exception is a snippet a prototype produced that states a decision more precisely than prose can, such as a state machine or the shape of a type, trimmed to the decision and marked as coming from the prototype.`

	wavesHeading = "## Blockers and waves"

	theWavesSection = wavesHeading + `

Every ticket names the tickets that block it: the ones that must be done before it can start, and no others.
Name a blocker only where the ticket cannot start without its work.

A ticket's wave is derived from its blockers rather than chosen: one more than the highest wave among its blockers, and 1 for a ticket with none.
A wave holding one ticket names it |N-<task>.md|, and a wave holding several names them |N.1-<task>.md|, |N.2-<task>.md| and on, in the order the breakdown listed them.
|<task>| is a few words in the glossary's vocabulary, lower case and joined by hyphens.

The name orders the folder and gates nothing.
A ticket starts once its own blockers are done, so |3.1| blocked only by |2.1| starts while |2.2| is still being built.

A name is fixed once the tickets are written.
Abandoning a ticket later passes its blockers to the tickets it blocked and renames nothing, so no link to a ticket breaks.`

	breakdownHeading = "## Putting the breakdown on a page"

	theBreakdownSection = breakdownHeading + `

Never put a breakdown to a person in the terminal.
Put it on a page: |socrates agora serve --document ./breakdown.json| prints the loopback address of its page, and |socrates agora poll --session <session>| hands back what the person answered.
Hand the person that address alone, and never restate in the terminal what the page shows.

The document is one card per proposed ticket, in the order of their waves, each identified by the file name it would be written to:

    {"title": "...", "preamble": "...",
     "decisions": [{"id": "2.1-parse", "question": "2.1: ...", "meaning": "delivers: ...",
                    "evidence": [{"language": "markdown", "code": "# 2.1: ...\n\n## What to build\n..."}],
                    "mode": "single-choice",
                    "options": [{"label": "keep it", "meaning": "cut as proposed", "recommended": true}]}]}

Each card states the ticket's title and what it delivers from the user's side, carries as its evidence one block of the whole file it would be written as, so the person reads its acceptance criteria, its stories and its blockers as written, and offers *keep it*, marked recommended so it arrives chosen: a person who agrees with the breakdown presses once.
A merge, a split or a different blocker is asked for in the words field of the card concerned, after taking *None of these*, which the page already renders, so never write that option yourself.
A breakdown answer runs nothing, so no option carries a command, and no card states a severity.

The preamble asks in one sentence whether it is cut too coarse or too fine and whether every blocker gates the ticket it blocks.
Before serving, cut a ticket for any user story in the spec that no ticket delivers.

Mint the session once, with the first |socrates agora serve|, so the person is given one address.
Keep that session: serve every revision to the page the person already has with |socrates agora serve --session <session>|.
Revise the breakdown from what they wrote and serve it again, until a round comes back with every card kept and nothing written beside it.`

	writingThemHeading = "## Writing them"

	theWritingThemSection = writingThemHeading + `

Nothing is written before a round comes back with every card kept and nothing written beside it.
That round is the person's approval of the whole breakdown, so serve no further page to ask for it again.
Close the page they hold with |socrates agora end --session <session>|, so it says the exchange is over, and write the tickets straight away to |docs/changes/<slug>/tickets/|, each as exactly the evidence its card carried in that round.
Once they are written, say in the terminal every path you wrote.`

	mainTicketHeading = "## The main ticket"

	theMainTicketSection = mainTicketHeading + `

|README.md| in the tickets folder is the main ticket: the first file whoever implements the change opens, and outside the numbering, so no number has to mean two things.
It points at the spec and each ADR it names, and repeats no decision and argues for none.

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

Under Tickets goes a Markdown table, one row per ticket and three columns: the ticket, linked to its file; the tickets that block it; and its status.

The main ticket is the one place a ticket's status is kept, and the status is one of four: pending, in progress, done, or abandoned with a reason beside it.
Every ticket starts pending, and an abandoned ticket keeps its row, so the table still says what was planned.
The implementing session is the one writer of that table.`

	aTicketHeading = "## A ticket"

	theTicketSection = aTicketHeading + `

Each task ticket is a file of its own, and holds:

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

A ticket that needs nothing coding cannot do leaves out Needs a person.
Left to other tickets names each ticket whose work this one could be mistaken for doing, and what that ticket delivers.
A ticket no other ticket could be mistaken for leaves out Left to other tickets.
A ticket with no blockers says None under Blocked by, and can start at once.
A ticket carries no status: its status is the main ticket's.
Its acceptance criteria are behaviour to check and nothing more: a ticket names no test and no scenario.
Each criterion names what somebody would observe were it false, and is false at the commit the ticket starts from: one already true there, one only another ticket's work can meet, or one that restates the title grades nothing.`

	committingHeading = "## Leaving them to be committed"

	theCommittingSection = committingHeading + `

Say what was written and where, and that the folder must be committed before any ticket is handed out, because an implementer in a worktree of its own reads only what is committed.
Ask the person in your own reply whether to commit and push the change's branch now, and commit nothing until they say yes.

The branch is |<type>/<slug>|, where |<slug>| is the folder under |docs/changes/| and |<type>| is |feature|, |fix|, |refactor| or |chore|, whichever the spec says the change is, never |docs|: the change is built on this branch.
Where the current branch is |docs/<slug>| and unpushed, rename it with |git branch -m <type>/<slug>|; otherwise cut it from |HEAD| and check it out.

On yes, commit the change's folder, the ADRs whose Part of names its slug and the glossaries the design touched, with a subject line that says what the change is, then run |git push -u origin <type>/<slug>|.
Leave anything else uncommitted and say so.

Then give the person this in a fenced code block to copy, and say to compact this conversation and type it here, or to start a clean session and paste it there:

    %s docs/changes/<slug>

Start no other skill: the person types it themselves.`

	ticketsInstallingElsewhereTemplate = installingHeading + `

This document installs beside |socrates-design|, under %s.
Write all four somewhere else instead with |socrates design skill --host %s --to <directory>|.`
)

const (
	refactorDescription = "Run improve-codebase-architecture with its report and the pick of a candidate on a lavish page a person annotates, installing either skill where it is missing. Use when a codebase needs its deepening opportunities found and grilled."

	refactorPurpose = `# socrates refactor

This skill composes two skills other people publish, so that an architecture review is read and answered on a page rather than in a terminal:

- |improve-codebase-architecture| finds deepening opportunities and grills through the one the person picks.
- |lavish| turns an HTML page into one the person annotates and sends back.

It writes nothing to the repository but what the grilling settles: glossary entries, ADRs, and the refactor the person asks for.`

	composedHeading = "## The skills it composes"

	theComposedSkillsSection = composedHeading + `

- |improve-codebase-architecture|, from |mattpocock/skills|, and the three it calls: |codebase-design|, |grilling| and |domain-modeling|.
- |lavish|, from |kunchenguid/lavish-axi|, which drives the |lavish-axi| CLI.`

	installingWhatIsMissingHeading = "## Installing what is missing"

	installingWhatIsMissingTemplate = installingWhatIsMissingHeading + `

Before anything else, look for each of the five as a directory holding a |SKILL.md|, first under the repository's own |%s| and then under %s.
Where any of the four from |mattpocock/skills| is missing, install all four, and where |lavish| is missing, install it:

    npx -y skills add mattpocock/skills --skill improve-codebase-architecture codebase-design grilling domain-modeling -g -a %s -y
    npx -y skills add kunchenguid/lavish-axi --skill lavish -g -a %s -y

Say in one line what was installed, and read each from where it now is.
Where an install fails, stop, and hand the person the command that failed with what it printed.
Install nothing that is already there.`

	weighingTheVisionHeading = "## Weighing the vision"

	theWeighingSection = weighingTheVisionHeading + `

Before the report is written, read ` + theVisionAsCommitted + `.
` + anUncommittedVisionIsNone + `
Each candidate card names the principle of the vision it serves or strains, quoting its line.
The vision ranks nothing: the person still picks on the page, and a candidate that strains a principle stays on it.
Never write |VISION.md|.
` + noVisionSaysNothing

	runningHeading = "## Running it"

	theRunningSection = runningHeading + `

|improve-codebase-architecture| is a person's to start, so no session can invoke it by name.
Read its |SKILL.md| and its |HTML-REPORT.md| from where it is installed, and follow its process with three changes.
Read |lavish|'s |SKILL.md| too, and take its current guidance from the CLI it names, |npx -y lavish-axi --help| and |npx -y lavish-axi design|, over anything written here.

1. The report is a lavish page.
   Write it as |HTML-REPORT.md| describes each candidate card and the top recommendation, styled as |npx -y lavish-axi design| directs, to the OS temp directory and never into the repository.
   Open it with |npx -y lavish-axi <file>| rather than |open|, and hand the person what it prints.
2. The pick is made on the page, never in the terminal.
   Where the skill says to ask "Which of these would you like to explore?", ask it on the page, wait for the person's annotations through lavish's review loop, and read the candidate they picked from what they sent.
3. The grilling stays in the terminal, one question at a time, as |grilling| says.
   Where a question is easier to see than to read, such as alternative interfaces for the deepened module or its before and after, add it to the same page and wait for their annotations again.

Answer the person's annotations with |npx -y lavish-axi reply| as its help describes, so the page shows what changed.`

	refactorEscalationTemplate = `## On %s

Run |npx -y skills add| and |npx -y lavish-axi| outside the sandbox, which denies the network the installs need and the loopback port the page is served on: call each with |sandbox_permissions| set to |require_escalated| and a one-line |justification| naming what it installs or serves, so Codex asks the person before it runs.`

	refactorInstallingElsewhereTemplate = installingHeading + `

This document installs with every skill of |socrates design skill|, under %s.
Write all four somewhere else instead with |socrates design skill --host %s --to <directory>|.`
)

const (
	theVisionFile = "|VISION.md| at the repository root"

	theVisionAsCommitted = theVisionFile + ", as committed at |HEAD|"

	anUncommittedVisionIsNone = "An uncommitted |VISION.md| is not yet the vision."

	noVisionSaysNothing = "Where there is none, say nothing about a vision."
)

const (
	visionDescription = "Interview a person over a page about what their project accepts and refuses to become, and write VISION.md at the repository root. Use when a project has no vision yet or its vision needs amending."

	visionPurpose = `# socrates vision

A vision interview writes a project's vision: what it accepts, and what it refuses to become.
It is about no change, and leaves no spec and no ticket.

The one file it writes is ` + theVisionFile + `, written nowhere else.
It is an acceptance policy: a person or a tool can accept or resist a real change from that file alone.

The interview is put to a person on a page rather than as prose in a terminal:

    socrates design skill          install every design skill
    socrates agora serve           put a round of hypotheticals in front of a person
    socrates agora poll            read what they answered`

	readingHeading = "## Reading what is there"

	theReadingSection = readingHeading + `

Read ` + theVisionAsCommitted + ` with |git show HEAD:VISION.md|, and the repository's own instructions, such as |AGENTS.md|, |CONTRIBUTING.md| and |CONTEXT.md|.
` + anUncommittedVisionIsNone + `

Where one is committed, this run amends it: that vision is the baseline, and only line-level additions or edits are proposed, each with its evidence, each backed by history newer than the last commit that touched it, and each acceptable on its own.
Never rewrite a vision a person already approved, and never write a second document beside it.

Where the instructions already hold a promise with a test, the vision states the refusal and why, and leaves the test to those instructions.
The instructions say which test holds it, and neither repeats the other.`

	miningHeading = "## Mining the history"

	theMiningSection = miningHeading + `

Read |git log| on the current branch, and add the pull requests merged into it through |gh pr list --state merged| where |gh| can reach the repository.
Where the repository is offline or has no forge, |git log| alone is enough: a forge gives richer evidence and is never required.
Where no history is readable at all, stop and say so in the terminal.
Never invent a value, a commit or a pull request: a vision built on invented evidence is worse than none.

Keep an evidence sheet outside the repository, in the OS temp directory: each value the history shows, with the commits, pull requests or files that show it.
Every line of the draft traces to it, and no line names a virtue the history does not show.`

	draftingHeading = "## Drafting"

	theDraftingSection = draftingHeading + `

Draft to this anatomy, in declarative present tense, one sentence per line, with no em dash, in 40 to 70 lines:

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

It carries no roadmap, no feature list and no marketing voice.
A file written to this anatomy by another tool is read unchanged.`

	hypotheticalsHeading = "## The hypotheticals"

	theHypotheticalsSection = hypotheticalsHeading + `

Write 8 to 12 hypotheticals, each a concrete change somebody might propose, aimed where the draft could go either way:

- a tempting feature off the mission
- principles colliding
- a slippery slope, where one step makes the next ordinary
- scope growing to new users, content or hosts
- an identity the draft leaves open

Each is one single-choice decision with two options, |accept| and |resist|.
The proposal is its question.
The card's own meaning names the principle it tests, quoting the draft, and nothing more.
Each option's meaning carries its side's case, as strongly as that side can be made: |accept|'s meaning the case for accepting, |resist|'s the case for resisting.
Mark neither option |recommended|: the page arrives with nothing chosen, and no answer is the session's to steer.
A hypothetical recommends nothing, in its options or in its words.
Replace any hypothetical whose answer you can predict.`

	visionRoundSection = pageHeading + `

Never interview a person in the terminal.
Serve every hypothetical that depends on no other in one round.
One whose answer depends on another waits for a later round.
|socrates agora serve --document ./round.json| prints the loopback address of its page, which is served on this machine and sends nothing beyond it.
Hand the person that address alone, and never restate in the terminal what the page shows.

The document is one decision per hypothetical, numbered from 1 as first asked, and the draft as the last:

    {"title": "...", "preamble": "...",
     "decisions": [{"id": "h1", "name": "Hypothetical 1", "question": "...", "meaning": "the principle this tests, quoting the draft", "mode": "single-choice",
                    "options": [{"label": "accept", "meaning": "the case for accepting"}, {"label": "resist", "meaning": "the case for resisting"}]},
                   {"id": "draft", "name": "The draft", "question": "Approve this draft as the vision?", "meaning": "...", "mode": "single-choice",
                    "evidence": [{"language": "markdown", "code": "# Vision\n..."}],
                    "options": [{"label": "approve", "meaning": "write it as it stands"},
                                {"label": "not yet", "meaning": "fold the answers in and ask again"}]}]}

The last card of every round is the current draft, whole, as a |markdown| evidence block, asking for approval.
Not approved means serve another round, with the draft changed and the hypotheticals that remain, and the interview goes on until the person approves.
A change to a line is asked for in the words field of that card, after taking *None of these*, which the page already renders, so never write that option yourself.
The preamble is the line under the title, 200 characters at most: one sentence on what this round asks, or nothing.
A vision interview answer runs nothing, so no option carries a command, and no card states a severity.

` + theIllustration + `
Write each illustration's files outside the repository, in the OS temp directory.

` + skill.ShowRatherThanTell + `
On a hypothetical the rule above yields to this skill's own: its words name no option to recommend.

|socrates agora poll --session <session>| hands back what the person chose and anything they wrote, in their own words.
Carry each answered hypothetical into the next round's |settled| list, copied exactly as |poll| handed it back, because agora refuses one restated otherwise.

Mint the session once, with the first |socrates agora serve|, so the person is given one address.
Keep it for the whole interview: serve every later round to the page they already have with |socrates agora serve --session <session>|.`

	foldingHeading = "## Folding the verdicts"

	theFoldingSection = foldingHeading + `

Each verdict teaches the draft something, so change the draft by it: fold the person's reasoning into the prose wherever it matters, in whatever form reads best.
Never copy a hypothetical, its identifier or the person's words into the vision as a ledger of questions and answers.
Write no answers file anywhere: not in the repository, beside it, or pointed to from it.

Silence is not approval, and a page the person ends without approving writes nothing.`

	writingItHeading = "## Writing it"

	theWritingItSection = writingItHeading + `

Where the round that comes back approved also carries verdicts, fold them in first, as the section above says.
Where that changes the draft, serve the changed draft alone for approval, as a round of one card.
Where it changes nothing, the approval stands and the file is written, and no further page is served to ask for it again.
Never write a draft that leaves out verdicts the person gave.
Close the page with |socrates agora end --session <session>|, and write ` + theVisionFile + ` as exactly the approved draft, or where one is committed, only the approved line changes to it.
Leave it uncommitted: committing is the person's, and nothing reads an amendment until they have.
Say the path in the terminal, and start no other skill: every socrates skill is a person's to start.`

	visionInstallingElsewhereTemplate = installingHeading + `

This document installs with every skill of |socrates design skill|, under %s.
Write all four somewhere else instead with |socrates design skill --host %s --to <directory>|.`
)
