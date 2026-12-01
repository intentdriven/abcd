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
// on PATH: make, which the load gate starts; go, which the module check and the
// preflight's build run; git, which the drive asks of origin and the preflight
// runs; and sh and bash, which make's recipes and the scripts they call run.
var PreflightPrograms = []string{"make", "go", "git", "sh", "bash"}

// toolsShownNames bounds how many entries a ToolChangedError names.
const toolsShownNames = 5

// ToolSnapshot is what a set of programs found by name on one PATH were at a
// moment, read without writing anything (SnapshotTools): for each, the file
// PATH finds and what it is, and the names in every directory PATH searches
// ahead of it. Check compares the same reading taken again.
type ToolSnapshot struct {
	path     string
	programs []toolState
	dirs     map[string]dirListing
}

// toolState is one program as PATH found it: found is false when no directory
// on PATH holds it, and then every directory is ahead of it.
type toolState struct {
	name     string
	found    bool
	path     string
	resolved string
	size     int64
	mode     fs.FileMode
	sum      [sha256.Size]byte
	ahead    []string
}

// dirListing is one directory's names, sorted, or why they could not be read.
type dirListing struct {
	names  []string
	failed string
}

// ToolChangedError is a program the preflight starts by name that is not as it
// was when the drive began: the preflight is not run.
type ToolChangedError struct {
	// Program is the program's name.
	Program string
	// Dir is the directory on PATH where the change stands, "" when PATH
	// itself changed.
	Dir string
	// What says what changed, in plain words.
	What string
}

func (e *ToolChangedError) Error() string {
	where := ""
	if e.Dir != "" {
		where = " in " + termsafe.Sanitize(fsutil.RedactHome(e.Dir))
	}
	return e.Program + ", which the preflight runs by name, changed after the drive began" + where + ": " + e.What + ", so the preflight was not run"
}

// SnapshotTools reads names on the PATH env carries (the last PATH= in it), as
// a program started with env would find each: the first absolute directory on
// PATH holding a regular file of that name with an execute bit. A relative
// entry is passed over, as abcd never runs what one finds, and is listed by
// nothing; PATH itself is held as a string, so a change to it shows. For each
// program found, it records the path, the file its links lead to, its size,
// mode and sha256; for every directory searched ahead of it, the names it
// holds. Nothing is written, moved or changed.
func SnapshotTools(env []string, names []string) ToolSnapshot {
	s := ToolSnapshot{path: lastEnvValue(env, "PATH"), dirs: map[string]dirListing{}}
	dirs := absoluteDirs(s.path)
	for _, name := range names {
		st := toolState{name: name}
		for _, dir := range dirs {
			candidate := filepath.Join(dir, name)
			if fi, err := os.Stat(candidate); err == nil && fi.Mode().IsRegular() && fi.Mode()&0o111 != 0 {
				st.found, st.path = true, candidate
				st.resolved, st.size, st.mode, st.sum = fileState(candidate)
				break
			}
			st.ahead = append(st.ahead, dir)
			if _, ok := s.dirs[dir]; !ok {
				s.dirs[dir] = listDir(dir)
			}
		}
		s.programs = append(s.programs, st)
	}
	return s
}

// Check takes the snapshot again on the PATH env carries and compares it with
// s, returning a ToolChangedError for the first difference: PATH not the one
// s read, a directory ahead of a program holding other names, the program
// found at another path or none, or its file of another size, mode or
// content. Each program is judged in turn, directories first, so a file placed
// ahead of a program is named where it was placed.
func (s ToolSnapshot) Check(env []string) error {
	names := make([]string, 0, len(s.programs))
	for _, p := range s.programs {
		names = append(names, p.name)
	}
	now := SnapshotTools(env, names)
	if now.path != s.path {
		program := "every program"
		if len(names) > 0 {
			program = names[0]
		}
		return &ToolChangedError{Program: program, What: "the PATH the preflight is given is not the PATH the drive began with"}
	}
	for i, was := range s.programs {
		is := now.programs[i]
		for _, dir := range was.ahead {
			if what := listingChange(s.dirs[dir], listDir(dir)); what != "" {
				return &ToolChangedError{Program: was.name, Dir: dir, What: "a directory PATH searches ahead of it " + what}
			}
		}
		switch {
		case !was.found && is.found:
			return &ToolChangedError{Program: was.name, Dir: filepath.Dir(is.path), What: "PATH found none as the drive began, and finds one now"}
		case was.found && !is.found:
			return &ToolChangedError{Program: was.name, Dir: filepath.Dir(was.path), What: "PATH no longer finds it there"}
		case !was.found:
			continue
		case is.path != was.path:
			return &ToolChangedError{Program: was.name, Dir: filepath.Dir(is.path), What: "PATH finds it here now, not in " + termsafe.Sanitize(fsutil.RedactHome(filepath.Dir(was.path)))}
		case is.resolved != was.resolved:
			return &ToolChangedError{Program: was.name, Dir: filepath.Dir(was.path), What: "its name leads to another file than it did"}
		case is.size != was.size || is.mode != was.mode || is.sum != was.sum:
			return &ToolChangedError{Program: was.name, Dir: filepath.Dir(was.path), What: "its file's size, mode or content is not what it was"}
		}
	}
	return nil
}

// PreflightTools is SnapshotTools of PreflightPrograms on the PATH PreflightEnv
// gives p's preflight. Only that PATH is read from it, which the preflight's Go
// folder does not change, so none is named.
func PreflightTools(p Profile) ToolSnapshot {
	return SnapshotTools(PreflightEnv(p, ""), PreflightPrograms)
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

// fileState is the file at path as a program started from it runs it: the
// file its links lead to, and that file's size, mode and sha256. A part that
// cannot be read is left zero, which a later reading that can read it shows
// as a change.
func fileState(path string) (resolved string, size int64, mode fs.FileMode, sum [sha256.Size]byte) {
	resolved, _ = filepath.EvalSymlinks(path)
	f, err := os.Open(path)
	if err != nil {
		return resolved, 0, 0, sum
	}
	defer f.Close()
	if fi, err := f.Stat(); err == nil {
		size, mode = fi.Size(), fi.Mode()
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err == nil {
		copy(sum[:], h.Sum(nil))
	}
	return resolved, size, mode, sum
}
