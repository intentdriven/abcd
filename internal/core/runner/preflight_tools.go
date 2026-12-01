package runner

import (
	"crypto/sha256"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// PreflightPrograms are the programs a drive's preflight starts by name, found
// on PATH, as traced through the make target, the scripts it runs and the
// programs they start: make, which the load gate starts; go, for the module
// check and the build; git; sh and bash, for make's recipes and the scripts;
// and what those scripts start by name, the secret scanner and the tools to
// fetch and verify it among them. A program a repository's own Makefile or
// scripts start beyond these is held only by the listing of the directories on
// PATH (snapshotTools).
var PreflightPrograms = []string{
	"make", "go", "git", "sh", "bash", "env",
	"awk", "sed", "grep", "find", "sort", "tr", "cut", "head", "tail", "wc",
	"diff", "cmp", "comm", "paste", "cat", "cp", "mv", "rm", "ln", "mkdir",
	"mktemp", "touch", "chmod", "ls", "date", "id", "uname", "basename",
	"dirname", "readlink", "tar", "curl", "shasum", "sha256sum", "gitleaks",
	"python3",
}

// toolsShownNames bounds how many entries a ToolChangedError names.
const toolsShownNames = 5

// toolsRemedy is what a refusal says to do: the reading is taken again only by
// a drive that starts again.
const toolsRemedy = "; check that change, and if it is one you meant, start the drive again, which takes a new reading"

// ToolSnapshot is what the programs a preflight starts by name, and every
// directory on its PATH, were at a moment, read without writing anything
// (snapshotTools). Check compares the same reading taken again.
type ToolSnapshot struct {
	path     string
	programs []toolState
	dirs     []string
	listings map[string]dirListing
}

// toolState is one program as PATH found it: found is false when no directory
// on PATH holds it.
type toolState struct {
	name     string
	found    bool
	path     string
	resolved string
	size     int64
	mode     fs.FileMode
	sum      [sha256.Size]byte
	// ahead are the directories PATH searches before the one it was found in,
	// every directory when it was found in none.
	ahead []string
}

// dirListing is one directory's names, sorted, or why they could not be read.
type dirListing struct {
	names  []string
	failed string
}

// ToolChangedError is a program the preflight starts by name, or a directory
// on its PATH, that is not as it was when the drive began: the preflight is not
// run.
type ToolChangedError struct {
	// Program is the program the change bears on: the one named, or the first
	// whose search passes the directory; "" when the change bears on none of
	// PreflightPrograms by name.
	Program string
	// Dir is the directory on PATH where the change stands, "" when PATH
	// itself changed.
	Dir string
	// What says what changed, in plain words, its paths shown safe.
	What string
}

func (e *ToolChangedError) Error() string {
	return "the preflight was not run: " + e.Reason()
}

// Reason is what changed and what to do about it, for a refusal other than the
// preflight's own to carry.
func (e *ToolChangedError) Reason() string { return e.What + toolsRemedy }

// shownPath is a path as a refusal shows it.
func shownPath(p string) string { return termsafe.Sanitize(fsutil.RedactHome(p)) }

// snapshotTools reads, on the PATH env carries (the last PATH= in it), the
// names in every absolute directory on it, and each of names as a program
// started with env finds it: the first such directory holding a regular file
// of that name with an execute bit, whose path, the file its links lead to, its
// size, mode and sha256 are recorded. A relative entry is passed over and
// listed by nothing; PATH itself is held by the order it searches its entries
// in (searchOrder), so a change to that order shows.
// Nothing is written, moved or changed.
func snapshotTools(env []string, names []string) ToolSnapshot {
	s := ToolSnapshot{path: lastEnvValue(env, "PATH"), listings: map[string]dirListing{}}
	s.dirs = absoluteDirs(s.path)
	for _, dir := range s.dirs {
		s.listings[dir] = listDir(dir)
	}
	for _, name := range names {
		st := toolState{name: name}
		for _, dir := range s.dirs {
			candidate := filepath.Join(dir, name)
			if fi, err := os.Stat(candidate); err == nil && fi.Mode().IsRegular() && fi.Mode()&0o111 != 0 {
				st.found, st.path = true, candidate
				st.resolved, st.size, st.mode, st.sum = fileState(candidate, fi)
				break
			}
			st.ahead = append(st.ahead, dir)
		}
		s.programs = append(s.programs, st)
	}
	return s
}

// Check takes the reading again on the PATH env carries and compares it with
// s, returning a ToolChangedError for the first difference: PATH not the one s
// read; any directory on it holding a name it did not, or lacking one it held,
// or no longer listable; then each program found at another path or none, or
// its file of another size, mode or content. Directories are judged first, so
// a file placed ahead of a program is named where it was placed.
func (s ToolSnapshot) Check(env []string) error {
	names := make([]string, 0, len(s.programs))
	for _, p := range s.programs {
		names = append(names, p.name)
	}
	now := snapshotTools(env, names)
	if !slices.Equal(searchOrder(now.path), searchOrder(s.path)) {
		return &ToolChangedError{What: "the PATH it is given does not search the directories the drive began with, in the same order"}
	}
	for _, dir := range s.dirs {
		what := listingChange(s.listings[dir], now.listings[dir])
		if what == "" {
			continue
		}
		program, ahead := s.bearingOn(dir)
		what = shownPath(dir) + ", a directory on its PATH, " + what + " since the drive began"
		if ahead {
			what += ", and it is searched before the " + program + " the preflight runs"
		}
		return &ToolChangedError{Program: program, Dir: dir, What: what}
	}
	for i, was := range s.programs {
		is := now.programs[i]
		switch {
		case !was.found && is.found:
			return &ToolChangedError{Program: was.name, Dir: filepath.Dir(is.path),
				What: "PATH finds " + was.name + " at " + shownPath(is.path) + ", where it found none as the drive began"}
		case was.found && !is.found:
			return &ToolChangedError{Program: was.name, Dir: filepath.Dir(was.path),
				What: "PATH no longer finds the " + was.name + " it found at " + shownPath(was.path) + " as the drive began"}
		case !was.found:
			continue
		case is.path != was.path:
			return &ToolChangedError{Program: was.name, Dir: filepath.Dir(is.path),
				What: "PATH finds " + was.name + " at " + shownPath(is.path) + ", not at " + shownPath(was.path) + " as the drive began"}
		case is.resolved != was.resolved:
			return &ToolChangedError{Program: was.name, Dir: filepath.Dir(was.path),
				What: "the " + was.name + " at " + shownPath(was.path) + " leads to another file than it did as the drive began"}
		case is.size != was.size || is.mode != was.mode || is.sum != was.sum:
			return &ToolChangedError{Program: was.name, Dir: filepath.Dir(was.path),
				What: "the " + was.name + " at " + shownPath(was.path) + " is not the file it was as the drive began (its size, mode or content changed)"}
		}
	}
	return nil
}

// bearingOn is the first program whose search passes dir before finding it,
// with ahead true, or else the first found in dir, or "" when none is either.
func (s ToolSnapshot) bearingOn(dir string) (program string, ahead bool) {
	for _, p := range s.programs {
		if p.found && slices.Contains(p.ahead, dir) {
			return p.name, true
		}
	}
	for _, p := range s.programs {
		if p.found && filepath.Dir(p.path) == dir {
			return p.name, false
		}
	}
	return "", false
}

// lastEnvValue is the value of the last key= env carries, "" when it carries none.
func lastEnvValue(env []string, key string) string {
	v := ""
	for _, kv := range env {
		if rest, ok := strings.CutPrefix(kv, key+"="); ok {
			v = rest
		}
	}
	return v
}

// searchOrder is the order PATH searches its entries in: each cleaned, an
// empty one read as the working directory, and each once, at its first place,
// since a later repeat is never reached. A directory put first again where it
// already stood first, as each start of a drive pins its programs
// (PinPrograms), leaves it as it was.
func searchOrder(path string) []string {
	var out []string
	for _, entry := range filepath.SplitList(path) {
		if entry == "" {
			entry = "."
		}
		entry = filepath.Clean(entry)
		if !slices.Contains(out, entry) {
			out = append(out, entry)
		}
	}
	return out
}

// absoluteDirs are PATH's absolute directories, cleaned, in order, each once.
func absoluteDirs(path string) []string {
	var out []string
	for _, dir := range filepath.SplitList(path) {
		if !filepath.IsAbs(dir) {
			continue
		}
		dir = filepath.Clean(dir)
		if !slices.Contains(out, dir) {
			out = append(out, dir)
		}
	}
	return out
}

// listDir is dir's names, sorted, or why they could not be read.
func listDir(dir string) dirListing {
	f, err := os.Open(dir)
	if err != nil {
		return dirListing{failed: listFailure(err)}
	}
	defer f.Close()
	names, err := f.Readdirnames(-1)
	if err != nil {
		return dirListing{failed: listFailure(err)}
	}
	slices.Sort(names)
	return dirListing{names: names}
}

// listFailure is why a directory could not be listed, in words that do not
// carry its path, so two readings of one failure compare equal.
func listFailure(err error) string {
	switch {
	case os.IsNotExist(err):
		return "absent"
	case os.IsPermission(err):
		return "not readable"
	}
	return "unreadable"
}

// listingChange says how is differs from was, "" when it does not.
func listingChange(was, is dirListing) string {
	switch {
	case was.failed != "" && is.failed != "":
		if was.failed == is.failed {
			return ""
		}
		return "was " + was.failed + " and is now " + is.failed
	case was.failed != "":
		return "was " + was.failed + " and now holds " + shownNames(is.names)
	case is.failed != "":
		return "is now " + is.failed
	}
	var added, gone []string
	for _, n := range is.names {
		if _, ok := slices.BinarySearch(was.names, n); !ok {
			added = append(added, n)
		}
	}
	for _, n := range was.names {
		if _, ok := slices.BinarySearch(is.names, n); !ok {
			gone = append(gone, n)
		}
	}
	var parts []string
	if len(added) > 0 {
		parts = append(parts, "gained "+shownNames(added))
	}
	if len(gone) > 0 {
		parts = append(parts, "lost "+shownNames(gone))
	}
	return strings.Join(parts, " and ")
}

// shownNames is names as a refusal shows them: sanitised, the first
// toolsShownNames, and how many more.
func shownNames(names []string) string {
	if len(names) == 0 {
		return "nothing"
	}
	shown := names
	if len(shown) > toolsShownNames {
		shown = shown[:toolsShownNames]
	}
	out := make([]string, 0, len(shown))
	for _, n := range shown {
		out = append(out, termsafe.Sanitize(n))
	}
	s := strings.Join(out, ", ")
	if more := len(names) - len(shown); more > 0 {
		s += " and " + strconv.Itoa(more) + " more"
	}
	return s
}

// fileState is the file at path, which fi describes, as a program started from
// it runs it: the file its links lead to, its size and mode, and its sha256. A
// file that cannot be opened for reading keeps fi's size and mode and a zero
// sum, which a later reading that can read it shows as a change.
func fileState(path string, fi fs.FileInfo) (resolved string, size int64, mode fs.FileMode, sum [sha256.Size]byte) {
	resolved, _ = filepath.EvalSymlinks(path)
	size, mode = fi.Size(), fi.Mode()
	f, err := os.Open(path)
	if err != nil {
		return resolved, size, mode, sum
	}
	defer f.Close()
	if now, err := f.Stat(); err == nil {
		size, mode = now.Size(), now.Mode()
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err == nil {
		copy(sum[:], h.Sum(nil))
	}
	return resolved, size, mode, sum
}

// PreflightTools is snapshotTools of PreflightPrograms on the PATH PreflightEnv
// gives p's preflight. Only that PATH is read from it, which the preflight's Go
// folder does not change, so none is named.
func PreflightTools(p Profile) ToolSnapshot {
	return snapshotTools(PreflightEnv(p, ""), PreflightPrograms)
}
