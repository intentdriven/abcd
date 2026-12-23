package copies

import (
	"slices"
	"strconv"
	"time"
)

// Held is a release `abcd update` found out but not offered: the plugin
// catalogue did not name it yet when it was read (iss-2612230109231012). The
// front door reads it from this account's record and hands it to NoticeOf; the
// zero Held is no record.
type Held struct {
	// Release is the release held.
	Release string `json:"release"`
	// Names is the release the catalogue named instead, "" when it named none.
	Names string `json:"catalogue_names,omitempty"`
	// ReadAt is when the catalogue was read.
	ReadAt time.Time `json:"read_at"`
}

// HeldFor is how long a reading of the catalogue speaks for it: an older one
// changes no notice, so nobody is left waiting on it.
const HeldFor = 24 * time.Hour

// readAgo says how long ago a reading made d ago was, d under HeldFor: in
// whole minutes under an hour, in whole hours after.
func readAgo(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "read just now"
	case d < time.Hour:
		return "read " + strconv.Itoa(int(d/time.Minute)) + " min ago"
	}
	return "read " + strconv.Itoa(int(d/time.Hour)) + " h ago"
}

// holds reports whether h says anything at now of copies whose newest release
// installed is newest: it names that release or a later one, and its reading
// is under HeldFor old and not from the future.
func (h Held) holds(newest string, now time.Time) bool {
	age := now.Sub(h.ReadAt)
	return releaseShape.MatchString(h.Release) && !older(h.Release, newest) && age >= 0 && age < HeldFor
}

// waits reports whether c, a copy behind a held release, is one abcd update
// levels and so one the hold keeps where it is: the binary on the command
// path, whose swap abcd update holds, and a plugin copy from abcd's own
// marketplace, whose host update it holds. A plugin loaded from its folder, a
// copy from another marketplace and a binary off the command path are not.
func (c Copy) waits() bool {
	return c.Kind == KindPathBinary || (c.Kind.Plugin() && c.PluginID == MarketplaceID)
}

// catalogueNamed reports whether inv shows that abcd's plugin catalogue has
// named release: a plugin copy from abcd's marketplace stands at it, and the
// host installs only what that catalogue names. A record that says the release
// is held is then out of date.
func (inv Inventory) catalogueNamed(release string) bool {
	return slices.ContainsFunc(inv.Copies, func(c Copy) bool {
		return c.Kind.Plugin() && c.PluginID == MarketplaceID && c.Version == release
	})
}

// WithoutHeldSteps is inv, as WithSteps set it, while a release is held: a copy
// that waits for it is given no step, since neither abcd update nor the host's
// own update levels it until the catalogue names the release.
func WithoutHeldSteps(inv Inventory) Inventory {
	out := inv
	out.Copies = append([]Copy(nil), inv.Copies...)
	for i := range out.Copies {
		if out.Copies[i].waits() {
			out.Copies[i].Step = ""
		}
	}
	return out
}
