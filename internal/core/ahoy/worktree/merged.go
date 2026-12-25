package worktree

// merged.go is the merged judgement (spc-2609301811532881, decision 2): a
// worktree's branch is merged into the default branch when the forge records
// it, when its tip is the default branch's ancestor and holds commits of its
// own, or when its content is on the default branch commit by commit (a
// rebase merge) or as one change (a squash merge). Each test errs towards
// unmerged, because an unmerged worktree is kept and a merged one may be
// reclaimed. A worktree the store added has its own commits counted from the
// start Add recorded (start.go); any other is judged from its reflog alone.

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// GH runs the forge client with args from dir and returns its output: the
// front door hands the repository's own bounded runner. A failure of any kind
// (no client, no login, no GitHub remote, no answer in time) is no forge.
type GH func(dir string, args ...string) (string, error)

// The ways a merged branch was judged, as the row's judged_by column names them.
const (
	byForge    = "forge"
	byAncestry = "ancestry"
	byContent  = "content"
)

// The bounds of the judgement's reads. A read past its bound is no answer,
// and no answer is unmerged.
const (
	// prListLimit is how many pull requests of any state the forge is asked
	// for, newest first: the proof that one merged.
	prListLimit = 500
	// openPRLimit is how many open pull requests the forge is asked for. A
	// listing that holds this many is not whole, and shows no branch free of
	// one.
	openPRLimit = 1000
	// reflogCap bounds a branch's reflog, an object name and a subject a
	// line.
	reflogCap = 1 << 20
	// diffCap bounds a branch's whole diff.
	diffCap = 16 << 20
	// logCap bounds one read of commits' patches.
	logCap = 32 << 20
	// objectNameCap bounds one object's name.
	objectNameCap = 4096
)

// judgement is one branch's merged judgement and how it was reached.
type judgement struct {
	merged bool
	by     string
}

// pullRequest is the one forge listing's record of a pull request, in gh's
// own field names.
type pullRequest struct {
	HeadRefName       string `json:"headRefName"`
	HeadRefOid        string `json:"headRefOid"`
	BaseRefName       string `json:"baseRefName"`
	IsCrossRepository bool   `json:"isCrossRepository"`
	State             string `json:"state"`
}

// openPulls is what the forge said is open: the head branches of the open pull
// requests, and unread when it was asked and its answer shows no branch free of
// one.
type openPulls struct {
	heads  map[string]bool
	unread bool
}

// askForge reads the forge's pull requests once for a run, in two calls. The
// first takes the newest pull requests in every state and groups them by head
// branch; a merge is found there. The second takes only the open ones
// (iss-2612230020203792), since an open one older than all that the first call
// returns would otherwise seem not to exist. The second is made even if the
// first fails, and its answer counts. If neither call gives any output, no
// listings are returned and the note says that no forge answered. Short of
// that, a first listing that cannot be read means the forge proves no merge,
// and an open listing that fails, cannot be parsed or is full to its limit
// means no branch can be called free of an open pull request. The note says
// which of the two it was.
func askForge(forge GH, dir string) (map[string][]pullRequest, openPulls, string) {
	noForge := func(why string) (map[string][]pullRequest, openPulls, string) {
		return nil, openPulls{}, "no forge answered (" + why + "); merged is judged from git alone, and open pull requests were not read"
	}
	if forge == nil {
		return noForge("none was asked")
	}
	// answered is whether the forge gave any output, whether or not it parses.
	list := func(state string, limit int, fields string) (prs []pullRequest, why string, answered bool) {
		out, err := forge(dir, "pr", "list", "--state="+state, fmt.Sprintf("--limit=%d", limit), "--json="+fields)
		if err != nil {
			return nil, termsafe.Sanitize(fsutil.RedactHome(firstLine(err.Error()))), false
		}
		if json.Unmarshal([]byte(out), &prs) != nil {
			return nil, "its listing of pull requests does not parse", true
		}
		return prs, "", true
	}
	prs, why, answered := list("all", prListLimit, "headRefName,headRefOid,baseRefName,isCrossRepository,state")
	open, openWhy, openAnswered := list("open", openPRLimit, "headRefName,state")
	if openWhy == "" && len(open) >= openPRLimit {
		openWhy = fmt.Sprintf("the forge listed %d, its limit, so more may be open", len(open))
	}
	if why != "" && openWhy != "" && !answered && !openAnswered {
		return noForge(why)
	}
	var notes []string
	var by map[string][]pullRequest
	if why != "" {
		notes = append(notes, "the forge's listing of pull requests of every state could not be read ("+why+"), so merged is judged from git alone")
	} else {
		by = map[string][]pullRequest{}
		for _, pr := range prs {
			by[pr.HeadRefName] = append(by[pr.HeadRefName], pr)
		}
	}
	pulls := openPulls{heads: map[string]bool{}}
	if openWhy != "" {
		pulls = openPulls{unread: true}
		notes = append(notes, "open pull requests could not be read ("+openWhy+"), so no worktree is judged quiet")
	} else {
		for _, pr := range open {
			if pr.State == "OPEN" {
				pulls.heads[pr.HeadRefName] = true
			}
		}
	}
	return by, pulls, strings.Join(notes, "; ")
}

// from reports whether the forge listed an open pull request from wt's branch.
// A pull request from a fork's branch of the same name counts too: this errs
// towards an active worktree, which is kept.
func (o openPulls) from(wt gitutil.Worktree) bool {
	branch, ok := strings.CutPrefix(wt.Branch, "refs/heads/")
	return ok && o.heads[branch]
}

// judge is the merged judgement of wt's branch against the default branch
// def, read from dir, a checkout of the repository. start is the commit the
// store recorded the branch starting at when it added the worktree, or "" for
// none. A detached worktree, a repository with no default branch and a tip git
// cannot name are unmerged. Its history is read in run.
func judge(run *Run, dir, def string, wt gitutil.Worktree, start string, prs map[string][]pullRequest) judgement {
	branch, ok := strings.CutPrefix(wt.Branch, "refs/heads/")
	if !ok || def == "" {
		return judgement{}
	}
	tip, err := run.readIn(dir, "", objectNameCap, "rev-parse", "--verify", "--quiet", wt.Branch+"^{commit}", "--")
	if tip = strings.TrimSpace(tip); err != nil || !gitutil.IsFullSHA(tip) {
		return judgement{}
	}
	return judgeTip(run, dir, def, wt.Branch, branch, tip, start, prs[branch])
}

// Asking is how a caller of Merged asks its question.
type Asking int

// AncestryKeeps makes ancestry enough: a tip the default branch already holds is
// merged, even on a branch that never made a commit. The shell guard's delete
// proof asks this way, because its question is what a delete would lose, and
// such a branch has nothing to lose.
const AncestryKeeps Asking = 1

// Merged is the merged judgement for a caller outside the store: whether the
// commit tip of the branch ref (refs/heads/<b> or refs/remotes/<r>/<b>) is
// merged into the default branch def, read from dir, and how. prs is the
// forge's listing of pull requests from that branch as JSON in gh's field
// names (headRefName, headRefOid, baseRefName, isCrossRepository, state), or
// nil when the forge was not asked; a listing that does not parse counts as
// none. It is the one judgement the worktree store's reclaim and the shell
// guard's delete proof share (iss-2610241239492159), erring towards unmerged
// the same way for both, the proof asking with AncestryKeeps, and why says why
// a branch is not shown merged. Every read of history it makes is as stored,
// so no graft file, refs/replace entry or commit-graph makes a commit look
// held by def that def's stored history does not hold.
//
// Each call reads afresh, for a caller that acts on the answer, and has
// singleTime to do it in, or what is left of ctx's time where that is less; a
// run that judges many branches asks (*Run).Merged.
func Merged(ctx context.Context, dir, def, ref, tip string, prs []byte, asking ...Asking) (merged bool, by string, why Unshown) {
	r, cancel := singleRun(ctx, dir)
	defer cancel()
	r.ancestryKeeps = slices.Contains(asking, AncestryKeeps)
	if merged, by = r.Merged(def, ref, tip, prs); merged {
		return true, by, 0
	}
	return false, "", r.unshown()
}

// Merged is the package's Merged judged within the run: its time, and the
// patch ids it has read. A judgement the end of that time cut into, or one
// asked after it, is not merged.
func (r *Run) Merged(def, ref, tip string, prs []byte) (merged bool, by string) {
	if def == "" || !gitutil.IsFullSHA(tip) {
		return false, ""
	}
	var listed []pullRequest
	if prs != nil && json.Unmarshal(prs, &listed) != nil {
		listed = nil
	}
	branch := branchName(ref)
	var own []pullRequest
	for _, pr := range listed {
		if pr.HeadRefName == branch {
			own = append(own, pr)
		}
	}
	j := judgeTip(r, r.dir, def, ref, branch, tip, "", own)
	if r.over() != nil {
		return false, ""
	}
	return j.merged, j.by
}

// judgeTip is judge past resolving the tip: ref is the branch's full ref,
// branch its name, and prs the forge's pull requests from it. def is a name a
// fetch can move while it is read, so every read of the default branch is of
// the one commit it names when the judgement first reads it: two states of it
// could show merged what neither holds.
func judgeTip(run *Run, dir, def, ref, branch, tip, start string, prs []pullRequest) judgement {
	// The forge's answer counts only at the local tip: a branch that gained
	// commits after its pull request merged has work the merge does not hold.
	for _, pr := range prs {
		if pr.State == "MERGED" && !pr.IsCrossRepository && pr.HeadRefOid == tip && pr.BaseRefName == branchName(def) {
			return judgement{true, byForge}
		}
	}
	// The default branch, checked out in a worktree of its own, holds every
	// commit of the default branch and none merged into it.
	isDefault := ref == def || branch == branchName(def)
	if isDefault && !run.ancestryKeeps {
		return judgement{}
	}
	at, ok := run.commit(dir, def)
	if !ok {
		return judgement{}
	}
	if run.isAncestor(dir, tip, at) {
		// A branch cut and never committed to is an ancestor of its base too,
		// and so is one fast-forwarded along it since; the store counts it
		// merged only when it holds a commit of its own.
		if run.ancestryKeeps || run.ownCommit(dir, ref, tip, start) {
			return judgement{true, byAncestry}
		}
		// Nothing of tip's is outside def, so neither content test can
		// find it.
		return judgement{}
	}
	if !isDefault && (run.rebased(at, tip) || run.squashed(at, tip)) {
		return judgement{true, byContent}
	}
	return judgement{}
}

// commit is the commit the name of stands for, read in dir; a name git answers
// no commit for is a read with no answer.
func (r *Run) commit(dir, of string) (string, bool) {
	out, err := r.readIn(dir, "", objectNameCap, "rev-parse", "--verify", "--quiet", "--end-of-options", of+"^{commit}")
	if out = strings.TrimSpace(out); err != nil || !gitutil.IsFullSHA(out) {
		r.partial = true
		return "", false
	}
	return out, true
}

// branchName is the default branch's name on the forge: ref with its local or
// remote-tracking prefix taken off.
func branchName(ref string) string {
	if b, ok := strings.CutPrefix(ref, "refs/heads/"); ok {
		return b
	}
	if r, ok := strings.CutPrefix(ref, "refs/remotes/"); ok {
		if _, b, ok := strings.Cut(r, "/"); ok {
			return b
		}
	}
	return ref
}

// isAncestor reports whether ancestor is an ancestor of descendant in history
// as stored, read in dir; a read that fails or is cut short is no.
func (r *Run) isAncestor(dir, ancestor, descendant string) bool {
	_, err := r.readIn(dir, "", objectNameCap, "merge-base", "--is-ancestor", "--end-of-options", ancestor, descendant)
	r.doubt(err)
	return err == nil
}

// notAncestor reports whether git answered that commit is not an ancestor of
// of, by naming another commit as their merge base; a read that gives no
// answer is no, too.
func (r *Run) notAncestor(dir, commit, of string) bool {
	out, err := r.readIn(dir, "", objectNameCap, "merge-base", "--end-of-options", commit, of)
	r.doubt(err)
	return err == nil && strings.TrimSpace(out) != commit
}

// ownCommit reports whether ref's reflog proves the branch made a commit of
// its own that its tip still holds: an entry written by a commit, a
// cherry-pick or a merge that made a merge commit, newer than the entry that
// records where the branch began. A fast-forward, a reset and the branch's
// creation make no commit. A branch with no reflog to prove a commit is judged
// by the content tests alone.
//
// Where the reflog begins is not enough on its own: a reflog whose oldest
// entry is not that beginning has lost part of the branch's history to expiry,
// and a copied branch's can keep the source's beginning and commits once the
// copy's own entries expire (iss-2610231011465325). So with start, the commit
// the store recorded the branch starting at, a commit counts only when it is
// not already in start, which no other branch's history can satisfy; without
// it, the reflog must still reach the branch's beginning.
func (r *Run) ownCommit(dir, ref, tip, start string) bool {
	out, err := r.readIn(dir, "", reflogCap, "log", "-g", "--format=%H%x00%gs", ref, "--")
	if err != nil {
		r.partial = true
		return false
	}
	// Newest first. Every command that creates a branch (git branch,
	// checkout -b, switch -c, worktree add -b) writes "branch: Created from
	// <start>" as its first entry. `git branch -c` copies the source branch's
	// reflog with it, so every entry older than the copy is the other branch's
	// history, and the copy is where this branch began. `git branch -m`
	// carries the branch's own reflog forward under its new name, so the scan
	// goes on past a rename.
	var made []string
	began := false
	for _, line := range strings.Split(out, "\n") {
		sha, subject, ok := strings.Cut(line, "\x00")
		if !ok || !gitutil.IsFullSHA(sha) {
			continue
		}
		if strings.HasPrefix(subject, "Branch: copied ") || strings.HasPrefix(subject, "branch: Created from ") {
			began = true
			break
		}
		if madeACommit(subject) {
			made = append(made, sha)
		}
	}
	if !began && start == "" {
		return false
	}
	for _, sha := range made {
		// A commit counts only when git says it is not in start: a read
		// that fails there is a doubt, and the commit does not count.
		if start != "" && !r.notAncestor(dir, sha, start) {
			continue
		}
		if r.isAncestor(dir, sha, tip) {
			return true
		}
	}
	return false
}

// madeACommit reports whether a reflog subject is one git writes when the
// branch gains a commit it made: "commit: …", "commit (amend): …",
// "commit (merge): …", "cherry-pick: …", or a merge that was no fast-forward.
func madeACommit(subject string) bool {
	switch {
	case strings.HasPrefix(subject, "commit:"), strings.HasPrefix(subject, "commit ("),
		strings.HasPrefix(subject, "cherry-pick:"):
		return true
	case strings.HasPrefix(subject, "merge "):
		return strings.Contains(subject, ": Merge made by")
	}
	return false
}

// asStored is one bounded git read of history as stored, its output verbatim.
func asStored(dir, stdin string, maxBytes int, args ...string) (string, error) {
	out, err := gitutil.RunCappedBytesAsStoredContext(context.Background(), dir, stdin, maxBytes, args...)
	return string(out), err
}
