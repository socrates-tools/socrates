# An advisor answers what an implementer cannot settle

Each change gets one advisor, on a stronger model than the implementers, that rules on the readings a ticket, the spec and the ADRs leave open, before an implementer builds on a guess.
Questions travel through the overseer, who answers none herself, and what is the person's by its kind is referred to them word for word.
Every role's effort also defaults to `medium`.

Spec: ../spec.md. Decisions: [ADR 104](../../../../implement/docs/adr/0104-an-advisor-answers-what-an-implementer-cannot-settle-through-the-overseer.md), [ADR 105](../../../../implement/docs/adr/0105-the-advisor-has-settings-of-its-own-and-every-role-runs-at-medium-effort.md).

## Working through the tickets

- Commit this folder before handing out any ticket.
- A ticket may start once every ticket it names as a blocker is done.
- Mark a ticket in progress before handing it out.
- Mark it done once its acceptance criteria hold and its work is committed.
- Mark it abandoned, with a reason, where building it turns out to be wrong, and in the same change every ticket it blocked takes its blockers in its place.

## Tickets

| Ticket | Blocked by | Status |
| --- | --- | --- |
| [1.1: Implementers default to medium effort](1.1-implementers-default-to-medium-effort.md) | None | in progress |
| [1.2: Install the advisor](1.2-install-the-advisor.md) | None | done |
| [2.1: Configure the advisor](2.1-configure-the-advisor.md) | 1.2 | in progress |
| [2.2: The overseer relays to the advisor](2.2-overseer-relays-to-the-advisor.md) | 1.2 | pending |
