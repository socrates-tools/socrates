//go:build livesmoke

package fidelity_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/socrates-tools/socrates/agora/document"
	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/state"
	"github.com/socrates-tools/socrates/review/agent"
	"github.com/socrates-tools/socrates/review/fidelity"
	"github.com/socrates-tools/socrates/review/findings"
)

const smokeDeadline = 10 * time.Minute

func TestTheRealCLIStillAcceptsWhatSocratesAsksOfIt(t *testing.T) {
	for _, vendor := range agent.Supported() {
		t.Run(vendor.Name, func(t *testing.T) {
			oneRealReview(t, vendor)
		})
	}
}

func oneRealReview(t *testing.T, vendor agent.Vendor) {
	t.Helper()

	directory := t.TempDir()
	path := filepath.Join(directory, "parse.go")
	if err := os.WriteFile(path, []byte(smokeSubject), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}

	asking, err := agent.New(vendor.Name, agent.Options{Deadline: smokeDeadline})
	if err != nil {
		t.Fatalf("constructing the agent for %s: %v", vendor.Name, err)
	}

	request := fidelity.Request{Name: "live-smoke", Prompt: "Read parse.go in your working directory and report what you find as the schema requires.", Schema: []byte(findings.Schema)}

	var stream bytes.Buffer
	answer, err := asking.Run(context.Background(), agent.Request{
		Role:       agent.Reviewer,
		Prompt:     fidelity.Asked(vendor, request),
		Dir:        directory,
		Scratch:    t.TempDir(),
		Schema:     []byte(findings.Schema),
		Honours:    func(structured json.RawMessage) error { _, err := findings.Parse(structured); return err },
		Transcript: &stream,
	})
	if err != nil {
		t.Fatalf("%s refused what socrates asks of it: %v\n%s", vendor.Name, err, stream.String())
	}

	document, err := findings.Parse(answer.Structured)
	if err != nil {
		t.Fatalf("%s returned a document socrates cannot read: %v\n%s", vendor.Name, err, answer.Structured)
	}
	if vendor.Routing[agent.Reviewer].Model != "" && answer.Model == "" {
		t.Errorf("%s answered and nothing records which model did", vendor.Name)
	}
	if answer.Usage.InputTokens == 0 && answer.Usage.OutputTokens == 0 {
		t.Errorf("%s answered and the stream carried no token counts", vendor.Name)
	}
	t.Logf("%s rated the change %s risk and reported %d findings", vendor.Name, document.RiskLevel, len(document.Findings))

	t.Run("what it answered reaches a page on a free loopback port", func(t *testing.T) {
		t.Setenv(state.HomeVariable, t.TempDir())

		read := whatThePersonReads(document)
		raw, err := json.Marshal(read)
		if err != nil {
			t.Fatalf("writing the document the page is served from: %v", err)
		}

		server, err := surface.Serve("127.0.0.1:0", surface.IdlePeriod)
		if err != nil {
			t.Fatalf("serving on a free loopback port: %v", err)
		}
		defer server.Stop()

		if err := surface.CheckLoopback(server.Address()); err != nil {
			t.Fatalf("the surface bound %q, and it binds a loopback address only: %v", server.Address(), err)
		}

		opened, err := server.Open(read, raw, "")
		if err != nil {
			t.Fatalf("opening a session for what the real reviewer answered: %v", err)
		}

		address := "http://" + server.Address() + surface.SessionPrefix + opened.Session
		answered, err := http.Get(address)
		if err != nil {
			t.Fatalf("reaching %s: %v", address, err)
		}
		defer answered.Body.Close()

		if answered.StatusCode != http.StatusOK {
			t.Fatalf("the page at %s answered with %d", address, answered.StatusCode)
		}

		request, err := http.NewRequest(http.MethodGet, address+surface.DocumentRoute, nil)
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set(surface.TokenHeader, opened.Token)
		payload, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer payload.Body.Close()
		if payload.StatusCode != http.StatusOK {
			t.Fatalf("reading the page's document: %s", payload.Status)
		}
		var served surface.Served
		if err := json.NewDecoder(payload.Body).Decode(&served); err != nil {
			t.Fatalf("decoding the page's document: %v", err)
		}
		if len(served.Document.Decisions) != len(read.Decisions) {
			t.Fatalf("served %d decisions, want %d", len(served.Document.Decisions), len(read.Decisions))
		}
		for i, decision := range read.Decisions {
			if got := served.Document.Decisions[i]; got.ID != decision.ID || got.Question != decision.Question {
				t.Errorf("the page at %s lost decision %s", address, decision.ID)
			}
		}
		t.Logf("what the real reviewer answered was served as %d decisions at %s", len(read.Decisions), address)
	})
}

func whatThePersonReads(reported findings.Document) document.Document {
	read := document.Document{Title: "what a real reviewer answered"}

	for _, finding := range reported.Findings {
		read.Decisions = append(read.Decisions, document.Decision{
			ID:       finding.ID,
			Severity: string(finding.Severity),
			Question: finding.Description,
			Mode:     document.One,
			Options: []document.Option{
				{Label: "take it", Command: "socrates review respond --finding " + finding.ID + " --fixed"},
				{Label: "leave it", Command: "socrates review respond --finding " + finding.ID + " --rejected"},
			},
		})
	}

	if len(read.Decisions) == 0 {
		read.Decisions = append(read.Decisions, document.Decision{
			ID:       "nothing-found",
			Question: "the reviewer found nothing blocking, and there is nothing to settle",
			Mode:     document.One,
			Options:  []document.Option{{Label: "read it and stop", Command: "socrates review status"}},
		})
	}
	return read
}

const smokeSubject = `package parser

func Parse(document string) (int, error) {
	total := 0
	for _, character := range document {
		total += int(character)
	}
	return total, nil
}
`
