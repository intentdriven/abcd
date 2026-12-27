package checklist

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/shellquote"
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

// fromTop is git's top level for repoRoot, and the path from there down to it,
// "" or ending in a slash. Git lists its index from the working tree's top, so
// a checkout root below the top is named from there.
func fromTop(repoRoot string) (top, above string) {
	if t := gitutil.RepoShapedRoot(repoRoot); t != "" {
		if r, err := filepath.Rel(t, repoRoot); err == nil && r != "." {
			return t, filepath.ToSlash(r) + "/"
		}
	}
	return repoRoot, ""
}

// trackedOf is trackedFiles for the files at rels.
func trackedOf(ctx context.Context, repoRoot string, rels []string) (map[string][]string, error) {
	top, above := fromTop(repoRoot)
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
// not spelt as the file is. trackedRepair and respeltRepair say what to do
// about a tracked file: a reason reaches a session's context, so it carries no
// name, and the write's refusal is where the command is.
const (
	trackedRespelt = "is tracked by git under another index entry"
	trackedRepair  = "untrack it with the command `abcd checklist add` prints"
	respeltRepair  = "untrack that entry with the command `abcd checklist add` prints"
)

// trackedReason is the reader's clause for a file git tracks as entries.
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

// TrackedError is ErrTracked with what to untrack: each path in git's index,
// from the working tree's top, under which a checklist file is tracked.
type TrackedError struct{ Paths []string }

// Is matches ErrTracked, so a caller tests for that.
func (e *TrackedError) Is(target error) bool { return target == ErrTracked }

// maxNamedPaths bounds how many paths one refusal's command takes; the next
// write names what is left.
const maxNamedPaths = 5

func (e *TrackedError) Error() string {
	paths, more := e.Paths, ""
	if n := len(paths) - maxNamedPaths; n > 0 {
		paths, more = paths[:maxNamedPaths], fmt.Sprintf(". %d more are left, which the next write names", n)
	}
	return fmt.Sprintf("checklist: git tracks the checklist in this checkout, so nothing was written. "+
		"Git brought what is tracked here, and it need not be of your making. Once untracked, a file is "+
		"taken as one written here, so a person reads it and decides before anyone runs `%s` in "+
		"this working tree. Then run the command again%s", untrackCommand(paths), more)
}

// plainPathRe is a path the command shows as it is.
var plainPathRe = regexp.MustCompile(`\A[A-Za-z0-9._/ -]+\z`)

// topLiteral is git's pathspec for a path taken from the top of the working
// tree, with nothing in it read as a pattern.
const topLiteral = ":(top,literal)"

// untrackCommand is the command that takes paths out of git's index and leaves
// the files. The paths are the repository's to spell. One that is all plain
// bytes is a single-quoted word; where any is not, every byte outside a safe
// few is written in octal for printf, and xargs passes what printf writes to
// git as arguments, so what is printed holds only printable ASCII, and after
// the -- git reads no option among the paths. git rm can read a list of paths
// itself, but refuses to when run from a subdirectory of a working tree, which
// a checkout's root may be, so that option is not used.
func untrackCommand(paths []string) string {
	const remove = "git rm --cached -r -f"
	if !slices.ContainsFunc(paths, func(p string) bool { return !plainPathRe.MatchString(p) }) {
		words := make([]string, len(paths))
		for i, p := range paths {
			words[i] = shellquote.Single(topLiteral + p)
		}
		return remove + " -- " + strings.Join(words, " ")
	}
	var fed strings.Builder
	for _, p := range paths {
		fed.WriteString(topLiteral)
		for _, c := range []byte(p) {
			if c < utf8.RuneSelf && plainPathRe.Match([]byte{c}) && c != ' ' {
				fed.WriteByte(c)
				continue
			}
			fmt.Fprintf(&fed, "\\%03o", c)
		}
		fed.WriteString("\\000")
	}
	return "printf " + shellquote.Single(fed.String()) + " | xargs -0 " + remove + " --"
}

// trackedError is the refusal over what trackedFiles found in the checkout at
// repoRoot. An entry is cut at the depth of the checklist's own file, so what
// lies below it is not named and goes with it.
func trackedError(repoRoot string, tracked map[string][]string) error {
	_, above := fromTop(repoRoot)
	var all []string
	for _, rel := range askedPaths {
		depth := strings.Count(above+rel, "/") + 1
		for _, entry := range tracked[rel] {
			parts := strings.Split(entry, "/")
			all = union(all, []string{strings.Join(parts[:min(depth, len(parts))], "/")})
		}
	}
	return &TrackedError{Paths: all}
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
