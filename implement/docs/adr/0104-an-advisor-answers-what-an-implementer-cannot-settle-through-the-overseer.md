# 104. An advisor answers what an implementer cannot settle, through the overseer

- Status: accepted
- Date: 2026-12-08
- Part of: implement-advisor

## Decision

Each change has one advisor, a subagent started before the first hand-out and kept until the hand-back, on a stronger model than the implementers.
An implementer that meets a reading the ticket, the spec and the ADRs leave open, and that another ticket, the reviewer or a person using the project would see, asks the advisor before it builds on that reading, rather than naming its doubt in the report after the code exists.
The advisor answers with a ruling, appends it to the change's rulings log beside the notes, and refers to the person each question that is theirs by its kind: a product decision the spec does not make, or a one-way door the spec does not name.

The overseer is never the advisor and never consults it, and implementers never advise each other.
She would otherwise review code built on her own answers, and two implementers agreeing is not evidence.
She reviews against the rulings: a diff that follows one meets that count, and where she judges a ruling wrong she overturns it in her feedback, the overturn goes into the log, and every implementer the ruling reached hears of it.

The question travels through the overseer on both hosts.
The implementer ends its turn with the question, she forwards it to the advisor word for word, and she sends the ruling back through the feedback loop that exists.
A referred question is relayed to the person word for word, and its ticket waits in progress while every other ticket keeps going.

What forces the relay is Codex.
Claude Code lets a named subagent message a named sibling, but Codex offers its collaboration tools only to the root session at its default depth, so a direct path would hold on one host and not the other.

The surprise for the next engineer is that the overseer, who answers nothing, still carries every question, and that a referral is decided by what a question is about rather than by how sure the advisor is.
A model's own confidence is poorly calibrated, so each ruling records one for the hand-back and nothing gates on it.

## Rejected

- The advisor refers a question to the person when it rates its confidence below 0.6, or by kind and also below 0.6.
  Declined without a word.
- A fresh advisor per question, reading the log first.
  Declined without a word.
- Rulings bind, and a ruling the overseer disagrees with goes to the person.
  Declined without a word.
- The implementer messages the advisor directly.
  Declined without a word.
- A `socrates implement advise` command that runs a fresh advisor process per question.
  Declined without a word.
- The overseer writes the rulings log, or nobody does and rulings live only in messages and the hand-back.
  Declined without a word.
- The advisor reads the change only, never the code.
  Declined without a word.
- The overseer consults the advisor when she is unsure.
  Declined without a word.
- A ticket whose question waits on the person is marked needs a person, its implementer closed and a fresh one started once the person answers.
  Declined without a word.
