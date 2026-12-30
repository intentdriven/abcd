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
// untracked; of what git ignores, a file staged by hand alone) is captured
// through a scratch index, so the lane's own index is never written; the patch
// is proved to apply to the lane's head,
// again on a scratch index and never the working tree; only then is it saved
// aside, the lane's worktree reset to its head, and the new files the patch
// holds removed (cleanSaved), so what no patch holds stays on the disk. A patch that
// does not prove out refuses the restart with nothing changed, because a reset
// after a save that cannot be replayed would lose the work, and so does a
// change to a tracked file that the staging leaves out, as it does one outside
// a sparse checkout's set, and, in a sparse one, a change that only the lane's
// own index holds, on no disk. Before anything the gone agent left is taken
// away a second look is made: at the worktree, where it is to be reset, for a
// commit or a change since the first, and at the partial receipt's path, for one
// that changed, went or appeared. Either refuses with everything left as it is;
// this shortens the gap and does not close it: a change made after the second
// look to a file of the last commit or to a new file the patch holds is still
// lost, as are a new file then staged and a commit then made. A new file only
// written then stays on the disk, unless it is in a folder the reset replaces.
// The fresh agent's brief says how to treat what it finds in its worktree
// (standingFilesRule).
// The reset runs in the lane's worktree alone, at the path the loop derives for
// the lane, never at a path the state file merely names. A restart is refused while the run has
// an outage, open or given up: a fresh agent started into the same outage dies
// the same way.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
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
	// cleanBatchBytes bounds the path names one clean is given on its command
	// line, well under the system's limit on a command line's length.
	cleanBatchBytes = 64 << 10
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
	// The patch was made without git's replace refs, so it is checked without
	// them: under one it would meet other content.
	if _, err := gitutil.RunWithIndex(worktree, index, 4096, "--no-replace-objects", "read-tree", "HEAD"); err != nil {
		return err
	}
	_, err = gitutil.RunWithIndex(worktree, index, 4096, "--no-replace-objects", "apply", "--check", "--cached", "--", patch)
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
// a scratch index in tmp: the binary patch, the paths it changes, and staged,
// each changed entry of that index with its status, modes and blob ids, which
// the second look compares beside the patch. The worktree's own index is never
// written. The working tree is staged as the person's own git stages it
// (pickGitIndex): through the clean filters and ignore files their global
// config names, so a file a filter smudged and the agent never touched is not
// uncommitted work, and a file their global ignore names is neither saved aside
// nor, by the clean that follows, deleted (iss-2610111729375108). A file or link
// git ignores that the worktree's own index holds, staged by hand, is then
// staged from the disk too (stageOwnIgnored), since the reset deletes it. A
// change to a tracked file that the staging left out is in no patch, so it
// refuses the snapshot (*unheldChanges); so do a name in the worktree's own
// index that is no path inside it (*namesOutside), files staged in a folder the
// staging holds as one entry (*stagedBelowEntry), what no patch holds where the
// reset changes a path's kind (*inTheWayUnheld), and, in a sparse checkout, a
// change that only the worktree's own index holds (*indexOnlyChanges), which is
// read and never written. head's tree is read as it is stored, with no replace
// ref standing in.
func snapshot(worktree, head, tmp string) (patch []byte, files []string, staged string, err error) {
	index := filepath.Join(tmp, "index")
	if _, err := gitutil.RunWithIndex(worktree, index, 4096, "--no-replace-objects", "read-tree", head); err != nil {
		return nil, nil, "", err
	}
	if _, err := addAllGitIndex(worktree, index); err != nil {
		return nil, nil, "", err
	}
	if err := stageOwnIgnored(worktree, index); err != nil {
		return nil, nil, "", err
	}
	unheld, err := unstagedTracked(worktree, index)
	if err != nil {
		return nil, nil, "", err
	}
	sparse, err := sparseCheckout(worktree)
	if err != nil {
		return nil, nil, "", err
	}
	if len(unheld) > 0 {
		return nil, nil, "", &unheldChanges{paths: unheld, sparse: sparse}
	}
	diffed, err := gitutil.RunWithIndex(worktree, index, maxAsidePatchBytes,
		"--no-replace-objects", "diff", "--cached", "--binary", "--full-index", "--no-renames", "--no-ext-diff", "--no-textconv", "--no-color", head, "--")
	if err != nil {
		var capped *gitutil.OutputCapError
		if errors.As(err, &capped) {
			return nil, nil, "", &patchTooLarge{}
		}
		return nil, nil, "", err
	}
	// The raw entries are read from the index and head alone, no file. An
	// ignore setting would leave a new repository's entry out of them, one
	// inTheWay has to see.
	raw, err := gitutil.RunWithIndex(worktree, index, maxAsidePatchBytes,
		"--no-replace-objects", "diff-index", "--cached", "--raw", "-z", "--no-renames", "--no-abbrev", "--ignore-submodules=none", head, "--")
	if err != nil {
		return nil, nil, "", err
	}
	unpatched, err := inTheWay(worktree, index, string(raw))
	if err != nil {
		return nil, nil, "", err
	}
	if len(unpatched) > 0 {
		return nil, nil, "", &inTheWayUnheld{paths: unpatched}
	}
	names, err := gitutil.RunWithIndex(worktree, index, maxAsidePatchBytes,
		"--no-replace-objects", "diff", "--cached", "--name-only", "-z", "--no-renames", head, "--")
	if err != nil {
		return nil, nil, "", err
	}
	files = nulFields(string(names))
	slices.Sort(files)
	if sparse {
		only, err := indexOnly(worktree, head, files)
		if err != nil {
			return nil, nil, "", err
		}
		if len(only) > 0 {
			return nil, nil, "", &indexOnlyChanges{paths: only}
		}
	}
	return diffed, files, string(raw), nil
}

// stageOwnIgnored puts into the scratch index at index each file or link that
// the worktree's own index holds and the staging left out: one git ignores that
// was staged by hand (`git add -f`), which the reset deletes with that index.
// Its content is read from the disk as the staging reads one (pickGitIndex).
// Each is added by its own name, so nothing else below an ignored folder comes
// with it. A name with no file or link at it, or one reached only through a
// link, has nothing to read, and one whose file the scratch index holds under
// a name differing only in case is held already. A name that is no path inside
// the worktree refuses the snapshot (*namesOutside). So does one in a folder
// the scratch index holds as one entry, which cannot be staged beside it
// (*stagedBelowEntry), and one below whose name the scratch index holds
// entries, a file where the last commit has a folder that is not on the disk
// (*inTheWayUnheld). The worktree's own index is read and never written.
func stageOwnIgnored(worktree, index string) error {
	own, err := gitutil.RunCappedBytes(worktree, maxAsidePatchBytes, "ls-files", "-z")
	if err != nil {
		return err
	}
	names := nulFields(string(own))
	var outside []string
	for _, p := range names {
		if !filepath.IsLocal(filepath.FromSlash(p)) {
			outside = append(outside, p)
		}
	}
	if len(outside) > 0 {
		return &namesOutside{paths: slices.Compact(outside)}
	}
	scratch, err := gitutil.RunWithIndex(worktree, index, maxAsidePatchBytes, "ls-files", "-z")
	if err != nil {
		return err
	}
	held, above, folded := map[string]bool{}, map[string]bool{}, map[string][]string{}
	for _, p := range nulFields(string(scratch)) {
		held[p] = true
		folded[strings.ToLower(p)] = append(folded[strings.ToLower(p)], p)
		for dir := path.Dir(p); dir != path.Dir(dir) && !above[dir]; dir = path.Dir(dir) {
			above[dir] = true
		}
	}
	stat := func(p string) (os.FileInfo, error) {
		return os.Lstat(filepath.Join(worktree, filepath.FromSlash(p)))
	}
	var in strings.Builder
	var within, over []string
	seen := map[string]bool{}
	for _, p := range names {
		if held[p] || seen[p] {
			continue
		}
		seen[p] = true
		stands, err := fileOrLink(worktree, p)
		if err != nil {
			return err
		}
		if !stands {
			continue
		}
		if belowEntry(held, p) {
			within = append(within, p)
			continue
		}
		if above[p] {
			over = append(over, p)
			continue
		}
		key := strings.ToLower(p)
		if slices.ContainsFunc(folded[key], func(other string) bool {
			mine, err := stat(p)
			if err != nil {
				return false
			}
			its, err := stat(other)
			return err == nil && os.SameFile(mine, its)
		}) {
			continue
		}
		folded[key] = append(folded[key], p)
		in.WriteString(p + "\x00")
	}
	if len(within) > 0 {
		return &stagedBelowEntry{paths: within}
	}
	if len(over) > 0 {
		return &inTheWayUnheld{paths: over, staged: true}
	}
	if in.Len() == 0 {
		return nil
	}
	_, err = pickGitIndexInput(worktree, index, in.String(), "update-index", "--add", "-z", "--stdin")
	return err
}

// belowEntry reports whether held, the names the scratch index holds, has one
// naming a folder above p.
func belowEntry(held map[string]bool, p string) bool {
	for dir := path.Dir(p); dir != path.Dir(dir); dir = path.Dir(dir) {
		if held[dir] {
			return true
		}
	}
	return false
}

// fileOrLink reports whether a regular file or a link stands at p in worktree,
// each name above it being a folder itself and no link to one.
func fileOrLink(worktree, p string) (bool, error) {
	parts := strings.Split(p, "/")
	for n := 1; n <= len(parts); n++ {
		q := strings.Join(parts[:n], "/")
		info, err := os.Lstat(filepath.Join(worktree, filepath.FromSlash(q)))
		switch {
		case errors.Is(err, os.ErrNotExist), errors.Is(err, syscall.ENOTDIR), errors.Is(err, syscall.ENAMETOOLONG):
			return false, nil
		case err != nil:
			return false, unreadPath(q, err)
		case n < len(parts):
			if !info.IsDir() {
				return false, nil
			}
		default:
			return info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0, nil
		}
	}
	return false, nil
}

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
// the disk: the reset would drop the change and no patch holds it. A new file
// the index holds that is deleted or moved on the disk is left out: that is
// ordinary work, and the patch holds what is to be held. A tracked file deleted
// on the disk needs no such rule, since the snapshot names it; one the snapshot
// does not name carries a staged edit off the disk with no sparse mark. What
// still passes: a new file staged outside the set, off the disk with no mark,
// reads the same as one added and then deleted. A name too long for the disk has
// nothing standing at it. Only a sparse checkout is asked: the gate saves the
// git calls and leaves ordinary checkouts as they were.
func indexOnly(worktree, head string, files []string) ([]string, error) {
	listed := func(args ...string) ([]string, error) {
		out, err := pickGitAsStored(worktree, append([]string{"--no-optional-locks", "diff", "--name-only", "-z",
			"--no-renames", "--no-ext-diff", "--no-textconv"}, args...)...)
		paths := nulFields(out)
		slices.Sort(paths)
		return paths, err
	}
	staged, err := listed("--cached", head, "--")
	if err != nil {
		return nil, err
	}
	added, err := listed("--cached", "--diff-filter=A", head, "--")
	if err != nil {
		return nil, err
	}
	deleted, err := listed("--diff-filter=D", "--ignore-submodules=dirty", "--")
	if err != nil {
		return nil, err
	}
	var only []string
	for _, f := range staged {
		_, held := slices.BinarySearch(files, f)
		_, isNew := slices.BinarySearch(added, f)
		if _, gone := slices.BinarySearch(deleted, f); held || (isNew && gone) {
			continue
		}
		_, err := os.Lstat(filepath.Join(worktree, filepath.FromSlash(f)))
		switch {
		case err == nil:
		case errors.Is(err, os.ErrNotExist), errors.Is(err, syscall.ENOTDIR), errors.Is(err, syscall.ENAMETOOLONG):
			only = append(only, f)
		default:
			return nil, unreadPath(f, err)
		}
	}
	return only, nil
}

// inTheWay is what no patch holds of what stands in the reset's way: a folder
// at a path the last commit has as a file or link, which the reset removes
// whole, and a file or link standing where that commit has a folder, a
// submodule's included, which the reset overwrites. In such a folder those are
// each git repository at or below it, which the staging records by its commit
// alone, and each file git ignores there, a repository it ignores among them;
// a file or link standing for a folder is unheld where git ignores it. git
// lists the ignored ones against the scratch index at index under the person's
// ignore settings, as the staging read them, and is asked once, only when
// something stands in the way. The list is of files, not of the folders git
// ignores whole, since one of those can lie above what was asked about. A list
// git cannot give whole is an error naming what was asked about, and one too
// long to read is *inTheWayUnlisted. raw is the staged entries against the last commit, as `diff-index --raw
// -z` writes them. A name is matched in another case only where both names are
// one thing on the disk.
func inTheWay(worktree, index, raw string) ([]string, error) {
	at := func(p string) string { return filepath.Join(worktree, filepath.FromSlash(p)) }
	asked := map[string][]string{}
	var standing, specs, repos []string
	fields := nulFields(raw)
	for i := 0; i+1 < len(fields); i += 2 {
		modes, p := strings.Fields(strings.TrimPrefix(fields[i], ":")), fields[i+1]
		if modes[1] == "160000" {
			repos = append(repos, p)
		}
		if modes[0] == "000000" {
			continue
		}
		q, err := otherKind(worktree, p, modes[0] == "160000")
		if err != nil {
			return nil, err
		}
		if key := strings.ToLower(q); q != "" && !slices.Contains(asked[key], q) {
			asked[key] = append(asked[key], q)
			standing = append(standing, q)
			specs = append(specs, ":(top,literal,icase)"+q)
		}
	}
	if len(specs) == 0 {
		return nil, nil
	}
	out, err := pickGitIndex(worktree, index, append([]string{"--no-literal-pathspecs", "ls-files", "-z",
		"--others", "--ignored", "--exclude-standard", "--"}, specs...)...)
	if err != nil {
		listing := fmt.Errorf("listing what git ignores at %s: %w", quotedPaths(standing), err)
		var capped *gitutil.OutputCapError
		if errors.As(err, &capped) {
			return nil, &inTheWayUnlisted{listing}
		}
		return nil, listing
	}
	inOne := func(p string) bool {
		parts := strings.Split(strings.TrimSuffix(p, "/"), "/")
		for n := 1; n <= len(parts); n++ {
			above := strings.Join(parts[:n], "/")
			for _, q := range asked[strings.ToLower(above)] {
				if q == above {
					return true
				}
				one, err := os.Lstat(at(q))
				if err != nil {
					continue
				}
				if other, err := os.Lstat(at(above)); err == nil && os.SameFile(one, other) {
					return true
				}
			}
		}
		return false
	}
	var unheld []string
	for _, p := range slices.Concat(repos, nulFields(out)) {
		if inOne(p) {
			unheld = append(unheld, p)
		}
	}
	slices.Sort(unheld)
	return unheld, nil
}

// otherKind is the path at or above p where the disk holds another kind of
// thing than the last commit does, p being a path of that commit and folder
// whether it is a submodule there: the first path on the way to p that is no
// folder, or p itself where a folder stands for a file or link. It is "" where
// neither is so, or nothing stands on the way.
func otherKind(worktree, p string, folder bool) (string, error) {
	parts := strings.Split(p, "/")
	for n := 1; n <= len(parts); n++ {
		q := strings.Join(parts[:n], "/")
		info, err := os.Lstat(filepath.Join(worktree, filepath.FromSlash(q)))
		switch {
		case errors.Is(err, os.ErrNotExist), errors.Is(err, syscall.ENOTDIR), errors.Is(err, syscall.ENAMETOOLONG):
			return "", nil
		case err != nil:
			return "", unreadPath(q, err)
		case !info.IsDir():
			if n < len(parts) || folder {
				return q, nil
			}
			return "", nil
		}
	}
	if folder {
		return "", nil
	}
	return p, nil
}

// unreadPath is a failure to read what stands at p. The path is named once,
// quoted; the error the lstat gave is kept without the path it would repeat
// raw.
func unreadPath(p string, err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	return fmt.Errorf("reading what stands at %s: %w", quotedPaths([]string{p}), err)
}

// unstagedTracked is each tracked file whose content or mode in worktree is not
// what the scratch index at index holds, once the whole working tree has been
// staged into it: git add leaves a changed file outside a sparse checkout's set
// out without an error. The comparison reads the files as the staging did
// (pickGitIndex, so through the person's clean filters), and never the
// worktree's own index. A deletion is not listed, since a file the sparse set
// leaves off the disk reads as one, and nor is a name whose file another name
// holds (withoutSharedNames). diff.autoRefreshIndex is pinned on: with a
// person's "false", a file the staging skipped and nothing changed would be
// listed.
func unstagedTracked(worktree, index string) ([]string, error) {
	differing := func(filter string) []string {
		return []string{"-c", "diff.autoRefreshIndex=true",
			"diff", "--name-only", "-z", "--diff-filter=" + filter, "--no-renames", "--ignore-submodules=dirty",
			"--no-ext-diff", "--no-textconv", "--"}
	}
	out, err := pickGitIndex(worktree, index, differing("d")...)
	if err != nil {
		return nil, err
	}
	paths := nulFields(out)
	if len(paths) == 0 {
		return paths, nil
	}
	// A name git reads as deleted does not stand on the disk, though a link in
	// place of a directory on its way lets Lstat find a file there.
	// In a sparse checkout that is every file outside its set, more than
	// pickGitIndex reads, and no filter of the person's bears on a deletion.
	gone, err := gitutil.RunWithIndex(worktree, index, maxAsidePatchBytes, differing("D")...)
	if err != nil {
		return nil, err
	}
	return withoutSharedNames(worktree, index, paths, nulFields(string(gone)))
}

// withoutSharedNames is listed without each name whose file the scratch index
// holds under another name differing only in case. On a disk that ignores case
// two such tracked names are one file, which the staging stages under one of
// them, so the comparison lists the other however often it runs. A name is left
// out only where the other is neither listed itself nor read as deleted (gone)
// and both name the same file on the disk: a disk that keeps case apart holds
// two files, each held to its own. Names are matched by their lower case.
func withoutSharedNames(worktree, index string, listed, gone []string) ([]string, error) {
	out, err := gitutil.RunWithIndex(worktree, index, maxAsidePatchBytes, "ls-files", "-z")
	if err != nil {
		return nil, err
	}
	folded := map[string][]string{}
	for _, p := range nulFields(string(out)) {
		key := strings.ToLower(p)
		folded[key] = append(folded[key], p)
	}
	noTwin := make(map[string]bool, len(listed)+len(gone))
	for _, p := range slices.Concat(listed, gone) {
		noTwin[p] = true
	}
	stat := func(p string) (os.FileInfo, error) {
		return os.Lstat(filepath.Join(worktree, filepath.FromSlash(p)))
	}
	kept := []string{}
	for _, p := range listed {
		shared := slices.ContainsFunc(folded[strings.ToLower(p)], func(other string) bool {
			if other == p || noTwin[other] {
				return false
			}
			mine, err := stat(p)
			if err != nil {
				return false
			}
			its, err := stat(other)
			return err == nil && os.SameFile(mine, its)
		})
		if !shared {
			kept = append(kept, p)
		}
	}
	return kept, nil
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

// inTheWayUnheld is a snapshot refused because what stands in the reset's way
// holds what no patch does (inTheWay).
type inTheWayUnheld struct {
	paths []string
	// staged is set where the lane's own index holds the paths, so that moving
	// them out of the worktree is not the whole way on.
	staged bool
}

func (e *inTheWayUnheld) Error() string {
	if e.staged {
		return fmt.Sprintf("the lane staged %d file(s) (%s) where its last commit has a folder, and no patch holds them", len(e.paths), quotedPaths(e.paths))
	}
	return fmt.Sprintf("a folder stands where the lane's last commit has a file or link, or a file where it has a folder, and no patch holds %d path(s) there (%s), each a git repository of its own or ignored by git", len(e.paths), quotedPaths(e.paths))
}

// namesOutside is a snapshot refused because the lane's own index holds names
// that are no path inside its worktree.
type namesOutside struct{ paths []string }

func (e *namesOutside) Error() string {
	return fmt.Sprintf("the lane's own index holds %d name(s) that are no path inside its worktree (%s), and no patch can hold them", len(e.paths), quotedPaths(e.paths))
}

// stagedBelowEntry is a snapshot refused because the lane staged files in a
// folder the staging holds as one entry, and none of those files: a submodule
// of the last commit, a git repository of its own now, or a file of that commit
// whose place the folder has taken. The reset deletes the staged ones.
type stagedBelowEntry struct{ paths []string }

func (e *stagedBelowEntry) Error() string {
	return fmt.Sprintf("the lane staged %d file(s) (%s) in a folder the staging holds as one entry (a submodule of the last commit, a git repository of its own now, or a file of that commit whose place the folder has taken), and no patch holds them", len(e.paths), quotedPaths(e.paths))
}

// patchTooLarge is a snapshot refused because the patch passes
// maxAsidePatchBytes.
type patchTooLarge struct{}

func (e *patchTooLarge) Error() string {
	return fmt.Sprintf("the lane's uncommitted work makes a patch of more than %d MiB, which the save aside does not hold", maxAsidePatchBytes>>20)
}

// inTheWayUnlisted is a snapshot refused because git ignores more names where
// the reset changes a path's kind than the listing reads, so what no patch
// holds there cannot be named (inTheWay).
type inTheWayUnlisted struct{ err error }

func (e *inTheWayUnlisted) Error() string { return e.err.Error() }
func (e *inTheWayUnlisted) Unwrap() error { return e.err }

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
// is reset to its last commit and cleared of the new files saved, the run record names the aside, and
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
		if leftToHost(route.Runner) || toolsFor(aw.Role) == nil {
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
		var earlier []earlierAside
		for n, k := range gone {
			aw := lane.Awaits[k]
			aside, err := saveAside(repoRoot, root, st.RunID, laneID, aw, proved[n], why, now)
			if err != nil {
				return false, afterEarlierAsides(err, earlier)
			}
			said := fmt.Sprintf("the aside at %s was saved before this for the %s, which left no partial return", aside.Path, aw.Role)
			if aside.Receipt != "" {
				said = fmt.Sprintf("the aside at %s, saved before this, holds the %s's partial return, which has left its path", aside.Path, aw.Role)
			}
			earlier = append(earlier, earlierAside{dir: aside.Path, said: said})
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
			// The host holds it until a runner is claimed for it.
			st.handTo(now, laneID, aw.Receipt, runner.Host)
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

// earlierAside is an aside saved for an earlier await of one restart: its
// directory, and what a later refusal says of it.
type earlierAside struct{ dir, said string }

// wroteAside is a refusal's Wrote for the aside written at dir.
func wroteAside(dir string) string { return "wrote the aside at " + dir }

// afterEarlierAsides is err, a save aside's refusal at a later await, naming
// each aside already saved for the earlier ones, in its reason and in what it
// says it wrote. Those stay saved, so no remedy goes on saying that nothing was
// changed.
func afterEarlierAsides(err error, earlier []earlierAside) error {
	if len(earlier) == 0 {
		return err
	}
	var said, wrote []string
	for _, e := range earlier {
		said, wrote = append(said, e.said), append(wrote, wroteAside(e.dir))
	}
	r, ok := AsRefusal(err)
	if !ok {
		return fmt.Errorf("%w; %s", err, strings.Join(said, "; "))
	}
	out := *r
	out.Reason = r.Reason + "; " + strings.Join(said, "; ")
	if r.Wrote != "" {
		wrote = append(wrote, r.Wrote)
	}
	out.Wrote = strings.Join(wrote, "; ")
	out.Remedy = strings.TrimSuffix(r.Remedy, "; nothing was changed")
	return &out
}

// provedAside is what proveAside read of a gone agent's leavings, for
// saveAside to write: the lane's worktree and the commit it is reset to (reset
// is false for a validator, whose worktree is not touched), the uncommitted
// work's patch, files and staged entries, and the partial receipt with its file
// name.
type provedAside struct {
	reset       bool
	lw          LaneWorktree
	head        string
	patch       []byte
	files       []string
	staged      string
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
	p.patch, p.files, p.staged, err = snapshot(p.lw.Path, p.head, tmp)
	var unheld *unheldChanges
	var only *indexOnlyChanges
	var blocking *inTheWayUnheld
	var unlisted *inTheWayUnlisted
	var large *patchTooLarge
	var inside *stagedBelowEntry
	var outside *namesOutside
	again := ", then run `abcd implement step --restart " + laneID + "` again; nothing was changed"
	switch {
	case errors.As(err, &unheld) && unheld.sparse:
		return refuse(stageRestart, "", laneID,
			unheld.Error()+", as git leaves a file outside a sparse checkout's set out of what it stages, and a reset would drop such a change, so nothing is saved or reset",
			"save those files by hand and put them back as the last commit has them, or widen the sparse checkout of the lane's worktree to take them in"+again)
	case errors.As(err, &unheld):
		return refuse(stageRestart, "", laneID, unheld.Error()+", so nothing is saved or reset",
			"see what still writes in the lane's worktree"+again)
	case errors.As(err, &blocking):
		remedy := "move it out of the lane's worktree " + termsafe.Sanitize(fsutil.RedactHome(p.lw.Path))
		if blocking.staged {
			remedy += " and unstage it there (`git reset -- <path>`)"
		}
		return refuse(stageRestart, "", laneID, blocking.Error()+", and a reset would remove what stands there, so nothing is saved or reset",
			remedy+again)
	case errors.As(err, &inside):
		return refuse(stageRestart, "", laneID, inside.Error()+", and a reset would remove them, so nothing is saved or reset",
			"move that folder out of the lane's worktree "+termsafe.Sanitize(fsutil.RedactHome(p.lw.Path))+again)
	case errors.As(err, &outside):
		return refuse(stageRestart, "", laneID, outside.Error()+", so nothing is saved or reset",
			"run `git reset` in the lane's worktree "+termsafe.Sanitize(fsutil.RedactHome(p.lw.Path))+", which takes them out of its index, unstages all else staged there and leaves the files on the disk"+again)
	case errors.As(err, &unlisted):
		return refuse(stageRestart, "", laneID, fsutil.RedactHome(unlisted.Error())+", and a reset would remove what stands there, so nothing is saved or reset",
			"move those paths out of the lane's worktree "+termsafe.Sanitize(fsutil.RedactHome(p.lw.Path))+again)
	case errors.As(err, &large):
		return refuse(stageRestart, "", laneID, large.Error()+", so nothing is saved or reset",
			"move what is large out of the lane's worktree "+termsafe.Sanitize(fsutil.RedactHome(p.lw.Path))+", or add an ignore rule for what need not be saved (a folder of dependencies, say) and unstage it if it was staged (`git reset -- <path>`)"+again)
	case errors.As(err, &only):
		// Widening the set is no remedy: an entry with no sparse mark does not
		// come back to the disk, and the next snapshot would record a deletion.
		// Both steps take everything staged, so no file name is typed and the
		// paths not named here are settled too. The write-out is plumbing,
		// which does not read the person's display settings; it writes an
		// unmerged file as one line only, with both sides still in their
		// commits.
		return refuse(stageRestart, "", laneID, only.Error()+", and a reset would drop it, so nothing is saved or reset",
			"in the lane's worktree "+termsafe.Sanitize(fsutil.RedactHome(p.lw.Path))+", write all of the lane's staged changes out by hand to a file outside that worktree (`git diff-index --cached -p --binary --no-ext-diff HEAD > <file>`) and unstage them all (`git reset`)"+again)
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
// reset to its last commit and the new files the patch holds are removed
// (cleanSaved); and, either way, the partial receipt,
// which leaves the await's path. The aside is a directory under the lane's
// directory of the run, named by the UTC second, its aside.json naming the
// head, the files and why. Before the partial receipt is removed or the
// worktree reset, a second look is made: with reset, at the worktree
// (lookAgain), and, either way, at the await's receipt path
// (receiptLookAgain); an await with no path has nothing to read there. Where
// either no longer stands as it was saved, or cannot be read, the save is
// refused with the worktree, the branch and the receipt's path left as they
// are. That refusal, and one where git cannot reset or clear the worktree, name the
// aside and say it was written (Wrote). A refused second look leaves its aside,
// so several copies can build up while something keeps writing, which is
// accepted.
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
	if len(patch) > 0 {
		aside.Patch = AsidePatchName
		if err := fsutil.WriteFileAtomicInRoot(root, dir+"/"+AsidePatchName, patch, filePerm); err != nil {
			return RestartAside{}, err
		}
	}
	if partial != nil {
		if err := fsutil.WriteFileAtomicInRoot(root, dir+"/"+receiptName, partial, filePerm); err != nil {
			return RestartAside{}, err
		}
	}
	meta, err := json.MarshalIndent(aside, "", "  ")
	if err != nil {
		return RestartAside{}, err
	}
	if err := fsutil.WriteFileAtomicInRoot(root, dir+"/"+AsideFileName, append(meta, '\n'), filePerm); err != nil {
		return RestartAside{}, err
	}
	// Work written or committed since the first read is in no aside, so what
	// is about to be taken away is looked at again. This shortens that gap and
	// does not close it: what the reset and the clean after it touch can still
	// be written after this second look, and that writing is lost.
	beforeSecondLook()
	changed := func(looked, writes string, err error) error {
		filtered := ""
		if errors.Is(err, errOtherWork) {
			filtered = " (a clean filter that answers differently each time reads as such a change too)"
		}
		refused := refuse(stageRestart, "", laneID,
			looked+", and "+fsutil.RedactHome(err.Error())+
				", so the worktree, the branch and the partial receipt are left as they are; the aside at "+dir+" is an earlier copy",
			"see what still writes "+writes+filtered+", then run `abcd implement step --restart "+laneID+"` again")
		refused.Wrote = wroteAside(dir)
		return refused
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

	// Saved and proved: only now is the lane's own worktree reset, as the
	// person's own git resets it but without going into a submodule the last
	// commit already has, and cleared of the new files the patch holds
	// (cleanSaved). The reset (resetLaneTree) runs the repository's
	// reference-transaction and post-index-change hooks, bounded, and writes
	// the files their global filters smudge; the clean runs no hook.
	uncleared := func(what, remedy string, err error) error {
		refused := refuse(stageRestart, "", laneID,
			"the uncommitted work is saved aside at "+dir+what+": "+fsutil.RedactHome(err.Error()),
			"settle what git reports in the lane's worktree, then run `abcd implement step --restart "+laneID+"` again"+remedy)
		refused.Wrote = wroteAside(dir)
		return refused
	}
	if err := resetLaneTree(p.lw.Path, head); err != nil {
		return RestartAside{}, uncleared(", but git could not reset the lane's worktree", "", err)
	}
	// The staged entries of the look saved: the second look passes only where
	// these or the patch still read the same, and either way the new files are
	// those the patch holds.
	if err := cleanSaved(p.lw.Path, p.staged); err != nil {
		return RestartAside{}, uncleared(" and the lane's worktree is reset, but not every new file it holds was removed",
			"; the aside at "+dir+" holds all of the work, and the next one holds only what is still in the worktree", err)
	}
	return aside, nil
}

// cleanSaved removes from worktree, after its reset, the new files the saved
// patch holds, raw being its staged entries against the last commit, and then
// each folder that leaves empty. git clean is given them by name, in batches
// (cleanBatchBytes), and removes one only while it is untracked and not ignored
// under the rules the reset brought back. So these stay on the disk: a file
// only an uncommitted ignore rule kept out of the patch; one an uncommitted
// change had stopped ignoring, which the patch holds and the last commit's
// rules ignore; a new repository; an empty folder; and a new file the patch
// does not name, one written since it was made included. A name at which no
// file or link stands any more is left out, so no folder is cleaned.
func cleanSaved(worktree, raw string) error {
	var added []string
	fields := nulFields(raw)
	for i := 0; i+1 < len(fields); i += 2 {
		modes, p := strings.Fields(strings.TrimPrefix(fields[i], ":")), fields[i+1]
		if modes[0] != "000000" || modes[1] == "160000" {
			continue
		}
		stands, err := fileOrLink(worktree, p)
		if err != nil {
			return err
		}
		if stands {
			added = append(added, p)
		}
	}
	for len(added) > 0 {
		n, size := 1, len(added[0])
		for n < len(added) && size+len(added[n]) < cleanBatchBytes {
			size += len(added[n]) + 1
			n++
		}
		if _, err := pickGit(worktree, append([]string{"--literal-pathspecs", "-c", noSubmoduleRecursion, "clean", "-f", "-d", "--quiet", "--"}, added[:n]...)...); err != nil {
			return err
		}
		for _, p := range added[:n] {
			removeEmptied(worktree, p)
		}
		added = added[n:]
	}
	return nil
}

// removeEmptied removes each folder above p in worktree that holds nothing,
// the deepest first, stopping at one that does. syscall.Rmdir removes only an
// empty folder, so a file or link put at such a name stays; the worktree's own
// root is never asked about, and no folder is reached through a link. A folder
// that cannot be removed is left, and is no error: no patch holds a folder.
func removeEmptied(worktree, p string) {
	parts := strings.Split(p, "/")
	real := 0
	for ; real < len(parts)-1; real++ {
		info, err := os.Lstat(filepath.Join(worktree, filepath.FromSlash(strings.Join(parts[:real+1], "/"))))
		if errors.Is(err, os.ErrNotExist) {
			break
		}
		if err != nil || !info.IsDir() {
			return
		}
	}
	for n := real; n > 0; n-- {
		if syscall.Rmdir(filepath.Join(worktree, filepath.FromSlash(strings.Join(parts[:n], "/")))) != nil {
			return
		}
	}
}

// beforeSecondLook runs between a save aside's writes and its second look; a
// test stands in here for a process still writing what was just saved.
var beforeSecondLook = func() {}

// errOtherWork is a second look finding other uncommitted work than was saved.
var errOtherWork = errors.New("its uncommitted work is not what was saved")

// lookAgain holds the lane's worktree to what p saved of it: still on the
// lane's branch, at the last commit the patch applies to, with no other work
// uncommitted. A commit made since is in no patch and the reset would drop it
// from the branch, and on another branch the reset would move that one. The
// error says, as a clause, what differs; a read that fails is an error too.
//
// The work is other where the entries staged against that commit (each path,
// its status, modes and blob ids) and the patch both differ from what was
// saved; neither alone tells, since either can differ for work nobody changed.
// A change to what git would store does not pass: the patch names the staged
// blob id of each file it holds, and what it leaves out is a file that has not
// changed, or a submodule an ignore setting names, from git's config or
// .gitmodules. Neither holds work the reset
// touches: the reset does not go into a submodule the last commit already has,
// and a repository that would go with a folder standing where that commit has
// a file or link refuses the snapshot (inTheWay).
//
// What this gives up is a change on the disk that git would store as the same
// content, which git calls no change either. A clean filter that answers
// differently each time can still refuse: a known limit, since such a lane
// cannot be restarted while the filter is on (iss-2612231936324686).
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
	patch, _, staged, err := snapshot(p.lw.Path, p.head, tmp)
	var unheld *unheldChanges
	var only *indexOnlyChanges
	var blocking *inTheWayUnheld
	var unlisted *inTheWayUnlisted
	var large *patchTooLarge
	var inside *stagedBelowEntry
	var outside *namesOutside
	switch {
	case errors.As(err, &unheld), errors.As(err, &only), errors.As(err, &blocking), errors.As(err, &unlisted), errors.As(err, &large), errors.As(err, &inside), errors.As(err, &outside):
		return err
	case err != nil:
		return fmt.Errorf("its uncommitted work could not be read: %w", err)
	}
	if staged != p.staged && !bytes.Equal(patch, p.patch) {
		return errOtherWork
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
