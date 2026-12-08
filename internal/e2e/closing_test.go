package e2e_test

import (
	"strings"
	"testing"
	"time"
)

const somethingLiveOnThePage = `Array.from(document.querySelectorAll('ui-button, ui-field, .choice')).some((held) => !held.disabled)`

const confirmationIsOpen = `document.querySelector('ui-dialog.confirmation').isOpen === true`

func pressPastTheConfirmation(page *reader, press string) {
	page.t.Helper()
	page.click(press)
	page.waitFor(confirmationIsOpen)
	page.click(".send-anyway")
}

func (s *surfaced) ended(t *testing.T, page *reader) {
	t.Helper()

	page.evaluate(chose("c-1", 0), nil)
	page.click(".finish")
	page.waitFor(theSendWentThrough)

	if _, arrived := s.awaiting(5 * time.Second); !arrived {
		t.Fatal("finishing delivered nothing")
	}
}

func rendersClosed(t *testing.T, page *reader, how string) {
	t.Helper()

	var said string
	page.evaluate(`document.querySelector('.state').textContent`, &said)
	if !strings.Contains(strings.ToLower(said), "over") {
		t.Errorf("%s says %q, and the exchange it invites an answer to is over", how, said)
	}

	var accepting bool
	page.evaluate(somethingLiveOnThePage, &accepting)
	if accepting {
		t.Errorf("%s still offers a control that would send an answer", how)
	}

	var showing closedShowing
	page.evaluate(whatAClosedPageShows, &showing)
	if !showing.Notice || showing.Words || showing.Message {
		t.Errorf("%s shows %+v, and it says under the title that the exchange is over and draws no field nothing will read", how, showing)
	}
}

func answersWhatTheCallerAskedAgain(t *testing.T, held *surfaced, page *reader, how string) {
	t.Helper()

	page.evaluate(chose("c-3", 0), nil)
	page.click(".send")

	delivered, arrived := held.awaiting(5 * time.Second)
	if !arrived {
		var said string
		page.evaluate(`document.querySelector('.state').textContent`, &said)
		t.Fatalf("an answer sent from %s was not delivered, and the page says %q", how, said)
	}
	if len(delivered.Decisions) != 1 || delivered.Decisions[0].ID != "c-3" {
		t.Errorf("what %s delivered is %+v", how, delivered.Decisions)
	}

	var said string
	page.evaluate(`document.querySelector('.state').textContent`, &said)
	if strings.Contains(said, "Nothing was sent") {
		t.Errorf("an answer sent from %s was refused: %q", how, said)
	}
}

func TestANewDocumentReopensAnEndedPage(t *testing.T) {
	t.Parallel()
	held, page := read(t, twoDecisionDocument)
	held.ended(t, page)

	held.serveAgain(oneDecisionReply)
	page.waitFor(reachedThePage("c-3"))

	answersWhatTheCallerAskedAgain(t, held, page, "the page the caller asked again on, without it being reloaded")
}

const whatAClosedPageShows = `(() => ({
  notice: document.querySelector('.over-notice').checkVisibility(),
  words: Array.from(document.querySelectorAll('.words-field')).some((held) => held.checkVisibility()),
  message: document.querySelector('.message-field').checkVisibility(),
  composer: document.querySelector('.composer').checkVisibility(),
  receipt: document.querySelector('.receipt').checkVisibility(),
}))()`

type closedShowing struct {
	Notice   bool `json:"notice"`
	Words    bool `json:"words"`
	Message  bool `json:"message"`
	Composer bool `json:"composer"`
	Receipt  bool `json:"receipt"`
}
