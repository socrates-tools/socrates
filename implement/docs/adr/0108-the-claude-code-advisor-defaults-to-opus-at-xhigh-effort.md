# 108. The Claude Code advisor defaults to opus at xhigh effort

- Status: accepted
- Date: 2026-12-22
- Amends: ADR 105

## Decision

`roles.advisor.model` defaults to `opus` and `roles.advisor.effort` defaults to `xhigh`, which were `fable` and `medium` under ADR 105.
The person set this in their words: "i think for advisor, we can use opus + xhigh".

Everything else ADR 105 states stands: Codex's advisor stays on `gpt-6.2-astra` at `medium`, both implementers stay at `medium`, and `fable` stays a choice the menu offers.

`fable` was chosen as the stronger model, and with Claude Opus 5.6 it no longer clearly is.
On the day of this decision, Artificial Analysis put Opus 5.6 at `xhigh` at 62 on its Intelligence Index for $3.48 a task, and Claude Fable 5.2 at `medium` at $4.61 a task, reaching 62 only at `max` for $32.63.
Opus 5.6 was one day old, and no benchmark measured giving advice, so these figures may move.

The default is the alias rather than `claude-opus-5-6`, so it follows the Opus that Claude Code resolves it to.
The surprise is that a person who never touched their settings finds a different model answering their implementers after upgrading.

## Rejected

- The advisor stays on `fable` at `medium`.
  Declined in the person's own words above.
- `opus` at `high`, which was recommended and costs less a task.
  Declined in the person's own words above, in favour of `xhigh`.
- The full identifier `claude-opus-5-6` as the default.
  It would hold every installation on one release until socrates changed it.
