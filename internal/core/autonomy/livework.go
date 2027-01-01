package autonomy

import (
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The live work standing for an owed item. An owed branch whose next step is
// its preflight cannot move until that run ends, which takes from minutes to
// hours, so while the person is away a set whose every capped item has live
// work is waiting, not stuck (Judge, row 3). What counts as live work is only
// what abcd can prove from state it owns and the process table: the
// preflight's whole test run, a full preflight waiting at the load gate or
// running past it (a records-only preflight waits at no whole-run gate and writes no
// marker), whose waiter records itself under abcd's home
// (implement.WholeRunMarker). A marker stands for an item's own branch only
// when its command is the preflight's stages, the commit it recorded when it
// was written is the item's head (the run was queued or started at that
// commit; the commit its stages test is not known, and a commit made while it
// is queued leaves it uncounted), its checkout is the worktree the item's
// branch is checked out in, and its process is in the table as this
// account's, named abcd and started when the marker says (within the start
// tolerance widened by each reading's slack, as sessionname.Table judges a
// host), while no receipt names that head: with a receipt the next step is
// the push, not a wait. A run started before a commit therefore does not
// count for that commit. A checkout whose abcd predates the marker's present
// shape writes none that counts, and its items keep the two-wake rule.
//
// A process of this account can write a marker and run under abcd's name, so
// the proof holds against other accounts and stale state, not against this
// account's own agent. That a counted marker is a real preflight is a must
// nothing enforces.
//
// Two more things count, and only on top of that proof.
//
// The first is a ride (markRiding). A branch merged into a bundle gets no
// preflight of its own: the bundle's run covers it, and only that run can
// move it. An item rides a counted run when all of these hold:
//
//   - its next step is its preflight: it is an unpushed branch, or a stacked
//     one whose only need is the preflight (OwedItem.PreflightOnly), receipts
//     are minted here, and the lookup for one naming its head answered that
//     there is none;
//   - it has no open pull request, in a listing that was read, not cut at its
//     limit, and of everyone's open pull requests, not the person's alone;
//   - the run is in a worktree of this repository that has another branch
//     checked out, the carrier, and that worktree's HEAD is still the commit
//     the run's marker recorded;
//   - its head is that commit or an ancestor of it;
//   - the default branch is known, the carrier is not it, the checklist has
//     not dropped the carrier at its present head, whoever made it, and every
//     open pull request from the carrier goes into the default branch.
//
// A riding item's reason is one sentence: that it is inside the carrier, whose
// preflight is queued or running, and to start none of its own. It stays owed,
// and a run that ends with no receipt for it asks for it again; past
// LiveWorkBound the stop lets it run its own (pastRiderTail). Four limits,
// each bounded by the run's end: ancestry still calls a branch contained when
// the carrier merged it and then reverted the merge; a carrier that another
// session's checklist dropped is not seen here; a carrier cut from the branch,
// not yet with a pull request, carries it all the same; and a carrier whose
// pull request was closed looks like one that never had any. Only a preflight
// queued or running carries a branch. A receipt on the containing branch does
// not: it never expires, so it would excuse work inside a branch nobody lands
// any more.
//
// The second is a full gate: an owed branch whose next step is its preflight
// (the lookup for a receipt naming its head answered that there is none) while
// the counted whole runs fill the allowance the load gate admits at once (the
// person's load.preflights, one by default). The session cannot start that
// preflight until a running one ends, so the branch is waiting on the gate.
// Above one slot the runs are counted as the gate counts its slots: the
// markers beneath one running unit of work count once, and a run beneath a
// unit parked at its race gate holds none (machineload.Ahead.AtRaceGate), so
// the processes' arguments are read, once a check and under its ctx. Arguments
// that cannot be read count nothing and are a note. So does an answer that
// leaves out, without an error, a process asked about at, above or beneath a
// counted run: the holders are then not known, and no branch is marked as
// waiting on the gate. With one slot the arguments are read only where a go
// runs beneath a marker's process, to tell a waiter's own question from its
// command.
//
// For the gate, the counted runs come from any checkout of any repository of
// this account: markers live under abcd's home, with no repository filter. So
// one such run, with the default allowance of one, marks every preflight-owed
// branch in this repository waiting. The mark names the first running branch
// (or, for a run outside this repository's worktrees, its process id), counts
// the rest and says the gate is full while they run; where the running ones do
// not fill the allowance and a queued one holds a later starter out, it names
// that one and says the gate is shut while it is queued. A run is queued when
// its waiter has no command beneath it (liveRun.queued). That is within the
// proof's admitted limit above, and the mark is capped by LiveWorkBound.
// Nothing else is waiting on the gate: not a push, a land, a merge or a
// review, and not a branch whose own run is the one running (at another head);
// a repository that mints no receipts is never marked. An allowance that
// cannot be read counts nothing and is a note, and the two-wake rule applies.
//
// Not counted, and must not be until something proves it: a build run's lane
// agent (the loop's judgement of its agents is its own, and answers unknown
// for a host-driven agent while the session that drives it lives), and a
// host's background agent abcd did not start. Nothing enforces that beyond
// this reader reading neither.

// readLiveWork marks each capped item on a branch with the live work standing
// for it, while away. Every read it makes is under the check's ctx and marks
// the reading cut short when that ctx has ended (cutShort): a ctx already
// ended reads no marker and starts no process read. A read that fails for any
// other reason is a note, and no item is marked: the two-wake rule applies.
// A receipt read that fails is a note too, and leaves its item unmarked; an
// absent receipt is an answer (noReceipt).
// The process table is read once a check (readProcs), here only when a
// marker is found, and shared with a drive's hold on its lanes
// (driveHolds), which may have read it already; the live sessions' read
// (holders.go) reads it apart, through occupancy, so a check that needs both
// reads it twice.
func (r *owedReader) readLiveWork() {
	if !r.away {
		return
	}
	var cands []int
	for i, it := range r.items {
		if it.Capped && it.Branch != "" && it.Head != "" {
			cands = append(cands, i)
		}
	}
	if len(cands) == 0 || r.cutShort(r.expired()) {
		return
	}
	marks, err := implement.ReadWholeRunMarkers(r.home)
	if err != nil {
		r.note("whether a whole test run is live for an owed item was not read (%s), so none is counted as waiting on one", termsafe.CleanProseLine(fsutil.RedactHome(err.Error()), 256))
		return
	}
	if len(marks) == 0 || r.cutShort(r.expired()) {
		return
	}
	snap, tab, err := r.readProcs()
	if r.cutShort(err != nil) {
		r.note("the process table was not read before the check's deadline, so no whole test run is counted as live")
		return
	}
	if err != nil {
		r.note("whether a whole test run is live for an owed item was not read (%s), so none is counted as waiting on one", termsafe.CleanProseLine(fsutil.RedactHome(err.Error()), 256))
		return
	}
	// A go child of a run's waiter is told from its command by its arguments,
	// so they are read only when there is one; unread, it counts as the command.
	var args map[int][]string
	if goBeneathAMarker(marks, snap) {
		args, _ = r.gateArgs(snap)
	}
	runs := liveWholeRuns(marks, snap, args, tab, uint32(os.Geteuid()))
	if len(runs) == 0 {
		return
	}
	wts, err := gitutil.ListWorktreesContext(r.ctx, r.root, gitutil.MaxWorktreeListing)
	if r.cutShort(err != nil) {
		return
	}
	if err != nil {
		r.note("the worktrees were not listed, so no whole test run is counted as live for an owed item")
		return
	}
	for _, i := range cands {
		it := &r.items[i]
		run, ok := runFor(runs, wts, it.Branch, it.Head)
		if !ok || !r.noReceipt(it.Branch, it.Head) || r.cut {
			continue
		}
		it.Live = &LiveWork{
			What:     fmt.Sprintf("a whole test run (abcd process %d) queued or started at %s (the commit its stages test is not known)", run.pid, shortHead(it.Head)),
			Since:    run.since,
			waitsFor: BranchWord(it.Branch, owedNameBytes) + "'s preflight",
		}
	}
	// Before the gate, so the mark names the run that carries the branch.
	r.markRiding(cands, runs, wts)
	r.waitOnFullGate(cands, runs, wts)
	r.noteUnreadReceipts()
}

// rideNameBytes caps each branch name in a riding item's reason. The two names
// and the words with them then come to at most 233 bytes, under the 256 the
// reason is cut at (describeItem), so "start none of its own" is always read.
const rideNameBytes = 80

// markRiding marks each candidate that rides a counted run: its branch's head
// is inside the commit that run's preflight was queued or started at, in
// another branch's worktree. The head comment of this file has every
// condition. A read that fails or is cut short marks nothing.
func (r *owedReader) markRiding(cands []int, runs []liveRun, wts []gitutil.Worktree) {
	// Where no receipts are minted no preflight is owed. A listing not read,
	// cut at its limit or of the person's pull requests alone cannot say a
	// branch has none, or a carrier's go into the default branch; and with no
	// default branch known, it could itself carry.
	if !r.receiptsMinted || !r.list.read || r.list.truncated || r.list.mine || r.defName == "" {
		return
	}
	var riders []int
	for _, i := range cands {
		it := r.items[i]
		preflightNext := it.Kind == OwedUnpushed || (it.Kind == OwedStacked && it.PreflightOnly)
		if it.Live != nil || !preflightNext || it.PR != 0 {
			continue
		}
		if _, open := r.list.byHead(it.Branch, r.person); open {
			continue
		}
		riders = append(riders, i)
	}
	if len(riders) == 0 {
		return
	}
	// A counted commit -> each local branch inside it -> that branch's head,
	// listed once for each commit.
	inside := map[string]map[string]string{}
	for _, run := range runs {
		carrier, ok := carrierOf(run, wts)
		if !ok || carrier == r.defName || r.checklistDropped[carrier] || r.landsElsewhere(carrier) {
			continue
		}
		held, listed := inside[run.head]
		if !listed {
			held = r.branchesInside(run.head)
			inside[run.head] = held
		}
		for _, i := range riders {
			it := &r.items[i]
			if it.Live != nil || it.Branch == carrier || held[it.Branch] != it.Head {
				continue
			}
			if !r.noReceipt(it.Branch, it.Head) {
				continue
			}
			it.Live = &LiveWork{
				What:    BranchWord(carrier, 120) + "'s preflight, whose commit holds this branch",
				Since:   run.since,
				Carrier: carrier,
			}
			// The reader's reason asked for the preflight, its one need, so it
			// is replaced whole.
			it.Reason = fmt.Sprintf("%s is inside %s, whose preflight is queued or running: start none of its own",
				BranchWord(it.Branch, rideNameBytes), BranchWord(carrier, rideNameBytes))
		}
	}
}

// noReceipt reports that the receipt read answered and no receipt names head,
// which every mark of live work needs. A read that failed cannot say, so it
// marks nothing: the deadline marks the reading cut short, and any other reason
// is kept for the one note that names every such branch (noteUnreadReceipts).
func (r *owedReader) noReceipt(branch, head string) bool {
	p, err := landing.ReceiptOutsideLanesContext(r.ctx, r.root, head)
	if r.cutShort(err != nil) {
		return false
	}
	if err != nil {
		if len(r.receiptsUnread) == 0 {
			r.receiptUnreadWhy = err
		}
		if !slices.Contains(r.receiptsUnread, branch) {
			r.receiptsUnread = append(r.receiptsUnread, branch)
		}
		return false
	}
	return p == ""
}

// noteUnreadReceipts notes the branches whose receipt lookup failed for a mark
// of live work, all in one note however many they are, since one folder that
// cannot be searched fails every lookup: at most maxHeldNamed by name, the rest
// counted, and the first one's cause, last, where the cut at maxReasonNote takes
// it before a name.
func (r *owedReader) noteUnreadReceipts() {
	named, more := r.receiptsUnread, ""
	if len(named) == 0 {
		return
	}
	why := termsafe.CleanProseLine(fsutil.RedactHome(r.receiptUnreadWhy.Error()), 256)
	if len(named) == 1 {
		r.note("the preflight receipt of branch %s was not read, so it is not counted as waiting on a run or on the gate: %s", BranchWord(named[0], owedNameBytes), why)
		return
	}
	if n := len(named) - maxHeldNamed; n > 0 {
		named, more = named[:maxHeldNamed], fmt.Sprintf(" and %d more", n)
	}
	words := make([]string, len(named))
	for i, b := range named {
		words[i] = BranchWord(b, owedNameBytes)
	}
	r.note("the preflight receipts of branches %s%s were not read, so none of them is counted as waiting on a run or on the gate; for the first: %s", strings.Join(words, ", "), more, why)
}

// landsElsewhere reports whether any open pull request from branch in this
// repository (a fork's branch of the same name is not it, as byHead judges)
// goes into a branch other than the default one.
func (r *owedReader) landsElsewhere(branch string) bool {
	for _, p := range r.list.prs {
		if !p.IsCrossRepository && p.HeadRefName == branch && p.BaseRefName != r.defName {
			return true
		}
	}
	return false
}

// carrierOf is the branch checked out in the worktree run is in, while that
// worktree's HEAD is still the commit the run's marker recorded.
func carrierOf(run liveRun, wts []gitutil.Worktree) (string, bool) {
	for _, wt := range wts {
		branch, ok := strings.CutPrefix(wt.Branch, "refs/heads/")
		if ok && !wt.Bare && wt.Head == run.head && sameDir(run.dir, wt.Path) {
			return branch, true
		}
	}
	return "", false
}

// branchesInside is each local branch whose head is commit or an ancestor of
// it, with that head; nil when git did not say.
func (r *owedReader) branchesInside(commit string) map[string]string {
	out, err := r.git("for-each-ref", "--merged="+commit, "--format=%(refname) %(objectname)", "refs/heads/")
	if r.cutShort(err != nil) {
		return nil
	}
	if err != nil {
		r.note("the branches inside a running preflight's commit were not listed, so none is counted as riding it")
		return nil
	}
	held := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		ref, head, _ := strings.Cut(strings.TrimSpace(line), " ")
		if name, ok := strings.CutPrefix(ref, "refs/heads/"); ok {
			held[name] = head
		}
	}
	return held
}

// waitOnFullGate marks each candidate whose next step is its preflight, and
// that no counted run stands for, as waiting on the load gate when the counted
// runs fill the account's allowance. A candidate with a counted run in its own
// checkout (at another head) is not waiting on the gate, and nothing else is
// marked: only an item no receipt names, the preflight being its owed step.
func (r *owedReader) waitOnFullGate(cands []int, runs []liveRun, wts []gitutil.Worktree) {
	if !r.receiptsMinted {
		// A repository that mints no receipts owes the push for unpushed
		// commits, not a preflight (owedread.go): nothing waits on the gate.
		return
	}
	var waiting []int
	for _, i := range cands {
		it := &r.items[i]
		if it.Live != nil || it.Kind != OwedUnpushed || runsIn(runs, wts, it.Branch) {
			continue
		}
		if !r.noReceipt(it.Branch, it.Head) || r.cut {
			continue
		}
		waiting = append(waiting, i)
	}
	if len(waiting) == 0 {
		return
	}
	read := r.slotsRead
	if read == nil {
		read = func(home string) (int, error) {
			n, _, _, err := implement.PersonPreflightSlots(os.Getenv, home)
			return n, err
		}
	}
	slots, err := read(r.home)
	if err != nil || slots < 1 {
		why := "a count below one"
		if err != nil {
			why = termsafe.CleanProseLine(fsutil.RedactHome(err.Error()), 256)
		}
		r.note("how many whole test runs the load gate admits at once was not read (%s), so no owed branch is counted as waiting on a full gate", why)
		return
	}
	if slots > 1 {
		// The gate does not count a unit parked at its race gate, and counts
		// a unit once however many markers sit beneath it; and it is shut to
		// a later starter by any waiter queued ahead, whatever the slots, so a
		// counted run of this account's queued at its first gate fills it even
		// below the slots. The arguments are read once a check, only here.
		held, queued, unread := r.gateHolders(runs, slots)
		if unread != "" {
			r.note("%s, so no owed branch is counted as waiting on a full gate", unread)
			return
		}
		if len(held) < slots && !queued {
			return
		}
		runs = held
	} else if len(runs) < slots {
		return
	}
	since := runs[0].since
	for _, run := range runs {
		if run.since.Before(since) {
			since = run.since
		}
	}
	// The mark says full only of runs that run their command: short of that,
	// it is a queued run that shuts the gate.
	var running, queued []liveRun
	for _, run := range runs {
		if run.queued {
			queued = append(queued, run)
		} else {
			running = append(running, run)
		}
	}
	lead, state, one, several := running, "full", "runs", "run"
	if len(running) < slots && len(queued) > 0 {
		lead, state, one, several = queued, "shut", "is queued", "are queued"
	}
	// The first run is named and the rest counted, so the mark stays well
	// under the cap the stop's reason is cut at (judge.go).
	what := fmt.Sprintf("the load gate, %s while %s %s", state, runName(lead[0], wts), one)
	if len(lead) > 1 {
		what = fmt.Sprintf("the load gate, %s while %s and %d more %s", state, runName(lead[0], wts), len(lead)-1, several)
	}
	for _, i := range waiting {
		r.items[i].Live = &LiveWork{What: what, Since: since, waitsFor: "the load gate"}
	}
}

// gateHolders are the counted runs that hold a slot as the load gate counts
// slots above one: a run beneath a unit parked at its race gate holds none
// (machineload.Ahead.AtRaceGate), the runs beneath one unit running past the
// gate (Busy) are one, by the earliest started, and every other counted run, a
// queued one included, is its own, as at one slot. queued reports that a
// counted run (not one beneath a unit at its race gate) sits beneath a waiter
// queued ahead at the first gate, which shuts the gate to a later starter
// whatever the slots are (machineload.Ahead.Shut); only this account's counted
// runs say so, never another account's queued waiter. unread says why the
// holders are not known, and is empty when they are: the table or the
// processes' arguments could not be read, under the check's ctx, or the answer
// left out a process that bears on the count (argsLeftOut).
func (r *owedReader) gateHolders(runs []liveRun, slots int) (held []liveRun, queued bool, unread string) {
	const notRead = "the processes' arguments were not read"
	snap, _, err := r.readProcs()
	if err != nil {
		return nil, false, notRead
	}
	args, ok := r.gateArgs(snap)
	if !ok {
		return nil, false, notRead
	}
	snap = machineload.StandIns(snap, args)
	if argsLeftOut(runs, snap, args) {
		return nil, false, "the arguments of a process at, above or beneath a whole test run were not read"
	}
	held, queued = holdersOf(runs, snap, args, slots)
	return held, queued, ""
}

// argsLeftOut reports whether args, ReadArgs's answer, has no entry for a
// process it was asked about that is a counted run, is beneath one or is above
// one. ReadArgs leaves out a process it could not read without an error, and
// the queue reads a missing entry as no arguments at all: a race waiter would
// leave its run holding a slot, and a make above two markers would leave them
// holding two.
func argsLeftOut(runs []liveRun, snap machineload.Snapshot, args map[int][]string) bool {
	for _, pid := range machineload.GateCandidates(snap, machineload.Self{}) {
		if _, read := args[pid]; read {
			continue
		}
		if slices.ContainsFunc(runs, func(run liveRun) bool {
			return run.pid == pid || machineload.Descends(snap.Procs, pid, run.pid) || machineload.Descends(snap.Procs, run.pid, pid)
		}) {
			return true
		}
	}
	return false
}

// holdersOf is gateHolders over what was read.
func holdersOf(runs []liveRun, snap machineload.Snapshot, args map[int][]string, slots int) (out []liveRun, queued bool) {
	ahead := machineload.QueueAhead(snap, machineload.Self{}, args)
	busy := ahead.TakingSlots(slots).Busy
	under := func(run liveRun, unit int) bool {
		return run.pid == unit || machineload.Descends(snap.Procs, run.pid, unit)
	}
	byUnit := map[int]liveRun{}
	for _, run := range runs {
		if slices.ContainsFunc(ahead.AtRaceGate, func(unit int) bool { return under(run, unit) }) {
			continue // idle at its race gate: the gate counts it no slot
		}
		if slices.ContainsFunc(ahead.Queued, func(unit int) bool { return under(run, unit) }) {
			queued = true
		}
		// A unit running past its first gate counts once however many markers
		// sit beneath it; any other counted run, a queued one included, is its
		// own unit, as the one-slot count has it: a queued run shuts the gate.
		i := slices.IndexFunc(busy, func(unit int) bool { return under(run, unit) })
		if i < 0 {
			out = append(out, run)
			continue
		}
		if cur, held := byUnit[busy[i]]; !held || run.since.Before(cur.since) {
			byUnit[busy[i]] = run
		}
	}
	for _, run := range byUnit {
		out = append(out, run)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].since.Equal(out[j].since) {
			return out[i].since.Before(out[j].since)
		}
		return out[i].pid < out[j].pid
	})
	return out, queued
}

// gateArgs is the arguments of the processes the gate's queue reads, read once
// a check and under the check's ctx: a ctx already ended starts no process
// read, and one that ends during it abandons the answer (the read itself keeps
// its own cap). ok is false when they could not be read.
func (r *owedReader) gateArgs(snap machineload.Snapshot) (map[int][]string, bool) {
	if r.argsRead {
		return r.args, r.argsOK
	}
	r.argsRead = true
	if r.cutShort(r.ctx.Err() != nil) || r.ctx.Err() != nil {
		return nil, false
	}
	read := r.procArgs
	if read == nil {
		read = machineload.ReadArgs
	}
	type answer struct {
		args map[int][]string
		err  error
	}
	done := make(chan answer, 1)
	go func() {
		a, err := read(machineload.GateCandidates(snap, machineload.Self{}))
		done <- answer{a, err}
	}()
	select {
	case a := <-done:
		r.args, r.argsOK = a.args, a.err == nil
	case <-r.ctx.Done():
		r.cutShort(true)
	}
	return r.args, r.argsOK
}

// runName is how a counted run is named for the gate it fills: the branch
// checked out in its checkout when there is one, else its process.
func runName(run liveRun, wts []gitutil.Worktree) string {
	for _, wt := range wts {
		if !wt.Bare && wt.Branch != "" && sameDir(run.dir, wt.Path) {
			return BranchWord(strings.TrimPrefix(wt.Branch, "refs/heads/"), 120) + "'s preflight"
		}
	}
	return fmt.Sprintf("the preflight of abcd process %d", run.pid)
}

// runsIn reports whether a counted run is in the checkout branch is checked
// out in, whatever head it was written at.
func runsIn(runs []liveRun, wts []gitutil.Worktree, branch string) bool {
	for _, wt := range wts {
		if wt.Bare || wt.Branch != "refs/heads/"+branch {
			continue
		}
		for _, run := range runs {
			if sameDir(run.dir, wt.Path) {
				return true
			}
		}
	}
	return false
}

// goBeneathAMarker reports whether snap holds a go directly beneath a marker's
// process.
func goBeneathAMarker(marks []implement.WholeRunMarker, snap machineload.Snapshot) bool {
	return slices.ContainsFunc(snap.Procs, func(p machineload.Proc) bool {
		return p.Name == machineload.GoProgram &&
			slices.ContainsFunc(marks, func(m implement.WholeRunMarker) bool { return m.PID == p.PPID })
	})
}

// liveRun is a whole run's marker its process proves: the checkout it runs
// in, the commit it was written at, and when the process started, as the
// table read it. queued says its waiter runs no command yet: the table holds
// no child of it but its own errands (machineload.IsErrand), as the gate
// judges a waiter.
type liveRun struct {
	pid    int
	dir    string
	head   string
	since  time.Time
	queued bool
}

// liveWholeRuns are the preflight's markers whose pid the table holds as a
// process of uid, named abcd, started when the marker says
// (sessionname.Table.Alive, within the start tolerance widened by the
// table's read and the marker's own slack). Any other marker counts for
// nothing: a command that is not the preflight's stages, another account's
// process, a later process given the pid, or a run that has ended.
func liveWholeRuns(marks []implement.WholeRunMarker, snap machineload.Snapshot, args map[int][]string, tab sessionname.Table, uid uint32) []liveRun {
	byPID := make(map[int]machineload.Proc, len(snap.Procs))
	running := map[int]bool{}
	for _, p := range snap.Procs {
		byPID[p.PID] = p
		if !machineload.IsErrand(p, args) {
			running[p.PPID] = true
		}
	}
	var out []liveRun
	for _, m := range marks {
		p, ok := byPID[m.PID]
		if !ok || p.UID != uid || !machineload.IsAbcdName(p.Name) || m.Kind != implement.WholeRunKind || m.Preflight == nil || !*m.Preflight {
			continue
		}
		if !tab.Alive(sessionname.Host{PID: m.PID, StartUnix: m.StartUnix, Slack: m.StartSlack}) {
			continue
		}
		out = append(out, liveRun{pid: m.PID, dir: m.Dir, head: m.Head, since: tab.ReadAt.Add(-p.Age), queued: !running[m.PID]})
	}
	return out
}

// runFor is the live run for branch at head: one whose marker was written at
// head, in the checkout that is the worktree branch is checked out in, that
// worktree's HEAD being head.
func runFor(runs []liveRun, wts []gitutil.Worktree, branch, head string) (liveRun, bool) {
	for _, wt := range wts {
		if wt.Bare || wt.Branch != "refs/heads/"+branch || wt.Head != head {
			continue
		}
		for _, run := range runs {
			if run.head == head && sameDir(run.dir, wt.Path) {
				return run, true
			}
		}
	}
	return liveRun{}, false
}

// readProcs reads the machine's process table once a check, under the
// check's ctx, for the live work standing for an owed item and for a drive's
// hold on its run's lanes (driveHolds): the snapshot, the table the
// liveness judgements read it as, and why it could not be read.
func (r *owedReader) readProcs() (machineload.Snapshot, sessionname.Table, error) {
	if !r.procsRead {
		r.procsRead = true
		read := r.procTable
		if read == nil {
			read = machineload.ReadContext
		}
		before := time.Now()
		r.procSnap, r.procErr = read(r.ctx)
		took := time.Since(before)
		if r.procErr == nil && !r.procSnap.HasProcs {
			r.procErr = fmt.Errorf("the process table was not read")
		}
		r.procTab = sessionname.Table{Procs: r.procSnap.Procs, ReadAt: before, Took: took, BootID: r.procSnap.BootID}
	}
	return r.procSnap, r.procTab, r.procErr
}
