package gitutil

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// A drive reads the same repository on every simulated or real step, and some
// of what it asks git there has an answer fixed by what is on disk: the empty
// tree's name by the repository's object format (iss-2612021835566678). Such
// an answer is kept under a repoKey, which holds everything git's answer for
// root can depend on that this package can read without starting git, and git
// is asked again whenever any of it differs:
//
//   - root, and the git directory and common directory git finds there;
//   - a hash of the common directory's config, where git reads the object
//     format (extensions.objectFormat, read from that file alone: not from an
//     included file, nor from a worktree's own config), with the config
//     file's identity (device, inode, size, modification and change times),
//     so a config swapped for another and back while git ran is not taken
//     for one that held still;
//   - the owner of root, of its .git, and of both directories, since git
//     refuses a repository another account owns;
//   - a hash of the environment the isolated git runs under (gitEnv);
//   - the git that answers: the executable PATH resolves "git" to, by path,
//     size and modification time.
//
// The key is taken only where git's search for a repository would stop at
// root itself, by a check that mirrors git's own: root/.git a directory, or a
// git file naming one (a link at either is not followed), whose HEAD names a
// ref or a commit, with objects and refs directories this process may search
// in the common directory. Nor is a key taken where the common config, or a
// worktree's own, has an include or includeIf section: git reads the file it
// names, which the key does not hash, and a change there could make git
// refuse the repository where a kept answer would not.
// Anything else (root a subdirectory or relative, a git directory git would
// pass over, a file past its cap) has no key, and git is asked every time.

// repoKey is what an answer git gives for root that is fixed by the
// repository on disk depends on (the comment above).
type repoKey struct {
	root, gitDir, common string
	config, env          [sha256.Size]byte
	configStat           fileStat
	owners               [4]uint32
	git                  gitExecutable
}

// fileStat is what a key reads of a file's status (statOf): its owner, and
// the identity that changes when it is replaced or written.
type fileStat struct {
	uid          uint32
	dev, ino     uint64
	size         int64
	mtime, ctime int64
}

// gitExecutable is the git a command named "git" starts: the file PATH
// resolves it to, with its size and modification time.
type gitExecutable struct {
	path        string
	size, mtime int64
}

// repoConfigCap bounds the config read for a key; a config larger than this
// gives no key.
const repoConfigCap = 1 << 20

// repoKeyOf is root's key, and false where git's search from root would not
// stop at root itself or a file the key reads cannot be read whole.
func repoKeyOf(root string) (repoKey, bool) {
	if !filepath.IsAbs(root) {
		return repoKey{}, false
	}
	root = filepath.Clean(root)
	// A held lane's .git file leads into the launch's folder, which is not
	// read from outside the fence; no key, and the git asked instead is refused.
	if _, err := HeldLane(root); err != nil {
		return repoKey{}, false
	}
	dotGit := filepath.Join(root, ".git")
	fi, err := os.Lstat(dotGit)
	if err != nil {
		return repoKey{}, false
	}
	gitDir := dotGit
	switch {
	case fi.Mode().IsRegular():
		target, ok := pathFile(dotGit, "gitdir: ")
		if !ok {
			return repoKey{}, false
		}
		gitDir = target
		if !filepath.IsAbs(gitDir) {
			gitDir = filepath.Join(root, gitDir)
		}
		gitDir = filepath.Clean(gitDir)
	case !fi.IsDir():
		return repoKey{}, false
	}
	common := gitDir
	if _, err := os.Lstat(filepath.Join(gitDir, "commondir")); err == nil {
		rel, ok := pathFile(filepath.Join(gitDir, "commondir"), "")
		if !ok {
			return repoKey{}, false
		}
		if !filepath.IsAbs(rel) {
			rel = filepath.Join(gitDir, rel)
		}
		common = filepath.Clean(rel)
	}
	if !validHead(filepath.Join(gitDir, "HEAD")) || !gitSearchable(filepath.Join(common, "objects")) || !gitSearchable(filepath.Join(common, "refs")) {
		return repoKey{}, false
	}
	config, configStat, ok := readStamped(filepath.Join(common, "config"), repoConfigCap)
	if !ok || includes(config) {
		return repoKey{}, false
	}
	var owners [4]uint32
	for i, p := range []string{root, dotGit, gitDir, common} {
		fi, err := os.Stat(p)
		if err != nil {
			return repoKey{}, false
		}
		st, ok := statOf(fi)
		if !ok {
			return repoKey{}, false
		}
		owners[i] = st.uid
	}
	git, ok := gitOnPath()
	if !ok {
		return repoKey{}, false
	}
	return repoKey{
		root: root, gitDir: gitDir, common: common,
		config: sha256.Sum256(config), configStat: configStat,
		env:    sha256.Sum256([]byte(strings.Join(gitEnv(), "\x00"))),
		owners: owners, git: git,
	}, true
}

// includes reports whether a config's text may hold an include or includeIf
// section header: "[include" in it, ignoring case, blanks and tabs. Text that
// only looks like one (in a value or a comment) costs the key, nothing else.
func includes(config []byte) bool {
	folded := bytes.ToLower(config)
	folded = bytes.ReplaceAll(bytes.ReplaceAll(folded, []byte(" "), nil), []byte("\t"), nil)
	return bytes.Contains(folded, []byte("[include"))
}

// pathFile is the one path a small file at path holds after prefix (a git
// file's "gitdir: ", or a commondir file's nothing), and false when the file
// cannot be read, lacks the prefix, or holds more than one line.
func pathFile(path, prefix string) (string, bool) {
	data, ok := readSmall(path, 4096)
	if !ok {
		return "", false
	}
	target, found := bytes.CutPrefix(bytes.TrimRight(data, "\r\n"), []byte(prefix))
	if !found || len(target) == 0 || bytes.ContainsAny(target, "\r\n\x00") {
		return "", false
	}
	return string(target), true
}

// gitOnPath is the git exec.Command("git") would start now, and false when
// PATH names none.
func gitOnPath() (gitExecutable, bool) {
	path, err := exec.LookPath("git")
	if err != nil || !filepath.IsAbs(path) {
		return gitExecutable{}, false
	}
	fi, err := os.Stat(path)
	if err != nil {
		return gitExecutable{}, false
	}
	return gitExecutable{path: path, size: fi.Size(), mtime: fi.ModTime().UnixNano()}, true
}

// validHead reports whether the file at path is a HEAD git takes: a symbolic
// ref into refs/, or a full object name.
func validHead(path string) bool {
	data, ok := readSmall(path, 4096)
	if !ok {
		return false
	}
	head := bytes.TrimRight(data, "\r\n")
	if ref, found := bytes.CutPrefix(head, []byte("ref: refs/")); found {
		return len(ref) > 0 && !bytes.ContainsAny(ref, " \t\r\n\x00")
	}
	return IsFullSHA(string(head))
}

// gitSearchable reports whether path is a directory (a link to one included,
// as git follows one) this process may search, which is what git asks of a
// git directory's objects and refs before it takes it for one; a directory
// it may not search sends git on to the directory above.
func gitSearchable(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir() && searchable(path)
}

// readSmall reads the regular file at path whole (fsutil.ReadGuarded: a
// link, a FIFO or a device at the leaf is refused, never waited on), and
// false when it cannot be read or holds more than limit bytes.
func readSmall(path string, limit int64) ([]byte, bool) {
	data, err := fsutil.ReadGuarded(path, limit)
	return data, err == nil
}

// readStamped is readSmall with the status of the file read, taken from the
// descriptor it was read through (fsutil.OpenRegular), so the bytes and the
// identity are one file's.
func readStamped(path string, limit int64) ([]byte, fileStat, bool) {
	f, fi, err := fsutil.OpenRegular(path)
	if err != nil {
		return nil, fileStat{}, false
	}
	defer f.Close()
	st, ok := statOf(fi)
	if !ok || fi.Size() > limit {
		return nil, fileStat{}, false
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, fileStat{}, false
	}
	return data, st, true
}

// kept is a bounded store of answers git gave, one per slot: a key whose
// slot holds an answer for another key replaces it. A process that reads many
// repositories (a test binary making one per test) starts again from none
// once it holds max slots.
type kept[S, K comparable, V any] struct {
	mu   sync.Mutex
	m    map[S]keptAnswer[K, V]
	max  int
	slot func(K) S
	// fits, when set, says whether an answer is small enough to keep; one
	// that is not is answered and not kept.
	fits func(V) bool
}

// keptAnswer is one slot's answer and the key it was given under.
type keptAnswer[K comparable, V any] struct {
	key K
	v   V
}

// get is the answer kept under k.
func (c *kept[S, K, V]) get(k K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	a, ok := c.m[c.slot(k)]
	if !ok || a.key != k {
		var none V
		return none, false
	}
	return a.v, true
}

// put keeps v under k, in k's slot.
func (c *kept[S, K, V]) put(k K, v V) {
	if c.fits != nil && !c.fits(v) {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.slot(k)
	if _, held := c.m[s]; c.m == nil || (!held && len(c.m) >= c.max) {
		c.m = make(map[S]keptAnswer[K, V])
	}
	c.m[s] = keptAnswer[K, V]{key: k, v: v}
}

// answerKept answers from c under the key keyOf reads, else from ask,
// keeping what ask answers only when it answered without error and the key
// read again afterwards is the key read before: a repository that changed
// while git ran is asked again next time. Where keyOf gives no key, ask
// answers and nothing is kept.
func answerKept[S, K comparable, V any](c *kept[S, K, V], keyOf func() (K, bool), ask func() (V, error)) (V, error) {
	key, ok := keyOf()
	if ok {
		if v, hit := c.get(key); hit {
			return v, nil
		}
	}
	v, err := ask()
	if err != nil || !ok {
		return v, err
	}
	if again, ok := keyOf(); ok && again == key {
		c.put(key, v)
	}
	return v, nil
}
