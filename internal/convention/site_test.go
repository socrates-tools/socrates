package convention_test

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/socrates-tools/socrates/internal/convention"
	"github.com/socrates-tools/socrates/internal/testing/browser"
	"github.com/socrates-tools/socrates/internal/testing/source"
)

func TestMain(m *testing.M) {
	os.Exit(browser.Run(m))
}

func TestTheLandingPageInstallsWithTheCommandTheReadmeStates(t *testing.T) {
	unstated, err := convention.InstallCommandsTheLandingPageOmits(source.Root(t))
	if err != nil {
		t.Fatalf("reading the install commands: %v", err)
	}

	for _, command := range unstated {
		t.Errorf("%s installs with %q and %s does not, so a person reads two ways to install", convention.FrontDocumentFile, command, convention.LandingPage)
	}
}

func TestALandingPageInstallingOtherwiseThanTheReadmeIsReported(t *testing.T) {
	root := t.TempDir()
	writeNested(t, filepath.Join(root, convention.FrontDocumentFile), "# x\n\n```sh\ncurl -fsSL https://github.com/socrates-tools/socrates/releases/latest/download/install.sh | sh\n```\n")
	writeNested(t, filepath.Join(root, filepath.FromSlash(convention.LandingPage)), "<pre><span>curl</span> -fsSL https://github.com/socrates-tools/socrates/releases/latest/download/setup.sh <span>|</span> sh</pre>\n")

	unstated, err := convention.InstallCommandsTheLandingPageOmits(root)
	if err != nil {
		t.Fatalf("reading fabricated install commands: %v", err)
	}

	want := []string{"curl -fsSL https://github.com/socrates-tools/socrates/releases/latest/download/install.sh | sh"}
	if diff := cmp.Diff(want, unstated); diff != "" {
		t.Errorf("what a landing page installing otherwise reports differs (-want +got):\n%s", diff)
	}
}

func TestTheReadmesInstallCommandDrawnAcrossMarkupIsStated(t *testing.T) {
	root := t.TempDir()
	writeNested(t, filepath.Join(root, convention.FrontDocumentFile), "# x\n\n```sh\ncurl -fsSL https://github.com/socrates-tools/socrates/releases/latest/download/install.sh | sh\n```\n")
	writeNested(t, filepath.Join(root, filepath.FromSlash(convention.LandingPage)), "<pre><span class=\"call\">curl</span> <span>-fsSL</span> https://github.com/socrates-tools/socrates/releases/latest/download/install.sh <span>|</span> <span>sh</span></pre>\n")

	unstated, err := convention.InstallCommandsTheLandingPageOmits(root)
	if err != nil {
		t.Fatalf("reading fabricated install commands: %v", err)
	}
	if len(unstated) != 0 {
		t.Errorf("a landing page drawing the command across highlighting was read as omitting %v", unstated)
	}
}

func TestTheReadmeLeadsToTheLandingPage(t *testing.T) {
	front, err := convention.Document(source.Root(t), convention.FrontDocumentFile)
	if err != nil {
		t.Fatalf("reading %s: %v", convention.FrontDocumentFile, err)
	}

	if !strings.Contains(front, convention.LandingPageAddress) {
		t.Errorf("%s does not link to %s, so a person who arrives at the repository never finds the landing page", convention.FrontDocumentFile, convention.LandingPageAddress)
	}
}

const (
	fingerprintLength = 12
	libraryTokens     = "agora/web/packages/ui/tokens"
	landingGround     = "rgb(246, 242, 234)"
	changedGround     = "rgb(17, 34, 51)"
	groundTokenLine   = "--limestone-100: #f6f2ea;"
	changedToken      = "--limestone-100: #112233;"
)

var assetsThePageFingerprints = []string{"tokens.css", "site.generated.css", "site.js"}

type landingPaint struct {
	Ground       string   `json:"ground"`
	BodyFont     string   `json:"bodyFont"`
	LoadedFaces  []string `json:"loadedFaces"`
	WordmarkFont string   `json:"wordmarkFont"`
}

const readingTheLandingPaint = `(async () => {
  await Promise.allSettled(['Cinzel', 'Manrope', 'JetBrains Mono'].map((face) => document.fonts.load('1em "' + face + '"')));
  return {
    ground: getComputedStyle(document.body).backgroundColor,
    bodyFont: getComputedStyle(document.body).fontFamily,
    wordmarkFont: getComputedStyle(document.querySelector('header a span')).fontFamily,
    loadedFaces: [...document.fonts].filter((face) => face.status === 'loaded').map((face) => face.family.replace(/["']/g, '')),
  };
})()`

func assembledSite(t *testing.T, root string) string {
	t.Helper()
	return assembledSiteWith(t, root, nil)
}

func assembledSiteWith(t *testing.T, root string, environment []string) string {
	t.Helper()

	site := filepath.Join(t.TempDir(), "site")
	command := exec.Command("make", "site", "SITE="+site)
	command.Dir = root
	command.Env = append(append(os.Environ(), source.Toolchain()...), environment...)

	var failures bytes.Buffer
	command.Stderr = &failures
	if err := command.Run(); err != nil {
		t.Fatalf("make site: %v: %s", err, failures.String())
	}
	return site
}

func blobName(held []byte) string {
	named := sha1.New()
	fmt.Fprintf(named, "blob %d\x00", len(held))
	named.Write(held)
	return hex.EncodeToString(named.Sum(nil))
}

func paintOfTheLandingPage(t *testing.T, site string) landingPaint {
	t.Helper()

	served := httptest.NewServer(http.FileServer(http.Dir(site)))
	t.Cleanup(served.Close)

	page := browser.Open(t)
	page.Navigate(served.URL)
	page.WaitFor("!!document.querySelector('header')")

	var painted landingPaint
	page.Evaluate(readingTheLandingPaint, &painted, browser.AwaitingThePromise)
	return painted
}

func TestTheAssembledPageAsksForEachAssetByWhatItHolds(t *testing.T) {
	site := assembledSite(t, requireMake(t))

	page, err := os.ReadFile(filepath.Join(site, "index.html"))
	if err != nil {
		t.Fatalf("reading the assembled page: %v", err)
	}

	for _, asset := range assetsThePageFingerprints {
		held, err := os.ReadFile(filepath.Join(site, asset))
		if err != nil {
			t.Fatalf("reading the assembled %s: %v", asset, err)
		}

		want := asset + "?v=" + blobName(held)[:fingerprintLength]
		if !bytes.Contains(page, []byte(`"`+want+`"`)) {
			t.Errorf("the assembled page does not ask for %s, so a browser holding the last release's %s keeps painting with it", want, asset)
		}
		if regexp.MustCompile(`"` + regexp.QuoteMeta(asset) + `"`).Match(page) {
			t.Errorf("the assembled page still asks for %s by its bare name", asset)
		}
	}
}

func TestTheSiteIsAssembledWithoutNodeOrPnpmOnThePath(t *testing.T) {
	root := requireMake(t)

	refusing := t.TempDir()
	for _, tool := range []string{"node", "pnpm", "npm", "npx", "corepack"} {
		script := "#!/bin/sh\necho \"make site ran " + tool + "\" >&2\nexit 1\n"
		if err := os.WriteFile(filepath.Join(refusing, tool), []byte(script), 0o755); err != nil {
			t.Fatalf("writing a %s that refuses to run: %v", tool, err)
		}
	}

	site := assembledSiteWith(t, root, []string{"PATH=" + refusing + string(os.PathListSeparator) + os.Getenv("PATH")})

	for _, asset := range []string{"index.html", "site.generated.css", "site.js"} {
		if _, err := os.Stat(filepath.Join(site, asset)); err != nil {
			t.Errorf("the site assembled without Node holds no %s: %v", asset, err)
		}
	}
}

func TestTheAssembledLandingPageHoldsTheLibrarysTokensFontsAndMark(t *testing.T) {
	root := requireMake(t)
	site := assembledSite(t, root)

	for _, stated := range []string{"tokens.css", "fonts.css"} {
		want, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(libraryTokens), stated))
		if err != nil {
			t.Fatalf("reading the library's %s: %v", stated, err)
		}
		got, err := os.ReadFile(filepath.Join(site, stated))
		if err != nil {
			t.Fatalf("the assembled site holds no %s: %v", stated, err)
		}
		if string(got) != string(want) {
			t.Errorf("the assembled site's %s is not the library's", stated)
		}
	}

	held, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(libraryTokens), "fonts"))
	if err != nil {
		t.Fatalf("reading the library's fonts: %v", err)
	}
	for _, font := range held {
		if _, err := os.Stat(filepath.Join(site, "fonts", font.Name())); err != nil {
			t.Errorf("the assembled site holds no fonts/%s: %v", font.Name(), err)
		}
	}
}

func TestTheLandingPageLoadsTheTokensAheadOfItsOwnStylesheet(t *testing.T) {
	site := assembledSite(t, requireMake(t))

	page, err := os.ReadFile(filepath.Join(site, "index.html"))
	if err != nil {
		t.Fatalf("reading the assembled page: %v", err)
	}

	tokens := strings.Index(string(page), `href="tokens.css`)
	own := strings.Index(string(page), `href="site.generated.css`)
	if tokens < 0 || own < 0 || tokens > own {
		t.Errorf("the assembled page loads tokens.css at %d and site.generated.css at %d, and the tokens must come first", tokens, own)
	}
}

func TestTheLandingPageIsPaintedInThePalettesGroundAndTheLibrarysFonts(t *testing.T) {
	t.Parallel()
	site := assembledSite(t, requireMake(t))

	painted := paintOfTheLandingPage(t, site)

	if painted.Ground != landingGround {
		t.Errorf("the landing page's ground is %s, want the palette's limestone %s", painted.Ground, landingGround)
	}
	if !strings.HasPrefix(painted.BodyFont, "Manrope") {
		t.Errorf("the landing page's body is set in %s, want Manrope first", painted.BodyFont)
	}
	if !strings.HasPrefix(painted.WordmarkFont, "Cinzel") {
		t.Errorf("the landing page's wordmark is set in %s, want Cinzel first", painted.WordmarkFont)
	}
	for _, face := range []string{"Cinzel", "Manrope", "JetBrains Mono"} {
		if !slices.Contains(painted.LoadedFaces, face) {
			t.Errorf("the landing page loaded %v, and %s is not among them", painted.LoadedFaces, face)
		}
	}
}

func TestChangingAColourInTheTokensChangesItOnTheLandingPage(t *testing.T) {
	t.Parallel()
	site := assembledSite(t, requireMake(t))

	tokens := filepath.Join(site, "tokens.css")
	held, err := os.ReadFile(tokens)
	if err != nil {
		t.Fatalf("reading the assembled tokens: %v", err)
	}
	if !strings.Contains(string(held), groundTokenLine) {
		t.Fatalf("the assembled tokens state no %q to change", groundTokenLine)
	}

	if before := paintOfTheLandingPage(t, site).Ground; before != landingGround {
		t.Fatalf("the landing page's ground is %s before the change, want %s", before, landingGround)
	}

	changed := strings.Replace(string(held), groundTokenLine, changedToken, 1)
	if err := os.WriteFile(tokens, []byte(changed), 0o644); err != nil {
		t.Fatalf("changing the assembled tokens: %v", err)
	}

	if after := paintOfTheLandingPage(t, site).Ground; after != changedGround {
		t.Errorf("the landing page's ground is %s after the library's limestone changed, want %s", after, changedGround)
	}
}
