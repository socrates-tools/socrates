package e2e_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/exit"
	"github.com/socrates-tools/socrates/internal/state"
	"github.com/socrates-tools/socrates/internal/testing/gitrepo"
	"github.com/socrates-tools/socrates/internal/testing/source"
)

const oneDecisionDocument = `{
  "title": "one thing to settle",
  "preamble": "what follows is what was seen",
  "decisions": [
    {
      "id": "c-1",
      "question": "should the cache be read before the lock is taken",
      "meaning": "two callers arriving together read the same stale entry",
      "mode": "single-choice",
      "options": [
        {"label": "take the lock first", "meaning": "correctness first", "command": "patch c-1"},
        {"label": "leave it", "meaning": "acceptable here", "command": "agree c-1"}
      ]
    }
  ]
}`

const nothingToDecideDocument = `{
  "title": "nothing to settle",
  "preamble": "what follows is what was seen",
  "source": [
    {"id": "c-1", "name": "the read is unlocked", "severity": "warning", "audience": "the author patches", "location": "internal/cache/read.go:41"},
    {"id": "c-2", "name": "the write counts twice", "severity": "info", "audience": "the author patches", "location": "internal/cache/write.go:12"}
  ]
}`

type surfaced struct {
	t           *testing.T
	environment gitrepo.Environment
	binary      string
	home        string
	where       string
	bind        string
	opened      string
	also        []string
}

func standing(t *testing.T) *surfaced {
	t.Helper()

	return servingSurface(t)
}

func servingSurface(t *testing.T) *surfaced {
	t.Helper()
	return servingSurfaceBuiltWith(t)
}

func servingSurfaceBuiltWith(t *testing.T, tags ...string) *surfaced {
	t.Helper()

	binary := source.Shared(t, "./cmd/socrates", tags...)

	home := t.TempDir()
	held := &surfaced{t: t, environment: gitrepo.NewEnvironment(t), binary: binary, home: home, where: t.TempDir(), bind: aPortTheOperatingSystemChooses}
	t.Cleanup(func() { held.run("stop") })
	return held
}

const aPortTheOperatingSystemChooses = "127.0.0.1:0"

func (s *surfaced) surfaceHome() string {
	return state.Agora.HomeUnder(s.home)
}

func (s *surfaced) bindsWhatIsConfigured() {
	lockingTheDefaultPort(s.t)
	s.t.Cleanup(func() { s.run("stop") })
	s.bind = ""
}

func (s *surfaced) run(arguments ...string) (string, string, int) {
	s.t.Helper()
	return s.reading("", arguments...)
}

func (s *surfaced) reading(input string, arguments ...string) (string, string, int) {
	s.t.Helper()

	command := exec.Command(s.binary, append([]string{"agora"}, arguments...)...)
	command.Dir = s.where
	command.Env = s.environment.Of(os.Environ(), state.HomeVariable+"="+s.home)
	command.Env = append(command.Env, source.Toolchain()...)
	command.Env = append(command.Env, s.also...)
	command.Stdin = strings.NewReader(input)

	var printed, failures bytes.Buffer
	command.Stdout = &printed
	command.Stderr = &failures

	code := 0
	if err := command.Run(); err != nil {
		var exited *exec.ExitError
		if !errors.As(err, &exited) {
			s.t.Fatalf("running agora %v: %v", arguments, err)
		}
		code = exited.ExitCode()
	}
	return printed.String(), failures.String(), code
}

func (s *surfaced) serve(document string) string {
	s.t.Helper()

	printed, failures, code := s.reading(document, s.serving()...)
	if code != exit.NothingAsked {
		s.t.Fatalf("agora serve exited %d: %s", code, failures)
	}
	address := strings.TrimSpace(printed)
	s.opened = theSessionIn(s.t, address)
	return address
}

func (s *surfaced) serveAgain(document string) string {
	s.t.Helper()
	return s.serveOnto(s.opened, document)
}

func (s *surfaced) serveOnto(session, document string) string {
	s.t.Helper()

	printed, failures, code := s.reading(document, s.serving("--session", session)...)
	if code != exit.NothingAsked {
		s.t.Fatalf("agora serve --session exited %d: %s", code, failures)
	}
	return strings.TrimSpace(printed)
}

func theSessionIn(t *testing.T, address string) string {
	t.Helper()

	_, session, found := strings.Cut(address, surface.SessionPrefix)
	if !found || session == "" {
		t.Fatalf("agora serve printed %q, and the address it prints holds the session the page belongs to", address)
	}
	return session
}

func (s *surfaced) serving(arguments ...string) []string {
	asked := append([]string{"serve", "--document", "-"}, arguments...)
	if s.bind != "" {
		asked = append(asked, "--address", s.bind)
	}
	return asked
}

func (s *surfaced) record() surface.Record {
	s.t.Helper()

	held, err := os.ReadFile(filepath.Join(s.surfaceHome(), "surface.json"))
	if err != nil {
		s.t.Fatalf("reading what the surface wrote about itself: %v", err)
	}
	var open surface.Record
	if err := json.Unmarshal(held, &open); err != nil {
		s.t.Fatalf("reading back what the surface wrote about itself: %v", err)
	}
	return open
}

func (s *surfaced) poll(arguments ...string) (string, string, int) {
	s.t.Helper()
	return s.run(append([]string{"poll", "--session", s.opened}, arguments...)...)
}

func (s *surfaced) end(session string) {
	s.t.Helper()

	if _, failures, code := s.run("end", "--session", session); code != exit.NothingAsked {
		s.t.Fatalf("agora end exited %d: %s", code, failures)
	}
}

func (s *surfaced) answer(sent surface.Sent) {
	s.t.Helper()
	s.answerOn(s.opened, sent)
}

func (s *surfaced) answerOn(session string, sent surface.Sent) {
	s.t.Helper()

	open := s.record()
	written, err := json.Marshal(sent)
	if err != nil {
		s.t.Fatalf("writing what a person sent: %v", err)
	}
	var form bytes.Buffer
	writer := multipart.NewWriter(&form)
	if err := writer.WriteField("answer", string(written)); err != nil {
		s.t.Fatalf("writing the answer part: %v", err)
	}
	if err := writer.Close(); err != nil {
		s.t.Fatalf("closing what a person sent: %v", err)
	}

	request, err := http.NewRequest(http.MethodPost, "http://"+open.Address+surface.SessionPrefix+session+"/answer", &form)
	if err != nil {
		s.t.Fatalf("addressing the surface: %v", err)
	}
	request.Header.Set(surface.TokenHeader, open.Token)
	request.Header.Set("content-type", writer.FormDataContentType())

	answered, err := http.DefaultClient.Do(request)
	if err != nil {
		s.t.Fatalf("reaching the surface: %v", err)
	}
	defer func() { _ = answered.Body.Close() }()
	if answered.StatusCode != http.StatusNoContent {
		said, _ := io.ReadAll(answered.Body)
		s.t.Fatalf("sending an answer was refused with %d: %s", answered.StatusCode, said)
	}
}

func TestServeReturnsBeforeThePersonHasReadAnything(t *testing.T) {
	t.Parallel()
	held := standing(t)

	started := time.Now()
	address := held.serve(oneDecisionDocument)
	took := time.Since(started)

	if took > 20*time.Second {
		t.Errorf("agora serve took %s to return, and it returns as soon as the page is reachable", took)
	}
	if err := surface.CheckLoopback(originOf(t, address)[len("http://"):]); err != nil {
		t.Fatalf("agora serve printed %q: %v", address, err)
	}

	answered, err := http.Get(address)
	if err != nil {
		t.Fatalf("reaching the address agora serve printed: %v", err)
	}
	defer func() { _ = answered.Body.Close() }()

	if answered.StatusCode != http.StatusOK {
		t.Fatalf("the page at the printed address answered with %d", answered.StatusCode)
	}
	if !opening(t, address).says("should the cache be read before the lock is taken") {
		t.Error("the page at the printed address does not draw the document that was served")
	}
}

func TestADocumentWithNothingToDecideIsServed(t *testing.T) {
	t.Parallel()
	held := standing(t)

	address := held.serve(nothingToDecideDocument)

	answered, err := http.Get(address)
	if err != nil {
		t.Fatalf("reaching the address agora serve printed: %v", err)
	}
	defer func() { _ = answered.Body.Close() }()

	if answered.StatusCode != http.StatusOK {
		t.Fatalf("a document holding no decision was served with %d", answered.StatusCode)
	}
	drawn := openingNothingToAnswer(t, address)
	for _, held := range []string{"nothing to settle", "what follows is what was seen"} {
		if !drawn.says(held) {
			t.Errorf("the page does not draw %q, and it draws what the document holds", held)
		}
	}
}

func TestADocumentWrittenBeforeTheMarkStillServes(t *testing.T) {
	// scenario: A document that marks nothing is unaffected
	t.Parallel()
	held := standing(t)

	address := held.serve(oneDecisionDocument)

	answered, err := http.Get(address)
	if err != nil {
		t.Fatalf("reaching the surface: %v", err)
	}
	defer func() { _ = answered.Body.Close() }()

	if answered.StatusCode != http.StatusOK {
		t.Fatalf("a document that marks nothing was served with %d", answered.StatusCode)
	}

	drawn := opening(t, address)
	var marked bool
	drawn.evaluate(`!!document.querySelector('.option-mark, [data-recommended]')`, &marked)
	if marked {
		t.Error("the page marks an option, and the document marked none")
	}

	var labels []string
	drawn.evaluate(`Array.from(document.querySelectorAll('.decision .option .option-label'), (label) => label.textContent)`, &labels)
	if want := []string{"take the lock first", "leave it"}; !slices.Equal(labels, want) {
		t.Errorf("the options are drawn as %q, and the document listed them as %q", labels, want)
	}
}

func TestTheRepositoryIsUntouched(t *testing.T) {
	t.Parallel()
	held := standing(t)

	repository := gitrepo.Isolated(t)
	held.where = repository.Root
	before := repository.Status()
	beforeTree := workingTree(t, repository.Root)

	_, first, _, second := held.twoPages()
	for _, session := range []string{first, second} {
		held.answerOn(session, surface.Sent{
			Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}, Words: "go on"}},
			Message:   "one more look",
		})

		printed, failures, code := held.run("poll", "--session", session)
		if code != exit.NothingAsked {
			t.Fatalf("agora poll exited %d: %s", code, failures)
		}
		if !strings.Contains(printed, "patch c-1") {
			t.Errorf("what agora poll printed does not carry the command the option carries:\n%s", printed)
		}
		held.end(session)
	}

	if _, failures, code := held.run("stop"); code != exit.NothingAsked {
		t.Fatalf("agora stop exited %d: %s", code, failures)
	}

	if after := repository.Status(); after != before {
		t.Errorf("git status changed while two surfaces were served, answered and ended:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if after := workingTree(t, repository.Root); !equalTrees(beforeTree, after) {
		t.Errorf("the working tree changed while two surfaces were served, answered and ended:\nbefore: %v\nafter: %v", beforeTree, after)
	}
}

func equalTrees(before, after map[string]string) bool {
	if len(before) != len(after) {
		return false
	}
	for path, content := range before {
		if after[path] != content {
			return false
		}
	}
	return true
}

const surfaceCeiling = 32 << 20

func TestTheBinaryWeighsWhatSomebodyHasSeen(t *testing.T) {
	// scenario: A diff renders from a patch
	t.Parallel()
	binary := source.Shared(t, "./cmd/socrates")

	held, err := os.Stat(binary)
	if err != nil {
		t.Fatalf("measuring the binary: %v", err)
	}

	t.Logf("the binary weighs %d bytes", held.Size())
	if held.Size() > surfaceCeiling {
		t.Errorf("the binary weighs %d bytes, and the weight somebody looked at and accepted is %d", held.Size(), surfaceCeiling)
	}
}

func (s *surfaced) awaiting(within time.Duration) (surface.Answered, bool) {
	s.t.Helper()
	return s.awaitingOn(s.opened, within)
}

func (s *surfaced) awaitingOn(session string, within time.Duration) (surface.Answered, bool) {
	s.t.Helper()

	read, arrived, err := surface.Reach(s.record()).Await(context.Background(), session, within)
	if err != nil {
		s.t.Fatalf("waiting on the surface: %v", err)
	}
	return read, arrived
}
