<p align="center">
  <img src="agora/web/packages/ui/tokens/brand/socrates-mark.svg" width="128" height="128" alt="socrates">
</p>

<h1 align="center">socrates</h1>

<p align="center">
  <a href="https://socrates-tools.github.io/socrates/">socrates-tools.github.io/socrates</a>
</p>

<p align="center">
  <a href="https://scorecard.dev/viewer/?uri=github.com/socrates-tools/socrates"><img src="https://api.scorecard.dev/projects/github.com/socrates-tools/socrates/badge" alt="OpenSSF Scorecard"></a>
</p>

socrates takes a change from an idea to a reviewed branch.
In your coding session, run these skills in order:

1. `/socrates-design` interviews you in the browser and writes a spec.
2. `/socrates-tickets` cuts that spec into tickets.
3. `/socrates-implement` builds the tickets on a branch.
4. `/socrates-review` has an independent reviewer check the change before you push.

These are the Claude Code invocations.
In Codex, use `$socrates-design`, `$socrates-tickets`, `$socrates-implement` and `$socrates-review`.
The same `$` prefix applies to the other skills below.

Each step works on its own, so you can review any change without a spec.
`/socrates-refactor` stands apart: it reviews a codebase's architecture on a page you annotate.
`/socrates-vision` stands apart too: it interviews you about what your project refuses to become and writes `VISION.md`.

## What it needs

- **Claude Code or Codex**, which runs the skills.
- **For review, `claude`, `codex` or `opencode` on your `PATH`, signed in to an account.**
  Review follows the skill's host when `reviewer_cli` is unset, and defaults to `claude` when started from the shell without `--host`.
  The `claude` reviewer requires Claude Code 2.1.169 or later.
  socrates is free, but every review is a model call billed to that account.
- **Linux or macOS.**
  On Windows, use WSL.
- **`git`.**
- **Go 1.26 or later**, only to build from source.

## Installing

```sh
curl -fsSL https://github.com/socrates-tools/socrates/releases/latest/download/install.sh | sh
```

That puts `socrates` in `~/.local/bin` and installs skills and agents for both hosts.
Claude Code uses `skills/` and `agents/` under `$CLAUDE_CONFIG_DIR` or `~/.claude/`.
Codex uses `~/.agents/skills` for skills and `$CODEX_HOME/agents` or `~/.codex/agents` for the implementer and advisor roles.
It checks the archive against the release's checksums, and the checksums against the release's signature where `cosign` is on your `PATH`, and installs nothing if a check fails.
Running it again upgrades everything.

`SOCRATES_INSTALL_DIR` puts the binary somewhere else, and `SOCRATES_VERSION` installs another release than the latest:

```sh
curl -fsSL https://github.com/socrates-tools/socrates/releases/latest/download/install.sh | SOCRATES_INSTALL_DIR=/usr/local/bin SOCRATES_VERSION=v0.2.0 sh
```

From a clone, `make install` builds from source and installs the skills and agents.
It puts the binary in `GOBIN`, or in `$(go env GOPATH)/bin` by default.
To replace a release-script install in `~/.local/bin`, run `GOBIN="$HOME/.local/bin" make install`.
Check `command -v socrates` and `socrates version`, then open a new coding session to load the installed skills and roles.

`socrates version` says which release and commit you have, and `CHANGELOG.md` says what changed in each release.

## Design

Run `/socrates-design` and describe what you want.
It asks its questions on a page in your browser and writes the spec to `docs/changes/<slug>/spec.md`, with the decisions behind it.
Read it and commit it.

## Tickets

Run `/socrates-tickets` once the spec is committed.
It cuts the spec into tickets in `docs/changes/<slug>/tickets/`, with `README.md` holding their order and status.
Commit them.

## Implement

Run `/socrates-implement` once the tickets are committed.
It builds each ticket in a worktree of its own, reviews it, lands it on a branch such as `feature/<slug>`, and runs your repository's verification over what has landed.
Where that verification takes minutes, one run covers several tickets, and no two agents run tests, builds or the app at the same time.
Keep talking to it while it works: it only asks you what code cannot settle.
Nothing is pushed.

For Codex, start the session with `codex --add-dir "$HOME/.socrates/implement"` so the implementer can write its worktree and the advisor can write its rulings log.
If you use `SOCRATES_HOME`, use its `implement` subdirectory instead.
You can also add that path to `writable_roots` in Codex's `[sandbox_workspace_write]` settings.

### Resume in a managed Codex workspace

The first line of `socrates implement config` gives the config path.
The directory containing that file holds the implementation state.
If the overseer's write check fails there, approval for a single command only covers that command.
Spawned agents still need write access inside their sandbox.
If the managed profile blocks writes to the original directory, relaunch with a profile that grants access to it, or supply a persistent state location the session and its agents can already write.

To use a different state location, pause the original run and choose a fresh directory for `SOCRATES_HOME`.
Create an `implement/` subdirectory there and copy any existing `config.yaml`, `installed.yaml` and `notes/` from the original state directory into it.
Copy the whole notes directory so the advisor's rulings log comes with it.
Keep existing worktrees at the paths reported by `git worktree list` and ensure the session and its agents can still write any in-progress worktree.
Use the same absolute `SOCRATES_HOME` for the overseer and its agents, including on subsequent resumes.
Before handing out tickets, confirm `socrates implement config` reports the copied state path and expected settings, and repeat the write check inside the sandbox.
Resume on the existing change branch so the ticket statuses and branches remain available.

### Advisor

Each change also gets an advisor, which `socrates implement skill` installs beside the implementer, as an agent definition for Claude Code and a role for Codex.
It runs on a stronger model than the implementers, `opus` at `xhigh` effort on Claude Code and `gpt-6.2-astra` at `medium` effort on Codex, and you change them in `roles.advisor` in `~/.socrates/implement/config.yaml`.
`socrates implement configure` offers the same four settings, and rewrites the installed advisor at once without touching the implementer's files.
It reads the change and the code and writes nothing but a rulings log beside the notes, outside the repository.
An implementer that meets a reading the ticket, the spec and the ADRs leave open asks the advisor before it builds on a guess, and every implementer of the change gets the same ruling.
A question that is yours, a product decision the spec never made or a one-way door it never named, the advisor refers to you rather than rules on.

## Refactor

Run `/socrates-refactor` to find where a codebase would gain from deeper modules.
It runs `improve-codebase-architecture` and shows its report on a `lavish` page you annotate, and installs either skill first where it is missing, which needs `npx`.
Pick a candidate on the page, and it grills you through it in the terminal.

## Vision

Run `/socrates-vision` to state what your project accepts and what it refuses to become.
It reads your history, drafts `VISION.md`, and puts hypotheticals to you in the browser, each to accept or resist, until you approve the draft.
It writes `VISION.md` at the repository root and leaves it uncommitted, for you to commit.

## Review

Run `/socrates-review` before you push.
A reviewer that did not write the change reads it, and your session fixes what it can and brings you the rest.
For somebody else's change, check it out in its own worktree and run `/socrates-review-handover`, which posts only the findings you choose.

The reviewer reads none of your `CLAUDE.md`, `AGENTS.md`, settings or skills, because the change could have written them.
To tell it what it should know about your repository, commit `.socrates/review-guide.md`.
To tell it what your repository refuses to become, commit `VISION.md` at the repository root.
It reads both as they stood at the base commit, so a change cannot rewrite what it is judged by, and a change that edits either is read against the version already committed.
A change that works against a line of the vision comes back as a finding that asks you, quoting the line.
Each file is held to `guidance_ceiling` on its own, and one over it is left out whole, with its size and the ceiling printed.

### Which CLI reviews

Leave `reviewer_cli` at its default to follow the host, or set it explicitly to one of these:

| reviewer CLI | how it produces the findings document | what keeps the repository's instructions out |
| --- | --- | --- |
| `claude` | the vendor constrains it against the schema | `--setting-sources user` |
| `codex` | the vendor constrains it against the schema | `-c project_doc_max_bytes=0` |
| `opencode` | socrates review extracts it from the final message | `OPENCODE_DISABLE_PROJECT_CONFIG=1` |

socrates validates the document either way.
The first two conform more often, so prefer them if you have the choice.

## Configuration

```sh
socrates review configure      # reviewer CLI, model, effort and limits
socrates implement configure   # how many implementers run at once, and the model and effort of each role
```

`socrates review config` and `socrates implement config` print every setting in force.
To always use Codex for review, open `socrates review configure`, select `reviewer_cli`, and confirm `codex`.
If you previously set a reviewer model or effort for another CLI, reset those rows to their defaults or choose values Codex accepts.
Use `socrates implement configure` to choose the Codex model and effort for each role.
Settings live in `~/.socrates/<tool>/config.yaml`, and `SOCRATES_HOME` moves `~/.socrates`.

## Reading the page from another machine

The page is served on `127.0.0.1:24672`.
From a devcontainer or over ssh, forward that port:

- a devcontainer: `{ "forwardPorts": [24672] }` in `devcontainer.json`
- ssh: `ssh -L 24672:127.0.0.1:24672 <host>`

Behind a reverse proxy, set the address people should open in `~/.socrates/agora/config.yaml`:

```yaml
surface:
  reached_at: http://socrates.localhost/
```

## Supported platforms

| platform | supported |
| --- | --- |
| Linux | yes |
| macOS | yes |
| Windows | under WSL |

## Your code and your data

socrates review sends nothing anywhere: no telemetry, no update check, no network connection.
The reviewer CLI it runs sends the change to its vendor, exactly as it does when you use it yourself.
A file recorded with `--attach` is read by the reviewer CLI, which sends it to its vendor.
agora sends nothing, and a file attached on an agora page stays on this machine.
Runs and pages are kept under `~/.socrates`, and nothing is written in your repository except the git objects for a review's snapshot.

socrates is not affiliated with, endorsed by or sponsored by Anthropic or OpenAI.
"Claude" and "Anthropic" are trademarks of Anthropic PBC, and "Codex" and "OpenAI" of OpenAI.

## Out of scope

- **It does not push, open pull requests or run CI.**
- **A hook your administrator's policy configures stays on in the reviewer's session**, and nothing stops it reaching outside the snapshot.

`SECURITY.md` says what socrates review defends against and how to report a problem.

## Licence

MIT, stated in `LICENSE`.
`NOTICE` lists everything a shipped binary contains that socrates did not write, with each licence in full.
`socrates licences` prints both from the binary itself.

## Contributing

Read `CONTRIBUTING.md`.
`AGENTS.md` maps the layout and invariants, `CONTEXT-MAP.md` the vocabulary, and `docs/adr/` the decisions, each at the root and in each tool's directory.
