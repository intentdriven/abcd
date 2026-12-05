package claim

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/lease"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// abcd's own branches on a forge live in one folder, abcd/
// (dcn-2612021307051685): the reservations under abcd/reserve/, the status
// branches under abcd/status/ and the spot-check's store at abcd/spotcheck.
// One ignore rule (a negative fetch refspec for refs/heads/abcd/*) keeps every
// family out of a clone that does not want them, and one pattern names them
// to the forge's rulesets, the shell guard and the sweep.
//
// The release that moved them writes only the new names and reads the old
// ones as well, so an account still running an older release is seen; a later
// release drops the old read. Every old name is a Legacy constant here, and
// no other file spells one.
const (
	// Folder is the one folder abcd's branches live in. A branch named
	// Folder itself cannot stand beside it: git keeps refs/heads/abcd and
	// refs/heads/abcd/<name> as a file and a directory of one name, and so
	// for a branch named after a family's folder. FolderClash names them;
	// ahoy worktree add and land refuse them, and the committed pre-push hook
	// refuses a push that writes one. A branch made on the forge directly is
	// outside all three.
	Folder = "abcd"
	// FolderRefPrefix is the folder as a ref prefix on the remote: the one
	// pattern every family sits under.
	FolderRefPrefix = "refs/heads/" + Folder + "/"

	// LegacyRefPrefix is where a release before the folder kept the
	// reservations on the remote, and LegacyTrackingPrefix where this
	// checkout keeps what it last fetched of them.
	LegacyRefPrefix      = "refs/heads/abcd-reserved/"
	LegacyTrackingPrefix = "refs/remotes/" + Remote + "/abcd-reserved/"
	// LegacyStatusRefPrefix and LegacyStatusTrackingPrefix are the status
	// branches' names before the folder.
	LegacyStatusRefPrefix      = "refs/heads/abcd-status/"
	LegacyStatusTrackingPrefix = "refs/remotes/" + Remote + "/abcd-status/"
	// LegacySpotcheckBranch is the spot-check's store branch before the
	// folder.
	LegacySpotcheckBranch = "abcd-spotcheck"
)

// FolderClash reports whether branch is a name abcd refuses because it would
// stand where its folder of branches, or one of its families' folders,
// stands: abcd, abcd/reserve or abcd/status, in any case, since a
// case-insensitive filesystem keeps refs/heads/ABCD and the folder abcd/ as
// one name. The committed pre-push hook refuses the same three.
func FolderClash(branch string) bool {
	name := strings.TrimPrefix(branch, "refs/heads/")
	for _, clash := range []string{Folder, strings.TrimSuffix(strings.TrimPrefix(RefPrefix, "refs/heads/"), "/"),
		strings.TrimSuffix(strings.TrimPrefix(StatusRefPrefix, "refs/heads/"), "/")} {
		if strings.EqualFold(name, clash) {
			return true
		}
	}
	return false
}

// BelowRecord reports whether branch sits one or more segments below a
// record's branch under a reservation or status prefix (abcd/reserve/<id>/x),
// or below the spot-check's store (abcd/spotcheck/x), under either name: no
// branch abcd writes is named so, and while one stands origin refuses the
// branch it sits below. ahoy worktree add and land refuse one, and the
// committed pre-push hook refuses a push that writes one.
func BelowRecord(branch string) bool {
	ref := "refs/heads/" + strings.TrimPrefix(branch, "refs/heads/")
	for _, p := range []string{RefPrefix, LegacyRefPrefix, StatusRefPrefix, LegacyStatusRefPrefix} {
		if rest, ok := strings.CutPrefix(ref, p); ok && strings.Contains(rest, "/") {
			return true
		}
	}
	for _, store := range []string{SpotcheckBranch, LegacySpotcheckBranch} {
		if strings.HasPrefix(ref, "refs/heads/"+store+"/") {
			return true
		}
	}
	return false
}

// FolderClashReason is the refusal's words for a branch FolderClash or
// BelowRecord names.
const FolderClashReason = "a branch named abcd, abcd/reserve or abcd/status, or one below a record's branch or the spot-check's store (abcd/reserve/<id>/x, abcd/status/<name>/x, abcd/spotcheck/x), cannot stand beside the abcd/ folder abcd keeps its own branches in (reservations, status branches and the spot-check's store), so abcd refuses that name"

// legacyReservations is the reservations' old names, fetched beside the
// reservations' own refspec with pruning, so a reservation an older release
// wrote is read and one it no longer holds leaves nothing behind.
const legacyReservationsRefspec = "+" + LegacyRefPrefix + "*:" + LegacyTrackingPrefix + "*"

// subjectOf is the subject a reservation tracking ref names under either
// name, and whether it is the old name; ok is false for a ref under neither.
func subjectOf(ref string) (id string, legacy, ok bool) {
	if id, ok := strings.CutPrefix(ref, TrackingPrefix); ok {
		return id, false, true
	}
	if id, ok := strings.CutPrefix(ref, LegacyTrackingPrefix); ok {
		return id, true, true
	}
	return "", false, false
}

// subject is subjectOf's id alone, "" for a ref under neither name.
func subject(ref string) string {
	id, _, _ := subjectOf(ref)
	return id
}

// remoteRefOf is the branch on origin a reservation tracking ref copies: the
// new name's or the old name's, as the ref is.
func remoteRefOf(ref string) string {
	if id, legacy, ok := subjectOf(ref); ok && legacy {
		return LegacyRefPrefix + id
	}
	return RefPrefix + subject(ref)
}

// trackedTip is one reservation tracking ref as listed: its ref, the object
// it names and that object's committer date (0 when it reads none).
type trackedTip struct {
	ref, sha string
	date     int64
}

// trackedReservations is every reservation tracking ref this checkout holds,
// under both names, whose subject begins with sub ("" for every one), one per
// subject (pickTracked), in subject order: picked. shadowed is the other ref
// of each subject held under both names, by subject, for a reader that acts
// on each branch (the sweep) rather than on the subject.
func trackedReservations(g viewGit, root, sub string, now time.Time) (picked []string, shadowed map[string]string, err error) {
	newPat, oldPat := TrackingPrefix, LegacyTrackingPrefix
	if sub != "" {
		newPat, oldPat = TrackingPrefix+sub+"*", LegacyTrackingPrefix+sub+"*"
	}
	out, err := g.local(root, 1<<20, "for-each-ref", "--format=%(refname) %(objectname) %(committerdate:unix)", newPat, oldPat)
	if err != nil {
		return nil, nil, err
	}
	type pair struct{ cur, old *trackedTip }
	by := map[string]*pair{}
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) < 2 {
			continue
		}
		id, legacy, ok := subjectOf(f[0])
		if !ok || id == "" || !strings.HasPrefix(id, sub) {
			continue
		}
		t := &trackedTip{ref: f[0], sha: f[1]}
		if len(f) > 2 {
			t.date, _ = strconv.ParseInt(f[2], 10, 64)
		}
		p := by[id]
		if p == nil {
			p = &pair{}
			by[id] = p
		}
		if legacy {
			p.old = t
		} else {
			p.cur = t
		}
	}
	ids := make([]string, 0, len(by))
	for id := range by {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	shadowed = map[string]string{}
	for _, id := range ids {
		p := by[id]
		switch {
		case p.old == nil:
			picked = append(picked, p.cur.ref)
		case p.cur == nil:
			picked = append(picked, p.old.ref)
		default:
			win, lose := pickTracked(*p.cur, *p.old, now, func(a, b string) bool { return g.ancestor(root, a, b) })
			picked = append(picked, win.ref)
			shadowed[id] = lose.ref
		}
	}
	return picked, shadowed, nil
}

// pickTracked chooses between a subject's branch under the new name (cur)
// and under the old (old), both held: the one that carries the other's
// history, else the one whose tip was written later, the new name on a tie
// (dcn-2612041849378860). A branch the new release wrote over an old one
// carries it, so the old one is spent history; an older release that writes
// the old name after the new one was made writes a line the new one does not
// carry, and its later act is the one a reader is shown.
//
// A tip dated more than lease.Skew ahead of the reader's clock (now) is
// never read as later than the other (dcn-2612050151545962, amended): where
// the old name's tip alone is dated that far ahead, the new name's is shown;
// where the new name's alone is, the old name's is shown, since an act this
// release makes over an old branch carries it and ancestry has already
// decided that case; where both are, the new name's. A date is its writer's
// word alone, and one dated ahead would otherwise be shown over every honest
// act for as long as the clock stays behind it. It is not clamped to the time
// this copy first fetched it, which would still show it over the other until
// that branch's next act. Dates are compared as the integers git prints,
// never as converted times, so a date near the top of int64 is ahead too.
// isAncestor(a, b) reports whether commit a is an ancestor of commit b.
func pickTracked(cur, old trackedTip, now time.Time, isAncestor func(a, b string) bool) (win, lose trackedTip) {
	limit := now.Add(lease.Skew).Unix()
	curAhead, oldAhead := cur.date > limit, old.date > limit
	switch {
	case cur.sha == old.sha, isAncestor(old.sha, cur.sha):
		return cur, old
	case isAncestor(cur.sha, old.sha):
		return old, cur
	case curAhead && !oldAhead:
		return old, cur
	case oldAhead:
		return cur, old
	case old.date > cur.date:
		return old, cur
	}
	return cur, old
}

// ancestor reports whether commit a is an ancestor of commit b, read as
// stored; false when git cannot say.
func (g viewGit) ancestor(root, a, b string) bool {
	if !gitutil.IsFullSHA(a) || !gitutil.IsFullSHA(b) {
		return false
	}
	trace("merge-base", "--is-ancestor", a, b)
	// An unbound reader still bounds this one walk, which a hook can reach,
	// as it bounds the kept file's check (keptCtx): a hung git must not hold
	// the hook, and a walk it ends reads as not an ancestor.
	ctx, cancel := keptCtx(g)
	defer cancel()
	_, no, err := gitutil.RunCappedExitOneAsStoredContext(ctx, root, 4096, "merge-base", "--is-ancestor", a, b)
	return err == nil && !no
}

// trackedFor is the tracking ref a reader reads id's reservation from: the
// one trackedReservations picks when this checkout holds either name, else
// the new name's, which then holds nothing.
func trackedFor(g viewGit, root, id string, now time.Time) string {
	refs, _, err := trackedReservations(g, root, id, now)
	if err == nil {
		for _, ref := range refs {
			if subject(ref) == id {
				return ref
			}
		}
	}
	return trackingName(id)
}

// pushParent is the parent a reservation act writes its commit on, given the
// tip it judged (parent): the act always pushes the new name, so a tip read
// from the old name is built on only while the new name holds nothing, which
// makes the new branch carry the old one's history; where the new name holds
// a line of its own, the act is built on that line's tip, so the push stays a
// fast-forward of the branch it moves.
func pushParent(root, id, parent string) string {
	if parent == "" {
		return parent
	}
	old, _, _, err := resolveRef(root, LegacyTrackingPrefix+id)
	if err != nil || old != parent {
		return parent
	}
	if cur, typ, ok, err := resolveRef(root, trackingName(id)); err == nil && ok && typ == "commit" {
		return cur
	}
	return parent
}

// StatusLabel is a status branch as a line names it, by its new name:
// abcd/status/<name>.
func StatusLabel(name string) string { return gitutil.ShortRef(StatusRefPrefix + name) }
