# Context: implement

`socrates implement` lands a change's tickets: the session that invokes it hands each ticket to a subagent and reviews what comes back.
These are implement's words, on top of the suite's shared ones in `/CONTEXT.md`.
A ticket, a blocker, a wave, a main ticket, abandoned and needs a person are design's words in `/design/CONTEXT.md`, and implement reads the tickets design wrote.
`docs/adr/` here holds implement's decisions and `AGENTS.md` its invariants.

## The implementation

- **overseer**: the session that invokes `socrates-implement`. It writes no code: it hands tickets to implementers, reviews what each one hands back, and is the one channel through which the person talks about the change while it is built.
- **implementer**: a subagent the overseer hands one ticket to. It writes the code for that ticket, and patches it when the overseer's review sends feedback back to it.
- **frontier**: every ticket whose blockers are done. It is what the overseer may hand out.
- **advisor**: the one subagent per change that answers an implementer's question the ticket, the spec and the ADRs leave open. It reads the change and the code and writes nothing but rulings. Never the overseer, and never another implementer.
- **ruling**: what the advisor answers to one question, with the lines it rests on. It binds the implementer unless the overseer overturns it. Not advice, which an implementer could take or leave.
- **rulings log**: every ruling and every overturn of one change, kept beside the notes outside the repository, read before a question is asked. Never committed.
- **refer**: what the advisor does with a question that is the person's to answer, such as a product decision the spec does not make or a one-way door it does not name. The overseer relays a referred question to the person word for word. Not escalated, which is how a review ends.
- **notes**: what one subagent writes about the code a change touches before the first hand-out, kept outside the repository under `~/.socrates/implement/notes/` and pointed at by every brief. Never committed.
- **last read**: what the overseer does once the last ticket has landed and passed: she reads the whole change against the spec's user stories while socrates review reads it on both counts, and hands what either finds to one fresh implementer. Not a ticket's review, which reads one ticket's diff.
- **default branch**: the branch a person starts a feature from in one repository, which socrates asks for once and remembers. Not git's or a forge's default branch, which may be a different one: in a repository whose forge shows `main`, a person who starts every feature from `dev` has `dev` as the default branch.
