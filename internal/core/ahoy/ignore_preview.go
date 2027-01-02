package ahoy

// What git would ignore under a .gitignore that is not written yet is asked of
// git itself, so nested ignore files, info/exclude and the person's own ignore
// file count as they will once it is: git reads a throwaway tree holding the
// paths asked about, empty, the ignore files above them and the new text.

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// ignoredWith is which of paths git would ignore were text the repository's
// .gitignore. A path ending in / names a folder, and so does the local tier
// where nothing stands there yet. It writes nothing in the repository, and
// errors where it cannot tell.
func ignoredWith(ctx context.Context, cwd string, text []byte, paths []string) (map[string]bool, error) {
	return judgedWith(ctx, cwd, text, paths, gitutil.IgnoredInTree)
}

// judgedWith is ignoredWith with judge asking git about the throwaway tree.
func judgedWith(ctx context.Context, cwd string, text []byte, paths []string,
	judge func(ctx context.Context, root, workTree string, paths []string) (map[string]bool, error)) (map[string]bool, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	tree, err := os.MkdirTemp("", "abcd-ignore-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(tree) }()
	if err := os.WriteFile(filepath.Join(tree, ".gitignore"), text, 0o600); err != nil {
		return nil, err
	}
	m := shadowTree{repo: cwd, tree: tree, made: map[string]bool{".": true}}
	for _, p := range paths {
		rel := strings.TrimSuffix(p, "/")
		if err := m.folder(path.Dir(rel)); err != nil {
			return nil, err
		}
		if err := m.entry(rel, rel != p || rel == localTier); err != nil {
			return nil, err
		}
	}
	return judge(ctx, cwd, tree, paths)
}

// shadowTree is the throwaway tree and what of the repository it already holds.
type shadowTree struct {
	repo, tree string
	made       map[string]bool
}

func (m shadowTree) in(root, rel string) string { return filepath.Join(root, filepath.FromSlash(rel)) }

// folder makes rel in the tree as the repository has it, with its .gitignore.
func (m shadowTree) folder(rel string) error {
	if m.made[rel] {
		return nil
	}
	if err := m.folder(path.Dir(rel)); err != nil {
		return err
	}
	m.made[rel] = true
	if link, err := m.link(rel); link || err != nil {
		return err
	}
	if err := os.Mkdir(m.in(m.tree, rel), 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	// git does not follow a linked .gitignore in a work tree.
	ignore := path.Join(rel, ".gitignore")
	if fi, err := os.Lstat(m.in(m.repo, ignore)); errors.Is(err, fs.ErrNotExist) || err == nil && fi.Mode()&fs.ModeSymlink != 0 {
		return nil
	}
	raw, err := fsutil.ReadGuarded(m.in(m.repo, ignore), gitignoreMaxBytes)
	if err != nil {
		return err
	}
	return os.WriteFile(m.in(m.tree, ignore), raw, 0o600)
}

// link mirrors rel where the repository holds a link there: git reads a link as
// a file, whatever it points at.
func (m shadowTree) link(rel string) (bool, error) {
	fi, err := os.Lstat(m.in(m.repo, rel))
	if err != nil || fi.Mode()&fs.ModeSymlink == 0 {
		return false, nil
	}
	return true, os.Symlink("nowhere", m.in(m.tree, rel))
}

// entry makes one path asked about: a folder, a link or an empty file.
func (m shadowTree) entry(rel string, folder bool) error {
	if link, err := m.link(rel); link || err != nil {
		return err
	}
	if fi, err := os.Lstat(m.in(m.repo, rel)); folder && (err != nil || fi.IsDir()) {
		return m.folder(rel)
	}
	f, err := os.OpenFile(m.in(m.tree, rel), os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	return f.Close()
}
