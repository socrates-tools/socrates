---
name: socrates-refactor
description: Run improve-codebase-architecture with its report and the pick of a candidate on a lavish page a person annotates, installing either skill where it is missing. Use when a codebase needs its deepening opportunities found and grilled.
disable-model-invocation: true
---

# socrates refactor

This skill composes two third-party skills so that an architecture review is read and answered on a page, not in the terminal:

- `improve-codebase-architecture` finds deepening opportunities and grills the one the person picks.
- `lavish` turns an HTML page into one the person annotates and sends back.

It writes to the repository only what the grilling settles: glossary entries, ADRs, and the refactor the person asks for.

## The skills it composes

- `improve-codebase-architecture`, from `mattpocock/skills`, and the three it calls: `codebase-design`, `grilling` and `domain-modeling`.
- `lavish`, from `kunchenguid/lavish-axi`, which drives the `lavish-axi` CLI.

## Installing what is missing

First, look for each of the five as a directory holding a `SKILL.md`, under the repository's own `.claude/skills`, then under `$CLAUDE_CONFIG_DIR/skills`, or `~/.claude/skills` where it is unset.
If any of the four from `mattpocock/skills` is missing, install all four; if `lavish` is missing, install it:

    npx -y skills add mattpocock/skills --skill improve-codebase-architecture codebase-design grilling domain-modeling -g -a claude-code -y
    npx -y skills add kunchenguid/lavish-axi --skill lavish -g -a claude-code -y

Say in one line what was installed, and read each from where it now is.
If an install fails, stop, and give the person the failed command with its output.
Install nothing already present.

## Weighing the vision

Before writing the report, read `VISION.md` at the repository root, as committed at `HEAD`.
An uncommitted `VISION.md` is not yet the vision.
Each candidate card names the vision principle it serves or strains, quoting its line.
The vision ranks nothing: the person still picks on the page, and a candidate that strains a principle stays on it.
Never write `VISION.md`.
Where there is none, say nothing about a vision.

## Running it

`improve-codebase-architecture` is a person's to start, so no session can invoke it by name.
Read its `SKILL.md` and `HTML-REPORT.md` where installed, and follow its process with three changes.
Read `lavish`'s `SKILL.md` too, and prefer the current guidance of the CLI it names, `npx -y lavish-axi --help` and `npx -y lavish-axi design`, over anything written here.

1. The report is a lavish page.
   Write it with each candidate card and the top recommendation as `HTML-REPORT.md` describes, styled as `npx -y lavish-axi design` directs, to the OS temp directory, never the repository.
   Open it with `npx -y lavish-axi <file>`, not `open`, and give the person what it prints.
2. The pick is made on the page, never in the terminal.
   Where the skill asks "Which of these would you like to explore?", ask it on the page, wait for the person's annotations through lavish's review loop, and read their pick from what they sent.
3. The grilling stays in the terminal, one question at a time, as `grilling` says.
   Where a question is easier seen than read, such as alternative interfaces for the deepened module or its before and after, add it to the same page and wait for annotations again.

Answer annotations with `npx -y lavish-axi reply` as its help describes, so the page shows what changed.

## Consulting the advisor

Where this session has an advisor model, which the person sets with `/advisor fable`, consult it whenever your confidence in a decision of your own is low or the problem is genuinely complex, such as:

- whether a candidate is a real deepening opportunity.
- which candidate to recommend at the top of the report.

Where none is configured, carry on without one.
Its advice is input you weigh, never an answer you record as the person's.

## Installing elsewhere

This document installs with every skill of `socrates design skill`, under `$CLAUDE_CONFIG_DIR/skills`, or `~/.claude/skills` where it is unset.
Write all four elsewhere with `socrates design skill --host claude --to <directory>`.
