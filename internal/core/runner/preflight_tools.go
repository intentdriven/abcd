package runner

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/tools"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/procgroup"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// PreflightPrograms are the programs a drive's preflight starts by name, found
// on PATH, as traced through the make target, the scripts it runs and the
// programs they start: make, which the load gate starts; go, for the module
// check and the build; git; sh and bash, for make's recipes and the scripts;
// and what those scripts start by name, the secret scanner and the tools to
// fetch and verify it among them; the C compiler go starts by name to build
// cgo for the race stage, under each name it may take (cc, clang, gcc), since
// that stage's build cache is new each time; and sleep, which the preflight's
// tests start by name throughout. A program started by name beyond these, by
// a repository's own Makefile or by the preflight's tests, is held only by the
// listing of the directories on PATH (snapshotTools).
var PreflightPrograms = []string{
	"make", "go", "git", "sh", "bash", "env",
	"awk", "sed", "grep", "find", "sort", "tr", "cut", "head", "tail", "wc",
	"diff", "cmp", "comm", "paste", "cat", "cp", "mv", "rm", "ln", "mkdir",
	"mktemp", "touch", "chmod", "ls", "date", "id", "uname", "basename",
	"dirname", "readlink", "tar", "curl", "shasum", "sha256sum", "gitleaks",
	"python3", "locale", "cc", "clang", "gcc", "sleep",
}

// toolsShownNames bounds how many entries a ToolChangedError names.
const toolsShownNames = 5

// toolsRemedy is what a refusal says to do: the reading is taken again only by
// a drive that starts again.
const toolsRemedy = "; check that change, and if it is one you meant, start the drive again, which takes a new reading"

// toolsScheme names how a reading is laid out for its digest; a reading of
// other programs, or laid out otherwise, is not compared by digest.
const toolsScheme = "preflight-tools-1"

// ToolSnapshot is what the programs a preflight starts by name, every
// directory on its PATH, and the whole of the Go root it selects, were at a
// moment, read without writing anything (snapshotTools). Check compares the
// same reading taken again.
type ToolSnapshot struct {
	path     string
	programs []toolState
	dirs     []string
	listings map[string]dirListing
	own      []string
	// goRoots are the Go root's directories read whole, and goSums each one's
	// digest (treeSum).
	goRoots []string
	goSums  map[string]string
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

// ToolChangedError is a program the preflight starts by name, a directory on
// its PATH, or the Go root it selects, that is not as it was when the drive
// began: the preflight is not run.
type ToolChangedError struct {
	// Program is the program the change bears on: the one named, or the first
	// whose search passes the directory; "" when the change bears on none of
	// PreflightPrograms by name.
	Program string
	// Dir is the directory where the change stands, "" when PATH itself
	// changed.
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
// size, mode and sha256 are recorded. Each of goRoots is read whole, as one
// digest of every regular file under it (treeSum). A path in own, the drive's
// own binary and the names its moves write beside it, is read neither by name
// nor by content, so a move does not count as a change. A relative entry on
// PATH is passed over and listed by nothing; PATH itself is held by the order
// it searches its entries in (searchOrder), so a change to that order shows.
// Nothing is written, moved or changed.
func snapshotTools(env []string, names []string, own, goRoots []string) ToolSnapshot {
	s := ToolSnapshot{path: lastEnvValue(env, "PATH"), listings: map[string]dirListing{}, own: cleanPaths(own), goRoots: slices.Clone(goRoots), goSums: map[string]string{}}
	s.dirs = absoluteDirs(s.path)
	for _, dir := range s.dirs {
		s.listings[dir] = listDir(dir, s.own)
	}
	for _, root := range s.goRoots {
		s.goSums[root] = treeSum(root)
	}
	for _, name := range names {
		st := toolState{name: name}
		for _, dir := range s.dirs {
			candidate := filepath.Join(dir, name)
			if fi, err := os.Stat(candidate); err == nil && fi.Mode().IsRegular() && fi.Mode()&0o111 != 0 && !slices.Contains(s.own, candidate) {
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
// s, returning a ToolChangedError for the first difference: PATH searching
// other entries, or in another order; any directory on it, or of the Go root,
// holding a name it did not, or lacking one it held, or no longer listable;
// each program found at another path or none, or its file of another size,
// mode or content; then the Go root's digest. Directories are judged first, so
// a file placed ahead of a program is named where it was placed.
func (s ToolSnapshot) Check(env []string) error {
	names := make([]string, 0, len(s.programs))
	for _, p := range s.programs {
		names = append(names, p.name)
	}
	now := snapshotTools(env, names, s.own, s.goRoots)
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
		if err := fileChange(was, now.programs[i], "the "+was.name); err != nil {
			return err
		}
	}
	for _, root := range s.goRoots {
		if now.goSums[root] != s.goSums[root] {
			return &ToolChangedError{Dir: root, What: "the Go toolchain at " + shownPath(root) + " changed since the drive began (a file under it was added, removed, or changed in mode or content)"}
		}
	}
	return nil
}

// fileChange is how is differs from was, one program or file read twice, as a
// ToolChangedError naming it as label, nil when it does not.
func fileChange(was, is toolState, label string) error {
	switch {
	case !was.found && is.found:
		return &ToolChangedError{Program: was.name, Dir: filepath.Dir(is.path),
			What: "PATH finds " + was.name + " at " + shownPath(is.path) + ", where it found none as the drive began"}
	case was.found && !is.found:
		return &ToolChangedError{Program: was.name, Dir: filepath.Dir(was.path),
			What: "PATH no longer finds the " + was.name + " it found at " + shownPath(was.path) + " as the drive began"}
	case !was.found:
		return nil
	case is.path != was.path:
		return &ToolChangedError{Program: was.name, Dir: filepath.Dir(is.path),
			What: "PATH finds " + was.name + " at " + shownPath(is.path) + ", not at " + shownPath(was.path) + " as the drive began"}
	case is.resolved != was.resolved:
		return &ToolChangedError{Program: was.name, Dir: filepath.Dir(was.path),
			What: label + " at " + shownPath(was.path) + " leads to another file than it did as the drive began"}
	case is.size != was.size || is.mode != was.mode || is.sum != was.sum:
		return &ToolChangedError{Program: was.name, Dir: filepath.Dir(was.path),
			What: label + " at " + shownPath(was.path) + " is not the file it was as the drive began (its size, mode or content changed)"}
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

// Digest is the reading as one value a re-executed drive can be handed in its
// environment and compare its own first reading with (Matches): the scheme,
// which names the layout and the programs read, then the sha256 of the whole
// reading.
func (s ToolSnapshot) Digest() string {
	return s.scheme() + ":" + hex.EncodeToString(s.sum())
}

// Matches compares s with a digest carried from an earlier reading: comparable
// is false when it was laid out otherwise or read other programs, as a release
// with another list does, and same says whether the two readings agree.
func (s ToolSnapshot) Matches(carried string) (comparable, same bool) {
	scheme, _, ok := strings.Cut(carried, ":")
	if !ok || scheme != s.scheme() {
		return false, false
	}
	return true, carried == s.Digest()
}

// scheme is toolsScheme with the programs read, as a short hash.
func (s ToolSnapshot) scheme() string {
	h := sha256.New()
	fmt.Fprintln(h, toolsScheme)
	for _, p := range s.programs {
		fmt.Fprintln(h, p.name)
	}
	return toolsScheme + "-" + hex.EncodeToString(h.Sum(nil))[:16]
}

// sum is the sha256 of everything the reading holds, written out in order.
func (s ToolSnapshot) sum() []byte {
	h := sha256.New()
	fmt.Fprintf(h, "order %q\nown %q\n", searchOrder(s.path), s.own)
	for _, dir := range s.dirs {
		l := s.listings[dir]
		fmt.Fprintf(h, "dir %q %q %q\n", dir, l.failed, l.names)
	}
	for _, p := range s.programs {
		fmt.Fprintf(h, "file %q %t %q %q %d %o %x\n", p.name, p.found, p.path, p.resolved, p.size, uint32(p.mode), p.sum)
	}
	for _, root := range s.goRoots {
		fmt.Fprintf(h, "go %q %s\n", root, s.goSums[root])
	}
	return h.Sum(nil)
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

// cleanPaths are paths cleaned, the empty ones left out.
func cleanPaths(paths []string) []string {
	var out []string
	for _, p := range paths {
		if p != "" {
			out = append(out, filepath.Clean(p))
		}
	}
	return out
}

// listDir is dir's names, sorted, those own names in it left out, or why they
// could not be read.
func listDir(dir string, own []string) dirListing {
	f, err := os.Open(dir)
	if err != nil {
		return dirListing{failed: listFailure(err)}
	}
	defer f.Close()
	names, err := f.Readdirnames(-1)
	if err != nil {
		return dirListing{failed: listFailure(err)}
	}
	names = slices.DeleteFunc(names, func(n string) bool { return slices.Contains(own, filepath.Join(dir, n)) })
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

// shownNames is names as a refusal shows them: sanitised and quoted, so none
// reads as the refusal's own words, the first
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
		out = append(out, strconv.Quote(termsafe.Sanitize(n)))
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

// treeSum is one digest of everything under root a build or a program reads
// from it: each regular file's path relative to root, mode and content, and
// each link by its path relative to root and its link text, wherever it leads
// and whether or not it resolves, in the walk's lexical order. What a link
// leading out of root reaches is not read; anything that is neither file nor
// link is passed over; an entry that cannot be read is marked, so two readings
// of it still agree. A root that is not there reads as absent.
func treeSum(root string) string {
	base, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "absent"
	}
	h := sha256.New()
	_ = filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(base, path)
		if err != nil {
			fmt.Fprintf(h, "unreadable %q\n", rel)
			if d != nil && d.IsDir() && path != base {
				return filepath.SkipDir
			}
			return nil
		}
		switch {
		case d.Type().IsRegular():
			fi, err := d.Info()
			if err != nil {
				fmt.Fprintf(h, "unreadable %q\n", rel)
				return nil
			}
			_, _, mode, sum := fileState(path, fi)
			fmt.Fprintf(h, "file %q %o %x\n", rel, uint32(mode), sum)
		case d.Type()&fs.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				fmt.Fprintf(h, "unreadable %q\n", rel)
				return nil
			}
			fmt.Fprintf(h, "link %q %q\n", rel, link)
		}
		return nil
	})
	return hex.EncodeToString(h.Sum(nil))
}

// withinRoot says whether path lies at or under root, both clean and absolute.
func withinRoot(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// goRootDirs are the Go root the preflight selects, read whole, and its tool
// directory where that lies outside it: asked of the go PATH finds (held to
// the in-checkout rule, tools.LookPath) for GOROOT and GOTOOLDIR, in dir, under
// env with no Go settings file, workspace or flags of its own and no relative
// cache path, and with whatever GOTOOLCHAIN env carries, so dir's go.mod and
// the person's own setting select the toolchain as the preflight's go selects
// it; the drive sets none. Each toolchain go.mod declares (declaredToolchains:
// its toolchain line and its go line, where each names a full release) other
// than the one GOTOOLCHAIN names is asked for as well and its root read beside
// the first, since Go's own switch takes the first and a Makefile may pin
// either for the preflight's own steps, as a newer go on PATH would otherwise
// leave it unread. Each ask fetches a toolchain it selects and the module
// cache does not yet hold, as the preflight's go would, within verifyTimeout
// and ctx. With no go.mod in dir nothing is read and nothing said; note says
// why a root was not read otherwise.
func goRootDirs(ctx context.Context, env []string, dir string) (roots []string, note string) {
	if fi, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil || !fi.Mode().IsRegular() {
		return nil, ""
	}
	goBin, err := tools.LookPath("go", dir)
	if err != nil {
		return nil, "no go the drive would run is on PATH, so the Go toolchain the preflight selects was not read"
	}
	ask := slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		k, v, _ := strings.Cut(kv, "=")
		return (k == "GOCACHE" || k == "GOPATH") && !filepath.IsAbs(v)
	})
	roots, why := askGoRoot(ctx, goBin, dir, ask)
	if why != "" {
		note = "the Go toolchain the preflight selects could not be resolved (" + why + "), so it was not read; the drive goes on without it"
	}
	declared, passed := declaredToolchains(dir)
	if passed != "" {
		note = joinNote(note, "go.mod's toolchain line names "+termsafe.Sanitize(strconv.Quote(passed))+", which is not a plain release, so it was not asked for")
	}
	for _, name := range declared {
		if lastEnvValue(env, "GOTOOLCHAIN") == name {
			continue
		}
		more, why := askGoRoot(ctx, goBin, dir, withEnv(ask, "GOTOOLCHAIN="+name))
		if why != "" {
			note = joinNote(note, "the Go toolchain go.mod declares ("+name+") could not be resolved ("+why+"), so it was not read; the drive goes on without it")
			continue
		}
		for _, r := range more {
			if !slices.Contains(roots, r) {
				roots = append(roots, r)
			}
		}
	}
	return roots, note
}

// askGoRoot asks goBin, in dir under env, for GOROOT and GOTOOLDIR, under its
// own time limit within ctx: the root and the tool directory where that lies
// outside it, or why it could not be resolved.
func askGoRoot(ctx context.Context, goBin, dir string, env []string) (roots []string, why string) {
	ctx, cancel := context.WithTimeout(ctx, verifyTimeout)
	defer cancel()
	// #nosec G204 -- goBin is the go PATH finds, held to the in-checkout rule;
	// the arguments are fixed.
	cmd := exec.CommandContext(ctx, goBin, "env", "GOROOT", "GOTOOLDIR")
	cmd.Dir, cmd.Env, cmd.Stdin = dir, withEnv(env, "GOENV=off", "GOWORK=off", "GOFLAGS="), nil
	var out bytes.Buffer
	w := &bounded{w: &out, remaining: verifyOutputCap}
	cmd.Stdout, cmd.Stderr = w, io.Discard
	procgroup.Lead(cmd)
	cmd.Cancel = func() error { return procgroup.Kill(cmd) }
	cmd.WaitDelay = pipeGrace
	err := cmd.Run()
	procgroup.KillLeft(cmd)
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if err != nil || len(lines) != 2 || !filepath.IsAbs(lines[0]) || !filepath.IsAbs(lines[1]) {
		if ctx.Err() != nil {
			return nil, "the ask was ended before it answered"
		}
		return nil, "go env GOROOT did not name it"
	}
	root, tool := filepath.Clean(lines[0]), filepath.Clean(lines[1])
	roots = []string{root}
	if !withinRoot(root, tool) {
		roots = append(roots, tool)
	}
	return roots, ""
}

// declaredToolchains are the toolchains dir's go.mod declares, as GOTOOLCHAIN
// names them: its toolchain line, then its go line where that names a release
// in full (go1.31.4), each once; passed is a toolchain line that names
// something other than a plain release, which is not among them. None when
// the file cannot be read.
func declaredToolchains(dir string) (declared []string, passed string) {
	raw, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return nil, ""
	}
	toolchain, goLine := "", ""
	for _, line := range strings.Split(string(raw), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || (len(f) > 2 && !strings.HasPrefix(f[2], "//")) {
			continue
		}
		switch f[0] {
		case "toolchain":
			switch {
			case toolchainName(f[1]):
				toolchain = f[1]
			case f[1] != "default": // "toolchain default" declares none
				passed = f[1]
			}
		case "go":
			if strings.Count(f[1], ".") == 2 && toolchainName("go"+f[1]) {
				goLine = "go" + f[1]
			}
		}
	}
	for _, name := range []string{toolchain, goLine} {
		if name != "" && !slices.Contains(declared, name) {
			declared = append(declared, name)
		}
	}
	return declared, passed
}

// toolchainName says whether name is a Go release as GOTOOLCHAIN names one:
// go, then digits and dots, the first and last a digit.
func toolchainName(name string) bool {
	v, ok := strings.CutPrefix(name, "go")
	if !ok || v == "" || v[0] == '.' || v[len(v)-1] == '.' {
		return false
	}
	for _, r := range v {
		if (r < '0' || r > '9') && r != '.' {
			return false
		}
	}
	return true
}

// PreflightTools reads, as a drive begins, what p's preflight will run: the
// PreflightPrograms and the directories on the PATH PreflightEnv gives it,
// which the preflight's Go folder does not change, and, where dir holds a
// go.mod, the whole of the Go root its go selects there (goRootDirs), under
// ctx. The Go root is asked for only with the module cache the preflight's go
// is given, the person's, once the drive's walls have named it: before that,
// or where it lies under p's stage files, the cache a Go ask would search and
// fill is the stage's own home, so nothing is asked and that is said; and a
// root named under those files is not read. own are the drive's own binary
// and the names its moves write beside it, left out. note says why a Go root
// was not read, and names each directory on PATH that could not be listed
// (Unlisted) and each relative or empty entry on it (Relative).
func PreflightTools(ctx context.Context, p Profile, dir string, own []string) (ToolSnapshot, string) {
	env := PreflightEnv(p, "")
	var roots []string
	note := ""
	if dir != "" && hasGoMod(dir) {
		if why := stageModuleCache(env, p.StageRoot); why != "" {
			note = why
		} else {
			roots, note = goRootDirs(ctx, env, dir)
			roots, note = outsideStage(roots, note, p.StageRoot)
		}
	}
	s := snapshotTools(env, PreflightPrograms, own, roots)
	if unlisted := s.Unlisted(); len(unlisted) > 0 {
		note = joinNote(note, "a directory on the preflight's PATH could not be listed, so a name added to it is not seen, though a program the preflight runs found there is still read: "+shownList(unlisted, shownPath))
	}
	if relative := s.Relative(); len(relative) > 0 {
		note = joinNote(note, "a relative or empty entry on the preflight's PATH is searched from the directory each program starts in, which may be a lane's checkout, and nothing found through it is read: "+shownList(relative, func(e string) string { return termsafe.Sanitize(strconv.Quote(e)) }))
	}
	return s, note
}

// joinNote is note with more after it, joined by "; ".
func joinNote(note, more string) string {
	return strings.TrimPrefix(note+"; ", "; ") + more
}

// shownList is items as a note shows them, each by show: the first
// toolsShownNames, and how many more.
func shownList(items []string, show func(string) string) string {
	shown := make([]string, 0, min(len(items), toolsShownNames))
	for _, item := range items[:min(len(items), toolsShownNames)] {
		shown = append(shown, show(item))
	}
	list := strings.Join(shown, ", ")
	if more := len(items) - len(shown); more > 0 {
		list += " and " + strconv.Itoa(more) + " more"
	}
	return list
}

// hasGoMod says whether dir holds a go.mod as a regular file.
func hasGoMod(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, "go.mod"))
	return err == nil && fi.Mode().IsRegular()
}

// stageModuleCache is why no Go root is asked for under env, "" when it may
// be: the module cache env names (GOMODCACHE, else the first GOPATH entry's
// pkg/mod) must be an absolute path outside stage, p's stage files, since with
// none named a Go ask searches and fills its home's, which is the stage's. With
// no stage given nothing is refused.
func stageModuleCache(env []string, stage string) string {
	if stage == "" {
		return ""
	}
	mod := lastEnvValue(env, "GOMODCACHE")
	if mod == "" {
		if first, _, _ := strings.Cut(lastEnvValue(env, "GOPATH"), string(os.PathListSeparator)); filepath.IsAbs(first) {
			mod = filepath.Join(first, "pkg", "mod")
		}
	}
	if mod == "" || !filepath.IsAbs(mod) {
		return "the module cache the preflight's go is given was not named yet, so the Go toolchain the preflight selects was not asked for or read, since that ask would search the stage's own home; the drive goes on without it"
	}
	if withinRoot(filepath.Clean(stage), filepath.Clean(mod)) {
		return "the module cache the preflight's go is given lies under the stage's own files, so the Go toolchain the preflight selects was not asked for or read; the drive goes on without it"
	}
	return ""
}

// outsideStage is roots with any under stage, p's stage files, left out, and
// note saying so where one was.
func outsideStage(roots []string, note, stage string) ([]string, string) {
	if stage == "" {
		return roots, note
	}
	stage = filepath.Clean(stage)
	var kept, left []string
	for _, r := range roots {
		if withinRoot(stage, r) {
			left = append(left, r)
		} else {
			kept = append(kept, r)
		}
	}
	if len(left) > 0 {
		note = joinNote(note, "the Go toolchain the preflight selects was named under the stage's own files, so it was not read: "+shownList(left, shownPath))
	}
	return kept, note
}

// Relative are the entries on the reading's PATH that are relative or empty,
// in the order it searches them (an empty one shown as "."): each is searched
// from the directory a program starts in, and nothing is read through it.
func (s ToolSnapshot) Relative() []string {
	var out []string
	for _, entry := range searchOrder(s.path) {
		if !filepath.IsAbs(entry) {
			out = append(out, entry)
		}
	}
	return out
}

// Unlisted are the directories on the reading's PATH that are there but could
// not be listed, as one that can be searched and not read: a name added to one
// is held by nothing, while a program found in one is still read.
func (s ToolSnapshot) Unlisted() []string {
	var out []string
	for _, dir := range s.dirs {
		if f := s.listings[dir].failed; f != "" && f != "absent" {
			out = append(out, dir)
		}
	}
	return out
}
