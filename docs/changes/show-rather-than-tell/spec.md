# A page shows what words would make a person picture

Decisions: ADR 100.

## Problem Statement

A person answering a design round or a review on an agora page is handed walls of text.
A question about a screen describes the screen in sentences, so the person has to imagine each option and remember what the screen looks like today.
A question about a workflow or an architecture describes boxes and arrows in prose, so the person has to draw the diagram in their head.
Options that differ in several ways are compared in paragraphs, so the person builds the table themselves.
Reading this is slow, dry and tiring, and a tired person answers worse.

The page can already show all of this.
A decision may carry an illustration, an HTML file drawn in a sandboxed frame that may load Mermaid or any other library from the CDNs it admits, and Markdown evidence is drawn as formatted text, tables included.
The skills tell the agent not to use them:

| Skill | What it says today |
|---|---|
| `socrates-design` | Draw one where the choice is a shape, skip it where a sentence carries the choice in full, and an illustration costs the skill its ceiling. |
| `socrates-review`, `socrates-review-handover` | Draw a diagram only where a workflow is what makes a finding hard to follow, and not otherwise. |

So the agent treats a visual as the exception it has to justify, and words win by default.

## Solution

The design and review skills turn the default around: a card shows whatever words would make the person picture, per ADR 100.
The rule is stated once, in `internal/skill`, and every rendering of `socrates-design`, `socrates-review` and `socrates-review-handover` carries it word for word.

The rule has a default and four musts.

The default: where a card would make a person build a picture in their head, draw the picture instead.

The musts:

| When a question or finding is about | The card must carry |
|---|---|
| What a person sees in a UI | An illustration with the UI as it is today beside a mockup of each option, under the same labels the options carry |
| A flow, an architecture, a sequence, a state machine, data moving or what depends on what | A diagram, in an illustration |
| Options that differ in more than one way | A table, one row per option, as a Markdown evidence block |
| Numbers to compare: sizes, timings, thresholds, counts | A table or a chart |

The UI as it is today is a screenshot of the running product wherever one can be reached.
Where none can, it is drawn from the source and labelled as drawn rather than captured.
Where the screen does not exist yet, the illustration says so in place of the screenshot, rather than leaving it out silently.
For a review, the UI as it is today is the base of the change, the after is what the change draws, and where a finding offers more than one fix each fix gets a mockup of its own.

Around the musts:

- A card carrying a visual keeps its own words to at most three short sentences besides its options: what is at stake and which option the agent would take.
  The visual carries the rest.
- Before serving a page, the agent opens every illustration it wrote in a browser and looks at it, and a blank, broken or overflowing drawing is fixed before the page is served.
- A visual that only repeats the words is still not drawn, and a choice that is a name or a single word gets no picture.

## User Stories

1. As a person answering a design question about a screen, I want to see the screen as it is today beside a mockup of each option, so that I choose by looking rather than by imagining.
2. As a person answering a design question about a screen that does not exist yet, I want the page to say there is nothing today, so that I know the missing screenshot is not an oversight.
3. As a person reviewing a finding that changes what a user sees, I want the screen before the change, after it, and after each fix the finding offers, so that I judge the finding by what users would get.
4. As a person answering a question about a workflow or an architecture, I want a diagram of it, so that I do not have to draw the boxes and arrows in my head.
5. As a person comparing options that differ in several ways, I want one table with a row per option, so that I can scan the trade-off in one look rather than read a paragraph per option.
6. As a person weighing a threshold, a size or a timing, I want the numbers in a table or a chart, so that I see the difference rather than read it.
7. As a person reading a card that carries a visual, I want only a few sentences beside it, so that the words point me at the picture rather than compete with it.
8. As a person opening the page, I want every drawing to render properly, so that I never answer a question from a blank frame or a broken diagram.
9. As a person answering a question that is only a name or a policy, I want no decorative picture, so that my attention goes where a picture helps.
10. As a contributor, I want the suite to fail where a rendering of any of the three skills loses a must, carries the rule twice, or still carries the old restraint, so that the rule cannot quietly drop out of a skill.

## Implementation Decisions

**The rule**

- `internal/skill` states the rule once as text the skills render, beside the machinery it already holds that no tool owns.
  It names the default, the four musts, the limit on a card's own words, the check in a browser before serving, and what is still not drawn.
  It names no tool, so it reads the same in a design round and in a review.
- The rule points at the two ways the page already shows something: an illustration for a mockup, a screenshot, a diagram or a chart, and a Markdown evidence block for a table.
  For a diagram it names Mermaid loaded from cdn.jsdelivr.net as one way that works inside the frame's policy, and SVG as another.

**socrates-design**

- `design/skill/messages.go` renders the rule in the page section, after how an illustration reaches the page.
- The paragraph starting "Draw one where the choice is a shape" is removed, with the sentence that says an illustration costs the skill its ceiling.
- The sentence that an illustration never draws code on its own stays.
- `Ceilings` rises by what the rule adds for each host, measured from the rendering rather than guessed.
- The tickets skill's breakdown page is not part of this change.

**socrates-review and socrates-review-handover**

- `review/skill/messages.go` renders the rule in the page section of both skills.
- In `PageBar`, the line "Where what a finding costs is what a person sees, show them it rather than describing it" and the line "Draw a diagram only where a workflow is what makes a finding hard to follow, and not otherwise" are replaced by one line pointing at the rule, so the bar does not say it twice.
- The paragraph on a before and after drawing for a finding decided by looking is folded into the UI must, which now also asks for a mockup per fix.
- `Ceilings` and `HandoverCeilings` rise by what the rule adds for each host, measured from the rendering.

**Generated files**

- `make skill` rewrites the committed renderings under `.claude/skills` and `.agents/skills`.

## Testing Decisions

- A test in `internal/skill` reads the rule's text and fails where it stops naming any of the four musts, the UI as it is today, the labels shared with the options, the browser check or the limit on a card's words.
- A test in each of `design/skill` and `review/skill` reads every rendering for every host and fails where the rule is missing or appears more than once.
  This follows `review/skill/illustration_test.go` and `design/skill/page_test.go`, which already read the page section of a rendering.
- The same tests fail where a rendering still says "Skip it where the choice is a name", "Draw a diagram only where" or "costs the skill its ceiling".
- `review/skill/illustration_test.go`'s check that showing and drawing are separate bar lines is replaced by the check above, since both now point at the one rule.
- Each guard is mutated once: dropping a must from the rule, and rendering the rule twice into one skill, each fail the suite before the change lands.
- The ceilings hold through the existing `TestASkillOverItsCeilingFailsTheSuite` in each package.
- What an agent draws is the agent's to perform, so the suite asserts the rule as a statement in the rendered skill and simulates no agent.
- Two live runs are recorded once the change is built, with screenshots of the served page in the pull request: a design round holding a UI question and a workflow question, and a review of a change that alters a screen.

## Out of Scope

- The spec and ticket files `socrates-design` and `socrates-tickets` write into a repository, including Mermaid in Markdown.
- The tickets skill's breakdown page.
- Any change to agora: the page already draws everything the rule asks for.
- A mechanical check that a card about a UI carries an illustration, because nothing but the agent can tell what a question is about.
- Embedding a diagram engine in the bundle, which agora's invariants rule out.
