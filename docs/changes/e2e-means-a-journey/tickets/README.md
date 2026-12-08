# An end-to-end test is a journey a person takes

`internal/e2e` keeps the 86 journeys a person takes, and every other test moves to the package that owns it, is deleted where a package test already proves it, or is deleted where it proves nothing.
The page gets a test home that needs no Node: one shared Chrome loading the committed bundle from the real handler served in process.

Spec: ../spec.md. Decisions: [ADR 106](../../../adr/0106-an-end-to-end-test-is-a-journey-a-person-takes.md).

## Working through the tickets

- Commit this folder before handing out any ticket.
- A ticket may start once every ticket it names as a blocker is done.
- Mark a ticket in progress before handing it out.
- Mark it done once its acceptance criteria hold and its work is committed.
- Mark it abandoned, with a reason, where building it turns out to be wrong, and in the same change every ticket it blocked takes its blockers in its place.

## Tickets

| Ticket | Blocked by | Status |
|---|---|---|
| [1: The rule is stated and the end-to-end count is held](1-the-rule-and-the-ceiling.md) | none | done |
| [2: Tests a package already proves, or that prove nothing, are deleted](2-duplicates-deleted.md) | 1 | done |
| [3.1: review's commands are tested in process](3.1-review-commands-in-process.md) | 2 | done |
| [3.2: agora's, design's, implement's and the dispatcher's commands are tested in process](3.2-other-commands-in-process.md) | 2 | done |
| [3.3: The settings menus are tested through the model](3.3-menus-through-the-model.md) | 2 | done |
| [4.1: The page has a test home with one shared browser and no binary](4.1-the-page-test-home.md) | 1 | done |
| [4.2: What the page does is tested in its home](4.2-page-behaviour-moved.md) | 2, 4.1 | done |
| [4.3: Every primitive is tested in the page's home](4.3-primitives-moved.md) | 2, 4.1 | done |
| [5: Prompts, snapshots, records, scripts and repository files are tested where they live](5-the-rest-moved.md) | 2 | done |
| [6: What stays end to end runs cheaply](6-what-remains-runs-cheaply.md) | 3.1, 3.2, 3.3, 4.2, 4.3, 5 | in progress |

## Baseline

One `make test` before any ticket moved a test, measured with `/usr/bin/time -l make test` on an Apple M5 Pro on battery power (54%, discharging).

- Wall-clock time: 141.06 s.
- CPU time: 920.85 s (502.03 s user plus 418.82 s system).
- `internal/e2e` alone took 137.4 s of it.

After the last ticket, one `make test` with a cold test cache, measured with `/usr/bin/time -l make test` on the same machine on AC power (100%, charged), so the comparison favours the after figures somewhat.

- Wall-clock time: 93.70 s.
- CPU time: 470.17 s (286.44 s user plus 183.73 s system).
- `internal/e2e` alone took 17.1 s of it, now run without `-race`.

