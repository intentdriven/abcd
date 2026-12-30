package sweep

// apply.go is `--apply` for worktrees (spc-2610230730269295, step 2): the dry
// run's judgement, then each row acted on. A remove row is reclaimed through
// the store's PruneOne, the one reclaim primitive, which before `git worktree
// remove` probes that one worktree's liveness afresh and then reads it for
// work no status lists. A
// save-patch row has the salvage the judgement collected written to the notes
// archive, and the worktree kept. Every other row is kept. Nothing is forced,
// no process is stopped, and the embargo store and a worktree outside the
// store are never acted on: the dry run keeps both, PruneOne refuses a name
// its lane does not hold, and the salvage refuses either.

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	store "github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// runApply judges the repository at repoRoot as runDry does, then acts on each
// row, which carries its Outcome:
//
//   - a remove row is reclaimed through the store's PruneOne, whose PreRemove
//     makes a fresh probe of that one worktree before its removal: a
//     new process listing, the reservations the caller read, the build
//     loop's runs and the owner check. Any hold keeps it, naming the hold;
//   - a save-patch row has its salvage written (plan.save), its outcome
//     saved and its reason naming the entry; the worktree is kept;
//   - every other row is kept, with the dry run's reason.
//
// A dry run that refuses is returned as runDry returns it. A prune that
// refuses or faults, or whose reclaim fails (the store keeps such a worktree
// with no error, as it keeps one it chose to; see failedReclaim), or a
// salvage that cannot be written, keeps that worktree, naming why, and the
// run carries the first such fault as its Refusal, which is also returned as
// the error, so ExitCode reads ExitRefused; the other rows are still acted
// on, each being its own judgement.
func runApply(ctx context.Context, repoRoot string, o Options) (Result, error) {
	res, pl, err := judgeRepo(ctx, repoRoot, o, true)
	if err != nil {
		return res, err
	}
	for i := range res.Rows {
		res.Rows[i] = heldToShown(res.Rows[i], o.shown)
	}
	// The prune asks the forge too, so it is handed the client the judgement
	// pinned to origin's repository.
	o = pl.o
	res.Applied = true
	prune := o.pruneOne
	if prune == nil {
		prune = store.PruneOne
	}
	var fault error
	for i := range res.Rows {
		row := &res.Rows[i]
		row.Outcome = OutcomeKept
		// A run whose context has ended acts on nothing more: each removal
		// starts only while the run is live, and none is cut off once begun
		// (the store's prune takes no context), so the run stops between
		// removals, never inside one.
		if row.Action == ActionRemove || row.Action == ActionSavePatch {
			if err := ctx.Err(); err != nil {
				row.Reason = clean("the run was stopped before this worktree was acted on, so it is kept as it was; " + row.Reason)
				if fault == nil {
					fault = fmt.Errorf("the run was stopped before every worktree was acted on: %w", err)
				}
				continue
			}
		}
		switch row.Action {
		case ActionRemove:
			if err := pl.j.remove(ctx, repoRoot, pl.srcs[i], o, prune, row); err != nil && fault == nil {
				fault = err
			}
		case ActionSavePatch:
			if err := pl.save(i, row); err != nil && fault == nil {
				fault = err
			}
		}
	}
	if fault != nil {
		_, err := refused(fault)
		res.Refusal = err.Error()
		return res, err
	}
	return res, nil
}

// remove reclaims the store worktree src through prune, marking row with the
// outcome. A prune refusal or fault is returned, and row kept naming it.
//
// The sweep abcd runs on its own has nobody to run a dry run for it, so it
// draws one of the removal itself (iss-2611281623098395): every path the
// removal takes that no commit holds, drawn here and again at the last check
// before it. A worktree that differs, or a draw that cannot be had, keeps it;
// a removed one's row says what was listed.
func (j judge) remove(ctx context.Context, repoRoot string, src store.Row, o Options,
	prune func(string, string, store.PruneOptions) (store.Pruned, error), row *Row) error {
	var (
		last    Liveness
		asked   bool
		ignored *store.IgnoredState
		drawn   loop.DrawnRemoval
		changed string
	)
	if o.keepIgnored {
		drawn = loop.DrawRemoval(ctx, repoRoot, src.Abs)
	}
	opts := store.PruneOptions{
		Forge: o.Forge,
		Held:  o.Held,
		Cwd:   o.Cwd,
		// The probe the dry run made read the process table once, before any
		// removal; a process that started since is seen only by a new one, so
		// each removal makes its own, inside the prune. What still comes before
		// git's removal is, in the sweep abcd runs on its own, the listing of
		// ignored files below, and then the prune's read for work no status
		// lists.
		PreRemove: func(abs string) (bool, string) {
			asked = true
			fresh := j
			fresh.probe = newProbe(ctx, o.Probe)
			last = fresh.liveness(abs)
			if last.Held || !o.keepIgnored {
				return last.Held, last.Reason
			}
			// The sweep abcd runs on its own reads the ignored files once
			// more, with the probe: one written since the judgement is deleted
			// by a removal git does not refuse.
			if ignored = ignoredFor(abs, o.ignored); ignored != nil {
				why, _ := ignoredKept(*ignored)
				return true, why
			}
			if changed = drawn.Changed(ctx); changed != "" {
				changed = "the worktree is not as abcd's own dry run of its removal showed it: " + changed
				return true, changed
			}
			return false, ""
		},
	}
	got, err := prune(repoRoot, filepath.Base(filepath.Clean(src.Abs)), opts)
	if err != nil {
		row.Reason = clean("the store's prune refused: " + err.Error())
		return err
	}
	if len(got.Rows) != 1 {
		row.Reason = "the store's prune answered for no single worktree"
		return errors.New("sweep: the store's prune answered for no single worktree")
	}
	pr := got.Rows[0]
	row.Unseen = pr.Unseen
	if pr.Outcome == store.OutcomeReclaimed {
		row.Outcome = OutcomeRemoved
		if pr.Archive != "" {
			row.Reason += "; its notes were archived to " + pr.Archive
		}
		if listed := drawn.Listed(); listed != "" {
			row.Reason += "; " + clean(listed)
		}
		return nil
	}
	// Kept by the store, or by the fresh probe: the prune row's reason is
	// already masked and home-redacted.
	if ignored != nil && !last.Held {
		// Kept by the second read of its ignored files: the row says so as the
		// judgement's own keep would, with the paths found.
		row.Ignored = ignored
		*row = keptForIgnored(*row, *ignored)
		row.Outcome = OutcomeKept
		row.Reason = clean("at the last check before removal, " + row.Reason)
	} else if changed != "" {
		row.Reason = clean("kept at the last check before removal: " + changed)
		row.Evidence = append(row.Evidence, Evidence{Kind: KindDryRun, Strength: Proven, Detail: clean(changed)})
	} else if last.Held {
		row.Reason = "held at the last check before removal: " + pr.Reason
		for _, e := range last.Evidence {
			e.Detail = clean(e.Detail)
			row.Evidence = append(row.Evidence, e)
		}
	} else {
		row.Reason = "kept by the store's prune: " + pr.Reason
	}
	if failedReclaim(pr, asked, last.Held || ignored != nil || changed != "") {
		row.Reason = "the store's prune failed, so the worktree is kept: " + pr.Reason
		return errors.New("sweep: the store's prune failed on " + src.Name + ": " + pr.Reason)
	}
	return nil
}

// archiveFailed opens the reason the store's prune keeps a worktree with when
// its notes could not be archived: the one failure it reports before the
// check before removal is asked, so known only by its reason.
const archiveFailed = "the notes could not be archived: "

// failedReclaim reports whether the store's prune kept pr, a worktree it was
// asked to reclaim, because the reclaim failed rather than by a keep of its
// own (outside, unjudged, locked, its own directory, the loop's hold, dirty,
// unmerged, work no status lists) or the check before removal (asked, held: whether PreRemove was
// asked, and whether it held the worktree). A failure is:
//
//   - no removal by `git worktree remove`: the check was asked and let it go,
//     and the read for unseen work after it held nothing (a hold, a lane a
//     fenced launch took before that read among them, is the first case
//     below, pr.Unseen). git refused, or was never started because a launch
//     took the lane after that read;
//   - the archive entry written for a worktree the check held not taken
//     back: the row still names the entry;
//   - the notes not archived, before the check is asked: by its reason.
func failedReclaim(pr store.PruneRow, asked, held bool) bool {
	switch {
	case pr.Unseen != "":
		// Read after the check before removal let the worktree go. An archive
		// entry the row still names is one the prune could not take back.
		return pr.Archive != ""
	case asked && !held:
		return true
	case asked:
		return pr.Archive != ""
	}
	return strings.HasPrefix(pr.Reason, archiveFailed)
}
