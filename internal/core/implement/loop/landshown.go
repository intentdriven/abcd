package loop

// landshown.go holds the landing's spec close and issue resolves to dry runs
// the loop draws itself (iss-2611281623098395). A drive runs unattended, so
// nobody can run a preview for it. Each move's own dry run is drawn, kept, and
// drawn again immediately before the move, which is made only where every path
// it touches holds what it held; otherwise the step is refused, naming them.

import (
	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/dryrun"
	preview "github.com/intentdriven/abcd/internal/core/dryrun/receipt"
	"github.com/intentdriven/abcd/internal/core/intent"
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
		_, p, err := intent.PlanReconcile(wt, specID, "", intent.RemainderRequest{})
		return p, err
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

// shownResolves is the landing's issue resolutions and their dry runs.
type shownResolves struct {
	reqs  map[string]capture.ResolveRequest
	shown map[string]*preview.Shown
	made  []*preview.Shown
}

// showResolves draws the dry run of every resolution the lane carries, before
// the first is made. One whose issue already stands resolved draws a refusal
// the landing never asks for, since it does not resolve it again.
func showResolves(wt string, resolves []Resolution) *shownResolves {
	s := &shownResolves{reqs: map[string]capture.ResolveRequest{}, shown: map[string]*preview.Shown{}}
	for _, r := range resolves {
		req := capture.ResolveRequest{RepoRoot: wt, ID: r.Issue, Resolution: r.Note, Impact: r.Impact,
			ByCommit: r.Commit, Grounds: r.Grounds}
		s.reqs[r.Issue] = req
		s.shown[r.Issue] = preview.Show(wt, func() (dryrun.Plan, error) {
			_, p, err := capture.PlanResolve(req)
			return p, err
		})
	}
	afterLandingMoveShown("resolve", wt)
	return s
}

// run resolves issue, only where the resolution draws as it did, the writes of
// the resolutions made before it aside.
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
