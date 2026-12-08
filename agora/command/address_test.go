package command_test

import (
	"net"
	"net/http"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/agora/surface"
	"github.com/socrates-tools/socrates/internal/exit"
)

const reachedAt = "https://agora.example:8443/"

func TestAStatedAddressThatIsHeldIsRefusedRatherThanWalked(t *testing.T) {
	taken := aHeldAddress(t)
	place := here(t)

	result := place.serving(oneDecisionDocument, "--address", taken)
	if result.Code == exit.NothingAsked {
		t.Fatalf("a caller stated the held address %s and a page was served at %q", taken, result.Out)
	}
	if !strings.Contains(result.Failures, taken) {
		t.Errorf("refusing a stated address that is held does not name it: %s", result.Failures)
	}
	place.startedNoSurface(taken)
}

func TestAConfiguredBindThatIsHeldIsRefusedRatherThanWalked(t *testing.T) {
	taken := aHeldAddress(t)
	place := here(t)
	place.configure("bind: " + taken + "\n")

	result := place.serving(oneDecisionDocument)
	if result.Code == exit.NothingAsked {
		t.Fatalf("an operator stated the held bind %s and a page was served at %q", taken, result.Out)
	}
	if !strings.Contains(result.Failures, taken) {
		t.Errorf("refusing a configured bind that is held does not name it: %s", result.Failures)
	}
	place.startedNoSurface(taken)
}

func TestServePrintsTheAddressStatedOverTheAddressBound(t *testing.T) {
	held := here(t).stands()
	held.configure("reached_at: " + reachedAt + "\n")

	printed := held.serve(oneDecisionDocument)

	if want := thePageAt(reachedAt, held.opened); printed != want {
		t.Errorf("agora serve printed %q, and an operator stated the surface is reached at %q", printed, want)
	}
	if strings.Contains(printed, held.server.Address()) {
		t.Errorf("agora serve printed the address it bound, %q", held.server.Address())
	}
}

func TestASurfaceThatWasRevisedPrintsTheAddressStatedToo(t *testing.T) {
	// scenario: serve prints the address stated over the address bound
	held := here(t).stands()
	held.configure("reached_at: " + reachedAt + "\n")

	started := held.serve(oneDecisionDocument)
	revised := held.serveOnto(held.opened, oneDecisionDocument)

	if started != revised {
		t.Errorf("starting a surface printed %q and revising the page it opened printed %q", started, revised)
	}
	if want := thePageAt(reachedAt, held.opened); revised != want {
		t.Errorf("revising a live surface printed %q, and an operator stated the surface is reached at %q", revised, want)
	}
}

func TestWithNoAddressToReachAtStatedBothExitsPrintTheAddressBound(t *testing.T) {
	// scenario: serve returns before the person has read anything
	held := here(t).stands()

	started := held.serve(oneDecisionDocument)
	revised := held.serveOnto(held.opened, oneDecisionDocument)

	want := thePageAt("http://"+held.server.Address(), held.opened)
	if started != want {
		t.Errorf("starting a surface printed %q and bound %q", started, held.server.Address())
	}
	if revised != want {
		t.Errorf("revising a live surface printed %q and it is bound to %q", revised, held.server.Address())
	}
}

func TestAnAddressAPersonCouldNotOpenIsRefused(t *testing.T) {
	place := here(t)
	place.configure("reached_at: agora.example:8443\n")

	result := place.serving(oneDecisionDocument, "--address", aPortTheOperatingSystemChooses)
	if result.Code == exit.NothingAsked {
		t.Fatalf("an address a person could not open was handed back at %q", result.Out)
	}
	if !strings.Contains(result.Failures, "agora.example:8443") {
		t.Errorf("refusing an address a person could not open does not name it: %s", result.Failures)
	}
	place.startedNoSurface("an address nobody could open")
}

func TestAnAddressNothingAnswersOnIsStillServed(t *testing.T) {
	held := here(t).stands()
	unserved := "http://" + aHeldAddressNobodyAnswers(t) + "/"
	held.configure("reached_at: " + unserved + "\n")

	printed := held.serve(oneDecisionDocument)
	if want := thePageAt(unserved, held.opened); printed != want {
		t.Errorf("agora serve printed %q, and an operator stated the surface is reached at %q", printed, want)
	}

	code, _ := fetched(t, thePageAt("http://"+held.server.Address(), held.opened))
	if code != http.StatusOK {
		t.Errorf("the page the surface bound answered with %d, and the address it states is not one it serves", code)
	}
}

func aHeldAddressNobodyAnswers(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", aPortTheOperatingSystemChooses)
	if err != nil {
		t.Fatalf("looking for an address nothing answers on: %v", err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("releasing %s: %v", address, err)
	}
	return address
}

func TestAPageServedWithNothingStatedSaysWhereItCanBeOpenedFrom(t *testing.T) {
	held := here(t).stands()

	result := held.serving(oneDecisionDocument, "--address", aPortTheOperatingSystemChooses)
	if result.Code != exit.NothingAsked {
		t.Fatalf("agora serve exited %d: %s", result.Code, result.Failures)
	}

	for _, said := range []string{"this machine", surface.ReachedAtField, held.server.Address()} {
		if !strings.Contains(result.Failures, said) {
			t.Errorf("what a person reads is %q, without saying %q, and a browser elsewhere gets an empty reply that names no cause", result.Failures, said)
		}
	}
	if code, _ := fetched(t, strings.TrimSpace(result.Out)); code != http.StatusOK {
		t.Errorf("the page answered with %d, and what was said is a statement rather than a refusal", code)
	}
}

func TestAStatedAddressIsAnOperatorWhoHasAlreadyAnswered(t *testing.T) {
	held := here(t).stands()
	held.configure("reached_at: http://socrates.example:8443/\n")

	result := held.serving(oneDecisionDocument, "--address", aPortTheOperatingSystemChooses)
	if result.Code != exit.NothingAsked {
		t.Fatalf("agora serve exited %d: %s", result.Code, result.Failures)
	}
	if strings.Contains(result.Failures, "this machine") || strings.Contains(result.Failures, surface.ReachedAtField) {
		t.Errorf("what a person reads is %q, and an operator who stated where the surface is reached at has answered that already", result.Failures)
	}
}

func TestAStatedFlagBeatsAConfiguredBind(t *testing.T) {
	held := here(t).stands()
	configured := held.anotherRootHolds()
	held.configure("bind: " + configured.address() + "\n")

	result := held.serving(oneDecisionDocument, "--address", held.server.Address())
	if result.Code != exit.NothingAsked {
		t.Fatalf("agora serve exited %d, so the bind an operator stated won over the address a caller passed: %s", result.Code, result.Failures)
	}
	if want := "http://" + held.server.Address() + surface.SessionPrefix; !strings.HasPrefix(strings.TrimSpace(result.Out), want) {
		t.Errorf("agora serve printed %q, and the caller passed %q", strings.TrimSpace(result.Out), held.server.Address())
	}
	if asked := configured.asked(); len(asked) != 0 {
		t.Errorf("serve asked the configured bind for %v, and the caller passed another address", asked)
	}
}

func TestAConfiguredBindIsWhatTheSurfaceBinds(t *testing.T) {
	held := here(t).stands()
	held.configure("bind: " + held.server.Address() + "\n")

	result := held.serving(oneDecisionDocument)
	if result.Code != exit.NothingAsked {
		t.Fatalf("agora serve exited %d: %s", result.Code, result.Failures)
	}
	held.opened = theSessionIn(t, strings.TrimSpace(result.Out))

	if want := thePageAt("http://"+held.server.Address(), held.opened); strings.TrimSpace(result.Out) != want {
		t.Errorf("agora serve printed %q, and an operator stated the bind %q", strings.TrimSpace(result.Out), held.server.Address())
	}

	other := held.anotherRootHolds()
	held.configure("bind: " + other.address() + "\n")
	refused := held.serving(oneDecisionDocument)
	if refused.Code == exit.NothingAsked {
		t.Errorf("a bind an operator stated and another root holds was served at %q", refused.Out)
	}
	if !strings.Contains(refused.Failures, other.address()) {
		t.Errorf("serve looked for the surface somewhere other than the bind an operator stated: %s", refused.Failures)
	}
}
