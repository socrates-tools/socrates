package vision_test

import (
	"context"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/testing/gitrepo"
	"github.com/socrates-tools/socrates/review/basefile"
	"github.com/socrates-tools/socrates/review/vision"
)

func TestTheVisionIsTheFileAtTheRepositoryRootAndIsReadAtTheBaseCommit(t *testing.T) {
	repository := gitrepo.New(t)
	repository.Write(vision.Path, "what the base refuses\n")
	base := repository.Commit("a vision")
	repository.Write(vision.Path, "what the change would rather refuse\n")

	read, err := vision.At(context.Background(), repository.Root, base, 0)
	if err != nil {
		t.Fatalf("reading the vision at %s: %v", base, err)
	}

	if vision.Path != "VISION.md" {
		t.Errorf("the vision is read at %q", vision.Path)
	}
	if read.Path != vision.Path {
		t.Errorf("the vision reads as %q", read.Path)
	}
	if !strings.Contains(read.Text, "what the base refuses") || strings.Contains(read.Text, "what the change would rather refuse") {
		t.Errorf("the vision read at the base answered %q", read.Text)
	}
}

func TestAVisionTheChangeAddsIsReachedAsOnlyInTheChange(t *testing.T) {
	repository := gitrepo.New(t)
	base := repository.Head()
	repository.Write(vision.Path, "what the change refuses\n")

	read, err := vision.At(context.Background(), repository.Root, base, 0)
	if err != nil {
		t.Fatalf("reading the vision: %v", err)
	}
	if outcome := read.Reached([]string{vision.Path}); outcome != basefile.OnlyInTheChange {
		t.Errorf("a vision only in the change reached %q, want %q", outcome, basefile.OnlyInTheChange)
	}
}

func TestAVisionIsHeldToTheStatedCeilingAndNotTheGuidesShare(t *testing.T) {
	repository := gitrepo.New(t)
	repository.Write(vision.Path, strings.Repeat("a refusal\n", 10))
	base := repository.Commit("a vision")

	read, err := vision.At(context.Background(), repository.Root, base, 20)
	if err != nil {
		t.Fatalf("reading the vision: %v", err)
	}
	if !read.TooLarge || read.Ceiling != 20 {
		t.Errorf("a vision over a stated ceiling of 20 read as too large %t at %d", read.TooLarge, read.Ceiling)
	}
}

func TestARepositoryWithNoVisionReachesNone(t *testing.T) {
	repository := gitrepo.New(t)
	read, err := vision.At(context.Background(), repository.Root, repository.Head(), 0)
	if err != nil {
		t.Fatalf("reading the vision: %v", err)
	}
	if outcome := read.Reached(nil); outcome != basefile.None {
		t.Errorf("a repository with no vision reached %q, want %q", outcome, basefile.None)
	}
}
