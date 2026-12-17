package surface_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"mime/multipart"
	"net"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/socrates-tools/socrates/agora/document"
	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/state"
)

func twoDecisions() document.Document {
	return document.Document{
		Title: "two things to settle",
		Decisions: []document.Decision{
			{
				ID:       "c-1",
				Question: "should the cache be read before the lock is taken",
				Mode:     document.One,
				Options: []document.Option{
					{Label: "take the lock first", Command: "patch c-1"},
					{Label: "leave it", Command: `agree c-1 --reason "acceptable"`},
				},
			},
			{
				ID:       "c-2",
				Question: "which of these should the write path keep",
				Mode:     document.Many,
				Options: []document.Option{
					{Label: "the write", Command: "keep c-2 write"},
					{Label: "the metric", Command: "keep c-2 metric"},
					{Label: "the log line", Command: "keep c-2 log"},
				},
			},
		},
	}
}

func oneOtherDecision() document.Document {
	return document.Document{
		Title: "one other thing to settle",
		Decisions: []document.Decision{
			{
				ID:       "c-9",
				Question: "should the reaper run before the sweep",
				Mode:     document.One,
				Options: []document.Option{
					{Label: "reap first", Command: "patch c-9"},
					{Label: "leave it", Command: "agree c-9"},
				},
			},
		},
	}
}

const aPortTheOperatingSystemChooses = "127.0.0.1:0"

type standing struct {
	t       *testing.T
	where   string
	server  *surface.Server
	home    string
	session string
	token   string
}

func serving(t *testing.T, read document.Document, idle time.Duration) *standing {
	t.Helper()

	return servingWith(t, read, idle)
}

func servingWith(t *testing.T, read document.Document, idle time.Duration, options ...surface.Option) *standing {
	t.Helper()

	t.Setenv(state.HomeVariable, t.TempDir())
	return servingInTheHomeAlreadySet(t, read, idle, options...)
}

func servingInTheHomeAlreadySet(t *testing.T, read document.Document, idle time.Duration, options ...surface.Option) *standing {
	t.Helper()

	home, err := surface.Home()
	if err != nil {
		t.Fatalf("resolving where the surface writes: %v", err)
	}

	server, err := surface.Serve(aPortTheOperatingSystemChooses, idle, options...)
	if err != nil {
		t.Fatalf("serving: %v", err)
	}
	t.Cleanup(server.Stop)

	opened, err := server.Open(read, written(t, read), "")
	if err != nil {
		t.Fatalf("opening a session on the surface: %v", err)
	}
	return &standing{t: t, server: server, home: home, session: opened.Session, token: opened.Token}
}

func written(t *testing.T, read document.Document) []byte {
	t.Helper()

	raw, err := json.Marshal(read)
	if err != nil {
		t.Fatalf("writing the document a session was opened on: %v", err)
	}
	return raw
}

func (s *standing) exchange(t *testing.T) *surface.Exchange {
	t.Helper()

	one, standing := s.server.Exchange(s.session)
	if !standing {
		t.Fatalf("the surface holds no session %q", s.session)
	}
	return one
}

func (s *standing) at(route string) string {
	return "http://" + s.server.Address() + route
}

func (s *standing) under(route string) string {
	return s.at(surface.SessionPrefix + s.session + route)
}

type carried struct {
	name string
	kind string
	held []byte
}

func (s *standing) send(t *testing.T, sent surface.Sent) int {
	t.Helper()
	return s.sendingAs(t, s.session, s.token, sent)
}

func (s *standing) sendCarrying(t *testing.T, sent surface.Sent, parts map[string]carried) int {
	t.Helper()
	return s.sendingPartsAs(t, s.session, s.token, sent, parts)
}

func (s *standing) sendingAs(t *testing.T, session, token string, sent surface.Sent) int {
	t.Helper()
	return s.sendingPartsAs(t, session, token, sent, nil)
}

func (s *standing) sendingPartsAs(t *testing.T, session, token string, sent surface.Sent, parts map[string]carried) int {
	t.Helper()

	kind, body := form(t, sent, parts)
	return s.postingAs(t, s.at(surface.SessionPrefix+session+"/answer"), token, kind, body)
}

func form(t *testing.T, sent surface.Sent, parts map[string]carried) (string, []byte) {
	t.Helper()

	sending, err := json.Marshal(sent)
	if err != nil {
		t.Fatalf("writing what a person sent: %v", err)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("answer", string(sending)); err != nil {
		t.Fatalf("writing the answer part: %v", err)
	}
	for _, part := range slices.Sorted(maps.Keys(parts)) {
		held := parts[part]
		made, err := writer.CreatePart(textproto.MIMEHeader{
			"Content-Disposition": {fmt.Sprintf(`form-data; name=%q; filename=%q`, part, held.name)},
			"Content-Type":        {held.kind},
		})
		if err != nil {
			t.Fatalf("writing the part %s: %v", part, err)
		}
		if _, err := made.Write(held.held); err != nil {
			t.Fatalf("writing the part %s: %v", part, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("closing what a person sent: %v", err)
	}
	return writer.FormDataContentType(), body.Bytes()
}

func (s *standing) posting(t *testing.T, address, token string, body []byte) int {
	t.Helper()
	return s.postingAs(t, address, token, "application/json", body)
}

func (s *standing) postingAs(t *testing.T, address, token, kind string, body []byte) int {
	t.Helper()
	code, _ := s.postingSaid(t, address, token, kind, body)
	return code
}

func (s *standing) sendCarryingSaid(t *testing.T, sent surface.Sent, parts map[string]carried) (int, string) {
	t.Helper()
	kind, body := form(t, sent, parts)
	return s.postingSaid(t, s.at(surface.SessionPrefix+s.session+"/answer"), s.token, kind, body)
}

func (s *standing) postingSaid(t *testing.T, address, token, kind string, body []byte) (int, string) {
	t.Helper()

	request, err := http.NewRequest(http.MethodPost, address, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("addressing the surface: %v", err)
	}
	request.Header.Set(surface.TokenHeader, token)
	request.Header.Set("content-type", kind)

	answered, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("reaching the surface: %v", err)
	}
	defer func() { _ = answered.Body.Close() }()
	said, _ := io.ReadAll(answered.Body)
	return answered.StatusCode, string(said)
}

func (s *standing) fetch(t *testing.T, address string) (int, string) {
	t.Helper()

	answered, err := http.Get(address)
	if err != nil {
		t.Fatalf("reaching the surface: %v", err)
	}
	defer func() { _ = answered.Body.Close() }()

	said, err := io.ReadAll(answered.Body)
	if err != nil {
		t.Fatalf("reading what the surface said: %v", err)
	}
	return answered.StatusCode, string(said)
}

func (s *standing) await(t *testing.T, within time.Duration) (surface.Answered, bool) {
	t.Helper()

	open := surface.Record{Address: s.server.Address(), Token: s.server.Control()}
	read, arrived, err := surface.Reach(open).Await(context.Background(), s.session, within)
	if err != nil {
		t.Fatalf("waiting on the surface: %v", err)
	}
	return read, arrived
}

func TestAWildcardBindIsRefusedRatherThanQuietlyNarrowed(t *testing.T) {
	for _, refused := range []string{"0.0.0.0:0", ":8080", "[::]:0", "192.168.1.10:0", "example.test:80"} {
		t.Run(refused, func(t *testing.T) {
			before := open(t)

			server, err := surface.Serve(refused, 0)
			if err == nil {
				server.Stop()
				t.Fatalf("the surface bound %q, and it binds a loopback address only", refused)
			}
			if !strings.Contains(err.Error(), refused) {
				t.Errorf("refusing %q does not name it: %v", refused, err)
			}
			if after := open(t); after > before {
				t.Errorf("refusing %q left %d listeners open, and it starts no server", refused, after-before)
			}
		})
	}
}

func TestALoopbackBindIsAccepted(t *testing.T) {
	for _, accepted := range []string{"127.0.0.1:0", "localhost:0", "[::1]:0"} {
		t.Run(accepted, func(t *testing.T) {
			if err := surface.CheckLoopback(accepted); err != nil {
				t.Errorf("the surface refuses the loopback address %q: %v", accepted, err)
			}
		})
	}
}

func open(t *testing.T) int {
	t.Helper()

	held, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		return 0
	}
	return len(held)
}

func TestARequestClaimingAnotherHostIsRejected(t *testing.T) {
	held := serving(t, twoDecisions(), 0)

	request, err := http.NewRequest(http.MethodGet, held.at("/"), nil)
	if err != nil {
		t.Fatalf("addressing the surface: %v", err)
	}
	request.Host = "somewhere.test"

	answered, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("reaching the surface: %v", err)
	}
	defer func() { _ = answered.Body.Close() }()

	if answered.StatusCode != http.StatusMisdirectedRequest {
		t.Errorf("a request naming another host was answered with %d", answered.StatusCode)
	}
	said, _ := io.ReadAll(answered.Body)
	if !strings.Contains(string(said), "somewhere.test") {
		t.Errorf("rejecting a request naming another host does not name it: %s", said)
	}
}

func TestAnAnswerWithoutTheTokenIsRejected(t *testing.T) {
	held := serving(t, twoDecisions(), 0)

	kind, sending := form(t, surface.Sent{Message: "let me in"}, nil)

	answered, err := http.Post(held.under("/answer"), kind, bytes.NewReader(sending))
	if err != nil {
		t.Fatalf("reaching the surface: %v", err)
	}
	defer func() { _ = answered.Body.Close() }()

	if answered.StatusCode != http.StatusForbidden {
		t.Errorf("an answer carrying no token was answered with %d", answered.StatusCode)
	}

	read, arrived := held.await(t, 200*time.Millisecond)
	if arrived {
		t.Errorf("an answer carrying no token was delivered: %+v", read)
	}
}

func TestAnAnswerRoundTrips(t *testing.T) {
	held := serving(t, twoDecisions(), 0)

	if code := held.send(t, surface.Sent{
		Decisions: []surface.Choice{
			{ID: "c-1", Chosen: []int{0}, Words: "the wait is worth it"},
			{ID: "c-2", Chosen: []int{0, 2}},
		},
		Message: "one more look please",
	}); code != http.StatusNoContent {
		t.Fatalf("sending an answer was answered with %d", code)
	}

	read, arrived := held.await(t, 5*time.Second)
	if !arrived {
		t.Fatal("an answer was sent and nothing was delivered")
	}

	want := surface.Answered{
		Decisions: []surface.Decided{
			{ID: "c-1", Chosen: []string{"take the lock first"}, Commands: []string{"patch c-1"}, Words: "the wait is worth it"},
			{ID: "c-2", Chosen: []string{"the write", "the log line"}, Commands: []string{"keep c-2 write", "keep c-2 log"}},
		},
		Message: "one more look please",
	}
	if diff := cmp.Diff(want, read); diff != "" {
		t.Errorf("what came back differs (-want +got):\n%s", diff)
	}
	if read.Ended {
		t.Error("an answer sent without ending reports the exchange as over")
	}
}

func TestMultipleChoiceCarriesEveryTickInDocumentOrder(t *testing.T) {
	held := serving(t, twoDecisions(), 0)

	held.send(t, surface.Sent{Decisions: []surface.Choice{{ID: "c-2", Chosen: []int{2, 0, 1}}}})

	read, arrived := held.await(t, 5*time.Second)
	if !arrived {
		t.Fatal("an answer was sent and nothing was delivered")
	}
	want := []string{"the write", "the metric", "the log line"}
	if diff := cmp.Diff(want, read.Decisions[0].Chosen); diff != "" {
		t.Errorf("what a multiple-choice decision carried differs (-want +got):\n%s", diff)
	}
}

func decisionWithNoCommand() document.Document {
	return document.Document{
		Title: "one question with no command to become",
		Decisions: []document.Decision{
			{
				ID:       "q-1",
				Question: "what should the surface be called",
				Mode:     document.One,
				Options: []document.Option{
					{Label: "the surface"},
					{Label: "the page"},
				},
			},
		},
	}
}

func decisionWithBlankCommands() document.Document {
	written := decisionWithNoCommand()
	written.Decisions[0].Options[0].Command = "   "
	return written
}

func TestAnOptionWhoseCommandIsBlankComesBackCarryingNone(t *testing.T) {
	held := serving(t, decisionWithBlankCommands(), 0)

	held.send(t, surface.Sent{Decisions: []surface.Choice{{ID: "q-1", Chosen: []int{0}}}})

	answered, arrived := held.await(t, 5*time.Second)
	if !arrived {
		t.Fatal("an answer was sent and nothing was delivered")
	}

	if commands := answered.Decisions[0].Commands; len(commands) != 0 {
		t.Errorf("an option whose command is blank came back carrying %q, and the document layer reads that option as carrying none", commands)
	}
}

func TestAnOptionThatCarriesNoCommandComesBackCarryingNone(t *testing.T) {
	held := serving(t, decisionWithNoCommand(), 0)

	held.send(t, surface.Sent{Decisions: []surface.Choice{{ID: "q-1", Chosen: []int{1}}}})

	answered, arrived := held.await(t, 5*time.Second)
	if !arrived {
		t.Fatal("an answer was sent and nothing was delivered")
	}

	decided := answered.Decisions[0]
	if diff := cmp.Diff([]string{"the page"}, decided.Chosen); diff != "" {
		t.Errorf("what was chosen differs (-want +got):\n%s", diff)
	}
	if len(decided.Commands) != 0 {
		t.Errorf("an option that carries no command came back carrying %v, and a session that ran it would run an empty command", decided.Commands)
	}
}

func TestTheCommandIsWhatComesBack(t *testing.T) {
	read := twoDecisions()
	held := serving(t, read, 0)

	held.send(t, surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{1}}}})

	answered, arrived := held.await(t, 5*time.Second)
	if !arrived {
		t.Fatal("an answer was sent and nothing was delivered")
	}

	stated := read.Decisions[0].Options[1].Command
	if diff := cmp.Diff([]string{stated}, answered.Decisions[0].Commands); diff != "" {
		t.Errorf("the command that came back is not the option's own string (-document +delivered):\n%s", diff)
	}
}

func TestWordsAloneAreACompleteAnswer(t *testing.T) {
	held := serving(t, twoDecisions(), 0)

	held.send(t, surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Words: "none of these is the question"}}})

	read, arrived := held.await(t, 5*time.Second)
	if !arrived {
		t.Fatal("words alone were sent and nothing was delivered")
	}

	decided := read.Decisions[0]
	if len(decided.Chosen) != 0 || len(decided.Commands) != 0 {
		t.Errorf("an answer with no option chosen carries %v", decided)
	}
	if decided.Words != "none of these is the question" {
		t.Errorf("the words a person wrote came back as %q", decided.Words)
	}
}

func TestEndingIsDistinguishable(t *testing.T) {
	held := serving(t, twoDecisions(), 0)

	held.send(t, surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}}}, Ends: true})

	read, arrived := held.await(t, 5*time.Second)
	if !arrived {
		t.Fatal("an answer was sent and nothing was delivered")
	}
	if !read.Ended {
		t.Error("an answer sent with ending does not report the exchange as over")
	}

	if code := held.send(t, surface.Sent{Message: "one more thing"}); code != http.StatusConflict {
		t.Errorf("a closed exchange accepted a further answer with %d", code)
	}
	if further, arrived := held.await(t, 200*time.Millisecond); arrived {
		t.Errorf("a closed exchange delivered a further answer: %+v", further)
	}
}

func TestDeliveryHappensOnce(t *testing.T) {
	held := serving(t, twoDecisions(), 0)

	held.send(t, surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}}}})

	if _, arrived := held.await(t, 5*time.Second); !arrived {
		t.Fatal("an answer was sent and nothing was delivered")
	}
	if again, arrived := held.await(t, 200*time.Millisecond); arrived {
		t.Errorf("an answer already delivered was delivered again: %+v", again)
	}
}

func TestAnAnswerTheSessionCouldNotKeepIsLeftUncollected(t *testing.T) {
	exchange := surface.NewExchange(twoDecisions(), time.Now())
	if _, err := exchange.Receive(surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}}}, Message: "kept for later"}, surface.Uploads{}); err != nil {
		t.Fatalf("sending an answer: %v", err)
	}

	diskIsFull := errors.New("no space left on device")
	_, arrived, err := exchange.Await(context.Background(), time.Second, func(surface.Answered, string) (surface.Answered, error) { return surface.Answered{}, diskIsFull })
	if !errors.Is(err, diskIsFull) {
		t.Errorf("collecting an answer the session could not keep reported %v, want %v", err, diskIsFull)
	}
	if arrived {
		t.Errorf("an answer the session could not keep was handed back")
	}
	if _, _, uncollected := exchange.Standing(); !uncollected {
		t.Fatalf("an answer the session could not keep is no longer held uncollected")
	}

	read, arrived, err := exchange.Await(context.Background(), time.Second, keptAnywhere)
	if err != nil || !arrived {
		t.Fatalf("the next collection did not take the answer the session could not keep: arrived %v, %v", arrived, err)
	}
	if read.Message != "kept for later" {
		t.Errorf("the next collection took %q", read.Message)
	}
}

func TestASecondAnswerBeforeCollectionReplacesTheFirst(t *testing.T) {
	held := serving(t, twoDecisions(), 0)

	held.send(t, surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}}}, Message: "first"})
	held.send(t, surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{1}}}, Message: "second"})

	read, arrived := held.await(t, 5*time.Second)
	if !arrived {
		t.Fatal("two answers were sent before either was collected and nothing was delivered")
	}
	if read.Message != "second" {
		t.Errorf("collecting after a second answer replaced a first yielded %q, want the second", read.Message)
	}
}

func TestCollectingOnceAfterTwoSendsYieldsNothingFurther(t *testing.T) {
	held := serving(t, twoDecisions(), 0)

	held.send(t, surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}}}, Message: "first"})
	held.send(t, surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{1}}}, Message: "second"})

	if _, arrived := held.await(t, 5*time.Second); !arrived {
		t.Fatal("two answers were sent before either was collected and nothing was delivered")
	}
	if again, arrived := held.await(t, 200*time.Millisecond); arrived {
		t.Errorf("a further collection after the one held answer was taken delivered %+v", again)
	}
}

func TestAnAnswerLeftUncollectedAcrossANewDocumentIsNotHandedToItsCaller(t *testing.T) {
	held := serving(t, twoDecisions(), 0)

	held.send(t, surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}}}, Message: "stale"})
	held.exchange(t).Revise(oneOtherDecision())

	if delivered, arrived := held.await(t, 200*time.Millisecond); arrived {
		t.Errorf("an answer left uncollected when a new document was served was handed to the caller waiting on it: %+v", delivered)
	}
}

func TestStandingSaysAnAnswerIsUncollectedUntilItIsCollected(t *testing.T) {
	held := serving(t, twoDecisions(), 0)
	exchange := held.exchange(t)

	if _, _, uncollected := exchange.Standing(); uncollected {
		t.Fatalf("an exchange nothing has been sent to reports an answer uncollected")
	}

	held.send(t, surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}}}})
	if _, _, uncollected := exchange.Standing(); !uncollected {
		t.Errorf("an exchange holding an answer nobody has collected does not say so")
	}

	if _, arrived := held.await(t, 5*time.Second); !arrived {
		t.Fatal("an answer was sent and nothing was delivered")
	}
	if _, _, uncollected := exchange.Standing(); uncollected {
		t.Errorf("an exchange whose one answer was collected still says it holds one uncollected")
	}
}

func TestAPollThatStartedBeforeThePageWasOpenStillWaits(t *testing.T) {
	held := serving(t, twoDecisions(), 0)

	waiting := make(chan surface.Answered, 1)
	go func() {
		read, arrived := held.await(t, 10*time.Second)
		if arrived {
			waiting <- read
		}
		close(waiting)
	}()

	time.Sleep(100 * time.Millisecond)
	held.send(t, surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}}}})

	read, arrived := <-waiting
	if !arrived {
		t.Fatal("a wait that started before anything was sent failed rather than waiting")
	}
	if read.Decisions[0].ID != "c-1" {
		t.Errorf("what the wait returned is %+v", read)
	}
}

func TestTheSurfaceRunsNothingAndWritesOnlyItsOwnState(t *testing.T) {
	held := serving(t, twoDecisions(), 0)

	before := within(t, held.home)
	held.send(t, surface.Sent{Decisions: []surface.Choice{{ID: "c-1", Chosen: []int{0}}}})
	if _, arrived := held.await(t, 5*time.Second); !arrived {
		t.Fatal("an answer was sent and nothing was delivered")
	}

	kept := append(slices.Clone(before), filepath.Join("sessions", held.session, "answers", "1", "answer.json"))
	slices.Sort(kept)
	if diff := cmp.Diff(kept, within(t, held.home)); diff != "" {
		t.Errorf("an answer being collected wrote other than the answer its own session keeps (-want +after):\n%s", diff)
	}
}

func within(t *testing.T, root string) []string {
	t.Helper()

	var held []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		held = append(held, relative)
		return nil
	})
	if err != nil {
		t.Fatalf("reading what the surface wrote: %v", err)
	}
	slices.Sort(held)
	return held
}

func TestAHeldAddressIsRefusedNamingTheWaysToMoveTheSurface(t *testing.T) {
	listener, err := net.Listen("tcp", aPortTheOperatingSystemChooses)
	if err != nil {
		t.Fatalf("holding a port: %v", err)
	}
	defer func() { _ = listener.Close() }()

	err = surface.CheckFree(listener.Addr().String(), "/home/someone/.socrates/agora/config.yaml")
	if err == nil {
		t.Fatalf("%s is held and it was reported free", listener.Addr())
	}
	for _, named := range []string{listener.Addr().String(), "surface.bind", "/home/someone/.socrates/agora/config.yaml", "--address"} {
		if !strings.Contains(err.Error(), named) {
			t.Errorf("refusing a held address does not name %s:\n%s", named, err)
		}
	}
}

func TestAnInvalidPortReportsTheBindError(t *testing.T) {
	const address = "127.0.0.1:65536"
	err := surface.CheckFree(address, "/home/someone/.socrates/agora/config.yaml")
	var cause *net.AddrError
	if !errors.As(err, &cause) || !strings.Contains(err.Error(), address) {
		t.Fatalf("checking %s returned %v, want the address and the bind error", address, err)
	}
}

func TestTheAddressBoundWhereNothingStatesOneIsOneLoopbackPort(t *testing.T) {
	if surface.DefaultAddress() != "127.0.0.1:24672" {
		t.Errorf("the address bound where nothing states one is %q", surface.DefaultAddress())
	}
	if err := surface.CheckLoopback(surface.DefaultAddress()); err != nil {
		t.Errorf("the address bound where nothing states one is not one the surface will bind: %v", err)
	}
}
