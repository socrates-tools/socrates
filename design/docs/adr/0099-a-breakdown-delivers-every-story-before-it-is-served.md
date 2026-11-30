# 99. A breakdown delivers every story before it is served

- Status: accepted
- Date: 2026-11-30
- Amends: ADR 94

## Decision

The tickets skill no longer puts a card on the breakdown page naming the user stories no ticket delivers.
Before it serves the page, it checks that a ticket delivers every user story in the spec, and cuts a ticket for any story none does.

The card asked the person nothing.
It offered no options, so it could never be kept, and on a breakdown that covered every story it said "None" under a words field the person had no reason to fill.
A gap in coverage is the skill's mistake to fix, not a question for the person, and each ticket's card already shows the stories it delivers.

## Rejected

- Showing the card only when a story is undelivered.
  It still hands the person a gap the skill can close itself, on a card with nothing to choose.
