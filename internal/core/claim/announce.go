package claim

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/assistedby"
	"github.com/intentdriven/abcd/internal/core/peers"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// An announcement (itd-2609151838312703, adr-2610150729333337) is a session's
// short fixed-form notice to every other participant: a kind from a fixed
// list, the record or pull request it concerns, and an expiry, with no free
// text. It is one empty-tree commit on the sender's own status branch,
// refs/heads/abcd/status/<holder id> on origin (holderid.go; a branch made
// before the holder id is named by the sender's username in lower case, and
// is still read, never written), pushed with one plain push, so it reuses
// the reservation's writer, fetch, push and reader rather than copying them
// (one-canonical-primitive).

const (
	// StatusRefPrefix is where the status branches sit on the remote, one per
	// person, and StatusTrackingPrefix where this checkout keeps what it last
	// fetched of them.
	// Both sit in abcd's folder of branches (folder.go), which also names the
	// old prefix a release before the folder wrote and this one still reads.
	StatusRefPrefix      = FolderRefPrefix + "status/"
	StatusTrackingPrefix = "refs/remotes/" + Remote + "/" + Folder + "/status/"

	// DefaultAnnouncementLife is how long an announcement stands when no
	// expiry is asked for, and MinAnnouncementLife and MaxAnnouncementLife the
	// bounds an expiry is held to (C3).
	DefaultAnnouncementLife = 30 * time.Minute
	MinAnnouncementLife     = time.Minute
	MaxAnnouncementLife     = 24 * time.Hour

	// maxAnnounceRetries is how many times a push that lost a race is rebuilt
	// on the tip that won and pushed again (C2).
	maxAnnounceRetries = 3
)

// The kinds an announcement may carry, in the order a refusal lists them.
var AnnouncementKinds = []string{"merging", "merged", "asking", "answered", "handed-over"}

// The trailer keys an announcement carries besides the copy, the expiry and
// the attribution, which it spells as a reservation does.
const (
	keyAnnouncement = "Abcd-Announcement"
	keyItem         = "Abcd-Item"
	keySender       = "Abcd-Sender"
	keySentAt       = "Abcd-Sent-At"
)

// announcementFamily is the announcement's: a kind and an item, sent by one
// person from one working copy for a while, validated by
// validateAnnouncement.
var announcementFamily = &family{
	name:    "announcement",
	keys:    []string{keyAnnouncement, keyItem, keySender, keyCopy, keySentAt, keyExpiresAt, keyAssistedBy},
	shorten: "an announcement carries no free text, so this is a defect in abcd",
}

// statusBranches is the status branches' namespace. It is never fetched by a
// glob: two names that differ only in case (abcd/status/octo and
// abcd/status/Octo) break a globbed fetch on a case-insensitive filesystem.
// Nor is a branch named blind, since a fetch naming a branch origin does not
// hold yet (a person's first announcement) fails. Origin is listed first, and
// each branch it holds whose name is a holder id or a lower-case username is
// fetched by its own refspec (fetchStatus).
var statusBranches = namespace{remote: StatusRefPrefix, tracking: StatusTrackingPrefix, stateDir: tierRelDir + "/status", noun: "the status branches"}

// legacyStatusBranches is the status branches under their old names
// (folder.go), read as statusBranches is and never written. It shares the
// status state: an announcement is kept by its commit, so one read under
// both names is kept, and shown, once.
var legacyStatusBranches = namespace{remote: LegacyStatusRefPrefix, tracking: LegacyStatusTrackingPrefix, stateDir: statusBranches.stateDir, noun: statusBranches.noun}

// statusSpaces is the status namespace a tracking ref is under, the new
// name's for any other ref, and the branch's name after its prefix.
func statusSpaceOf(ref string) (namespace, string) {
	if name, ok := strings.CutPrefix(ref, LegacyStatusTrackingPrefix); ok {
		return legacyStatusBranches, name
	}
	return statusBranches, strings.TrimPrefix(ref, StatusTrackingPrefix)
}

// ownStatus is whether origin's listing named the sender's own status branch
// under the new name (cur) and under the old (old).
type ownStatus struct{ cur, old bool }

// fetchStatus is announce's read of the remote: it lists the status branches
// on origin (listStatusBranches, the listing `abcd status` makes), then
// fetches, in one command, each one whose name is a lower-case username, by
// its own refspec, up to the listing's cap, and the sender's own (branch)
// wherever it sorts, with origin's default branch when ref names it
// (fetchWith). Before the fetch it does what FetchStatus does with the
// listing: it keeps the tally of the names not read and deletes every copy of
// a status branch the fetch does not name (dropUnlisted), so the reader never
// finds a fetch newer than the tally it kept, nor reads a branch origin no
// longer holds as fetched now. listed reports whether origin holds the
// sender's own branch, so a copy of it this checkout kept from before is
// never taken for its tip.
func fetchStatus(root string, now time.Time, ref, branch string) (gap string, listed ownStatus, err error) {
	l, err := listStatusBranches(root, branch)
	if err != nil {
		noteFetchFailure(root, statusBranches, now, redacted(err).text)
		return "", ownStatus{}, &FetchError{Reason: redacted(err).text, cause: redacted(err).notRun, what: statusBranches.noun, outcome: noAnnouncement}
	}
	keepSkipped(root, l.skipped, l.past, now)
	statusBranches.dropUnlisted(root, l.names)
	legacyStatusBranches.dropUnlisted(root, l.legacy)
	ns, old := statusBranches, legacyStatusBranches
	ns.only, old.only = l.names, l.legacy
	if gap, err = fetchWith(root, now, noAnnouncement, ref, ns, old); err != nil {
		return "", ownStatus{}, err
	}
	return gap, ownStatus{cur: slices.Contains(l.names, branch), old: slices.Contains(l.legacy, branch)}, nil
}

// noAnnouncement ends a refusal met reading or writing the remote.
const noAnnouncement = "no announcement was sent"

// The reasons an announcement is unreadable, beside the reservation's
// reasonCopy and reasonTime, which it shares. Each is fixed text: nothing a
// writer chose is echoed into one.
const (
	reasonAnnouncementKind        = "its kind is not one of merging, merged, asking, answered, handed-over"
	reasonAnnouncementItem        = "it does not name one issue or intent id or pull-request number as its item"
	reasonAnnouncementSender      = "it does not name one holder id or GitHub username as its sender"
	reasonAnnouncementExpiry      = "its expiry is not after the time it was sent and within 24 hours of it"
	reasonOutsideTrailers         = "it carries text outside its trailers, or a trailer not written exactly"
	reasonAnnouncementAttribution = "its Assisted-by is not the abcd:<version> label abcd writes"
)

// prNumberRe is a pull request's number as an item names it, with or without
// its "#": a shell reads a word starting with "#" as a comment.
var prNumberRe = regexp.MustCompile(`^#?([1-9][0-9]{0,8})$`)

// EmbargoCheck asks the embargo store on this machine (`abcd embargo check`)
// whether an announcement may be made public: text is its whole message and
// records the record ids it names. held is true when the check refuses it;
// err when the check cannot run, which refuses it too. The front door wires
// it to internal/core/embargo, which this package cannot import (embargo
// writes its records through capture, which reaches this package).
type EmbargoCheck func(root, home, text string, records []string) (held bool, err error)

// AnnounceRequest is one announcement asked for.
type AnnounceRequest struct {
	// Kind is one of AnnouncementKinds.
	Kind string
	// Item is the record (iss-N or itd-N) or the pull request (#N, or N) it
	// concerns.
	Item string
	// For is how long it stands; zero means DefaultAnnouncementLife.
	For time.Duration
	// UnlessLive sends nothing when the sender's own status branch, as just
	// fetched, already holds an announcement of this kind and item, the
	// newest of that item there, that stands for at least
	// MinAnnouncementLife more: the result is that one, with Live set.
	// abcd's own pushes ask for it (AnnounceBeforePush), so a landing run
	// again does not announce the same item twice.
	UnlessLive bool
}

// AnnounceResult is an announcement that reached origin.
type AnnounceResult struct {
	Kind string
	// Item is in its canonical form: a record's canonical id, or "#N".
	Item string
	// Sender is the person's holder id (holderid.go), never their login, and
	// Branch their status branch, abcd/status/<Sender>.
	Sender    string
	Branch    string
	SentAt    time.Time
	ExpiresAt time.Time
	Commit    string
	// Attempts is how many pushes it took: 1, or more after a lost race; 0
	// when Live.
	Attempts int
	// Live is set when nothing was sent because an announcement of this kind
	// and item already stood on the sender's branch (UnlessLive): Commit,
	// SentAt and ExpiresAt are then that announcement's.
	Live bool
}

// NotPublicError is an announcement refused because the record it names is
// not on origin's default branch as just fetched (C4): an announcement names
// only a public record. It is an ErrRefused refusal, and nothing was pushed.
type NotPublicError struct {
	// Item is the record, in its canonical form.
	Item string
	msg  string
}

func (e *NotPublicError) Error() string        { return e.msg }
func (e *NotPublicError) Is(target error) bool { return target == ErrRefused }

// NotSentError is an announcement origin did not take: the race was lost on
// every retry, or the push was refused for another reason. Reason says why,
// home-redacted. It is an ErrRefused refusal.
type NotSentError struct {
	Reason string
}

func (e *NotSentError) Error() string        { return "not sent: " + e.Reason }
func (e *NotSentError) Is(target error) bool { return target == ErrRefused }

// AnnounceError is an announcement that failed for a reason abcd does not
// class as a refusal (a defect, or a failure no check names), so its message
// does not say what became of the push. Pushes is how many pushes were tried
// before it: 0 means nothing was pushed; more means each was refused, but a
// push git reports as refused can still have reached origin, so whether one
// did is not known. Branch is the status branch they went to. Announce returns
// every error that is not an ErrRefused refusal as one.
type AnnounceError struct {
	Err    error
	Pushes int
	Branch string
}

func (e *AnnounceError) Error() string { return e.Err.Error() }
func (e *AnnounceError) Unwrap() error { return e.Err }

// announceFailure is err as Announce returns it: unchanged when it is nil or
// an ErrRefused refusal, which says what became of the push itself, and
// otherwise an *AnnounceError counting the pushes tried before it.
func announceFailure(err error, pushes int, branch string) error {
	if err == nil || errors.Is(err, ErrRefused) {
		return err
	}
	return &AnnounceError{Err: err, Pushes: pushes, Branch: branch}
}

// announcement is one announcement commit's content.
type announcement struct {
	Kind       string
	Item       string
	Sender     string
	Copy       string
	SentAt     time.Time
	ExpiresAt  time.Time
	AssistedBy string
}

// messageFamily makes an announcement a commitMessage.
func (announcement) messageFamily() *family { return announcementFamily }

// subject is the subject line an announcement's kind and item give; the
// validator holds the message's lead to it.
func (a announcement) subject() string { return "abcd announcement: " + a.Kind + " " + a.Item }

// text is the commit message: the subject, a blank line, then one trailer per
// line and nothing else. Every value is written here, on standard input to
// commit-tree, and never becomes a git argument.
func (a announcement) text() string {
	var b strings.Builder
	b.WriteString(a.subject() + "\n\n")
	line := func(k, v string) { b.WriteString(k + ": " + v + "\n") }
	line(keyAnnouncement, a.Kind)
	line(keyItem, a.Item)
	line(keySender, a.Sender)
	line(keyCopy, a.Copy)
	line(keySentAt, stamp(a.SentAt))
	line(keyExpiresAt, stamp(a.ExpiresAt))
	if a.AssistedBy != "" {
		line(keyAssistedBy, a.AssistedBy)
	}
	return b.String()
}

// parseAnnouncement reads an announcement message: its trailers through the
// one collector, judged by the announcement's validator. It returns the reason
// the message is unreadable, "" when it reads.
func parseAnnouncement(text string) (announcement, string) {
	return validateAnnouncement(collectTrailers(text, announcementFamily.keys))
}

// validateAnnouncement is the announcement family's validator, and it admits
// nothing but its own trailers (C3): the final paragraph holds only its keys,
// each written exactly `Key: value` at the start of its line, in its
// canonical spelling; the message before it is exactly the subject the kind
// and item give; the kind is in the list, the item an issue or intent id or a
// pull-request number, the sender a holder id (or, on an announcement made
// before the id, a GitHub username) and the copy a key, each
// once; the times are RFC 3339 in UTC to the second, the expiry after the time
// sent and within 24 hours of it; and the attribution appears at most once,
// as the abcd:<version> label abcd writes.
func validateAnnouncement(t trailers) (announcement, string) {
	// The lead is the subject alone: one line, no paragraph after it.
	if len(t.other) > 0 || len(t.inexact) > 0 || len(t.vals[keyAssistedBy]) > 1 || t.lead == "" || strings.Contains(t.lead, "\n") {
		return announcement{}, reasonOutsideTrailers
	}
	var a announcement
	var ok bool
	if a.Kind, ok = t.one(keyAnnouncement); !ok || !slices.Contains(AnnouncementKinds, a.Kind) {
		return announcement{}, reasonAnnouncementKind
	}
	item, ok := t.one(keyItem)
	if !ok {
		return announcement{}, reasonAnnouncementItem
	}
	if canon, _, err := announcementItem(item); err != nil || canon != item {
		return announcement{}, reasonAnnouncementItem
	}
	a.Item = item
	if t.lead != a.subject() {
		return announcement{}, reasonOutsideTrailers
	}
	if a.Sender, ok = t.one(keySender); !ok || !validHolder(a.Sender) {
		return announcement{}, reasonAnnouncementSender
	}
	if a.Copy, ok = t.one(keyCopy); !ok || !validCopyKey(a.Copy) {
		return announcement{}, reasonCopy
	}
	for _, f := range []struct {
		key  string
		into *time.Time
	}{{keySentAt, &a.SentAt}, {keyExpiresAt, &a.ExpiresAt}} {
		v, ok := t.one(f.key)
		if !ok {
			return announcement{}, reasonTime
		}
		at, err := time.Parse(time.RFC3339, v)
		if err != nil || stamp(at) != v {
			return announcement{}, reasonTime
		}
		*f.into = at.UTC()
	}
	if life := a.ExpiresAt.Sub(a.SentAt); life <= 0 || life > MaxAnnouncementLife {
		return announcement{}, reasonAnnouncementExpiry
	}
	// abcd composes every announcement, so its attribution is abcd's own
	// label or absent; any other value is text the fixed form does not carry.
	if v, ok := t.one(keyAssistedBy); ok {
		if !assistedby.IsComposed(v) {
			return announcement{}, reasonAnnouncementAttribution
		}
		a.AssistedBy = v
	}
	return a, ""
}

// announcementItem is an item in its canonical form, and whether it is a
// record (iss-N or itd-N) rather than a pull request ("#N"), or the refusal.
func announcementItem(arg string) (canon string, record bool, err error) {
	if m := prNumberRe.FindStringSubmatch(arg); m != nil {
		return "#" + m[1], false, nil
	}
	if recordid.CitedIDRe.MatchString(arg) {
		if id := recordid.CanonCitedID(arg); id != "" && (id[:4] == "iss-" || id[:4] == "itd-") {
			return id, true, nil
		}
	}
	return "", false, refuse("item %s is not an issue or intent id (iss-N, itd-N) or a pull-request number (#N); %s", echo(arg), nothingPushed)
}

// preparedAnnouncement is a request checked and composed from the checkout,
// before the remote is asked anything.
type preparedAnnouncement struct {
	root   string
	home   string
	now    time.Time
	who    identity
	msg    announcement
	record bool
	branch string
}

// prepareAnnouncement checks a request in the order the refusals promise: the
// kind, the item and the expiry before any git runs (C3), then the working
// copy and the origin check, which refuse on the checkout's own facts, then
// the person's git identity and the sender, through the one holder resolver
// a reservation's prepare uses (resolveHolder, the forge token's user
// endpoint included), so a checkout refused locally never asks GitHub whose
// account the token is. When git's identity is not a person's (unset, or a
// machine's), the token's account authors the announcement, and the identity
// git had is shown nowhere. Last comes the composed message, read back
// through the validator and measured against the cap and the outbound policy.
func prepareAnnouncement(root string, req AnnounceRequest, o Options) (*preparedAnnouncement, error) {
	if !slices.Contains(AnnouncementKinds, req.Kind) {
		return nil, refuse("kind %s is not one of %s; %s", echo(req.Kind), strings.Join(AnnouncementKinds, ", "), nothingPushed)
	}
	item, record, err := announcementItem(req.Item)
	if err != nil {
		return nil, err
	}
	life := req.For
	if life == 0 {
		life = DefaultAnnouncementLife
	}
	if life < MinAnnouncementLife || life > MaxAnnouncementLife {
		return nil, refuse("expiry %s is outside %s to %s; %s", life, MinAnnouncementLife, MaxAnnouncementLife, nothingPushed)
	}
	// Every time an announcement carries is written to the second, so an
	// expiry inside the bounds is held to the whole second below it (the
	// minimum is a whole second, so it stays inside them).
	life = life.Truncate(time.Second)
	p := &preparedAnnouncement{root: root, home: o.home(), now: o.now(), record: record}
	key, err := copyKey(root)
	if err != nil {
		return nil, err
	}
	if err := originPresent(root, "announcements"); err != nil {
		return nil, err
	}
	if p.who, err = gitIdentity(root); err != nil {
		return nil, err
	}
	h, err := resolveHolder(root, p.who, o, true)
	if err != nil {
		return nil, err
	}
	// The sender is the holder id, never the login the resolver named: that
	// account authors the commit when git's identity is not a person's, and
	// its login reaches no trailer and no ref name.
	self, err := ownSelf(p.home, h.Login, true)
	if err != nil {
		return nil, err
	}
	sender := self.ID
	if !p.who.person() {
		// Git's identity is unset or a machine's: the token's account authors
		// the announcement, so that identity never reaches a commit.
		p.who = identity{Name: h.Login, Email: h.NoReply}
	}
	p.msg = announcement{Kind: req.Kind, Item: item, Sender: sender, Copy: key, SentAt: p.now, ExpiresAt: p.now.Add(life),
		AssistedBy: o.assistedBy()}
	p.branch = sender
	text := p.msg.text()
	if back, why := parseAnnouncement(text); why != "" || back != p.msg {
		return nil, refuse("the announcement abcd composed does not read back (%s), which is a defect in abcd; %s", why, nothingPushed)
	}
	if err := checkText(root, announcementFamily, text); err != nil {
		return nil, err
	}
	return p, nil
}

// Announce sends one announcement: it checks and composes it, asks the
// embargo check (C5), lists the status branches on origin and fetches each one
// whose name is a lower-case username, by its own refspec, with the default
// branch in one fetch (the status branches alone in a second when the default
// branch cannot be read), refuses a record the default branch does not hold (C4),
// writes one empty-tree commit on the sender's status branch as the person,
// and makes one plain push. Each refused push is followed by one fetch, the
// last included (after the same listing): a branch that now holds the commit means the push landed
// although git reported it refused, and it is sent; a branch that moved means
// a race lost to another of the person's sessions, and the commit is rebuilt
// on the tip that won and pushed again, up to three times (C2); a branch that
// stands means a push refused for another reason. The last two end, when not
// retried, as a *NotSentError, the one refusal made after pushes. Nothing is
// ever forced. Every other refusal pushes nothing. Any other error is an
// *AnnounceError counting the pushes tried before it, among them a failure
// after a push (the fetch that would show whether it landed, or the rebuilt
// commit's write). With UnlessLive, an announcement of the same kind and item
// the sender's branch already holds as its newest of that item, standing a
// minute more, is answered in place of a new one, after every check and
// before any push, and again after each lost race, against the tip that won.
// A record absent from the default branch is a *NotPublicError.
func Announce(root string, req AnnounceRequest, o Options) (_ AnnounceResult, err error) {
	pushes, branch := 0, ""
	defer func() { err = announceFailure(err, pushes, branch) }()
	p, err := prepareAnnouncement(root, req, o)
	if err != nil {
		return AnnounceResult{}, err
	}
	var records []string
	if p.record {
		records = []string{p.msg.Item}
	}
	if o.Embargo == nil {
		return AnnounceResult{}, refuse("the embargo store on this machine could not be checked: no embargo check was given; %s", nothingPushed)
	}
	held, err := o.Embargo(root, p.home, p.msg.text(), records)
	if err != nil {
		return AnnounceResult{}, refuse("an announcement about %s is refused: the embargo store on this machine could not be checked: %s; %s",
			p.msg.Item, redacted(err), nothingPushed)
	}
	if held {
		return AnnounceResult{}, refuse("an announcement about %s is refused: the embargo store on this machine holds it, or text the announcement carries, under embargo; %s",
			p.msg.Item, nothingPushed)
	}
	tree, err := emptyTree(root)
	if err != nil {
		return AnnounceResult{}, refuse("%s; %s", redacted(err), nothingPushed)
	}
	defaultRef := originDefault(root)
	if p.record && defaultRef == "" {
		// This clone names no default branch of origin: origin is asked
		// which it is, for this check alone, and nothing here is changed.
		if defaultRef, err = remoteDefault(root); err != nil {
			return AnnounceResult{}, refuse("no default branch of %s was fetched here (this clone has no %s/HEAD), and asking %s which branch is its default "+
				"(git ls-remote --symref %s HEAD) failed: %s, so whether %s is public cannot be told; %s",
				Remote, Remote, Remote, Remote, redacted(err), p.msg.Item, noAnnouncement)
		}
	}
	gap, listed, err := fetchStatus(root, p.now, defaultRef, p.branch)
	if err != nil {
		return AnnounceResult{}, err
	}
	if p.record {
		if err := publicOnDefault(root, p.msg.Item, defaultRef, gap); err != nil {
			return AnnounceResult{}, err
		}
	}
	parent, err := statusTip(root, p.branch, listed)
	if err != nil {
		return AnnounceResult{}, err
	}
	ref := statusBranches.ref(p.branch)
	branch = gitutil.ShortRef(ref)
	standing := func(live liveFound) AnnounceResult {
		return AnnounceResult{Kind: live.Kind, Item: live.Item, Sender: live.Sender, Branch: branch,
			SentAt: live.SentAt, ExpiresAt: live.ExpiresAt, Commit: live.commit, Live: true}
	}
	if req.UnlessLive && parent != "" {
		live, ok, err := liveAnnouncement(root, tree, p, parent)
		if err != nil {
			return AnnounceResult{}, refuse("could not read whether %s already holds a standing announcement of %s %s: %s; %s",
				branch, p.msg.Kind, p.msg.Item, redacted(err), noAnnouncement)
		}
		if ok {
			return standing(live), nil
		}
	}
	sent := func(sha string, attempts int) AnnounceResult {
		return AnnounceResult{Kind: p.msg.Kind, Item: p.msg.Item, Sender: p.msg.Sender, Branch: branch,
			SentAt: p.msg.SentAt, ExpiresAt: p.msg.ExpiresAt, Commit: sha, Attempts: attempts}
	}
	// refused is what origin said of the last push it refused, "" before any.
	refused := ""
	for attempt := 1; ; attempt++ {
		sha, err := writeEmptyCommit(root, p.who, p.now, p.msg, tree, parent)
		if err != nil {
			if pushes == 0 {
				return AnnounceResult{}, err
			}
			// A push was made, so this is not a refusal that pushed nothing: it
			// says what origin said of the last push and why the retry was not
			// written, and the front door adds that a push was made.
			return AnnounceResult{}, fmt.Errorf("%s; %s moved, and the announcement rebuilt on its new tip could not be written: %s",
				refused, branch, withoutOutcome(err))
		}
		if beforePush != nil {
			beforePush(root)
		}
		perr := push(root, pushTo(sha, ref))
		pushes++
		if perr == nil {
			return sent(sha, attempt), nil
		}
		refused = Remote + " refused the push: " + redacted(perr).text
		// The tip check runs first, on every attempt, the last included: a lost
		// race shows as a tip that moved, and a push refused while the tip
		// stands was refused for another reason, so it is not retried and is
		// not blamed on the race, however many races came before it. When the
		// branch cannot be read back, whether the push landed is not known, so
		// it is not called "not sent": it is an *AnnounceError counting the
		// push.
		_, listed, ferr := fetchStatus(root, p.now, originDefault(root), p.branch)
		if ferr != nil {
			return AnnounceResult{}, fmt.Errorf("%s; %s could not be fetched afterwards to see whether the push landed: %s",
				refused, branch, withoutOutcome(ferr))
		}
		next, terr := statusTip(root, p.branch, listed)
		if terr != nil {
			return AnnounceResult{}, fmt.Errorf("%s; %s could not be fetched afterwards to see whether the push landed: %s",
				refused, branch, withoutOutcome(terr))
		}
		// A push git reports as refused can still have reached origin, and
		// another session may have pushed on top of it since. Either way the
		// branch now holds this commit, so it was sent, and is not sent again.
		landed := next == sha
		if !landed && next != "" {
			if landed, err = statusHolds(root, sha, next); err != nil {
				return AnnounceResult{}, fmt.Errorf("%s; whether the push landed on %s could not be read: %s", refused, branch, redacted(err))
			}
		}
		if landed {
			return sent(sha, attempt), nil
		}
		if next == parent {
			if attempt == 1 {
				return AnnounceResult{}, &NotSentError{Reason: refused}
			}
			return AnnounceResult{}, &NotSentError{Reason: fmt.Sprintf("%s; %s had not moved, so this push lost no race (the %d before it each did)",
				refused, branch, attempt-1)}
		}
		if attempt > maxAnnounceRetries {
			return AnnounceResult{}, &NotSentError{Reason: fmt.Sprintf("%s moved under this push and each of %d retries; %s",
				branch, maxAnnounceRetries, refused)}
		}
		// The race was lost to another session of this sender, which may have
		// sent this very announcement: the check made before the first push
		// is made again against the new tip, so two sessions landing the same
		// item at once send it once.
		if req.UnlessLive && next != "" {
			live, ok, err := liveAnnouncement(root, tree, p, next)
			if err != nil {
				return AnnounceResult{}, fmt.Errorf("%s; %s moved, and whether it now holds a standing announcement of %s %s could not be read: %s",
					refused, branch, p.msg.Kind, p.msg.Item, redacted(err))
			}
			if ok {
				return standing(live), nil
			}
		}
		parent = next
	}
}

// liveWalk bounds how far down the sender's own status branch the check for
// a standing announcement reads (UnlessLive): its newest commits, at most this
// many. One standing deeper than that is not found, and a second one is sent,
// which costs a line in every reader's view and nothing else.
const liveWalk = 100

// liveFound is a standing announcement the live check found, and its commit.
type liveFound struct {
	announcement
	commit string
}

// liveAnnouncement looks down the sender's status branch, from tip (its tip
// as just fetched), for the newest readable announcement of p's item sent by
// p's sender, whatever its kind, and returns it only when it is of p's kind
// and still stands, by this clock, for at least MinAnnouncementLife. It stops
// there: a reader shows only the newest announcement of an item, so one of
// p's kind under a newer one (merging under merged, say) is not what a
// colleague sees, and does not stand. Each commit is read through the
// reader's own parser, as stored, so an announcement the readers would not
// show is never taken for one.
func liveAnnouncement(root, tree string, p *preparedAnnouncement, tip string) (liveFound, bool, error) {
	ref := statusBranches.track(p.branch)
	line, err := firstParents(root, ref, tip, liveWalk-1)
	if err != nil || len(line) == 0 {
		return liveFound{}, false, err
	}
	read, err := readAnnouncements(context.Background(), root, tree, line)
	if err != nil {
		return liveFound{}, false, err
	}
	for _, c := range line {
		r := read[c]
		a := r.a
		if r.h.Unreadable != "" || a.Item != p.msg.Item || !strings.EqualFold(a.Sender, p.msg.Sender) {
			continue
		}
		if a.Kind == p.msg.Kind && p.now.Add(MinAnnouncementLife).Before(a.ExpiresAt) {
			return liveFound{announcement: a, commit: c}, true, nil
		}
		return liveFound{}, false, nil
	}
	return liveFound{}, false, nil
}

// statusHolds reports whether commit is on the status branch that ends in
// tip: an ancestor of it, read as stored (storedGit). git answers in the
// exit status, 1 meaning no.
func statusHolds(root, commit, tip string) (bool, error) {
	trace("merge-base", "--is-ancestor", commit, tip)
	_, no, err := gitutil.RunCappedExitOneAsStored(root, 4096, "merge-base", "--is-ancestor", commit, tip)
	if err != nil {
		return false, err
	}
	return !no, nil
}

// withoutOutcome is a refusal's text without the closing words that say what
// was not done, for quoting inside a message that says it instead.
func withoutOutcome(err error) string {
	msg := redacted(err).text
	for _, end := range []string{nothingPushed, noAnnouncement} {
		msg = strings.TrimSuffix(msg, "; "+end)
	}
	return msg
}

// statusTip is the commit the person's status branch ends in as just fetched,
// "" when origin holds none yet: listed is whether origin's listing named it,
// under the new name and the old. The new name's tip is the one an
// announcement is added to; while only the old name holds the branch, its tip
// is, so the first announcement under the new name carries the branch's
// history on (folder.go).
func statusTip(root, branch string, listed ownStatus) (string, error) {
	if !listed.cur && !listed.old {
		return "", nil
	}
	ns := statusBranches
	if !listed.cur {
		ns = legacyStatusBranches
	}
	ref := ns.track(branch)
	name, typ, ok, err := resolveRef(root, ref)
	if err != nil {
		return "", refuse("could not read %s: %s; %s", gitutil.ShortRef(ref), redacted(err), noAnnouncement)
	}
	if !ok {
		return "", nil
	}
	if typ != "commit" {
		return "", refuse("%s on %s does not end in a commit, so nothing can be added to it; %s", gitutil.ShortRef(ns.ref(branch)), Remote, noAnnouncement)
	}
	return name, nil
}

// publicOnDefault refuses a record absent from origin's default branch as
// just fetched into ref (C4), read through peers.RecordsAt, the reader the
// derived release reads by; and refuses any record when the fetch could not
// read it (gap), since a stale copy cannot say what is public now.
func publicOnDefault(root, id, ref, gap string) error {
	if ref == "" {
		return refuse("no default branch of %s was fetched here, so whether %s is public cannot be told; %s", Remote, id, noAnnouncement)
	}
	if gap != "" {
		return refuse("%s, so whether %s is public cannot be told; %s", gap, id, noAnnouncement)
	}
	recs, err := peers.RecordsAt(root, ref)
	if err != nil {
		return refuse("could not read whether %s is on %s's default branch: %s; %s", id, Remote, redacted(err), noAnnouncement)
	}
	if len(recs[id]) == 0 {
		return &NotPublicError{Item: id, msg: fmt.Sprintf("%s is not on %s's default branch as last fetched (%s), so it is not public yet: an announcement names only a public record; %s",
			id, Remote, strings.TrimPrefix(ref, "refs/remotes/"+Remote+"/"), noAnnouncement)}
	}
	return nil
}
