# 1: The rule is stated and the end-to-end count is held

## What to build

`AGENTS.md` states, under the suite's invariants, what earns a test in `internal/e2e` and where everything else is tested, as ADR 106 says, and `CONTRIBUTING.md` points at it where it says how a change is tested.
`internal/convention` counts the `Test` functions in `internal/e2e` and the ones that reach a browser through any helper, and fails where either is over a ceiling it states.
The ceilings start at today's counts, so this ticket moves no test.
The CPU time and wall-clock time of one `make test` are measured and recorded in the main ticket's README as the baseline.

## Acceptance criteria

- [ ] `AGENTS.md` names the rule once, with the table of where each kind of check is tested, and cites ADR 106.
- [ ] A test in `internal/convention` fails where `internal/e2e` holds more `Test` functions than its ceiling, seen failing by adding one.
- [ ] The same test fails where more tests reach a browser than that ceiling, counting every helper that ends in a browser launch rather than a list of helper names, seen failing by adding one through `read()`.
- [ ] The baseline CPU time and wall-clock time of `make test` are written under the ticket table.
- [ ] `make fmt` and `make verify` pass.

## Blocked by

None.
