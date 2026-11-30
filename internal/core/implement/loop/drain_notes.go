package loop

// drain_notes.go keeps a drive's hand-back records outside the checkout
// (spc-2611251808377435 step 3; itd-2611141610201875 decision 2). A drive's
// drain, with its records kept outside, makes neither of the two writes a
// hand-back makes in the checkout today: the promotion of a user moment to an
// intent draft, and the decision_needed: marker of a trust rule. It writes one
// note per hand-back instead, in the account's own abcd folder, keyed on the
// repository's root commit as the worktree store is:
// ~/.abcd.noindex/handbacks/<root-sha>/<issue>.json.
//
// A later `abcd drain` a person runs outside a drive takes each note in: where
// this checkout holds the issue's record as origin's default branch does, at
// the blob the judgement read, it makes the write the hand-back would have
// made, and removes the note. Every move that plans clears a note the ledger
// no longer needs.
//
// A note is read as untrusted. Any process of the account can write in the
// account's home, and a note's text ends in a tracked record, so the reader
// takes a note only through directories that are real directories of this
// account and no other's to write (fsutil.OpenHomeDeclarationScope), from a
// regular file of this account within maxHandBackNoteBytes, named for its
// issue's id, of an issue id's shape, of one of the two kinds a drive writes.
// The reason and the question are masked and bounded when written and again
// when read. No field of a note chooses a path: the store's path is built from
// the root commit, a full object name, and the file's from the issue id,
// checked against issueIDRe first. A note that fails any check is left where
// it is, named in one line, and nothing is written for it.

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/peers"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// handBackNoteVersion is the version of the note this abcd writes and reads.
// A note of a later version is a newer abcd's, left as it is.
const handBackNoteVersion = 1

// maxHandBackNoteBytes bounds one note. A note this abcd writes holds two
// texts of at most maxResolutionText bytes each and a few short fields, so it
// stays far below it; a file past it was not written by a drive.
const maxHandBackNoteBytes = 64 << 10

// maxHandBackNotes bounds the entries one read of the store takes, so a store
// someone filled with files costs a move a bounded listing.
const maxHandBackNotes = 1024

// handBackNotesDir is the store's folder in abcd's home; the root commit's
// folder sits beneath it.
const handBackNotesDir = "handbacks"

// handBackNoteSuffix ends every note's name: <issue>.json.
const handBackNoteSuffix = ".json"

// handBackNoteTmpPrefix begins the name of a write's temporary file
// (fsutil.WriteFileAtomicInRoot), which a reader passes over without naming.
const handBackNoteTmpPrefix = ".abcd-tmp-"

// handBackNoteWrote is a noted route's Wrote.
const handBackNoteWrote = "a note in the account's abcd folder; nothing in this checkout"

// noteRemovedWrote ends the Wrote of a route taken in from a note that is then
// removed, and noteKeptWrote, before the reason, one whose note could not be.
const (
	noteRemovedWrote = "; taken in from the drive's note, which is removed"
	noteKeptWrote    = "; the drive's note was not removed: "
)

// handBackNote is one hand-back a drive kept outside the checkout: the issue,
// the hand-back's kind, its reason and, for a trust rule, its question,
// whether it came from a lane or the judgement, the blob of the issue's record
// on origin's default branch the judgement read, the commit of origin the move
// planned from, and when it was routed.
type handBackNote struct {
	Version  int       `json:"version"`
	Issue    string    `json:"issue"`
	Kind     string    `json:"kind"`
	Reason   string    `json:"reason"`
	Question string    `json:"question,omitempty"`
	From     string    `json:"from"`
	Blob     string    `json:"judged_blob"`
	Origin   string    `json:"origin_commit"`
	At       time.Time `json:"at"`

	// raw is the file's bytes as read, so a note is removed only while the
	// file still holds them: a later hand-back's note written since is kept.
	raw []byte
}

// handBackNoteKinds are the kinds a drive writes a note for: the two whose
// route writes in the checkout.
var handBackNoteKinds = []string{HandBackUserVisible, HandBackTrustRule}

// handBackNoteFroms are where a noted hand-back may come from.
var handBackNoteFroms = []string{"lane", DrainFromJudgement}

// handBackStore is the store of one repository's notes: the account's home,
// the store's slash path relative to it, and its tilde form for a line.
type handBackStore struct {
	home, rel, shown string
}

// errNoRootCommit is handBackStoreOf's answer for a repository with no commit
// yet: there is nothing to key a store on, so none can have been written.
var errNoRootCommit = errors.New("the repository has no root commit to key the hand-back notes on")

// handBackStoreOf is the store of repoRoot's notes, keyed on its root commit.
func handBackStoreOf(repoRoot string) (handBackStore, error) {
	home, err := abcdhome.MachineHome()
	if err != nil || home == "" {
		return handBackStore{}, fmt.Errorf("the account's home could not be read: %v", err)
	}
	sha, err := gitutil.RootCommit(repoRoot)
	if err != nil {
		return handBackStore{}, fmt.Errorf("the repository's root commit could not be read: %s", fsutil.RedactHome(err.Error()))
	}
	if !gitutil.IsFullSHA(sha) {
		return handBackStore{}, errNoRootCommit
	}
	return handBackStore{home: home, rel: abcdhome.Rel(handBackNotesDir, sha), shown: abcdhome.Display(handBackNotesDir, sha)}, nil
}

// maskNoteText is a note's reason or question as it is written and as it is
// read: the home directory redacted, masked to one plain line (control, bidi
// and zero-width runes, and the two Unicode line separators), trimmed, and cut
// to maxResolutionText bytes at a rune's boundary, then trimmed again, since a
// cut can end on a space. A cut can also end the text on the home directory,
// which a home followed by more text did not match before it, so the pass is
// made again until it changes nothing: past the first pass no rune is left to
// mask, and every change shortens the text, so it ends. It is its own fixed
// point, so the text the writer keeps is text noteTextClean admits
// (TestANoteOfAForgeSizedReasonIsKeptWhereverTheCutLands).
func maskNoteText(s string) string {
	s = maskNoteTextOnce(s)
	for {
		t := maskNoteTextOnce(s)
		if t == s || len(t) >= len(s) {
			return t
		}
		s = t
	}
}

// maskNoteTextOnce is one pass of maskNoteText.
func maskNoteTextOnce(s string) string {
	s = strings.TrimSpace(termsafe.SanitizeLine(termsafe.Sanitize(redactHome(strings.TrimSpace(s)))))
	if len(s) <= maxResolutionText {
		return s
	}
	cut := maxResolutionText
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return strings.TrimSpace(s[:cut])
}

// noteTextClean reports whether s is a note's text as maskNoteText keeps it,
// and not empty: the one judgement of a note's reason and question, the
// writer's read-back and the reader's alike.
func noteTextClean(s string) bool {
	return s != "" && maskNoteText(s) == s
}

// noteHandBack is routeHandBack's route for a drive that keeps its records
// outside the checkout: a hand-back of one of the two kinds whose route writes
// in the checkout is written as one note in the account's store, replacing any
// earlier note of the issue by rename, and routed home naming the way in.
// Nothing in the checkout is written. Any other kind is not a note's.
func noteHandBack(repoRoot, issue, from string, hb HandBack, origin *DrainOrigin, now time.Time) (DrainRoute, error) {
	if !validIssueKey(issue) {
		return DrainRoute{}, fmt.Errorf("a hand-back note names an issue by its id, and %s is not one", termsafe.DescribeRefused(issue))
	}
	if !slices.Contains(handBackNoteKinds, hb.Kind) {
		return DrainRoute{}, fmt.Errorf("a hand-back of kind %s writes nothing in the checkout, so it is not kept as a note", termsafe.Sanitize(hb.Kind))
	}
	n := handBackNote{Version: handBackNoteVersion, Issue: issue, Kind: hb.Kind, Reason: maskNoteText(hb.Reason), From: from,
		Blob: judgedBlob(repoRoot, issue, origin), At: now.UTC()}
	if origin != nil {
		n.Origin = origin.Commit
	}
	if hb.Kind == HandBackTrustRule {
		n.Question = n.Reason
	}
	if why := n.invalid(issue + handBackNoteSuffix); why != "" {
		return DrainRoute{}, fmt.Errorf("the hand-back note of %s would not be read back: %s", issue, why)
	}
	if err := writeHandBackNote(repoRoot, n); err != nil {
		return DrainRoute{}, refuse(StageDrain, "", "", "keeping "+issue+"'s hand-back as a note outside the checkout failed: "+fsutil.RedactHome(err.Error()),
			"make "+abcdhome.Display(handBackNotesDir)+" a real directory of this account's alone, then run the drive again; the hand-back is routed then")
	}
	at := now
	r := DrainRoute{Issue: issue, From: from, Kind: hb.Kind, Reason: n.Reason, Route: RouteHome, Wrote: handBackNoteWrote, At: &at}
	switch hb.Kind {
	case HandBackUserVisible:
		r.Home = "`abcd capture promote " + issue + "`, or the next `abcd drain` a person runs outside a drive, which takes the note in"
	case HandBackTrustRule:
		r.Question = n.Question
		r.Home = "the next `abcd drain` a person runs outside a drive, which writes the note's question onto " + issue + " as its decision_needed: marker"
	}
	return r, nil
}

// writeHandBackNote writes n whole, by rename, as <issue>.json in the store of
// repoRoot's notes: each directory made at abcdhome.DirMode, or found a real
// directory no other account can write, and the file at abcdhome.FileMode.
func writeHandBackNote(repoRoot string, n handBackNote) error {
	s, err := handBackStoreOf(repoRoot)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(n, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if len(data) > maxHandBackNoteBytes {
		return fmt.Errorf("the note is %d bytes, past the %d a note may hold", len(data), maxHandBackNoteBytes)
	}
	root, err := fsutil.EnsureHomeDeclarationScope(s.home, s.rel, abcdhome.DirMode)
	if err != nil {
		return err
	}
	defer root.Close()
	return fsutil.WriteFileAtomicInRoot(root, n.Issue+handBackNoteSuffix, data, abcdhome.FileMode)
}

// invalid says why n, read from the file name, is not a note this abcd takes,
// "" when it is one. Its texts are judged as masked: a note whose reason or
// question the mask would change was not written by a drive.
func (n handBackNote) invalid(name string) string {
	switch {
	case !validIssueKey(n.Issue):
		return "its issue is not an issue id"
	case name != n.Issue+handBackNoteSuffix:
		return "its name is not its issue's id"
	case !slices.Contains(handBackNoteKinds, n.Kind):
		return "its kind is not one a drive keeps as a note"
	case !slices.Contains(handBackNoteFroms, n.From):
		return "it names no lane or judgement it came from"
	case n.Blob != "" && !gitutil.IsFullSHA(n.Blob):
		return "its judged blob is not an object name"
	case n.Origin != "" && !gitutil.IsFullSHA(n.Origin):
		return "its commit of " + claim.Remote + " is not an object name"
	case !noteTextClean(n.Reason):
		return fmt.Sprintf("its reason is not one plain line of at most %d bytes", maxResolutionText)
	case n.Kind == HandBackTrustRule && !noteTextClean(n.Question):
		return fmt.Sprintf("its question is not one plain line of at most %d bytes", maxResolutionText)
	case n.Kind != HandBackTrustRule && n.Question != "":
		return "it holds a question, which only a trust rule's note holds"
	}
	return ""
}

// readHandBackNotes reads the store of repoRoot's notes: the notes it takes,
// sorted by issue, and one line for each it left, and for a store it could not
// read, saying why. A store not made yet holds none, and a repository with no
// commit yet has none to make, and absence is judged first, as the rules
// loader judges a file in the account's abcd folder: a symlinked folder holding
// no store reads as none, and only a store that is there behind a link is
// refused. The one change it makes is to put back a removal's claim gone stale
// (staleNoteClaim, putBackStaleClaims), reading the note it puts back; a claim
// still fresh, and a write's temporary file, it passes over without naming.
func readHandBackNotes(repoRoot string) (notes []handBackNote, left []string) {
	s, err := handBackStoreOf(repoRoot)
	if errors.Is(err, errNoRootCommit) {
		return nil, nil
	}
	if err != nil {
		return nil, []string{"the hand-back notes kept outside this checkout were not read: " + err.Error()}
	}
	if _, err := os.Lstat(filepath.Join(s.home, filepath.FromSlash(s.rel))); errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return nil, nil
	}
	root, err := fsutil.OpenHomeDeclarationScope(s.home, s.rel)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, []string{"the hand-back notes in " + s.shown + " were not read, and nothing was written for any: " + fsutil.RedactHome(err.Error())}
	}
	defer root.Close()
	dir, err := root.Open(".")
	if err != nil {
		return nil, []string{"the hand-back notes in " + s.shown + " were not read, and nothing was written for any: " + fsutil.RedactHome(err.Error())}
	}
	entries, err := dir.ReadDir(maxHandBackNotes + 1)
	dir.Close()
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, []string{"the hand-back notes in " + s.shown + " were not read, and nothing was written for any: " + fsutil.RedactHome(err.Error())}
	}
	if len(entries) > maxHandBackNotes {
		left = append(left, fmt.Sprintf("%s holds more than %d entries; the first %d read are taken and the rest wait", s.shown, maxHandBackNotes, maxHandBackNotes))
		entries = entries[:maxHandBackNotes]
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	listed := make(map[string]bool, len(entries))
	var stale []noteClaim
	now := time.Now()
	read := func(name string) {
		n, why := readHandBackNote(root, s, name)
		if why != "" {
			left = append(left, "the hand-back note "+noteName(name)+" in "+s.shown+" was left where it is, and nothing was written for it: "+why)
			return
		}
		notes = append(notes, n)
	}
	for _, e := range entries {
		name := e.Name()
		listed[name] = true
		if strings.HasPrefix(name, handBackNoteTmpPrefix) {
			continue
		}
		if note, at, ok := handBackNoteClaimedAt(name); ok {
			if staleNoteClaim(at, now) {
				stale = append(stale, noteClaim{name: name, note: note, at: at, ahead: at.After(now)})
			}
			continue
		}
		read(name)
	}
	for _, note := range putBackStaleClaims(root, stale) {
		if !listed[note] {
			read(note)
		}
	}
	sort.SliceStable(notes, func(i, j int) bool { return notes[i].Issue < notes[j].Issue })
	return notes, left
}

// noteClaim is a removal's claim the listing found stale: its name, the name
// of the note it claimed, when its name dates it, and whether that date is
// ahead of the listing's now.
type noteClaim struct {
	name, note string
	at         time.Time
	ahead      bool
}

// putBackStaleClaims puts each stale claim back under its note's name, never
// replacing a note that holds the name (putBackNoteClaim), and returns the
// names it put a note back under. The newest claim of a note goes first, so it
// is the one put back and every older claim of that note is dropped: a claim
// holds the note that stood at the name when it was taken, so a later claim
// holds a later note. A claim dated ahead of now says nothing true of when it
// was taken and goes last. A claim that cannot be put back or dropped is left
// for a later listing.
func putBackStaleClaims(root *os.Root, claims []noteClaim) (put []string) {
	sort.SliceStable(claims, func(i, j int) bool {
		a, b := claims[i], claims[j]
		if a.ahead != b.ahead {
			return !a.ahead
		}
		if !a.at.Equal(b.at) {
			return a.at.After(b.at)
		}
		return a.name > b.name
	})
	for _, c := range claims {
		if ok, err := putBackNoteClaim(root, c.name, c.note); err == nil && ok {
			put = append(put, c.note)
		}
	}
	return put
}

// noteName is a store entry's name as a line shows it: a note's own shape as
// it is, anything else described and never quoted.
func noteName(name string) string {
	if stem, ok := strings.CutSuffix(name, handBackNoteSuffix); ok && validIssueKey(stem) {
		return name
	}
	return termsafe.DescribeRefused(name)
}

// readHandBackNote reads and judges the entry name of s, opened as root: the
// note, or why it is not taken.
func readHandBackNote(root *os.Root, s handBackStore, name string) (handBackNote, string) {
	stem, ok := strings.CutSuffix(name, handBackNoteSuffix)
	if !ok || !validIssueKey(stem) {
		return handBackNote{}, "its name is not an issue's id"
	}
	data, refusal, err := fsutil.ReadHomeDeclarationDenyingIn(root, s.home, s.rel+"/"+name, maxHandBackNoteBytes, 0)
	switch {
	case refusal == fsutil.DeclarationOK:
	case refusal == fsutil.DeclarationAbsent:
		return handBackNote{}, "it is gone"
	case refusal == fsutil.DeclarationNotRegular:
		return handBackNote{}, "it is not a regular file"
	case refusal == fsutil.DeclarationWritableByOthers, refusal == fsutil.DeclarationForeignOwner:
		return handBackNote{}, "another account owns it or can write it"
	case errors.Is(err, fsutil.ErrTooBig):
		return handBackNote{}, fmt.Sprintf("it is past the %d KiB a note may hold", maxHandBackNoteBytes>>10)
	default:
		return handBackNote{}, "it could not be read"
	}
	var peek struct {
		Version int `json:"version"`
	}
	if json.Unmarshal(data, &peek) != nil {
		return handBackNote{}, "it does not parse as a note"
	}
	if peek.Version > handBackNoteVersion {
		return handBackNote{}, fmt.Sprintf("it is version %d, which a newer abcd wrote; this abcd reads version %d", peek.Version, handBackNoteVersion)
	}
	if peek.Version != handBackNoteVersion {
		return handBackNote{}, fmt.Sprintf("it is not version %d, the one this abcd reads", handBackNoteVersion)
	}
	var n handBackNote
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&n); err != nil {
		return handBackNote{}, "it does not parse as a note"
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return handBackNote{}, "it does not parse as a note"
	}
	if why := n.invalid(name); why != "" {
		return handBackNote{}, why
	}
	n.raw = data
	return n, ""
}

// handBackNoteClaimInfix joins a note's name and the claim a removal takes it
// under: <issue>.json.taking-<unix seconds>-<hex>. A claim's name does not end
// in handBackNoteSuffix, so it is never read as a note, and the listing passes
// over one without naming it (handBackNoteClaimedAt).
const handBackNoteClaimInfix = ".taking-"

// handBackNoteClaimAge is how long a claim may stand before a listing of the
// store takes it as stale and puts it back. A removal holds its claim for one
// bounded read, so a claim that old was left by a removal that never finished,
// a crash mid-take; put back, its note is judged again by the next move, taken
// in or cleared as the ledger then needs, unless a newer note holds its name.
const handBackNoteClaimAge = time.Hour

// handBackNoteClaimAhead is how far ahead of now a claim's name may date it
// before a listing takes it as stale: no removal on this machine dates a claim
// a day ahead, so one that does would otherwise stand for good.
const handBackNoteClaimAhead = 24 * time.Hour

// staleNoteClaim is whether a claim dated at is stale at now: older than
// handBackNoteClaimAge, or dated more than handBackNoteClaimAhead ahead.
func staleNoteClaim(at, now time.Time) bool {
	age := now.Sub(at)
	return age > handBackNoteClaimAge || age < -handBackNoteClaimAhead
}

// handBackNoteClaimRand is the hex digits of a claim's random part.
const handBackNoteClaimRand = 16

// handBackNoteClaim is a fresh claim's name for the note name, claimed at.
func handBackNoteClaim(name string, at time.Time) (string, error) {
	var b [handBackNoteClaimRand / 2]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return name + handBackNoteClaimInfix + strconv.FormatInt(at.Unix(), 10) + "-" + hex.EncodeToString(b[:]), nil
}

// handBackNoteClaimedAt is the name of the note the store entry name claims,
// when it was claimed, and whether it is a claim's name at all: a note's name,
// the infix, the unix seconds, a dash and handBackNoteClaimRand lower-case hex
// digits.
func handBackNoteClaimedAt(name string) (string, time.Time, bool) {
	issue, rest, ok := strings.Cut(name, handBackNoteSuffix+handBackNoteClaimInfix)
	if !ok || !validIssueKey(issue) {
		return "", time.Time{}, false
	}
	secs, rnd, ok := strings.Cut(rest, "-")
	if !ok || len(rnd) != handBackNoteClaimRand || strings.Trim(rnd, "0123456789abcdef") != "" ||
		secs == "" || strings.Trim(secs, "0123456789") != "" {
		return "", time.Time{}, false
	}
	n, err := strconv.ParseInt(secs, 10, 64)
	if err != nil {
		return "", time.Time{}, false
	}
	return issue + handBackNoteSuffix, time.Unix(n, 0), true
}

// handBackNoteRemoving, when set, is called by removeHandBackNote once it has
// proved the file it holds is n's and before it removes it: the window in
// which another drive may rename a later note in. A test seam; nil otherwise.
var handBackNoteRemoving func()

// removeHandBackNote removes n's file from the store of repoRoot's notes only
// when it holds exactly the bytes n was read from, read whole and as a note
// may be read. A file already gone is nil. Anything else keeps the file and
// returns why: a later hand-back's note written since, or an entry that can no
// longer be read as a note, is never removed unjudged.
//
// Two worktrees of one repository share the store, so a drive in one may
// rename a later note into the name at any moment. The removal therefore
// first claims the file, renaming it to a name of its own in the same
// directory (handBackNoteClaim), and judges and removes the claim: a note
// renamed in after the claim lands at the free name and stands. A claim that
// holds other bytes is put back only while the name is free (putBackNoteClaim);
// a name already taken holds a still later note, which would have replaced the
// claimed one anyway.
func removeHandBackNote(repoRoot string, n handBackNote) error {
	if !validIssueKey(n.Issue) {
		return fmt.Errorf("a hand-back note names an issue by its id, and %s is not one", termsafe.DescribeRefused(n.Issue))
	}
	s, err := handBackStoreOf(repoRoot)
	if err != nil {
		return err
	}
	root, err := fsutil.OpenHomeDeclarationScope(s.home, s.rel)
	if err != nil {
		return err
	}
	defer root.Close()
	name := n.Issue + handBackNoteSuffix
	fi, err := root.Lstat(name)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil
	case err != nil || !fi.Mode().IsRegular():
		return errors.New("it could not be read again to prove it unchanged, so it is kept")
	}
	claimed, err := handBackNoteClaim(name, time.Now())
	if err != nil {
		return err
	}
	if err := root.Rename(name, claimed); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	held, refusal, rerr := fsutil.ReadHomeDeclarationDenyingIn(root, s.home, s.rel+"/"+claimed, maxHandBackNoteBytes, 0)
	switch {
	case refusal == fsutil.DeclarationAbsent && errors.Is(rerr, os.ErrNotExist):
		return nil
	case refusal != fsutil.DeclarationOK:
		return keptNoteClaim(root, claimed, name, "it could not be read again to prove it unchanged, so it is kept")
	case !bytes.Equal(held, n.raw):
		return keptNoteClaim(root, claimed, name, "it changed since it was read, a later hand-back's note, so it is kept")
	}
	if handBackNoteRemoving != nil {
		handBackNoteRemoving()
	}
	if err := root.Remove(claimed); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// keptNoteClaim puts the claim back as name (putBackNoteClaim) and returns
// why the note is kept, with what the put-back could not do.
func keptNoteClaim(root *os.Root, claimed, name, why string) error {
	if _, err := putBackNoteClaim(root, claimed, name); err != nil {
		return fmt.Errorf("%s, though it could not be put back under its name: %s", why, fsutil.RedactHome(err.Error()))
	}
	return errors.New(why)
}

// handBackNoteLink makes the hard link putBackNoteClaim puts a claim back
// with: os.Root.Link, which never replaces a name already taken. A test seam,
// so the fallback for a filesystem refusing hard links can be watched.
var handBackNoteLink = (*os.Root).Link

// putBackNoteClaim returns the file claimed to name without ever replacing
// what name holds: a hard link of the claim at name, which fails when name
// exists, then the claim's removal. A name taken since the claim holds a later
// note than the claim does, so the claim is removed and that note stands.
// Where a hard link cannot be made at all, the claim is renamed back only once
// name is seen free; the moment between the look and the rename is the one
// window left, on a filesystem without hard links. put is whether name now
// holds the claim's file: false for a claim dropped or already gone.
func putBackNoteClaim(root *os.Root, claimed, name string) (put bool, err error) {
	err = handBackNoteLink(root, claimed, name)
	switch {
	case err == nil:
		put = true
	case errors.Is(err, os.ErrExist):
	case errors.Is(err, os.ErrNotExist):
		return false, nil
	default:
		if _, lerr := root.Lstat(name); !errors.Is(lerr, os.ErrNotExist) {
			if lerr != nil {
				return false, lerr
			}
			break
		}
		if err := root.Rename(claimed, name); err != nil {
			return false, err
		}
		return true, nil
	}
	if err := root.Remove(claimed); err != nil && !errors.Is(err, os.ErrNotExist) {
		return put, err
	}
	return put, nil
}

// takeInHandBackNotes takes notes in, for a move of `abcd drain` made outside
// a drive, before it plans from origin: for each note whose issue this
// checkout holds as origin's default branch does, at the blob the note names,
// it makes the write routeHandBack makes (the promotion, or the marker holding
// the note's question) and removes the note, and returns the routes it made,
// for the move to name among its own, and the notes it kept. A note whose
// record this checkout does not hold as origin does, or whose blob there is
// not the one judged, is kept and nothing is written for it; with no origin
// every note is kept. An error ends the take-in; a note taken in before it is
// already removed.
func takeInHandBackNotes(repoRoot string, notes []handBackNote, origin *DrainOrigin, now time.Time) (taken []DrainRoute, kept []handBackNote, err error) {
	for i, n := range notes {
		if origin == nil || n.Blob == "" || judgedBlob(repoRoot, n.Issue, origin) != n.Blob {
			kept = append(kept, n)
			continue
		}
		why, err := notHeldAsOrigin(repoRoot, n.Issue, origin)
		if err != nil {
			return taken, append(kept, notes[i:]...), err
		}
		if why != "" {
			kept = append(kept, n)
			continue
		}
		hb := HandBack{Kind: n.Kind, Reason: maskNoteText(n.Reason)}
		if n.Kind == HandBackTrustRule {
			hb.Reason = maskNoteText(n.Question)
		}
		r, err := routeHandBack(repoRoot, n.Issue, n.From, hb, origin, now)
		if err != nil {
			return taken, append(kept, notes[i:]...), err
		}
		if !noteWritten(repoRoot, n, hb, r) {
			kept = append(kept, n)
			continue
		}
		if err := removeHandBackNote(repoRoot, n); err != nil {
			r.Wrote += noteKeptWrote + fsutil.RedactHome(err.Error())
		} else {
			r.Wrote += noteRemovedWrote
		}
		taken = append(taken, r)
	}
	return taken, kept, nil
}

// noteWritten reports whether r, routed for n's hand-back hb, stands in the
// checkout: the issue promoted into a draft, or the marker holding the
// question written.
func noteWritten(repoRoot string, n handBackNote, hb HandBack, r DrainRoute) bool {
	switch n.Kind {
	case HandBackUserVisible:
		return r.Route == RoutePromoted && r.Draft != ""
	case HandBackTrustRule:
		held, err := capture.DecisionNeededHolds(repoRoot, n.Issue, hb.Reason)
		return r.Route == RouteDecisionRecord && err == nil && held
	}
	return false
}

// clearHandBackNotes removes, for every move that plans, a drive's included,
// each of notes the ledger no longer needs: its issue no longer open on
// origin's default branch, its record's blob there no longer the one judged,
// or plan, read from that branch, showing it promoted or marked. It returns
// the one line the move says of them, "" when it removed and kept none it
// judged unneeded, and the notes it kept. A note it judged unneeded but could
// not remove (removeHandBackNote) is kept, and the line says so.
//
// With no origin (nil), the move has no view of origin's default branch: an
// outage, or a wait whose next probe is not due, where movePlan returns a plan
// that read no ledger. Nothing is judged then, every note is kept, and the
// line says why, so one move made offline never empties the store.
func clearHandBackNotes(repoRoot string, notes []handBackNote, plan capture.DrainPlan, origin *DrainOrigin) (line string, kept []handBackNote, err error) {
	if origin == nil {
		if len(notes) == 0 {
			return "", nil, nil
		}
		return fmt.Sprintf("the %d hand-back %s kept outside this checkout %s not cleared: this move has no view of %s's default branch to judge %s by",
			len(notes), notesNoun(len(notes)), plural(len(notes), "was", "were"), claim.Remote, plural(len(notes), "it", "them")), notes, nil
	}
	recs, err := peers.RecordsAt(repoRoot, origin.Commit)
	if err != nil {
		return "", notes, refuse(StageDrain, "", "", "could not read the ledger of "+origin.Ref+" to clear the drive's hand-back notes: "+fsutil.RedactHome(err.Error()),
			"settle what it names, then run `abcd drain` again; the notes are cleared then")
	}
	shown := map[string]capture.DrainRule{}
	for _, v := range plan.Dispositions {
		if v.Rule == capture.RulePromoted || v.Rule == capture.RuleDecisionNeeded {
			shown[v.ID] = v.Rule
		}
	}
	var gone, stuck []string
	for _, n := range notes {
		why := ""
		rs := recs[n.Issue]
		switch {
		case len(rs) != 1 || rs[0].Folder != string(capture.StateOpen):
			why = "no longer open on " + origin.Ref
		case rs[0].Blob != n.Blob:
			why = "its record on " + origin.Ref + " changed since it was judged"
		}
		if why == "" {
			switch shown[n.Issue] {
			case capture.RulePromoted:
				why = "already promoted"
			case capture.RuleDecisionNeeded:
				why = "already marked decision_needed:"
			}
		}
		if why == "" {
			kept = append(kept, n)
			continue
		}
		if err := removeHandBackNote(repoRoot, n); err != nil {
			kept = append(kept, n)
			stuck = append(stuck, n.Issue+" ("+why+"; "+fsutil.RedactHome(err.Error())+")")
			continue
		}
		gone = append(gone, n.Issue+" ("+why+")")
	}
	var parts []string
	if len(gone) > 0 {
		parts = append(parts, fmt.Sprintf("removed %d hand-back %s the ledger no longer needs: %s", len(gone), notesNoun(len(gone)), strings.Join(gone, ", ")))
	}
	if len(stuck) > 0 {
		parts = append(parts, fmt.Sprintf("kept %d hand-back %s the ledger no longer needs: %s", len(stuck), notesNoun(len(stuck)), strings.Join(stuck, ", ")))
	}
	return strings.Join(parts, "; and "), kept, nil
}

// notesNoun is "note" for one and "notes" for any other count.
func notesNoun(n int) string {
	if n == 1 {
		return "note"
	}
	return "notes"
}

// handBackRouter routes a move's hand-backs (DrainOptions.RecordsOutside):
// with outside set, the two kinds whose route writes in the checkout are kept
// as notes outside it (noteHandBack); every other kind, and every hand-back
// without it, is routed as routeHandBack routes it.
type handBackRouter struct {
	outside bool
}

// route is routeHandBack's route for the move hr routes for.
//
// A move with no view of origin's default branch (nil), which past a wait is
// a checkout with no remote named origin, routes as routeHandBack does even
// for a drive: a note has nothing there to be judged by, so no move could take
// it in or clear it, and the record write would never be made. Such a checkout
// has no origin a fast-forward could come from either.
func (hr handBackRouter) route(repoRoot, issue, from string, hb HandBack, origin *DrainOrigin, now time.Time) (DrainRoute, error) {
	if hr.outside && origin != nil && slices.Contains(handBackNoteKinds, hb.Kind) {
		return noteHandBack(repoRoot, issue, from, hb, origin, now)
	}
	return routeHandBack(repoRoot, issue, from, hb, origin, now)
}

// handBackNotesMove is a planning move's work over the store of repoRoot's
// notes, made once the move has its plan and before it judges, reserves or
// opens anything. A move without its records kept outside (outside false), a
// person's own or their host session's, takes in each note this checkout
// holds as origin does (takeInHandBackNotes); every move, a drive's included,
// then clears each note the ledger no longer needs (clearHandBackNotes). It
// returns the routes taken in, the one line the move says of the notes ("" for
// none), and one line for each note it left unread, for stderr.
//
// The plan is read from origin's default branch and never from the checkout,
// so what a take-in writes here changes nothing the plan says. No note stops
// the move: a take-in or a clearing that fails is said, and what it did not
// reach is kept for the next move. A move with no view of origin's default
// branch, in a checkout with no remote named origin, can judge no note, and
// says so once, on the move that begins the drain, not on every move after.
func handBackNotesMove(repoRoot string, outside, started bool, plan capture.DrainPlan, origin *DrainOrigin, now time.Time) (taken []DrainRoute, line string, left []string) {
	notes, left := readHandBackNotes(repoRoot)
	if len(notes) == 0 {
		return nil, "", left
	}
	var lines []string
	if !outside && origin != nil {
		var err error
		taken, notes, err = takeInHandBackNotes(repoRoot, notes, origin, now)
		if err != nil {
			lines = append(lines, "taking in the hand-back notes kept outside this checkout stopped: "+termsafe.Sanitize(fsutil.RedactHome(err.Error()))+
				"; the notes not taken in are kept, and the next `abcd drain` tries them again")
		}
	}
	if origin == nil && !started {
		return taken, strings.Join(lines, "; "), left
	}
	cleared, _, err := clearHandBackNotes(repoRoot, notes, plan, origin)
	if err != nil {
		lines = append(lines, "the hand-back notes kept outside this checkout were not cleared: "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	if cleared != "" {
		lines = append(lines, termsafe.Sanitize(cleared))
	}
	return taken, strings.Join(lines, "; "), left
}

// takenInClause is what a refused move says of the notes it took in before the
// refusal, "" when it took none: their issues, written in this checkout, and
// which notes were removed and which, not removed, are kept.
func takenInClause(taken []DrainRoute) string {
	if len(taken) == 0 {
		return ""
	}
	var ids, removed, kept []string
	for _, r := range taken {
		ids = append(ids, r.Issue)
		if strings.Contains(r.Wrote, noteKeptWrote) {
			kept = append(kept, r.Issue)
		} else {
			removed = append(removed, r.Issue)
		}
	}
	s := fmt.Sprintf("before refusing, this move took in %d hand-back %s a drive kept outside this checkout (%s), writing %s in this checkout",
		len(taken), notesNoun(len(taken)), strings.Join(ids, ", "), plural(len(taken), "its record", "their records"))
	switch {
	case len(kept) == 0:
		s += fmt.Sprintf(", and removed %s", plural(len(taken), "the note", "the notes"))
	case len(removed) == 0:
		s += fmt.Sprintf("; %s could not be removed and %s kept", plural(len(kept), "the note", "the notes"), plural(len(kept), "is", "are"))
	default:
		s += fmt.Sprintf("; the %s of %s %s removed, and that of %s could not be and is kept",
			notesNoun(len(removed)), strings.Join(removed, ", "), plural(len(removed), "is", "are"), strings.Join(kept, ", "))
	}
	return s
}

// withTakenIn is err with takenInClause(taken) added to what it says, and,
// for a refusal, to what it wrote (takenInWrote).
func withTakenIn(err error, taken []DrainRoute) error {
	clause := takenInClause(taken)
	if err == nil || clause == "" {
		return err
	}
	if r, ok := AsRefusal(err); ok {
		r.Reason += "; " + clause
		takenInWrote(r, taken)
		return err
	}
	return fmt.Errorf("%w; %s", err, clause)
}

// takenInWrote adds to r's Wrote the records the take-in wrote before r, so
// the refusal's line and its JSON say the checkout changed: it never reads
// "nothing written" over a promotion or a marker made.
func takenInWrote(r *Refusal, taken []DrainRoute) {
	if len(taken) == 0 {
		return
	}
	ids := make([]string, 0, len(taken))
	for _, t := range taken {
		ids = append(ids, t.Issue)
	}
	w := fmt.Sprintf("took in the hand-back %s of %s a drive kept outside this checkout: %s in this checkout, written by the take-in where %s not already there",
		notesNoun(len(taken)), strings.Join(ids, ", "), plural(len(taken), "its promotion or marker stands", "their promotions or markers stand"), plural(len(taken), "it was", "they were"))
	if r.Wrote != "" {
		w = r.Wrote + "; " + w
	}
	r.Wrote = w
}
