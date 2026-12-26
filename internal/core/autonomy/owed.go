package autonomy

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// OwedKind is one of the four kinds of owed work, the reservation kind split
// in two (a renewal due, and work no pull request carries) and the pull
// request kind split in two (failing, behind).
type OwedKind string

const (
	// OwedRenewal is a live reservation under this copy's key whose renewal
	// is due. It is never capped.
	OwedRenewal OwedKind = "renewal"
	// OwedFailing is an open pull request of the session's own failing its
	// checks.
	OwedFailing OwedKind = "failing"
	// OwedBehind is an open pull request of the session's own behind its base
	// (or conflicting).
	OwedBehind OwedKind = "behind"
	// OwedStacked is an own branch stacked on a change still open, while the
	// clearing rule owes it.
	OwedStacked OwedKind = "stacked"
	// OwedUnpushed is an own branch with commits not pushed.
	OwedUnpushed OwedKind = "unpushed"
	// OwedUncarried is a live reservation under this copy's key whose work no
	// open pull request carries yet.
	OwedUncarried OwedKind = "uncarried"
)

// owedKinds returns the kinds in the order the next item is chosen.
func owedKinds() []OwedKind {
	return []OwedKind{OwedRenewal, OwedFailing, OwedBehind, OwedStacked, OwedUnpushed, OwedUncarried}
}

func kindRank(k OwedKind) int {
	for i, o := range owedKinds() {
		if o == k {
			return i
		}
	}
	return len(owedKinds())
}

// OwedItem is one owed item.
type OwedItem struct {
	Kind OwedKind `json:"kind"`
	// Capped marks an item the session can act on itself, which a qualifying
	// wake releases at most twice in a row (dcn-2610181035361997) unless live
	// work stands for it (Live).
	Capped bool `json:"capped"`
	// Branch is the branch the item is about, when it is about one.
	Branch string `json:"branch,omitempty"`
	// Record is the reservation's record id, when the item is about one.
	Record string `json:"record,omitempty"`
	// PR is the pull request's number, when the item has one.
	PR int `json:"pr,omitempty"`
	// Head is the branch's head commit, when known.
	Head string `json:"head,omitempty"`
	// Reason says, in plain words, why the item is owed and what to do. It is
	// not part of the item's identity.
	Reason string `json:"reason,omitempty"`
	// Live is the live work standing for the item, when the reading found
	// some (livework.go): the preflight's whole test run of this account,
	// its marker written at the item's head, in the worktree its branch is
	// checked out in, or, for an item that rides another branch's run, at a
	// commit that holds the item's head, while no receipt names the head. Nor
	// is it part of the item's identity, so the fingerprints do not change as
	// the run ages or ends.
	Live *LiveWork `json:"live,omitempty"`
	// PreflightOnly marks a stacked branch whose one need is its preflight,
	// so that it may ride another branch's running preflight (livework.go).
	// Nor is it part of the item's identity.
	PreflightOnly bool `json:"-"`
	// Unclaimed marks a branch's item that is owed only if this session made
	// the branch (iss-2611211734561033): no record names the session that
	// did, it is not checked out in a store worktree, and another live
	// session works in this copy. The stop then says so, tells the session
	// that made it how to push it or queue the push, and says a branch this
	// session did not make is a peer's, to be left untouched. Nor is it part
	// of the item's identity.
	Unclaimed bool `json:"unclaimed,omitempty"`
	// SessionMade marks a branch's item whose branch the created-branch list
	// names this session as the maker of. Only the stop's words read it: such
	// a branch is this session's own though the live sessions were not read.
	SessionMade bool `json:"-"`
	// ReplacedConflictPR is the number of the pull request whose conflict
	// the forge reported and this unpushed item replaced, because the local
	// head already merged the default branch as last fetched (mergedLocally);
	// the hand-back's line says so. Nor is it part of the item's identity.
	ReplacedConflictPR int `json:"replaced_conflict_pr,omitempty"`
}

// LiveWork is what is running for an owed item, in plain words, and since
// when.
type LiveWork struct {
	What  string    `json:"what"`
	Since time.Time `json:"since"`
	// Carrier is the branch whose running preflight the item rides, "" for
	// any other live work. markRiding alone sets it.
	Carrier string `json:"carrier,omitempty"`
	// waitsFor is what the item waits for in a few words, for the stop's list
	// of what else is owed, where Carrier does not name it.
	waitsFor string
}

func (i OwedItem) key() string {
	return strings.Join([]string{string(i.Kind), i.Branch, i.Record, strconv.Itoa(i.PR), i.Head}, "\x00")
}

// Owed is the owed set a stop check judges.
type Owed struct {
	Items []OwedItem `json:"items"`
	// Notes say what was not read and how the set was judged instead, such
	// as pull requests not read when the forge listing failed.
	Notes []string `json:"notes,omitempty"`
	// Unread are those of Notes that say a source of owed work was not read,
	// so that more may be owed than Items counts.
	Unread []string `json:"unread,omitempty"`
	// NotOwed are those of Notes that name work which was read and judged not
	// this session's. The texts that name what was not read give them too, as
	// they are.
	NotOwed []string `json:"not_owed,omitempty"`
	// NextRenewal is the earliest renewal due among the live reservations
	// under this copy's key, due or not yet; zero when there is none. The
	// stop verdict's deadline is it less lease.Skew, when that is sooner than
	// the ceiling (dcn-2610181003455731).
	NextRenewal time.Time `json:"next_renewal,omitzero"`
	// WakeBy is the latest a wake may fire for this copy's live
	// reservations: the earliest of each one's renewal while it is not yet
	// due, and its lapse once it is. A renewal already due is owed, and a
	// wake before the lease lapses releases it as the spec has it; zero when
	// there is no reservation, and wakeDeadline then reads NextRenewal.
	WakeBy time.Time `json:"wake_by,omitzero"`
	// HandedBack are the items a queued step handed back this check, taken
	// out of Items by the reader (dcn-2610181035355741). The verdict accepts
	// only an unpushed branch's item, with its head, under --hold-pushes,
	// and puts any other back among the owed items.
	HandedBack []OwedItem `json:"handed_back,omitempty"`
	// LiveUnread is a check with a session id whose read of the live
	// sessions failed, so a branch no record names this session as the maker
	// of (OwedItem.SessionMade) cannot be called its own to act on. Only the
	// stop's words, and which item they hand on, read it.
	LiveUnread bool `json:"-"`
	// mayRun is the riding branch a block past LiveWorkBound tells it may run a
	// preflight of its own, so the list of what waits leaves it out. Judge alone
	// sets it (pastRider).
	mayRun string
	// Incomplete is a reading the check's time budget cut short: Notes say
	// what was not read, and the verdict allows the stop, naming it, rather
	// than judge from part of the work.
	Incomplete bool `json:"incomplete,omitempty"`
	// Owned is the work the session owns as the reading found it, which the
	// checklist's behind check compares with the items' owner_refs
	// (spc-2610230805429429 step 4).
	Owned []OwnedRef `json:"owned,omitempty"`
	// Checklist is this copy's checklist as the reading read it to leave out
	// the branches it dropped (iss-2612162309243963), nil when it was not read,
	// so the behind check need not read it again.
	Checklist *checklist.Result `json:"-"`
	// Dropped is each own branch the checklist dropped, and so left out of
	// Items and Owned, that still holds commits not pushed
	// (iss-2612162309243963). The stop names every one of them once, in a
	// whole text it blocks with and on a stop it allows alike; a short repeat
	// does not.
	Dropped []DroppedBranch `json:"dropped,omitempty"`
}

// DroppedBranch is one branch the checklist dropped that still holds commits
// not pushed.
type DroppedBranch struct {
	Branch string `json:"branch"`
	// Commits is how many commits it holds not pushed: those not on its
	// upstream when Upstream is set, else those on no remote at all.
	Commits  int  `json:"commits"`
	Upstream bool `json:"upstream,omitempty"`
}

// OwnedRef is one piece of work the session owns, spelled as a checklist
// item's owner_refs names it: `branch:<name>` or a reservation's record id.
// Aliases are other spellings of the same work (a branch's open pull request,
// `pr:<n>`), any one of which an item may name instead. Changed is when the
// work last moved (a branch's head commit), zero when unknown.
type OwnedRef struct {
	Ref     string    `json:"ref"`
	Aliases []string  `json:"aliases,omitempty"`
	Changed time.Time `json:"changed,omitzero"`
}

// Empty reports whether nothing is owed.
func (o Owed) Empty() bool { return len(o.Items) == 0 }

// HasCapped reports whether any owed item is capped.
func (o Owed) HasCapped() bool {
	for _, i := range o.Items {
		if i.Capped {
			return true
		}
	}
	return false
}

// CappedAllLive reports whether some item is capped and every capped item
// has live work standing for it: the set is waiting on that work, not stuck.
func (o Owed) CappedAllLive() bool {
	capped := false
	for _, i := range o.Items {
		if i.Capped {
			if i.Live == nil {
				return false
			}
			capped = true
		}
	}
	return capped
}

// liveNamed is the capped item with live work a waiting reason names: the
// next item (Next), the one the reason hands on, when it is one, and
// otherwise the first such item. Called only when CappedAllLive holds.
func (o Owed) liveNamed() OwedItem {
	if n, ok := o.Next(); ok && n.Capped && n.Live != nil {
		return n
	}
	for _, i := range o.Items {
		if i.Capped && i.Live != nil {
			return i
		}
	}
	return OwedItem{Live: &LiveWork{}}
}

// Next is the first item by owedKinds' order, the items of one kind in the
// order they were given. An item with live work standing for it is already
// waiting, so an item without is preferred; when every item is live, the first
// by the same order is it. A line that names one item to work on takes the
// first by that order that can move (nextMovable).
func (o Owed) Next() (OwedItem, bool) {
	if len(o.Items) == 0 {
		return OwedItem{}, false
	}
	best := -1
	for i, it := range o.Items {
		if it.Live != nil {
			continue
		}
		if best < 0 || kindRank(it.Kind) < kindRank(o.Items[best].Kind) {
			best = i
		}
	}
	if best >= 0 {
		return o.Items[best], true
	}
	best = 0
	for i := 1; i < len(o.Items); i++ {
		if kindRank(o.Items[i].Kind) < kindRank(o.Items[best].Kind) {
			best = i
		}
	}
	return o.Items[best], true
}

// Fingerprint identifies the owed set by its items' kind, branch, record,
// pull request and head, whatever their order and reasons.
func (o Owed) Fingerprint() string { return fingerprint(o.Items, false) }

// CappedFingerprint is Fingerprint over the capped items alone, so a renewal
// falling due or done does not change it.
func (o Owed) CappedFingerprint() string { return fingerprint(o.Items, true) }

func fingerprint(items []OwedItem, cappedOnly bool) string {
	keys := make([]string, 0, len(items))
	for _, i := range items {
		if cappedOnly && !i.Capped {
			continue
		}
		keys = append(keys, i.key())
	}
	sort.Strings(keys)
	sum := sha256.Sum256([]byte(strings.Join(keys, "\n")))
	return hex.EncodeToString(sum[:16])
}
