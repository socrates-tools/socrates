# 105. The advisor has settings of its own, and every role runs at medium effort by default

- Status: accepted
- Date: 2026-12-08
- Part of: implement-advisor
- Amends: ADR 50, ADR 68
- Amended by: ADR 108, which moves the Claude Code advisor's defaults to `opus` at `xhigh`

## Decision

The advisor is configured as the implementer is, per ADR 50 and ADR 68: `roles.advisor.model`, `fable` by default, and `roles.advisor.effort` for Claude Code, and `roles.advisor.codex.model`, `gpt-6.2-astra` by default, and `roles.advisor.codex.effort` for Codex.
`socrates implement skill` writes a `socrates-advisor` agent definition and Codex role beside the implementer's, `socrates implement configure` offers the four rows and rewrites the installed advisor definition or role the moment one is confirmed, and `socrates implement config` reports them.

Every role's effort defaults to `medium`: the advisor's on both hosts, and the implementer's on both hosts, which were `high` under ADR 50 and ADR 68.
The person set this in the design, in their words: "the implementer's default should be medium - if it's not, lets change it along with this change too. For fable, just use medium as default".

Claude Code's advisor definition lists its tools, `Read, Grep, Glob, Bash, Write`, so it cannot Edit.
A Codex role cannot narrow its sandbox, because Codex drops `sandbox_mode` from a role and keeps the parent's permissions, so Codex's advisor reads only by its instructions.

The surprise is twofold: Codex's advisor names a model by default where Codex's implementer names none, and a person who never touched their settings finds their implementers one effort lower after upgrading.
What is bought is that the advisor's model is a setting the person can see and change like any other, and that cost follows the few questions that need a stronger model rather than every line an implementer writes.

## Rejected

- The advisor's model only is a setting, its effort fixed in the definition and the role.
  Declined without a word.
- The advisor is fixed at `fable` and `astra`, and nothing configures it.
  Declined without a word.
- The advisor defaults to `high`, `xhigh` or `max`.
  Declined in the person's own words above, in favour of `medium`.
- Codex's implementer stays at `high` with its advisor at `medium`, or both stay at `high` on Codex.
  Declined without a word.
- Claude Code's advisor holds every tool, held to reading by its instructions only, as Codex's is.
  Declined without a word.
- Codex's advisor names no model by default and runs on the session's.
  Declined without a word.
