# 102. review carries the vision, read at the base commit

- Status: accepted
- Date: 2026-12-01
- Part of: project-vision

## Decision

review carries `VISION.md` into the reviewer's prompt, in a section of its own, "What this project refuses to become", straight after the guide's.
It reads the file at the run's base commit, for the reason ADR 62 reads the guide there: the base is the last state no part of the change authored, so a change cannot rewrite the vision it is judged by.
A vision the change writes governs the next run, and the run says the change amends the vision.

The reviewer may report a change that works against a line of the vision, quoting the line, as a finding whose action is `ask-user`.
That is asked of the model by the section's preamble and nothing else.
No code reads a word of the vision, so no severity, action, verdict, state or exit code is derived from it, as ADR 62 holds for the guide.
The vision adds to review's rules and withdraws none.

Each file is held on its own to `guidance_ceiling`, the person's own setting, so a repository cannot raise it and no new setting exists.
Over the ceiling the vision is not carried, never truncated, and the person is told its size and the ceiling.
Where there is no vision, the run says nothing about one.

What reading a file at the base means moves to `review/basefile`.
`review/guidance` and a new `review/vision` are thin packages over it that know nothing of each other, so the guide and the vision can diverge later, and the run log names each with events of its own.

## Rejected

- Carrying the vision as context only, with no finding raised on it alone.
  A change that works against the vision would pass a review that read the line it breaks.
- Not carrying the vision in review at all.
  The last read of every implement run goes through review, and it would be the one reader that never saw it.
- A ceiling of its own, `vision_ceiling`.
  A second row in the menu for a file the same size as the guide.
- One budget shared by the guide and the vision.
  Over it, something would have to choose which one the reviewer loses.
- Widening `guidance` to take a path.
  Fewer names, but the run log would tell the two files apart only by a field's value, and the vision would have to be pulled out of `guidance` the first time the two diverge.
