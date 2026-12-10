# socrates design

`socrates design` is a skill rather than a tool.
The namespace holds one operation, `socrates design skill`, which installs its four skills: `socrates-design`, which runs the interview, `socrates-tickets`, which cuts the spec it left into tickets, `socrates-refactor`, which runs an architecture review on a lavish page, and `socrates-vision`, which interviews a person about what their project refuses to become and writes `VISION.md`.
A design interviews a person over agora and leaves a spec and its decisions behind, and it knows nothing about review or implement.

This file is design's layout and invariants.
`/AGENTS.md` holds the suite's, `CONTEXT.md` here holds design's vocabulary, and `docs/adr/` here holds design's decisions.

## Layout

- `design/command` - the command tree: one operation, `skill`, that installs all four skills.
- `design/skill` - the source of all four skills. The design's: the rounds, the page, what was settled, the vision, the glossary, the spec, the decisions, when the frontier empties, ending early, and installing elsewhere. The tickets': the spec it starts from, slicing, blockers and waves, the breakdown on a page, writing them, the main ticket, a ticket, and leaving them to be committed. The refactor's: the skills it composes, installing what is missing, running it, and installing elsewhere. The vision's: reading what is there, mining the history, drafting, the hypotheticals, putting a round on a page, folding the verdicts, writing it, and installing elsewhere.

## Invariants

Each is held by a test that fails when it stops holding.
None is a matter of care, and the reasoning for each is in this directory's `docs/adr/`.

**The design skill**

- `design/skill` is tested through its rendered documents: their ceiling is enforced, the committed copies must match what the package renders, and every invocation it names must exist in the binary's command surface with the flags it names, across both namespaces it covers.
- No design or tickets page asks a person to approve writing a spec or a set of tickets: once the frontier is empty, or every ticket card comes back kept, the session closes the page with `socrates agora end` and writes, says the usual next step is `socrates-tickets` with the line to type, and starts no other skill, per ADR 49 as amended by ADR 103: every socrates skill is a person's to start.
- The skill writes no severity, no `None of these` option and no command on any option it composes: a design answer runs nothing, and a design question is earlier or later in the argument rather than more or less severe.
- A settled question is written to the document's `settled` list rather than as a decision, stating the question, the labels chosen and the person's own words, and a person reopens one through the page's message, per ADR 46.
  The skill says to copy each one exactly as `socrates agora poll` handed it back, because agora refuses one restated otherwise, per ADR 59.
- The ADR criterion the skill states is a conjunction, tested as one: hard to reverse, surprising without context, and the result of a real trade-off, never any one or two of the three.
- Facts are looked up while the round goes out, so only the questions downstream of a running lookup wait for it.
- It reads `VISION.md` as committed at `HEAD` before the first round, and an uncommitted one is no vision.
  An option the vision resists says so in that option's meaning, quoting the line.
  A change that collides with the vision gets a card of its own offering to reshape the change or to amend the vision in a separate `socrates-vision` run, and neither is taken silently, per ADR 101.
  The spec names Vision between Problem Statement and Solution, quoting the lines the change serves, each with one sentence on how, and leaves it out where there is no vision.
  Where there is no vision, the skill says nothing about one.
- The glossary is challenged on cards: a fuzzy word, a scenario at the boundary between two terms, and a claim the code contradicts.
- A card asks where the change is tested, an interface question offers drafts made under different constraints, and a prototype is written outside the repository and removed once its question settles.
- There is no round cap: a person can end a design at any round, on the page or with `socrates agora end`, and either way the exchange ends carrying only what was actually answered, leaving everything else for the session to record as unsettled.
- The loop is driven end to end through the real binary: a round renders with its recommendation chosen, and what the person answers reaches the session through `socrates agora poll`, and a page the session ends once nothing is left to ask renders closed. What the binary cannot drive, because nothing in it writes a file, is the spec and the ADRs themselves: those are the session's to write from what `socrates agora poll` handed it.

**The tickets skill**

- `socrates-tickets` is a second skill of `design/skill`, installed by `socrates design skill` beside the first, held to a ceiling of its own and to the same gates: the committed copy matches its source, and every invocation it names exists.
- It mints its own session, and starts no other skill, per ADR 49.
- It writes no severity, no `None of these` option and no command on any option, and names no `socrates review` invocation: how a ticket is implemented is the implementing session's own.
- It cuts from a spec under `docs/changes/<slug>/` and nothing else, refuses a tickets folder that already exists by name, and leaves what it writes uncommitted until the person says yes to its one question, whether to commit and push `<type>/<slug>`, never a `docs` branch, per ADR 103.
  It then gives the line that runs `socrates-implement` on the change, for a compacted or a clean session, and does not run it.
  The line names the folder by the absolute path of the person's own checkout and names the branch, so a session started in another directory or on another branch finds the change, per ADR 107.
- A ticket names its blockers and its wave is derived from them, per ADR 44, and status is kept in the main ticket and nowhere else.
- A ticket names under Left to other tickets each ticket whose work it could be mistaken for doing, and leaves the section out where there is none.
- A change that fits one fresh context is one ticket, and a blocker is named only where its ticket cannot start without it.
- Every ticket names the spec's user stories it delivers, a story no ticket delivers gets a ticket before the page is served, per ADR 99, and a ticket that needs a person says what for.
- Every acceptance criterion names what would show it false and is false where its ticket starts.
- Every card carries as markdown evidence the whole file its ticket would be written as, and each ticket is written as exactly the evidence its card carried in the round that came back all kept, so a person approves the acceptance criteria, stories and blockers that are written rather than a summary of them.
- The breakdown is driven by a real browser against the real handler, in `agora/surface`'s page tests: every card arrives with *keep it* chosen, and a card answered in the person's own words reaches the session as `socrates agora poll` collects it. What no test drives is the tickets themselves, which are the session's to write.
  The skill says to copy each one exactly as `socrates agora poll` handed it back, because agora refuses one restated otherwise, per ADR 59.

**The refactor skill**

- `socrates-refactor` is a third skill of `design/skill`, installed by `socrates design skill` beside the other three, held to a ceiling of its own and to the same gates, per ADR 95.
- It names every skill it composes and where each comes from, and installs a missing one with `npx -y skills add` for its own host and no other.
- It reads `improve-codebase-architecture` rather than invoking it, puts the report and the pick of a candidate on a lavish page rather than in the terminal, and names no other socrates skill, per ADR 49.
- Codex's rendering escalates the installs and the lavish page out of the sandbox, and Claude Code's says nothing of it.
- It reads `VISION.md` as committed at `HEAD` before the report is written, and an uncommitted one is no vision.
  Each candidate card names the principle of the vision it serves or strains, quoting its line, and the vision ranks nothing: the person still picks on the page, and a candidate that strains a principle stays on it.
  It never writes `VISION.md` and names no other skill to amend it, and where there is no vision it says nothing about one, per ADR 101.

**The vision skill**

- `socrates-vision` is a fourth skill of `design/skill`, installed by `socrates design skill` beside the other three, held to a ceiling of its own and to the same gates, per ADR 101.
- It writes `VISION.md` at the repository root and nowhere else, and writes no answers file anywhere.
- It leaves `VISION.md` uncommitted and starts no other skill, per ADR 49: every socrates skill is a person's to start.
- Its approval card is the vision's own and the one place a page asks a person to approve writing: the last card of every round is the current draft, and the interview goes on until the person approves it.
- It mines `git log`, adds merged pull requests where `gh` can reach the repository, and stops where no history is readable, so it never invents a value.
- It puts 8 to 12 hypotheticals to the person, each a single-choice decision of *accept* and *resist* with neither marked recommended, and serves every hypothetical that depends on no other in one round.
  A card's own meaning names the principle it tests, and each option's meaning carries that side's case: *accept*'s the case for accepting, *resist*'s the case for resisting.
  A hypothetical recommends nothing, in its options or in its words, and that governs its cards over the shared rule's "the option you recommend".
- Where a `VISION.md` is committed at `HEAD` it proposes only line-level changes, each with its evidence, and an uncommitted one is not yet the vision.
- Where the repository's instructions already hold a promise with a test, the vision states the refusal and why and leaves the test to those instructions.
- Where a round comes back approved and also carries verdicts, it folds them in before anything is written: a changed draft is served alone for approval, an unchanged one is written, and a draft that leaves out verdicts the person gave is never written.
- It carries the rule to show rather than tell exactly once, per ADR 100, and teaches the illustration field in the design skill's own words, one shared constant, with its files written outside the repository, and `NOTICE` credits kunchenguid/vision for the anatomy it carries over.
