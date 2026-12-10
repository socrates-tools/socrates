---
name: socrates-tickets
description: Cut a spec into tickets an implementer works through, written as files beside the spec, with one main ticket that holds the order and the status. Use when a spec under docs/changes/<slug>/ is ready to be built.
---

# socrates tickets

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
    socrates agora poll            read what they answered

## On Codex

Run `socrates agora serve`, `socrates agora poll` and `socrates agora end` outside the sandbox, which blocks the page's loopback port: set `sandbox_permissions` to `require_escalated` with a one-line `justification` naming the ticket breakdown page, so Codex asks the person first.
Invoke no skill: every socrates skill is a person's to start.

## The spec it starts from

Start from a spec at `docs/changes/<slug>/spec.md` and nothing else.
Read it whole, the ADRs its Decisions line names, and `CONTEXT.md`, or the glossaries a `CONTEXT-MAP.md` names, whose vocabulary every ticket uses.
A plan, an issue or a conversation is not a spec: tell the person to run a design first, and cut nothing.
The slug comes from the spec's path, and the tickets go to `docs/changes/<slug>/tickets/`.

If `docs/changes/<slug>/tickets/` already exists, write nothing and name the folder.
A person who wants a fresh cut removes it themselves.

## Slicing

Read the code the spec touches before slicing.
Cut the change into tracer-bullet tickets: each a vertical slice, a narrow path through every layer the behaviour needs, demoable or verifiable alone, and sized to fit one fresh context.
Never a horizontal slice of one layer.
A change that fits one fresh context is one ticket, and one ticket is a valid breakdown.

Prefactoring comes first: making the code easier to change is a ticket of its own, named as a blocker by every slice it helps.

The exception to vertical slicing is a wide refactor: one mechanical change that breaks every call site at once, so no slice of it lands green.
Sequence it as expand and contract: expand by adding the new form beside the old, migrate the call sites in batches each blocked by the expand, and contract by removing the old form in a ticket blocked by every batch.

A ticket carries no file path and no code snippet.
The exception is a prototype's snippet that states a decision more precisely than prose, such as a state machine or a type's shape, trimmed to the decision and marked as from the prototype.

## Blockers and waves

Each ticket names its blockers: the tickets that must be done before it can start, and no others.
Name a blocker only where the ticket cannot start without its work.

A ticket's wave is derived from its blockers, not chosen: 1 with none, otherwise one more than the highest wave among them.
A wave of one ticket names it `N-<task>.md`; a wave of several names them `N.1-<task>.md`, `N.2-<task>.md` and on, in breakdown order.
`<task>` is a few lower-case, hyphenated words in the glossary's vocabulary.

The name orders the folder and gates nothing.
A ticket starts once its own blockers are done, so `3.1` blocked only by `2.1` starts while `2.2` is still being built.

Names are fixed once written.
Abandoning a ticket later passes its blockers to the tickets it blocked and renames nothing, so no link breaks.

## Putting the breakdown on a page

Never put a breakdown to a person in the terminal.
`socrates agora serve --document ./breakdown.json` serves it and prints its page's loopback address, and `socrates agora poll --session <session>` returns what the person answered.
Give the person that address alone, and never restate the page in the terminal.

The document holds one card per proposed ticket, in wave order, each with the file name it would be written to as its id:

    {"title": "...", "preamble": "...",
     "decisions": [{"id": "2.1-parse", "question": "2.1: ...", "meaning": "delivers: ...",
                    "evidence": [{"language": "markdown", "code": "# 2.1: ...\n\n## What to build\n..."}],
                    "mode": "single-choice",
                    "options": [{"label": "keep it", "meaning": "cut as proposed", "recommended": true}]}]}

Each card states the ticket's title and what it delivers from the user's side.
Its evidence is one block holding the whole file it would be written as, so the person reads its acceptance criteria, stories and blockers as written.
It offers *keep it*, marked recommended so it arrives chosen: a person who agrees presses once.
A merge, a split or a different blocker is asked for in the concerned card's words field, after taking *None of these*, which the page already renders: never write that option yourself.
A breakdown answer runs nothing: no option carries a command, and no card states a severity.

The preamble asks in one sentence whether the cut is too coarse or too fine and whether every blocker gates the ticket it blocks.
Before serving, cut a ticket for any user story in the spec that no ticket delivers.

Mint the session once, with the first `socrates agora serve`, so the person gets one address.
Keep that session: serve every revision to the same page with `socrates agora serve --session <session>`.
Revise from what they wrote and serve again, until a round comes back with every card kept and nothing written beside it.

## Writing them

Write nothing until a round comes back with every card kept and nothing written beside it.
That round approves the whole breakdown, so serve no further page to ask again.
Close the page with `socrates agora end --session <session>` so it shows the exchange is over, and write the tickets immediately to `docs/changes/<slug>/tickets/`, each as exactly the evidence its card carried in that round.
Then list in the terminal every path you wrote.

## The main ticket

`README.md` in the tickets folder is the main ticket: the first file the implementer opens, outside the numbering so no number means two things.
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
The implementing session is the table's only writer.

## A ticket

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
Each criterion names what somebody would observe were it false, and is false at the commit the ticket starts from: one already true there, one only another ticket's work can meet, or one restating the title grades nothing.

## Leaving them to be committed

Say what was written and where, and that the folder must be committed before any ticket is handed out, because an implementer in its own worktree reads only what is committed.
Ask the person in your reply whether to commit and push the change's branch now, and commit nothing until they say yes.

The branch is `<type>/<slug>`: `<slug>` is the folder under `docs/changes/`, and `<type>` is `feature`, `fix`, `refactor` or `chore`, as the spec describes the change, never `docs`, because the change is built on this branch.
If the current branch is `docs/<slug>` and unpushed, rename it with `git branch -m <type>/<slug>`; otherwise create it from `HEAD` and check it out.

On yes, commit the change's folder, the ADRs whose Part of names its slug and the glossaries the design touched, with a subject line saying what the change is, then run `git push -u origin <type>/<slug>`.
Leave anything else uncommitted, and say so.

Then give the person this line in a fenced code block, and tell them to compact this conversation and type it here, or start a clean session and paste it there:

    $socrates-implement <repository top level>/docs/changes/<slug> on branch <type>/<slug>

`<repository top level>` is `git rev-parse --show-toplevel` in the person's own checkout, never a worktree's.

Start no other skill: the person types it themselves.

## Installing elsewhere

This document installs beside `socrates-design`, under `~/.agents/skills`.
Write all four elsewhere with `socrates design skill --host codex --to <directory>`.
