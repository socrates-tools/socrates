package dispatcher_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	rootpackage "github.com/socrates-tools/socrates"
	"github.com/socrates-tools/socrates/internal/convention"
	"github.com/socrates-tools/socrates/internal/exit"
	"github.com/socrates-tools/socrates/internal/state"
	"github.com/socrates-tools/socrates/internal/testing/inprocess"
	"github.com/socrates-tools/socrates/internal/testing/source"
)

func TestWhatItPrintsNamesTheTool(t *testing.T) {
	inprocess.Outside(t)

	refused := socrates(t, "kaboom")
	if refused.Code != exit.Unusable {
		t.Fatalf("an unknown command was refused with %d, want %d: %s", refused.Code, exit.Unusable, refused.Failures)
	}
	if !strings.Contains(refused.Failures, convention.Suite) {
		t.Errorf("what it printed does not name %s: %q", convention.Suite, refused.Failures)
	}

	helped := socrates(t, "--help")
	if helped.Code != 0 {
		t.Fatalf("--help exited %d: %s", helped.Code, helped.Failures)
	}
	if !strings.Contains(helped.Out, convention.Suite) {
		t.Errorf("what --help printed does not name %s: %q", convention.Suite, helped.Out)
	}

	for _, said := range strings.Fields(refused.Out + refused.Failures + helped.Out + helped.Failures) {
		if said == convention.Repository || said == "scrat" {
			t.Errorf("what it printed offers %q, and that name was retired: run %s instead", said, convention.Suite)
		}
	}
}

func TestTheTopLevelOffersNothingAWorkflowOwns(t *testing.T) {
	inprocess.Outside(t)

	for _, arguments := range [][]string{
		{"begin"},
		{"serve"},
		{"poll"},
		{"status"},
		{"findings"},
	} {
		result := socrates(t, arguments...)
		if result.Code != exit.Unusable {
			t.Errorf("socrates %s exited %d, want the usage code: %s%s", strings.Join(arguments, " "), result.Code, result.Out, result.Failures)
		}
		if strings.TrimSpace(result.Out) != "" {
			t.Errorf("socrates %s printed %q, so something started", strings.Join(arguments, " "), result.Out)
		}
		if !strings.Contains(result.Failures, arguments[0]) {
			t.Errorf("the refusal does not name %q: %s", arguments[0], result.Failures)
		}
	}

	runs, err := state.Runs()
	if err != nil {
		t.Fatalf("locating the runs: %v", err)
	}
	if entries, err := os.ReadDir(runs); err == nil && len(entries) != 0 {
		t.Errorf("a top-level workflow verb started a run: %v", entries)
	}
}

func TestSocratesVersionTakesNoArguments(t *testing.T) {
	inprocess.Outside(t)

	result := socrates(t, "version", "the one I installed on Tuesday")
	if result.Code != exit.Unusable {
		t.Errorf("socrates version with an argument exited %d, want %d: %s", result.Code, exit.Unusable, result.Failures)
	}
	if !strings.Contains(result.Failures, "the one I installed on Tuesday") {
		t.Errorf("the refusal does not name the argument: %s", result.Failures)
	}
	if strings.TrimSpace(result.Out) != "" {
		t.Errorf("socrates version printed a version for a usage error:\n%s", result.Out)
	}
}

func theTermsTheRepositoryHolds(t *testing.T) string {
	t.Helper()

	var held strings.Builder
	for _, named := range []string{convention.LicenceFile, convention.NoticeFile} {
		content, err := os.ReadFile(filepath.Join(source.Root(t), named))
		if err != nil {
			t.Fatalf("reading %s: %v", named, err)
		}
		held.Write(content)
	}
	return held.String()
}

func TestPrintingTheTermsRefusesAnArgument(t *testing.T) {
	inprocess.Outside(t)

	result := socrates(t, "licences", "NOTICE")
	if result.Code == exit.NothingAsked {
		t.Fatalf("socrates licences NOTICE exited 0:\n%s", result.Out)
	}
	if !strings.Contains(result.Failures, `"NOTICE"`) {
		t.Errorf("socrates licences NOTICE does not name the argument it refused:\n%s", result.Failures)
	}
}

func TestTheBinaryPrintsTheLicenceAndTheNoticeItCarries(t *testing.T) {
	want := theTermsTheRepositoryHolds(t)
	inprocess.Outside(t)

	for _, spelled := range []string{"licences", "licenses"} {
		result := socrates(t, spelled)
		if result.Code != 0 {
			t.Fatalf("socrates %s exited %d: %s", spelled, result.Code, result.Failures)
		}
		if result.Out != want {
			t.Errorf("socrates %s does not print %s and then %s as the repository holds them", spelled, convention.LicenceFile, convention.NoticeFile)
		}
	}
	if rootpackage.Licence+rootpackage.Notice != want {
		t.Error("what the root package embeds is not what the repository holds")
	}
}
