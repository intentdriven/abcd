package sweep

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/report"
	"github.com/intentdriven/abcd/internal/gittest"
)

// kindOrder is each row kind's place in the spec's Rows order: the worktrees
// with the strays and the embargo store, then the local branches, the
// branches on origin, the reservations and the inbox.
var kindOrder = map[RowKind]int{
	RowWorktree: 0, RowStray: 0, RowEmbargoStore: 0,
	RowBranch: 1, RowRemoteBranch: 2, RowReservation: 3, RowInbox: 4,
}

// everyKind is a repository with one item of each kind a sweep acts on: a
// merged lane worktree, a merged local branch, a merged branch on origin, a
// spent reservation (judged by a fake) and a waiting inbox report, in a
// checkout standing in for abcd's own. It answers the options a whole sweep
// runs with, their forge answering both the pull-request listings and the
// workflow's calls, and the workflow fake.
func everyKind(t *testing.T) (*gittest.Repo, Options, *workflowForge) {
	t.Helper()
	repo, _ := originRepo(t)
	root := gittest.RootCommit(t, repo.Root())
	t.Cleanup(report.SetAbcdRootCommitForTest(root))
	prev := promoteRootCommit
	promoteRootCommit = root
	t.Cleanup(func() { promoteRootCommit = prev })

	mergedAdd(t, repo, "wt")
	branchWith(repo, "loc", "loc.txt")
	repo.Git("merge", "-q", "--ff-only", "loc")
	tip := mergedOnOrigin(repo, "feat", "feat.txt")
	fileReport(t, "capture refuses a slug with a digit first")
	noWaitBetweenRunListings(t)

	prs := &fakeForge{prs: []pullRequest{mergedPR(4, "feat", tip)}}
	wf := &workflowForge{runs: []string{runListing(t, 10), runListing(t, 11)}}
	o := sweepOpts()
	o.Forge = func(dir string, args ...string) (string, error) {
		if len(args) > 0 && args[0] == "pr" {
			return prs.gh(dir, args...)
		}
		return wf.gh(dir, args...)
	}
	o.reservations = spentAndKept().judge
	return repo, o, wf
}

// TestOneSweepRunsEveryHalfInTheSpecsOrder: a whole dry run lists every kind
// of item, in the order of the spec's Rows, dispatching nothing; the applied
// run acts on one item of each kind.
func TestOneSweepRunsEveryHalfInTheSpecsOrder(t *testing.T) {
	repo, o, wf := everyKind(t)

	dry, err := runSweep(context.Background(), repo.Root(), o, false)
	if err != nil {
		t.Fatal(err)
	}
	place, seen := 0, map[int]bool{}
	for _, r := range dry.Rows {
		p, ok := kindOrder[r.Kind]
		if !ok || p < place {
			t.Fatalf("row %s (%s) comes out of the spec's order: %+v", r.Name, r.Kind, dry.Rows)
		}
		place, seen[p] = p, true
	}
	if len(seen) != 5 {
		t.Fatalf("the dry run lists %d of the five kinds: %+v", len(seen), dry.Rows)
	}
	if len(wf.dispatches()) != 0 || dry.Applied || dry.ExitCode() != ExitActed {
		t.Fatalf("a dry run dispatched %d times, applied %v, exits %d", len(wf.dispatches()), dry.Applied, dry.ExitCode())
	}

	res, err := runSweep(context.Background(), repo.Root(), o, true)
	if err != nil {
		t.Fatalf("%v: %+v", err, res.Rows)
	}
	acted := map[RowKind]Outcome{}
	for _, r := range res.Rows {
		if r.Outcome != OutcomeKept {
			acted[r.Kind] = r.Outcome
		}
	}
	want := map[RowKind]Outcome{RowWorktree: OutcomeRemoved, RowBranch: OutcomeDeleted, RowRemoteBranch: OutcomeDeleted,
		RowReservation: OutcomeDispatched, RowInbox: OutcomePromoted}
	for k, o := range want {
		if acted[k] != o {
			t.Fatalf("no %s row was %s: %+v", k, o, res.Rows)
		}
	}
	if len(wf.dispatches()) != 1 || !strings.Contains(res.Workflow, "run 11") || res.ExitCode() != ExitActed {
		t.Fatalf("dispatched %d times, workflow %q, exit %d", len(wf.dispatches()), res.Workflow, res.ExitCode())
	}
}

// TestAHalfThatRefusesLeavesTheOthersToAct: a reservation judgement that
// fails refuses that half alone; the inbox after it is still promoted, and
// the run carries the refusal, so it exits 2. Options without the build
// loop's reader refuse the whole run before any half runs.
func TestAHalfThatRefusesLeavesTheOthersToAct(t *testing.T) {
	repo, o, wf := everyKind(t)
	j := spentAndKept()
	j.err = errors.New("the reservations could not be fetched")
	o.reservations = j.judge

	res, err := runSweep(context.Background(), repo.Root(), o, true)
	if err == nil || res.ExitCode() != ExitRefused || !strings.Contains(res.Refusal, "judging the reservations: the reservations could not be fetched") {
		t.Fatalf("err %v, exit %d, refusal %q", err, res.ExitCode(), res.Refusal)
	}
	var promoted bool
	for _, r := range res.Rows {
		if r.Kind == RowReservation {
			t.Fatalf("a refused half has rows: %+v", r)
		}
		promoted = promoted || (r.Kind == RowInbox && r.Outcome == OutcomePromoted)
	}
	if !promoted || len(wf.dispatches()) != 0 {
		t.Fatalf("the inbox was promoted: %v; dispatches %d; rows %+v", promoted, len(wf.dispatches()), res.Rows)
	}

	o.Held = nil
	res, err = runSweep(context.Background(), repo.Root(), o, true)
	if err == nil || res.ExitCode() != ExitRefused || len(res.Rows) != 0 {
		t.Fatalf("a run with no reader of the loop's holds: err %v, exit %d, rows %+v", err, res.ExitCode(), res.Rows)
	}
}

// TestEveryHalfsRefusalIsCarried: two halves that refuse are both in the
// run's Refusal and its error, each named by its half, in the order the
// halves ran, and the error wraps each half's cause.
func TestEveryHalfsRefusalIsCarried(t *testing.T) {
	repo, o, _ := everyKind(t)
	fetchFailed := errors.New("the reservations could not be fetched")
	j := spentAndKept()
	j.err = fetchFailed
	o.reservations = j.judge
	inboxFailed := errors.New("the inbox is not a folder")
	o.inbox = func() ([]report.Entry, error) { return nil, inboxFailed }

	res, err := runSweep(context.Background(), repo.Root(), o, true)
	want := "reservations: judging the reservations: the reservations could not be fetched; inbox: reading abcd's inbox: the inbox is not a folder"
	if err == nil || res.Refusal != want || err.Error() != want || res.ExitCode() != ExitRefused {
		t.Fatalf("refusal %q, err %v, exit %d; want %q", res.Refusal, err, res.ExitCode(), want)
	}
	if !errors.Is(err, fetchFailed) || !errors.Is(err, inboxFailed) {
		t.Fatalf("the error %v does not wrap both halves' causes", err)
	}
}

// TestAWholeDryRunChangesNothing: a whole dry run leaves the checkout, and
// HOME with origin, the store's worktrees and abcd's inbox under it, byte for
// byte as they were, and asks the forge nothing that changes anything: only
// for the repository and its pull requests.
func TestAWholeDryRunChangesNothing(t *testing.T) {
	repo, o, wf := everyKind(t)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	rec := &recorder{}
	o.Forge = rec.wrap(o.Forge)
	roots := []string{repo.Root(), home}
	before := treeHash(t, roots...)

	res, err := runSweep(context.Background(), repo.Root(), o, false)
	if err != nil {
		t.Fatal(err)
	}
	after := treeHash(t, roots...)
	for p, h := range before {
		if after[p] != h {
			t.Errorf("the dry run changed %s", p)
		}
	}
	for p := range after {
		if _, ok := before[p]; !ok {
			t.Errorf("the dry run made %s", p)
		}
	}
	for _, c := range rec.all() {
		if !isRepoView(c) && !(len(c) >= 2 && c[0] == "pr" && c[1] == "list") {
			t.Errorf("the dry run asked gh %s", strings.Join(c, " "))
		}
	}
	if len(wf.dispatches()) != 0 || res.ExitCode() != ExitActed || len(res.Rows) == 0 {
		t.Fatalf("dispatches %d, exit %d, rows %d", len(wf.dispatches()), res.ExitCode(), len(res.Rows))
	}
}

// TestRunAdmittedActsOnlyWhenItsDryRunIsAdmitted: the applied run stands on
// its own dry run's judgement (iss-2611281623098395): admit is handed the
// dry run's rows, a refusal is the answer with nothing acted on, and an
// admit that answers nil lets the applied run act.
func TestRunAdmittedActsOnlyWhenItsDryRunIsAdmitted(t *testing.T) {
	repo, o, wf := everyKind(t)
	no := errors.New("no dry run of this call")
	var seen Result
	res, err := RunAdmitted(context.Background(), repo.Root(), o, func(dry Result) error { seen = dry; return no })
	if !errors.Is(err, no) || res.Applied || len(seen.Rows) == 0 || seen.Applied {
		t.Fatalf("a refused admit: err %v, applied %v, the dry run handed over %+v", err, res.Applied, seen.Rows)
	}
	if len(wf.dispatches()) != 0 {
		t.Fatalf("a refused admit dispatched %d times", len(wf.dispatches()))
	}
	if out := repo.Git("branch", "--list", "loc"); !strings.Contains(out, "loc") {
		t.Fatalf("a refused admit deleted the branch: %q", out)
	}
	res, err = RunAdmitted(context.Background(), repo.Root(), o, func(Result) error { return nil })
	if err != nil || !res.Applied || res.ExitCode() != ExitActed {
		t.Fatalf("an admitted run: err %v, applied %v, exit %d", err, res.Applied, res.ExitCode())
	}
}

// TestRunAdmittedActsOnlyOnWhatItsDryRunShowed: an item that becomes one to
// act on after the dry judgement admit was handed — here a local branch and a
// lane worktree merged while admit runs — is kept by the applied run, named
// as not in the dry run, while what the dry run showed is acted on.
func TestRunAdmittedActsOnlyOnWhatItsDryRunShowed(t *testing.T) {
	repo, o, _ := everyKind(t)
	var late string
	res, err := RunAdmitted(context.Background(), repo.Root(), o, func(Result) error {
		branchWith(repo, "late", "late.txt")
		repo.Git("merge", "-q", "--ff-only", "late")
		late = mergedAdd(t, repo, "latewt")
		publish(repo)
		return nil
	})
	if err != nil || !res.Applied {
		t.Fatalf("the admitted run did not act: err %v, applied %v", err, res.Applied)
	}
	if out := repo.Git("branch", "--list", "late"); !strings.Contains(out, "late") {
		t.Fatalf("the applied run deleted a branch its dry run never showed")
	}
	if _, err := os.Stat(late); err != nil {
		t.Fatalf("the applied run removed a worktree its dry run never showed: %v", err)
	}
	loc := false
	for _, r := range res.Rows {
		loc = loc || (r.Kind == RowBranch && r.Name == "loc")
		if (r.Kind == RowBranch && r.Name == "late") || (r.Kind == RowWorktree && r.Name == "latewt") {
			if r.Outcome != OutcomeKept || !strings.Contains(r.Reason, "not in the dry run") {
				t.Errorf("%s %s: outcome %q reason %q, want kept as not in the dry run", r.Kind, r.Name, r.Outcome, r.Reason)
			}
		}
		if r.Kind == RowBranch && r.Name == "loc" && r.Outcome != OutcomeDeleted {
			t.Errorf("the branch the dry run showed was not deleted: %+v", r)
		}
	}
	if !loc {
		t.Errorf("the applied run has no row for the branch its dry run showed: %+v", res.Rows)
	}
}

// TestAReservationIsOneRow: a reservation branch on origin is listed once, as
// the reservation the reservations half judged, not again as a branch on
// origin the sweep never deletes; when the reservations half refuses, the
// branch's own row stays, so the item is still listed. A branch under either
// prefix that the reservations half lists no row for (no reservable id, or a
// tip it skipped) keeps its origin row, judged or not (iss-2612061251459532).
func TestAReservationIsOneRow(t *testing.T) {
	repo, o, _ := everyKind(t)
	listedJudge := spentAndKept()
	listedJudge.rep.Branches[0].Ref = "refs/heads/abcd/reserve/iss-1111111111111111"
	o.reservations = listedJudge.judge
	// One under the reservations folder, one under the name an older release
	// gave it: both are reservations, and neither is listed twice.
	repo.Git("push", "-q", "origin", "main:refs/heads/abcd/reserve/iss-1111111111111111")
	repo.Git("push", "-q", "origin", "main:refs/heads/abcd-reserved/itd-2222222222222222")
	// Two under the prefixes that the reservations half does not list.
	unlisted := []string{"abcd/reserve/notes", "abcd-reserved/iss-3333333333333333"}
	for _, b := range unlisted {
		repo.Git("push", "-q", "origin", "main:refs/heads/"+b)
	}
	repo.Git("fetch", "-q", "origin")
	keepsUnlisted := func(res Result) {
		t.Helper()
		for _, b := range unlisted {
			if !slices.ContainsFunc(res.Rows, func(r Row) bool { return r.Kind == RowRemoteBranch && r.Name == b }) {
				t.Errorf("%s, a branch the reservations half lists no row for, has no origin row: %+v", b, res.Rows)
			}
		}
	}
	count := func(res Result) (onOrigin, reservations int) {
		for _, r := range res.Rows {
			switch {
			case r.Kind == RowRemoteBranch && slices.Contains(unlisted, r.Name):
			case r.Kind == RowRemoteBranch && (strings.HasPrefix(r.Name, "abcd/reserve/") || strings.HasPrefix(r.Name, "abcd-reserved/")):
				onOrigin++
			case r.Kind == RowReservation:
				reservations++
			}
		}
		return onOrigin, reservations
	}

	dry, err := runSweep(context.Background(), repo.Root(), o, false)
	if err != nil {
		t.Fatal(err)
	}
	if onOrigin, res := count(dry); onOrigin != 0 || res != 2 {
		t.Fatalf("%d reservation branches listed as branches on origin and %d reservations; want 0 and 2: %+v", onOrigin, res, dry.Rows)
	}
	keepsUnlisted(dry)

	j := spentAndKept()
	j.err = errors.New("the reservations could not be fetched")
	o.reservations = j.judge
	refused, _ := runSweep(context.Background(), repo.Root(), o, false)
	if onOrigin, res := count(refused); onOrigin != 2 || res != 0 {
		t.Fatalf("with the reservations unjudged, %d branches on origin and %d reservations; want 2 and 0: %+v", onOrigin, res, refused.Rows)
	}
	keepsUnlisted(refused)
}

// TestKeptRowsSayWhy: the rows a summary groups by what clears them carry
// their cause: the default branch protected, an unmerged branch, a merged one
// HEAD has not caught up with, and a reservation kept as recent.
func TestKeptRowsSayWhy(t *testing.T) {
	repo, o, _ := everyKind(t)
	branchWith(repo, "open-work", "w.txt")
	// beh is merged on origin's default branch but not into HEAD, which
	// `git branch -d` checks for a branch with no upstream.
	branchWith(repo, "beh", "beh.txt")
	repo.Git("push", "-q", "origin", "beh:main")
	repo.Git("fetch", "-q", "origin")
	dry, err := runSweep(context.Background(), repo.Root(), o, false)
	if err != nil {
		t.Fatal(err)
	}
	why := map[string]KeepWhy{}
	for _, r := range dry.Rows {
		why[string(r.Kind)+" "+r.Name] = r.Why
	}
	for item, want := range map[string]KeepWhy{
		"branch main":                      WhyProtected,
		"remote-branch main":               WhyProtected,
		"branch open-work":                 WhyUnmerged,
		"branch beh":                       WhyBehind,
		"reservation itd-2222222222222222": WhyRecent,
		"reservation iss-1111111111111111": "",
	} {
		if got, ok := why[item]; !ok || got != want {
			t.Errorf("%s: why %q (listed %v), want %q", item, got, ok, want)
		}
	}
}

// TestAMergedBranchHEADLacksOffTheDefaultBranchIsHEADBehind: a merged branch
// `git branch -d` would refuse because HEAD lacks the merge reads as the
// local main behind only while HEAD is the default branch; on another branch,
// or detached, it reads as HEAD behind, since no pull of the default branch
// changes what that check reads.
func TestAMergedBranchHEADLacksOffTheDefaultBranchIsHEADBehind(t *testing.T) {
	repo, o, _ := everyKind(t)
	branchWith(repo, "beh", "beh.txt")
	repo.Git("push", "-q", "origin", "beh:main")
	repo.Git("fetch", "-q", "origin")
	for _, head := range [][]string{{"switch", "-q", "-c", "elsewhere"}, {"switch", "-q", "--detach"}} {
		repo.Git(head...)
		dry, err := runSweep(context.Background(), repo.Root(), o, false)
		if err != nil {
			t.Fatal(err)
		}
		var why KeepWhy = "unlisted"
		for _, r := range dry.Rows {
			if r.Kind == RowBranch && r.Name == "beh" {
				why = r.Why
			}
		}
		if why != WhyHeadBehind {
			t.Errorf("with HEAD after git %v, beh's why is %q, want %q", head, why, WhyHeadBehind)
		}
	}
}
