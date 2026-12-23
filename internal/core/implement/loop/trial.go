package loop

// trial.go is the build loop's trial mode (itd-2610161733316518 decision 4,
// spc-2610161949559050 step 3). A model-matrix copy runs the loop's stages in
// it: the run takes no reservation on the shared remote and no claim in the
// shared run, and its landing lands nothing. Copies of one intent are many
// runs of one record, so a reservation would make the second copy back off the
// first's footprint, and a copy that landed would contaminate every re-run of
// the feature (decision 3: no copy lands). The feature itself is built
// afterwards through the ordinary loop, and a trial run is never resumed as a
// build of its record nor a build as a trial.
//
// Inside a trial the route is the cell under test: its dispatch runs in the
// runners' cell mode (runner.Dispatcher.Cell), a runner's failure is the
// cell's (cellFailed), and no role of a trial is ever released to the host.
//
// A trial runs in its copy's own clone of the frozen commit
// (internal/core/matrix), never in the person's checkout: its start and every
// lane it cuts refuse a checkout that is not a copy's clone in the clone store
// (trialInCopyClone), its start names the frozen commit, which must be the
// checkout's head, and every lane is cut from it, so no copy starts anywhere
// else and no copy's lanes share another copy's refs. A trial builds one spec step: a step that needs another would
// be cut from a commit that lacks it, since a trial lands nothing.

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// StageTrial is the run record's stage for the line a trial run's start writes.
const StageTrial = "trial"

// trialNote is the record's line at a trial run's start.
const trialNote = "a model-matrix trial: the run takes no reservation and lands nothing"

// trialLandNote is the landing's line for a trial lane.
const trialLandNote = "a model-matrix trial lands nothing: no push, no merge, and no record moved"

// VerdictCellFailed is the verdict a trial's lane is handed back with when the
// runner of the cell under test failed, refused or answered unparsably: the
// cell's failure, scored as such and run nowhere else.
const VerdictCellFailed = "cell-failed"

// cellFailed is a trial's answer to its routed runner's failure fl, the
// dispatch having run in the runners' cell mode. A provider down, or
// throttling it (a 429), before the copy began is an outage, not the model's
// failure (runner.Failure.ProviderDown): the role is paused for its own
// runner, which the next step retries on the same route, with no fallback
// receipt (pauseAwait). Any other failure is the cell's: the lane is
// handed back as VerdictCellFailed, naming the runner's reason and its first
// stderr line, and nothing retries it or hands it to the host. An await that
// is gone by now is named as ended, as pauseAwait names one.
func cellFailed(repoRoot, runID, laneID string, aw Await, session, asked string, fl runner.Failure, stderr string, handIn error, o Options) (StepResult, *RunnerPause, error) {
	fb := runner.FallbackReceipt{Role: aw.Role, Asked: asked, Reason: fl.Reason, Detail: fl.Detail, Spent: fl.Spent}
	if fl.ProviderDown() {
		return pauseAwait(repoRoot, runID, laneID, aw, session, fb, stderr, handIn, o)
	}
	var res StepResult
	err := saveRun(repoRoot, runID, o, func(_ *os.Root, st *State) (bool, error) {
		now := o.now()
		i, _ := st.findAwait(repoRoot, aw.Receipt)
		if i < 0 || st.Lanes[i].ID != laneID {
			res = noteRunnerEnded(st, laneID, aw, fb, handIn, now)
			return true, nil
		}
		reason := fmt.Sprintf("the %s on the %s runner %s inside the cell (%s)", aw.Role, asked, fl.Reason, fsutil.RedactHome(fl.Detail))
		if stderr != "" {
			reason += fmt.Sprintf("; its stderr began: %q", stderr)
		}
		lane := st.Lanes[i]
		handBackLane(st, &lane, HandBack{Verdict: VerdictCellFailed, Reason: reason}, "", now)
		st.Lanes[i] = lane
		st.UpdatedAt = now
		res = laneResult(*st, lane, "", nil)
		res.HandBack = lane.HandBack
		return true, nil
	})
	return res, nil, err
}

// trialFrozen checks a start's frozen commit: a trial names one, the full id
// of the checkout's head, and nothing else names one.
func trialFrozen(repoRoot string, o Options) error {
	if !o.Trial {
		if o.Frozen != "" {
			return refuse(StageTrial, "", "", "only a model-matrix trial names a frozen commit, and this start is a build",
				"start the build without one; nothing was written")
		}
		return nil
	}
	if !gitutil.IsFullSHA(o.Frozen) {
		return refuse(StageTrial, "", "", "a trial names the full id of its frozen commit, which every lane is cut from, and this one names "+
			quoteOrNone(shortSHA(o.Frozen)), "start the trial with its frozen commit's full id; nothing was written")
	}
	if err := trialInCopyClone(repoRoot, o.Frozen, trialFresh(repoRoot)); err != nil {
		return notInCopyClone(StageTrial, "", err, "start the trial in the copy's clone the model matrix made for it; nothing was written")
	}
	head, err := gitutil.Run(repoRoot, "rev-parse", "--verify", "--quiet", "HEAD^{commit}", "--")
	if err != nil || head != o.Frozen {
		return refuse(StageTrial, "", "", fmt.Sprintf("a trial runs in its copy's clone, checked out at its frozen commit %s, and this checkout's head is %s",
			shortSHA(o.Frozen), quoteOrNone(shortSHA(head))),
			"start the trial in the copy's clone of its frozen commit; nothing was written")
	}
	return nil
}

// trialSteps refuses a trial over a spec that leaves more than one step to
// build: it lands nothing, so a later step's lane would be cut from a commit
// without the earlier one.
func trialSteps(chk CheckResult) error {
	return refuse(StageTrial, "", "", fmt.Sprintf("a trial builds one step, and %s leaves %d to build: a trial lands nothing, so a later step would start without the earlier one",
		chk.Spec, len(chk.steps)), "trial a spec that leaves one step to build; nothing was written")
}

// trialBase is the commit a trial's lane is cut from: its frozen commit, as
// the run's state records it and the checkout holds it. The checkout must be
// a copy's clone in the clone store, as the trial's start found it, so a
// trial's state in any other checkout cuts no lane there.
func trialBase(c Context, laneID string) (string, error) {
	if err := trialInCopyClone(c.RepoRoot, c.State.Frozen, false); err != nil {
		return "", notInCopyClone(string(StageWorktree), laneID, err, "run the trial in the copy's clone the model matrix made for it; no lane was cut")
	}
	frozen := c.State.Frozen
	if !gitutil.IsFullSHA(frozen) {
		return "", refuse(string(StageWorktree), "", laneID, "the trial records no frozen commit to cut the lane from",
			"a trial's start records it; restore the run's state file")
	}
	base, err := gitutil.Run(c.RepoRoot, "rev-parse", "--verify", "--quiet", frozen+"^{commit}", "--")
	if err != nil || base != frozen {
		return "", refuse(string(StageWorktree), "", laneID, "the trial's frozen commit "+shortSHA(frozen)+" is not a commit this checkout holds",
			"start the trial in the copy's clone of its frozen commit")
	}
	return base, nil
}

// trialInCopyClone refuses a trial's checkout at repoRoot unless it is a
// model-matrix copy's clone in the clone store under the account's abcd home
// (matrix.CopyClone): the one place a copy's clone is made, after its
// admission. fresh is set at a start in a checkout that holds no run yet,
// the one moment every object the clone holds is judged: once a lane is cut,
// work in its worktree (a commit amended, a file staged and dropped) leaves
// objects no branch reaches, so a resume and a lane cut skip that judgement
// and keep the rest. A test names its own judge.
var trialInCopyClone = func(repoRoot, frozen string, fresh bool) error {
	home, err := abcdhome.MachineHome()
	if err != nil {
		return err
	}
	return matrix.CopyClone(home, repoRoot, frozen, BranchPrefix, fresh)
}

// trialFresh reports whether the checkout at repoRoot holds no run yet: no
// directory under its run directory holds a state file, so no lane has been
// cut and no lane's worktree has written to the clone's object store, and the
// clone is judged by every object it holds (matrix.CopyClone). The lock file
// a refused start may leave is not a run.
func trialFresh(repoRoot string) bool {
	dir := filepath.Join(repoRoot, filepath.FromSlash(RunRelDir))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return true
	}
	for _, e := range entries {
		if _, err := os.Lstat(filepath.Join(dir, e.Name(), StateFileName)); err == nil {
			return false
		}
	}
	return true
}

// notInCopyClone is a trial's refusal of a checkout trialInCopyClone refuses,
// at stage, for lane ("" at the start).
func notInCopyClone(stage, lane string, err error, remedy string) error {
	return refuse(stage, "", lane, "a trial runs only in a model-matrix copy's clone, in the clone store under "+matrix.CloneStores()+
		", and this checkout is not one ("+fsutil.RedactHome(err.Error())+")", remedy)
}
