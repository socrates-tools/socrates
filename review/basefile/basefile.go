package basefile

import (
	"context"
	"fmt"
	"slices"

	"github.com/socrates-tools/socrates/review/hygiene"
	"github.com/socrates-tools/socrates/review/snapshot"
)

const DefaultCeiling = 16 << 10

func ceiling(stated int64) int64 {
	if stated > 0 {
		return stated
	}
	return DefaultCeiling
}

type Outcome string

const (
	None            Outcome = "none"
	Carried         Outcome = "carried"
	OnlyInTheChange Outcome = "only-in-the-change"
	OverTheCeiling  Outcome = "over-the-ceiling"
)

type File struct {
	Path      string
	Text      string
	Size      int64
	Ceiling   int64
	AtTheBase bool
	TooLarge  bool
}

func At(ctx context.Context, repositoryRoot, base, path string, stated int64) (File, error) {
	held := ceiling(stated)

	size, present, err := snapshot.BlobSizeAt(ctx, repositoryRoot, base, path)
	if err != nil {
		return File{Path: path, Ceiling: held}, fmt.Errorf(readingTheFile, path, base, err)
	}
	if !present {
		return File{Path: path, Ceiling: held}, nil
	}
	if size > held {
		return File{Path: path, Size: size, Ceiling: held, AtTheBase: true, TooLarge: true}, nil
	}

	content, _, err := snapshot.FileAt(ctx, repositoryRoot, base, path)
	if err != nil {
		return File{Path: path, Ceiling: held}, fmt.Errorf(readingTheFile, path, base, err)
	}
	return File{Path: path, Text: hygiene.Neutralise(string(content)), Size: size, Ceiling: held, AtTheBase: true}, nil
}

func (f File) Reached(changed []string) Outcome {
	if f.TooLarge {
		return OverTheCeiling
	}
	if f.Text != "" {
		return Carried
	}
	if !f.AtTheBase && slices.Contains(changed, f.Path) {
		return OnlyInTheChange
	}
	return None
}

func (f File) Amended(changed []string) bool {
	return f.AtTheBase && slices.Contains(changed, f.Path)
}

func (f File) Removed(ctx context.Context, repositoryRoot, commit string) (bool, error) {
	if !f.AtTheBase {
		return false, nil
	}
	_, present, err := snapshot.BlobSizeAt(ctx, repositoryRoot, commit, f.Path)
	if err != nil {
		return false, fmt.Errorf(readingTheFileAt, f.Path, commit, err)
	}
	return !present, nil
}
