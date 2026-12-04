package gitutil

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

// TestTheSparseMarkIsFoundWhereverItFalls: hashIndex reads the index in
// pieces of indexPiece bytes, and finds the sparse index's mark wherever it
// lies, split across two pieces included, and hashes every byte as one read
// would; a file without the mark is not sparse.
func TestTheSparseMarkIsFoundWhereverItFalls(t *testing.T) {
	dir := t.TempDir()
	for _, at := range []int{0, 100, indexPiece - len(sparseIndexMark), indexPiece - 7, indexPiece - 4, indexPiece - 1, indexPiece, 2*indexPiece - 3, -1} {
		data := bytes.Repeat([]byte{'x'}, 3*indexPiece)
		if at >= 0 {
			copy(data[at:], sparseIndexMark)
		}
		path := filepath.Join(dir, "index")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		sum, _, sparse, ok := hashIndex(path)
		if !ok || sum != sha256.Sum256(data) {
			t.Fatalf("mark at %d: hashIndex = %x, %v; want the file's own hash", at, sum, ok)
		}
		if sparse != (at >= 0) {
			t.Errorf("mark at %d (pieces of %d bytes): sparse = %v, want %v", at, indexPiece, sparse, at >= 0)
		}
	}
}

// TestTheSparseMarkIsFoundWhateverTheReadsGive: hashPieces finds the mark
// at every offset when each read gives one byte, or three, or a buffer's
// worth, so a piece shorter than the mark is carried into the next.
func TestTheSparseMarkIsFoundWhateverTheReadsGive(t *testing.T) {
	readers := []struct {
		name string
		wrap func(io.Reader) io.Reader
		buf  int
	}{
		{"one byte a read", iotest.OneByteReader, 16},
		{"three bytes a read", func(r io.Reader) io.Reader { return r }, 3},
		{"five bytes a read", func(r io.Reader) io.Reader { return r }, 5},
		{"sixteen bytes a read", func(r io.Reader) io.Reader { return r }, 16},
	}
	for _, rd := range readers {
		for at := -1; at <= 24; at++ {
			data := bytes.Repeat([]byte{'x'}, 32)
			if at >= 0 {
				copy(data[at:], sparseIndexMark)
			}
			sum, sparse, ok := hashPieces(rd.wrap(bytes.NewReader(data)), make([]byte, rd.buf))
			if !ok || sum != sha256.Sum256(data) {
				t.Fatalf("%s, mark at %d: hashPieces = %x, %v; want the data's own hash", rd.name, at, sum, ok)
			}
			if sparse != (at >= 0) {
				t.Errorf("%s, mark at %d: sparse = %v, want %v", rd.name, at, sparse, at >= 0)
			}
		}
	}
}

// TestAnIndexReadThatFailsOrRunsPastTheCapGivesNoHash: a read that fails
// after giving data, and a reader that gives one byte past trackedIndexCap,
// each give no hash, so no key; a reader that gives the cap exactly does.
func TestAnIndexReadThatFailsOrRunsPastTheCapGivesNoHash(t *testing.T) {
	// The error comes once, then EOF, so a hashPieces that ignored it would
	// end and fail this test rather than read on until the package's timeout.
	failing := io.MultiReader(bytes.NewReader([]byte("DIRC")), &failOnce{err: errors.New("the disk went away")})
	if _, _, ok := hashPieces(failing, make([]byte, 16)); ok {
		t.Error("a read that failed after giving data gave a hash; want none")
	}
	for _, tc := range []struct {
		name string
		size int64
		ok   bool
	}{
		{"the cap exactly", trackedIndexCap, true},
		{"one byte past the cap", trackedIndexCap + 1, false},
	} {
		if _, _, ok := hashPieces(io.LimitReader(endless{}, tc.size), make([]byte, indexPiece)); ok != tc.ok {
			t.Errorf("%s: hashPieces ok = %v, want %v", tc.name, ok, tc.ok)
		}
	}
}

// failOnce is a reader whose first read fails with err and whose every
// later read gives io.EOF.
type failOnce struct {
	err  error
	done bool
}

func (r *failOnce) Read([]byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}
	r.done = true
	return 0, r.err
}

// endless is a reader that never ends, giving 'x' for every byte.
type endless struct{}

func (endless) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'x'
	}
	return len(p), nil
}

// TestAListingPastTheCapIsAnsweredAndNotKept: a listing whose paths hold more
// than trackedListingCap bytes is given to the caller and asked of git again
// next time; one within it is kept.
func TestAListingPastTheCapIsAnsweredAndNotKept(t *testing.T) {
	c := &kept[int, int, []string]{max: 4, slot: func(k int) int { return k }, fits: trackedListings.fits}
	key := func() (int, bool) { return 1, true }
	for _, tc := range []struct {
		name    string
		listing []string
		asked   int
	}{
		{"within the cap", []string{strings.Repeat("a", trackedListingCap/2), strings.Repeat("b", trackedListingCap/2)}, 1},
		{"past the cap", []string{strings.Repeat("a", trackedListingCap/2), strings.Repeat("b", trackedListingCap/2+1)}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c.m = nil
			asked := 0
			for range 2 {
				got, err := answerKept(c, key, func() ([]string, error) { asked++; return tc.listing, nil })
				if err != nil || len(got) != len(tc.listing) {
					t.Fatalf("answerKept = %d paths, %v; want the listing given", len(got), err)
				}
			}
			if asked != tc.asked {
				t.Errorf("asked %d times for two answers; want %d", asked, tc.asked)
			}
		})
	}
}
