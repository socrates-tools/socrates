# 109. The whole verification runs once over what has landed

- Status: accepted
- Date: 2026-12-23

## Decision

The overseer runs the repository's whole verification, and implementers do not, unless it is quick.
Where it is quick, about a minute or less, she runs it after each landing.
Otherwise one run covers every ticket landed since the last, started once four have landed, a free slot has only tickets waiting on a landed one, or nothing is being built.
A ticket is done only once a run covering it has passed, and nothing lands while one is under way, so what passed is what is marked.

An implementer runs the tests that cover its change, and after merging the change's branch the format, lint and type checks and the tests of what conflicted.
This holds even where the repository's instructions ask for the whole verification before work is reported, because the overseer runs it on their behalf.

Every test, build and start of the app takes one lock, `verify.lock` in implement's directory under the brand's root.
It is one per machine rather than one per change, because the machine is what is shared.
The lock is `lockf` on macOS and `flock` on Linux: both wait, return the command's own exit status and let go when the process ends, so a killed run leaves nothing to clean up.
`flock` is given `-o`, so a server a test leaves running does not keep the lock; `lockf` already keeps it from the command.

This replaces what the socrates-implement spec asked for: the whole verification by each implementer before its report, and again on the change's branch after every landing, so that two tickets that pass alone but fail together are caught at the landing that broke them.
Where one verification takes five to ten minutes and four implementers run, those rules had several whole suites running at once.
Tests timed out under the load, and each false failure led to another run.
The person objected in their words: "please make sure no two agents are running full tests at the same time", and "don't you think that's a waste of resources and stupid".

What is given up is that a failure no longer names its ticket: the overseer traces it among the few that landed together.
A ticket cut from the change's branch may also rest on a landing not yet checked.
After a failure is mended only what failed runs again, so where that mend is the last code to land, the whole verification runs once more before the hand-back.

The surprise is that a landed ticket still reads as in progress.
The main ticket gains no fifth status for it, and a resumed overseer finds one by its commits already being on the change's branch.

## Rejected

The person asked for the behaviour above, and these were weighed without being put to them.

- One run after every landing whatever it costs, under the lock.
  It ends the false failures and names the failing ticket, but a change of thirty tickets still costs thirty runs, one after another.
- One run at the end of the change.
  It is the cheapest, and a failure would then be traced among every ticket, with the later ones built on it.
- The same batches for every repository.
  Where the suite takes seconds a batch saves nothing and hides which ticket broke it.
- A lock per change.
  Two changes built at once on one machine would load it together.
- A setting for the size of a batch.
  Nobody has asked to change it.
