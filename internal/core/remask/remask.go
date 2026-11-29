// Package remask re-masks the home path in records abcd's own local stores
// hold that were written before the current masking, the way the redacting
// writers mask it today (scanner.RemaskCallerHome).
//
// It reports by default. Run with Apply false reads every store and names
// each file it would rewrite, with how many spans it would mask, and changes
// nothing; Apply true rewrites those files.
//
// Every store is opened as one directory and every read and write goes
// through that directory's os.Root, so nothing outside the store is reached.
// Each level down to the store is judged before it is opened, and a symlink at
// any of them refuses the store. Inside the store a symlink, whether a file or
// a directory, is reported and never followed. A file that is not valid UTF-8,
// or holds a NUL byte, is not text the sweep can vouch for, and is reported
// and left alone. A rewrite is atomic and keeps the file's permission bits.
// It holds the lock the store's own writer holds (see stores) across a
// re-read of the file, the comparison with the bytes the sweep read, and the
// rename, and skips a file whose bytes changed since the sweep read them, so
// a writer that takes that lock and a rewrite never interleave.
//
// Nothing this package returns names the home: a store is named in tilde or
// checkout-relative form and a file by its path inside the store.
//
// A checkout's local tier is read only when the checkout passes the
// declaration the transcript store's own writer reads
// (history.LocalStoreDeclared), and a file git tracks is never rewritten in
// any store, so a file a repository committed at a store's path is left as
// it is.
//
// The stores are the ones whose writers redact the home path at write time
// and that hold no digest of their own bytes. Raw staging, archives that
// carry a digest of each file they hold, a store whose writer keeps a path
// whole by design, and every committed record are not among them. A file that
// is gone by the time the sweep reaches it (a record a writer replaced) is
// not reported: there is nothing left of it to mask.
package remask

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/findings"
	"github.com/intentdriven/abcd/internal/core/history"
	"github.com/intentdriven/abcd/internal/core/memnote"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// Base says what a store's directory is relative to.
type Base int

const (
	// BaseHome is a store under the person's home, in abcd's home.
	BaseHome Base = iota
	// BaseCheckout is a store in a checkout's local tier.
	BaseCheckout
)

// Store is one store the sweep reads: where it is and which of its files
// are records.
type Store struct {
	// Name is what a report calls the store.
	Name string
	// Base and Dir locate the store: Dir is slash-separated and relative to
	// the home or the checkout.
	Base Base
	Dir  string
	// Patterns are the records, slash-separated and relative to Dir, one
	// path.Match pattern per segment.
	Patterns []string
	// lock runs fn holding the lock the store's writer holds over the record
	// at rel, given the store's directory; nil where the writer takes none.
	lock func(dir, rel string, fn func() error) error
}

// File is one record that holds the home path.
type File struct {
	// Path is the file's path inside its store, slash-separated.
	Path string `json:"path"`
	// Spans is how many spans are masked in it.
	Spans int `json:"spans"`
	// Wrote is whether this run rewrote it.
	Wrote bool `json:"wrote"`
}

// Skipped is a file the sweep did not judge or did not rewrite, and why.
type Skipped struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// StoreReport is what the sweep found in one store.
type StoreReport struct {
	Store string `json:"store"`
	// Where names the store's directory in tilde or checkout-relative form.
	Where string `json:"where"`
	// Absent is set when the store's directory does not exist.
	Absent bool `json:"absent,omitempty"`
	// Refused says why the store could not be opened, when it could not.
	Refused string `json:"refused,omitempty"`
	// Read is how many of its records were read.
	Read    int       `json:"read"`
	Files   []File    `json:"files"`
	Skipped []Skipped `json:"skipped"`
}

// Result is a whole run.
type Result struct {
	// Applied is whether the run rewrote files; false is a practice run.
	Applied bool          `json:"applied"`
	Stores  []StoreReport `json:"stores"`
	// Files and Spans total the files that hold the home path, and the spans
	// in them.
	Files int `json:"files"`
	Spans int `json:"spans"`
	// Wrote is how many files were rewritten.
	Wrote int `json:"wrote"`
}

// Options is one run.
type Options struct {
	// Home is the person's home: abcd's home stores are under it.
	Home string
	// Homes are the home spellings to mask, each in every spelling
	// scanner.RemaskCallerHome reads. Empty means Home alone.
	Homes []string
	// Checkout is the checkout whose local tier is swept; empty sweeps none.
	Checkout string
	// Apply rewrites; without it nothing is changed.
	Apply bool
}

// maxRecordBytes is the largest file the sweep reads whole, the transcript
// store's own cap on a record.
const maxRecordBytes = 64 << 20

// stores is every store the sweep covers, in the order it reports them. The
// launch ledger under ~/.abcd.noindex/agents/ is not among them: its writer
// masks the home in an entry's reason alone and keeps the repository's path
// whole by design, so re-masking that path would not be the writer's masking.
//
// Each rewrite holds its store writer's own lock: the lock beside a
// transcript lane's records, a findings root's lock, and the flock on abcd's
// home folder the memory notes' writer takes. The records at the earlier
// transcript location have no writer but the move off it, which takes no
// lock, and an idea verdict is created once, exclusively, and never
// rewritten by its writer, which takes none either.
func stores(home string) []Store {
	names := []string{"transcripts", "transcripts (earlier location)", "transcripts (checkout)"}
	recordsLock := func(dir, rel string, fn func() error) error {
		return history.WithRecordsLock(filepath.Join(dir, filepath.Dir(filepath.FromSlash(rel))), fn)
	}
	var out []Store
	for i, p := range history.RecordPlaces() {
		base, lock := BaseHome, recordsLock
		if p.Local {
			base = BaseCheckout
		}
		if i == 1 {
			lock = nil
		}
		out = append(out, Store{Name: names[i], Base: base, Dir: p.Dir, Patterns: []string{p.Pattern}, lock: lock})
	}
	return append(out,
		Store{Name: "findings", Base: BaseHome, Dir: abcdhome.Rel("findings"), Patterns: []string{"*/open/*.json", "*/private/*.json", "*/settled/*.json"},
			lock: func(_, rel string, fn func() error) error {
				st, err := findings.NewStore(home, strings.SplitN(rel, "/", 2)[0])
				if err != nil {
					return err
				}
				return st.WithLock(context.Background(), fn)
			}},
		// The private verdicts of abcd ideate (ideate.PrivateRel).
		Store{Name: "ideas", Base: BaseHome, Dir: abcdhome.Rel("ideas"), Patterns: []string{"*/*.md"}},
		// The machine layer of the memory notes (memnote.MachineRelPath).
		Store{Name: "memory notes", Base: BaseHome, Dir: abcdhome.Rel(), Patterns: []string{"memory.json"},
			lock: func(_, _ string, fn func() error) error { return memnote.WithMachineLock(home, fn) }},
	)
}

// Run sweeps the stores opts names. It returns an error only when there is
// no home to sweep; a store that cannot be opened, or a file that cannot be
// read or rewritten, is reported in the result.
func Run(opts Options) (Result, error) {
	if !filepath.IsAbs(opts.Home) {
		return Result{}, errors.New("remask: no absolute home to sweep")
	}
	homes := maskedHomes(opts)
	res := Result{Applied: opts.Apply, Stores: []StoreReport{}}
	for _, s := range stores(opts.Home) {
		rep := sweepStore(opts, homes, s)
		for _, f := range rep.Files {
			res.Files++
			res.Spans += f.Spans
			if f.Wrote {
				res.Wrote++
			}
		}
		res.Stores = append(res.Stores, rep)
	}
	return res, nil
}

// maskedHomes is each home to mask, less a trailing separator, leaving out
// one that names no one (empty, relative or root-level), which would match
// every path.
func maskedHomes(opts Options) []string {
	in := opts.Homes
	if len(in) == 0 {
		in = []string{opts.Home}
	}
	var out []string
	for _, h := range in {
		h = strings.TrimRight(h, string(os.PathSeparator))
		if len(fsutil.HomeSpellings(h)) == 0 || slices.Contains(out, h) {
			continue
		}
		out = append(out, h)
	}
	return out
}

// mask is text with every home masked, and how many spans were.
func mask(text string, homes []string) (string, int) {
	total := 0
	for _, h := range homes {
		var n int
		text, n = scanner.RemaskCallerHome(text, h)
		total += n
	}
	return text, total
}

// sweep is one store's run.
type sweep struct {
	root  *os.Root
	homes []string
	apply bool
	rep   *StoreReport
	seen  map[string]bool
	shown func(string) string
	// tracked is the store-relative paths git tracks, folded where the
	// filesystem folds case.
	tracked map[string]bool
	// store and dir are the store swept and its directory, for its lock.
	store Store
	dir   string
}

// maxTrackedListing bounds git's list of the files it tracks in one store.
const maxTrackedListing = 16 << 20

// trackedIn is every file git tracks under dir, by its path relative to dir,
// or why that could not be learned. Outside any work tree git tracks
// nothing there; in a checkout's store the checkout must answer, and a store
// git cannot answer for is not swept.
func trackedIn(dir string, mustAnswer bool) (map[string]bool, string) {
	out := map[string]bool{}
	if _, err := gitutil.Toplevel(dir); err != nil {
		if mustAnswer {
			return nil, "git could not say which of its files it tracks, so none is rewritten"
		}
		return out, ""
	}
	listing, err := gitutil.RunCappedBytes(dir, maxTrackedListing, "ls-files", "-z", "--", ".")
	if err != nil {
		return nil, "git could not say which of its files it tracks, so none is rewritten"
	}
	for _, p := range bytes.Split(listing, []byte{0}) {
		if len(p) > 0 {
			out[trackedKey(string(p))] = true
		}
	}
	return out, ""
}

// trackedKey is a store-relative path as the tracked set holds it.
func trackedKey(rel string) string {
	if fsutil.CaseFoldingFS() {
		return strings.ToLower(rel)
	}
	return rel
}

func sweepStore(opts Options, homes []string, s Store) StoreReport {
	rep := StoreReport{Store: s.Name, Files: []File{}, Skipped: []Skipped{}}
	base := opts.Home
	rep.Where = "~/" + s.Dir
	if s.Base == BaseCheckout {
		base, rep.Where = opts.Checkout, s.Dir
		if base == "" {
			rep.Absent = true
			return rep
		}
		// The writer keeps a checkout's transcripts in its local tier only
		// where the person declared it; anywhere else a file there was not
		// written by the store, whatever its name.
		if !history.LocalStoreDeclared(base) {
			rep.Refused = "this checkout is not declared in " + history.LocalRootsDisplay +
				", so the store keeps none of its transcripts here"
			return rep
		}
	}
	shown := func(msg string) string {
		if s.Base == BaseCheckout {
			msg = fsutil.RedactRoot(msg, base, ".")
		}
		return termsafe.Sanitize(fsutil.RedactHomeAt(fsutil.RedactHome(msg), append([]string{opts.Home}, homes...)...))
	}
	root, err := fsutil.OpenHomeScope(base, s.Dir)
	if err != nil {
		var link *fsutil.HomeScopeLinkError
		switch {
		case errors.Is(err, fs.ErrNotExist):
			rep.Absent = true
		case errors.As(err, &link):
			rep.Refused = "a folder on the way to it is a symlink, which the sweep does not follow"
		case errors.Is(err, fsutil.ErrNotRealDir):
			rep.Refused = "a folder on the way to it is not a directory"
		default:
			rep.Refused = "it could not be opened: " + shown(err.Error())
		}
		return rep
	}
	defer root.Close()
	tracked, why := trackedIn(filepath.Join(base, filepath.FromSlash(s.Dir)), s.Base == BaseCheckout)
	if why != "" {
		rep.Refused = why
		return rep
	}
	sw := &sweep{root: root, homes: homes, apply: opts.Apply, rep: &rep, seen: map[string]bool{}, shown: shown, tracked: tracked,
		store: s, dir: filepath.Join(base, filepath.FromSlash(s.Dir))}
	for _, p := range s.Patterns {
		sw.walk(".", strings.Split(p, "/"))
	}
	slices.SortFunc(rep.Files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	slices.SortFunc(rep.Skipped, func(a, b Skipped) int { return strings.Compare(a.Path, b.Path) })
	return rep
}

// skip reports rel once, where the walk meets it.
func (sw *sweep) skip(rel, why string) {
	if sw.seen[rel] {
		return
	}
	sw.seen[rel] = true
	sw.note(rel, why)
}

// note reports rel, which the walk has already claimed for file.
func (sw *sweep) note(rel, why string) {
	sw.rep.Skipped = append(sw.rep.Skipped, Skipped{Path: sw.shown(rel), Reason: why})
}

// walk matches segs below dir: each entry is judged by its own type, never
// its target's, so a symlink is reported where it stands and the walk goes no
// further through it.
func (sw *sweep) walk(dir string, segs []string) {
	var entries []fs.FileInfo
	if hasMeta(segs[0]) {
		des, err := fs.ReadDir(sw.root.FS(), dir)
		if err != nil {
			sw.skip(dir, "the folder could not be read: "+sw.shown(err.Error()))
			return
		}
		for _, d := range des {
			if ok, _ := path.Match(segs[0], d.Name()); !ok {
				continue
			}
			info, err := sw.root.Lstat(path.Join(dir, d.Name()))
			if errors.Is(err, fs.ErrNotExist) {
				continue // gone since the listing
			}
			if err != nil {
				sw.skip(path.Join(dir, d.Name()), "could not be read: "+sw.shown(err.Error()))
				continue
			}
			entries = append(entries, info)
		}
	} else {
		info, err := sw.root.Lstat(path.Join(dir, segs[0]))
		if errors.Is(err, fs.ErrNotExist) {
			return
		}
		if err != nil {
			sw.skip(path.Join(dir, segs[0]), "could not be read: "+sw.shown(err.Error()))
			return
		}
		entries = append(entries, info)
	}
	for _, info := range entries {
		rel := path.Join(dir, info.Name())
		mode := info.Mode()
		switch {
		case mode&fs.ModeSymlink != 0:
			sw.skip(rel, "a symlink, which the sweep does not follow")
		case len(segs) > 1:
			if mode.IsDir() {
				sw.walk(rel, segs[1:])
			}
		case mode.IsRegular():
			if !sw.seen[rel] {
				sw.seen[rel] = true
				sw.file(rel)
			}
		case !mode.IsDir():
			sw.skip(rel, "not a regular file")
		}
	}
}

// hasMeta reports whether a pattern segment holds a path.Match metacharacter.
func hasMeta(seg string) bool { return strings.ContainsAny(seg, `*?[\`) }

// file judges one record, and rewrites it when asked.
func (sw *sweep) file(rel string) {
	if sw.tracked[trackedKey(rel)] {
		sw.note(rel, "tracked by git; a committed file is not the store's to rewrite")
		return
	}
	data, err := fsutil.ReadGuardedInRoot(sw.root, rel, maxRecordBytes)
	switch {
	case errors.Is(err, fsutil.ErrTooBig):
		sw.note(rel, fmt.Sprintf("larger than the %d MiB the sweep reads whole", maxRecordBytes>>20))
		return
	case errors.Is(err, fs.ErrNotExist):
		return // gone since the walk met it
	case errors.Is(err, fsutil.ErrNotRegular):
		sw.note(rel, "not a regular file, or replaced by a symlink, which the sweep does not follow")
		return
	case err != nil:
		sw.note(rel, "could not be read: "+sw.shown(err.Error()))
		return
	}
	sw.rep.Read++
	if !isText(data) {
		sw.note(rel, "not text (not UTF-8, or it holds a NUL byte), so the sweep cannot vouch for a rewrite")
		return
	}
	out, n := mask(string(data), sw.homes)
	if n == 0 || out == string(data) {
		return
	}
	f := File{Path: sw.shown(rel), Spans: n}
	if sw.apply {
		if err := sw.rewrite(rel, data, []byte(out)); err != nil {
			sw.note(rel, "not rewritten: "+err.Error())
		} else {
			f.Wrote = true
		}
	}
	sw.rep.Files = append(sw.rep.Files, f)
}

// beforeReread is called in an apply run as each rewrite starts, under the
// store writer's lock, before the file is read again: a seam a test uses to
// act as a writer at that moment. It is nil in production.
var beforeReread func(store, rel string)

// rewrite lays out over rel, atomically and with rel's own mode, after
// re-reading rel and finding it still holds was, all under the store
// writer's lock where it has one.
func (sw *sweep) rewrite(rel string, was, out []byte) error {
	if sw.store.lock == nil {
		return sw.rewriteLocked(rel, was, out)
	}
	var inner error
	err := sw.store.lock(sw.dir, rel, func() error {
		inner = sw.rewriteLocked(rel, was, out)
		return inner
	})
	if inner != nil {
		return inner
	}
	if err != nil {
		return errors.New("the store's lock could not be taken: " + sw.shown(err.Error()))
	}
	return nil
}

// rewriteLocked is rewrite under the store's lock, where it has one.
func (sw *sweep) rewriteLocked(rel string, was, out []byte) error {
	if beforeReread != nil {
		beforeReread(sw.store.Name, rel)
	}
	now, err := fsutil.ReadGuardedInRoot(sw.root, rel, maxRecordBytes)
	if err != nil {
		return errors.New("it could not be read again before the rewrite: " + sw.shown(err.Error()))
	}
	if !bytes.Equal(now, was) {
		return errors.New("it changed while it was being swept; run again")
	}
	if err := fsutil.WriteFileAtomicPreserveModeInRoot(sw.root, rel, out); err != nil {
		return errors.New(sw.shown(err.Error()))
	}
	return nil
}

// isText is whether data is text the sweep can vouch for: valid UTF-8 with
// no NUL byte, the worktree notes archive's own test.
func isText(data []byte) bool {
	return utf8.Valid(data) && bytes.IndexByte(data, 0) < 0
}
