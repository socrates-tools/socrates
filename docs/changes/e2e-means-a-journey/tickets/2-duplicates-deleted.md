# 2: Tests a package already proves, or that prove nothing, are deleted

## What to build

Every test in `internal/e2e` that repeats what a package test proves is deleted, and so is every test that proves nothing a person could notice.
The audit counted 225 of the first and 16 of the second, and named likely covering tests; those names are a starting point, not a verdict.

## Acceptance criteria

- [ ] Each deleted duplicate is deleted only after its covering test was read and found to prove the same behaviour; where the covering test proves less, the missing part is added to it in the same commit.
- [ ] Each test deleted as proving nothing asserts only the suite's own helpers, an element's internal structure, or something the simulator ignores, and the commit says which.
- [ ] No test the spec lists as staying end to end is deleted.
- [ ] Each commit message names the tests it deletes and, for a duplicate, the test that covers it.
- [ ] The ceilings from ticket 1 are lowered to what is left.
- [ ] `make fmt` and `make verify` pass.

## Blocked by

- 1
