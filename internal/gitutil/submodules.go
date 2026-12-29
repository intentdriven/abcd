package gitutil

// submodules.go reads what a linked worktree holds of its submodules, which
// no status of the worktree shows in full: the working trees standing in it,
// and the repositories git keeps for them in the worktree's own git
// directory. A forced removal of the worktree deletes both.

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Submodules is the gitlinks among entries, listed at dir, whose folder holds
// a working tree (HoldsRepository).
func Submodules(dir string, entries []IndexEntry) []string {
	var found []string
	seen := map[string]bool{}
	for _, e := range entries {
		// An unmerged path has a record for each stage.
		if !e.Gitlink() || seen[e.Name] || !HoldsRepository(filepath.Join(dir, filepath.FromSlash(e.Name))) {
			continue
		}
		seen[e.Name] = true
		found = append(found, e.Name)
	}
	return found
}

// gitFileMax bounds the read of a worktree's .git file, which holds one path.
const gitFileMax = 64 << 10

// SubmoduleRepositories is the folder in which the worktree at dir keeps its
// submodules' repositories, "" when it has none: `modules` in the git
// directory its .git names. It stays after a submodule's working tree is gone,
// and git refuses to remove a worktree that has it unless forced. No git is
// run; a .git or a folder that cannot be read is an error. Where the .git file
// names a launch's git directory the error is ErrLaneHeld, and nothing in that
// directory is read (heldlane.go).
func SubmoduleRepositories(dir string) (string, error) {
	gitDir := filepath.Join(dir, ".git")
	fi, err := os.Lstat(gitDir)
	if err != nil {
		return "", err
	}
	if !fi.IsDir() {
		if !fi.Mode().IsRegular() {
			return "", errors.New("its .git is neither a folder nor a file")
		}
		f, err := os.Open(gitDir)
		if err != nil {
			return "", err
		}
		defer func() { _ = f.Close() }()
		body, err := io.ReadAll(io.LimitReader(f, gitFileMax))
		if err != nil {
			return "", err
		}
		named, ok := strings.CutPrefix(strings.TrimRight(string(body), "\r\n"), "gitdir: ")
		if !ok || named == "" || len(body) == gitFileMax {
			return "", errors.New("its .git file does not name a git directory")
		}
		if !filepath.IsAbs(named) {
			named = filepath.Join(dir, named)
		}
		// Judged here, on the path read below: a launch can take the worktree
		// after any earlier look, and hand it back before a later one.
		if inFence(named) && !launchedWith(named) {
			return "", ErrLaneHeld
		}
		gitDir = named
	}
	modules := filepath.Join(gitDir, "modules")
	fi, err = os.Stat(modules)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "", nil
	case err != nil:
		return "", err
	case !fi.IsDir():
		return "", nil
	}
	return modules, nil
}
