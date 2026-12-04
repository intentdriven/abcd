package release

// freeze.go — the cut's freeze (iss-2612022218224985, dcn-2612022235359298).
//
// The v0.18.0 cut was set for 01:00 on 2 December and waited until 04:07 for
// two pull requests: nothing made it take the default branch as it stood when
// its release was reserved, and the only guard against the wait was a line in
// a session's runbook. A release reservation (`abcd reserve rel-<tag>`) notes
// the freeze commit — origin's default branch as the reservation's own fetch
// left it, kept until the reservation is released (dcn-2612022305274369) — in
// the cutting copy's local tier, and `abcd launch ship`
// judges the cut's base against it: the emit step names the freeze and the
// time since it, and the roll refuses a base that is not the freeze commit
// unless --refreeze says why. The note is local rather than a field on the
// pushed reservation, because every peer's binary reads the reservation, and
// a field an older one does not know risks reading as an unreadable
// reservation, which holds every merge.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/localtier"
)

// freezeRelDir keeps one note per release, <tag>.json, in the local tier.
const freezeRelDir = localtier.RelDir + "/release/freeze"

// maxFreezeBytes bounds a note's read; a real one is a few hundred bytes.
const maxFreezeBytes = 4096

// freezeTagRe is the one spelling of a release a note is kept under: v and
// three plain numbers, as a release reservation's subject names it.
var freezeTagRe = regexp.MustCompile(`^v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})$`)

// Freeze is a release cut's freeze: the commit origin's default branch named
// when the release was reserved, and when.
type Freeze struct {
	// Release is the release reserved, vX.Y.Z.
	Release string `json:"release"`
	// Commit is the freeze commit, and Branch the remote-tracking ref it was
	// read from (refs/remotes/origin/<default>).
	Commit string `json:"commit"`
	Branch string `json:"branch"`
	// At is when the reservation took the freeze.
	At time.Time `json:"at"`
}

// FreezeCheck is a cut's base judged against its freeze.
type FreezeCheck struct {
	Freeze Freeze `json:"freeze"`
	// Tip is the commit the freeze's branch named when the cut was judged:
	// origin's default branch as this copy last fetched it. No judgement
	// fetches, so a tip behind origin's own shows the read is stale
	// (dcn-2612030049145636 says what a stale read can and cannot do).
	Tip string `json:"tip"`
	// Base is the cut's base on the default branch: HEAD's merge base with
	// Tip.
	Base string `json:"base"`
	// Held reports that Base is the freeze commit.
	Held bool `json:"held"`
	// Later counts the commits on the default branch after the freeze that
	// the cut carries; 0 when it holds the freeze or its base is older.
	Later int `json:"later,omitempty"`
	// Waited is the time from the freeze to the judgement.
	Waited        time.Duration `json:"-"`
	WaitedSeconds int64         `json:"waited_seconds"`
	// Refreeze is the reason --refreeze gave for cutting from Base, set by
	// the front door that admitted it.
	Refreeze string `json:"refreeze,omitempty"`
}

// FreezeNotePath is the repository-relative path of the note kept for
// release tag.
func FreezeNotePath(tag string) string { return freezeRelDir + "/" + tag + ".json" }

// NoteFreeze notes the freeze of release tag in root's local tier: the commit
// origin's default branch names now, read at its remote-tracking ref, which
// the reservation's fetch has just moved. Only a reservation made afresh
// notes one: a renewal or a take-over keeps the note its copy holds and, in a
// copy that holds none, takes none, so a cut resumed in another copy is never
// judged against a later default branch than the one it was cut from
// (dcn-2612030049145636). A note already kept for the release stands, so a
// cut resumed by reserving again keeps its freeze; only a release
// (ForgetFreeze) clears it. It returns the note now kept, and kept reports
// that the note was already there, so a surface says it was kept from its
// own time rather than taken now. A clone that names no default branch of
// origin has nothing to freeze, and that is an error.
func NoteFreeze(root, tag string, at time.Time) (f Freeze, kept bool, err error) {
	if !freezeTagRe.MatchString(tag) {
		return Freeze{}, false, fmt.Errorf("release %q is not vX.Y.Z", tag)
	}
	if f, ok, err := ReadFreeze(root, tag); err == nil && ok {
		return f, true, nil
	}
	ref := gitutil.TrackedDefaultBranch(root, "origin")
	if ref == "" {
		return Freeze{}, false, errors.New("this clone names no default branch of origin, so there is no freeze to note")
	}
	if !plainRemoteBranch(ref) {
		return Freeze{}, false, fmt.Errorf("origin's default branch reads as %q, which is not a plain remote-tracking branch name, so no freeze is noted", ref)
	}
	commit, err := gitutil.RunCappedAsStored(root, 4096, "rev-parse", "--verify", ref+"^{commit}")
	if err != nil {
		return Freeze{}, false, fmt.Errorf("reading %s: %w", ref, err)
	}
	f = Freeze{Release: tag, Commit: commit, Branch: ref, At: at.UTC().Truncate(time.Second)}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return Freeze{}, false, err
	}
	rel := freezeRelDir + "/" + tag + ".json"
	if err := localtier.Untracked(root, rel); err != nil {
		return Freeze{}, false, err
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return Freeze{}, false, err
	}
	defer r.Close()
	if err := fsutil.WriteFileAtomicInRoot(r, rel, append(data, '\n'), 0o600); err != nil {
		return Freeze{}, false, err
	}
	return f, false, nil
}

// ForgetFreeze removes the freeze noted for release tag, as releasing the
// reservation ends the cut: the next reservation of the release takes a
// freeze of its own. A release with no note is no error.
func ForgetFreeze(root, tag string) error {
	if !freezeTagRe.MatchString(tag) {
		return fmt.Errorf("release %q is not vX.Y.Z", tag)
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer r.Close()
	if err := r.Remove(freezeRelDir + "/" + tag + ".json"); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// ReadFreeze reads the freeze noted for release tag in root's local tier;
// ok is false when none is noted. A note that does not read as a freeze of
// tag is an error, never a freeze.
func ReadFreeze(root, tag string) (Freeze, bool, error) {
	if !freezeTagRe.MatchString(tag) {
		return Freeze{}, false, fmt.Errorf("release %q is not vX.Y.Z", tag)
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return Freeze{}, false, err
	}
	defer r.Close()
	rel := freezeRelDir + "/" + tag + ".json"
	data, err := localtier.ReadInRoot(r, rel, maxFreezeBytes)
	if os.IsNotExist(err) {
		return Freeze{}, false, nil
	}
	if err != nil {
		return Freeze{}, false, err
	}
	var f Freeze
	if err := json.Unmarshal(data, &f); err != nil {
		return Freeze{}, false, fmt.Errorf("%s does not read as a freeze: %w", rel, err)
	}
	if f.Release != tag || !gitutil.IsFullSHA(f.Commit) || f.At.IsZero() {
		return Freeze{}, false, fmt.Errorf("%s does not read as a freeze of %s", rel, tag)
	}
	if !plainRemoteBranch(f.Branch) {
		return Freeze{}, false, fmt.Errorf("%s does not read as a freeze of %s: its branch is not a plain remote-tracking branch name", rel, tag)
	}
	return f, true, nil
}

// remoteBranchRe is the plain spelling of a remote-tracking branch: under
// refs/remotes/, in the characters a branch name is spelt with. It leaves out
// every character of git's revision syntax: `@{`, `^`, `~` and `:`.
var remoteBranchRe = regexp.MustCompile(`^refs/remotes/[A-Za-z0-9._/+-]+$`)

// plainRemoteBranch reports whether ref names a remote-tracking branch and
// nothing else, so a note handed to git as a positional argument is a branch
// and never a revision expression or an option: safe to pass as one
// (gitutil.RefIsSafe), in remoteBranchRe's characters, with no `..`, and no
// component that is empty, starts with "." or "-", or ends with "." or
// ".lock".
func plainRemoteBranch(ref string) bool {
	if !gitutil.RefIsSafe(ref) || !remoteBranchRe.MatchString(ref) || strings.Contains(ref, "..") {
		return false
	}
	parts := strings.Split(ref, "/")
	if len(parts) < 4 {
		return false
	}
	for _, part := range parts {
		if part == "" || strings.HasPrefix(part, ".") || strings.HasPrefix(part, "-") ||
			strings.HasSuffix(part, ".") || strings.HasSuffix(part, ".lock") {
			return false
		}
	}
	return true
}

// JudgeFreeze judges root's HEAD against freeze f at now: the cut's base on
// the default branch is HEAD's merge base with the freeze's branch as last
// fetched, and the cut holds the freeze when that base is the freeze commit.
// A commit the release branch carries that the default branch does not, a
// fix on the branch, moves no base; a merge or rebase onto a later default
// branch does, and Later counts the commits it took.
//
// It never fetches. Read stale, the branch can pass a wrong base: default
// branch commits the cut took by a route that leaves the tracking branch
// where it was are not on it, so they move no base. It refuses a correct
// base only in a copy whose tracking branch predates the freeze, one holding
// a note copied in from the copy that took it. Tip names the commit judged
// against, so either shows, and a fetch of origin before the roll ends both
// (dcn-2612030049145636).
func JudgeFreeze(root string, f Freeze, now time.Time) (FreezeCheck, error) {
	c := FreezeCheck{Freeze: f, Waited: now.Sub(f.At).Truncate(time.Second)}
	if c.Waited < 0 {
		c.Waited = 0
	}
	c.WaitedSeconds = int64(c.Waited / time.Second)
	if !plainRemoteBranch(f.Branch) || !gitutil.IsFullSHA(f.Commit) {
		return c, fmt.Errorf("the freeze of %s names %q at %q, which is not a plain remote-tracking branch and a full commit sha", f.Release, f.Branch, f.Commit)
	}
	tip, err := gitutil.RunCappedAsStored(root, 4096, "rev-parse", "--verify", f.Branch+"^{commit}")
	if err != nil {
		return c, fmt.Errorf("reading %s as this copy last fetched it: %w", f.Branch, err)
	}
	c.Tip = tip
	base, err := gitutil.RunCappedAsStored(root, 4096, "merge-base", "HEAD", tip)
	if err != nil {
		return c, fmt.Errorf("reading the cut's base on %s: %w", f.Branch, err)
	}
	c.Base = base
	if base == f.Commit {
		c.Held = true
		return c, nil
	}
	later, err := gitutil.IsAncestorAsStored(root, f.Commit, base)
	if err != nil {
		return c, err
	}
	if later {
		n, err := gitutil.RunCappedAsStored(root, 4096, "rev-list", "--count", f.Commit+".."+base)
		if err != nil {
			return c, err
		}
		if c.Later, err = strconv.Atoi(strings.TrimSpace(n)); err != nil {
			return c, err
		}
	}
	return c, nil
}

// Line is the sentence a surface names the freeze by: the commit, the
// reservation that took it, the wait since, the branch's commit the cut was
// judged against, so a stale read shows, and whether the cut holds it.
func (c FreezeCheck) Line() string {
	branch := strings.TrimPrefix(c.Freeze.Branch, "refs/remotes/")
	s := fmt.Sprintf("%s, %s when rel-%s was reserved at %s, %s ago; judged against %s at %s, as this copy last fetched it",
		short(c.Freeze.Commit), branch, c.Freeze.Release, c.Freeze.At.UTC().Format(time.RFC3339), c.Waited,
		branch, short(c.Tip))
	switch {
	case c.Held:
		return s + "; the cut's base is the freeze"
	case c.Refreeze != "":
		return s + "; the cut is refrozen at " + short(c.Base) + ": " + c.Refreeze
	case c.Later > 0:
		return fmt.Sprintf("%s; the cut's base is %s, %d commit(s) the default branch took after the freeze", s, short(c.Base), c.Later)
	}
	return s + "; the cut's base " + short(c.Base) + " comes before the freeze, or the default branch was rewritten since"
}

// short is a commit's first twelve characters.
func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}
