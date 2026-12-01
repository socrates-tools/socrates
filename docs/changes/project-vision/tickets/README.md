# A project's vision, written once and respected by every tool

A project states what it accepts and what it refuses to become in `VISION.md`.
A new skill, `socrates-vision`, writes it through an interview, and design, implement, review and refactor read it without changing it.
The glossary entries this change rests on were written by its design and arrive with this folder.

Spec: [../spec.md](../spec.md). Decisions: [ADR 101](../../../adr/0101-a-project-states-what-it-refuses-to-become-in-one-file-one-skill-writes.md), [ADR 102](../../../../review/docs/adr/0102-review-carries-the-vision-read-at-the-base-commit.md).

## Working through the tickets

- Commit this folder before handing out any ticket.
- A ticket may start once every ticket it names as a blocker is done.
- Mark a ticket in progress before handing it out.
- Mark it done once its acceptance criteria hold and its work is committed.
- Mark it abandoned, with a reason, where building it turns out to be wrong, and in the same change every ticket it blocked takes its blockers in its place.

## Tickets

| Ticket | Blocked by | Status |
| --- | --- | --- |
| [1.1: socrates-vision writes a project's vision through an interview](1.1-vision-interview.md) | None | in progress |
| [1.2: socrates-design reads the vision and puts a collision to the person](1.2-design-reads-the-vision.md) | None | pending |
| [1.3: socrates-implement briefs and reviews against the vision and asks the person about a collision](1.3-implement-respects-the-vision.md) | None | in progress |
| [1.4: socrates-refactor says which principle each candidate serves or strains](1.4-refactor-weighs-the-vision.md) | None | pending |
| [1.5: socrates review carries the vision read at the base commit](1.5-review-carries-the-vision.md) | None | in progress |
