package surface_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	designskill "github.com/socrates-tools/socrates/design/skill"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
)

func evidenceDocument(blocks string) string {
	return `{
  "title": "two shapes for the component",
  "decisions": [
    {
      "id": "q-1",
      "question": "which shape should the component take",
      "mode": "single-choice",
      "options": [{"label": "as a prop", "meaning": "options are data"}, {"label": "as children", "meaning": "options are elements"}],
      "evidence": ` + blocks + `
    }
  ]
}`
}

const twoCaptionedBlocks = `[
  {"caption": "as a prop", "language": "go", "code": "func Select(options []Option) {}\n"},
  {"caption": "as children", "language": "python", "code": "def select(children): pass\n"}
]`

const aBlockOfEachKind = `[
  {"caption": "as a prop", "language": "go", "code": "func Select(options []Option) {}\n"},
  {"language": "python", "code": "def select(children): pass\n"},
  {"caption": "the ticket", "language": "md", "code": "# 2.1: parse\n"},
  {"caption": "the lock", "patch": "--- a/internal/cache/write.go\n+++ b/internal/cache/write.go\n@@ -1,1 +1,1 @@\n-a\n+b\n"},
  {"patch": "--- a/internal/cache/read.go\n+++ b/internal/cache/read.go\n@@ -1,1 +1,1 @@\n-a\n+b\n"}
]`

var cardsTheTicketsSkillShows = regexp.MustCompile(`(?s)\n    (\{"title": .*?\]\}\]\})\n`)

type drawnMarkdownBlock struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

func markdownBlocksDrawn(count int) string {
	return fmt.Sprintf(`Array.from(document.querySelectorAll('.evidence.markdown ui-markdown-block')).filter((block) => block.drawnBlocks.length > 0).length === %d`, count)
}

var evidenceTheDesignSkillShows = regexp.MustCompile(`(?s)\n    \{"evidence": (\[.*?\])\}\n`)

const highlightedBlocks = `Object.fromEntries(Array.from(document.querySelectorAll('.evidence.code ui-code-block')).map((held) => [held.language, held.highlighted]))`

func highlightedCodeBlocks(count int) string {
	return fmt.Sprintf(`Array.from(document.querySelectorAll('.evidence.code ui-code-block')).filter((block) => block.highlighted).length === %d`, count)
}

type painted struct {
	Background string            `json:"background"`
	Ink        string            `json:"ink"`
	Scheme     string            `json:"scheme"`
	Tokens     map[string]string `json:"tokens"`
}

func TestADecisionListingTwoCodeBlocksShowsBothInTheOrderWritten(t *testing.T) {
	t.Parallel()
	_, page := read(t, evidenceDocument(twoCaptionedBlocks))

	var shown []string
	page.Evaluate(`Array.from(document.querySelectorAll('.decision[data-decision="q-1"] .evidence.code ui-code-block')).map((held) => held.statedText().trim())`, &shown)

	want := []string{"func Select(options []Option) {}", "def select(children): pass"}
	if diff := cmp.Diff(want, shown); diff != "" {
		t.Errorf("the card does not show both blocks in the order written (-want +got):\n%s", diff)
	}
}

func TestEachBlockHeadingShowsItsCaptionBesideItsLanguageOrItsFile(t *testing.T) {
	t.Parallel()
	_, page := read(t, evidenceDocument(aBlockOfEachKind))

	var headings []string
	page.Evaluate(blockHeadings, &headings)

	want := []string{
		"as a prop go",
		"python",
		"the ticket md",
		"the lock internal/cache/write.go",
		"internal/cache/read.go",
	}
	if diff := cmp.Diff(want, headings); diff != "" {
		t.Errorf("the headings do not show the caption where there is one with the language or the file beside it, and the language or file alone where there is none (-want +got):\n%s", diff)
	}
}

func TestAnExampleTheTicketsSkillShowsIsServedAndShowsTheTicketsFile(t *testing.T) {
	// scenario: A ticket breakdown served from what socrates-tickets teaches
	t.Parallel()
	shown := cardsTheTicketsSkillShows.FindStringSubmatch(designskill.TicketsDocument(skillkit.ClaudeCode))
	if shown == nil {
		t.Fatal("the tickets skill shows no document for a breakdown")
	}

	_, page := read(t, shown[1])

	page.WaitFor(markdownBlocksDrawn(1))

	var drawn []drawnMarkdownBlock
	page.Evaluate(`document.querySelector('.decision[data-decision="2.1-parse"] .evidence.markdown ui-markdown-block').drawnBlocks`, &drawn)
	if len(drawn) < 2 || drawn[0].Kind != "h1" || !strings.HasPrefix(drawn[0].Text, "2.1:") || drawn[1].Kind != "h2" || drawn[1].Text != "What to build" {
		t.Errorf("the card the tickets skill shows does not draw its ticket's file as headings: %+v", drawn)
	}
}

func TestTheCardTheDesignSkillShowsForTwoShapesIsServedAsTwoCaptionedHighlightedTsxBlocks(t *testing.T) {
	// scenario: A card comparing two shapes served from what socrates-design teaches
	t.Parallel()
	for _, host := range []skillkit.Host{skillkit.ClaudeCode, skillkit.Codex} {
		t.Run(host.Flag, func(t *testing.T) {
			t.Parallel()
			shown := evidenceTheDesignSkillShows.FindStringSubmatch(designskill.Document(host))
			if shown == nil {
				t.Fatal("the design skill shows no evidence for a card comparing two shapes")
			}

			held := aSurface(t)
			page := opening(t, held.serve(evidenceDocument(shown[1])))
			page.WaitFor(highlightedCodeBlocks(2))

			var read map[string]bool
			page.Evaluate(highlightedBlocks, &read)
			if diff := cmp.Diff(map[string]bool{"tsx": true}, read); diff != "" {
				t.Errorf("the blocks the design skill shows are not highlighted as tsx (-want +got):\n%s", diff)
			}

			var captioned []string
			page.Evaluate(`Array.from(document.querySelectorAll('.evidence.code .evidence-caption')).map((held) => held.innerText.trim())`, &captioned)
			if len(captioned) != 2 || captioned[0] == "" || captioned[1] == "" || captioned[0] == captioned[1] {
				t.Errorf("the blocks the design skill shows are not two captioned blocks: %q", captioned)
			}
		})
	}
}

func TestEveryBlockOfEvidencePaintsTheSameBackgroundAsTheCardItSitsOn(t *testing.T) {
	// scenario: A code block and a patch block on one card are painted the same white as the card
	t.Parallel()
	_, page := read(t, evidenceDocument(aBlockOfEachKind))

	var painted struct {
		Card   string   `json:"card"`
		Blocks []string `json:"blocks"`
	}
	page.Evaluate(`({
  card: getComputedStyle(document.querySelector('.decision')).backgroundColor,
  blocks: Array.from(document.querySelectorAll('.evidence:not(.illustrated)')).map((held) => getComputedStyle(held.querySelector('ui-code-block, ui-markdown-block, ui-diff-block')).backgroundColor),
})`, &painted)

	for position, block := range painted.Blocks {
		if block != painted.Card {
			t.Errorf("block %d of the evidence is painted %s on a card painted %s", position+1, block, painted.Card)
		}
	}
}
