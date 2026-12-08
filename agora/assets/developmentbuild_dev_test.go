//go:build agoradev

package assets_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/socrates-tools/socrates/agora/assets"
)

const editedStylesheet = "body { background: #123456 }\n"

func aCopyOfTheBundle(t *testing.T) string {
	t.Helper()

	copied := t.TempDir()
	t.Setenv(assets.BundleVariable, copied)
	if err := os.CopyFS(copied, os.DirFS(filepath.Join("bundle"))); err != nil {
		t.Fatalf("copying the bundle: %v", err)
	}
	return copied
}

func TestTheDevelopmentBuildServesAnEditedStylesheetAfterAReloadWithNoRebuild(t *testing.T) {
	copied := aCopyOfTheBundle(t)
	onDisk, err := os.ReadFile(filepath.Join("bundle", "surface.css"))
	if err != nil {
		t.Fatal(err)
	}

	if served, err := fs.ReadFile(assets.Files(), "surface.css"); err != nil || string(served) != string(onDisk) {
		t.Fatalf("before any edit the development build served a stylesheet that is not the bundle on disk: %v", err)
	}

	if err := os.WriteFile(filepath.Join(copied, "surface.css"), []byte(editedStylesheet), 0o644); err != nil {
		t.Fatal(err)
	}
	if served, err := fs.ReadFile(assets.Files(), "surface.css"); err != nil || string(served) != editedStylesheet {
		t.Fatalf("after the bundle on disk changed the development build served %q rather than the edit (%v)", served, err)
	}
}

func TestTheDevelopmentBuildServesTheBundleBesideItsSourceWhereNoBundleIsStated(t *testing.T) {
	t.Setenv(assets.BundleVariable, "")
	onDisk, err := os.ReadFile(filepath.Join("bundle", "surface.css"))
	if err != nil {
		t.Fatal(err)
	}

	served, err := fs.ReadFile(assets.Files(), "surface.css")
	if err != nil {
		t.Fatalf("with no bundle stated the development build served no stylesheet: %v", err)
	}
	if string(served) != string(onDisk) {
		t.Fatal("with no bundle stated the development build served a stylesheet that is not the bundle beside its source")
	}
}
