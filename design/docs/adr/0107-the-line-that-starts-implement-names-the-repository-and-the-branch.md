# 107. The line that starts implement names the repository and the branch

- Status: accepted
- Date: 2026-12-11
- Part of: socrates-design
- Amends: ADR 103, which gave the line as `socrates-implement docs/changes/<slug>`

## Decision

`socrates-tickets` gives the line `/socrates-implement <repository top level>/docs/changes/<slug> on branch <type>/<slug>`, or `$socrates-implement` on Codex.
`<repository top level>` is `git rev-parse --show-toplevel` in the person's own checkout, never a worktree's.

`socrates-implement` runs every command in the repository that holds the folder it was given, which may not be the one the session started in.
Where the working tree does not hold the folder, it runs `git fetch origin`, finds `<type>/<slug>` under any type, local or on `origin`, checks it out and resumes on it.
Where neither the working tree nor such a branch holds the folder, it says so and starts nothing.
Uncommitted work the design did not leave still stops the run before any checkout.

## Why

ADR 103 offers the line for a clean session, and a clean session starts wherever the person opens it.
A person whose clean session started in the parent directory of several repositories, with the checkout on another feature branch, was handed a path relative to a repository the session was not in, on a branch the checkout was not on.
The path found nothing, and the person had to write their own line naming the repository and the branch.

A worktree's path is never given because the tickets session may have pushed from a leased worktree and returned it, and the path would name a directory that no longer exists.

The skills' size ceilings rise by what the two rules cost.

## Rejected

- Naming only the branch, and leaving the repository to the directory the session starts in.
  A session started outside the repository still finds nothing.
- Having implement lease a worktree on the change's branch instead of checking it out in the person's own checkout.
  The overseer already runs the verification in the person's own checkout, where the repository's untracked material is present, and a second place would split that.
