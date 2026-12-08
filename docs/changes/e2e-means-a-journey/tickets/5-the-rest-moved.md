# 5: Prompts, snapshots, records, scripts and repository files are tested where they live

## What to build

The end-to-end tests that run a whole review, or the binary, to check what one package builds move to that package, and the ones that never needed the binary move to where they belong:

- what a prompt says to `review/prompt`, what a snapshot holds to `review/snapshot`, the reviewer's process, stream and failures to `review/agent` or `review/reviewer`, a run record and its log to `review/runstore` or `review/runlog`, and what a run reports to `review/report` or `review/presentation`;
- reads of the `Makefile`, `NOTICE`, `LICENSE`, the site's build and the release configuration to `internal/convention`;
- the branches of `install.sh` to a test beside the script that runs it with a stub binary in the archive;
- the development build's stylesheet reloading to `agora/assets` or `agora/surface` under the `agoradev` tag, where the suite can run it.

`TestOneScenarioEveryVendor`, `TestTheInstallerPlacesTheArchiveForTheMachineAndEverySkill` and `TestAHostWithNoReviewerCLISetDecidesWhichReviewerRuns` are cut down as the spec says.

## Acceptance criteria

- [ ] Each moved test keeps its scenario name, was seen failing in its new place by breaking what it checks, and its end-to-end copy is gone.
- [ ] No moved test starts the `socrates` binary or runs a review.
- [ ] No test the spec lists as staying end to end is moved.
- [ ] The ceilings are lowered to what is left.
- [ ] `make fmt` and `make verify` pass.

## Blocked by

- 2
