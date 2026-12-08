package command_test

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/dispatcher"
	"github.com/socrates-tools/socrates/internal/exit"
	"github.com/socrates-tools/socrates/internal/state"
	"github.com/socrates-tools/socrates/internal/testing/inprocess"
	"github.com/socrates-tools/socrates/internal/version"
)

const aPortTheOperatingSystemChooses = "127.0.0.1:0"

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
    {"id": "c-1", "name": "the read is unlocked", "severity": "warning", "audience": "the author patches", "location": "internal/cache/read.go:41"}
  ]
}`

const nothingAtAllDocument = `{"title": "nothing to settle"}`

const oneDecisionReply = `{
  "title": "one thing left",
  "preamble": "the earlier answers were taken",
  "decisions": [
    {
      "id": "c-3",
      "question": "is the lock the right shape",
      "meaning": "one mutex for the whole map",
      "mode": "single-choice",
      "options": [
        {"label": "yes", "meaning": "good enough", "command": "agree c-3"},
        {"label": "shard it", "meaning": "contention matters", "command": "patch c-3"}
      ]
    }
  ]
}`

const twoOpenDesignQuestionsDocument = `{
  "title": "two questions still open",
  "preamble": "what follows is what was seen",
  "decisions": [
    {
      "id": "q-1",
      "question": "which shape should the component take",
      "mode": "single-choice",
      "options": [{"label": "as a prop"}, {"label": "as children"}]
    },
    {
      "id": "q-2",
      "question": "who owns the state",
      "mode": "single-choice",
      "options": [{"label": "the parent"}, {"label": "the component"}]
    }
  ]
}`

const twoRecommendedDocument = `{
  "title": "one thing to settle",
  "decisions": [
    {
      "id": "c-1",
      "question": "should the cache be read before the lock is taken",
      "mode": "single-choice",
      "options": [
        {"label": "take the lock first", "command": "patch c-1", "recommended": true},
        {"label": "leave it", "command": "agree c-1", "recommended": true}
      ]
    }
  ]
}`

const recapPreambleDocument = `{
  "title": "Auto sign-in from the background program (second pass)",
  "preamble": "Question 1: the record lives in the API repository, under its ticket. Question 2: the team that owns the API builds the change and hands it over. Question 3: any trusted app may get a token, and every one issued is logged without the token itself.",
  "decisions": [
    {
      "id": "q8",
      "question": "which address does the background program call",
      "mode": "single-choice",
      "options": [{"label": "the one each environment answers at"}, {"label": "one address for all of them"}]
    }
  ]
}`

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

type place struct {
	t      *testing.T
	home   string
	folder string
}

func here(t *testing.T) *place {
	t.Helper()

	outside := inprocess.Outside(t)
	return &place{t: t, home: outside.Root, folder: outside.Folder}
}

func (p *place) run(arguments ...string) inprocess.Result {
	p.t.Helper()
	return p.reading("", arguments...)
}

func (p *place) reading(input string, arguments ...string) inprocess.Result {
	p.t.Helper()
	return inprocess.Reading(p.t, dispatcher.NewRootCommand, input, append([]string{"agora"}, arguments...)...)
}

func (p *place) serving(input string, arguments ...string) inprocess.Result {
	p.t.Helper()
	return p.reading(input, append([]string{"serve", "--document", "-"}, arguments...)...)
}

func (p *place) surfaceHome() string {
	return state.Agora.HomeUnder(p.home)
}

func (p *place) configuration() string {
	return filepath.Join(p.surfaceHome(), state.ConfigurationFile)
}

func (p *place) writeConfiguration(content string) {
	p.t.Helper()

	if err := os.MkdirAll(filepath.Dir(p.configuration()), 0o700); err != nil {
		p.t.Fatalf("making the directory agora's configuration file is read from: %v", err)
	}
	if err := os.WriteFile(p.configuration(), []byte(content), 0o600); err != nil {
		p.t.Fatalf("writing what an operator stated: %v", err)
	}
}

func (p *place) configure(stated string) {
	p.t.Helper()

	block := "surface:\n"
	for _, line := range strings.Split(strings.TrimRight(stated, "\n"), "\n") {
		block += "  " + line + "\n"
	}
	p.writeConfiguration(block)
}

func (p *place) recordPath() string {
	return filepath.Join(p.surfaceHome(), "surface.json")
}

func (p *place) writeRecord(open surface.Record) {
	p.t.Helper()

	written, err := json.Marshal(open)
	if err != nil {
		p.t.Fatalf("writing what the surface wrote about itself: %v", err)
	}
	if err := os.MkdirAll(p.surfaceHome(), 0o700); err != nil {
		p.t.Fatalf("making the surface's directory: %v", err)
	}
	if err := os.WriteFile(p.recordPath(), written, 0o600); err != nil {
		p.t.Fatalf("writing what the surface wrote about itself: %v", err)
	}
}

func (p *place) record() surface.Record {
	p.t.Helper()

	held, err := os.ReadFile(p.recordPath())
	if err != nil {
		p.t.Fatalf("reading what the surface wrote about itself: %v", err)
	}
	var open surface.Record
	if err := json.Unmarshal(held, &open); err != nil {
		p.t.Fatalf("reading back what the surface wrote about itself: %v", err)
	}
	return open
}

func (p *place) startedNoSurface(named string) {
	p.t.Helper()

	if _, err := os.Stat(p.recordPath()); err == nil {
		p.t.Errorf("refusing %s left a surface behind, and it starts no server", named)
	}
}

type standing struct {
	*place
	server *surface.Server
	opened string
}

func (p *place) stands() *standing {
	p.t.Helper()

	server, err := surface.Serve(aPortTheOperatingSystemChooses, surface.IdlePeriod)
	if err != nil {
		p.t.Fatalf("standing a surface in for the one serve would start: %v", err)
	}
	p.t.Cleanup(server.Stop)
	p.writeRecord(surface.Record{Address: server.Address(), Token: server.Control(), Process: os.Getpid()})
	return &standing{place: p, server: server}
}

func (s *standing) serve(document string) string {
	s.t.Helper()
	return s.serveWith(document)
}

func (s *standing) serveWith(document string, arguments ...string) string {
	s.t.Helper()

	result := s.serving(document, append([]string{"--address", aPortTheOperatingSystemChooses}, arguments...)...)
	if result.Code != exit.NothingAsked {
		s.t.Fatalf("agora serve exited %d: %s", result.Code, result.Failures)
	}
	address := strings.TrimSpace(result.Out)
	s.opened = theSessionIn(s.t, address)
	return address
}

func (s *standing) serveOnto(session, document string) string {
	s.t.Helper()

	result := s.serving(document, "--address", aPortTheOperatingSystemChooses, "--session", session)
	if result.Code != exit.NothingAsked {
		s.t.Fatalf("agora serve --session exited %d: %s", result.Code, result.Failures)
	}
	return strings.TrimSpace(result.Out)
}

func theSessionIn(t *testing.T, address string) string {
	t.Helper()

	_, session, found := strings.Cut(address, surface.SessionPrefix)
	if !found || session == "" {
		t.Fatalf("agora serve printed %q, and the address it prints holds the session the page belongs to", address)
	}
	return session
}

func (s *standing) answer(sent surface.Sent) {
	s.t.Helper()
	s.answerOn(s.opened, sent)
}

func (s *standing) answerOn(session string, sent surface.Sent) {
	s.t.Helper()

	exchange, held := s.server.Exchange(session)
	if !held {
		s.t.Fatalf("the surface holds no session %q", session)
	}
	if _, err := exchange.Receive(sent, surface.Uploads{}); err != nil {
		s.t.Fatalf("sending an answer was refused: %v", err)
	}
}

func (s *standing) awaiting(within time.Duration) (surface.Answered, bool) {
	s.t.Helper()

	read, arrived, err := surface.Reach(s.record()).Await(context.Background(), s.opened, within)
	if err != nil {
		s.t.Fatalf("waiting for what was answered: %v", err)
	}
	return read, arrived
}

func (s *standing) poll(arguments ...string) inprocess.Result {
	s.t.Helper()
	return s.run(append([]string{"poll", "--session", s.opened}, arguments...)...)
}

func (s *standing) end(session string) {
	s.t.Helper()

	if result := s.run("end", "--session", session); result.Code != exit.NothingAsked {
		s.t.Fatalf("agora end exited %d: %s", result.Code, result.Failures)
	}
}

func fetched(t *testing.T, address string) (int, string) {
	t.Helper()

	answered, err := http.Get(address)
	if err != nil {
		t.Fatalf("reaching %s: %v", address, err)
	}
	defer func() { _ = answered.Body.Close() }()

	said, err := io.ReadAll(answered.Body)
	if err != nil {
		t.Fatalf("reading what %s said: %v", address, err)
	}
	return answered.StatusCode, string(said)
}

func thePageAt(reached, session string) string {
	return strings.TrimSuffix(reached, "/") + surface.SessionPrefix + session
}

type standIn struct {
	server *httptest.Server
	mu     sync.Mutex
	paths  []string
}

func thisBuild(t *testing.T) surface.Identity {
	t.Helper()

	root, err := state.Root()
	if err != nil {
		t.Fatalf("reading the root: %v", err)
	}
	built := version.Linked(surface.IdentityTool)
	return surface.Identity{Tool: surface.IdentityTool, Root: root, Version: built.Version, Commit: built.Commit, Uncommitted: built.Uncommitted}
}

func standingIn(t *testing.T, identity surface.Identity, otherwise http.HandlerFunc) *standIn {
	t.Helper()

	stood := &standIn{}
	stood.server = httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == surface.IdentityRoute {
			writer.Header().Set("content-type", "application/json")
			_ = json.NewEncoder(writer).Encode(identity)
			return
		}
		stood.mu.Lock()
		stood.paths = append(stood.paths, request.Method+" "+request.URL.Path)
		stood.mu.Unlock()
		otherwise(writer, request)
	}))
	t.Cleanup(stood.server.Close)
	return stood
}

func (s *standIn) address() string {
	return strings.TrimPrefix(s.server.URL, "http://")
}

func (s *standIn) asked() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.paths...)
}

func anotherRoot(identity surface.Identity) surface.Identity {
	identity.Root = filepath.Join(os.TempDir(), "another-root")
	return identity
}

func (p *place) anotherRootHolds() *standIn {
	p.t.Helper()
	return standingIn(p.t, anotherRoot(thisBuild(p.t)), http.NotFound)
}

func (p *place) olderBuildInFrontOf(server *surface.Server) *standIn {
	p.t.Helper()

	upstream, err := url.Parse("http://" + server.Address())
	if err != nil {
		p.t.Fatalf("addressing the surface the older build stands in front of: %v", err)
	}
	forwarding := &httputil.ReverseProxy{
		FlushInterval: -1,
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(upstream)
			request.Out.Host = server.Address()
		},
	}

	older := thisBuild(p.t)
	older.Commit = olderCommit
	stood := standingIn(p.t, older, forwarding.ServeHTTP)
	p.writeRecord(surface.Record{Address: stood.address(), Token: server.Control(), Process: os.Getpid()})
	return stood
}

const olderCommit = "0000000"

func aHeldAddress(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", aPortTheOperatingSystemChooses)
	if err != nil {
		t.Fatalf("holding a loopback address: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			_ = connection.Close()
		}
	}()
	return listener.Addr().String()
}
