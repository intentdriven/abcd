package loop

// restart.go restarts a lane whose implementer is gone (iss-2610080620372731,
// the product thinker's interview of 2026-10-09): an agent that died when the
// network or the model service dropped, or one that yielded mid-task on a
// network failure, handing back a `NETWORK: <cmd>` line and no receipt. The
// lane restarts as a FRESH agent from its last commit. What the gone agent
// left uncommitted is saved aside for the product thinker's review and never
// built on: the run record names where it is, and the implementer's brief does
// not.
//
// The order is what makes it safe. Everything uncommitted (staged, unstaged and
// untracked, not ignored) is captured through a scratch index, so the lane's
// own index is never touched; the patch is proved to apply to the lane's head,
// again on a scratch index and never the working tree; only then is it saved
// aside and the lane's worktree reset to its head and cleaned. A patch that
// does not prove out refuses the restart with nothing changed, because a reset
// after a save that cannot be replayed would lose the work, and so does a
// change to a tracked file that the staging leaves out, as it does one outside
// a sparse checkout's set, and, in a sparse one, a change that only the lane's
// own index holds, on no disk. Before anything the gone agent left is taken
// away a second look is made: at the worktree, where it is to be reset, for a
// commit or a change since the first, and at the partial receipt's path, for one
// that changed, went or appeared. Either refuses with everything left as it is;
// this shortens the gap and does not close it, since what is written after the
// second look is still lost. The reset runs in
// the lane's worktree alone, at the path the loop derives for the lane, never
// at a path the state file merely names. A restart is refused while the run has
// an outage, open or given up: a fresh agent started into the same outage dies
// the same way.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The aside a restart saves, under the lane's directory of the run:
// <lane-dir>/aside/<UTC stamp>/.
const (
	AsideDirName   = "aside"
	AsideFileName  = "aside.json"
	AsidePatchName = "changes.patch"
)

// The reasons a restart records.
const (
	WhyDied       = "agent died"
	whyYieldedPre = "agent yielded: "
	// NetworkLinePrefix opens the line an agent yielding on a network failure
	// hands back.
	NetworkLinePrefix = "NETWORK:"
)

// stageRestart is the refusal stage and the record entry's stage.
const stageRestart = "restart"

const (
	// asideStampLayout names an aside by the second it was saved, in UTC.
	asideStampLayout = "20060102T150405Z"
	// maxAsidePatchBytes bounds the patch: a larger one is refused rather than
	// saved cut short, since a truncated patch replays as a wrong one.
	maxAsidePatchBytes = 64 << 20
	// maxPartialReceiptBytes bounds the partial receipt copied aside.
	maxPartialReceiptBytes = 1 << 20
	// maxYieldBytes bounds the NETWORK: line a yield names.
	maxYieldBytes = 512
	// maxAsidesPerSecond bounds the asides one lane takes in one second.
	maxAsidesPerSecond = 9
)

// RestartAside is what a restart saved aside, as aside.json holds it.
type RestartAside struct {
	RunID string    `json:"run_id"`
	Lane  string    `json:"lane"`
	At    time.Time `json:"at"`
	// Path is the aside's directory, relative to the checkout root.
	Path string `json:"path"`
	// Head is the lane's last commit, the one the patch applies to and the one
	// the fresh agent starts from.
	Head string `json:"head"`
	// Files are the paths the patch changes; empty when nothing was left
	// uncommitted, and Patch is then empty too.
	Files []string `json:"files"`
	Patch string   `json:"patch,omitempty"`
	// Why is WhyDied, or "agent yielded: NETWORK: <cmd>".
	Why string `json:"why"`
	// Receipt is the partial receipt copied aside, by its name there; empty
	// when the gone agent wrote none.
	Receipt string `json:"receipt,omitempty"`
}

// RestartResult is what restartLane returns: the lane's step result, re-telling
// the implementer await, and the aside.
type RestartResult struct {
	StepResult
	Aside RestartAside `json:"aside"`
}

// checkAsidePatch proves a patch applies to the worktree's HEAD without
// touching the worktree or its index. Tests replace it to stand for a patch
// git will not apply.
var checkAsidePatch = applyCheck

// applyCheck is `git apply --check --cached` of patch on a scratch index read
// from the worktree's HEAD.
func applyCheck(worktree, patch string) error {
	tmp, err := os.MkdirTemp("", "abcd-restart-check-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	index := filepath.Join(tmp, "index")
	if _, err := gitutil.RunWithIndex(worktree, index, 4096, "read-tree", "HEAD"); err != nil {
		return err
	}
	_, err = gitutil.RunWithIndex(worktree, index, 4096, "apply", "--check", "--cached", "--", patch)
	return err
}

// whyOf reads the restart's reason: WhyDied when no yield is named, and
// otherwise the agent's NETWORK: line, which must be one line naming a command.
func whyOf(yielded string) (string, error) {
	remedy := "pass the agent's own line, `" + NetworkLinePrefix + " <cmd>`, or no --yielded for an agent that died; nothing was changed"
	if yielded == "" {
		return WhyDied, nil
	}
	line := strings.TrimSpace(yielded)
	if line == "" {
		// A blank yield names nothing: never read it as a death.
		return "", refuse(stageRestart, "", "", "the yield is blank", remedy)
	}
	if len(line) > maxYieldBytes {
		return "", refuse(stageRestart, "", "", fmt.Sprintf("the yield is %d bytes, over %d", len(line), maxYieldBytes), remedy)
	}
	if strings.ContainsFunc(line, unicode.IsControl) {
		return "", refuse(stageRestart, "", "", "the yield is not one line of text", remedy)
	}
	cmd, ok := strings.CutPrefix(line, NetworkLinePrefix)
	if !ok || strings.TrimSpace(cmd) == "" {
		return "", refuse(stageRestart, "", "", "a restart after a yield takes the agent's "+NetworkLinePrefix+" line naming the command the network failed", remedy)
	}
	return whyYieldedPre + NetworkLinePrefix + " " + strings.TrimSpace(cmd), nil
}

// restartWorktree is the worktree the loop derives for the lane, refusing a
// lane whose state names any other path or branch: the reset runs only where
// the loop itself made the lane. The path is the one derivedLaneWorktree
// answers for every stage; the restart also holds the branch to the loop's.
func restartWorktree(repoRoot, runID string, lane Lane) (LaneWorktree, error) {
	lw, err := derivedLaneWorktree(repoRoot, runID, lane, string(stageRestart))
	if err != nil {
		return LaneWorktree{}, err
	}
	if lane.Branch != lw.Branch {
		return LaneWorktree{}, refuse(stageRestart, "", lane.ID,
			fmt.Sprintf("the state names %s's worktree as %s on %s, not the loop's own %s on %s, so nothing there is saved or reset",
				lane.ID, fsutil.RedactHome(lane.Worktree), lane.Branch, fsutil.RedactHome(lw.Path), lw.Branch),
			"restore the run's state file; nothing was changed")
	}
	if !fsutil.IsRealDir(lw.Path) {
		return LaneWorktree{}, refuse(stageRestart, "", lane.ID, fmt.Sprintf("%s's worktree %s is not a real directory", lane.ID, fsutil.RedactHome(lw.Path)),
			"restore the lane's worktree, or discard the run; nothing was changed")
	}
	ref, err := gitutil.Run(lw.Path, "symbolic-ref", "--quiet", "HEAD")
	if err != nil || ref != "refs/heads/"+lw.Branch {
		return LaneWorktree{}, refuse(stageRestart, "", lane.ID, fmt.Sprintf("%s's worktree is not on its branch %s", lane.ID, lw.Branch),
			"check the lane's branch out in its worktree again; nothing was changed")
	}
	return lw, nil
}

// snapshot captures everything uncommitted in worktree, against head, through
// a scratch index in tmp: the binary patch and the paths it changes. The
// worktree's own index is never written. The working tree is staged as the
// person's own git stages it (pickGitIndex): through the clean filters and
// ignore files their global config names, so a file a filter smudged and the
// agent never touched is not uncommitted work, and a file their global ignore
// names is neither saved aside nor, by the clean that follows, deleted
// (iss-2610111729375108). The patch itself is read from the index alone,
// isolated. A change to a tracked file that the staging left out is in no
// patch, so it refuses the snapshot (*unheldChanges); so does, in a sparse
// checkout, a change that only the worktree's own index holds
// (*indexOnlyChanges), which is read and never written. It also returns what
// stood at each path the patch names, taken after the staging and before that
// comparison, so that no change between the two reads goes unseen: one made
// after the record differs from it at the second look (untouched), and one made
// before it is listed by the comparison, or, for a path gone or back, which the
// comparison leaves out, by goneOrBack.
func snapshot(worktree, head, tmp string) ([]byte, []string, map[string]fileRecord, error) {
	fail := func(err error) ([]byte, []string, map[string]fileRecord, error) { return nil, nil, nil, err }
	index := filepath.Join(tmp, "index")
	if _, err := gitutil.RunWithIndex(worktree, index, 4096, "read-tree", head); err != nil {
		return fail(err)
	}
	if _, err := addAllGitIndex(worktree, index); err != nil {
		return fail(err)
	}
	afterStaging()
	names, err := gitutil.RunWithIndex(worktree, index, maxAsidePatchBytes,
		"diff", "--cached", "--name-only", "-z", "--no-renames", head, "--")
	if err != nil {
		return fail(err)
	}
	files := nulFields(string(names))
	slices.Sort(files)
	records, err := recordFiles(worktree, files)
	if err != nil {
		return fail(err)
	}
	moved, err := goneOrBack(worktree, index, head, files, records)
	if err != nil {
		return fail(err)
	}
	if len(moved) > 0 {
		return fail(&unheldChanges{paths: moved})
	}
	sparse, err := sparseCheckout(worktree)
	if err != nil {
		return fail(err)
	}
	unheld, err := unstagedTracked(worktree, index)
	if err != nil {
		return fail(err)
	}
	if len(unheld) > 0 {
		return fail(&unheldChanges{paths: unheld, sparse: sparse})
	}
	if sparse {
		only, err := indexOnly(worktree, head, files)
		if err != nil {
			return fail(err)
		}
		if len(only) > 0 {
			return fail(&indexOnlyChanges{paths: only})
		}
	}
	patch, err := gitutil.RunWithIndex(worktree, index, maxAsidePatchBytes,
		"diff", "--cached", "--binary", "--full-index", "--no-renames", "--no-ext-diff", "--no-textconv", "--no-color", head, "--")
	if err != nil {
		return fail(err)
	}
	return patch, files, records, nil
}

// afterStaging runs between a snapshot's staging and its reads of the working
// tree; a test stands in here for a process writing while they are made.
var afterStaging = func() {}

// nulFields are the fields of git's NUL-terminated output, never nil.
func nulFields(out string) []string {
	fields := []string{}
	for _, f := range strings.Split(out, "\x00") {
		if f != "" {
			fields = append(fields, f)
		}
	}
	return fields
}

// sparseCheckout reports whether core.sparseCheckout is true for the worktree,
// read as the staging reads its settings.
func sparseCheckout(worktree string) (bool, error) {
	out, err := pickGit(worktree, "config", "--type=bool", "--default=false", "--get", "core.sparseCheckout")
	return strings.TrimSpace(out) == "true", err
}

// indexOnly is each path the worktree's own index holds a change to, against
// head, that the snapshot's files do not name and at which nothing stands on
// the disk: the reset would drop the change and no patch holds it. Only a
// sparse checkout is asked, where a file can be staged and off the disk; in an
// ordinary one a file added and deleted again reads the same, and is nothing to
// keep.
func indexOnly(worktree, head string, files []string) ([]string, error) {
	out, err := pickGitAsStored(worktree, "--no-optional-locks", "diff", "--cached", "--name-only", "-z", "--no-renames",
		"--no-ext-diff", "--no-textconv", head, "--")
	if err != nil {
		return nil, err
	}
	var only []string
	for _, f := range nulFields(out) {
		if _, held := slices.BinarySearch(files, f); held {
			continue
		}
		fi, err := standsAt(worktree, f)
		if err != nil {
			return nil, err
		}
		if fi == nil {
			only = append(only, f)
		}
	}
	return only, nil
}

// goneOrBack is each path of the patch that no longer stands as the staging
// read it: one the scratch index holds with nothing on the disk, and one it
// stages as deleted with a file there again. unstagedTracked leaves both out,
// and two records taken afterwards would agree, so no second look would see
// either.
func goneOrBack(worktree, index, head string, files []string, records map[string]fileRecord) ([]string, error) {
	out, err := gitutil.RunWithIndex(worktree, index, maxAsidePatchBytes,
		"diff", "--cached", "--name-only", "-z", "--no-renames", "--diff-filter=D", head, "--")
	if err != nil {
		return nil, err
	}
	deleted := nulFields(string(out))
	slices.Sort(deleted)
	var moved []string
	for _, f := range files {
		r := records[f]
		_, stagedGone := slices.BinarySearch(deleted, f)
		// A deleted file whose path is now a directory is a deletion still.
		if stagedGone != r.absent && !(stagedGone && r.mode.IsDir()) {
			moved = append(moved, f)
		}
	}
	return moved, nil
}

// standsAt is what stands at f under worktree as git sees it: nil where nothing
// does, and where a parent of f is not a directory, a link to one included.
func standsAt(worktree, f string) (os.FileInfo, error) {
	at := worktree
	parts := strings.Split(f, "/")
	for i, part := range parts {
		at = filepath.Join(at, part)
		fi, err := os.Lstat(at)
		switch {
		case errors.Is(err, os.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
			return nil, nil
		case err != nil:
			return nil, err
		case i == len(parts)-1:
			return fi, nil
		case !fi.IsDir():
			return nil, nil
		}
	}
	return nil, nil
}

// fileRecord is what stood at one path: nothing, or its mode, size,
// modification time, inode and status-change time.
type fileRecord struct {
	absent      bool
	mode        os.FileMode
	size, mtime int64
	inode       uint64
	ctime       int64
}

// recordFiles records what stands at each of files under worktree.
func recordFiles(worktree string, files []string) (map[string]fileRecord, error) {
	records := make(map[string]fileRecord, len(files))
	for _, f := range files {
		fi, err := standsAt(worktree, f)
		if err != nil {
			return nil, err
		}
		if fi == nil {
			records[f] = fileRecord{absent: true}
			continue
		}
		r := fileRecord{mode: fi.Mode(), size: fi.Size(), mtime: fi.ModTime().UnixNano()}
		if st, ok := fi.Sys().(*syscall.Stat_t); ok {
			r.inode, r.ctime = st.Ino, ctimeOf(st)
		}
		records[f] = r
	}
	return records, nil
}

// untouched reports that nobody touched any of files between two reads: each is
// a regular file or a link with the same record both times, or absent both
// times. A directory (a submodule) is neither, so it never counts. It answers
// where the two patches differ and the files may not: a clean filter that gives
// another answer each time does that to a file nobody wrote.
func untouched(files []string, first, second map[string]fileRecord) bool {
	for _, f := range files {
		a, ok := first[f]
		b, also := second[f]
		switch {
		case !ok || !also || a != b:
			return false
		case !a.absent && !a.mode.IsRegular() && a.mode&os.ModeSymlink == 0:
			return false
		}
	}
	return true
}

// unstagedTracked is each tracked file whose content or mode in worktree is not
// what the scratch index at index holds, once the whole working tree has been
// staged into it: git add leaves a changed file outside a sparse checkout's set
// out without an error. The comparison reads the files as the staging did
// (pickGitIndex, so through the person's clean filters), and never the
// worktree's own index. A deletion is not listed, since a file the sparse set
// leaves off the disk reads as one. diff.autoRefreshIndex is pinned on: with a
// person's "false", a file the staging skipped and nothing changed would be
// listed.
func unstagedTracked(worktree, index string) ([]string, error) {
	out, err := pickGitIndex(worktree, index, "-c", "diff.autoRefreshIndex=true",
		"diff", "--name-only", "-z", "--diff-filter=d", "--no-renames", "--ignore-submodules=dirty",
		"--no-ext-diff", "--no-textconv", "--")
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, p := range strings.Split(out, "\x00") {
		if p != "" {
			paths = append(paths, p)
		}
	}
	return paths, nil
}

// unheldChanges is a snapshot refused because the worktree holds a change to a
// tracked file that the scratch index does not. In a sparse checkout the
// staging left the file out; in an ordinary one it changed while it was read.
type unheldChanges struct {
	paths  []string
	sparse bool
}

func (e *unheldChanges) Error() string {
	if !e.sparse {
		return fmt.Sprintf("%d tracked file(s) (%s) changed while they were read", len(e.paths), quotedPaths(e.paths))
	}
	return fmt.Sprintf("the save aside does not hold the change to %d tracked file(s) (%s)", len(e.paths), quotedPaths(e.paths))
}

// indexOnlyChanges is a snapshot refused because only the worktree's own index
// holds a change (indexOnly).
type indexOnlyChanges struct{ paths []string }

func (e *indexOnlyChanges) Error() string {
	return fmt.Sprintf("the lane's own index holds a change to %d file(s) (%s) that no file on the disk holds", len(e.paths), quotedPaths(e.paths))
}

// quotedPaths names the first few paths, each bounded, with the home folder
// redacted, and quoted, since a file's name is the repository's text.
func quotedPaths(paths []string) string {
	var named []string
	for i, p := range paths {
		if i == maxNamedUnsaved {
			named = append(named, fmt.Sprintf("and %d more", len(paths)-i))
			break
		}
		named = append(named, fmt.Sprintf("%q", bounded(p, maxNamedShown)))
	}
	return strings.Join(named, ", ")
}

// restartLane restarts a lane whose implementer died, or yielded on a network
// failure (yielded is then its `NETWORK: <cmd>` line): what the agent left
// uncommitted is saved aside under the lane's directory, the lane's worktree
// is reset to its last commit and cleaned, the run record names the aside, and
// the implementer await is re-told so the lead starts a fresh agent from the
// same brief. An await a rate-limit checkpoint kept and marked (ratelimit.go),
// a validator's included, is re-told the same way: a validator edits nothing
// and may share the worktree with its round, so only its partial return is
// saved aside and the worktree is not touched, and a validator of the round
// that is out unmarked is left alone. It is refused, changing nothing, while
// the run has an outage (open or given up), for a blank yield, for a lane with
// neither an implementer out nor an await a rate limit kept, for a lane whose
// worktree is not the one the loop derives for it, and when the saved patch
// would not apply to the lane's head.
func restartLane(repoRoot, runID, laneID, yielded string, o Options) (RestartResult, error) {
	res, _, err := restart(repoRoot, runID, laneID, yielded, o)
	return res, err
}

// RestartDrive is restartLane under the run's routes (iss-2611012047534449): a
// re-told role routed to a runner, by the configuration or a --route, is
// started on its runner at once, as a held role is retried
// (runner_pause.go), rather than re-told to the host; one the runner fails
// to start pauses the lane. A --route for a role the restart does not re-tell
// is refused before anything is changed. With rs.Config nil, or in an
// auto-plan run, it is restartLane. The first routed role re-told is started; any
// other is retried by a later step.
func RestartDrive(ctx context.Context, repoRoot, runID, laneID, yielded string, steps Stages, o Options, rs Runners) (RestartResult, error) {
	if rs.Config != nil {
		if over := rs.Config.FlagRoutes(); len(over) > 0 {
			st, err := ReadState(repoRoot, runID)
			if err != nil {
				return RestartResult{}, err
			}
			told := map[string]bool{}
			for _, l := range st.Lanes {
				for _, a := range l.Awaits {
					if l.ID == laneID && (a.Role == RoleImplementer || a.Kept != "") {
						told[a.Role] = true
					}
				}
			}
			for role, text := range over {
				if !told[role] {
					return RestartResult{}, refuse(StageRoute, "", laneID,
						fmt.Sprintf("--route %s routes the %s, and the restart of %s re-tells no %s", text, role, laneID, role),
						"run the restart without that --route; nothing was changed")
				}
			}
		}
	}
	res, told, err := restart(repoRoot, runID, laneID, yielded, o)
	if err != nil || rs.Config == nil {
		return res, err
	}
	restartGap(repoRoot, runID)
	st, err := ReadState(repoRoot, runID)
	if err != nil || st.autoPlanning() {
		return res, err
	}
	for _, aw := range told {
		route := rs.Config.RouteFor(aw.Role)
		if route.Runner == runner.Host || toolsFor(aw.Role) == nil {
			continue
		}
		if st.NextEligibleAt != nil && o.now().Before(*st.NextEligibleAt) {
			res.Next = fmt.Sprintf("the %s is routed to %s, and the run is paused until %s: the first `abcd implement step` after it starts the runner for it; do not start an agent for it",
				aw.Role, route.Runner, st.NextEligibleAt.UTC().Format(time.RFC3339))
			res.Awaiting = nil
			return res, nil
		}
		why := "restarted from its last commit with a route in force"
		if text := route.Override(); text != "" {
			why += " (--route " + text + ")"
		}
		r, err := dispatchAwait(ctx, repoRoot, runID, steps, o, rs, laneID, aw, why, res.StepResult, true)
		if errors.Is(err, errClaimed) {
			// A peer's step retried the role between the restart's write
			// and this claim: its runner has it, so the host is handed
			// nothing, as Drive answers the same moment.
			res.Awaiting = nil
			res.Next = fmt.Sprintf("another `abcd implement step` started the runner for %s's %s; run `abcd implement step` once it has finished", laneID, aw.Role)
			return res, nil
		}
		res.StepResult = r
		return res, err
	}
	return res, nil
}

// restartGap runs between a restart's write and RestartDrive's dispatch,
// where a peer's step may claim the re-told role; a test stands in for that
// peer here.
var restartGap = func(repoRoot, runID string) {}

// restart is restartLane, also returning the awaits it re-told.
func restart(repoRoot, runID, laneID, yielded string, o Options) (RestartResult, []Await, error) {
	if err := markedRefusal(repoRoot, runID, o); err != nil {
		return RestartResult{}, nil, err
	}
	why, err := whyOf(yielded)
	if err != nil {
		return RestartResult{}, nil, err
	}
	// A restart tells a fresh agent to start, so a stop refuses it first.
	if _, err := stopCheck(repoRoot, runID, DefaultStages(), o); err != nil {
		return RestartResult{}, nil, err
	}
	afterStopCheck()
	var res RestartResult
	var retold []Await
	var afterAccept *pendingAccept
	err = saveRun(repoRoot, runID, o, func(root *os.Root, st *State) (bool, error) {
		// A stop may have come since the check: under the lock it re-tells no one.
		if c, err := readControl(root, runID); err != nil {
			return false, err
		} else if c.Stop != nil {
			return false, stopRefusal(runID, *c.Stop)
		}
		i := slices.IndexFunc(st.Lanes, func(l Lane) bool { return l.ID == laneID })
		if i < 0 {
			return false, refuse(stageRestart, "", "", fmt.Sprintf("%s has no lane of the name given (%s)", st.RunID, termsafe.DescribeRefused(laneID)),
				"name a lane `abcd implement status` lists; nothing was changed")
		}
		lane := st.Lanes[i]
		if err := outageOpen(repoRoot, laneID); err != nil {
			return false, err
		}
		var gone []int
		for k, a := range lane.Awaits {
			if a.Role == RoleImplementer || a.Kept != "" {
				gone = append(gone, k)
			}
		}
		if len(gone) == 0 {
			return false, refuse(stageRestart, "", laneID,
				fmt.Sprintf("%s has no implementer out and no await a rate limit kept (it is at %s), so there is no gone agent to restart", laneID, lane.Stage),
				"run `abcd implement step` to take the lane's next stage; nothing was changed")
		}
		now := o.now()
		// Proving and saving the asides and the reset run git in the lane's
		// worktree: the run tripwire is checked first, or, with
		// --accept-config-change, the acceptance is carried to this save.
		pa, err := tripOrAccept(repoRoot, root, *st, o)
		if err != nil {
			if r, ok := AsRefusal(err); ok {
				r.Lane = laneID
			}
			return false, err
		}
		lane.Awaits = slices.Clone(lane.Awaits)
		// Every gone await is proved before anything is saved, so a proof
		// refused on any one of them leaves every aside unwritten and every
		// partial receipt where its agent wrote it. A second look refused at a
		// later await (saveAside) leaves the earlier ones' asides saved and
		// their receipts moved there, with the run's state unwritten, so that
		// refusal names them (afterEarlierAsides).
		proved := make([]provedAside, len(gone))
		for n, k := range gone {
			aw := lane.Awaits[k]
			p, err := proveAside(repoRoot, root, st.RunID, lane, aw, aw.Role == RoleImplementer)
			if err != nil {
				return false, err
			}
			proved[n] = p
		}
		var told []Await
		var earlier []string
		for n, k := range gone {
			aw := lane.Awaits[k]
			aside, err := saveAside(repoRoot, root, st.RunID, laneID, aw, proved[n], why, now)
			if err != nil {
				return false, afterEarlierAsides(err, earlier)
			}
			if aside.Receipt != "" {
				earlier = append(earlier, fmt.Sprintf("the aside at %s, saved before this, holds the %s's partial return, which has left its path", aside.Path, aw.Role))
			} else {
				earlier = append(earlier, fmt.Sprintf("the aside at %s was saved before this for the %s, which left no partial return", aside.Path, aw.Role))
			}
			if told == nil {
				res.Aside = aside
			}
			// The fresh agent's return is its own: no answer a route placed
			// for the gone one stays recorded on the await, nor a pause or
			// a claim of a runner that started it.
			aw.Since, aw.Kept, aw.Answered, aw.Paused, aw.Running = now, "", nil, nil, nil
			lane.Awaits[k] = aw
			told = append(told, aw)
			saved := "nothing was left uncommitted"
			if len(aside.Files) > 0 {
				saved = fmt.Sprintf("%d uncommitted file(s) saved aside for review at %s", len(aside.Files), aside.Path)
			}
			if aside.Receipt != "" {
				saved += ", with its partial receipt"
			}
			st.Record = append(st.Record, Entry{At: now, Lane: laneID, Stage: stageRestart,
				Note: fmt.Sprintf("restarted %s's %s from its last commit %s (%s): %s (aside %s); a fresh %s takes the brief again",
					laneID, aw.Role, shortSHA(aside.Head), why, saved, aside.Path, aw.Role)})
		}
		st.Lanes[i] = lane
		st.UpdatedAt = now
		accepted := pa.apply(st, now)
		afterAccept = pa
		res.StepResult = laneResult(*st, lane, "", &told[0])
		res.AcceptedConfigChange = accepted
		if len(told) > 1 {
			moves := make([]string, len(told))
			for n, a := range told {
				moves[n] = handedMove(a, roundTier(lane, a))
			}
			res.Next = strings.Join(moves, "; and ")
		}
		retold = told
		return true, nil
	})
	if err == nil {
		err = afterAccept.failed()
	}
	return res, retold, err
}

// What a refusal that changed nothing ends its reason and its remedy with.
const (
	unchangedReason = " and nothing was changed"
	unchangedRemedy = "; nothing was changed"
)

// afterEarlierAsides is err, a save aside's refusal at a later await, naming
// each aside already saved for the earlier ones (earlier, a clause each). Those
// stay saved, so the refusal no longer says that nothing was changed.
func afterEarlierAsides(err error, earlier []string) error {
	if len(earlier) == 0 {
		return err
	}
	said := strings.Join(earlier, "; ")
	r, ok := AsRefusal(err)
	if !ok {
		return fmt.Errorf("%w; %s", err, said)
	}
	out := *r
	out.Reason = strings.TrimSuffix(r.Reason, unchangedReason) + "; " + said
	out.Remedy = strings.TrimSuffix(r.Remedy, unchangedRemedy)
	return &out
}

// provedAside is what proveAside read of a gone agent's leavings, for
// saveAside to write: the lane's worktree and the commit it is reset to (reset
// is false for a validator, whose worktree is not touched), the uncommitted
// work's patch and files, and the partial receipt with its file name.
type provedAside struct {
	reset       bool
	lw          LaneWorktree
	head        string
	patch       []byte
	files       []string
	records     map[string]fileRecord
	partial     []byte
	receiptName string
}

// proveAside reads, and writes nothing of, what the gone agent of aw left:
// with reset, everything uncommitted in the lane's worktree, proved to apply
// to the lane's last commit; and, either way, the partial receipt at the
// await's path. Without reset (a validator, who edits nothing and may share
// the worktree with the round's others) the worktree is not read, and the head
// is the one the lane's state names. A refusal changes nothing.
func proveAside(repoRoot string, root *os.Root, runID string, lane Lane, aw Await, reset bool) (provedAside, error) {
	laneID := lane.ID
	if err := laneOwnReceipt(repoRoot, runID, laneID, aw.Receipt); err != nil {
		return provedAside{}, err
	}
	p := provedAside{reset: reset, head: lane.HeadSHA, files: []string{}}
	if reset {
		if err := proveLaneWork(repoRoot, runID, lane, &p); err != nil {
			return provedAside{}, err
		}
	}

	data, err := localtier.ReadInRoot(root, aw.Receipt, maxPartialReceiptBytes)
	if rf := tierRefusal(stageRestart, laneID, err); rf != nil {
		return provedAside{}, rf
	}
	switch {
	case err == nil:
		p.partial, p.receiptName = data, filepath.Base(aw.Receipt)
	case !errors.Is(err, os.ErrNotExist):
		return provedAside{}, refuse(stageRestart, "", laneID, fmt.Sprintf("the partial receipt at %q cannot be read: ", fsutil.RedactHome(aw.Receipt))+fsutil.RedactHome(err.Error()),
			"move it out of the lane's directory yourself, then run `abcd implement step --restart "+laneID+"` again; nothing was changed")
	}
	return p, nil
}

// proveLaneWork is proveAside's worktree half: everything uncommitted in the
// lane's worktree, proved to apply to the lane's last commit, read into p. A stop
// that finds a lane with no await calls it alone. A refusal changes nothing.
func proveLaneWork(repoRoot, runID string, lane Lane, p *provedAside) error {
	laneID := lane.ID
	var err error
	if p.lw, err = restartWorktree(repoRoot, runID, lane); err != nil {
		return err
	}
	p.head, err = gitutil.Run(p.lw.Path, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	if err != nil || !gitutil.IsFullSHA(p.head) {
		return fmt.Errorf("resolving %s's last commit: %v", laneID, err)
	}
	tmp, err := os.MkdirTemp("", "abcd-restart-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	p.patch, p.files, p.records, err = snapshot(p.lw.Path, p.head, tmp)
	var unheld *unheldChanges
	var only *indexOnlyChanges
	again := ", then run `abcd implement step --restart " + laneID + "` again" + unchangedRemedy
	switch {
	case errors.As(err, &unheld) && unheld.sparse:
		return refuse(stageRestart, "", laneID,
			unheld.Error()+", as git leaves a file outside a sparse checkout's set out of what it stages, and a reset would drop such a change, so nothing is saved or reset",
			"save those files by hand and put them back as the last commit has them, or widen the sparse checkout of the lane's worktree to take them in"+again)
	case errors.As(err, &unheld):
		return refuse(stageRestart, "", laneID, unheld.Error()+", so nothing is saved or reset",
			"see what still writes in the lane's worktree"+again)
	case errors.As(err, &only):
		return refuse(stageRestart, "", laneID, only.Error()+", and a reset would drop it, so nothing is saved or reset",
			"widen the sparse checkout of the lane's worktree so that those files are on the disk, or save them by hand and unstage them"+again)
	}
	if err != nil {
		return refuse(stageRestart, "", laneID, "git could not capture the lane's uncommitted work: "+fsutil.RedactHome(err.Error()),
			"settle what git reports in the lane's worktree, then run `abcd implement step --restart "+laneID+"` again; nothing was changed")
	}
	if len(p.patch) > 0 {
		tmpPatch := filepath.Join(tmp, AsidePatchName)
		if err := os.WriteFile(tmpPatch, p.patch, filePerm); err != nil {
			return err
		}
		if err := checkAsidePatch(p.lw.Path, tmpPatch); err != nil {
			return refuse(stageRestart, "", laneID,
				"the uncommitted work's patch does not apply to the lane's last commit "+shortSHA(p.head)+", so it is not saved and the worktree is not reset: "+fsutil.RedactHome(err.Error()),
				"save the lane's uncommitted work by hand, then run `abcd implement step --restart "+laneID+"` again; nothing was changed")
		}
	}
	return nil
}

// saveAside saves aside what proveAside read of the gone agent of aw: the
// uncommitted work's patch, after which, with reset, the lane's worktree is
// reset to its last commit and cleaned; and, either way, the partial receipt,
// which leaves the await's path. The aside is a directory under the lane's
// directory of the run, named by the UTC second, its aside.json naming the
// head, the files and why. Before the partial receipt is removed or the
// worktree reset, a second look is made: with reset, at the worktree
// (lookAgain), and, either way, at the await's receipt path
// (receiptLookAgain); an await with no path has nothing to read there. Where
// either no longer stands as it was saved, or cannot be read, the save is
// refused with the worktree, the branch and the receipt's path left as they
// are. The aside it wrote is removed (discardAside) only where everything in it
// still stands as it was first read (stillStands); otherwise, or where it cannot
// be removed, the refusal names it as an earlier copy. A refusal where git
// cannot reset the worktree always names it, since work may be gone from there.
func saveAside(repoRoot string, root *os.Root, runID, laneID string, aw Await, p provedAside, why string, now time.Time) (RestartAside, error) {
	head, patch, partial, receiptName := p.head, p.patch, p.partial, p.receiptName
	laneDir, err := laneRel(runID, laneID, stageRestart)
	if err != nil {
		return RestartAside{}, err
	}
	parent := laneDir + "/" + AsideDirName
	if err := fsutil.EnsureRealDirAll(repoRoot, parent, dirPerm); err != nil {
		return RestartAside{}, err
	}
	dir, err := asideDir(root, parent, now)
	if err != nil {
		return RestartAside{}, err
	}
	aside := RestartAside{RunID: runID, Lane: laneID, At: now, Path: dir, Head: head, Files: p.files, Why: why, Receipt: receiptName}
	// wrote names each file this call writes into dir, which is its own.
	var wrote []string
	if len(patch) > 0 {
		aside.Patch = AsidePatchName
		wrote = append(wrote, AsidePatchName)
		if err := fsutil.WriteFileAtomicInRoot(root, dir+"/"+AsidePatchName, patch, filePerm); err != nil {
			return RestartAside{}, err
		}
	}
	if partial != nil {
		wrote = append(wrote, receiptName)
		if err := fsutil.WriteFileAtomicInRoot(root, dir+"/"+receiptName, partial, filePerm); err != nil {
			return RestartAside{}, err
		}
	}
	meta, err := json.MarshalIndent(aside, "", "  ")
	if err != nil {
		return RestartAside{}, err
	}
	wrote = append(wrote, AsideFileName)
	if err := fsutil.WriteFileAtomicInRoot(root, dir+"/"+AsideFileName, append(meta, '\n'), filePerm); err != nil {
		return RestartAside{}, err
	}
	// Work written or committed since the first read is in no aside, so what
	// is about to be taken away is looked at again. This shortens that gap and
	// does not close it: what is written after this second look is still lost.
	beforeSecondLook()
	changed := func(looked, writes string, err error) error {
		said := looked + ", and " + fsutil.RedactHome(err.Error()) + ", so the worktree, the branch and the partial receipt are left as they are"
		remedy := "see what still writes " + writes + ", then run `abcd implement step --restart " + laneID + "` again"
		if stillStands(repoRoot, root, runID, laneID, aw.Receipt, p) && discardAside(root, dir, wrote) {
			return refuse(stageRestart, "", laneID, said+unchangedReason, remedy+unchangedRemedy)
		}
		return refuse(stageRestart, "", laneID, said+"; the aside at "+dir+" is an earlier copy", remedy)
	}
	if p.reset {
		if err := lookAgain(p); err != nil {
			return RestartAside{}, changed("the lane's worktree was read again before its reset", "in the lane's worktree", err)
		}
	}
	if err := receiptLookAgain(repoRoot, root, runID, laneID, aw.Receipt, partial); err != nil {
		return RestartAside{}, changed("the partial receipt's path was read again before anything was removed", "at that path", err)
	}
	// The partial receipt leaves the await's path, so the fresh agent
	// finds none there and nothing of the gone one's is handed back.
	if partial != nil {
		if err := root.Remove(aw.Receipt); err != nil && !errors.Is(err, os.ErrNotExist) {
			return RestartAside{}, err
		}
	}
	if !p.reset {
		return aside, nil
	}

	// Saved and proved: only now is the lane's own worktree reset and
	// cleaned, as the person's own git resets and cleans it. The reset
	// (resetLaneTree) runs the repository's reference-transaction and
	// post-index-change hooks, bounded, and writes the files their global
	// filters smudge; the clean (pickGit) runs no hook, and keeps what their
	// global ignore names, which the snapshot did not save.
	err = resetLaneTree(p.lw.Path, head)
	if err == nil {
		_, err = pickGit(p.lw.Path, "clean", "-f", "-d", "--quiet", "--")
	}
	if err != nil {
		return RestartAside{}, refuse(stageRestart, "", laneID,
			"the uncommitted work is saved aside at "+dir+", but git could not reset the lane's worktree: "+fsutil.RedactHome(err.Error()),
			"settle what git reports in the lane's worktree, then run `abcd implement step --restart "+laneID+"` again")
	}
	return aside, nil
}

// beforeSecondLook runs between a save aside's writes and its second look; a
// test stands in here for a process still writing what was just saved.
var beforeSecondLook = func() {}

// lookAgain holds the lane's worktree to what p saved of it: still on the
// lane's branch, at the last commit the patch applies to, with the same files
// uncommitted and the same patch, or, where only the patches differ, with
// none of those files touched (untouched), the patch saved first then
// standing. A commit made since is in no patch and the
// reset would drop it from the branch, and on another branch the reset would
// move that one. The error says, as a clause, what differs; a read that fails
// is an error too.
func lookAgain(p provedAside) error {
	ref, err := gitutil.Run(p.lw.Path, "symbolic-ref", "--quiet", "HEAD")
	if err != nil || ref != "refs/heads/"+p.lw.Branch {
		return fmt.Errorf("it is no longer on its branch %s", p.lw.Branch)
	}
	head, err := gitutil.Run(p.lw.Path, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	if err != nil {
		return fmt.Errorf("its last commit could not be read: %w", err)
	}
	if head != p.head {
		return fmt.Errorf("its last commit is now %s, not %s", shortSHA(head), shortSHA(p.head))
	}
	tmp, err := os.MkdirTemp("", "abcd-restart-again-")
	if err != nil {
		return fmt.Errorf("its uncommitted work could not be read: %w", err)
	}
	defer os.RemoveAll(tmp)
	patch, files, records, err := snapshot(p.lw.Path, p.head, tmp)
	var unheld *unheldChanges
	var only *indexOnlyChanges
	switch {
	case errors.As(err, &unheld), errors.As(err, &only):
		return err
	case err != nil:
		return fmt.Errorf("its uncommitted work could not be read: %w", err)
	}
	if !slices.Equal(files, p.files) || (!bytes.Equal(patch, p.patch) && !untouched(files, p.records, records)) {
		return errors.New("its uncommitted work is not what was saved")
	}
	return nil
}

// receiptLookAgain holds the await's receipt path, read as proveAside reads it,
// to partial, the bytes saved of it (nil when nothing stood there): a receipt
// changed or gone since is not what the aside holds, and one that has appeared
// would be left for the fresh agent's. An await with no receipt path has
// nothing to read. The error says, as a clause, what differs; a read that
// fails is an error too.
func receiptLookAgain(repoRoot string, root *os.Root, runID, laneID, receipt string, partial []byte) error {
	if receipt == "" {
		return nil
	}
	if err := laneOwnReceipt(repoRoot, runID, laneID, receipt); err != nil {
		if r, ok := AsRefusal(err); ok {
			return errors.New(r.Reason)
		}
		return err
	}
	data, err := localtier.ReadInRoot(root, receipt, maxPartialReceiptBytes)
	switch {
	case errors.Is(err, os.ErrNotExist):
		if partial != nil {
			return errors.New("the partial receipt saved is gone from there")
		}
	case err != nil:
		return fmt.Errorf("the partial receipt cannot be read: %w", err)
	case partial == nil:
		return errors.New("a partial receipt stands where none did when the aside was read")
	case !bytes.Equal(data, partial):
		return errors.New("the partial receipt is not what was saved")
	}
	return nil
}

// stillStands reports that everything the aside saved stands as it was first
// read: each path of the patch with the same record, compared whole, so that a
// change in place counts (untouched), and the partial receipt, where one was
// saved, with the same bytes. Only then is the aside a spare copy. Anything
// else, a read that fails and a directory (a submodule) included, keeps it, so
// a process that keeps writing a saved file can leave several copies, which is
// accepted rather than remove an only one.
func stillStands(repoRoot string, root *os.Root, runID, laneID, receipt string, p provedAside) bool {
	records, err := recordFiles(p.lw.Path, p.files)
	if err != nil || !untouched(p.files, p.records, records) {
		return false
	}
	return p.partial == nil || receiptLookAgain(repoRoot, root, runID, laneID, receipt, p.partial) == nil
}

// discardAside removes the aside at dir that this call made: the files it wrote
// there (wrote), by name, then the empty directory, never recursively. It
// reports false, leaving the aside, where the directory holds anything else or
// cannot be read, and false where a removal fails.
func discardAside(root *os.Root, dir string, wrote []string) bool {
	f, err := root.Open(dir)
	if err != nil {
		return false
	}
	names, err := f.Readdirnames(-1)
	f.Close()
	if err != nil || slices.ContainsFunc(names, func(n string) bool { return !slices.Contains(wrote, n) }) {
		return false
	}
	for _, n := range wrote {
		if err := root.Remove(dir + "/" + n); err != nil {
			return false
		}
	}
	return root.Remove(dir) == nil
}

// asideDir makes the aside's directory under parent, named by the UTC second,
// with -2, -3, … after it when a restart of the same lane already took that
// second. It is made exclusively, so no aside is ever written into another's.
func asideDir(root *os.Root, parent string, now time.Time) (string, error) {
	stamp := parent + "/" + now.UTC().Format(asideStampLayout)
	for n := 1; n <= maxAsidesPerSecond; n++ {
		dir := stamp
		if n > 1 {
			dir = fmt.Sprintf("%s-%d", stamp, n)
		}
		err := root.Mkdir(dir, dirPerm)
		if err == nil {
			return dir, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return "", err
		}
	}
	return "", contend(stageRestart, "", "", fmt.Sprintf("%d asides were saved under %s this second", maxAsidesPerSecond, parent),
		"run the restart again in a second; nothing was changed")
}

// outageOpen refuses a restart while the run has any outage in force: the
// fresh agent would meet the same lost connection. An open outage is a wait;
// one the run gave up on is a stop, since every step refuses after the give-up
// and the fresh agent starts only once the connection is back.
func outageOpen(repoRoot, laneID string) error {
	sha, err := gitutil.RootCommit(repoRoot)
	if err != nil {
		return fmt.Errorf("reading the repository's root commit to find the run's outage: %w", err)
	}
	run, err := implement.Peek(sha)
	if err != nil {
		return err
	}
	cur, err := run.Outage().Current()
	if err != nil {
		return err
	}
	if cur == nil {
		return nil
	}
	down := strings.Join(cur.Down, " and ")
	if cur.Status == implement.OutageGaveUp {
		at := "an unrecorded time"
		if cur.GaveUpAt != nil {
			at = cur.GaveUpAt.UTC().Format(time.RFC3339)
		}
		return refuse(stageRestart, "", laneID,
			fmt.Sprintf("the run gave up on its %s outage at %s and has stopped, so a fresh agent would lose its connection too", down, at),
			"once the connection is back, close the outage with `abcd implement outage clear --session <id> --reason <why>`, then restart the lane; nothing was changed")
	}
	return contend(stageRestart, "", laneID,
		fmt.Sprintf("the run's %s outage is still open (next probe at %s), so a fresh agent would lose its connection too",
			down, cur.NextProbeAt.UTC().Format(time.RFC3339)),
		"wait for a successful shared probe (`abcd implement outage probe`), or, once the connection is back, `abcd implement outage clear --session <id> --reason <why>`; then restart the lane; nothing was changed")
}

// laneOwnReceipt holds an await's receipt path to its lane's directory before
// a restart or a rate-limit checkpoint reads, copies aside and removes the file
// it names. The path comes from the run's state file, which an archive of the
// checkout can carry hand-written: one naming another file of the checkout
// (`.env`, `go.mod`) would have it moved into the lane's aside, and one naming
// a file of the lane's asides could overwrite a saved patch. So a path that is
// not a clean file of the lane's own directory outside its asides is refused,
// as derivedLaneWorktree refuses a worktree the loop did not derive. Names are
// compared folded, as a case-insensitive filesystem resolves them, and every
// directory on the way must be real, since os.Root follows a symlink that
// stays inside the checkout.
func laneOwnReceipt(repoRoot, runID, laneID, receipt string) error {
	dir, err := laneRel(runID, laneID, stageRestart)
	if err != nil {
		return err
	}
	clean := path.Clean(receipt)
	bad := clean != receipt || !fsutil.ValidRelPath(clean) || !strings.HasPrefix(clean, dir+"/")
	if !bad {
		// Names are compared folded, as a case-insensitive filesystem (the Mac's
		// default) resolves them: `ASIDE/` is the asides and `Changes.patch` the
		// saved patch there.
		parts := strings.Split(strings.TrimPrefix(clean, dir+"/"), "/")
		for _, p := range parts[:len(parts)-1] {
			bad = bad || strings.EqualFold(p, AsideDirName)
		}
		base := parts[len(parts)-1]
		bad = bad || strings.EqualFold(base, AsideFileName) || strings.EqualFold(base, AsidePatchName)
	}
	if !bad {
		// os.Root follows a symlink that stays inside the checkout, so a
		// symlinked directory inside the lane's would reach any file of it:
		// every directory on the way is proved real. A missing one is no
		// escape: there is nothing under it to read.
		if _, err := fsutil.ProbeRealDirAll(repoRoot, path.Dir(clean)); err != nil {
			bad = true
		}
	}
	if bad {
		return refuse(stageRestart, "", laneID,
			fmt.Sprintf("the run's state names %q as an await's receipt, which is not a file of the lane's own directory %s, so it is neither read nor removed", fsutil.RedactHome(receipt), dir),
			"restore the run's state file; nothing was changed")
	}
	return nil
}
