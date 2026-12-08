package reviewer_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/socrates-tools/socrates/internal/testing/inprocess"
	"github.com/socrates-tools/socrates/review/agent"
	"github.com/socrates-tools/socrates/review/basefile"
	"github.com/socrates-tools/socrates/review/dialogue"
	"github.com/socrates-tools/socrates/review/presentation"
	"github.com/socrates-tools/socrates/review/prompt"
	"github.com/socrates-tools/socrates/review/reviewer"
	"github.com/socrates-tools/socrates/review/runlog"
	"github.com/socrates-tools/socrates/review/runstore"
	"github.com/socrates-tools/socrates/review/snapshot"
)

const (
	patchableFindings   = `{"findings":[{"id":"f1","severity":"error","file":"internal/added.go","line":3,"description":"Answer returns zero for an empty document, which is the same answer as for a document of length zero.","action":"auto-fix"},{"id":"f2","severity":"warning","file":"internal/added.go","line":3,"description":"The retry loop never backs off.","action":"auto-fix"},{"id":"f3","severity":"info","file":"internal/added.go","line":1,"description":"This package now owns two spellings of one idea.","action":"no-op"}],"risk_level":"medium","risk_rationale":"one changed path answers wrongly without erroring"}`
	nothingFound        = `{"findings":[],"risk_level":"low","risk_rationale":"nothing here needs a person"}`
	answeredWrongly     = "package internal\n\nfunc Answer(document string) int {\n\treturn len(document)\n}\n"
	answeredBetter      = "package internal\n\nfunc Answer(document string) int {\n\tif document == \"\" {\n\t\treturn -1\n\t}\n\treturn len(document)\n}\n"
	aStubbedSupervisor  = "#!/bin/sh\nexit 0\n"
	theChangesFilePath  = "internal/added.go"
	aDayOfRetention     = 24 * time.Hour
	whatTheIntentAsked  = "count the characters of a document"
	theVisionPathOfRepo = "VISION.md"
)

type delivered struct {
	prompt string
}

type scriptedAgent struct {
	scene *scene
}

func (a scriptedAgent) Run(_ context.Context, request agent.Request) (agent.Response, error) {
	a.scene.delivered = append(a.scene.delivered, delivered{prompt: request.Prompt})
	if request.Transcript != nil {
		_, _ = request.Transcript.Write([]byte("{\"type\":\"result\"}\n"))
	}
	if len(a.scene.answers) == 0 {
		return agent.Response{}, errors.New("the scripted reviewer was asked for an answer it was not given")
	}
	answer := a.scene.answers[0]
	a.scene.answers = a.scene.answers[1:]
	if a.scene.afterAnswering != nil {
		a.scene.afterAnswering(request)
	}
	return agent.Response{Structured: json.RawMessage(answer)}, nil
}

type scene struct {
	t              *testing.T
	place          *inprocess.Place
	store          runstore.Store
	binary         string
	answers        []string
	delivered      []delivered
	afterAnswering func(agent.Request)
	ceiling        int64
	intent         string
	notMyChange    bool
	nobodyToAsk    bool
	base           string
	directory      string
	vendor         *agent.Vendor
	process        int
	newAgent       func(runlog.Recorder) agent.Agent
	beginnings     int
}

func newScene(t *testing.T) *scene {
	t.Helper()

	place := inprocess.Here(t)
	binary := filepath.Join(t.TempDir(), "socrates")
	if err := os.WriteFile(binary, []byte(aStubbedSupervisor), 0o755); err != nil {
		t.Fatalf("writing the stub the run's supervisor is started as: %v", err)
	}
	made := &scene{t: t, place: place, store: runstore.New(filepath.Join(place.Root, "runs")), binary: binary, ceiling: basefile.DefaultCeiling}
	t.Cleanup(made.unsealEveryWorktree)
	return made
}

func (s *scene) unsealEveryWorktree() {
	names, err := s.store.Names()
	if err != nil {
		return
	}
	for _, name := range names {
		if run, err := s.store.Load(name); err == nil && run.Worktree != "" {
			_ = snapshot.Unseal(run.Worktree)
		}
	}
}

func (s *scene) changed(content string) *scene {
	s.t.Helper()
	s.place.Repository.Write(theChangesFilePath, content)
	return s
}

func (s *scene) committed(path, content, message string) *scene {
	s.t.Helper()

	s.place.Repository.Write(path, content)
	s.place.Repository.Git("add", path)
	s.place.Repository.Git("commit", "--quiet", "--message", message)
	return s
}

func (s *scene) answering(answers ...string) *scene {
	s.answers = append(s.answers, answers...)
	return s
}

func (s *scene) begin() *runstore.Run {
	s.t.Helper()

	s.beginnings++
	run, err := reviewer.Begin(s.t.Context(), reviewer.Beginning{
		Directory:       s.directoryOrTheRepository(),
		Base:            s.base,
		Intent:          s.intent,
		NotMyChange:     s.notMyChange,
		NobodyToAsk:     s.nobodyToAsk,
		Store:           s.store,
		Binary:          s.binary,
		StartedAt:       time.Now().Add(time.Duration(s.beginnings) * time.Second),
		Retention:       aDayOfRetention,
		GuidanceCeiling: s.ceiling,
	})
	if err != nil {
		s.t.Fatalf("beginning a review: %v", err)
	}
	return run
}

func (s *scene) supervising(name string) error {
	events, err := runlog.Open(filepath.Join(s.store.Path(name), runlog.FileName), 0)
	if err != nil {
		return err
	}
	vendor := agent.TheDefault()
	if s.vendor != nil {
		vendor = *s.vendor
	}
	supervised := reviewer.Supervise(s.t.Context(), reviewer.Supervision{
		Store:    s.store,
		Name:     name,
		Process:  s.processOrThisOne(),
		Ceiling:  prompt.DefaultCeiling,
		Recorder: events,
		Vendor:   vendor,
		NewAgent: func(recorder runlog.Recorder) (agent.Agent, error) { return s.agentFor(recorder), nil },
	})
	return errors.Join(supervised, events.Close())
}

func (s *scene) supervise(name string) *runstore.Run {
	s.t.Helper()

	if err := s.supervising(name); err != nil {
		s.t.Fatalf("supervising the run: %v", err)
	}
	return s.load(name)
}

func (s *scene) load(name string) *runstore.Run {
	s.t.Helper()

	run, err := s.store.Load(name)
	if err != nil {
		s.t.Fatalf("reading the run: %v", err)
	}
	return run
}

func (s *scene) responding(name string, responses ...dialogue.Response) {
	s.t.Helper()

	for _, response := range responses {
		if _, err := reviewer.Respond(s.store, name, response, nil); err != nil {
			s.t.Fatalf("recording %+v: %v", response, err)
		}
	}
}

func (s *scene) continuing(name string) (reviewer.Continued, error) {
	s.t.Helper()
	return reviewer.Continue(s.t.Context(), reviewer.Continuation{Store: s.store, Name: name, Binary: s.binary})
}

func (s *scene) events(name string) []runlog.Event {
	s.t.Helper()

	read, err := runlog.Read(filepath.Join(s.store.Path(name), runlog.FileName))
	if err != nil {
		s.t.Fatalf("reading the run's log: %v", err)
	}
	return read
}

func (s *scene) told(name string) string {
	s.t.Helper()
	return strings.Join(presentation.Lines(s.events(name)), "\n")
}

func (s *scene) kinds(name string) []string {
	s.t.Helper()

	var kinds []string
	for _, event := range s.events(name) {
		kinds = append(kinds, event.Kind)
	}
	return kinds
}

func fixed(finding, note string) dialogue.Response {
	return dialogue.Response{Finding: finding, Resolution: dialogue.Fixed, Reason: note}
}

func rejected(finding, reason string) dialogue.Response {
	return dialogue.Response{Finding: finding, Resolution: dialogue.Rejected, Reason: reason}
}

func (s *scene) directoryOrTheRepository() string {
	if s.directory != "" {
		return s.directory
	}
	return s.place.Repository.Root
}

func (s *scene) processOrThisOne() int {
	if s.process != 0 {
		return s.process
	}
	return os.Getpid()
}

func (s *scene) agentFor(recorder runlog.Recorder) agent.Agent {
	if s.newAgent != nil {
		return s.newAgent(recorder)
	}
	return scriptedAgent{scene: s}
}
