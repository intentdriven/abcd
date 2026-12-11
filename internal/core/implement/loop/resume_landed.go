package loop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// DroppedLane is a lane a resumed build dropped because the spec now marks its
// step landed and the lane held no work (iss-2612111527169883).
type DroppedLane struct {
	Lane string `json:"lane"`
	Step int    `json:"step"`
	// Landed is the value of the step's `- landed:` line as the build read it.
	Landed string `json:"landed"`
	// Removed is set when the drop removed the lane's worktree and branch.
	Removed bool `json:"removed,omitempty"`
	// Kept says why the lane's worktree or branch was left where it stands;
	// "" when they were removed or the lane had made neither.
	Kept string `json:"kept,omitempty"`
}

// SkippedStep is a pending step a resumed build took off the run's list
// because the spec now marks it landed.
type SkippedStep struct {
	Step   int    `json:"step"`
	Landed string `json:"landed"`
}

// dropLandedOnResume re-reads the spec of the intent's run a build resumes
// (iss-2612111527169883): a step marked landed since the run planned it is
// built no further by the run. A lane open on such a step that holds no work is
// dropped: done, its implementer no longer awaited, the worktree and branch the
// run made for it removed when the worktree is clean, and left, with the reason
// named, otherwise. A pending step marked landed is skipped. The run then opens
// the next unlanded step whose needs are met, as a fresh build plans it, and a
// run left with no step to build is finished, its reservation released, and
// says so (Finished, Next).
//
// A lane holds work when it has moved past its implement stage, holds a receipt
// the run took, a review, a pull request, a hand-back, a hold, a sync, a pick
// commit or a resolution, awaits any role but its implementer, has an
// implementer's receipt standing that names a commit (or cannot be read), has a
// branch whose tip is past its base, or has a worktree whose HEAD moved or that
// holds an uncommitted or untracked file. Such a lane is kept, and a line on
// stderr says so.
//
// It runs only for an intent's run with a spec, after the merged lanes are
// closed (closeOnResume), never for a drain's start or a trial, and leaves the
// run exactly as it stands where another driver or a stop has the say
// (leftAlone), read again under the run's lock. A spec whose steps cannot be
// read changes nothing, and a line says so. The checks of each lane's git are
// made again under the run's lock, immediately before anything is removed.
func dropLandedOnResume(repoRoot string, res StartResult, o Options) (StartResult, error) {
	if o.drain || o.Trial || res.Finished {
		return res, nil
	}
	const unchecked = "build: the run's lanes were not checked against the spec's landed steps: "
	st, err := ReadState(repoRoot, res.RunID)
	if err != nil {
		res.Diagnostics = append(res.Diagnostics, unchecked+"its state cannot be read")
		return res, nil
	}
	if st.Spec == "" || st.Issue() != "" || st.autoPlanning() || st.Trial {
		return res, nil
	}
	landed, err := landedSteps(repoRoot, st.Spec)
	if err != nil {
		res.Diagnostics = append(res.Diagnostics, unchecked+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		return res, nil
	}
	if !touchesLanded(st, landed) {
		return res, nil
	}
	if why := leftAloneAt(repoRoot, res.RunID, o); why != "" {
		res.Diagnostics = append(res.Diagnostics, "build: the run's lanes on steps the spec marks landed are left as they stand: "+why)
		return res, nil
	}
	ctx, cancel := closingContext()
	defer cancel()
	now := o.now()
	var (
		dropped []DroppedLane
		skipped []SkippedStep
		notes   []string
		state   State
	)
	err = saveRun(repoRoot, res.RunID, o, func(root *os.Root, st *State) (bool, error) {
		dropped, skipped, notes = nil, nil, nil
		if why := leftAlone(root, res.RunID, o); why != "" {
			notes = append(notes, "build: the run's lanes on steps the spec marks landed are left as they stand: "+why)
			return false, nil
		}
		again := "run `abcd build " + termsafe.Sanitize(st.Key) + "` again"
		for i, l := range st.Lanes {
			value, ok := landed[l.SpecStep]
			if !ok || l.Stage == StageDone || l.Stage == StageDiscarded {
				continue
			}
			why, err := laneHeldWork(ctx, repoRoot, root, l)
			if err != nil {
				why = "whether it holds work cannot be told: " + termsafe.Sanitize(fsutil.RedactHome(err.Error()))
			}
			if why != "" {
				notes = append(notes, fmt.Sprintf("build: %s's spec step %d is marked landed (landed: %s), and the lane is kept: %s",
					l.ID, l.SpecStep, termsafe.Sanitize(value), why))
				continue
			}
			d := DroppedLane{Lane: l.ID, Step: l.SpecStep, Landed: value}
			d.Removed, d.Kept = retireDropped(ctx, repoRoot, *st, l, again)
			l.Stage = StageDone
			l.Awaits = nil
			st.Lanes[i] = l
			st.Waiting = slices.DeleteFunc(st.Waiting, func(w Waiting) bool { return w.Lane == l.ID })
			note := fmt.Sprintf("spec step %d of %s is marked landed (landed: %s) and %s held no work (no commit past its base, no receipt the run took, no change in its worktree): the build dropped the lane",
				l.SpecStep, st.Spec, termsafe.Sanitize(value), l.ID)
			switch {
			case d.Removed:
				note += ", removing its worktree and branch " + l.Branch
			case d.Kept != "":
				note += "; its worktree and branch were left where they stand: " + d.Kept
			}
			st.Record = append(st.Record, Entry{At: now, Lane: l.ID, Stage: StageResume, Note: note})
			dropped = append(dropped, d)
		}
		var left []PendingStep
		for _, p := range st.Pending {
			value, ok := landed[p.Number]
			if !ok {
				left = append(left, p)
				continue
			}
			skipped = append(skipped, SkippedStep{Step: p.Number, Landed: value})
			st.Waiting = slices.DeleteFunc(st.Waiting, func(w Waiting) bool { return w.Lane == stepKey(p.Number) })
			st.Record = append(st.Record, Entry{At: now, Stage: StageResume,
				Note: fmt.Sprintf("spec step %d of %s is marked landed (landed: %s): the build took it off the pending steps, and no lane opens for it",
					p.Number, st.Spec, termsafe.Sanitize(value))})
		}
		if len(dropped) == 0 && len(skipped) == 0 {
			return false, nil
		}
		if left == nil {
			left = []PendingStep{}
		}
		st.Pending = left
		for {
			n := len(st.Lanes)
			openNext(st, now)
			if len(st.Lanes) == n {
				break
			}
		}
		st.UpdatedAt = now
		state = *st
		return true, nil
	})
	res.Diagnostics = append(res.Diagnostics, notes...)
	if err != nil || (len(dropped) == 0 && len(skipped) == 0) {
		return res, err
	}
	out := startResult(state, nil, true)
	out.Diagnostics = res.Diagnostics
	out.Reservation, out.ReservationWarnings = res.Reservation, res.ReservationWarnings
	out.ForkUnchecked, out.ForkAllowed = res.ForkUnchecked, res.ForkAllowed
	out.Lead, out.Closed = res.Lead, res.Closed
	out.Dropped, out.Skipped = dropped, skipped
	if !state.Complete() {
		if out.Next == "" {
			out.Next = "the build dropped what the spec marks landed, and no lane of " + state.RunID + " can move yet: `abcd implement status` names what each waits on"
		}
		return out, nil
	}
	out.Finished = true
	if len(dropped) > 0 {
		last := dropped[len(dropped)-1]
		if i := slices.IndexFunc(state.Lanes, func(l Lane) bool { return l.ID == last.Lane }); i >= 0 {
			out.Lane = state.Lanes[i]
		}
	}
	out.HandBack = nil
	cx := Context{RepoRoot: repoRoot, RunDir: runRel(state.RunID), State: state, Now: now}
	if clause := tidyReservation(cx, out.Lane); clause != "" {
		out.Reservation = clause
		if err := saveRun(repoRoot, state.RunID, o, func(_ *os.Root, st *State) (bool, error) {
			st.Record = append(st.Record, Entry{At: now, Stage: StageReservationReleased, Note: clause})
			return true, nil
		}); err != nil {
			out.Diagnostics = append(out.Diagnostics, "build: "+termsafe.Sanitize(state.Key)+"'s run did not record its reservation's release: "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		}
	}
	out.Next = fmt.Sprintf("every step of %s is marked landed, and %s is finished: no step is left to build, and nothing more was started; close the spec with `abcd spec close %s` once its intent is delivered",
		state.Spec, state.RunID, state.Spec)
	return out, nil
}

// landedSteps is the steps specID's steps section marks landed, each with its
// `- landed:` value. A spec that lists no steps marks none.
func landedSteps(repoRoot, specID string) (map[int]string, error) {
	content, err := specContent(repoRoot, specID)
	if err != nil {
		return nil, err
	}
	steps, err := spec.ParseSteps(content)
	if err != nil {
		return nil, err
	}
	out := map[int]string{}
	for _, s := range steps {
		if s.Landed != "" && !s.Implicit {
			out[s.Number] = s.Landed
		}
	}
	return out, nil
}

// touchesLanded reports whether a lane still open, or a pending step, of st is
// on a step landed names.
func touchesLanded(st State, landed map[int]string) bool {
	for _, l := range st.Lanes {
		if _, ok := landed[l.SpecStep]; ok && l.Stage != StageDone && l.Stage != StageDiscarded {
			return true
		}
	}
	for _, p := range st.Pending {
		if _, ok := landed[p.Number]; ok {
			return true
		}
	}
	return false
}

// laneHeldWork says what work the lane holds, or "" when it holds none
// (dropLandedOnResume names what counts). root is the checkout, the implementer's
// standing receipt read inside it; the lane's git is read bound to ctx, the
// worktree as the person's own git reads it.
func laneHeldWork(ctx context.Context, repoRoot string, root *os.Root, l Lane) (string, error) {
	switch {
	case l.Stage != StageWorktree && l.Stage != StageBrief && l.Stage != StageImplement:
		return "it is at its " + string(l.Stage) + " stage", nil
	case l.Receipt != "" || len(l.Receipts) > 0:
		return "it holds a receipt the run took", nil
	case len(l.Validation) > 0:
		return "it holds a review", nil
	case l.PR > 0 || l.Landing != nil:
		return "it holds a pull request or a landing", nil
	case l.HandBack != nil || l.Hold != nil:
		return "it was handed back or is held", nil
	case len(l.Syncs) > 0:
		return "it holds a sync of the default branch", nil
	case l.PickSHA != "":
		return "its branch carries the run's pick entry", nil
	case len(l.Resolves) > 0:
		return "it records a resolution", nil
	case l.AutoPlan != nil:
		return "it is an auto-plan's lane", nil
	}
	for _, a := range l.Awaits {
		if a.Role != RoleImplementer {
			return "it awaits its " + a.Role, nil
		}
		why, err := standingCommits(root, a.Receipt)
		if why != "" || err != nil {
			return why, err
		}
	}
	if l.Branch != "" {
		if !gitutil.IsFullSHA(l.BaseSHA) {
			return "the run's state names no base for its branch " + termsafe.Sanitize(l.Branch), nil
		}
		out, missing, err := gitutil.RunCappedExitOneAsStoredContext(ctx, repoRoot, 4096, "rev-parse", "--verify", "--quiet", "refs/heads/"+l.Branch+"^{commit}", "--")
		if err != nil {
			return "", fmt.Errorf("reading the lane's branch %s: %w", l.Branch, err)
		}
		if tip := strings.TrimSpace(string(out)); !missing && tip != l.BaseSHA {
			return "its branch " + termsafe.Sanitize(l.Branch) + " carries " + shortSHA(tip) + ", past its base " + shortSHA(l.BaseSHA), nil
		}
	}
	if l.Worktree == "" || !fsutil.IsRealDir(l.Worktree) {
		return "", nil
	}
	at := termsafe.Sanitize(fsutil.RedactHome(l.Worktree))
	head, err := worktreeRead(ctx, l.Worktree, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return "", err
	}
	if len(head) != 1 || head[0] != l.BaseSHA {
		return "its worktree " + at + " stands at another commit than its base " + shortSHA(l.BaseSHA), nil
	}
	changed, err := worktreeRead(ctx, l.Worktree, append([]string{"--no-optional-locks"}, gitutil.StatusArgs("--porcelain=v1", "-z", "--no-renames", "--untracked-files=all")...)...)
	if err != nil {
		return "", err
	}
	if len(changed) > 0 {
		return fmt.Sprintf("its worktree %s holds %d uncommitted or untracked file(s)", at, len(changed)), nil
	}
	return "", nil
}

// standingCommits says why an implementer's receipt standing at rel, not yet
// taken by the run, is work: it names a commit, or it cannot be read as a
// receipt. A receipt that is absent, or that names no commit (an implementer
// that found the step already built), is none.
func standingCommits(root *os.Root, rel string) (string, error) {
	if rel == "" {
		return "", nil
	}
	data, err := fsutil.ReadGuardedInRoot(root, filepath.FromSlash(rel), maxReceiptBytes)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("reading the implementer's receipt %s: %w", rel, err)
	}
	var rc struct {
		Commits []string `json:"commits"`
	}
	if err := json.Unmarshal(data, &rc); err != nil {
		return "the implementer's receipt at " + termsafe.Sanitize(rel) + " stands and cannot be read", nil
	}
	if len(rc.Commits) > 0 {
		return fmt.Sprintf("the implementer's receipt at %s names %d commit(s)", termsafe.Sanitize(rel), len(rc.Commits)), nil
	}
	return "", nil
}

// worktreeRead runs git in a lane's worktree as the person's own git reads it,
// bound to ctx, and returns its NUL-separated records, each trimmed of the
// newline a command that writes one line ends it with.
func worktreeRead(ctx context.Context, dir string, args ...string) ([]string, error) {
	out, err := gitutil.RunTreeCommand(gitutil.WorkingTreeCommandContext(ctx, dir, args...), args)
	if err != nil {
		return nil, fmt.Errorf("git could not read the lane's worktree %s: %s", fsutil.RedactHome(dir), fsutil.RedactHome(err.Error()))
	}
	var recs []string
	for _, rec := range strings.Split(out, "\x00") {
		if rec = strings.TrimSuffix(rec, "\n"); rec != "" {
			recs = append(recs, rec)
		}
	}
	return recs, nil
}

// retireDropped removes the worktree and branch the run made for a dropped
// lane, as the land stage retires a lane (retireLanded), against the lane's
// base: the branch's tip must be on it, the worktree must be the one the run
// derived for the lane and as its dry run showed it, and nothing checked out
// elsewhere is touched. A worktree holding an ignored file outside its own
// local tier and abcd's artefacts, which its removal would lose, is left. It
// reports whether anything was removed, or why the worktree and branch were
// left; neither when the lane made none or both are already gone.
func retireDropped(ctx context.Context, repoRoot string, st State, l Lane, again string) (bool, string) {
	wt := l.Worktree != "" && fsutil.IsRealDir(l.Worktree)
	branch := false
	if l.Branch != "" {
		_, missing, err := gitutil.RunCappedExitOneAsStoredContext(ctx, repoRoot, 4096, "rev-parse", "--verify", "--quiet", "refs/heads/"+l.Branch+"^{commit}", "--")
		if err != nil {
			return false, "git could not read its branch: " + termsafe.Sanitize(fsutil.RedactHome(err.Error()))
		}
		branch = !missing
	}
	if !wt && !branch {
		return false, ""
	}
	if !strings.HasPrefix(l.Branch, BranchPrefix) {
		return false, "its branch is not one the loop names, and the loop removes only what it made"
	}
	if wt {
		listed, err := worktreeRead(ctx, l.Worktree, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory")
		if err != nil {
			return false, termsafe.Sanitize(err.Error())
		}
		var ignored []string
		for _, p := range listed {
			if !abcdArtefact(p) {
				ignored = append(ignored, termsafe.Sanitize(p))
			}
		}
		if len(ignored) > 0 {
			if len(ignored) > maxNamedUnsaved {
				ignored = append(ignored[:maxNamedUnsaved:maxNamedUnsaved], "…")
			}
			return false, fmt.Sprintf("its worktree %s holds ignored file(s) outside its local tier and abcd's own artefacts, which removing it would lose (%s)",
				termsafe.Sanitize(fsutil.RedactHome(l.Worktree)), strings.Join(ignored, ", "))
		}
	}
	cx := Context{RepoRoot: repoRoot, RunDir: runRel(st.RunID), State: st}
	retired, err := retireLanded(ctx, cx, l, l.BaseSHA, StageResume, again)
	if err != nil {
		if r, ok := AsRefusal(err); ok {
			return false, termsafe.Sanitize(r.Reason)
		}
		return false, termsafe.Sanitize(fsutil.RedactHome(err.Error()))
	}
	if retired.Kept != "" {
		return false, termsafe.Sanitize(retired.Kept)
	}
	return true, ""
}
