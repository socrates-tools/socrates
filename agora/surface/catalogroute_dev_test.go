//go:build agoradev

package surface_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/agora/document"
	"github.com/socrates-tools/socrates/agora/surface"
)

func TestTheDevelopmentBuildServesTheCatalogAtARouteUnderTheSurface(t *testing.T) {
	// scenario: A person opens the catalog on the development build
	t.Parallel()
	served := servingInTheHomeAlreadySet(t, document.Document{Title: "one thing to settle"}, noIdleLimit)

	answered, err := http.Get(served.at(surface.CatalogRoute))
	if err != nil {
		t.Fatalf("reaching the catalog route: %v", err)
	}
	defer func() { _ = answered.Body.Close() }()
	body, err := io.ReadAll(answered.Body)
	if err != nil {
		t.Fatalf("reading the catalog: %v", err)
	}
	said := string(body)

	if answered.StatusCode != http.StatusOK {
		t.Fatalf("the development build answered the catalog route with %d: %s", answered.StatusCode, said)
	}
	if !strings.Contains(said, "/assets/surface.js") {
		t.Errorf("the catalog the development build serves loads no bundle to draw it: %s", said)
	}
	if strings.Contains(said, "<ui-") {
		t.Errorf("the catalog the development build serves draws a primitive itself, and the bundle draws the catalog: %s", said)
	}
}
