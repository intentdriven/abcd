package fsutil

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// maxRunDirSuffix bounds the same-instant collision suffix: name, name-001 …
// name-999. A thousand runs in one timestamp is a runaway loop, not a workload.
const maxRunDirSuffix = 999

// CreateRunDir creates a fresh directory for one run's log under rel below base
// and returns its path. It is the local tier's run-log create path: every level
// from base down through rel is proved a real directory first (EnsureRealDirAll,
// creating what is missing), so a tier a checkout carries as a committed symlink
// — at any level — is refused rather than followed out of the checkout. The run
// directory itself is then created exclusively, never reused: name when it is
// free, else name-001, name-002 and so on, so two runs in one instant keep two
// logs.
//
// The directory is returned as a path because callers report it; a caller that
// writes into it opens it with OpenRealDirIn from the same base, which walks
// every level down from base again without following a link and pins the writes
// to the directory handle, so a level swapped for a link after this proof cannot
// carry them elsewhere.
func CreateRunDir(base, rel, name string, perm os.FileMode) (string, error) {
	if err := EnsureRealDirAll(base, rel, perm); err != nil {
		return "", err
	}
	if !ValidRelPath(name) || filepath.Base(name) != name {
		return "", &os.PathError{Op: "createrundir", Path: name, Err: os.ErrInvalid}
	}
	parent := filepath.Join(base, filepath.FromSlash(rel))
	for n := 0; n <= maxRunDirSuffix; n++ {
		candidate := name
		if n > 0 {
			candidate = fmt.Sprintf("%s-%03d", name, n)
		}
		dir := filepath.Join(parent, candidate)
		err := os.Mkdir(dir, perm)
		if err == nil {
			return dir, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return "", err
		}
	}
	return "", fmt.Errorf("fsutil: no free run directory for %s after %d attempts", name, maxRunDirSuffix+1)
}

// beforeRealDirOpen, when set, runs between OpenRealDir's lstat and its open. It
// is a test seam, nil outside tests: it lets a test swap a level of the path for
// a link in the window a racer would, deterministically.
var beforeRealDirOpen func(dir string)

// OpenRealDir opens dir as an os.Root only when it is a real directory rather
// than a symlink or a non-directory, so every write through the handle lands in
// the directory that was proved and nowhere its path might name later. The proof
// is an lstat and the open walks the path again, following links, so the handle
// is then held to the directory the lstat saw (os.SameFile): the leaf, or a level
// above it, swapped for a link between the two is refused, the root closed. The
// caller closes the root.
//
// The lstat itself follows every level above the leaf, so a level above it
// swapped for a link before the lstat, after the caller's own level-by-level
// proof, takes both the lstat and the open to the link's target, and the two
// agree. A caller that knows the base it proved from opens with OpenRealDirIn,
// which walks down from that base and follows no link at any level.
func OpenRealDir(dir string) (*os.Root, error) {
	refused := &os.PathError{Op: "openrealdir", Path: dir, Err: ErrNotRealDir}
	pre, err := os.Lstat(dir)
	if err != nil || !pre.IsDir() || pre.Mode()&os.ModeSymlink != 0 {
		return nil, refused
	}
	if beforeRealDirOpen != nil {
		beforeRealDirOpen(dir)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	if st, err := root.Stat("."); err != nil || !os.SameFile(pre, st) {
		root.Close()
		return nil, refused
	}
	return root, nil
}

// OpenRealDirIn opens rel below base as an os.Root, walking down from a handle
// on base one level at a time, so no link at any level of rel is followed at
// any moment, whatever the caller proved before. base is the caller's trust
// boundary, a checkout's root or the caller's home: it is opened by its path and
// never judged, and nothing above it is read. rel is a slash path held to
// ValidRelPath.
//
// Each level is judged and then opened, the shape of OpenHomeScope: an lstat
// relative to the level above, which never follows; a link or a non-directory
// there refused; the level opened relative to the same handle, and that handle
// held to the directory the lstat saw (os.SameFile), since an open inside a
// root follows a link that stays inside it. A level swapped for a link between
// its lstat and its open is refused too, so the handle returned is the
// directory that stood at rel, every level of it a real directory, when the walk
// passed it. A level that is absent, a link or no directory is refused with
// ErrNotRealDir, as OpenRealDir refuses its leaf, inside an *os.PathError naming
// the level. The caller closes the root.
func OpenRealDirIn(base, rel string) (*os.Root, error) {
	if !ValidRelPath(rel) {
		return nil, &os.PathError{Op: "openrealdir", Path: rel, Err: os.ErrInvalid}
	}
	cur, err := os.OpenRoot(base)
	if err != nil {
		return nil, err
	}
	dir := base
	for _, part := range strings.Split(rel, "/") {
		dir = filepath.Join(dir, part)
		next, err := openRealDirLevel(cur, part, dir)
		cur.Close()
		if err != nil {
			return nil, err
		}
		cur = next
	}
	return cur, nil
}

// openRealDirLevel is one level of OpenRealDirIn: part, inside parent, judged
// and then opened as the directory that was judged. dir is the level's path,
// for the refusal and the test seam.
func openRealDirLevel(parent *os.Root, part, dir string) (*os.Root, error) {
	refused := &os.PathError{Op: "openrealdir", Path: dir, Err: ErrNotRealDir}
	pre, err := parent.Lstat(part)
	if err != nil || !pre.IsDir() || pre.Mode()&os.ModeSymlink != 0 {
		return nil, refused
	}
	if beforeRealDirOpen != nil {
		beforeRealDirOpen(dir)
	}
	next, err := parent.OpenRoot(part)
	if err != nil {
		// A link standing there now, whose target the root will not reach, is
		// the swap the walk refuses, said as the refusal; anything else is the
		// open's own failure.
		if fi, lerr := parent.Lstat(part); lerr == nil && (!fi.IsDir() || fi.Mode()&os.ModeSymlink != 0) {
			return nil, refused
		}
		return nil, err
	}
	if st, err := next.Stat("."); err != nil || !os.SameFile(pre, st) {
		next.Close()
		return nil, refused
	}
	return next, nil
}
