# An advisor answers what an implementer cannot settle

Decisions: ADR 104, ADR 105.

## Problem Statement

An implementer builds one ticket on a cheaper model, and the ticket, the spec and the ADRs do not settle every choice it meets.
Today it picks a reading and names its doubt in its report, under "anything you were unsure of", after the code built on that reading exists.
The overseer then finds the wrong reading in review and sends the ticket back, so the work is built twice.
Two implementers meeting the same open question can also pick two readings, and the overseer finds the split only when the second ticket lands.
Some of those questions are not a coding question at all but a product decision the spec never made, and nothing today puts those in front of the person before they are built.

## Solution

Each change gets one advisor, a subagent on a stronger model than the implementers, started before the first hand-out and kept until the hand-back.
An implementer that meets an open reading that matters asks the advisor before it builds on it.
The question travels through the overseer: the implementer ends its turn with the question, the overseer forwards it to the advisor word for word, and sends the ruling back.
The advisor reads the change and the code, answers with a ruling, and appends that ruling to the change's rulings log beside the notes, so every later implementer reads it before asking again.
A question that is the person's by its kind, a product decision the spec does not make or a one-way door the spec does not name, the advisor refers to the person, and the overseer relays it word for word while that ticket waits and every other ticket keeps going.
The overseer never answers a question herself and never consults the advisor, and implementers never advise each other.
She reviews against the rulings, and where she judges one wrong she overturns it, logs the overturn and tells every implementer the ruling reached.

The advisor is configured as the implementer is: a model and an effort on each host, offered in the menu and written into its agent definition and Codex role.
Every role's effort, the implementer's included, defaults to `medium`.

## User Stories

1. As a person running `/socrates-implement`, I want an implementer to ask before it builds on a reading the ticket leaves open, so that I do not pay for the same ticket twice when the overseer's review finds it guessed wrong.
2. As a person running `/socrates-implement`, I want every implementer of one change to get the same answer to the same question, so that two tickets do not land two names for one thing or two behaviours for one rule.
3. As a person running `/socrates-implement`, I want a question that is mine, such as a product decision the spec never made, brought to me before code is built on someone's guess, word for word as the advisor put it, so that I decide it rather than discover it at the hand-back.
4. As a person running `/socrates-implement`, I want to be asked only about what is mine by its kind, never because a model rated itself unsure, so that the interruptions I get are ones I must answer.
5. As a person running `/socrates-implement`, I want every other ticket to keep going while one ticket's question waits on me, so that my answer holds up one ticket rather than the change.
6. As a person running `/socrates-implement`, I want the overseer's review to stay independent of the answers implementers were given, so that her review is a second reading rather than a check of her own advice.
7. As a person running `/socrates-implement`, I want the overseer able to overturn a ruling she judges wrong, with the overturn written down and sent to every implementer that ruling reached, so that a wrong ruling does not spread silently and an implementer is never caught between two contradicting voices.
8. As a person running `/socrates-implement`, I want the hand-back to list the rulings given, the questions referred to me with my answers, and every overturn, so that I can see what was decided on my behalf while I was away.
9. As a person resuming a run after the session lost its context, I want the rulings already given to survive, so that a fresh advisor and fresh implementers do not ask and answer them again differently.
10. As a person configuring socrates implement, I want the advisor's model and effort on each host to be settings that `socrates implement config` reports and `socrates implement configure` changes, so that what I see is what the next advisor runs on.
11. As a person who never touched their settings, I want sensible defaults: `fable` at `medium` effort for Claude Code's advisor, `gpt-6.2-astra` at `medium` for Codex's, and `medium` for both hosts' implementers.
12. As a person using Codex as the host, I want the advisor to work the same way it does on Claude Code, so that the host I choose does not change what the overseer promises.
13. As an implementer, I want a rulings log to read before I ask, so that I do not wait on a question another implementer already had answered.
14. As an implementer, I want to be told which questions are mine to settle without asking, the ones local to my code or already decided by the repository's own standards, so that I ask only what changes what somebody else would see.
15. As the advisor, I want to read the spec, the tickets, the ADRs, the glossaries, `VISION.md` where there is one, the notes, the rulings log, the repository at the change's branch and the asking implementer's worktree, so that I rule on the code as it stands and not on a summary of it.
16. As the overseer, I want to remain the one channel to the person, so that the person is never addressed by two agents at once.

## Implementation Decisions

### Who answers what

An implementer's question is routed by its kind, and each ruling records a confidence that nothing gates on:

| The question is | Who answers |
| --- | --- |
| Local to the code, any capable engineer would pick | the implementer, without asking |
| Settled by the repository's own standards | the implementer, without asking |
| Two readings of the ticket, spec or ADRs that change visible behaviour or touch what another ticket builds | the advisor |
| A name on a shared surface, such as a setting key, a glossary word or a flag | the advisor |
| A product decision the spec does not make and no ADR settles | the person, referred by the advisor and relayed by the overseer |
| A one-way door the spec does not name | the person, referred by the advisor and relayed by the overseer |
| Work the vision resists | the person, through the overseer, unchanged |
| What coding cannot fix, such as a credential or a permission | the overseer to the person, unchanged |

### The advisor

- One advisor per change, started by the overseer after the notes are written and before the first hand-out, kept until the hand-back, and serving the last read's fresh implementer as it serves every other.
  A resumed run starts a fresh advisor, which reads the rulings log first.
- It reads the change and the code, read only: the spec, the tickets, the ADRs the spec names, the glossaries, `VISION.md` as committed at `HEAD` where there is one, the notes, the rulings log, the repository at the change's branch and the asking implementer's worktree.
- It writes nothing but the rulings log, `<notes>/<slug>-rulings.md` beside the notes, outside the repository.
  Each entry names the ticket and the implementer that asked, the question, the ruling, the lines it rests on, a confidence, and whether it is a one-way door.
- A question that is the person's by its kind it refers rather than rules on, saying why it is the person's.
  The person's answer, relayed back by the overseer, it records in the log as a ruling the person gave.
- It answers implementers only, and never the overseer.

### The overseer

- She starts the advisor, forwards each implementer's question to it word for word, and sends each ruling back to the implementer that asked through the feedback loop that exists.
- She relays a referred question to the person in the terminal word for word, and relays the person's answer to the advisor and then to the implementer.
  While it waits, that ticket stays in progress, its implementer and worktree wait, the status table does not move, and every other ticket keeps going.
- She never answers an implementer's question herself and never consults the advisor: she settles her own review and the last read by her own judgement, as today.
- In review, a diff that follows a ruling meets the count of what the ticket, the spec and the ADRs ask.
  Where she judges a ruling wrong, she says so in her feedback, the overturn goes into the rulings log through the advisor, and she sends it to every implementer the ruling reached.
- The hand-back adds the rulings given, each question referred to the person with their answer, and each overturn.
- The relay holds on both hosts.
  Claude Code lets a named subagent message a named sibling with `SendMessage`, but Codex offers `spawn_agent`, `send_input` and `wait_agent` only within `agents.max_depth`, 1 by default, so its implementers cannot reach a sibling.
  Claude Code's overseer starts the advisor in the background and continues it with `SendMessage`, and Codex's starts it with `spawn_agent` naming `agent_type` `socrates-advisor`, sends to it with `send_input`, collects with `wait_agent` and closes it with `close_agent` at the hand-back.

### The implementer

Its definition and Codex role gain, roughly:

    Before you write code that rests on a reading the ticket, the spec or the ADRs
    leave open, and that another ticket, the reviewer or a person using the
    project would see, read the rulings log, and where it holds no ruling, end
    your turn with the question rather than build on a guess.
    Ask nothing the repository's own standards already decide or that is local
    to your code. Never ask another implementer.
    Follow a ruling. Where the overseer overturns one, follow the overturn.

It still names no `socrates` command, which the relay through the overseer keeps true.

### Settings

`implement/config` gains four settings beside the implementer's, and two defaults change:

| Key | Default | Choices |
| --- | --- | --- |
| `roles.implementer.effort` | `medium`, was `high` | Claude Code's efforts |
| `roles.implementer.codex.effort` | `medium`, was `high` | Codex's efforts |
| `roles.advisor.model` | `fable` | the model aliases, or a typed identifier |
| `roles.advisor.effort` | `medium` | Claude Code's efforts |
| `roles.advisor.codex.model` | `gpt-6.2-astra` | a typed identifier, or `use the default` |
| `roles.advisor.codex.effort` | `medium` | Codex's efforts |

`socrates implement config` reports all of them, and `socrates implement configure` offers them as rows.
A confirmed advisor setting rewrites the installed advisor definition or role at once and leaves the implementer's alone, and the reverse holds too.
With no advisor installed the menu names `socrates implement skill`.

### Modules

- `implement/config`: the `Roles` struct gains `Advisor`, holding a model, an effort and a Codex role, with `Config.Advisor()` and `Config.CodexAdvisor()` filling defaults the way `Implementer()` and `CodexImplementer()` do; `DefaultEffort` and `DefaultCodexEffort` become `medium`; `Settings()` returns the four new rows.
- `implement/skill`: renders `socrates-advisor.md`, with `model`, `effort`, `background: true` and `tools: Read, Grep, Glob, Bash, Write`, and `socrates-advisor.toml`, holding the same keys as the implementer's role and, by default, `model = "gpt-6.2-astra"`.
  Committed copies at `.claude/agents/socrates-advisor.md` and `.codex/agents/socrates-advisor.toml` match what it renders at the defaults, and the installed record holds where each was written.
  The overseer's skill and the implementer's definition and role gain the words above, each held to its ceiling.
- `implement/configure`: the advisor rows, and rewriting the advisor's definition or role on a confirm.
- `implement/command`: `socrates implement skill` installs the advisor beside the implementer.
- `implement/AGENTS.md`: invariants for the advisor's definition and role, and amended invariants for the overseer: she answers no implementer's question and consults no advisor, and the person is reached also about what the advisor refers.
- `implement/CONTEXT.md`: advisor, ruling, rulings log and refer, written during the design.
- `README.md`: what the advisor is and that it runs on a stronger model, where the implementer is described.

## Testing Decisions

The change is tested at the seams implement already has, and no new one.

- The rendered documents: `implement/skill`'s tests assert each promise above as a statement in the overseer's skill on each host, in the advisor's definition and role, and in the implementer's definition and role, and every command named against the real binary, as `overseer_test.go`, `definition_test.go` and `role_test.go` do today.
  They catch a promise missing from a document or present on one host only, and miss whether a session follows the words.
- The definition and role as files: the advisor's definition carries the settings in force, `background: true` and exactly the tool list; the advisor's role parses as TOML and holds no key Codex refuses; neither names a `socrates` command; the committed copies match the rendering.
- The settings: `implement/config`'s tests read the new keys, their defaults, the new `medium` defaults and a refused effort.
- The menu: `internal/e2e/implementconfigure_test.go` drives `socrates implement configure` in a real pseudo-terminal, confirming an advisor row rewrites the advisor's file and leaves the implementer's alone, on each host.

## Out of Scope

- An implementer messaging the advisor directly, on either host.
- A `socrates implement advise` command.
- The overseer consulting the advisor, in review or at the last read.
- Gating a referral on a confidence score.
- Any change to review, design or agora.

## Further Notes

The proposal this design started from was reviewed on a page outside the interview, and the person chose there what questions 1 to 4 later confirmed.
Codex's bundled model list holds `gpt-6.2-astra` and `gpt-6-astra`; what a given account is offered was not checked, and a person whose account lacks it sets `roles.advisor.codex.model`.
Upgrading moves both hosts' implementers from `high` to `medium` for anybody who never set an effort, which the changelog for the release should say.
