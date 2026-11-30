# A page shows what words would make a person picture

The design and review skills stop treating a visual as an exception and must draw mockups, diagrams, tables and charts wherever words would make a person picture something.
The rule is written once in `internal/skill` and rendered into all three skills.

Spec: ../spec.md. Decisions: [ADR 100](../../../adr/0100-a-card-shows-what-words-would-make-a-person-picture.md).

## Working through the tickets

- Commit this folder before handing out any ticket.
- A ticket may start once every ticket it names as a blocker is done.
- Mark a ticket in progress before handing it out.
- Mark it done once its acceptance criteria hold and its work is committed.
- Mark it abandoned, with a reason, where building it turns out to be wrong, and in the same change every ticket it blocked takes its blockers in its place.

## Tickets

| Ticket | Blocked by | Status |
|---|---|---|
| [1: The rule is stated once and socrates-design renders it](1-design-renders-the-rule.md) | none | done |
| [2: socrates-review and its handover render the rule](2-review-renders-the-rule.md) | 1 | done |
| [3: A live design round and a live review are recorded](3-live-runs-recorded.md) | 2 | pending |
