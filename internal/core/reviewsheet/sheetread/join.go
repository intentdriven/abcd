package sheetread

// join.go joins sheets to the landings that merged them (D3, the intent's
// "What It Looks Like"): a sheet joins the landing of the pull request whose
// branch is the sheet's branch and whose own commits (reachable from the
// merge's second parent and not from its first) include the sheet's last
// reviewed head. A squash is found by its pull request, a rebase by the patch
// of its last reviewed head on the default branch; both are shown outside the
// join. A sheet no landing takes is counted apart.

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/landings"
	"github.com/intentdriven/abcd/internal/core/reviewsheet"
)

// JoinKind says how a landing and a sheet came together.
type JoinKind string

const (
	// JoinMerge is a merge commit whose pull request's own commits include the
	// sheet's last reviewed head.
	JoinMerge JoinKind = "merge"
	// JoinSquash is a squash merge found by its pull request: outside the join.
	JoinSquash JoinKind = "squash"
	// JoinRebase is a rebase merge found by the patch of its commits: outside
	// the join.
	JoinRebase JoinKind = "rebase"
	// JoinNone is a landing no sheet joins.
	JoinNone JoinKind = "none"
)

// Reader reads the sheets of one repository and joins them to its landings.
type Reader struct {
	// Home is the person's home directory, where abcd's home holds the store.
	Home string
	// Dir is a checkout of the repository, for git and for the forge client.
	Dir string
	// Forge runs the forge client; nil is the landing package's own, bound to
	// the call's ctx and run in Dir.
	Forge landing.ForgeCall
	// Issues lists the issues captured in the repository's ledger, for the
	// later issues that are possible escapes. Nil reads none: the possible
	// escapes from issues are then unread and the Joined says so.
	Issues func(ctx context.Context) ([]Issue, error)
}

// Issue is one captured issue, as far as a possible escape reads it: where it
// was found, when it was captured, and whether it was filed from a change's
// own review.
type Issue struct {
	ID         string
	FoundAt    string
	Captured   time.Time
	FromReview bool
}

// Landed is one row of the landings listing with what the sheets say of it.
type Landed struct {
	Row   landings.Row
	Join  JoinKind
	Sheet *Sheet
	// Branch is the pull request's branch, "" where neither the forge nor the
	// merge commit's subject named it.
	Branch string
	Rounds Rounds
	// Builder is the lane's builder as the sheet records it, with its status.
	Builder reviewsheet.Builder
	// CapLanded marks a lane landed at its fix-round cap: its failures are
	// unattributed.
	CapLanded bool
	// TierMove marks a lane in which a failed round moved a role up a tier.
	TierMove bool
	// FullRounds counts the full rounds of the lane that passed: a lane with
	// none has no review set, and no failure after review is charged to one.
	FullRounds int
	// FullCheck is how the lane's full check reads: "read" for a loop lane,
	// "unread" for a hand-run lane (its failed preflights leave no record), "".
	FullCheck string
	// CIRead says whether the change's CI runs were read; CIWhy says why not.
	CIRead bool
	CIWhy  string
	// MergeGroupWhy is why the merge-group runs were not read whole, "" where
	// they were: the landing's merge-group failures then read unread, not none.
	MergeGroupWhy string
	// IssuesRead says whether the ledger's issues were read for possible
	// escapes.
	IssuesRead bool
	// Checks are the later failures, each classed.
	Checks []Check
	// Why says, for a landing outside the join, why its failures read
	// unattributed.
	Why string
}

// Rounds says what is known of how many rounds a lane had.
type Rounds struct {
	// Known is false where the sheet cannot say: a landed head with no round,
	// a gap in a loop lane's numbers, a file of the sheet that was lost.
	Known bool
	Why   string
	// LowerBound marks a count that is the rounds recorded, at least that many
	// (a hand-run lane).
	LowerBound bool
	Count      int
	// Fix is the number of rounds shown with the cause fix of the last round's
	// findings.
	Fix int
}

// Joined is Join's answer.
type Joined struct {
	// Landings are the listing's rows, newest first, each with what the sheets
	// say of it.
	Landings []Landed
	// Unlanded are the sheets no row of the listing took: still in review,
	// abandoned, landed outside the listing's range, or opened by --new-sheet
	// and left.
	Unlanded []*Sheet
	// Notices are single lines to say: a store that could not be read whole, a
	// forge that could not be asked.
	Notices []string
}

// Join reads the store and joins every sheet it holds to a row of l.
func (r *Reader) Join(ctx context.Context, l landings.Listing) (Joined, error) {
	sheets, notice, err := r.readStore(ctx)
	if err != nil {
		return Joined{}, err
	}
	var out Joined
	if notice != "" {
		out.Notices = append(out.Notices, notice)
	}
	var nums []int
	for _, row := range l.Rows {
		if row.PR != 0 {
			nums = append(nums, row.PR)
		}
	}
	facts := landings.ReadPullRequests(ctx, r.Dir, r.Forge, nums)
	if facts.Why != "" {
		out.Notices = append(out.Notices, facts.Why)
	}
	sheets = splitAtMerges(sheets, facts)

	taken := map[string]bool{}
	byBranch := map[string][]*Sheet{}
	for _, s := range sheets {
		if len(s.Rounds) > 0 {
			byBranch[s.Branch] = append(byBranch[s.Branch], s)
		}
	}
	ci := &ciReads{r: r, facts: facts}
	for _, row := range l.Rows {
		ld := Landed{Row: row, Join: JoinNone}
		r.joinRow(ctx, &ld, facts, byBranch, taken)
		out.Landings = append(out.Landings, ld)
	}
	r.joinRebased(ctx, out.Landings, sheets, taken)
	for i := range out.Landings {
		ld := &out.Landings[i]
		if ld.Sheet != nil {
			r.analyse(ctx, ld, ci)
		}
	}
	for _, s := range sheets {
		if !taken[s.ID] && len(s.Rounds) > 0 {
			out.Unlanded = append(out.Unlanded, s)
		}
	}
	out.Notices = append(out.Notices, ci.notices...)
	return out, nil
}

// joinRow joins a row to the newest sheet its pull request's own commits hold
// the last head of, or finds it merged outside the join by squash.
func (r *Reader) joinRow(ctx context.Context, ld *Landed, facts landings.PullRequests, byBranch map[string][]*Sheet, taken map[string]bool) {
	row := ld.Row
	if row.PR == 0 || row.ForgeSays != "" {
		return
	}
	parents, err := r.parentsOf(ctx, row.Commit)
	if err != nil {
		return
	}
	pr, haveFacts := facts.Got[row.PR]
	branch := pr.Branch
	if haveFacts && pr.MergeCommit != row.Commit {
		// the forge says the pull request merged as another commit
		return
	}
	if len(parents) == 2 {
		if branch == "" {
			subject, err := r.git(ctx, 1<<12, "", "log", "-1", "--format=%s", row.Commit, "--")
			if err == nil {
				branch, _ = branchFromSubject(subject)
			}
		}
		ld.Branch = clean(branch)
		cands := byBranch[branch]
		for _, s := range newestFirst(cands) {
			if taken[s.ID] {
				continue
			}
			head := s.LastHead()
			if r.isAncestor(ctx, head, parents[1]) && !r.isAncestor(ctx, head, parents[0]) {
				ld.Join, ld.Sheet = JoinMerge, s
				taken[s.ID] = true
				return
			}
		}
		return
	}
	if len(parents) == 1 && haveFacts && branch != "" {
		ld.Branch = clean(branch)
		for _, s := range newestFirst(byBranch[branch]) {
			if taken[s.ID] || !pr.MergedAt.IsZero() && s.Opened.After(pr.MergedAt) {
				continue
			}
			head := s.LastHead()
			if head == pr.Head || pr.Head != "" && r.isAncestor(ctx, head, pr.Head) {
				ld.Join, ld.Sheet = JoinSquash, s
				ld.Why = "merged by squash, outside the join: its failures read unattributed"
				taken[s.ID] = true
				return
			}
		}
	}
}

// joinRebased finds, for each sheet no row took, a landing that carries the
// change of its last reviewed head on the default branch: a rebase merge puts
// the lane's commits there under new names. A patch id proposes the landing and
// a replay of the change on the landing's parent confirms it
// (worktree.Replayed), so a git older than 2.40 joins none this way.
func (r *Reader) joinRebased(ctx context.Context, rows []Landed, sheets []*Sheet, taken map[string]bool) {
	patches := map[string]string{}
	patch := func(sha string) string {
		p, ok := patches[sha]
		if !ok {
			p = r.patchID(ctx, sha)
			patches[sha] = p
		}
		return p
	}
	for _, s := range sheets {
		if taken[s.ID] || len(s.Rounds) == 0 || !r.has(ctx, s.LastHead()) {
			continue
		}
		want := patch(s.LastHead())
		if want == "" {
			continue
		}
		for i := range rows {
			ld := &rows[i]
			if ld.Join != JoinNone || ld.Row.PR != 0 || ld.Row.When.Before(s.Opened) || ld.Row.Class != landings.ClassPersonPush {
				continue
			}
			if patch(ld.Row.Commit) == want && ld.Row.Commit != s.LastHead() &&
				worktree.Replayed(ctx, r.Dir, s.LastHead()+"^", s.LastHead(), ld.Row.Commit) {
				ld.Join, ld.Sheet, ld.Branch = JoinRebase, s, s.Branch
				ld.Why = "merged by rebase, outside the join: its failures read unattributed"
				taken[s.ID] = true
				break
			}
		}
	}
}

func newestFirst(ss []*Sheet) []*Sheet {
	out := slices.Clone(ss)
	slices.SortStableFunc(out, func(a, b *Sheet) int { return b.Last.Compare(a.Last) })
	return out
}

// splitAtMerges reads a sheet kept open across a squash or rebase of its
// branch as two: the rounds recorded after a merge the forge reports for the
// branch's pull request belong to a later change under the same name.
func splitAtMerges(sheets []*Sheet, facts landings.PullRequests) []*Sheet {
	merges := map[string][]time.Time{}
	for _, pr := range facts.Got {
		if !pr.MergedAt.IsZero() {
			merges[pr.Branch] = append(merges[pr.Branch], pr.MergedAt)
		}
	}
	var out []*Sheet
	for _, s := range sheets {
		times := merges[s.Branch]
		slices.SortFunc(times, func(a, b time.Time) int { return a.Compare(b) })
		cur := s
		n := 1
		for _, t := range times {
			var before, after []*Round
			for _, rd := range cur.Rounds {
				if rd.At.After(t) {
					after = append(after, rd)
				} else {
					before = append(before, rd)
				}
			}
			if len(before) == 0 || len(after) == 0 {
				continue
			}
			n++
			next := *cur
			next.ID = fmt.Sprintf("%s+%d", s.ID, n)
			next.Rounds, next.Events = after, nil
			next.Opened = after[0].At
			cur.Rounds = before
			var ours, theirs []Event
			for _, ev := range cur.Events {
				if ev.At.After(t) {
					theirs = append(theirs, ev)
				} else {
					ours = append(ours, ev)
				}
			}
			cur.Events, next.Events = ours, theirs
			// the part after the merge is the one the branch's later
			// landing joins; the earlier part is its own change
			cur.lastHead, next.lastHead = before[len(before)-1].Head, after[len(after)-1].Head
			// each part is newest by what it holds, not by the whole sheet's
			cur.Last, next.Last = partLast(cur), partLast(&next)
			cp := *cur
			out = append(out, &cp)
			cur = &next
		}
		out = append(out, cur)
	}
	return out
}

// partLast is the newest time a split part's own rounds and events hold, or
// its opening where it holds none.
func partLast(s *Sheet) time.Time {
	last := s.Opened
	for _, rd := range s.Rounds {
		if rd.At.After(last) {
			last = rd.At
		}
	}
	for _, ev := range s.Events {
		if ev.At.After(last) {
			last = ev.At
		}
	}
	return last
}
