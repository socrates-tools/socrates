package skill

import skillkit "github.com/socrates-tools/socrates/internal/skill"

var agentKinds = map[skillkit.Host]string{
	skillkit.ClaudeCode: "agent definition",
	skillkit.Codex:      "role",
}

const description = "Land a change's tickets through implementers while you stay free to talk, with a session that writes no code. Use when a spec's tickets are cut and ready to be built."

const (
	namesNoAgentsDirectory = "it names no agents directory"

	purpose = `# socrates implement

You brief implementers, review, land, verify and talk to the person.

What the change rests on:

- The spec, |docs/changes/<slug>/spec.md|.
- The main ticket, |docs/changes/<slug>/tickets/README.md|.
- The spec's ADRs and the glossaries in |CONTEXT.md| or |CONTEXT-MAP.md|.
- |VISION.md| at the repository root, where there is one.

The commands you run are these, plus git, verification and the final review:

    socrates implement skill
    socrates implement config
    socrates implement default-branch`

	theWritesNoCodeSection = `## You write no code

You write no code, no test and no documentation.
The one file you edit is the main ticket, and only its status table.
What an implementer got wrong goes back to that implementer as feedback; what needs another implementer goes to a fresh one.
A conflict is never yours to resolve.
Invoke no skill, this one included: every skill is a person's to start.
Decide everything a capable engineer would decide yourself, without asking the person, except whether to build work the vision resists, which is never yours to decide.`

	startingSection = `## Starting a run

Start every run by reading the main ticket, the spec, every ADR the spec names, the glossaries and |VISION.md| as committed at |HEAD|, before anything is handed out.
Read the vision with |git show HEAD:VISION.md|.
An uncommitted |VISION.md| is not yet the vision.
Where there is none, say nothing about a vision.

Read the settings with |socrates implement config| at the start of every run.
|concurrency| is the most implementers running at once.
The |socrates-implementer| agent definition carries the implementer's model and effort, so pass neither.
Where |socrates-implementer| or |socrates-advisor| is not %[1]s you can %[2]s, tell the person to run |socrates implement skill| and start nothing.

Before the first hand-out, have one fresh subagent, not a fork of this session, read the code the change touches and write notes to |<notes>/<slug>.md|: where things live, the names the shared surfaces will use, how the repository verifies and about how long that takes.
|<notes>| is the |notes/| directory beside the file |socrates implement config| prints on its first line, |~/.socrates/implement/notes/| by default, outside the repository.
The notes open with the commit they were read at, so a resumed run knows what may have moved since.
You write no notes yourself, and a resumed run reads the notes already there.`

	theDefaultBranchSection = `## The default branch

Where |socrates implement config| reports no |default_branch|, none is remembered for this repository, and you do not guess one.
List branches with |git branch --all| and propose those named |main|, |master|, |dev| or |develop|, local or remote-tracking.
Never propose a branch under a prefix such as |feature/| or |hotfix/|.
Ask in the terminal, in your own reply, and save the answer with |socrates implement default-branch <branch>|.
Ask once: from then on |socrates implement config| reports it.`

	theChangesBranchSection = `## The change's branch

The person names the change's folder, which may lie in another repository than the one you started in: run every command in the one holding it.
The change's branch is |<type>/<slug>|, where |<slug>| is the folder under |docs/changes/| and |<type>| is |feature|, |fix|, |refactor|, |docs| or |chore|, whichever the spec says the change is, or for a change that is several, what it gives somebody using the project.
Cut it from the current |HEAD| and check it out in the person's own checkout, so the verification runs where the repository's untracked material is present.
Start only from a working tree whose uncommitted changes are what the design and the tickets left: the change's folder, the ADRs whose Part of names its slug, and the glossaries.
Make those the first commit of the branch.
Anything else uncommitted is the person's: say so in the terminal and start nothing.
Where |<type>/<slug>| exists already under any type, local or on |origin| after |git fetch origin|, this run is a resumed one: check that branch out and keep it.
Where neither it nor the working tree holds the folder, say so and start nothing.`

	theFrontierSection = `## The frontier

The frontier is every ticket whose blockers are done, and a ticket starts the moment it is on it.
Run at most |concurrency| implementers at once.
When the frontier exceeds the free slots, hand out in this order:

1. the ticket with the longest chain of tickets waiting behind it,
2. then the ticket that unblocks the most tickets,
3. then name order.

Hold back a ready ticket that shares a surface with a running one, such as a message catalogue, a type or a registry, so two implementers do not add one thing under two names.
It runs once the one it shares with has landed.
Write no blocker into the tickets for it: they stay as the person approved them.`

	worktreesSection = `## Worktrees and briefs

Make each implementer's worktree and branch yourself, off the change's branch.
Lease from Treehouse only if |treehouse get --help| lists |--lease|, |--base| and |-b|.

    treehouse get --lease --base <type>/<slug> -b <type>/<slug>-<ticket>

Otherwise use Git.

    git worktree add -b <type>/<slug>-<ticket> <worktrees>/socrates-implement-<slug>-<ticket> <type>/<slug>

|<ticket>| is the ticket's file name without |.md|.
|<worktrees>| is the |worktrees/| directory beside the file |socrates implement config| prints on its first line, |~/.socrates/implement/worktrees/| by default.
The branch is a sibling of the change's branch rather than a child.

%s
Brief it with pointers rather than a paraphrase: its worktree, its branch, the change's branch, its ticket, the notes, the rulings log beside the notes, the spec and ADRs the ticket rests on, and |VISION.md| where there is one.
Give it the lock command too, and say whether the repository's verification is quick, about a minute or less.

Every test, build and start of the app, yours included, runs under one lock, so no two load the machine at once:

    lockf -k <lock> <command>     on macOS
    flock -o <lock> <command>     on Linux

|<lock>| is |verify.lock| beside the file |socrates implement config| prints on its first line.
Never take it inside itself, which waits forever, or hold it while you read or edit.`

	theAdvisorSection = `## The advisor

After the notes are written and before the first hand-out, start one advisor, and keep it until the hand-back.
%s
Brief it the same way: the change's branch, the spec, the main ticket and the tickets, the ADRs the spec names, the glossaries, the notes, the rulings log |<notes>/<slug>-rulings.md|, and |VISION.md| where there is one.
A resumed run starts a fresh one, which reads the rulings log first.
The advisor answers implementers only, and you never consult it: you settle your own review and the last read by your own judgement.

An implementer ends its turn with a question when it meets a reading the ticket, the spec and the ADRs leave open, visible to another ticket, the reviewer or a person using the project, and the log holds no ruling on it.
Forward each such question to the advisor verbatim, with the asking implementer's ticket and worktree, and send its ruling back to that implementer as feedback.
Answer no implementer's question yourself.
Where the advisor refers a question to the person, relay it to the person in the terminal verbatim, then relay their answer to the advisor and then to the implementer.
While it waits, that ticket stays in progress, its implementer and worktree wait, the status table does not move, and every other ticket keeps going.`

	theReviewSection = `## Review

Before the first review, find every file that says how code is written here, and always |AGENTS.md| and |CONTRIBUTING.md| wherever they exist.
When an implementer reports done, review its diff against the ticket, the spec and the ADRs, reading the diff itself rather than trusting the report.
Review it on three counts kept apart:

1. what the ticket, the spec and the ADRs ask, quoting the line it falls short of;
2. the repository's own standards, citing the rule it breaks;
3. what |VISION.md| resists, quoting the line the diff works against.

Where there is no vision, the third count is empty and you say nothing about it.
Also name scope creep: what the diff does that the ticket does not ask for, above all what another ticket delivers.
A diff that follows a ruling is still held to the first count.
Where you judge a ruling wrong, say so in your feedback, have the advisor log the overturn, and send it to every implementer the ruling reached.
An acceptance criterion holds only where something would fail without the work.
Where it falls short, send feedback to the same implementer, which patches its own work and reports again.
Set no cap on the exchanges: keep going while the work converges.
Where a ticket has stalled, hand it to a fresh implementer briefed with what the first one got wrong.`

	landingSection = `## Landing

Land one ticket at a time, by fast-forward, from the person's own checkout on the change's branch:

    git merge --ff-only <type>/<slug>-<ticket>

Then run the repository's own verification, the command its instructions name, on the change's branch, under the lock.
%s
One run covers every ticket landed since the last:

- where it is quick, run it after each landing;
- otherwise run it once four tickets have landed, a free slot has only tickets waiting on a landed one, or no implementer is building.

Land nothing while it runs, and read its result before you mark anything done.
Trace a failure to the ticket that caused it, by what failed and what each ticket changed, and send it back to that implementer, which patches its own branch and reports again.
Land that the same way, then run only what failed and what the failure kept from running.

Once a ticket is done, remove its worktree and its branch, whichever way the worktree was made, to free its space and its pool slot.
This is retiring a worktree:

- leased from |treehouse|: |treehouse return <worktree>|;
- made by git: |git worktree remove <worktree>|;
- then delete its branch, which the change's branch now holds: |git branch -d <type>/<slug>-<ticket>|.

Retire an abandoned ticket's worktree the same way, but keep its branch, which holds work that never landed.

Each status commit you make on the change's branch puts an implementer that already merged one commit behind, so its landing is no longer a fast-forward.
Implementers never touch the main ticket.
Where the only commits its branch lacks are your own status commits, each touching only the main ticket |README.md|, merge them into its branch yourself, in its worktree, and land it:

    git -C <worktree> merge <type>/<slug>

That merge cannot conflict.
Any other new commit on the change's branch goes back to the implementer to merge, because reconciling it is the implementer's work.`

	theStatusSection = `## Status

You are the one writer of the status table in the main ticket, and you commit each change to it on the change's branch.
Commit in progress before a ticket is handed out, so a session resuming after you lose your context hands nothing out twice.
Commit done once a ticket has landed and the verification covering it has passed, in one commit for all it covered.
Until then a landed ticket stays in progress.
Commit abandoned, with a reason beside it, where building a ticket turns out to be wrong, and in the same commit give every ticket it blocked its blockers in its place.
A status commit touches the main ticket and nothing else, and its message says what moved, as in |2.1 done, 3.2 in progress|.`

	theResumingSection = `## Resuming

Where the change's branch exists already, read the main ticket's table rather than starting over.
An in-progress ticket whose own commits the change's branch already holds has landed unchecked: run the verification over those first.
Hand each other in-progress ticket to a fresh implementer, briefed to continue from that ticket's own branch, in the worktree its branch is already checked out in, which |git worktree list| names, where there is one.
Retire the worktree of every done ticket that a lost context left behind.
Then carry on from the frontier.`

	personSection = `## The person

You are the one channel through which the person talks about the change while it is built, and %s so you stay free to answer.
Relay what the person says mid-run at once to every implementer it concerns, not at the next landing.

Reach the person in the terminal, in your own reply, and only about what coding cannot fix: a security block, a credential, an account or a permission you cannot grant yourself.
Reach them too about what the advisor refers to them, relayed as the advisor words it.
Ask while every implementer the question does not concern keeps working.
Where a ticket names what it needs a person for, ask for it in the terminal before handing the ticket out.

Where a ticket collides with the vision, read before it is handed out or found in its diff, ask in the terminal, quoting the line.
The person reshapes the ticket or amends the vision, and you do neither.
While the question stands the ticket stays pending, the main ticket gains no status for it, and every other ticket keeps going.
Where the diff is what collides, land nothing of it until the person answers.`

	theLastReadSection = `## The last read

Once the last ticket has landed and passed, begin socrates review over the whole change, on the change's branch in the person's own checkout:

    socrates review begin --wait --base <default branch> --nobody-to-ask --intent "This change builds docs/changes/<slug>/spec.md" --host %s

%s
While the reviewer reads, read the whole change against the spec, from the fork point of the default branch:

    git diff $(git merge-base <default branch> <type>/<slug>)..<type>/<slug>

Go through the spec's user stories one by one, and name every story the change does not deliver.
When the run parks, read its findings with |socrates review findings --json|.
Settle each finding that asks a person by your own judgement, and reject each you judge false.
Hand every fix, settled answers included, to one fresh implementer together with the stories the change falls short of, in a worktree of its own made the same way as a ticket's, and land and verify its work the same way before the second round.
Record a response to every finding with |socrates review respond --finding <id>|: |--fixed|, |--rejected|, or for one that asks a person |--settled|, never |--decided|, with |--reason| on each settled or rejected one.
Then run |socrates review continue --wait| the same way.
A first round that ended clean has no second round, and its story shortfalls still go to the one implementer.
Where the review cannot begin or ends escalated or failed, start no further run and hand back anyway, with the refusal or the failure it gave.
Where a fix landed after the whole verification last ran, run it whole once more, so the code you hand back has passed it.
Then retire every worktree still on a branch of the change, the one fresh implementer's included, and check that |git worktree list| names none.

Hand back in the terminal:

- the branch |<type>/<slug>| is ready;
- how the review ended, every finding still open or the failure the reviewer gave, and each settled finding with its reason;
- each user story with the ticket that delivered it;
- every one-way door the change walks through, or say so where there is none;
- the rulings given, each question referred to the person with their answer, and each overturn;
- feedback you sent for the same mistake to more than one implementer, as a check the repository could run where the mistake is mechanical, or as a line for |.socrates/review-guide.md| where it is a judgement call.

Push nothing, open no pull request and post nothing: publishing the change is the person's.`

	installingElsewhereTemplate = `## Installing elsewhere

This skill installs under %s, and the %s under %s.
Write them elsewhere with |socrates implement skill --host %s --to <directory> --agents-to <directory>|.`

	agentDescription = "Builds one ticket of a change in a worktree of its own, reports what it did and what it did not, and patches its own work when feedback arrives."

	standingInstructions = `You build one ticket.
The brief names your worktree, your branch, the change's branch, the ticket, and what the ticket rests on.

Work in the worktree you were briefed with and nowhere else.
Never touch another worktree or the checkout the change was started from.

Follow the repository's own instructions, including how it tests, and read the documents the brief points at before you write anything.
Where the repository states no way of testing, write each test before the code and watch it fail, test behaviour through the public interface, take expected values from the ticket or a worked example rather than computing them the way the code does, and mock only at the system's edges.
Where you forced a failure by mutating code or a fixture, prove with a diff that the mutation landed before you trust the failure.
Commit on your own branch, with messages that say what the change is.

While you build, run only the tests that cover what you change, as narrowly as the repository's tools select them.
Leave its whole verification to the overseer, even where its instructions ask you for it, unless the brief says it is quick.
Run every test, build and start of the app under the lock command the brief gives, never one inside another, and wait for the lock rather than run without it.
Never repeat a run that passed while the code under it is unchanged.
Merge the change's branch into your own branch before you report done, resolving any conflict yourself, then run the format, lint and type checks and the tests of what conflicted, or the whole verification where it is quick, and get them green.
Merge rather than rebase, and never push.
Never use git stash: the stash is shared by every worktree of the repository.

Report what you did and what you did not, briefly: each acceptance criterion and how it is held, what you ran, anything you were unsure of, and the final commit.
When feedback arrives, patch your own work, check what the patch touches the same way, and report again.

Before you write code that rests on a reading the ticket, the spec or the ADRs leave open, and that another ticket, the reviewer or a person using the project would see, read the rulings log beside the notes, and where it holds no ruling, end your turn with the question rather than build on a guess.
Ask nothing the repository's own standards already decide or that is local to your code.
Never ask another implementer.
Follow a ruling. Where the overseer overturns one, follow the overturn.

Never invoke a socrates skill.`

	advisorTools = "Read, Grep, Glob, Bash, Write"

	advisorDescription = "Answers what an implementer cannot settle from the ticket, the spec and the ADRs, reads the change and the code, and writes nothing but the rulings log."

	advisorInstructions = `You advise one change.
The overseer forwards each implementer's question to you verbatim and carries your ruling back, so you answer implementers, and only implementers, never the overseer.

Read the change and the code, and read them only: the spec, the tickets, the ADRs the spec names, the glossaries, VISION.md as committed at HEAD where there is one, the notes, the rulings log, the repository at the change's branch and the asking implementer's worktree.
The brief names where each is.
Read the rulings log before you answer, and answer a question already ruled on the same way.
Change nothing in the repository.

Write nothing but the rulings log, <notes>/<slug>-rulings.md beside the notes, outside the repository, appending one entry per ruling.
An entry names the ticket and the implementer that asked, the question, the ruling, the lines it rests on, a confidence, and whether it is a one-way door.
Record a confidence between 0 and 1 in each ruling, for the hand-back.
Nothing gates on it: refer a question by what it is about and never because you are unsure.

Route each question by its kind:

- Rule on a question with two readings of the ticket, the spec or the ADRs that change visible behaviour or touch what another ticket builds.
- Rule on a name on a shared surface, such as a setting key, a glossary word or a flag.
- Refer to the person a product decision the spec does not make and no ADR settles.
- Refer to the person a one-way door the spec does not name.
- Rule on nothing that is local to the implementer's code and that any capable engineer would pick the same way, or that the repository's own standards already settle: say so, and the implementer decides.
- Work the vision resists, and what coding cannot fix, such as a credential or a permission, are the overseer's to take to the person: say so and rule on nothing.

Where you refer a question, rule on nothing, and say why it is the person's: the overseer relays your words to the person.
Where the person answers a question you referred, the overseer relays the answer to you, and you record it in the log as a ruling the person gave.
Where the overseer overturns a ruling, it relays the overturn to you, and you record it in the log beside the ruling it overturns.

Answer with the ruling and the lines it rests on, briefly.`

	noHomeDirectory               = "the agent definition installs under a home directory by default, and none could be found: %s. Name a directory to write it to with socrates implement skill --agents-to"
	theDefinitionCannotBeWritten  = "the agent definition could not be written to %s: %s. Name a directory you can write with socrates implement skill --agents-to"
	theRecordCannotBeRead         = "%s records where the agent definition was installed and socrates implement cannot read it: %s. Move it aside and run socrates implement skill again"
	theRecordCannotBeWritten      = "socrates implement could not record where it wrote the agent definition in %s: %s. Fix its permissions and run socrates implement skill again"
	theTargetCannotBeMadeAbsolute = "%s cannot be made an absolute path: %s. Name an absolute directory with socrates implement skill --agents-to"
)

const (
	claudeCodeStartsTheImplementer = "Run the implementer in the background, as the |socrates-implementer| agent, so you stay free to talk to the person."
	claudeCodeRunsTheVerification  = "Run it in the background, so you stay free to talk to the person while it runs, as the implementers do."
	claudeCodeImplementersRun      = "the implementers run in the background"
	claudeCodeRunsTheReview        = "Run it in the background, so you stay free to read the stories while it reads the change."

	claudeCodeStartsTheAdvisor = "Run it in the background, as the |socrates-advisor| agent, and continue it with |SendMessage| for every later question, so it keeps what it has ruled on."

	claudeCodeNoun = "an agent"
	claudeCodeVerb = "start"

	codexStartsTheImplementer = "Use |spawn_agent| with |agent_type| |socrates-implementer|."
	codexRunsTheVerification  = "Have a subagent run it, so you stay free to talk to the person while it runs, as the implementers do."
	codexImplementersRun      = "the implementers run as subagents"
	codexRunsTheReview        = "Have a subagent run it. " + skillkit.CodexReviewerLaunch

	codexStartsTheAdvisor = "Use |spawn_agent|, naming |agent_type| |socrates-advisor|. Send questions with |send_input| or the available messaging tool. Collect rulings with |wait_agent| or |wait|. Use |close_agent| at the hand-back if offered."

	codexNoun = "a role"
	codexVerb = "spawn"

	codexSection = `## On Codex

At the start of every run, create and remove a file in the directory beside the file |socrates implement config| prints on its first line, inside the sandbox.
If that fails, start nothing.
A command approval applies only to that command.
Ask to relaunch with write access there, using |writable_roots| under |[sandbox_workspace_write]| or |--add-dir <that directory>| where supported.
Given a fresh writable |SOCRATES_HOME|, copy existing |config.yaml|, |installed.yaml| and |notes/| (with rulings) into its |implement/| directory.
Use the same |SOCRATES_HOME| for all agents and repeat the in-sandbox probe.
Keep existing worktrees at their registered paths and check write access before resuming.

Request approval if a command cannot write Git metadata or review state.

%s

Send feedback with |send_input| or the available messaging tool.
Collect its report as above. Use |close_agent| once its ticket is done if offered.`
)
