package e2e_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/google/go-cmp/cmp"
	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/exit"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

const composerTray = ".composer .tray"

func trayOfDecision(identifier string) string {
	return `.decision[data-decision="` + identifier + `"] .tray`
}

type picker struct {
	mu    sync.Mutex
	paths []string
}

func (p *picker) offer(paths ...string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.paths = paths
}

func (p *picker) offered() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.paths
}

func (r *reader) pickingFiles() *picker {
	r.t.Helper()

	chosen := &picker{}
	opened := chromedp.Events(r.context, page.FileChooserOpened)
	go func() {
		for held, err := range opened {
			if err != nil {
				return
			}
			_ = chromedp.Do(r.context, sending(dom.SetFileInputFiles, dom.SetFileInputFilesParams{Files: chosen.offered(), BackendNodeID: held.BackendNodeID}))
		}
	}()
	r.do(sending(page.SetInterceptFileChooserDialog, page.SetInterceptFileChooserDialogParams{Enabled: true}))
	return chosen
}

func (r *reader) attachByTheButton(chosen *picker, tray string, paths ...string) {
	r.t.Helper()

	var before int
	r.evaluate(`document.querySelector(`+jsonOf(r.t, tray)+`).files.length`, &before)
	chosen.offer(paths...)
	x, y := r.pointAt(tray, `tray.attachAt`)
	r.clickAt(x, y)
	r.waitFor(fmt.Sprintf(`document.querySelector(%s).files.length === %d`, jsonOf(r.t, tray), before+len(paths)))
}

func (s *surfaced) polledAnswer() surface.Answered {
	s.t.Helper()

	printed, failures, code := s.poll()
	if code != exit.NothingAsked {
		s.t.Fatalf("agora poll exited %d: %s", code, failures)
	}
	var answered surface.Answered
	if err := json.Unmarshal([]byte(printed), &answered); err != nil {
		s.t.Fatalf("reading what agora poll printed: %v\n%s", err, printed)
	}
	return answered
}

func TestAFileAttachedByTheButtonToADecisionAndOneToTheMessageComeBackFromPollWithAbsolutePathsHoldingTheirBytes(t *testing.T) {
	// scenario: A file attached to a decision and one to the message, sent with a press, appear in what poll prints with absolute paths whose bytes match
	t.Parallel()
	held, browser := read(t, twoDecisionDocument)
	pictureAt, traceAt := aPictureAndATraceOnDisk(t)
	chosen := browser.pickingFiles()

	browser.evaluate(chose("c-1", 0), nil)
	browser.attachByTheButton(chosen, trayOfDecision("c-1"), pictureAt)
	browser.attachByTheButton(chosen, composerTray, traceAt)
	browser.click(".send")
	browser.waitFor(`!document.querySelector('.receipt').hidden`)

	answered := held.polledAnswer()

	var decided []surface.Attachment
	for _, decision := range answered.Decisions {
		if decision.ID == "c-1" {
			decided = decision.Attachments
		}
	}
	pictureBytes, err := os.ReadFile(pictureAt)
	if err != nil {
		t.Fatal(err)
	}
	traceBytes, err := os.ReadFile(traceAt)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []struct {
		got   []surface.Attachment
		name  string
		kind  string
		bytes []byte
	}{
		{decided, somePicture, "image/png", pictureBytes},
		{answered.Attachments, someTrace, "text/plain", traceBytes},
	} {
		if len(expected.got) != 1 {
			t.Fatalf("poll printed %d attachments for %s, want one: %+v", len(expected.got), expected.name, answered)
		}
		attachment := expected.got[0]
		if attachment.Name != expected.name || attachment.Type != expected.kind || attachment.Bytes != int64(len(expected.bytes)) {
			t.Errorf("poll printed the attachment %+v, want %s of type %s and %d bytes", attachment, expected.name, expected.kind, len(expected.bytes))
		}
		if !filepath.IsAbs(attachment.Path) {
			t.Errorf("poll printed the path %q for %s, and it is not absolute", attachment.Path, expected.name)
		}
		onDisk, err := os.ReadFile(attachment.Path)
		if err != nil {
			t.Fatalf("reading %s at the path poll printed: %v", expected.name, err)
		}
		if diff := cmp.Diff(string(expected.bytes), string(onDisk)); diff != "" {
			t.Errorf("the bytes at %s are not what was attached (-attached +stored):\n%s", attachment.Path, diff)
		}
	}

	if got := browser.violations(); len(got) != 0 {
		t.Errorf("attaching and sending drew against the page's policy: %v", got)
	}

	printedAgain, failures, code := held.poll("--last")
	if code != exit.NothingAsked {
		t.Fatalf("agora poll --last exited %d: %s", code, failures)
	}
	var again surface.Answered
	if err := json.Unmarshal([]byte(printedAgain), &again); err != nil {
		t.Fatalf("reading what agora poll --last printed: %v", err)
	}
	if diff := cmp.Diff(answered, again); diff != "" {
		t.Errorf("poll --last printed other paths than the poll that collected them (-collected +last):\n%s", diff)
	}
}

const (
	somePicture = "before.png"
	someTrace   = "trace.txt"
	traceWords  = "a trace somebody captured\n"
)

func (r *reader) pointAt(selector, expression string) (float64, float64) {
	r.t.Helper()

	var point struct{ X, Y float64 }
	r.evaluate(`(() => {
  const tray = document.querySelector(`+jsonOf(r.t, selector)+`);
  tray.scrollIntoView({ block: 'center' });
  const at = `+expression+`;
  return { X: at.x, Y: at.y };
})()`, &point)
	return point.X, point.Y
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
