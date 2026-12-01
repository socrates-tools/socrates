---
name: socrates-vision
description: Interview a person over a page about what their project accepts and refuses to become, and write VISION.md at the repository root. Use when a project has no vision yet or its vision needs amending.
---

# socrates vision

A vision interview writes a project's vision: what it accepts, and what it refuses to become.
It is about no change, and leaves no spec and no ticket.

The one file it writes is `VISION.md` at the repository root, written nowhere else.
It is an acceptance policy: a person or a tool can accept or resist a real change from that file alone.

The interview is put to a person on a page rather than as prose in a terminal:

    socrates design skill          install every design skill
    socrates agora serve           put a round of hypotheticals in front of a person
    socrates agora poll            read what they answered

## On Codex

Run `socrates agora serve`, `socrates agora poll` and `socrates agora end` outside the sandbox, which denies the loopback port the page is served on: call each with `sandbox_permissions` set to `require_escalated` and a one-line `justification` naming the page, which is the vision interview page, so Codex asks the person before it runs.
Invoke no skill: every socrates skill is a person's to start.

## Reading what is there

Read `VISION.md` at the repository root, as committed at `HEAD` with `git show HEAD:VISION.md`, and the repository's own instructions, such as `AGENTS.md`, `CONTRIBUTING.md` and `CONTEXT.md`.
An uncommitted `VISION.md` is not yet the vision.

Where one is committed, this run amends it: that vision is the baseline, and only line-level additions or edits are proposed, each with its evidence, each backed by history newer than the last commit that touched it, and each acceptable on its own.
Never rewrite a vision a person already approved, and never write a second document beside it.

Where the instructions already hold a promise with a test, the vision states the refusal and why, and leaves the test to those instructions.
The instructions say which test holds it, and neither repeats the other.

## Mining the history

Read `git log` on the current branch, and add the pull requests merged into it through `gh pr list --state merged` where `gh` can reach the repository.
Where the repository is offline or has no forge, `git log` alone is enough: a forge gives richer evidence and is never required.
Where no history is readable at all, stop and say so in the terminal.
Never invent a value, a commit or a pull request: a vision built on invented evidence is worse than none.

Keep an evidence sheet outside the repository, in the OS temp directory: each value the history shows, with the commits, pull requests or files that show it.
Every line of the draft traces to it, and no line names a virtue the history does not show.

## Drafting

Draft to this anatomy, in declarative present tense, one sentence per line, with no em dash, in 40 to 70 lines:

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

It carries no roadmap, no feature list and no marketing voice.
A file written to this anatomy by another tool is read unchanged.

## The hypotheticals

Write 8 to 12 hypotheticals, each a concrete change somebody might propose, aimed where the draft could go either way:

- a tempting feature off the mission
- principles colliding
- a slippery slope, where one step makes the next ordinary
- scope growing to new users, content or hosts
- an identity the draft leaves open

Each is one single-choice decision with two options, `accept` and `resist`.
The proposal is its question.
The card's own meaning names the principle it tests, quoting the draft, and nothing more.
Each option's meaning carries its side's case, as strongly as that side can be made: `accept`'s meaning the case for accepting, `resist`'s the case for resisting.
Mark neither option `recommended`: the page arrives with nothing chosen, and no answer is the session's to steer.
A hypothetical recommends nothing, in its options or in its words.
Replace any hypothetical whose answer you can predict.

## Putting a round on a page

Never interview a person in the terminal.
Serve every hypothetical that depends on no other in one round.
One whose answer depends on another waits for a later round.
`socrates agora serve --document ./round.json` prints the loopback address of its page, which is served on this machine and sends nothing beyond it.
Hand the person that address alone, and never restate in the terminal what the page shows.

The document is one decision per hypothetical, numbered from 1 as first asked, and the draft as the last:

    {"title": "...", "preamble": "...",
     "decisions": [{"id": "h1", "name": "Hypothetical 1", "question": "...", "meaning": "the principle this tests, quoting the draft", "mode": "single-choice",
                    "options": [{"label": "accept", "meaning": "the case for accepting"}, {"label": "resist", "meaning": "the case for resisting"}]},
                   {"id": "draft", "name": "The draft", "question": "Approve this draft as the vision?", "meaning": "...", "mode": "single-choice",
                    "evidence": [{"language": "markdown", "code": "# Vision\n..."}],
                    "options": [{"label": "approve", "meaning": "write it as it stands"},
                                {"label": "not yet", "meaning": "fold the answers in and ask again"}]}]}

The last card of every round is the current draft, whole, as a `markdown` evidence block, asking for approval.
Not approved means serve another round, with the draft changed and the hypotheticals that remain, and the interview goes on until the person approves.
A change to a line is asked for in the words field of that card, after taking *None of these*, which the page already renders, so never write that option yourself.
The preamble is the line under the title, 200 characters at most: one sentence on what this round asks, or nothing.
A vision interview answer runs nothing, so no option carries a command, and no card states a severity.

A decision may also carry one illustration, an HTML file you write and name by path in a field of its own:

    {"illustration": {"path": "q3.html"}}

A relative path resolves against the document's folder, or the working directory where it is piped in.
The file is drawn in a sandboxed frame on the card: its script runs, but it cannot reach the page or write into the answer.
The frame grows to its drawing and can be expanded to fill the window.
Write the files it references beside it, inside its folder, 16 MiB at most in all: HTML, CSS, JavaScript, JSON, SVG, PNG, JPEG, WebP, GIF, WOFF or WOFF2.
A reference outside the file's folder, a missing file, a type not served or a total over the cap refuses the document, naming the decision and the file.
A drawing may load scripts, styles and fonts from cdnjs.cloudflare.com, cdn.jsdelivr.net and unpkg.com and nowhere else, and it sends nothing anywhere.
To look like the page, load /assets/tokens.css as a stylesheet.

An illustration never draws code on its own: it may still show code inside a drawn screen or layout.
Write each illustration's files outside the repository, in the OS temp directory.

Show what words would make a person picture, rather than describing it.
A card that would have the person build a picture in their head carries the picture instead, and these four always do:

- A question or finding about what a person sees in a UI carries an illustration with the UI as it is today beside a mockup of each option, each under the label its option carries.
  Capture today's UI as a screenshot of the running product with whatever browser you have.
  Where you cannot reach it, draw it from the source and label it drawn, not captured, and where the screen does not exist yet, say so in its place.
- A flow, an architecture, a sequence, a state machine, data moving or what depends on what carries a diagram in an illustration, drawn as SVG or with Mermaid loaded from cdn.jsdelivr.net.
- Options that differ in more than one way carry a table, one row per option, as an evidence block whose `language` is `markdown`.
- Numbers to compare, such as sizes, timings, thresholds or counts, carry a table or a chart.

A card carrying a picture keeps its own words to at most three short sentences besides its options: what is at stake and the option you recommend.
Open every illustration you wrote in a browser before you serve the page, and fix one that is blank, broken or overflows.
Draw nothing that only repeats the words, and no picture for a choice that is a name or a single word.
On a hypothetical the rule above yields to this skill's own: its words name no option to recommend.

`socrates agora poll --session <session>` hands back what the person chose and anything they wrote, in their own words.
Carry each answered hypothetical into the next round's `settled` list, copied exactly as `poll` handed it back, because agora refuses one restated otherwise.

Mint the session once, with the first `socrates agora serve`, so the person is given one address.
Keep it for the whole interview: serve every later round to the page they already have with `socrates agora serve --session <session>`.

## Folding the verdicts

Each verdict teaches the draft something, so change the draft by it: fold the person's reasoning into the prose wherever it matters, in whatever form reads best.
Never copy a hypothetical, its identifier or the person's words into the vision as a ledger of questions and answers.
Write no answers file anywhere: not in the repository, beside it, or pointed to from it.

Silence is not approval, and a page the person ends without approving writes nothing.

## Writing it

Where the round that comes back approved also carries verdicts, fold them in first, as the section above says.
Where that changes the draft, serve the changed draft alone for approval, as a round of one card.
Where it changes nothing, the approval stands and the file is written, and no further page is served to ask for it again.
Never write a draft that leaves out verdicts the person gave.
Close the page with `socrates agora end --session <session>`, and write `VISION.md` at the repository root as exactly the approved draft, or where one is committed, only the approved line changes to it.
Leave it uncommitted: committing is the person's, and nothing reads an amendment until they have.
Say the path in the terminal, and start no other skill: every socrates skill is a person's to start.

## Installing elsewhere

This document installs with every skill of `socrates design skill`, under `~/.agents/skills`.
Write all four somewhere else instead with `socrates design skill --host codex --to <directory>`.
