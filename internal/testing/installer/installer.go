package installer

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/platform"
	"github.com/socrates-tools/socrates/internal/state"
	"github.com/socrates-tools/socrates/internal/testing/source"
)

const (
	File                 = "install.sh"
	ReleasedVersion      = "9.9.9"
	ReleasedTag          = "v" + ReleasedVersion
	PinnedVersion        = "8.8.8"
	PinnedTag            = "v" + PinnedVersion
	ChecksumsFile        = "checksums.txt"
	ChecksumsBundle      = "checksums.txt.sigstore.json"
	EarlierBundle        = "checksums.txt.bundle"
	DecoyExitCode        = 97
	DefaultInstallSuffix = ".local/bin"
)

var toolsTheInstallerRuns = []string{"sh", "tar", "gzip", "mkdir", "mktemp", "rm", "mv", "chmod", "grep", "sed", "tr", "cut", "cat"}

type Machine struct {
	Kernel       string
	Hardware     string
	Pair         string
	Fetcher      string
	ChecksumTool string
}

type Release struct {
	Directory string
	Server    *httptest.Server
	Binary    []byte
}

type Installation struct {
	Home       string
	InstallDir string
	Tools      string
	Printed    string
	Failures   string
	Code       int
}

func Machines() []Machine {
	var machines []Machine
	for _, build := range platform.Builds() {
		spellings := []string{unameMachine(build.Architecture)}
		if build.Architecture == "arm64" {
			spellings = append(spellings, "aarch64")
		}
		for _, hardware := range spellings {
			machines = append(machines, Machine{
				Kernel:       strings.ToUpper(build.OperatingSystem[:1]) + build.OperatingSystem[1:],
				Hardware:     hardware,
				Pair:         build.OperatingSystem + "_" + build.Architecture,
				Fetcher:      "curl",
				ChecksumTool: "sha256sum",
			})
		}
	}
	return machines
}

func unameMachine(architecture string) string {
	if architecture == "amd64" {
		return "x86_64"
	}
	return architecture
}

func Standard() Machine {
	return Machines()[0]
}

func releasedPairs() []string {
	var pairs []string
	for _, build := range platform.Builds() {
		pairs = append(pairs, build.OperatingSystem+"_"+build.Architecture)
	}
	return pairs
}

func ArchiveHolding(t *testing.T, binary []byte) []byte {
	t.Helper()

	var packed bytes.Buffer
	compressed := gzip.NewWriter(&packed)
	archive := tar.NewWriter(compressed)
	for _, member := range []struct {
		name    string
		mode    int64
		content []byte
	}{
		{"LICENSE", 0o644, []byte("MIT\n")},
		{"NOTICE", 0o644, []byte("notice\n")},
		{"socrates", 0o755, binary},
	} {
		if err := archive.WriteHeader(&tar.Header{Name: member.name, Mode: member.mode, Size: int64(len(member.content))}); err != nil {
			t.Fatal(err)
		}
		if _, err := archive.Write(member.content); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := compressed.Close(); err != nil {
		t.Fatal(err)
	}
	return packed.Bytes()
}

func publish(t *testing.T, directory, version, realPair string, real []byte) {
	t.Helper()

	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	decoy := fmt.Appendf(nil, "#!/bin/sh\necho decoy >&2\nexit %d\n", DecoyExitCode)

	var checksums strings.Builder
	for _, pair := range releasedPairs() {
		held := decoy
		if pair == realPair {
			held = real
		}
		name := "socrates_" + version + "_" + pair + ".tar.gz"
		packed := ArchiveHolding(t, held)
		if err := os.WriteFile(filepath.Join(directory, name), packed, 0o644); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(packed)
		fmt.Fprintf(&checksums, "%s  %s\n", hex.EncodeToString(sum[:]), name)
		bill := sha256.Sum256([]byte(name))
		fmt.Fprintf(&checksums, "%s  %s.sbom.json\n", hex.EncodeToString(bill[:]), name)
	}
	installer := sha256.Sum256([]byte(File))
	fmt.Fprintf(&checksums, "%s  %s\n", hex.EncodeToString(installer[:]), File)
	for _, name := range []string{ChecksumsFile, ChecksumsBundle} {
		content := checksums.String()
		if name == ChecksumsBundle {
			content = "{}"
		}
		if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func Serve(t *testing.T, realPair string, real []byte) *Release {
	t.Helper()

	root := t.TempDir()
	publish(t, filepath.Join(root, "latest", "download"), ReleasedVersion, realPair, real)
	publish(t, filepath.Join(root, "download", ReleasedTag), ReleasedVersion, realPair, real)
	publish(t, filepath.Join(root, "download", PinnedTag), PinnedVersion, realPair, real)

	server := httptest.NewServer(http.FileServer(http.Dir(root)))
	t.Cleanup(server.Close)
	return &Release{Directory: root, Server: server, Binary: real}
}

func (r *Release) Latest() string {
	return filepath.Join(r.Directory, "latest", "download")
}

func linkTool(t *testing.T, directory, name string) {
	t.Helper()

	found, err := exec.LookPath(name)
	if err != nil {
		t.Fatalf("the installer runs %s, and none is on PATH: %v", name, err)
	}
	if err := os.Symlink(found, filepath.Join(directory, name)); err != nil {
		t.Fatal(err)
	}
}

func WriteTool(t *testing.T, directory, name, script string) {
	t.Helper()

	if err := os.WriteFile(filepath.Join(directory, name), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
}

func ToolsFor(t *testing.T, on Machine) string {
	t.Helper()

	directory := t.TempDir()
	for _, name := range toolsTheInstallerRuns {
		linkTool(t, directory, name)
	}
	if on.Fetcher != "" {
		linkTool(t, directory, on.Fetcher)
	}
	linkTool(t, directory, on.ChecksumTool)
	WriteTool(t, directory, "uname", fmt.Sprintf("case \"$1\" in -s) echo %s ;; -m) echo %s ;; *) echo %s ;; esac\n", on.Kernel, on.Hardware, on.Kernel))
	return directory
}

func Run(t *testing.T, tools string, served *Release, extra ...string) Installation {
	t.Helper()
	return RunIn(t, t.TempDir(), tools, served, extra...)
}

func RunIn(t *testing.T, home, tools string, served *Release, extra ...string) Installation {
	t.Helper()

	done := Installation{Home: home, InstallDir: filepath.Join(home, filepath.FromSlash(DefaultInstallSuffix)), Tools: tools}

	script, err := os.ReadFile(filepath.Join(source.Root(t), File))
	if err != nil {
		t.Fatalf("reading the installer a person pipes to sh: %v", err)
	}

	command := exec.Command("sh")
	command.Stdin = bytes.NewReader(script)
	command.Dir = home
	command.Env = append([]string{
		"HOME=" + home,
		"PATH=" + tools,
		state.HomeVariable + "=" + filepath.Join(home, ".socrates"),
		"SOCRATES_RELEASES_URL=" + served.Server.URL,
	}, extra...)
	for _, assignment := range extra {
		if named, ok := strings.CutPrefix(assignment, "SOCRATES_INSTALL_DIR="); ok {
			done.InstallDir = named
		}
	}

	var out, failures bytes.Buffer
	command.Stdout = &out
	command.Stderr = &failures
	if err := command.Run(); err != nil {
		var exited *exec.ExitError
		if !errors.As(err, &exited) {
			t.Fatalf("running the installer: %v", err)
		}
		done.Code = exited.ExitCode()
	}
	done.Printed, done.Failures = out.String(), failures.String()
	return done
}

func (i Installation) Binary() string {
	return filepath.Join(i.InstallDir, "socrates")
}
