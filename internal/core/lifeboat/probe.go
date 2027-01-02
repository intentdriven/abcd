package lifeboat

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// SchemaVersion is the coverage-report schema version. It is stamped into every
// report and checked by the aggregate, so a future breaking change to the shape
// is detectable rather than silently misread.
const SchemaVersion = 2

// maxProbeReadBytes caps any single file the probe reads. A coverage probe reads
// prose (READMEs, ADRs, decision logs), never data blobs, so a file larger than
// this is not section evidence and is skipped. The cap also bounds memory on a
// hostile or accidental giant file.
const maxProbeReadBytes = 4 << 20 // 4 MiB

// maxGitOutputBytes caps how much stdout the probe buffers from any one git
// command. Generous enough for a large legitimate history, bounded so a hostile
// repo cannot exhaust memory through a read-only command.
const maxGitOutputBytes = 16 << 20 // 16 MiB

// ignoredListCapBytes caps the one `ls-files` listing that decides which paths
// git ignores. It is a var, not a const, so a test can force the overflow path
// on a small tree — the truncation hazard is untestable at 16 MiB, and an
// untested refusal path is the one that rots.
var ignoredListCapBytes = maxGitOutputBytes

// maxDirEntries caps how many entries a single directory read materialises, so a
// directory with millions of files cannot exhaust memory when the probe indexes
// it. It is the one canonical per-directory bound, shared by ListDir and by
// WalkFiles' per-directory read (readDirBounded) — not a second constant.
const maxDirEntries = 50000

// maxWalkFiles caps how many regular files WalkFiles returns from one walk, and
// equally how many directories it descends into, mirroring maxDirEntries: a
// whole-tree walk of a vast monorepo must terminate and stay bounded in memory.
// Both halves are load-bearing — a tree of directories holding no regular file
// never reaches a file cap. Reaching either is reported, never silent, so an
// adapter can say in its evidence that it saw only part of the tree.
const maxWalkFiles = maxDirEntries

// maxWalkDepth caps how many levels below its start WalkFiles descends. The walk
// holds a sub-root per directory (openWalkDir), so each descent opens one
// component in O(1) and a chain costs O(depth) rather than the square of its
// depth — but an unbounded chain is still an unbounded recursion and a
// pathological cost, so the cap prunes it. Real trees are shallow — the deepest
// path in this repository is six levels — so the cap prunes only the
// pathological ones, and says so when it does.
const maxWalkDepth = 32

// walkSkipDirs are the directory names WalkFiles never descends into, matched by
// name at any depth: VCS internals, dependency trees, language caches, and
// build/distribution output across the common ecosystems. None of them holds a
// team's own material, and together they are the dominant cost of an unfiltered
// walk — and, walked as if they were source, the origin of a vendored TODO cited
// as this project's own open question. Covered: VCS (.git); Node (node_modules);
// Go/generic (vendor, generated); Python (.venv, venv, .tox, __pycache__); Rust
// and generic build output (target, build, dist); CocoaPods (Pods).
var walkSkipDirs = []string{
	".git", ".tox", ".venv", "Pods", "__pycache__", "build", "dist",
	"generated", "node_modules", "target", "vendor", "venv",
}

// Confidence qualifies a non-blank status: how sure the adapter is that the
// evidence it cites actually grounds the section. It is meaningless for a blank.
type Confidence string

const (
	ConfidenceHigh   Confidence = "high"
	ConfidenceMedium Confidence = "medium"
	ConfidenceLow    Confidence = "low"
)

// Evidence is what one Source reports for its section against one repository.
// The orchestrator stamps the Tier and Section from the Source itself, so an
// adapter cannot misreport which tier or section it speaks for.
//
// Contract by status:
//   - grounded / partial: Sources must be non-empty — every claim cites a file
//     or a git ref. Confidence should be set.
//   - partial: Reason must be non-empty, naming what was found and what would
//     ground the section — a partial that does not say why is a shrug, not a
//     result. Build one with partial(), the only constructor a source uses.
//   - blank: Searched should say what was looked for and Question should name
//     the thing a human must answer. A blank is a first-class result.
type Evidence struct {
	Status     Status
	Confidence Confidence
	Sources    []string // evidence cited (repo-relative paths, git refs)
	Searched   []string // what was looked for (esp. on a blank)
	Question   string   // the human question (esp. on a blank)
	Reason     string   // why a partial is partial: what was found, what would ground it
}

// blank is the conventional empty result for a Source that found nothing.
func blank(searched []string, question string) Evidence {
	return Evidence{Status: StatusBlank, Searched: searched, Question: question}
}

// partial is the one constructor for a partial result. Its reason names what was
// found and what would ground the section; it is a parameter, not an optional
// field, so a partial that does not say why cannot be built.
func partial(confidence Confidence, sources []string, reason string) Evidence {
	return Evidence{Status: StatusPartial, Confidence: confidence, Sources: sources, Reason: reason}
}

// Source is one tiered adapter: it reads a single brief section at a single
// tier and reports what it found. Probe must be side-effect-free and must never
// write to the source repository — a probe is read-only by construction.
//
// (M3 adds a Plan method to this interface so that pack is "plan plus a write"
// over the same adapters; probe needs only Probe.)
type Source interface {
	Section() Section
	Tier() Tier
	Probe(*SourceContext) Evidence
}

// allSources is the registry: every tier's adapters, concatenated. The three
// tier constructors live in sources_git.go, sources_conventions.go, and
// sources_native.go so each can be developed independently.
func allSources() []Source {
	var s []Source
	s = append(s, gitSources()...)
	s = append(s, conventionSources()...)
	s = append(s, nativeSources()...)
	return s
}

// SourceContext is the read-only material every Source probes. It is built once
// per repository and shared across all adapters, so git history is queried and
// files are read through a single contained, cached surface. Every read is
// contained to the repository root via os.Root (no symlinked component can
// redirect a read outside the repo) and bounded in size, so probing a hostile
// or archived tree cannot escape it, hang on a FIFO, or exhaust memory.
type SourceContext struct {
	RepoRoot string

	root    *os.Root // containment scope for every file read; nil if unopenable
	isGit   bool
	rootSHA string

	// includeIgnored widens the walk to files git ignores. It is OFF by default,
	// and moving off that default is a caller's explicit choice, never inferred
	// (iss-2608241828356533).
	//
	// The default is what a user already believes: a file they told git to ignore
	// is out of scope. A packed lifeboat cites evidence by path:line, so a scan
	// that read ignored files could carry a repository's scratch, logs and local
	// notes into an artefact meant to be shared — this repository's own gitignored
	// local tier is not in walkSkipDirs, so it was in scope.
	//
	// The opt-in exists because disembark is offered over DEAD and ARCHIVED
	// repositories, where uncommitted residue is often the most valuable thing
	// left. Refusing to read it would lose the case the verb exists for. So the
	// wide scan stays reachable, and asking for it is the disclosure.
	includeIgnored bool
	ignoredOnce    sync.Once
	notIgnored     map[string]struct{} // nil when unknown or not applicable
	// ignoreRefusal is the lazy-fetch floor's refusal of the ignore listing
	// (gitutil.ErrLazyFetchFloor), set by the same once. It is the one git
	// failure that does NOT widen: Probe and Plan refuse on it, and a walk
	// that runs anyway narrows every path (iss-2610091935324732).
	ignoreRefusal error

	// listCap bounds a single directory listing (ListDir / listDirNoted) and each
	// directory WalkFiles reads — the one per-directory bound. It is a field
	// defaulting to maxDirEntries — not the const directly — so a test can force
	// the cap-truncation path on a small tree, the way ignoredListCapBytes is a var
	// for the same reason (iss-2608270908348796).
	listCap int

	mu       sync.Mutex
	gitCache map[string]gitResult
}

type gitResult struct {
	out string
	err error
}

// newSourceContext opens repoRoot for contained reads and records whether it is
// a git repository. It never writes.
func newSourceContext(repoRoot string) (*SourceContext, error) {
	abs, err := filepath.Abs(repoRoot)
	if err != nil {
		return nil, err
	}
	c := &SourceContext{RepoRoot: abs, gitCache: map[string]gitResult{}, listCap: maxDirEntries}
	// os.OpenRoot refuses any later path component that escapes the root,
	// symlinked intermediates included — the same containment the privacy audit
	// adopted. A root that cannot be opened leaves reads returning "absent".
	if root, err := os.OpenRoot(abs); err == nil {
		c.root = root
	}
	if gitutil.InRepo(abs) {
		c.isGit = true
		sha, err := gitutil.RootCommit(abs)
		switch {
		case errors.Is(err, gitutil.ErrLazyFetchFloor):
			// abcd's own refusal to read objects in a partial clone below
			// git 2.44, not git failing: every git read of the probe is
			// refused alike, the default scan refuses on it (ignoreScopeErr),
			// and the asked-for wide scan proceeds with the root unrecorded,
			// so the voyage keyed on it is skipped rather than keyed on "".
		case err != nil:
			// The root commit is recorded in the coverage, the plan and the
			// voyage; a git that did not answer stops the probe rather than
			// stamping a repository as one with no root commit.
			c.Close()
			return nil, fmt.Errorf("reading the source repository's root commit: %w", err)
		}
		c.rootSHA = sha
	}
	return c, nil
}

// Close releases the containment handle.
func (c *SourceContext) Close() {
	if c.root != nil {
		_ = c.root.Close()
	}
}

// IsGit reports whether the source is a git working tree.
func (c *SourceContext) IsGit() bool { return c.isGit }

// RootSHA is the canonical root-commit SHA, or "" outside a git repo.
func (c *SourceContext) RootSHA() string { return c.rootSHA }

// Git runs a read-only git subcommand under the repo, isolated from the
// developer's git config, and caches the result so repeated identical queries
// across adapters cost one exec. Outside a git repo it returns an error.
func (c *SourceContext) Git(args ...string) (string, error) {
	key := strings.Join(args, "\x00")
	c.mu.Lock()
	if r, ok := c.gitCache[key]; ok {
		c.mu.Unlock()
		return r.out, r.err
	}
	c.mu.Unlock()

	// Cap git stdout: an untrusted repo can make a read-only command emit
	// arbitrarily much, and the probe must not let that grow memory without
	// bound.
	out, err := gitutil.RunLimited(c.RepoRoot, maxGitOutputBytes, args...)

	c.mu.Lock()
	c.gitCache[key] = gitResult{out: out, err: err}
	c.mu.Unlock()
	return out, err
}

// GitLines runs a git subcommand and splits stdout into non-empty lines.
func (c *SourceContext) GitLines(args ...string) []string {
	out, err := c.Git(args...)
	if err != nil || out == "" {
		return nil
	}
	return splitLines(out)
}

// CommitCount is the number of commits reachable from HEAD, or 0 outside a repo.
func (c *SourceContext) CommitCount() int {
	out, err := c.Git("rev-list", "--count", "HEAD")
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(out))
	return n
}

// ReadFile reads a repo-relative file through the containment root, bounded and
// non-blocking. It returns (data, true) only for a regular file within the cap;
// a missing file, a directory, a FIFO/device, an escaping path, or an oversized
// file returns (nil, false) — never an error and never a blocked read.
func (c *SourceContext) ReadFile(rel string) ([]byte, bool) {
	if c.root == nil {
		return nil, false
	}
	f, err := c.root.OpenFile(filepath.FromSlash(rel), os.O_RDONLY|nonBlock, 0)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, false
	}
	if info.Size() > maxProbeReadBytes {
		return nil, false
	}
	// Read cap+1, not exactly the cap: a file that grew past the cap between the
	// fstat and the read (a size TOCTOU over an untrusted target repo) is refused
	// rather than silently truncated to a prefix the convention scanners would
	// then judge as the whole file — matching fsutil.ReadGuarded's discipline.
	data, err := io.ReadAll(io.LimitReader(f, maxProbeReadBytes+1))
	if err != nil || int64(len(data)) > maxProbeReadBytes {
		return nil, false
	}
	return data, true
}

// Exists reports whether a repo-relative path exists (of any kind) within the
// containment root.
func (c *SourceContext) Exists(rel string) bool {
	if c.root == nil {
		return false
	}
	_, err := c.root.Stat(filepath.FromSlash(rel))
	return err == nil
}

// IsDir reports whether a repo-relative path is a directory within the root.
func (c *SourceContext) IsDir(rel string) bool {
	if c.root == nil {
		return false
	}
	info, err := c.root.Stat(filepath.FromSlash(rel))
	return err == nil && info.IsDir()
}

// FindFirst returns the first candidate that exists (case-sensitive, as given),
// or "" if none do. Adapters pass the conventional spellings they care about
// (e.g. "README.md", "README", "readme.md").
func (c *SourceContext) FindFirst(candidates ...string) string {
	for _, cand := range candidates {
		if c.Exists(cand) {
			return cand
		}
	}
	return ""
}

// ListDir returns the names (not paths) of entries directly under a repo-relative
// directory, sorted. It never recurses and never escapes the root. The open is
// non-blocking (matching ReadFile): a probed tree is untrusted, so a FIFO planted
// where a directory is expected must return promptly instead of blocking open().
func (c *SourceContext) ListDir(rel string) []string {
	names, _ := c.listDirNoted(rel)
	return names
}

// listDirNoted is ListDir plus a truncation flag: it reports whether the directory
// held more entries than the per-directory cap, so a caller scanning a record home
// can SAY its scan saw only a prefix rather than dropping the tail in silence. It
// reads one past the cap so "more remain" is detectable in a single bounded call,
// exactly as readDirBounded does for the recursive walk.
func (c *SourceContext) listDirNoted(rel string) (names []string, truncated bool) {
	names, truncated, _ = c.listDirChecked(rel)
	return names, truncated
}

// listDirChecked is listDirNoted plus the error that kept the folder, or the
// rest of it, from being listed; the names read before it are still returned.
// A folder that is not there answers with an error too, so a caller that only
// minds one that is there asks for it.
func (c *SourceContext) listDirChecked(rel string) (names []string, truncated bool, failed error) {
	if c.root == nil {
		return nil, false, nil
	}
	f, err := c.root.OpenFile(filepath.FromSlash(rel), os.O_RDONLY|nonBlock, 0)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	// Bounded: a directory with millions of entries cannot balloon memory here.
	entries, err := f.ReadDir(c.listCap + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		failed = err
	}
	if len(entries) > c.listCap {
		truncated = true
		entries = entries[:c.listCap]
	}
	names = make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names, truncated, failed
}

// isThere reports whether something stands at rel, a link that leads nowhere
// or out of the repository included.
func (c *SourceContext) isThere(rel string) bool {
	if c.root == nil {
		return false
	}
	_, err := c.root.Lstat(filepath.FromSlash(rel))
	return err == nil || !(errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR))
}

// WalkFiles returns the repo-relative POSIX paths of every regular file beneath
// a repo-relative directory, sorted, and reports whether the walk stopped at any
// of its bounds — the file cap, the directory cap, the depth cap, or a single
// directory exceeding the per-directory read bound. It is the recursive
// counterpart of ListDir, for adapters whose evidence is the shape of the tree
// rather than a known filename. Content is still read through ReadFile, so the
// walk adds no second read path.
//
// It is contained by the same os.Root as every other read, descending through a
// sub-root per directory so each child opens in O(1) while the containment
// property holds; it skips the walkSkipDirs trees, and skips non-regular files
// (FIFOs, devices, sockets) so no path it yields can block on open. Symlinks —
// file or directory — are
// SKIPPED and the walk continues. This deliberately differs from embark's
// walkLifeboatFiles, where a symlink is a trust violation in a packed lifeboat
// and therefore fatal: a probe reads an arbitrary foreign tree in which a
// symlink is ordinary, so refusing to follow one is enough, and erroring on one
// would blank a whole section over a repository's normal furniture.
//
// A start below the root yields exactly what the whole-tree walk yields beneath
// it: a skip-set or symlinked start (or one beneath either) yields nothing, and a
// regular-file start yields that file (see walkStart).
func (c *SourceContext) WalkFiles(rel string) (paths []string, truncated walkTruncation) {
	return c.walkFilesLimited(rel, maxWalkFiles)
}

// walkTruncation says which of WalkFiles' bounds cut a walk short (iss-133). The
// bounds cut differently: only the whole-walk cap ends the walk, while the depth
// cap prunes one chain and the per-directory bound truncates one listing, and the
// walk goes on past both. A single flag could only say "something was cut", and
// the adapters rendered every cut as the walk stopping; notes names each cut.
type walkTruncation struct {
	stopped bool // the whole-walk cap was reached: the walk ended there
	limit   int  // the whole-walk cap in force
	perDir  int  // the per-directory bound in force

	pruned int // directories at the depth cap, counted but not descended into

	oversized      []string // up to maxTruncationNames directories read only in part
	oversizedCount int      // every directory whose listing exceeded perDir
}

// maxTruncationNames bounds how many oversized directories a note names; the
// count still covers every one, so the note never understates the cut.
const maxTruncationNames = 3

// Any reports whether any bound cut the walk.
func (t walkTruncation) Any() bool { return t.stopped || t.pruned > 0 || t.oversizedCount > 0 }

// noteOversized records a directory whose listing exceeded the per-directory
// bound.
func (t *walkTruncation) noteOversized(dir string) {
	t.oversizedCount++
	if len(t.oversized) < maxTruncationNames {
		t.oversized = append(t.oversized, dir)
	}
}

// notes renders one phrase per bound that fired, naming what it cut, for an
// adapter's evidence. Empty when nothing was cut.
func (t walkTruncation) notes() []string {
	var out []string
	if t.stopped {
		out = append(out, fmt.Sprintf(
			"stopped at the walk cap (%d files and directories); the rest of the tree was not walked", t.limit))
	}
	if t.pruned > 0 {
		out = append(out, fmt.Sprintf("%d %s at the %d-level depth cap not descended into",
			t.pruned, pluralDirs(t.pruned), maxWalkDepth))
	}
	if t.oversizedCount > 0 {
		names := strings.Join(t.oversized, ", ")
		if more := t.oversizedCount - len(t.oversized); more > 0 {
			names += fmt.Sprintf(" and %d more", more)
		}
		held := "it held"
		if t.oversizedCount > 1 {
			held = "each held"
		}
		out = append(out, fmt.Sprintf("%d %s read only in part (%s): %s more than %d entries and only %d were read",
			t.oversizedCount, pluralDirs(t.oversizedCount), names, held, t.perDir, t.perDir))
	}
	return out
}

func pluralDirs(n int) string {
	if n == 1 {
		return "directory"
	}
	return "directories"
}

// walkFilesLimited is WalkFiles with the whole-walk file-and-directory cap
// injected, so the truncation branches are exercisable by a test at an
// affordable scale. The shipped cap stays a const: adapters run concurrently,
// and a mutable package-level cap would be shared state between them.
func (c *SourceContext) walkFilesLimited(rel string, limit int) (paths []string, truncated walkTruncation) {
	return c.walkFilesBounded(rel, limit, c.listCap)
}

// walkFilesBounded is WalkFiles with both bounds injected — the whole-walk cap
// (limit: regular files and directories) and the per-directory read bound
// (perDir) — so each is exercisable by a test at an affordable scale.
//
// It holds a sub-root per directory: each child directory is opened by
// openWalkDir from its parent's already-open handle, so a descent opens one
// component relative to that directory (O(1)) rather than re-resolving the whole
// path from the containment root on every open (O(depth)). A chain of
// directories therefore costs O(entries), not O(entries × depth). Each directory
// is read with a bounded ReadDir(perDir) — the same guard ListDir uses — so a
// single directory of millions of entries cannot balloon memory before the file
// cap applies.
//
// The os.Root containment guarantee the FS() walk had survives unchanged:
// OpenRoot refuses any component that escapes the root, a child swapped for a
// FIFO or device after its parent was listed is refused without blocking
// (openWalkDir), and a symlinked directory is detected from its ReadDir type and skipped before it is ever
// opened, so no symlink is ever followed out of the tree.
func (c *SourceContext) walkFilesBounded(rel string, limit, perDir int) (paths []string, truncated walkTruncation) {
	truncated = walkTruncation{limit: limit, perDir: perDir}
	if c.root == nil {
		return nil, truncated
	}
	start := path.Clean(filepath.ToSlash(rel))
	if !fs.ValidPath(start) {
		return nil, truncated
	}
	startRoot := c.root
	if start != "." {
		isDir, isFile := c.walkStart(start)
		switch {
		case isFile:
			if c.pathIsIgnored(start) {
				return nil, truncated
			}
			if limit < 1 {
				truncated.stopped = true
				return nil, truncated
			}
			return []string{start}, truncated
		case !isDir:
			return nil, truncated
		}
		r, err := openWalkDir(c.root, start)
		if err != nil {
			return nil, truncated
		}
		defer r.Close()
		startRoot = r
	}

	dirs := 1 // the start directory itself counts against the directory cap
	var walk func(dirRoot *os.Root, prefix string, depth int) (stop bool)
	walk = func(dirRoot *os.Root, prefix string, depth int) bool {
		entries, more := readDirBounded(dirRoot, perDir)
		if more {
			// The directory held more entries than the per-directory bound: only
			// the bound was materialised, exactly as ListDir bounds one listing.
			// The walk goes on; the note names the directory that was cut.
			truncated.noteOversized(prefix)
		}
		for _, e := range entries {
			name := e.Name()
			child := name
			if prefix != "." {
				child = prefix + "/" + name
			}
			if e.Type()&fs.ModeSymlink != 0 {
				// Never followed — skipped alone, and the walk continues.
				continue
			}
			if e.IsDir() {
				if isSkipDir(name) {
					continue
				}
				// Directories are capped alongside files: a tree of directories
				// holding nothing regular yields no path, so a file cap alone never
				// fires and the walk would run to exhaustion over a foreign tree.
				if dirs >= limit {
					truncated.stopped = true
					return true
				}
				dirs++
				if depth+1 >= maxWalkDepth {
					// Prune the chain, not the tree: the directory is counted but
					// not descended into, and the truncation is reported either way.
					truncated.pruned++
					continue
				}
				sub, err := openWalkDir(dirRoot, name)
				if err != nil {
					// Unreadable (or vanished) in a foreign tree: skip it and report
					// only what could be read.
					continue
				}
				stop := walk(sub, child, depth+1)
				sub.Close()
				if stop {
					return true
				}
				continue
			}
			if !e.Type().IsRegular() {
				continue
			}
			if c.pathIsIgnored(child) {
				continue
			}
			if len(paths) >= limit {
				truncated.stopped = true
				return true
			}
			paths = append(paths, child)
		}
		return false
	}
	walk(startRoot, start, 0)
	sort.Strings(paths)
	return paths, truncated
}

// walkStart classifies a non-dot walk start the way the whole-tree walk would
// have met it, so a walk that begins below the root yields exactly the subset of
// the whole walk beneath that start (iss-135). From "." the walk never enters a
// walkSkipDirs directory, never follows a symlink, and yields a regular file; so
// a start whose leading components include a skip-set directory or a symlink is
// unreachable (neither dir nor file), a skip-set or symlinked leaf is not
// entered, a regular-file leaf is yielded as itself, and anything else (a FIFO,
// a device, a missing path) yields nothing. Each component is lstat'ed through
// the containment root, which opens nothing; the descent that follows goes
// through openWalkDir, so a leaf swapped after this check still cannot block it.
func (c *SourceContext) walkStart(start string) (isDir, isFile bool) {
	parts := strings.Split(start, "/")
	for i, name := range parts {
		info, err := c.root.Lstat(filepath.FromSlash(strings.Join(parts[:i+1], "/")))
		if err != nil || info.Mode()&fs.ModeSymlink != 0 {
			return false, false
		}
		last := i == len(parts)-1
		switch {
		case info.IsDir():
			if isSkipDir(name) {
				return false, false
			}
			if last {
				return true, false
			}
		case last && info.Mode().IsRegular():
			return false, true
		default:
			return false, false
		}
	}
	return false, false
}

// pathIsIgnored reports whether git ignores rel. It answers false whenever it
// cannot know — a non-git tree, or a git call that fails — because the walk must
// not silently narrow on a repository it could not interrogate: losing evidence
// quietly is the failure this whole adapter family exists to avoid.
//
// The exception is the lazy-fetch floor. Below git 2.44 a partial clone refuses
// the listing, because reading the ignore rules can fetch a skip-worktree
// .gitignore through the repository's configured transport. That is not a git
// that could not answer but a scan abcd declined to make, and widening on it
// would read every ignored file by default; so the refusal is kept for Probe
// and Plan to report (ignoreScopeErr), and every path reads as ignored.
//
// The not-ignored set is computed ONCE per context, from a single
// `ls-files --cached --others --exclude-standard`. That is git's own answer to
// "everything tracked, plus everything untracked that is not ignored", so the
// complement is exactly the ignored set — no .gitignore parsing of our own, and
// no per-file `check-ignore`, which would be one process per file over a foreign
// tree.
func (c *SourceContext) pathIsIgnored(rel string) bool {
	if c.includeIgnored || !c.isGit {
		return false
	}
	c.ignoredOnce.Do(func() {
		// RunCapped, not the cached Git/GitLines path. Those use RunLimited, which
		// TRUNCATES silently when git's output exceeds the cap — and a truncated
		// listing here is not a smaller answer, it is an inverted one: every file
		// past the cut is absent from the set and therefore reads as ignored, so a
		// large repository would silently drop the tail of its own tree from the
		// scan. RunCapped exists for exactly this shape of caller, and its error
		// leaves the set nil, which means "unknown" and narrows nothing.
		out, err := gitutil.RunCapped(c.RepoRoot, ignoredListCapBytes,
			"ls-files", "--cached", "--others", "--exclude-standard", "-z")
		if err != nil {
			if errors.Is(err, gitutil.ErrLazyFetchFloor) {
				c.ignoreRefusal = err
				return
			}
			return // unknown: git could not answer, so narrow nothing
		}
		// An empty listing is a definite answer, not an unknown: git is saying
		// nothing is tracked and nothing untracked is un-ignored, so every path in
		// this tree is ignored. That must leave an EMPTY (non-nil) set, which
		// narrows every path — not the nil set below, which widens. A repository
		// whose files are all ignored is exactly the leak the default scan refuses,
		// so it must NOT fall through to the "unknown" widening above.
		set := make(map[string]struct{}, 256)
		for _, f := range strings.Split(out, "\x00") {
			if f != "" {
				set[f] = struct{}{}
			}
		}
		c.notIgnored = set
	})
	if c.ignoreRefusal != nil {
		return true // refused, not unknown: narrow everything, never widen
	}
	if c.notIgnored == nil {
		return false
	}
	_, ok := c.notIgnored[rel]
	return !ok
}

// ignoreScopeErr computes the ignore listing (once, shared with pathIsIgnored)
// and returns the lazy-fetch floor's refusal of it, wrapped to say what the
// default scan needed; nil when the listing ran, failed any other way, or is
// not needed (the wide scan, or a non-git tree).
func (c *SourceContext) ignoreScopeErr() error {
	if c.includeIgnored || !c.isGit {
		return nil
	}
	c.pathIsIgnored(".")
	if c.ignoreRefusal != nil {
		return fmt.Errorf("the default scan leaves out what git ignores, and git cannot list it here: %w", c.ignoreRefusal)
	}
	return nil
}

// IgnoredAreIncluded reports whether this walk reads files git ignores. Adapters
// use it to SAY which scan ran, so a reader of a packed lifeboat can tell whether
// an absent citation means "nothing there" or "not looked at".
func (c *SourceContext) IgnoredAreIncluded() bool { return c.includeIgnored }

// readDirBounded reads at most bound entries from the directory dirRoot points
// at, returns them sorted by name, and reports whether the directory held more
// than bound. It materialises at most bound+1 entries, so a directory of millions
// cannot balloon memory here — the shared per-directory guard ListDir applies
// with ReadDir(maxDirEntries).
//
// Determinism holds only at or under the bound (iss-134). There the entries are
// the whole directory and the walk over it is reproducible. Above it, WHICH bound
// entries come back is the filesystem's readdir order, which differs between
// filesystems and is not promised stable between runs; only their order is
// fixed. The caller learns this from more and must say so: the probe walk names
// the directory in its truncation note, and embark refuses the lifeboat.
// Selecting the bound smallest names instead would mean reading the whole
// listing — the unbounded pass over a hostile directory this guard exists to
// avoid.
func readDirBounded(dirRoot *os.Root, bound int) (entries []fs.DirEntry, more bool) {
	f, err := dirRoot.Open(".")
	if err != nil {
		return nil, false
	}
	defer f.Close()
	// Read one past the bound so "more remain" is detectable in a single call
	// without ever materialising the whole listing.
	entries, _ = f.ReadDir(bound + 1)
	if len(entries) > bound {
		more = true
		entries = entries[:bound]
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	return entries, more
}

// openWalkDir opens the directory rel (one entry name, or a slash-separated
// path) beneath dirRoot as a sub-root for a walk's descent, and refuses anything
// that is not a directory at the moment of the open without ever blocking on it
// (iss-337).
//
// The hazard is the window between a parent's ReadDir reporting an entry as a
// directory and the descent opening it: a hostile tree can swap the directory
// for a FIFO or a device in between. os.Root.OpenRoot(rel) opens its FINAL
// component with O_NOFOLLOW|O_CLOEXEC only — no O_DIRECTORY and no O_NONBLOCK,
// and it takes no flags — so opening a swapped-in FIFO blocks in the kernel
// until a writer appears, and the probe hangs.
//
// The descent therefore asks for rel + "/.": every component of rel becomes an
// INTERMEDIATE component, which os.Root opens with O_DIRECTORY|O_NOFOLLOW (its
// rootOpenDir), and the final "." is the just-opened directory itself. The
// kernel checks O_DIRECTORY before it opens the file, so a FIFO or device is
// refused with ENOTDIR and nothing waits. Containment is os.Root's exactly as
// before: a symlinked component still resolves only inside the root.
//
// A raw openat(O_DIRECTORY|O_NOFOLLOW|O_NONBLOCK) on the parent descriptor is
// the other form of the same fix, and is not taken: the syscall package exports
// Openat on linux but not on darwin, a release target, and the portable spelling
// needs golang.org/x/sys/unix as a direct dependency. The property rests on
// os.Root opening intermediate components as directories, which is internal to
// the standard library, so TestWalkDescentDoesNotBlockOnFifo holds it: a
// toolchain that changes it fails that test rather than hanging a probe.
func openWalkDir(dirRoot *os.Root, rel string) (*os.Root, error) {
	return dirRoot.OpenRoot(rel + "/.")
}

// isSkipDir reports whether a directory of this name is one WalkFiles never
// descends into — matched by name at any depth.
func isSkipDir(name string) bool {
	for _, s := range walkSkipDirs {
		if name == s {
			return true
		}
	}
	return false
}

// ProbeOption adjusts one probe run. Options are variadic so the default stays
// the safe one and every widening is written at the call site.
type ProbeOption func(*SourceContext)

// IncludeIgnored widens the walk to files git ignores. Off by default: a file a
// user told git to ignore is out of scope until they say otherwise, and a packed
// lifeboat cites evidence by path:line. Pass it for the salvage case — a dead or
// archived repository whose uncommitted residue is the point.
func IncludeIgnored() ProbeOption { return func(c *SourceContext) { c.includeIgnored = true } }

// Probe runs every registered adapter over one repository and reduces the
// results to a Coverage report. Adapters run concurrently; the reduction is
// deterministic. It never writes to the source repository.
//
// By default it honours .gitignore. See IncludeIgnored.
func Probe(repoRoot string, opts ...ProbeOption) (Coverage, error) {
	ctx, err := newSourceContext(repoRoot)
	if err != nil {
		return Coverage{}, err
	}
	for _, o := range opts {
		o(ctx)
	}
	defer ctx.Close()
	if err := ctx.ignoreScopeErr(); err != nil {
		return Coverage{}, err
	}

	present := tiersPresent(ctx)
	presentSet := map[Tier]bool{}
	for _, t := range present {
		presentSet[t] = true
	}

	// Run adapters concurrently. An adapter whose tier is not present in this
	// repo is skipped rather than run-and-blanked, so its tier-specific
	// "searched"/"question" never colours a repo that tier is absent from.
	type result struct {
		section Section
		tier    Tier
		ev      Evidence
	}
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		results []result
	)
	for _, s := range allSources() {
		if !presentSet[s.Tier()] {
			continue
		}
		wg.Add(1)
		go func(s Source) {
			defer wg.Done()
			ev := s.Probe(ctx)
			mu.Lock()
			results = append(results, result{section: s.Section(), tier: s.Tier(), ev: ev})
			mu.Unlock()
		}(s)
	}
	wg.Wait()

	// Index the best evidence per section: highest status wins; on a tie the
	// richer tier wins (a grounded-at-conventions beats grounded-at-git).
	best := map[Section]result{}
	for _, r := range results {
		if r.ev.Status == StatusBlank {
			continue // a blank never displaces a real result or another blank
		}
		cur, ok := best[r.section]
		if !ok || beats(r, cur) {
			best[r.section] = r
		}
	}
	// For a blank fallback, keep the richest tier's blank so its searched/
	// question is the most informative available.
	blankFallback := map[Section]result{}
	for _, r := range results {
		if r.ev.Status != StatusBlank {
			continue
		}
		cur, ok := blankFallback[r.section]
		if !ok || tierRank(r.tier) > tierRank(cur.tier) {
			blankFallback[r.section] = r
		}
	}

	// Assemble one row per brief section, in the mapping's canonical order, so
	// the report is stable and every section always appears.
	sections := make([]SectionCoverage, 0, len(Table))
	var sum Summary
	for _, m := range Table {
		sc := SectionCoverage{Name: m.Section, Status: StatusBlank}
		if r, ok := best[m.Section]; ok {
			sc = SectionCoverage{
				Name:       m.Section,
				Status:     r.ev.Status,
				Confidence: r.ev.Confidence,
				Tier:       r.tier,
				Evidence:   dedupeSorted(r.ev.Sources),
				Searched:   dedupeSorted(r.ev.Searched),
				Question:   r.ev.Question,
				Reason:     r.ev.Reason,
			}
		} else if r, ok := blankFallback[m.Section]; ok {
			sc.Searched = dedupeSorted(r.ev.Searched)
			sc.Question = r.ev.Question
		} else {
			// No adapter spoke for this section at all: derive an honest blank
			// from the hypothesis row so the report still names what a lifeboat
			// would look for and the question a human must answer.
			sc.Searched = splitReads(m.Reads)
			sc.Question = "Nothing probed grounds " + string(m.Section) + "; a human must supply it."
		}
		// Every section carries its kind (adr-36); a blank starts life open, so
		// the round-trip can track whether a human later answers or defers it.
		sc.Kind = m.Section.Kind()
		switch sc.Status {
		case StatusGrounded:
			sum.Grounded++
		case StatusPartial:
			sum.Partial++
		default:
			sc.Resolution = ResolutionOpen
			sum.Blank++
		}
		sections = append(sections, sc)
	}

	return Coverage{
		SchemaVersion: SchemaVersion,
		Repo: RepoInfo{
			Name:    filepath.Base(ctx.RepoRoot),
			RootSHA: ctx.RootSHA(),
			Commits: ctx.CommitCount(),
		},
		TiersPresent:    present,
		Sections:        sections,
		Summary:         sum,
		IncludedIgnored: ctx.IgnoredAreIncluded(),
	}, nil
}

// beats reports whether candidate a is a better result than incumbent b:
// higher status, or equal status at a richer tier.
func beats(a, b struct {
	section Section
	tier    Tier
	ev      Evidence
}) bool {
	if a.ev.Status.rank() != b.ev.Status.rank() {
		return a.ev.Status.rank() > b.ev.Status.rank()
	}
	return tierRank(a.tier) > tierRank(b.tier)
}

// tiersPresent reports which tiers a repository actually has, poorest first.
func tiersPresent(c *SourceContext) []Tier {
	var present []Tier
	if c.IsGit() {
		present = append(present, TierGit)
	}
	if hasConventions(c) {
		present = append(present, TierConventions)
	}
	if hasNative(c) {
		present = append(present, TierNative)
	}
	return present
}

// hasConventions is true when any file or directory the Tier-1 convention
// adapters actually read exists — the union of their evidence sets, not just the
// headline docs. The tier gate skips every adapter of an absent tier
// (probe.go:314), so narrowing this below what the adapters consult produces
// false blanks: a repo carrying only build manifests, CI workflows, ADR dirs,
// a glossary, or an issues file would have its whole Tier-1 set skipped even
// though those adapters would find grounding evidence. Composed from the
// adapters' own name lists in sources_conventions.go so the two cannot drift.
func hasConventions(c *SourceContext) bool {
	candidates := []string{
		"docs", "LICENSE", "LICENSE.md", "CONTRIBUTING.md", "CONTRIBUTING",
		// The forge reads the contribution guide from .github/ as well as the root.
		".github/CONTRIBUTING.md",
		"ISSUES.md", "ISSUES",
		// Directory evidence the adapters treat as grounding.
		".github/workflows", "issues", ".github/ISSUE_TEMPLATE",
	}
	candidates = append(candidates, convReadmeNames...)      // convReadme
	candidates = append(candidates, convChangelogNames...)   // convWhatWorkedSource
	candidates = append(candidates, convGlossaryDocNames...) // convGlossarySource
	candidates = append(candidates, convPlatformFiles...)    // convPlatformSource (Dockerfile, Makefile, go.mod, package.json)
	candidates = append(candidates, convADRDirs...)          // convADRsSource
	candidates = append(candidates, convNamingDocNames...)   // convNamingSource
	// convInternalsSource: an architecture document, an architecture tree, or the
	// package layout on its own is grounding evidence for internals.
	candidates = append(candidates, convArchitectureDocNames...)
	candidates = append(candidates, convArchitectureDirs...)
	candidates = append(candidates, convLayoutRoots...)
	for _, ml := range convManifestLocks { // convDependenciesSource
		candidates = append(candidates, ml.manifest)
	}
	return c.FindFirst(candidates...) != ""
}

// hasNative is true when the repo carries an abcd record.
func hasNative(c *SourceContext) bool {
	return c.IsDir(".abcd/development") || c.IsDir(".abcd/work")
}

// tierRank orders tiers by richness for tie-breaking.
func tierRank(t Tier) int {
	switch t {
	case TierGit:
		return 0
	case TierConventions:
		return 1
	case TierNative:
		return 2
	}
	return -1
}

// splitLines returns the non-empty, whitespace-trimmed lines of s.
func splitLines(s string) []string {
	raw := strings.Split(s, "\n")
	out := make([]string, 0, len(raw))
	for _, l := range raw {
		if t := strings.TrimSpace(l); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// splitReads turns a mapping row's free-text "Reads" into discrete searched
// entries, so a blank derived from the hypothesis still lists concrete targets.
func splitReads(reads string) []string {
	parts := strings.FieldsFunc(reads, func(r rune) bool { return r == ',' || r == ';' })
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// dedupeSorted returns the unique, sorted, non-empty members of in, or nil.
func dedupeSorted(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil
	}
	sort.Strings(out)
	return out
}
