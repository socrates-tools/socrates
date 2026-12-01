package basefile_test

import (
	"context"
	"strings"
	"testing"

	"github.com/socrates-tools/socrates/internal/testing/gitrepo"
	"github.com/socrates-tools/socrates/review/basefile"
)

const aPath = "docs/a-file-at-the-base.md"

func TestTheFileIsReadAtTheBaseCommit(t *testing.T) {
	repository := gitrepo.New(t)
	repository.Write(aPath, "what the base says\n")
	base := repository.Commit("a file")
	repository.Write(aPath, "what the change says\n")

	read := at(t, repository, base)

	if !strings.Contains(read.Text, "what the base says") {
		t.Errorf("the file read at the base answered %q", read.Text)
	}
	if strings.Contains(read.Text, "what the change says") {
		t.Errorf("the file read at the base carried what the change said: %q", read.Text)
	}
}

func TestAFileHoldingNothing(t *testing.T) {
	repository := gitrepo.New(t)
	repository.Write(aPath, "\n   \n\t\n")
	base := repository.Commit("a file holding nothing")

	if read := at(t, repository, base); read.Text != "" {
		t.Errorf("a file holding only whitespace answered %q, and there is nothing there to tell a reviewer", read.Text)
	}
}

func TestARepositoryWithNoFile(t *testing.T) {
	repository := gitrepo.New(t)
	base := repository.Head()

	read, err := basefile.At(context.Background(), repository.Root, base, aPath, 0)
	if err != nil {
		t.Fatalf("a repository with no file answered an error: %v", err)
	}
	if read.Text != "" {
		t.Errorf("a repository with no file answered %q", read.Text)
	}
	if read.AtTheBase {
		t.Error("a repository with no file reads as one whose base carries a file")
	}
	if outcome := read.Reached(nil); outcome != basefile.None {
		t.Errorf("a repository with no file reached %q, want %q", outcome, basefile.None)
	}
}

func TestAFileOverTheCeilingIsNotCarried(t *testing.T) {
	repository := gitrepo.New(t)
	oversized := strings.Repeat("a convention nobody needs stated twice\n", 1+basefile.DefaultCeiling/38)
	repository.Write(aPath, oversized)
	base := repository.Commit("a file over the ceiling")

	if len(oversized) <= basefile.DefaultCeiling {
		t.Fatalf("the file built for this test is %d bytes, which is not over the %d byte ceiling", len(oversized), basefile.DefaultCeiling)
	}

	read := at(t, repository, base)
	if read.Text != "" {
		t.Errorf("a file over the ceiling answered %d bytes of text", len(read.Text))
	}
	if !read.TooLarge {
		t.Error("a file over the ceiling does not read as one")
	}
	if read.Size != int64(len(oversized)) {
		t.Errorf("the file reads as %d bytes, and it is %d on disk", read.Size, len(oversized))
	}
	if outcome := read.Reached(nil); outcome != basefile.OverTheCeiling {
		t.Errorf("a file over the ceiling reached %q, want %q", outcome, basefile.OverTheCeiling)
	}
}

func TestAFileAtTheCeilingIsCarriedWhole(t *testing.T) {
	repository := gitrepo.New(t)
	exact := strings.Repeat("x", basefile.DefaultCeiling)
	repository.Write(aPath, exact)
	base := repository.Commit("a file at the ceiling")

	read := at(t, repository, base)
	if len(read.Text) != basefile.DefaultCeiling {
		t.Errorf("a file of exactly the ceiling was carried as %d bytes, want %d", len(read.Text), basefile.DefaultCeiling)
	}
}

func TestOneByteOverTheCeilingIsNotCarried(t *testing.T) {
	repository := gitrepo.New(t)
	repository.Write(aPath, strings.Repeat("x", basefile.DefaultCeiling+1))
	base := repository.Commit("a file one byte over the ceiling")

	if read := at(t, repository, base); read.Text != "" {
		t.Error("a file one byte over the ceiling was carried")
	}
}

func TestTheCeilingIsMeasuredBeforeNeutralisation(t *testing.T) {
	repository := gitrepo.New(t)
	collapsible := strings.Repeat(strings.Repeat(" ", 64)+"a line neutralisation collapses\n", 1+basefile.DefaultCeiling/96)
	repository.Write(aPath, collapsible)
	base := repository.Commit("a file that only crosses the ceiling before it is neutralised")

	if len(collapsible) <= basefile.DefaultCeiling {
		t.Fatalf("the file built for this test is %d bytes, which is not over the %d byte ceiling", len(collapsible), basefile.DefaultCeiling)
	}

	if read := at(t, repository, base); read.Text != "" {
		t.Error("a file over the ceiling was carried because neutralisation would have brought it under one")
	}
}

func TestAFileOnlyInTheChangeIsReachedAsSuch(t *testing.T) {
	repository := gitrepo.New(t)
	base := repository.Head()
	repository.Write(aPath, "what the change says\n")

	read := at(t, repository, base)
	if read.Text != "" {
		t.Errorf("a file the base does not carry answered %q", read.Text)
	}
	if outcome := read.Reached([]string{aPath}); outcome != basefile.OnlyInTheChange {
		t.Errorf("a file only in the change reached %q, want %q", outcome, basefile.OnlyInTheChange)
	}
}

func TestAFileAtTheBaseIsReachedAsCarried(t *testing.T) {
	repository := gitrepo.New(t)
	repository.Write(aPath, "one convention\n")
	base := repository.Commit("a file")

	read := at(t, repository, base)
	if outcome := read.Reached([]string{aPath}); outcome != basefile.Carried {
		t.Errorf("a file at the base that the change also touches reached %q, want %q", outcome, basefile.Carried)
	}
}

func at(t *testing.T, repository *gitrepo.Repository, base string) basefile.File {
	t.Helper()

	read, err := basefile.At(context.Background(), repository.Root, base, aPath, 0)
	if err != nil {
		t.Fatalf("reading the file at %s: %v", base, err)
	}
	return read
}

func TestAStatedCeilingIsWhatTheFileIsHeldTo(t *testing.T) {
	repository := gitrepo.New(t)
	held := strings.Repeat("a convention\n", 200)
	repository.Write(aPath, held)
	base := repository.Commit("a file between two ceilings")

	if len(held) >= basefile.DefaultCeiling {
		t.Fatalf("the file built for this test is %d bytes, and it has to be under the %d byte default", len(held), basefile.DefaultCeiling)
	}

	under, err := basefile.At(context.Background(), repository.Root, base, aPath, int64(len(held)-1))
	if err != nil {
		t.Fatalf("reading the file under a stated ceiling: %v", err)
	}
	if !under.TooLarge {
		t.Error("a file over the stated ceiling was carried, and the default is what held it")
	}

	over, err := basefile.At(context.Background(), repository.Root, base, aPath, int64(len(held)))
	if err != nil {
		t.Fatalf("reading the file at a stated ceiling: %v", err)
	}
	if over.TooLarge {
		t.Error("a file exactly at the stated ceiling was not carried")
	}
}

func TestAnUnstatedCeilingIsTheDefault(t *testing.T) {
	repository := gitrepo.New(t)
	repository.Write(aPath, strings.Repeat("x", basefile.DefaultCeiling+1))
	base := repository.Commit("a file over the default")

	read := at(t, repository, base)
	if read.Ceiling != basefile.DefaultCeiling {
		t.Errorf("an unstated ceiling read as %d, want the default %d", read.Ceiling, basefile.DefaultCeiling)
	}
	if !read.TooLarge {
		t.Error("a file over the default ceiling was carried when nothing stated a ceiling")
	}
}

func TestAFileCarriesItsPathSoReachedNeedsNoPathBeside(t *testing.T) {
	repository := gitrepo.New(t)
	base := repository.Head()
	repository.Write(aPath, "what the change says\n")

	read := at(t, repository, base)
	if read.Path != aPath {
		t.Errorf("the file reads as %q, want the path it was read at, %q", read.Path, aPath)
	}
	if outcome := read.Reached([]string{"docs/another-file.md"}); outcome != basefile.None {
		t.Errorf("a change touching another file reached %q, want %q", outcome, basefile.None)
	}
}

func TestTwoFilesAreEachHeldToTheCeilingOnTheirOwn(t *testing.T) {
	repository := gitrepo.New(t)
	half := strings.Repeat("x", 600)
	repository.Write("docs/one.md", half)
	repository.Write("docs/other.md", half)
	base := repository.Commit("two files that are over a ceiling together and under it apart")

	for _, path := range []string{"docs/one.md", "docs/other.md"} {
		read, err := basefile.At(context.Background(), repository.Root, base, path, 1000)
		if err != nil {
			t.Fatalf("reading %s: %v", path, err)
		}
		if read.TooLarge || read.Text == "" {
			t.Errorf("%s of 600 bytes was not carried under a ceiling of 1000, so a file was held to a budget the other spent", path)
		}
	}
}

func TestAFileAtTheBaseThatTheChangeTouchesIsAmendedAndOneItDoesNotTouchIsNot(t *testing.T) {
	repository := gitrepo.New(t)
	repository.Write(aPath, "one convention\n")
	base := repository.Commit("a file")

	read := at(t, repository, base)
	if !read.Amended([]string{aPath}) {
		t.Error("a file at the base that the change touches does not read as amended")
	}
	if read.Amended([]string{"docs/another-file.md"}) {
		t.Error("a file the change does not touch reads as amended")
	}
	if read.Amended(nil) {
		t.Error("a change touching nothing amends the file")
	}
}

func TestAFileNotAtTheBaseIsNotAmendedByTheChangeThatAddsIt(t *testing.T) {
	repository := gitrepo.New(t)
	base := repository.Head()
	repository.Write(aPath, "what the change says\n")

	if at(t, repository, base).Amended([]string{aPath}) {
		t.Error("a file the base does not carry reads as amended rather than added")
	}
}

func TestAFileAtTheBaseThatTheReviewedCommitLacksIsRemovedAndOneItKeepsIsNot(t *testing.T) {
	repository := gitrepo.New(t)
	repository.Write(aPath, "one convention\n")
	base := repository.Commit("a file")
	repository.Write("docs/another-file.md", "something else\n")
	kept := repository.Commit("another file")
	repository.Delete(aPath)
	removed := repository.Commit("remove the file")

	read := at(t, repository, base)

	gone, err := read.Removed(context.Background(), repository.Root, removed)
	if err != nil {
		t.Fatalf("asking whether the file is removed: %v", err)
	}
	if !gone {
		t.Error("a file the reviewed commit lacks does not read as removed")
	}

	gone, err = read.Removed(context.Background(), repository.Root, kept)
	if err != nil {
		t.Fatalf("asking whether the file is removed: %v", err)
	}
	if gone {
		t.Error("a file the reviewed commit keeps reads as removed")
	}
}

func TestAFileNotAtTheBaseIsNotRemovedByAnyCommit(t *testing.T) {
	repository := gitrepo.New(t)
	base := repository.Head()
	repository.Write(aPath, "what the change says\n")
	added := repository.Commit("add the file")

	gone, err := at(t, repository, base).Removed(context.Background(), repository.Root, added)
	if err != nil {
		t.Fatalf("asking whether the file is removed: %v", err)
	}
	if gone {
		t.Error("a file the base does not carry reads as removed")
	}
}
