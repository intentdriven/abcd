package capture

// auditshown.go holds an audit ingest's ledger moves to dry runs abcd draws
// itself (iss-2611281623098395), as receipt.Shown draws and compares them.

import (
	"github.com/intentdriven/abcd/internal/core/dryrun"
	"github.com/intentdriven/abcd/internal/core/dryrun/receipt"
)

// afterAuditMovesShown runs once an audit ingest's ledger moves have their dry
// runs drawn and before the first is made; a test acts there.
var afterAuditMovesShown = func() {}

// ledgerMove is one closure of an open carrier: its dry run and the move.
type ledgerMove struct {
	plan func(id string) (TransitionResult, dryrun.Plan, error)
	act  func(id string) (TransitionResult, error)
}

// closeShown closes each carrier in ids by move. Every closure's dry run is
// drawn before the first is made, one that could not be drawn refuses them all,
// and each is made only where its dry run, drawn again immediately before it,
// is the same. A carrier another run has closed meanwhile is passed over, and
// what that run wrote is not the ingest's own. A refusal leaves the closures
// already made on u, for the caller to put back.
func (u *auditUndo) closeShown(ids []string, move ledgerMove) error {
	rr, ir, err := resolveRoots(u.repoRoot, "")
	if err != nil {
		return err
	}
	shown := make([]*receipt.Shown, len(ids))
	for i, id := range ids {
		shown[i] = receipt.Show(u.repoRoot, func() (dryrun.Plan, error) {
			res, p, err := move.plan(id)
			return p, receipt.Whole(err, res.RelinkError)
		})
	}
	for i, id := range ids {
		if err := shown[i].Undrawn(); err != nil {
			if src, _, rerr := openCarrier(rr, ir, id); rerr != nil || src != "" {
				return err
			}
		}
	}
	afterAuditMovesShown()
	var made []*receipt.Shown
	for i, id := range ids {
		if err := u.close(id, func() (TransitionResult, error) {
			if err := shown[i].Again(made...); err != nil {
				return TransitionResult{}, err
			}
			res, err := move.act(id)
			if err == nil {
				made = append(made, shown[i])
			}
			return res, err
		}); err != nil {
			return err
		}
	}
	return nil
}
