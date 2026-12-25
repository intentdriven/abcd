package loop

// sync.go is how a lane lands after a sibling lane of the same run landed
// first (spc-2609202134341288, "Two lanes that touch the same files"). Before a
// lane's landing begins, the loop checks whether a sibling has landed since
// this lane's base; if one has, it syncs the lane: it merges the default
// branch into the lane's branch with a merge commit in the lane's worktree. It
// never rebases, so no commit a validator judged is rewritten and every sha the
// record cites stays reachable. A clean merge moves the lane's head, so a fresh
// round judges the new head. A merge that conflicts is aborted, leaving the
// branch where it was, and the conflict goes to a fresh implementer with a sync
// brief naming each conflicting path and the sibling lanes whose landing
// brought the other side; its receipt must carry the merged sha as an ancestor
// of the new head, and a fresh round judges it. A sync does not count against
// the run's fix rounds.
//
// An issue lane, a drain's or a person's `abcd build <iss-N>`, has no sibling
// lanes, and other accounts' lanes land on the default branch beside it
// (spc-2610161044461448 step 13; iss-2610161015410527; dcn-2610161040384068):
// its sync fetches origin's default branch at each sync and merges it whenever
// it has moved past the lane's head, before the records and the push, the
// merge head judged by a fresh round as a sibling's is. A conflict confined to
// files origin's default branch declares linguist-generated goes to a fresh
// implementer, whose brief says to regenerate them under the host's
// permissions: abcd itself runs no command the repository declares. Any other
// conflict refuses the step in a way that cannot change, naming the files, so
// the drain hands the lane back at once (stuck.go), with nothing pushed. The
// landing enters the sync again from its arming and from its merge wait when
// the open pull request starts to conflict (resyncLane).

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// SyncDirName is the lane's directory a sync's brief and receipt live in.
const SyncDirName = "sync"

// syncSubject is a sync's merge commit subject.
func syncSubject(lane Lane, def string, siblings []string) string {
	if len(siblings) == 0 {
		return "merge: sync " + lane.Branch + " with " + def + ", which moved since the lane's base"
	}
	return "merge: sync " + lane.Branch + " with " + def + " after " + strings.Join(siblings, ", ") + " landed"
}

// syncCause is why a sync merges the default branch def: the sibling lanes
// that landed since the lane's base, or, with none, def's own move.
func syncCause(def string, siblings []string) string {
	if len(siblings) == 0 {
		return def + " moved since the lane's base"
	}
	return strings.Join(siblings, ", ") + " landed since the lane's base"
}

// syncMessage is the sync's whole merge message. Its text is computed by abcd
// from the run's state, so its trailer is the abcd label (ruling PC1).
func syncMessage(lane Lane, runID, def, merged string, siblings []string) string {
	return syncSubject(lane, def, siblings) + "\n\n" +
		fmt.Sprintf("The implement loop merges %s at %s into %s of %s, because %s; it never rebases, so every judged commit stays reachable.\n\n",
			def, shortSHA(merged), lane.ID, runID, syncCause(def, siblings)) +
		composedAssistedBy() + "\n"
}

// landedSiblings names the run's lanes that landed with a head this lane does
// not hold, its history read as stored (gitutil.IsAncestorAsStored).
func landedSiblings(c Context, lane Lane) ([]string, error) {
	var out []string
	for _, l := range c.State.Lanes {
		if l.ID == lane.ID || l.Stage != StageDone || l.Landing == nil || !gitutil.IsFullSHA(l.Landing.Pushed) {
			continue
		}
		on, err := gitutil.IsAncestorAsStored(c.RepoRoot, l.Landing.Pushed, lane.HeadSHA)
		if err != nil {
			return nil, fmt.Errorf("placing %s's landed head on %s: %v", l.ID, lane.ID, err)
		}
		if !on {
			out = append(out, l.ID)
		}
	}
	return out, nil
}

// syncLane merges the default branch into the lane when a sibling landed since
// its base, or, in an issue run, when origin's default branch, fetched here,
// has moved past the lane's head, and reports whether it did anything. A
// clean merge sends the lane to a fresh round over the merge head; a
// conflicting one is aborted and sends the lane to a fresh implementer with a
// sync brief, or, in an issue run whose conflict is not confined to declared
// generated files, refuses the step for a person (mergeDefault).
func syncLane(c Context, lane *Lane) (Outcome, bool, error) {
	siblings, err := landedSiblings(c, *lane)
	issue := c.State.Issue() != ""
	if err != nil || (len(siblings) == 0 && !issue) {
		return Outcome{}, false, err
	}
	def, err := defaultBranch(c, *lane)
	if err != nil {
		return Outcome{}, false, err
	}
	tracking := "refs/remotes/" + Remote + "/" + def
	if issue {
		if tracking, err = fetchDefault(c, *lane, def); err != nil {
			return Outcome{}, false, err
		}
	}
	return mergeDefault(c, lane, def, tracking, siblings)
}

// mergeDefault merges tracking, the default branch def's remote-tracking ref,
// into the lane's branch for syncLane and resyncLane. With no landed sibling
// it merges nothing while the lane's head already holds tracking's tip.
func mergeDefault(c Context, lane *Lane, def, tracking string, siblings []string) (Outcome, bool, error) {
	merged, err := gitutil.Run(c.RepoRoot, "rev-parse", "--verify", "--quiet", tracking+"^{commit}", "--")
	if err != nil || !gitutil.IsFullSHA(merged) {
		return Outcome{}, false, fmt.Errorf("resolving %s/%s to sync %s: %v", Remote, def, lane.ID, err)
	}
	if len(siblings) == 0 {
		on, err := gitutil.IsAncestorAsStored(c.RepoRoot, merged, lane.HeadSHA)
		if err != nil {
			return Outcome{}, false, fmt.Errorf("placing %s/%s on %s: %v", Remote, def, lane.ID, err)
		}
		if on {
			return Outcome{}, false, nil
		}
	}
	issue := c.State.Issue() != ""
	tip, err := branchTip(c, *lane)
	if err != nil {
		return Outcome{}, false, err
	}
	s := Sync{At: c.Now, Siblings: siblings, Merged: merged}
	// The sync sends the lane back to a fresh round, so an issue lane
	// reserves its whole found_at again first, and a reservation needing no
	// widening is judged again against the same person's other copy
	// (reserveOnLeavingLand; dcn-2610171009498218, dcn-2610300422481486), before
	// anything changes locally: a refused widening leaves the branch and the
	// worktree at the judged head, and the retry finds no merge of its own to
	// read as a foreign move of the branch.
	var reserved string
	if tip != lane.HeadSHA {
		// A call killed after its merge commit and before its state write:
		// found, when the tip is exactly that merge, its parents read as
		// stored.
		parents, _ := gitutil.RunCappedAsStored(c.RepoRoot, maxGitOutput, "rev-list", "--parents", "-n", "1", tip, "--")
		if f := strings.Fields(parents); len(f) != 3 || f[1] != lane.HeadSHA || f[2] != merged {
			return Outcome{}, false, refuse(string(StageLand), "", lane.ID,
				fmt.Sprintf("%s moved to %s, which is not a sync of the judged head %s", lane.Branch, shortSHA(tip), shortSHA(lane.HeadSHA)),
				"restore the branch to the judged head, then run `abcd implement step` again")
		}
		if reserved, err = reserveOnLeavingLand(c.RepoRoot, c.State, *lane, StageValidate, c.Now); err != nil {
			return Outcome{}, false, err
		}
	} else {
		// The merge starts from a clean worktree, so the only change a merge
		// stopped at its deadline can leave is the loop's own, and undoing
		// it (undoStalledSync) never resets away a change the loop did not
		// make.
		if dirty, err := pickGit(lane.Worktree, gitutil.StatusArgs("--porcelain", "-z", "--untracked-files=all")...); err != nil {
			return Outcome{}, false, fmt.Errorf("reading the lane's worktree: %w", err)
		} else if dirty != "" {
			return Outcome{}, false, refuse(string(StageLand), "", lane.ID, "the lane's worktree holds uncommitted changes, so the sync with "+def+" is not merged over them",
				"remove them from the lane's worktree, a spec left for the landing included, since the merge runs only over a clean one and a commit moves the branch off the judged head, then run `abcd implement step` again; settle that spec again when the landing's first step asks for it after the sync's round")
		}
		if err := syncSubmoduleRefusal(*lane, def); err != nil {
			return Outcome{}, false, err
		}
		if reserved, err = reserveOnLeavingLand(c.RepoRoot, c.State, *lane, StageValidate, c.Now); err != nil {
			return Outcome{}, false, err
		}
		msg := syncMessage(*lane, c.State.RunID, def, merged, siblings)
		if err := syncMerge(lane.Worktree, msg, merged); isHeldStop(err) {
			// The merge asks the drive's comparison first and is not run on
			// a difference, so there is nothing to abort or undo.
			r, _ := heldStopOf(err)
			return Outcome{}, false, r
		} else if cs := (*checkedOutSubmodule)(nil); errors.As(err, &cs) {
			// A submodule checked out since the read above: nothing merged.
			return Outcome{}, false, submoduleRefusal(*lane, def, cs)
		} else if errors.Is(err, errCommitStalled) {
			return Outcome{}, false, undoStalledSync(*lane, def, err)
		} else if err != nil {
			// The reads after a failed merge go through the working-tree
			// runner, which asks the drive's comparison too: a stop there
			// is the step's, never no conflict or no merge to abort, and
			// what git's merge left in the lane is said.
			conflicted, cerr := unmergedPaths(lane.Worktree)
			if r, ok := heldStopOf(cerr); ok {
				return Outcome{}, false, mergeLeft(r, *lane, def)
			}
			// A merge the repository refused before it began (its
			// merge.verifySignatures, say) left none to abort.
			_, merr := pickGit(lane.Worktree, "rev-parse", "-q", "--verify", "MERGE_HEAD")
			if r, ok := heldStopOf(merr); ok {
				return Outcome{}, false, mergeLeft(r, *lane, def)
			}
			if merr == nil {
				if _, aerr := pickGit(lane.Worktree, "merge", "--abort"); aerr != nil {
					if r, ok := heldStopOf(aerr); ok {
						return Outcome{}, false, mergeLeft(r, *lane, def)
					}
					return Outcome{}, false, fmt.Errorf("aborting the sync's merge in the lane's worktree: %w", aerr)
				}
			}
			paths := strings.FieldsFunc(conflicted, func(r rune) bool { return r == 0 })
			if len(paths) == 0 {
				return Outcome{}, false, refuse(string(StageLand), "", lane.ID, "git could not merge "+def+" into "+lane.Branch+": "+fsutil.RedactHome(err.Error()),
					"settle what git reports in the lane's worktree, then run `abcd implement step` again")
			}
			generated := false
			if issue {
				// An issue lane's conflict goes to an implementer only when
				// every path is a file origin's default branch declares
				// generated; any other is a person's (dcn-2610161040384068).
				gen, unread := claim.GeneratedFiles(c.RepoRoot)
				if others := undeclared(paths, gen); len(others) > 0 {
					return Outcome{}, false, undeclaredConflict(*lane, def, merged, others, unread)
				}
				generated = true
			}
			s.Conflicted, s.Paths = true, paths
			if err := writeSyncBriefFor(c, *lane, len(lane.Syncs)+1, def, &s, generated); err != nil {
				return Outcome{}, false, err
			}
			lane.Syncs = append(append([]Sync{}, lane.Syncs...), s)
			return Outcome{Goto: StageValidate, LandLeft: true, Reservation: reserved, Note: conflictNote(lane.ID, def, merged, paths, siblings, s.Brief)}, true, nil
		}
		if tip, err = branchTip(c, *lane); err != nil {
			return Outcome{}, false, err
		}
	}
	s.Head = tip
	lane.HeadSHA = tip
	lane.Syncs = append(append([]Sync{}, lane.Syncs...), s)
	return Outcome{Goto: StageValidate, LandLeft: true, Reservation: reserved, Note: fmt.Sprintf("synced %s with %s at %s, because %s: merge commit %s; a fresh round judges it, and counts no fix round",
		lane.ID, termsafe.Sanitize(def), shortSHA(merged), syncCause(termsafe.Sanitize(def), termsafe.SanitizeAll(siblings)), shortSHA(tip))}, true, nil
}

// mergeLeft is the drive's comparison's stop r met after git's merge of def
// into the lane failed: the step stopped there, and a merge git began may be
// left in progress in the lane's worktree, which the step neither read nor
// aborted.
func mergeLeft(r *Refusal, lane Lane, def string) *Refusal {
	left := *r
	left.Lane = lane.ID
	left.Reason = "git could not merge " + def + " into " + lane.Branch + ", and then " + r.Reason +
		"; so the comparison stopped the step, and a merge may be left in progress in the lane's worktree (" + fsutil.RedactHome(lane.Worktree) + ")"
	left.Remedy = strings.TrimSuffix(r.Remedy, "; nothing was made") + "; then, in the lane's worktree, run `git merge --abort` if `git rev-parse -q --verify MERGE_HEAD` names a merge, and run `abcd implement step` again"
	return &left
}

// undeclared is the paths of ps that gen does not hold as generated files.
func undeclared(ps []string, gen claim.Generated) []string {
	var out []string
	for _, p := range ps {
		if !gen.Is(p) {
			out = append(out, p)
		}
	}
	return out
}

// undeclaredConflict is the refusal of an issue lane whose merge of the
// default branch conflicts on paths no declaration names generated: a
// person's to resolve, so it cannot change, and the drain hands the lane back
// at once (stuck.go). The merge was aborted and nothing is pushed. unread is
// why the declaration could not be read, "" when it was.
func undeclaredConflict(lane Lane, def, merged string, paths []string, unread string) *Refusal {
	names := termsafe.SanitizeAll(paths)
	for i, p := range names {
		names[i] = strconv.Quote(p)
	}
	named := namedPaths(names)
	reason := fmt.Sprintf("merging %s at %s into %s conflicts in %s, which %s's default branch does not declare generated (linguist-generated in .gitattributes), so the lane is a person's: the merge is aborted with the branch unchanged, and nothing is pushed",
		termsafe.Sanitize(def), shortSHA(merged), termsafe.Sanitize(lane.Branch), named, Remote)
	if unread != "" {
		reason += "; the declaration could not be read (" + termsafe.Sanitize(unread) + "), so no file was taken as generated"
	}
	r := refuse(string(StageLand), "", lane.ID, reason,
		"a person merges "+Remote+"/"+termsafe.Sanitize(def)+" into the lane's branch resolving "+named+", or hands the lane back so the issue is built again")
	r.final = "its merge of " + Remote + "'s default branch conflicts in " + named + ", which is not declared generated"
	return r
}

// resyncLane is an issue lane's landing entering its sync again, from the
// arming or the merge wait, because the forge reports its open pull request
// conflicting (spc-2610161044461448 step 13): where a merge of tracking, just
// fetched, and the pushed head conflicts, as the forge merges, in files origin
// declares generated alone, or in none (the forge's verdict stale), an armed
// merge is withdrawn first, as a step of its own whose state is written before
// any merge is tried, and the step after it, finding the conflict again at the
// arming, merges the default branch into the lane as its sync merges it, the
// push and the arming to be made again over the merge
// once a fresh round, or the implementer it goes to, has judged it; the
// records and the pull request are kept. Any other conflict is refused for a
// person, as before (conflictRefusal).
func resyncLane(c Context, lane *Lane, def, tracking string, m mergeability) (Outcome, error) {
	if why := failedRecordsRound(c, *lane); why != "" {
		return Outcome{}, refuse(string(StageLand), "", lane.ID, "pull request #"+strconv.Itoa(lane.PR)+" conflicts with "+def+", and "+why+"; a sync's fresh round would not hear of it",
			"settle the finding yourself on the lane's branch, or hand the lane back; the loop does not sync over it")
	}
	if due, err := recordsRoundWanted(c, *lane); err != nil {
		return Outcome{}, err
	} else if why := recordsParked(c, *lane); due && why != "" {
		return Outcome{}, refuse(string(StageLand), "", lane.ID, "pull request #"+strconv.Itoa(lane.PR)+" conflicts with "+def+", and its records commit went to a person before any round: "+why+"; a sync's fresh round would not hear of it",
			"settle it yourself on the lane's branch, or hand the lane back; the loop does not sync over it")
	}
	ld := lane.Landing
	f := localConflict(c.RepoRoot, tracking, ld.Pushed)
	if f.err != nil {
		return Outcome{}, conflictRefusal(c, *lane, def, tracking, m)
	}
	if len(f.paths) > 0 {
		gen, _ := claim.GeneratedFiles(c.RepoRoot)
		if len(undeclared(f.paths, gen)) > 0 {
			return Outcome{}, conflictRefusal(c, *lane, def, tracking, m)
		}
	}
	n := strconv.Itoa(lane.PR)
	// The pushed head already holding the default branch leaves nothing to
	// merge: the forge's verdict is stale, and the landing waits on it as
	// before, its arming untouched.
	if on, err := gitutil.IsAncestorAsStored(c.RepoRoot, tracking, lane.HeadSHA); err != nil {
		return Outcome{}, fmt.Errorf("placing %s/%s on %s: %v", Remote, def, lane.ID, err)
	} else if on {
		return Outcome{}, contend(string(StageLand), "", lane.ID,
			"pull request #"+n+" is reported conflicting, but "+lane.Branch+" already holds "+Remote+"/"+def+" ("+m.note()+")",
			"run `abcd implement step` again once the forge has computed its mergeability again")
	}
	if ld.Armed {
		// The withdrawal is a step of its own, its state written before the
		// merge is tried: a merge refused after it (a worktree with a
		// person's changes, a moved tip, a hook or signing that stalls) would
		// otherwise discard the state, leaving the lane recorded armed while
		// the forge holds nothing armed, its merge wait for ever. The next
		// step reaches the arming, finds the conflict again and enters the
		// sync with nothing armed.
		v, unread, err := readQueue(c, *lane)
		if err != nil {
			return Outcome{}, err
		}
		if unread != "" {
			return Outcome{}, contend(string(StageLand), "", lane.ID,
				"pull request #"+n+" started to conflict with "+def+", and its arming could not be read ("+unread+"), so it is left as it is",
				"run `abcd implement step` again")
		}
		if err := landing.WithdrawArming(gateForge(c, *lane), n, v.ID, v.AutoMergeRequest != nil, v.queued()); err != nil {
			if r := netFailure(StageLand, lane.ID, "gh pr merge", err); r != nil {
				return Outcome{}, r
			}
			return Outcome{}, refuse(string(StageLand), "", lane.ID, "pull request #"+n+" started to conflict with "+def+", and the loop could not withdraw its arming: "+forgeWhy(err),
				"withdraw it yourself (`gh pr merge "+n+" --disable-auto`, and take it out of the merge queue on its page), then run `abcd implement step` again")
		}
		if err := confirmWithdrawn(c, *lane, StageLand); err != nil {
			return Outcome{}, err
		}
		ld.Merge, ld.Armed = "", false
		return Outcome{Stay: true, Note: "pull request #" + n + " started to conflict with " + def + " (" + m.note() +
			"), so its armed merge is withdrawn, and armed again once the lane's sync is pushed; the next step enters the sync"}, nil
	}
	again := resyncedLanding(*ld)
	lane.Landing = &again
	out, _, err := mergeDefault(c, lane, def, tracking, nil)
	if err != nil {
		return Outcome{}, err
	}
	out.Note = "pull request #" + n + " started to conflict with " + def + " (" + m.note() + "), so the lane entered its sync again: " + out.Note
	return out, nil
}

// resyncedLanding is ld as the lane's sync starts it again: nothing pushed or
// armed, and a new head's counts of toggles and re-arms. The removal last armed
// again for is kept, since the forge's last removal is read whatever head it
// was at, and the arming after the sync sets ArmedAt anew.
func resyncedLanding(ld Landing) Landing {
	ld.Pushed, ld.PreflightReceipt, ld.CheckWaitSince, ld.Merge, ld.Armed, ld.Toggles, ld.Rearms = "", "", nil, "", false, 0, 0
	ld.GateUnreadSince = nil
	return ld
}

// conflictNote is the record's line for a conflicting sync. The paths are
// git's, named by the repository's files, the siblings the state's and the
// default branch the remote's: each is masked where the line is composed, so
// no caller of the outcome is handed one raw (the state masks the record only
// when it is written).
func conflictNote(laneID, def, merged string, paths, siblings []string, brief string) string {
	return fmt.Sprintf("the sync of %s with %s at %s conflicted in %s (%s landed first); the merge is aborted with the branch unchanged, and a fresh implementer resolves it from %s",
		laneID, termsafe.Sanitize(def), shortSHA(merged), strings.Join(termsafe.SanitizeAll(paths), ", "),
		strings.Join(termsafe.SanitizeAll(siblings), ", "), brief)
}

// undoStalledSync undoes a sync's merge stopped at its deadline (a
// pre-merge-commit hook or a signing prompt nobody answered). Git stopped
// there has written the merged result to the lane's index and files and
// recorded no merge to abort, so every later step would be refused over it
// (iss-2610111729399920). While the lane's HEAD is still the judged head, the
// attempt is the loop's own (the merge began from a clean worktree), and the
// worktree is reset to that head (resetLaneTree), as a restart resets it; the
// refusal names what was undone. A HEAD that moved is left as it is: the next
// step finds the merge commit, or refuses the branch.
func undoStalledSync(lane Lane, def string, stalled error) error {
	reason := "git could not merge " + def + " into " + lane.Branch + ": " + fsutil.RedactHome(stalled.Error())
	remedy := "answer the repository's signing prompt, or settle the hook that waits, then run `abcd implement step` again"
	head, err := pickGit(lane.Worktree, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	if head = strings.TrimSpace(head); err != nil || head != lane.HeadSHA {
		return refuse(string(StageLand), "", lane.ID, reason+"; the lane's HEAD is no longer the judged head "+shortSHA(lane.HeadSHA)+", so nothing was undone",
			"settle what git reports in the lane's worktree, then run `abcd implement step` again")
	}
	if err := resetLaneTree(lane.Worktree, lane.HeadSHA); err != nil {
		return refuse(string(StageLand), "", lane.ID, reason+"; undoing the stopped merge failed too: "+fsutil.RedactHome(err.Error()),
			"reset the lane's worktree to its judged head "+lane.HeadSHA+" (`git reset --hard`), then run `abcd implement step` again")
	}
	return refuse(string(StageLand), "", lane.ID,
		reason+"; the loop's merge attempt is undone: the merged result git had staged is reset away, and the lane's worktree is clean at its judged head "+shortSHA(lane.HeadSHA),
		remedy)
}

// syncMerge merges merged into the lane's worktree with a merge commit, as the
// person's own `git merge` makes it (commitGit): the repository's merge
// drivers, hooks, commit signing and signature check run
// (iss-2610111729399920), and its content filters run on the files the merge
// writes and when merge.renormalize is on, left as the repository set them
// (abcd-fixes-what-it-adds). Nothing is added to its command line for
// submodules, so the hooks it runs read each submodule's ignore setting as
// the repository sets it.
//
// Where the lane's index records a gitlink with a repository checked out at
// its path, whether or not .gitmodules names it (checkedOutGitlink), the
// merge is not made and a *checkedOutSubmodule says which path: git's merge
// first saves the lane's changes, which can start a status inside that
// submodule, under its own settings, and no command-line form reaches that
// without reaching the merge's hooks too. A gitlink with nothing checked
// out merges as before.
func syncMerge(dir, msg, merged string) error {
	if err := checkedOutGitlink(dir); err != nil {
		return err
	}
	_, err := commitGit(dir, "merge", "--no-ff", "--no-edit", "-m", msg, merged)
	return err
}

// syncSubmoduleRefusal is the refusal of a sync that is not merged over a
// checked-out submodule of the lane's worktree (checkedOutGitlink), made
// before anything changes, the reservation included; nil when there is none.
func syncSubmoduleRefusal(lane Lane, def string) error {
	err := checkedOutGitlink(lane.Worktree)
	var cs *checkedOutSubmodule
	if !errors.As(err, &cs) {
		return err
	}
	return submoduleRefusal(lane, def, cs)
}

// submoduleRefusal is the refusal of a sync not merged over the checked-out
// submodule cs names. The path is the lane's index's, the default branch's
// name origin's and the branch the lane's, so each goes through
// termsafe.Sanitize, as undeclaredConflict's do.
func submoduleRefusal(lane Lane, def string, cs *checkedOutSubmodule) error {
	path, def, branch := termsafe.Sanitize(cs.Path), termsafe.Sanitize(def), termsafe.Sanitize(lane.Branch)
	return refuse(string(StageLand), "", lane.ID,
		fmt.Sprintf("the lane's index records a submodule at %q with a repository checked out there, so the sync with %s is not merged: git's merge can start a status inside that submodule, under its own settings, and the drive does not change what the merge's hooks see to stop it", path, def),
		"merge "+Remote+"/"+def+" into "+branch+" yourself in the lane's worktree "+termsafe.Sanitize(fsutil.RedactHome(lane.Worktree))+" (`git merge --no-ff "+Remote+"/"+def+"`), or remove the checkout at "+path+" there, then run `abcd implement step` again")
}

// unmergedPaths is the NUL-separated list of the paths a failed merge left
// unmerged in the lane's worktree at dir: a diff of the index with the
// working tree (gitutil.DiffWorktreeArgs), which starts nothing inside a
// submodule.
func unmergedPaths(dir string) (string, error) {
	return pickGit(dir, gitutil.DiffWorktreeArgs("--name-only", "--diff-filter=U", "-z")...)
}

// writeSyncBrief renders the brief of the fresh implementer a conflicting sync
// goes to, and names it and its receipt on s.
func writeSyncBrief(c Context, lane Lane, n int, def string, s *Sync) error {
	return writeSyncBriefFor(c, lane, n, def, s, false)
}

// writeSyncBriefFor is writeSyncBrief, saying, when generated, that every
// conflicting path is a file the repository declares generated, to be
// regenerated rather than merged by hand.
func writeSyncBriefFor(c Context, lane Lane, n int, def string, s *Sync, generated bool) error {
	dir, err := laneFile(c.State.RunID, lane.ID, StageValidate, fmt.Sprintf("%s/%d", SyncDirName, n))
	if err != nil {
		return err
	}
	laneDir, err := laneRel(c.State.RunID, lane.ID, StageValidate)
	if err != nil {
		return err
	}
	inLane := strings.TrimPrefix(dir, laneDir+"/")
	s.Brief, s.Receipt = dir+"/"+BriefFileName, dir+"/"+ReceiptFileName
	// The paths are git's, named by the repository's files, and the branch,
	// worktree and siblings the state's: each is masked where the brief is
	// composed, so a file name with a line break cannot add a line to it
	// (the state masks them only when it is written). The default branch is
	// the remote's (refs/remotes/origin/HEAD, whose name git's ref grammar lets
	// carry a bidi rune, a tag letter or a C1 control) and the checkout root is
	// the machine's, so both are masked too. The root's home is kept: the
	// implementer writes its report and receipt at these paths.
	branch, worktree := termsafe.Sanitize(lane.Branch), termsafe.Sanitize(lane.Worktree)
	def = termsafe.Sanitize(def)
	at := func(rel string) string { return termsafe.Sanitize(abs(c.RepoRoot, rel)) }
	var b bytes.Buffer
	p := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	p("# Sync brief: %s of %s\n\n", lane.ID, c.State.RunID)
	if len(s.Siblings) == 0 {
		p("You are a fresh implementer. %s moved since this lane's base, and merging %s at %s into\n", def, def, s.Merged)
	} else {
		p("You are a fresh implementer. %s landed on %s since this lane's base, and merging %s at %s into\n", strings.Join(termsafe.SanitizeAll(s.Siblings), ", "), def, def, s.Merged)
	}
	p("`%s` conflicted. The loop aborted that merge, so the branch is where its validators left it.\n\n", branch)
	p("The conflicting paths:\n\n")
	for _, path := range s.Paths {
		p("- `%s`\n", termsafe.Sanitize(path))
	}
	if generated {
		p("\nEvery one of them is a file the repository declares generated (`linguist-generated` in its\n")
		p(".gitattributes): do not merge its text by hand. Take either side, regenerate it with the\n")
		p("repository's own generator as its definition of done names it, and commit the regenerated file\n")
		p("in the merge.\n")
	}
	p("\nIn the worktree `%s`, merge %s into `%s` with a merge commit (`git merge %s`; never a\n", worktree, s.Merged, branch, s.Merged)
	p("rebase), resolve each conflict keeping both lanes' intent, and commit the merge. The merged sha must be an\n")
	p("ancestor of your head; a fresh round of validators judges it.\n\n")
	p("Your brief as the lane's implementer: `%s`\n\n", at(lane.Brief))
	p("%s", standingFilesRule)
	p("## What you hand back\n\n")
	p("- your report, at `%s` (in the receipt: `%s/%s`)\n", at(dir+"/"+ReportFileName), inLane, ReportFileName)
	p("- the definition of done's whole output, at `%s` (in the receipt: `%s/%s`)\n", at(dir+"/"+DoDFileName), inLane, DoDFileName)
	p("- the receipt, at `%s`: the lane receipt's fields — `schema_version` %d, `run_id` %q, `lane` %q,\n", at(s.Receipt), ReceiptSchemaVersion, c.State.RunID, lane.ID)
	p("  `branch` %q, `commits` (the merge commit and any you made), `definition_of_done`, `report`, and an optional `model`.\n", branch)
	return writeRoundFile(c.RepoRoot, s.Brief, b.Bytes())
}

// verifySync verifies the receipt of the implementer a conflicting sync went
// to: as a fix receipt is, and with the merged sha an ancestor of the new head
// as stored, so no replace ref, graft file or commit-graph gives the head a
// parent it does not store. A receipt that hands the lane back ends there.
func verifySync(c Context, lane *Lane, receiptRel string) error {
	s := lane.pendingSync()
	if err := verifyLaneReceipt(c, lane, receiptRel, s.Receipt); err != nil {
		return err
	}
	// A hand-back has discarded the lane's branch, so there is no merge and no
	// fix to ask it for; the hand-in records it, as at every other round.
	if lane.HandBack != nil {
		return nil
	}
	on, err := gitutil.IsAncestorAsStored(c.RepoRoot, s.Merged, lane.HeadSHA)
	if s.isPreflightFix() {
		if err := verifyPreflightFix(*lane, *s, err == nil && on); err != nil {
			return err
		}
	} else if err != nil || !on {
		return refuse("receipt", "", lane.ID,
			fmt.Sprintf("%s's head %s does not contain %s, the default branch's sha the sync merges in", lane.Branch, shortSHA(lane.HeadSHA), shortSHA(s.Merged)),
			"merge "+s.Merged+" into "+lane.Branch+" with a merge commit (never a rebase), then hand the receipt back")
	}
	syncs := append([]Sync{}, lane.Syncs...)
	syncs[len(syncs)-1].Head = lane.HeadSHA
	lane.Syncs = syncs
	return nil
}
