package loop

// landremoval.go is the drive's own dry run of a lane worktree's removal
// (iss-2611281623098395). A person's destructive verb runs for real only after
// a dry run of the same call over the same state; a drive runs unattended, so
// nobody can run one for it. So the step that removes a lane's worktree (the
// landing's retirement of a merged lane, the build's closing of one, the held
// discard and a hand-back's discard) draws the removal's dry-run row itself before anything of the
// lane is removed: the worktree git lists at the lane's path, its branch and
// HEAD, and every path in it no commit holds — a change, an untracked file, an
// ignored file or directory, the lane's own local tier among them — each with
// what stands there. Immediately before it asks git to remove the worktree it
// draws the row again, judged the same way, and removes only when the two are
// the same: on any difference, or a row that cannot be drawn, the worktree is
// kept, and its branch with it, and the step names what changed (the held
// discard, a person's command, refuses instead). The paths
// the row lists are named in the run's record, so what went with a removed
// worktree is on record as a dry run would have shown it.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// afterRemovalShown runs once a lane worktree's removal has its dry run drawn
// and before anything of the lane is removed; a test acts there.
var afterRemovalShown = func(context.Context, string) {}

// maxRemovalEntries bounds the files and directories a removal's row reads
// below the paths it lists; past it the row cannot be drawn, and the
// worktree is kept. A variable only so a test can lower it.
var maxRemovalEntries = 20000

// removalRow is a lane worktree's removal as its dry run shows it. Path is
// "" when git lists no worktree at the lane's path: the removal removes
// nothing.
type removalRow struct {
	Path   string
	Branch string
	Head   string
	// Taken is each path no commit holds that the removal deletes, as git
	// lists it from the worktree's root, in order, with what stands there.
	Taken []takenPath
	// Unread is why the row could not be drawn whole, "" when it was.
	Unread string
	// TooLarge marks an Unread past maxRemovalEntries, which drawing the row
	// again does not settle.
	TooLarge bool
}

// takenPath is one path a removal takes and the digest of what stands there:
// for a file its kind, size and modification time, for a directory the same
// of every entry below it, never following a link.
type takenPath struct {
	Path   string
	Digest string
}

// names is the paths the row lists, sanitised for a note: the first few,
// then the count of the rest.
func (r removalRow) names() string {
	var out []string
	for i, t := range r.Taken {
		if i == maxNamedUnsaved {
			out = append(out, "and "+strconv.Itoa(len(r.Taken)-i)+" more")
			break
		}
		out = append(out, termsafe.Sanitize(t.Path))
	}
	return strings.Join(out, ", ")
}

// listed names, for the report of a removal that was made, the paths the row
// lists, which went with the worktree; "" when it lists none.
func (r removalRow) listed() string {
	if len(r.Taken) == 0 {
		return ""
	}
	return laneRetired{Shown: r}.note()
}

// errAfterRemoval is err, the failure of a step that follows a worktree's
// removal, saying the worktree went and naming what went with it: a later call
// finds no worktree to draw, so this is where the names are. went is the
// removal's dry run, the zero row where no worktree was removed.
func errAfterRemoval(err error, went removalRow) error {
	if went.Path == "" {
		return err
	}
	removed := "; the lane's worktree was removed"
	if listed := went.listed(); listed != "" {
		removed += ", and " + listed
	}
	if r, ok := AsRefusal(err); ok {
		r.Reason += removed
		// Else the refusal is reported as having written nothing.
		r.Wrote = joinNext(r.Wrote, "removed the lane's worktree")
		return err
	}
	return fmt.Errorf("%w%s", err, removed)
}

// partGone is what the report of a removal git did not finish adds: "" where
// the worktree still reads as the removal's dry run, shown, drew it, as where
// git refused before it began. git can delete some of a worktree, fail on the
// rest and drop it from its list all the same, so one that reads otherwise may
// have lost files, and what the dry run listed is named.
func partGone(ctx context.Context, repoRoot string, shown removalRow) string {
	if shown.Path == "" || showRemoval(ctx, repoRoot, shown.Path).changedSince(shown) == "" {
		return ""
	}
	said := "; the removal may have stopped partway, so files may be gone from the worktree"
	if len(shown.Taken) > 0 {
		said += "; its dry run had listed " + strconv.Itoa(len(shown.Taken)) + " path(s) no commit holds: " + shown.names()
	}
	return said
}

// wrotePartGone is a refusal's Wrote where partGone found something to say.
const wrotePartGone = "files may be gone from the lane's worktree"

// changedSince names what differs between the row the dry run drew, shown,
// and r, drawn immediately before the removal; "" when they are the same.
func (r removalRow) changedSince(shown removalRow) string {
	switch {
	case shown.Unread != "":
		return "its dry run could not be drawn (" + shown.Unread + ")"
	case r.Unread != "":
		return "the removal's row could not be drawn again (" + r.Unread + ")"
	case r.Path != shown.Path:
		return "git lists another worktree at the lane's path than its dry run showed"
	case r.Branch != shown.Branch || r.Head != shown.Head:
		return "its branch or HEAD moved since its dry run"
	}
	was := map[string]string{}
	for _, t := range shown.Taken {
		was[t.Path] = t.Digest
	}
	var diff []string
	for _, t := range r.Taken {
		if d, ok := was[t.Path]; !ok || d != t.Digest {
			diff = append(diff, termsafe.Sanitize(t.Path))
		}
		delete(was, t.Path)
	}
	for p := range was {
		diff = append(diff, termsafe.Sanitize(p))
	}
	if len(diff) == 0 {
		return ""
	}
	sort.Strings(diff)
	if len(diff) > maxNamedUnsaved {
		diff = append(diff[:maxNamedUnsaved:maxNamedUnsaved], "…")
	}
	return "what its dry run listed changed since it was drawn (" + strings.Join(diff, ", ") + ")"
}

// showRemoval draws the dry-run row of the removal of the lane worktree at
// worktree, reading it as the person's own git reads it (as the removal
// judges it), bound to ctx. A row it cannot draw carries why in Unread.
func showRemoval(ctx context.Context, repoRoot, worktree string) removalRow {
	if worktree == "" {
		// A lane with no worktree removes none.
		return removalRow{}
	}
	wts, err := gitutil.ListWorktreesContext(ctx, repoRoot, gitutil.MaxWorktreeListing)
	if err != nil {
		return removalRow{Unread: "the repository's worktrees could not be listed: " + redacted(err)}
	}
	want := fsutil.RealExistingPath(worktree)
	var wt *gitutil.Worktree
	for i := range wts {
		if fsutil.RealExistingPath(wts[i].Path) == want {
			wt = &wts[i]
			break
		}
	}
	if wt == nil {
		return removalRow{}
	}
	row := removalRow{Path: want, Branch: wt.Branch, Head: wt.Head}
	read := func(args ...string) ([]string, error) {
		out, err := gitutil.RunTreeCommand(gitutil.WorkingTreeCommandContext(ctx, wt.Path, args...), args)
		if err != nil {
			return nil, err
		}
		var recs []string
		for _, rec := range strings.Split(out, "\x00") {
			if rec != "" {
				recs = append(recs, rec)
			}
		}
		return recs, nil
	}
	changed, err := read(append([]string{"--no-optional-locks"}, gitutil.StatusArgs("--porcelain=v1", "-z", "--no-renames", "--untracked-files=all")...)...)
	if err != nil {
		row.Unread = "git could not read its status: " + redacted(err)
		return row
	}
	// An ignored directory is listed once, by its name with a trailing slash.
	ignored, err := read("ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory")
	if err != nil {
		row.Unread = "git could not list its ignored files: " + redacted(err)
		return row
	}
	var paths []string
	for _, rec := range changed {
		// A status record is two status letters and a space before the path.
		if len(rec) > 3 {
			paths = append(paths, rec[3:])
		}
	}
	paths = append(paths, ignored...)
	sort.Strings(paths)
	budget := maxRemovalEntries
	largest, most := "", -1
	for i, p := range paths {
		if i > 0 && paths[i-1] == p {
			continue
		}
		before := budget
		d, err := treeDigest(filepath.Join(wt.Path, filepath.FromSlash(strings.TrimSuffix(p, "/"))), &budget)
		if n := before - budget; n > most {
			largest, most = p, n
		}
		if errors.Is(err, errTooMany) {
			row.Unread, row.TooLarge = tooLarge(largest, most), true
			return row
		}
		if err != nil {
			row.Unread = termsafe.Sanitize(p) + " could not be read: " + redacted(err)
			return row
		}
		row.Taken = append(row.Taken, takenPath{Path: p, Digest: d})
	}
	return row
}

// errTooMany is a row past maxRemovalEntries.
var errTooMany = errors.New("it holds more files and directories than the removal's dry run reads")

// tooLarge is why a row past maxRemovalEntries cannot be drawn: the cap is
// the whole worktree's, shared by every path it holds that no commit does,
// so it names the largest of those as far as the count went (largest, with
// at least most entries), not the path the count ran out at.
func tooLarge(largest string, most int) string {
	return "the worktree's untracked and ignored paths together hold more than " + strconv.Itoa(maxRemovalEntries) +
		" files and directories, more than the removal's dry run reads; the largest is " + termsafe.Sanitize(largest) +
		", with at least " + strconv.Itoa(most) + " (a dependency or build folder, say)"
}

// tooLargeRemedy is what settles a row past maxRemovalEntries for a landed
// lane, whose branch is merged.
const tooLargeRemedy = "running the step again does not try this lane's removal again: having looked at what the worktree holds, " +
	"remove it yourself with `git worktree remove --force <worktree>` and delete its branch, or first remove the largest of those " +
	"paths by its own path in the lane's worktree, and `abcd sweep` lists the worktree once it can be cleared"

// discardCommand is the discard of one run's lane. It names the run, since
// without one a newer run of the same issue is the one addressed.
func discardCommand(runID, laneID string) string {
	return "abcd implement step --run " + runID + " --discard " + laneID
}

// discardSaves says why a way out ends with the discard.
const discardSaves = "which saves the lane's commits to a bundle before it deletes the branch"

// tooLargeDiscard is the way past a row past maxRemovalEntries for a lane that
// did not land: its commits are on its branch alone, so both ways end with its
// discard.
func tooLargeDiscard(discard string) string {
	return "remove the largest of those paths by its own path in the lane's worktree, or, having looked at what the worktree holds, " +
		"remove it yourself with `git worktree remove --force <worktree>`; then, as the last step, run `" + discard + "`, " + discardSaves
}

// keptDiscard ends a lane whose handed-back worktree was kept for another
// reason.
func keptDiscard(discard string) string {
	return "to end the lane, settle what is named here, then run `" + discard + "`, " + discardSaves
}

// treeDigest is the digest of what stands at abs: its kind, size and
// modification time, and for a directory those of every entry below it by
// its path there, read without following a link. Each entry read spends one
// of budget.
func treeDigest(abs string, budget *int) (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(abs, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == abs && errors.Is(err, fs.ErrNotExist) {
				fmt.Fprintf(h, "absent\n")
				return nil
			}
			return err
		}
		if *budget--; *budget < 0 {
			return errTooMany
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(abs, p)
		fmt.Fprintf(h, "%s\x00%s\x00%d\x00%d\n", filepath.ToSlash(rel), fi.Mode().String(), fi.Size(), fi.ModTime().UnixNano())
		return nil
	})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// redacted is err's text with the home folder redacted, sanitised for a note.
func redacted(err error) string {
	return termsafe.Sanitize(fsutil.RedactHome(err.Error()))
}

// laneRetired is what retiring a landed lane did.
type laneRetired struct {
	// Kept is why the lane's worktree and branch were kept, "" when they were
	// removed.
	Kept string
	// Shown is the removal's dry run, whose listed paths went with the
	// worktree when it was removed.
	Shown removalRow
}

// note is the retirement for the run's record, after "removing its worktree
// and branch <branch>" or in its place: what the dry run listed that went
// with the worktree, or why both were kept.
func (r laneRetired) note() string {
	if r.Kept != "" {
		if r.Shown.TooLarge {
			return "kept its worktree and branch: " + r.Kept + "; nothing of the lane was removed: " + tooLargeRemedy
		}
		return "kept its worktree and branch: " + r.Kept + "; nothing of the lane was removed, and `abcd sweep` lists the worktree once it can be cleared"
	}
	if r.Shown.Path == "" {
		return "its worktree was already gone, so no dry run was drawn"
	}
	if len(r.Shown.Taken) == 0 {
		return "its dry run listed nothing beyond the commits"
	}
	return "its dry run listed " + strconv.Itoa(len(r.Shown.Taken)) + " path(s) no commit holds, which went with the worktree: " + r.Shown.names()
}

// keptRemoval is the reason a removal its dry run did not show was kept.
func keptRemoval(changed string) string {
	return "the lane's worktree is not as the removal's own dry run showed it: " + changed
}
