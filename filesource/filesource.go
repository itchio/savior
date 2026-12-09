package filesource

import (
	"context"

	"github.com/itchio/httpkit/eos"
	"github.com/itchio/httpkit/eos/option"
	"github.com/itchio/savior"
	"github.com/itchio/savior/seeksource"
)

// OpenPaused opens name with eos.Open and returns a source that hasn't been
// resumed yet. Closing the source closes the file.
func OpenPaused(ctx context.Context, name string, opts ...option.Option) (savior.FileSource, error) {
	f, err := eos.Open(ctx, name, opts...)
	if err != nil {
		return nil, err
	}
	return FromFilePaused(f), nil
}

// Open is OpenPaused, then resumes from the start.
func Open(ctx context.Context, name string, opts ...option.Option) (savior.FileSource, error) {
	f, err := eos.Open(ctx, name, opts...)
	if err != nil {
		return nil, err
	}
	return FromFile(f)
}

// FromFilePaused wraps an already-open file in a source that hasn't been
// resumed yet. The source takes ownership of f: closing it closes f.
func FromFilePaused(f eos.File) savior.FileSource {
	return &fileSource{
		SeekSource: seeksource.FromFile(f),
		f:          f,
	}
}

// FromFile is FromFilePaused, then resumes from the start. It takes
// ownership of f, and closes it if resuming fails.
func FromFile(f eos.File) (savior.FileSource, error) {
	s := FromFilePaused(f)
	if _, err := s.Resume(nil); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

type fileSource struct {
	savior.SeekSource

	f eos.File
}

func (fs *fileSource) Close() error {
	return fs.f.Close()
}
