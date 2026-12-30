package claim

import "time"

// The load gate's read of the release hold (iss-2612170911526854): a full run
// shares the computer with a cut's own runs, so the gate asks which releases
// are being cut and whether the account waiting is the one cutting.

// GateRelease is one release being cut, as the load gate reads it.
type GateRelease struct {
	// Release is the tag being cut, vX.Y.Z; Holder names who reserved it, as a
	// line names them, "" when the reservation is unreadable.
	Release string
	Holder  string
	// Until is when the reservation ends unless it is renewed or released.
	Until time.Time
	// Own is true when the reservation is this account's own: it names the
	// holder id this home keeps, whichever copy claimed it, or this login on a
	// hold made before the id. An id the home only declares as the person's is
	// another account's here, since that account's runs share the computer
	// with these.
	Own bool
}

// ReleasesAtGate is every release being cut as this checkout last fetched the
// reservations, by MergeHolds' rules: a lapsed, released or tagged release is
// not one, and one dated ahead whose first sighting cannot be kept is left
// out, as it is not counted against a merge. It fetches nothing and pushes
// nothing, and lists no worktree, since a waiter asks at every look; as the
// merge hold does, it keeps first sightings in the local tier.
func ReleasesAtGate(root string, now time.Time, o Options) ([]GateRelease, error) {
	now = now.UTC().Truncate(time.Second)
	keepFirstFetched(root, now, isRelease)
	holds, _, err := releaseHoldsAndLapsedIn(viewGit{}, root, now, o, true)
	if err != nil || len(holds) == 0 {
		return nil, err
	}
	reader := readerSelf(root, o)
	var out []GateRelease
	for _, h := range holds {
		if h.Unsighted {
			continue
		}
		g := GateRelease{Release: h.Release, Until: h.EffectiveExpiry}
		if h.Unreadable == "" {
			g.Holder, g.Own = h.holderName(), reader.isOwn(h.Holder)
		}
		out = append(out, g)
	}
	return out, nil
}
