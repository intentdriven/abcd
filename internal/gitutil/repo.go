package gitutil

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/procgroup"
)

// isolatedGit builds a git command under root with global and system config
// neutralised, so a developer's environment cannot change what abcd observes —
// and with the repo-local config knobs that can execute code on an
// otherwise read-only command forced off. The probe points git at arbitrary,
// possibly-hostile repositories, and a repo's own .git/config is fully trusted
// by git and cannot be disabled by env; ExecPins forces off the knobs that would
// start a program — a hook, an fsmonitor daemon, a signature verifier. These
// are the defence for read-only commands (log/tag/rev-list/rev-parse); a command
// that honours external-diff/textconv/pager config must not be added to the
// probe without further hardening.
//
// Every isolated command takes the look at the lane first (RefuseHeldLane) and
// starts in the folder it resolved, then passes lazyFetchGuard: a refusal is set as the
// command's Err, so Run, Output and Start return it and git never starts.
//
// ExecPins does not blank content filters, textconv and external diff
// programs, or merge drivers, so a command that can start one of them
// (LeavesContentProgramsOn) asks the check SetBeforeHookedGit set before it
// is run, as the hooked runners do; its refusal is set as the command's Err
// in the same way.
func isolatedGit(root string, args ...string) *exec.Cmd {
	root, held := RefuseHeldLane(root, args)
	cmd := exec.Command("git", isolatedArgs(root, args)...)
	cmd.Env = gitEnv()
	if held != nil {
		cmd.Err = held
		return cmd
	}
	guardObjectRead(context.Background(), cmd, root, args)
	if cmd.Err == nil {
		askIfContentRuns(cmd, root, args)
	}
	return cmd
}

// guardObjectRead applies lazyFetchGuard to an isolated command, setting a
// refusal as cmd.Err (which exec returns from Start before anything runs).
// ctx is the command's own: the guard's probes end at its deadline too, so a
// git that hangs cannot hold a caller on a deadline (iss-2610181802344551).
func guardObjectRead(ctx context.Context, cmd *exec.Cmd, root string, args []string) {
	if cmd.Err != nil {
		return
	}
	if err := lazyFetchGuard(ctx, root, args); err != nil {
		cmd.Err = err
	}
}

// contextWaitDelay is how long a context-bound git's Wait waits, once the
// context has ended, for git to exit after it was killed.
//
// exec also starts that timer when git exits on its own and times its own
// copy of git's output from it, so on a heavily loaded machine the copy of an
// answer git already gave could miss it, and Wait reported exec.ErrWaitDelay
// over a successful git (iss-2610100846469473, iss-2610272041031418). A
// context-bound git's output is therefore read by runBoundedCmd and the other
// context-bound runners through procgroup.RunToEOF, to EOF before Wait, which
// leaves exec nothing to copy or time: a process git started that keeps a
// pipe open holds the read until the context ends, and no later. It is set
// only for a context that can end: a caller with no deadline (Toplevel,
// RootCommit) has no deadline to protect.
const contextWaitDelay = 50 * time.Millisecond

// isolatedGitContext is isolatedGit bound to ctx: when ctx ends, git is KILLED,
// not abandoned. An abandoned git outlives its caller, and a caller on a
// deadline that runs often — the status verb, on every refresh — would leave
// one behind each time for as long as git hangs. It asks the check
// SetBeforeHookedGit set as isolatedGit does.
func isolatedGitContext(ctx context.Context, root string, args ...string) *exec.Cmd {
	return isolatedGitContextAsking(ctx, root, true, args)
}

// checkOwnRead is the key of the mark WithinCheck sets on a context.
type checkOwnRead struct{}

// WithinCheck is ctx marked as the context of a read the check
// SetBeforeHookedGit set makes itself (implement/loop's comparison of what
// a drive holds): an isolated runner bound to it does not ask that check,
// whatever its command line is, so a change to what LeavesContentProgramsOn
// reads, or a value in a read's command line, can never make the check ask
// itself. The hooked and networked runners the check reads through
// (NetAskContext, WorkingTreeCommitCommand built directly) ask nothing in
// any case.
func WithinCheck(ctx context.Context) context.Context {
	return context.WithValue(ctx, checkOwnRead{}, true)
}

// withinCheck reports whether ctx carries WithinCheck's mark.
func withinCheck(ctx context.Context) bool {
	on, _ := ctx.Value(checkOwnRead{}).(bool)
	return on
}

// isolatedGitContextAsking is isolatedGitContext, asking the check
// SetBeforeHookedGit set for what the command can start only when ask is
// set and ctx is not one of the check's own reads (WithinCheck): a
// networked runner (RunLimitedNetContext) has asked it already, for the
// command as a whole, and does not ask twice.
func isolatedGitContextAsking(ctx context.Context, root string, ask bool, args []string) *exec.Cmd {
	root, held := RefuseHeldLane(root, args)
	cmd := exec.CommandContext(ctx, "git", isolatedArgs(root, args)...)
	cmd.Env = gitEnv()
	if ctx.Done() != nil {
		cmd.WaitDelay = contextWaitDelay
	}
	if held != nil {
		cmd.Err = held
		return cmd
	}
	if ask && !withinCheck(ctx) {
		askIfContentRuns(cmd, root, args)
	}
	guardObjectRead(ctx, cmd, root, args)
	return cmd
}

// isolatedArgs is the isolated command line: the config knobs that can run
// code forced off (ExecPins), verbatim paths, then -C root and the caller's
// arguments.
func isolatedArgs(root string, args []string) []string {
	return append(append(ExecPins(),
		// Emit paths verbatim (UTF-8), not the default C-quoted, double-quoted
		// form for non-ASCII bytes: a caller that matches a git-reported path
		// against a filesystem-derived one (site date history) would never match
		// the quoted key and lose the record's dates.
		"-c", "core.quotePath=false",
		"-C", root,
	), args...)
}

// gitEnv builds the child environment for an isolated git command: the parent
// environment with every repo-selection and config-injection variable stripped,
// then the config-file neutralisers appended. Neutralising config *files* is not
// enough — an inherited GIT_DIR/GIT_WORK_TREE/GIT_INDEX_FILE takes precedence
// over `-C root` and silently redirects the query to a *different* repository,
// and GIT_CONFIG_COUNT/GIT_CONFIG_PARAMETERS re-inject config that
// GIT_CONFIG_GLOBAL/NOSYSTEM would otherwise suppress. Repo selection and config
// therefore come from the command line alone; see scrubGitVar for the exact set
// dropped (deliberate pass-throughs such as GIT_EXEC_PATH are kept).
func gitEnv() []string {
	base := os.Environ()
	env := make([]string, 0, len(base)+16)
	for _, kv := range base {
		if scrubGitVar(kv) {
			continue
		}
		env = append(env, kv)
	}
	// LC_ALL=C / LANG=C pin git's own chrome to the C locale, appended AFTER
	// os.Environ() so they win over any ambient locale. A translated git would
	// otherwise localise porcelain summaries — e.g. the "N files changed"
	// shortstat the graveyard's wholesale-rewrite signal parses — silently
	// killing the signal on a French/German host and breaking the cross-host
	// determinism of the produced manifest.
	// No detached background work: a git command abcd runs must not leave a
	// gc/maintenance process writing under .git after it returns. In production
	// that is a subprocess outliving a CLI verb inside a user's repository; in a
	// test it is the documented ".git/objects: directory not empty" cleanup race
	// (iss-252 for fixture repos, iss-2609020319494139 for every other isolated
	// call). The keys ride in the environment rather than as -c flags so a caller
	// that builds its own git command from IsolatedEnv — every test helper that
	// inits its own repository — inherits them too. The parent's own
	// GIT_CONFIG_COUNT injection was scrubbed above, so this is the only
	// environment config in effect.
	// GIT_NO_LAZY_FETCH=1: in a partial clone git answers a read of a MISSING
	// object by fetching it, and the fetch runs the transport the repository's
	// own config names (remote.<name>.uploadpack for a local URL,
	// core.sshCommand for ssh://), so an object read abcd made in a copied
	// checkout ran a program that checkout chose (iss-2610090821527948). A
	// missing object is an error instead; a present one still reads. It is
	// appended after the parent's environment, so it wins over an inherited
	// value. git honours it from 2.44; below that floor lazyFetchGuard refuses
	// an object read in a repository that declares a promisor remote.
	return append(env,
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_NO_LAZY_FETCH=1",
		"GIT_CONFIG_COUNT=4",
		"GIT_CONFIG_KEY_0=gc.auto", "GIT_CONFIG_VALUE_0=0",
		"GIT_CONFIG_KEY_1=gc.autodetach", "GIT_CONFIG_VALUE_1=false",
		"GIT_CONFIG_KEY_2=maintenance.auto", "GIT_CONFIG_VALUE_2=false",
		"GIT_CONFIG_KEY_3=core.fsmonitor", "GIT_CONFIG_VALUE_3=false",
		"LC_ALL=C",
		"LANG=C",
	)
}

// IsolatedEnv returns the child environment an isolated git command runs with:
// the parent environment scrubbed of every repo-selection and config-injection
// variable (GIT_DIR, GIT_WORK_TREE, GIT_CONFIG_*, …), plus the config-file
// neutralisers. A front door that must run a git command this package does not
// already wrap — a probe needing --stdin, say — uses this instead of
// os.Environ() so it inherits the same isolation as Run/RunLimited. Reaching for
// os.Environ() directly lets an inherited GIT_DIR/GIT_WORK_TREE silently
// redirect the command at a DIFFERENT repository, which for a secret-hygiene gate
// is a real vulnerability.
func IsolatedEnv() []string { return gitEnv() }

// ScrubbedEnv is IsolatedEnv without the global/system config-file neutralisers:
// the parent environment with every repo-selection and config-injection variable
// stripped (GIT_DIR, GIT_WORK_TREE, GIT_INDEX_FILE, GIT_CONFIG_COUNT/PARAMETERS/
// KEY_*/VALUE_*, …) but with ~/.gitconfig and the system config still in effect.
// It is for a git command that MUST honour the developer's real global config —
// the identity probe reads user.name/user.email to redact the caller's OWN
// identity, and those overwhelmingly live in global config, so suppressing it
// (as IsolatedEnv does) would blind the probe and silently stop redacting a real
// identity leak. Scrubbing still defeats the two attacks that matter here: an
// inherited GIT_DIR redirecting the probe at a different repository, and an
// injected GIT_CONFIG_* forging a fake identity that displaces the real one.
func ScrubbedEnv() []string {
	base := os.Environ()
	env := make([]string, 0, len(base))
	for _, kv := range base {
		if scrubGitVar(kv) {
			continue
		}
		env = append(env, kv)
	}
	return env
}

// WorkingTreeCommand builds a git command under root that writes or judges a
// working tree the way the person's own git does: it reads the person's global
// and system config (ScrubbedEnv), so the content filters, ignore files and
// line-ending settings a repository relies on there apply. A filter that a
// global `git lfs install` defines is the case that made it necessary: under
// the isolated environment a lane's `git worktree add` and a restart's `reset
// --hard` wrote Git LFS pointer text where the person's own git writes the
// files (iss-2610111729375108). The git commands that check files out into a
// working tree, stage it, clean it or commit from it use this; a read whose
// answer abcd parses stays isolated.
//
// Only which config files git reads changes. The program-starting knobs stay
// pinned off (ExecPins), automatic maintenance is off on the command line
// (gc.auto=0, maintenance.auto=false: ScrubbedEnv does not pin them as the
// isolated environment does, and a commit or merge would otherwise start `gc
// --auto`, which runs gc.recentObjectsHook, iss-2610091935334207),
// GIT_NO_LAZY_FETCH=1 keeps a partial clone from fetching a missing object
// through its promisor remote, and the command passes the lazy-fetch floor
// guard every isolated command passes.
//
// Its content filters run, so the check SetBeforeHookedGit set is asked
// first, before the command is built; an error from it is set as the
// command's Err, so Run, Output and Start return it and git never starts.
func WorkingTreeCommand(root string, args ...string) *exec.Cmd {
	return filteredCommand(context.Background(), root, args)
}

// filteredCommand is WorkingTreeCommand bound to ctx, after the check
// SetBeforeHookedGit set.
func filteredCommand(ctx context.Context, root string, args []string) *exec.Cmd {
	root, asked := askBeforeHooked(root, args)
	cmd := workingTreeCommand(ctx, root, ExecPins(), args)
	if asked != nil {
		cmd.Err = asked
	}
	return cmd
}

// WorkingTreeCommandContext is WorkingTreeCommand bound to ctx, for a caller on
// a deadline: git is killed when ctx ends (exec.CommandContext's default), so
// it is only for a command that writes nothing to the repository or the
// working tree (a status read with --no-optional-locks, an ls-files listing),
// whose interruption leaves nothing to repair. A command that removes or
// rewrites files, `git worktree remove` among them, runs unbound. It asks
// the check SetBeforeHookedGit set as WorkingTreeCommand does.
func WorkingTreeCommandContext(ctx context.Context, root string, args ...string) *exec.Cmd {
	return filteredCommand(ctx, root, args)
}

// WorkingTreeCommitCommand is WorkingTreeCommand for a git command that runs
// the repository's hooks on a working tree abcd makes for the work, so a
// lane's record commit, a merge into a lane, a lane's reset --hard and the
// `git worktree add` that checks the lane out all use it: the repository's
// hooks, its commit signing and its merge's signature check run as they do on
// the person's own commit, merge, reset and checkout, so it is
// WorkingTreeCommand without those three pins (ExecPins names them:
// core.hooksPath, commit.gpgsign, merge.verifySignatures). Each is
// the repository's own behaviour, and a program it names there runs on the
// person's own next commit with no abcd involved, so switching it off for
// abcd prevented nothing and changed how the repository works
// (iss-2610111729399920, principle abcd-fixes-what-it-adds). A content
// filter and a merge driver the repository configures run too, as they do
// under WorkingTreeCommand. Everything else is WorkingTreeCommand's.
//
// A program the repository's settings start can wait on a person (a GUI
// pinentry, a hook that prompts), so the command is bound to ctx, which the
// caller gives a deadline so an unattended run is never held by one nobody
// answers. It sets no Cancel or WaitDelay itself, and a ctx that expires
// without them SIGKILLs git (exec.CommandContext's default), which leaves its
// lock files (index.lock) and a half-written checkout behind. So the caller
// sets Cancel to send SIGTERM, on which git removes its locks, and WaitDelay
// to bound how long a program a hook left running may hold git's output
// pipes once git has exited (RunCommitCommandBounded does both, and stops git's
// descendants with it). After a Cancel that succeeded, Wait reports the
// context's error even when git then exited 0, so a caller that needs to know
// whether git's work was made checks ProcessState.
func WorkingTreeCommitCommand(ctx context.Context, root string, args ...string) *exec.Cmd {
	cmd := workingTreeCommand(ctx, root, commitPins(), args)
	cmd.Env = narrowHooked(cmd.Env)
	return cmd
}

// repositoryCommitKnobs are the ExecPins a commit abcd makes leaves to the
// repository (WorkingTreeCommitCommand).
var repositoryCommitKnobs = []string{"core.hooksPath", "commit.gpgsign", "merge.verifySignatures"}

// commitPins is ExecPins less every pin on a repositoryCommitKnobs key.
func commitPins() []string {
	pins := ExecPins()
	var out []string
	for i := 0; i+1 < len(pins); i += 2 {
		key, _, _ := strings.Cut(pins[i+1], "=")
		if !slices.Contains(repositoryCommitKnobs, key) {
			out = append(out, pins[i], pins[i+1])
		}
	}
	return out
}

// workingTreeCommand is WorkingTreeCommand and WorkingTreeCommitCommand,
// pinning pins, bound to ctx.
func workingTreeCommand(ctx context.Context, root string, pins, args []string) *exec.Cmd {
	root, held := RefuseHeldLane(root, args)
	full := append(append(pins,
		"-c", "core.quotePath=false",
		"-c", "gc.auto=0",
		"-c", "maintenance.auto=false",
		"-C", root), args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	cmd.Env = append(ScrubbedEnv(), "GIT_NO_LAZY_FETCH=1")
	if held != nil {
		cmd.Err = held
		return cmd
	}
	guardObjectRead(ctx, cmd, root, args)
	return cmd
}

// CommandLineConfig is the `git -c` configuration the parent environment
// carries — GIT_CONFIG_PARAMETERS and the GIT_CONFIG_COUNT/GIT_CONFIG_KEY_n/
// GIT_CONFIG_VALUE_n form, the entries ScrubbedEnv strips — as "KEY=value"
// entries, in environment order. git hands exactly these to a command it runs
// (a hook, an alias), so a reader that must see the configuration git itself
// is running with appends them to ScrubbedEnv for its own command; no other
// caller's scrub changes.
func CommandLineConfig() []string {
	var out []string
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		if key == "GIT_CONFIG_PARAMETERS" || key == "GIT_CONFIG_COUNT" ||
			strings.HasPrefix(key, "GIT_CONFIG_KEY_") || strings.HasPrefix(key, "GIT_CONFIG_VALUE_") {
			out = append(out, kv)
		}
	}
	return out
}

// scrubGitVar reports whether an "KEY=value" environment entry names a git
// repo-selection or config-injection variable that must not leak into an
// isolated command. It is deliberately a denylist: unrelated GIT_* pass-throughs
// (GIT_EXEC_PATH, GIT_SSH, …) and the config-file neutralisers gitEnv appends
// are kept intact.
func scrubGitVar(kv string) bool {
	key := kv
	if i := strings.IndexByte(kv, '='); i >= 0 {
		key = kv[:i]
	}
	switch key {
	case "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE",
		"GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES",
		"GIT_NAMESPACE", "GIT_COMMON_DIR",
		"GIT_CEILING_DIRECTORIES", "GIT_DISCOVERY_ACROSS_FILESYSTEM",
		"GIT_CONFIG", "GIT_CONFIG_COUNT", "GIT_CONFIG_PARAMETERS":
		return true
	}
	return strings.HasPrefix(key, "GIT_CONFIG_KEY_") ||
		strings.HasPrefix(key, "GIT_CONFIG_VALUE_")
}

// capWriter buffers at most a fixed number of bytes, discarding the rest, and
// never errors — so a git process writing far more than the cap is not blocked
// (no SIGPIPE) yet cannot grow abcd's memory past the cap. It RECORDS having
// discarded anything, so a caller that cannot use a partial answer can tell the
// difference; a caller that can (the lifeboat probe) ignores the flag.
type capWriter struct {
	buf       []byte
	remaining int
	// overflowed is true once any byte has been dropped.
	overflowed bool
}

func (w *capWriter) Write(p []byte) (int, error) {
	n := len(p)
	if n > w.remaining {
		n = w.remaining
		w.overflowed = true
	}
	if n > 0 {
		w.buf = append(w.buf, p[:n]...)
		w.remaining -= n
	}
	return len(p), nil
}

// InRepo reports whether root is inside a git working tree. A convention rule
// uses it to tell "git says this path is not ignored" apart from "git cannot
// answer" (git absent, or not a repo) — the latter is "cannot tell", never
// "compliant".
func InRepo(root string) bool {
	out, err := isolatedGit(root, "rev-parse", "--is-inside-work-tree").Output()
	return err == nil && strings.TrimSpace(string(out)) == "true"
}

// IsAncestor reports whether ancestor is an ancestor of (or equal to) descendant
// under root, via `git merge-base --is-ancestor`. git encodes the answer in the
// exit status — 0 is "yes", 1 is "no", and anything else (128 for a bad object, a
// missing repository) is a real failure — so a bare Run cannot be used: it folds
// the informative 1 into a generic error. A caller deriving a release's content
// commit from the receipts directory needs the three outcomes kept apart: "yes"
// selects a candidate, "no" skips it, and only a genuine git failure is fatal.
// Either name empty or starting with a dash, which git would read as an
// option, is refused before git runs (RefIsSafe): callers pass names read
// from stored state as well as from git.
func IsAncestor(root, ancestor, descendant string) (bool, error) {
	return isAncestor(root, false, ancestor, descendant)
}

// isAncestor is IsAncestor (stored false) and IsAncestorAsStored (true).
func isAncestor(root string, stored bool, ancestor, descendant string) (bool, error) {
	for _, ref := range []string{ancestor, descendant} {
		if !RefIsSafe(ref) {
			return false, fmt.Errorf("refusing ref %q: an empty or option-shaped ref would reach git as a flag", ref)
		}
	}
	cmd := isolatedGit(root, "merge-base", "--is-ancestor", ancestor, descendant)
	if stored {
		asStored(cmd)
	}
	e := &capWriter{remaining: 4096}
	cmd.Stderr = e
	err := cmd.Run()
	if err == nil {
		return true, nil
	}
	if ExitCode(err) == 1 {
		return false, nil
	}
	return false, fmt.Errorf("%w (stderr: %q)", err, strings.TrimSpace(string(e.buf)))
}

// ErrNoRootAnswer is a root-commit lookup that got no answer from git for a
// directory that is a repository by its shape: git did not start, was killed,
// exited in a way that names neither a root commit nor an empty history, or
// refused the repository. It is never "this repository has no root commit",
// which is ("", nil) (iss-2610051434156079).
var ErrNoRootAnswer = errors.New("git gave no root commit for a repository")

// RootCommit returns the repository's canonical (first) root-commit SHA. A
// repository can have several root commits (an octopus of unrelated
// histories); the first `rev-list` reports is the canonical one, the same
// choice the history registry and the lifeboat probe make.
//
// It returns ("", nil) only for the definite answers: root names no
// directory; git exited 128 and nothing at or above root, as written or with
// its symlinks resolved, carries a .git entry; or the repository has no
// commits yet. Every other failure is an error a
// caller must handle: ErrNoRootAnswer for a git that did not answer for a
// repository-shaped directory, and under RootCommitContext the context's own
// error for a git that had not answered when it ended. A failed git call is never read as an answer, since a
// caller keying a store on the identity would otherwise take a real
// repository for none (iss-2610051434156079).
//
// The output is bounded (one object name, so the cap is generous) rather than
// buffered whole: a hostile repository must not be able to make an identity
// probe allocate. It has no deadline, so it waits for git's answer however
// loaded the machine is (contextWaitDelay): a slow git is never read as a
// repository with no root commit (iss-2610100846469473).
func RootCommit(root string) (string, error) {
	return RootCommitContext(context.Background(), root)
}

// RootCommitContext is RootCommit bound to ctx: the same answers, and a
// context that ends before git answers is returned as that context's error,
// with git killed.
func RootCommitContext(ctx context.Context, root string) (string, error) {
	return rootCommitContext(ctx, root, false)
}

// rootCommitContext is RootCommitContext (stored false) and
// RootCommitAsStoredContext (true): the same read and the same answers, the
// one difference being that stored reads history as stored (asStored).
func rootCommitContext(ctx context.Context, root string, stored bool) (string, error) {
	if _, err := os.Stat(root); errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	// git is always asked first: a directory reached through a symlink, or a
	// bare repository, carries no .git entry on the path as written, and only
	// git can say it is a repository. The shape is consulted after a failure,
	// to tell "not a repository" from "a repository git did not answer for".
	cmd := isolatedGitContext(ctx, root, "rev-list", "-n", "1", "--max-parents=0", "HEAD")
	if stored {
		cmd = asStored(cmd)
	}
	out, _, err := runBoundedCmd(ctx, cmd, 4096)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", ctxErr
	}
	if err != nil {
		if notARepository(root, err) || emptyHistory(ctx, root, err) {
			return "", nil
		}
		// The cause stays in the chain (%w), so a caller can still tell
		// a deliberate refusal, such as ErrLazyFetchFloor, from git failing.
		return "", fmt.Errorf("%w: %s: %w", ErrNoRootAnswer, root, err)
	}
	fields := strings.Fields(string(out))
	if len(fields) == 0 {
		return "", nil
	}
	return fields[0], nil
}

// notARepository reports whether a failed root-commit lookup failed because
// root is in no repository: git said so itself, or neither the path as
// written nor its resolved form has a .git entry at or above it. git exits
// 128 for that and for a repository it will not answer for alike, so its
// message and the shape decide.
func notARepository(root string, lookupErr error) bool {
	if ExitCode(lookupErr) == 128 &&
		strings.Contains(lookupErr.Error(), `(stderr: "fatal: not a git repository`) {
		// git's own answer, in the C locale gitEnv pins: a .git entry that
		// holds no repository (an empty folder, a stale gitfile) is still not
		// one. The match is anchored on runBoundedCmd's stderr quote, which
		// escapes every quote a path could carry, so a path naming the words
		// cannot pass for it; a refusal ("detected dubious ownership") is not
		// this answer and stays an error.
		return true
	}
	// Whatever git did (exited, never started, was absent from PATH), a
	// directory with no .git entry at or above it, as written or resolved, is
	// in no repository. Only a repository-shaped directory makes a failure an
	// unanswered repository.
	if RepoShaped(root) {
		return false
	}
	if real, err := filepath.EvalSymlinks(root); err == nil && RepoShaped(real) {
		return false
	}
	return true
}

// emptyHistory reports whether a failed root-commit lookup failed because the
// repository has no commits yet. git exits 128 for that and for every other
// fatal error alike, so it is asked directly: `rev-parse --verify -q HEAD`
// exits 1, quietly, for an unborn HEAD in a repository git answers for. Any
// other outcome, including git not running at all, is not an empty history.
func emptyHistory(ctx context.Context, root string, lookupErr error) bool {
	if ExitCode(lookupErr) != 128 {
		return false
	}
	_, err := RunLimitedContext(ctx, root, 4096, "rev-parse", "--verify", "-q", "HEAD")
	return ExitCode(err) == 1
}

// fullSHARe is a full object name: forty hex digits under SHA-1, sixty-four
// under SHA-256, lower case as git prints them.
var fullSHARe = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

// IsFullSHA reports whether s is a full object name as RootCommit returns one.
// The machine-scoped stores key a directory on the root commit, so the check is
// what keeps a value that arrived any other way from becoming a path segment.
func IsFullSHA(s string) bool { return fullSHARe.MatchString(s) }

// RepoShaped reports whether root sits anywhere inside a tree carrying a .git
// entry — a directory, or the file a worktree or submodule leaves. It is
// deliberately cruder than InRepo: its job is to tell "not a repository" apart
// from "a repository git would not answer for" (git absent from PATH, a corrupt
// .git, an ownership refusal under the isolated env). Only the first is safe to
// treat as "nothing is tracked here"; the others can commit, and nothing can
// say what git would answer.
//
// It walks to the filesystem root, because git does: checking root alone
// answers "not a repository" for every SUBDIRECTORY of one.
func RepoShaped(root string) bool { return RepoShapedRoot(root) != "" }

// RepoShapedRoot is RepoShaped's walk with its answer kept: the nearest
// directory at or above root carrying a .git entry, or "" when there is none.
// It is the toplevel a caller can still bound work at when git itself will not
// name one — the ownership refusal under the isolated env, git absent from
// PATH, a corrupt .git — where the alternative is treating a real working tree
// as an unbounded directory.
//
// It is a MARKER, not git's answer: it does not read .git, so it cannot tell a
// valid repository from a directory that merely holds the name, and for a
// submodule or linked worktree it reports the tree the .git file sits in
// (which is the working-tree root a config walk wants). A caller that needs
// git's own answer must ask git.
func RepoShapedRoot(root string) string {
	dir := root
	for {
		if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// ErrNoCheckoutRoot is CheckoutRoot's refusal: there is no checkout whose
// record store the caller's working directory belongs to, so there is no store
// to address. A surface maps it to an exit code and its own wording; this
// package never prints.
var ErrNoCheckoutRoot = errors.New("no checkout root")

// CheckoutRoot answers the question every front door onto a repository-scoped
// record store has to ask before it builds a request: which checkout's store
// does a caller standing in cwd address?
//
// It is the ONE resolution for that question, and it exists because two front
// doors skipped asking it and reached the same failure independently. The
// capture verbs handed their working directory to the ledger core as an explicit
// repo root, so a verb run from a subdirectory addressed a ledger that was not
// there: a read reported open 0 against a populated checkout, and a write minted
// a second ledger under the subdirectory and reported success with a
// repo-relative path that looked ordinary (iss-2609090951291524). `decide` did
// the same to the decision store, and one directory further out: run outside
// every repository it exited 0 and laid a full ADR store in whatever plain
// directory the caller stood in (iss-2609091707224329). The resolution is
// store-agnostic, so it lives here rather than in either store's package, and
// `store` — a noun phrase naming what is being addressed, "the issue ledger",
// "the decision store" — is the ONLY thing that varies between callers.
//
// Three outcomes, and only the first is a root:
//
//   - git names a toplevel: that is the answer, whoever owns the checkout.
//   - git will not answer for a repo-SHAPED tree (git absent from PATH, a
//     corrupt .git, an ownership refusal under the isolated env, or an answer
//     Toplevel refuses for its shape, which a core.worktree setting naming a
//     tree that does not contain cwd, or an ancestor of the checkout that does
//     not hold its .git (iss-2610090821543020), produces): REFUSED,
//     naming that git could not answer. RepoShapedRoot is read here as a
//     CLASSIFIER and never as a root: it is a marker walk, which accepts any
//     directory merely carrying the name and has neither the shape check nor
//     the ownership gate the rules-root resolver grew (iss-2609090947359464),
//     so returning its answer is the one change that would make that walk live.
//     A store addressed by a guess is the defect this function closes, one
//     directory further out.
//   - nothing repo-shaped anywhere above: REFUSED. Laying a store in whatever
//     directory the caller stood in is not a lenient fallback — the records
//     would sit outside any checkout, committed by nothing and read by nothing,
//     which is the same lost trail this resolution exists to prevent. Every
//     store this resolves for is per-repository by definition.
func CheckoutRoot(cwd, store string) (string, error) {
	return CheckoutRootContext(context.Background(), cwd, store)
}

// CheckoutRootContext is CheckoutRoot bound to ctx, for a hook on a deadline:
// the same answers, with git killed when ctx ends. A lookup ctx ended answers
// ctx's own error, so a caller can tell a spent deadline from a refusal.
func CheckoutRootContext(ctx context.Context, cwd, store string) (string, error) {
	top, err := ToplevelContext(ctx, cwd)
	if err == nil {
		return top, nil
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if laneRefused(err) {
		return "", fmt.Errorf("%w: %s cannot be addressed from here: %w", ErrNoCheckoutRoot, store, laneCause(err))
	}
	// Neither message carries the working directory: an error envelope never
	// leaks an absolute local path (iss-76), and the caller already knows where
	// they are standing.
	if RepoShapedRoot(cwd) != "" {
		return "", fmt.Errorf("%w: git could not name the repository root for the working directory (git absent from PATH, the repository unreadable, its ownership refused, or a core.worktree setting naming a working tree other than this checkout), and %s is never guessed at",
			ErrNoCheckoutRoot, store)
	}
	return "", fmt.Errorf("%w: the working directory is not inside a git repository, and %s is per-repository: run this from a checkout",
		ErrNoCheckoutRoot, store)
}

// TrackedFiles returns the repo-relative paths git tracks under root, NUL-safe
// so a filename with a newline cannot desync the list. Outside anything
// repo-shaped it returns no files and no error — a scan over committed files
// then degrades to "nothing to scan" rather than failing. In a repo-shaped tree
// git cannot answer for, and inside a repo on any other ls-files failure (a
// corrupt index, say), it returns an error, so a caller cannot mistake "could
// not read the repository" for "nothing tracked" and report a scanning rule
// compliant after reading zero files.
func TrackedFiles(root string) ([]string, error) {
	return TrackedFilesContext(context.Background(), root)
}

// TrackedFilesContext is TrackedFiles with both of its git calls bound to
// ctx; a context that ends first is git not answering, an error.
func TrackedFilesContext(ctx context.Context, root string) ([]string, error) {
	return trackedFiles(ctx, root)
}

// TrackedInTreeContext is TrackedFilesContext for the working tree whose top
// is top, judged as that tree whatever core.worktree names: git is told the
// tree in its own environment, which changes nothing in the repository, so a
// core.worktree set elsewhere neither hides what the index tracks nor reads
// as a tree git cannot answer for.
//
// Every state read lands here, so a listing git gives is taken as it stands and
// starts one git: told the tree by an absolute path and standing in it, git is
// inside its working tree whenever it finds a repository at all, so asking first
// could not change the answer. A relative top is not that case (git reads it
// from inside the tree), and plain TrackedFilesContext is not either: with no
// tree named, `ls-files` lists the index of a checkout with core.bare set, where
// the question answers false. Only a failed listing costs more: it asks again in
// full, so what a failure means (not a repository, a repository git refused, an
// index it cannot read) stays decided in one place.
//
// A listing git gave is kept under the index's bytes and the repository's key
// (trackedkept.go), so a read of a tree whose index has not changed since
// starts no git; a ctx already ended is refused as before, kept listing or
// not.
func TrackedInTreeContext(ctx context.Context, top string) ([]string, error) {
	env := "GIT_WORK_TREE=" + top
	if filepath.IsAbs(top) && ctx.Err() == nil {
		files, err := answerKept(trackedListings, func() (trackedKey, bool) { return trackedKeyOf(top) }, func() ([]string, error) {
			out, err := trackedOutput(ctx, top, []string{env}, "ls-files", "-z")
			if err != nil {
				return nil, err
			}
			return splitNUL(out), nil
		})
		if err == nil {
			return slices.Clone(files), nil
		}
	}
	return trackedFiles(ctx, top, env)
}

// trackedOutput runs one isolated git under root, env appended to its own, and
// returns what it wrote to stdout.
func trackedOutput(ctx context.Context, root string, env []string, args ...string) ([]byte, error) {
	cmd := isolatedGitContext(ctx, root, args...)
	cmd.Env = append(cmd.Env, env...)
	var out bytes.Buffer
	err := procgroup.RunToEOF(ctx, cmd, &out, nil)
	return out.Bytes(), err
}

// trackedFiles is TrackedFilesContext with env appended to each git's own.
func trackedFiles(ctx context.Context, root string, env ...string) ([]string, error) {
	in, err := trackedOutput(ctx, root, env, "rev-parse", "--is-inside-work-tree")
	if laneRefused(err) {
		return nil, fmt.Errorf("tracked files cannot be listed: %w", laneCause(err))
	}
	if err != nil || strings.TrimSpace(string(in)) != "true" {
		if RepoShaped(root) {
			// Repo-shaped, but git could not answer: absent from PATH, an
			// unreadable or corrupt repository, or an ownership refusal under
			// the isolated env. Content here CAN be committed, so "nothing
			// tracked" would be a false clean.
			return nil, errors.New("git could not read the repository here (absent, unreadable, or refused), so tracked files cannot be listed")
		}
		// Not a repository → nothing tracked, not an error.
		return nil, nil
	}
	out, err := trackedOutput(ctx, root, env, "ls-files", "-z")
	if err != nil {
		return nil, err
	}
	return splitNUL(out), nil
}

// splitNUL is the paths of a `ls-files -z` listing.
func splitNUL(out []byte) []string {
	parts := strings.Split(string(out), "\x00")
	files := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			files = append(files, p)
		}
	}
	return files
}

// Run executes a read-only git command under root with the developer's global
// and system config neutralised, returning trimmed stdout. It is the shared
// primitive for tooling that reads git history (the lifeboat probe's Tier-0
// adapters); centralising it keeps every caller on the same isolated
// environment rather than re-deriving the exec plumbing. An error (git absent,
// not a repo, a failing subcommand) is returned verbatim so the caller can
// decide whether "git cannot answer" degrades to empty or is fatal.
func Run(root string, args ...string) (string, error) {
	out, err := isolatedGit(root, args...).Output()
	if err != nil {
		return "", withStderr(err)
	}
	return strings.TrimSpace(string(out)), nil
}

// withStderr surfaces a failed git command's own (bounded) stderr in the
// returned error. A bare "exit status 128" hides git's reason ("bad object",
// "not a git repository", an object-store race) and makes a probe failure over
// an archived or hostile repo undiagnosable; the reason is the diagnosis.
func withStderr(err error) error {
	var ee *exec.ExitError
	if errors.As(err, &ee) && len(ee.Stderr) > 0 {
		msg := ee.Stderr
		if len(msg) > 4096 {
			msg = msg[:4096]
		}
		return fmt.Errorf("%w (stderr: %q)", err, strings.TrimSpace(string(msg)))
	}
	return err
}

// RunLimited is Run with a hard cap on how much stdout is buffered. A hostile or
// archived repository can make a read-only command (a full `git log`) emit
// arbitrarily much output; the unbounded `Output()` would buffer all of it. The
// probe uses this so a giant history cannot exhaust memory — output past
// maxBytes is discarded (the last retained line may be truncated, which degrades
// a single probe rather than crashing it). On failure the error carries git's
// bounded stderr — the reason, not just the exit status.
func RunLimited(root string, maxBytes int, args ...string) (string, error) {
	out, _, err := runBounded(root, maxBytes, args...)
	return out, err
}

// ErrGitTimedOut is a lookup's answer for a git that did not answer in time,
// for a caller that bounds a lookup with a clock of its own and reports the
// bound's end as git not answering (the prompt router's root-commit lookup),
// so it can be told from "git said no" with errors.Is. A context-bound runner
// here answers its context's own error instead.
var ErrGitTimedOut = errors.New("git did not answer in time")

// RunLimitedContext is RunLimited bound to ctx: when ctx ends before git
// answers, git is killed (isolatedGitContext) and the error wraps ctx's own,
// so errors.Is(err, context.DeadlineExceeded) tells a caller that git did not
// answer in time rather than that it said no. It is the one primitive every
// deadline-bound git question goes through. git's output is read to EOF
// before Wait (contextWaitDelay), so a git that answered is read whole however
// late its output closes, until ctx ends.
func RunLimitedContext(ctx context.Context, root string, maxBytes int, args ...string) (string, error) {
	return runLimitedContext(ctx, root, maxBytes, false, args)
}

// RunLimitedNetContext is RunLimitedContext for an isolated git command that
// reaches a remote (the implement loop's outage probe, an ls-remote): the
// same command and bounds, its environment built by netEnv, as every
// networked git command's is.
func RunLimitedNetContext(ctx context.Context, root string, maxBytes int, args ...string) (string, error) {
	return runLimitedContext(ctx, root, maxBytes, true, args)
}

// runLimitedContext is RunLimitedContext (network false) and
// RunLimitedNetContext (true).
func runLimitedContext(ctx context.Context, root string, maxBytes int, network bool, args []string) (string, error) {
	out, _, err := runLimitedOverflow(ctx, root, maxBytes, network, args)
	return out, err
}

// runLimitedOverflow is runLimitedContext that also says whether the answer ran
// past maxBytes, for a caller that must not read part of one as the whole.
//
// A networked one asks the check SetBeforeHookedGit set first, before the
// command is built, and only then: what it can start is asked with it.
func runLimitedOverflow(ctx context.Context, root string, maxBytes int, network bool, args []string) (string, bool, error) {
	if err := ctx.Err(); err != nil {
		return "", false, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	if network {
		var err error
		if root, err = askBeforeHooked(root, args); err != nil {
			return "", false, err
		}
	}
	run := args
	if network {
		run = append(fetchRecursionOff(args), args...)
	}
	cmd := isolatedGitContextAsking(ctx, root, !network, run)
	if network {
		cmd.Env = netEnv(cmd.Env)
	}
	out, overflowed, err := runBoundedCmd(ctx, cmd, maxBytes)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", overflowed, fmt.Errorf("git %s: %w", strings.Join(args, " "), ctxErr)
	}
	if err != nil {
		return "", overflowed, err
	}
	return strings.TrimRight(string(out), " \t\r\n"), overflowed, nil
}

// RunCapped is RunLimited for callers whose answer is only correct if it is
// COMPLETE. It returns an error rather than a truncated string when git's output
// exceeds maxBytes.
//
// The distinction is the whole reason both exist. A truncated `git log` is not a
// shorter history; it is a wrong one, and a caller that cannot tell the two
// apart will publish the wrong one with no sign that anything was dropped.
// RunLimited's callers (the lifeboat probe over an archived repository) would
// genuinely rather have a partial answer than none, and keep that behaviour.
func RunCapped(root string, maxBytes int, args ...string) (string, error) {
	out, overflowed, err := runBounded(root, maxBytes, args...)
	if err != nil {
		return "", err
	}
	if overflowed {
		return "", fmt.Errorf("git %s: output exceeded the %d-byte cap; the answer would be truncated, and a truncated history is a wrong one",
			strings.Join(args, " "), maxBytes)
	}
	return out, nil
}

// RunCappedExitOne is RunCappedBytes for a command whose exit status 1 is an
// answer rather than a failure: `merge-tree --write-tree` exits 1 when the
// merge conflicts, with the conflicted paths on stdout. It returns stdout
// verbatim and whether git exited 1; any other failure is an error carrying
// git's bounded stderr, and output past maxBytes is an error, never a
// truncated answer. git also exits 1 on some refusals (merge-tree's "not
// something we can merge"), so a caller checks the answer's shape.
func RunCappedExitOne(root string, maxBytes int, args ...string) ([]byte, bool, error) {
	return runCappedExitOneCmd(isolatedGit(root, args...), maxBytes, args)
}

// RunCappedExitOneContext is RunCappedExitOne bound to ctx, for a hook on a
// deadline: git is killed when ctx ends, its output is read to EOF before
// Wait, and a run ctx ended answers ctx's own error, never a partial answer.
func RunCappedExitOneContext(ctx context.Context, root string, maxBytes int, args ...string) ([]byte, bool, error) {
	return runCappedExitOneContextCmd(ctx, func() *exec.Cmd { return isolatedGitContext(ctx, root, args...) }, maxBytes, args)
}

// runCappedExitOneContextCmd is RunCappedExitOneContext's body for the command
// build makes, built only once ctx is known not to have ended.
func runCappedExitOneContextCmd(ctx context.Context, build func() *exec.Cmd, maxBytes int, args []string) ([]byte, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	w := &capWriter{remaining: maxBytes}
	e := &capWriter{remaining: 4096}
	err := procgroup.RunToEOF(ctx, build(), w, e)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, false, fmt.Errorf("git %s: %w", strings.Join(args, " "), ctxErr)
	}
	one := false
	if err != nil {
		if ExitCode(err) != 1 {
			return nil, false, fmt.Errorf("%w (stderr: %q)", err, strings.TrimSpace(string(e.buf)))
		}
		one = true
	}
	if w.overflowed {
		return nil, false, fmt.Errorf("git %s: output exceeded the %d-byte cap", strings.Join(args, " "), maxBytes)
	}
	return w.buf, one, nil
}

// RunCappedContext is RunCapped bound to ctx (RunLimitedContext's runner): an
// answer past maxBytes is an error, never a truncated string, and a run ctx
// ended answers ctx's own error.
func RunCappedContext(ctx context.Context, root string, maxBytes int, args ...string) (string, error) {
	out, overflowed, err := runLimitedOverflow(ctx, root, maxBytes, false, args)
	if err != nil {
		return "", err
	}
	if overflowed {
		return "", fmt.Errorf("git %s: output exceeded the %d-byte cap; the answer would be truncated, and a truncated history is a wrong one",
			strings.Join(args, " "), maxBytes)
	}
	return out, nil
}

// runCappedExitOneCmd is RunCappedExitOne's body, for an isolated command
// already built.
func runCappedExitOneCmd(cmd *exec.Cmd, maxBytes int, args []string) ([]byte, bool, error) {
	w := &capWriter{remaining: maxBytes}
	e := &capWriter{remaining: 4096}
	cmd.Stdout, cmd.Stderr = w, e
	one := false
	if err := cmd.Run(); err != nil {
		if ExitCode(err) != 1 {
			return nil, false, fmt.Errorf("%w (stderr: %q)", err, strings.TrimSpace(string(e.buf)))
		}
		one = true
	}
	if w.overflowed {
		return nil, false, fmt.Errorf("git %s: output exceeded the %d-byte cap", strings.Join(args, " "), maxBytes)
	}
	return w.buf, one, nil
}

// runBounded is the shared body: run git with stdout and stderr bounded, and
// report whether stdout was cut short.
func runBounded(root string, maxBytes int, args ...string) (string, bool, error) {
	out, overflowed, err := runBoundedBytes(root, maxBytes, args...)
	if err != nil {
		return "", overflowed, err
	}
	// Trim the trailing side only. Leading bytes are content: a NUL-separated
	// listing (-z) starts with its first entry, and a whole-buffer TrimSpace
	// silently stripped leading whitespace off that entry's filename — the -z
	// form exists precisely so such names survive. Every consumer parses
	// per-line, per-field, or per-NUL and tolerates a leading space; none may
	// lose one.
	return strings.TrimRight(string(out), " \t\r\n"), overflowed, nil
}

// runBoundedBytes is the untrimmed body runBounded and RunCappedBytes share:
// run git with stdout and stderr bounded, return stdout verbatim, and report
// whether it was cut short.
func runBoundedBytes(root string, maxBytes int, args ...string) ([]byte, bool, error) {
	return runBoundedCmd(context.Background(), isolatedGit(root, args...), maxBytes)
}

// runBoundedCmd runs an isolated git command, built under ctx (an unbounded
// one under context.Background), with stdout and stderr bounded and read to
// EOF before Wait (procgroup.RunToEOF): a git that answered is never reported
// as a wait that ran out.
func runBoundedCmd(ctx context.Context, cmd *exec.Cmd, maxBytes int) ([]byte, bool, error) {
	w := &capWriter{remaining: maxBytes}
	e := &capWriter{remaining: 4096}
	if err := procgroup.RunToEOF(ctx, cmd, w, e); err != nil {
		return nil, w.overflowed, fmt.Errorf("%w (stderr: %q)", err, strings.TrimSpace(string(e.buf)))
	}
	return w.buf, w.overflowed, nil
}

// ErrToplevelShape is Toplevel's refusal of an answer git would never give.
var ErrToplevelShape = errors.New("git's toplevel answer is not one absolute path containing the directory asked about and holding the git directory git found")

// Toplevel asks git for the working-tree root that contains dir, and holds the
// answer to the one shape git ever gives: a single absolute line naming a
// directory at or above dir. Anything else (relative, several lines, empty, a
// directory elsewhere) is refused with ErrToplevelShape rather than handed on
// as a root, because every caller bounds work at the answer: it is where a
// ledger, a rules file or a site is read and written. It is the one call every
// `rev-parse --show-toplevel` in the module goes through, so the rule is kept
// once (iss-2608292038186663).
//
// A git failure (not a repository, git absent, an ownership refusal under the
// isolated environment) is returned as git's own error; a caller that must
// tell "no repository" from "a repository git will not answer for" follows up
// with RepoShapedRoot. It has no deadline, so a slow git is waited for, never
// read as either (contextWaitDelay).
func Toplevel(dir string) (string, error) {
	return ToplevelContext(context.Background(), dir)
}

// toplevelCap bounds the toplevel answer. One path is a few hundred bytes at
// most; an answer that overflows the cap cannot be one path, and the shape
// check refuses whatever is left of it.
const toplevelCap = 64 << 10

// ToplevelContext is Toplevel bound to ctx, for a caller on a deadline (the
// status verb): the same question and the same shape check, with git killed
// when ctx ends and the context's own error returned (RunLimitedContext), so
// the caller can tell a slow git from "not a repository".
//
// Containment is not enough on its own: a repo-local core.worktree is resolved
// by git relative to the .git directory, so `core.worktree=../..` in a copied
// checkout names the checkout's PARENT, which contains dir and passed the shape
// check, widening every record store to the parent (iss-2610090821543020). So
// git is asked, in the same invocation, for the git directory it discovered,
// and the toplevel is accepted only when it holds that directory: its .git is
// the directory itself, or a gitfile naming it (a linked worktree, a
// submodule, a --separate-git-dir checkout). An ancestor that core.worktree
// alone selected holds no such entry and is refused with ErrToplevelShape.
func ToplevelContext(ctx context.Context, dir string) (string, error) {
	out, err := RunLimitedContext(ctx, dir, toplevelCap, "rev-parse", "--show-toplevel", "--absolute-git-dir")
	if err != nil {
		return "", err
	}
	top, gitDir, ok := strings.Cut(out, "\n")
	if !ok || !ToplevelShaped(dir, top) || !holdsGitDir(top, gitDir) {
		return "", ErrToplevelShape
	}
	return top, nil
}

// gitfileCap bounds the gitfile GitfileTarget reads: one "gitdir: <path>" line.
const gitfileCap = 4 << 10

// GitfileTarget is where the git file at dir/.git points: its first line's
// "gitdir: " path, joined to dir when relative, cleaned. It is read through
// fsutil.OpenRegular, so a symlinked, non-regular or absent .git, a first
// line that is no "gitdir: " line, or one running past gitfileCap bytes,
// answers false. It
// says where the file points and nothing of whether a repository is there: a
// worktree whose git file points nowhere is the case it exists to name, since
// git's own refusal names the path on some platforms and "(null)" on others.
func GitfileTarget(dir string) (string, bool) {
	f, _, err := fsutil.OpenRegular(filepath.Join(dir, ".git"))
	if err != nil {
		return "", false
	}
	defer f.Close()
	buf := make([]byte, gitfileCap)
	n, _ := io.ReadFull(f, buf)
	line, _, cut := strings.Cut(string(buf[:n]), "\n")
	if !cut && n == gitfileCap {
		return "", false // a first line past the cap would name a truncated path
	}
	target, ok := strings.CutPrefix(strings.TrimRight(line, "\r"), "gitdir: ")
	if !ok || target == "" {
		return "", false
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(dir, target)
	}
	return filepath.Clean(target), true
}

// holdsGitDir reports whether top's own .git entry is gitDir: the directory
// itself, a symlink to it, or a regular file whose "gitdir: " line names it (relative to top
// when the path is relative). Identity is compared by file, never by spelling,
// so a symlinked temp root or a case variant on a case-insensitive volume does
// not refuse a real checkout. A gitDir that is not one absolute line is no
// answer.
func holdsGitDir(top, gitDir string) bool {
	if gitDir == "" || !filepath.IsAbs(gitDir) || strings.ContainsAny(gitDir, "\n\r") {
		return false
	}
	want, err := os.Stat(gitDir)
	if err != nil || !want.IsDir() {
		return false
	}
	entry := filepath.Join(top, ".git")
	fi, err := os.Lstat(entry)
	if err != nil {
		return false
	}
	switch {
	case fi.IsDir():
		return os.SameFile(fi, want)
	case fi.Mode()&os.ModeSymlink != 0:
		// git follows a symlinked .git to the directory it names; the
		// toplevel holds that directory as it holds one a gitfile names.
		got, err := os.Stat(entry)
		return err == nil && got.IsDir() && os.SameFile(got, want)
	case fi.Mode().IsRegular():
		target, ok := GitfileTarget(top)
		if !ok {
			return false
		}
		got, err := os.Stat(target)
		return err == nil && os.SameFile(got, want)
	}
	return false
}

// RevParseAbsPath asks `git rev-parse --path-format=absolute <flag>` for one
// path (--git-dir, --git-common-dir, --show-toplevel) and refuses any answer
// that is not exactly one absolute line. --path-format arrived in git 2.31: an
// older rev-parse echoes the option it does not know to stdout and exits 0, so
// its answer is the flag's text and a path on two lines, which a caller that
// compared it would read as a path. Refusing it keeps a resolution on an old
// git failing closed where it compares, never on a string that only looks
// like an answer.
func RevParseAbsPath(dir, flag string) (string, error) {
	out, err := Run(dir, "rev-parse", "--path-format=absolute", flag)
	if err != nil {
		return "", err
	}
	return absPathAnswer(out, flag)
}

// RevParseAbsPathContext is RevParseAbsPath bound to ctx, for a hook on a
// deadline: the same question and the same refusal, with git killed when ctx
// ends and the context's own error returned (RunLimitedContext).
func RevParseAbsPathContext(ctx context.Context, dir, flag string) (string, error) {
	out, err := RunLimitedContext(ctx, dir, toplevelCap, "rev-parse", "--path-format=absolute", flag)
	if err != nil {
		return "", err
	}
	return absPathAnswer(out, flag)
}

// absPathAnswer is RevParseAbsPath's refusal of an answer that is not exactly
// one absolute line.
func absPathAnswer(out, flag string) (string, error) {
	if out == "" || strings.ContainsAny(out, "\r\n") || !filepath.IsAbs(out) {
		return "", fmt.Errorf("git rev-parse %s named no single absolute path (--path-format needs git 2.31 or later)", flag)
	}
	return out, nil
}

// ToplevelShaped reports whether top has the shape of git's toplevel answer
// for dir: one absolute line naming a directory that contains dir. It is
// Toplevel's check, for the callers that must run git themselves (a command
// that pins the git binary it runs, or asks for the path in another format).
func ToplevelShaped(dir, top string) bool {
	if top == "" || !filepath.IsAbs(top) || strings.ContainsAny(top, "\n\r") {
		return false
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	return fsutil.PathWithin(fsutil.RealExistingPath(abs), fsutil.RealExistingPath(top), fsutil.CaseFoldingFS())
}
