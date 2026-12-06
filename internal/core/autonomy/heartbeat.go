package autonomy

// heartbeat.go is the memory of `abcd implement heartbeat`
// (iss-2611220942554289): an autonomous run's half-hourly check, which a run
// used to compose by hand from a handful of shell commands each time. The
// verb renews the run's reservations, reads each tracked pull request and the
// free disk, and reports what changed since the last heartbeat. This file
// keeps the last heartbeat's facts in the checkout's local tier and tells
// what changed; the reading itself is the front door's, which holds the
// reservation, forge and load-gate packages.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// HeartbeatRel is where the last heartbeat's facts are kept, in the
// checkout's local tier.
const HeartbeatRel = ".abcd/.work.local/heartbeat.json"

// heartbeatSchema is the state file's schema_version.
const heartbeatSchema = 1

// maxHeartbeatBytes bounds the state file a heartbeat reads back and writes:
// its facts and its forge listing. It stays the bound an earlier abcd reads
// the file within, so a file this one writes reads whole there too; the
// listing's worst case keeps to maxListingBytes of it.
const maxHeartbeatBytes = 64 << 10

// The kinds of fact a heartbeat reports.
const (
	BeatReservation = "reservation"
	BeatPullRequest = "pull_request"
	BeatDisk        = "disk"
	// BeatForge is a read the heartbeat could not make at all (the
	// reservations' fetch, the listing of the account's pull requests).
	BeatForge = "forge"
)

// BeatItem is one fact a heartbeat read: its kind, its key within the kind
// (a record id, "#N", the disk), the state it is compared on, and the line a
// person reads. Terminal marks a pull request merged or closed, which the
// next heartbeat no longer reads unless asked.
type BeatItem struct {
	Kind     string `json:"kind"`
	Key      string `json:"key"`
	State    string `json:"state"`
	Line     string `json:"line"`
	Terminal bool   `json:"terminal,omitempty"`
}

// BeatChange is a fact that changed since the last heartbeat: new, in
// another state (Was names the state it was in), or gone (a reservation no
// longer held, or a read that now succeeds).
type BeatChange struct {
	BeatItem
	Was  string `json:"was,omitempty"`
	Gone bool   `json:"gone,omitempty"`
}

// beatFile is the state file's content. Forge is the forge listing, under a
// key of its own outside the items (D38), absent from a file an earlier abcd
// wrote, which reads as not recorded yet.
type beatFile struct {
	SchemaVersion int           `json:"schema_version"`
	At            time.Time     `json:"at"`
	Items         []BeatItem    `json:"items"`
	Forge         *ForgeListing `json:"forge_listing,omitempty"`
}

// ErrHeartbeatNoTier is a checkout without its local tier, where the heartbeat
// keeps its facts.
var ErrHeartbeatNoTier = errors.New("this checkout has no .abcd/.work.local/, so the heartbeat keeps nothing between runs; run abcd ahoy to set it up")

// ReadHeartbeat is the last heartbeat's facts and when it ran, kept in the
// checkout at root; none and the zero time when no heartbeat has run here. A
// file that cannot be read or does not parse is an error, and the caller
// judges every fact new.
func ReadHeartbeat(root string) ([]BeatItem, time.Time, error) {
	f, _, err := readBeatFile(root)
	return f.Items, f.At, err
}

// ReadHeartbeatListing is the forge listing the last heartbeat kept in the
// checkout at root, read only: recorded is false, with no error, where no
// heartbeat has run or the file predates the listing. Every value is made
// safe again as it is read (cleanListing), so a file edited by hand reads
// with its titles cut and sanitised and its states within their sets. The
// titles are anyone's words: a caller draws them as text and never prints
// them into a session (D38).
func ReadHeartbeatListing(root string) (listing ForgeListing, recorded bool, err error) {
	f, ok, err := readBeatFile(root)
	if err != nil || !ok || f.Forge == nil {
		return ForgeListing{}, false, err
	}
	return cleanListing(*f.Forge), true, nil
}

// encodeBeatFile is f as the file holds it: indented JSON, with <, > and &
// kept as they are rather than escaped to six bytes each, so the listing's
// worst case is the bytes its runes take.
func encodeBeatFile(f beatFile) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(f); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// readBeatFile reads the heartbeat's file in the checkout at root; ok is
// false, with no error, when there is none.
func readBeatFile(root string) (beatFile, bool, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return beatFile{}, false, err
	}
	defer r.Close()
	data, err := localtier.ReadInRoot(r, HeartbeatRel, maxHeartbeatBytes)
	if errors.Is(err, os.ErrNotExist) {
		return beatFile{}, false, nil
	}
	if err != nil {
		return beatFile{}, false, err
	}
	var f beatFile
	if json.Unmarshal(data, &f) != nil || f.SchemaVersion != heartbeatSchema {
		return beatFile{}, false, fmt.Errorf("%s does not parse as a heartbeat's facts", HeartbeatRel)
	}
	return f, true, nil
}

// WriteHeartbeat keeps items as the heartbeat's facts at at, with listing as
// its forge listing (nil keeps none), atomically, in the checkout at root's
// local tier, which it never creates, and reports the listing it kept (nil
// for none): listing made safe (cleanListing), or, where it would carry the
// file past its bound, a listing not answered, so the facts are always kept.
// A caller counts what was kept, never what it passed.
func WriteHeartbeat(root string, at time.Time, items []BeatItem, listing *ForgeListing) (*ForgeListing, error) {
	f := beatFile{SchemaVersion: heartbeatSchema, At: at.UTC(), Items: items}
	if listing != nil {
		l := cleanListing(*listing)
		f.Forge = &l
	}
	fi, err := os.Lstat(filepath.Join(root, ".abcd", ".work.local"))
	if err != nil || !fi.IsDir() {
		return f.Forge, ErrHeartbeatNoTier
	}
	data, err := encodeBeatFile(f)
	if err != nil {
		return f.Forge, err
	}
	if len(data) > maxHeartbeatBytes && f.Forge != nil {
		f.Forge = &ForgeListing{Unread: listingTooLarge, MergeQueue: []QueueEntry{}, PullRequests: []OpenPullRequest{}}
		if data, err = encodeBeatFile(f); err != nil {
			return f.Forge, err
		}
	}
	if len(data) > maxHeartbeatBytes {
		return f.Forge, fmt.Errorf("the heartbeat's facts would pass %d bytes", maxHeartbeatBytes)
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return f.Forge, err
	}
	defer r.Close()
	return f.Forge, fsutil.WriteFileAtomicInRoot(r, HeartbeatRel, data, 0o600)
}

// HeartbeatChanges is every fact of now that is new or in another state than
// in prev, then every fact of prev gone from now: a reservation, a disk
// reading or a failed read no longer there, and a pull request not yet
// terminal that is no longer read. A terminal pull request left out of now is
// no change: the heartbeat stops reading it once it has reported it. Facts
// come in now's order, then prev's.
func HeartbeatChanges(prev, now []BeatItem) []BeatChange {
	was := map[string]BeatItem{}
	for _, it := range prev {
		was[it.Kind+"\x00"+it.Key] = it
	}
	seen := map[string]bool{}
	var out []BeatChange
	for _, it := range now {
		k := it.Kind + "\x00" + it.Key
		seen[k] = true
		p, ok := was[k]
		switch {
		case !ok:
			out = append(out, BeatChange{BeatItem: it})
		case p.State != it.State:
			out = append(out, BeatChange{BeatItem: it, Was: p.State})
		}
	}
	for _, it := range prev {
		if seen[it.Kind+"\x00"+it.Key] || it.Kind == BeatPullRequest && it.Terminal {
			continue
		}
		g := BeatChange{BeatItem: it, Gone: true}
		g.Line = goneLine(it)
		out = append(out, g)
	}
	return out
}

// goneLine is the line a fact gone since the last heartbeat prints.
func goneLine(it BeatItem) string {
	switch it.Kind {
	case BeatReservation:
		return it.Key + ": no longer held by you from this checkout"
	case BeatPullRequest:
		return it.Key + ": no longer tracked"
	case BeatForge:
		return it.Key + ": read again"
	}
	return it.Key + ": no longer reported"
}

// TrackedPRs is each pull request number prev read that is not yet terminal,
// ascending: the next heartbeat reads them again, so a pull request that
// merged or closed is reported once even after it leaves the account's open
// listing.
func TrackedPRs(prev []BeatItem) []int {
	var out []int
	for _, it := range prev {
		if it.Kind != BeatPullRequest || it.Terminal {
			continue
		}
		if n, err := strconv.Atoi(strings.TrimPrefix(it.Key, "#")); err == nil && n > 0 && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return out
}

// ForgeTitleRunes is the fixed length, in runes, a pull request's title is
// cut to before the heartbeat keeps it (D38); a cut title ends in an
// ellipsis.
const ForgeTitleRunes = 64

// MaxListedPullRequests and MaxListedQueueEntries bound the lists of the
// forge listing the heartbeat keeps; a listing cut to them is partial. With
// the title's and the branch's cuts they hold the listing's worst case within
// maxListingBytes.
const (
	MaxListedPullRequests = 40
	MaxListedQueueEntries = 20
)

// maxListingBytes is the forge listing's share of maxHeartbeatBytes in the
// worst case, leaving the rest to the facts.
const maxListingBytes = 32 << 10

// maxListedBranch is the longest head branch the listing keeps; a longer one
// is dropped, never cut, since a cut branch names another.
const maxListedBranch = 64

// maxListingReason bounds the reason a listing was not answered, as read
// back.
const maxListingReason = 120

// listingTooLarge is the reason kept for a listing that would carry the
// heartbeat's file past its bound.
const listingTooLarge = "the forge's listing was too large to keep"

// listingBranchRe is the shape of a head branch the listing keeps: git's
// refname characters, starting with neither a dot, a slash nor a dash.
var listingBranchRe = regexp.MustCompile(`^[A-Za-z0-9_+][A-Za-z0-9._/+-]*$`)

// listedBranch is branch when it is a plain branch name the listing keeps:
// of listingBranchRe's shape, within maxListedBranch, with no "..", no "//",
// no component starting with a dot and no trailing slash or dot; else "".
func listedBranch(branch string) string {
	if len(branch) > maxListedBranch || !listingBranchRe.MatchString(branch) ||
		strings.Contains(branch, "..") || strings.Contains(branch, "//") || strings.Contains(branch, "/.") ||
		strings.HasSuffix(branch, "/") || strings.HasSuffix(branch, ".") {
		return ""
	}
	return branch
}

// ForgeListing is the merge queue and the open pull requests as the forge
// listed them at a heartbeat (spc-2610040741034208 step 5): the source of the
// dashboard's This branch, Pull requests and merge queue panels. It is kept
// under a key of its own in the heartbeat's file, outside its items and its
// changes, and the verb prints only its counts (D38): each title is anyone's
// words, cut to ForgeTitleRunes and sanitised before it is kept. Answered is
// false, with Unread a fixed reason and both lists empty, when the forge did
// not answer; Partial marks a listing that showed fewer than were open.
type ForgeListing struct {
	Answered     bool              `json:"answered"`
	AnsweredAt   time.Time         `json:"answered_at,omitzero"`
	Unread       string            `json:"unread,omitempty"`
	Partial      bool              `json:"partial,omitempty"`
	MergeQueue   []QueueEntry      `json:"merge_queue"`
	PullRequests []OpenPullRequest `json:"pull_requests"`
}

// QueueEntry is one entry of the merge queue, in the queue's order: its pull
// request's number and title, its position, the entry's state (queued,
// awaiting_checks, mergeable, unmergeable, locked or unknown), the state of
// the checks on the entry's own commit (landing's Checks words), and whether
// the pull request is the person's.
type QueueEntry struct {
	Number   int    `json:"number"`
	Position int    `json:"position"`
	State    string `json:"state"`
	Checks   string `json:"checks"`
	Title    string `json:"title"`
	Mine     bool   `json:"mine,omitempty"`
}

// OpenPullRequest is one open pull request: its number and title, its head
// branch when it comes from this repository, its checks' state, and whether
// it is a draft, the person's, from a fork, or in the merge queue.
type OpenPullRequest struct {
	Number  int    `json:"number"`
	Title   string `json:"title"`
	Branch  string `json:"branch,omitempty"`
	Checks  string `json:"checks"`
	Draft   bool   `json:"draft,omitempty"`
	Mine    bool   `json:"mine,omitempty"`
	Fork    bool   `json:"fork,omitempty"`
	InQueue bool   `json:"in_queue,omitempty"`
}

// ForgeCounts is all of a forge listing the verb prints (D38): whether the
// forge answered and when, and how many entries, open pull requests, drafts
// and the person's own it listed. No title or branch is among them.
type ForgeCounts struct {
	Answered     bool   `json:"answered"`
	AnsweredAt   string `json:"answered_at,omitempty"`
	Partial      bool   `json:"partial,omitempty"`
	MergeQueue   int    `json:"merge_queue"`
	PullRequests int    `json:"pull_requests"`
	Drafts       int    `json:"drafts"`
	Yours        int    `json:"yours"`
}

// Counts is the listing's counts.
func (l ForgeListing) Counts() ForgeCounts {
	c := ForgeCounts{Answered: l.Answered, Partial: l.Partial, MergeQueue: len(l.MergeQueue), PullRequests: len(l.PullRequests)}
	if !l.AnsweredAt.IsZero() {
		c.AnsweredAt = l.AnsweredAt.UTC().Format(time.RFC3339)
	}
	for _, p := range l.PullRequests {
		if p.Draft {
			c.Drafts++
		}
		if p.Mine {
			c.Yours++
		}
	}
	return c
}

// forgeTitle is a title made safe to keep: sanitised as one line, its
// whitespace runs collapsed, and cut to ForgeTitleRunes.
func forgeTitle(s string) string {
	s = strings.Map(func(r rune) rune {
		if isVariationSelector(r) {
			return '?'
		}
		return r
	}, termsafe.SanitizeLine(s))
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > ForgeTitleRunes {
		s = strings.TrimSpace(string(r[:ForgeTitleRunes])) + "…"
	}
	return s
}

// isVariationSelector reports the variation selectors (U+FE00 to U+FE0F and
// U+E0100 to U+E01EF), which render as nothing beside the rune they follow:
// a kept title holds only what it shows.
func isVariationSelector(r rune) bool {
	return r >= 0xfe00 && r <= 0xfe0f || r >= 0xe0100 && r <= 0xe01ef
}

// oneOf is v when it is among allowed, else "unknown".
func oneOf(v string, allowed ...string) string {
	if slices.Contains(allowed, v) {
		return v
	}
	return "unknown"
}

// The words a checks' state and an entry's state are kept as.
var (
	checksWords = []string{"passing", "pending", "failing", "none", "unknown"}
	queueWords  = []string{"queued", "awaiting_checks", "mergeable", "unmergeable", "locked", "unknown"}
)

// cleanListing is l with every value made safe to keep and to read back:
// titles cut and sanitised, states within their sets, branches that are plain
// branch names, entries with no number dropped, each list cut to its bound
// (which makes it partial) and never null, the reason bounded, and a listing
// not answered holding no entries and no time.
func cleanListing(l ForgeListing) ForgeListing {
	out := ForgeListing{Answered: l.Answered, Partial: l.Partial, MergeQueue: []QueueEntry{}, PullRequests: []OpenPullRequest{}}
	if !l.Answered {
		out.Partial = false
		out.Unread = termsafe.CleanProseLine(l.Unread, maxListingReason)
		if out.Unread == "" {
			out.Unread = "the forge did not answer"
		}
		return out
	}
	if !l.AnsweredAt.IsZero() {
		out.AnsweredAt = l.AnsweredAt.UTC()
	}
	for _, e := range l.MergeQueue {
		if e.Number <= 0 {
			continue
		}
		if len(out.MergeQueue) == MaxListedQueueEntries {
			out.Partial = true
			break
		}
		out.MergeQueue = append(out.MergeQueue, QueueEntry{Number: e.Number, Position: max(e.Position, 0),
			State: oneOf(e.State, queueWords...), Checks: oneOf(e.Checks, checksWords...), Title: forgeTitle(e.Title), Mine: e.Mine})
	}
	for _, p := range l.PullRequests {
		if p.Number <= 0 {
			continue
		}
		if len(out.PullRequests) == MaxListedPullRequests {
			out.Partial = true
			break
		}
		branch := listedBranch(p.Branch)
		if p.Fork {
			branch = ""
		}
		out.PullRequests = append(out.PullRequests, OpenPullRequest{Number: p.Number, Title: forgeTitle(p.Title), Branch: branch,
			Checks: oneOf(p.Checks, checksWords...), Draft: p.Draft, Mine: p.Mine, Fork: p.Fork, InQueue: p.InQueue})
	}
	return out
}
