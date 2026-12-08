package surface_test

import (
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/agora/document"
)

const designRoundDocument = `{
  "title": "two questions before the spec is written",
  "preamble": "reading the repository already ruled out one option",
  "decisions": [
    {
      "id": "q1",
      "name": "Question 1",
      "question": "what should the loopback server be called in the glossary",
      "meaning": "the term settles what CONTEXT.md writes down",
      "mode": "single-choice",
      "options": [
        {"label": "the surface", "meaning": "matches what agora's own source already calls it", "recommended": true},
        {"label": "the host", "meaning": "a new word for something already named"}
      ]
    },
    {
      "id": "q2",
      "name": "Question 2",
      "question": "should a design session carry a cap the way a code check does",
      "meaning": "a code check caps its passes because it spawns a checker against a frozen snapshot, and a design spawns nothing",
      "mode": "single-choice",
      "options": [
        {"label": "no cap", "meaning": "the frontier decides when the interview stops"},
        {"label": "cap it at two", "meaning": "matches the code check"}
      ]
    }
  ]
}`

const designRoundTwoDocument = `{
  "title": "one question left before the spec is written",
  "preamble": "One question left: what the spec is written against.",
  "settled": [
    {"id": "q1", "name": "Question 1", "question": "what should the loopback server be called in the glossary", "chosen": ["the surface"]},
    {"id": "q2", "name": "Question 2", "question": "should a design session carry a cap the way a code check does", "words": "no cap, because nothing here spawns a process for a cap to protect"}
  ],
  "decisions": [
    {
      "id": "q3",
      "name": "Question 3",
      "question": "should CONTEXT.md gain an entry for the surface today or wait until the spec is written",
      "meaning": "the glossary is maintained as terms settle",
      "mode": "single-choice",
      "options": [
        {"label": "write it now", "meaning": "the term is already settled", "recommended": true},
        {"label": "wait for the spec", "meaning": "batch every glossary change with the write"}
      ]
    }
  ]
}`

func TestASettledAnswerTheSessionParaphrasedIsRefusedAndThePageStaysWhereItWas(t *testing.T) {
	t.Parallel()
	held := aSurface(t)
	address := held.serve(designRoundDocument)
	page := opening(t, address)

	page.Write(inDecision("q2", ".words-field"), inTheirOwnWordsAboutTheCap)
	page.Click(".send")
	page.WaitFor(`!document.querySelector('.receipt').hidden`)

	held.polledAnswer()

	paraphrased, err := document.Read([]byte(strings.Replace(designRoundTwoDocument, inTheirOwnWordsAboutTheCap, "no cap, since a design spawns nothing a cap would protect", 1)))
	if err != nil {
		t.Fatalf("reading the paraphrased revision: %v", err)
	}
	err = held.server.Revise(held.session, paraphrased, nil, "")
	if err == nil {
		t.Fatal("a second revision settling q2 in words the person never wrote was served")
	}
	for _, named := range []string{"q2", "words", inTheirOwnWordsAboutTheCap, "agora poll"} {
		if !strings.Contains(err.Error(), named) {
			t.Errorf("the refusal does not name %q:\n%s", named, err)
		}
	}

	var stillOpen bool
	page.Evaluate(reachedThePage("q2")+` && !document.querySelector('.decision[data-decision="q3"]')`, &stillOpen)
	if !stillOpen {
		t.Error("a refused revision moved the page the person holds")
	}

	held.serveAgain(designRoundTwoDocument)
	page.WaitFor(reachedThePage("q3"))
}
