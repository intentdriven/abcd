package capture

import (
	"fmt"

	"github.com/intentdriven/abcd/internal/core/issueschema"
)

// handedback.go is what a drive's hand-back needs, on the issue
// (iss-2612100701545475; dcn-2612100722567241). A drive keeps its records
// outside the checkout (itd-2611141610201875 decision 2), so it writes each
// hand-back as a note in the account's own store, and a person's next drain
// folds the note into the issue: a judgement's question as decision_needed:
// (decisionneeded.go), and every other kind's need as `handed_back:`, one
// line saying what a person must look at, or the stage a lane stopped at, its
// refusal and the run's log command. It is a record of the need, not the
// drain's classification: the eligibility rule does not read it.

// HandedBackRequest writes the hand-back's need onto one open record.
type HandedBackRequest struct {
	RepoRoot   string
	IssuesRoot string
	ID         string
	// Need is what the hand-back needs, as the drain's take-in composed it.
	// Whitespace runs, line breaks included, are folded to single spaces,
	// since the field is one line.
	Need string
}

// HandedBackResult reports the need written and any it replaced, so a
// replacement is never silent. Unchanged is true when the record already
// carried this need, and nothing was written. The record stays in open/.
type HandedBackResult struct {
	ID        string `json:"id"`
	Path      string `json:"path"`
	Status    State  `json:"status"`
	Need      string `json:"need"`
	Previous  string `json:"previous,omitempty"`
	Unchanged bool   `json:"unchanged,omitempty"`
	Redacted  int    `json:"redacted,omitempty"`
	Degraded  string `json:"redaction_degraded,omitempty"`
}

// MarkHandedBack writes or replaces the `handed_back:` of an open record, and
// changes nothing else in it. It refuses, with nothing written, a malformed
// id, an empty need, and a record that is not open. A record already carrying
// this need is left as it is (Unchanged), so a note taken in again after a
// killed call writes nothing twice.
func MarkHandedBack(req HandedBackRequest) (HandedBackResult, error) {
	repoRoot, issuesRoot, err := resolveRoots(req.RepoRoot, req.IssuesRoot)
	if err != nil {
		return HandedBackResult{}, err
	}
	if !reIssID.MatchString(req.ID) {
		return HandedBackResult{}, refused(fmt.Errorf("handed_back: invalid iss-N identifier: %q; nothing written", req.ID))
	}
	need, redacted, degraded, err := decisionQuestion(repoRoot, req.Need)
	if err != nil {
		return HandedBackResult{}, err
	}
	if need == "" {
		return HandedBackResult{}, refused(fmt.Errorf("handed_back: the need is empty — state what the hand-back needs, one line; nothing written"))
	}
	path, previous, unchanged, err := setOneLine(repoRoot, issuesRoot, req.ID, issueschema.HandedBackKey, need, "the hand-back's need")
	if err != nil {
		return HandedBackResult{}, err
	}
	return HandedBackResult{ID: req.ID, Path: path, Status: StateOpen, Need: need, Previous: previous,
		Unchanged: unchanged, Redacted: redacted, Degraded: degraded}, nil
}

// HandedBackHolds reports whether this checkout's open record of id already
// carries need as MarkHandedBack would write it. It writes nothing; a record
// that is not open, or not held, does not hold it.
func HandedBackHolds(repoRoot, id, need string) (bool, error) {
	if !reIssID.MatchString(id) {
		return false, nil
	}
	want, _, _, err := decisionQuestion(repoRoot, need)
	if err != nil {
		return false, err
	}
	if want == "" {
		return false, nil
	}
	lr, err := List(ListRequest{RepoRoot: repoRoot, State: StateOpen})
	if err != nil {
		return false, err
	}
	for _, iss := range lr.Issues {
		if iss.ID == id {
			return iss.HandedBack == want, nil
		}
	}
	return false, nil
}
