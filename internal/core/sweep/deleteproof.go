package sweep

// deleteproof.go is the shell guard's delete proof (iss-2610241239492159):
// the guard reads a branch delete or a worktree removal off a command line,
// and this proves its target safe with the judgements the sweep already
// makes: the store's merged judgement (ancestry, rebase or squash by patch
// id, or a pull request merged at the tip) and the liveness probe. It never
// re-makes either. Every check that cannot answer fails the proof, and every
// failure says what would settle it.
//
// A branch is safe to delete when it is merged into origin's default branch,
// no open pull request is on it, no worktree has it checked out, and it is
// not one of abcd's own coordination branches (a reservation, or a status
// branch). A remote branch is judged at the tip origin holds now, read with
// a time-bounded ls-remote, since `git push --delete` deletes whatever that tip
// is; a local one is judged offline, against origin's default branch as last
// fetched, so a local cleanup needs no network. A worktree is safe to remove
// when it holds no file git has not committed (ignored ones included: the
// local tier lives there), no live process or reservation holds it, and its
// branch is merged.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	store "github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// The delete proof's bounds. A read past its bound, or one that does not end
// in time, is no answer, and no answer fails the proof.
const (
	// proofNetLimit bounds the one ls-remote a remote branch's proof makes.
	proofNetLimit = 10 * time.Second
	// proofProcessLimit bounds the process table's reading.
	proofProcessLimit = 5 * time.Second
	// proofListCap bounds the worktree listing and the forge's listing. The
	// ls-remote is read line by line instead (lsRemoteTipContext).
	proofListCap = 1 << 20
	// proofPRLimit is how many pull requests from the branch the forge is
	// asked for.
	proofPRLimit = 100
	// proofBudget bounds the proof across one prover, which proves
	// one command line: a host that times out a hook runs the command, so a
	// proof that outlasts the host would let the delete through unproven.
	proofBudget = 30 * time.Second
)

// DeleteProofOptions is what the delete proof reads beyond git. Every field
// may be nil, and then the default reads the host.
type DeleteProofOptions struct {
	// Forge is the forge client the open and merged pull requests are asked
	// of, every call pinned to origin's repository as the sweep pins its own
	// (forge.go); nil, or a forge whose repository cannot be matched to
	// origin's, fails every remote branch's proof, which cannot show none
	// open.
	Forge store.GH
	// RemoteRefs reads which of refs, full ref names, a remote holds now, and
	// the object each is at; nil is a time-bounded `git ls-remote`
	// (lsRemoteRefs).
	RemoteRefs func(dir, remote string, refs []string) (tips map[string]string, err error)
	// Probe is what the liveness probe reads for a worktree removal; its
	// Reservations and Runs are read from the repository when left zero.
	Probe ProbeOptions
	// Budget bounds the proof across the prover's life; zero is
	// proofBudget.
	Budget time.Duration
}

// deleteProver is the guard.DeleteProver the front doors attach.
type deleteProver struct {
	o        DeleteProofOptions
	deadline time.Time
	// proved holds each target's proof, so a line the hook judges against
	// two registries (the session's and the workdir's) is proved once.
	proved map[guard.DeleteTarget]guard.DeleteProof
	// pins holds the forge pinned to each checkout's origin (pinned), so a
	// line naming two branches asks the forge for the repository once.
	pins map[string]proverPin
}

// proverPin is one checkout's forge pinned to origin's repository, or why it
// could not be.
type proverPin struct {
	gh  store.GH
	why string
}

// NewDeleteProver returns the prover the shell guard's front doors attach to
// the registry (guard.Registry.ProvingDeletes).
func NewDeleteProver(o DeleteProofOptions) guard.DeleteProver {
	if o.RemoteRefs == nil {
		o.RemoteRefs = lsRemoteRefs
	}
	if o.Budget <= 0 {
		o.Budget = proofBudget
	}
	return deleteProver{o: o, deadline: time.Now().Add(o.Budget), proved: map[guard.DeleteTarget]guard.DeleteProof{}, pins: map[string]proverPin{}}
}

// errOutOfTime is an answer the prover's budget did not wait for.
var errOutOfTime = errors.New("the guard's time for proving this line ran out")

// pinned is the forge pinned to the origin of the checkout at root, or why it
// could not be, within what is left of the budget.
func (p deleteProver) pinned(root string) (store.GH, string) {
	if pin, ok := p.pins[root]; ok {
		return pin.gh, pin.why
	}
	ctx, cancel := context.WithDeadline(context.Background(), p.deadline)
	defer cancel()
	gh, _, why := pinForge(ctx, root, p.o.Forge)
	if ctx.Err() != nil {
		gh, why = nil, errOutOfTime.Error()
	}
	p.pins[root] = proverPin{gh: gh, why: why}
	return gh, why
}

// forge asks the forge client gh within what is left of the budget. A call
// still running at the deadline is abandoned, and its answer is no answer.
func (p deleteProver) forge(gh store.GH, root string, args ...string) (string, error) {
	left := time.Until(p.deadline)
	if left <= 0 {
		return "", errOutOfTime
	}
	type answer struct {
		out string
		err error
	}
	ch := make(chan answer, 1)
	go func() {
		out, err := gh(root, args...)
		ch <- answer{out, err}
	}()
	t := time.NewTimer(left)
	defer t.Stop()
	select {
	case a := <-ch:
		return a.out, a.err
	case <-t.C:
		return "", errOutOfTime
	}
}

// unproven is a failed proof.
func unproven(failed, settle string) guard.DeleteProof {
	return guard.DeleteProof{Failed: clean(failed), Settle: clean(settle)}
}

// keptBy reports whether every commit tip holds is kept by def: tip is an
// ancestor of def, or the store's merged judgement (a rebase, a squash, or a
// pull request merged at tip) finds it merged. Ancestry alone suffices here,
// unlike the store's reclaim, which also asks for a commit of the branch's own:
// a branch that never left def deletes nothing def lacks. Ancestry is read
// from the commits as stored, as the store's judgement reads it.
func keptBy(root, def, ref, tip string, prs []byte) bool {
	if ok, err := gitutil.IsAncestorAsStored(root, tip, def); err == nil && ok {
		return true
	}
	ok, _ := store.Merged(root, def, ref, tip, prs)
	return ok
}

// ProveDelete proves one target safe, or names the check that failed. The
// deadline is checked once more before a safe answer is given or kept.
func (p deleteProver) ProveDelete(t guard.DeleteTarget) guard.DeleteProof {
	pr, kept := p.proved[t]
	if !kept {
		pr = p.proveInTime(t)
	}
	if pr.Safe && !time.Now().Before(p.deadline) {
		return unproven(errOutOfTime.Error(), settleTime)
	}
	p.proved[t] = pr
	return pr
}

// proveInTime runs prove on what is left of the budget. When the deadline comes
// with the proof unfinished, the proof is left behind, and no answer that arrives
// after the deadline is used. Nothing is started past the deadline, so no later proof runs beside an
// abandoned one, and pins has one writer at a time.
func (p deleteProver) proveInTime(t guard.DeleteTarget) guard.DeleteProof {
	if left := time.Until(p.deadline); left > 0 {
		ch := make(chan guard.DeleteProof, 1)
		go func() { ch <- p.prove(t) }()
		timer := time.NewTimer(left)
		defer timer.Stop()
		select {
		case pr := <-ch:
			if time.Now().Before(p.deadline) {
				return pr
			}
		case <-timer.C:
		}
	}
	return unproven(errOutOfTime.Error(), settleTime)
}

func (p deleteProver) prove(t guard.DeleteTarget) guard.DeleteProof {
	if !time.Now().Before(p.deadline) {
		return unproven(errOutOfTime.Error(), settleTime)
	}
	if t.Kind == guard.DeleteTree {
		// A recursive rm needs no remote: what it loses is in the working
		// tree, not on a branch.
		return p.tree(t)
	}
	root, err := gitutil.Toplevel(t.Dir)
	if pr, held := heldLane("the directory the command runs in", err); held {
		return pr
	}
	if err != nil || root == "" {
		return unproven("the directory the command runs in is not a git checkout abcd can read", "")
	}
	def := gitutil.TrackedDefaultBranch(root, claim.Remote)
	if def == "" {
		if _, err := gitutil.Run(root, "remote", "get-url", claim.Remote); err != nil {
			return unproven("the repository has no remote named origin, so nothing can be shown kept elsewhere", "")
		}
		return unproven("origin's default branch has not been fetched here, so nothing can be shown merged into it",
			"Fetch origin (`git fetch origin`) and run the delete again.")
	}
	wts, err := gitutil.ListWorktrees(root, proofListCap)
	if err != nil {
		return unproven("the repository's worktrees could not be listed ("+err.Error()+")", "")
	}
	var held gitutil.Held
	if t.Kind == guard.DeleteRemoteBranch || t.Kind == guard.DeleteLocalBranch {
		common, err := gitutil.CommonDir(root)
		if err != nil {
			return unproven("the repository's common dir could not be named ("+err.Error()+")", "")
		}
		held = gitutil.HeldBranches(common)
	}
	switch t.Kind {
	case guard.DeleteRemoteBranch:
		return p.remoteBranch(root, def, wts, held, t)
	case guard.DeleteLocalBranch:
		return p.localBranch(root, def, wts, held, t)
	case guard.DeleteWorktree:
		return p.worktree(root, def, wts, t)
	}
	return unproven("the delete is of a kind the proof does not know", "")
}

// heldLane is the proof's answer where gitutil started no git because a fenced
// launch holds what, or its .git file could not be read to tell; held is false
// for any other err.
func heldLane(what string, err error) (_ guard.DeleteProof, held bool) {
	switch {
	case errors.Is(err, gitutil.ErrLaneHeld):
		return unproven(what+" is in a fenced launch, so abcd reads nothing of it until the launch ends", "Let the launch end first."), true
	case errors.Is(err, gitutil.ErrGitFileUnread):
		return unproven("the .git file that governs "+what+" cannot be read, so whether a fenced launch holds it is unknown", ""), true
	}
	return guard.DeleteProof{}, false
}

// strayBranchSettle is the settle line for a branch standing where abcd's
// folder or a record's branch stands: a person deletes it from their own
// terminal, a local branch with git branch -D and origin's with a push the
// committed pre-push hook lets through. Below a record's branch, origin's
// ruleset for that family refuses the delete to everyone it does not let
// through, so the person has a repository administrator let that one delete
// through first.
func strayBranchSettle(branch string, remote bool) string {
	if !remote {
		return "A person deletes it from their own terminal (`git branch -D " + branch + "`); an agent leaves it to them."
	}
	s := "A person deletes it from their own terminal (`git push origin --delete " + branch + "`, which the committed pre-push hook lets through)"
	if claim.BelowRecord(branch) {
		s += ", once a repository administrator lets that delete past origin's ruleset for the family, which refuses a delete under it to everyone it does not let through"
	}
	return s + "; an agent leaves it to them."
}

// branchHazard is the check every branch delete passes first: not the default
// branch, not one of abcd's coordination branches, and checked out in no
// worktree, a rebase or bisect stopped in one included (held, which git lists
// detached and `git branch -d` still refuses); a state file held could not
// read names no branch for certain, so no branch is proven free.
// remote is whether the delete is of origin's branch, and decides the
// command a settle line names for a branch left to a person.
func branchHazard(def string, wts []gitutil.Worktree, held gitutil.Held, branch string, remote bool) (guard.DeleteProof, bool) {
	switch {
	case branch == strings.TrimPrefix(def, "refs/remotes/"+claim.Remote+"/"):
		return unproven("it is the default branch", "Leave the default branch in place."), true
	case claim.FolderClash(branch), claim.BelowRecord(branch):
		// No verb of abcd's writes or ends such a branch, and while it stands
		// origin refuses the branches abcd writes where it stands.
		return unproven("it stands where abcd's own folder of branches or a record's branch stands, and is no branch abcd writes",
			strayBranchSettle(branch, remote)), true
	case strings.HasPrefix("refs/heads/"+branch, claim.RefPrefix), strings.HasPrefix("refs/heads/"+branch, claim.LegacyRefPrefix):
		return unproven("it is a reservation branch, which says a record is being worked on",
			"Clear spent reservations with `abcd reserve --sweep`, then `abcd reserve --sweep --apply`, which deletes only the spent ones its dry run listed."), true
	case strings.HasPrefix("refs/heads/"+branch, claim.StatusRefPrefix), strings.HasPrefix("refs/heads/"+branch, claim.LegacyStatusRefPrefix):
		return unproven("it is a status branch, which holds a person's announcements",
			"Leave status branches to abcd."), true
	case branch == claim.SpotcheckBranch, branch == claim.LegacySpotcheckBranch:
		return unproven("it is the spot-check's store, which is kept for ever",
			"Leave the spot-check's store to abcd."), true
	case strings.HasPrefix("refs/heads/"+branch, claim.FolderRefPrefix):
		return unproven("it is a branch in abcd's own folder, abcd/, which only abcd writes",
			"Leave abcd's own branches to abcd."), true
	}
	for _, wt := range wts {
		if wt.Branch == "refs/heads/"+branch {
			return unproven("it is checked out in the worktree "+fsutil.RedactHome(wt.Path),
				"Remove that worktree, or switch it to another branch, first."), true
		}
	}
	if held.Unreadable != "" {
		return unproven("a rebase or bisect state file at "+fsutil.RedactHome(held.Unreadable)+" could not be read, so whether a stopped rebase or bisect holds it is unknown",
			"Finish or abort that rebase or bisect, then run the delete again."), true
	}
	// Each names the checkout (gitutil.Held.Checkout), never git's admin dir
	// for it, whose id need not be the checkout's folder name.
	if dir := held.Branches[branch]; dir != "" {
		return unproven("it is checked out in "+fsutil.RedactHome(held.Checkout(dir, wts))+", where a rebase or bisect stopped on it",
			"Finish or abort that rebase or bisect, then run the delete again."), true
	}
	if dir := held.Rewrites[branch]; dir != "" {
		return unproven("a rebase stopped in "+fsutil.RedactHome(held.Checkout(dir, wts))+" will rewrite it (its --update-refs list names the branch)",
			"Finish or abort that rebase, then run the delete again."), true
	}
	return guard.DeleteProof{}, false
}

// remoteBranch proves a branch delete on origin: at the tip origin holds
// now, merged, with no open pull request. The ref judged is the one of
// origin's the push's destination names by git's rules (pushDestinations):
// one branch, whose name the branch hazards are checked against too; a
// destination naming a tag, a remote-tracking ref or more than one ref is not
// proven, and one naming none removes nothing. The refusals that read nothing of
// origin come first, a delete on another remote and the branch hazards, so
// each names its own reason. Every answer after them, origin's tip read and
// every answer that can prove the delete safe, rests on origin being one
// repository matched to the forge (pinned), which is checked before them: a
// push to an address the tip read does not reach would otherwise be proven
// by what that read found, or did not find.
func (p deleteProver) remoteBranch(root, def string, wts []gitutil.Worktree, wtHeld gitutil.Held, t guard.DeleteTarget) guard.DeleteProof {
	if t.Remote != claim.Remote {
		return unproven("the delete is on the remote "+t.Remote+", and only a delete on "+claim.Remote+" can be proven",
			"Delete it on "+claim.Remote+", or keep it.")
	}
	if pr, bad := branchHazard(def, wts, wtHeld, t.Branch, true); bad {
		return pr
	}
	if p.o.Forge == nil {
		return unproven("no forge was asked whether a pull request is open on it",
			"Run the delete where gh is signed in to the repository's forge.")
	}
	gh, why := p.pinned(root)
	if why != "" {
		return unproven(why, "Run the delete where origin is one repository, fetched and pushed at the same one, on the forge gh is signed in to.")
	}
	// The push deletes the ref of origin's its destination names by git's
	// rules (pushDestinations), so origin is asked for every one of them.
	dest := t.Ref
	if dest == "" {
		dest = t.Branch
	}
	names := pushDestinations(dest)
	tips, err := p.o.RemoteRefs(root, t.Remote, names)
	if err != nil {
		return unproven("origin's tip of it could not be read ("+err.Error()+")",
			"Run the delete again once origin answers here.")
	}
	var held []string
	for _, n := range names {
		if _, ok := tips[n]; ok {
			held = append(held, n)
		}
	}
	switch {
	case len(held) == 0:
		// Origin holds no ref the destination names: the delete removes
		// nothing.
		return guard.DeleteProof{Safe: true}
	case len(held) > 1:
		return unproven("origin holds more than one ref the push's "+dest+" names ("+strings.Join(held, ", ")+"), so which one it deletes is git's to settle",
			"Name the branch in full (`git push origin --delete refs/heads/<branch>`), or keep it.")
	case !strings.HasPrefix(held[0], "refs/heads/"):
		return unproven("the push's "+dest+" names "+held[0]+" on origin, which is no branch",
			"Delete it by its full name if that is meant, outside this proof, or keep it.")
	}
	tip := tips[held[0]]
	if b := strings.TrimPrefix(held[0], "refs/heads/"); b != t.Branch {
		if pr, bad := branchHazard(def, wts, wtHeld, b, true); bad {
			return pr
		}
		t.Branch = b
	}
	if _, err := gitutil.Run(root, "cat-file", "-e", tip+"^{commit}"); err != nil {
		return unproven("origin's tip of it, "+short(tip)+", is a commit this checkout has not fetched",
			"Fetch it (`git fetch origin "+t.Branch+"`) and run the delete again.")
	}
	prs, err := p.forge(gh, root, "pr", "list", "--head", t.Branch, "--state", "all",
		"--limit", strconv.Itoa(proofPRLimit),
		"--json", "number,headRefName,headRefOid,baseRefName,isCrossRepository,state")
	if err != nil {
		return unproven("the forge could not be asked whether a pull request is open on it ("+firstLine(err.Error())+")",
			"Run the delete again once gh answers here.")
	}
	open, err := openPullRequests(prs, t.Branch)
	if err != nil {
		return unproven("the forge's listing of its pull requests does not parse", "")
	}
	if len(open) > 0 {
		return unproven("pull request #"+strings.Join(open, ", #")+" is open on it",
			"Merge or close the pull request first.")
	}
	if !keptBy(root, def, "refs/remotes/"+claim.Remote+"/"+t.Branch, tip, []byte(prs)) {
		return unproven("its tip "+short(tip)+" holds work "+displayRef(def)+" does not "+
			"(it is merged neither by ancestry, nor by a rebase or squash, nor by a pull request merged at that tip)",
			"Merge it first, or keep it.")
	}
	return guard.DeleteProof{Safe: true}
}

// localBranch proves a forced local branch delete, offline: merged into
// origin's default branch as last fetched.
func (p deleteProver) localBranch(root, def string, wts []gitutil.Worktree, held gitutil.Held, t guard.DeleteTarget) guard.DeleteProof {
	if pr, bad := branchHazard(def, wts, held, t.Branch, false); bad {
		return pr
	}
	ref := "refs/heads/" + t.Branch
	// for-each-ref answers a branch that does not exist with nothing, and a
	// failed read with an error, so the two are never confused; its pattern
	// also matches the refs below ref, so only the exact name counts.
	out, err := gitutil.Run(root, "for-each-ref", "--format=%(refname) %(objectname)", ref)
	if err != nil {
		return unproven("the branch could not be read ("+firstLine(err.Error())+")", "")
	}
	tip := ""
	for _, line := range strings.Split(out, "\n") {
		if name, sha, ok := strings.Cut(strings.TrimSpace(line), " "); ok && name == ref {
			tip = sha
		}
	}
	if tip == "" {
		// git holds no branch of exactly this name. On a file system that
		// folds case, it may still resolve a loose ref spelled otherwise and
		// delete that one, so a name git resolves is not absent.
		if r, err := gitutil.Run(root, "rev-parse", "--verify", "--quiet", ref); err == nil && r != "" {
			return unproven("git resolves "+t.Branch+" to a branch spelled otherwise",
				"Name the branch exactly as `git branch --list` prints it.")
		}
		// No such branch: the delete removes nothing.
		return guard.DeleteProof{Safe: true}
	}
	if !keptBy(root, def, ref, tip, nil) {
		return unproven("its tip "+short(tip)+" holds work "+displayRef(def)+" does not, as last fetched "+
			"(it is merged neither by ancestry nor by a rebase or squash)",
			"Merge it first, or fetch origin if it was merged since, or keep it.")
	}
	return guard.DeleteProof{Safe: true}
}

// worktree proves a worktree removal: a worktree git lists, not the main
// one, holding no uncommitted, untracked or ignored file, held by no live
// process, run or reservation, and on a merged branch.
func (p deleteProver) worktree(root, def string, wts []gitutil.Worktree, t guard.DeleteTarget) guard.DeleteProof {
	want := fsutil.RealExistingPath(t.Path)
	var wt *gitutil.Worktree
	for i := range wts {
		if fsutil.RealExistingPath(wts[i].Path) == want {
			wt = &wts[i]
			break
		}
	}
	switch {
	case wt == nil:
		return unproven("no worktree git lists for this repository is at "+t.Path,
			"Name the worktree by its full path, as `git worktree list` prints it.")
	case wt == &wts[0]:
		return unproven("it is the repository's main working tree", "Leave the main working tree in place.")
	case wt.Locked:
		return unproven("git has it locked", "Leave it to whatever locked it.")
	}
	ctx, cancel := context.WithDeadline(context.Background(), p.deadline)
	defer cancel()
	st, err := gitutil.StatusContext(ctx, wt.Path, changesCap, gitutil.StatusOptions{Ignored: true})
	if pr, held := heldLane("it", err); held {
		return pr
	}
	if ctx.Err() != nil {
		return unproven(errOutOfTime.Error(), settleTime)
	}
	if err != nil {
		return unproven("its files could not be read ("+firstLine(err.Error())+")", "")
	}
	if len(st) > 0 {
		return unproven("it holds "+strconv.Itoa(len(st))+" file(s) git has not committed, among them "+st[0].Path+
			" (uncommitted, untracked or ignored)",
			"Commit what belongs in the repository, move what is worth keeping to the main checkout's .abcd/.work.local/, and delete the rest, first.")
	}
	if !p.reservationsRead(root) {
		if !time.Now().Before(p.deadline) {
			return unproven(errOutOfTime.Error(), settleTime)
		}
		return unproven("the reservations on origin have never been fetched here, so none can be shown not to hold it",
			"Fetch them (`abcd peers`) and run the removal again.")
	}
	if live, held := p.held(root, def, wt.Path); held {
		if live == errOutOfTime.Error() {
			return unproven(live, settleTime)
		}
		return unproven("it may be in use: "+live, "Let whatever holds it finish, or end it, first.")
	}
	if wt.Branch == "" {
		return unproven("its HEAD is detached, so the commits it made are on no branch that can be shown merged",
			"Put its commits on a branch and merge them, or keep it.")
	}
	if !keptBy(root, def, wt.Branch, wt.Head, nil) {
		return unproven("its branch "+strings.TrimPrefix(wt.Branch, "refs/heads/")+" holds work "+displayRef(def)+
			" does not, as last fetched", "Merge its branch first, or keep it.")
	}
	return guard.DeleteProof{Safe: true}
}

// settleTime is what settles a proof its time ran out on.
const settleTime = "Run the delete again, or one target at a time."

// settleTree is what settles a tree holding what no commit holds.
const settleTree = "Commit or stash what is worth keeping, and delete untracked and ignored files by their own paths, first; or delete only the paths you mean."

// tree proves a recursive rm's target (iss-2611281623098395): a path that
// holds nothing git tracks, or is in no checkout, is no concern of the proof;
// one that holds a tracked path is safe when git lists nothing under it that
// is not committed, ignored files included (the local tier lives under
// .abcd/). A path in git's own store, abcd's worktree store or a
// repository's folder in it (worktreeStoreHeld), or one holding a working
// tree of the repository the command runs in or of the one the path is in, is
// never safe: its removal takes history, or a worktree git still lists. In a
// folder in no checkout, other repositories' clones and worktrees are not
// looked for. Nothing here asks a remote, and every git read is bound to the
// prover's deadline, since the guard's hook runs on the host's clock; a read
// cut off by it leaves the tree unproven.
func (p deleteProver) tree(t guard.DeleteTarget) guard.DeleteProof {
	ctx, cancel := context.WithDeadline(context.Background(), p.deadline)
	defer cancel()
	pr := treeProof(ctx, t)
	if ctx.Err() != nil && !pr.Safe {
		return unproven(errOutOfTime.Error(), settleTime)
	}
	return pr
}

// treeProof is tree's proof, its git reads bound to ctx.
func treeProof(ctx context.Context, t guard.DeleteTarget) guard.DeleteProof {
	path := filepath.Clean(t.Path)
	fi, err := os.Lstat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		// Nothing stands there: the delete removes nothing.
		return guard.DeleteProof{Safe: true}
	case err != nil:
		return unproven("it could not be read ("+firstLine(fsutil.RedactHome(err.Error()))+")", "")
	}
	real := fsutil.RealExistingPath(path)
	for _, p := range []string{path, real} {
		for _, el := range strings.Split(filepath.ToSlash(p), "/") {
			if el == ".git" {
				return unproven("it is in git's own store, which holds the repository's history",
					"Leave git's store to git.")
			}
		}
	}
	fold := fsutil.CaseFoldingFS()
	if pr, bad := worktreeStoreHeld(path, real, fold); bad {
		return pr
	}
	if root, err := gitutil.ToplevelContext(ctx, t.Dir); err == nil && root != "" {
		if pr, bad := holdsWorktree(ctx, root, real, fold); bad {
			return pr
		}
	}
	at := real
	if !fi.IsDir() {
		at = filepath.Dir(real)
	}
	root, err := gitutil.ToplevelContext(ctx, at)
	if pr, held := heldLane("it", err); held {
		return pr
	}
	if err != nil || root == "" {
		if ctx.Err() != nil || gitAbove(at) {
			return unproven("it is in a checkout git could not read", "")
		}
		// In no checkout: nothing git tracks goes with it.
		return guard.DeleteProof{Safe: true}
	}
	if pr, bad := holdsWorktree(ctx, root, real, fold); bad {
		return pr
	}
	rel, err := filepath.Rel(fsutil.RealExistingPath(root), real)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return unproven("where it stands in the checkout "+fsutil.RedactHome(root)+" could not be told", "")
	}
	// A pathspec matches case exactly even where the filesystem folds it
	// (core.ignorecase does not reach pathspecs), so on such a filesystem
	// the tree is read without regard to case, as rm reaches it.
	magic := "literal"
	if fold {
		magic = "literal,icase"
	}
	spec := ":(" + magic + ")" + filepath.ToSlash(rel)
	// One listing gives each tracked path's mode, which names a working tree
	// of another repository (a gitlink, 160000), and its tag, which names a
	// file git is told not to look at (skip-worktree S, assume-unchanged in
	// lower case): what the status below does not read.
	listed, err := gitutil.RunCappedBytesContext(ctx, root, changesCap, "ls-files", "-z", "--stage", "-v", "--", spec)
	if err != nil {
		return unproven("git could not list what it tracks there ("+firstLine(fsutil.RedactHome(err.Error()))+")", "")
	}
	if len(listed) == 0 {
		// Nothing git tracks: build output, the scratch or local tier, an
		// untracked or ignored directory.
		return guard.DeleteProof{Safe: true}
	}
	tracked, err := parseTrackedListing(listed)
	if err != nil {
		return unproven("git's listing of what it tracks there could not be read ("+err.Error()+")", "")
	}
	var unlooked []string
	for _, tp := range tracked {
		abs := filepath.Join(root, filepath.FromSlash(tp.Name))
		if tp.Mode == "160000" && holdsRepository(abs) {
			return unproven("it holds a working tree of another repository at "+tp.Name+
				", whose own changes git does not read from here", "Commit and push what that repository holds, or remove it by its own path once it is clean, first; or delete only the paths you mean.")
		}
		if tp.Tag == 'S' || tp.Tag >= 'a' && tp.Tag <= 'z' {
			if _, err := os.Lstat(abs); err == nil {
				unlooked = append(unlooked, tp.Name)
			}
		}
	}
	if len(unlooked) > 0 {
		return unproven("it holds "+strconv.Itoa(len(unlooked))+" tracked path(s) git is told not to look at (skip-worktree or assume-unchanged), among them "+
			unlooked[0]+", so their edits are not listed", "Clear the flag (`git update-index --no-skip-worktree` or `--no-assume-unchanged`) and commit what is worth keeping, first; or delete only the paths you mean.")
	}
	st, err := gitutil.StatusContext(ctx, root, changesCap, gitutil.StatusOptions{Ignored: true, Pathspecs: []string{spec}})
	if err != nil {
		return unproven("its files could not be read ("+firstLine(fsutil.RedactHome(err.Error()))+")", "")
	}
	if len(st) > 0 {
		return unproven("it holds "+strconv.Itoa(len(st))+" path(s) git has not committed, among them "+st[0].Path+
			" (changed, staged, untracked or ignored)", settleTree)
	}
	return guard.DeleteProof{Safe: true}
}

// settleStore is what settles a delete of abcd's worktree store or of a
// folder in it.
const settleStore = "In the repository that owns a worktree, remove it with `git worktree remove`, or `abcd ahoy worktree prune` after its dry run. " +
	"Where no worktree is left in a folder, delete what stands in it by its own path, then the empty folder."

// worktreeStoreHeld refuses, by path alone, abcd's worktree store, a folder
// that holds it, and a folder directly in it, one repository's, that is not
// empty or cannot be read: the worktrees of repositories this line is not run
// in stand there. An empty folder or a plain file in the store is no concern
// of it, nor is anything where no store stands. path is the target as named
// and real where its links lead. Folders are compared by name and as the file
// system has them, since macOS names a data volume's folder a second time
// under /System/Volumes/Data, which is no link; neither git nor a walk is
// used.
func worktreeStoreHeld(path, real string, fold bool) (guard.DeleteProof, bool) {
	// Where MachineHome errs it still answers with the process's own home,
	// whose store is judged like any other.
	home, _ := abcdhome.MachineHome()
	if !filepath.IsAbs(home) {
		return guard.DeleteProof{}, false
	}
	at := filepath.Join(home, filepath.FromSlash(store.StoreRel))
	if _, err := os.Lstat(at); errors.Is(err, os.ErrNotExist) {
		return guard.DeleteProof{}, false
	}
	for _, p := range []string{path, real} {
		for _, s := range []string{at, fsutil.RealExistingPath(at)} {
			if sameFolder(p, s, fold) {
				return unproven("it is abcd's worktree store, where the worktrees of every repository stand", settleStore), true
			}
			if holdsFolder(p, s, fold) {
				return unproven("it holds abcd's worktree store, where the worktrees of every repository stand", "Delete only the paths you mean inside it."), true
			}
			if sameFolder(filepath.Dir(p), s, fold) && holdsAnEntry(p) {
				return unproven("it is a repository's folder in abcd's worktree store, where that repository's worktrees stand", settleStore), true
			}
		}
	}
	return guard.DeleteProof{}, false
}

// sameFolder reports whether a and b name one folder.
func sameFolder(a, b string, fold bool) bool {
	return fsutil.FoldPath(a, fold) == fsutil.FoldPath(b, fold) || fsutil.SameFile(a, b)
}

// holdsFolder reports whether s stands in p.
func holdsFolder(p, s string, fold bool) bool {
	if fsutil.PathWithin(s, p, fold) {
		return true
	}
	for above := filepath.Dir(s); above != s; above, s = filepath.Dir(above), above {
		if fsutil.SameFile(above, p) {
			return true
		}
	}
	return false
}

// holdsAnEntry reports whether p is a folder that is not shown empty: one
// with an entry, or one that cannot be read. A link and a file are no folder.
func holdsAnEntry(p string) bool {
	fi, err := os.Lstat(p)
	if err != nil {
		return !errors.Is(err, os.ErrNotExist)
	}
	if !fi.IsDir() {
		return false
	}
	f, err := os.Open(p)
	if err != nil {
		return true
	}
	defer f.Close()
	_, err = f.Readdirnames(1)
	return !errors.Is(err, io.EOF)
}

// holdsWorktree refuses a tree at real that holds a working tree of the
// repository root is a checkout of: its main working tree, whose removal
// takes git's store of its history, or a linked worktree, which git removes
// itself once the guard proves it.
func holdsWorktree(ctx context.Context, root, real string, fold bool) (guard.DeleteProof, bool) {
	wts, err := gitutil.ListWorktreesContext(ctx, root, proofListCap)
	if err != nil {
		return unproven("the repository's worktrees could not be listed ("+firstLine(fsutil.RedactHome(err.Error()))+")", ""), true
	}
	for i, wt := range wts {
		if wt.Bare || !fsutil.PathWithin(fsutil.RealExistingPath(wt.Path), real, fold) {
			continue
		}
		if i == 0 {
			return unproven("it holds the repository's main working tree at "+fsutil.RedactHome(wt.Path)+", and git's store of its history with it",
				"Delete only the paths you mean inside it."), true
		}
		return unproven("it holds the worktree "+fsutil.RedactHome(wt.Path)+", which git still lists",
			"Remove a worktree with `git worktree remove`, which the guard proves, or `abcd ahoy worktree prune` after its dry run, not by deleting its folder."), true
	}
	return guard.DeleteProof{}, false
}

// trackedPath is one record of `git ls-files -z --stage -v`: its tag (H, S,
// or a lower-case letter for assume-unchanged), its mode and its path.
type trackedPath struct {
	Tag  byte
	Mode string
	Name string
}

// parseTrackedListing reads `git ls-files -z --stage -v` output, each record
// "<tag> <mode> <object> <stage>\t<path>" ended by a NUL. A record that does
// not read so is an error, never passed over: the proof reads every tracked
// path or none.
func parseTrackedListing(out []byte) ([]trackedPath, error) {
	var got []trackedPath
	for _, rec := range strings.Split(string(out), "\x00") {
		if rec == "" {
			continue
		}
		meta, name, ok := strings.Cut(rec, "\t")
		f := strings.Fields(meta)
		if !ok || name == "" || len(f) != 4 || len(f[0]) != 1 || len(f[1]) != 6 {
			return nil, fmt.Errorf("a record git wrote does not read as a tracked path: %q", firstLine(fsutil.RedactHome(rec)))
		}
		got = append(got, trackedPath{Tag: f[0][0], Mode: f[1], Name: name})
	}
	return got, nil
}

// holdsRepository reports whether a gitlink's path holds a working tree: a
// .git entry, or anything at all, since a submodule not checked out is an
// empty folder. A path that cannot be read holds one, the fail-closed side.
func holdsRepository(abs string) bool {
	if _, err := os.Lstat(filepath.Join(abs, ".git")); err == nil {
		return true
	}
	entries, err := os.ReadDir(abs)
	if errors.Is(err, os.ErrNotExist) {
		return false
	}
	return err != nil || len(entries) > 0
}

// gitAbove reports whether dir or a directory above it holds a .git entry:
// a checkout, whether or not git could read it.
func gitAbove(dir string) bool {
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Lstat(filepath.Join(d, ".git")); err == nil {
			return true
		}
		if filepath.Dir(d) == d {
			return false
		}
	}
}

// reservationsRead reports whether the liveness probe has reservations to
// read: the options' snapshot, or one this checkout fetched. It reads them
// with the proof's own deadline, through claim.ViewHoldsContext, as held
// does: the proof judges the holds and when they were fetched, never the
// generated files, which claim.View would also keep in the local tier, so
// `guard check` and the guard hook, which prove a `git worktree remove` line
// here, would write there (iss-2612020755476787).
func (p deleteProver) reservationsRead(root string) bool {
	if !p.o.Probe.Reservations.FetchedAt.IsZero() {
		return true
	}
	ctx, cancel := context.WithDeadline(context.Background(), p.deadline)
	defer cancel()
	snap, err := claim.ViewHoldsContext(ctx, root, time.Now())
	return err == nil && !snap.FetchedAt.IsZero()
}

// held asks the liveness probe whether anything holds the worktree. Every
// proof and every failed check holds it; the recent-write hint alone does
// not, since it proves no holder, and a worktree is most often removed soon
// after its last write. The reservations are read with the proof's own
// deadline, through claim.ViewHoldsContext, which writes nothing
// (reservationsRead).
func (p deleteProver) held(root, def, path string) (string, bool) {
	o := p.o.Probe
	records, done := context.WithDeadline(context.Background(), p.deadline)
	defer done()
	if o.CopyView == nil {
		o.CopyView = worktreeViewContext(records)
	}
	if o.Reservations.FetchedAt.IsZero() {
		if snap, err := claim.ViewHoldsContext(records, root, time.Now()); err == nil {
			o.Reservations = snap
		}
	}
	if o.Runs == nil && o.RunsUnread == "" {
		runs, err := loop.Runs(root)
		if err != nil {
			o.RunsUnread = err.Error()
		}
		o.Runs = runs
	}
	ctx, cancel := context.WithTimeout(context.Background(), proofProcessLimit)
	defer cancel()
	probe := newProbe(ctx, o)
	w := Worktree{Path: path}
	if _, foreign, err := probe.owner(fsutil.RealExistingPath(path)); !foreign && err == nil {
		w.Changed = changedPaths(path, def)
	}
	l := probe.Judge(w)
	if records.Err() != nil {
		return errOutOfTime.Error(), true
	}
	if !l.Held {
		return "", false
	}
	var why []string
	for _, e := range l.Evidence {
		if e.Kind != KindRecentWrite {
			why = append(why, e.Detail)
		}
	}
	if len(why) == 0 {
		return "", false
	}
	return strings.Join(why, "; "), true
}

// openPullRequests is the numbers of the open pull requests from branch in a
// forge listing. One from a fork's branch of the same name counts too: this
// errs towards refusing the delete.
func openPullRequests(listing, branch string) ([]string, error) {
	var prs []struct {
		Number      int    `json:"number"`
		HeadRefName string `json:"headRefName"`
		State       string `json:"state"`
	}
	if err := json.Unmarshal([]byte(listing), &prs); err != nil {
		return nil, err
	}
	var open []string
	for _, pr := range prs {
		if pr.HeadRefName == branch && pr.State == "OPEN" {
			open = append(open, strconv.Itoa(pr.Number))
		}
	}
	return open, nil
}

// pushDestinations are the refs of a remote a push's destination dest can
// name, in git's order: git matches it against the remote's refs by the
// rev-parse rules (git-rev-parse(1), SPECIFYING REVISIONS), so heads/x names
// refs/heads/x, and x names refs/tags/x or refs/remotes/x as well as
// refs/heads/x.
func pushDestinations(dest string) []string {
	return []string{
		dest,
		"refs/" + dest,
		"refs/tags/" + dest,
		"refs/heads/" + dest,
		"refs/remotes/" + dest,
		"refs/remotes/" + dest + "/HEAD",
	}
}

// lsRemoteRefs is the default RemoteRefs: one `git ls-remote` of the refs.
// The guard's prover reaches it with no context of its own to pass
// (guard.DeleteProver takes none), so it keeps its own deadline here, made
// in the call that runs git. The listing is read line by line to its end
// (gitutil.RunNetEachContext), and each ref is read from the line naming it
// exactly (gitutil.RefListing): git lists, for each, every ref whose name
// ends in its path too. A listing not read to its end is an error.
func lsRemoteRefs(dir, remote string, refs []string) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), proofNetLimit)
	defer cancel()
	ls := make([]gitutil.RefListing, len(refs))
	for i, r := range refs {
		ls[i].Ref = r
	}
	args := append([]string{"ls-remote", "--", remote}, refs...)
	err := gitutil.RunNetEachContext(ctx, dir, gitutil.RefLineMax, func(line string) {
		for i := range ls {
			ls[i].Line(line)
		}
	}, args...)
	if err != nil {
		return nil, errors.New(firstLine(gitutil.ScrubURLCredentials(err.Error())))
	}
	tips := map[string]string{}
	for _, l := range ls {
		tip, found, err := remoteTipAnswer(l, nil)
		if err != nil {
			return nil, err
		}
		if found {
			tips[l.Ref] = tip
		}
	}
	return tips, nil
}

// lsRemoteTipContext reads the tip origin holds for branch, and whether it
// holds it, bound to ctx as well as proofNetLimit: the sweep's last check
// before it deletes a branch on origin asks with its run's context. The
// listing of refs/heads/<branch> is read line by line to its end
// (gitutil.RunNetEachContext), and the tip from the line naming
// refs/heads/<branch> exactly (gitutil.RefListing).
func lsRemoteTipContext(ctx context.Context, dir, remote, branch string) (string, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, proofNetLimit)
	defer cancel()
	l := gitutil.RefListing{Ref: "refs/heads/" + branch}
	err := gitutil.RunNetEachContext(ctx, dir, gitutil.RefLineMax, l.Line, "ls-remote", "--", remote, l.Ref)
	return remoteTipAnswer(l, err)
}

// remoteTipAnswer reads one `git ls-remote <remote> <ref>`, l its lines
// naming ref: the tip origin holds for ref, whether it holds ref at all, or
// why it could not be asked. The error is scrubbed of the credentials a URL
// in it carries before it is kept, and before the cut to its first line.
func remoteTipAnswer(l gitutil.RefListing, err error) (string, bool, error) {
	if err != nil {
		return "", false, errors.New(firstLine(gitutil.ScrubURLCredentials(err.Error())))
	}
	if l.Tips == 0 {
		return "", false, nil
	}
	if !gitutil.IsFullSHA(l.Tip) {
		return "", false, fmt.Errorf("its answer for %s is not an object name", l.Ref)
	}
	return l.Tip, true, nil
}

// displayRef names a default-branch ref the way a person reads it:
// origin/main.
func displayRef(ref string) string {
	return strings.TrimPrefix(strings.TrimPrefix(ref, "refs/remotes/"), "refs/heads/")
}

// short is an object name cut to twelve hex digits for a refusal.
func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

// firstLine is an error's first line.
func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
