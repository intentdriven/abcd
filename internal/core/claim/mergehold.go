package claim

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/lease"
)

// The merge hold (itd-2609151838312703 C7, spc-2610150728396006 step 4): the
// one judgement every verb that lands work makes before it arms or queues a
// merge, the implement loop's land fence and `abcd land` alike. Under the
// concurrent-sessions rule a session cutting a release has the final say on
// what merges before its tag, so the cutting copy's own landing is its ruling,
// and every other session's, the same person's other copy included, waits
// for the cutting session to merge or hold it.
//
// The judgement is: fetch the reservations, which reads origin's release tags
// with them (FetchMergeHold); keep this copy's first sighting of each release
// reservation dated more than lease.Skew ahead, whichever fetch brought it, so
// it holds a day (an unreadable one its default hold) from that sighting and
// no longer; hold the merge while any release is being cut that is not this
// copy's own, an unreadable release within its default hold included
// (MergeHolds, Snapshot.Holds); and arm nothing when the fetch fails, since a
// hold it cannot see may be there. A checkout with no remote named origin has
// no reservations and is never held. Each caller words the refusal's last
// clause and its next step; the hold's own words are here.
//
// A release dated more than lease.Skew ahead whose first sighting cannot be
// kept, in a checkout with no local tier or one whose tier cannot be written,
// would be counted from every reading and hold for ever, so it is not counted
// as a hold: it is returned in Ahead, and the caller names it (Notice). The
// local tier is never made for it. An honest cut is reserved on a clock within
// lease.Skew of the reader's, so this lets no merge past one, with one limit:
// a cutting copy whose clock runs more than lease.Skew fast is not counted by
// a checkout that cannot keep a sighting.

// MergeHold is the releases that hold a merge from this copy: every release
// being cut, as last fetched, but this copy's own.
type MergeHold struct {
	Holds []Hold
	// Ahead is every release being cut, but this copy's own, that is dated
	// more than lease.Skew ahead (or not dated) with no first sighting kept
	// here: dated ahead and not counted as a hold.
	Ahead []Hold
}

// Held reports whether any release holds the merge.
func (m MergeHold) Held() bool { return len(m.Holds) > 0 }

// Reason names each release holding the merge, its holder and until when,
// and why it holds: "release v0.16.0 is being cut by maya, until <time>, and
// a session cutting a release has the final say on what merges before its
// tag". A caller adds what it does not do. "" when nothing holds.
func (m MergeHold) Reason() string {
	if !m.Held() {
		return ""
	}
	reasons := make([]string, 0, len(m.Holds))
	for _, h := range m.Holds {
		until := stamp(h.EffectiveExpiry)
		switch {
		case h.Unreadable != "":
			reasons = append(reasons, fmt.Sprintf("release %s is held by an unreadable reservation (%s), until %s",
				h.Release, h.Unreadable, until))
		case h.Mine:
			reasons = append(reasons, fmt.Sprintf("release %s is being cut by %s, until %s", h.Release, h.yourCopy(), until))
		default:
			reasons = append(reasons, fmt.Sprintf("release %s is being cut by %s, until %s", h.Release, claimedName(h.Holder, h.claimed), until))
		}
	}
	return strings.Join(reasons, "; ") + ", and a session cutting a release has the final say on what merges before its tag"
}

// yourCopy names the copy of the reader's own that holds a release
// (yourCopyAt).
func (h Hold) yourCopy() string {
	if h.siblingUnlooked {
		return "another copy of yours"
	}
	return yourCopyAt(h.Sibling)
}

// Waits is what ends each hold, for the caller's next step: the copy cutting
// the release merges it, or that copy's holder releases the hold, or the tag
// reaches origin, or the hold lapses unrenewed (lapses). Another person's hold is named by
// its subject and its holder id, which names no one a reader could ask, so
// the words say what ends it rather than whom to ask. "" when nothing holds.
func (m MergeHold) Waits() string {
	waits := make([]string, 0, len(m.Holds))
	for _, h := range m.Holds {
		switch {
		case h.Unreadable != "":
			waits = append(waits, "wait until "+h.Release+" is tagged or the hold ends at "+stamp(h.EffectiveExpiry))
		case h.Mine && h.Sibling != "":
			waits = append(waits, "merge it from "+h.Sibling+", the worktree cutting "+h.Release+", or wait until "+h.Release+" is tagged, that copy releases "+h.Subject+lapses(h))
		case h.Mine:
			waits = append(waits, "merge it from the copy cutting "+h.Release+", or wait until "+h.Release+" is tagged, that copy releases "+h.Subject+lapses(h))
		default:
			// The wait comes last, so a caller's ", then run ... again"
			// follows it and never reads as an instruction to the
			// cutting copy.
			waits = append(waits, "the copy cutting "+h.Release+" may merge this itself; otherwise wait until "+h.Release+" is tagged, or until "+h.Subject+
				", held by "+claimedName(h.Holder, h.claimed)+" from that copy, is released"+lapses(h))
		}
	}
	return strings.Join(waits, "; ")
}

// lapses is the last way a readable hold ends, for Waits: its lapse, after
// which nothing holds the merge and no person need say so
// (iss-2610241107191205).
func lapses(h Hold) string {
	return " or the hold lapses at " + stamp(h.EffectiveExpiry) + " unrenewed, when nothing holds the merge"
}

// Notice is the one line that names each release dated ahead and not
// counted (Ahead), for the caller to show beside a merge it lets through: "release
// v0.16.0 is reserved by quinn with a date more than 5 minutes ahead of this
// clock, and this checkout cannot keep when it first saw it (...), so it is
// not counted as holding this merge". "" when there is none.
func (m MergeHold) Notice() string {
	if len(m.Ahead) == 0 {
		return ""
	}
	lines := make([]string, 0, len(m.Ahead))
	for _, h := range m.Ahead {
		lines = append(lines, h.notCounted()+" this merge")
	}
	return strings.Join(lines, "; ")
}

// notCounted names a release dated ahead whose first sighting this copy
// cannot keep, up to what it is not counted as holding: "release v0.16.0 is
// reserved by quinn with a date more than 5 minutes ahead of this clock, and
// this checkout cannot keep when it first saw it (...), so it is not counted
// as holding". The caller names what.
func (h Hold) notCounted() string {
	ahead := fmt.Sprintf("dated more than %d minutes ahead of this clock", lease.Skew/time.Minute)
	var what string
	switch {
	case h.Unreadable != "" && h.Undated:
		what = fmt.Sprintf("release %s is held by an unreadable reservation (%s) whose date cannot be read", h.Release, h.Unreadable)
	case h.Unreadable != "":
		what = fmt.Sprintf("release %s is held by an unreadable reservation (%s) %s", h.Release, h.Unreadable, ahead)
	case h.Mine:
		what = fmt.Sprintf("release %s is reserved by %s with a date more than %d minutes ahead of this clock",
			h.Release, h.yourCopy(), lease.Skew/time.Minute)
	default:
		what = fmt.Sprintf("release %s is reserved by %s with a date more than %d minutes ahead of this clock",
			h.Release, claimedName(h.Holder, h.claimed), lease.Skew/time.Minute)
	}
	return what + ", and this checkout cannot keep when it first saw it (" + tierRelDir +
		"/ is missing or cannot be written), so it is not counted as holding"
}

// MergeHolds is the merge hold as this checkout last fetched the
// reservations (JudgedHolds without this copy's own): for a caller whose own
// act has just fetched them, as the land fence's renewal does. It fetches
// nothing and pushes nothing. A release that needs a first sighting and has
// none kept is returned in Ahead, not Holds.
func MergeHolds(root string, now time.Time, o Options) (MergeHold, error) {
	holds, err := JudgedHolds(root, now, o)
	if err != nil {
		return MergeHold{}, err
	}
	return mergeHoldOf(holds), nil
}

// mergeHoldOf is the merge hold the judged holds make, the one rule
// MergeHolds and MergeHoldsContext count by: this copy's own release holds
// nothing, one dated ahead with no first sighting kept is in Ahead, and every
// other holds.
func mergeHoldOf(holds []Hold) MergeHold {
	var m MergeHold
	for _, h := range holds {
		switch {
		case h.Own:
		case h.Unsighted:
			m.Ahead = append(m.Ahead, h)
		default:
			m.Holds = append(m.Holds, h)
		}
	}
	return m
}

// ReleaseTracking is the pattern every release reservation's tracking ref
// matches as last fetched (`git for-each-ref` takes it), for a reader that
// counts them before it judges the hold, and LegacyReleaseTracking the
// pattern of those an older release wrote under the old name (folder.go),
// which such a reader passes beside it.
const (
	ReleaseTracking       = TrackingPrefix + releasePrefix + "*"
	LegacyReleaseTracking = LegacyTrackingPrefix + releasePrefix + "*"
)

// MergeHoldsContext is MergeHolds read-only and bound to ctx, for a reader on
// a deadline that must write nothing (the stop check): the same view of the
// release reservations as last fetched, judged by the same rule
// (mergeHoldOf), with every git it starts run under ctx and none started once
// ctx has ended. It keeps no first sighting, so a release dated more than
// lease.Skew ahead (or undated) whose first sighting this copy has not kept
// is in Ahead, not Holds: it holds nothing here until an act that keeps
// sightings (a fetch, `abcd peers`, land) has kept one. Nor does it read the
// generated files, whose read keeps an answer in the local tier and judges no
// hold, nor look through the worktrees for the copy cutting a release of the
// person's own from another copy, which lists every worktree and reads each
// one's key: such a hold is named as another copy of theirs. It asks git once
// a call, not once a release, whether the kept first sightings may be read
// (viewGit.sightings), so the git it starts does not grow with the worktrees,
// nor with the holds beyond their tips: a tip the view's batch does not
// answer (out of shape, or past the object bound) is still read on its own,
// in up to three more, which a caller bounds by counting the release
// reservations first (the stop check's holdRefCap). Asked of the sightings'
// folder rather than of each sighting, that check is stricter than land's,
// so when it refuses (a file in the folder git tracks, or git could not say)
// MergeHoldsContext judges no hold and answers ErrSightingsUntrusted: a
// release counted from its own date in place of a sighting land counts from
// could look held while land finds it lapsed. Whenever ctx has ended by the
// time it returns, it answers ctx's error and no hold, never one read in
// part (ViewContext's rule). It fetches, pushes and writes nothing.
func MergeHoldsContext(ctx context.Context, root string, now time.Time, o Options) (MergeHold, error) {
	if err := ctx.Err(); err != nil {
		return MergeHold{}, fmt.Errorf("reading the release holds: %w", err)
	}
	sightings := &sightingsCheck{}
	holds, _, err := releaseHoldsAndLapsedIn(viewGit{ctx: ctx, sightings: sightings}, root, now, o, true)
	if cerr := ctx.Err(); cerr != nil {
		return MergeHold{}, fmt.Errorf("reading the release holds: %w", cerr)
	}
	if err != nil {
		return MergeHold{}, err
	}
	if serr := sightings.err; serr != nil {
		return MergeHold{}, fmt.Errorf("reading the release holds: %w: %w", ErrSightingsUntrusted, serr)
	}
	return mergeHoldOf(holds), nil
}

// ErrSightingsUntrusted is MergeHoldsContext's answer when the folder its
// checkout keeps the first sightings of reservations in could not be trusted:
// git tracks a file in it, or could not say whether it does. No hold is
// judged then, so a caller leaves what the hold would have stopped as it was.
var ErrSightingsUntrusted = errors.New("the kept first sightings of the release reservations could not be trusted (git tracks a file in their folder, or could not say)")

// JudgedHolds is every release being cut as this checkout last fetched the
// reservations (releaseHolds), judged by the merge hold's rule: it first
// keeps, in the local tier, this copy's first sighting of each release
// reservation that needs one, so every path that judges a merge counts a
// release dated ahead from the same sighting, and each hold's Own and
// Unsighted then say whether MergeHolds counts it. MergeHolds counts from
// it; `abcd peers` shows it, each hold by its Line. It fetches nothing and
// pushes nothing.
func JudgedHolds(root string, now time.Time, o Options) ([]Hold, error) {
	holds, _, err := judgedHoldsAndLapsed(root, now, o)
	return holds, err
}

// judgedHoldsAndLapsed is JudgedHolds, and every release cut lapsed at now,
// from the same read of the view (releaseHoldsAndLapsed): ReadStatus's one
// read of the release reservations, for the holds and for the prompt hook's
// notes, which name each lapsed cut so a session shown its hold knows it
// holds no more (iss-2610241107191205).
func judgedHoldsAndLapsed(root string, now time.Time, o Options) ([]Hold, []Lapsed, error) {
	now = now.UTC().Truncate(time.Second)
	keepFirstFetched(root, now, isRelease)
	return releaseHoldsAndLapsed(root, now, o)
}

// FetchMergeHold fetches the reservations and origin's release tags, then
// judges the merge hold (MergeHolds). A checkout with no remote named origin
// is held by nothing and answers no error. A fetch that fails answers its
// *FetchError, and any other failure its error: never an empty hold, so the
// caller arms nothing.
func FetchMergeHold(root string, now time.Time, o Options) (MergeHold, error) {
	if _, err := Fetch(root, o); errors.Is(err, ErrNoOrigin) {
		return MergeHold{}, nil
	} else if err != nil {
		return MergeHold{}, err
	}
	return MergeHolds(root, now, o)
}
