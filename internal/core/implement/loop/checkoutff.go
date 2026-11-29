package loop

// checkoutff.go is a drive's fast-forward of the person's own checkout to the
// tip origin reports for its default branch (spc-2611251808377435, step 4;
// itd-2611141610201875, decisions 3 and 6). It is the one write a drive makes
// outside its own worktrees, so it fails closed: judgeCheckoutFF reads, and
// declines on any case the spec's table names; actCheckoutFF runs one command,
// a fast-forward-only merge of the tip by its object name, and only for a
// judgement that found nothing in the way. A read that fails is an error and
// nothing is run. Every git command either may build is a row of
// ffCommands, and no command line is built anywhere else in this file.
//
// The tip is the caller's: what origin answered when the drive asked it
// (remoteHeadTip), never refs/remotes/origin/<default>, which any process of
// the account can move. The lanes in progress are the caller's too, read from
// the runs' state: a fast-forward is never made under one.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The range's bound: past ffMaxRangePaths paths, or past ffMaxListing bytes
// of git's listing of them (the same bound holds the listing of the
// checkout's own changes), the drive cannot judge the range and declines it
// as too-large. Git's own words in a refusal are cut to ffMaxWords bytes, and
// a declined result names at most ffMaxNamed paths.
const (
	ffMaxRangePaths = 20000
	ffMaxListing    = 4 << 20
	ffMaxWords      = 300
	ffMaxNamed      = 5
	ffSmallRead     = 64 << 10
	// ffBatchBytes bounds the paths one ls-files names on its command line,
	// well under every system's argument limit.
	ffBatchBytes = 64 << 10
)

// ffKind is why a fast-forward was declined: one word from a fixed list, since
// the view by login publishes it as one.
type ffKind string

const (
	ffOtherBranch    ffKind = "other-branch"
	ffDetached       ffKind = "detached"
	ffDiverged       ffKind = "diverged"
	ffInProgress     ffKind = "in-progress"
	ffStaged         ffKind = "staged"
	ffDirtyPath      ffKind = "dirty-path"
	ffInTheWay       ffKind = "in-the-way"
	ffHiddenChange   ffKind = "hidden-change"
	ffSubmodule      ffKind = "submodule"
	ffTooLarge       ffKind = "too-large"
	ffLaneInProgress ffKind = "lane-in-progress"
	ffGitRefused     ffKind = "git-refused"
	ffReplaced       ffKind = "replaced-objects"
	ffMergeOptions   ffKind = "merge-options"
)

// ffKinds is every kind a declined result can carry.
var ffKinds = []ffKind{
	ffOtherBranch, ffDetached, ffDiverged, ffInProgress, ffStaged, ffDirtyPath,
	ffInTheWay, ffHiddenChange, ffSubmodule, ffTooLarge, ffLaneInProgress, ffGitRefused, ffReplaced,
	ffMergeOptions,
}

// ffOutcome is which of the three results a fast-forward has.
type ffOutcome int

const (
	// ffNothing: level with the tip, ahead of it, or a tip the repository
	// does not hold yet. Nothing is said.
	ffNothing ffOutcome = iota
	// ffMoved: the checkout's branch moved from From to To.
	ffMoved
	// ffDeclined: nothing was run, or git exited with a refusal and the
	// checkout reads as it did before the merge. A merge that wrote part of
	// the range is never declined: it is an ffStoppedError.
	ffDeclined
)

// ffResult is a fast-forward's result. Commits is the count moved for
// ffMoved and the count behind for ffDeclined. Paths are repository-relative,
// as git names them (not masked: the caller masks what it shows), at most
// ffMaxNamed of them.
type ffResult struct {
	Outcome  ffOutcome
	From, To string
	Commits  int
	Kind     ffKind
	Sentence string
	Paths    []string
}

// ffJudgement is what judgeCheckoutFF found: a result to report as it is, or,
// with move set, the fast-forward actCheckoutFF may make.
type ffJudgement struct {
	result            ffResult
	move              bool
	root, branch, tip string
	head              string
	rng               ffRangeRead
	verify            bool
}

// ffCmd names one row of ffCommands.
type ffCmd int

const (
	ffHead ffCmd = iota
	ffSymref
	ffObject
	ffAncestor
	ffCount
	ffMarkers
	ffFilters
	ffStatus
	ffRange
	ffIndexed
	ffReplaceRefs
	ffGrafts
	ffMergeOpts
	ffMerge
)

// ffBranchSlot is the word of ffMerge's row that ffMergeArgv replaces with
// the default branch's mergeOptions key, emptied.
const ffBranchSlot = "branch.<default>.mergeOptions="

// ffCommands is every git command line this file runs, before the object
// names or paths a caller appends. A test reads it: no row may hold a word
// that resets, checks out, restores, stashes, cleans, rebases, pulls or
// writes a ref, and none may force.
var ffCommands = map[ffCmd][]string{
	ffHead:     {"rev-parse", "--verify", "HEAD^{commit}"},
	ffSymref:   {"symbolic-ref", "--quiet", "HEAD"},
	ffObject:   {"cat-file", "--batch-check"},
	ffAncestor: {"merge-base", "--is-ancestor"},
	ffCount:    {"rev-list", "--count"},
	// The order of the names is ffMarkerWhat's.
	ffMarkers: {"rev-parse", "--path-format=absolute",
		"--git-path", "MERGE_HEAD", "--git-path", "rebase-merge", "--git-path", "rebase-apply",
		"--git-path", "CHERRY_PICK_HEAD", "--git-path", "REVERT_HEAD", "--git-path", "sequencer",
		"--git-path", "BISECT_START", "--git-path", "BISECT_LOG", "--git-path", "index.lock"},
	ffFilters: {"config", "--null", "--name-only", "--get-regexp", `^filter\.`},
	ffStatus: {"--no-optional-locks", "status", "--ignore-submodules=dirty", "--porcelain=v1", "-z",
		"--untracked-files=no", "--no-renames"},
	ffRange:   {"diff-tree", "-r", "-z", "--raw", "--no-renames", "--no-relative", "--ignore-submodules=none"},
	ffIndexed: {"--literal-pathspecs", "ls-files", "-v", "-z", "--"},
	// The judge reads every object as stored and the merge does not, so a
	// replace ref or a graft file, which the merge would follow, declines.
	ffReplaceRefs: {"for-each-ref", "--count=1", "--format=%(refname)"},
	ffGrafts:      {"rev-parse", "--path-format=absolute", "--git-common-dir"},
	ffMergeOpts:   {"config", "--get-all"},
	// The two flags are on the command line because branch.<name>.mergeOptions
	// is read as arguments, which a -c setting does not outrank; the emptied
	// key takes the person's out all the same. Hooks are off, so neither a
	// post-merge nor a reference-transaction hook runs.
	ffMerge: {"-c", "core.hooksPath=" + os.DevNull, "-c", "merge.autoStash=false", "-c", "submodule.recurse=false",
		"-c", ffBranchSlot,
		"merge", "--ff-only", "--no-overwrite-ignore", "--no-autostash", "--no-stat"},
}

// ffMarkerWhat is what each path ffMarkers names stands for, in its order.
var ffMarkerWhat = []string{
	"a merge is in progress", "a rebase is in progress", "a rebase is in progress",
	"a cherry-pick is in progress", "a revert is in progress", "a cherry-pick or revert is in progress",
	"a bisect is in progress", "a bisect is in progress", ffLockWhat,
}

// ffArgv is row c of ffCommands followed by extra.
func ffArgv(c ffCmd, extra ...string) []string {
	row, ok := ffCommands[c]
	if !ok {
		panic(fmt.Sprintf("checkoutff: no git command %d", c))
	}
	return append(slices.Clone(row), extra...)
}

// ffMergeArgv is ffMerge's row for branch, merging tip, with
// --verify-signatures where verify is set: the one word of the person's
// emptied mergeOptions the merge keeps (ffVerifies).
func ffMergeArgv(branch, tip string, verify bool) []string {
	var argv []string
	if verify {
		argv = ffArgv(ffMerge, "--verify-signatures", tip)
	} else {
		argv = ffArgv(ffMerge, tip)
	}
	for i, w := range argv {
		if w == ffBranchSlot {
			argv[i] = "branch." + branch + ".mergeOptions="
		}
	}
	return argv
}

// ffStatusArgv is ffStatus's row with every content filter the repository
// names blanked and not required: a racily clean file is hashed as it stands,
// and no program the repository names starts.
func ffStatusArgv(filters []string) []string {
	var pre []string
	for _, name := range filters {
		pre = append(pre,
			"-c", "filter."+name+".clean=", "-c", "filter."+name+".smudge=",
			"-c", "filter."+name+".process=", "-c", "filter."+name+".required=false")
	}
	return append(pre, ffArgv(ffStatus)...)
}

// judgeCheckoutFF reads whether the checkout at root may be fast-forwarded to
// tip, origin's own answer for its default branch named branch. lanes names
// each lane in progress in any run of the checkout, a run's id or a short
// name for it; any one declines. It runs nothing that writes.
func judgeCheckoutFF(root, branch, tip string, lanes []string) (ffJudgement, error) {
	j := ffJudgement{root: root, branch: branch, tip: tip}
	if err := ffBranchName(branch); err != nil {
		return j, err
	}
	if !ffFullName(tip) {
		return j, fmt.Errorf("origin's tip %q is not a full object name", bounded(tip, 80))
	}
	head, err := gitutil.RunCappedAsStored(root, ffSmallRead, ffArgv(ffHead)...)
	if err != nil {
		return j, fmt.Errorf("reading the checkout's HEAD: %w", err)
	}
	if !ffFullName(head) || len(head) != len(tip) {
		return j, fmt.Errorf("origin's tip %s is not a full object name of this repository's format", tip)
	}
	j.head = head
	held, err := ffHoldsCommit(root, tip)
	if err != nil || !held {
		return j, err
	}
	if head == tip {
		return j, nil
	}
	if ahead, err := ffIsAncestor(root, tip, head); err != nil || ahead {
		return j, err
	}
	n, err := gitutil.RunCappedAsStored(root, ffSmallRead, ffArgv(ffCount, head+".."+tip, "--")...)
	if err != nil {
		return j, fmt.Errorf("counting the commits the checkout is behind: %w", err)
	}
	behind, err := strconv.Atoi(n)
	if err != nil {
		return j, fmt.Errorf("git counted the commits behind as %q", bounded(n, 40))
	}
	decline := func(kind ffKind, sentence string, paths []string) (ffJudgement, error) {
		j.result = ffDeclinedAs(kind, sentence, paths, behind)
		return j, nil
	}

	if len(lanes) > 0 {
		s := "a lane of run " + bounded(lanes[0], 80) + " is in progress"
		if len(lanes) > 1 {
			s += fmt.Sprintf(", and %d more", len(lanes)-1)
		}
		return decline(ffLaneInProgress, s, nil)
	}
	if what, err := ffMarkerFound(root); err != nil || what != "" {
		if err != nil {
			return j, err
		}
		return decline(ffInProgress, what, nil)
	}
	if what, err := ffStandIn(root); err != nil || what != "" {
		if err != nil {
			return j, err
		}
		return decline(ffReplaced, what, nil)
	}
	// Unmerged entries are an operation in progress, whatever HEAD names.
	st, large, err := ffReadStatus(root)
	if err != nil {
		return j, err
	}
	if large {
		return decline(ffTooLarge, "this checkout's own changes are more than the drive can judge", nil)
	}
	var unmerged, staged []string
	dirty := map[string]bool{}
	for _, e := range st {
		x, y := e.XY[0], e.XY[1]
		switch {
		case ffUnmerged(e.XY):
			unmerged = append(unmerged, e.Path)
		default:
			if x != ' ' {
				staged = append(staged, e.Path)
			}
			if y != ' ' {
				dirty[e.Path] = true
			}
		}
	}
	if len(unmerged) > 0 {
		return decline(ffInProgress, "the index holds unmerged entries", unmerged)
	}
	ref, detached, err := ffSymbolicRef(root)
	if err != nil {
		return j, err
	}
	if kind, s := ffOnBranch(ref, detached, branch); kind != "" {
		return decline(kind, s, nil)
	}
	if fwd, err := ffIsAncestor(root, head, tip); err != nil || !fwd {
		if err != nil {
			return j, err
		}
		return decline(ffDiverged, "this checkout's "+branch+" holds commits origin's does not", nil)
	}

	if len(staged) > 0 {
		return decline(ffStaged, "the index holds staged changes", staged)
	}
	rng, large, err := ffReadRange(root, head, tip)
	if err != nil {
		return j, err
	}
	if large {
		return decline(ffTooLarge, "the incoming commits change more paths than the drive can judge", nil)
	}

	indexed, err := ffReadIndexed(root, rng.all())
	if err != nil {
		return j, err
	}
	var sub, dirtyIn, hidden, way []string
	for _, p := range rng.gitlinks {
		full, err := ffNonEmptyDir(root, p)
		if err != nil {
			return j, err
		}
		if full {
			sub = append(sub, p)
		}
	}
	if len(sub) > 0 {
		return decline(ffSubmodule, "the incoming commits move a submodule checked out here", sub)
	}
	for _, p := range rng.changed {
		if dirty[p] {
			dirtyIn = append(dirtyIn, p)
		}
	}
	if len(dirtyIn) > 0 {
		return decline(ffDirtyPath, "a file with uncommitted changes is one the incoming commits change", dirtyIn)
	}
	for p, tag := range indexed {
		if rng.isChanged[p] {
			if tag == "S" || (len(tag) == 1 && tag[0] >= 'a' && tag[0] <= 'z') {
				hidden = append(hidden, p)
			}
			continue
		}
		// An index entry at a path the range adds, or under one, that HEAD
		// does not track: staged changes were declined above, so it is an
		// entry added with intent to add.
		way = append(way, p)
	}
	for _, p := range rng.added {
		if in, err := ffBlocker(root, p, rng.isChanged); err != nil {
			return j, err
		} else if in != "" {
			way = append(way, in)
		}
	}
	if len(way) > 0 {
		return decline(ffInTheWay, "a file the incoming commits add is in the way", way)
	}
	if len(hidden) > 0 {
		return decline(ffHiddenChange, "a file the incoming commits change is marked assume-unchanged or skip-worktree, so git would not look at it", hidden)
	}
	verify, odd, err := ffVerifies(root, branch)
	if err != nil {
		return j, err
	}
	if odd != "" {
		return decline(ffMergeOptions, odd, nil)
	}
	j.verify = verify
	j.move = true
	j.rng = rng
	j.result = ffResult{Outcome: ffMoved, From: head, To: tip, Commits: behind}
	return j, nil
}

// actCheckoutFF makes the fast-forward j found nothing in the way of: before,
// when it is not nil, is asked first (the start's comparison of what the
// drive holds; at a boundary the runner asks the check the drive registered),
// HEAD is read again, and then the one merge runs. A HEAD that moved in the
// gap is taken as it now stands: level with the tip or past it is nothing to
// do, and one further along the range is the fast-forward's new start. git
// judges every case it can again. A merge git ends with a refusal of its own,
// leaving the checkout as it read just before, is declined as git-refused,
// with git's words bounded and redacted. A merge that ends any other way, or
// that leaves anything changed, is an error: an ffStoppedError when it wrote
// part of the range. An error from before, or a check that refused the
// merge, is returned as it is, with nothing run.
func actCheckoutFF(j ffJudgement, before func() error) (ffResult, error) {
	if !j.move {
		return j.result, nil
	}
	from, behind := j.head, j.result.Commits
	if before != nil {
		if err := before(); err != nil {
			return ffResult{}, err
		}
	}
	ref, detached, err := ffSymbolicRef(j.root)
	if err != nil {
		return ffResult{}, err
	}
	if kind, s := ffOnBranch(ref, detached, j.branch); kind != "" {
		return ffDeclinedAs(kind, s, nil, behind), nil
	}
	now, err := gitutil.RunCappedAsStored(j.root, ffSmallRead, ffArgv(ffHead)...)
	if err != nil {
		return ffResult{}, fmt.Errorf("reading the checkout's HEAD again: %w", err)
	}
	if now != from {
		if past, err := ffIsAncestor(j.root, j.tip, now); err != nil || past {
			return ffResult{}, err
		}
		if fwd, err := ffIsAncestor(j.root, now, j.tip); err != nil {
			return ffResult{}, err
		} else if fwd {
			n, err := gitutil.RunCappedAsStored(j.root, ffSmallRead, ffArgv(ffCount, now+".."+j.tip, "--")...)
			if err != nil {
				return ffResult{}, fmt.Errorf("counting the commits the checkout is behind: %w", err)
			}
			if behind, err = strconv.Atoi(n); err != nil {
				return ffResult{}, fmt.Errorf("git counted the commits behind as %q", bounded(n, 40))
			}
			from = now
		}
		// Otherwise HEAD left the range: git refuses the merge.
	}
	base, err := ffReadAround(j.root, j.rng)
	if err != nil {
		return ffResult{}, err
	}
	if base.marker != "" {
		return ffDeclinedAs(ffInProgress, base.marker, nil, behind), nil
	}
	if base.standIn != "" {
		return ffDeclinedAs(ffReplaced, base.standIn, nil, behind), nil
	}
	_, merr := gitutil.LocalGit(j.root, ffMergeArgv(j.branch, j.tip, j.verify)...)
	var nr *gitutil.NotRunError
	if errors.As(merr, &nr) {
		return ffResult{}, merr
	}
	head, err := gitutil.RunCappedAsStored(j.root, ffSmallRead, ffArgv(ffHead)...)
	if err != nil {
		return ffResult{}, errors.Join(merr, fmt.Errorf("reading the checkout's HEAD after the merge: %w", err))
	}
	if merr == nil {
		if head != j.tip {
			return ffResult{}, fmt.Errorf("the fast-forward to %s left HEAD at %s", j.tip, bounded(head, 80))
		}
		return ffResult{Outcome: ffMoved, From: from, To: j.tip, Commits: behind}, nil
	}
	after, err := ffReadAround(j.root, j.rng)
	if err != nil {
		return ffResult{}, errors.Join(merr, err)
	}
	stopped := &ffStoppedError{Tip: j.tip, Words: ffWords(j.root, merr.Error()), Lock: after.marker == ffLockWhat}
	if head != now {
		stopped.Head = head
	}
	for _, p := range j.rng.all() {
		if base.state[p] != after.state[p] {
			stopped.Paths = append(stopped.Paths, p)
		}
	}
	stopped.Written = len(stopped.Paths)
	slices.Sort(stopped.Paths)
	if len(stopped.Paths) > ffMaxNamed {
		stopped.Paths = stopped.Paths[:ffMaxNamed]
	}
	if stopped.Written == 0 && stopped.Head == "" && after.marker == "" {
		if ffExitedByItself(merr) {
			return ffDeclinedAs(ffGitRefused, "git refused the fast-forward: "+stopped.Words, nil, behind), nil
		}
		return ffResult{}, fmt.Errorf("git did not finish the fast-forward to %s, and the checkout reads as it did: %s", j.tip, stopped.Words)
	}
	return ffResult{}, stopped
}

// ffExitedByItself reports whether err is a git merge that exited with a
// status of its own, above zero: a refusal. A git killed by a signal (the
// runner's own deadline among them), one that never started and one whose
// output was cut are not. The hooked runner formats git's exit into its text
// rather than wrapping it, so where the error's type carries no status the
// runner's own words are read: "git merge: exit status <n> (". Anything else
// is not a refusal, and the caller returns it as an error.
func ffExitedByItself(err error) bool {
	if gitutil.ExitCode(err) > 0 {
		return true
	}
	rest, ok := strings.CutPrefix(err.Error(), "git merge: exit status ")
	if !ok {
		return false
	}
	digits, _, ok := strings.Cut(rest, " (")
	n, perr := strconv.Atoi(digits)
	return ok && perr == nil && n > 0
}

// ffLockWhat is ffMarkerWhat's entry for a held index.lock.
const ffLockWhat = "the index is locked"

// ffStoppedError is a merge that ended part-way: it changed the checkout
// under a HEAD that did not reach the tip. Paths are the first ffMaxNamed of
// the range's paths whose state differs from the reading just before the
// merge (Written counts them all), as git names them and not masked; Lock is
// an index.lock git left standing, and Head where HEAD now is when it moved.
// Nothing is put back: the checkout is the person's to look at.
type ffStoppedError struct {
	Tip, Head, Words string
	Paths            []string
	Written          int
	Lock             bool
}

func (e *ffStoppedError) Error() string {
	s := fmt.Sprintf("the fast-forward to %s stopped part-way and changed %d of the incoming commits' paths in this checkout", e.Tip, e.Written)
	if e.Head != "" {
		s += ", with HEAD at " + e.Head
	}
	if e.Lock {
		s += ", and left the index locked"
	}
	return s + ": " + e.Words
}

// ffAround is the checkout's state at the range's paths, read just before
// the merge and again after one that failed: each path's status columns, or
// whether something stands there for a path HEAD does not track, and the
// first operation marker that stands.
type ffAround struct {
	state   map[string]string
	marker  string
	standIn string
}

// ffReadAround reads ffAround for rng.
func ffReadAround(root string, rng ffRangeRead) (ffAround, error) {
	a := ffAround{state: map[string]string{}}
	var err error
	if a.marker, err = ffMarkerFound(root); err != nil {
		return a, err
	}
	if a.standIn, err = ffStandIn(root); err != nil {
		return a, err
	}
	st, large, err := ffReadStatus(root)
	if err != nil {
		return a, err
	}
	if large {
		return a, errors.New("this checkout's own changes are more than the drive can read around the fast-forward")
	}
	for _, e := range st {
		if rng.isChanged[e.Path] {
			a.state[e.Path] = e.XY
		}
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return a, err
	}
	defer r.Close()
	for _, p := range rng.added {
		fi, err := r.Lstat(p)
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			return a, err
		default:
			a.state[p] = fi.Mode().Type().String()
		}
	}
	return a, nil
}

// ffDeclinedAs is a declined result naming the first ffMaxNamed of paths in
// order.
func ffDeclinedAs(kind ffKind, sentence string, paths []string, behind int) ffResult {
	named := slices.Clone(paths)
	slices.Sort(named)
	named = slices.Compact(named)
	if len(named) > ffMaxNamed {
		named = named[:ffMaxNamed]
	}
	return ffResult{Outcome: ffDeclined, Commits: behind, Kind: kind, Sentence: sentence, Paths: named}
}

// ffBranchName refuses a default branch name the merge's mergeOptions key
// cannot carry, or that git could read as an option, before any command is
// built.
func ffBranchName(name string) error {
	if name == "" || !utf8.ValidString(name) || strings.HasPrefix(name, "-") || strings.HasPrefix(name, ".") ||
		strings.HasSuffix(name, "/") || strings.HasSuffix(name, ".") || strings.HasSuffix(name, ".lock") ||
		strings.Contains(name, "..") || strings.Contains(name, "@{") || strings.Contains(name, "//") {
		return fmt.Errorf("the default branch name %q is not one the drive fast-forwards", bounded(name, 80))
	}
	for _, r := range name {
		if r <= ' ' || r == 0x7f || strings.ContainsRune("=~^:?*[\\", r) {
			return fmt.Errorf("the default branch name %q is not one the drive fast-forwards", bounded(name, 80))
		}
	}
	return nil
}

// ffFullName reports whether s is a full object name, in lower-case hex, of
// either object format.
func ffFullName(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if c := s[i]; (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// ffHoldsCommit reports whether the repository holds tip, and as a commit: a
// tip it does not hold yet is false with no error, the next fetch's to bring;
// an object of another type is an error.
func ffHoldsCommit(root, tip string) (bool, error) {
	out, err := gitutil.RunCappedBytesAsStoredContext(context.Background(), root, tip+"\n", ffSmallRead, ffArgv(ffObject)...)
	if err != nil {
		return false, fmt.Errorf("reading origin's tip in the repository: %w", err)
	}
	f := strings.Fields(string(out))
	switch {
	case len(f) == 2 && f[0] == tip && f[1] == "missing":
		return false, nil
	case len(f) == 3 && f[0] == tip && f[1] == "commit":
		return true, nil
	}
	return false, fmt.Errorf("origin's tip %s is not a commit the repository holds (%s)", tip, bounded(string(out), 80))
}

// ffIsAncestor reports whether a is an ancestor of b, as the commits store it.
func ffIsAncestor(root, a, b string) (bool, error) {
	_, no, err := gitutil.RunCappedExitOneAsStored(root, ffSmallRead, ffArgv(ffAncestor, a, b)...)
	if err != nil {
		return false, fmt.Errorf("reading whether %s is an ancestor of %s: %w", a, b, err)
	}
	return !no, nil
}

// ffSymbolicRef is the ref HEAD names, and detached when it names none.
func ffSymbolicRef(root string) (ref string, detached bool, err error) {
	out, none, err := gitutil.RunCappedExitOneAsStored(root, ffSmallRead, ffArgv(ffSymref)...)
	if err != nil {
		return "", false, fmt.Errorf("reading the branch HEAD names: %w", err)
	}
	if none {
		return "", true, nil
	}
	return strings.TrimSpace(string(out)), false, nil
}

// ffOnBranch is the kind and sentence for a HEAD that is not the default
// branch checked out, and "" for one that is.
func ffOnBranch(ref string, detached bool, branch string) (ffKind, string) {
	if detached {
		return ffDetached, "HEAD is detached"
	}
	if ref != "refs/heads/"+branch {
		return ffOtherBranch, "HEAD is on " + bounded(strings.TrimPrefix(ref, "refs/heads/"), 80) + ", not " + branch
	}
	return "", ""
}

// ffMarkerFound is what the first marker of an operation in progress that
// stands in the git directory says, "" when none stands.
func ffMarkerFound(root string) (string, error) {
	out, err := gitutil.RunCappedAsStored(root, ffSmallRead, ffArgv(ffMarkers)...)
	if err != nil {
		return "", fmt.Errorf("naming the git directory's paths: %w", err)
	}
	paths := strings.Split(out, "\n")
	if len(paths) != len(ffMarkerWhat) {
		return "", fmt.Errorf("git named %d paths for %d markers", len(paths), len(ffMarkerWhat))
	}
	for i, p := range paths {
		if !strings.HasPrefix(p, "/") {
			return "", fmt.Errorf("git named a marker's path %q that is not absolute", bounded(p, 120))
		}
		if _, err := os.Lstat(p); err == nil {
			return ffMarkerWhat[i], nil
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("reading %s: %w", ffMarkerWhat[i], err)
		}
	}
	return "", nil
}

// ffStandIn says why git, which the merge runs as the person's own git
// runs, would read an object otherwise than as stored, as the judge reads
// every one, "" when it would not: a replace ref stands (under refs/replace/,
// or the base GIT_REPLACE_REF_BASE names), or a graft file (the git
// directory's, or one GIT_GRAFT_FILE names). The merge would then write the
// content the replacement holds under a HEAD naming origin's tip, and the
// judge would have protected the wrong paths. A repository that keeps them on
// purpose is left as it is, and only its automatic fast-forward is declined.
func ffStandIn(root string) (string, error) {
	const why = ", so git would read the incoming commits otherwise than as origin holds them"
	if os.Getenv("GIT_GRAFT_FILE") != "" {
		return "the environment names a graft file" + why, nil
	}
	patterns := []string{"refs/replace/"}
	if base := os.Getenv("GIT_REPLACE_REF_BASE"); base != "" {
		// git takes the base as a plain prefix of a ref's name, while
		// for-each-ref matches a pattern only whole or up to a slash, so a base
		// not ending in one could name replace refs the listing never sees.
		if !strings.HasPrefix(base, "refs/") || !strings.HasSuffix(base, "/") || strings.ContainsAny(base, " \t\n\r") {
			return "the environment names a replace-ref base the drive does not read" + why, nil
		}
		patterns = append(patterns, base)
	}
	out, err := gitutil.RunCappedAsStored(root, ffSmallRead, ffArgv(ffReplaceRefs, patterns...)...)
	if err != nil {
		return "", fmt.Errorf("listing the repository's replace refs: %w", err)
	}
	if out != "" {
		return "the repository holds replace refs" + why, nil
	}
	// The as-stored reads name a graft file of their own, so the one the
	// person's git reads is found where git keeps it: info/grafts in the
	// common git directory.
	common, err := gitutil.RunCappedAsStored(root, ffSmallRead, ffArgv(ffGrafts)...)
	if err != nil {
		return "", fmt.Errorf("naming the repository's common git directory: %w", err)
	}
	if !strings.HasPrefix(common, "/") || strings.Contains(common, "\n") {
		return "", fmt.Errorf("git named a common git directory %q that is not one absolute path", bounded(common, 120))
	}
	if _, err := os.Lstat(filepath.Join(common, "info", "grafts")); err == nil {
		return "the repository holds a graft file" + why, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("reading the repository's graft file: %w", err)
	}
	return "", nil
}

// ffVerifies reports whether the default branch's mergeOptions, which the
// merge empties, name --verify-signatures as a whole word anywhere: the merge
// then carries the check, so the person's own signature check is not dropped
// for the one merge abcd makes. git turns the check on only through that whole
// word, so no later word takes it back here: a --no-verify-signatures after
// it may be, to git, a path after -- or another option's argument, and the
// cost of reading it so is a key that really takes the check back losing the
// automatic fast-forward on an unsigned tip.
// git takes a shortened option as the one it shortens, so a word that starts
// --verify or --no-verify and is not one of those two whole words is a
// setting the judge does not read exactly: odd says so, and the fast-forward
// is declined rather than made without a check the person's merge would make.
// git also splits the key as a shell would, taking a quote or a backslash out
// of the middle of a word, and splits on white space Go's own splitting does
// not share, so a value holding a quote, a backslash, or any white space or
// control character other than a space or a tab is declined the same way: the
// judge splits each value on spaces and tabs alone, and reads only a value
// that splits exactly. The values git lists for the key are one to a line;
// git splits a value at a line's end too, so reading every value only adds
// the check or declines.
func ffVerifies(root, branch string) (verify bool, odd string, err error) {
	out, none, err := gitutil.RunCappedExitOneAsStored(root, ffSmallRead, ffArgv(ffMergeOpts, "branch."+branch+".mergeOptions")...)
	if err != nil {
		return false, "", fmt.Errorf("reading the default branch's merge options: %w", err)
	}
	if none {
		return false, "", nil
	}
	if strings.ContainsAny(string(out), `'"\`) {
		return false, "the default branch's mergeOptions hold a quote or a backslash, which git reads as a shell would and the drive does not split exactly", nil
	}
	for _, value := range strings.Split(string(out), "\n") {
		if strings.IndexFunc(value, ffOddSpace) >= 0 {
			return false, "the default branch's mergeOptions hold white space or a control character other than a space or a tab, which the drive does not split exactly", nil
		}
		for _, w := range strings.FieldsFunc(value, func(r rune) bool { return r == ' ' || r == '\t' }) {
			switch {
			case w == "--verify-signatures":
				verify = true
			case w == "--no-verify-signatures":
				// Read exactly, and never a reason to drop the check.
			case strings.HasPrefix(w, "--verify"), strings.HasPrefix(w, "--no-verify"):
				return false, "the default branch's mergeOptions hold a --verify or --no-verify option the drive does not read exactly", nil
			}
		}
	}
	return verify, "", nil
}

// ffOddSpace reports a rune the judge does not split a merge option on and
// git may: white space or a control character other than a space or a tab.
func ffOddSpace(r rune) bool {
	if r == ' ' || r == '\t' {
		return false
	}
	return unicode.IsSpace(r) || unicode.IsControl(r)
}

// ffUnmerged reports whether a status entry's columns are an unmerged pair.
func ffUnmerged(xy string) bool {
	switch xy {
	case "DD", "AU", "UD", "UA", "DU", "AA", "UU":
		return true
	}
	return false
}

// ffRangeRead is the range's paths: changed (modified, deleted or changed in
// type; HEAD tracks each at that path), added (HEAD does not), and the
// gitlinks among the changed.
type ffRangeRead struct {
	changed, added, gitlinks []string
	isChanged                map[string]bool
}

func (r ffRangeRead) all() []string { return append(slices.Clone(r.changed), r.added...) }

// ffReadRange lists the range from head to tip, renames as a deletion and an
// addition. large is a listing past the range's bound.
func ffReadRange(root, head, tip string) (ffRangeRead, bool, error) {
	r := ffRangeRead{isChanged: map[string]bool{}}
	out, err := gitutil.RunCappedAsStored(root, ffMaxListing, ffArgv(ffRange, head, tip, "--")...)
	if err != nil {
		if ffOverCap(err) {
			return r, true, nil
		}
		return r, false, fmt.Errorf("listing the paths the incoming commits change: %w", err)
	}
	recs := strings.Split(strings.TrimSuffix(out, "\x00"), "\x00")
	if out == "" {
		recs = nil
	}
	if len(recs)%2 != 0 {
		return r, false, errors.New("git's listing of the incoming commits' paths is not header and path pairs")
	}
	if len(recs)/2 > ffMaxRangePaths {
		return r, true, nil
	}
	for i := 0; i < len(recs); i += 2 {
		f := strings.Fields(strings.TrimPrefix(recs[i], ":"))
		p := recs[i+1]
		if !strings.HasPrefix(recs[i], ":") || len(f) != 5 || len(f[4]) != 1 || !ffTreePath(p) {
			return r, false, fmt.Errorf("git's listing of the incoming commits' paths holds a row it does not document: %q", bounded(recs[i]+" "+p, 120))
		}
		switch f[4] {
		case "A":
			r.added = append(r.added, p)
		case "M", "D", "T":
			r.changed = append(r.changed, p)
			r.isChanged[p] = true
			if f[0] == "160000" {
				r.gitlinks = append(r.gitlinks, p)
			}
		default:
			return r, false, fmt.Errorf("git's listing of the incoming commits' paths holds a status %q it does not document", f[4])
		}
	}
	return r, false, nil
}

// ffOverCap reports whether err is a capped read refusing an answer past its
// cap, matched on the cap's own words. A git the drive's check did not run
// (gitutil.NotRunError) is never one, whatever its reason says, and nor is a
// read a context ended: the type is read before the text, as claim's
// overCap reads it.
func ffOverCap(err error) bool {
	var nr *gitutil.NotRunError
	if err == nil || errors.As(err, &nr) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	return strings.Contains(err.Error(), "output exceeded the")
}

// ffTreePath reports whether p is a relative path of a tree git would check
// out: no empty, current, parent or .git component.
func ffTreePath(p string) bool {
	if p == "" || strings.HasPrefix(p, "/") {
		return false
	}
	for _, c := range strings.Split(p, "/") {
		if c == "" || c == "." || c == ".." || strings.EqualFold(c, ".git") {
			return false
		}
	}
	return true
}

// ffReadStatus is the checkout's tracked changes, staged and not, with every
// content filter blanked. large is a listing past the bound.
func ffReadStatus(root string) ([]gitutil.StatusEntry, bool, error) {
	names, none, err := gitutil.RunCappedExitOneAsStored(root, ffSmallRead, ffArgv(ffFilters)...)
	if err != nil {
		return nil, false, fmt.Errorf("reading the repository's content filters: %w", err)
	}
	var filters []string
	if !none {
		seen := map[string]bool{}
		for _, key := range strings.Split(string(names), "\x00") {
			first, last := strings.IndexByte(key, '.'), strings.LastIndexByte(key, '.')
			if key == "" || last <= first {
				continue
			}
			name := key[first+1 : last]
			if strings.ContainsAny(name, "=\n\r") {
				return nil, false, fmt.Errorf("the repository names a content filter %q git -c cannot switch off", bounded(name, 80))
			}
			if !seen[name] {
				seen[name] = true
				filters = append(filters, name)
			}
		}
	}
	out, err := gitutil.RunCappedAsStored(root, ffMaxListing, ffStatusArgv(filters)...)
	if err != nil {
		if ffOverCap(err) {
			return nil, true, nil
		}
		return nil, false, fmt.Errorf("reading the checkout's changes: %w", err)
	}
	return gitutil.ParseStatus([]byte(out)), false, nil
}

// ffReadIndexed is the index's entries at paths, and under any of them, each
// with its ls-files -v tag, read in batches that keep each command line short.
func ffReadIndexed(root string, paths []string) (map[string]string, error) {
	tags := map[string]string{}
	for start := 0; start < len(paths); {
		end, size := start, 0
		for end < len(paths) && (end == start || size+len(paths[end]) < ffBatchBytes) {
			size += len(paths[end]) + 1
			end++
		}
		out, err := gitutil.RunCappedAsStored(root, ffMaxListing, ffArgv(ffIndexed, paths[start:end]...)...)
		if err != nil {
			return nil, fmt.Errorf("reading the index's entries at the incoming commits' paths: %w", err)
		}
		for _, rec := range strings.Split(out, "\x00") {
			if rec == "" {
				continue
			}
			tag, p, ok := strings.Cut(rec, " ")
			if !ok || tag == "" || p == "" {
				return nil, fmt.Errorf("git listed an index entry it does not document: %q", bounded(rec, 120))
			}
			tags[p] = tag
		}
		start = end
	}
	return tags, nil
}

// ffNonEmptyDir reports whether p stands in the working tree as a directory
// holding anything: a submodule checked out there.
func ffNonEmptyDir(root, p string) (bool, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return false, err
	}
	defer r.Close()
	fi, err := r.Lstat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !fi.IsDir() {
		return false, nil
	}
	f, err := r.Open(p)
	if err != nil {
		return false, err
	}
	defer f.Close()
	held, err := f.ReadDir(1)
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	return len(held) > 0, nil
}

// ffBlocker is the path that stands in the way of p, a path the range adds,
// "" for none: a directory above p that stands as a file or a symbolic link
// HEAD does not track there (one HEAD tracks there, the range removes); p
// itself standing as anything but a directory; or p a directory holding a
// file HEAD does not track there. Ignored files count as any other: git may
// overwrite or remove one. On a file system that folds case, a file whose name
// differs from p only in case stands at p.
func ffBlocker(root, p string, tracked map[string]bool) (string, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return "", err
	}
	defer r.Close()
	comps := strings.Split(p, "/")
	for i := 1; i < len(comps); i++ {
		d := strings.Join(comps[:i], "/")
		fi, err := r.Lstat(d)
		if errors.Is(err, fs.ErrNotExist) {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		if fi.IsDir() {
			continue
		}
		if tracked[d] {
			return "", nil
		}
		return d, nil
	}
	fi, err := r.Lstat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !fi.IsDir() {
		return p, nil
	}
	found := ""
	err = fs.WalkDir(r.FS(), p, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && !tracked[path] {
			found = path
			return fs.SkipAll
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return found, nil
}

// ffWords is git's refusal as a clause: credentials scrubbed, through the
// refusal redactor, the home redacted, masked, on one line and cut to
// ffMaxWords bytes.
func ffWords(root, s string) string {
	s = termsafe.Sanitize(fsutil.RedactHome(scanner.RedactRefusal(root, gitutil.ScrubURLCredentials(s))))
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > ffMaxWords {
		cut := ffMaxWords - len("...")
		for cut > 0 && !utf8.RuneStart(s[cut]) {
			cut--
		}
		s = s[:cut] + "..."
	}
	return s
}

// ffLanesInProgress names the run of each lane in progress in the checkout,
// read from the runs' state on disk (Runs), for judgeCheckoutFF: a lane at a
// stage with a body (worktree to land) in any run, one the drive set aside or
// passed over, or another session's, included. A lane parked on its pull
// request (parkedAtLand) does not count, nor does a run a newer run of its
// issue followed (superseded), nor a lane handed back, held or discarded,
// which runs nothing until a person acts.
func ffLanesInProgress(repoRoot string) ([]string, error) {
	runs, err := Runs(repoRoot)
	if err != nil {
		return nil, err
	}
	var out []string
	for i, run := range runs {
		if superseded(runs, i) || parkedAtLand(run) >= 0 {
			continue
		}
		if slices.ContainsFunc(run.Lanes, func(l Lane) bool {
			switch l.Stage {
			case StageWorktree, StageBrief, StageImplement, StageValidate, StageLand:
				return true
			}
			return false
		}) {
			out = append(out, run.RunID)
		}
	}
	return out, nil
}

// ffCommits is n commits, in words.
func ffCommits(n int) string {
	if n == 1 {
		return "1 commit"
	}
	return strconv.Itoa(n) + " commits"
}

// ffBlocked is what declined res, as a clause: its sentence, then the paths
// it names, masked through the refusal redactor and termsafe.
func ffBlocked(root string, res ffResult) string {
	s := res.Sentence
	if len(res.Paths) > 0 {
		s += " (" + termsafe.Sanitize(strings.Join(nameChanges(root, res.Paths), ", ")) + ")"
	}
	return s
}

// ffMovedLine is the line a fast-forward that moved says.
func ffMovedLine(res ffResult) string {
	return fmt.Sprintf("fast-forwarded this checkout to %s (%s)", res.To[:12], ffCommits(res.Commits))
}

// ffDeclinedLine is the line a declined fast-forward says.
func ffDeclinedLine(root, branch string, res ffResult) string {
	return fmt.Sprintf("this checkout is %s behind origin/%s and was not fast-forwarded: %s", ffCommits(res.Commits), branch, ffBlocked(root, res))
}
