package command_test

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/exit"
	"github.com/socrates-tools/socrates/internal/state"
)

func TestAConfiguredBindThatIsNotLoopbackIsRefusedToo(t *testing.T) {
	place := here(t)
	place.configure("bind: 0.0.0.0:8080\n")

	result := place.serving(oneDecisionDocument)

	if result.Code == exit.NothingAsked {
		t.Fatalf("a configured bind on every interface was served at %q", result.Out)
	}
	if !strings.Contains(result.Failures, "0.0.0.0:8080") {
		t.Errorf("refusing a configured bind that is not loopback does not name it: %s", result.Failures)
	}
	place.startedNoSurface("0.0.0.0:8080")
}

func TestAnAgoraFileThatWillNotParseIsRefusedByName(t *testing.T) {
	place := here(t)
	place.writeConfiguration("surface: [not a mapping\n")

	result := place.serving(oneDecisionDocument)

	if result.Code != exit.Unusable {
		t.Fatalf("agora serve with a file that will not parse exited %d, want %d: %s%s", result.Code, exit.Unusable, result.Out, result.Failures)
	}
	if !strings.Contains(result.Failures, place.configuration()) {
		t.Errorf("the refusal reads %q, without naming the file that will not parse", result.Failures)
	}
	place.startedNoSurface("a file that will not parse")
}

func TestAFieldAgorasFileDoesNotKnowIsRefusedByName(t *testing.T) {
	place := here(t)
	place.configure("proxy: agora.example\n")

	result := place.serving(oneDecisionDocument)

	if result.Code != exit.Unusable {
		t.Fatalf("agora serve with a field it does not know exited %d, want %d: %s", result.Code, exit.Unusable, result.Failures)
	}
	if !strings.Contains(result.Failures, "proxy") {
		t.Errorf("the refusal reads %q, without naming the field", result.Failures)
	}
	place.startedNoSurface("a field agora does not know")
}

func TestWhatAnOperatorStatesAboutTheSurfaceIsReadFromAgorasOwnFile(t *testing.T) {
	held := here(t).stands()
	held.configure("bind: " + held.server.Address() + "\nreached_at: " + reachedAt + "\n")

	printed := held.serve(oneDecisionDocument)

	if open := held.record(); open.Address != held.server.Address() {
		t.Errorf("%s states the bind %q and the surface bound %q", held.configuration(), held.server.Address(), open.Address)
	}
	if want := thePageAt(reachedAt, held.opened); printed != want {
		t.Errorf("agora serve printed %q, and %s states the surface is reached at %q", printed, held.configuration(), reachedAt)
	}
}

func TestASurfaceBlockInReviewsFileIsNotWhatAgoraBinds(t *testing.T) {
	held := here(t).stands()

	anotherTool := state.Implement.HomeUnder(held.home)
	if err := os.MkdirAll(anotherTool, 0o700); err != nil {
		t.Fatalf("making another tool's home: %v", err)
	}
	inAnotherToolsFile := "https://elsewhere.example:9000/"
	if err := os.WriteFile(filepath.Join(anotherTool, state.ConfigurationFile), []byte("surface:\n  reached_at: "+inAnotherToolsFile+"\n"), 0o600); err != nil {
		t.Fatalf("writing a surface block into another tool's file: %v", err)
	}
	held.configure("reached_at: " + reachedAt + "\n")

	printed := held.serve(oneDecisionDocument)

	if strings.Contains(printed, inAnotherToolsFile) {
		t.Errorf("agora serve printed %q, which only another tool's file states, and agora reads %s", printed, held.configuration())
	}
	if want := thePageAt(reachedAt, held.opened); printed != want {
		t.Errorf("agora serve printed %q, and %s states the surface is reached at %q", printed, held.configuration(), reachedAt)
	}
}

func TestTheAddressTheSurfaceIsReachedAtIsNotAHostItAdmits(t *testing.T) {
	held := here(t).stands()
	held.configure("reached_at: " + reachedAt + "\n")

	printed := held.serve(oneDecisionDocument)
	if want := thePageAt(reachedAt, held.opened); printed != want {
		t.Fatalf("agora serve printed %q, and an operator stated the surface is reached at %q", printed, want)
	}

	request, err := http.NewRequest(http.MethodGet, "http://"+held.server.Address()+"/", nil)
	if err != nil {
		t.Fatalf("addressing the surface: %v", err)
	}
	request.Host = "agora.example:8443"

	answered, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("reaching the surface: %v", err)
	}
	defer func() { _ = answered.Body.Close() }()

	if answered.StatusCode != http.StatusMisdirectedRequest {
		t.Errorf("a request naming the address the surface is reached at was answered with %d", answered.StatusCode)
	}
	said, err := io.ReadAll(answered.Body)
	if err != nil {
		t.Fatalf("reading what the surface said: %v", err)
	}
	if strings.Contains(string(said), "one thing to settle") {
		t.Errorf("a request naming the address the surface is reached at reached a handler:\n%s", said)
	}
}

func TestASessionTheSurfaceNeverMintedIsRefusedByTheBinary(t *testing.T) {
	// scenario: A session the surface never minted is refused
	const neverMinted = "fedcba9876543210"

	held := here(t).stands()
	held.serve(oneDecisionDocument)
	before := held.opened

	result := held.serving(oneDecisionDocument, "--address", aPortTheOperatingSystemChooses, "--session", neverMinted)

	if result.Code == exit.NothingAsked {
		t.Fatalf("naming a session the surface does not hold brought one into existence at %q", result.Out)
	}
	if !strings.Contains(result.Failures, neverMinted) {
		t.Errorf("the refusal reads %q, without naming the session", result.Failures)
	}
	if _, err := os.Stat(filepath.Join(held.surfaceHome(), "sessions", neverMinted)); err == nil {
		t.Errorf("a refused session was written under %s", filepath.Join(held.surfaceHome(), "sessions"))
	}
	if held.opened != before {
		t.Errorf("a refused session replaced the one the surface holds")
	}
}

func TestAnAnswerTheSessionCouldNotKeepStaysUncollectedAndTheNextPollCollectsIt(t *testing.T) {
	const inTheirOwnWords = "the disk was full when I said this"

	held := here(t).stands()
	held.serve(oneDecisionDocument)
	held.answer(surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}, Words: inTheirOwnWords}}})

	blocking := filepath.Join(held.surfaceHome(), "sessions", held.opened, "answers")
	if err := os.WriteFile(blocking, []byte("a file where the folder of answers belongs"), 0o600); err != nil {
		t.Fatalf("making the session unable to keep an answer: %v", err)
	}
	if refused := held.poll(); refused.Code == exit.NothingAsked {
		t.Fatalf("agora poll succeeded though the session could not keep the answer: %s", refused.Out)
	}

	if err := os.Remove(blocking); err != nil {
		t.Fatalf("letting the session keep answers again: %v", err)
	}
	collected := held.poll()
	if collected.Code != exit.NothingAsked {
		t.Fatalf("the next agora poll exited %d: %s", collected.Code, collected.Failures)
	}
	if !strings.Contains(collected.Out, inTheirOwnWords) {
		t.Errorf("the next agora poll did not collect the answer the session could not keep:\n%s", collected.Out)
	}
}

func TestEveryAnswerCollectedInOneSessionStaysOnDiskInAFolderOfItsOwnInTheOrderCollected(t *testing.T) {
	const inAnswerOne = "the first answer, in my own words"
	const inAnswerTwo = "the second answer, in my own words"

	held := here(t).stands()
	held.serve(oneDecisionDocument)

	for _, words := range []string{inAnswerOne, inAnswerTwo} {
		held.answer(surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}, Words: words}}})
		if polled := held.poll(); polled.Code != exit.NothingAsked {
			t.Fatalf("agora poll exited %d: %s", polled.Code, polled.Failures)
		}
	}

	for number, words := range map[string]string{"1": inAnswerOne, "2": inAnswerTwo} {
		written, err := os.ReadFile(filepath.Join(held.surfaceHome(), "sessions", held.opened, "answers", number, "answer.json"))
		if err != nil {
			t.Fatalf("the session holds no answer %s once two were collected: %v", number, err)
		}
		var read surface.Answered
		if err := json.Unmarshal(written, &read); err != nil {
			t.Fatalf("reading answers/%s/answer.json: %v", number, err)
		}
		if read.Decisions[0].Words != words {
			t.Errorf("answers/%s/answer.json holds %s, want the words %q", number, written, words)
		}
	}
}

func TestPollLastNamingASessionOutsideTheSessionsIsRefused(t *testing.T) {
	held := here(t).stands()
	held.serve(oneDecisionDocument)

	outside := filepath.Join(held.surfaceHome(), "answers", "1", "answer.json")
	if err := os.MkdirAll(filepath.Dir(outside), 0o700); err != nil {
		t.Fatalf("making room for an answer outside the sessions: %v", err)
	}
	if err := os.WriteFile(outside, []byte(`{"decisions":[],"message":"read from outside the sessions","ended":false}`), 0o600); err != nil {
		t.Fatalf("planting an answer outside the sessions: %v", err)
	}

	result := held.run("poll", "--session", "..", "--last")

	if result.Code == exit.NothingAsked {
		t.Fatalf("agora poll --last read a session outside the sessions: %s", result.Out)
	}
	if strings.Contains(result.Out, "read from outside the sessions") {
		t.Errorf("agora poll --last printed a file outside the sessions:\n%s", result.Out)
	}
	if !strings.Contains(result.Failures, "..") {
		t.Errorf("the refusal does not name the session: %s", result.Failures)
	}
}
