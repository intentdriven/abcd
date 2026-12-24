package capture

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/intentdriven/abcd/internal/core/intent"
)

// auditundo.go puts the ledger back after an audit ingest whose verdict is not
// recorded. The ledger is moved before the intent is written, since the flag
// names the issue, so a write that then fails would otherwise leave a check
// resolved, declined or filed for a verdict no record carries.

// auditUndo is what one ask of the ledger did: the record it filed and the
// carriers it closed.
type auditUndo struct {
	repoRoot string
	filed    string // repo-relative path of the filed record, "" when none
	filedID  string
	// flagged is the issue the record's flag named when a pass asked: it is
	// reopened only while a flag still names it.
	flagged string
	closed  []closedCarrier
}

// closedCarrier is one carrier's move out of open/: both paths, and the bytes
// it held while open.
type closedCarrier struct{ id, open, shut, body string }

// close runs one closure of the open carrier id and records how to reopen it.
// A carrier a concurrent ingest already closed is that ingest's, and is left
// as it is.
func (u *auditUndo) close(id string, act func() (TransitionResult, error)) error {
	rr, ir, err := resolveRoots(u.repoRoot, "")
	if err != nil {
		return err
	}
	src, body, err := openCarrier(rr, ir, id)
	if err != nil || src == "" {
		return err
	}
	res, err := act()
	if err != nil {
		// A concurrent ingest can close the carrier between the two, and the
		// closure then refuses in more words than one: whichever it says, a
		// carrier no longer open needs nothing of this ask.
		if now, _, rerr := openCarrier(rr, ir, id); rerr == nil && now == "" {
			return nil
		}
		return err
	}
	u.closed = append(u.closed, closedCarrier{id: id, open: src, shut: filepath.Join(ir, statusDirName[res.ToStatus], filepath.Base(src)), body: body})
	return nil
}

// openCarrier reads the carrier id's path and bytes under the ledger lock, so
// no move is seen half made; src is "" when it is no longer open.
func openCarrier(repoRoot, issuesRoot, id string) (src, body string, err error) {
	err = withLedgerLock(repoRoot, issuesRoot, func() error {
		p, status, err := findIssue(issuesRoot, id)
		if err != nil || status != StateOpen {
			return err
		}
		b, _, err := readWithChecksum(p)
		if err != nil {
			return err
		}
		src, body = p, b
		return nil
	})
	return src, body, err
}

// undo is the function that puts the ledger back, or nil when nothing moved.
func (u *auditUndo) undo() func() error {
	if u.filed == "" && len(u.closed) == 0 {
		return nil
	}
	return u.run
}

// run reopens every closed carrier, the last first, with the bytes it held and
// the links that named it, then removes the record this ask filed. It runs
// under the ledger and intent locks, as an ingest writes, and keeps what another
// ingest's recorded verdict rests on: where a flag names the filed record, it
// and all that was declined for it (intent.ErrAuditFlagNames), and an issue a
// pass resolved whose flag another pass has since cleared
// (intent.ErrAuditFlagCleared). The filed record stays as well unless every
// carrier it replaced is open again, so the check never ends up carried by
// nothing.
func (u *auditUndo) run() error {
	rr, ir, err := resolveRoots(u.repoRoot, "")
	if err != nil {
		return err
	}
	var (
		reopened []closedCarrier
		errs     []error
		kept     error
	)
	ledger := func(fn func() error) error { return withLedgerLock(rr, ir, fn) }
	err = intent.WithLedgerThenMintLock(rr, ledger, func() error {
		if u.filedID != "" {
			named, err := intent.AuditFlagNames(rr, u.filedID)
			if err != nil {
				return err
			}
			if named {
				kept = intent.ErrAuditFlagNames
				return nil
			}
		}
		for i := len(u.closed) - 1; i >= 0; i-- {
			c := u.closed[i]
			if u.flagged != "" && c.id == u.flagged {
				named, err := intent.AuditFlagNames(rr, c.id)
				if err != nil {
					return err
				}
				if !named {
					kept = intent.ErrAuditFlagCleared
					continue
				}
			}
			if _, err := os.Lstat(c.shut); errors.Is(err, fs.ErrNotExist) {
				if _, err := os.Lstat(c.open); err != nil {
					errs = append(errs, fmt.Errorf("%s is no longer where this ingest moved it, so it was not reopened", c.id))
				}
				continue
			}
			if err := commitReopen(rr, ir, c); err != nil {
				errs = append(errs, err)
				continue
			}
			reopened = append(reopened, c)
		}
		if u.filed != "" && len(errs) == 0 {
			return removeLedgerFile(rr, ir, filepath.Join(rr, filepath.FromSlash(u.filed)))
		}
		return nil
	})
	errs = append(errs, err)
	// The repoint takes the same locks, so it follows them.
	for _, c := range reopened {
		if _, text := repointIssueMove(rr, ir, c.shut, c.open, true); text != "" {
			errs = append(errs, fmt.Errorf("the links to %s were not repointed: %s", filepath.Base(c.open), text))
		}
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	return kept
}

// commitReopen moves one carrier back to open/ with the bytes it held there.
func commitReopen(repoRoot, issuesRoot string, c closedCarrier) error {
	if err := moveLedgerFile(repoRoot, issuesRoot, c.shut, c.open, []byte(c.body)); err != nil {
		return err
	}
	return removeLedgerFile(repoRoot, issuesRoot, c.shut)
}
