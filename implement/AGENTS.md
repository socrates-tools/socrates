# socrates implement

`socrates implement` builds a change's tickets through implementers, per ADR 48.
`socrates implement skill` installs `socrates-implement`, which turns the session that a person invokes it in into the overseer, and the `socrates-implementer` and `socrates-advisor` agent definitions the overseer starts.
It reads one configuration file of its own, `~/.socrates/implement/config.yaml`, `socrates implement config` reports every setting in it, and `socrates implement configure` changes one from a menu.
It knows nothing about review's skills, agora or design, and names review's commands only at the last read.

This file is implement's layout and invariants.
`/AGENTS.md` holds the suite's, `CONTEXT.md` here holds implement's vocabulary, and `docs/adr/` here holds implement's decisions.

## Layout

- `implement/command` - the command tree: `config`, `configure`, `default-branch` and `skill`, which installs the overseer's skill and the agent definitions of the implementer and the advisor.
- `implement/configure` - the menu over implement's settings: its labels and its refusals, the model aliases it offers, the default branch row inside a repository, and rewriting the installed agent definition, Codex role, advisor definition or advisor Codex role after a model or an effort is confirmed, built on `internal/settingsmenu`.
- `implement/skill` - the source of the `socrates-implement` skill and of the agent definition and Codex role of the implementer and of the advisor, installing them, and the record of where the definitions were installed.
- `implement/config` - the one optional configuration file implement reads, every setting it holds, the implementer's and the advisor's, the default each falls back to, the default branch each repository's features start from and how a repository is named, by the top level of its main worktree, and the report `socrates implement config` prints.

## Invariants

Each is held by a test that fails when it stops holding.
None is a matter of care, and the reasoning for each is in this directory's `docs/adr/`.

**The implement skill**

- `socrates-implement` is rendered by `implement/skill` once per host, installed by `socrates implement skill` under each host's skills directory or under `--to` with `--host`, is person-only by each host's own switch through `internal/skill`, and is held to a ceiling of its own.
- The committed copies at `.claude/skills/socrates-implement/SKILL.md` and `.agents/skills/socrates-implement/SKILL.md` must match what the package renders, and `make skill` writes them.
- Every invocation it names exists in the binary with the flags it names, and it names `socrates implement` ones and, at the last read, `socrates review` ones, which it attributes to review's own binary.
- It names no skill, `/socrates-review` and `$socrates-review` included, and tells the overseer to invoke no skill, per ADR 49 as amended by ADR 90.
- The overseer writes no code, edits only the main ticket's status table, and settles every coding question by her own judgement, except whether to build work the vision resists, which is never hers to decide.
- She answers no implementer's question and consults no advisor: she forwards each question to the advisor word for word and sends its ruling back, and settles her own review and the last read by her own judgement, per ADR 104.
- She reads the main ticket, the spec, the ADRs and the glossaries, `VISION.md` as committed at `HEAD` where there is one, and the settings from `socrates implement config`, at the start of every run, and says nothing about a vision where there is none.
- A default branch that is not remembered is proposed from the branches named `main`, `master`, `dev` or `develop`, never one under a prefix such as `feature/` or `hotfix/`, asked in the terminal and saved with `socrates implement default-branch`, per ADR 51.
- The change's branch is cut from the current `HEAD` and starts with what the design and the tickets left, and anything else uncommitted stops the run.
- The overseer runs every command in the repository holding the folder it was given, checks out an existing `<type>/<slug>`, local or on `origin` after a fetch, where the working tree does not hold the folder, and starts nothing where neither holds it, per ADR 107.
- The change's branch is `<type>/<slug>`, its type one of `feature`, `fix`, `refactor`, `docs` or `chore` as the spec says the change is, each ticket's branch is `<type>/<slug>-<ticket>` beside it, and a resumed run keeps the branch it finds under any type.
- The frontier is every ticket whose blockers are done, at most `concurrency` implementers run, the longest chain goes first, then the most unblocked, then name order, and a ready ticket sharing a surface with a running one is held back without a blocker being written.
- One advisor is started after the notes and before the first hand-out and kept until the hand-back, a resumed run starts a fresh one that reads the rulings log, and every brief points at the rulings log beside the notes.
- Claude Code's overseer starts `socrates-advisor` in the background and continues it with `SendMessage`.
  The Codex overseer starts it with `spawn_agent` naming `agent_type` `socrates-advisor`, uses the available messaging and wait tools, and uses `close_agent` at hand-back where that tool is offered.
  Where the advisor role or agent is missing, the overseer tells the person to run `socrates implement skill` and starts nothing.
- In review, a diff that follows a ruling meets the count of what the ticket, the spec and the ADRs ask, and a ruling she judges wrong is overturned in her feedback, logged through the advisor and sent to every implementer it reached.
- The hand-back lists the rulings given, each referred question with the person's answer, and each overturn.
- Each implementer is briefed with pointers, `VISION.md` among them where there is one and never a paraphrase of it, runs in the background in a worktree and on a branch the overseer made with git, and gets feedback from the overseer with no cap on the exchanges.
- Before the first hand-out one subagent writes notes about the code the change touches under `~/.socrates/implement/notes/`, outside the repository, every brief points at them, and the overseer writes none herself.
- Review keeps three counts apart, what the ticket, the spec and the ADRs ask, the repository's own standards and what the vision resists, quoting the line or citing the rule missed, also names what the diff does that the ticket does not ask for, and a ticket that needs a person is asked about before it is handed out.
- A ticket that collides with the vision, read before hand-out or found in its diff, is asked about in the terminal, quoting the line, while it stays pending, nothing of it lands, every other ticket keeps going and the main ticket gains no status for it.
- Landing is a fast-forward followed by the repository's own verification, one run over every ticket landed since the last, or after each landing where it is quick, nothing lands while it runs, a failure goes to the implementer whose ticket caused it, and only what failed runs again, per ADR 109.
- Every test, build and start of the app, the overseer's and the implementers', runs under one lock, `verify.lock` in implement's directory, which every brief names, per ADR 109.
- Where the only commits an implementer's branch lacks are the overseer's own status commits she merges them into its branch herself, while any other new commit goes back to the implementer to merge.
- A ticket's worktree is removed once it is done, with `treehouse return` where it was leased and `git worktree remove` where git made it, and its branch is deleted with `git branch -d`, an abandoned ticket's worktree is removed and its branch kept, and the hand-back removes every worktree still on a branch of the change and checks `git worktree list` names none.
- The overseer leases a worktree only when `treehouse get --help` advertises `--lease`, `--base` and `-b`, and uses Git otherwise.
- In progress is committed before a hand-out and done once a ticket has landed and a verification covering it has passed, and a resumed overseer verifies the tickets that had landed unchecked and continues each other in-progress ticket from its own branch with a fresh implementer, in the worktree that branch is already checked out in where there is one, and removes every worktree a lost context left behind for a done ticket.
- What the person says mid-run is relayed at once to every implementer it concerns, and the person is reached in the terminal only about what coding cannot fix, about work the vision resists and about what the advisor refers, relayed word for word with their answer relayed back while that ticket waits in progress and every other ticket keeps going.
- The last read begins `socrates review` over the whole change on the change's branch, in the person's own checkout, with `--base` naming the default branch, `--nobody-to-ask`, `--intent` pointing at the spec and `--host`, running in the background, per ADR 90.
- The whole change is read against the spec from the default branch's fork point, story by story, while the reviewer reads.
- Each finding that asks a person is answered with `--settled` by the overseer's own judgement, never `--decided`, each she judges false is rejected, and a response to every finding is recorded before `socrates review continue`.
- Every fix and every story the change falls short of goes to one fresh implementer together, landed and verified as a ticket is before the second round, and a first round that ended clean has no second round while its story shortfalls still go to that implementer.
- A review that cannot begin, such as one whose reviewer CLI is not installed, or that ends escalated or failed starts no further run and is handed back anyway with the refusal or the failure it gave, every worktree is removed, and nothing is pushed.
- The code handed back has passed the whole verification, run once more where a fix landed after it last ran.
- The hand-back says how the review ended, lists every finding still open or the failure the reviewer gave, lists each settled finding with its reason, lists each user story with the ticket that delivered it, every one-way door the change walks through or that there is none, and feedback sent for the same mistake to more than one implementer as a check the repository could run.
- Claude Code runs implementers, the advisor, verification and the review in the background.
  Codex starts each implementer with `spawn_agent` naming `agent_type` `socrates-implementer` and delegates verification and the review to subagents.
- The Codex overseer sends feedback with `send_input` or the available messaging tool, collects reports with `wait_agent` or `wait` between answering the person, and closes the implementers of done tickets where `close_agent` is offered.
  It tells the person to run `socrates implement skill` where `socrates-implementer` is not a role it can spawn.
- The Codex overseer checks at the start of every run that it can write the directory beside the file `socrates implement config` prints on its first line, and where it cannot starts nothing and names `writable_roots` under `[sandbox_workspace_write]` and `--add-dir`, per ADR 68.
- In a managed Codex workspace, the overseer explains that one approval cannot grant persistent write access and resumes with access to the original state or with the settings, installation record, notes and rulings copied to a shared writable `SOCRATES_HOME`, after repeating the in-sandbox probe.
- Each host's rendering has a ceiling of its own, `OverseerCeilings`.
- The orchestration itself is the session's to perform from what the skill says: the suite asserts each promise as a statement in the rendered document and every command the skill names against the command tree `internal/dispatcher` mounts, run in process.

**The implementer's agent definition**

- `implement/skill` renders `socrates-implementer.md` once, and the committed copy at `.claude/agents/socrates-implementer.md` must match what it renders at the defaults.
- Its `model` and `effort` are the settings in force, and `background` is true.
- It names no `socrates` command, read against every namespace in `convention.Tools`.
- It says when to ask the rulings log and end its turn with the question, what never to ask, never to ask another implementer, and to follow a ruling or its overturn.
- It leaves the repository's whole verification to the overseer unless the brief says it is quick, runs only the tests that cover its change, and runs them under the lock the brief gives, per ADR 109.
- It never uses `git stash`, and where the repository states no way of testing it writes each test before the code and watches it fail.
- It is held to a ceiling of its own.
- Where it was written is recorded in `~/.socrates/implement/installed.yaml`, one directory per host, a second install elsewhere for a host replaces that host's entry only, a record holding one `agents_directory` is read as Claude Code's, and `config.yaml` never holds it.

**The implementer's Codex role**

- `implement/skill` renders `socrates-implementer.toml` beside the definition, and the committed copy at `.codex/agents/socrates-implementer.toml` must match what it renders at the defaults.
- It holds `name`, `description`, `developer_instructions`, `model_reasoning_effort` and, where a model is set, `model`, and no other key, read as TOML, because Codex refuses a role file holding a key it does not know.
- Its instructions are the definition's, it names no `socrates` command, and it is held to a ceiling of its own.
- It installs under `$CODEX_HOME/agents`, `~/.codex/agents` where `CODEX_HOME` is unset, creating the directory, and `--host codex --agents-to <directory>` writes it there.

**The advisor's agent definition**

- `implement/skill` renders `socrates-advisor.md` beside the implementer's, and the committed copy at `.claude/agents/socrates-advisor.md` must match what it renders at the defaults.
- Its `model` and `effort` are the advisor's settings in force, `opus` at `xhigh` by default, `background` is true, and its `tools` are `Read, Grep, Glob, Bash, Write`, so it cannot Edit, per ADR 105 as amended by ADR 108.
- Its instructions say that it reads the change and the code and nothing else, writes nothing but the rulings log, `<notes>/<slug>-rulings.md` beside the notes, what each ruling holds, which questions it refers to the person by their kind and rules on none of them, that it records the person's answer and the overseer's overturns as they are relayed, that a confidence is recorded and gates nothing, and that it answers implementers only, per ADR 104.
- It names no `socrates` command, read against every namespace in `convention.Tools`, and it is held to a ceiling of its own, `AdvisorCeilings`.
- An advisor setting changes nothing in the implementer's files, and an implementer setting changes nothing in the advisor's.
- `socrates implement skill` writes it into the directory it writes the implementer's definition to, and the one recorded directory per host in `~/.socrates/implement/installed.yaml` is where each was written.

**The advisor's Codex role**

- `implement/skill` renders `socrates-advisor.toml` beside the implementer's, and the committed copy at `.codex/agents/socrates-advisor.toml` must match what it renders at the defaults.
- It holds `name`, `description`, `developer_instructions`, `model_reasoning_effort` and `model`, which is `gpt-6.2-astra` by default where the implementer's role names none, and no other key, read as TOML, because Codex refuses a role file holding a key it does not know.
- It cannot narrow its sandbox, because Codex drops `sandbox_mode` from a role, so it reads only by its instructions, which are the definition's.
- It names no `socrates` command and is held to a ceiling of its own.

**The default branch**

- A repository is keyed by the top level of its main worktree, so every worktree of one clone reads one entry and a second clone at another path reads none.
- A branch the repository does not hold, local or remote-tracking, is refused by `socrates implement default-branch` and the file is untouched.
- Outside a repository and in a bare one, `default-branch` is refused naming what it needs, and `config` reports no `default_branch`.
- A save keeps a person's comments, key order and blank lines, through the same machinery as the menu, and a repository path holding a dot is one key.

**The settings**

- `socrates implement configure` draws the menu `internal/settingsmenu` draws for every tool, and refuses where nothing is a terminal, naming `socrates implement config`.
- `socrates implement configure` offers `sonnet`, `opus`, `haiku`, `fable` and `inherit` for `roles.implementer.model` and also takes a full identifier typed.
- A confirmed model or effort rewrites the installed agent definition at once, and with none installed the menu names `socrates implement skill` as what writes it.
- `roles.implementer.codex.model`, unset by default, and `roles.implementer.codex.effort`, `medium` by default and one of `none`, `minimal`, `low`, `medium`, `high`, `xhigh`, `max` or `ultra`, are read from the same file, an effort outside those is refused naming it, and `socrates implement config` reports both beside Claude Code's, per ADR 68.
- `roles.advisor.model`, `opus` by default, `roles.advisor.effort`, `xhigh` by default, `roles.advisor.codex.model`, `gpt-6.2-astra` by default, and `roles.advisor.codex.effort` are read from the same file, an effort outside its host's efforts is refused naming it, and `socrates implement config` reports all four, per ADR 105 as amended by ADR 108.
- `socrates implement configure` offers the Codex model as a typed identifier or `use the default`, and the Codex effort from Codex's efforts.
- A confirmed Codex setting rewrites the installed Codex role at once and leaves Claude Code's definition alone, a confirmed Claude Code setting leaves the Codex role alone, with no Codex model set the role carries no `model` line, and with no role installed the menu names `socrates implement skill`.
- `socrates implement configure` offers `roles.advisor.model`, `roles.advisor.effort`, `roles.advisor.codex.model` and `roles.advisor.codex.effort` beside the implementer's, each with its value in force, the model rows taking a typed identifier, `roles.advisor.model` offering `sonnet`, `opus`, `haiku`, `fable` and `inherit`, and each effort row offering its host's efforts.
- A confirmed `roles.advisor.model` or `roles.advisor.effort` rewrites the installed `socrates-advisor.md` at once, and a confirmed `roles.advisor.codex.*` setting rewrites the installed `socrates-advisor.toml`, and neither rewrites any other agent file, so the implementer's definition and role stay byte for byte what they were.
- A confirmed implementer setting, Claude Code's or Codex's, leaves both advisor files byte for byte what they were.
- With no advisor installed for a host, which is also the case where the host's record names a directory holding no advisor file, the menu names `socrates implement skill` as what writes it and writes no advisor file itself.
- Inside a repository the menu offers that repository's `default_branch`, a branch the repository does not hold is refused before the file is touched, and `use the default` removes that repository's entry and no other.
