package surface_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/socrates-tools/socrates/agora/surface"
)

func (s *standing) sessionFolder() string {
	return filepath.Join(s.surfaceHome(), "sessions", s.session)
}

func foldersBesideAnswers(t *testing.T, session string) []string {
	t.Helper()

	entries, err := os.ReadDir(session)
	if err != nil {
		t.Fatalf("reading the session: %v", err)
	}
	var folders []string
	for _, entry := range entries {
		if entry.IsDir() && entry.Name() != "answers" {
			folders = append(folders, entry.Name())
		}
	}
	return folders
}

const reusingIdentifierReply = `{
  "title": "an unrelated question reusing the identifier",
  "decisions": [
    {
      "id": "c-1",
      "question": "is the timeout long enough for a cold start",
      "mode": "single-choice",
      "options": [
        {"label": "yes", "meaning": "measured under load", "command": "agree c-1"},
        {"label": "raise it", "meaning": "cold starts blow past it", "command": "patch c-1"}
      ]
    }
  ]
}`

const drawnAttachControls = `Array.from(document.querySelectorAll('.tray')).map((tray) => tray.drawnAttach !== null)`

const drawnTrays = `Array.from(document.querySelectorAll('.tray')).map((tray) => tray.getBoundingClientRect().width > 0 && getComputedStyle(tray).display !== 'none')`

func TestAmendingBeforeThePollSendsEveryFileAgainAndTheReplacedAnswersFolderIsGoneFromDisk(t *testing.T) {
	// scenario: Amending before the poll sends every file again, and the replaced answer's folder is gone from disk
	t.Parallel()
	held, browser := read(t, twoDecisionDocument)
	pictureAt, traceAt := aPictureAndATraceOnDisk(t)
	chosen := browser.pickingFiles()

	browser.Evaluate(chose("c-1", 0), nil)
	browser.attachByTheButton(chosen, trayOfDecision("c-1"), pictureAt)
	browser.Click(".send")
	browser.WaitFor(`!document.querySelector('.receipt').hidden`)
	if folders := foldersBesideAnswers(t, held.sessionFolder()); len(folders) != 1 {
		t.Fatalf("the uncollected answer's files are in %v, want one folder beside answers", folders)
	}

	browser.Click(".amend")
	browser.WaitFor(`document.querySelector('.receipt').hidden`)
	browser.attachByTheButton(chosen, composerTray, traceAt)
	browser.Click(".send")
	browser.WaitFor(`!document.querySelector('.receipt').hidden`)

	answered := held.polledAnswer()

	var decided []surface.Attachment
	for _, decision := range answered.Decisions {
		if decision.ID == "c-1" {
			decided = decision.Attachments
		}
	}
	if len(decided) != 1 || decided[0].Name != somePicture || len(answered.Attachments) != 1 || answered.Attachments[0].Name != someTrace {
		t.Errorf("the amended answer carries %+v, want the picture sent again on c-1 and the trace on the message", answered)
	}
	if folders := foldersBesideAnswers(t, held.sessionFolder()); len(folders) != 0 {
		t.Errorf("the replaced answer's folder is still on disk: %v", folders)
	}
	var stored int
	if err := filepath.WalkDir(filepath.Join(held.sessionFolder(), "answers"), func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			stored++
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if stored != 3 {
		t.Errorf("the session keeps %d files for the one collected answer, want answer.json and the two attachments", stored)
	}
}

func TestANewDocumentEmptiesEveryTrayAndLeavesNoUncollectedAnswersFolderOnDisk(t *testing.T) {
	// scenario: A revision empties every tray, and no uncollected answer's folder is left on disk
	t.Parallel()
	held, browser := read(t, twoDecisionDocument)
	pictureAt, traceAt := aPictureAndATraceOnDisk(t)
	chosen := browser.pickingFiles()

	browser.Evaluate(chose("c-1", 0), nil)
	browser.attachByTheButton(chosen, trayOfDecision("c-1"), pictureAt)
	browser.Click(".send")
	browser.WaitFor(`!document.querySelector('.receipt').hidden`)
	browser.Click(".amend")
	browser.WaitFor(`document.querySelector('.receipt').hidden`)
	browser.attachByTheButton(chosen, composerTray, traceAt)
	if folders := foldersBesideAnswers(t, held.sessionFolder()); len(folders) != 1 {
		t.Fatalf("the uncollected answer's files are in %v, want one folder beside answers", folders)
	}

	held.serveAgain(reusingIdentifierReply)
	browser.WaitFor(`document.querySelector('.heading h1').textContent === 'an unrelated question reusing the identifier'`)

	var heldByEachTray []int
	browser.Evaluate(`Array.from(document.querySelectorAll('.tray')).map((tray) => tray.files.length)`, &heldByEachTray)
	if diff := cmp.Diff([]int{0, 0}, heldByEachTray); diff != "" {
		t.Errorf("the trays of the revised page hold files (-want +got):\n%s", diff)
	}
	if folders := foldersBesideAnswers(t, held.sessionFolder()); len(folders) != 0 {
		t.Errorf("an uncollected answer's folder survived a revision: %v", folders)
	}
	if delivered, arrived := held.awaiting(shortWindow); arrived {
		t.Errorf("an answer left uncollected across a revision was delivered: %+v", delivered)
	}
}

func TestAClosedExchangeDrawsNoTray(t *testing.T) {
	// scenario: A closed exchange draws no tray
	t.Parallel()
	held, browser := read(t, twoDecisionDocument)

	var drawnWhileOpen []bool
	browser.Evaluate(drawnTrays, &drawnWhileOpen)
	if diff := cmp.Diff([]bool{true, true, true}, drawnWhileOpen); diff != "" {
		t.Fatalf("an open exchange draws its trays (-want +got):\n%s", diff)
	}
	var attachControlsWhileOpen []bool
	browser.Evaluate(drawnAttachControls, &attachControlsWhileOpen)
	if diff := cmp.Diff([]bool{true, true, true}, attachControlsWhileOpen); diff != "" {
		t.Fatalf("an open exchange draws a plus on each tray (-want +got):\n%s", diff)
	}

	browser.Evaluate(chose("c-1", 0), nil)
	browser.Click(".finish")
	browser.WaitFor(theSendWentThrough)

	var drawnAfterFinishing []bool
	browser.Evaluate(drawnTrays, &drawnAfterFinishing)
	if diff := cmp.Diff([]bool{false, false, false}, drawnAfterFinishing); diff != "" {
		t.Errorf("a page whose exchange was finished draws trays (-want +got):\n%s", diff)
	}

	var attachControlsAfterFinishing []bool
	browser.Evaluate(drawnAttachControls, &attachControlsAfterFinishing)
	if diff := cmp.Diff([]bool{false, false, false}, attachControlsAfterFinishing); diff != "" {
		t.Errorf("a page whose exchange was finished draws a plus (-want +got):\n%s", diff)
	}

	held.end(held.session)
	address := held.record().Address
	reopened := opening(t, "http://"+address+surface.SessionPrefix+held.session)
	var drawnWhenLoadedOver []bool
	reopened.Evaluate(drawnTrays, &drawnWhenLoadedOver)
	if diff := cmp.Diff([]bool{false, false, false}, drawnWhenLoadedOver); diff != "" {
		t.Errorf("a page loaded after its exchange was over draws trays (-want +got):\n%s", diff)
	}
}

func TestASettledAnswerStatingTheCollectedAttachmentNamesIsServedAndTheFoldedBlockNamesThem(t *testing.T) {
	// scenario: A revision settling a collected answer with attached exactly as collected is served, and the folded settled block shows the names
	t.Parallel()
	held, browser := read(t, twoDecisionDocument)
	pictureAt, traceAt := aPictureAndATraceOnDisk(t)
	chosen := browser.pickingFiles()

	browser.Evaluate(chose("c-1", 0), nil)
	browser.attachByTheButton(chosen, trayOfDecision("c-1"), pictureAt, traceAt)
	browser.Click(".send")
	browser.WaitFor(`!document.querySelector('.receipt').hidden`)

	var collected []string
	for _, decision := range held.polledAnswer().Decisions {
		if decision.ID == "c-1" {
			for _, attachment := range decision.Attachments {
				collected = append(collected, attachment.Name)
			}
		}
	}
	if diff := cmp.Diff([]string{somePicture, someTrace}, collected); diff != "" {
		t.Fatalf("the poll named other files than the ones attached (-want +got):\n%s", diff)
	}

	revision, err := json.Marshal(map[string]any{
		"title": "one thing left",
		"settled": []map[string]any{{
			"id":       "c-1",
			"question": "should the cache be read before the lock is taken",
			"chosen":   []string{"take the lock first"},
			"attached": collected,
		}},
		"decisions": []map[string]any{{
			"id":       "c-3",
			"question": "should the write path log",
			"mode":     "single-choice",
			"options":  []map[string]string{{"label": "log", "meaning": "one line"}, {"label": "stay quiet", "meaning": "nothing"}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	held.serveAgain(string(revision))
	browser.WaitFor(`!!document.querySelector('.settled-answer[data-settled="c-1"]')`)

	var block struct {
		Names []string `json:"names"`
		Open  bool     `json:"open"`
	}
	browser.Evaluate(`({
    names: Array.from(document.querySelectorAll('.settled-answer[data-settled="c-1"] .settled-attachment')).map((held) => held.textContent.trim()),
    open: document.querySelector('.settled').open,
  })`, &block)
	if diff := cmp.Diff([]string{somePicture, someTrace}, block.Names); diff != "" {
		t.Errorf("the settled block names other files than the ones collected (-want +got):\n%s", diff)
	}
	if block.Open {
		t.Error("the settled block arrives unfolded while a question is still open")
	}

	browser.Click(".settled-summary")
	var shown bool
	browser.Evaluate(`document.querySelector('.settled-attachment').checkVisibility()`, &shown)
	if !shown {
		t.Error("unfolding the settled block does not show the attachment names")
	}
}
