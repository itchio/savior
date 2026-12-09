package filesource_test

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/itchio/savior"
	"github.com/itchio/savior/filesource"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type trackingFile struct {
	*os.File
	closed int
}

func (f *trackingFile) Close() error {
	f.closed++
	return f.File.Close()
}

func TestFromFileOwnsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data")
	require.NoError(t, os.WriteFile(path, []byte("hello world"), 0o644))

	osf, err := os.Open(path)
	require.NoError(t, err)
	f := &trackingFile{File: osf}

	s, err := filesource.FromFile(f)
	require.NoError(t, err)
	assert.EqualValues(t, 11, s.Size())

	buf := make([]byte, 5)
	_, err = io.ReadFull(s, buf)
	require.NoError(t, err)
	assert.Equal(t, "hello", string(buf))

	require.NoError(t, s.Close())
	assert.Equal(t, 1, f.closed)
}

func TestFromFilePausedReadsAfterResume(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data")
	require.NoError(t, os.WriteFile(path, []byte("hello world"), 0o644))

	osf, err := os.Open(path)
	require.NoError(t, err)

	s := filesource.FromFilePaused(osf)
	defer s.Close()

	_, err = s.Resume(nil)
	require.NoError(t, err)
	rest, err := io.ReadAll(s)
	require.NoError(t, err)
	assert.Equal(t, "hello world", string(rest))
}

type failingSeekFile struct {
	trackingFile
}

func (f *failingSeekFile) Seek(offset int64, whence int) (int64, error) {
	return 0, errors.New("seek failed")
}

func TestFromFileClosesFileWhenResumeFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data")
	require.NoError(t, os.WriteFile(path, []byte("hello world"), 0o644))

	osf, err := os.Open(path)
	require.NoError(t, err)
	f := &failingSeekFile{trackingFile{File: osf}}

	s, err := filesource.FromFile(f)
	assert.Nil(t, s)
	assert.ErrorContains(t, err, "seek failed")
	assert.Equal(t, 1, f.closed)
}

func TestFromFilePausedIsPausedAndOwnsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data")
	require.NoError(t, os.WriteFile(path, []byte("hello world"), 0o644))

	osf, err := os.Open(path)
	require.NoError(t, err)
	f := &trackingFile{File: osf}

	s := filesource.FromFilePaused(f)
	_, err = s.Read(make([]byte, 1))
	assert.ErrorIs(t, err, savior.ErrUninitializedSource)

	require.NoError(t, s.Close())
	assert.Equal(t, 1, f.closed)
}
