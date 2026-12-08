package command_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/socrates-tools/socrates/internal/exit"
	skillkit "github.com/socrates-tools/socrates/internal/skill"
	"github.com/socrates-tools/socrates/internal/state"
	"github.com/socrates-tools/socrates/internal/testing/inprocess"
	"github.com/socrates-tools/socrates/review/agent"
	"github.com/socrates-tools/socrates/review/reviewer"
	"github.com/socrates-tools/socrates/review/runstate"
)

const theBranchesOwnWork = "package internal\n\nfunc Added(document string) int {\n\treturn len(document)\n}\n"

func TestAHostNamingNeitherHostIsRefusedBeforeASnapshotIsTaken(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Write("internal/added.go", "package internal\n")

	head := place.Repository.Head()
	status := place.Repository.Status()
	objects := place.Repository.Git("count-objects", "-v")

	result := review(t, "begin", "--host", "a-host-nobody-has")

	if result.Code != exit.Unusable {
		t.Fatalf("socrates review begin --host naming neither host exited %d, want the usage code: %s%s", result.Code, result.Out, result.Failures)
	}
	for _, named := range []string{"a-host-nobody-has", skillkit.ClaudeCode.Flag, skillkit.Codex.Flag} {
		if !strings.Contains(result.Failures, named) {
			t.Errorf("the refusal reads %q, without naming %s", result.Failures, named)
		}
	}
	if listed := names(t); len(listed) != 0 {
		t.Errorf("the refusal created the run directories %v", listed)
	}
	if now := place.Repository.Git("count-objects", "-v"); now != objects {
		t.Errorf("the refusal wrote objects into the repository, so a snapshot was taken:\n%s\nwant:\n%s", now, objects)
	}
	if now := place.Repository.Head(); now != head {
		t.Errorf("the refusal moved HEAD from %s to %s", head, now)
	}
	if now := place.Repository.Status(); now != status {
		t.Errorf("git status reads %q after the refusal, want %q", now, status)
	}
}

func TestNobodyToAskBesideNotMyChangeIsRefusedBeforeAnythingHappens(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Write("internal/added.go", "package internal\n")

	head := place.Repository.Head()
	status := place.Repository.Status()
	objects := place.Repository.Git("count-objects", "-v")

	result := review(t, "begin", "--nobody-to-ask", "--not-my-change")
	if result.Code != exit.Unusable {
		t.Fatalf("socrates review begin --nobody-to-ask --not-my-change exited %d, want the usage code: %s", result.Code, result.Failures)
	}
	for _, named := range []string{"--nobody-to-ask", "--not-my-change"} {
		if !strings.Contains(result.Failures, named) {
			t.Errorf("the refusal does not name %s: %s", named, result.Failures)
		}
	}

	if listed := names(t); len(listed) != 0 {
		t.Errorf("the refusal created the run directories %v", listed)
	}
	if now := place.Repository.Git("count-objects", "-v"); now != objects {
		t.Errorf("the refusal wrote objects into the repository, so a snapshot was taken:\n%s\nwant:\n%s", now, objects)
	}
	if now := place.Repository.Head(); now != head {
		t.Errorf("the refusal moved HEAD from %s to %s", head, now)
	}
	if now := place.Repository.Status(); now != status {
		t.Errorf("git status reads %q after the refusal, want %q", now, status)
	}
}

func TestABranchWithNothingAheadOfItsBaseIsNotCalledClean(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Git("switch", "--quiet", "--create", "feature")

	result := review(t, "begin", "--base", "main")
	if result.Code != exit.Unusable {
		t.Fatalf("reviewing a branch with nothing ahead of its base exited %d, want %d: %s\n%s", result.Code, exit.Unusable, result.Failures, result.Out)
	}
	for _, said := range []string{"nothing", "--base"} {
		if !strings.Contains(result.Failures, said) {
			t.Errorf("the refusal does not say %q, and a person reading it has to work out why nothing was reviewed: %s", said, result.Failures)
		}
	}
	if strings.Contains(result.Failures, string(runstate.Clean)) {
		t.Errorf("the refusal reads as a clean verdict: %s", result.Failures)
	}
	if listed := names(t); len(listed) != 0 {
		t.Errorf("a refused review left the runs %v behind, and a session acting on the state of one would read a pass", listed)
	}
}

func TestAWorkingTreeWithNothingInItIsNotCalledCleanEither(t *testing.T) {
	inprocess.Here(t)

	result := review(t, "begin")
	if result.Code != exit.Unusable {
		t.Fatalf("reviewing a working tree identical to its base exited %d, want %d: %s\n%s", result.Code, exit.Unusable, result.Failures, result.Out)
	}
	if listed := names(t); len(listed) != 0 {
		t.Errorf("a refused review left the runs %v behind", listed)
	}
}

func TestABaseNothingResolvesIsRefusedBeforeAnythingHappens(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Write("internal/added.go", theBranchesOwnWork)

	result := review(t, "begin", "--base", "origin/develop")
	if result.Code != exit.Unusable {
		t.Fatalf("reviewing against a base that does not resolve exited %d, want %d: %s\n%s", result.Code, exit.Unusable, result.Failures, result.Out)
	}
	if !strings.Contains(result.Failures, "origin/develop") {
		t.Errorf("the refusal does not name what was asked for: %s", result.Failures)
	}
	if listed := names(t); len(listed) != 0 {
		t.Errorf("a refused base left the runs %v behind", listed)
	}
}

func TestABaseWithNoCommonAncestorIsRefusedAndNamed(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Git("checkout", "--quiet", "--orphan", "unrelated")
	place.Repository.Write("unrelated.go", "package unrelated\n")
	place.Repository.Commit("a root commit sharing nothing with main")
	place.Repository.Write("internal/added.go", theBranchesOwnWork)

	result := review(t, "begin", "--base", "main")
	if result.Code != exit.Unusable {
		t.Fatalf("reviewing against a base with no common ancestor exited %d, want %d: %s\n%s", result.Code, exit.Unusable, result.Failures, result.Out)
	}
	if !strings.Contains(result.Failures, "main") {
		t.Errorf("the refusal does not name the base: %s", result.Failures)
	}
	if listed := names(t); len(listed) != 0 {
		t.Errorf("a refused base left the runs %v behind", listed)
	}
}

func TestAReviewInsideAReviewIsRefused(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Write("internal/added.go", "package internal\n")

	const outer = "20260819T041530Z-ee66fe34"
	t.Setenv(reviewer.RunMarker, outer)
	result := review(t, "begin")

	if result.Code != exit.Unusable {
		t.Fatalf("socrates review begin exited %d, want the usage code: %s%s", result.Code, result.Out, result.Failures)
	}
	if !strings.Contains(result.Failures, outer) {
		t.Errorf("the refusal reads %q, without naming the outer run", result.Failures)
	}
	if listed := names(t); len(listed) != 0 {
		t.Errorf("the refusal created the run directories %v", listed)
	}
}

func TestAnUnreadableConfigurationFileIsARefusalFromTheCommand(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Write("internal/added.go", "package internal\n")
	path := configurationAt(t)
	write(t, path, "roles: [not a mapping\n")

	result := review(t, "begin")
	if result.Code != exit.Unusable {
		t.Errorf("socrates review begin with a configuration file that does not parse exited %d, want 3", result.Code)
	}
	if !strings.Contains(result.Failures, path) {
		t.Errorf("the refusal does not name the file: %s", result.Failures)
	}
	if listed := names(t); len(listed) != 0 {
		t.Errorf("a run was started anyway: %v", listed)
	}
}

func TestAReviewerCLISocratesReviewWillNotDriveStillReports(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Write("internal/added.go", "package internal\n")
	unsupported := agent.Unsupported()[0].Name
	write(t, configurationAt(t), "reviewer_cli: "+unsupported+"\n")

	reported := review(t, "config")
	if reported.Code != exit.NothingAsked {
		t.Fatalf("socrates review config with %s configured exited %d: %s", unsupported, reported.Code, reported.Failures)
	}
	if !strings.Contains(reported.Out, "reviewer_cli") || !strings.Contains(reported.Out, unsupported) {
		t.Errorf("socrates review config does not report %s as the reviewer_cli:\n%s", unsupported, reported.Out)
	}

	refused := review(t, "begin")
	if refused.Code != exit.Unusable {
		t.Fatalf("socrates review begin with %s configured exited %d, want %d", unsupported, refused.Code, exit.Unusable)
	}
	if !strings.Contains(refused.Failures, unsupported) {
		t.Errorf("socrates review begin does not refuse %s by name: %s", unsupported, refused.Failures)
	}
	if listed := names(t); len(listed) != 0 {
		t.Errorf("a run was started with %s configured: %v", unsupported, listed)
	}
}

func TestAConfigurationFileThatWillNotParseIsRefusedByConfigToo(t *testing.T) {
	inprocess.Here(t)
	write(t, configurationAt(t), "roles: [not a mapping\n")

	result := review(t, "config")
	if result.Code != exit.Unusable {
		t.Fatalf("socrates review config with a file that does not parse exited %d, want %d", result.Code, exit.Unusable)
	}
	if !strings.Contains(result.Failures, configurationAt(t)) {
		t.Errorf("the refusal does not name the file: %s", result.Failures)
	}
	if strings.TrimSpace(result.Out) != "" {
		t.Errorf("socrates review config reported settings while the file will not parse:\n%s", result.Out)
	}
}

func TestASurfaceBlockLeftInReviewsFileIsRefusedByNamingAgorasFile(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Write("internal/added.go", "package internal\n")
	held := "diff_ceiling: 4096\nsurface:\n  bind: 127.0.0.1:18019\n"
	path := configurationAt(t)
	write(t, path, held)
	agoras := filepath.Join(place.Root, "agora", "config.yaml")

	for _, command := range []string{"config", "begin"} {
		result := review(t, command)
		if result.Code != exit.Unusable {
			t.Errorf("socrates review %s with a surface block in its file exited %d, want %d: %s%s", command, result.Code, exit.Unusable, result.Out, result.Failures)
		}
		for _, named := range []string{path, "surface", agoras} {
			if !strings.Contains(result.Failures, named) {
				t.Errorf("socrates review %s refuses without naming %s: %s", command, named, result.Failures)
			}
		}
	}

	if listed := names(t); len(listed) != 0 {
		t.Errorf("a run was begun while the file carried a surface block: %v", listed)
	}
	if after, err := os.ReadFile(path); err != nil || string(after) != held {
		t.Errorf("refusing the file rewrote it to %q, and it was written as %q", after, held)
	}
	if _, err := os.Stat(agoras); err == nil {
		t.Errorf("refusing the file wrote %s, and nothing moves a person's settings for them", agoras)
	}
}

func TestTheExceptionIsOneCommandWide(t *testing.T) {
	inprocess.Here(t)
	write(t, configurationAt(t), "reviewer_temperature: 0.5\n")

	for _, command := range []string{"config", "begin"} {
		result := review(t, command)
		if result.Code != exit.Unusable {
			t.Errorf("socrates review %s with a file socrates review cannot read exited %d, want %d", command, result.Code, exit.Unusable)
		}
		if !strings.Contains(result.Failures, configurationAt(t)) {
			t.Errorf("socrates review %s does not refuse by naming the file: %s", command, result.Failures)
		}
	}
}

func TestARelativeHomeIsRefused(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Write("internal/added.go", "package internal\n")

	relative := filepath.Join("somewhere", "below")
	t.Setenv(state.HomeVariable, relative)
	result := review(t, "begin")

	if result.Code != exit.Unusable {
		t.Fatalf("socrates review begin with a relative home exited %d, want the usage code %d: %s%s", result.Code, exit.Unusable, result.Out, result.Failures)
	}
	if !strings.Contains(result.Failures, state.HomeVariable) || !strings.Contains(result.Failures, relative) {
		t.Errorf("the refusal reads %q, without naming the variable and the path", result.Failures)
	}
	if _, err := os.Stat(filepath.Join(place.Repository.Root, relative)); err == nil {
		t.Errorf("socrates read the relative home as a path below the repository")
	}
	if _, err := os.Stat(filepath.Join(place.Root, "review", "runs")); err == nil {
		t.Errorf("a run was written to the default home anyway")
	}
}

func TestARunIsFoundBesideTheConfiguration(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Write("internal/added.go", "package internal\n")
	name := record(t, onDisk{repository: place.Repository.Root, state: runstate.Clean, findings: nothingFound})

	if _, err := os.Stat(filepath.Join(place.Root, "review", "runs", name)); err != nil {
		t.Fatalf("the run is not under socrates' home: %v", err)
	}

	beside := filepath.Join(place.Root, "review", "config.yaml")
	write(t, beside, "roles: [not a mapping\n")

	result := review(t, "begin")
	if result.Code != exit.Unusable {
		t.Fatalf("socrates review begin exited %d with a configuration file beside the runs that does not parse, want %d", result.Code, exit.Unusable)
	}
	if !strings.Contains(result.Failures, beside) {
		t.Errorf("the refusal reads %q, and the configuration socrates reads lives beside the runs at %s", result.Failures, beside)
	}
}

func TestTheAuthorsRationaleHasNoChannel(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Write("internal/added.go", "package internal\n")

	documented := review(t, "begin", "--help")
	if documented.Code != exit.NothingAsked {
		t.Fatalf("socrates review begin --help exited %d", documented.Code)
	}

	taking := flagsTakingAValue(documented.Out)
	if diff := cmp.Diff([]string{"--base", "--host", "--intent"}, taking); diff != "" {
		t.Errorf("the values a caller may supply differ (-want +got):\n%s\n%s", diff, documented.Out)
	}

	for _, invented := range []string{"--rationale", "--summary", "--notes", "--author-notes", "--session", "--reasoning"} {
		result := review(t, "begin", invented, "I refactored the parser and it all works")
		if result.Code == exit.NothingAsked {
			t.Errorf("socrates review begin %s was accepted", invented)
		}
		if !strings.Contains(result.Failures, invented) {
			t.Errorf("refusing %s does not name it: %s", invented, result.Failures)
		}
	}

	const positional = "I refactored the parser and it all works"
	result := review(t, "begin", positional)
	if result.Code == exit.NothingAsked {
		t.Error("socrates review begin accepted free text as a positional argument")
	}
	if !strings.Contains(result.Failures, positional) {
		t.Errorf("refusing a positional argument does not name what was refused: %s", result.Failures)
	}
	if listed := names(t); len(listed) != 0 {
		t.Errorf("a refused begin left the runs %v behind", listed)
	}
}

func flagsTakingAValue(documented string) []string {
	var taking []string

	for line := range strings.SplitSeq(documented, "\n") {
		fields := strings.Fields(line)
		for position, field := range fields {
			if !strings.HasPrefix(field, "--") || position+1 >= len(fields) {
				continue
			}
			switch fields[position+1] {
			case "string", "int", "duration", "stringArray", "stringSlice":
				taking = append(taking, field)
			}
		}
	}

	slices.Sort(taking)
	return taking
}

func TestNothingConfiguresThePath(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Write("internal/added.go", "package internal\n")

	for _, stated := range []string{
		"guidance_path: docs/review.md\n",
		"guidance:\n  path: docs/review.md\n",
		"review_guide: docs/review.md\n",
	} {
		write(t, configurationAt(t), stated)

		result := review(t, "begin")
		if result.Code != exit.Unusable {
			t.Errorf("a configuration stating %q exited %d, want %d", strings.TrimSpace(stated), result.Code, exit.Unusable)
		}
		named, _, _ := strings.Cut(strings.TrimSpace(stated), ":")
		if !strings.Contains(result.Failures, named) {
			t.Errorf("refusing %q does not name the field socrates does not have: %s", named, result.Failures)
		}
		if listed := names(t); len(listed) != 0 {
			t.Errorf("a run was started anyway: %v", listed)
		}
	}
}

func TestANegativeGuidanceCeilingIsRefused(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Write("internal/added.go", "package internal\n")
	write(t, configurationAt(t), "guidance_ceiling: -1\n")

	result := review(t, "begin")

	if result.Code != exit.Unusable {
		t.Errorf("a negative guidance ceiling exited %d, want %d", result.Code, exit.Unusable)
	}
	if !strings.Contains(result.Failures, "guidance_ceiling") {
		t.Errorf("refusing a negative guidance ceiling does not name it: %s", result.Failures)
	}
}

func TestNoSettingOfItsOwnHoldsTheVisionsCeiling(t *testing.T) {
	place := inprocess.Here(t)
	place.Repository.Write("internal/added.go", "package internal\n")

	listed := review(t, "config")
	if listed.Code != exit.NothingAsked {
		t.Fatalf("socrates review config exited %d: %s", listed.Code, listed.Failures)
	}
	if strings.Contains(listed.Out, "vision") {
		t.Errorf("socrates review config names a setting for the vision:\n%s", listed.Out)
	}

	write(t, configurationAt(t), "vision_ceiling: 100\n")
	refused := review(t, "begin")
	if refused.Code != exit.Unusable || !strings.Contains(refused.Failures, "vision_ceiling") {
		t.Errorf("a configuration stating a ceiling for the vision exited %d: %s", refused.Code, refused.Failures)
	}
}
