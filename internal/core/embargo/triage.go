package embargo

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/dryrun"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// TechnicalFacilitator is the --by an agent records a verdict under while
// facilitator.mode resolves to auto (dcn-2612111730178396): under auto the
// triage verdict is the technical facilitator's, and an agent takes it,
// recorded under this name so the store says it was not a person's. Off auto
// the name is refused, waiting on the person (embargo/not-on-auto): the
// verdict stays theirs. A person's own name is taken in either mode.
//
// A report from outside the project is the person's to judge in either mode
// (adr-2612241302351648, rule 5). Nothing here tells one apart yet, so the
// name is taken on it under auto; spc-2612241812552429 step 3 builds that
// refusal, and until then the command page holds the rule.
//
// The refusal is a mistake filter, not a boundary: --by is free text, so an
// agent that writes a person's name is not stopped by it. It catches the
// obvious spellings of the name (IsFacilitatorName), never every one.
const TechnicalFacilitator = "technical-facilitator"

// IsFacilitatorName reports whether by is an obvious spelling of
// TechnicalFacilitator: any case, with spaces, hyphens, underscores or dots
// between the words, or a leading "the". The initials are not taken: a
// person whose initials they are would otherwise have their verdict recorded
// as the technical facilitator's.
func IsFacilitatorName(by string) bool {
	var b strings.Builder
	for _, r := range strings.ToLower(by) {
		if r >= 'a' && r <= 'z' {
			b.WriteRune(r)
		}
	}
	key := strings.TrimPrefix(b.String(), "the")
	return key == "technicalfacilitator"
}

// TriageRequest records one verdict on one advisory the store holds. Target
// is the private record's iss-N or the advisory's GHSA id. By names who
// decided (free text: the store is private). Reason is the why of
// not-a-vulnerability and public-track, optional for vulnerability;
// not-abcds takes ExistsWithout and CannotHelp instead, the two halves of
// abcd-fixes-what-it-adds. Now is the clock; nil is the system clock. The
// decision time is never typed.
type TriageRequest struct {
	Home          string
	RepoRoot      string
	Target        string
	Verdict       string
	By            string
	Reason        string
	ExistsWithout string
	CannotHelp    string
	// FacilitatorAuto is whether facilitator.mode resolves to auto for the
	// repository, as the front door reads it; only then is By taken as
	// TechnicalFacilitator.
	FacilitatorAuto bool
	Now             func() time.Time
}

// TriageResult is the verdict recorded. Draft is the closing text drafted for
// a verdict that ends the private track, as written to DraftPath;
// CaptureCommand is the command a public-track verdict hands the person to run
// in the public checkout.
type TriageResult struct {
	GHSAID         string    `json:"ghsa_id"`
	IssueID        string    `json:"issue_id"`
	Verdict        string    `json:"verdict"`
	DecidedBy      string    `json:"decided_by"`
	DecidedAt      time.Time `json:"decided_at"`
	Reason         string    `json:"reason,omitempty"`
	RecordStatus   string    `json:"record_status"`
	Draft          string    `json:"draft,omitempty"`
	DraftPath      string    `json:"draft_path,omitempty"`
	CaptureCommand string    `json:"capture_command,omitempty"`
	// Redacted is the number of spans the moved record was written without;
	// on a dry run, would be.
	Redacted int `json:"redacted,omitempty"`
}

// findAdvisory is the index of the entry target names: the private record's
// iss-N, or the advisory's GHSA id in any case. The refusal does not repeat
// the target.
func findAdvisory(st State, target string) (int, error) {
	t := strings.TrimSpace(target)
	for i, a := range st.Advisories {
		if a.IssueID == t || strings.EqualFold(a.GHSAID, t) {
			return i, nil
		}
	}
	return 0, refuse("the embargo store holds no advisory by that id", "name a private record's iss-N or its advisory's GHSA id, as `abcd embargo intake` listed them")
}

// recordStatus is the status folder of a private record in the store, "" when
// the store holds no such record.
func (s Store) recordStatus(issID string) string {
	for _, status := range issueschema.StatusDirs {
		dir := filepath.Join(s.Root, filepath.FromSlash(ledgerRel), status)
		for _, pattern := range []string{issID + "-*.md", issID + ".md"} {
			if m, _ := filepath.Glob(filepath.Join(dir, pattern)); len(m) > 0 {
				return status
			}
		}
	}
	return ""
}

// notAbcdsReason is the reason the state keeps for a "not abcd's" verdict, its
// two halves made one.
func notAbcdsReason(exists, cannot string) string {
	return "it would exist without abcd: " + exists + "; abcd cannot help without changing how the repository works: " + cannot
}

// triageFields validates a request against its verdict and returns the
// reason the state keeps. It touches nothing, so every refusal it makes
// writes nothing.
func triageFields(req TriageRequest) (reason string, err error) {
	by := strings.TrimSpace(req.By)
	why := strings.TrimSpace(req.Reason)
	switch req.Verdict {
	case VerdictVulnerability:
	case VerdictNotAbcds:
		exists, cannot := strings.TrimSpace(req.ExistsWithout), strings.TrimSpace(req.CannotHelp)
		if exists == "" || cannot == "" {
			return "", refuse(`a "not abcd's" verdict needs both halves of its reason: why the problem would exist without abcd, `+
				"and why abcd cannot help without changing how the repository works; nothing was written",
				`pass --exists-without "<why>" and --cannot-help "<why>"`)
		}
		why = notAbcdsReason(exists, cannot)
	case VerdictNotAVulnerability, VerdictPublicTrack:
		if why == "" {
			return "", refuse("a "+req.Verdict+" verdict needs its reason; nothing was written", `pass --reason "<why>"`)
		}
	default:
		return "", refuse("the verdict is not one of "+strings.Join(Verdicts, ", ")+"; nothing was written", "name one of the four verdicts")
	}
	if by == "" {
		return "", refuse("a verdict needs who decided it; nothing was written", `pass --by "<name>"`)
	}
	if IsFacilitatorName(by) && !req.FacilitatorAuto {
		return "", refusal.Wrap(refusal.EmbargoNotOnAuto, refuse("a verdict recorded as the technical facilitator's is an agent's, and the technical facilitator is not on auto, so the verdict is the person's; nothing was written",
			`ask the person for their verdict and pass --by "<their name>"`))
	}
	return why, nil
}

// Triage records a verdict on one advisory the store holds, with who decided
// it and when (from the clock). A second verdict replaces the first and keeps
// it in the entry's history. A verdict that ends the private track
// (not-abcds, not-a-vulnerability, public-track) moves the private record to
// wontfix/ in the store through the ledger's own code and drafts the
// explanation `abcd embargo close` posts on approval, and public-track also
// hands back the capture command for the public checkout.
//
// Every refusal writes nothing: the request is judged before the store is
// opened, and the store's facts before anything in it changes.
func Triage(req TriageRequest) (TriageResult, error) {
	return triage(req, nil)
}

// PlanTriage is Triage's dry run, `abcd embargo triage --dry-run`
// (iss-2611281623098395): every check Triage makes, on the same store and in
// the same order, so it refuses exactly as Triage would, and the plan of what
// Triage would write — the private record's move to wontfix/ with each file
// its links repoint, the closing draft written or removed, and the saved
// state — with nothing written. Each path is absolute, shown home-relative
// where it can be, since the store is no checkout. The verdict stays the
// person's: the plan only shows what recording it would do.
func PlanTriage(req TriageRequest) (TriageResult, dryrun.Plan, error) {
	var p dryrun.Plan
	res, err := triage(req, &p)
	if err != nil {
		return TriageResult{}, dryrun.Plan{}, err
	}
	return res, p, nil
}

// storeWrite is w, planned relative to the store's root, as the absolute path
// it names, home-relative where it can be.
func storeWrite(root string, w dryrun.Write) dryrun.Write {
	abs := func(rel string) string {
		if rel == "" {
			return ""
		}
		return fsutil.RedactHome(filepath.Join(root, filepath.FromSlash(rel)))
	}
	w.Path, w.From = abs(w.Path), abs(w.From)
	return w
}

// triageBy is who decided as the store records it: the name given, trimmed,
// and the technical facilitator's in its one spelling.
func triageBy(by string) string {
	by = strings.TrimSpace(by)
	if IsFacilitatorName(by) {
		return TechnicalFacilitator
	}
	return by
}

func triage(req TriageRequest, p *dryrun.Plan) (_ TriageResult, err error) {
	reason, err := triageFields(req)
	if err != nil {
		return TriageResult{}, err
	}
	now := clock(req.Now)
	by := triageBy(req.By)

	s, st, err := openExisting(req.Home, req.RepoRoot)
	if err != nil {
		return TriageResult{}, err
	}
	i, err := findAdvisory(st, req.Target)
	if err != nil {
		return TriageResult{}, err
	}
	a := st.Advisories[i]
	if a.ClosedAt != nil || a.PublishedAt != nil {
		return TriageResult{}, refuse("this advisory is already closed or published on GitHub, so it takes no new verdict; nothing was written",
			"what follows on GitHub is the person's")
	}
	status := s.recordStatus(a.IssueID)
	switch {
	case status == "":
		return TriageResult{}, refuse("the embargo store does not hold the private record linked to this advisory; nothing was written",
			"restore the record into the store's ledger, then run it again")
	case req.Verdict == VerdictVulnerability && status != string(capture.StateOpen):
		return TriageResult{}, refuse("an earlier verdict moved this advisory's private record to "+status+"/, and the ledger has no reopen; nothing was written",
			"where whoever gave that verdict wants it changed, move the record back to open/ in the store by hand, then run it again")
	case req.Verdict != VerdictVulnerability && status == string(capture.StateResolved):
		return TriageResult{}, refuse("this advisory's private record is resolved/; nothing was written", "its fix is recorded, so it takes no closing verdict")
	}

	draft := ""
	if endsPrivateTrack(&req.Verdict) {
		draft = closingDraft(req.Verdict, reason, strings.TrimSpace(req.ExistsWithout), strings.TrimSpace(req.CannotHelp))
	}
	// The draft as the saved verdict left it, put back if the state cannot
	// be saved, so a verdict and its closing text never part.
	prevDraft, hadDraft := s.keptDraft(a.GHSAID)

	// The spans the moved record was written without; none where no record moves.
	redacted := 0
	// A failure after the move says the count: a later triage finds the record
	// moved and counts nothing of it.
	defer func() {
		if redacted > 0 {
			err = saidReplaced(err, []string{replacedIn(a.IssueID, redacted)})
		}
	}()
	if req.Verdict != VerdictVulnerability && status == string(capture.StateOpen) {
		note := map[string]string{
			VerdictNotAbcds:          "not abcd's: " + reason,
			VerdictNotAVulnerability: "not a vulnerability: " + reason,
			VerdictPublicTrack:       publicTrackPrefix + reason,
		}[req.Verdict]
		wf := capture.WontfixRequest{RepoRoot: s.Root, ID: a.IssueID, Reason: note}
		if p != nil {
			moved, wp, err := capture.PlanWontfix(wf)
			if err != nil {
				return TriageResult{}, refuse("the private record could not be moved to wontfix/ in the store: "+err.Error(),
					"settle what it reports, then run it again")
			}
			for _, w := range wp.Writes {
				p.Writes = append(p.Writes, storeWrite(s.Root, w))
			}
			planned := plannedTriage(s, a, req, p, reason, draft, hadDraft, string(capture.StateWontfix), now, by)
			planned.Redacted = moved.Redacted
			return planned, nil
		}
		moved, err := capture.Wontfix(wf)
		redacted = moved.Redacted
		if err != nil {
			return TriageResult{}, refuse("the private record could not be moved to wontfix/ in the store: "+err.Error(),
				"settle what it reports, then run it again")
		}
		// The move keeps the record's mode; it is closed all the same, so a
		// record widened before the move is not left open after it.
		if err := os.Chmod(filepath.Join(s.Root, filepath.FromSlash(moved.Path)), recordMode); err != nil {
			return TriageResult{}, refuse("the private record was moved to wontfix/ in the store, but could not be closed to other accounts",
				"run `chmod -R go-rwx` on the store; then whoever gave the verdict records it again")
		}
		status = string(capture.StateWontfix)
	}
	if p != nil {
		return plannedTriage(s, a, req, p, reason, draft, hadDraft, status, now, by), nil
	}
	if draft != "" {
		if err := s.writeDraft(a.GHSAID, draft); err != nil {
			return TriageResult{}, err
		}
	}

	if req.Verdict == VerdictPublicTrack {
		reason = publicTrackPrefix + reason
	}
	if a.Verdict != nil {
		h := HistoryEntry{Verdict: *a.Verdict, DecidedAt: now}
		if a.DecidedBy != nil {
			h.DecidedBy = *a.DecidedBy
		}
		if a.DecidedAt != nil {
			h.DecidedAt = *a.DecidedAt
		}
		if a.Reason != nil {
			h.Reason = *a.Reason
		}
		a.History = append(a.History, h)
	}
	verdict := req.Verdict
	a.Verdict, a.DecidedBy, a.DecidedAt = &verdict, &by, &now
	a.Reason = nil
	if reason != "" {
		a.Reason = &reason
	}
	st.Advisories[i] = a
	if err := s.SaveState(st); err != nil {
		if draft != "" {
			if rerr := s.restoreDraft(a.GHSAID, prevDraft, hadDraft); rerr != nil {
				return TriageResult{}, fmt.Errorf("embargo: the verdict could not be saved (%w), and the closing draft could not be put back as it was: "+
					"once the store is writable, whoever gave the verdict records it again with `abcd embargo triage`", err)
			}
		}
		return TriageResult{}, err
	}
	// A verdict that drafts nothing drops a stale draft only once it is
	// saved: dropped before, a failed save would leave the earlier verdict
	// without its text.
	if draft == "" {
		if err := s.removeDraft(a.GHSAID); err != nil {
			return TriageResult{}, refuse("the verdict was recorded, but the earlier verdict's closing draft could not be removed from the store",
				"check the store's permissions; then whoever gave the verdict records it again")
		}
	}

	res := TriageResult{GHSAID: a.GHSAID, IssueID: a.IssueID, Verdict: verdict, DecidedBy: by, DecidedAt: now,
		Reason: reason, RecordStatus: status, Draft: draft, Redacted: redacted}
	if draft != "" {
		res.DraftPath = s.draftPath(a.GHSAID)
	}
	if verdict == VerdictPublicTrack {
		res.CaptureCommand = publicCaptureCommand(a.Severity)
	}
	return res, nil
}

// plannedTriage adds to p what Triage writes after the record's move — the
// closing draft written, or a stale one removed, and the state saved with the
// verdict — and returns the result Triage would return, the record standing
// in status.
func plannedTriage(s Store, a Advisory, req TriageRequest, p *dryrun.Plan, reason, draft string, hadDraft bool, status string, now time.Time, by string) TriageResult {
	draftAt := fsutil.RedactHome(s.draftPath(a.GHSAID))
	switch {
	case draft != "":
		action := dryrun.Create
		if hadDraft {
			action = dryrun.Replace
		}
		p.Writes = append(p.Writes, dryrun.Write{Path: draftAt, Action: action, Bytes: len(draft), Content: []byte(draft)})
	case hadDraft:
		p.Writes = append(p.Writes, dryrun.Write{Path: draftAt, Action: dryrun.Delete})
	}
	p.Writes = append(p.Writes, dryrun.Write{Path: fsutil.RedactHome(filepath.Join(s.Root, filepath.FromSlash(StateRel))),
		Action: dryrun.Replace, Pending: "the verdict, with who decided it and the clock's time at the write"})
	if req.Verdict == VerdictPublicTrack {
		reason = publicTrackPrefix + reason
	}
	res := TriageResult{GHSAID: a.GHSAID, IssueID: a.IssueID, Verdict: req.Verdict, DecidedBy: by, DecidedAt: now,
		Reason: reason, RecordStatus: status, Draft: draft}
	if draft != "" {
		res.DraftPath = s.draftPath(a.GHSAID)
	}
	if req.Verdict == VerdictPublicTrack {
		res.CaptureCommand = publicCaptureCommand(a.Severity)
	}
	return res
}

// publicCaptureCommand is the capture the person runs in the public checkout
// for an advisory moved to the public track. It carries the severity and
// nothing of the advisory: the finding is written in the person's own words,
// since the advisory itself stays private on GitHub and its id and title stay
// under the outbound check.
func publicCaptureCommand(severity string) string {
	return "abcd capture --severity " + severity + " --category security --source user-observation " +
		`--found-during "embargo triage: moved to the public track" ` +
		`--remedy "<the fix you propose>" "<the finding, in your own words>"`
}
