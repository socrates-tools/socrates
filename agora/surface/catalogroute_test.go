//go:build !agoradev

package surface_test

import (
	"net/http"
	"testing"

	"github.com/socrates-tools/socrates/agora/document"
)

func TestAReleasedBinaryAnswersTheCatalogRouteWithNotFound(t *testing.T) {
	// scenario: A released binary has no route to the catalog
	t.Parallel()
	served := servingInTheHomeAlreadySet(t, document.Document{Title: "one thing to settle"}, noIdleLimit)

	answered, err := http.Get(served.at(catalogRoute))
	if err != nil {
		t.Fatalf("reaching the catalog route: %v", err)
	}
	defer func() { _ = answered.Body.Close() }()

	if answered.StatusCode != http.StatusNotFound {
		t.Errorf("a build without the agoradev tag answered the catalog route with %d", answered.StatusCode)
	}
}
