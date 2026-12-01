package guidance_test

import (
	"context"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/testing/gitrepo"
	"github.com/socrates-tools/socrates/review/basefile"
	"github.com/socrates-tools/socrates/review/guidance"
)

func TestTheGuideIsTheFileAtTheReviewGuidePath(t *testing.T) {
	repository := gitrepo.New(t)
	repository.Write(guidance.Path, "what the base says\n")
	base := repository.Commit("a guide")
	repository.Write(guidance.Path, "what the change says\n")

	read, err := guidance.At(context.Background(), repository.Root, base, 0)
	if err != nil {
		t.Fatalf("reading the guide at %s: %v", base, err)
	}

	if guidance.Path != ".socrates/review-guide.md" {
		t.Errorf("the guide is read at %q", guidance.Path)
	}
	if read.Path != guidance.Path {
		t.Errorf("the guide reads as %q", read.Path)
	}
	if !strings.Contains(read.Text, "what the base says") || strings.Contains(read.Text, "what the change says") {
		t.Errorf("the guide read at the base answered %q", read.Text)
	}
}

func TestAGuideTheChangeAddsIsReachedAsOnlyInTheChange(t *testing.T) {
	repository := gitrepo.New(t)
	base := repository.Head()
	repository.Write(guidance.Path, "what the change says\n")

	read, err := guidance.At(context.Background(), repository.Root, base, 0)
	if err != nil {
		t.Fatalf("reading the guide: %v", err)
	}
	if outcome := read.Reached([]string{guidance.Path}); outcome != basefile.OnlyInTheChange {
		t.Errorf("a guide only in the change reached %q, want %q", outcome, basefile.OnlyInTheChange)
	}
}

func TestAGuideIsHeldToTheStatedCeiling(t *testing.T) {
	repository := gitrepo.New(t)
	repository.Write(guidance.Path, strings.Repeat("a convention\n", 10))
	base := repository.Commit("a guide")

	read, err := guidance.At(context.Background(), repository.Root, base, 20)
	if err != nil {
		t.Fatalf("reading the guide: %v", err)
	}
	if !read.TooLarge || read.Ceiling != 20 {
		t.Errorf("a guide over a stated ceiling of 20 read as too large %t at %d", read.TooLarge, read.Ceiling)
	}
}
