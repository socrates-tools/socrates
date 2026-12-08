# 106. An end-to-end test is a journey a person takes, and everything else is tested where it lives

- Status: accepted
- Date: 2026-12-08
- Part of: e2e-means-a-journey

## Decision

A test belongs in `internal/e2e` only where what it proves can be seen nowhere but across a real process boundary, the way a person meets it: the built binary run through a journey, with its exit code, a real repository, a real reviewer simulator, the page it serves in a real browser, or a real pseudo-terminal.
Each journey or capability has one test there, or a few where the variants differ in what a person would see, and no more.

Everything else is tested in the package that owns it:

| What is checked | Where it is tested |
|---|---|
| A flag, an exit code, a refusal or a message a command prints | The command package, by running its command tree in process with a temporary home |
| A setting the menu offers, a key press, a validator or a confirmation | `internal/settingsmenu` and each tool's configure package, by driving the menu model with key messages |
| What the page draws or does in the browser, and every state of a primitive | A real browser started once for the package, loading the built bundle from an in-process server with a fixture document, with no `socrates` binary |
| What a prompt, a snapshot, a run record or a parser holds | The package that builds it, as it already is for most of them |
| What a repository file, a script or the release states | `internal/convention`, or the job that publishes it |

The page tests share one browser and give each test a browser context of its own, so tests stay isolated without starting a browser each.
They need no Node, so `make verify` still runs Go alone, as ADR 79 promises.

`internal/convention` holds a ceiling on the number of tests in `internal/e2e` and on the number of them that open a browser, and a change that raises either says why in the same commit.

## Why

The suite had grown to 854 end-to-end tests, 394 of them each starting a Chrome of its own and 50 driving a menu one key at a time in a pseudo-terminal.
Read one by one, 86 proved a journey.
The rest checked one component state, one refusal or one sentence through the whole binary, and 225 repeated a package test that already existed.

They landed there because nothing lower could hold them: the command packages had no tests, and the page's client had no test home since ADR 96 moved all drawing into TypeScript and ADR 79 kept Node out of `make verify`.
The cost was a suite that saturates a laptop, and a test for a button that fails only after building a binary and launching a browser.

## Rejected

- A Node test runner for the client, such as vitest with happy-dom.
  It is the usual setup for TypeScript and gives the fastest feedback, but every contributor would then need Node for `make verify`, which ADR 79 refused.
- Keeping the suite and making each test cheaper: no race detector in `internal/e2e`, one shared browser, polling replaced by waiting.
  This change does all three for what remains, but on its own it leaves 768 tests proving the wrong thing in the wrong place.
- Lowering the parallelism of the suite.
  It trades the spike for a longer run and leaves the cause in place.
- Driving the page in a browser without any server, from a file URL.
  The page fetches its document and holds a stream, so it needs a server, and the in-process one is the real handler.
