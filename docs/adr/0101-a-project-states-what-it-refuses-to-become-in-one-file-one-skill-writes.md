# 101. A project states what it refuses to become in one file, and one skill writes it

- Status: accepted
- Date: 2026-12-01
- Part of: project-vision

## Decision

A project states its vision in `VISION.md` at the repository root: an acceptance policy of commitments, refusals and named non-goals, closing with "A change aligns when" and "A change should be resisted when".
Every socrates tool reads it, and none changes it on its own.

One skill writes it, `socrates-vision`, a vision interview installed by `socrates design skill`.
It borrows the method of kunchenguid/vision rather than composing that skill: mine the history, draft, put hypotheticals to the person, fold the verdicts in, and stop only on their approval.
It runs on agora, so the frontier, the settled list, the rule to show rather than tell and the person-only switch hold for it as for every other socrates skill.
It writes the same anatomy at the same path kunchenguid/vision does, so a vision written by either reads in the other.

design and implement read the vision as committed at HEAD.
An amendment a person has not committed is not yet the vision, so a tool never acts on one a person has not decided to keep.

Where design or implement meets work the vision resists, it stops and asks the person: a card of its own in design, a question in the terminal in implement while the ticket stays pending.
No tool decides on its own that the vision is wrong, and none decides on its own that the work should be dropped.
The person reshapes the work or amends the vision in a separate `socrates-vision` run, so the vision changes only in a commit of its own.

Where a repository has no vision, no tool says anything about it.
A project opts in by writing one.

## Rejected

- Composing kunchenguid/vision, installed on demand as `socrates-refactor` installs what it composes.
  It brings a second page and rules that can change under socrates.
- No skill, with socrates only reading a vision written by hand or by `/vision`.
  Most repositories would never have one, so every reader would do nothing.
- `VISION.md`, else the Vision section of `STRATEGY.md`, as kunchenguid/vision looks.
  Neither socrates nor the repositories it serves keep a `STRATEGY.md`, so it is ignored.
- `.socrates/vision.md`, beside the review guide.
  It hides the vision from people and from every other tool.
- Noting a collision and carrying on, or refusing the work outright.
  The first is easy to ignore, and the second makes the person amend the vision before they can even disagree with it.
- Every tool saying once per run that there is no vision, or design naming the skill once.
  Both are noise in every repository that never wants one.
- Reading the vision from the working tree, or from the default branch.
  The working tree acts on an amendment nobody committed, and design does not know the default branch.
- A new ticket status, `held`, or abandoning the ticket with the vision's line as the reason.
  A question in the terminal already exists for what coding cannot settle, and abandoning throws away a ticket the person may want once they amend the vision.
