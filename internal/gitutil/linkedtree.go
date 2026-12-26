package gitutil

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LinkedWorktree reports whether dir lies in a linked worktree, and the
// repository's main checkout where git's link files name one. It reads the
// .git entry nearest at or above dir and, for a .git file, the git directory
// it names; no git is started. A linked worktree's git directory carries a
// commondir file, and a submodule's carries none. A lane whose .git file names
// a folder of the fence store is linked whatever that folder holds, and
// nothing in it is read. main is "" where there is no main checkout to name: a
// bare repository's worktree, and a fenced lane. A .git entry that cannot be
// read is not known to be linked.
func LinkedWorktree(dir string) (main string, linked bool) {
	gitDir, ok := nearestGitDir(dir)
	if !ok {
		return "", false
	}
	return mainOf(gitDir)
}

// nearestGitDir is what the .git entry nearest at or above dir names, "" for a
// .git folder; ok is false where there is none, or it cannot be read.
func nearestGitDir(dir string) (gitDir string, ok bool) {
	for d := physicalDir(dir); ; d = filepath.Dir(d) {
		gitDir, entry, err := gitPointer(d)
		switch {
		case err != nil:
			return "", false
		case entry:
			return gitDir, true
		case filepath.Dir(d) == d:
			return "", false
		}
	}
}

// fencedTree reports whether the git directory of the tree at dir lies in the
// fence store, so that no text naming it is shown.
func fencedTree(dir string) bool {
	gitDir, ok := nearestGitDir(dir)
	return ok && gitDir != "" && inFence(gitDir)
}

// SharedRepositoryBare reports whether the linked worktree at dir hangs off a
// bare repository, which has no main checkout whatever name its folder carries.
// It asks an isolated git, inside ctx. For a fenced lane, and for a tree
// without a commondir file, git is not asked and the answer is no.
func SharedRepositoryBare(ctx context.Context, dir string) (bool, error) {
	const verb = "git rev-parse --is-bare-repository"
	dir, err := RefuseHeldLane(dir, []string{"rev-parse"})
	if err != nil {
		return false, err
	}
	gitDir, ok := nearestGitDir(dir)
	if !ok || gitDir == "" || inFence(gitDir) {
		return false, nil
	}
	common, ok := linkPointer(filepath.Join(gitDir, "commondir"), "")
	if !ok {
		return false, nil
	}
	cmd := isolatedGitContext(ctx, dir, "--git-dir="+common, "rev-parse", "--is-bare-repository")
	out, _, err := runBoundedCmd(ctx, cmd, 64)
	if err != nil {
		return false, fmt.Errorf("%s: %w", verb, err)
	}
	return strings.TrimSpace(string(out)) == "true", nil
}

// mainOf is LinkedWorktree's answer for a tree whose .git entry names gitDir,
// "" for a .git folder.
func mainOf(gitDir string) (string, bool) {
	switch {
	case gitDir == "":
		return "", false
	case inFence(gitDir):
		return "", true
	}
	pointer := filepath.Join(gitDir, "commondir")
	if _, err := os.Lstat(pointer); err != nil {
		return "", false
	}
	common, ok := linkPointer(pointer, "")
	if !ok || filepath.Base(common) != ".git" {
		return "", true
	}
	return filepath.Dir(common), true
}
