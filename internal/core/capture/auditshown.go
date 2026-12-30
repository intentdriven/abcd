package capture

// auditshown.go holds an audit ingest's ledger moves to dry runs abcd draws
// itself (iss-2611281623098395). Which issues a verdict resolves or declines is
// not known until it is ingested, so no person can have run a preview of them.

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
// drawn before the first is made, and each is made only where its dry run,
// drawn again immediately before it, is the same, the earlier closures' own
// writes aside. A refusal leaves the closures already made on u, for the caller
// to put back.
func (u *auditUndo) closeShown(ids []string, move ledgerMove) error {
	shown := make([]*receipt.Shown, len(ids))
	for i, id := range ids {
		shown[i] = receipt.Show(u.repoRoot, func() (dryrun.Plan, error) {
			_, p, err := move.plan(id)
			return p, err
		})
	}
	afterAuditMovesShown()
	for i, id := range ids {
		if err := u.close(id, func() (TransitionResult, error) {
			if err := shown[i].Again(shown[:i]...); err != nil {
				return TransitionResult{}, err
			}
			return move.act(id)
		}); err != nil {
			return err
		}
	}
	return nil
}
