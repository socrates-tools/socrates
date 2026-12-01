package guidance

import (
	"context"

	"github.com/socrates-tools/socrates/review/basefile"
)

const Path = ".socrates/review-guide.md"

type Guide struct {
	basefile.File
}

func At(ctx context.Context, repositoryRoot, base string, stated int64) (Guide, error) {
	read, err := basefile.At(ctx, repositoryRoot, base, Path, stated)
	return Guide{File: read}, err
}
