package convention_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/build/constraint"
	"go/version"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/socrates-tools/socrates/internal/convention"
	"github.com/socrates-tools/socrates/internal/testing/source"
)

const (
	theEntryPoint         = "verify"
	aReleaseTag           = "v9.9.9"
	goTestsDefaultTimeout = 10 * time.Minute
)

var everyGate = []string{
	"gofmt -l",
	"go vet",
	"golangci-lint",
	"go test -race",
	"scripts/corpus-outcomes",
	"-tags drift",
}

var stampedSymbol = regexp.MustCompile(`-X (\S+)\.(version|commit|uncommitted)=([^\s']*)`)

func requireMake(t *testing.T) string {
	t.Helper()

	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make is not on PATH, and the stamp is the Makefile's")
	}
	return source.Root(t)
}

func runMake(t *testing.T, directory string, arguments ...string) (string, int) {
	t.Helper()

	command := exec.Command("make", arguments...)
	command.Dir = directory
	command.Env = append(os.Environ(), source.Toolchain()...)

	var out bytes.Buffer
	command.Stdout = &out
	command.Stderr = &out

	code := 0
	if err := command.Run(); err != nil {
		var exited *exec.ExitError
		if !errors.As(err, &exited) {
			t.Fatalf("running make %s in %s: %v: %s", strings.Join(arguments, " "), directory, err, out.String())
		}
		code = exited.ExitCode()
	}
	return out.String(), code
}

func gitSaid(t *testing.T, directory string, arguments ...string) string {
	t.Helper()

	command := exec.Command("git", append([]string{"-c", "init.defaultBranch=main", "-c", "user.name=A Person", "-c", "user.email=person@example.com"}, arguments...)...)
	command.Dir = directory

	var out, failures bytes.Buffer
	command.Stdout = &out
	command.Stderr = &failures
	if err := command.Run(); err != nil {
		t.Fatalf("git %s in %s: %v: %s", strings.Join(arguments, " "), directory, err, failures.String())
	}
	return strings.TrimSpace(out.String())
}

func aCommittedTreeHoldingTheMakefile(t *testing.T) string {
	t.Helper()

	directory := t.TempDir()
	held, err := os.ReadFile(filepath.Join(source.Root(t), "Makefile"))
	if err != nil {
		t.Fatalf("reading the Makefile: %v", err)
	}
	writeNested(t, filepath.Join(directory, "Makefile"), string(held))

	gitSaid(t, directory, "init", "--quiet")
	gitSaid(t, directory, "add", "--all")
	gitSaid(t, directory, "commit", "--quiet", "-m", "the committed tree")
	return directory
}

func stampedBy(t *testing.T, directory string, overrides ...string) map[string]string {
	t.Helper()

	planned, code := runMake(t, directory, append([]string{"-n", "build"}, overrides...)...)
	if code != 0 {
		t.Fatalf("make -n build exited %d: %s", code, planned)
	}

	stamped := map[string]string{}
	for _, symbol := range stampedSymbol.FindAllStringSubmatch(planned, -1) {
		stamped[symbol[2]] = symbol[3]
	}
	if len(stamped) != 3 {
		t.Fatalf("make build links %v, want a version, a commit and whether the tree was uncommitted:\n%s", stamped, planned)
	}
	return stamped
}

func TestABuildFromATreeWithUncommittedChangesSaysSo(t *testing.T) {
	directory := aCommittedTreeHoldingTheMakefile(t)
	commit := gitSaid(t, directory, "rev-parse", "--short=7", "HEAD")

	if clean := stampedBy(t, directory); clean["uncommitted"] != "" || clean["commit"] != commit {
		t.Fatalf("a clean tree is linked as %v, want commit %s and nothing uncommitted", clean, commit)
	}

	writeNested(t, filepath.Join(directory, "added.txt"), "a change nobody committed\n")
	stamped := stampedBy(t, directory)

	if stamped["uncommitted"] != "yes" {
		t.Errorf("a tree that held uncommitted changes is linked as uncommitted=%q, want yes", stamped["uncommitted"])
	}
	if stamped["commit"] != commit {
		t.Errorf("a tree that held uncommitted changes is linked with commit %q, want %s", stamped["commit"], commit)
	}
}

func TestABuildThatRecordedNoCommitSaysSo(t *testing.T) {
	directory := aCommittedTreeHoldingTheMakefile(t)

	stamped := stampedBy(t, directory, "COMMIT=")

	if stamped["commit"] != "" {
		t.Errorf("a build asked to record no commit is linked with commit %q", stamped["commit"])
	}
}

func TestAnUntaggedBuildDoesNotClaimAVersion(t *testing.T) {
	directory := aCommittedTreeHoldingTheMakefile(t)
	gitSaid(t, directory, "tag", aReleaseTag)

	if tagged := stampedBy(t, directory); tagged["version"] != aReleaseTag {
		t.Fatalf("a build at %s is linked with version %q", aReleaseTag, tagged["version"])
	}

	gitSaid(t, directory, "commit", "--quiet", "--allow-empty", "-m", "a commit past the tag")

	if past := stampedBy(t, directory); past["version"] != "" {
		t.Errorf("a build one commit past %s is linked with version %q, which borrows the tag", aReleaseTag, past["version"])
	}
}

func TestTheBuildReadsTheModulePathRatherThanRepeatingIt(t *testing.T) {
	root := requireMake(t)

	declared := moduleDeclared(t, root)
	held, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatalf("reading the Makefile: %v", err)
	}

	stated := ""
	for _, line := range strings.Split(string(held), "\n") {
		if assigned, is := strings.CutPrefix(strings.TrimSpace(line), "MODULE :="); is {
			stated = strings.TrimSpace(assigned)
		}
	}
	if stated != declared {
		t.Errorf("the Makefile builds against %q, and go.mod declares %q", stated, declared)
	}
	if occurrences := strings.Count(string(held), declared); occurrences != 1 {
		t.Errorf("the Makefile writes the module path %d times, and a second copy is a copy that can disagree", occurrences)
	}

	planned, code := runMake(t, root, "-n", "build")
	if code != 0 {
		t.Fatalf("make -n build exited %d: %s", code, planned)
	}
	for _, symbol := range stampedSymbol.FindAllStringSubmatch(planned, -1) {
		if symbol[1] != declared+"/internal/version" {
			t.Errorf("the build stamps %s.%s, and the module declares %s", symbol[1], symbol[2], declared)
		}
	}
}

func moduleDeclared(t *testing.T, root string) string {
	t.Helper()

	held, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("reading go.mod: %v", err)
	}
	for _, line := range strings.Split(string(held), "\n") {
		if declared, stated := strings.CutPrefix(strings.TrimSpace(line), "module "); stated {
			return strings.TrimSpace(declared)
		}
	}
	t.Fatalf("go.mod declares no module")
	return ""
}

func TestHelpNamesEveryTargetAContributorIsToldToRun(t *testing.T) {
	root := requireMake(t)

	told, err := convention.TargetsDocumentsTell(root)
	if err != nil {
		t.Fatalf("reading what the documents tell a contributor to run: %v", err)
	}
	if len(told) == 0 {
		t.Fatal("no document names a target to run, so this check has nothing to compare and would pass forever")
	}

	printed, code := runMake(t, root, "help")
	if code != 0 {
		t.Fatalf("make help exited %d: %s", code, printed)
	}
	for _, target := range told {
		if !strings.Contains(printed, "make "+target) {
			t.Errorf("a document tells a contributor to run make %s and make help does not name it:\n%s", target, printed)
		}
	}
}

func TestTheSuiteStatesATimeoutLongerThanGoTestsDefault(t *testing.T) {
	planned, code := runMake(t, source.Root(t), "-n", "test")
	if code != 0 {
		t.Fatalf("make -n test exited %d: %s", code, planned)
	}

	invocations := 0
	for line := range strings.SplitSeq(planned, "\n") {
		if !strings.Contains(line, "go test") {
			continue
		}
		invocations++

		stated, found := timeoutStatedBy(strings.Fields(line))
		if !found {
			t.Errorf("make test runs %q, which states no -timeout, so the end-to-end package fails as a panic in whichever test is under way at Go's default of %s", line, goTestsDefaultTimeout)
			continue
		}
		if stated <= goTestsDefaultTimeout {
			t.Errorf("make test states a timeout of %s, which is no longer than Go's default of %s that the end-to-end package outgrew", stated, goTestsDefaultTimeout)
		}
	}
	if invocations == 0 {
		t.Fatalf("make test runs no go test, so there is no timeout to read:\n%s", planned)
	}
}

func timeoutStatedBy(arguments []string) (time.Duration, bool) {
	for position, argument := range arguments {
		value, joined := strings.CutPrefix(argument, "-timeout=")
		if !joined {
			if argument != "-timeout" || position+1 == len(arguments) {
				continue
			}
			value = arguments[position+1]
		}
		stated, err := time.ParseDuration(value)
		if err != nil {
			return 0, false
		}
		return stated, true
	}
	return 0, false
}

func TestOneCommandRunsEveryGate(t *testing.T) {
	planned, code := runMake(t, source.Root(t), "-n", theEntryPoint)
	if code != 0 {
		t.Fatalf("make -n %s exited %d: %s", theEntryPoint, code, planned)
	}

	at := 0
	for _, gate := range everyGate {
		found := strings.Index(planned[at:], gate)
		if found < 0 {
			if strings.Contains(planned, gate) {
				t.Errorf("make %s runs %q before a gate it is meant to follow, so the cheapest gate is not the first to fail:\n%s", theEntryPoint, gate, planned)
				continue
			}
			t.Errorf("make %s runs no %q, so a gate a contributor runs is not the gate a run runs:\n%s", theEntryPoint, gate, planned)
			continue
		}
		at += found + len(gate)
	}
}

func TestFormattingFailsBeforeTheSuiteDoes(t *testing.T) {
	unformatted := t.TempDir()

	copyInto(t, filepath.Join(source.Root(t), "Makefile"), filepath.Join(unformatted, "Makefile"))
	writeNested(t, filepath.Join(unformatted, "go.mod"), "module unformatted\n\ngo 1.26\n")
	writeNested(t, filepath.Join(unformatted, "unformatted.go"), "package unformatted\n\nfunc Answer() int {\n\t\t\treturn  1\n}\n")

	out, code := runMake(t, unformatted, theEntryPoint)
	if code == 0 {
		t.Fatalf("make %s passed against a tree gofmt would rewrite:\n%s", theEntryPoint, out)
	}
	if !strings.Contains(out, "unformatted.go") {
		t.Errorf("what a contributor reads does not name the file gofmt would rewrite:\n%s", out)
	}
	if strings.Contains(out, "go test") {
		t.Errorf("the suite was run before formatting failed, so the cheapest gate is not the first to fail:\n%s", out)
	}
}

func TestAnUncheckedErrorReturnFailsTheLinter(t *testing.T) {
	unchecked := t.TempDir()

	copyInto(t, filepath.Join(source.Root(t), "Makefile"), filepath.Join(unchecked, "Makefile"))
	copyInto(t, filepath.Join(source.Root(t), ".golangci.yaml"), filepath.Join(unchecked, ".golangci.yaml"))
	writeNested(t, filepath.Join(unchecked, "go.mod"), "module unchecked\n\ngo 1.26\n")
	writeNested(t, filepath.Join(unchecked, "unchecked.go"), "package unchecked\n\nimport \"os\"\n\nfunc Forget(path string) error {\n\tfile, err := os.Create(path)\n\tif err != nil {\n\t\treturn err\n\t}\n\tfile.Close()\n\treturn nil\n}\n")

	out, code := runMake(t, unchecked, "lint")
	if code == 0 {
		t.Fatalf("make lint passed against a tree that drops the error a close returns:\n%s", out)
	}
	if !strings.Contains(out, "errcheck") {
		t.Errorf("what a contributor reads does not name the analyser that would have caught the dropped error:\n%s", out)
	}
	if !strings.Contains(out, "unchecked.go") {
		t.Errorf("what a contributor reads does not name the file that drops the error:\n%s", out)
	}
}

func copyInto(t *testing.T, from, to string) {
	t.Helper()

	held, err := os.ReadFile(from)
	if err != nil {
		t.Fatalf("reading %s: %v", from, err)
	}
	writeNested(t, to, string(held))
}

type moduleFile struct {
	Go        string
	Toolchain string
}

func TestTheReleaserBuildsUnderTheToolchainAVerificationRunInstallsFromGoMod(t *testing.T) {
	root := source.Root(t)

	pinned := releaserPinnedBy(t, root)
	releaser := moduleFileAt(t, downloadedModuleFile(t, pinned))
	module := moduleFileAt(t, filepath.Join(root, "go.mod"))

	installed := lowestToolchainSetupGoInstallsFor(module)
	asked := "go" + releaser.Go
	if version.Compare(asked, installed) > 0 {
		t.Errorf("the Makefile pins %s, whose go.mod asks for %s, and a verification run under GOTOOLCHAIN=local may be running %s, the lowest toolchain go.mod lets setup-go install, so go run cannot build the releaser there", pinned, asked, installed)
	}
}

func lowestToolchainSetupGoInstallsFor(module moduleFile) string {
	if module.Toolchain != "" {
		return module.Toolchain
	}
	stated := "go" + module.Go
	if version.Lang(stated) == stated {
		return stated + ".0"
	}
	return stated
}

func releaserPinnedBy(t *testing.T, root string) string {
	t.Helper()

	planned, code := runMake(t, root, "-n", "release-snapshot")
	if code != 0 {
		t.Fatalf("make -n release-snapshot exited %d: %s", code, planned)
	}
	arguments := strings.Fields(planned)
	for position := range len(arguments) - 2 {
		if arguments[position] == "go" && arguments[position+1] == "run" && strings.Contains(arguments[position+2], "@") {
			return arguments[position+2]
		}
	}
	t.Fatalf("make release-snapshot runs no pinned releaser through go run, so there is no pin to read:\n%s", planned)
	return ""
}

func downloadedModuleFile(t *testing.T, pinned string) string {
	t.Helper()

	command := exec.Command("go", "mod", "download", "-json", pinned)
	command.Dir = t.TempDir()
	command.Env = append(os.Environ(), source.Toolchain()...)

	var out, failures bytes.Buffer
	command.Stdout = &out
	command.Stderr = &failures
	if err := command.Run(); err != nil {
		t.Fatalf("fetching the go.mod of %s, which make release-snapshot fetches too: %v: %s%s", pinned, err, out.String(), failures.String())
	}

	var downloaded struct{ GoMod string }
	if err := json.Unmarshal(out.Bytes(), &downloaded); err != nil || downloaded.GoMod == "" {
		t.Fatalf("go mod download named no go.mod for %s (%v): %s", pinned, err, out.String())
	}
	return downloaded.GoMod
}

func moduleFileAt(t *testing.T, path string) moduleFile {
	t.Helper()

	command := exec.Command("go", "mod", "edit", "-json", path)
	command.Env = append(os.Environ(), source.Toolchain()...)

	var out, failures bytes.Buffer
	command.Stdout = &out
	command.Stderr = &failures
	if err := command.Run(); err != nil {
		t.Fatalf("reading %s: %v: %s", path, err, failures.String())
	}

	var read moduleFile
	if err := json.Unmarshal(out.Bytes(), &read); err != nil {
		t.Fatalf("reading what %s states: %v", path, err)
	}
	if read.Go == "" {
		t.Fatalf("%s states no go directive, so there is no toolchain to compare", path)
	}
	return read
}

const endToEndPackage = "./internal/e2e"

func TestEveryPackageButTheEndToEndOneRunsWithTheRaceDetector(t *testing.T) {
	planned, code := runMake(t, source.Root(t), "-n", "test")
	if code != 0 {
		t.Fatalf("make -n test exited %d: %s", code, planned)
	}

	endToEndRuns := 0
	for line := range strings.SplitSeq(planned, "\n") {
		if !strings.Contains(line, "go test") {
			continue
		}
		fields := strings.Fields(line)
		racing := slices.Contains(fields, "-race")
		if fields[len(fields)-1] == endToEndPackage {
			endToEndRuns++
			if racing {
				t.Errorf("make test runs %q with the race detector, and the code it guards runs in the spawned binaries, which are not built with it", line)
			}
			continue
		}
		if !racing {
			t.Errorf("make test runs %q without -race, and only %s may go without it", line, endToEndPackage)
		}
		if strings.Contains(line, "./...") || strings.Contains(line, "go list") {
			if !strings.Contains(line, "grep -v") || !strings.Contains(line, "internal/e2e") {
				t.Errorf("make test runs %q, which reaches %s under -race instead of leaving it to its own line", line, endToEndPackage)
			}
		}
	}
	if endToEndRuns != 1 {
		t.Errorf("make test runs %s %d times, want exactly one run without -race", endToEndPackage, endToEndRuns)
	}
}

const developmentTag = "agoradev"

var declaredTest = regexp.MustCompile(`(?m)^func (Test\w+)\(`)

type taggedLine struct {
	pattern  string
	runs     *regexp.Regexp
	packages map[string]bool
}

func (line taggedLine) named() string {
	named := []string{}
	for _, held := range slices.Sorted(maps.Keys(line.packages)) {
		named = append(named, "./"+held)
	}
	return strings.Join(named, " ")
}

func theTaggedLine(t *testing.T, planned string) taggedLine {
	t.Helper()

	for line := range strings.SplitSeq(planned, "\n") {
		fields := strings.Fields(line)
		tagged := slices.Contains(fields, "-tags") && slices.Contains(fields, developmentTag)
		if !strings.Contains(line, "go test") || !tagged {
			continue
		}
		read := taggedLine{packages: map[string]bool{}}
		for index, field := range fields {
			if field == "-run" && index+1 < len(fields) {
				read.pattern = strings.Trim(fields[index+1], "'\"")
			}
			if strings.HasPrefix(field, "./") {
				read.packages[filepath.Clean(field)] = true
			}
		}
		if read.pattern == "" || len(read.packages) == 0 {
			t.Fatalf("make test runs %q, which names no -run pattern or no package, so this check cannot tell what it runs", line)
		}
		read.runs = regexp.MustCompile(read.pattern)
		return read
	}
	t.Fatalf("make test runs no go test with the %s tag, so the tests behind that tag run nowhere:\n%s", developmentTag, planned)
	return taggedLine{}
}

func isBehindTheDevelopmentTag(t *testing.T, path string, held []byte) bool {
	t.Helper()

	for line := range strings.SplitSeq(string(held), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || (strings.HasPrefix(trimmed, "//") && !constraint.IsGoBuild(trimmed)) {
			continue
		}
		if !constraint.IsGoBuild(trimmed) {
			return false
		}
		expression, err := constraint.Parse(trimmed)
		if err != nil {
			t.Fatalf("reading the build constraint of %s: %v", path, err)
		}
		builtWith := expression.Eval(func(tag string) bool { return true })
		builtWithout := expression.Eval(func(tag string) bool { return tag != developmentTag })
		return builtWith && !builtWithout
	}
	return false
}

func TestEveryTestUnderTheDevelopmentTagIsOneTheTaggedLineRuns(t *testing.T) {
	root := source.Root(t)

	planned, code := runMake(t, root, "-n", "test")
	if code != 0 {
		t.Fatalf("make -n test exited %d: %s", code, planned)
	}
	tagged := theTaggedLine(t, planned)

	checked := 0
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walked error) error {
		if walked != nil {
			return walked
		}
		if entry.IsDir() {
			if name := entry.Name(); name == ".git" || name == "node_modules" || name == "bin" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		held, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !isBehindTheDevelopmentTag(t, path, held) {
			return nil
		}
		relative, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			return err
		}
		if !tagged.packages[filepath.Clean(relative)] {
			t.Errorf("%s sits behind the %s tag in ./%s, and the tagged line of make test runs only %v, so its tests run nowhere", path, developmentTag, relative, tagged.named())
		}
		for _, declared := range declaredTest.FindAllStringSubmatch(string(held), -1) {
			checked++
			if !tagged.runs.MatchString(declared[1]) {
				t.Errorf("%s holds %s behind the %s tag, and the tagged line of make test runs only %q, so it runs nowhere", path, declared[1], developmentTag, tagged.pattern)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("reading the tests behind the %s tag: %v", developmentTag, err)
	}
	if checked == 0 {
		t.Fatalf("no test sits behind the %s tag, so this check reads nothing", developmentTag)
	}
}
