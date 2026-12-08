# An end-to-end test is a journey a person takes

Decisions: ADR 106.

## Problem Statement

`make verify` saturates a laptop.
Activity Monitor shows `e2e.test` alone at over 200% CPU, with dozens of Chrome processes beside it.

The cause is what the end-to-end suite in `internal/e2e` is asked to prove.
It holds 854 tests, nearly all running in parallel, and each builds on the real binary, a real repository, real git and a vendor simulator.
394 of them start a Chrome of their own, and 50 drive a settings menu one key at a time in a pseudo-terminal.
Read one by one, 86 of them prove a journey a person takes.
The rest check one thing that a package test could check:

| What the test checks | Tests | Example |
|---|---|---|
| One state of one page primitive, in a fresh Chrome | about 150 | `TestTheCatalogPressesAButtonWithTheKeyboard` |
| What the page does with one document, in a fresh Chrome | about 150 | `TestTheConfirmationNamesEveryBlankDecisionAndOnlyThose` |
| A flag, an exit code, a refusal or a sentence, through the binary | about 100 | `TestRespondRefusesWhatItCannotRecord` |
| One key press or one validator of a settings menu, in a pseudo-terminal | about 45 | `TestEscapingOutOfAFieldWritesNothing` |
| What a prompt, a snapshot or a run record holds, through a whole review | about 80 | `TestEveryRuleReachesTheReviewer` |
| A test some package already holds, often under the same name | 225 | `TestASmallChangeCarriesItsDiff` |
| Nothing a person could notice, or the test's own helper | 16 | `TestAPrimitiveDrawnWithoutAShadowRootIsReportedNamingIt` |

These tests ended up in `internal/e2e` because nothing lower could hold them.
`review/command`, `agora/command`, `implement/command` and `internal/dispatcher` have no tests at all.
The page's client has no test home, because ADR 96 moved all drawing into TypeScript and ADR 79 keeps Node out of `make verify`.

## Solution

Per ADR 106, `internal/e2e` keeps the journeys and everything else moves to where it lives:

- The 241 tests that repeat a package test or prove nothing are deleted, once the covering test is read and found to prove the same.
- The command packages gain in-process tests that run the command tree with a temporary home, and the flag, exit-code, refusal and wording tests move there.
- `internal/settingsmenu` and each configure package gain tests that drive the menu model with key messages, and the menu tests move there, leaving one pseudo-terminal test per menu.
- The page gets a test home that needs no Node: one Chrome started for the package, each test in a browser context of its own, loading the built bundle from the real handler served in process with a fixture document.
  The page and primitive tests move there.
- The remaining tests that check a prompt, a snapshot, a run record, a parser, a script or a repository file move to the package or the convention check that owns them.
- `AGENTS.md` states what earns an end-to-end test, and `internal/convention` holds a ceiling on how many there are and how many open a browser.
- What stays end to end runs without the race detector, shares one Chrome, and waits on signals rather than polling where the harness can.

Nothing a person using socrates meets changes.

## User Stories

1. As a contributor running `make verify` on a laptop, I want the suite to use a fraction of the CPU it uses today, so that I can keep working while it runs and my battery lasts.
2. As a contributor changing a primitive such as the button or the dialog, I want its tests to load the bundle in a browser that is already running, so that I learn about a mistake in seconds rather than after a binary is built and a browser launched.
3. As a contributor changing a refusal or a flag, I want its test beside the command that prints it, so that I find it where I changed the code and it runs without a review.
4. As a contributor changing the settings menu, I want each key and each validator tested against the menu model, so that a test for one row does not start a terminal.
5. As a contributor reading `internal/e2e`, I want every test there to be a journey a person takes, so that a failure there means a person would meet it.
6. As a contributor adding a test, I want `AGENTS.md` to say where it belongs and the suite to fail where the end-to-end count rises without a reason, so that the suite does not drift back.
7. As a contributor without Node, I want `make verify` to keep running Go alone, so that touching Go never needs the client's toolchain.
8. As a maintainer, I want every behaviour that a deleted test proved to still be proved somewhere, so that the suite gets cheaper without getting weaker.

## Implementation Decisions

**What stays end to end**

These 86 tests are the journeys the audit found.
A ticket may keep a test the list misses, or fold two of them into one, where it says why.

- review rounds: `TestTheCleanJourney`, `TestTheEscalatedJourney`, `TestTheJourneyOnARecordedAnswer`, `TestASilentReviewerIsAFailureJourney`, `TestTheDialogueJourney`, `TestTheRejectionRefusedJourney`, `TestTheAuthorEditsBetweenRounds`, `TestTheLoopAnswersAQuestionAndReachesAVerdict`, `TestARunWithNobodyToAskIsSettledByTheSessionThatBeganIt`, `TestAChangeThatIsNotMineIsForwardedDroppedOrRejected`, `TestAnAttachedFileReachesTheNextRoundsReviewer`, `TestANamedBaseReviewsTheBranchesOwnWork`, `TestANamedBaseIsPinnedForTheWholeRun`, `TestAProjectsGuidanceReachesTheReviewer`, `TestAVisionCommittedAtTheBaseReachesTheReviewerInASectionOfItsOwn`, `TestThePromptIsOnDisk`.
- review processes: `TestTheDefaultDoesNotBlock`, `TestTheCommandReturnsWhileTheReviewRuns`, `TestCancellingStopsEverything`, `TestCancellingStopsTheReviewerThatIsAnswering`, `TestCancellingWhileFollowing`, `TestCancellingARunWhoseReviewerWentAwayLiftsTheSeal`, `TestFollowingAReviewToACleanVerdict`, `TestAChildThatOutlivesTheAgentIsKilled`, `TestATeardownReapsEveryVendorsWorkersByProcessGroup`, `TestOneScenarioEveryVendor`, `TestAHostWithNoReviewerCLISetDecidesWhichReviewerRuns`, `TestAnUnsupportedCLIIsRefusedBeforeAnythingHappens`.
- the seal: `TestAReviewerThatWroteFailsTheRound`, `TestAWriteTheSealRefusedIsNotAFindingAgainstTheReviewer`, `TestAToolThatWritesCannotReachTheChangeUnderReview`.
- review and the page together: `TestTheWholeRoundIsHandedOverAsCardsInSeverityOrder`, `TestADecisionMadeOnThePageIsRecordedInTheTerminal`, `TestTheHandoverLoopIsDrivenThroughThePage`.
- agora serving: `TestServeReturnsBeforeThePersonHasReadAnything`, `TestTheSurfaceReportsThePortItWasGivenRatherThanTheOneItAskedFor`, `TestWhatACallerReadsIsTheAddressAndNothingElse`, `TestTheDefaultBindIsAFixedLoopbackPort`, `TestAPersonAnswersThroughSomethingStandingInFrontOfTheSurface`, `TestASessionIsMintedAndTheAddressHoldsIt`, `TestASessionIsNamedToPollIt`, `TestTwoSessionsAreServedAtOnceAndNeitherDisturbsTheOther`, `TestStoppingIsTheServerNotASession`, `TestASurfaceOfAnotherBuildHoldingNoSessionIsReplacedByTheBuildThatRanServe`, `TestTheRepositoryIsUntouched`, `TestOneVariableMovesEverythingBothToolsHave`.
- agora answering: `TestSendingWithoutEndingKeepsThePageOpen`, `TestTheWayBackIsWithdrawnOnceTheCallerCollectsAndThePageSaysSo`, `TestEndingClosesTheExchange`, `TestANewDocumentReopensAnEndedPage`, `TestAnAnswerOnePollPrintedIsPrintedAgainByPollLast`, `TestPollLastPrintsTheSecondAnswerCollectedAndNotTheFirstWithNoSurfaceRunning`, `TestAFileAttachedByTheButtonToADecisionAndOneToTheMessageComeBackFromPollWithAbsolutePathsHoldingTheirBytes`, `TestADecisionCanBeAnsweredWithoutAPointer`.
- the page and its server: `TestAfterStopAnOpenPageSaysItLostTheSurfaceAndIsTryingAgain`, `TestAPageWhoseSurfaceComesBackWithItsSessionStillHeldReconnectsAndShowsWhatItMissed`, `TestAPageWhoseSessionTheSurfaceNoLongerHoldsSaysSoOffersNothingAndStopsTrying`, `TestASendFromTheLastOfSevenPagesOpenOnOneSurfaceIsCollected`, `TestAPageHoldsItsStreamAsAWebSocketWithoutBreakingItsPolicy`, `TestRenderingNeedsNoNetwork`, `TestThePageAdoptsTheSharedStylesheetInEveryBadgeWithoutAPolicyViolation`, `TestADrawingIsShownOnItsCardWithItsOwnScriptHavingRun`, `TestADrawingsScriptCannotReachThePageOrAnythingOutside`, `TestADrawingThatGrowsAfterLoadingGrowsItsFrame`, `TestADrawingLinkingTheTokensIsPaintedWithThePagesFontsAndColours`.
- design rounds: `TestADesignRoundArrivesChosenAndWhatThePersonAnsweredReachesTheSession`, `TestASecondDesignRoundOpensWithWhatWasSettledAheadOfWhatIsStillOpen`, `TestAnsweringTheLastOpenQuestionLeavesThePageClosedOnceTheSessionEndsIt`, `TestEndingADesignRoundEarlyDeliversOnlyWhatWasAnsweredAndClosesTheExchange`.
- settings: `TestWithNoConfigurationFileEverySettingReportsItsDefault`, `TestTheMenuListsEverySettingWithTheValueInForce`, `TestChoosingAReviewerCLIWritesAFileHoldingOnlyThatSetting`, `TestWithNoTerminalConfigureRefusesAndWritesNothing`, `TestImplementConfigWithNoFileReportsEverySettingAtItsDefault`, `TestImplementDefaultBranchSavesTheBranchForTheRepositoryAndConfigReportsItThere`, `TestImplementConfigureWritesAConfirmedConcurrencyAndConfigReportsItAsSet`, `TestImplementConfigureRewritesTheInstalledDefinitionAtOnceForAModelAndAnEffort`.
- installing and building: `TestInstallingNamesThePath`, `TestOneCommandInstallsEverySkillEveryNamespaceOffers`, `TestImplementSkillWritesTheSettingsInForceUnderAgentsToAndRecordsTheLastPlace`, `TestOneNameIsInstalledAndNothingIsPutBesideIt`, `TestTheInstallerPlacesTheArchiveForTheMachineAndEverySkill`, `TestTheBuildSaysWhichCommitItCameFrom`, `TestATaggedBuildReportsItsVersion`, `TestAReleaseArchiveGivesWhatInstallingFromSourceGives`.
- the command line: `TestTheCommandLineBehavesAsItsScriptsSay`.

`TestOneScenarioEveryVendor` keeps a clean outcome and one failure per vendor, and its other outcomes move to `review/agent`.
`TestTheInstallerPlacesTheArchiveForTheMachineAndEverySkill` keeps one machine.
`TestAHostWithNoReviewerCLISetDecidesWhichReviewerRuns` keeps one host.
`TestAReleaseArchiveGivesWhatInstallingFromSourceGives` may move to the release job if that is where it can run, and then leaves the suite.

**Kept beyond the audit's list**

These 11 tests are on neither the 86 above nor any package's list, and a ticket kept each for the reason beside it.

- `TestAHeldDefaultPortIsRefusedRatherThanWalkedPast` and `TestAStatedReachedAtAddressPinsThePortToo`: in process they would bind the real default port, which a person's live surface may hold, so the refusal is shown against a port the test holds itself, through the built binary.
- `TestAnUnsupportedPlatformRefusesTheReviewBeforeAnythingStarts` and `TestReadingARunIsNotRefusedOnAnUnsupportedPlatform`: they prove what a binary built with the `noprocessgroups` tag does, and only a build with that tag can show it.
- `TestASealThatDoesNotHoldIsARefusal`: `review/snapshot` holds a test of the same name against a simulated seal, and this one adds a real filesystem that ignores permission bits, named by `SOCRATES_TEST_UNENFORCING_DIRECTORY`, so it skips where none is named.
- `TestTheBinaryWeighsWhatSomebodyHasSeen`: the weight of the linked binary with the page's bundle and fonts embedded exists only after a real build, and no in-process test sees it.
- `TestEveryRoundOfARunIsReviewedByTheCLIItsFirstRoundWas`: one run begun under one reviewer CLI is continued by a second supervisor process told another host, and the second round must still invoke the first CLI; `TestAHostWithNoReviewerCLISetDecidesWhichReviewerRuns` shows one begin only.
- `TestTheLoopCarriesTheSessionFromServeToPollAndReachesAVerdict`: unlike `TestTheLoopAnswersAQuestionAndReachesAVerdict`, which records the person's decision by `respond` with no page, this one takes the question through `agora serve`, an answer sent to the surface and `agora poll` on the session `serve` printed, then shows the polled words reach the next round's reviewer; `TestTheHandoverLoopIsDrivenThroughThePage` ends before a second round, and `TestTheWholeRoundIsHandedOverAsCardsInSeverityOrder` has no second round at all.
- `TestALaterRoundIsWrittenToThePageThePersonAlreadyHas`: no listed test serves a second round, so it alone shows that a later round of one review is written to the same address and session as the first.
- `TestAPageNobodyWaitsOnDoesNotStopTheLoop`: no listed test leaves a handed-over page unanswered, so it alone shows that `respond` and `continue` reach a clean verdict while that page stands open.
- `TestARoundThatCompletedAReviewIsHandedOverAsAPage`: `TestTheWholeRoundIsHandedOverAsCardsInSeverityOrder` shows one parked round, and this one hands over each of the four ends a round can reach (clean, parked with nothing to ask, parked with a question, escalated), checking the loopback address, the page heading and that its entries are what `findings` reported.

**Deleting what is proved elsewhere**

- A test is deleted as a duplicate only after the covering test is read and found to prove the same behaviour, not after a match by name.
- Where the covering test proves less, the missing part is added to it in the same commit, and the end-to-end test goes.
- A test that asserts only the suite's own helpers, only an element's internal structure such as a shadow root or a slot, or something the simulator ignores, is deleted.

**Command packages**

- `review/command`, `agora/command`, `implement/command`, `design/command` and `internal/dispatcher` gain test files that build the command tree with `NewRootCommand`, set its arguments, its output and its error streams, point it at a temporary home and run it in process.
- The exit code is read through the dispatcher's error-to-exit-code mapping, so a test asserts the code a person gets.
- A test that needs a run on disk builds one with `review/runstore` rather than running a review.
- The flag, exit-code, refusal and wording tests in `internal/e2e` move there.

**Settings menus**

- `internal/settingsmenu` gains tests that drive its bubbletea model with key messages and read the view, using a `Definition` built for the test.
- `review/configure` and `implement/configure` gain tests that drive the same model with their own `Definition`, for their rows, options, validators and the files they rewrite.
- The invariant in `AGENTS.md` that the menu is driven by the real binary in a pseudo-terminal is narrowed: one test per menu still does, proving that `configure` starts, draws, takes a key and writes a file, and every other menu test drives the model.

**The page**

- A new helper package, `internal/testing/browser`, starts one Chrome for a test package on first use and closes it when the package's tests end, and hands each test a browser context of its own.
  It keeps what `browsing()` in `internal/e2e/browser_test.go` does today: the profile, the flags, the deadline, and the record of requests and console messages.
- Page tests live in an external test package of `agora/surface`, serving the real handler in process with `httptest` and a fixture document, so what the page fetches and streams is what the binary serves.
- A failure the server would give, such as a send left unanswered or refused, is made by the in-process server or by intercepting the request in the browser, not by a second process.
- Primitive tests load the built bundle from the same in-process server on a fixture page that mounts the primitive, replacing the development-only catalog route in tests.
  The catalog route itself stays for people working on the client.
- The bundle loaded is the committed one `agora/assets` embeds, so no Node is needed and a stale bundle still fails the existing check.
- `agora/AGENTS.md`'s invariant that the page half is driven by a real browser against the real binary becomes: by a real browser against the real handler, with the journeys in `internal/e2e` against the real binary.

**Everything else**

- Tests of a prompt's wording move to `review/prompt`, of a snapshot to `review/snapshot`, of the reviewer's process and stream to `review/agent` or `review/reviewer`, of a run record to `review/runstore`, of what a run reports to `review/report` or `review/presentation`.
- Tests that read a repository file, the `Makefile`, `NOTICE`, `LICENSE` or the site's build move to `internal/convention`.
- Tests of `install.sh`'s branches move to a test beside the script that runs it with a stub binary in the archive, and the one happy path stays end to end.
- Tests of the development build's stylesheet reloading move to `agora/assets` or `agora/surface` under the `agoradev` tag where the suite can run it.

**What remains**

- `make test` runs `internal/e2e` without `-race` and every other package with it, because the code the race detector guards runs in the spawned binaries, which are not built with it.
- `internal/e2e` uses `internal/testing/browser`, so its remaining browser tests share one Chrome.
- The harness waits on a process exiting or a line arriving where it can, rather than polling every 20 ms.
- The CPU time and the wall-clock time of `make test` are measured once before the first ticket and once after the last, and both are recorded in the pull request.

**Holding the line**

- `AGENTS.md` states the rule from ADR 106 under the suite's invariants, and `CONTRIBUTING.md` points at it where it says how to test.
- `internal/convention` counts the `Test` functions in `internal/e2e` and the ones that reach a browser, through any helper, and fails where either is over its ceiling.
- Each ticket lowers the ceilings to what it leaves, and the last sets them to the end state.

## Testing Decisions

- A moved test keeps its scenario name, so the behaviour it proves can be traced from the old name to the new place with `git log -S`.
- A moved test is seen failing in its new place before the end-to-end copy is deleted, by breaking the behaviour it checks.
- The browser helper is held by a test that two contexts of one browser share no storage, mutated once by handing both the same context.
- The ceiling check is mutated once by adding a test over the ceiling.
- `make verify` passes after every ticket.

## Out of Scope

- A Node test runner for the client, which ADR 106 rejects.
- Changing what any command, the page or a skill does for a person.
- The vendor simulators and the recorded fixtures.
- Lowering the suite's parallelism, which stays at Go's default.
