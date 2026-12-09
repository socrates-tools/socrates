---
name: socrates-vision
description: Interview a person on a page about what their project accepts and refuses to become, and write VISION.md at the repository root. Use when a project has no vision yet or its vision needs amending.
---

# socrates vision

A vision interview writes a project's vision: what it accepts, and what it refuses to become.
It concerns no change, and leaves no spec and no ticket.

It writes one file, `VISION.md` at the repository root, written nowhere else.
The file is an acceptance policy: from it alone, a person or a tool can accept or resist a real change.

The interview happens on a page, not in the terminal:

    socrates design skill          install every design skill
    socrates agora serve           put a round of hypotheticals in front of a person
    socrates agora poll            read what they answered

## On Codex

Run `socrates agora serve`, `socrates agora poll` and `socrates agora end` outside the sandbox, which blocks the page's loopback port: set `sandbox_permissions` to `require_escalated` with a one-line `justification` naming the vision interview page, so Codex asks the person first.
Invoke no skill: every socrates skill is a person's to start.

## Reading what is there

Read `VISION.md` at the repository root, as committed at `HEAD` with `git show HEAD:VISION.md`, and the repository's own instructions, such as `AGENTS.md`, `CONTRIBUTING.md` and `CONTEXT.md`.
An uncommitted `VISION.md` is not yet the vision.

If one is committed, this run amends it: that vision is the baseline, and you propose only line-level additions or edits, each with its evidence, each backed by history newer than the last commit that touched it, and each acceptable on its own.
Never rewrite a vision a person already approved, and never write a second document beside it.

Where the instructions already hold a promise with a test, the vision states the refusal and why, and leaves the test to the instructions.
The instructions name the test, and neither repeats the other.

## Mining the history

Read `git log` on the current branch, plus the pull requests merged into it via `gh pr list --state merged` where `gh` can reach the repository.
Offline or without a forge, `git log` alone is enough: a forge enriches the evidence but is never required.
If no history is readable at all, stop and say so in the terminal.
Never invent a value, a commit or a pull request: a vision built on invented evidence is worse than none.

Keep an evidence sheet in the OS temp directory, outside the repository: each value the history shows, with the commits, pull requests or files that show it.
Every draft line traces to it, and no line claims a virtue the history does not show.

## Drafting

Draft to this anatomy, in declarative present tense, one sentence per line, no em dash, 40 to 70 lines:

    # Vision

    `{project}` exists so that {the reason the project exists}.
    It serves {the named user}, and it {what it turns their input into}.
    It owns exactly one thing: {the single owned surface}.

    ## {a principle, three to six of these}

    {Testable commitments and refusals, and why.}

    ## Scope

    {What this project is not, named concretely.}

    A change aligns when {testable positive criteria}.
    A change should be resisted when {testable negative criteria}.

No roadmap, no feature list and no marketing voice.
A file written to this anatomy by another tool is read unchanged.

## The hypotheticals

Write 8 to 12 hypotheticals, each a concrete change somebody might propose, aimed where the draft could go either way:

- a tempting feature off the mission
- principles colliding
- a slippery slope, where one step makes the next ordinary
- scope growing to new users, content or hosts
- an identity the draft leaves open

Each is one single-choice decision with two options, `accept` and `resist`, and the proposal as its question.
The card's own meaning names the principle it tests, quoting the draft, and nothing more.
Each option's meaning makes its side's strongest case: `accept`'s the case for accepting, `resist`'s the case for resisting.
Mark neither option `recommended`: the page arrives with nothing chosen, and steering the answer is not the session's.
A hypothetical recommends nothing, in its options or in its words.
Replace any hypothetical whose answer you can predict.

## Putting a round on a page

Never interview a person in the terminal.
Serve every hypothetical that depends on no other in one round; one that depends on another waits for a later round.
`socrates agora serve --document ./round.json` serves the round and prints its page's loopback address; the page sends nothing off this machine.
Give the person that address alone, and never restate the page in the terminal.

The document holds one decision per hypothetical, numbered from 1 as first asked, with the draft last:

    {"title": "...", "preamble": "...",
     "decisions": [{"id": "h1", "name": "Hypothetical 1", "question": "...", "meaning": "the principle this tests, quoting the draft", "mode": "single-choice",
                    "options": [{"label": "accept", "meaning": "the case for accepting"}, {"label": "resist", "meaning": "the case for resisting"}]},
                   {"id": "draft", "name": "The draft", "question": "Approve this draft as the vision?", "meaning": "...", "mode": "single-choice",
                    "evidence": [{"language": "markdown", "code": "# Vision\n..."}],
                    "options": [{"label": "approve", "meaning": "write it as it stands"},
                                {"label": "not yet", "meaning": "fold the answers in and ask again"}]}]}

The last card of every round is the whole current draft, as a `markdown` evidence block, asking for approval.
Until the person approves, serve another round with the draft revised and the hypotheticals that remain.
A change to a line is asked for in that card's words field, after taking *None of these*, which the page already renders: never write that option yourself.
The preamble is the line under the title: one sentence of at most 200 characters on what the round asks, or nothing.
A vision interview answer runs nothing: no option carries a command, and no card states a severity.

A decision may carry one illustration: an HTML file you write, named by path in a field of its own:

    {"illustration": {"path": "q3.html"}}

A relative path resolves against the document's folder, or the working directory when the document is piped in.
It renders in a sandboxed frame on the card: its scripts run but cannot reach the page or write into the answer.
The frame grows to fit the drawing and can expand to fill the window.
Put the files it references inside its folder, 16 MiB at most in total: HTML, CSS, JavaScript, JSON, SVG, PNG, JPEG, WebP, GIF, WOFF or WOFF2.
A reference outside the folder, a missing file, an unserved type or a total over the cap refuses the document, naming the decision and the file.
It may load scripts, styles and fonts from cdnjs.cloudflare.com, cdn.jsdelivr.net and unpkg.com only, and sends nothing anywhere.
Load /assets/tokens.css as a stylesheet to match the page.
Never draw code as an illustration on its own; code may appear inside a drawn screen or layout.
Write each illustration's files in the OS temp directory, outside the repository.

Show, don't tell: where words would make the person picture something, the card carries the picture.
These always do:

- A question or finding about what a person sees in a UI: an illustration of today's UI beside a mockup of each option, each under its option's label.
  Capture today's UI as a screenshot of the running product with any browser you have.
  If you cannot reach it, draw it from source and label it drawn, not captured; if the screen does not exist yet, say so in its place.
- A flow, architecture, sequence, state machine, data flow or dependency graph: a diagram in an illustration, as SVG or Mermaid loaded from cdn.jsdelivr.net.
- Options that differ on more than one axis: a table, one row per option, as an evidence block with `language` `markdown`.
- Numbers to compare, such as sizes, timings, thresholds or counts: a table or a chart.

A card with a picture keeps its own words to at most three short sentences besides its options: what is at stake and the option you recommend.
Open every illustration you wrote in a browser before serving, and fix any that is blank, broken or overflows.
Draw nothing that only repeats the words, and no picture for a choice that is a name or a single word.
On a hypothetical this skill's own rule overrides the one above: its words name no option to recommend.

`socrates agora poll --session <session>` returns what the person chose and wrote, verbatim.
Carry each answered hypothetical into the next round's `settled` list, copied verbatim from what `poll` returned, because agora refuses one restated otherwise.

Mint the session once, with the first `socrates agora serve`, so the person gets one address.
Keep it for the whole interview: serve every later round to the same page with `socrates agora serve --session <session>`.

## Folding the verdicts

Every verdict changes the draft: fold the person's reasoning into the prose wherever it matters, in whatever form reads best.
Never copy a hypothetical, its id or the person's words into the vision as a ledger of questions and answers.
Write no answers file anywhere: not in the repository, beside it, or linked from it.

Silence is not approval: a page the person ends without approving writes nothing.

## Writing it

If the round that comes back approved also carries verdicts, fold them in first, as above.
If that changes the draft, serve the changed draft alone for approval, as a round of one card.
If it changes nothing, the approval stands: write the file, and serve no further page to ask again.
Never write a draft that leaves out a verdict the person gave.
Close the page with `socrates agora end --session <session>`, and write `VISION.md` at the repository root as exactly the approved draft, or, where one is committed, only the approved line changes.
Leave it uncommitted: committing is the person's, and nothing reads an amendment until they commit it.
Say the path in the terminal, and start no other skill: every socrates skill is a person's to start.

## Installing elsewhere

This document installs with every skill of `socrates design skill`, under `~/.agents/skills`.
Write all four elsewhere with `socrates design skill --host codex --to <directory>`.
