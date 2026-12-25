package worktree

// prune.go reclaims what has merged (spc-2609301811532881, step 4): a
// worktree that passes the proof of belonging, whose branch has merged, whose
// tree is clean and in which unseen.go's check finds no work a status leaves
// out (a flagged file, or a submodule's working tree or repository), has its
// local tier archived and is then removed by `git worktree remove`, never
// forced. Everything else stays and is named with
// why. The store deletes only what passes its proof of belonging
// (adr-2609091248200336), and nothing git did not delete.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// A prune row's outcome.
const (
	OutcomeReclaimed    = "reclaimed"
	OutcomeWouldReclaim = "would reclaim"
	OutcomeKept         = "kept"
)

// Held is what the build loop holds in the lane: the worktrees a run whose
// state is not complete names, by their name in the lane, and the runs whose
// state could not be read, each of which holds every worktree named after it.
type Held struct {
	// Names maps a worktree's name in the lane to the run holding it.
	Names map[string]string
	// Runs are the run ids whose state could not be read.
	Runs []string
}

// By is the run holding the worktree called name, or "".
func (h Held) By(name string) string {
	if run := h.Names[name]; run != "" {
		return run
	}
	for _, run := range h.Runs {
		if strings.HasPrefix(name, run+"-") {
			return run
		}
	}
	return ""
}

// HeldReader reads what the build loop holds for the repository at
// repoRoot. The loop imports this package, so it is handed in, the shape the
// status block's lane reader takes.
type HeldReader func(repoRoot string) (Held, error)

// PruneOptions is one prune run.
type PruneOptions struct {
	// DryRun archives and removes nothing, and reports the rows a real run
	// would.
	DryRun bool
	// Forge is asked once for the merged judgement; nil asks none.
	Forge GH
	// Held reads what the build loop holds. It is required: a run that cannot
	// tell what the loop holds removes nothing.
	Held HeldReader
	// Cwd is prune's own working directory; the worktree holding it is kept.
	Cwd string
	// Now stamps the archive entry; nil is the clock.
	Now func() time.Time
	// PreRemove is the caller's own check on a worktree prune is about to
	// remove, given its absolute path: asked after every refusal, the merged
	// judgement and the archive's flush, with only prune's read for work no
	// status lists (HoldsUnseen) between it and `git worktree remove`. A keep
	// keeps the worktree with reason and takes back
	// the archive entry just written for it. A dry run asks it at the same
	// point, so it reports the row a real run would. nil checks nothing more.
	PreRemove func(abs string) (keep bool, reason string)
	// Admitted, when set, binds a real run to the dry run it stands on: each
	// worktree that dry run would reclaim, by name, with its row's Digest. A
	// worktree is removed only when its row, judged again before the removal,
	// has the digest the dry run's had; any other is kept,
	// naming the dry run. nil is no binding.
	Admitted map[string]string
	// QuietDays is the quiet window in days (QuietDays reads it): an
	// unmerged worktree with no activity inside it and no open pull request
	// is a quiet candidate. 0 judges no worktree quiet.
	QuietDays int
	// Yes names the quiet candidates to reclaim. Each must be in the lane, or
	// the run is refused before anything is removed; a named worktree that is
	// not a quiet candidate this run is kept, saying why.
	Yes []string
	// TrimCache trims the Go build cache (TrimGoCache) after Prune has removed
	// at least one worktree, or, under a dry run, would have. nil trims
	// nothing, and PruneOne never does: a caller walking the lane one name at
	// a time would walk the whole cache once a name.
	TrimCache func(dryRun bool, now time.Time) CacheTrim
}

// PruneRow is one worktree's outcome.
type PruneRow struct {
	Name    string `json:"name"`
	Branch  string `json:"branch"`
	Path    string `json:"path"`
	Where   string `json:"where"`
	Outcome string `json:"outcome"`
	// Reason says why a kept worktree was kept.
	Reason string `json:"reason,omitempty"`
	// Notes is how much of the local tier a reclaimed worktree had archived,
	// "none" for an absent or empty tier.
	Notes string `json:"notes,omitempty"`
	// Archive names the notes entry written, home-redacted.
	Archive string `json:"archive,omitempty"`
	// Unseen says, in a few words, what kept the row at the read for work no
	// status lists made immediately before the removal (HoldsUnseen), "" for
	// any other row: a keep prune chose, not a removal that failed.
	Unseen string `json:"kept_for_unseen_work,omitempty"`
	// Dossier is what a quiet candidate holds, so a person can choose to
	// name it.
	Dossier *Dossier `json:"dossier,omitempty"`
	// Ignored is what a reclaimed worktree, or one a dry run would reclaim,
	// took or takes with it unarchived: its ignored paths outside the local
	// tier (IgnoredForRemoval), or that they could not be listed. It informs
	// the person and keeps nothing; nil when there are none.
	Ignored *IgnoredState `json:"ignored,omitempty"`
}

// Digest is what a dry run's row binds the real run to: the worktree's
// branch, place, notes and the ignored files its removal takes. A prune's
// receipt keys on it and the real run compares it (PruneOptions.Admitted), so
// the two cannot judge a worktree by different fields.
func (r PruneRow) Digest() string {
	b, _ := json.Marshal(struct {
		Branch, Path, Where, Notes string
		Ignored                    *IgnoredState
	}{r.Branch, r.Path, r.Where, r.Notes, r.Ignored})
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// Pruned is Prune's answer.
type Pruned struct {
	Lane      string     `json:"lane"`
	DryRun    bool       `json:"dry_run"`
	Rows      []PruneRow `json:"rows"`
	ForgeNote string     `json:"forge_note,omitempty"`
	// CacheTrim is what the Go build cache's trim did; nil when none was asked
	// for or no worktree was removed.
	CacheTrim *CacheTrim `json:"cache_trim,omitempty"`
}

// Reclaimed counts the rows reclaimed, or that a dry run would reclaim.
func (p Pruned) Reclaimed() int {
	n := 0
	for _, r := range p.Rows {
		if r.Outcome == OutcomeReclaimed || r.Outcome == OutcomeWouldReclaim {
			n++
		}
	}
	return n
}

// Prune reclaims the merged, clean worktrees of the repository at repoRoot's
// lane. A store refusal (a symlinked level, one another account owns or
// others can write) is returned before anything is judged, and so is a
// failure to read what the build loop holds; otherwise every worktree is a
// row. After it removes a worktree it trims the Go build cache, if opts asks;
// what the trim finds is reported and never fails the run.
func Prune(repoRoot string, opts PruneOptions) (Pruned, error) {
	got, err := prune(repoRoot, "", opts)
	if err != nil || opts.TrimCache == nil || got.Reclaimed() == 0 {
		return got, err
	}
	now := time.Now
	if opts.Now != nil {
		now = opts.Now
	}
	trim := opts.TrimCache(opts.DryRun, now())
	got.CacheTrim = &trim
	return got, nil
}

// PruneOne is Prune for the one worktree called name in the repository's
// lane: the same proof, refusals, judgement, archive and removal, its answer
// the one row. A name the lane does not hold, a worktree outside the store
// among them, is refused before anything is archived or removed. Only that
// worktree is judged, so a caller walking the lane one name at a time does
// not judge every worktree once a call.
func PruneOne(repoRoot, name string, opts PruneOptions) (Pruned, error) {
	if name == "" {
		return Pruned{}, refuse("no worktree is named", "name a worktree of this repository's lane")
	}
	return prune(repoRoot, name, opts)
}

// prune is Prune and PruneOne's one path; only, when set, is the name of the
// one worktree in the lane it judges.
func prune(repoRoot, only string, opts PruneOptions) (Pruned, error) {
	if opts.Held == nil {
		return Pruned{}, errors.New("worktree: Prune needs a reader of what the build loop holds")
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	lane, err := LaneFor(repoRoot)
	if err != nil {
		return Pruned{}, err
	}
	var pick func(entry) bool
	if only != "" {
		pick = func(e entry) bool { return inLane(lane, only, e) }
	}
	es, note, err := scan(repoRoot, lane, opts.Forge, pick, nil)
	if err != nil {
		return Pruned{}, err
	}
	if only != "" && len(es) == 0 {
		return Pruned{}, refuse(fmt.Sprintf("this repository's lane holds no worktree named %q", only),
			"name one `abcd ahoy worktree list` shows in the store")
	}
	yes, err := namedInLane(lane, es, opts.Yes)
	if err != nil {
		return Pruned{}, err
	}
	held, err := opts.Held(repoRoot)
	if err != nil {
		return Pruned{}, fmt.Errorf("reading what the build loop holds: %w", err)
	}
	cwd := ""
	if opts.Cwd != "" {
		cwd = fsutil.RealExistingPath(opts.Cwd)
	}
	out := Pruned{Lane: fsutil.RedactHome(lane.Dir), DryRun: opts.DryRun, Rows: []PruneRow{}, ForgeNote: note}
	for _, e := range es {
		r := e.row(displayFor(e.where))
		row := PruneRow{Name: r.Name, Branch: r.Branch, Path: r.Path, Where: r.Where, Outcome: OutcomeKept}
		row.Reason = refusedFor(e, held, cwd)
		if row.Reason == "" {
			decide(repoRoot, lane, e, opts, yes[e.name], &row)
		}
		row.Reason = termsafe.Sanitize(fsutil.RedactHome(row.Reason))
		row.Unseen = termsafe.Sanitize(fsutil.RedactHome(row.Unseen))
		out.Rows = append(out.Rows, row)
	}
	return out, nil
}

// inLane reports whether e is the directory called name directly in lane,
// listed by git or not. The name is matched exactly and the real paths
// compared, so neither a path for a name nor an outside worktree sharing the
// base name selects anything.
func inLane(lane Lane, name string, e entry) bool {
	return e.name == name && e.where != WhereOutside &&
		fsutil.RealExistingPath(e.path) == fsutil.RealExistingPath(lane.Path(name))
}

// namedInLane checks every --yes name against the lane before anything is
// judged for removal: a name the lane does not hold refuses the run. The
// answer is the set of names, each one a worktree in the lane.
func namedInLane(lane Lane, es []entry, names []string) (map[string]bool, error) {
	yes := map[string]bool{}
	for _, name := range names {
		if !slices.ContainsFunc(es, func(e entry) bool { return inLane(lane, name, e) }) {
			return nil, refuse(fmt.Sprintf("--yes names %q, which this repository's lane does not hold; nothing was removed", name),
				"name a quiet candidate `abcd ahoy worktree prune` lists")
		}
		yes[name] = true
	}
	return yes, nil
}

// reasonDirty keeps a worktree with uncommitted changes, named or not:
// removal is never forced.
const reasonDirty = "dirty: uncommitted changes"

// decide is the outcome of a worktree no refusal keeps: reclaimed when merged
// and clean, a quiet candidate when quiet, and reclaimed when quiet, clean
// and named; kept otherwise, saying why. A named worktree goes through the
// same archive and removal as a merged one, never a path of its own.
func decide(repoRoot string, lane Lane, e entry, opts PruneOptions, named bool, row *PruneRow) {
	q := quietness{}
	if !e.merged.merged {
		q = quietFor(e, opts)
	}
	if q.quiet {
		row.Dossier = dossierFor(repoRoot, e, q)
	}
	switch {
	case q.quiet && !named:
		row.Outcome = OutcomeQuiet
	case named && !q.quiet:
		row.Reason = notQuiet(e, q, opts.QuietDays)
	case !e.clean:
		row.Reason = reasonDirty
	case !e.merged.merged && !named:
		row.Reason = "unmerged"
	default:
		reclaim(repoRoot, lane, e, opts, row)
		// The dossier is for a person still deciding; a reclaimed row's
		// recommendation would name a step already taken.
		if row.Outcome != OutcomeKept {
			row.Dossier = nil
		}
	}
}

// refusedFor is why e is kept whatever its state, in the spec's order, or ""
// for a worktree whose state then decides.
func refusedFor(e entry, held Held, cwd string) string {
	switch {
	case e.where == WhereOutside:
		return "outside the store; never touched"
	case e.reason != "":
		return e.reason
	case e.wt.Locked && e.wt.LockReason != "":
		return "locked by git: " + e.wt.LockReason
	case e.wt.Locked:
		return "locked by git"
	case cwd != "" && fsutil.PathWithin(cwd, fsutil.RealExistingPath(e.path), fsutil.CaseFoldingFS()):
		return "prune's own working directory"
	}
	if run := held.By(e.name); run != "" {
		return "held by the build loop's run " + run
	}
	return ""
}

// removeWorktree is `git worktree remove` without --force, run from the
// checkout. It is a variable only so a test can see when it is asked for.
var removeWorktree = func(repoRoot, path string) error {
	_, err := gitutil.Run(repoRoot, "worktree", "remove", "--", path)
	return err
}

// reclaim archives e's notes and removes it, or under a dry run reads the
// notes the archive would write and stops there. A failed archive or a git
// that refuses the removal keeps the worktree, naming why.
func reclaim(repoRoot string, lane Lane, e entry, opts PruneOptions, row *PruneRow) {
	notes, err := collectNotes(repoRoot, e.path)
	if err != nil {
		row.Reason = "the notes could not be archived: " + err.Error()
		return
	}
	row.Notes = notesCount(notes)
	// Read before the removal, which deletes what it names: the person sees
	// what went, or would go, with the worktree.
	ignored := ignoredGoing(e.path)
	if opts.DryRun {
		if keptByCaller(opts, e, row) || keptForUnseen(e, row) {
			return
		}
		row.Outcome, row.Ignored = OutcomeWouldReclaim, ignored
		return
	}
	entryDir := ""
	if len(notes) > 0 {
		entryDir, err = writeNotes(repoRoot, lane, e, notes, opts.Now())
		if entryDir != "" {
			row.Archive = termsafe.Sanitize(fsutil.RedactHome(entryDir))
		}
		if err != nil {
			row.Notes = ""
			row.Reason = "the notes could not be archived: " + err.Error()
			return
		}
	}
	// Work no status lists is read last, closest to the removal.
	if keptByAdmitted(opts, e, row) || keptByCaller(opts, e, row) || keptForUnseen(e, row) {
		// The tier still stands in the kept worktree, so the entry is a
		// second copy no removal will ever claim: taken back, it leaves no
		// orphan in the archive. The entry was made by this run alone.
		if entryDir != "" {
			if err := os.RemoveAll(entryDir); err != nil {
				row.Reason += "; its notes archive entry could not be taken back: " + causeOf(err)
				return
			}
			row.Archive = ""
		}
		return
	}
	// Without --force: git re-checks the tree and the lock as it removes, and
	// refuses a tree that changed since it was judged. The archive written
	// stays, since the tier still stands in the kept worktree.
	if opts.Admitted != nil {
		// keptByAdmitted read them again for this row; only the caller's check
		// and the read for unseen work have run since.
		ignored = row.Ignored
	}
	if err := removeWorktree(repoRoot, e.path); err != nil {
		// A launch that took the worktree since it was judged stops the removal
		// before git starts.
		row.Reason = notAsked(err, "git refused the removal: "+firstLine(err.Error()))
		row.Ignored = nil
		return
	}
	row.Outcome, row.Ignored = OutcomeReclaimed, ignored
}

// keptByAdmitted judges e's row again against the dry run opts.Admitted binds
// the run to, reading the ignored files its removal would take afresh, and on
// any difference marks row kept, naming that dry run. It checks nothing when
// no dry run is bound.
func keptByAdmitted(opts PruneOptions, e entry, row *PruneRow) bool {
	if opts.Admitted == nil {
		return false
	}
	row.Ignored = ignoredGoing(e.path)
	want, listed := opts.Admitted[row.Name]
	switch {
	case !listed:
		row.Reason = "not in the dry run this prune stands on, which kept it; run `abcd ahoy worktree prune --dry-run` again to see it"
	case want != row.Digest():
		row.Reason = "the dry run this prune stands on did not show it so: its branch, place, notes or the ignored files its removal takes changed since; run `abcd ahoy worktree prune --dry-run` again to see it"
	default:
		return false
	}
	row.Notes, row.Ignored = "", nil
	return true
}

// ignoredGoing is what a removal of the worktree at dir takes with it
// unarchived, for its prune row: its ignored paths outside the local tier,
// or that they could not be listed and why; nil when there are none. It
// informs and keeps nothing: a person's prune removes what it judged, and the
// row tells them what went with it.
func ignoredGoing(dir string) *IgnoredState {
	s, err := IgnoredForRemoval(dir)
	switch {
	case err != nil:
		return &IgnoredState{Paths: []string{}, Unread: true, Why: termsafe.Sanitize(fsutil.RedactHome(err.Error()))}
	case s.Unread || s.Count > 0:
		return &s
	}
	return nil
}

// unseenLimit bounds prune's read of one worktree for work no status lists:
// past it the worktree is unread, which keeps it.
const unseenLimit = 2 * time.Minute

// keptForUnseen reads e for work no status lists and, where that holds it,
// marks row kept, saying why and what settles it.
func keptForUnseen(e entry, row *PruneRow) bool {
	ctx, cancel := context.WithTimeout(context.Background(), unseenLimit)
	defer cancel()
	hold, held := HoldsUnseen(ctx, e.path)
	if !held {
		return false
	}
	row.Notes, row.Ignored, row.Unseen = "", nil, hold.Short
	row.Reason = hold.Failed + ". " + hold.Settle
	return true
}

// keptByCaller asks the caller's PreRemove about e and, on a keep, marks row
// kept with the caller's reason. The reason is caller text, and is masked and
// home-redacted with every other reason as the row is finished.
func keptByCaller(opts PruneOptions, e entry, row *PruneRow) bool {
	if opts.PreRemove == nil {
		return false
	}
	keep, reason := opts.PreRemove(e.path)
	if !keep {
		return false
	}
	if reason == "" {
		reason = "kept by the caller's check before removal"
	}
	row.Notes, row.Reason = "", reason
	return true
}

func notesCount(notes []note) string {
	switch len(notes) {
	case 0:
		return "none"
	case 1:
		return "1 file"
	}
	return fmt.Sprintf("%d files", len(notes))
}
