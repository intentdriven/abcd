package gitutil

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestTheSparseMarkIsFoundWhereverItFalls: hashIndex reads the index in
// pieces of indexPiece bytes, and finds the sparse index's mark wherever it
// lies, split across two pieces included, and hashes every byte as one read
// would; a file without the mark is not sparse.
func TestTheSparseMarkIsFoundWhereverItFalls(t *testing.T) {
	dir := t.TempDir()
	for _, at := range []int{0, 100, indexPiece - len(sparseIndexMark), indexPiece - 4, indexPiece - 1, indexPiece, 2*indexPiece - 3, -1} {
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
