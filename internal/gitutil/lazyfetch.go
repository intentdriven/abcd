package gitutil

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/intentdriven/abcd/internal/procgroup"
)

// The lazy-fetch floor (iss-2610090821527948). In a partial clone git answers
// a read of a MISSING object by fetching it, and the fetch runs the transport
// the repository's own config names (remote.<name>.uploadpack for a local URL,
// core.sshCommand for ssh://). gitEnv sets GIT_NO_LAZY_FETCH=1 so such a read
// is an error instead, but git honours the variable only from 2.44: an older
// git (Apple's Command Line Tools ship 2.39) ignores it and fetches. So below
// the floor an isolated command that reads objects is refused outright in a
// repository that declares a promisor remote, before git starts; a repository
// that declares none cannot lazy-fetch and reads as before.
const (
	lazyFetchFloorMajor = 2
	lazyFetchFloorMinor = 44
)

// ErrLazyFetchFloor is the refusal of an object read in a partial clone on a
// git too old to honour GIT_NO_LAZY_FETCH.
var ErrLazyFetchFloor = fmt.Errorf("the repository declares a promisor remote (a partial clone), and git older than %d.%d ignores GIT_NO_LAZY_FETCH, so reading a missing object would run the transport the repository configures: abcd reads no objects here until git is %d.%d or later",
	lazyFetchFloorMajor, lazyFetchFloorMinor, lazyFetchFloorMajor, lazyFetchFloorMinor)

// versionCache holds the `git version` answer, probed once per process. Two
// floors read it: the lazy-fetch floor here, and the merge driver's options
// (BuiltinMergeDriver). The source is a field so a test can inject a version
// on either side of a floor whatever git is installed.
type versionCache struct {
	mu   sync.Mutex
	src  func(context.Context) (string, error)
	done bool
	ok   bool // the probe ran and returned
	raw  string
	// inflight is the probe running now; nil when none is. The lock is never
	// held while git runs, so a caller on a deadline waits for the probe or
	// its own deadline, whichever comes first (iss-2610181802344551).
	inflight *versionProbe
	// gen counts set calls: a probe started before a set keeps no answer.
	gen int
}

// versionProbe is one running `git version` probe and the callers waiting on
// it. The last waiter to leave at its own deadline cancels it, so the git it
// started ends then too and is never left running after the process that
// asked has gone; a caller with no deadline never leaves, and keeps the probe
// to its own timeout (iss-2610181802344551).
type versionProbe struct {
	done    chan struct{} // closed when the probe has ended
	cancel  context.CancelFunc
	waiters int
	raw     string // the line it read, set before done is closed
}

var gitVersion = &versionCache{src: probeGitVersion}

// SwapGitVersionForTest replaces the `git version` probe, so a test in any
// package can put git on either side of a floor whatever is installed; the
// swap moves the lazy-fetch floor and the merge driver's options together. It returns the restore, which puts the real probe
// back; the cached answer is cleared both ways.
func SwapGitVersionForTest(src func() (string, error)) (restore func()) {
	gitVersion.set(func(context.Context) (string, error) { return src() })
	return func() { gitVersion.set(probeGitVersion) }
}

// known reports whether a version probe has run and its answer is kept.
func (v *versionCache) known() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.done
}

// ErrGitVersionUnread is a partial clone's object read refused because git's
// version could not be read this time: unlike ErrLazyFetchFloor, a later try
// may clear it.
var ErrGitVersionUnread = errors.New("git's version could not be read")

// set replaces the source and clears the cached answer.
func (v *versionCache) set(src func(context.Context) (string, error)) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.src, v.done, v.ok, v.raw = src, false, false, ""
	v.inflight = nil
	v.gen++
}

// honoursNoLazyFetch reports whether the git on PATH honours GIT_NO_LAZY_FETCH,
// and the version line it read. A probe that fails, or a line that does not
// parse, is below the floor: the refusal it leads to touches only a
// repository that declares a promisor remote, so failing closed costs nothing
// elsewhere.
func (v *versionCache) honoursNoLazyFetch() (bool, string) {
	return v.atLeast(lazyFetchFloorMajor, lazyFetchFloorMinor)
}

// atLeast reports whether the git on PATH is at least major.minor, and the
// version line it read, probing until one probe runs and then never again in
// the process. A probe that fails, or a line that does not parse, is below
// every floor. A failed probe is not kept: git that could not run once on a
// loaded machine would otherwise be read as a git too old for the rest of
// the process, refusing every object read in a partial clone
// (iss-2610051434156079). A line that does not parse is git's own answer, and
// is kept.
func (v *versionCache) atLeast(major, minor int) (bool, string) {
	ok, raw, _ := v.atLeastContext(context.Background(), major, minor)
	return ok, raw
}

// atLeastContext is atLeast for a caller on a deadline: it waits for the
// probe (started now, or already running for another caller) or for ctx,
// whichever ends first, and returns ctx's error if ctx ended first, keeping
// nothing. A probe other callers still wait on runs on for them; one left
// with no waiter is cancelled, and the caller that leaves last waits for its
// git to end (killed, within the probe's WaitDelay) before returning.
func (v *versionCache) atLeastContext(ctx context.Context, major, minor int) (bool, string, error) {
	v.mu.Lock()
	if v.done {
		ok, raw := v.ok && versionAtLeast(v.raw, major, minor), v.raw
		v.mu.Unlock()
		return ok, raw, nil
	}
	p := v.inflight
	if p == nil {
		pctx, cancel := context.WithCancel(context.Background())
		p = &versionProbe{done: make(chan struct{}), cancel: cancel}
		v.inflight = p
		src, gen := v.src, v.gen
		go func() {
			defer cancel()
			r, err := src(pctx)
			v.mu.Lock()
			p.raw = strings.TrimSpace(r)
			if gen == v.gen && err == nil {
				v.raw, v.ok, v.done = p.raw, true, true
			}
			if v.inflight == p {
				v.inflight = nil
			}
			v.mu.Unlock()
			close(p.done)
		}()
	}
	p.waiters++
	v.mu.Unlock()
	select {
	case <-p.done:
	case <-ctx.Done():
		v.mu.Lock()
		p.waiters--
		last := p.waiters == 0
		if last {
			p.cancel()
			if v.inflight == p {
				v.inflight = nil
			}
		}
		v.mu.Unlock()
		if last {
			<-p.done
		}
		return false, "", ctx.Err()
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.done {
		return v.ok && versionAtLeast(v.raw, major, minor), v.raw, nil
	}
	// The probe ended without an answer kept: it failed (read as below
	// every floor, and asked again next time), or a set replaced it.
	return false, p.raw, nil
}

// GitAtLeast reports whether the git on PATH is at least major.minor, probed
// once per process, and its version as "<major>.<minor>", digits alone, ""
// when the probe failed or its line does not parse (below every floor).
func GitAtLeast(major, minor int) (bool, string) {
	ok, raw := gitVersion.atLeast(major, minor)
	m := gitVersionRe.FindStringSubmatch(raw)
	if m == nil {
		return false, ""
	}
	return ok, m[1] + "." + m[2]
}

// GitAtLeastContext is GitAtLeast for a caller on a deadline
// (atLeastContext): ctx's error when it ends before the probe answers, and
// nothing is kept.
func GitAtLeastContext(ctx context.Context, major, minor int) (bool, string, error) {
	ok, raw, err := gitVersion.atLeastContext(ctx, major, minor)
	if err != nil {
		return false, "", err
	}
	m := gitVersionRe.FindStringSubmatch(raw)
	if m == nil {
		return false, "", nil
	}
	return ok, m[1] + "." + m[2], nil
}

// gitVersionRe reads major and minor from `git version 2.39.5 (Apple Git-154)`
// or `git version 2.45.1.windows.1`.
var gitVersionRe = regexp.MustCompile(`^git version (\d+)\.(\d+)`)

func versionAtLeast(line string, major, minor int) bool {
	m := gitVersionRe.FindStringSubmatch(line)
	if m == nil {
		return false
	}
	ma, err1 := strconv.Atoi(m[1])
	mi, err2 := strconv.Atoi(m[2])
	if err1 != nil || err2 != nil {
		return false
	}
	return ma > major || (ma == major && mi >= minor)
}

// versionProbeTimeout bounds one `git version` probe, so a git that hangs
// never leaves the probe running on: past it the probe fails, and the next
// caller asks again.
const versionProbeTimeout = 30 * time.Second

// probeGitVersion asks the git on PATH for its version under the isolated
// environment, ending at ctx or at versionProbeTimeout, whichever is first.
func probeGitVersion(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, versionProbeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "version")
	cmd.WaitDelay = time.Second
	cmd.Env = gitEnv()
	w := &capWriter{remaining: 4096}
	if err := procgroup.RunToEOF(ctx, cmd, w, nil); err != nil {
		return "", err
	}
	return string(w.buf), nil
}

// lazyFetchGuard is the one check every isolated git command passes before it
// starts: nil when git honours GIT_NO_LAZY_FETCH, when the command reads no
// objects, or when the repository under root declares no promisor remote;
// ErrLazyFetchFloor otherwise. On a git at or past the floor it costs nothing
// after the first call.
//
// ls-files reads the index, and git expands a sparse index by reading tree
// objects whenever the index file itself carries the sparse-directory
// extension, whatever the config says, so in a partial clone below the floor
// EVERY ls-files is refused (coordinator ruling on iss-2610091935324732,
// tightened after review: the config cannot vouch for the index on disk).
func lazyFetchGuard(ctx context.Context, root string, args []string) error {
	ok, _, err := gitVersion.atLeastContext(ctx, lazyFetchFloorMajor, lazyFetchFloorMinor)
	if err != nil {
		return fmt.Errorf("asking git's version before an object read: %w", err)
	}
	if ok {
		return nil
	}
	reads := readsObjects(args)
	listing := subcommand(args) == "ls-files"
	if !reads && !listing {
		return nil
	}
	cfg, err := readFloorConfig(ctx, root)
	if err != nil {
		return err
	}
	cmdPromisor, _ := commandLineFloorConfig(args)
	if !cfg.promisor && !cmdPromisor {
		return nil
	}
	if !gitVersion.known() {
		// The version could not be read this time (a probe that did not run
		// is not kept): that is git not answering, which a later try may
		// clear, not a git known to be below the floor (iss-2610051434156079).
		return fmt.Errorf("%w: git's version could not be read, so abcd cannot tell whether it honours GIT_NO_LAZY_FETCH in this partial clone", ErrGitVersionUnread)
	}
	_, raw := gitVersion.honoursNoLazyFetch()
	if reads {
		return fmt.Errorf("%w (git on PATH: %q)", ErrLazyFetchFloor, raw)
	}
	return fmt.Errorf("%w (git on PATH: %q; ls-files can read tree objects to expand a sparse index)", ErrLazyFetchFloor, raw)
}

// LazyFetchGuard is lazyFetchGuard for a package that builds its own git
// command in the isolated environment (the spot-check store's writes), so
// that command passes the floor every isolated command of this package
// passes: nil, or the refusal of args, the command line after git's pins,
// before git starts.
func LazyFetchGuard(ctx context.Context, root string, args []string) error {
	return lazyFetchGuard(ctx, root, args)
}

// subcommand is the git subcommand an isolated command line names, past any
// leading -c pairs; "" when there is none.
func subcommand(args []string) string {
	i := 0
	for i+1 < len(args) && args[i] == "-c" {
		i += 2
	}
	if i >= len(args) {
		return ""
	}
	return args[i]
}

// commandLineFloorConfig reads the floor's settings from the leading -c pairs
// of a command line: a promisor declaration (extensions.partialClone, or a
// remote.<name>.promisor git reads as true) and a sparse setting
// (core.sparseCheckout or index.sparse read as true). A -c key with no "=" is
// true, as git reads it.
func commandLineFloorConfig(args []string) (promisor, sparse bool) {
	for i := 0; i+1 < len(args) && args[i] == "-c"; i += 2 {
		key, val, hasVal := strings.Cut(args[i+1], "=")
		on := !hasVal || !isGitFalse(val)
		switch k := strings.ToLower(key); {
		case k == "extensions.partialclone":
			promisor = promisor || (hasVal && strings.TrimSpace(val) != "")
		case strings.HasPrefix(k, "remote.") && strings.HasSuffix(k, ".promisor"):
			promisor = promisor || on
		case k == "core.sparsecheckout", k == "index.sparse":
			sparse = sparse || on
		}
	}
	return promisor, sparse
}

// readsObjects reports whether an isolated command line can read an object,
// and so lazy-fetch one. The exemptions are the commands that read only the
// config, refs, the index or the filesystem, which root discovery and the
// worktree probes use; anything else is assumed to read objects, so a command
// added later is guarded until it is shown not to need it.
//
// Reading the ignore or attribute rules is NOT an index-only read: for a
// .gitignore or .gitattributes marked skip-worktree and missing from disk, git
// reads the blob the index names out of the object store
// (iss-2610091935324732). So check-ignore is exempt only with --no-index, and
// ls-files only when every flag is one of lsFilesIndexOnly and no pathspec
// carries attr magic: the exclude flags (-o, -i, --exclude-standard, ...),
// --with-tree, --eol, --format and -m all count as reading objects. config
// --blob reads its config out of a blob, so it counts too.
func readsObjects(args []string) bool {
	i := 0
	for i+1 < len(args) && args[i] == "-c" {
		i += 2
	}
	if i >= len(args) {
		return true
	}
	sub, rest := args[i], args[i+1:]
	switch sub {
	case "symbolic-ref":
		return false
	case "config":
		// --blob reads the config out of a blob, not a file.
		for _, a := range rest {
			if a == "--blob" || strings.HasPrefix(a, "--blob=") {
				return true
			}
		}
		return false
	case "check-ignore":
		for _, a := range rest {
			if a == "--" {
				break
			}
			if a == "--no-index" {
				return false
			}
		}
		return true
	case "worktree":
		return len(rest) == 0 || rest[0] != "list"
	case "ls-files":
		operands := false
		for _, a := range rest {
			switch {
			case operands || !strings.HasPrefix(a, "-"):
				if pathspecReadsAttributes(a) {
					return true
				}
			case a == "--":
				operands = true
			case !lsFilesIndexOnly[a]:
				return true
			}
		}
		return false
	case "rev-parse":
		// Flags alone (--show-toplevel, --git-dir, --is-inside-work-tree)
		// read no object; a revision operand does.
		for _, a := range rest {
			if !strings.HasPrefix(a, "--") || a == "--" {
				return true
			}
		}
		return false
	}
	return true
}

// lsFilesIndexOnly are the ls-files flags that list the index (or stat the
// files it names) without consulting the ignore rules or reading blob
// content. Any other flag, a combined short form like -oi included, counts as
// reading objects.
var lsFilesIndexOnly = map[string]bool{
	"-z": true, "-c": true, "--cached": true, "-s": true, "--stage": true,
	"-d": true, "--deleted": true, "-u": true, "--unmerged": true,
	"-t": true, "-v": true, "-f": true, "--full-name": true,
	"--error-unmatch": true, "--deduplicate": true, "--sparse": true,
}

// pathspecReadsAttributes reports whether a pathspec carries attr magic
// (":(attr:...)"), which matches against the attribute rules and so reads a
// skip-worktree .gitattributes from the object store.
func pathspecReadsAttributes(p string) bool {
	if !strings.HasPrefix(p, ":(") {
		return false
	}
	magic, _, _ := strings.Cut(p[2:], ")")
	for _, m := range strings.Split(magic, ",") {
		if strings.HasPrefix(strings.TrimSpace(m), "attr") {
			return true
		}
	}
	return false
}

// floorConfig is what the lazy-fetch floor reads from a repository's config.
type floorConfig struct {
	promisor bool // extensions.partialClone set, or a remote.<name>.promisor true
	sparse   bool // core.sparseCheckout or index.sparse true
}

// floorConfigCache memoizes readFloorConfig per exact byte content of a
// repository's local config (and worktree config, when present). Below git 2.44
// (stock macOS Xcode CLT 2.39 and Ubuntu 24.04 LTS 2.43), lazyFetchGuard runs
// before every isolated object read; without this cache, every object read
// spawns an extra `git config -z --get-regexp` subprocess.
//
// Correctness & fail-closed guarantees:
//   - Keyed by SHA-256 of (commonDir, gitDir, commonConfigBytes, worktreeConfigBytes),
//     so any edit to .git/config or config.worktree invalidates immediately,
//     even within the same filesystem mtime tick.
//   - Any config containing an "include" token, exceeding 64 KiB, involving a
//     symlinked .git/config, or inside an unrecognised git layout bypasses the
//     cache and calls git directly.
//   - Only successful git config reads are cached; errors always fail closed.
const maxFloorConfigCacheEntries = 256

type floorConfigCacheStore struct {
	mu      sync.RWMutex
	entries map[[32]byte]floorConfig
}

var (
	floorCfgCache    = &floorConfigCacheStore{entries: make(map[[32]byte]floorConfig)}
	floorConfigExecs atomic.Int64
)

// FloorConfigExecCountForTest reports how many times readFloorConfig actually
// spawned `git config` in this process.
func FloorConfigExecCountForTest() int64 { return floorConfigExecs.Load() }

// ClearFloorConfigCacheForTest clears the in-process floorConfig cache.
func ClearFloorConfigCacheForTest() {
	floorCfgCache.mu.Lock()
	clear(floorCfgCache.entries)
	floorCfgCache.mu.Unlock()
}

func (c *floorConfigCacheStore) get(key [32]byte) (floorConfig, bool) {
	c.mu.RLock()
	v, ok := c.entries[key]
	c.mu.RUnlock()
	return v, ok
}

func (c *floorConfigCacheStore) put(key [32]byte, v floorConfig) {
	c.mu.Lock()
	if len(c.entries) >= maxFloorConfigCacheEntries {
		clear(c.entries)
	}
	c.entries[key] = v
	c.mu.Unlock()
}

func readSmallRegularFile(path string, maxBytes int64) ([]byte, bool) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxBytes {
		return nil, false
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil || int64(len(data)) > maxBytes {
		return nil, false
	}
	return data, true
}

func resolveGitDirsForCache(root string) (gitDir, commonDir string, ok bool) {
	if root == "" {
		return "", "", false
	}
	start, err := filepath.Abs(root)
	if err != nil {
		return "", "", false
	}
	cur := start
	for {
		dotGit := filepath.Join(cur, ".git")
		info, err := os.Lstat(dotGit)
		if err == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				return "", "", false
			}
			if info.IsDir() {
				return dotGit, dotGit, true
			}
			if !info.Mode().IsRegular() {
				return "", "", false
			}
			raw, ok := readSmallRegularFile(dotGit, 4<<10)
			if !ok {
				return "", "", false
			}
			line := strings.TrimSpace(string(raw))
			const prefix = "gitdir:"
			if !strings.HasPrefix(strings.ToLower(line), prefix) {
				return "", "", false
			}
			target := strings.TrimSpace(line[len(prefix):])
			if target == "" {
				return "", "", false
			}
			if !filepath.IsAbs(target) {
				target = filepath.Clean(filepath.Join(cur, target))
			}
			gdInfo, err := os.Lstat(target)
			if err != nil || gdInfo.Mode()&os.ModeSymlink != 0 || !gdInfo.IsDir() {
				return "", "", false
			}
			cdPath := filepath.Join(target, "commondir")
			cdInfo, err := os.Lstat(cdPath)
			if errors.Is(err, os.ErrNotExist) {
				return target, target, true
			}
			if err != nil || !cdInfo.Mode().IsRegular() {
				return "", "", false
			}
			cdRaw, ok := readSmallRegularFile(cdPath, 4<<10)
			if !ok {
				return "", "", false
			}
			cd := strings.TrimSpace(string(cdRaw))
			if cd == "" {
				return "", "", false
			}
			if !filepath.IsAbs(cd) {
				cd = filepath.Clean(filepath.Join(target, cd))
			}
			cdDirInfo, err := os.Lstat(cd)
			if err != nil || cdDirInfo.Mode()&os.ModeSymlink != 0 || !cdDirInfo.IsDir() {
				return "", "", false
			}
			return target, cd, true
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", "", false
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	// Bare repository check at start itself.
	if headInfo, err := os.Lstat(filepath.Join(start, "HEAD")); err == nil && headInfo.Mode().IsRegular() {
		if objInfo, err := os.Lstat(filepath.Join(start, "objects")); err == nil && objInfo.IsDir() {
			return start, start, true
		}
	}
	return "", "", false
}

func hasFloorConfigHint(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	if bytes.IndexByte(b, '\\') >= 0 {
		return true
	}
	lo := bytes.ToLower(b)
	return bytes.Contains(lo, []byte("partialclone")) ||
		bytes.Contains(lo, []byte("promisor")) ||
		bytes.Contains(lo, []byte("sparse"))
}

func floorConfigFingerprint(root string) (key [32]byte, knownAbsent bool, cacheable bool) {
	gitDir, commonDir, ok := resolveGitDirsForCache(root)
	if !ok {
		return [32]byte{}, false, false
	}
	commonBytes, ok := readSmallRegularFile(filepath.Join(commonDir, "config"), 64<<10)
	if !ok {
		return [32]byte{}, false, false
	}
	if bytes.Contains(bytes.ToLower(commonBytes), []byte("include")) {
		return [32]byte{}, false, false
	}
	var wtBytes []byte
	wtPath := filepath.Join(gitDir, "config.worktree")
	if wtInfo, err := os.Lstat(wtPath); err == nil {
		if !wtInfo.Mode().IsRegular() || wtInfo.Size() > 64<<10 {
			return [32]byte{}, false, false
		}
		wtBytes, ok = readSmallRegularFile(wtPath, 64<<10)
		if !ok {
			return [32]byte{}, false, false
		}
		if bytes.Contains(bytes.ToLower(wtBytes), []byte("include")) {
			return [32]byte{}, false, false
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return [32]byte{}, false, false
	}
	// Fast path: when neither local config file has includes, backslash
	// continuations, or any promisor/partialclone/sparse token, none of the
	// four guarded keys can possibly be set — zero git subprocesses needed.
	if !hasFloorConfigHint(commonBytes) && !hasFloorConfigHint(wtBytes) {
		return [32]byte{}, true, true
	}
	h := sha256.New()
	h.Write([]byte(commonDir))
	h.Write([]byte{0})
	h.Write([]byte(gitDir))
	h.Write([]byte{0})
	h.Write(commonBytes)
	h.Write([]byte{0})
	h.Write(wtBytes)
	var sum [32]byte
	h.Sum(sum[:0])
	return sum, false, true
}

// readFloorConfig reads the repository's promisor and sparse settings: a
// promisor remote is extensions.partialClone set or any remote.<name>.promisor
// true; sparse is core.sparseCheckout or index.sparse true. It reads through
// the same isolated config view the guarded command would (global and system
// config neutralised, includes followed, the worktree config where git reads
// it), so a key git would act on is a key it sees. A config read git cannot
// answer (exit other than 1, which is "no such key") is returned as an error,
// and a listing past the cap counts as both: the guard fails closed.
func readFloorConfig(ctx context.Context, root string) (floorConfig, error) {
	key, knownAbsent, cacheable := floorConfigFingerprint(root)
	if knownAbsent {
		return floorConfig{}, nil
	}
	if cacheable {
		if cfg, hit := floorCfgCache.get(key); hit {
			return cfg, nil
		}
	}
	floorConfigExecs.Add(1)
	cmd := exec.CommandContext(ctx, "git", isolatedArgs(root, []string{"config", "-z", "--get-regexp",
		`^(extensions\.partialclone|remote\..*\.promisor|core\.sparsecheckout|index\.sparse)$`})...)
	cmd.Env = gitEnv()
	if ctx.Done() != nil {
		cmd.WaitDelay = contextWaitDelay
	}
	w := &capWriter{remaining: 64 << 10}
	e := &capWriter{remaining: 4096}
	if err := procgroup.RunToEOF(ctx, cmd, w, e); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return floorConfig{}, fmt.Errorf("reading the repository's promisor config before an object read: %w", ctxErr)
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 1 {
			if cacheable {
				floorCfgCache.put(key, floorConfig{})
			}
			return floorConfig{}, nil
		}
		return floorConfig{}, fmt.Errorf("reading the repository's promisor config before an object read: %w (stderr: %q)", err, strings.TrimSpace(string(e.buf)))
	}
	if w.overflowed {
		cfg := floorConfig{promisor: true, sparse: true}
		if cacheable {
			floorCfgCache.put(key, cfg)
		}
		return cfg, nil
	}
	var cfg floorConfig
	for _, entry := range bytes.Split(w.buf, []byte{0}) {
		if len(entry) == 0 {
			continue
		}
		k, val, hasVal := strings.Cut(string(entry), "\n")
		// A bare key is true; only a value git reads as false clears it, and
		// an unparseable one counts as true.
		on := !hasVal || !isGitFalse(val)
		switch k {
		case "extensions.partialclone":
			cfg.promisor = true
		case "core.sparsecheckout", "index.sparse":
			cfg.sparse = cfg.sparse || on
		default: // remote.<name>.promisor
			cfg.promisor = cfg.promisor || on
		}
	}
	if cacheable {
		floorCfgCache.put(key, cfg)
	}
	return cfg, nil
}

// isGitFalse reports whether git reads a boolean config value as false.
func isGitFalse(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "false", "no", "off", "":
		return true
	}
	n, err := strconv.ParseInt(strings.TrimSpace(v), 0, 64)
	return err == nil && n == 0
}
