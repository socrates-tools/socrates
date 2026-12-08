# 6: What stays end to end runs cheaply

## What to build

`make test` runs `internal/e2e` without `-race` and every other package with it.
`internal/e2e`'s remaining browser tests use `internal/testing/browser`, so they share one Chrome.
The harness waits on a process exiting or a line arriving where it can, rather than polling every 20 ms.
The ceilings are set to the end state, and the CPU time and wall-clock time of one `make test` are measured again and recorded beside the baseline.

## Acceptance criteria

- [ ] `make test` runs every package but `internal/e2e` with `-race`, and a check fails where the `Makefile` drops `-race` for any other package.
- [ ] `internal/e2e` starts one Chrome per run, held by a test.
- [ ] Every remaining wait in `internal/testing/harness` that polls names the signal it cannot wait on instead.
- [ ] `internal/e2e` holds the journeys the spec lists, or fewer where a ticket folded two together and said why, and nothing else.
- [ ] The measured CPU time and wall-clock time after the change are written beside the baseline.
- [ ] `make fmt` and `make verify` pass.

## Blocked by

- 3.1
- 3.2
- 3.3
- 4.2
- 4.3
- 5
