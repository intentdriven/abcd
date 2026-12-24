package matrix

// cell.go makes one copy inside its cell (decisions 4 and 6,
// spc-2610161949559050 step 3). The cell is the route under test: the copy is
// dispatched with the runner package's cell mode (runner.Dispatcher.Cell), so
// nothing else runs the role, and a runner that fails, refuses or answers
// unparsably is the cell's failure, unless something apart from the model
// refused or ended the launch (runner.Failure.NotRun): that copy is not
// started, whatever its model had done, and never scored. A provider that is
// down before the copy began is retried on the same pin. A clone bound for a
// provider passes the launch bundle's scan first.
// The launch (launch.go) makes each runner cell's copy through runCopy.

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// outageTries is how many times a copy is tried on its pin while the provider
// is down, or throttling it, before it is left not started.
const outageTries = 3

// copyResult is how one copy's making came out. A copy that was made (Made)
// carries no status yet: it is judged after, by its task's judging. Every other
// copy carries the status its trial record takes.
type copyResult struct {
	// Status is StatusFailed, StatusExcluded or StatusNotStarted for a copy
	// that was not made; "" for one that was.
	Status TrialStatus
	// Reason says why a copy was not made.
	Reason string
	// Outcome is the last dispatch's outcome: the answer, or the handoff to
	// the host session for a host cell, with the role's receipt.
	Outcome runner.Outcome
	// Fallbacks are the fallback receipts the copy carries, which exclude it.
	Fallbacks []runner.FallbackReceipt
	// RefusedOn is the path its session ended on, refused, where that is a
	// path its model chose: a failed copy is flagged with it.
	RefusedOn string
	// NotStarted counts the tries the outage ended before the copy began.
	NotStarted int
}

// Made reports whether the copy was made: its runner answered, or a host
// cell's role was handed to the host session.
func (r copyResult) Made() bool { return r.Status == "" }

// makeCopy dispatches one try of a copy on pin, in the runner's cell mode.
type makeCopy func(ctx context.Context, pin CellPin) (runner.Outcome, error)

// runCopy makes one copy on pin, trying at most tries times while the
// provider is down, or throttles the call, before its model began
// (runner.Failure.ProviderDown, Began), and waiting wait(ctx, n) before try n+1.
// The pin is the same value on every try, since a fallback to another
// provider would change the cell (decision 6). A copy anything else apart from
// its model refused or ended is not tried again: its clone holds what its
// model left there. A dispatch error is the run's, never the copy's score: a
// rate limit the runner names as one, or a route the configuration refuses. So
// is the end of a wait, which is how a stopped run ends a copy waiting out an
// outage, and so is a stop that comes while a try runs: the runner kills a
// launch whose run ended, and that failure is the run's, never the copy's
// score.
func runCopy(ctx context.Context, pin CellPin, tries int, wait func(ctx context.Context, n int) error, make makeCopy) (copyResult, error) {
	var res copyResult
	for n := 1; ; n++ {
		out, err := make(ctx, pin)
		if err != nil {
			return copyResult{}, err
		}
		if err := ctx.Err(); err != nil {
			return copyResult{}, err
		}
		res.Outcome = out
		switch {
		case out.Fallback != nil:
			// A cell's dispatch writes none; one that carries a receipt never
			// counts as the model's work.
			res.Status, res.Fallbacks = StatusExcluded, []runner.FallbackReceipt{*out.Fallback}
			res.Reason = "a fallback ran the copy (" + string(out.Fallback.Reason) + " on " + out.Fallback.Asked +
				"); it counts as the cell's failure"
			return res, nil
		case out.Failure != nil && out.Failure.ProviderDown() && !out.Failure.Began():
			res.NotStarted++
			if n >= tries {
				res.Status = StatusNotStarted
				res.Reason = fmt.Sprintf("the provider was down or throttling before the copy began, on all %d tries on the cell's pin", n)
				return res, nil
			}
			if err := wait(ctx, n); err != nil {
				return copyResult{}, err
			}
		case out.Failure != nil && out.Failure.NotRun() != "":
			res.Status, res.Reason = StatusNotStarted, notRunReason(out.Failure)
			return res, nil
		case out.Failure != nil:
			res.Status = StatusFailed
			res.Reason = "runner " + out.Failure.Runner + " " + string(out.Failure.Reason) + " inside the cell: " + out.Failure.Detail
			res.Reason += stoppedShortReason(out.Failure)
			if at := out.Failure.RefusedOn; at != "" {
				// The model's own text: screened and masked where it is
				// kept, and the person's home never shown.
				res.RefusedOn = clipTo(termsafe.SanitizeLine(fsutil.RedactHome(at)), maxReasonBytes)
				res.Reason += "; its session ended on a path it chose, which the harness refused: " + res.RefusedOn
			}
			return res, nil
		default:
			return res, nil
		}
	}
}

// outputCapStop is the words of a failed copy's reason that say its model's
// last turn ran to the harness's output cap; the report finds the copies by it.
const outputCapStop = "stopped at the harness's output cap"

// The clauses stoppedShortReason appends, split at the finish reason the
// writer puts between a clause's opening and its tail. The report matches the
// whole clause, never a bare phrase, since a failure's detail before it is
// text a model can influence.
const (
	outputCapClause   = "; the model's last turn " + outputCapStop + " (finish reason "
	outputCapTail     = "), a turn cut short and not a model that chose to stop"
	cutShortClause    = "; the model's last turn was cut short, not ended by the model (finish reason "
	cutShortClauseEnd = ")"
)

// reasonHasClause says whether reason carries a clause the writer appended:
// its opening, a finish reason, then its tail.
func reasonHasClause(reason, open, tail string) bool {
	i := strings.LastIndex(reason, open)
	if i < 0 {
		return false
	}
	return strings.Contains(reason[i+len(open):], tail)
}

func reasonHitOutputCap(reason string) bool {
	return reasonHasClause(reason, outputCapClause, outputCapTail)
}

func reasonCutShortOtherwise(reason string) bool {
	return reasonHasClause(reason, cutShortClause, cutShortClauseEnd)
}

// stoppedShortReason is what a failed copy's reason adds where its harness
// says the model's last turn stopped before the model finished it, so a copy
// that wrote no receipt is not read as one that chose to stop. It is empty
// where the harness says nothing of the kind (iss-2612160134088532). A
// finish reason is the harness's own text, cleaned where the adapter read it.
func stoppedShortReason(f *runner.Failure) string {
	s := f.Sides()
	switch {
	case s.HitOutputLimit():
		return outputCapClause + f.FinishReason + outputCapTail
	case s.StoppedShort():
		return cutShortClause + f.FinishReason + cutShortClauseEnd
	}
	return ""
}

// notRunReason says why a copy whose launch failed as f did not run, which is
// f's own account of why that is not the model's failure.
func notRunReason(f *runner.Failure) string {
	why := ""
	switch f.NotRun() {
	case runner.NotRunUnstarted:
		why = "its runner was not started"
	case runner.NotRunLogin:
		why = "the login or key it ran on was refused"
	case runner.NotRunCap:
		why = "its route refused it at a spending cap"
		if errors.Is(f, runner.ErrSpendCap) {
			why = "it was ended over what it spends and not over its work"
		}
	case runner.NotRunProvider:
		why = "its provider went down or throttled it once it had begun"
	case runner.NotRunNamedPath:
		why = "its harness refused the " + f.EndedOn + " abcd named in its launch, and ended the session there"
	}
	return why + " (runner " + f.Runner + " " + string(f.Reason) + ": " + f.Detail + ")"
}

// admitClone passes a copy's clone through the launch bundle's scan unless
// the cell is known to keep it on this machine, and refuses the cell on
// anything that scan refuses, naming the cell and the scan's reasons, never a
// value. Only a local or host cell's clone is sent nowhere new, so only those
// skip the scan; an OpenRouter or other provider cell is scanned, and so is a
// pin whose source is empty or unknown. scanRoot is the checkout whose
// scanner configuration applies: the run's own.
//
// The scan reads what a copy can read in its clone: the checked-out tree, and
// the frozen commit's own object (its message, author and committer), which
// `git log` shows there. The clone holds no other commit and keeps no reflog
// (fillClone); the rest of its git directory is the tree's index and names of
// objects.
func admitClone(scanRoot, clone string, pin CellPin) error {
	if pin.Source == SourceLocal || pin.Source == SourceHost {
		return nil
	}
	refusals, err := launch.ScanTree(scanRoot, clone)
	if err != nil {
		return fmt.Errorf("cell %s is refused: its clone could not be scanned before it is sent to %s: %w", pin.Cell, pin.Source, err)
	}
	if len(refusals) > 0 {
		return fmt.Errorf("cell %s is refused: its clone fails the launch bundle's secret scan, so it is not sent to %s: %s",
			pin.Cell, pin.Source, strings.Join(refusals, "; "))
	}
	refusals, err = scanFrozenCommit(scanRoot, clone)
	if err != nil {
		return fmt.Errorf("cell %s is refused: its clone's frozen commit could not be scanned before it is sent to %s: %w", pin.Cell, pin.Source, err)
	}
	if len(refusals) > 0 {
		return fmt.Errorf("cell %s is refused: its clone's frozen commit (its message, author or committer) fails the launch bundle's secret scan, "+
			"so it is not sent to %s: %s", pin.Cell, pin.Source, strings.Join(refusals, "; "))
	}
	return nil
}

// frozenCommitName is the name the frozen commit's object is scanned under,
// which its findings carry.
const frozenCommitName = "frozen commit"

// scanFrozenCommit passes the commit object at the clone's HEAD, as git
// prints it, through the launch bundle's scan as text (launch.ScanText), so
// no path the repository's scanner configuration skips or excludes leaves it
// out, and returns what the scan refuses it on.
func scanFrozenCommit(scanRoot, clone string) ([]string, error) {
	obj, err := gitRaw("-C", clone, "cat-file", "commit", "HEAD")
	if err != nil {
		return nil, err
	}
	return launch.ScanText(scanRoot, frozenCommitName, obj), nil
}
