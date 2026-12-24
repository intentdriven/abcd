package loop

// preflightcheckout.go is where a drive's own preflight runs: in a checkout the
// drive makes of the lane's stored head, never in the lane's worktree. The
// lane's worktree is where its stages ran, so what is in it, its index and its
// ignored files among them, is not the drive's to trust; the drive reads it
// for nothing but the lane's branch, and what the lane changed is read from
// stored commits (the landing's gate check).
//
// Before the preflight the drive reads again what it holds (heldBeforeGit:
// the settings that can name a program or change what a checkout writes, the
// hooks directories, info/attributes and the sparse-checkout patterns file),
// so the checkout runs under the settings the drive started with. It then
// adds a linked worktree of the head as stored, detached, in a directory of a
// random name it makes under abcd's home (preflightCheckoutsDir), never the
// system's shared temporary directory, through the runner the lane's own
// worktree add uses
// (worktreeAddGit): the repository's filters and post-checkout hook run as on
// the person's own checkout, and in a drive under the stage's wall. Before
// the preflight and again after it, the checkout is compared with the head's
// stored tree by content, through an index the drive builds itself in the
// environment the checkout was made in (gitutil.RunWithIndexAsCheckedOut), so
// the filters that wrote the checkout read it back, and with sparse checkout
// off for the comparison (wholeCheckout), so a file the checkout lacks because
// its sparse-checkout patterns, which `git worktree add` copies, leave it out
// is a difference, said as a missing file. Before the preflight
// every untracked file outside the checkout's local tier (preflightOutputs),
// ignored ones included, is a difference. After it, an untracked file is a
// difference unless the head's own .gitignore files ignore it, read with no
// other ignore source, or it is under the local tier; and an untracked
// .gitignore or .gitattributes is a difference, ignored or not, since either
// changes how the checkout reads, unless a directory above it is one the
// head's own .gitignore files ignore as a whole (headIgnoredDirs), where it
// changes how nothing but that directory's own untracked files read. Any
// difference holds the landing and
// marks nothing. A passing preflight's receipt is taken into the main
// checkout's local tier, where the pre-push hook and the landing find it; that
// the drive saw it pass is held in the drive's own memory (terminal.minted),
// never read back from a file. The checkout is removed once the preflight has
// ended, whatever its outcome.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// preflightCheckoutsDir is the folder under abcd's home, beside the worktree
// store, in which a drive makes each preflight's directory: the account's
// own, at abcdhome.DirMode.
const preflightCheckoutsDir = "preflight-checkouts"

// preflightCheckoutPrefix leads the random name of the directory a drive
// makes for one preflight's checkout and its scratch index.
const preflightCheckoutPrefix = "abcd-preflight-"

// preflightCheckoutHome is the home preflightCheckoutsDir is made under, the
// machine's (abcdhome.MachineHome); the package's tests point it at a fixture
// home.
var preflightCheckoutHome = abcdhome.MachineHome

// maxPreflightReceipt bounds the receipt a preflight leaves, which is a few
// lines.
const maxPreflightReceipt = 1 << 16

// preflightOutputs are the directories, relative to the checkout, under which
// the preflight is known to write: the checkout's local tier, where it keeps
// its receipt, its test reports and its scratch files. Before the preflight an
// untracked file anywhere else differs from the head; after it, one the
// head's own .gitignore files do not ignore does.
var preflightOutputs = []string{landing.TierRelDir + "/"}

// preflightOutput says whether an untracked path in the checkout is under one
// of preflightOutputs.
func preflightOutput(name string) bool {
	for _, p := range preflightOutputs {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// preflightCheckout is one checkout a drive made for a preflight: dir, the
// checkout, inside tmp, the directory the drive made under
// preflightCheckoutsDir, which also holds the scratch index the comparison
// builds.
type preflightCheckout struct {
	tmp, dir string
}

// makePreflightCheckout adds a detached linked worktree of head, as stored,
// in a directory of a random name it makes (os.MkdirTemp, mode 0700) under
// preflightCheckoutsDir in abcd's home, which it makes at abcdhome.DirMode,
// refusing a level that is a link (fsutil.EnsureHomeScope); the local tier is
// made inside the checkout. A checkout it could not finish is removed before
// it returns the error.
func makePreflightCheckout(repoRoot, head string) (*preflightCheckout, error) {
	if !gitutil.IsFullSHA(head) {
		return nil, errors.New("the lane records no head to check out")
	}
	home, err := preflightCheckoutHome()
	if err != nil {
		return nil, fmt.Errorf("abcd's home could not be found: %w", err)
	}
	scope, err := fsutil.EnsureHomeScope(home, abcdhome.Rel(preflightCheckoutsDir), abcdhome.DirMode)
	if err != nil {
		return nil, fmt.Errorf("%s could not be made: %w", abcdhome.Display(preflightCheckoutsDir), err)
	}
	_ = scope.Close()
	tmp, err := os.MkdirTemp(abcdhome.Path(home, preflightCheckoutsDir), preflightCheckoutPrefix)
	if err != nil {
		return nil, err
	}
	c := &preflightCheckout{tmp: tmp, dir: filepath.Join(tmp, "checkout")}
	if _, err := worktreeAddGit(repoRoot, "worktree", "add", "--detach", "--", c.dir, head); err != nil {
		_ = c.remove(repoRoot)
		return nil, err
	}
	root, err := os.OpenRoot(c.dir)
	if err == nil {
		err = root.MkdirAll(landing.TierRelDir, 0o700)
		_ = root.Close()
	}
	if err != nil {
		_ = c.remove(repoRoot)
		return nil, fmt.Errorf("the checkout's local tier could not be made: %w", err)
	}
	return c, nil
}

// remove takes the checkout out of the repository's worktrees and deletes the
// directory the drive made. git is asked to forget a worktree whose removal
// did not finish.
func (c *preflightCheckout) remove(repoRoot string) error {
	var errs []error
	if _, err := os.Lstat(c.dir); err == nil {
		if _, err := gitutil.Run(repoRoot, "worktree", "remove", "--force", "--", c.dir); err != nil {
			errs = append(errs, err)
		}
	}
	if err := os.RemoveAll(c.tmp); err != nil {
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		if _, err := gitutil.Run(repoRoot, "worktree", "prune"); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// differs says how the checkout differs from head's stored tree, "" when it
// does not; after says whether the preflight has run. A read that fails is
// said as a difference, with the drive's reason when its check of what it
// holds stopped the read.
//
// It builds its own index from the head's tree and stages the checkout's
// tracked files into it, which reads each through the repository's filters,
// in the environment the checkout was made in
// (gitutil.RunWithIndexAsCheckedOut), with sparse checkout off
// (wholeCheckout), and lists what differs from the head. Before the
// preflight, a file of the head's the checkout lacks is said as missing, with
// sparse checkout as its likely cause. Then it lists the files the index does
// not hold. Before the preflight any such file outside preflightOutputs is a
// difference, ignored or not. After it, a file is a difference when it is
// outside preflightOutputs and the head's own .gitignore files do not ignore
// it, read with no other ignore
// source (no info/exclude, no core.excludesFile); and an untracked
// .gitignore or .gitattributes is, ignored or not, since either changes what
// the listing ignores or how the tracked files are read, unless it lies below
// a directory the head's own .gitignore files ignore as a whole
// (headIgnoredDirs), which holds no tracked file and nothing the first
// listing judged.
func (c *preflightCheckout) differs(head string, after bool) string {
	index := filepath.Join(c.tmp, "index")
	if err := os.Remove(index); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "the drive's own index could not be made afresh"
	}
	if _, err := gitutil.RunWithIndexAsCheckedOut(c.dir, index, maxGitOutput, whole("read-tree", head)...); err != nil {
		return readWhy("the head's tree could not be read into the drive's own index", err)
	}
	if _, err := gitutil.RunWithIndexAsCheckedOut(c.dir, index, maxGitOutput, whole("add", "--update", "--", ".")...); err != nil {
		return readWhy("the checkout's files could not be read into the drive's own index", err)
	}
	changed, err := gitutil.RunWithIndexAsCheckedOut(c.dir, index, maxGitOutput, whole("diff-index", "--cached", "--name-status", "-z", "--no-renames", head, "--")...)
	if err != nil {
		return readWhy("the checkout could not be compared with the head", err)
	}
	if why := changedWhy(string(changed), after); why != "" {
		return why
	}
	outside := func(name string) bool { return !preflightOutput(name) }
	if !after {
		return c.strayUntracked(index, outside)
	}
	if why := c.strayUntracked(index, outside, "--exclude-per-directory=.gitignore"); why != "" {
		return why
	}
	ignored, why := c.headIgnoredDirs(index)
	if why != "" {
		return why
	}
	return c.strayUntracked(index, func(name string) bool {
		return ignoreOrAttributesFile(name) && !belowAny(name, ignored)
	})
}

// wholeCheckout leads every git command differs runs on its own index: sparse
// checkout off for that command alone. `git worktree add` copies the
// sparse-checkout patterns of the checkout it runs in into the worktree it
// makes, so with sparse checkout on the drive's checkout lacks every file
// they leave out, and git 2.34 and later leave such a path out of
// `add --update`, so the comparison would read a partial checkout as the
// head. With sparse checkout
// off no git reads the patterns: read-tree marks no entry skip-worktree, and
// `add --update` stages a file the checkout lacks as removed. `add --sparse`
// does the same from git 2.34, the release that added it, but the drive runs
// on git from 2.31 (the hold's --path-format reads), whose add does not know
// the option.
var wholeCheckout = []string{"-c", "core.sparseCheckout=false"}

// whole is args led by wholeCheckout.
func whole(args ...string) []string {
	return append(append([]string(nil), wholeCheckout...), args...)
}

// changedWhy says how the head and the checkout differ from diff-index's
// `--name-status -z --no-renames` listing, "" when they do not. Before the
// preflight (after false) a file of the head's the checkout lacks is said as
// missing, with the count of the others, since the likely cause is sparse
// checkout; any other difference, and any after the preflight, is said by its
// first path.
func changedWhy(listing string, after bool) string {
	fields := strings.Split(strings.TrimSuffix(listing, "\x00"), "\x00")
	var first, firstMissing string
	missing := 0
	for i := 0; i+1 < len(fields); i += 2 {
		status, name := fields[i], fields[i+1]
		if first == "" {
			first = name
		}
		if status == "D" {
			if firstMissing == "" {
				firstMissing = name
			}
			missing++
		}
	}
	if first == "" {
		return ""
	}
	if after || missing == 0 {
		return fmt.Sprintf("%q is not the head's", termsafe.Sanitize(first))
	}
	others := ""
	switch {
	case missing == 2:
		others = " and 1 other file"
	case missing > 2:
		others = fmt.Sprintf(" and %d other files", missing-1)
	}
	return fmt.Sprintf("the checkout is missing files the head holds: %q%s; sparse checkout is most likely on in the checkout the drive copies from, and its patterns (git sparse-checkout list) leave them out", termsafe.Sanitize(firstMissing), others)
}

// headIgnoredDirs lists, against index, the untracked directories the head's
// own .gitignore files ignore as a whole: `ls-files --others --ignored
// --directory --exclude-per-directory=.gitignore` names such a directory
// alone, with its trailing slash, and nothing below it. A directory that holds
// a tracked file is never named so while git matches paths with the case the
// filesystem folds (core.ignoreCase, a held setting, true by default on a
// case-folding filesystem). git also names, with its trailing slash, a
// directory every file of which is ignored only from inside it (a .gitignore
// of `*` there), and then names those files as well; a directory with any
// entry below it is therefore not one. The listing reads every .gitignore in
// the checkout, an untracked one too; a directory ignored by an untracked one
// leaves that file to be counted itself, since it lies above the directory and
// so below none git named alone. A read that fails is said as why.
func (c *preflightCheckout) headIgnoredDirs(index string) (map[string]bool, string) {
	var names []string
	w := &nulNames{each: func(name string) { names = append(names, name) }}
	if err := gitutil.StreamWithIndexAsCheckedOut(c.dir, index, w, whole("ls-files", "-z", "--others", "--ignored", "--directory", "--exclude-per-directory=.gitignore")...); err != nil {
		return nil, readWhy("the directories the head ignores could not be listed", err)
	}
	w.flush()
	dirs := map[string]bool{}
	for _, n := range names {
		if strings.HasSuffix(n, "/") {
			dirs[n] = true
		}
	}
	for _, n := range names {
		for d := parentDir(n); d != ""; d = parentDir(d) {
			delete(dirs, d)
		}
	}
	return dirs, ""
}

// parentDir is the directory, with its trailing slash, that holds name, a
// slash path relative to the checkout whose own trailing slash marks a
// directory; "" at the checkout's root.
func parentDir(name string) string {
	i := strings.LastIndexByte(strings.TrimSuffix(name, "/"), '/')
	if i < 0 {
		return ""
	}
	return name[:i+1]
}

// belowAny says whether name lies below one of dirs.
func belowAny(name string, dirs map[string]bool) bool {
	for d := parentDir(name); d != ""; d = parentDir(d) {
		if dirs[d] {
			return true
		}
	}
	return false
}

// strayUntracked lists the checkout's untracked files against index, with
// exclude as ls-files's exclude options (none lists every one, ignored ones
// included), and says the first that stray answers for, "" for none.
func (c *preflightCheckout) strayUntracked(index string, stray func(name string) bool, exclude ...string) string {
	var first string
	w := &nulNames{each: func(name string) {
		if first == "" && stray(name) {
			first = name
		}
	}}
	if err := gitutil.StreamWithIndexAsCheckedOut(c.dir, index, w, whole(append([]string{"ls-files", "-z", "--others"}, exclude...)...)...); err != nil {
		return readWhy("the checkout's untracked files could not be listed", err)
	}
	w.flush()
	if first != "" {
		return fmt.Sprintf("it holds %q, which the head does not", termsafe.Sanitize(first))
	}
	return ""
}

// ignoreOrAttributesFile says whether a path's base name is .gitignore or
// .gitattributes, in any case, since a filesystem that folds case gives git
// the file under either spelling.
func ignoreOrAttributesFile(name string) bool {
	base := path.Base(name)
	return strings.EqualFold(base, ".gitignore") || strings.EqualFold(base, ".gitattributes")
}

// readWhy is a failed read of the comparison as a difference says it: what
// could not be read, and the drive's reason when its check of what it holds
// stopped git (gitutil.SetBeforeHookedGit).
func readWhy(what string, err error) string {
	if gitNotRun(err) {
		return what + ": " + heldWhy(err)
	}
	return what
}

// takeReceipt copies the receipt the preflight left in the checkout's local
// tier for head into the main checkout's, where the pre-push hook and the
// landing look for it: a regular file the checkout's git does not track,
// naming head on its first line.
func (c *preflightCheckout) takeReceipt(repoRoot, head string) error {
	rel := landing.ReceiptsRelDir + "/" + head
	from, err := os.OpenRoot(c.dir)
	if err != nil {
		return err
	}
	data, err := localtier.ReadInRoot(from, rel, maxPreflightReceipt)
	_ = from.Close()
	if err != nil {
		return err
	}
	if !bytes.HasPrefix(data, []byte("commit "+head+"\n")) {
		return errors.New("the receipt does not name the head on its first line")
	}
	to, err := os.OpenRoot(repoRoot)
	if err != nil {
		return err
	}
	defer to.Close()
	if err := to.MkdirAll(landing.ReceiptsRelDir, 0o700); err != nil {
		return err
	}
	return fsutil.WriteFileAtomicInRoot(to, rel, data, 0o600)
}

// nulNames hands each NUL-terminated name written to it to each, as it is
// read, keeping none but the one being read.
type nulNames struct {
	each func(string)
	part []byte
}

func (n *nulNames) Write(p []byte) (int, error) {
	for _, b := range p {
		if b == 0 {
			n.each(string(n.part))
			n.part = n.part[:0]
			continue
		}
		n.part = append(n.part, b)
	}
	return len(p), nil
}

// flush hands on a last name git did not end.
func (n *nulNames) flush() {
	if len(n.part) > 0 {
		n.each(string(n.part))
		n.part = n.part[:0]
	}
}

// ownPreflight runs a lane's preflight in the drive's own checkout of its head
// (the file's header). It returns why the landing is held, "" for no hold;
// whether the preflight ran and exited 0 (passed), with or without a hold
// after it; and the preflight's own error when it ran and failed. A passing
// preflight whose checkout still holds the head's content, and whose receipt
// was taken, is the one outcome with neither a hold nor an error. The
// preflight's own output goes to log as well as to the drive's log, so a
// failure can be handed to a fix round (preflightfix.go).
func (t *terminal) ownPreflight(ctx context.Context, runID string, lane Lane, log io.Writer) (held string, passed bool, perr error) {
	if err := heldBeforeGit(t.repoRoot, t.o.Options.remote); err != nil {
		return heldWhy(err) + ", so the lane's preflight is not run", false, nil
	}
	c, err := makePreflightCheckout(t.repoRoot, lane.HeadSHA)
	if err != nil {
		return "the drive's own checkout of the head " + shortSHA(lane.HeadSHA) + " could not be made, so its preflight is not run: " + heldWhy(err), false, nil
	}
	defer func() {
		if err := c.remove(t.repoRoot); err != nil {
			t.say("%s %s: the drive's own checkout for the preflight could not be removed: %s", runID, lane.ID, fsutil.RedactHome(err.Error()))
		}
	}()
	if why := c.differs(lane.HeadSHA, false); why != "" {
		return "the drive's own checkout does not hold the head " + shortSHA(lane.HeadSHA) + " (" + why + "), so its preflight is not run", false, nil
	}
	start := DriveEvent{Kind: EventStageStarted, Issue: lane.Key, Run: runID, Lane: lane.ID, Stage: DriveStagePreflight,
		Sentence: fmt.Sprintf("%s %s: running the preflight in the drive's own checkout of %s", runID, lane.ID, shortSHA(lane.HeadSHA))}
	t.setCall(start)
	t.emit(start)
	// While the preflight waits at the load gate its row says so, from the
	// gate's own lines, so a lane held back never looks idle.
	gate := &gateWatch{w: log, say: func(note string) {
		said := "the preflight is " + note
		if note == PreflightGateOpen {
			said = "the preflight's load gate let it through"
		}
		t.emit(DriveEvent{Kind: EventStillRunning, Issue: lane.Key, Run: runID, Lane: lane.ID, Stage: DriveStagePreflight,
			Cause: note, Quiet: true, Sentence: fmt.Sprintf("%s %s: %s", runID, lane.ID, said)})
	}}
	if perr := t.preflight(ctx, c.dir, lane.HeadSHA, gate); perr != nil {
		var low *PreflightDiskLow
		if errors.As(perr, &low) && ctx.Err() == nil && !t.stopped() {
			// The disk was short as it ended: what that says of the head is
			// the caller's to judge (terminal_disk.go).
			return "", false, perr
		}
		var after *PreflightPassedCheckFailed
		if errors.As(perr, &after) && ctx.Err() == nil && !t.stopped() {
			// The preflight passed and a check after it stopped the lane, which is
			// said as its own event, never as the preflight failing
			// (iss-2612111459402750). The lane then waits on the refusal with
			// nothing else said, so this note is where a person may have to act:
			// a wall or a tool changed under a passed lane is theirs to look at.
			t.emit(DriveEvent{Kind: EventStageDone, Issue: lane.Key, Run: runID, Lane: lane.ID, Stage: DriveStagePreflight,
				Quiet: true, Sentence: fmt.Sprintf("%s %s: the preflight exited 0 in the drive's own checkout of %s", runID, lane.ID, shortSHA(lane.HeadSHA))})
			t.emit(DriveEvent{Kind: EventNote, Issue: lane.Key, Run: runID, Lane: lane.ID, Acts: true,
				Sentence: fmt.Sprintf("%s %s: the preflight passed in the drive's own checkout of %s, and %s stopped the lane: %s",
					runID, lane.ID, shortSHA(lane.HeadSHA), after.Check, after.Detail)})
			return "", true, perr
		}
		if ctx.Err() == nil && !t.stopped() {
			// What the drive started for the preflight it ends: a stop ends it
			// with the drive's own outcome instead.
			t.sayPreflightFailed(runID, lane)
		}
		return "", false, perr
	}
	t.emit(DriveEvent{Kind: EventStageDone, Issue: lane.Key, Run: runID, Lane: lane.ID, Stage: DriveStagePreflight,
		Quiet: true, Sentence: fmt.Sprintf("%s %s: the preflight exited 0 in the drive's own checkout of %s", runID, lane.ID, shortSHA(lane.HeadSHA))})
	if why := c.differs(lane.HeadSHA, true); why != "" {
		return "the drive's own checkout no longer held the head " + shortSHA(lane.HeadSHA) + " once its preflight ran (" + why + "), so no receipt it left is taken", true, nil
	}
	if err := c.takeReceipt(t.repoRoot, lane.HeadSHA); err != nil {
		return "its preflight exited 0 in the drive's own checkout, and left no receipt for the head " + shortSHA(lane.HeadSHA) + " that could be taken: " + fsutil.RedactHome(err.Error()), true, nil
	}
	return "", true, nil
}

// sayPreflightWaitsForDisk says that a preflight which ended with the disk
// short is not counted as it stands: the screen's preflight waits, as one held
// at the load gate does.
func (t *terminal) sayPreflightWaitsForDisk(runID string, lane Lane) {
	t.emit(DriveEvent{Kind: EventStillRunning, Issue: lane.Key, Run: runID, Lane: lane.ID, Stage: DriveStagePreflight,
		Cause: "waiting for free disk space", Quiet: true})
	t.emit(DriveEvent{Kind: EventNote, Issue: lane.Key, Run: runID, Lane: lane.ID, Stage: DriveStagePreflight,
		Sentence: fmt.Sprintf("%s %s: the preflight ended with the disk low in the drive's own checkout of %s", runID, lane.ID, shortSHA(lane.HeadSHA))})
}

// sayPreflightFailed says, quietly, that the lane's preflight failed.
func (t *terminal) sayPreflightFailed(runID string, lane Lane) {
	t.emit(DriveEvent{Kind: EventRoundFailed, Issue: lane.Key, Run: runID, Lane: lane.ID, Stage: DriveStagePreflight,
		Cause: "the preflight failed", Quiet: true, Sentence: fmt.Sprintf("%s %s: the preflight failed in the drive's own checkout of %s", runID, lane.ID, shortSHA(lane.HeadSHA))})
}

// heldWhy is an error's reason as a hold says it: a refusal's reason alone,
// any other error's text.
func heldWhy(err error) string {
	if r, ok := heldStopOf(err); ok {
		return r.Reason
	}
	if r, ok := AsRefusal(err); ok {
		return r.Reason
	}
	return fsutil.RedactHome(err.Error())
}
