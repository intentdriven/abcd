package fence

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// maxPointer bounds the .git file of a linked worktree, one line with one path.
const maxPointer = 8 << 10

var rootCommitRe = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

// rootCommit reports whether s is the full object name a repository's folders
// are kept under.
func rootCommit(s string) bool { return rootCommitRe.MatchString(s) }

// fail keeps the first reason there is no policy.
func (d *deriver) fail(format string, args ...any) {
	if d.err == nil {
		d.err = fmt.Errorf("fence: the launch (%q) has no policy: %s", string(d.l.Kind), fmt.Sprintf(format, args...))
	}
}

func (d *deriver) refuse(what, p, why string) { d.fail("%s %s %s", what, d.show(p), why) }

// show is p as a refusal names it: quoted, so nothing in it acts on a terminal,
// and with the home directory as a tilde.
func (d *deriver) show(p string) string { return strconv.Quote(fsutil.RedactHomeAt(p, d.l.Home)) }

// spelled refuses a path that is not absolute and plain, or that holds a
// character some fence could read as a quote, a pattern or a command.
func (d *deriver) spelled(what, p string) bool {
	if d.err != nil {
		return false
	}
	odd := func(r rune) bool { return strings.ContainsRune("'\"`\\*?[]", r) || !unicode.IsPrint(r) }
	switch {
	case !filepath.IsAbs(p):
		d.refuse(what, p, "is not an absolute path")
	case filepath.Clean(p) != p:
		d.refuse(what, p, "is not a plain path")
	case !utf8.ValidString(p) || strings.ContainsFunc(p, odd):
		d.refuse(what, p, "holds a quote, a pattern or a control character")
	}
	return d.err == nil
}

// walk judges p from the top: no part of it is a link, and each is spelled as
// it is on disk, so the path names what a fence will compare. It gives what
// lies at p, and nil where nothing does and absent allows that.
func (d *deriver) walk(what, p string, absent bool) fs.FileInfo {
	if !d.spelled(what, p) {
		return nil
	}
	at := string(filepath.Separator)
	fi, err := d.look(at)
	for _, part := range strings.Split(strings.TrimPrefix(p, at), at) {
		if part == "" {
			break
		}
		parent := at
		at = filepath.Join(at, part)
		fi, err = d.look(at)
		switch {
		case errors.Is(err, fs.ErrNotExist) && absent:
			return nil
		case errors.Is(err, fs.ErrNotExist):
			d.refuse(what, p, "is not there")
		case err != nil:
			d.refuse(what, p, "could not be looked at")
		case fi.Mode()&fs.ModeSymlink != 0:
			d.refuse(what, p, "goes through a link at "+d.show(at))
		case fsutil.CaseFoldingFS() && !slices.Contains(d.names(what, parent), part):
			d.refuse(what, p, "is not spelled as it is on disk: "+strconv.Quote(part)+d.written(parent, part))
		}
		if d.err != nil {
			return nil
		}
	}
	if err != nil {
		d.refuse(what, p, "could not be looked at")
		return nil
	}
	return fi
}

// look is os.Lstat, asked once for each path.
func (d *deriver) look(p string) (fs.FileInfo, error) {
	l, ok := d.looked[p]
	if !ok {
		l.fi, l.err = os.Lstat(p)
		d.looked[p] = l
	}
	return l.fi, l.err
}

// written says how the name that part finds in dir is spelled there.
func (d *deriver) written(dir, part string) string {
	for _, n := range d.listed[dir] {
		if fsutil.PathWithin(n, part, true) {
			return " is " + strconv.Quote(n) + " there"
		}
	}
	return " is written with other characters there"
}

// absent reports that nothing is at p, a folder the launch can do without, or
// with file that something else than a folder is. It is left out and said.
// Anything else at p is judged as every path is.
func (d *deriver) absent(what, p string, file bool) bool {
	if d.err != nil || !filepath.IsAbs(p) {
		return false
	}
	if fi, err := os.Stat(p); (err == nil && (fi.IsDir() || !file)) || (err != nil && !nowhere(err)) {
		return false
	}
	d.leftOut = append(d.leftOut, what+" "+d.show(p)+", since no folder is there")
	return true
}

// nowhere reports that err says nothing is at a path, which is also so where a
// file stands in the place of a folder on the way.
func nowhere(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}

// oneName reports whether the file fi describes is known to have no other name.
func oneName(fi fs.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && st.Nlink == 1
}

// names are the entries of dir, read once.
func (d *deriver) names(what, dir string) []string {
	if n, ok := d.listed[dir]; ok {
		return n
	}
	f, err := os.Open(dir)
	if err == nil {
		defer f.Close()
		d.listed[dir], err = f.Readdirnames(-1)
	}
	if err != nil {
		d.refuse(what, dir, "could not be listed")
	}
	return d.listed[dir]
}

// folder refuses a path that is no folder of its own.
func (d *deriver) folder(what, p string) fs.FileInfo {
	fi := d.walk(what, p, false)
	if fi != nil && !fi.IsDir() {
		d.refuse(what, p, "is not a folder")
		return nil
	}
	return fi
}

// private refuses a folder this account does not own or that another can reach.
func (d *deriver) private(what, p string) {
	fi := d.folder(what, p)
	if fi == nil {
		return
	}
	if uid, err := fsutil.InfoOwnerUID(fi); err != nil || int(uid) != os.Geteuid() || fi.Mode().Perm()&0o077 != 0 {
		d.refuse(what, p, "is not this account's alone")
	}
}

// allow puts g on the policy. mine says g was judged to be one of the launch's
// own folders below abcd's home, where nothing else may be given.
func (d *deriver) allow(g grant, mine bool) {
	if d.err != nil {
		return
	}
	for _, w := range tooWide {
		if d.holds(g.path, w) {
			d.refuse(g.what, g.path, "is "+w+", or around it")
		}
	}
	if d.holds(g.path, d.l.Home) {
		d.refuse(g.what, g.path, "is the home directory, or around it")
	}
	if d.overlap(g.path, systemKeychains) {
		d.refuse(g.what, g.path, "is in or around the system's keychain")
	}
	if d.holds(g.path, d.abcd) || (!mine && d.overlap(g.path, d.abcd)) {
		d.refuse(g.what, g.path, "is in or around abcd's home, and none of the launch's own folders")
	}
	if g.write && !d.holds(d.l.Home, g.path) {
		for _, t := range sharedTemps {
			if d.holds(t, g.path) {
				d.refuse(g.what, g.path, "is in "+t+", which every program of the machine writes in")
			}
		}
	}
	d.given = append(d.given, g)
	if g.write {
		d.write = append(d.write, g.path)
	} else {
		d.read = append(d.read, g.path)
	}
}

// keep puts a store on the denied reads, there or not, under the name it is
// given and the one it has where a link leads. A link that leads nowhere, into a
// disk that is not there for one, is denied the same way as far as it resolves.
// A store whose place cannot be told refuses the launch, since its denial would
// name the wrong one.
func (d *deriver) keep(what, p, in string) {
	if !d.spelled(what, p) {
		return
	}
	real, err := d.resolve(p)
	switch {
	case errors.Is(err, syscall.ELOOP):
		d.refuse(what, p, "is or lies behind a link that leads back to itself, so it could not be denied")
		return
	case err != nil:
		d.refuse(what, p, "could not be resolved, so it could not be denied")
		return
	}
	for _, at := range list([]string{p, real}) {
		if d.spelled(what, at) {
			d.readDeny = append(d.readDeny, at)
			d.kept = append(d.kept, store{what, at, in})
		}
	}
}

// maxLinks is more links than a system follows on one path.
const maxLinks = 64

// resolve is where p leads with each link on the way followed, and from the
// first name that is not there the rest as it is written.
func (d *deriver) resolve(p string) (string, error) {
	const sep = string(filepath.Separator)
	at, rest := sep, strings.Split(strings.TrimPrefix(p, sep), sep)
	for links := 0; len(rest) > 0; {
		next := filepath.Join(at, rest[0])
		fi, err := d.look(next)
		if err != nil && nowhere(err) {
			return filepath.Join(at, filepath.Join(rest...)), nil
		}
		if err != nil {
			return "", err
		}
		rest = rest[1:]
		if fi.Mode()&fs.ModeSymlink == 0 {
			at = next
			continue
		}
		if links++; links > maxLinks {
			return "", syscall.ELOOP
		}
		to, err := os.Readlink(next)
		if err != nil {
			return "", err
		}
		if filepath.IsAbs(to) {
			at = sep
		}
		rest = append(strings.Split(to, sep), rest...)
	}
	return at, nil
}

// keepOthers denies everything below root but own, the launch's one folder
// there, or the whole of root where the launch has none.
func (d *deriver) keepOthers(what, root, own string) {
	if own == "" {
		d.keep(what, root, "")
		return
	}
	parts := under(root, own)
	if len(parts) == 0 {
		d.refuse("the launch's login", own, "is not a folder below "+d.show(root))
	}
	for dir := root; d.err == nil && len(parts) > 0; parts = parts[1:] {
		d.folder(what, dir)
		for _, n := range d.names(what, dir) {
			if n != parts[0] {
				d.keep(what, filepath.Join(dir, n), "")
			}
		}
		dir = filepath.Join(dir, parts[0])
	}
}

// repository judges the launch's checkout and its main one, whose .git every
// worktree shares.
func (d *deriver) repository() {
	l := d.l
	d.folder("the checkout", l.Checkout)
	d.folder("the main checkout", l.MainCheckout)
	d.folder("the main checkout's git directory", filepath.Join(l.MainCheckout, ".git"))
	if l.Checkout != l.MainCheckout {
		d.pointer(filepath.Join(l.Checkout, ".git"), filepath.Join(l.MainCheckout, ".git", "worktrees"))
	}
}

// tree judges a lane's worktree and reports whether it lies in abcd's store.
func (d *deriver) tree() bool {
	d.folder("the worktree", d.l.Dir)
	return d.worktree(d.l.Dir)
}

// worktree reports whether dir is one worktree of abcd's store by its place.
func (d *deriver) worktree(dir string) bool {
	p := d.below(dir)
	return len(p) >= 3 && p[0] == worktrees && rootCommit(p[1])
}

// pointer reads the .git file of a linked worktree, which must name one folder
// directly in one of homes, and gives that folder's name.
func (d *deriver) pointer(file string, homes ...string) string {
	fi := d.walk("the worktree's .git file", file, false)
	if fi == nil {
		return ""
	}
	body, err := fsutil.ReadGuarded(file, maxPointer)
	at, ok := strings.CutPrefix(strings.TrimSuffix(string(body), "\n"), "gitdir: ")
	if err != nil || !fi.Mode().IsRegular() || !ok || !filepath.IsAbs(at) || strings.ContainsAny(at, "\n\x00") {
		d.refuse("the worktree's .git file", file, "could not be read as one")
		return ""
	}
	at = filepath.Clean(at)
	for _, h := range homes {
		a, aerr := d.look(filepath.Dir(at))
		b, berr := d.look(h)
		if aerr == nil && berr == nil && os.SameFile(a, b) {
			return filepath.Base(at)
		}
	}
	d.refuse("the worktree's .git file", file, "names a git directory that is not this repository's")
	return ""
}

// below is p's parts below abcd's home, nil where it lies elsewhere.
func (d *deriver) below(p string) []string { return under(d.abcd, p) }

// under is p's parts below dir as both are spelled, nil where p is dir or lies
// elsewhere.
func under(dir, p string) []string {
	rest, ok := strings.CutPrefix(p, dir+string(filepath.Separator))
	if !ok || dir == "" || filepath.Clean(p) != p {
		return nil
	}
	return strings.Split(rest, string(filepath.Separator))
}

// within reports whether p is dir or lies in it, as both are spelled.
func within(dir, p string) bool { return p == dir || under(dir, p) != nil }

// overlap reports whether one of a and b is, or lies in, the other.
func (d *deriver) overlap(a, b string) bool { return d.holds(a, b) || d.holds(b, a) }

// holds reports whether inner is outer or lies in it, by name as the volume
// compares names and by what is on disk, so a second spelling, a second mount
// or a hard link of the same thing is caught. What cannot be looked at is held.
func (d *deriver) holds(outer, inner string) bool {
	if fsutil.PathWithin(inner, outer, d.fold) {
		return true
	}
	o, err := d.look(outer)
	if err != nil {
		return !nowhere(err)
	}
	for at := inner; ; at = filepath.Dir(at) {
		i, err := d.look(at)
		switch {
		case err == nil && os.SameFile(o, i):
			return true
		case err != nil && !nowhere(err):
			return true
		case at == filepath.Dir(at):
			return false
		}
	}
}
