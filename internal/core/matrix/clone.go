package matrix

// clone.go makes each copy's isolated clone of the frozen commit (decision 4,
// spc-2610161949559050 step 3): one clone per copy in the machine-scoped
// store, outside every working tree, holding no local-tier file and no other
// copy's refs. A copy never sees the person's checkout, another copy, or
// anything past the frozen commit, so what it makes is its model's work from
// the one starting point every copy shares.
//
// Every copy, of a code, a writing or a check task alike, is made under an
// alias minted at random when it starts (makeCopyClone): its clone is
// <store>/<run>/<alias>, so the folder it works in and the folder above it name
// the run and aliases and nothing of any copy's task, cell, route or model.
// Which alias is which copy is recorded in the run's state in its lab, outside
// the clone store, and a copy that reads that state breaks own_copy_only
// (compliance.go).

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/procgroup"
)

// cloneStore is where a repository's matrix copies are cloned: the account's
// abcd home, under matrix/<root-sha>/, beside the worktree store and like it
// outside every checkout (adr-2610031751065746).
func cloneStore(home, rootSHA string) string { return abcdhome.Path(home, matrixDir, rootSHA) }

// matrixDir is the folder in the account's abcd home every repository's clone
// store sits in.
const matrixDir = "matrix"

// CloneStores is the folder every repository's clone store sits in, as a
// person reads it: under the account's abcd home, spelled from the home
// directory.
func CloneStores() string { return abcdhome.Display(matrixDir) }

// cloneDir is the clone of run's copy made under alias, in store: the run's id
// and the alias, and nothing of the copy's task or cell.
func cloneDir(store, run, alias string) string { return filepath.Join(store, run, alias) }

// ErrNotACopyClone is CopyClone's refusal of a directory that is not a copy's
// clone in the clone store.
var ErrNotACopyClone = errors.New("not a model-matrix copy's clone in the clone store")

// CopyClone refuses dir unless it is a copy's clone of frozen in the clone
// store under home, the account's home directory: exactly
// cloneDir(cloneStore(home, <root-sha>), <run>, <alias>), each part of its own
// shape, holding what makeClone made (cloneHolds). Both the store and dir are
// read through their symbolic links, so a link into the store names the clone
// it leads to and a link out of it names where it leads. A store that does
// not stand holds no clone. lanes is the branch-name prefix of the branches
// the trial's own lanes cut in the clone, the only refs it may hold. fresh is
// set where the clone holds no trial yet, before any lane shares its object
// store, and only then is every object it holds judged.
func CopyClone(home, dir, frozen, lanes string, fresh bool) error {
	if !filepath.IsAbs(home) {
		return fmt.Errorf("%w: the home directory is not an absolute path", ErrNotACopyClone)
	}
	stores, err := filepath.EvalSymlinks(abcdhome.Path(home, matrixDir))
	if err != nil {
		return fmt.Errorf("%w: no clone store stands", ErrNotACopyClone)
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return fmt.Errorf("%w: the directory could not be read", ErrNotACopyClone)
	}
	rel, err := filepath.Rel(stores, real)
	if err != nil {
		return ErrNotACopyClone
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) != 3 || !gitutil.IsFullSHA(parts[0]) || !runIDRe.MatchString(parts[1]) || !aliasRe.MatchString(parts[2]) {
		return ErrNotACopyClone
	}
	return cloneHolds(real, frozen, lanes, fresh)
}

// cloneHolds refuses a clone at dir that does not hold what makeClone makes.
// It checks exactly this:
//   - dir/.git is a directory, not a symbolic link or the file a linked
//     worktree's .git is, and holds no commondir or gitdir file;
//   - dir/.git/objects is a directory, not a symbolic link;
//   - no objects/info/alternates file is reached at that path, through any
//     link on the way to it, so no other object store is borrowed;
//   - git, as stored and isolated, puts the common directory, the object
//     store and the shallow file at dir/.git, dir/.git/objects and
//     dir/.git/shallow;
//   - dir/.git/shallow, read as a regular file of at most 4096 bytes, names
//     exactly frozen;
//   - every ref is a branch under refs/heads/<lanes>, the branches its
//     trial's lanes cut, and each names a commit descended from frozen;
//   - where fresh is set (the clone holds no trial yet, so no lane's
//     worktree has written to its object store), every object the clone
//     holds is reached from frozen or one of those branches' tips, read as
//     stored, so no history fetched and then cut loose is left in it.
//
// These checks judge what the clone is, not where it came from: they are the
// bar until a trial has a front door, and then the trial is owed a token from
// the step that made and scanned the clone (admitClone). A refusal names which
// check failed and nothing of any object's content.
func cloneHolds(dir, frozen, lanes string, fresh bool) error {
	gitDir := filepath.Join(dir, ".git")
	if fi, err := os.Lstat(gitDir); err != nil || !fi.IsDir() {
		return fmt.Errorf("%w: its .git is not a repository's own directory", ErrNotACopyClone)
	}
	for _, name := range []string{"commondir", "gitdir"} {
		if _, err := os.Lstat(filepath.Join(gitDir, name)); !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%w: its .git names another repository's directory", ErrNotACopyClone)
		}
	}
	objects := filepath.Join(gitDir, "objects")
	if fi, err := os.Lstat(objects); err != nil || !fi.IsDir() {
		return fmt.Errorf("%w: its object store is not a directory of its own", ErrNotACopyClone)
	}
	if _, err := os.Lstat(filepath.Join(objects, "info", "alternates")); !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: it borrows objects from another repository", ErrNotACopyClone)
	}
	if !gitutil.IsFullSHA(frozen) {
		return fmt.Errorf("%w: no frozen commit is named for it", ErrNotACopyClone)
	}
	if shallow, err := fsutil.ReadGuarded(filepath.Join(gitDir, "shallow"), 4096); err != nil || strings.TrimSpace(string(shallow)) != frozen {
		return fmt.Errorf("%w: it is not shallow at exactly its frozen commit", ErrNotACopyClone)
	}
	paths, err := gitAsStored("-C", dir, "rev-parse", "--path-format=absolute", "--git-common-dir", "--git-path", "objects", "--git-path", "shallow")
	if err != nil {
		return fmt.Errorf("%w: where git keeps its repository could not be read", ErrNotACopyClone)
	}
	got := strings.Split(strings.TrimSpace(string(paths)), "\n")
	want := []string{gitDir, objects, filepath.Join(gitDir, "shallow")}
	if len(got) != len(want) {
		return fmt.Errorf("%w: where git keeps its repository could not be read", ErrNotACopyClone)
	}
	for i := range want {
		if !samePath(got[i], want[i]) {
			return fmt.Errorf("%w: git keeps its repository outside its .git", ErrNotACopyClone)
		}
	}
	refs, err := gitAsStored("-C", dir, "for-each-ref", "--format=%(objectname) %(refname)")
	if err != nil {
		return fmt.Errorf("%w: its refs could not be read", ErrNotACopyClone)
	}
	tips := []string{frozen}
	for _, line := range strings.Split(strings.TrimSpace(string(refs)), "\n") {
		if line == "" {
			continue
		}
		oid, ref, _ := strings.Cut(line, " ")
		if lanes == "" || !strings.HasPrefix(ref, "refs/heads/"+lanes) || !gitutil.IsFullSHA(oid) {
			return fmt.Errorf("%w: it holds a ref no copy's clone holds", ErrNotACopyClone)
		}
		if _, err := gitAsStored("-C", dir, "merge-base", "--is-ancestor", frozen, oid); err != nil {
			return fmt.Errorf("%w: a lane's branch names a commit not descended from its frozen commit", ErrNotACopyClone)
		}
		tips = append(tips, oid)
	}
	if !fresh {
		return nil
	}
	reachable, err := gitAsStored(append(append([]string{"-C", dir, "rev-list", "--objects"}, tips...), "--")...)
	if err != nil {
		return fmt.Errorf("%w: what its frozen commit and its lanes' branches reach could not be read", ErrNotACopyClone)
	}
	reached := map[string]bool{}
	for _, line := range strings.Split(string(reachable), "\n") {
		if oid, _, _ := strings.Cut(line, " "); oid != "" {
			reached[oid] = true
		}
	}
	held, err := gitAsStored("-C", dir, "cat-file", "--batch-all-objects", "--batch-check=%(objectname)")
	if err != nil {
		return fmt.Errorf("%w: the objects it holds could not be listed", ErrNotACopyClone)
	}
	for _, oid := range strings.Fields(string(held)) {
		if !reached[oid] {
			return fmt.Errorf("%w: it holds objects that neither its frozen commit nor its lanes' branches reach", ErrNotACopyClone)
		}
	}
	return nil
}

// copyAlias is a copy's alias as the run's state records it: the one name its
// clone is made under, and so the one name the copy is shown of which copy it
// is (dcn-2611210903322839). It is minted at random when the copy starts and
// never derived from the copy's key, route, runner or model, so a copy echoing
// it tells its judges nothing.
type copyAlias struct {
	SchemaVersion int    `json:"schema_version"`
	Alias         string `json:"alias"`
}

// copyAliasSchema is the alias record's schema version.
const copyAliasSchema = 1

// aliasRe is an alias: 128 random bits, under a word no task's or cell's id
// can be (an id holds no underscore).
var aliasRe = regexp.MustCompile(`^copy_[0-9a-f]{32}$`)

// aliasRel is copy key's first alias record in its run's directory, in the lab.
func aliasRel(run string, key TrialKey) string { return aliasRelAt(run, key, 0) }

// aliasRelAt is the alias record of copy key made again times again.
func aliasRelAt(run string, key TrialKey, again int) string {
	return run + "/aliases/" + key.Task + "/" + key.Cell + "/" + againName(key.Repeat, again) + ".json"
}

// makeCopyClone makes copy key's clone of frozen under the copy's alias. The
// alias is minted and recorded in the run's state before the clone is made,
// or read back where an earlier attempt recorded it, so a clone that was not
// made is made again under the alias its copy was given, and one that is there
// is refused. The run's record must be written first.
func makeCopyClone(labID, repoRoot, store, run, frozen string, key TrialKey) (string, error) {
	return makeCopyCloneAgain(labID, repoRoot, store, run, frozen, key, 0)
}

// makeCopyCloneAgain is makeCopyClone for the copy made again times again,
// under an alias of its own: the copy it replaces keeps its alias and its clone.
func makeCopyCloneAgain(labID, repoRoot, store, run, frozen string, key TrialKey, again int) (string, error) {
	if err := cloneArgs(repoRoot, run, frozen, key); err != nil {
		return "", err
	}
	proc, err := lab.OpenProcedure(repoRoot, labID)
	if err != nil {
		return "", err
	}
	defer proc.Close()
	if _, err := proc.ReadState(run + "/run.json"); err != nil {
		return "", fmt.Errorf("copy %s is not made: its run's record is not written: %w", key, err)
	}
	alias, err := readAliasAt(proc, run, key, again)
	if errors.Is(err, fs.ErrNotExist) {
		alias, err = mintAlias(proc, run, key, again)
	}
	if err != nil {
		return "", err
	}
	return makeClone(repoRoot, store, run, frozen, key, alias)
}

// mintAlias mints the alias of copy key made again times again and records it,
// once.
func mintAlias(proc *lab.Procedure, run string, key TrialKey, again int) (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("copy %s's alias could not be minted: %w", key, err)
	}
	alias := "copy_" + hex.EncodeToString(b[:])
	data, err := json.Marshal(copyAlias{SchemaVersion: copyAliasSchema, Alias: alias})
	if err != nil {
		return "", err
	}
	if err := proc.WriteState(aliasRelAt(run, key, again), append(data, '\n')); err != nil {
		return "", fmt.Errorf("copy %s's alias is not recorded: %w", key, err)
	}
	return alias, nil
}

// readAlias is the alias of the latest copy made for key, as its run's state
// records it; an error wrapping fs.ErrNotExist where none is recorded.
func readAlias(proc *lab.Procedure, run string, key TrialKey) (string, error) {
	again := 0
	if names, err := proc.ListState(run + "/aliases/" + key.Task + "/" + key.Cell); err == nil {
		again = latestAgain(names, ".json", key.Repeat)
	}
	return readAliasAt(proc, run, key, again)
}

// readAliasAt is the alias of copy key made again times again.
func readAliasAt(proc *lab.Procedure, run string, key TrialKey, again int) (string, error) {
	raw, err := proc.ReadState(aliasRelAt(run, key, again))
	if err != nil {
		return "", err
	}
	var a copyAlias
	if err := jsonstrict.Decode(raw, &a); err != nil || a.SchemaVersion != copyAliasSchema || !aliasRe.MatchString(a.Alias) {
		return "", fmt.Errorf("copy %s's alias record does not read as one", key)
	}
	return a.Alias, nil
}

// localTier is the checkout's local tier, which no clone holds.
const localTier = ".abcd/.work.local"

// makeClone makes copy key's clone of frozen, fetched from the repository at
// repoRoot, an absolute path, at cloneDir(store, run, alias), and returns its
// path; makeCopyClone mints and records the alias. The clone is a
// fresh repository holding the frozen commit alone, fetched one commit deep,
// so no commit before it, nor anything only such a commit holds, is in the
// clone: what a copy can read there is the frozen tree, which is what the
// launch bundle's scan reads (admitClone). It is checked out at the frozen
// commit on a detached HEAD: no branch, no remote, no tag, no other copy's
// refs, no hooks and no objects borrowed from the source. A store inside any working
// tree (the source's, one of its worktrees, any other repository's) is refused
// before anything is made, as is a key whose clone already exists, so a copy
// never starts from another attempt's leftovers. A frozen commit that tracks a
// local-tier file is refused and its clone removed. A failure past the clone's
// directory removes it.
func makeClone(repoRoot, store, run, frozen string, key TrialKey, alias string) (string, error) {
	if err := cloneArgs(repoRoot, run, frozen, key); err != nil {
		return "", err
	}
	if !aliasRe.MatchString(alias) {
		return "", fmt.Errorf("copy %s's alias %q is not one (copy_ and 32 hex digits)", key, clip(alias))
	}
	return makeCloneAt(repoRoot, store, cloneDir(store, run, alias), frozen, "copy "+key.String())
}

// cloneArgs refuses what no clone is made from: a run id, a key, a frozen
// commit or a source that is not one.
func cloneArgs(repoRoot, run, frozen string, key TrialKey) error {
	if !runIDRe.MatchString(run) {
		return fmt.Errorf("%q is not a run id", clip(run))
	}
	if err := key.validate(); err != nil {
		return err
	}
	if !gitutil.IsFullSHA(frozen) {
		return fmt.Errorf("%q is not a full commit id, so it is no frozen commit", clip(frozen))
	}
	if !filepath.IsAbs(repoRoot) {
		// The source is handed to git fetch by path: an absolute one can never
		// be read as an option.
		return fmt.Errorf("the clone's source %q is not an absolute path", clip(repoRoot))
	}
	return nil
}

// makeCloneAt is makeClone at dir, a directory under store, for the copy
// named what, its arguments already checked (cloneArgs).
func makeCloneAt(repoRoot, store, dir, frozen, what string) (string, error) {
	if !filepath.IsAbs(store) {
		return "", fmt.Errorf("the clone store %q is not an absolute path", clip(store))
	}
	// Asked of the directory the clone goes in: the clone itself, once made, is
	// a repository of its own, and one already there is refused below.
	if err := outsideWorkingTrees(filepath.Dir(dir)); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return "", fmt.Errorf("the clone store could not be made: %w", err)
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return "", fmt.Errorf("%s already has a clone; a copy is made once, from the frozen commit", what)
		}
		return "", fmt.Errorf("%s's clone could not be made: %w", what, err)
	}
	if err := fillClone(repoRoot, dir, frozen); err != nil {
		_ = os.RemoveAll(dir)
		return "", fmt.Errorf("%s's clone was not made: %w", what, err)
	}
	return dir, nil
}

// fillClone makes dir a repository at frozen, fetched from repoRoot.
func fillClone(repoRoot, dir, frozen string) error {
	steps := [][]string{
		// An empty template: no hooks, and nothing of the person's.
		{"init", "-q", "--template=", dir},
		// No reflog, now or later: an entry names the account and machine
		// that moved HEAD, which nothing a copy reads should carry.
		{"-C", dir, "config", "core.logAllRefUpdates", "false"},
		// One commit deep: the frozen commit and its tree, and none of its
		// ancestors.
		{"-C", dir, "fetch", "-q", "--depth=1", "--no-tags", "--no-recurse-submodules", "--no-write-fetch-head", repoRoot, frozen},
		{"-C", dir, "-c", "advice.detachedHead=false", "checkout", "-q", "--detach", frozen},
	}
	for _, args := range steps {
		if _, err := git(args...); err != nil {
			return err
		}
	}
	head, err := git("-C", dir, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if head != frozen {
		return fmt.Errorf("the clone is at %s, not the frozen commit %s", head, frozen)
	}
	if refs, err := git("-C", dir, "for-each-ref"); err != nil || refs != "" {
		return fmt.Errorf("the clone holds refs it should not: %q %v", clip(refs), err)
	}
	if _, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(localTier))); !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("the frozen commit tracks the local tier (%s), which no copy may hold", localTier)
	}
	return nil
}

// outsideWorkingTrees refuses a clone path inside any repository: a working
// tree (the source's, a linked worktree of it, any other's) or a git
// directory. It asks git at the path's nearest existing directory, read
// through its symbolic links, so a path through a link into a checkout is
// refused as the checkout's.
func outsideWorkingTrees(dir string) error {
	at := dir
	for {
		if fi, err := os.Stat(at); err == nil && fi.IsDir() {
			break
		}
		up := filepath.Dir(at)
		if up == at {
			return fmt.Errorf("no directory above %s exists", dir)
		}
		at = up
	}
	real, err := filepath.EvalSymlinks(at)
	if err != nil {
		return err
	}
	out, err := git("-C", real, "rev-parse", "--is-inside-work-tree", "--is-inside-git-dir")
	if err != nil {
		if notARepository(err) {
			// git names no repository here: the path is outside every one.
			return nil
		}
		// Any other answer (a repository git will not read, one it will not
		// answer for under this account) says nothing of whether the path is
		// inside a repository, so it is refused as though it were.
		return fmt.Errorf("%w: whether %s is inside a working tree or a repository could not be told, so no clone is made there: %w",
			errStoreUnanswered, dir, err)
	}
	if strings.Contains(out, "true") {
		// The checkout is named only for the refusal: its toplevel is asked
		// through the one shape-checked question, and an unshaped answer
		// names the directory itself.
		top, terr := gitutil.Toplevel(real)
		if terr != nil || top == "" {
			top = real
		}
		return fmt.Errorf("a copy's clone is never made inside a working tree or a repository, and %s is inside %s; "+
			"the clone store lives outside every checkout", dir, top)
	}
	return nil
}

// errStoreUnanswered is outsideWorkingTrees' refusal where git gave no answer
// on whether the path is inside a repository.
var errStoreUnanswered = errors.New("git gave no answer at the clone store")

// notARepository reports whether err is git's own answer that no repository
// holds the directory it was asked at: exit status 128, its standard error
// beginning "fatal: not a git repository", in the C locale the isolated
// environment pins. Those words anywhere else in what git said are not that
// answer.
func notARepository(err error) bool {
	var gf *gitFailure
	return errors.As(err, &gf) && gitutil.ExitCode(gf.err) == 128 && strings.HasPrefix(gf.stderr, "fatal: not a git repository")
}

// gitFailure is a git command that ran and failed: its message as the caller
// reads it, the exit error, and git's standard error as git wrote it, trimmed.
type gitFailure struct {
	msg    string
	err    error
	stderr string
}

func (e *gitFailure) Error() string { return e.msg }
func (e *gitFailure) Unwrap() error { return e.err }

// gitBound bounds one git command a clone is made with: a fetch of the frozen
// commit and its checkout scale with the tree, so the bound is there only so a
// git that waits never holds the run forever.
const gitBound = 30 * time.Minute

// git runs git isolated from the person's configuration and from any
// repository-selecting variable, returning its trimmed output.
func git(args ...string) (string, error) {
	out, err := gitRaw(args...)
	return strings.TrimSpace(string(out)), err
}

// gitRaw is git returning its output as git wrote it, for a NUL-separated
// listing whose names trimming would change.
func gitRaw(args ...string) ([]byte, error) { return gitRawWithin(gitBound, args...) }

// gitRawWithin is gitRaw bounded by limit: past it git's process group is
// killed, its output read to its end before the wait (procgroup.RunToEOF), and
// the call refused, naming the bound, never answered with what git wrote
// before it stopped.
func gitRawWithin(limit time.Duration, args ...string) ([]byte, error) {
	return gitRawCtx(context.Background(), limit, args...)
}

// gitRawCtx is gitRawWithin under parent too: git is killed when parent ends
// or past limit, whichever comes first, and the refusal names which.
func gitRawCtx(parent context.Context, limit time.Duration, args ...string) ([]byte, error) {
	return gitRawEnvCtx(parent, limit, gitutil.IsolatedEnv(), args...)
}

// samePath reports whether a and b name one file or directory, both read
// through their symbolic links; a path that cannot be read is no match.
func samePath(a, b string) bool {
	ra, err := filepath.EvalSymlinks(a)
	if err != nil {
		return false
	}
	rb, err := filepath.EvalSymlinks(b)
	return err == nil && ra == rb
}

// cloneCheckBound bounds each git command cloneHolds runs: listing a clone's
// objects and what reaches them scales with the frozen tree, so the bound is
// there only so a git that waits never holds the trial forever.
const cloneCheckBound = 10 * time.Minute

// gitAsStored is git within cloneCheckBound in the isolated environment, made
// to read objects as stored (gitutil.AsStoredEnv): no replace ref, graft file
// or commit-graph stands in for what the repository holds.
func gitAsStored(args ...string) ([]byte, error) {
	return gitRawEnvCtx(context.Background(), cloneCheckBound, gitutil.AsStoredEnv(gitutil.IsolatedEnv()), args...)
}

// gitRawEnvCtx is gitRawCtx with git's environment env.
func gitRawEnvCtx(parent context.Context, limit time.Duration, env []string, args ...string) ([]byte, error) {
	if args[0] == "-C" {
		// git starts in the folder the look resolved.
		dir, err := gitutil.RefuseHeldLane(args[1], args[2:])
		if err != nil {
			return nil, err
		}
		args = append([]string{"-C", dir}, args[2:]...)
	} else if _, err := gitutil.RefuseHeldLane("", args); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(parent, limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Env = env
	// git leads its own group and the bound kills the whole of it, so a
	// helper git started (a remote helper, a pager) ends with it.
	procgroup.Bound(cmd, time.Second)
	var stdout, stderr bytes.Buffer
	err := procgroup.RunToEOF(ctx, cmd, &stdout, &stderr)
	if parent.Err() != nil {
		return nil, fmt.Errorf("git %s was stopped at the deadline of the work it was part of", args[0])
	}
	if ctx.Err() != nil {
		return nil, fmt.Errorf("git %s did not finish within %s, so it was stopped", args[0], limit)
	}
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		f := &gitFailure{msg: fmt.Sprintf("git %s: %v", args[0], err), err: err, stderr: msg}
		if msg != "" {
			f.msg += ": " + clip(msg)
		}
		return nil, f
	}
	return stdout.Bytes(), nil
}
