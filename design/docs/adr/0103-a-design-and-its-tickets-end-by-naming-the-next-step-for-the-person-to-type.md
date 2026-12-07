# 103. A design and its tickets end by naming the next step for the person to type

- Status: accepted
- Date: 2026-12-07
- Part of: socrates-design
- Amends: ADR 49, which had a design's last step stop offering the tickets next

## Decision

Once a design has written its spec and its ADRs, it says that the usual next step is cutting the spec into tickets, and gives the line to type: `/socrates-tickets docs/changes/<slug>`, or `$socrates-tickets` on Codex.
Once `socrates-tickets` has written the tickets, it asks the person in its own reply whether to commit and push the change's branch.
On yes it commits the change's folder, the ADRs and the glossaries the design left, and runs `git push -u origin <type>/<slug>`.
It then gives the line `socrates-implement docs/changes/<slug>` in a fenced code block, to type after compacting the conversation or to paste into a clean session.

The branch is `<type>/<slug>` with `<type>` one of `feature`, `fix`, `refactor` or `chore`, never `docs`, because it is the branch the change is built on.
`socrates-implement` finds it and resumes on it, as its own instructions already say.

Two things are the surprise.
A skill now names another skill, which ADR 49 had stopped.
ADR 49's rule was that no skill invokes another, and naming a line for the person to type does not invoke anything: every skill stays person-only, and the person still types each one.
And the tickets skill now commits and pushes, which it had left to the person, but only after being asked and only on yes.

The person asked for it in their own words: "after socrates-design skill is invoked and the spec and adr are finalized and written, the skill should guide user whether he wants to invoke socrates-tickets next - that's usually the workflow anyway".

## Rejected

- Asking whether to start the next skill and starting it on yes.
  That is one skill invoking another, which ADR 49 forbids and `disable-model-invocation` blocks.
- Leaving the commit to the person.
  The tickets must be committed before an implementer in a worktree can read them, and the person had to remember it every time.
