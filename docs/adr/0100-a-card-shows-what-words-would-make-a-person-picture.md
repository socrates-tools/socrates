# 100. A card shows what words would make a person picture

- Status: accepted
- Date: 2026-11-30
- Part of: show-rather-than-tell

## Decision

The design and review skills draw a visual wherever words would make the person build a picture in their head, rather than only where a visual can justify itself.
Four cases are musts rather than judgement.
A question or finding about what a person sees in a UI carries the UI as it is today beside a mockup of each option.
A flow, an architecture, a sequence, a state machine, data moving or what depends on what carries a diagram.
Options that differ in more than one way carry a table.
Numbers to compare carry a table or a chart.

A card carrying a visual keeps its own words to at most three short sentences besides its options, and every illustration is looked at in a browser before the page is served.

The rule is stated once in `internal/skill` and rendered into `socrates-design`, `socrates-review` and `socrates-review-handover`, so the three cannot drift apart.

What is given up is ceiling: each skill grows by the rule, and a round costs the agent more work, a browser and sometimes a screenshot of the running product.
What is bought is a page a person can answer by looking, which is the page's whole job.

The restraint this replaces was never a decision recorded here.
It was wording added with the illustration field, to keep decorative drawings off the page, and the musts keep that half: a visual that repeats the words, or a picture of a name, is still not drawn.

## Rejected

- Leaving it to the agent's judgement with a softer nudge, because the judgement is what produced the walls of text.
- A check in agora that refuses a document whose UI question has no illustration, because nothing but the agent can tell what a question is about.
- Writing the rule separately into each skill, because three copies drift.
- Extending the rule to the spec and ticket files in the same change, which the person kept out of scope.
