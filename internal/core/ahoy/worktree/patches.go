package worktree

// patches.go decides whether the default branch holds a branch's content. It
// works in two moves. A patch id picks the commits of the default branch worth
// looking at, and nothing more: two different changes can have one id, because
// the id skips white space, the rest of a line after a NUL byte, the name of any
// file patched after a binary one, and the position of a change in its file. A
// replay then settles it. The branch's change is merged onto the picked commit's
// parent, and it has landed only if that merge is clean and its tree is the
// picked commit's own.
//
// The merge happens in a throwaway repository that borrows the judged one's
// objects. So the judged repository gains no object, though git may touch the
// time of an object it already holds, and none of its settings, attribute files
// or merge drivers applies. Any doubt answers "not merged": git failing or being
// cut off, a conflict, a missing patch id, or a git before 2.40, which has no way
// to run the replay.
//
// THE RULE. Before content may say yes, all of this holds:
//
//   - the repository has all of its history (it is not shallow);
//   - the branch and the default branch have one best common ancestor, no more;
//   - for a squash, the commit found already holds, from each earlier state of
//     the branch (since), the net change from that state to the tip (holdsAll).
//     The change since the ancestor is not enough on its own.
//
// Failing any of them, the branch is not shown merged, and stays. A shallow
// history stops a listing of the branch's commits at the cut. With several
// best common ancestors, the change measured from one of them misses what only
// another holds. And work the branch added and later removed does not appear
// in the change since the ancestor, while the default branch may have taken
// only the addition. The squash rule asks about net changes, not about what
// each commit did: each is replayed on the commit found, and must change
// nothing there. Taking out what that commit never had changes nothing, so it
// can go with the branch: what the branch added and itself took back, a draft
// any squash leaves behind, and work it merged from another branch and did not
// keep. But a change taken back on lines the default branch has since changed
// its own way conflicts, and the branch stays although everything it ends with
// has landed (iss-2612251828580021). Separately, a commit the branch itself
// holds never confirms a landing: git orders its listing by commit date, so
// with dates out of order such a commit can turn up among the default branch's
// own.

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/gitutil"
)

const (
	// commitsCap bounds one listing of commits and their parents, a line a
	// commit.
	commitsCap = 8 << 20
	// patchBatch is how many commits' patches one `git log` reads.
	patchBatch = 64
	// patchIDCap bounds the ids of one batch, a line a commit.
	patchIDCap = 64 << 10
	// maxFailedReads bounds how often a batch that failed is read again in
	// halves, so a repository git cannot show at all is not asked commit by
	// commit for ever.
	maxFailedReads = 256
	// failedReadCost is what a failed read of patches counts as read in a
	// bounded run, whose git may have read all it could before failing.
	failedReadCost = logCap / 8
	// maxProposed is how many commits of one patch id are replayed against
	// for one change.
	maxProposed = 8
	// singleReplays is how many merges, a git process each, one judgement may
	// make: its replays, and one for every state a squash is tested from.
	singleReplays = 256
	// pathCap bounds the object store's path.
	pathCap = 16 << 10
)

// patchArgs write a patch whole and in one shape on both sides of a
// comparison: object names in full, no program the repository names, and no
// setting of its own that hides a submodule's change, keeps to one directory
// or changes a hunk.
var (
	patchConfig = []string{"-c", "diff.relative=false", "-c", "diff.suppressBlankEmpty=false"}
	patchArgs   = []string{"--full-index", "--no-ext-diff", "--no-textconv", "--no-color", "--submodule=short", "--ignore-submodules=none",
		"--unified=3", "--inter-hunk-context=0", "--diff-algorithm=myers", "--indent-heuristic"}
)

// replayMajor and replayMinor are the first git that can replay a change
// (`merge-tree --merge-base`).
const (
	replayMajor = 2
	replayMinor = 40
)

// Unshown says what stopped a judgement from showing a branch merged. It is a
// closed set that the caller turns into words for the person, and a branch
// shown merged has the zero value. None of the values means that work is
// missing from the default branch; no read here establishes that.
type Unshown int

const (
	// NotLanded: every read answered, and none shows the branch merged.
	NotLanded Unshown = iota + 1
	// OutOfTime: the judgement's time ended before it had finished.
	OutOfTime
	// NeedsNewerGit: a commit of the default branch was proposed by patch id,
	// and the git here, older than 2.40, cannot replay the change to confirm
	// it.
	NeedsNewerGit
	// NotInFull: a bound on patches or replays was spent, or a read failed.
	NotInFull
	// CutShort: content was needed, and the repository is shallow, so its
	// history ends where commits' parents were left out.
	CutShort
)

// noBound is a run that may read any amount of patches, or replay any number
// of commits.
const noBound = -1

// Run is one run's merged judgements of one repository (iss-2612230106446889):
// the time the run has, and the patch id of each commit read so far, so that
// the default branch's patches are read once a run and not once a branch. It
// keeps ids, never a verdict, and nothing of it outlives the run. A caller
// about to delete asks a judgement of its own (Merged).
type Run struct {
	dir string
	ctx context.Context
	// readIn is one bounded git read of history as stored, under the run's
	// time, in a checkout of the judged repository or in a replay's own.
	readIn func(dir, stdin string, maxBytes int, args ...string) (string, error)
	// over is why the run's time has run out, nil while it has not.
	over func() error
	// left is how many bytes of patches the run may still read, or noBound.
	left int
	// replays is how many merges the run may still make for replays, or
	// noBound.
	replays int
	// objects is the judged repository's object store, "" until the first
	// replay.
	objects string
	// ids is each commit's patch id, "" for one that cannot be had.
	ids map[string]string
	// failed counts the batches that failed and were read again.
	failed int
	// proposed says a commit the branch does not hold was proposed by patch id
	// for a replay, and partial that a bound was spent or a read gave no answer. Only a judgement of its
	// own reads them (unshown).
	proposed, partial bool
	// ancestryKeeps is AncestryKeeps, for a judgement asked with it.
	ancestryKeeps bool
	// asked records that git has been asked whether the repository is shallow.
	// complete means it answered "false" and cut that it answered "true"; an
	// unusable answer leaves both unset.
	asked, complete, cut bool
}

// whole says whether all of the repository's history is present, without which
// content shows nothing merged. A run asks git once. Only a plain "false" to
// "is this repository shallow" counts as whole.
func (r *Run) whole() bool {
	if !r.asked {
		r.asked = true
		out, err := r.read("", objectNameCap, "rev-parse", "--is-shallow-repository")
		answer := strings.TrimSpace(out)
		r.complete = err == nil && answer == "false"
		r.cut = err == nil && answer == "true"
	}
	if !r.complete && !r.cut {
		r.partial = true
	}
	return r.complete
}

// stillWhole puts the question to git again, ignoring the remembered answer,
// just before content says yes. A fetch with a depth running meanwhile can
// shorten the history, and the reads made after it may then see one common
// ancestor where there were two. Only a yes needs this second look, since a no
// has refused already. A history that is shortened and restored again inside one
// judgement goes unnoticed.
func (r *Run) stillWhole() bool {
	r.asked = false
	return r.whole()
}

// doubt records a read that gave no answer. git ending with status 1 is an
// answer of its own from the reads that pass here: not an ancestor, no merge
// base, a conflict.
func (r *Run) doubt(err error) {
	if err != nil && gitutil.ExitCode(err) != 1 {
		r.partial = true
	}
}

// unshown names the reason once a run's single judgement has not shown its
// branch merged. Only here is git's version read, within the run's time, and
// only if some commit was nominated and no replay accepted it.
func (r *Run) unshown() Unshown {
	if r.proposed && r.over() == nil {
		ok, version, err := gitutil.GitAtLeastContext(r.ctx, replayMajor, replayMinor)
		if err == nil && !ok && version != "" {
			return NeedsNewerGit
		}
	}
	switch {
	case r.over() != nil:
		return OutOfTime
	case r.cut:
		return CutShort
	case r.partial:
		return NotInFull
	}
	return NotLanded
}

// NewRun is a run over the repository dir is a checkout of, its reads ending
// when ctx does. A branch the run cannot finish judging in that time is not
// shown merged.
func NewRun(ctx context.Context, dir string) *Run {
	return &Run{dir: dir, ctx: ctx, over: ctx.Err, left: noBound, replays: noBound, ids: map[string]string{},
		readIn: func(dir, stdin string, maxBytes int, args ...string) (string, error) {
			out, err := gitutil.RunCappedBytesAsStoredContext(ctx, dir, stdin, maxBytes, args...)
			return string(out), err
		}}
}

// read is readIn in the run's own checkout.
func (r *Run) read(stdin string, maxBytes int, args ...string) (string, error) {
	return r.readIn(r.dir, stdin, maxBytes, args...)
}

// singleTime is the time limit Merged gives itself. Merged is what the shell
// guard asks when it proves a delete (internal/core/sweep), and that proof has
// 30 seconds altogether (proofBudget), out of which the network may take 10 and
// the process table 5. When the proof has less than singleTime left, the
// judgement stops a moment before the proof's deadline. Running out of time
// means "not merged", so nothing is deleted on the strength of it.
const singleTime = 10 * time.Second

// listingTime is the time a listing a person runs has to judge its rows. A row
// it does not reach is not judged, and kept.
const listingTime = 10 * time.Minute

// singleLimit and listingLimit are those two times, held in variables so that
// a test can end one before it starts.
var singleLimit, listingLimit = singleTime, listingTime

// timedRun is a run of its own with limit to judge in; the caller releases the
// time with the function returned.
func timedRun(dir string, limit time.Duration) (*Run, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	return NewRun(ctx, dir), cancel
}

// singleRun is one judgement of its own. It has singleTime, or what is left of
// parent's time where that is less, reads about logCap of patches and replays
// singleReplays commits at most, and then shows nothing more merged.
func singleRun(parent context.Context, dir string) (*Run, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(parent, singleLimit)
	r := NewRun(ctx, dir)
	r.left, r.replays = logCap, singleReplays
	return r, cancel
}

// Rebased reports whether every commit tip holds that def does not has landed
// on def as a commit with exactly its change; a merge commit among them, a
// replay that does not give the landed commit's tree, a history cut short, a
// read that fails and a run ctx ended are all no. It is the judgement Merged
// makes of a rebase merge, for a caller that asks about that alone, read from
// dir.
func Rebased(ctx context.Context, dir, def, tip string) bool {
	r := NewRun(ctx, dir)
	at, ok := r.commit(dir, def)
	return ok && r.rebased(at, tip)
}

// Replayed reports whether commit m is the change from base to tip made on m's
// own parent, read from dir, in a history that is whole: the confirmation
// Merged asks of a patch id's match, for a caller that matches patches itself.
func Replayed(ctx context.Context, dir, base, tip, m string) bool {
	r := NewRun(ctx, dir)
	p := &replayer{r: r}
	defer p.close()
	return r.whole() && p.replayed(base, tip, m) && r.stillWhole()
}

// commits lists the range rng: ordinary holds its commits other than merges,
// merges says it has a merge commit too, and parentless that some commit in it
// shows no parent, which is so for a root commit and for one at the edge of a
// shortened history. ok is false if git did not give the whole list.
func (r *Run) commits(rng string) (ordinary []string, merges, parentless, ok bool) {
	out, err := r.read("", commitsCap, "rev-list", "--parents", rng, "--")
	if err != nil {
		r.partial = true
		return nil, false, false, false
	}
	for _, line := range strings.Split(out, "\n") {
		switch f := strings.Fields(line); {
		case len(f) > 2:
			merges = true
		case len(f) > 0:
			parentless = parentless || len(f) == 1
			ordinary = append(ordinary, f[0])
		}
	}
	return ordinary, merges, parentless, true
}

// identify reads into r.ids the patch id of each of commits not read yet. A
// run whose time has run out, or that has read all it may, reads no more, and
// the commits left have no id.
func (r *Run) identify(commits []string) {
	var need []string
	for _, c := range commits {
		if _, ok := r.ids[c]; !ok {
			need = append(need, c)
		}
	}
	for batch := range slices.Chunk(need, patchBatch) {
		r.readPatches(batch)
	}
}

// spent reports whether the run reads no more patches.
func (r *Run) spent() bool { return r.left == 0 || r.over() != nil }

// readPatches reads the patches of commits with one `git log`. A batch that
// cannot be read whole is read again in halves, so that one commit git cannot
// show, or one past the bound, leaves only itself with no id.
func (r *Run) readPatches(commits []string) {
	if r.spent() {
		r.partial = true
		return
	}
	args := slices.Concat(patchConfig, []string{"log", "-p", "--no-walk=unsorted", "--no-decorate", "--no-show-signature", "--format=commit %H"},
		patchArgs, commits, []string{"--"})
	out, err := r.read("", logCap, args...)
	var got map[string]string
	if err == nil {
		got, err = r.patchIDs(out)
	}
	if r.left != noBound {
		cost := len(out)
		if err != nil {
			cost = max(cost, failedReadCost)
		}
		r.left = max(0, r.left-cost)
	}
	if err != nil && len(commits) > 1 && r.failed < maxFailedReads {
		r.failed++
		r.readPatches(commits[:len(commits)/2])
		r.readPatches(commits[len(commits)/2:])
		return
	}
	if err != nil {
		r.partial = true
	}
	for _, c := range commits {
		r.ids[c] = got[c]
	}
}

// patchIDs is the id of each change in patches, keyed on the commit its
// "commit <name>" line names. The id only proposes a match (replayed), so it is
// the one every git has, which leaves white space out.
func (r *Run) patchIDs(patches string) (map[string]string, error) {
	out, err := r.read(patches, patchIDCap, "patch-id", "--stable")
	if err != nil {
		return nil, err
	}
	ids := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		if id, commit, ok := strings.Cut(strings.TrimSpace(line), " "); ok && id != "" {
			ids[commit] = id
		}
	}
	return ids, nil
}

// store is the judged repository's object store, "" where git cannot name it
// as one line.
func (r *Run) store() string {
	if r.objects == "" {
		out, err := r.read("", pathCap, "rev-parse", "--path-format=absolute", "--git-path", "objects")
		if out = strings.TrimSuffix(out, "\n"); err == nil && filepath.IsAbs(out) && !strings.ContainsAny(out, "\r\n") {
			r.objects = out
		}
	}
	return r.objects
}

// replayRepo makes an empty bare repository that borrows the objects of the
// store at objects, for one replay: what git writes for the merge goes into it
// and is removed with it. long says the names asked about are SHA-256.
func replayRepo(objects string, long bool) (string, error) {
	dir, err := os.MkdirTemp("", "abcd-replay-*")
	if err != nil {
		return "", err
	}
	config := "[core]\n\trepositoryformatversion = 0\n\tbare = true\n"
	if long {
		config = "[core]\n\trepositoryformatversion = 1\n\tbare = true\n[extensions]\n\tobjectformat = sha256\n"
	}
	err = os.MkdirAll(filepath.Join(dir, "objects", "info"), 0o700)
	if err == nil {
		err = os.Mkdir(filepath.Join(dir, "refs"), 0o700)
	}
	for name, content := range map[string]string{"HEAD": "ref: refs/heads/main\n", "config": config, "objects/info/alternates": objects + "\n"} {
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(content), 0o600)
		}
	}
	if err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

// replayer is the repository one judgement's merges run in (replayRepo), made
// at the first of them and removed by close, which its maker defers.
type replayer struct {
	r    *Run
	repo string
}

func (p *replayer) close() {
	if p.repo != "" {
		os.RemoveAll(p.repo)
	}
}

// tree is commit m's tree.
func (p *replayer) tree(m string) (string, bool) {
	out, err := p.r.read("", objectNameCap, "rev-parse", "--verify", "--quiet", "--end-of-options", m+"^{tree}")
	if out = strings.TrimSpace(out); err != nil || !gitutil.IsFullSHA(out) {
		p.r.partial = true
		return "", false
	}
	return out, true
}

// gives runs git's three-way merge of ours and theirs with base as their base,
// and is true when it comes out clean with the tree want. It is false on a
// conflict, on a failed read, when the run has no time or merges left, and on a
// git before 2.40, whose merge-tree lacks --merge-base.
//
// The commits are named by their object names and merged inside the
// judgement's own repository, because `merge-tree --write-tree` writes its
// result into the repository it runs in, and a dry run must leave the judged
// one alone. That repository starts with an empty configuration and has no
// checkout, so the judged repository's settings and .gitattributes have no say,
// and what is checked out cannot change the answer. A change that needed a
// merge driver to land therefore does not show by content. The account's
// attributes file is switched off too, and where the machine's attributes name
// the union driver, git's own text merge stands in for it. The two merge
// settings are what let gitutil accept this merge-tree as one that runs no
// program.
func (p *replayer) gives(base, ours, theirs, want string) bool {
	r := p.r
	if r.over() != nil {
		return false
	}
	if r.replays == 0 {
		r.partial = true
		return false
	}
	if p.repo == "" {
		if r.store() == "" {
			r.partial = true
			return false
		}
		repo, err := replayRepo(r.store(), len(want) > 40)
		if err != nil {
			r.partial = true
			return false
		}
		p.repo = repo
	}
	if r.replays != noBound {
		r.replays--
	}
	got, err := r.readIn(p.repo, "", objectNameCap,
		"--git-dir="+p.repo, "-c", "core.attributesFile="+os.DevNull,
		"-c", "merge.default=text", "-c", "merge.renormalize=false",
		"-c", "merge.union.driver="+gitutil.BuiltinMergeDriverContext(r.ctx),
		"merge-tree", "--write-tree", "--no-messages", "--merge-base="+base, ours, theirs)
	r.doubt(err)
	return err == nil && strings.TrimSpace(got) == want
}

// replayed reports whether commit m is the change from base to tip made on m's
// own parent: that change, merged into the parent, gives m's tree. A commit
// with no parent is no.
func (p *replayer) replayed(base, tip, m string) bool {
	want, ok := p.tree(m)
	return ok && p.gives(base, m+"^", tip, want)
}

// holdsAll is true when, for every state k in from, merging what the branch did
// between k and tip into commit m changes nothing: the result is m's tree. If
// there are fewer merges left than states, none is tried and the answer is no.
func (p *replayer) holdsAll(m, tip string, from []string) bool {
	want, ok := p.tree(m)
	if !ok {
		return false
	}
	if p.r.replays != noBound && len(from) > p.r.replays {
		p.r.partial = true
		return false
	}
	return !slices.ContainsFunc(from, func(k string) bool { return !p.gives(k, m, tip, want) })
}

// since lists the states that holdsAll starts from for a squash of tip into
// def: every commit on tip's side and not on def's, merges among them, plus
// each parent such a commit has on def's side, because a commit's change is the
// difference from its parent. Those parents matter where the branch began at,
// or merged, a commit of def's well away from the common ancestor. tip itself
// is omitted, as nothing follows it.
func (r *Run) since(def, tip string) ([]string, bool) {
	out, err := r.read("", commitsCap, "rev-list", "--boundary", def+".."+tip, "--")
	if err != nil {
		r.partial = true
		return nil, false
	}
	var from []string
	for _, c := range strings.Fields(out) {
		// A boundary commit, one of def's, is listed with a leading "-".
		if c = strings.TrimPrefix(c, "-"); c != tip {
			from = append(from, c)
		}
	}
	return from, true
}

// outside is true when git says commit m is no ancestor of tip. It is asked
// because the candidates come from a listing ordered by commit date, which,
// with misleading dates, can offer a commit tip already has. Such a commit is
// part of the branch's past and cannot be where its work landed. merge-base
// walks parent links, so dates do not mislead it. No answer counts as false.
func (r *Run) outside(m, tip string) bool {
	_, err := r.read("", objectNameCap, "merge-base", "--is-ancestor", "--end-of-options", m, tip)
	r.doubt(err)
	return gitutil.ExitCode(err) == 1
}

// confirmed is the index in proposed of the first commit that branch, the tip
// judged, does not hold and that landed confirms, trying maxProposed of them
// at most; -1 for none.
func (r *Run) confirmed(branch string, proposed []string, landed func(m string) bool) int {
	i := slices.IndexFunc(proposed[:min(len(proposed), maxProposed)], func(m string) bool {
		if !r.outside(m, branch) {
			return false
		}
		r.proposed = true
		return landed(m)
	})
	if i < 0 && len(proposed) > maxProposed {
		r.partial = true
	}
	return i
}

// rebased is true when tip has at least one commit that def lacks and each of
// them replays as a separate commit of def's, one with its patch id that tip
// does not hold. A merge commit among them means false, since a patch listing
// shows nothing for it and whatever was added there would be lost. A commit
// with no visible parent means false too: it is a root, or a fetch shortened
// the history during the run and hid what lies behind it. Without either, the
// commits form a single chain from tip down to a commit of def's, which is then
// the only best common ancestor. No commit of def's answers for two of the
// branch's, so making a change twice and landing it once is not enough. And
// there is no holdsAll step here: every commit is matched by itself, so a
// change and its later removal both have to have landed.
func (r *Run) rebased(def, tip string) bool {
	if !r.whole() {
		return false
	}
	mine, merges, parentless, ok := r.commits(def + ".." + tip)
	if !ok || merges || parentless || len(mine) == 0 {
		return false
	}
	theirs, _, _, ok := r.commits(tip + ".." + def)
	if !ok {
		return false
	}
	r.identify(mine)
	if slices.ContainsFunc(mine, func(c string) bool { return r.ids[c] == "" }) {
		return false
	}
	r.identify(theirs)
	byID := map[string][]string{}
	for _, c := range theirs {
		byID[r.ids[c]] = append(byID[r.ids[c]], c)
	}
	// Every commit needs one proposed for it before any is replayed.
	needs := map[string]int{}
	for _, c := range mine {
		id := r.ids[c]
		if needs[id]++; needs[id] > len(byID[id]) {
			return false
		}
	}
	p := &replayer{r: r}
	defer p.close()
	for _, c := range mine {
		id := r.ids[c]
		i := r.confirmed(tip, byID[id], func(m string) bool { return p.replayed(c+"^", c, m) })
		if i < 0 {
			return false
		}
		byID[id] = slices.Delete(byID[id], i, i+1)
	}
	return r.stillWhole()
}

// squashed is true when one commit of def's that tip does not hold carries the
// whole change tip has made since the two parted. That commit has to share the
// change's patch id, replay as it, and pass holdsAll for the states since lists.
// The two must have a single best common ancestor; git is asked for all of them,
// as a request for one would quietly pick among several.
func (r *Run) squashed(def, tip string) bool {
	if !r.whole() {
		return false
	}
	out, err := r.read("", objectNameCap, "merge-base", "--all", def, tip)
	r.doubt(err)
	bases := strings.Fields(out)
	if err != nil || len(bases) != 1 || !gitutil.IsFullSHA(bases[0]) {
		return false
	}
	base := bases[0]
	diff, err := r.read("", diffCap, slices.Concat(patchConfig, []string{"diff"}, patchArgs, []string{base, tip, "--"})...)
	if err != nil {
		r.partial = true
		return false
	}
	if len(strings.TrimSpace(diff)) == 0 {
		return false
	}
	got, err := r.patchIDs("commit " + tip + "\n" + diff)
	if err != nil {
		r.partial = true
		return false
	}
	want := got[tip]
	if want == "" {
		return false
	}
	theirs, _, _, ok := r.commits(tip + ".." + def)
	if !ok {
		return false
	}
	r.identify(theirs)
	theirs = slices.DeleteFunc(theirs, func(c string) bool { return r.ids[c] != want })
	p := &replayer{r: r}
	defer p.close()
	// since is read only after a candidate has passed both cheap tests, the
	// patch id and the replay, and its answer then serves every candidate.
	var from []string
	listed := false
	return r.confirmed(tip, theirs, func(m string) bool {
		if !p.replayed(base, tip, m) {
			return false
		}
		if !listed {
			from, listed = r.since(def, tip)
		}
		return listed && p.holdsAll(m, tip, from)
	}) >= 0 && r.stillWhole()
}
