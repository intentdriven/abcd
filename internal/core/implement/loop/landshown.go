package loop

// landshown.go holds the landing's spec close and issue resolves to dry runs
// the loop draws itself (iss-2611281623098395), as receipt.Shown draws and
// compares them: a drive runs unattended, so nobody can run a preview for it.
// A move is made only where its own dry run, drawn again immediately before it,
// is the same. When each is drawn, and so what a refusal can leave made, is
// stated in the brief's build chapter (04-surfaces/34-build.md).

import (
	"context"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/dryrun"
	preview "github.com/intentdriven/abcd/internal/core/dryrun/receipt"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/refusal"
)

// afterLandingMoveShown runs once a move of the landing's has its dry run
// drawn and before it is made; a test acts there.
var afterLandingMoveShown = func(move, worktree string) {}

// shownClose is the landing's spec close and the dry run drawn for it.
type shownClose struct {
	wt, specID string
	shown      *preview.Shown
}

// showClose draws the dry run of the close of specID in the lane's worktree.
// The plan refuses as the close would, so a draw that fails surfaces from run
// as the close's own refusal.
func showClose(wt, specID string) shownClose {
	s := shownClose{wt: wt, specID: specID, shown: preview.Show(wt, func() (dryrun.Plan, error) {
		res, p, err := intent.PlanReconcile(wt, specID, "", intent.RemainderRequest{})
		return p, preview.Whole(err, res.RelinkError, res.AuditEmitError)
	})}
	afterLandingMoveShown("close", wt)
	return s
}

// run closes the spec, only where the close draws as it did.
func (s shownClose) run() (intent.ReconcileResult, error) {
	if err := s.shown.Again(); err != nil {
		return intent.ReconcileResult{}, err
	}
	return intent.Reconcile(s.wt, s.specID, "", intent.RemainderRequest{})
}

// drawIngest draws what the ingest of verdict at the close is to leave, so the
// resolutions after it can tell its writes from anyone else's. Where it cannot
// be drawn nothing is set aside for it, and the ingest answers for itself.
func drawIngest(wt string, verdict []byte) *preview.Shown {
	s := preview.Show(wt, func() (dryrun.Plan, error) {
		p, err := intent.PlanVerdictIngest(context.Background(), wt, verdict)
		return p.Plan, err
	})
	_ = s.Again()
	return s
}

// ingestRemedy is what settles an ingest refused at the close: a dry run that
// did not hold is no fault of the verdict.
func ingestRemedy(err error) string {
	if refusal.CodeOf(err) == refusal.DryRunRequired {
		return "settle what it names in the lane's worktree and leave it uncommitted, then run `abcd implement step` again, which draws afresh"
	}
	return "the verdict is the one the closing lane's audit returned; restore it, then run `abcd implement step` again"
}

// shownResolves is the landing's issue resolutions and their dry runs.
type shownResolves struct {
	reqs  map[string]capture.ResolveRequest
	shown map[string]*preview.Shown
	// made is the dry runs of the moves the step has made so far.
	made []*preview.Shown
}

// repointLeft repoints the links of an issue a cut-off call left resolved,
// which may still name the record where it stood. It is abcd's own repair, so
// it is made before any dry run is drawn.
func repointLeft(lane Lane) error {
	for _, r := range lane.Resolves {
		if !resolvedIn(lane.Worktree, r.Issue) {
			continue
		}
		if err := capture.RepointResolved(lane.Worktree, r.Issue); err != nil {
			return relinkRefusal(lane, r.Issue, err.Error())
		}
	}
	return nil
}

// showResolves draws the dry run of every resolution still to be made.
func showResolves(lane Lane) *shownResolves {
	wt := lane.Worktree
	s := &shownResolves{reqs: map[string]capture.ResolveRequest{}, shown: map[string]*preview.Shown{}}
	for _, r := range lane.Resolves {
		if resolvedIn(wt, r.Issue) {
			continue
		}
		req := capture.ResolveRequest{RepoRoot: wt, ID: r.Issue, Resolution: r.Note, Impact: r.Impact,
			ByCommit: r.Commit, Grounds: r.Grounds}
		s.reqs[r.Issue] = req
		s.shown[r.Issue] = preview.Show(wt, func() (dryrun.Plan, error) {
			res, p, err := capture.PlanResolve(req)
			return p, preview.Whole(err, res.RelinkError)
		})
	}
	afterLandingMoveShown("resolve", wt)
	return s
}

// undrawn is the first resolution, in the lane's order, whose dry run could not
// be drawn, and why; nil when all were.
func (s *shownResolves) undrawn(lane Lane) (string, error) {
	for _, r := range lane.Resolves {
		if shown, ok := s.shown[r.Issue]; ok {
			if err := shown.Undrawn(); err != nil {
				return r.Issue, err
			}
		}
	}
	return "", nil
}

// run resolves issue, only where the resolution draws as it did, what the
// step's earlier moves were to leave aside.
func (s *shownResolves) run(issue string) (capture.TransitionResult, error) {
	shown := s.shown[issue]
	if err := shown.Again(s.made...); err != nil {
		return capture.TransitionResult{}, err
	}
	res, err := capture.Resolve(s.reqs[issue])
	if err == nil {
		s.made = append(s.made, shown)
	}
	return res, err
}
