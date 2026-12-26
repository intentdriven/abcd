package checklist

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// tracked.go — which of the checklist's files git's index holds. Git compares
// names byte for byte, and a volume may open one file by several spellings, by
// rules that differ between volumes. So the whole index is read, and where an
// entry is not spelt as the checklist spells a name, the volume is asked
// whether it takes the two for one.

// askedPaths is the files git is asked about, in the order a refusal names
// them: the list under its old name and its new one, the last good copy, the
// record of what is still to be told, and the drop tips.
var askedPaths = []string{OldFileRelPath, FileRelPath, LastGoodRelPath, UntoldRelPath, DroppedHeadsRelPath}

// errCutShort is the caller's time ending while index entries were still being
// compared, git having answered.
var errCutShort = errors.New("comparing the index entries was cut short")

// trackedFiles is which of askedPaths git's index holds, staged or
// committed, as paths relative to repoRoot. A file git tracks came with the
// clone, written by whoever committed it, and Read injects nothing a
// repository supplies. A directory with no .git at or above it has no index,
// so it tracks nothing; inside a checkout, any failure of git (absent, or
// refusing a checkout another account owns) is an error, since the files
// cannot then be vouched for.
func trackedFiles(ctx context.Context, repoRoot string) (map[string][]string, error) {
	return trackedOf(ctx, repoRoot, askedPaths)
}

// trackedOf is trackedFiles for the files at rels.
func trackedOf(ctx context.Context, repoRoot string, rels []string) (map[string][]string, error) {
	// Git lists its index from the working tree's top, so a checkout root
	// below the top is named from there.
	top, above := repoRoot, ""
	if t := gitutil.RepoShapedRoot(repoRoot); t != "" {
		if r, err := filepath.Rel(t, repoRoot); err == nil && r != "." {
			top, above = t, filepath.ToSlash(r)+"/"
		}
	}
	// The whole index, read to its end, so the answer is complete however
	// long it is; which entries are the checklist's is decided here.
	entries, err := gitList(ctx, top)
	if err != nil {
		if !underGit(repoRoot) {
			return nil, nil
		}
		return nil, err
	}
	v := &volume{top: top, probeIn: above + TierRelPath, known: map[[3]string]bool{}}
	tracked := map[string][]string{}
	for _, rel := range rels {
		want := strings.Split(above+rel, "/")
		for _, entry := range entries {
			// An index may be long and each question to the volume slow, so
			// the caller's time is looked at as it goes. What is found by
			// then is not an answer: the rest may hold one of the files.
			if err := ctx.Err(); err != nil {
				return nil, fmt.Errorf("%w: %w", errCutShort, err)
			}
			if v.holds(entry, want) {
				tracked[rel] = append(tracked[rel], entry)
			}
		}
	}
	return tracked, nil
}

// volume is the questions one reading of the index asks about spellings.
type volume struct {
	// top is the working tree's top, and probeIn the local tier below it.
	top, probeIn string
	// known is the answers so far, by folder, spelling and name.
	known map[[3]string]bool
}

// holds says the index entry is the file want names, lies below it, or is a
// folder on the way to it. want is the name's components from the top.
func (v *volume) holds(entry string, want []string) bool {
	rest := entry
	for i, name := range want {
		part, more, below := strings.Cut(rest, "/")
		if part != name {
			if !mayBeOne(part, name) {
				return false
			}
			key := [3]string{path.Join(want[:i]...), part, name}
			same, ok := v.known[key]
			if !ok {
				same = sameName(v.top, v.probeIn, key[0], part, name)
				v.known[key] = same
			}
			if !same {
				return false
			}
		}
		if !below {
			// An entry that stops here is the file, or a folder above it:
			// a link or a submodule standing where the folder would.
			return true
		}
		rest = more
	}
	return true
}

// mayBeOne says whether any volume might take the spelling for name, so that
// the volume is worth asking. Two ASCII names that differ in more than letter
// case are two names everywhere, save the forms a foreign filesystem adds: a
// trailing dot or space, and a short name with a tilde.
func mayBeOne(spelling, name string) bool {
	if strings.EqualFold(spelling, name) || !isASCII(spelling) || !isASCII(name) {
		return true
	}
	return strings.TrimRight(spelling, ". ") != spelling || strings.Contains(spelling, "~")
}

func isASCII(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return r > unicode.MaxASCII }) < 0
}

// sameName is volumeSameName, held as a var so a test can stand in a volume of
// either kind.
var sameName = volumeSameName

// volumeSameName says the volume opens spelling and name, in the folder dir
// below top, as one. Where either is there, the volume answers for the two of
// them; where neither is, it is asked with a file of each made-up name in the
// local tier, probeIn. A question that cannot be put counts as yes.
func volumeSameName(top, probeIn, dir, spelling, name string) bool {
	at := func(part string) (fs.FileInfo, error) {
		return os.Lstat(filepath.Join(top, filepath.FromSlash(dir), part))
	}
	a, errA := at(spelling)
	b, errB := at(name)
	switch {
	case noSuchName(errA) && noSuchName(errB):
		return probeSameName(filepath.Join(top, filepath.FromSlash(probeIn)), spelling, name)
	case noSuchName(errA) || noSuchName(errB):
		return false
	case errA != nil || errB != nil:
		return true
	}
	return os.SameFile(a, b)
}

// noSuchName says nothing is, or could be, at the name Lstat was asked for.
func noSuchName(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) ||
		errors.Is(err, syscall.ENAMETOOLONG) || errors.Is(err, syscall.EILSEQ)
}

// probeSameName makes a file under name in dir, looks for it under spelling,
// and removes it. Both carry the atomic writer's temp prefix, so one a killed
// process leaves is removed by a later write.
func probeSameName(dir, spelling, name string) bool {
	prefix := filepath.Join(dir, fmt.Sprintf("%sname-%d-%d-", tempPrefix, os.Getpid(), time.Now().UnixNano()))
	f, err := os.OpenFile(prefix+name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, storePerm)
	if err != nil {
		return true
	}
	defer os.Remove(prefix + name)
	made, err := f.Stat()
	f.Close()
	if err != nil {
		return true
	}
	found, err := os.Lstat(prefix + spelling)
	switch {
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.EILSEQ):
		return false
	case err != nil:
		return true
	}
	return os.SameFile(made, found)
}

// trackedRespelt starts the clause for a file tracked under an entry that is
// not spelt as the file is, and respeltRepair says what to do about it.
const (
	trackedRespelt = "is tracked by git under another index entry"
	respeltRepair  = "untrack that entry, which `abcd checklist add` names, with `git rm --cached`"
)

// trackedReason is the reader's clause for a file git tracks as entries. It
// reaches a session's context, so it carries no entry: the write's refusal is
// where one is named.
func trackedReason(rel string, entries []string) string {
	how := "is tracked by git"
	if respelt(rel, entries) {
		how = trackedRespelt
	}
	return how + cameWithCheckout
}

// respelt says none of the entries that make rel tracked is rel's own path.
func respelt(rel string, entries []string) bool {
	return !slices.ContainsFunc(entries, func(e string) bool { return e == rel || strings.HasSuffix(e, "/"+rel) })
}

// TrackedError is ErrTracked naming the index entries to untrack.
type TrackedError struct{ Entries []string }

// Is matches ErrTracked, so a caller tests for that.
func (e *TrackedError) Is(target error) bool { return target == ErrTracked }

// maxNamedEntry bounds what a refusal prints of one index entry.
const maxNamedEntry = 200

// Error names the first entry. An entry is text the repository supplied, so it
// is printed quoted, in ASCII, and cut to a bound.
func (e *TrackedError) Error() string {
	entry, more := e.Entries[0], ""
	if len(entry) > maxNamedEntry {
		entry, more = entry[:maxNamedEntry], " (cut)"
	}
	if n := len(e.Entries) - 1; n > 0 {
		more += fmt.Sprintf(" and %d more", n)
	}
	return fmt.Sprintf("checklist: git tracks the checklist in this checkout, as the index entry %+q%s; "+
		"first run `git rm --cached` on it, standing at the top level of the working tree", entry, more)
}

// trackedError is the refusal over what trackedFiles found.
func trackedError(tracked map[string][]string) error {
	var all []string
	for _, rel := range askedPaths {
		all = union(all, tracked[rel])
	}
	return &TrackedError{Entries: all}
}

// trackedRefusal is a write's refusal when trackedFiles failed with err.
func trackedRefusal(err error) error {
	// A failed look at a kept file says itself.
	var look *lookError
	if errors.As(err, &look) {
		return err
	}
	if errors.Is(err, gitutil.ErrLaneHeld) {
		return fmt.Errorf("%w: %w", ErrLaneHeld, err)
	}
	return fmt.Errorf("checklist: asking git whether the checklist is tracked: %w", err)
}

// underGit is whether repoRoot or a directory above it holds a .git entry,
// a directory or a gitfile alike. One that cannot be looked at may be there,
// and counts.
func underGit(repoRoot string) bool {
	dir := filepath.Clean(repoRoot)
	for {
		if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil || !noSuchName(err) {
			return true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
}
