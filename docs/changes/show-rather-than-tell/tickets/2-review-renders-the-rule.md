# 2: socrates-review and its handover render the rule

## What to build

Every rendering of `socrates-review` and `socrates-review-handover` carries the rule ticket 1 states, in its page section.
The bar says it once, by one line pointing at the rule, in place of the line about showing what a person sees and the line restricting diagrams to workflows.
A finding about a screen shows the base, the change, and a mockup of each fix it offers.

## Acceptance criteria

- [x] Every rendering of both skills, for each host, carries the rule exactly once, and a test fails where it is missing or doubled.
- [x] No rendering says "Draw a diagram only where".
- [x] `PageBar` carries one line pointing at the rule, and the separate-lines check in `illustration_test.go` is replaced by that test.
- [x] The paragraph on a before and after drawing is folded into the UI must, which asks for a mockup per fix.
- [x] `Ceilings` and `HandoverCeilings` rise by what the rule measurably adds for each host, and `make skill` rewrites the committed renderings.
- [x] `make fmt` and `make verify` pass.

## Blocked by

- 1-design-renders-the-rule.md
