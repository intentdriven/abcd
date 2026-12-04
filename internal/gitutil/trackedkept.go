package gitutil

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// Every state read a drive makes asks git what its working tree tracks
// (TrackedInTreeContext, through localtier), so a step that reads its state,
// its control file and its reservations starts one `ls-files` for each: in
// the loop package's tests a fifth to a quarter of every git started
// (iss-2610181757540736, iss-2612021835566678). The listing is a function of
// the index's bytes, read in the repository repoKey names under the
// environment and git it names, so it is kept under a trackedKey that adds
// those bytes, and the index file's identity, to the repository's key. A
// listing is never reused for an index that differs by one byte: a path
// staged, removed or renamed, by git or by anything else that writes the
// index, is another key, and git answers it. The identity (device, inode,
// size, modification and change times) is there so an index swapped for
// another and back while git listed it is not taken for one that held still.
// One listing is kept per repository: the next index's replaces it.
//
// Two layouts make the listing depend on more than the index's bytes, and
// have no key: a split index (core.splitIndex), which keeps part of the
// listing in a shared file beside the index, found by a sharedindex.* file in
// the git directory; and a sparse index, whose directory entries git expands
// from tree objects (which a refs/replace entry can stand in for), found by
// the sdir extension every such index carries. Nor has a repository with no
// index yet, nor an index past trackedIndexCap. A worktree's own config
// (config.worktree), which the repository's key leaves out, is hashed here
// too.

// trackedKey is what TrackedInTreeContext's listing of top depends on.
type trackedKey struct {
	repo                  repoKey
	index, worktreeConfig [sha256.Size]byte
	indexStat             fileStat
}

// trackedIndexCap bounds the index read for a key; an index larger than this
// gives no key, and git is asked.
const trackedIndexCap = 64 << 20

// sparseIndexMark is the sdir extension's header as an index holds it: its
// signature and its size, which is always zero. A path in the index followed
// by its padding can hold the same bytes, which costs that index its key and
// nothing else.
var sparseIndexMark = []byte("sdir\x00\x00\x00\x00")

// trackedListings keeps the listings git gave TrackedInTreeContext, one per
// repository. Each holds a path per tracked file, so few are kept.
var trackedListings = &kept[repoKey, trackedKey, []string]{
	max:  16,
	slot: func(k trackedKey) repoKey { return k.repo },
	fits: func(files []string) bool {
		n := 0
		for _, f := range files {
			n += len(f)
		}
		return n <= trackedListingCap
	},
}

// trackedListingCap bounds the bytes of path a kept listing holds; a larger
// listing is answered and not kept, so the store holds at most 16 of this.
const trackedListingCap = 8 << 20

// trackedKeyOf is top's key, and false where it has none (above).
func trackedKeyOf(top string) (trackedKey, bool) {
	repo, ok := repoKeyOf(top)
	if !ok {
		return trackedKey{}, false
	}
	entries, err := os.ReadDir(repo.gitDir)
	if err != nil {
		return trackedKey{}, false
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "sharedindex.") {
			return trackedKey{}, false
		}
	}
	index, indexStat, sparse, ok := hashIndex(filepath.Join(repo.gitDir, "index"))
	if !ok || sparse {
		return trackedKey{}, false
	}
	var worktreeConfig []byte
	if _, err := os.Lstat(filepath.Join(repo.gitDir, "config.worktree")); err == nil {
		if worktreeConfig, ok = readSmall(filepath.Join(repo.gitDir, "config.worktree"), repoConfigCap); !ok || includes(worktreeConfig) {
			return trackedKey{}, false
		}
	}
	return trackedKey{repo: repo, index: index, indexStat: indexStat, worktreeConfig: sha256.Sum256(worktreeConfig)}, true
}

// hashIndex is the SHA-256 of the index at path, read through once in
// pieces (never held whole), with the file's status from the descriptor it
// was read through, and whether it holds sparseIndexMark; false when it
// cannot be read or is past trackedIndexCap.
func hashIndex(path string) (sum [sha256.Size]byte, st fileStat, sparse, ok bool) {
	f, fi, err := fsutil.OpenRegular(path)
	if err != nil {
		return sum, st, false, false
	}
	defer f.Close()
	if st, ok = statOf(fi); !ok || fi.Size() > trackedIndexCap {
		return sum, st, false, false
	}
	h := sha256.New()
	buf := make([]byte, 64<<10)
	// tail keeps the last bytes of the piece before, so a mark split across
	// two pieces is found.
	var tail []byte
	var n int64
	for {
		k, err := f.Read(buf)
		if k > 0 {
			n += int64(k)
			if n > trackedIndexCap {
				return sum, st, false, false
			}
			h.Write(buf[:k])
			joined := append(tail, buf[:k]...)
			if bytes.Contains(joined, sparseIndexMark) {
				sparse = true
			}
			tail = append(tail[:0], joined[max(0, len(joined)-len(sparseIndexMark)+1):]...)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return sum, st, false, false
		}
	}
	copy(sum[:], h.Sum(nil))
	return sum, st, sparse, true
}
