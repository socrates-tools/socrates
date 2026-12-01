# A project's vision, written once and respected by every tool

Decisions: ADR 101, ADR 102.

## Problem Statement

socrates knows how a project's code is written, from `AGENTS.md`, `CONTRIBUTING.md` and `.socrates/review-guide.md`.
It knows what one change is for, from the change's spec.
It does not know what the project refuses to become.

So every design, every implementer and every reviewer works out the project's values again from scratch.
A design can settle a change the maintainer would have turned away on sight.
An overseer can land a ticket that is correct against its spec and still pulls the project somewhere it never meant to go.
A reviewer can pass a diff that follows every convention and quietly widens what the project is.

The values are in the history: the pull requests merged, the features declined, the bugs fixed at the root.
They are not written down anywhere a tool can read.

kunchenguid/vision (MIT) showed a way to write them down: mine the history, draft an acceptance policy, and sharpen it with hypotheticals only the author can answer.
This change brings that idea into socrates, as a skill of its own and as something every other tool reads.
The proposal page this design started from is `proposal.html` beside this spec.

## Solution

A project states its vision in one file, `VISION.md`, at the repository root, per ADR 101.
It is an acceptance policy: an identity line, three to six principles of testable commitments and refusals, a Scope naming what the project is not, and two closing tests, "A change aligns when" and "A change should be resisted when".

A new person-only skill, `socrates-vision`, is the one writer of that file.
It is a vision interview rather than a design: it is about no change and leaves no spec and no ticket.
It mines the repository's history, drafts the vision, and puts hypotheticals to the person on agora, each to accept or resist.
It folds every verdict into the draft and asks for approval on the last card of every round, until the person approves.
It ships beside `socrates-refactor` and `socrates-tickets`, installed by `socrates design skill`.

Every other tool reads the vision and none changes it:

- `socrates-design` reads it before the first round, and the spec it writes quotes the lines the change serves in a section of its own.
- `socrates-implement` points every brief at it and reviews each ticket against it as a count of its own.
- `socrates review` carries it into the reviewer's prompt, read at the run's base commit, per ADR 102.
- `socrates-refactor` says on each candidate which principle it serves or strains.

Where design or implement meets work the vision resists, it stops and asks the person.
The person reshapes the work or amends the vision in a separate `socrates-vision` run.
Where a repository has no vision, every tool says nothing about it.

## User Stories

1. As a maintainer, I want an interview that drafts my project's vision from what I have actually merged, so that the vision states values I hold rather than generic virtues.
2. As a maintainer, I want every principle in the draft to cite real commits or pull requests, so that I can check each line against what I did.
3. As a maintainer whose repository has no readable history, I want `socrates-vision` to stop and say so, so that it never invents values for me.
4. As a maintainer, I want the hypotheticals to sit where yes and no are both defensible, with the case for each side written out, so that answering them teaches the draft something it could not have guessed.
5. As a maintainer, I want no hypothetical to arrive with an answer already chosen, so that the page does not steer me.
6. As a maintainer, I want every hypothetical whose answer does not depend on another in one round, so that I answer them in one sitting rather than one page at a time.
7. As a maintainer, I want the current draft on the last card of every round, with a choice to approve it, so that I always see what my answers changed and the interview ends only on my word.
8. As a maintainer, I want my reasoning folded into the vision's prose rather than kept as a list of questions and answers, so that the vision reads on its own.
9. As a maintainer with a vision already, I want `socrates-vision` to propose only line-level changes backed by history newer than the vision, so that a second run amends rather than rewrites.
10. As a maintainer, I want `socrates-vision` to leave `VISION.md` uncommitted, so that I commit the vision myself and no tool reads an amendment I have not committed.
11. As a maintainer whose repository is offline or has no forge, I want `socrates-vision` to work from `git log` alone, so that a forge is a source of richer evidence and never a requirement.
12. As a maintainer who already wrote `VISION.md` with kunchenguid's `/vision`, I want socrates to read it unchanged, so that I do not keep two visions.
13. As a person running a design, I want the design to read the vision before it writes its first question, so that no card offers something the vision already refuses without saying so.
14. As a person running a design, I want a change that collides with the vision put to me on a card of its own, so that I choose between reshaping the change and amending the vision, and nothing is decided silently.
15. As a person reading a spec, I want a Vision section after the Problem Statement quoting the lines the change serves, so that the reason the change belongs here is stated before how it is built.
16. As a person reading a spec in a repository with no vision, I want no Vision section at all, so that the spec carries no empty heading.
17. As a person running implement, I want each implementer briefed with a pointer to the vision, so that an implementer does not build against it out of ignorance.
18. As a person running implement, I want the overseer to review each ticket's diff against the vision on a count kept apart from the spec and the repository's standards, quoting the line it works against, so that a vision problem is never mistaken for a convention problem.
19. As a person running implement, I want a ticket that collides with the vision asked about in the terminal while it stays pending, so that every other ticket keeps going while I decide.
20. As a person running review, I want the reviewer to read the vision as it stood at the base commit, so that a change cannot rewrite the vision it is judged by.
21. As a person running review, I want a change that works against a line of the vision reported as a finding that asks me, quoting the line, so that I decide whether the change or the vision is wrong.
22. As a person running review, I want nothing about severity, action or the verdict to be derived by code from the vision's words, so that the vision informs the reviewer and never gates the run on its own.
23. As a person running review on a change that edits `VISION.md`, I want the run to say the change amends the vision and that the next review carries the amendment, so that the base-commit rule explains itself the first time it applies.
24. As a person running review with a vision over the ceiling, I want the review to run without it and tell me its size and the ceiling, so that an oversized vision is never truncated into rules it did not state.
25. As a person running review in a repository with no vision, I want nothing said about it, so that the feature is invisible until a project opts in.
26. As a person running refactor, I want each candidate to say which principle of the vision it serves or strains, so that I pick a deepening the project wants.
27. As a contributor to socrates, I want the vision to say why a promise is made and `AGENTS.md` to say which test holds it, so that a promise like "socrates sends nothing beyond this machine" lives in both with neither repeating the other.
28. As a contributor to socrates, I want "vision" defined once in the root glossary, so that every tool means the same thing by it.

## Implementation Decisions

### The vision

- The vision lives in `VISION.md` at the repository root and nowhere else. No `STRATEGY.md` section, no `.socrates/` path and no setting moves it.
- Its anatomy follows kunchenguid/vision so a file written by either tool reads in the other: an identity opener, three to six principle sections, a Scope with named non-goals, then "A change aligns when" and "A change should be resisted when". One sentence per line, no em dash, 40 to 70 lines.
- Only `socrates-vision` writes it. design, implement and refactor may propose an amendment to the person and never apply one.
- A promise socrates tests belongs in both places: `VISION.md` states the refusal and why, and `AGENTS.md` states the invariant and the test that holds it.

### `socrates-vision`

- A new skill rendered by `design/skill`, beside `refactor.go` and `tickets.go`, in a `vision.go` with its strings in `design/skill/messages.go`. `skill.All()` gains it, so `socrates design skill` and the top-level `socrates skill` install it for every host.
- It is person-only by each host's own switch, per ADR 49 as amended by ADR 67, and is held by the suite's check over every committed skill.
- It serves a question page, so it carries the rule to show rather than tell exactly once, as `internal/skill` states it, per ADR 100, and the invariant that names the skills carrying it gains `socrates-vision`.
- It states its own ceiling, as every skill does.
- Its steps:
  1. Read `VISION.md` at HEAD. Present means delta mode: the vision is the baseline, and only line-level additions or edits backed by history newer than its last commit are proposed, each acceptable on its own.
  2. Mine the history: `git log` on the current branch, plus merged pull requests through `gh` where `gh` can reach the repository. Where no history is readable, stop and say so.
  3. Keep an evidence sheet, value to commits, pull requests or files, outside the repository. Every drafted line traces to it.
  4. Draft to the anatomy above.
  5. Write 8 to 12 hypotheticals aimed where the draft could go either way: tempting features off the mission, principles colliding, slippery slopes, scope growing, identity left open. Replace any whose answer can be predicted.
  6. Serve every hypothetical whose answer does not depend on another in one round. Each is a single-choice decision with two options, accept and resist, the proposal in its question, and the principle it tests and the case for each side in its meaning. No option is marked recommended.
  7. The last card of every round is the current draft as a `markdown` evidence block, asking for approval. Not approved means fold the verdicts and serve another round.
  8. Fold each verdict's reasoning into the prose. Never copy a hypothetical, an identifier or the person's words verbatim as a ledger, and write no answers file anywhere.
  9. On approval, write `VISION.md` and leave it uncommitted. Say the path in the terminal and start no other skill.
- It uses one agora session for the whole interview, as a design does.

### `socrates-design`

- Before the first round, read `VISION.md` at HEAD, beside `CONTEXT.md`. An uncommitted `VISION.md` is not yet the vision.
- A card whose option the vision resists says so in that option's meaning, quoting the line.
- A change that collides with the vision gets a card of its own offering to reshape the change or to amend the vision in a separate `socrates-vision` run. It is never applied silently.
- The spec template gains one section, `Vision`, between Problem Statement and Solution, quoting the lines the change serves, each with one sentence on how. Where there is no `VISION.md`, the section is left out, and the skill names the template's sections in their new order.
- Where there is no vision, the skill says nothing about one.

### `socrates-implement`

- The overseer reads `VISION.md` at HEAD at the start of every run, with the spec, the ADRs and the glossaries.
- Every brief points at `VISION.md` beside the spec and the ADRs, as a pointer rather than a paraphrase.
- Review gains a third count kept apart from the other two: what the vision resists, quoting the line.
- A ticket that collides with the vision, read before hand-out or found in its diff, is asked about in the terminal, as a ticket that needs a person is. It stays pending, every other ticket keeps going, and no new status is added to the main ticket.
- This is the one exception to "settle everything a capable engineer would decide by your own best judgement": whether work the vision resists should be built is never the overseer's to decide.
- The last read needs no change: `socrates review` carries the vision itself.

### `socrates review`

- A new package `review/basefile` holds what reading a repository file at the base commit means: `At(ctx, repositoryRoot, base, path, stated)` returning a `File` with its path, text, size, ceiling, whether it is at the base and whether it is too large, the `Outcome` type with `None`, `Carried`, `OnlyInTheChange` and `OverTheCeiling`, `File.Reached(changed)`, and `DefaultCeiling`. It neutralises the text as `guidance` does today.
- `review/guidance` keeps `Path` and `At`, and `Guide` embeds `basefile.File`. Its body, its ceiling fallback, `Outcome` and `Reached` move to `basefile`.
- A new package `review/vision` holds `Path = "VISION.md"`, `Vision` embedding `basefile.File`, and `At(ctx, repositoryRoot, base, stated)`. Neither `guidance` nor `vision` imports the other.
- Each file is held on its own to `guidance_ceiling`. No new setting, so `socrates review config` and `configure` are unchanged.
- `review/reviewer/begin.go` reads the vision at the base beside the guide, and records `EventVisionUnread` when the change carries a vision the base does not, and `EventVisionOverTheCeiling` with the size and the ceiling. It records nothing when there is none.
- `review/runstore` gains `Vision basefile.Outcome` on `Start` and `Run`, serialised as `vision`. `ReviewGuide` becomes `basefile.Outcome` and keeps its JSON name, so earlier runs still read. A run stored before this change reads its vision as `None`.
- `review/reviewer/supervise.go` reads the vision for every round at the run's base and passes its text to the prompt.
- `review/prompt` gains `Request.Vision` and a section headed "What this project refuses to become", straight after the guide's section and before "What to report". Its preamble is its own: the project wrote it and nobody checked it against the code; it adds to the rules and withdraws none; it decides no severity and no action, nor whether a finding is reported; and where the change works against one of its lines, report that as a finding whose action is `ask-user`, quoting the line.
- What the person is told when the change amends the vision, or the vision is over the ceiling, lives in review's `messages.go`, and names what they can do, as the guide's do.

### `socrates-refactor`

- Before the report, read `VISION.md` at HEAD where it exists.
- Each candidate card says which principle it serves or strains. The person still picks.

### Glossaries and decisions

- `CONTEXT.md` defines **vision**. `design/CONTEXT.md` defines **vision interview** and **hypothetical**. Both are already written.
- ADR 101 records the vision, its one writer and its readers. ADR 102 records review carrying the vision at the base.
- `NOTICE` credits kunchenguid/vision if any of its text is carried into a skill.

## Testing Decisions

The seams are the ones the suite already uses for the guide and for every skill.

- `design/skill`: tests over the rendered `socrates-vision`, named for their scenario, following `refactor_test.go` and `tickets_test.go`. It is person-only on both hosts; it names `VISION.md` and only that path; it mines `git log` and stops without history; hypotheticals carry no recommended option; the draft is the last card of every round; it writes no answers file; it leaves the file uncommitted and starts no other skill. The existing ceiling, host, name and prohibitions tests cover it once it is in `skill.All()`.
- `design/skill`: `spec_test.go` checks the new section order and that the Vision section is left out without a vision. A test checks the design skill reads the vision before the first round and puts a collision on a card of its own.
- `internal/skill`: the check that every skill serving a question page carries the show-rather-than-tell rule once covers `socrates-vision`.
- `implement/skill`: `overseer_test.go` checks the brief points at `VISION.md`, review keeps three counts apart, and a collision is asked about in the terminal while the ticket stays pending.
- `review/basefile`, `review/guidance` and `review/vision`: unit tests on outcomes, ceilings and neutralising, moved from `guidance_test.go` where they now test `basefile`.
- `review/prompt`: the vision section sits after the guide's, carries its preamble, and is absent when the vision is empty.
- `internal/e2e`: a test beside `guidance_test.go`, driving the real binary over a real repository. A vision committed at the base is carried; a vision only in the change is not carried and the run says the change amends the vision; a vision over the ceiling is not carried and the run says its size and the ceiling; with no vision, nothing is said. This catches the base-commit rule end to end and does not check what a model does with the vision.

Each test fails for the right reason before the work makes it pass, and one guard per seam is mutated on purpose to show it bites.

## Out of Scope

- `STRATEGY.md`, or any other place a vision could live.
- A setting of its own for the vision's ceiling, or one budget shared with the guide.
- Any code that derives a severity, an action, a verdict, a state or an exit code from the vision's words.
- Reading the vision from the working tree or the default branch.
- A new ticket status.
- Committing `VISION.md` for the person.
- Composing kunchenguid/vision's own skill or its lavish board.
- Any tool saying a repository has no vision.

## Further Notes

- Once this change lands, run `socrates-vision` on socrates itself. That vision is the first real one, and it is where "socrates sends nothing beyond this machine" moves to state the refusal while `AGENTS.md` keeps the invariant.
- The decisions on the proposal page came before this design's agora rounds: build the skill natively on agora, keep the vision in `VISION.md` only, ask the person on a collision, and say nothing where there is none. They are recorded here and in ADR 101 as the person settled them there.
