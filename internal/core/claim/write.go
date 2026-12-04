package claim

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/lease"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/localtier"
)

// writeCommit writes one reservation act's commit: writeEmptyCommit, as the
// person the act prepared, dated by its clock, on the parent the push to the
// new name can fast-forward (pushParent, folder.go).
func writeCommit(p *prepared, m commitMessage, tree, parent string) (string, error) {
	return writeEmptyCommit(p.root, p.who, p.now, m, tree, pushParent(p.root, p.id, parent))
}

// writeEmptyCommit writes one commit of m's family with `git commit-tree`: the
// empty tree, the parent when there is one, and the message on standard input.
// It touches no HEAD, index or working tree, so a detached HEAD, a dirty tree
// or a rebase in progress makes no difference. Author and committer are who,
// dated at now. The message is measured and judged once more here
// (checkText), so no caller can write one over the cap or past the outbound
// policy.
func writeEmptyCommit(root string, who identity, now time.Time, m commitMessage, tree, parent string) (string, error) {
	f := m.messageFamily()
	if r, ok := m.(message); ok {
		if why := unwritableWithdrawals(r.Withdrawn); why != "" {
			return "", refuse("the commit composed for %s was not written: %s; %s", r.Record, why, nothingPushed)
		}
	}
	text := m.text()
	if err := checkText(root, f, text); err != nil {
		return "", err
	}
	if r, ok := m.(message); ok {
		if why := footprintReadBack(r, text); why != "" {
			return "", refuse("the commit composed for %s was not written: %s; %s", r.Record, why, nothingPushed)
		}
	}
	date := "@" + strconv.FormatInt(now.Unix(), 10) + " +0000"
	env := []string{
		"GIT_AUTHOR_NAME=" + who.Name, "GIT_AUTHOR_EMAIL=" + who.Email, "GIT_AUTHOR_DATE=" + date,
		"GIT_COMMITTER_NAME=" + who.Name, "GIT_COMMITTER_EMAIL=" + who.Email, "GIT_COMMITTER_DATE=" + date,
	}
	args := []string{"commit-tree", tree}
	if parent != "" {
		args = append(args, "-p", parent)
	}
	args = append(args, "-F", "-")
	out, _, err := personalGit(root, text, env, args...)
	if err != nil {
		return "", refuse("git could not write the %s commit: %v; %s", f.name, err, nothingPushed)
	}
	sha := strings.TrimSpace(out)
	if !gitutil.IsFullSHA(sha) {
		return "", refuse("git named the %s commit %s, which is not an object name; %s", f.name, echo(sha), nothingPushed)
	}
	return sha, nil
}

// footprintReadBack is why text, the message composed for m, may not be
// written, "" when it may: the footprint every reader reads back from it
// (collectTrailers, as parseMessage reads it) must be exactly the footprint
// m was composed with, path for path, so a reservation names the same paths
// to its writer and to every reader. It judges only what abcd writes; a tip
// already on origin is read as it always was.
func footprintReadBack(m message, text string) string {
	back := collectTrailers(text, reservationFamily.keys).vals[keyFootprint]
	if len(back) != len(m.Footprint) {
		return "its footprint does not read back as it was written"
	}
	for i, p := range m.Footprint {
		if back[i] != p {
			return "a footprint path does not read back exactly as it was written"
		}
	}
	return ""
}

// unwritableWithdrawals is why no commit may carry ws, "" when one may: no
// commit carries a login, so every withdrawal names its holder by a holder id
// or by preIDMarker (pushable), whichever act composed it, and a release
// holds one entry for each pull request (oneEach), so none is listed twice.
// It names no holder.
func unwritableWithdrawals(ws []Withdrawal) string {
	seen := map[int]bool{}
	for _, w := range ws {
		switch {
		case !validHolderID(w.By) && !w.preID():
			return fmt.Sprintf("#%d's withdrawal names its holder by neither a holder id nor the marker for a holder from before the holder id, and nothing abcd pushes may carry a login", w.Number)
		case seen[w.Number]:
			return fmt.Sprintf("it lists #%d twice, and a release holds one entry for each pull request", w.Number)
		}
		seen[w.Number] = true
	}
	return ""
}

// readTip reads the commit ref names in this checkout's object store as the
// tip of record's reservation branch. ok is false when the ref does not exist.
func readTip(root, record, ref, tree string, fetchedAt time.Time, keep bool) (t tip, ok bool, err error) {
	return readTipIn(viewGit{}, root, record, ref, tree, fetchedAt, keep)
}

// readTipIn is readTip with its git run through g.
func readTipIn(g viewGit, root, record, ref, tree string, fetchedAt time.Time, keep bool) (t tip, ok bool, err error) {
	name, typ, ok, err := g.resolveRef(root, ref)
	if err != nil || !ok {
		return tip{}, false, err
	}
	if typ != "commit" {
		return tip{head: dated(g, root, head{Commit: name, Unreadable: reasonNoObject}, fetchedAt, keep)}, true, nil
	}
	h, m, err := readCommitIn(g, root, name, tree, fetchedAt, keep, reservationParser(record))
	if err != nil {
		return tip{}, false, fmt.Errorf("reading %s: %w", ref, err)
	}
	return tip{head: h, message: m}, true, nil
}

// resolveRef is the object ref names in this checkout and its type as stored
// (storedGit: a replace ref standing a commit in for a blob does not make the
// blob read as a commit); ok is false when the ref does not exist.
func resolveRef(root, ref string) (name, typ string, ok bool, err error) {
	return resolveRefCtx(context.Background(), root, ref)
}

// resolveRefCtx is resolveRef bound to ctx.
func resolveRefCtx(ctx context.Context, root, ref string) (name, typ string, ok bool, err error) {
	out, err := storedGitCtx(ctx, root, 64<<10, "for-each-ref", "--format=%(refname) %(objectname) %(objecttype)", ref)
	if err != nil {
		return "", "", false, fmt.Errorf("reading %s: %w", ref, err)
	}
	// for-each-ref matches a pattern by leading path components, so only the
	// line naming the ref exactly counts.
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) == 3 && f[0] == ref {
			name, typ = f[1], f[2]
		}
	}
	if name == "" {
		return "", "", false, nil
	}
	if !gitutil.IsFullSHA(name) {
		return "", "", false, fmt.Errorf("reading %s: git named its object %s", ref, echo(name))
	}
	return name, typ, true, nil
}

// readCommit reads the commit object name in this checkout's object store as
// a commit of the family parse reads, through parseTip. The object is read
// through a bounded read; one past the bound is unreadable, never truncated
// into something that parses. Its size is asked first, which git reads from
// the object's header, so one past the bound is never streamed through the
// read at all. An unreadable commit whose date cannot be read is dated from
// when this copy first fetched it (dated). The error is git's, for its caller
// to say what it was reading.
func readCommit[M any](root, name, tree string, fetchedAt time.Time, keep bool, parse func(string) (M, string)) (head, M, error) {
	return readCommitIn(viewGit{}, root, name, tree, fetchedAt, keep, parse)
}

// readCommitIn is readCommit with its git run through g.
func readCommitIn[M any](g viewGit, root, name, tree string, fetchedAt time.Time, keep bool, parse func(string) (M, string)) (head, M, error) {
	var zero M
	size, err := g.stored(root, 32, "cat-file", "-s", name)
	if err != nil {
		return head{}, zero, err
	}
	n, err := strconv.ParseInt(strings.TrimSpace(size), 10, 64)
	if err != nil {
		return head{}, zero, fmt.Errorf("git gave the size of %s as %s", name, echo(size))
	}
	var obj string
	if n <= maxObjectBytes {
		obj, err = g.stored(root, maxObjectBytes, "cat-file", "commit", name)
	}
	// A read the bound context ended is not an object too big: it answers the
	// context's error, never a tip made unreadable and dated from the fetch.
	if g.bound() && g.ctx.Err() != nil {
		if err == nil {
			err = fmt.Errorf("git cat-file commit %s: %w", name, g.ctx.Err())
		}
		return head{}, zero, err
	}
	if n > maxObjectBytes || overCap(err) {
		h := head{Commit: name, Unreadable: reasonObjectTooBig}
		// The object is too big to parse, but git reads its date, from the
		// object as stored.
		if out, derr := g.stored(root, 256, "show", "-s", "--format=%ct", name); derr == nil {
			if sec, perr := strconv.ParseInt(strings.TrimSpace(out), 10, 64); perr == nil {
				h.WrittenAt = time.Unix(sec, 0).UTC()
			}
		}
		return dated(g, root, h, fetchedAt, keep), zero, nil
	}
	if err != nil {
		return head{}, zero, err
	}
	h, m := parseTip(name, []byte(obj), tree, parse)
	return dated(g, root, h, fetchedAt, keep), m, nil
}

// undatedRelDir keeps, per tip, when this copy first fetched an unreadable
// tip whose commit date cannot be read.
const undatedRelDir = stateRelDir + "/undated"

// dated gives an unreadable commit whose date could not be read the time
// this copy first fetched it, so its hold is the default lease from then
// rather than from the year 1. The first time is kept in the local tier, so a
// later fetch does not restart the hold; if it cannot be kept, the fetch at
// hand is the time. keep is false for a reader that writes nothing (the view),
// which reads a kept time and records none.
func dated(g viewGit, root string, h head, fetchedAt time.Time, keep bool) head {
	if h.Unreadable == "" || !h.WrittenAt.IsZero() {
		return h
	}
	h.WrittenAt, h.DatedFromFetch = firstFetched(g, root, h.Commit, fetchedAt, keep), true
	return h
}

// firstFetched is when this copy first fetched commit, recorded as at when
// nothing records it yet and keep allows it (keptFetch).
func firstFetched(g viewGit, root, commit string, at time.Time, keep bool) time.Time {
	at = at.UTC().Truncate(time.Second)
	if first, ok := keptFetch(g, root, commit, at, keep); ok {
		return first
	}
	if keep {
		keepFetch(root, commit, at)
	}
	return at
}

// keptFetch is the time kept for when this copy first fetched commit; ok is
// false when none is kept. With keep, a kept time more than lease.Skew after
// at, kept while this copy's clock ran fast, is kept again as at and answered
// as at, so it holds no longer than one kept now would. Its tracked check
// runs through g: for the stop check's view (g.sightings), once per call of
// MergeHoldsContext, shared by every sighting it reads
// (viewGit.sightingsUntracked).
func keptFetch(g viewGit, root, commit string, at time.Time, keep bool) (time.Time, bool) {
	at = at.UTC().Truncate(time.Second)
	if !gitutil.IsFullSHA(commit) {
		return time.Time{}, false
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return time.Time{}, false
	}
	defer r.Close()
	var data []byte
	switch {
	case g.sightings != nil:
		if data, err = fsutil.ReadGuardedInRoot(r, undatedRelDir+"/"+commit, 64); err == nil {
			err = g.sightingsUntracked(root)
		}
	case g.bound():
		data, err = localtier.ReadInRootContext(g.ctx, r, undatedRelDir+"/"+commit, 64)
	default:
		data, err = localtier.ReadInRoot(r, undatedRelDir+"/"+commit, 64)
	}
	if err != nil {
		return time.Time{}, false
	}
	first, err := time.Parse(time.RFC3339, strings.TrimSpace(string(data)))
	if err != nil {
		return time.Time{}, false
	}
	if keep && lease.Ahead(first, at) {
		keepFetch(root, commit, at)
		return at, true
	}
	return first.UTC(), true
}

// keepFetch records at as when this copy first fetched commit, best effort:
// a time it cannot keep leaves the reading at hand to count from at.
func keepFetch(root, commit string, at time.Time) {
	if !gitutil.IsFullSHA(commit) {
		return
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return
	}
	defer r.Close()
	for _, d := range []string{stateRelDir, undatedRelDir} {
		if err := r.Mkdir(d, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
			return
		}
	}
	_ = fsutil.WriteFileAtomicInRoot(r, undatedRelDir+"/"+commit, []byte(stamp(at)+"\n"), stateMode)
}
