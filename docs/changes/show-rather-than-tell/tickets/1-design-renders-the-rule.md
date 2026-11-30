# 1: The rule is stated once and socrates-design renders it

## What to build

`internal/skill` states the rule ADR 100 names, once, naming no tool.
Every rendering of `socrates-design` carries it in its page section, and no longer tells the agent to skip an illustration where a sentence carries the choice.

## Acceptance criteria

- [x] The rule names the default, the four musts, the UI as it is today under the options' own labels, the label for a UI drawn from source and for a screen that does not exist yet, the limit of three sentences on a card's own words, the check in a browser before serving, and what is still not drawn.
- [x] A test in `internal/skill` fails where the rule stops naming any of these, and was seen failing by dropping one.
- [x] Every `socrates-design` rendering, for each host, carries the rule exactly once, and a test fails where it is missing or doubled, seen failing by rendering it twice.
- [x] No rendering says "Skip it where the choice is a name" or "costs the skill its ceiling".
- [x] `Ceilings` rises by what the rule measurably adds for each host, and `make skill` rewrites the committed renderings.
- [x] `make fmt` and `make verify` pass.

## Blocked by

None.
