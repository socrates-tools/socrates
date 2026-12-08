package surface_test

import (
	"strconv"
	"strings"
	"testing"
)

const (
	pageShowsARefusal = `document.querySelector('.state').dataset.tone === 'error'`
	whatThePageSays   = `document.querySelector('.state').textContent`
)

func (r *reader) addFilesOfSize(tray string, size int, names ...string) {
	r.t.Helper()

	r.Evaluate(`(() => {
  const tray = document.querySelector(`+jsonOf(r.t, tray)+`);
  tray.add(`+jsonOfList(r.t, names)+`.map((name) => new File([new Uint8Array(`+strconv.Itoa(size)+`)], name, { type: 'application/octet-stream' })));
})()`, nil)
}

func jsonOfList(t *testing.T, values []string) string {
	t.Helper()
	quoted := make([]string, len(values))
	for at, value := range values {
		quoted[at] = jsonOf(t, value)
	}
	return "[" + strings.Join(quoted, ",") + "]"
}

func TestAFileOverTwentyMebibytesRefusesThePressNamingTheCeilingAndKeepsNothing(t *testing.T) {
	// scenario: A file over 20 MiB refuses the submit, the page names the ceiling and nothing is written
	t.Parallel()
	held, browser := read(t, twoDecisionDocument)

	browser.Evaluate(chose("c-1", 0), nil)
	browser.addFilesOfSize(trayOfDecision("c-1"), 21*mebibyte, "huge.bin")
	browser.Click(".send")
	browser.WaitFor(pageShowsARefusal)

	var said string
	browser.Evaluate(whatThePageSays, &said)
	if !strings.Contains(said, "20 MiB") {
		t.Errorf("the page says %q of a file over the ceiling, and does not name 20 MiB", said)
	}
	var receiptHidden bool
	browser.Evaluate(`document.querySelector('.receipt').hidden`, &receiptHidden)
	if !receiptHidden {
		t.Error("the page drew a receipt for an answer the surface refused")
	}
	if folders := foldersBesideAnswers(t, held.sessionFolder()); len(folders) != 0 {
		t.Errorf("a refused press left the folders %v", folders)
	}
	if delivered, arrived := held.awaiting(shortWindow); arrived {
		t.Errorf("a refused press was delivered: %+v", delivered)
	}

	browser.Evaluate(`document.querySelector(`+jsonOf(t, trayOfDecision("c-1"))+`).clear()`, nil)
	browser.Click(".send")
	browser.WaitFor(`!document.querySelector('.receipt').hidden`)
	answered := held.polledAnswer()
	for _, decision := range answered.Decisions {
		if decision.ID == "c-1" {
			if len(decision.Attachments) != 0 {
				t.Errorf("pressing again without the file delivered %+v", decision.Attachments)
			}
			return
		}
	}
	t.Errorf("pressing again without the file delivered %+v, and no answer to c-1", answered)
}

func TestFilesTotallingOverOneHundredMebibytesRefuseThePressNamingTheCeiling(t *testing.T) {
	// scenario: Files totalling over 100 MiB refuse the submit and the page names the ceiling
	t.Parallel()
	held, browser := read(t, twoDecisionDocument)

	browser.Evaluate(chose("c-1", 0), nil)
	browser.addFilesOfSize(trayOfDecision("c-1"), 19*mebibyte, "a.bin", "b.bin", "c.bin", "d.bin", "e.bin", "f.bin")
	browser.Click(".send")
	browser.WaitFor(pageShowsARefusal)

	var said string
	browser.Evaluate(whatThePageSays, &said)
	if !strings.Contains(said, "100 MiB") {
		t.Errorf("the page says %q of files over the answer's ceiling, and does not name 100 MiB", said)
	}
	if folders := foldersBesideAnswers(t, held.sessionFolder()); len(folders) != 0 {
		t.Errorf("a refused press left the folders %v", folders)
	}
	if delivered, arrived := held.awaiting(shortWindow); arrived {
		t.Errorf("a refused press was delivered: %+v", delivered)
	}
}
