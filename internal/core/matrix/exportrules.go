package matrix

// exportrules.go is what the export of a copy the repository's own check scores
// leaves out of it: what the frozen commit's ignore rules name and the commit
// does not hold, such as the packages a model installed to build its copy. The
// rules and the list of what the commit holds are read from the commit in the
// person's repository, never from the copy, whose own .gitignore files say
// nothing here. It also says which of such a copy's links the export carries:
// one that is relative and whose every step stays inside the copy's tree. A
// copy hidden tests score has no such rules (a nil exportRules): its export
// leaves out only .git and carries only a link that leads down its own tree.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/procgroup"
)

// maxIgnoreFileBytes bounds one .gitignore of the frozen commit, and
// maxLinkSteps the links one link's resolution passes through, the bound the
// kernel commonly sets.
const (
	maxIgnoreFileBytes = 1 << 20
	maxLinkSteps       = 40
)

// exportRules is the frozen commit as an export reads it.
type exportRules struct {
	// held is every path the commit holds, the folders above its files among
	// them.
	held map[string]bool
	// view is a repository of its own that holds only the commit's .gitignore
	// files, which git reads the rules from; dir is the folder it sits in.
	view, dir string
	// all leaves nothing out for being ignored (whole).
	all bool
	// skipped counts the paths a review's walk left unread for them.
	skipped int
}

// whole is r as a bundle reads a copy: the same links carried, and nothing left
// out for being ignored, since the copy's folder is deleted once bundled. nil
// stays nil.
func (r *exportRules) whole() *exportRules {
	if r == nil {
		return nil
	}
	w := *r
	w.all = true
	return &w
}

// readExportRules reads the rules of the commit frozen of the repository at
// repoRoot. The caller closes them.
func readExportRules(ctx context.Context, repoRoot, frozen string) (_ *exportRules, err error) {
	tree, err := readFrozenTree(ctx, repoRoot, frozen)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "abcd-matrix-ignore-")
	if err != nil {
		return nil, errors.New("no folder could be made to read the commit's ignore rules in")
	}
	r := &exportRules{held: map[string]bool{}, view: filepath.Join(dir, "view"), dir: dir}
	defer func() {
		if err != nil {
			r.close()
		}
	}()
	if _, err := gitRawCtx(ctx, gitBound, "init", "-q", "--template=", r.view); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(r.view)
	if err != nil {
		return nil, errors.New("the folder the commit's ignore rules are read in cannot be written")
	}
	defer root.Close()
	hold := func(p string) {
		for ; p != "." && !r.held[p]; p = path.Dir(p) {
			r.held[p] = true
		}
	}
	for _, m := range tree.modules {
		hold(m)
	}
	for p, ent := range tree.files {
		hold(p)
		// git reads no .gitignore that is a link.
		if path.Base(p) != ".gitignore" || ent.mode == "120000" {
			continue
		}
		data, err := reviewGit(ctx, repoRoot, maxIgnoreFileBytes, "cat-file", "blob", ent.oid)
		if err != nil {
			return nil, fmt.Errorf("the commit's %s cannot be read: %w", exportShown(p), err)
		}
		if err := root.MkdirAll(filepath.FromSlash(path.Dir(p)), 0o700); err != nil {
			return nil, errors.New("the commit's ignore rules could not be written out to be read")
		}
		if err := writeNew(root, filepath.FromSlash(p), data, 0o600); err != nil {
			return nil, errors.New("the commit's ignore rules could not be written out to be read")
		}
	}
	return r, nil
}

func (r *exportRules) close() {
	if r != nil {
		os.RemoveAll(r.dir)
	}
}

// ignored is which of the paths, each one the commit does not hold, its ignore
// rules name; dirs says which of them are folders, since a rule may name
// folders alone.
func (r *exportRules) ignored(ctx context.Context, paths []string, dirs map[string]bool) (map[string]bool, error) {
	out := map[string]bool{}
	if len(paths) == 0 {
		return out, nil
	}
	root, err := os.OpenRoot(r.view)
	if err != nil {
		return nil, errors.New("the commit's ignore rules cannot be read")
	}
	defer root.Close()
	var in bytes.Buffer
	for _, p := range paths {
		at := path.Dir(p)
		if dirs[p] && path.Base(p) != ".gitignore" {
			at = p
		}
		// git asks the folder whether a path is one. A stub that cannot be made,
		// under a name the commit holds as a file, is left to the rules.
		_ = root.MkdirAll(filepath.FromSlash(at), 0o700)
		// "./" keeps a name that starts with a colon from reading as a pathspec.
		in.WriteString("./" + p + "\x00")
	}
	found, err := checkIgnore(ctx, r.view, &in)
	if err != nil {
		return nil, err
	}
	for _, p := range bytes.Split(found, []byte{0}) {
		if len(p) > 0 {
			out[strings.TrimPrefix(string(p), "./")] = true
		}
	}
	return out, nil
}

// checkIgnore is git check-ignore in view over the NUL-ended paths of in, under
// no rules but view's own.
func checkIgnore(parent context.Context, view string, in *bytes.Buffer) ([]byte, error) {
	args := []string{"-c", "core.excludesFile=" + os.DevNull, "check-ignore", "--no-index", "--stdin", "-z"}
	view, err := gitutil.RefuseHeldLane(view, args)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(parent, reviewGitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", view}, args...)...)
	cmd.Env = gitutil.IsolatedEnv()
	cmd.Stdin = in
	procgroup.Bound(cmd, time.Second)
	out := &boundedBuffer{limit: maxFrozenTreeBytes}
	cmd.Stdout = out
	err = cmd.Run()
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return nil, errors.New("git did not answer in time which of the copy's paths the commit ignores")
	case out.over:
		return nil, errors.New("git answered more than is read of the copy's ignored paths")
	// Exit status 1 says none of them is ignored.
	case errors.As(err, &exit) && exit.ExitCode() == 1:
		return nil, nil
	case err != nil:
		return nil, errors.New("git could not say which of the copy's paths the commit ignores")
	}
	return out.buf.Bytes(), nil
}

// carries reports whether an export carries the link at p to target: relative,
// and staying inside the tree at every step, each link it passes through read
// in turn. A part of the way that is not there is taken as it is written.
func carries(src *os.Root, p, target string) bool {
	var at []string
	if d := path.Dir(p); d != "." {
		at = strings.Split(d, "/")
	}
	relative := func(t string) bool {
		return t != "" && !filepath.IsAbs(t) && !strings.HasPrefix(t, "/") && !strings.ContainsRune(t, '\\')
	}
	if !relative(target) {
		return false
	}
	ahead := strings.Split(target, "/")
	for links := 0; len(ahead) > 0; {
		part := ahead[0]
		ahead = ahead[1:]
		switch part {
		case "", ".":
			continue
		case "..":
			if len(at) == 0 {
				return false
			}
			at = at[:len(at)-1]
			continue
		}
		name := filepath.FromSlash(path.Join(append(slices.Clone(at), part)...))
		fi, err := src.Lstat(name)
		switch {
		case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
		case err != nil:
			return false
		case fi.Mode()&fs.ModeSymlink != 0:
			to, err := src.Readlink(name)
			if links++; err != nil || links > maxLinkSteps || !relative(to) {
				return false
			}
			ahead = append(strings.Split(to, "/"), ahead...)
			continue
		}
		at = append(at, part)
	}
	return true
}
