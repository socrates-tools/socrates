//go:build !agoradev

package assets_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/socrates-tools/socrates/agora/assets"
)

func TestABuildWithoutTheTagServesTheEmbeddedBundleEvenWhenTheBundleOnDiskChanged(t *testing.T) {
	embedded, err := os.ReadFile(filepath.Join("bundle", "surface.css"))
	if err != nil {
		t.Fatal(err)
	}
	edited := t.TempDir()
	if err := os.WriteFile(filepath.Join(edited, "surface.css"), []byte("body { background: #123456 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AGORA_BUNDLE", edited)

	served, err := fs.ReadFile(assets.Files(), "surface.css")

	if err != nil || string(served) != string(embedded) {
		t.Errorf("a build without the tag served %.60q rather than the embedded bundle (%v)", served, err)
	}
}
