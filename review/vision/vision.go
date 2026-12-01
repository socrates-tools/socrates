package vision

import (
	"context"

	"github.com/socrates-tools/socrates/review/basefile"
)

const Path = "VISION.md"

type Vision struct {
	basefile.File
}

func At(ctx context.Context, repositoryRoot, base string, stated int64) (Vision, error) {
	read, err := basefile.At(ctx, repositoryRoot, base, Path, stated)
	return Vision{File: read}, err
}
