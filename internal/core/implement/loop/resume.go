package loop

// resume.go is the take-over (itd-2611041549461012, spc-2611041706004822): when
// the session coordinating a run is gone, the next one reads what the run wrote
// down and steps on, and nothing is started twice. ListRuns is the reading: it
// writes nothing and uses no network. TakeRun acts on it, in the order that makes
// it safe: an arrived receipt is collected before anything else, an agent gone
// has its uncommitted work saved aside and named before its await is re-told, and
// a reservation a stop released is taken again before any of that lets a stage
// start. TakeRun itself starts no agent; that stays with the next step. Both
// judge an agent a step started through a runner by its own process, as its
// launch's entry in the launch ledger names it, before the run's record of the
// step that started it (spc-2611050505250705 step 2).

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/runstop"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/core/statusblock"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// StageResume is the refusal stage and the run record's stage for a take-over.
const StageResume = "resume"

// whyDriverGone marks an await kept because its driver is gone, so a restart
// re-tells it.
const whyDriverGone = "its driver is gone"

// ListedAgent is one agent a lane awaits, as the record can judge it.
type ListedAgent struct {
	Role  string     `json:"role"`
	State AgentState `json:"state"`
	// Receipt is the path its receipt lands at, and ReceiptArrived whether a file
	// stands there uncollected.
	Receipt        string `json:"receipt"`
	ReceiptArrived bool   `json:"receipt_arrived"`
	// Route names the runner a recorded launch started it on; "" for the host's.
	Route string `json:"route,omitempty"`
	// Launch is the launch ledger's entry for the agent's launch, and Process the
	// agent's own process as that entry names it, which State is judged by (alive
	// while it runs, lost once it has gone); "" and 0 when the ledger names
	// neither, and State is then the run's own record's word. An entry that names
	// only its launcher has a Launch and no Process (spc-2611050505250705 step 2).
	Launch  string `json:"launch,omitempty"`
	Process int    `json:"process,omitempty"`
}

// ListedLane is one lane with anything left.
type ListedLane struct {
	ID     string        `json:"id"`
	Stage  Stage         `json:"stage"`
	Branch string        `json:"branch,omitempty"`
	Agents []ListedAgent `json:"agents"`
	// PR is the lane's pull request as the state names it; 0 for none.
	PR int `json:"pr,omitempty"`
	// BaseMoved is how many commits origin's default branch, as last fetched, is
	// past the lane's base; nil when that cannot be told.
	BaseMoved *int `json:"base_moved,omitempty"`
	// Uncommitted is how many files the lane's worktree holds uncommitted; nil
	// when it was not read, with UnreadWhy saying why.
	Uncommitted *int   `json:"uncommitted,omitempty"`
	UnreadWhy   string `json:"unread_why,omitempty"`
	// Asides are the saved-aside directories of the lane, oldest first.
	Asides []string `json:"asides,omitempty"`
	// Forge is what the forge says of the lane's pull request, read by a take-over
	// only; nil in the bare listing, which uses no network, and for no pull request.
	Forge *LaneForge `json:"forge,omitempty"`
}

// ForgeState is what the forge says of a lane's pull request.
type ForgeState string

// The states a take-over reads a lane's pull request in.
const (
	ForgeOpen        ForgeState = "open"
	ForgeArmed       ForgeState = "armed"
	ForgeConflicting ForgeState = "conflicting"
	ForgeMerged      ForgeState = "merged"
	ForgeClosed      ForgeState = "closed"
	ForgeUnread      ForgeState = "unread"
)

// LaneForge is a lane's pull request as the forge's one listing shows it.
type LaneForge struct {
	State ForgeState `json:"state"`
	Note  string     `json:"note"`
}

// named reports whether a take-over names the pull request among what it left:
// one the forge cannot merge, closed, merged with the lane's head unproven, or one
// it could not read, which may be drifting unseen.
func (f *LaneForge) named() bool {
	return f != nil && f.State != ForgeOpen && f.State != ForgeArmed
}

// takeForgePRs is the forge's one listing of the person's latest pull requests a
// take-over reads; a test stands it in.
var takeForgePRs = listParked

// laneForge is what the listing says of lane's pull request; nil for a lane that
// names none. One the listing does not show, or shows on a branch other than the
// lane's (or, for an adopted landing, the branch it was adopted from), is unread,
// never taken for the lane's.
func laneForge(lane Lane, listed map[int]listedPR, unread string) *LaneForge {
	if lane.PR <= 0 {
		return nil
	}
	n := "pull request #" + strconv.Itoa(lane.PR)
	if unread != "" {
		return &LaneForge{State: ForgeUnread, Note: n + " could not be read from the forge (" + termsafe.Sanitize(unread) + ")"}
	}
	pr, ok := listed[lane.PR]
	if !ok || pr.State == "" || pr.HeadRefName != lane.prBranch() {
		return &LaneForge{State: ForgeUnread, Note: fmt.Sprintf("%s is not among the forge's listing of your latest %d pull requests on the lane's branch", n, parkedListLimit)}
	}
	status := termsafe.Sanitize(strings.ToLower(pr.MergeStateStatus))
	switch {
	case pr.State == "MERGED":
		return &LaneForge{State: ForgeMerged, Note: n + " merged on the forge; the next step proves the lane's head reached the default branch, and a squash or rebase that rewrote it leaves a person to confirm it"}
	case pr.State == "CLOSED":
		return &LaneForge{State: ForgeClosed, Note: n + " was closed without merging: reopen it, or hand the lane back so the step is built again"}
	case pr.Mergeable == MergeableConflicting:
		return &LaneForge{State: ForgeConflicting, Note: n + " conflicts with the default branch as the forge computes it (merge state " + status +
			"), so it drifts until the default branch is merged into its branch or it is closed: the next step at the landing merges the default branch in for a run on an issue, where it can, and otherwise stops and names how"}
	case pr.armed():
		return &LaneForge{State: ForgeArmed, Note: n + " is open and armed, waiting on its merge (merge state " + status + ")"}
	default:
		return &LaneForge{State: ForgeOpen, Note: n + " is open, waiting on a person's merge (merge state " + status + ")"}
	}
}

// readForge fills each listed lane's pull request from the forge, listing it
// once and only when a lane names one, and names in left each that wants a look.
func readForge(repoRoot string, st State, run *ListedRun, left *[]string) {
	byID := map[string]Lane{}
	for _, lane := range st.Lanes {
		if lane.PR > 0 {
			byID[termsafe.Sanitize(lane.ID)] = lane
		}
	}
	if len(byID) == 0 {
		return
	}
	listed, unread := takeForgePRs(repoRoot)
	lanes := make([]Lane, 0, len(byID))
	for _, lane := range byID {
		lanes = append(lanes, lane)
	}
	listed = withAdoptedLanes(repoRoot, lanes, listed, unread)
	for i := range run.Lanes {
		lane, ok := byID[run.Lanes[i].ID]
		if !ok {
			continue
		}
		f := laneForge(lane, listed, unread)
		run.Lanes[i].Forge = f
		if f.named() {
			*left = append(*left, run.Lanes[i].ID+"'s "+f.Note)
		}
	}
}

// ListedDriver is a run's recorded driver, with whether its process still runs.
type ListedDriver struct {
	Session string `json:"session,omitempty"`
	PID     int    `json:"pid"`
	// State is alive, gone, or unknown when the process table could not be read.
	State string    `json:"state"`
	At    time.Time `json:"at"`
}

// ListedRun is one run with anything left.
type ListedRun struct {
	Checkout string        `json:"checkout"`
	RunID    string        `json:"run_id"`
	Key      string        `json:"key"`
	Driver   *ListedDriver `json:"driver,omitempty"`
	// Profile names the profile a drive runs it on, "" for a run no drive has driven.
	Profile string `json:"profile,omitempty"`
	// Reserved says the run holds its record's reservation as its state has it.
	Reserved bool `json:"reserved"`
	// ReleaseFailed says the run let its reservation go and the release did not reach
	// origin, so the tip stands until a renewal takes it up or its lease lapses.
	ReleaseFailed bool `json:"release_failed,omitempty"`
	// Stop is what a stop did to the run, and left.
	Stop  *RunStop     `json:"stop,omitempty"`
	Lanes []ListedLane `json:"lanes"`
	// Next is the one move this run wants of whoever reads the listing.
	Next string `json:"next"`
}

// ListedDrain is a checkout's drain in progress.
type ListedDrain struct {
	Checkout string `json:"checkout"`
	// Judging is the issue a judgement is awaited over, "" for none.
	Judging string `json:"judging,omitempty"`
	Next    string `json:"next"`
}

// Listing is `abcd implement resume`: every run this account can read on the
// machine with anything left. The record is the whole of it, so a session that
// lost its context needs nothing else.
type Listing struct {
	Runs   []ListedRun   `json:"runs"`
	Drains []ListedDrain `json:"drains,omitempty"`
	// Stop is the stop in force; Refused names each file the read refused.
	Stop    *runstop.Stop `json:"stop,omitempty"`
	Refused []string      `json:"refused,omitempty"`
	// Unreadable names what could not be read, and why: a checkout that could not be
	// opened or whose runs could not be listed, a run whose state or control record
	// could not be read, and a checkout's drain state. A run named here is not among
	// Runs, and a checkout named here may hold runs or a drain that are not listed.
	Unreadable []string `json:"unreadable,omitempty"`
	// Notices names each stop another account left, which is not honoured here.
	Notices []string `json:"notices,omitempty"`
}

// ListRuns reads every run this account can on the machine: this repository's
// worktrees and each checkout a driver noted. It changes nothing and uses no
// network. One naming run keeps to that run.
//
// Among the checkouts it is given (machineCheckouts) it names what it could not read
// (Listing.Unreadable): a checkout that cannot be opened, a run or a drain whose
// record does not read. A listing that left one of those out would say the checkout
// holds nothing unfinished where it only read nothing, and a run asked for by name
// that is in none of what was read is not said to be nowhere while one of them went
// unread. A checkout that never reaches it is not named, and a run in one is said to
// be nowhere: a path that is not a directory of its own (gone, out of reach, or a
// link), every worktree where git's listing of them fails, and every noted checkout
// where the account's list does not read.
func ListRuns(repoRoot, only string, o Options) (Listing, error) {
	home := o.stopHomeOf()
	r := o.stopRead(nil)
	out := Listing{Runs: []ListedRun{}, Stop: r.Stop}
	for _, line := range r.Refused {
		out.Refused = append(out.Refused, termsafe.Sanitize(line))
	}
	notice := func(lines []string) {
		for _, line := range lines {
			if line = termsafe.Sanitize(line); !slices.Contains(out.Notices, line) {
				out.Notices = append(out.Notices, line)
			}
		}
	}
	notice(r.Foreign)
	var seen *sessionname.Table
	if tab, err := readProcs(); err == nil {
		seen = &tab
	}
	now := o.now()
	found := false
	procs := ledgerOf(o, runner.LedgerQuery{All: true})
	// unlisted counts the checkouts whose runs were not listed at all, any of which
	// may hold the run asked for by name.
	unlisted := 0
	for _, checkout := range machineCheckouts(repoRoot, home) {
		root, err := os.OpenRoot(checkout)
		if err != nil {
			out.Unreadable = append(out.Unreadable, fmt.Sprintf("%s: the checkout could not be opened, so the runs and any drain in it are not listed: %s",
				termsafe.Sanitize(fsutil.RedactHome(checkout)), termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
			unlisted++
			continue
		}
		ids, err := runIDs(root)
		if err != nil {
			out.Unreadable = append(out.Unreadable, fmt.Sprintf("%s: %s", fsutil.RedactHome(checkout), termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
			unlisted++
			root.Close()
			continue
		}
		for _, id := range ids {
			if only != "" && id != only {
				continue
			}
			found = found || id == only
			st, err := readListedState(root, id)
			if err != nil {
				out.Unreadable = append(out.Unreadable, fmt.Sprintf("%s in %s: %s", id, fsutil.RedactHome(checkout), termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
				continue
			}
			if st.Complete() {
				continue
			}
			// The control record holds the run's driver, the stop that marks it, its
			// agents' launches and the folder its stop is read from. A run whose
			// record was not read is named as unread and given no account: one made
			// without the record reads as a run nobody drives, to take over.
			c, err := readControl(root, id)
			if err != nil {
				out.Unreadable = append(out.Unreadable, fmt.Sprintf("%s (%s) in %s: its control record could not be read, so its driver, its stop and its lanes are not listed: %s",
					id, termsafe.Sanitize(st.Key), termsafe.Sanitize(fsutil.RedactHome(checkout)), termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
				continue
			}
			pinned := o.stopRead(c.Shared)
			notice(pinned.Foreign)
			if out.Stop == nil {
				out.Stop = pinned.Stop
			}
			out.Runs = append(out.Runs, listRun(checkout, o, root, st, c, seen, procs, r.Stop != nil || pinned.Stop != nil, now))
		}
		root.Close()
		if only == "" {
			switch d, live, err := readDrain(checkout); {
			case err != nil:
				out.Unreadable = append(out.Unreadable, fmt.Sprintf("%s: its drain's state could not be read, so a drain in progress there is not listed: %s",
					termsafe.Sanitize(fsutil.RedactHome(checkout)), termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
			case live:
				out.Drains = append(out.Drains, listDrain(checkout, d))
			}
		}
	}
	if only != "" && !found {
		if unlisted > 0 {
			return Listing{}, refuse(StageResume, "", "", "the run asked for ("+termsafe.DescribeRefused(only)+") is in none of the checkouts that were read on this machine, and may be in one that was not: "+strings.Join(out.Unreadable, "; "),
				"make each checkout named readable, then run `abcd implement resume` again")
		}
		return Listing{}, refuse(StageResume, "", "", "no run "+termsafe.DescribeRefused(only)+" on this machine",
			"name a run `abcd implement resume` lists")
	}
	return out, nil
}

func listDrain(checkout string, d DrainState) ListedDrain {
	l := ListedDrain{Checkout: termsafe.Sanitize(fsutil.RedactHome(checkout)), Next: "run `abcd drain` in that checkout, which picks up from its state"}
	if d.Judging != nil {
		l.Judging = termsafe.Sanitize(d.Judging.Issue)
		l.Next = "give the judgement over " + l.Judging + " with `abcd drain --judgement`, in that checkout"
		if d.Judging.FencedEnd {
			l.Next = "a fenced run ended the judgement over " + l.Judging + " with no answer taken: run `abcd drain` in that checkout, which asks the judge again"
		}
	}
	return l
}

// listRun is one run's whole account, from its state and the control record c the
// caller read for it: the account is never made from a record that was not read.
func listRun(checkout string, o Options, root *os.Root, st State, c control, tab *sessionname.Table, procs *agentProcs, stopHolds bool, now time.Time) ListedRun {
	out := ListedRun{Checkout: termsafe.Sanitize(fsutil.RedactHome(checkout)), RunID: termsafe.Sanitize(st.RunID), Key: termsafe.Sanitize(st.Key), Profile: termsafe.Sanitize(st.Profile), Reserved: st.ReservedAt != nil && !letGoByDrive(st), ReleaseFailed: letGoByDrive(st) && failedReleaseTip(st) != "", Lanes: []ListedLane{}}
	out.Stop = safeStop(c.Stop)
	held := o.stopRead(c.Shared).Held
	alive := false
	if d := c.Driver; d != nil {
		ld := &ListedDriver{Session: termsafe.Sanitize(d.Session), PID: d.PID, State: "unknown", At: d.At}
		if tab != nil {
			ld.State = "gone"
			if tab.Alive(d.host()) {
				ld.State, alive = "alive", true
			}
		}
		out.Driver = ld
	}
	view, _, _ := lastFetchedOrigin(checkout)
	for _, lane := range st.Lanes {
		if stopFinished(lane) {
			continue
		}
		out.Lanes = append(out.Lanes, listLane(checkout, root, st.RunID, lane, c, tab, procs, view, now))
	}
	marked := driveStopped(st.RunID)
	switch {
	case stopHolds && marked:
		out.Next = "a stop holds, and a drive stopped on it because its state changed: lifting the stop leaves the other standing, and nothing moves until both have gone. " + driveStopRemedy(out.RunID)
	case stopHolds:
		out.Next = "a stop holds: nothing moves until the person lifts it"
	case marked:
		out.Next = "a drive stopped on it because its state changed, so nothing goes on from what it now says. " + driveStopRemedy(out.RunID)
	case held != "":
		out.Next = termsafe.Sanitize(held) + ": nothing moves until the person puts it back"
	case alive && c.Stop != nil && c.Stop.HaltedAt != nil && c.Driver.At.After(*c.Stop.HaltedAt):
		out.Next = "a take-over from " + driverName(*c.Driver) + " holds it: if that take-over was refused, run `abcd implement resume --take " + out.RunID + "` again from that session, or end that session and take the run over from another, in " + out.Checkout
	case c.Stop != nil && c.Stop.HaltedAt != nil:
		out.Next = "a stop halted it, every lane has settled, and no agent is in its call: take it over with `abcd implement resume --take " + out.RunID + "`, in " + out.Checkout
	case alive && c.Driver.Session == "":
		out.Next = "its driver is alive and names no session: leave it, unless you start `abcd drain --drive` from that driver's own terminal with nothing else running there, which takes it"
	case alive:
		out.Next = "its driver is alive: leave it"
	default:
		out.Next = "take it over with `abcd implement resume --take " + out.RunID + "`, in " + out.Checkout
	}
	return out
}

// safeStop is a stop's account with what it was read with made safe to write out.
func safeStop(s *RunStop) *RunStop {
	if s == nil {
		return nil
	}
	out := *s
	out.SetBy, out.Released = termsafe.Sanitize(s.SetBy), termsafe.Sanitize(s.Released)
	out.PageFailed = termsafe.Sanitize(s.PageFailed)
	out.Left = slices.Clone(s.Left)
	for i, l := range out.Left {
		out.Left[i].Lane, out.Left[i].Stage = termsafe.Sanitize(l.Lane), Stage(termsafe.Sanitize(string(l.Stage)))
		out.Left[i].Note, out.Left[i].Aside = termsafe.Sanitize(l.Note), termsafe.Sanitize(l.Aside)
	}
	return &out
}

func listLane(checkout string, root *os.Root, runID string, lane Lane, c control, tab *sessionname.Table, procs *agentProcs, view originView, now time.Time) ListedLane {
	out := ListedLane{ID: termsafe.Sanitize(lane.ID), Stage: Stage(termsafe.Sanitize(string(lane.Stage))), Branch: termsafe.Sanitize(lane.Branch), PR: lane.PR, Agents: []ListedAgent{}}
	for _, a := range lane.Awaits {
		la := ListedAgent{Role: termsafe.Sanitize(a.Role), State: agentState(a, c, tab, now), Receipt: termsafe.Sanitize(a.Receipt), ReceiptArrived: receiptArrived(checkout, runID, lane.ID, root, a)}
		if s, e, ok := procs.judge(checkout, runID, lane.ID, a, c, tab); e != nil {
			la.Launch = termsafe.Sanitize(e.ID)
			if ok {
				la.State = s
			}
			if ledgerRunning(*e) && e.PIDStartUnix != 0 {
				la.Process = e.PID
			}
		}
		if r := a.Running; r != nil {
			la.Route = termsafe.Sanitize(r.Runner)
		}
		out.Agents = append(out.Agents, la)
	}
	if view.commit != "" && gitutil.IsFullSHA(lane.BaseSHA) {
		if n, err := gitutil.Run(checkout, "rev-list", "--count", lane.BaseSHA+".."+view.commit, "--"); err == nil {
			if moved, err := strconv.Atoi(strings.TrimSpace(n)); err == nil {
				out.BaseMoved = &moved
			}
		}
	}
	if lane.Worktree != "" {
		lw, err := derivedLaneWorktree(checkout, runID, lane, StageResume)
		switch {
		case err != nil:
			out.UnreadWhy = "the state names a worktree the loop did not derive, so it is not read"
		case !fsutil.IsRealDir(lw.Path):
			out.UnreadWhy = "the lane's worktree is gone"
		default:
			s, err := gitutil.Run(lw.Path, append([]string{"--no-optional-locks"}, gitutil.StatusArgs("--porcelain=v1", "-z", "--no-renames", "--untracked-files=all")...)...)
			if err != nil {
				out.UnreadWhy = "git could not read the lane's worktree"
				break
			}
			n := 0
			for _, rec := range strings.Split(s, "\x00") {
				if rec != "" {
					n++
				}
			}
			out.Uncommitted = &n
		}
	}
	if dir, err := laneRel(runID, lane.ID, stageRestart); err == nil {
		if f, err := root.Open(dir + "/" + AsideDirName); err == nil {
			names, _ := f.Readdirnames(-1)
			f.Close()
			slices.Sort(names)
			for _, n := range names {
				out.Asides = append(out.Asides, termsafe.Sanitize(path.Join(dir, AsideDirName, n)))
			}
		}
	}
	return out
}

// TakeResult is what a take-over did.
type TakeResult struct {
	RunID string `json:"run_id"`
	// Profile names the profile a drive ran the run on, "" for none.
	Profile string `json:"profile,omitempty"`
	// Collected are the receipts it handed back, by lane.
	Collected map[string]string `json:"collected,omitempty"`
	// Saved are the lanes with no agent whose uncommitted work it saved aside.
	Saved []RestartAside `json:"saved,omitempty"`
	// Restarted are the lanes whose lost agents it re-told, with the aside each
	// saved; each await named there wants a fresh agent.
	Restarted []RestartResult `json:"restarted,omitempty"`
	// Left says what it could not do, and why.
	Left []string `json:"left,omitempty"`
	// Reservation is what became of a reservation a stop released.
	Reservation string `json:"reservation,omitempty"`
	// Run is the run as it now stands.
	Run  *ListedRun `json:"run,omitempty"`
	Next string     `json:"next"`
}

// safeTake is a take-over's answer with what the run file named made safe to write
// out: a state's lane ids and roles are not validated when it is read.
func safeTake(res TakeResult) TakeResult {
	safe := func(line string) string { return termsafe.Sanitize(line) }
	res.RunID, res.Profile, res.Reservation, res.Next = safe(res.RunID), safe(res.Profile), safe(res.Reservation), safe(res.Next)
	if res.Collected != nil {
		collected := make(map[string]string, len(res.Collected))
		for lane, note := range res.Collected {
			collected[safe(lane)] = safe(note)
		}
		res.Collected = collected
	}
	res.Left = slices.Clone(res.Left)
	for i, l := range res.Left {
		res.Left[i] = safe(l)
	}
	aside := func(a RestartAside) RestartAside {
		a.RunID, a.Lane, a.Path, a.Why, a.Receipt = safe(a.RunID), safe(a.Lane), safe(a.Path), safe(a.Why), safe(a.Receipt)
		a.Files = slices.Clone(a.Files)
		for i, f := range a.Files {
			a.Files[i] = safe(f)
		}
		return a
	}
	res.Saved = slices.Clone(res.Saved)
	for i, a := range res.Saved {
		res.Saved[i] = aside(a)
	}
	res.Restarted = slices.Clone(res.Restarted)
	for i, r := range res.Restarted {
		r.Lane, r.Next, r.Aside = safe(r.Lane), safe(r.Next), aside(r.Aside)
		res.Restarted[i] = r
	}
	return res
}

// takeFailed is the refusal of a take-over that left work saved nowhere: its reason goes
// out as written, under --json too, and a state's lane ids are not validated when read.
func takeFailed(runID string, failed []string) error {
	return refuse(StageResume, "", "", termsafe.Sanitize(strings.Join(failed, "; ")),
		"settle what the reason names, then run `abcd implement resume --take "+termsafe.Sanitize(runID)+"` again; do not step the run")
}

// tookFirst says, on a refusal after the take-over began, what it did first.
func tookFirst(err error, res TakeResult) error {
	rf, ok := AsRefusal(err)
	if !ok {
		return err
	}
	said := "it claimed the driver"
	lanes := make([]string, 0, len(res.Collected))
	for lane := range res.Collected {
		lanes = append(lanes, lane)
	}
	slices.Sort(lanes)
	for _, lane := range lanes {
		said += "; " + lane + ": " + res.Collected[lane]
	}
	for _, a := range res.Saved {
		said += fmt.Sprintf("; %s: %d file(s) saved aside at %s", a.Lane, len(a.Files), a.Path)
	}
	for _, r := range res.Restarted {
		said += "; " + r.Lane + " was restarted"
	}
	out := *rf
	out.Wrote = termsafe.Sanitize(said)
	return &out
}

// finishedKey is the record the run's state names, "" when it cannot be read.
func finishedKey(repoRoot, runID string) string {
	st, err := ReadState(repoRoot, runID)
	if err != nil {
		return ""
	}
	return st.Key
}

// TakeRun takes a run over. It is refused, changing nothing, while a stop holds
// and while another driver's process is alive or cannot be judged, by the reading
// made here or by the claim's under the run's lock; and, having collected what had
// already arrived and changing nothing else, when a reservation a stop released
// cannot be taken again.
func TakeRun(repoRoot, runID string, o Options) (TakeResult, error) {
	res, err := takeRun(repoRoot, runID, o)
	return safeTake(res), err
}

// takeOnceTableReads is the way on from a take-over refused because no reading of the
// process table judged the run's driver. Where the table does not read at all the same
// take-over is refused every time, so the remedy names the table as what stood in the
// way and what a reading of it needs on each platform, ahead of the command.
func takeOnceTableReads(runID string) string {
	return "the process table could not be read, and a take-over needs one reading of it to judge the driver: " +
		"on Linux, check that /proc is mounted and that this account may read the stat and status of every process it lists; " +
		"on macOS, check that /bin/ps runs to its end, which a machine under heavy load may not let it. " +
		"Then run `abcd implement resume --take " + runID + "` again"
}

func takeRun(repoRoot, runID string, o Options) (TakeResult, error) {
	mine, err := runControl(repoRoot, runID)
	if err != nil {
		return TakeResult{}, err
	}
	if r := o.stopRead(mine.Shared); r.Stop != nil {
		return TakeResult{}, contend(StageStop, "", "", fmt.Sprintf("a stop set by %s at %s holds, so nothing is taken over",
			termsafe.Sanitize(r.Stop.SetBy), r.Stop.SetAt.UTC().Format(time.RFC3339)),
			"the person's own `abcd implement stop --lift` lifts it")
	} else if r.Held != "" {
		return TakeResult{}, heldRefusal(r.Held)
	} else if len(r.Refused) > 0 {
		// Only a read that saw clearly and found no stop lets a run be taken over.
		return TakeResult{}, heldRefusal(strings.Join(r.Refused, "; "))
	}
	// A take-over reserves and steps on what the run says, which a drive's stop says is
	// not known to be the driver's: a person settles that first.
	if err := driveStopRefusal(runID); err != nil {
		return TakeResult{}, err
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return TakeResult{}, err
	}
	defer root.Close()
	was, err := ReadState(repoRoot, runID)
	if err != nil {
		return TakeResult{}, err
	}
	// Everything below may run git, so a configuration changed during the run
	// refuses the take-over before it does anything.
	if err := configTripwire(repoRoot, runID); err != nil {
		return TakeResult{}, err
	}
	// The record as the gone driver left it: what is lost is judged by that, not
	// by the driver about to be claimed.
	prev, err := readControl(root, runID)
	if err != nil {
		return TakeResult{}, err
	}
	var seen *sessionname.Table
	tab, tabErr := readProcs()
	if tabErr == nil {
		seen = &tab
	}
	if seen == nil && prev.Driver != nil {
		// A take-over resets worktrees: a driver that cannot be judged is not
		// taken for gone.
		return TakeResult{}, contend(StageDriver, "", "", fmt.Sprintf("the process table cannot be read, so whether %s still drives %s cannot be told, and nothing was changed%s",
			driverName(*prev.Driver), runID, tableSaid(tabErr)), takeOnceTableReads(runID))
	}
	if err := claimDriver(repoRoot, runID, o, true); err != nil {
		// The claim judges the driver again under the run's lock, where one that claimed
		// since the reading above shows. A driver it could not judge is not taken over
		// either: nothing has been changed, and the way on is this take-over again.
		if r, ok := AsRefusal(err); ok && r.driverUnjudged {
			again := *r
			again.Remedy = takeOnceTableReads(runID)
			return TakeResult{}, &again
		}
		return TakeResult{}, err
	}
	res := TakeResult{RunID: runID, Profile: was.Profile}
	// Each runner's agent is judged by its own process, as its launch's ledger
	// entry names it, for the collecting and the restarting alike.
	procs := ledgerOf(o, runner.LedgerQuery{Run: runID})
	res.Collected = collectArrived(repoRoot, runID, DefaultStages(), seen, procs, o)

	// A stop's halt or a drive's letting go left the run holding nothing that a step would
	// take up, so the take-over reserves it again.
	if (prev.Stop != nil && prev.Stop.HaltedAt != nil && prev.Stop.Released != noReservationHeld) || letGoByDrive(was) {
		start := StartResult{RunID: runID}
		switch err := reserveTaken(repoRoot, &start, o, false); {
		case err == nil:
			res.Reservation = start.Reservation
		case claim.Finished(repoRoot, finishedKey(repoRoot, runID)):
			// An armed pull request merged after the stop let the claim go: there
			// is nothing to reserve, and the run ends as it would have.
			res.Reservation = "the record has finished on the default branch, so there is nothing to reserve"
		default:
			return res, tookFirst(err, res)
		}
	}
	if prev.Stop != nil {
		if err := clearStop(repoRoot, runID, "taken over after the stop lifted", o); err != nil {
			return res, tookFirst(err, res)
		}
	}

	now := o.now()
	var lost, failed []string
	err = saveRun(repoRoot, runID, o, func(root *os.Root, st *State) (bool, error) {
		changed := false
		// Saving a lane runs git in its worktree: the run tripwire is checked
		// first, as a restart checks it.
		tripped := configTripwireIn(repoRoot, root, runID)
		for i := range st.Lanes {
			lane := st.Lanes[i]
			if stopFinished(lane) {
				continue
			}
			if len(lane.Awaits) == 0 {
				if lane.Worktree == "" {
					continue
				}
				if laneWorktreeGone(repoRoot, runID, lane) {
					res.Left = append(res.Left, lane.ID+"'s worktree is gone, so it held nothing to save")
					continue
				}
				if tripped != nil {
					failed = append(failed, fmt.Sprintf("%s's uncommitted work was not read: %s", lane.ID, termsafe.Sanitize(fsutil.RedactHome(tripped.Error()))))
					continue
				}
				p := provedAside{reset: true, files: []string{}}
				if err := proveLaneWork(repoRoot, runID, lane, &p); err != nil {
					failed = append(failed, fmt.Sprintf("%s's uncommitted work could not be read: %s", lane.ID, termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
					continue
				}
				if len(p.patch) == 0 {
					continue
				}
				aside, err := saveAside(repoRoot, root, runID, lane.ID, Await{}, p, "taken over: "+WhyDied, now)
				if err != nil {
					failed = append(failed, fmt.Sprintf("%s's uncommitted work could not be saved aside: %s", lane.ID, termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
					continue
				}
				res.Saved = append(res.Saved, aside)
				st.Record = append(st.Record, Entry{At: now, Lane: lane.ID, Stage: StageResume,
					Note: fmt.Sprintf("%d uncommitted file(s) a gone agent left saved aside at %s", len(aside.Files), aside.Path)})
				changed = true
				continue
			}
			any := false
			lane.Awaits = slices.Clone(lane.Awaits)
			for k, a := range lane.Awaits {
				switch judgeAgent(procs, repoRoot, runID, lane.ID, a, prev, seen, now) {
				case AgentLost:
					any = true
					if a.Role != RoleImplementer && a.Kept == "" {
						a.Kept = whyDriverGone
						lane.Awaits[k] = a
						changed = true
					}
				case AgentUnknown:
					res.Left = append(res.Left, fmt.Sprintf("%s's %s may still be in its call, so it is not restarted: run `abcd implement step --restart %s` once it is known to be gone", lane.ID, a.Role, lane.ID))
				}
			}
			st.Lanes[i] = lane
			if any {
				lost = append(lost, lane.ID)
			}
		}
		if changed {
			st.UpdatedAt = now
		}
		return changed, nil
	})
	if err != nil {
		return res, tookFirst(err, res)
	}
	for _, laneID := range lost {
		r, err := restartLane(repoRoot, runID, laneID, "", o)
		if err != nil {
			failed = append(failed, fmt.Sprintf("%s was not restarted: %s", laneID, termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
			continue
		}
		res.Restarted = append(res.Restarted, r)
	}
	// Work saved nowhere is never stepped over: the take-over says so rather than
	// naming a step that would build on it.
	if len(failed) > 0 {
		return res, tookFirst(takeFailed(runID, failed), res)
	}
	res.Next = "run `abcd implement step --run " + runID + "`"
	if listed, err := ListRuns(repoRoot, runID, o); err == nil && len(listed.Runs) == 1 {
		res.Run = &listed.Runs[0]
		// A pull request a crash left open drifts while nobody looks
		// (iss-2610241414414823): the take-over, which reaches origin already, reads
		// what the forge says of each, where the bare listing uses no network.
		if now, err := ReadState(repoRoot, runID); err == nil {
			readForge(repoRoot, now, res.Run, &res.Left)
		}
	}
	return res, nil
}

// agentProcs is the launch ledger's word on the agents a step started through a
// runner (itd-2611031342011261; spc-2611050505250705 step 2): each await's
// entries, oldest first, keyed on run, lane and await. The ledger is read the
// first time an await asks, so a listing with no runner's agent reads nothing of
// it; a nil one, or a ledger that cannot be read, leaves every judgement to the
// run's own record.
type agentProcs struct {
	home string
	q    runner.LedgerQuery
	read bool
	by   map[[3]string][]runner.LedgerEntry
}

// launchLedgerHome is the home the runners write the launch ledger under, as
// LoadRunners' roots resolve it; TestMain empties it, so no test reads the
// machine's own.
var launchLedgerHome = func() string {
	r, _ := layered.HomeRoots()
	return r.Home
}

// ledgerOf is q's launches in the ledger this call reads: a test's fixture home,
// else the runners' own.
func ledgerOf(o Options, q runner.LedgerQuery) *agentProcs {
	home := o.stopHome
	if home == "" {
		home = launchLedgerHome()
	}
	if home == "" {
		return nil
	}
	return &agentProcs{home: home, q: q}
}

func (p *agentProcs) entries(runID, laneID, await string) []runner.LedgerEntry {
	if p == nil {
		return nil
	}
	if !p.read {
		p.read = true
		if l, err := runner.ReadLedger(p.home, p.q); err == nil {
			p.by = map[[3]string][]runner.LedgerEntry{}
			for _, e := range l.Entries {
				if e.Run == "" || e.Await == "" || e.Route == runner.RouteHost {
					continue
				}
				k := [3]string{e.Run, e.Lane, e.Await}
				p.by[k] = append(p.by[k], e)
			}
		}
	}
	return p.by[[3]string{runID, laneID, await}]
}

// entryFor is the ledger's entry for the launch a's runner claim stands on, and
// the launch the run recorded for that claim: the latest entry for the await
// that started no earlier than the claim did, in this checkout. An entry an
// earlier attempt left speaks for that attempt, never this one.
func (p *agentProcs) entryFor(checkout, runID, laneID string, a Await, c control) (runner.LedgerEntry, Launch, bool) {
	r := a.Running
	if p == nil || r == nil || a.Kept != "" || a.Paused != nil {
		return runner.LedgerEntry{}, Launch{}, false
	}
	i := slices.IndexFunc(c.Launches, func(l Launch) bool { return l.Lane == laneID && l.Session == r.Session })
	if i < 0 {
		return runner.LedgerEntry{}, Launch{}, false
	}
	l := c.Launches[i]
	es := p.entries(runID, laneID, a.Receipt)
	for k := len(es) - 1; k >= 0; k-- {
		e := es[k]
		if e.StartedAt.Before(l.At) {
			break
		}
		if e.Repo == "" || filepath.Clean(e.Repo) == filepath.Clean(checkout) {
			return e, l, true
		}
	}
	return runner.LedgerEntry{}, Launch{}, false
}

// ledgerRunning reports whether an entry was written running: a reader that
// finds its process gone lists it as lost, which no writer writes.
func ledgerRunning(e runner.LedgerEntry) bool {
	return e.Outcome == runner.OutcomeRunning || e.Outcome == runner.OutcomeLost
}

// judgeAgent is agentState with the ledger's word first. An entry that names the
// harness's own process says the agent is alive while that process runs; once it
// has gone, or the entry says the launch ended, the agent is lost, unless the
// step that started it still runs, which is then taking its answer in. An entry
// that names the launcher's own id, before the harness started or after it ended,
// and no entry at all, leave the judgement to the run's own record.
func judgeAgent(p *agentProcs, checkout, runID, laneID string, a Await, c control, tab *sessionname.Table, now time.Time) AgentState {
	if s, _, ok := p.judge(checkout, runID, laneID, a, c, tab); ok {
		return s
	}
	return agentState(a, c, tab, now)
}

// judge is the ledger's word on a, and the entry it rests on; ok is false where
// the ledger has none to give.
func (p *agentProcs) judge(checkout, runID, laneID string, a Await, c control, tab *sessionname.Table) (AgentState, *runner.LedgerEntry, bool) {
	if tab == nil {
		return "", nil, false
	}
	e, l, ok := p.entryFor(checkout, runID, laneID, a, c)
	if !ok {
		return "", nil, false
	}
	if ledgerRunning(e) {
		if e.PIDStartUnix == 0 {
			return "", &e, false
		}
		if tab.Alive(sessionname.Host{PID: e.PID, StartUnix: e.PIDStartUnix}) {
			return AgentAlive, &e, true
		}
	}
	if l.PID > 0 && tab.Alive(l.host()) {
		return AgentAlive, &e, true
	}
	return AgentLost, &e, true
}

// closeMergedTimeout bounds the closing's own git (closeMergedLanes): the fetch
// of the default branch, the ref reads and ancestry checks it makes, the
// worktree listing, the derivation of each lane's worktree and the read of each
// worktree for unsaved files. A closing already out of time when it takes the
// run's lock is refused with nothing removed; one that runs out later keeps the
// lanes it has closed, and the next build closes the rest. Once a worktree's
// removal has begun nothing of that lane is cut off: the removal is not bound
// (removeLaneWorktreeAt), and the branch's deletion after it runs under
// context.WithoutCancel (retireLanded). It is a variable only so a test can
// shorten it.
var closeMergedTimeout = 5 * time.Minute

// closingContext is the closing's deadline, closeMergedTimeout from now; a test
// replaces it to end the closing where it chooses.
var closingContext = func() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), closeMergedTimeout)
}

// afterMergedSeen runs between the fetch that shows a lane merged and the lock
// its closing takes; a test acts there.
var afterMergedSeen = func(context.Context) {}

// fetchPinned fetches the default branch def from origin as the land step
// fetches it (landing.FetchDefault), bound to ctx, and resolves its
// remote-tracking ref to a commit straight after: the proof of every merge the
// closing reads is that commit, never the ref read again later, which another
// fetch may have moved meanwhile.
func fetchPinned(ctx context.Context, repoRoot, def string) (string, error) {
	fetch := func(dir string, args ...string) (string, error) { return gitutil.NetContext(ctx, dir, args...) }
	tracking, err := landing.FetchDefault(fetch, repoRoot, def)
	if err != nil {
		return "", err
	}
	pinned, err := gitutil.RunCappedContext(ctx, repoRoot, 4096, "rev-parse", "--verify", "--quiet", tracking+"^{commit}", "--")
	if pinned = strings.TrimSpace(pinned); err != nil || !gitutil.IsFullSHA(pinned) {
		return "", fmt.Errorf("resolving %s after the fetch: %v", tracking, err)
	}
	return pinned, nil
}

// onCommit reports whether sha is commit or an ancestor of it as the commits
// store their parents, bound to ctx; a check git cannot make is an error, never
// a no.
func onCommit(ctx context.Context, repoRoot, sha, commit string) (bool, error) {
	_, notOn, err := gitutil.RunCappedExitOneAsStoredContext(ctx, repoRoot, 4096, "merge-base", "--is-ancestor", sha, commit)
	return err == nil && !notOn, err
}

// mergedClose is what closeMergedLanes did: the lanes it closed, the run's
// state as the closing wrote it, what came of the reservation when the closing
// finished the run, and its lines for stderr.
type mergedClose struct {
	closed   []Lane
	state    State
	released string
	notes    []string
}

// closeOnResume closes, before a build resumes the live run res names, each of
// its lanes whose pull request has merged (closeMergedLanes), so the build goes
// on in a new lane, on a new branch cut from origin's default branch, and never
// on the merged lane's worktree, branch and range (iss-2611101317510356). It
// runs once the resume's own checks have passed (startChecked), so a resume
// they refuse removes nothing, with one exception: a resume whose reservation
// is refused because the record is finished on origin's default branch
// (claim.ErrFinished) still closes its merged lanes when that finishes the run.
// Any other refusal of the reservation (another holder, origin unreachable, a
// lock error, an unreadable record) stands and removes nothing. A run the
// closing leaves with a step to build is resumed at its next lane; one it
// leaves with none is finished, and the result says so (Finished), naming the
// lanes closed: the invocation starts nothing more. A drain's start and a
// trial's close nothing here: the drain finishes its merged lanes on its own
// move (finishMerged), and a trial lands nothing.
//
// finishing is set when the resume's reservation was refused for that reason
// alone, so nothing was reserved: the closing then closes lanes only where
// closing every merged one finishes the run, and otherwise closes nothing, so
// the resume is refused as before with nothing removed.
func closeOnResume(repoRoot string, res StartResult, o Options, finishing bool) (StartResult, error) {
	if o.drain || o.Trial {
		return res, nil
	}
	mc, err := closeMergedLanes(repoRoot, res.RunID, o, finishing)
	res.Diagnostics = append(res.Diagnostics, mc.notes...)
	if len(mc.closed) > 0 {
		// Each lane closed is a landing that saw its pull request merged, so
		// the closing sweeps on its own once, after its state is written and
		// the run's lock let go (autosweep.go), a refusal met after a lane
		// closed included; the sweep's line is a diagnostic of the start's.
		if line := autoSweep(o.sweepCtx, o.sweepStop, repoRoot); line != "" {
			res.Diagnostics = append(res.Diagnostics, line)
		}
	}
	if err != nil || len(mc.closed) == 0 {
		return res, err
	}
	out := startResult(mc.state, nil, true)
	out.Diagnostics = res.Diagnostics
	out.Reservation, out.ReservationWarnings = res.Reservation, res.ReservationWarnings
	out.ForkUnchecked, out.ForkAllowed = res.ForkUnchecked, res.ForkAllowed
	ids := make([]string, 0, len(mc.closed))
	for _, l := range mc.closed {
		out.Closed = append(out.Closed, ClosedLane{Lane: l.ID, PR: l.PR, Merged: l.Landing.Merged})
		ids = append(ids, fmt.Sprintf("%s (pull request #%d)", l.ID, l.PR))
	}
	if !mc.state.Complete() {
		return out, nil
	}
	out.Finished = true
	out.Lane = mc.closed[len(mc.closed)-1]
	out.HandBack = nil
	if mc.released != "" {
		out.Reservation = mc.released
	}
	out.Next = fmt.Sprintf("the build closed %s, whose pull request merged, and %s is finished: no step is left to build, and nothing more was started",
		strings.Join(ids, ", "), res.RunID)
	return out, nil
}

// ClosedLane is a lane a build closed because its pull request had merged.
type ClosedLane struct {
	Lane string `json:"lane"`
	PR   int    `json:"pr"`
	// Merged is the default branch's commit the landing records.
	Merged string `json:"merged"`
}

// closeMergedLanes closes each lane of run whose pull request has merged. A lane
// is a candidate when it is parked at its land stage with no agent awaited and
// no hold, its pull request opened and its head pushed. The default branch is
// fetched from origin, as the land step fetches it, and resolved to a commit
// straight after the fetch (fetchPinned); what each lane pushed must be on that
// commit: a remote-tracking ref as it stands here may be out of date, so it is
// never the proof. A fetch that fails or does not finish within
// closeMergedTimeout is a merge not seen: nothing is closed, and a line in notes
// says why. The status board must also read the lane as landed
// (statusblock.LandedContext: its branch gone, or its branch's tip on the
// default branch as just fetched), so a branch holding a commit past the
// default branch is not closed and its lane resumes as it did. A squash or
// rebase merge leaves the pushed head off the default branch, so such a lane is
// not closed here (iss-2610150827113191).
//
// Under the run's lock, immediately before anything is removed, the run is
// left exactly as it stands where another driver or a stop has the say
// (leftAlone), a closing already out of time is refused with nothing removed,
// and what each lane pushed is checked on the pinned commit again. Every
// candidate's worktree is then read for files it would lose (laneWorkSaved): one
// that holds any is refused by name and nothing is closed. Closing is the land
// stage's own cleanup (retireLanded), against the pinned commit: the branch's
// tip must be on it, the worktree is removed and the branch deleted, the
// landing records the pinned commit as merged, the lane is done and the run's
// next lane opens. A refusal met after an earlier lane closed, out of time
// included, keeps what that lane's closing wrote. A run the closing finishes has
// its reservation released after its state is written, as a landing tidies it
// (tidyReservation).
func closeMergedLanes(repoRoot, runID string, o Options, finishing bool) (mergedClose, error) {
	var mc mergedClose
	st, err := ReadState(repoRoot, runID)
	if err != nil {
		mc.notes = append(mc.notes, "build: the run's lanes were not checked for a merged pull request: its state cannot be read")
		return mc, nil
	}
	parked := parkedLanes(st)
	if len(parked) == 0 {
		return mc, nil
	}
	who := parkedNames(st, parked)
	if why := leftAloneAt(repoRoot, runID, o); why != "" {
		mc.notes = append(mc.notes, "build: "+who+" left as it stands, not checked for a merge: "+why)
		return mc, nil
	}
	ctx, cancel := closingContext()
	defer cancel()
	tracking := gitutil.DefaultRefContext(ctx, repoRoot)
	def, ok := strings.CutPrefix(tracking, "refs/remotes/"+Remote+"/")
	if ctx.Err() != nil {
		mc.notes = append(mc.notes, fmt.Sprintf("build: %s not checked for a merge: reading the default branch did not finish within %s, so no merge was seen and nothing was closed",
			who, closeMergedTimeout))
		return mc, nil
	}
	if !ok || def == "" || def == "HEAD" {
		mc.notes = append(mc.notes, "build: "+who+" not checked for a merge: the checkout names no default branch on "+Remote)
		return mc, nil
	}
	pinned, err := fetchPinned(ctx, repoRoot, def)
	if err != nil {
		why := termsafe.Sanitize(gitutil.ScrubURLCredentials(fsutil.RedactHome(err.Error())))
		if ctx.Err() != nil {
			why = fmt.Sprintf("it did not finish within %s", closeMergedTimeout)
		}
		mc.notes = append(mc.notes, fmt.Sprintf("build: %s not checked for a merge: fetching %s from %s failed (%s), so no merge was seen and nothing was closed",
			who, def, Remote, why))
		return mc, nil
	}
	seen := map[string]string{}
	for _, i := range parked {
		l := st.Lanes[i]
		on, err := onCommit(ctx, repoRoot, l.Landing.Pushed, pinned)
		if err != nil {
			why := termsafe.Sanitize(fsutil.RedactHome(err.Error()))
			if ctx.Err() != nil {
				why = fmt.Sprintf("it did not finish within %s", closeMergedTimeout)
			}
			mc.notes = append(mc.notes, fmt.Sprintf("build: %s not checked for a merge: git could not tell whether %s is on %s (%s), so no merge was seen and nothing was closed",
				who, shortSHA(l.Landing.Pushed), shortSHA(pinned), why))
			return mc, nil
		}
		if on && statusblock.LandedContext(ctx, repoRoot, l.Branch, true) {
			seen[l.ID] = l.Landing.Pushed
		}
	}
	if len(seen) == 0 {
		return mc, nil
	}
	afterMergedSeen(ctx)
	now := o.now()
	key := ""
	var refused error
	err = saveRun(repoRoot, runID, o, func(root *os.Root, st *State) (bool, error) {
		key = st.Key
		again := "run `abcd build " + termsafe.Sanitize(st.Key) + "` again"
		var merged []int
		for _, i := range parkedLanes(*st) {
			if p, ok := seen[st.Lanes[i].ID]; ok && st.Lanes[i].Landing.Pushed == p {
				merged = append(merged, i)
			}
		}
		if len(merged) == 0 || (finishing && !finishes(*st, merged)) {
			return false, nil
		}
		if why := leftAlone(root, runID, o); why != "" {
			mc.notes = append(mc.notes, "build: "+parkedNames(*st, merged)+" left as it stands: "+why)
			return false, nil
		}
		// A closing out of time before anything is removed refuses with the run
		// as it was.
		late := func() error {
			return refuse(StageResume, "", st.Lanes[merged[0]].ID,
				fmt.Sprintf("closing %s, whose pull request merged, did not finish within %s; nothing was removed and the run is as it was",
					parkedNames(*st, merged), closeMergedTimeout),
				again)
		}
		if ctx.Err() != nil {
			return false, late()
		}
		// The proof is the commit the fetch pinned, read again here: what each
		// lane pushed must be on it.
		for _, i := range merged {
			if on, err := onCommit(ctx, repoRoot, st.Lanes[i].Landing.Pushed, pinned); err != nil || !on {
				if ctx.Err() != nil {
					return false, late()
				}
				return false, refuse(StageResume, "", st.Lanes[i].ID,
					fmt.Sprintf("pull request #%d merged, and git could not show %s on %s again under the run's lock; the lane is not closed and nothing was removed",
						st.Lanes[i].PR, shortSHA(st.Lanes[i].Landing.Pushed), shortSHA(pinned)),
					again)
			}
		}
		for _, i := range merged {
			if err := laneWorkSaved(ctx, repoRoot, *st, st.Lanes[i]); err != nil {
				if ctx.Err() != nil {
					return false, late()
				}
				return false, err
			}
		}
		for _, i := range merged {
			lane := st.Lanes[i]
			cx := Context{RepoRoot: repoRoot, RunDir: runRel(st.RunID), State: *st, Now: now}
			retired, err := retireLanded(ctx, cx, lane, pinned, StageResume, again)
			if err != nil {
				if ctxErr := ctx.Err(); ctxErr != nil && errors.Is(err, ctxErr) {
					// Cut off before anything of this lane was removed; a lane
					// closed before it stays closed.
					err = refuse(StageResume, "", lane.ID,
						fmt.Sprintf("closing %s (pull request #%d), whose pull request merged, did not finish within %s; nothing of it was removed, and a lane closed before it stays closed",
							lane.ID, lane.PR, closeMergedTimeout),
						again)
				}
				refused = err
				break
			}
			at := pinned
			ld := *lane.Landing
			ld.Merged = at
			lane.Landing = &ld
			lane.Stage = StageDone
			st.Lanes[i] = lane
			note := fmt.Sprintf("pull request #%d merged: %s is on %s/%s as fetched, at %s; the build closed the lane, removing its worktree and branch %s (%s), so nothing of it is built again",
				lane.PR, shortSHA(ld.Pushed), Remote, def, shortSHA(at), lane.Branch, retired.note())
			if retired.Kept != "" {
				note = fmt.Sprintf("pull request #%d merged: %s is on %s/%s as fetched, at %s; the build closed the lane, so nothing of it is built again, and %s",
					lane.PR, shortSHA(ld.Pushed), Remote, def, shortSHA(at), retired.note())
			}
			st.Record = append(st.Record, Entry{At: now, Lane: lane.ID, Stage: StageResume, Note: note})
			openNext(st, now)
			mc.closed = append(mc.closed, lane)
		}
		if len(mc.closed) == 0 {
			return false, nil
		}
		st.UpdatedAt = now
		mc.state = *st
		return true, nil
	})
	if err != nil {
		mc.closed = nil
		return mc, err
	}
	if len(mc.closed) > 0 && mc.state.Complete() {
		// The state is written first: a reservation released over a run whose
		// state still showed the lane at land would let another take a record
		// this checkout still reads as in progress.
		last := mc.closed[len(mc.closed)-1]
		cx := Context{RepoRoot: repoRoot, RunDir: runRel(runID), State: mc.state, Now: now}
		if clause := tidyReservation(cx, last); clause != "" {
			mc.released = clause
			if err := saveRun(repoRoot, runID, o, func(_ *os.Root, st *State) (bool, error) {
				st.Record = append(st.Record, Entry{At: now, Stage: StageReservationReleased, Note: clause})
				mc.state = *st
				return true, nil
			}); err != nil {
				mc.notes = append(mc.notes, "build: "+termsafe.Sanitize(key)+"'s run did not record its reservation's release: "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
			}
		}
	}
	return mc, refused
}

// parkedLanes are the indices of st's lanes closeMergedLanes may close: parked at
// the land stage with no agent awaited and no hold, a pull request opened, a
// head pushed and no merge recorded, on a branch the loop names.
func parkedLanes(st State) []int {
	var out []int
	for i, l := range st.Lanes {
		if l.Stage != StageLand || len(l.Awaits) > 0 || l.Hold != nil || l.PR <= 0 || l.Landing == nil ||
			l.Landing.Merged != "" || !gitutil.IsFullSHA(l.Landing.Pushed) || !strings.HasPrefix(l.Branch, BranchPrefix) {
			continue
		}
		out = append(out, i)
	}
	return out
}

// finishes reports whether closing lanes idx of st leaves the run complete: no
// step pending, and every other lane done.
func finishes(st State, idx []int) bool {
	if len(st.Pending) > 0 {
		return false
	}
	for i, l := range st.Lanes {
		if l.Stage != StageDone && !slices.Contains(idx, i) {
			return false
		}
	}
	return true
}

// parkedNames names lanes idx of st with their pull requests, for a line.
func parkedNames(st State, idx []int) string {
	names := make([]string, 0, len(idx))
	for _, i := range idx {
		names = append(names, fmt.Sprintf("%s (pull request #%d)", st.Lanes[i].ID, st.Lanes[i].PR))
	}
	return strings.Join(names, ", ")
}

// leftAloneAt is leftAlone read outside the run's lock, so a run another
// driver or a stop has the say over is not fetched for.
func leftAloneAt(repoRoot, runID string, o Options) string {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return "the checkout cannot be opened"
	}
	defer root.Close()
	return leftAlone(root, runID, o)
}

// leftAlone says why a run is left exactly as it stands, its merged lanes not
// closed, or "" when the build may close them: a drive stopped on it
// (driveStopped); its state file states another version than this binary's and
// this session is not its driver, so it is its own driver's to settle
// (mayWholeSave); its control record holds a stop;
// or the stop read for the folder the run started under (stopRead of
// control.Shared) finds a stop, or cannot be trusted (Held), as ClaimDriver and
// stopEndsRenewal read it. A record that cannot be read is left alone too.
func leftAlone(root *os.Root, runID string, o Options) string {
	if driveStopped(runID) {
		return "a drive stopped on the run"
	}
	_, stated, err := readListedStated(root, runID)
	if err != nil {
		return "its state cannot be read"
	}
	if _, err := mayWholeSave(root, runID, stated, o); err != nil {
		if r, ok := AsRefusal(err); ok {
			return r.Reason
		}
		return err.Error()
	}
	c, err := readControl(root, runID)
	if err != nil {
		return "its control record cannot be read"
	}
	if c.Stop != nil {
		return "its control record holds a stop"
	}
	r := o.stopRead(c.Shared)
	if r.Stop != nil {
		return "a stop holds"
	}
	if r.Held != "" {
		return termsafe.Sanitize(r.Held)
	}
	return ""
}

// maxNamedUnsaved bounds the files a refusal names.
const maxNamedUnsaved = 5

// localTierRel is a lane worktree's own local tier, which the land step has
// always removed with the worktree.
const localTierRel = ".abcd/.work.local/"

// abcdArtefacts are the files and directories abcd itself writes in a
// checkout, by their exact paths from its root, that this repository's
// .gitignore names as runtime artefacts: the issue ledger's allocator lock,
// which a landing that resolves an issue leaves in the lane's worktree
// (capture's lockFilename), and the plugin bootstrap's provisioned binary, its
// provenance record, its mkdir lock, its attempt marker and its slow-line
// marker
// (hooks/bootstrap.sh, written where a checkout is itself the plugin root).
// A directory's entry ends in a slash.
var abcdArtefacts = []string{
	recordid.IssuesRelDir + "/.iss-alloc.lock",
	"abcd",
	".binary-meta",
	".bootstrap.lock/",
	".bootstrap.attempt",
	".bootstrap.slow",
}

// bootstrapTmpPrefix is the bootstrap's temporary directory, one per process
// (.bootstrap.tmp.<pid>), the one pattern the .gitignore names for abcd's
// artefacts.
const bootstrapTmpPrefix = ".bootstrap.tmp."

// abcdArtefact reports whether p, a path from a lane worktree's root as git
// lists it, is the worktree's own local tier or one of abcd's own artefacts
// there (abcdArtefacts, bootstrapTmpPrefix): what goes with the worktree as it
// always has with the land step's removal. Nothing else is matched, by name or
// by pattern.
func abcdArtefact(p string) bool {
	if strings.HasPrefix(p, localTierRel) {
		return true
	}
	for _, a := range abcdArtefacts {
		if p == a || (strings.HasSuffix(a, "/") && (p == strings.TrimSuffix(a, "/") || strings.HasPrefix(p, a))) {
			return true
		}
	}
	first, _, _ := strings.Cut(p, "/")
	pid, ok := strings.CutPrefix(first, bootstrapTmpPrefix)
	return ok && pid != "" && strings.Trim(pid, "0123456789") == ""
}

// laneWorkSaved refuses, naming the lane and its worktree, a merged lane whose
// worktree holds a file its removal would lose: an uncommitted change or an
// untracked file, or an ignored file that is neither in the worktree's own
// local tier (.abcd/.work.local/) nor one of abcd's own artefacts
// (abcdArtefact), both of which go with the worktree as they always have with
// the land step's. It
// counts each and names the first few. A lane whose worktree is gone holds
// none. The worktree is read as the person's own git reads it
// (gitutil.WorkingTreeCommandContext), as its removal judges it, bound to ctx.
func laneWorkSaved(ctx context.Context, repoRoot string, st State, lane Lane) error {
	again := "run `abcd build " + termsafe.Sanitize(st.Key) + "` again"
	lw, err := derivedLaneWorktreeContext(ctx, repoRoot, st.RunID, lane, StageResume)
	if err != nil {
		return err
	}
	if !fsutil.IsRealDir(lw.Path) {
		return nil
	}
	at := termsafe.Sanitize(fsutil.RedactHome(lw.Path))
	read := func(args ...string) ([]string, error) {
		out, err := gitutil.RunTreeCommand(gitutil.WorkingTreeCommandContext(ctx, lw.Path, args...), args)
		if err != nil {
			return nil, refuse(StageResume, "", lane.ID,
				fmt.Sprintf("pull request #%d merged, and git could not read the lane's worktree %s, so whether it holds files its removal would lose cannot be told: %s; the lane is not closed and nothing was removed",
					lane.PR, at, termsafe.Sanitize(fsutil.RedactHome(err.Error()))),
				"settle what git reports, then "+again)
		}
		var recs []string
		for _, rec := range strings.Split(out, "\x00") {
			if rec != "" {
				recs = append(recs, rec)
			}
		}
		return recs, nil
	}
	// An untracked file counts whoever wrote it: git refuses to remove a
	// worktree holding one, as the land step's removal always has.
	changed, err := read(append([]string{"--no-optional-locks"}, gitutil.StatusArgs("--porcelain=v1", "-z", "--no-renames", "--untracked-files=all")...)...)
	if err != nil {
		return err
	}
	// An ignored directory is listed once, by its name with a trailing slash.
	listed, err := read("ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory")
	if err != nil {
		return err
	}
	var ignored []string
	for _, p := range listed {
		if !abcdArtefact(p) {
			ignored = append(ignored, p)
		}
	}
	if len(changed) == 0 && len(ignored) == 0 {
		return nil
	}
	var names []string
	for _, rec := range changed {
		// A status record is two status letters and a space before the path.
		if len(rec) > 3 {
			names = append(names, rec[3:])
		}
	}
	names = append(names, ignored...)
	if len(names) > maxNamedUnsaved {
		names = append(names[:maxNamedUnsaved:maxNamedUnsaved], "…")
	}
	for i, n := range names {
		names[i] = termsafe.Sanitize(n)
	}
	return refuse(StageResume, "", lane.ID,
		fmt.Sprintf("pull request #%d merged, and the lane's worktree %s holds %d uncommitted or untracked file(s) and %d ignored file(s) outside its local tier and abcd's own artefacts, which removing it would lose (%s), so the lane is not closed and nothing was removed",
			lane.PR, at, len(changed), len(ignored), strings.Join(names, ", ")),
		"commit those changes to another branch or move those files aside, then "+again)
}
