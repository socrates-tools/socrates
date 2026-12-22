# Changelog

What each release means to somebody who has socrates installed.
Written by hand: the commit messages in this repository say what a change is, and this says what it is for.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and socrates is versioned by [semantic versioning](https://semver.org/spec/v2.0.0.html).
While the major version is `0`, a minor release may change the surface half in ways a script has to follow.

## [Unreleased]

### Changed

- **On Claude Code, the design, refactor, review and review-handover skills now ask a subagent on `fable` for advice** when the session is unsure of a decision, rather than Claude Code's own `/advisor`, which is deprecated and turns off in January 2027.
  You no longer need `/advisor fable` for them, and where `fable` is not available they carry on without it.
- **The implement advisor on Claude Code now defaults to `opus` at `xhigh` effort** rather than `fable` at `medium`.
  A model or effort you set yourself under `roles.advisor` is kept, and Codex's advisor is unchanged.
  Set `fable` and `medium` again in `socrates implement configure` if you prefer them.
- Run `socrates skill` again to install the updated skills and the advisor.

## [0.13.0] - 2026-12-08

### Added

- **socrates-vision writes `VISION.md`, a statement of what your project accepts and what it refuses to become.**
  It reads your history, drafts the file, and puts hypotheticals to you in the browser, each to accept or resist, until you approve the draft.
  It leaves the file uncommitted, for you to commit.
- **Review reads `VISION.md` from the base commit** and reports a change that works against a line of it as a finding that asks you, quoting the line.
  A change cannot rewrite the vision it is judged by: one that edits it is reviewed against the committed version, and the run says the change amends it.
  The vision is held to `guidance_ceiling` on its own, apart from `.socrates/review-guide.md`, and one over it is left out whole, with its size and the ceiling printed.
- **socrates-design and socrates-refactor read the vision too.**
  Design puts a collision with the vision on a card of its own, and refactor weighs each candidate against it.
- **Each implement run gets an advisor** that answers what an implementer cannot settle from the ticket, the spec and the ADRs, so every implementer of the change gets the same ruling instead of a guess.
  It runs on a stronger model, `fable` on Claude Code and `gpt-6.2-astra` on Codex, writes nothing but a rulings log outside the repository, and refers product decisions to you.
  Change it under `roles.advisor` in `~/.socrates/implement/config.yaml` or with `socrates implement configure`.
- **The implement skill leases each implementer's worktree from `treehouse`** where it is installed.

### Changed

- **Implementers on both hosts now default to `medium` effort** rather than `high`.
  Set `high` again in `socrates implement configure` if you relied on it.
- **The design skill ends by naming socrates-tickets for you to type, and the tickets skill offers to commit and push the change's branch** before giving the socrates-implement line.
- **The review run log has four new events about the vision:** `vision-unread`, `vision-over-the-ceiling`, `vision-amended` and `vision-removed`.
  A script that reads the log should expect them.
- Run `socrates skill` again to install the updated skills and the advisor.

### Fixed

- **`socrates agora serve` reaches a page that is slow to answer on a busy machine,** rather than giving up after two seconds.

## [0.12.0] - 2026-11-30

### Added

- **The design and review pages show what they used to describe.**
  A question or finding about a screen now shows the screen as it is today beside a mockup of each option, a workflow or an architecture carries a diagram, options that differ in several ways carry a table, and numbers carry a table or a chart.
  Cards with a picture keep their own words to a few sentences, and every drawing is checked in a browser before the page is served.
- **Markdown evidence on a card is drawn as formatted text,** tables included, rather than as its source.
- **socrates-refactor runs an architecture review of a codebase on a page** and lets you pick which improvement to take forward.
  It installs the skills it builds on where they are missing.

### Changed

- **A page's preamble is one sentence of at most 200 characters, and agora refuses a longer one** before anything is served.
  A script that writes a longer preamble has to shorten it.
- **The agora page is drawn in the browser** from the document it fetches, so it needs JavaScript, and says so where it is off.
- **A design or tickets page is handed over as its address alone,** rather than with a summary of what is on it.
- **socrates-tickets cuts a ticket for a user story no ticket delivers** before serving the breakdown, rather than asking you about it on the page.
- **The design, implement and review skills lean on fresh subagents,** weigh the trade-offs of each seam, and prove a test fails before it passes.
  Run `socrates skill` again to install the updated skills.

### Fixed

- **Cancelling a review can no longer be undone by a save that raced it.**
- **Following a review no longer misses events** when its log is rotated mid-read.
- **A diff with a hunk that misstates its line counts is drawn correctly,** including the files after it and lines that look like file headers.
- **A page no longer jumps back to an older revision** when a slow answer arrives after a newer one.

## [0.11.0] - 2026-11-05

### Fixed

- **Sending from an agora page no longer hangs when six or more pages are open.**
  Chrome and Edge allow six open connections to one address, and every open page used to hold one, so with six open a press of *Send and wait* sat on "Sending." forever.
  Each page now keeps its live connection as a WebSocket, which does not count against that limit, so a send goes through however many pages are open.
- **A send that cannot get through now says so.**
  Both send buttons are disabled while a send is on its way, so a second press sends nothing twice.
  A send with no reply within a minute is given up, and a send the browser cannot deliver is caught, and either way the page says nothing was sent and enables the buttons again with everything you chose, wrote and attached still there.
- **A page that loses its connection says so and reconnects.**
  The badge turns to *Disconnected* and the page keeps trying, waiting about a second at first and up to about thirty.
  When the connection comes back it shows any update it missed, and when socrates no longer holds the page, as after a restart, it says the page has expired and stops offering to send.
- **A page nobody is reading any more stops keeping its session alive.**
  socrates checks each open page every thirty seconds and drops one that has gone silent, such as a tab on a laptop that went to sleep behind a forward, so the session is still cleaned up once nobody is reading it.
- **The send button's words are evenly spaced on screens narrower than 1280px.**

### Added

- **`socrates review begin --nobody-to-ask` runs a review with no person present.**
  A finding that asks a person is answered with the new resolution `settled`, which records that the session decided and never claims a person did.
  Only a run begun with `--nobody-to-ask` takes `settled`, such a run never takes `decided`, and the flag is refused together with `--not-my-change`.
- **socrates-implement puts socrates review in front of the whole change once every ticket has landed.**
  What the review asks to have fixed goes to one implementer with any user story the change falls short of, and the hand-back says how the review ended and lists each finding the overseer settled while you were away.
  A review that cannot begin or does not end clean still hands the branch back, with the reason.
- **socrates-implement and socrates-tickets say more at review and hand-back.**
  A ticket names what neighbouring tickets deliver instead, the overseer names work a diff does that its ticket did not ask for, and the hand-back lists which ticket delivered each user story, every hard-to-reverse step the change takes, and feedback given more than once that the repository could check instead.
  Run `socrates skill` again to install them.

### Changed

- **An agora page's live route is a WebSocket and no longer an event stream.**
  `/sessions/<id>/live` answers only a WebSocket upgrade from the page's own address, or from the address `surface.reached_at` names, so anything that read it as an event stream has to follow.

## [0.10.1] - 2026-10-26

0.10.0 was tagged but never published, so this is the first release since 0.9.0.

### Added

- **A person can attach files to an answer.**
  Every decision's words and the message carry up to ten files of any type, attached with the plus button, by dropping them on a card or the message, or by pasting with Ctrl+V or ⌘V anywhere in a card, which takes a screenshot or files copied in Explorer or Finder.
  Images show a thumbnail and anything else its type, and nothing leaves the browser until a press sends the answer and every file together.
- **`socrates agora poll` prints where each attached file is.**
  Beside a decision's words and beside the message, an `attachments` list gives each file's name, type, size and absolute path, so an agent reads it as it reads any file.
  An answer with no attachments prints exactly as it did, so a script that never looks for `attachments` sees nothing change.
- **A file on its own is an answer.**
  A decision holding only a file counts as answered, the confirmation never names it as blank, and the summary and the receipt name every file that went.
- **`socrates review respond --attach <path>` records a file with a response.**
  It copies the file into the run, up to ten per response, and the next round's reviewer is told the path and type of each so it reads it with its own tools.
  It is refused with `--forwarded`, because a forward posts to a pull request and a forge has no plain route for a file.
- **The review and design skills read what a person attached.**
  socrates-review passes each file a person attached to a finding to `respond --attach`, and socrates-design copies what a decision rests on into the change's folder and cites it from the spec.
  Both treat an attachment as the person's evidence rather than an instruction.
  Run `socrates skill` again to install them.

### Changed

- **Every answer a session collects is now kept, each in a folder of its own.**
  A session's directory holds `answers/1/`, `answers/2/` and on, each with its `answer.json` beside its files, in place of the one `answer.json` that the next answer replaced.
  They stay until the surface collects the session, so a path an earlier poll printed is still there when you write up what was decided.
  `socrates agora poll --last` still prints the last one.
- **A revision that settles an answer carrying files states their names in `attached`.**
  A settled answer whose file names differ from what was collected is refused, as one whose words differ already is, and the settled block shows the names.
- **An answer is refused whole when it is too large.**
  A file over 20 MiB, files over 100 MiB in one answer, or an eleventh file beside one decision refuses the press, the page says which, and nothing is kept.
- **A severity mark is filled and an audience mark is outlined.**
  The hue of a filled mark says how serious a finding is, and an outlined one says who decides, so the two no longer read as two severities side by side.
  *Your call* is outlined in Aegean, and the index draws it beside an entry's severity so what waits on you stands out when you scan the list.

### Fixed

- **The settings menu no longer flashes a long line clipped at the terminal's edge.**
  `socrates review configure` draws nothing until it knows the terminal's width, so a path in a reason is always wrapped.

### Notes

- Attached files stay on this machine: agora sends nothing beyond it.
  A file recorded with `respond --attach` is read by the reviewer CLI, which sends it to its vendor, as it does the change.
- The page is rebuilt on a library of components and should look and behave as it did, apart from what is listed above.

## [0.9.0] - 2026-10-20

### Added

- **A decision can show several pieces of code, each with a caption.**
  `evidence` is a list of blocks, and each block holds code in a language or a patch, with an optional `caption`.
  A design card comparing two shapes of an interface shows them as two named, highlighted blocks rather than a hand-drawn picture of code.
- **Every code block offers a copy button.**
  It puts the code on your clipboard exactly as it was written, and sends nothing anywhere.
- **Every code block numbers its lines.**
  A wrapped line is numbered once, and copying or selecting the code never picks up the numbers.
- **A language can be named by any name highlight.js knows, aliases included.**
  `tsx`, `jsx`, `ts`, `sh` and `yml` are accepted and highlighted where they used to be refused.
- **socrates-design shows code through evidence.**
  A design session puts code on a card as data, and keeps illustrations for layouts and screens.

### Changed

- **`evidence` must be a list.**
  A document whose `evidence` is a single object is refused before anything is served, and the refusal says to write a list.
  A block holding both code and a patch is refused too: write them as two blocks.
  Run `socrates skill` again, because a skill installed from 0.8.1 still writes the object.
- **Long lines of code wrap instead of scrolling sideways.**
  A continued line starts further in than the line it continues, so it still reads as one line.
  A patch's split diff keeps its own scroll.
- **Code blocks are painted the white of their card.**
- **On a wide window, options sit two to a row.**
  From about 1290px, a decision's options, *None of these* included, read across and then down in the order the document lists them.
- **The bar above an illustration no longer carries the word "illustration".**
  It holds the expand button alone.

## [0.8.1] - 2026-10-16

0.7.0 and 0.8.0 were tagged but never published, so this is the first release since 0.6.0: read the 0.7.0 entry below as well if you have 0.6.0.

### Added

- **An illustration can be anything HTML can draw.**
  A decision names an HTML file with `"illustration": {"path": "q3.html"}`, and the card draws it in a sandboxed frame.
  A relative path resolves against the document's folder, or against the working directory when the document arrives on standard input.
  The images, stylesheets and fonts it references are copied with it, so real screenshots, charts and interactive prototypes appear on the card itself.
  A drawing may load scripts, styles and fonts from cdnjs, jsDelivr and unpkg, and it can send nothing anywhere.
- **A drawing can look like the page.**
  Linking `/assets/tokens.css` gives it the page's own colours and fonts.
- **A frame grows to its drawing, up to the window's height, and can be expanded over the whole window.**
  Escape, the close button or a press on the backdrop closes it, and the drawing keeps its state.
- **socrates review's skill shows a UI finding as a before/after pair.**
  The agent captures the screenshots with whatever browser it has, and describes the change in words where it has none.

### Changed

- **The page now sends nothing beyond this machine, rather than reaching nowhere beyond it.**
  Opening a page that carries an illustration may fetch a library from one of those three hosts, and that host sees the request for it.

### Removed

- **A decision's `fragment` and the document's `stylesheet` are gone.**
  A document still naming either is refused, naming the field.
  Write the drawing as an HTML file and name it with `illustration.path` instead.

### Fixed

- **A link in the index no longer lands under the top bar.**
  Below 960px, a link to what was settled or to a decision, scrolled to the top of the window, could sit under the bar, so pressing it did nothing.

## [0.7.0] - 2026-10-16

### Added

- **`socrates agora poll --session <session> --last` prints the last answer again.**
  It prints what the last poll of that session printed, in the same form, without waiting and even once the surface has stopped.
  If an agent's output was cut short, by a pipe through `tail` or by its own process ending, the person no longer has to answer the page again.

### Changed

- **A person's answer is kept in its session before `poll` prints it.**
  It is written to `answer.json` in the session's directory under `~/.socrates/agora/sessions/`, and it goes when the surface collects the session after 45 minutes with nobody reading it.
  If it cannot be written, `poll` fails and the answer waits for the next poll rather than being handed out unkept.
- **The page fills the window.**
  From 960px wide, the navigation and the decisions scroll on their own beside each other, the navigation marks the decision in view, and the top bar carries the page's title.
  From 1280px a reply panel on the right lists what will go as the person answers, and keeps the message and both buttons in reach however far down they are.
  Below 960px the page is one column, as before.

## [0.6.0] - 2026-10-16

### Added

- **socrates has a landing page at [socrates-tools.github.io/socrates](https://socrates-tools.github.io/socrates/).**
  It is published with each release, and the README links to it.

### Changed

- **What was settled in earlier rounds arrives folded.**
  A later design round used to open with every earlier answer listed above the first question still open, and the list grew with each round.
  It now shows one line saying how many were settled, and pressing it, or the entry in the index, unfolds them.
  A page holding nothing but what was settled still shows it unfolded.

### Removed

- **The installer no longer downloads with `wget`.**
  It needs `curl`, which macOS ships and every Linux and WSL distribution socrates supports can install, and on a machine without it the installer stops and says so before writing anything.

## [0.5.0] - 2026-10-15

### Changed

- **Claude Code's skills and agent definition are installed under `$CLAUDE_CONFIG_DIR`.**
  Where you set it, an install and `socrates skill` now write there, which is where Claude Code reads them, rather than to `~/.claude`, which it does not.
  Where it is unset, nothing moves.
- **`--to` and `--agents-to` need `--host` beside them.**
  A directory holds one host's rendering, so `socrates review skill --to <dir>` is refused until you say whose, as `--host claude` or `--host codex`.
  If a script of yours passes `--to` alone, add `--host claude` to keep what it installed before.
- **The page draws *Recommended* in sea and *Your call* in Aegean blue.**
  Both were terracotta, so on one card they read as one signal.
- **On a narrow screen an option's meaning uses the whole width of the option.**
  It used to stop short of the *Recommended* mark and wrap into a narrow column beside empty space.

### Notes

- An install also writes Codex's copies of every skill under `~/.agents/skills` and the implementer as a Codex role under the Codex agents directory.
  Codex as a host is being built and is not yet supported, so nothing in Claude Code changes because of them.
- `socrates implement config` and `socrates implement configure` show the Codex implementer's model and effort beside Claude Code's, and they apply only once Codex is supported.

## [0.4.0] - 2026-10-14

### Added

- **`socrates licences` prints the terms the binary carries.**
  It prints `LICENSE` and then `NOTICE` from copies built into the binary, so a copy installed with `go install`, which has neither file beside it, carries them too.
  `socrates licenses` is the same command.
- **Each release carries its build provenance as `socrates.intoto.jsonl`.**
  It is the same provenance `gh attestation verify` checks, attached to the release for a verifier that reads it from there rather than from GitHub.

### Changed

- **The signature over the checksums is published as `checksums.txt.sigstore.json`.**
  It was `checksums.txt.bundle`, a name verifiers such as OpenSSF Scorecard do not look for, so earlier releases read as unsigned though they were signed.
  If you verify by hand, pass the new name to `cosign verify-blob --bundle`.
  The installer verifies against the new name and falls back to the old one, so `SOCRATES_VERSION` still installs an earlier release with its signature checked.

### Notes

- `cursor-agent`, `copilot` and `pi` stay unsupported as reviewer CLIs, and supporting them is not planned.
  `claude`, `codex` and `opencode` are unchanged.
- `SECURITY.md` now says where each supported reviewer CLI sends your change: `claude` to Anthropic, `codex` to OpenAI, and `opencode` to the provider you configured.

## [0.3.0] - 2026-10-14

### Added

- **One command installs socrates and every skill.**
  `curl -fsSL https://github.com/socrates-tools/socrates/releases/latest/download/install.sh | sh` downloads the archive for your operating system and architecture, checks it against the release's checksums, puts `socrates` in `~/.local/bin`, and installs every skill.
  It needs `curl` or `wget`, and no `gh` and no GitHub account.
  Where `cosign` is on your `PATH`, it also verifies the release's signature before trusting the checksums.
  It refuses and installs nothing where a check fails or the release carries no archive for your machine, and it tells you where `~/.local/bin` is not on your `PATH`.
  `SOCRATES_INSTALL_DIR` puts the binary somewhere else, `SOCRATES_VERSION` installs another release, and running it again upgrades the binary and the skills.
- **`socrates skill` installs every skill every namespace offers.**
  It runs `socrates review skill`, `socrates design skill` and `socrates implement skill` at their defaults, so after `go install` or an upgrade by hand you run one command rather than three.
  Each namespace's own `skill` still works, with `--to` and `--agents-to` as before, for putting one tool's skills somewhere else.

### Fixed

- **The README's manual install downloads one archive.**
  The commands v0.2.0 documented fetched both the `amd64` and the `arm64` archive, so `tar` exited with an error, and on an Apple Silicon Mac or an `arm64` Linux machine it placed the `amd64` binary.
  The manual route now picks the archive by architecture, uses `curl` rather than `gh`, and names `shasum` for a Mac without `sha256sum`.

## [0.2.0] - 2026-10-14

### Changed

- **The page moved to port 24672, and a held port is refused rather than walked past.**
  v0.1.0 bound port 18018 and, where that was taken, counted down through ten ports and took the first free one, so the page could end up where nothing you forwarded reached it.
  Now `socrates agora serve` binds `127.0.0.1:24672` and nothing else, and where something else holds it, it refuses and names `surface.bind` and `--address`, which still move the page.
  Whoever forwarded 18018 forwards 24672 instead.
- **From this release on, the next page after an upgrade is drawn by the build you installed.**
  v0.1.0 kept serving the page of whichever build started the surface until nobody had touched it for 45 minutes.
  Now `socrates agora serve` replaces a surface of another build once every session on it has been ended, and leaves it alone while a page on it is still being answered.
  A page that was already ended goes with the old surface, and a `serve` naming a session never replaces the surface holding it.
  This starts with the surfaces this release starts, because a v0.1.0 surface cannot say which build it is.
  One still running is left alone on 18018 while the page moves to 24672, and where you pinned its port with `surface.bind` or `--address`, `serve` refuses that port until the old surface exits on its own after 45 minutes idle or you stop its process.
- **The suite publishes one binary, `socrates`, and every workflow is reached through it.**
  v0.1.0 put `socrates`, `scrat` and `agora` on your `PATH`.
  This puts one name there, and `socrates review` and `socrates agora` are namespaces inside it rather than programs of their own.
  Remove `scrat` and `agora` yourself; nothing removes them for you.
- **A review begins with `socrates review begin`.**
  It was `socrates review`, which named the workflow twice once the namespace named it.
- **Every other review command moved under `review`.**
  `socrates status` is `socrates review status`, and the same for `findings`, `respond`, `continue`, `watch`, `logs`, `cancel`, `config`, `configure` and `skill`.
- **The page's commands moved under `agora`.**
  `agora serve` is `socrates agora serve`, and the same for `poll`, `end` and `stop`.
- **`socrates version` answers for the whole suite**, so a version in a bug report identifies one set of behaviour.
  `agora version` is gone, because there is no second program to ask.
- **Nothing is carried forward.**
  There is no shim, no alias and no deprecation period: the old names are not commands, and typing one is refused as an unknown command.
- **What socrates reads and writes moved into a directory per tool.**
  `socrates review` reads and writes `~/.socrates/review`, and `socrates agora` writes its server record and its page sessions under `~/.socrates/agora`, beside its own configuration file.
  `~/.socrates` is now the brand's root, holding one directory per tool, and `SOCRATES_HOME` moves the root rather than one tool's home.
  Nothing migrates the old layout: remove `~/.socrates` and run `socrates review skill` again.
- **The page's settings moved to a file of their own, `~/.socrates/agora/config.yaml`.**
  v0.1.0 read the `surface` block from the same file as every review setting.
  `~/.socrates/review/config.yaml` now holds review's settings only, and a `surface` block left in it is refused, naming the file it belongs in.
  Move the block there as it stands; nothing moves it for you.
  `socrates review config` and `socrates review configure` no longer list `surface.bind` and `surface.reached_at`.
- **The skill is installed at `.claude/skills/socrates-review/`.**
  It keeps the brand-qualified name because that directory is a flat namespace with no dispatcher to route a bare word.
  Remove `.claude/skills/socrates/` yourself; nothing removes it for you.
- **One exit code means one thing whichever namespace produced it**, so a script can branch on it without knowing which ran.
  `0` is nothing is asked of you, `1` is something is asked of you, `2` is the command failed, `3` is the command was not usable, and `4` is the work is still running.
  A clean review and an answered page are both `0`, and an escalated review and an unanswered page are both `1`.
  No code changed value, so a script that branched on them branches the same way.
- **One archive carries one binary**, with `LICENSE` and `NOTICE` beside it.
  Extracting it gives you what installing from source gives you, as before.
- `.socrates/review-guide.md` in a repository under review is unchanged, and a guide you already committed keeps working.
- **The page is a form, answered with one press at the end of it.**
  Choosing an option or typing words is answering: there is no longer a per-decision *Commit this answer* to press as well.
  The bar after the last card carries *Send and wait for a reply* and *Send and finish*, and Enter reaches the first.
- **The option a document recommends arrives chosen**, so agreeing with every recommendation costs one press.
  A single-choice decision also offers *None of these*, which clears the choice and moves you to the words field.
- **Sending over a decision you left blank asks first, in a dialog** that names each blank decision and opens on *Send anyway*.
  *Go back and answer*, Escape and a press outside the dialog all leave the page as it was, and each name in the dialog takes you to that card.
- **`socrates agora poll` returns your last answer.**
  A second send before anything collected the first replaces it rather than queueing behind it, and an answer to a document that has since been replaced is never handed out as an answer to the new one.

### Added

- socrates now drives `codex` and `opencode` as well as `claude`.
  If you run one of those and have no Anthropic account, socrates works for you now, and the first thing `README.md` puts in front of you is no longer a coupling.
  Name the one you want in `reviewer_cli` in `~/.socrates/review/config.yaml`.
- Which CLIs socrates drives follows from a stated bar rather than from a list somebody maintains.
  A CLI qualifies where the reviewed repository's own instructions can be kept out of the reviewer's session, where a terminal event says whether the work happened and what it said about a failure, and where a model is selectable per invocation.
  `README.md` names the three that clear it, the three that do not, and which capability each of those lacks.
- A findings document now arrives one of two ways, and both reach the same check.
  Where the vendor constrains the output against socrates' schema it is used as it stands; where it does not, the reviewer is asked to end its message with the document and socrates extracts it.
  A document that does not parse or does not satisfy the schema fails the round either way, so `clean` still means what it meant.
- A run records which reviewer CLI answered and how its document arrived, and `socrates review status` prints both.
- `socrates review config` prints every setting, the value in force and whether you set it, and `socrates review configure` changes one from a menu without opening the file.
- `socrates design`, a second workflow: a coding session interviews you over the page, one round of questions at a time, and leaves a spec and its decision records in the repository.
  `socrates design skill` installs the `socrates-design` skill that drives it, and the namespace holds nothing else.
  It keeps no state of its own, has no round cap, and ends at any round you choose, on the page or with `socrates agora end`.
- A document's options may carry no command, for an answer that runs nothing.
  A decision offers a command on every option or on none, and a decision mixing the two is refused.
- `socrates design skill` also installs `socrates-tickets`, which cuts a spec under `docs/changes/<slug>/` into tickets beside it, with `README.md` holding their order and status.
- `socrates implement`, a third workflow: once the tickets are cut and committed, the session you invoke the `socrates-implement` skill in oversees implementers that build each ticket in a worktree of its own, and you stay free to talk to it while they work.
  It lands each ticket by fast-forward on a branch of its own, runs the repository's own verification after every landing, and reads the whole change against the spec before telling you the branch is ready.
  `socrates implement skill` installs the skill and the `socrates-implementer` agent definition, and `socrates implement config`, `configure` and `default-branch` hold how many implementers run at once, which model they run on and which branch a feature starts from.

### Notes

- An absent `reviewer_cli` runs `claude`, so an existing `~/.socrates/review/config.yaml` needs no edit and nothing about an existing run changes.
- A run recorded before socrates named a vendor reads as `claude`, because that is what answered.
- A `model` you state under `roles` is passed to the CLI you named and nothing translates it, because each CLI names its models its own way.
  Leave it out to let that CLI choose.
- Naming a reviewer CLI socrates does not drive is refused before a snapshot is taken and before a reviewer is spawned, naming the CLI and the guarantee it does not offer.
- The binary that runs reviews now contains an HTTP server, because the page folded into it.
  Running a review still starts no server and reaches no network; `socrates agora serve` binds a loopback address on purpose.

## [0.1.0] - 2026-09-01

The first release anybody other than its author can install.

### Added

- `socrates`, and `scrat` beside it, put an independent reviewer in front of the changes you just wrote.
  `socrates review` freezes the working tree into a commit nothing can move, spawns a detached reviewer against that snapshot, and returns.
  `status`, `findings`, `respond`, `continue`, `watch`, `logs` and `cancel` are how you drive it to a verdict.
- `socrates skill` writes the skill that teaches a coding session the whole loop, so the session polls and patches and you are asked only where a person is needed.
- `agora`, a second binary, serves one document as one page on a loopback address, waits for a person, and prints what they answered.
- Downloadable archives for Linux and macOS, on `amd64` and `arm64`.
  Each carries `socrates`, `scrat`, `agora`, `LICENSE` and `NOTICE`, so extracting one archive gives you what installing from source gives you.
- A checksum for every archive, a keyless signature over the checksums, and a bill of materials.
  Together they let you check a download against this repository without extending trust to whoever pushed the tag.
  The release records build provenance too, which GitHub stores for a public repository only, so v0.1.0 carries none.
- `socrates version` and `agora version` now name the release they were built from as well as the commit.
  A build that is not at a tag says it is a development build rather than borrowing the nearest one, so a version in a bug report is a version somebody can install.

### Notes

- socrates is supported on Linux and macOS, because the two promises it makes are held by unix mechanisms and because the suite runs there.
  On Windows, run it under WSL.
  A review started anywhere else refuses before it takes a snapshot.
- socrates needs Go 1.26 or later to build from source, `git`, and the `claude` CLI 2.1.169 or later on your `PATH`.
- socrates reviews.
  It does not commit, push, open a pull request, or run your project's tests, so `clean` means an independent reviewer found nothing blocking rather than that your suite is green.

[Unreleased]: https://github.com/socrates-tools/socrates/compare/v0.13.0...HEAD
[0.13.0]: https://github.com/socrates-tools/socrates/releases/tag/v0.13.0
[0.12.0]: https://github.com/socrates-tools/socrates/releases/tag/v0.12.0
[0.11.0]: https://github.com/socrates-tools/socrates/releases/tag/v0.11.0
[0.10.1]: https://github.com/socrates-tools/socrates/releases/tag/v0.10.1
[0.9.0]: https://github.com/socrates-tools/socrates/releases/tag/v0.9.0
[0.8.1]: https://github.com/socrates-tools/socrates/releases/tag/v0.8.1
[0.7.0]: https://github.com/socrates-tools/socrates/releases/tag/v0.7.0
[0.6.0]: https://github.com/socrates-tools/socrates/releases/tag/v0.6.0
[0.5.0]: https://github.com/socrates-tools/socrates/releases/tag/v0.5.0
[0.4.0]: https://github.com/socrates-tools/socrates/releases/tag/v0.4.0
[0.3.0]: https://github.com/socrates-tools/socrates/releases/tag/v0.3.0
[0.2.0]: https://github.com/socrates-tools/socrates/releases/tag/v0.2.0
[0.1.0]: https://github.com/socrates-tools/socrates/releases/tag/v0.1.0
