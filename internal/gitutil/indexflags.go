package gitutil

// indexflags.go reads the two index flags that tell git not to look at a
// tracked file: skip-worktree and assume-unchanged. A file carrying either can
// hold an edit no status lists, and `git worktree remove` without --force
// deletes it with the rest of the tree (iss-2612230851448905). Every check
// that asks whether a tree can be deleted without loss reads the flags here.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// MaxIndexListing bounds ListIndex for a caller that lists a whole working
// tree: a record takes some fifty bytes and its path, so it holds several
// hundred thousand files.
const MaxIndexListing = 64 << 20

// IndexEntry is one record of `git ls-files -z --stage -v`: its tag (H, S or a
// lower-case letter for assume-unchanged), its mode and its path, relative to
// the directory listed.
type IndexEntry struct {
	Tag  byte
	Mode string
	Name string
}

// Gitlink reports whether e records another repository's working tree.
func (e IndexEntry) Gitlink() bool { return e.Mode == "160000" }

// AssumedUnchanged reports whether e's file is marked assume-unchanged, which
// turns any tag lower-case.
func (e IndexEntry) AssumedUnchanged() bool { return e.Tag >= 'a' && e.Tag <= 'z' }

// unlooked reports whether git is told not to look at e's file: it is marked
// skip-worktree, the tag S, or assume-unchanged.
func (e IndexEntry) unlooked() bool { return e.Tag == 'S' || e.AssumedUnchanged() }

// ListIndex is what the index tracks at dir, narrowed to pathspecs when any,
// bound to ctx. A listing that fails, passes maxBytes, stops short of its last
// terminator or holds a record that does not parse is an error: a caller reads
// every tracked path or none.
func ListIndex(ctx context.Context, dir string, maxBytes int, pathspecs ...string) ([]IndexEntry, error) {
	args := []string{"ls-files", "-z", "--stage", "-v"}
	if len(pathspecs) > 0 {
		args = append(append(args, "--"), pathspecs...)
	}
	out, err := RunCappedBytesContext(ctx, dir, maxBytes, args...)
	if err != nil {
		return nil, err
	}
	return parseIndexListing(out)
}

// parseIndexListing reads `git ls-files -z --stage -v` output, each record
// "<tag> <mode> <object> <stage>\t<path>" ended by a NUL.
func parseIndexListing(out []byte) ([]IndexEntry, error) {
	if len(out) == 0 {
		return nil, nil
	}
	if out[len(out)-1] != 0 {
		return nil, errors.New("git's listing of what it tracks is cut short")
	}
	var got []IndexEntry
	for _, rec := range strings.Split(string(out[:len(out)-1]), "\x00") {
		meta, name, ok := strings.Cut(rec, "\t")
		f := strings.Fields(meta)
		if !ok || name == "" || len(f) != 4 || len(f[0]) != 1 || len(f[1]) != 6 {
			return nil, fmt.Errorf("a record git wrote does not read as a tracked path: %q", rec)
		}
		got = append(got, IndexEntry{Tag: f[0][0], Mode: f[1], Name: name})
	}
	return got, nil
}

// Unlooked is the paths among entries, listed at dir, that git is told not to
// look at and that something stands at, so an edit there would be listed by no
// status. A flagged path with nothing at it holds no edit: a sparse checkout
// flags every file it leaves out. A flagged submodule counts only when its
// folder holds something. No link at a path is followed.
func Unlooked(dir string, entries []IndexEntry) []string {
	var found []string
	seen := map[string]bool{}
	for _, e := range entries {
		if !e.unlooked() || seen[e.Name] || !stands(filepath.Join(dir, filepath.FromSlash(e.Name)), e.Gitlink()) {
			continue
		}
		// An unmerged path has a record for each stage.
		seen[e.Name] = true
		found = append(found, e.Name)
	}
	return found
}

// stands reports whether something that could hold an edit is at abs. A path
// that cannot be read stands, the side that keeps it.
func stands(abs string, gitlink bool) bool {
	fi, err := os.Lstat(abs)
	switch {
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
		return false
	case err != nil:
		return true
	case gitlink && fi.IsDir():
		return HoldsRepository(abs)
	}
	return true
}

// HoldsRepository reports whether a gitlink's path holds a working tree: a
// .git entry, or anything at all, since a submodule not checked out is an
// empty folder. A path that cannot be read holds one, the fail-closed side.
func HoldsRepository(abs string) bool {
	if _, err := os.Lstat(filepath.Join(abs, ".git")); err == nil {
		return true
	}
	entries, err := os.ReadDir(abs)
	if errors.Is(err, os.ErrNotExist) {
		return false
	}
	return err != nil || len(entries) > 0
}
