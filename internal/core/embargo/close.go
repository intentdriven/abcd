package embargo

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/banlist"
	"github.com/intentdriven/abcd/internal/core/refusal"
)

// CloseRequest closes one advisory on GitHub with the explanation its verdict
// drafted. Without Approve it only shows the text and its digest;
// with Approve equal to that digest it closes the advisory. While
// facilitator.mode is not auto a host passes Approve only after the person, in
// that session, has seen the text and said yes to it (adr-2610120558328615,
// decision 4). Under auto the session passes it itself for an advisory judged
// not-a-vulnerability, and no other (dcn-2612161202217130,
// dcn-2612251306097571), after the steps of the Close section of
// commands/embargo.md, and not where a step would mean opening an outsider's
// report (adr-2612241302351648). Nothing here reads the mode. Now is the
// clock; nil is the system clock.
type CloseRequest struct {
	Home     string
	RepoRoot string
	Target   string
	Approve  string
	Now      func() time.Time
}

// CloseResult is what a close showed and did. Text is exactly the explanation
// that is posted, Digest the approval it takes, and ApproveWith the command
// that gives it. Closed and ClosedAt report a close GitHub confirmed.
// Reconciled reports that GitHub already held the advisory closed, so nothing
// was sent and closed_at was recorded from that; TextHeld then says whether
// its description begins with the drafted text.
type CloseResult struct {
	GHSAID      string     `json:"ghsa_id"`
	IssueID     string     `json:"issue_id"`
	Verdict     string     `json:"verdict"`
	ForgeState  string     `json:"forge_state"`
	Text        string     `json:"text"`
	Digest      string     `json:"digest"`
	ApproveWith string     `json:"approve_with"`
	Closed      bool       `json:"closed"`
	ClosedAt    *time.Time `json:"closed_at,omitempty"`
	Reconciled  bool       `json:"reconciled,omitempty"`
	TextHeld    *bool      `json:"text_held,omitempty"`
}

// CloseFailedError is a close GitHub accepted but whose read-back does not
// confirm it: the advisory is not closed, or its description does not carry
// the approved text where it was placed. closed_at is not recorded.
type CloseFailedError struct {
	StateHeld bool
	TextHeld  bool
	Reason    string
}

func (e *CloseFailedError) Error() string {
	var halves []string
	if !e.StateHeld {
		halves = append(halves, "its state is not closed")
	}
	if !e.TextHeld {
		halves = append(halves, "its description does not carry the approved text where it was placed")
	}
	if e.Reason != "" {
		halves = append(halves, e.Reason)
	}
	return "embargo: the close was sent, but reading the advisory back does not confirm it: " + strings.Join(halves, ", and ") +
		"; closed_at was not recorded (the person looks at the advisory on GitHub; then run `abcd embargo close` again: " +
		"if GitHub reports it closed, that records closed_at and sends nothing)"
}

// placement is where the approved explanation goes in the advisory's
// description. GitHub's REST API offers no comment on a repository advisory,
// so the explanation is posted in the description itself, and the reporter's
// text is kept whole beside it under a separator line.
type placement int

const (
	placeAtTop placement = iota
	placeAtBottom
)

// closingPlacement is the one switch for that placement. At the top is the
// spec's design and is pending the product thinker's confirmation
// (2026-10-12); a different placement is this one line.
const closingPlacement = placeAtTop

// closingSeparator divides the explanation from the reporter's text.
const closingSeparator = "\n\n---\n\n"

// composeClosedDescription is the description a close posts: the approved
// explanation and the reporter's original, whole, placed by closingPlacement.
func composeClosedDescription(approved, original string) string {
	a := strings.TrimRight(approved, " \t\r\n")
	if strings.TrimSpace(original) == "" {
		return a
	}
	if closingPlacement == placeAtBottom {
		return original + closingSeparator + a
	}
	return a + closingSeparator + original
}

// approvedTextHeld is composeClosedDescription's read-back: whether desc, as
// GitHub returns it, carries the approved text where closingPlacement put it.
// Line endings are compared as line feeds, since a forge may store either.
func approvedTextHeld(desc, approved string) bool {
	d := strings.ReplaceAll(desc, "\r\n", "\n")
	a := strings.TrimRight(strings.ReplaceAll(approved, "\r\n", "\n"), " \t\n")
	if a == "" {
		return false
	}
	if closingPlacement == placeAtBottom {
		return strings.HasSuffix(strings.TrimRight(d, " \t\n"), a)
	}
	return strings.HasPrefix(d, a)
}

// closeDigest binds an approval to the advisory, the exact bytes of the text
// shown, and the description as read: SHA-256 over the advisory id, the text,
// and the description's own SHA-256. A draft edited since, an advisory edited
// on GitHub since, or another advisory's text each yield another digest.
func closeDigest(ghsa, text, description string) string {
	d := sha256.Sum256([]byte(description))
	h := sha256.New()
	h.Write([]byte(ghsa))
	h.Write([]byte{0})
	h.Write([]byte(text))
	h.Write([]byte{0})
	h.Write(d[:])
	return hex.EncodeToString(h.Sum(nil))
}

// Close shows, and on approval posts, the closing explanation of an advisory
// whose verdict ends its private track (endsPrivateTrack: not-abcds,
// not-a-vulnerability or public-track) and which is neither closed nor
// published. Without approval the only request is one read of the
// advisory. With it, the draft and the advisory are read again and the digest
// recomputed; any difference refuses with nothing sent. On a match one PATCH
// sets the advisory closed with the composed description, and a read-back must
// show it closed with the approved text in place before closed_at is stamped.
// An advisory GitHub already reports closed or published is not updated: its
// closed_at or published_at is recorded from what GitHub reports, so a close
// whose read-back or save failed is completed by running close again.
//
// The text is scanned before it is shown, with the outbound scanner, the
// private-names layer, and every other advisory still under embargo: the
// advisory stays private after closing, but its reporter reads the text.
func Close(req CloseRequest) (CloseResult, error) {
	s, st, err := openExisting(req.Home, req.RepoRoot)
	if err != nil {
		return CloseResult{}, err
	}
	i, err := findAdvisory(st, req.Target)
	if err != nil {
		return CloseResult{}, err
	}
	a := st.Advisories[i]
	switch {
	case a.ClosedAt != nil || a.PublishedAt != nil:
		return CloseResult{}, refuse("this advisory is already closed or published; nothing was sent", "there is nothing left to close")
	case !endsPrivateTrack(a.Verdict):
		return CloseResult{}, refuse("only an advisory whose verdict is not-abcds, not-a-vulnerability or public-track is closed, and this one's verdict is not; nothing was sent",
			"an advisory with no verdict takes one with `abcd embargo triage`; a recorded verdict is changed only by whoever gave it")
	case st.Repo == "":
		return CloseResult{}, refusal.Wrap(refusal.EmbargoMissingStore,
			refuse("the embargo store does not name its repository; nothing was sent", "run `abcd embargo intake` once, then run it again"))
	}
	text, err := s.closingText(a)
	if err != nil {
		return CloseResult{}, err
	}
	if err := scanClosingText(s.Checkout, text, closingFixed(a, text), closingDenySet(st, a.GHSAID, s.Root)); err != nil {
		return CloseResult{}, err
	}

	remote, err := getAdvisory(s.Checkout, st.Repo, a.GHSAID)
	if err != nil {
		return CloseResult{}, err
	}
	// An end GitHub already holds is recorded from GitHub's own timestamp,
	// as intake and the publication plan record it, and never stamped with
	// the clock's time: one GitHub gives no time for refuses, recording
	// nothing.
	var ended time.Time
	if remote.State == "closed" || remote.State == "published" {
		v := remote.endedAt()
		if v == nil || strings.TrimSpace(*v) == "" {
			return CloseResult{}, refuse("GitHub reports this advisory "+remote.State+" but gives no "+remote.State+"_at; nothing was sent or recorded",
				"run `abcd embargo close` again once GitHub shows the advisory's "+remote.State+"_at")
		}
		at, ok := forgeTime(*v, clock(req.Now))
		if !ok {
			return CloseResult{}, refuse("GitHub reports this advisory "+remote.State+" with a "+remote.State+"_at that is not a time this abcd reads, or one more than five minutes later than this machine's clock; nothing was sent or recorded",
				"check this machine's clock and run `abcd embargo close` again; if GitHub's "+remote.State+"_at is not an RFC 3339 time, run it with a newer abcd, or report it")
		}
		ended = at
	}
	switch remote.State {
	case "triage", "draft":
	case "closed":
		// A close sent before whose read-back or save failed, or one made
		// on GitHub by hand: record what GitHub reports, and send nothing.
		recordForgeEnd(&st.Advisories[i], "closed", ended)
		if err := s.SaveState(st); err != nil {
			return CloseResult{}, fmt.Errorf("embargo: GitHub reports this advisory closed, but its closed_at could not be recorded (nothing was sent): %w", err)
		}
		held := approvedTextHeld(remote.description(), text)
		return CloseResult{GHSAID: a.GHSAID, IssueID: a.IssueID, Verdict: *a.Verdict, ForgeState: "closed", Text: text,
			Closed: true, ClosedAt: &ended, Reconciled: true, TextHeld: &held}, nil
	case "published":
		recordForgeEnd(&st.Advisories[i], "published", ended)
		if err := s.SaveState(st); err != nil {
			return CloseResult{}, fmt.Errorf("embargo: GitHub reports this advisory published, so it is not closed, but its published_at could not be recorded (nothing was sent): %w", err)
		}
		return CloseResult{}, refuse("GitHub reports this advisory published, so it is not closed; nothing was sent, and its published_at is recorded from that",
			"there is nothing left to close")
	default:
		return CloseResult{}, refuse("GitHub reports this advisory in a state this abcd does not know, so it is not closed; nothing was sent",
			"the person looks at the advisory on GitHub; then run it again with a newer abcd, or report it")
	}
	digest := closeDigest(a.GHSAID, text, remote.description())
	res := CloseResult{GHSAID: a.GHSAID, IssueID: a.IssueID, Verdict: *a.Verdict, ForgeState: remote.State,
		Text: text, Digest: digest, ApproveWith: "abcd embargo close " + a.GHSAID + " --approve " + digest}
	if req.Approve == "" {
		return res, nil
	}
	if req.Approve != digest {
		return CloseResult{}, refuse("the approval is not for the text that would be posted now (the draft or the advisory changed since, or it was given for another text); nothing was sent",
			"run it again without --approve to see the current text and its digest")
	}

	body, err := json.Marshal(map[string]string{"state": "closed", "description": composeClosedDescription(text, remote.description())})
	if err != nil {
		return CloseResult{}, err
	}
	if err := patchAdvisory(s.Checkout, st.Repo, a.GHSAID, body); err != nil {
		return CloseResult{}, err
	}
	back, err := getAdvisory(s.Checkout, st.Repo, a.GHSAID)
	if err != nil {
		return CloseResult{}, &CloseFailedError{Reason: "the advisory could not be read back"}
	}
	stateHeld, textHeld := back.State == "closed", approvedTextHeld(back.description(), text)
	if !stateHeld || !textHeld {
		return CloseResult{}, &CloseFailedError{StateHeld: stateHeld, TextHeld: textHeld}
	}

	now := clock(req.Now)
	recordForgeEnd(&st.Advisories[i], "closed", now)
	if err := s.SaveState(st); err != nil {
		return CloseResult{}, fmt.Errorf("embargo: the advisory is closed on GitHub, but its closed_at could not be recorded "+
			"(run `abcd embargo close` again once the store is writable: it reads the advisory closed and records closed_at, sending nothing): %w", err)
	}
	res.ForgeState, res.Closed, res.ClosedAt = "closed", true, &now
	return res, nil
}

// forgeStateWord is a GitHub state as a refusal may print it: one of the
// states this abcd knows, or a neutral word for any other.
func forgeStateWord(state string) string {
	for _, s := range ForgeStates {
		if s == state {
			return state
		}
	}
	return "in a state this abcd does not know"
}

// scanClosingText refuses a closing text that carries what its reader must
// not see (scanOutbound), or anything in deny (closingDenySet): another
// advisory still under embargo, since the reporter of one advisory must not
// learn of another, the store's location on this machine, or a private
// record id the store holds. A match of deny that lies wholly within one of
// fixed, abcd's own words (closingFixed), refuses nothing. The refusal names
// the kind and the line, never the match.
func scanClosingText(checkout, text string, fixed []span, deny denySet) error {
	f, err := scanOutbound(checkout, "the closing text", text, false)
	if err != nil {
		return err
	}
	remedy := "whoever gave the verdict records it again with `abcd embargo triage`, in words that do not carry it; " +
		"where a person gave it, their verdict and reason stay as they are until they do"
	if f == nil {
		m := slices.DeleteFunc(deny.matches(text), func(sp span) bool {
			return slices.ContainsFunc(fixed, func(f span) bool { return f.start <= sp.start && sp.end <= f.end })
		})
		if len(m) > 0 {
			what := "another advisory still under embargo"
			switch m[0].kind {
			case KindStorePath:
				what = "where this machine keeps the embargo store"
			case kindPrivateRecordID:
				what = "a private record the embargo store holds"
			}
			return refuse(fmt.Sprintf("the closing text names %s (%s on line %d), which its reader must not see; nothing was shown or sent",
				what, m[0].kind, strings.Count(text[:m[0].start], "\n")+1), remedy)
		}
		return nil
	}
	if f.kind == kindPrivateName {
		return refuse(fmt.Sprintf("the closing text carries a name the private-names layer bans on line %d; nothing was shown or sent", f.line), remedy)
	}
	return refuse(fmt.Sprintf("the closing text carries a %s on line %d, which its reader must not see; nothing was shown or sent", f.kind, f.line), remedy)
}

// kindPrivateName is the kind scanOutbound reports for a name the
// private-names layer bans.
const kindPrivateName = "private_name"

// textFinding is the first thing scanOutbound found: its kind and line,
// never the match.
type textFinding struct {
	kind string
	line int
}

// scanOutbound finds the first thing in a text bound for a reader outside
// this machine that the reader must not see: a hard-fail finding of the
// outbound scanner (a token, a key, the caller's own home or identity), any
// token whatever its severity, a harness leak, with otherHome another
// account's home path, or a name the private-names layer bans, in this
// checkout or in the primary checkout it inherits from. A scanner or a
// private-names layer that cannot judge is a refusal, worded with label: a
// text nobody could check is not shown as checked.
func scanOutbound(checkout, label, text string, otherHome bool) (*textFinding, error) {
	sc, err := scanner.New(checkout)
	if err != nil {
		return nil, refuse(label+" could not be checked: the scanner could not be built", "settle the scanner's configuration, then run it again")
	}
	if setting := sc.IdentityUnmatchable(); setting != "" {
		return nil, refuse(label+" could not be checked: "+scanner.IdentityUnmatchableReason(setting),
			scanner.IdentityUnmatchableRemedy(setting)+", then run it again")
	}
	if degraded, _ := sc.Unavailable(); degraded {
		return nil, refuse(label+" could not be checked: the scanner's configuration is degraded", "settle .abcd/config/pii.json, then run it again")
	}
	for _, f := range sc.ScanText(text, "outbound text") {
		if f.Severity == scanner.SeverityHardFail || scanner.IsTokenKind(f.Kind) || scanner.IsHarnessLeakKind(f.Kind) ||
			(otherHome && f.Kind == kindHomePathOther) {
			return &textFinding{kind: f.Kind, line: f.Line}, nil
		}
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i := range lines {
		lines[i] = strings.ReplaceAll(lines[i], "\r", " ")
	}
	roots := []string{checkout}
	if primary, ok := banlist.PrimaryWorktreeRoot(checkout); ok {
		roots = append(roots, primary)
	}
	for _, root := range roots {
		hits, err := banlist.MatchPrivate(root, lines)
		if err != nil {
			return nil, refuse(label+" could not be checked against the private-names layer, which cannot be read",
				"settle `abcd banlist`'s report, then run it again")
		}
		for n, hit := range hits {
			if hit {
				return &textFinding{kind: kindPrivateName, line: n + 1}, nil
			}
		}
	}
	return nil, nil
}

// kindHomePathOther is the scanner's kind for another account's home path,
// which it rates a warning: harmless in a local report, a disclosure in an
// advisory published to everyone.
const kindHomePathOther = "home_path_other"
