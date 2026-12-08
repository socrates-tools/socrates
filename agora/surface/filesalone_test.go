package surface_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/google/go-cmp/cmp"
)

func trayOfDecision(identifier string) string {
	return `.decision[data-decision="` + identifier + `"] .tray`
}

func (r *reader) pickingFiles() *picker {
	r.t.Helper()

	chosen := &picker{}
	opened := chromedp.Events(r.Context, page.FileChooserOpened)
	go func() {
		for held, err := range opened {
			if err != nil {
				return
			}
			_ = chromedp.Do(r.Context, sending(dom.SetFileInputFiles, dom.SetFileInputFilesParams{Files: chosen.offered(), BackendNodeID: held.BackendNodeID}))
		}
	}()
	r.do(sending(page.SetInterceptFileChooserDialog, page.SetInterceptFileChooserDialogParams{Enabled: true}))
	return chosen
}

func (r *reader) attachByTheButton(chosen *picker, tray string, paths ...string) {
	r.t.Helper()

	var before int
	r.Evaluate(`document.querySelector(`+jsonOf(r.t, tray)+`).files.length`, &before)
	chosen.offer(paths...)
	x, y := r.pointAt(tray, `tray.attachAt`)
	r.ClickAt(x, y)
	r.WaitFor(fmt.Sprintf(`document.querySelector(%s).files.length === %d`, jsonOf(r.t, tray), before+len(paths)))
}

func aPictureAndATraceOnDisk(t *testing.T) (string, string) {
	t.Helper()

	folder := t.TempDir()
	picture := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for x := range 4 {
		for y := range 4 {
			picture.Set(x, y, color.RGBA{R: 200, G: 40, B: 40, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, picture); err != nil {
		t.Fatal(err)
	}
	pictureAt := filepath.Join(folder, somePicture)
	traceAt := filepath.Join(folder, someTrace)
	if err := os.WriteFile(pictureAt, encoded.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(traceAt, []byte(traceWords), 0o600); err != nil {
		t.Fatal(err)
	}
	return pictureAt, traceAt
}

const confirmationIsOpen = `document.querySelector('ui-dialog.confirmation').isOpen === true`

const whatTheIndexSaysOfFirstDecision = `({
  count: document.querySelector('.answered-count').textContent,
  ticked: document.querySelector('.entry-link[data-decision="c-1"] .answered').dataset.answered,
  card: document.querySelector('.decision[data-decision="c-1"] .attribution .answered').dataset.answered,
})`

type theIndexSays struct {
	Count  string `json:"count"`
	Ticked string `json:"ticked"`
	Card   string `json:"card"`
}

const (
	trayEmptyKey     = "empty"
	trayHoldingKey   = "holding-an-image-and-a-text-file"
	trayFullKey      = "full"
	trayRefusingKey  = "refusing"
	trayDisabledKey  = "disabled"
	trayCeiling      = 10
	somePicture      = "before.png"
	someTrace        = "trace.txt"
	traceWords       = "a trace somebody captured\n"
	aFileNamedByType = `new File(['x'], 'n.png', { type: 'image/png' })`
)

const whatTheConfirmationIsHeaded = `document.querySelector('.confirmation-heading').textContent`

const whatTheConfirmationNames = `Array.from(document.querySelectorAll('.confirmation-decision')).map((held) => held.dataset.decision)`

const composerTray = ".composer .tray"

const whatTheSummaryNames = `Array.from(document.querySelectorAll('.panel .summary-row')).map((row) => ({
  said: row.querySelector('.summary-said').textContent.trim(),
  files: Array.from(row.querySelectorAll('.summary-file')).map((file) => file.textContent.trim()),
}))`

type summaryNaming struct {
	Said  string   `json:"said"`
	Files []string `json:"files"`
}

type picker struct {
	mu    sync.Mutex
	paths []string
}

func (p *picker) offered() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.paths
}

func (p *picker) offer(paths ...string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.paths = paths
}

func (r *reader) pointAt(selector, expression string) (float64, float64) {
	r.t.Helper()

	var point struct{ X, Y float64 }
	r.Evaluate(`(() => {
  const tray = document.querySelector(`+jsonOf(r.t, selector)+`);
  tray.scrollIntoView({ block: 'center' });
  const at = `+expression+`;
  return { X: at.x, Y: at.y };
})()`, &point)
	return point.X, point.Y
}

func TestAFileAloneOnADecisionIsTickedInTheIndexCountedAndSentWithoutAConfirmation(t *testing.T) {
	// scenario: A decision holding only a file is ticked in the index and counted, and a press raises no confirmation naming it
	t.Parallel()
	_, browser := read(t, twoDecisionDocument)
	pictureAt, _ := aPictureAndATraceOnDisk(t)
	chosen := browser.pickingFiles()

	var before theIndexSays
	browser.Evaluate(whatTheIndexSaysOfFirstDecision, &before)
	if before.Ticked != "no" || before.Count != "1" {
		t.Fatalf("a decision nobody answered is ticked %q among %q answered", before.Ticked, before.Count)
	}

	browser.attachByTheButton(chosen, trayOfDecision("c-1"), pictureAt)

	var after theIndexSays
	browser.Evaluate(whatTheIndexSaysOfFirstDecision, &after)
	if diff := cmp.Diff(theIndexSays{Count: "2", Ticked: "yes", Card: "yes"}, after); diff != "" {
		t.Errorf("a decision holding only a file is not ticked and counted (-want +got):\n%s", diff)
	}

	browser.Click(".send")
	browser.WaitFor(`!document.querySelector('.receipt').hidden`)

	var opened bool
	browser.Evaluate(confirmationIsOpen, &opened)
	if opened {
		t.Error("a press with a file alone on one decision and an answer on the other raised a confirmation")
	}
}

func TestAPressWithAFileAloneOnOneDecisionAndAnotherLeftBlankNamesOnlyTheBlankOneAndPollsTheFileWithNoWords(t *testing.T) {
	// scenario: The confirmation names the blank decision and never the one holding only a file, and poll prints that decision with its attachment and no words
	t.Parallel()
	held, browser := read(t, twoDecisionDocument)
	pictureAt, _ := aPictureAndATraceOnDisk(t)
	chosen := browser.pickingFiles()

	browser.Evaluate(chose("c-2", 2), nil)
	browser.attachByTheButton(chosen, trayOfDecision("c-1"), pictureAt)
	browser.Click(".send")
	browser.WaitFor(confirmationIsOpen)

	var named []string
	browser.Evaluate(whatTheConfirmationNames, &named)
	if diff := cmp.Diff([]string{"c-2"}, named); diff != "" {
		t.Errorf("the confirmation names other decisions than the blank one (-want +got):\n%s", diff)
	}
	var heading string
	browser.Evaluate(whatTheConfirmationIsHeaded, &heading)
	if !strings.Contains(heading, "1 of 2") {
		t.Errorf("the confirmation is headed %q, and it counts the decision holding a file as blank", heading)
	}

	browser.Click(".send-anyway")
	browser.WaitFor(`!document.querySelector('.receipt').hidden`)

	answered := held.polledAnswer()
	if len(answered.Decisions) != 1 || answered.Decisions[0].ID != "c-1" {
		t.Fatalf("poll printed %+v, want only the decision holding the file", answered.Decisions)
	}
	decided := answered.Decisions[0]
	if decided.Words != "" || len(decided.Chosen) != 0 {
		t.Errorf("poll printed words %q and chosen %v for a decision holding only a file", decided.Words, decided.Chosen)
	}
	if len(decided.Attachments) != 1 || decided.Attachments[0].Name != somePicture {
		t.Errorf("poll printed the attachments %+v, want the picture alone", decided.Attachments)
	}
}

func TestTheSummaryNamesEachAttachedFileUnderItsDecisionAndUnderTheMessageBeforeAPress(t *testing.T) {
	// scenario: The summary names each attached file under its decision and under the message before a press
	t.Parallel()
	held := aSurface(t)
	browser := openingSized(t, held.serve(twoDecisionDocument), aWindowWideEnoughForThePanel, aShortWindow)
	pictureAt, traceAt := aPictureAndATraceOnDisk(t)
	chosen := browser.pickingFiles()

	browser.attachByTheButton(chosen, trayOfDecision("c-1"), pictureAt)
	browser.attachByTheButton(chosen, composerTray, traceAt)

	var rows []summaryNaming
	browser.Evaluate(whatTheSummaryNames, &rows)
	if len(rows) != 3 {
		t.Fatalf("the summary holds %d rows for two decisions and a message holding a file: %+v", len(rows), rows)
	}
	if diff := cmp.Diff([]string{somePicture}, rows[0].Files); diff != "" {
		t.Errorf("the summary names other files under the first decision (-want +got):\n%s", diff)
	}
	if len(rows[1].Files) != 0 {
		t.Errorf("the summary names %v under a decision that holds none", rows[1].Files)
	}
	if diff := cmp.Diff([]string{someTrace}, rows[2].Files); diff != "" {
		t.Errorf("the summary names other files under the message (-want +got):\n%s", diff)
	}
	if strings.HasSuffix(rows[0].Said, ": nothing") {
		t.Errorf("the summary says %q of a decision holding a file", rows[0].Said)
	}

	browser.Evaluate(`document.querySelector(`+jsonOf(t, trayOfDecision("c-1"))+`).clear()`, nil)
	var emptied []summaryNaming
	browser.Evaluate(whatTheSummaryNames, &emptied)
	if len(emptied) != 3 || len(emptied[0].Files) != 0 || !strings.HasSuffix(emptied[0].Said, ": nothing") {
		t.Errorf("the summary still names a file removed from its decision: %+v", emptied)
	}
}

func TestTheReceiptNamesEachFileThatWentUnderItsDecisionAndUnderTheMessage(t *testing.T) {
	// scenario: The receipt names each file that went, under its decision and under the message
	t.Parallel()
	_, browser := read(t, twoDecisionDocument)
	pictureAt, traceAt := aPictureAndATraceOnDisk(t)
	chosen := browser.pickingFiles()

	browser.attachByTheButton(chosen, trayOfDecision("c-1"), pictureAt)
	browser.attachByTheButton(chosen, composerTray, traceAt)
	browser.Click(".send")
	browser.WaitFor(`!document.querySelector('.receipt').hidden`)

	var named struct {
		Decision []string `json:"decision"`
		Message  []string `json:"message"`
	}
	browser.Evaluate(`({
  decision: Array.from(document.querySelectorAll('.receipt-decisions .receipt-file')).map((file) => file.textContent.trim()),
  message: Array.from(document.querySelectorAll('.receipt-message-files .receipt-file')).map((file) => file.textContent.trim()),
})`, &named)
	if diff := cmp.Diff([]string{somePicture}, named.Decision); diff != "" {
		t.Errorf("the receipt names other files under the decisions (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{someTrace}, named.Message); diff != "" {
		t.Errorf("the receipt names other files under the message (-want +got):\n%s", diff)
	}
}
