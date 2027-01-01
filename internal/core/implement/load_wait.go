package implement

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/cienv"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The waiter (`abcd implement load --wait`, iss-2610111826193257) is the one
// wait-for-capacity primitive concurrent sessions use instead of writing their
// own, and `make preflight` runs its whole run through its command form, so a
// queued preflight does no work until its turn and the turn holds until the
// run ends (itd-2610262127138979). The slot count is read at every look
// (preflightSlots), so a change to it reaches the waiters already queued. It
// blocks until the one-minute load average is strictly below the machine's wait limit
// (wait-load in ~/.abcd.noindex/load-limits, twice the online core count by
// default), no other `go test -race` run is live, no other `make preflight` is
// running and no waiter is queued ahead of it or running its command, every one
// judged from the process table and each candidate's argv, under any account,
// with the waiter's own process and ancestors excluded (machineload.RaceRuns,
// machineload.QueueAhead). It never signals anything.
//
// That is the first gate with one slot, the default. How many preflights the
// first gate admits at once, each as one whole run, is the person's own
// setting (preflightSlots, load_slots.go); above one, the first gate opens
// while fewer than that many other units of work are running past it
// (machineload.Ahead.Shut), a waiter queued ahead still shuts it, a live race
// run does not shut it by itself, and a preflight queued at its race gate,
// running nothing, takes no slot until its race run starts
// (machineload.Ahead.TakingSlots, iss-2610282016250805). The race gate
// (WaitRequest.Race, `--race-gate`), which `make preflight` runs before its
// race stage, opens at once with one slot, so a preflight's race stage
// follows its tests exactly as before; above one it is shut only by another
// race run, a race waiter ahead (machineload.RaceAhead), the load and the
// race gate's own hold. That keeps race stages apart among the preflights
// whose checkouts have the race gate (a checkout older than the gate runs its
// race stage ungated), within one account by the hold, and across accounts
// only by the process table, the jitter and the re-check.
//
// The process table is the cross-account half (iss-2610140638074587): it
// shows every account's processes: no file another account can write is read;
// the gate reads only the process table (and the caller's own load-limits and
// hold). Another account's processes and their arguments are read, and that
// account wrote them, which is why a waiter ahead can delay this one. A
// waiter queued ahead still delays the ones behind it, under any account, until
// it opens or reaches its own timeout, even when only its own account's
// stricter wait-load keeps it shut: it cannot yield its place, because the
// others cannot see why it is shut, and telling them would need the shared
// writable file this design rules out. A waiter running its command holds every
// later first gate for the command's length, at one preflight at a time, and a
// slot of it above one, by design. A look that finds the machine free does not
// open the gate: the waiter waits a random 15 to 60
// seconds and checks everything again, and opens only if that re-check also
// finds it free, so two starters released by one quiet minute do not start
// together (iss-2610102020442624).
//
// The queue is ordered by when each waiter started, whatever its pid
// (machineload.QueueAhead, iss-2610222125175640). A waiter queued ahead by
// start with the higher pid, as after the process ids wrap, is crossed: one
// built before the start order (v0.15.0 and earlier) waits on every lower
// pid, so it may be waiting on this waiter while this one waits on it, and
// nothing in the table tells it from one that is not. So a wait stops
// counting crossed waiters once they alone have held its gate shut for
// WaitCrossedCap on end, a step more for each crossed waiter ahead beyond the
// first (crossedCapFor), and opens past them; anything else that shuts the
// gate in between, a crossed waiter running its command among them, and a
// stand-back at the open look, start the count again. No back-off breaks that
// cycle: WaitBackoffCap bounds only the open look, which a queued wait never
// reaches.
//
// Across accounts no hold keeps two waiters apart: re-checks that fall in one
// moment, before either shows in the table as running its command, both open.
// Under `--wait -- make preflight` each preflight's own gate then waits on the
// other's running waiter, and both stand until their timeouts. So the command
// form shows itself in the table as running from the moment it opens (a
// short-lived child, its mark), waits WaitOpenPause and reads the table once
// more before it starts its command; a waiter that finds another opened
// within that moment stands back from it unless it precedes it by start and
// by pid alike (machineload.StandBackFrom): it gives up its hold, re-draws
// its jitter and waits again, while the other goes on. So the later start
// stands back from the earlier whatever their pids, and the earlier from a
// lower pid too, which an older abcd (v0.15.1 and earlier) goes on past. It
// stands back at most WaitBackoffCap times. It stands back only from a waiter
// at its own gate (machineload.JustOpened), and at the first gate whatever the
// slots: above one, the other keeps going and this one's next look counts it,
// and its mark, among the units running past the gate (machineload.Ahead.Shut).
// With one slot the race gate opens before any look, so it never marks or
// stands back.
//
// A falling load opens every waiter watching it at once, which on 2026-10-11
// put four race runs on a 16-core machine together. So within one account the
// waiter that opens also takes a hold, a record under ~/.abcd.noindex/ written
// under a flock, one record for each gate, and every other waiter of that
// account at the same gate stays shut while the hold is in force (a hold
// whose holder is the waiter's own ancestor, as when `--wait -- make
// preflight` runs a preflight that gates itself, is not; that inner waiter
// also takes its ancestor's place in the process-table queue,
// machineload.QueueAhead):
//
//   - the plain form (`--wait` alone) holds for WaitSettle after opening, long
//     enough for the one-minute load average to show the work it admitted. Its
//     holder exits right after opening, by design, so its life is not asked.
//   - the command form (`--wait -- <command>`) holds while its holder (the
//     waiter, which runs the command) is alive as the same process (pid and
//     start time), until the command has started its own race run, the
//     command exits, or WaitCommandCap passes, whichever comes first. A holder
//     that has died, or whose pid now belongs to another process, is not
//     trusted, and its hold is reclaimed by the next waiter that looks. Above
//     one slot a command that is not a race run takes the plain form's settle
//     hold instead, so the account's next slot opens once the load shows the
//     work, as it did when a preflight's own plain gate admitted its tests.
//
// The race gate's timeout counts only the time its queue is stalled
// (iss-2611232155470105). A preflight reaches its race gate having passed its
// gates and unit stages, and above one slot it queues there behind other
// preflights' race stages, one at a time; on 2026-11-23 one gave up at its two
// hours behind race runs that were all progressing, and threw away the stages
// it had passed. So at the race gate, with a timeout, a look at which the race
// queue holds the gate shut (a race run, a race waiter ahead, or the race
// gate's hold) and that queue is progressing pauses the clock: the time since
// the previous look is added to the deadline (raceQueueProgress). The queue is
// progressing when a holder ahead (WaitResult.Holders: the race runs, and a
// race command's command hold) is not quiet, that is, its tree has used more
// than QuietShare of a core over the last QuietSpan or this waiter has not yet
// watched it that long, which each holder is granted once; when the race runs
// and waiters ahead differ from the previous readable look's (one opened,
// started or finished); or when the hold in force is a settle hold (a race
// waiter of the account opened within WaitSettle). The load or memory holding
// the gate shut as well does not stop the pause: while a race run progresses
// ahead, it alone would keep the gate shut. Without a progressing queue every
// look's time counts: the load limit or memory alone, waiters ahead held by
// them, a holder quiet for a span (a hung run at little CPU), and a look that
// could not read the process table or the hold, which judges nothing. Nothing
// waits for ever: the pause never carries the deadline past
// WaitRaceCeilingFactor times the timeout from the wait's start. The first gate
// and the narrow gate keep a wall-clock timeout: a whole run queues behind
// whole runs whose length the waiter cannot judge from their CPU, and the 12
// hours `make preflight` gives its first gate are already a ceiling.

// WaitRaceCeilingFactor bounds the race gate's paused clock: a race waiter
// whose queue keeps progressing gives up once this many times its timeout has
// passed since it started, so `make preflight`'s two hours stretch to twelve
// at most, its first gate's own timeout.
const WaitRaceCeilingFactor = 6

// The waiter's statuses.
const (
	// WaitOpen: every condition held open and the hold was taken.
	WaitOpen = "open"
	// WaitTimedOut: the timeout passed with a condition still shut.
	WaitTimedOut = "timeout"
	// WaitSkipped: a CI runner, where there is no one else's work to wait for.
	WaitSkipped = "skipped"
	// WaitUnchecked: a platform whose load and processes abcd cannot read; the
	// waiter opens without judging, and says so.
	WaitUnchecked = "unchecked"
	// WaitGaveUp: a preflight's waiter found its checkout's HEAD moved or its
	// tree no longer clean since the run began, so the run can mint no receipt;
	// it gives up its place at once (preflightTree, iss-2612050806308979).
	WaitGaveUp = "gave-up"
)

// The conditions that hold the gate shut.
const (
	// WaitOnLoad: the one-minute load average is not below the wait limit.
	WaitOnLoad = "load"
	// WaitOnRaceRun: another go test -race run is live (at the first gate,
	// only while one preflight runs at a time).
	WaitOnRaceRun = "race-run"
	// WaitOnLock: another waiter's hold is in force.
	WaitOnLock = "lock"
	// WaitOnUnreadable: the load or the process table could not be read.
	WaitOnUnreadable = "unreadable"
	// WaitOnPreflight: another make preflight, of any account, is running (with
	// more than one slot: every slot is taken, by at least one preflight).
	WaitOnPreflight = "preflight"
	// WaitOnWaiter: another waiter, of any account, is queued ahead of this one
	// or running the command it gates.
	WaitOnWaiter = "waiter"
)

// The two hold forms.
const (
	HoldSettle  = "settle"
	HoldCommand = "command"
)

// The waiter's intervals. They are variables only so the front door can read
// them into its help; nothing reassigns them.
var (
	// WaitDefaultTimeout is the front door's --timeout default. Thirty minutes
	// ended every gated test of 2026-11-04's thirty builders with no test run. A
	// whole run may wait behind many others, each an hour on a busy machine, and
	// six hours is what those sessions came to pass by hand. A wait costs a poll
	// every WaitPollInterval, and a waiter ahead whose own account's limit keeps
	// it shut delays the whole-run queue behind it until this passes, which
	// WaitCrossedCap's rule bounds only for a crossed one.
	WaitDefaultTimeout = 6 * time.Hour
	// WaitPollInterval is how often the machine is read while waiting.
	WaitPollInterval = 15 * time.Second
	// WaitSettle is how long the plain form's hold lasts.
	WaitSettle = 2 * time.Minute
	// WaitCommandCap is the longest the command form's hold lasts. It only
	// bounds a hold nothing else releases: the command starting its own race
	// run, the command exiting, or its holder dying or its pid being reused
	// each end the hold first. Twenty minutes was too short: a preflight on a
	// loaded machine takes longer than that to reach its race step, so the hold
	// lapsed while its holder was alive and a second preflight was admitted.
	WaitCommandCap = 60 * time.Minute
	// WaitJitterMin and WaitJitterMax bound the random wait between a look
	// that finds the machine free and the re-check that opens the gate.
	WaitJitterMin = 15 * time.Second
	WaitJitterMax = 60 * time.Second
	// WaitOpenPause is how long the command form waits after it opens, showing
	// in the process table as running its command, before it looks once more
	// for another waiter that opened in the same moment (WaitLoad).
	WaitOpenPause = 2 * time.Second
)

// WaitBackoffCap bounds how many times one wait stands back from another
// waiter that opened in the same moment (machineload.StandBackFrom). A waiter
// that has stood back this many times opens without that last look, as it did
// before the look was added, so no wait goes round for ever.
const WaitBackoffCap = 3

// WaitCrossedCap is how long crossed waiters (machineload.Ahead.Crossed),
// queued ahead by start with a higher pid, may alone hold a wait's gate shut
// on end before it stops counting them. One of them may be a waiter built
// before the start order, which waits on every lower pid and so on this one,
// and each would wait on the other until its timeout. A waiter of this code
// or v0.15.1's waits on no later start, so another account sees it queued
// while the machine is free only for what its own account alone sees: its
// account's settle hold (WaitSettle), the poll after it, its jitter and its
// open look, which the cap outlasts. Its account's slots (load.preflights) are
// the person's own as well: at one slot a running preflight or a live race run
// holds its gate shut, where at two it leaves a slot free. So the cap counts
// only at looks where nothing but crossed waiters would hold the gate shut at
// one slot, the strictest setting; counting at this account's own slots let
// later starters at two pass an earlier crossed waiter at one for hours
// (iss-2611151649449938). One held shut longer by its own account's stricter
// wait limit or memory floor is passed, as v0.15.1 passes every crossed waiter.
var WaitCrossedCap = 5 * time.Minute

// crossedLook is what one look read of the crossed waiters, when they alone
// held the gate shut (whether or not they were counted): n of them queued
// ahead, every waiter queued ahead then being crossed, the crossed pids, and
// every waiter queued at the gate, ahead or not. The zero value is a look at
// which they did not.
type crossedLook struct {
	n       int
	crossed []int
	queued  []int
}

// crossedCapFor is the cap for a wait with n crossed waiters queued ahead of
// it: WaitCrossedCap, and one stagger step more for each beyond the first.
// Each waiter judges the cap from its own looks, so with one cap for all, two
// waiters of this code queued behind the same pid-ordered waiter, the later of
// them crossed for the earlier too (after a wrap the later start can hold the
// lower pid), would stop counting crossed waiters in the same few seconds, and
// the later, re-checking first, would overtake the earlier. The later start
// counts every crossed waiter the earlier counts and the earlier one as well,
// so its n is greater, and its cap ends a step after the earlier's. A step
// outlasts what the earlier's open can take as the later sees it: its first
// look past its cap up to a poll after the cap, its jitter, its open look, and
// a further poll for the two waiters' runs of looks starting up to a poll
// apart; the later's own re-check waits at least WaitJitterMin more. By then
// the earlier shows running, which ends the later's run of looks.
//
// The step does not budget slow reads of the process table. A look whose ps
// run takes 8 to 12 seconds on a loaded machine delays the earlier waiter's
// open by that much, and two or more such looks on the earlier waiter's side
// can use up the step's margin, so the later one can still overtake; the open
// look's stand-back (machineload.StandBackFrom) is then the backstop for the
// command form.
func crossedCapFor(n int) time.Duration {
	step := 2*WaitPollInterval + WaitJitterMax + WaitOpenPause
	return WaitCrossedCap + time.Duration(max(n-1, 0))*step
}

// waitJitter is a random wait from WaitJitterMin to WaitJitterMax.
func waitJitter() time.Duration {
	return WaitJitterMin + rand.N(WaitJitterMax-WaitJitterMin+1)
}

// WaitHoldFileName is the first gate's hold record under ~/.abcd.noindex/,
// and WaitRaceHoldFileName the race gate's. Each gate judges and takes only
// its own (holdFileName); the first gate's keeps the name it had before the
// race gate existed, so an abcd released before it reads the same record.
const (
	WaitHoldFileName     = "load-wait.json"
	WaitRaceHoldFileName = "load-wait-race.json"
)

// holdGates are the gates whose hold a wait judges and takes: its own, and
// for a race command's waiter above one slot both, since its command is a
// race run (raceCommandAtBothGates).
func holdGates(req WaitRequest, res *WaitResult) []string {
	if raceCommandAtBothGates(req, res) {
		return []string{GateTests, GateRace}
	}
	return []string{res.Gate}
}

// raceCommandAtBothGates reports whether the wait is the command form of a
// race run at the first gate (`--wait -- go test -race`) with more than one
// slot, where a race run does not shut the first gate by itself. Its command
// is a race run, so it is judged as one for both gates: a live race run, or
// another race command's waiter running its command, shuts it, and it judges
// and takes the race gate's hold as well as its own; the race gate counts it
// as a race run from the moment it opens (machineload.RaceCommandWaiters).
// With one slot the first gate is already shut by every race run and every
// waiter running its command, and the race gate opens at once, so nothing
// changes there.
func raceCommandAtBothGates(req WaitRequest, res *WaitResult) bool {
	return req.RaceCommand && req.Command && !req.Race && res.Slots > 1
}

// HoldFileName is the hold record of gate, GateTests or GateRace, as the
// front door names it in a message.
func HoldFileName(gate string) string { return holdFileName(gate) }

// holdFileName is gate's hold record.
func holdFileName(gate string) string {
	switch gate {
	case GateRace:
		return WaitRaceHoldFileName
	case GateNarrow:
		return WaitNarrowHoldFileName
	}
	return WaitHoldFileName
}

// waitLockFileName is the flock every waiter takes to judge and write the hold.
const waitLockFileName = ".load-wait.lock"

// waitLockTimeout bounds one poll's wait for the flock; another waiter holds it
// only while it reads and writes one small record.
const waitLockTimeout = 10 * time.Second

// holdStartSlack is how far a holder's start time, as the process table gives it
// now, may differ from the one its record carries and still be the same
// process: macOS reports a process's age to the second.
const holdStartSlack = 3

// maxHoldBytes caps the hold record.
const maxHoldBytes = 4 << 10

// WaitRequest is one wait. Every field has a working zero value but Timeout,
// whose zero is a single look; the seams exist so a test never depends on the
// real machine, clock, environment or home.
type WaitRequest struct {
	// Getenv reads the environment; nil is os.Getenv.
	Getenv func(string) string
	// Read reads the machine; nil is machineload.Read.
	Read func() (machineload.Snapshot, error)
	// ReadArgs reads the go processes' arguments; nil is machineload.ReadArgs.
	ReadArgs func([]int) (map[int][]string, error)
	// Home is the caller's home; "" resolves it.
	Home string
	// Self is the waiter; the zero value is this process.
	Self machineload.Self
	// Now and Sleep are the clock; nil is the real one.
	Now   func() time.Time
	Sleep func(time.Duration)
	// Timeout is how long to wait; zero looks once.
	Timeout time.Duration
	// Poll is the interval between looks; zero is WaitPollInterval.
	Poll time.Duration
	// Command asks for the command form's hold.
	Command bool
	// Race waits at the race gate (`--race-gate`), before a race stage,
	// instead of the first gate. With one slot (preflightSlots) it opens at
	// once, without a look, a hold or a jitter; above one it is shut only by
	// another go test -race run, a race waiter ahead of it, the load and the
	// race gate's own hold.
	Race bool
	// RaceCommand says the command form's command is a race run
	// (machineload.IsRaceCommand).
	RaceCommand bool
	// Narrow says the command form's command is a narrow run
	// (machineload.IsNarrowCommand), which waits at its own gate (load_narrow.go).
	Narrow bool
	// Sequence is a narrow waiter's sequence token (--narrow-sequence): its
	// account's narrow hold written under the same token, by the run before it
	// in one caller's sequence, does not shut it, so that caller's consecutive
	// runs skip the settle; the load, the memory floor and the narrow limit
	// still shut it, and a hold under any other token or none still does.
	Sequence string
	// Words are the command form's command, as it runs: a narrow wait keys the
	// budget it carries to its next try on them (load_narrow_carry.go).
	Words []string
	// OnWait is called at the first look that finds the gate shut, again at
	// each look whose conditions holding it shut (WaitResult.Still) differ
	// from the last line's, a re-check after a settle line included, and once
	// every QuietSpan while they stay the same (iss-2610230426248185).
	OnWait func(WaitResult)
	// OnSettle is called at the first look that finds the machine free, and
	// again at a later one when a waiting line was said since, with the jitter
	// the waiter waits before it checks again.
	OnSettle func(time.Duration)
	// Jitter is the wait between a look that finds the machine free and the
	// re-check that opens the gate; nil is a random WaitJitterMin to
	// WaitJitterMax.
	Jitter func() time.Duration
	// Mark shows the command form's waiter in the process table as running its
	// command from the moment it opens until its command starts: it starts a
	// child of the waiter and returns the function that stops it. nil is a
	// short-lived /bin/sleep.
	Mark func() (stop func(), err error)
	// OnBackoff is called at each back-off, with the waiters that opened in the
	// same moment that this one stood back from (machineload.StandBackFrom) and
	// the jitter waited before looking again.
	OnBackoff func(first []int, jitter time.Duration)
	// OnQuiet is called at the first look that finds the holder of the command
	// hold in force quiet (QuietHolder, load_quiet.go), and again each time it
	// goes quiet after it picked up.
	OnQuiet func(WaitResult)
	// Dir is the checkout the waiter runs in, recorded in its hold so a waiter
	// behind it can name it; "" is the working directory. Its
	// .abcd/config.json is read only to name a memory floor key there as
	// ignored (memoryFloorAt).
	Dir string
	// ReadHead reads the commit a checkout's HEAD is at, for a whole run's
	// marker (WholeRunMarker.Head); nil reads it with git under its own
	// bound.
	ReadHead func(dir string) (string, error)
	// OnMarkNote, when set, is called with WaitResult.MarkNote at the look
	// that failed to write the whole run's marker, so the note is said then,
	// not when the wait returns.
	OnMarkNote func(note string)
	// ReadMemory reads the machine's memory pressure; nil is ReadMemory, the
	// package's reader (machineload.ReadMemory in the binary).
	ReadMemory func() (machineload.Memory, error)
	// OnDiskTrim, when set, is called with each line the trim at the disk
	// floor says (load_disk_trim.go) as it says it: that it is trimming, what
	// each cache's trim did or why it did not run, and the free space after.
	// The trim walks a large cache for minutes, so the lines come as it goes.
	OnDiskTrim func(line string)
	// PreflightState is the state `make preflight` recorded for its checkout
	// when the run began, as scripts/preflight-receipt.sh state prints it:
	// "<HEAD> clean|dirty|hidden" (`--preflight-state`). With a clean one, a
	// preflight's waiter (the first gate's command form running the stages,
	// or the race gate) reads Dir's HEAD and status at every look and gives
	// up once either changed (preflightTree). Any other wait, a narrow run
	// and a command that is not the stages among them, ignores it.
	PreflightState string
	// ReadTree reads a checkout's HEAD and its first path that differs from
	// HEAD; nil is readPreflightTree, git through the isolated environment.
	ReadTree func(dir string) (TreeState, error)
	// NoHold is a nested request served from outside a fence: its launch
	// already holds the place, so it takes no hold and no memory admission of
	// its own, and takes no open look (load_ask.go).
	NoHold bool
	// Stop, once closed, ends the wait: no hold is taken after it, and the
	// wait returns at its next look, unopened.
	Stop <-chan struct{}
	// AskID is the request id this asking waiter's own arguments carry
	// (machineload.AskIDFlag), under which it writes its request; whoever
	// serves the directory ties the request to it by that. Empty draws one.
	AskID string
	// server is the abcd a served waiter answers to, which ServeGate sets and
	// the hold it takes names.
	server int
	// OnAsk, when set, is called once when the wait is asked through a gate
	// directory (runner.GateDirEnv) rather than judged here.
	OnAsk func()
	// ReadReleases reads the releases being cut, as the checkout at dir last
	// read origin's reservations, at each look that judges them
	// (load_release.go); nil judges none.
	ReadReleases func(dir string, at time.Time) ([]ReleaseCut, error)
	// ReleaseMark is the release this waiter's arguments mark it as a run of,
	// "" when none. DropMark takes the mark off, by replacing the process with
	// itself without it, given the time left before the timeout; it returns
	// only when it could not. It is called once at most, at the first look
	// that no longer reads that release as this account's.
	ReleaseMark string
	DropMark    func(left time.Duration)
	// OnReleaseBound is called once, at the look at which the runs marked for
	// a release have held this wait for WaitReleaseBound and no longer do.
	OnReleaseBound func(WaitResult)
}

// TreeState is a checkout's HEAD and the first path git status lists, "" when
// the tree matches HEAD.
type TreeState struct {
	Head  string
	Dirty string
}

// WaitHolder is a hold: the record under ~/.abcd.noindex/ and what the report
// carries.
type WaitHolder struct {
	PID int `json:"pid"`
	// StartUnix is the holder's start time, in Unix seconds; zero when it could
	// not be read.
	StartUnix int64     `json:"start_unix"`
	Opened    time.Time `json:"opened"`
	Until     time.Time `json:"until"`
	Form      string    `json:"form"`
	// Gate is the gate whose record this is, GateTests or GateRace; a
	// record without one, as an abcd released before the race gate writes
	// it, is the first gate's.
	Gate string `json:"gate,omitempty"`
	// Dir is the checkout the holder ran in (WaitRequest.Dir); a record an
	// older abcd wrote has none.
	Dir string `json:"dir,omitempty"`
	// Sequence is the narrow holder's sequence token (WaitRequest.Sequence),
	// none when it ran alone.
	Sequence string `json:"sequence,omitempty"`
	// Server is the abcd a served waiter took the hold for, none on any other.
	Server int `json:"server,omitempty"`
}

// WaitResult is the waiter's report.
type WaitResult struct {
	Status  string  `json:"status"`
	WaitedS float64 `json:"waited_s"`
	// WaitedOn is every condition that held the gate shut at some look, in the
	// order first seen; empty is opened at the first look.
	WaitedOn []string `json:"waited_on"`
	// Still is what held the gate shut at the last look, when it is shut.
	Still []string `json:"still,omitempty"`
	Polls int      `json:"polls"`
	// Load, WaitLoad and Cores are the last reading and the limit it was judged
	// against; LimitSource says where the limit came from.
	Load        float64 `json:"load"`
	WaitLoad    float64 `json:"wait_load"`
	LimitSource string  `json:"limit_source"`
	Malformed   string  `json:"malformed,omitempty"`
	Cores       int     `json:"cores"`
	// RaceRuns is the race runs live at the last look, by pid.
	RaceRuns []int `json:"race_runs"`
	// Holder is the hold in force at the last look, when one was.
	Holder *WaitHolder `json:"holder,omitempty"`
	// Hold is the hold this wait took, when it opened.
	Hold   *WaitHolder `json:"hold,omitempty"`
	Reason string      `json:"reason,omitempty"`
	// Preflights and Waiters are what the process table held ahead of the
	// waiter at the last look: make preflights running and waiters queued
	// ahead or running their command, by pid (machineload.QueueAhead). They
	// name the pids in the text report; the JSON report carries the condition.
	Preflights []int `json:"-"`
	Waiters    []int `json:"-"`
	// RunningWaiters are those of Waiters running their command, at the gate of
	// whole runs; the rest are only queued, and the text report says which.
	RunningWaiters []int `json:"-"`
	// UngatedTests are the go test runs no gate admitted
	// (machineload.UngatedTests), named beside the load they add to; they
	// shut nothing (iss-2610241130157455).
	UngatedTests []int `json:"ungated_tests,omitempty"`
	// Gate is the gate waited at, GateTests, GateRace or GateNarrow.
	Gate string `json:"gate"`
	// Slots is how many preflights the first gate admits at once, and
	// SlotsSource where that came from (preflightSlots). With one, the race
	// gate opens at once.
	Slots       int    `json:"slots,omitempty"`
	SlotsSource string `json:"slots_source,omitempty"`
	// SlotsNote says why the machine configuration was read past for the
	// count, when it was (preflightSlots); the front door prints it once per
	// waiter, so a preflight, which waits at both gates, shows it twice.
	SlotsNote string `json:"slots_note,omitempty"`
	// RaceRunsLimit is how many race runs of this account the race gate
	// admits at once, and RaceRunsSource where that came from (raceRuns),
	// both set only when it is above one; raceRuns is the count at every
	// value. It counts only above one slot.
	raceRuns       int
	RaceRunsLimit  int    `json:"race_runs_limit,omitempty"`
	RaceRunsSource string `json:"race_runs_source,omitempty"`
	// RaceRunsFull says the last look found this account's race runs filling
	// RaceRunsLimit, above one, and that alone holding it shut on race-run;
	// RaceRunsElsewhere that another account's race run held it shut, which
	// counts whatever the limit.
	RaceRunsFull      bool `json:"race_runs_full,omitempty"`
	RaceRunsElsewhere bool `json:"race_runs_elsewhere,omitempty"`
	// GaveUp says what changed in a preflight's checkout since the run began,
	// when the wait gave up on it (WaitGaveUp).
	GaveUp string `json:"gave_up,omitempty"`
	// NarrowRuns is how many narrow runs may run at once, at the narrow gate
	// (load_narrow.go), and NarrowSource where that came from.
	NarrowRuns   int    `json:"narrow_runs,omitempty"`
	NarrowSource string `json:"narrow_source,omitempty"`
	// Overdue is the whole-run waiters a narrow run stands aside for at the last
	// look, by pid (machineload.OverdueWhole).
	Overdue []int `json:"-"`
	// DiskNote says the disk went unchecked, in whole or in part, and why
	// (DiskCheck.Note); "" when every volume was read. The front door prints
	// it on stderr.
	DiskNote string `json:"disk_note,omitempty"`
	// DiskTrim is what the trim the waiter ran at the disk floor did, its
	// lines joined (WaitRequest.OnDiskTrim), or why it started none with
	// less than DiskTrimMinLeft of its timeout left; "" when it reached no
	// trim.
	DiskTrim string `json:"disk_trim,omitempty"`
	// Memory is the last memory reading, judged against the floor
	// (load_memory.go); nil when no reading could be taken.
	Memory *MemoryCheck `json:"memory,omitempty"`
	// MemoryNote says, once each, that the memory floor was not checked and
	// why, that a repository's floor key was ignored, or that the admission
	// record could not be read or written; "" when there is nothing to say.
	// The front door prints it on stderr.
	MemoryNote string `json:"memory_note,omitempty"`
	// Backoffs is how many times the waiter stood back from another that opened
	// in the same moment (machineload.StandBackFrom).
	Backoffs int `json:"backoffs,omitempty"`
	// Quiet is the holder of the command hold in force at the last look when
	// its tree has used little CPU for QuietSpan (load_quiet.go). It is said,
	// never acted on.
	Quiet *QuietHolder `json:"quiet_holder,omitempty"`
	// Progress says the last look found the race queue ahead progressing and
	// paused the race gate's clock (raceQueueProgress), and PausedS is how
	// long the clock has been paused in all. AtCeiling says the last look found
	// the queue progressing but the deadline already at the ceiling
	// (WaitRaceCeilingFactor), so the clock ran: Progress is then false. All
	// three stay zero at every other gate and at a race gate given no timeout.
	Progress  bool    `json:"progress,omitempty"`
	AtCeiling bool    `json:"at_ceiling,omitempty"`
	PausedS   float64 `json:"paused_s,omitempty"`
	// Holders is each holder ahead at the last look, in pid order, the hold
	// record's first (GateHolder, load_quiet.go).
	Holders []GateHolder `json:"holders,omitempty"`
	// lookedAt is the moment of the last look, the one its holders were
	// measured at.
	lookedAt time.Time
	// HoldGates are the gates whose hold this wait took, when it opened: its
	// own, and the race gate's too for a race command above one slot.
	HoldGates []string `json:"-"`
	// Unmark stops the command form's mark (WaitRequest.Mark). The caller calls
	// it once its command has started, or could not be started; nil when there
	// is no mark.
	Unmark func() `json:"-"`
	// MarkNote says the whole run's marker (WholeRunMarker) could not be
	// written, and why; "" when it was, or when this wait writes none. The
	// wait goes on either way.
	MarkNote string `json:"mark_note,omitempty"`
	// Asked says the gate was judged outside a fence and asked through a gate
	// directory: the hold is the outer waiter's, never this one's to watch or
	// release.
	Asked bool `json:"asked_outside,omitempty"`
	// EndMark ends what this wait left in force for its command: it removes
	// the whole run's marker, or, asked through a gate directory, tells the
	// outer waiter the command has ended. The command form calls it once its
	// command has exited, whatever the hold's form (a settle hold's release is
	// not the command's end). It may be called more than once; nil when this
	// wait left neither.
	EndMark func() `json:"-"`
	// ReleaseCuts is the releases being cut that the last look judged this run
	// by, at the gate of whole runs, and ReleaseRuns the marked runs of other
	// accounts it found queued or running there, by pid (load_release.go).
	ReleaseCuts []ReleaseCut `json:"release_cuts,omitempty"`
	ReleaseRuns []int        `json:"release_runs,omitempty"`
	// ReleaseNote says why the releases being cut could not be read, when they
	// could not; such a look holds nothing on a release.
	ReleaseNote string `json:"release_note,omitempty"`
	// deadline is when the wait times out, as the loop has it at this look,
	// and unmarked says DropMark has been called.
	deadline time.Time
	unmarked bool
}

// WaitLoad waits until the gate opens or the timeout passes. Its error is a
// refusal before any wait (a home it cannot resolve, a home inside a git
// working tree that is not the account's own, a symlinked ~/.abcd.noindex, a
// load.preflights or a memory floor it cannot use, a volume holding the Go
// build cache or the worktree store below the disk floor (diskFloorFor) and
// still below it after the trim it runs once first (load_disk_trim.go), or a
// hold lock that is not a regular file), a refusal at the last look before it
// opens when such a volume has fallen below the floor while it waited, or a
// hold it could not give up when standing back after a wait. A disk it cannot
// read, in whole or in part, is never refused; WaitResult.DiskNote says so.
// Memory pressure at or above the floor is waited on, never refused, and a
// memory reading it cannot take shuts nothing; WaitResult.MemoryNote says so
// (load_memory.go). A timeout is a status, not an error.
func WaitLoad(req WaitRequest) (WaitResult, error) {
	getenv := req.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	now, sleep := req.Now, req.Sleep
	if now == nil {
		now = time.Now
	}
	if sleep == nil {
		sleep = time.Sleep
	}
	if req.Read == nil {
		req.Read = machineload.Read
	}
	if req.ReadArgs == nil {
		req.ReadArgs = machineload.ReadArgs
	}
	if req.Self == (machineload.Self{}) {
		req.Self = machineload.Self{PID: os.Getpid(), UID: uint32(os.Geteuid())}
	}
	pollEvery := req.Poll
	if pollEvery <= 0 {
		pollEvery = WaitPollInterval
	}
	jitter := req.Jitter
	if jitter == nil {
		jitter = waitJitter
	}
	if req.Dir == "" {
		req.Dir, _ = os.Getwd()
	}
	res := WaitResult{WaitedOn: []string{}, RaceRuns: []int{}, Gate: GateTests}
	if req.Race {
		res.Gate = GateRace
		req.Narrow = false
	}
	if req.Narrow {
		res.Gate = GateNarrow
		if req.Jitter == nil {
			jitter = narrowJitter
		}
	}
	if reason, ci := cienv.Runner(getenv); ci {
		res.Status = WaitSkipped
		res.Reason = "skipped on a CI runner (" + reason + "): a fresh runner runs no other session's work, so there is nothing to wait for"
		return res, nil
	}
	// A command that was named a gate directory never judges the machine
	// itself (load_ask.go).
	if dir := getenv(runner.GateDirEnv); dir != "" {
		return askGate(req, dir, res, now, sleep)
	}
	home := req.Home
	if home == "" {
		h, err := abcdhome.MachineHome()
		if err != nil || h == "" {
			return res, errors.New("the home directory could not be resolved, so there is nowhere to keep the hold; nothing was waited for")
		}
		home = h
	}
	// A home inside a git working tree that is not the account's own is
	// refused before anything is created under it (layered.MachineRoots): a
	// hold kept there would queue apart from the machine's own queue.
	if roots, _ := layered.MachineRoots(home); roots.HomeRefused {
		return res, errors.New("the home directory lies inside a working tree, so the load gate keeps no hold there; run with your own home; nothing was waited for")
	}
	root, err := fsutil.EnsureHomeScope(home, abcdhome.Rel(), abcdhome.DirMode)
	if fenced(err) {
		return res, holdRefused(err)
	}
	if err != nil {
		return res, fmt.Errorf("nothing was waited for: %w", err)
	}
	defer root.Close()
	if err := holdWritable(root, req.Self.PID); fenced(err) {
		return res, holdRefused(err)
	}
	// The preflight's whole run records itself from its first reading of the
	// table until its command ends (wholeRunMark); a wait that does not open
	// removes it. Another whole-form command writes none and says nothing.
	if req.Command && !req.Race && !req.Narrow && machineload.IsPreflightStagesCommand(req.Words) {
		readHead := req.ReadHead
		if readHead == nil {
			readHead = readCheckoutHead
		}
		mark := &wholeRunMark{home: home, pid: req.Self.PID, dir: req.Dir, readHead: readHead, now: now, res: &res, onNote: req.OnMarkNote}
		req.Read = mark.reading(req.Read)
		res.EndMark = mark.end
		defer func() {
			if res.Status != WaitOpen {
				mark.end()
			}
		}()
	}
	start := now()
	// readSlots reads the count at every look, before the machine is read, so
	// a change to it reaches a waiter already queued at its next look, and the
	// race gate's shortcut judges by the same value as the rest of that look
	// (itd-2610262127138979). A count that has become unusable refuses at the
	// look that finds it, naming where it was set, as it does before any wait.
	// open reports the race gate opening at once with one slot of the
	// person's own (a run-lowered one does not count): the first gate
	// admitted this preflight's tests alone, so its race stage follows them at
	// once, as it did before the race gate existed. No look, no hold, no
	// jitter, but the disk is still read.
	//
	// The disk is read before anything is waited for (the first look), again
	// just before the gate opens (atOpen, after the jitter: other work fills
	// the disk while this waits), and before the one-slot race shortcut opens,
	// each time against the floor the person's count read at that same look
	// sizes (diskFloorFor, PersonPreflightSlots), never a run-lowered one.
	// No hold is taken yet, so a refusal leaves nothing behind.
	//
	// The memory floor (memoryFloorAt) is read at every look beside the count,
	// and refuses as an unusable count does. Before the one-slot race shortcut
	// opens, memory is read once more (memoryGate.look) and the admission
	// judged (memoryGate.admit); held reports memory holding it shut, and the
	// waiter polls again, as at any shut look, until memory lets it open or
	// the timeout passes.
	mem := &memoryGate{read: req.ReadMemory}
	if mem.read == nil {
		mem.read = ReadMemory
	}
	var firstFloor uint64
	// The first look that finds the volume holding the Go build cache under
	// the floor runs the trim once before it refuses (floorTrim.at).
	trim := &floorTrim{home: home, dir: req.Dir, now: now, deadline: start.Add(req.Timeout), say: req.OnDiskTrim}
	if trim.say == nil {
		trim.say = func(string) {}
	}
	// A preflight's waiter gives up at the first look that finds its
	// checkout's HEAD moved or its tree no longer clean since the run began
	// (preflightTree); open is then true with WaitGaveUp as the status, so the
	// loop returns at once, and the whole run's marker goes with it.
	tree := preflightTreeFor(req)
	readSlots := func(atOpen bool) (open, held bool, err error) {
		refuse := func(err error) (bool, bool, error) {
			if res.Polls == 0 {
				return false, false, fmt.Errorf("nothing was waited for: %w", err)
			}
			return false, false, fmt.Errorf("the wait stopped after %d looks: %w", res.Polls, err)
		}
		if changed := tree.changed(); changed != "" {
			res.Status, res.GaveUp = WaitGaveUp, changed
			res.Reason = changed + ", so this run could not mint a receipt"
			res.Still, res.Hold, res.HoldGates = nil, nil, nil
			res.WaitedS = now().Sub(start).Seconds()
			return true, false, nil
		}
		// The run's effective value lowers the count the gate admits by
		// (preflightSlots); the disk floor and the race-gate shortcut read
		// the person's own, pn, since runs admitted under it may still be
		// going.
		pn, psrc, note, err := PersonPreflightSlots(getenv, home)
		if err != nil {
			return refuse(err)
		}
		n, src := runLowered(home, PreflightSlotsKey, pn, psrc)
		res.Slots, res.SlotsSource, res.SlotsNote = n, src, note
		rr, rrSrc, err := raceRuns(getenv, home)
		if err != nil {
			return refuse(err)
		}
		// Reported only above one, so a result at the default reads as it
		// did before the setting existed.
		res.raceRuns, res.RaceRunsLimit, res.RaceRunsSource = rr, 0, ""
		if rr > 1 {
			res.RaceRunsLimit, res.RaceRunsSource = rr, rrSrc
		}
		if req.Narrow {
			runs, src, err := narrowRuns(home)
			if err != nil {
				return refuse(err)
			}
			res.NarrowRuns, res.NarrowSource = runs, src
		}
		floor, memNote, err := memoryFloorAt(home, req.Dir)
		mem.note(&res, memNote)
		if err != nil {
			return refuse(err)
		}
		mem.floor = floor
		// The shortcut trusts the first gate to have admitted one preflight
		// at a time, which holds only at the person's own count of one: under
		// a run-lowered one, preflights admitted under the person's count may
		// be racing, so the race gate looks.
		first, shortcut := res.Polls == 0, req.Race && pn <= 1
		if first || atOpen || shortcut {
			disk := trim.at(ReadDisk(home, diskFloorFor(pn)), diskFloorFor(pn))
			res.DiskNote, res.DiskTrim = disk.Note(), trim.said
			if first {
				firstFloor = diskFloorFor(pn)
				if err := disk.Refusal(); err != nil {
					return false, false, err
				}
			} else if err := disk.RefusalAtOpen(firstFloor, pn, slotsSetting(psrc)); err != nil {
				res.WaitedS = now().Sub(start).Seconds()
				return false, false, err
			}
		}
		if shortcut {
			t := now()
			self, ancestor := shortcutIdentity(req)
			if mem.look(root, &res, t, self, ancestor) || (!req.NoHold && mem.admit(root, &res, t, self, ancestor)) {
				// Held on memory alone: no look judged the rest, so nothing
				// else is named.
				res.lookedAt = t
				res.Status, res.Reason = "", ""
				res.RaceRuns, res.Holder = []int{}, nil
				res.Holders, res.Quiet, res.HoldGates = nil, nil, nil
				res.Preflights, res.Waiters, res.RunningWaiters, res.UngatedTests = nil, nil, nil, nil
				return false, true, nil
			}
			res.Status = WaitOpen
			res.Reason = "one preflight runs at a time, so the race stage follows its tests at once"
			if len(res.WaitedOn) > 0 {
				// It did wait (on memory, or at looks taken while the
				// count was above one), so it opens after, not at once.
				res.Reason = "one preflight runs at a time, and what it waited on (" + strings.Join(res.WaitedOn, ", ") + ") no longer holds the race stage back"
			}
			// An open gate names nothing that held it shut; what an earlier
			// look found is WaitedOn's.
			res.Still, res.RaceRuns, res.Holder = nil, []int{}, nil
			res.Holders, res.Quiet, res.HoldGates = nil, nil, nil
			res.Preflights, res.Waiters, res.RunningWaiters, res.UngatedTests = nil, nil, nil, nil
			res.WaitedS = now().Sub(start).Seconds()
			return true, false, nil
		}
		return false, false, nil
	}
	deadline := start.Add(req.Timeout)
	// At the race gate with a timeout, a look at which the race queue holds
	// the gate shut and is progressing moves the deadline on by the time since
	// the previous look, never past the ceiling (the race gate's timeout,
	// above); lastLook is the previous look's moment.
	paused := req.Race && req.Timeout > 0
	ceiling := start.Add(WaitRaceCeilingFactor * req.Timeout)
	lastLook := start
	// announced is true once a waiting line was said, announcedShut the
	// conditions it named, and settled true while the last line said is the
	// settle line.
	announced, settled := false, false
	var announcedShut []string
	// crossedSince is the first look of the run of looks at which crossed
	// waiters alone held the gate shut, zero outside one, crossedN how many
	// were queued ahead at the last of them, and crossedSeen every waiter
	// crossed at some look of the run; past their cap (crossedCapFor, from
	// the last look's count) the looks stop counting them.
	var crossedSince time.Time
	crossedN := 0
	var crossedSeen []int
	// watch follows the holders ahead between looks, quietSaid is true once
	// the present quiet of the hold's holder has been said, and announcedAt
	// is when a waiting line was last said.
	var watch holderWatch
	quietSaid := false
	var announcedAt time.Time
	pastCap := func() bool {
		limit := crossedCapFor(crossedN)
		if req.Narrow {
			limit = WaitNarrowQueueCap
		}
		return !crossedSince.IsZero() && now().Sub(crossedSince) >= limit
	}
	// A crossed waiter that has left the queue (exited, or opened) starts the
	// count again: a waiter it held back may now open, and a count kept
	// against the smaller cap would already have run out, re-opening this one
	// past it at once. A fall in the count alone does not: a waiter whose
	// start lies at the tie tolerance's edge reads, in whole seconds, as
	// crossed at some looks and tied behind this one at others, and restarting
	// on each fall kept the count from ever reaching its cap. A rise, the same
	// waiter read crossed again, only lengthens the cap.
	noteCrossed := func(c crossedLook) {
		if c.n == 0 {
			crossedSince, crossedN, crossedSeen = time.Time{}, 0, nil
			return
		}
		left := false
		crossedSeen = slices.DeleteFunc(crossedSeen, func(pid int) bool {
			// A departed pid reused by a new waiter at this gate within one poll
			// would hide the departure; macOS's sequential pids make that
			// unreachable (about 99,998 forks in 15 s), and the open look
			// backstops it.
			gone := !slices.Contains(c.queued, pid)
			left = left || gone
			return gone
		})
		if crossedSince.IsZero() || left {
			crossedSince = now()
		}
		for _, pid := range c.crossed {
			if !slices.Contains(crossedSeen, pid) {
				crossedSeen = append(crossedSeen, pid)
			}
		}
		crossedN = c.n
	}
	// A narrow wait starts from what the tries before it spent, and records what
	// it has spent when it gives up (load_narrow_carry.go).
	// A sequence (WaitRequest.Sequence) carries its stand-aside allowance under its
	// token, across its runs, opened or not (dcn-2612132002106797).
	carryKey := ""
	sequence := req.Narrow && req.Sequence != ""
	if req.Narrow && req.Timeout > 0 {
		carryKey = narrowCarryKey(req.Dir, getenv(runner.StageWritesEnv), req.Words)
		if sequence {
			carryKey = sequenceCarryKey(req.Sequence)
		}
	}
	carried, carrying := narrowCarry{}, false
	if carryKey != "" {
		carried, carrying = loadCarry(root, carryKey, start)
	}
	if carrying {
		watch.asideSpent = carried.Aside
		if !sequence && carried.Queue > 0 && len(carried.QueueSeen) > 0 {
			crossedSince, crossedSeen = start.Add(-carried.Queue), slices.Clone(carried.QueueSeen)
		}
	} else {
		carried = narrowCarry{Key: carryKey, First: start, Timeout: req.Timeout}
	}
	saveCarry := func(opened bool) {
		if carryKey == "" {
			return
		}
		e := carried
		e.Last, e.Aside, e.Queue, e.QueueSeen = now(), 0, 0, nil
		if sequence {
			// The allowance is the sequence's, so what a run spent stays spent
			// when it opens; the queue cap stays each wait's own.
			e.Aside = watch.asideSpent
		} else if !opened {
			e.Aside = watch.asideSpent
			if !crossedSince.IsZero() {
				e.Queue, e.QueueSeen = e.Last.Sub(crossedSince), crossedSeen
			}
		}
		storeCarry(root, e, e.Last)
	}
	for {
		if stopped(req.Stop) {
			return res, nil
		}
		res.Progress, res.AtCeiling = false, false
		res.deadline = deadline
		open, held, err := readSlots(false)
		if err != nil || open {
			return res, err
		}
		res.Polls++
		var shut []string
		var done bool
		var only crossedLook
		if held {
			shut = []string{WaitOnMemory}
		} else {
			shut, done, only, err = waitLook(req, root, home, &res, now, false, pastCap(), &watch, mem)
			if err != nil {
				return res, err
			}
			noteCrossed(only)
		}
		if !held && !done && len(shut) == 0 {
			// Free: wait the jitter, then check everything again, and open only
			// if the machine is still free. The jitter never runs past the
			// deadline; with no time left the re-check is immediate.
			j := min(jitter(), max(deadline.Sub(now()), 0))
			if !settled {
				settled = true
				if req.OnSettle != nil {
					req.OnSettle(j)
				}
			}
			sleep(j)
			open, held, err := readSlots(true)
			if err != nil || open {
				return res, err
			}
			res.Polls++
			if held {
				shut = []string{WaitOnMemory}
			} else {
				shut, done, only, err = waitLook(req, root, home, &res, now, true, pastCap(), &watch, mem)
				if err != nil {
					return res, err
				}
				noteCrossed(only)
			}
		}
		// A narrow run takes no open look: one opening beside another overshoots its
		// limit by one for one run, and no gate waits on it.
		if done && res.Status == WaitOpen && req.Command && !req.Narrow && !req.NoHold && res.Backoffs < WaitBackoffCap {
			first, stop := openLook(req, sleep)
			if stopped(req.Stop) {
				stop()
				res.Status = ""
				return res, nil
			}
			if len(first) > 0 {
				// Stand back: another opened in the same moment, and it goes
				// first. Give up the hold, re-draw the jitter, and wait again.
				stop()
				if res.Hold != nil {
					if err := releaseHoldIn(root, *res.Hold); err != nil {
						return res, fmt.Errorf("the hold %s could not be given up: %w", abcdhome.Display(holdFileName(res.Hold.Gate)), err)
					}
				}
				res.Status, res.Hold, res.HoldGates, res.Waiters, res.RunningWaiters = "", nil, nil, first, first
				res.Backoffs++
				// The run of looks ends here. A waiter that opened beside this
				// one past its cap is one this wait had stopped counting, ahead
				// of it, or one that opened as this one did; counting the cap
				// afresh hands the next moment to the waiter ahead, where
				// keeping the count would re-open this one past it at once.
				noteCrossed(crossedLook{})
				if !slices.Contains(res.WaitedOn, WaitOnWaiter) {
					res.WaitedOn = append(res.WaitedOn, WaitOnWaiter)
				}
				j := min(jitter(), max(deadline.Sub(now()), 0))
				if req.OnBackoff != nil {
					req.OnBackoff(first, j)
				}
				sleep(j)
				continue
			}
			res.Unmark = stop
		}
		res.WaitedS = now().Sub(start).Seconds()
		if done {
			// What held an earlier look shut is history (WaitedOn), not the
			// state of a gate that has now opened.
			res.Still = nil
			if res.Status == WaitOpen {
				saveCarry(true)
			}
			return res, nil
		}
		res.Still = shut
		for _, c := range shut {
			if !slices.Contains(res.WaitedOn, c) {
				res.WaitedOn = append(res.WaitedOn, c)
			}
		}
		if paused {
			t := now()
			// A progressing queue with the deadline already at the ceiling
			// pauses nothing: the clock runs, and the result says why.
			if res.Progress && !deadline.Before(ceiling) {
				res.Progress, res.AtCeiling = false, true
			}
			if res.Progress {
				moved := deadline.Add(t.Sub(lastLook))
				if moved.After(ceiling) {
					moved = ceiling
				}
				res.PausedS += moved.Sub(deadline).Seconds()
				deadline, trim.deadline = moved, moved
			}
			lastLook = t
		}
		// A waiting line is said at the first look that finds the gate shut,
		// again at each look whose conditions differ from the last line's or
		// that follows a settle line, so the log never reads free, or names a
		// blocker, while something else holds the gate (iss-2610230426248185),
		// and again once every QuietSpan while it stays shut, so the holders'
		// CPU, measured over a span, reaches the line; a line saying a holder
		// has gone quiet stands for the span's line. Each is timed by its
		// look's moment, the one the holders' meters take their samples at,
		// so a look slower than the first cannot bring the span's line
		// forward to before the holders it names are measured.
		said := true
		switch {
		case !announced:
			announced = true
			if req.OnWait != nil {
				req.OnWait(res)
			}
		case res.Quiet != nil && !quietSaid:
			if req.OnQuiet != nil {
				req.OnQuiet(res)
			}
		case settled || !sameConditions(shut, announcedShut):
			if req.OnWait != nil {
				req.OnWait(res)
			}
		case res.lookedAt.Sub(announcedAt) >= QuietSpan:
			if req.OnWait != nil {
				req.OnWait(res)
			}
		default:
			said = false
		}
		if said {
			announcedAt, announcedShut, settled = res.lookedAt, slices.Clone(shut), false
		}
		quietSaid = res.Quiet != nil
		left := deadline.Sub(now())
		if left <= 0 {
			res.Status = WaitTimedOut
			saveCarry(false)
			return res, nil
		}
		sleep(min(pollEvery, left))
	}
}

// sameConditions says whether a and b name the same conditions, in any order.
func sameConditions(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for _, c := range a {
		if !slices.Contains(b, c) {
			return false
		}
	}
	return true
}

// openLook is the command form's last look, once it has opened and before it
// starts its command. Across accounts no hold keeps two waiters apart, so
// both can open in one moment, before either shows in the table as running
// its command; under `--wait -- make preflight` each preflight's own gate then
// waits on the other's running waiter until its timeout. So the waiter marks
// itself as running (req.Mark), waits WaitOpenPause, and reads the table once
// more: the waiters it returns opened within that moment, and this one does
// not precede them by start and by pid alike (machineload.StandBackFrom), so
// it stands back from them. The mark is left running for the
// caller to stop once the command has started (WaitResult.Unmark); a mark that
// cannot be started leaves this waiter unseen by the others' look, and its own
// look still runs. A table that cannot be read finds no one
// (dcn-2610162257477571).
func openLook(req WaitRequest, sleep func(time.Duration)) ([]int, func()) {
	mark := req.Mark
	if mark == nil {
		mark = sleepMark
	}
	stop, err := mark()
	if err != nil || stop == nil {
		stop = func() {}
	}
	var once sync.Once
	stopOnce := func() { once.Do(stop) }
	sleep(WaitOpenPause)
	snap, err := req.Read()
	if err != nil || !snap.HasProcs {
		return nil, stopOnce
	}
	args, err := req.ReadArgs(machineload.GateCandidates(snap, req.Self))
	if err != nil {
		return nil, stopOnce
	}
	snap = machineload.StandIns(snap, args)
	window := WaitOpenPause + machineload.StartTolerance*time.Second
	opened := machineload.JustOpened(snap, req.Self, args, window, req.Race)
	return machineload.StandBackFrom(snap, req.Self, opened), stopOnce
}

// sleepMark is the default mark: a /bin/sleep child of the waiter, which the
// process table shows as the waiter running its command. It outlives no
// waiter for long: the waiter stops it once its command has started, and a
// waiter that dies first leaves it to end on its own.
func sleepMark() (func(), error) {
	c := exec.Command("/bin/sleep", "30")
	if err := c.Start(); err != nil {
		return nil, err
	}
	return func() {
		_ = c.Process.Kill()
		_ = c.Wait()
	}, nil
}

// waitLook is one look at the machine and the hold. It reports the conditions
// that hold the gate shut, or done when the wait is over (opened, or a platform
// it cannot judge). Only a look with take set opens the gate and takes the
// hold; one without it that finds nothing shut reports no condition and not
// done, and the caller re-checks after the jitter. With uncrossed set it does
// not count crossed waiters (machineload.Ahead.Crossed, WaitCrossedCap).
// crossedOnly says what crossedLook holds. watch follows the holders ahead
// between looks (judgeHolder, measureHolders). mem is the memory condition,
// read at every look (memoryGate.look) and judged once more under the hold's
// lock before a look that takes the hold opens (memoryGate.admit).
func waitLook(req WaitRequest, root *os.Root, home string, res *WaitResult, now func() time.Time, take, uncrossed bool, watch *holderWatch, mem *memoryGate) (shut []string, done bool, crossedOnly crossedLook, err error) {
	snap, readErr := req.Read()
	if errors.Is(readErr, machineload.ErrUnsupported) {
		res.Status = WaitUnchecked
		res.Reason = "abcd reads load and processes on macOS and Linux only, and this is " + termsafe.Sanitize(runtime.GOOS) + "; opening without judging"
		return nil, true, crossedLook{}, nil
	}
	t := now()
	res.lookedAt = t
	res.Holder, res.RaceRuns, res.Reason, res.Progress = nil, []int{}, "", false
	res.RaceRunsFull, res.RaceRunsElsewhere = false, false
	res.Preflights, res.Waiters, res.RunningWaiters, res.UngatedTests, res.Overdue = nil, nil, nil, nil, nil
	res.ReleaseCuts, res.ReleaseRuns = nil, nil
	if readErr != nil {
		res.Reason = termsafe.Sanitize(readErr.Error())
	}
	if !snap.HasLoad {
		shut = append(shut, WaitOnUnreadable)
	} else {
		if snap.Cores < 1 {
			snap.Cores = runtime.NumCPU()
		}
		lim, limits := readLimits(home, snap.Cores)
		res.Load, res.WaitLoad, res.Cores = snap.Load1, lim.WaitLoad, snap.Cores
		res.LimitSource, res.Malformed = limits.Source, limits.Malformed
		if !(snap.Load1 < lim.WaitLoad) {
			shut = append(shut, WaitOnLoad)
		}
	}
	procsOK := snap.HasProcs
	raceCmd := raceCommandAtBothGates(req, res)
	var runs, racing []int
	var ahead machineload.Ahead
	var raceAhead, crossed, queued []int
	var narrowRunning []int
	var args map[int][]string
	if procsOK {
		var err error
		args, err = req.ReadArgs(machineload.GateCandidates(snap, req.Self))
		if err != nil {
			procsOK = false
			res.Reason = termsafe.Sanitize(err.Error())
		} else {
			// Every reading below, the holds' included, takes a served waiter
			// where the waiter it stands in for is.
			snap = machineload.StandIns(snap, args)
			runs = machineload.RaceRuns(snap, req.Self, args)
			racing = runs
			if req.Race || raceCmd {
				// A race command's waiter running its command is a race run
				// from its mark onwards, before its go test shows.
				racing = append(append([]int(nil), runs...), machineload.RaceCommandWaiters(snap, req.Self, args)...)
				slices.Sort(racing)
			}
			ahead = machineload.QueueAhead(snap, req.Self, args)
			// The releases being cut judge a whole run at its first gate
			// (load_release.go): the holder's run passes the runs they hold,
			// and another's is held while another account's marked run is
			// here. A marked waiter at the race gate is looked at too, so
			// that its mark comes off when the release stops being its own.
			if !req.Narrow {
				cut := lookForReleases(req, res, snap, args, t)
				res.ReleaseCuts = cut.cuts
				if cut.own {
					ahead = ahead.OnlyQueued(cut.runs)
				} else if others := machineload.OtherAccounts(snap, req.Self, cut.runs); len(others) > 0 {
					res.ReleaseRuns = others
				}
				if !req.Race {
					if watch.releaseHolds(t, len(res.ReleaseRuns) > 0) {
						shut = append(shut, WaitOnRelease)
					} else if len(res.ReleaseRuns) > 0 && !watch.releaseSaid {
						watch.releaseSaid = true
						if req.OnReleaseBound != nil {
							req.OnReleaseBound(*res)
						}
					}
				}
			}
			// Named only while the load is what shuts the gate, the condition
			// they add to, as the race runs are named only when they shut it.
			if slices.Contains(shut, WaitOnLoad) {
				res.UngatedTests = machineload.UngatedTests(snap, req.Self, args)
			}
			var raceCrossed []int
			raceAhead, raceCrossed = machineload.RaceAhead(snap, req.Self, args)
			crossed = ahead.Crossed
			if req.Race {
				crossed = raceCrossed
			}
			queued = machineload.QueuedAt(snap, req.Self, args, req.Race)
			if req.Narrow {
				// Waiters ahead that may never open are this gate's crossed
				// waiters: an older abcd's narrow-shaped waiter queues behind
				// whole runs, and its words do not tell it from this code's.
				narrowRunning, crossed, queued = machineload.NarrowAhead(snap, req.Self, args)
			}
		}
	}
	notCrossed := func(pids []int) []int {
		return slices.DeleteFunc(slices.Clone(pids), func(pid int) bool { return slices.Contains(crossed, pid) })
	}
	narrowAhead := crossed
	if uncrossed {
		ahead, raceAhead = ahead.Uncrossed(), notCrossed(raceAhead)
		narrowAhead = nil
	}
	// crossedShut is the waiter condition resting on crossed waiters alone.
	crossedShut := false
	if !procsOK {
		if !slices.Contains(shut, WaitOnUnreadable) {
			shut = append(shut, WaitOnUnreadable)
		}
	} else if req.Narrow {
		// A narrow run's own limit, and whole runs it stands aside for; a race
		// run, a slot and a queue of whole runs are no business of its.
		room := narrowRoom(narrowLimit(res.NarrowRuns, snap.Cores), snap.Cores, snap.Load1, len(ahead.TakingSlots(res.Slots).Busy), res.Slots)
		res.NarrowRuns = room
		counted := narrowCount(snap, req.Self, narrowRunning, room)
		if counted+len(narrowAhead) >= room {
			shut = append(shut, WaitOnWaiter)
			res.Waiters = append(slices.Clone(narrowRunning), narrowAhead...)
			slices.Sort(res.Waiters)
			crossedShut = counted < room
		}
		overdue := machineload.OverdueWhole(snap, ahead, res.Slots, WaitNarrowYieldAfter)
		if len(overdue) > 0 {
			// A whole run the release holds is not waiting for a slot.
			if cut := lookForReleases(req, res, snap, args, t); len(cut.runs) > 0 {
				overdue = slices.DeleteFunc(overdue, func(pid int) bool { return !slices.Contains(cut.runs, pid) })
			}
		}
		if len(overdue) == 0 {
			watch.asideLast = time.Time{}
		} else if watch.standAside(t) {
			shut = append(shut, WaitOnWholeRun)
			res.Overdue = overdue
		}
	} else {
		// A live race run shuts the race gate always, and the first gate
		// only while one preflight runs at a time, or for a waiter whose own
		// command is a race run: with more, the race gate is what keeps race
		// stages apart, and the load limit what keeps the machine from
		// saturating. Above one slot, a race gate or a race command's waiter
		// admits up to the account's race runs (raceRuns) at once
		// (raceRunShuts).
		if len(racing) > 0 && (req.Race || res.Slots <= 1 || raceCmd) && raceRunShuts(req, res, snap, args, racing) {
			shut = append(shut, WaitOnRaceRun)
			res.RaceRuns = racing
		}
		if req.Race {
			if len(raceAhead) > 0 {
				shut = append(shut, WaitOnWaiter)
				res.Waiters = raceAhead
				crossedShut = len(notCrossed(raceAhead)) == 0
			}
		} else {
			preflight, waiter := ahead.Shut(res.Slots)
			if preflight {
				shut = append(shut, WaitOnPreflight)
				res.Preflights = ahead.TakingSlots(res.Slots).Preflights
			}
			if waiter {
				shut = append(shut, WaitOnWaiter)
				counted := ahead.TakingSlots(res.Slots)
				res.Waiters = counted.Waiters
				res.RunningWaiters = slices.DeleteFunc(slices.Clone(counted.Waiters), func(pid int) bool { return slices.Contains(counted.Queued, pid) })
				// The crossed waiters alone hold it shut only where nothing
				// else would at one slot either: each may be another
				// account's, at one slot, held shut by the work this account
				// counts as a free slot (WaitCrossedCap).
				onPreflight, onWaiter := ahead.Uncrossed().Shut(1)
				crossedShut = !onPreflight && !onWaiter && len(racing) == 0
			}
		}
	}

	// Memory holds both gates shut while the pressure is at or above the
	// floor, or, after it was last seen, while another waiter's settle lasts
	// (load_memory.go). A waiter's ancestor's admission admitted the work it
	// is part of, so it neither shuts it nor is replaced by it.
	self := admitID{pid: req.Self.PID}
	if s, ok := procStart(snap, req.Self.PID, t); ok {
		self.start = s
	}
	var ancestor func(int) bool
	if snap.HasProcs {
		ancestor = func(pid int) bool { return machineload.Descends(snap.Procs, req.Self.PID, pid) }
	}
	if mem.look(root, res, t, self, ancestor) {
		shut = append(shut, WaitOnMemory)
	}

	// The hold is judged at every look, under the flock, so a command hold
	// whose work has started its race run is retired by whichever waiter sees
	// it, and two waiters opened by one load drop cannot both take it. A wait
	// judges and takes only its own gate's hold: a first gate's command hold
	// lasts until its preflight starts its race run, so were it to shut the
	// race gate too, an earlier preflight's race waiter would wait on it while
	// that preflight's own race waiter queued behind the earlier one, and
	// neither would move until its timeout.
	err = fsutil.WithFileLockIn(root, waitLockFileName, waitLockTimeout, func() error {
		// What a whole run just admitted has not shown in the load or in memory yet,
		// so a narrow run waits out its settle, at either gate, however long the
		// hold itself lasts: the whole run's length must not shut a narrow run.
		if req.Narrow {
			for _, gate := range []string{GateTests, GateRace} {
				h, ok := readHoldIn(root, gate)
				if !ok || (procsOK && machineload.Descends(snap.Procs, req.Self.PID, h.PID)) {
					continue
				}
				h.Form = HoldSettle
				if settled := h.Opened.Add(WaitSettle); settled.Before(h.Until) {
					h.Until = settled
				}
				if t.Before(h.Until) {
					if res.Holder == nil {
						res.Holder = &h
					}
					if !slices.Contains(shut, WaitOnLock) {
						shut = append(shut, WaitOnLock)
					}
				}
			}
		}
		var free []string
		for _, gate := range holdGates(req, res) {
			name := holdFileName(gate)
			if h, ok := readHoldIn(root, gate); ok {
				// A hold taken by this waiter's own ancestor (`--wait -- make
				// preflight`, whose preflight gates itself) admitted the work
				// this waiter is part of: it neither shuts this waiter nor is
				// replaced.
				if procsOK && machineload.Descends(snap.Procs, req.Self.PID, h.PID) {
					continue
				}
				// Above one slot a waiter whose command is not a race run judges a
				// first gate's command hold as the settle hold
				// (dcn-2610300618371321): a run admitted at one slot keeps that
				// hold until its race run starts, and judged as written it would
				// keep a raised count from reaching the runs queued behind it. The
				// running preflights are still counted against the slots from the
				// process table (machineload.Ahead.Shut). A race command's own
				// first-gate hold, taken at any count, is judged the same way: a
				// hold does not record the count it was written at, and that run
				// is counted from the process table too, so the gate never admits
				// more than the slots.
				if gate == GateTests && h.Form == HoldCommand && res.Slots > 1 && !raceCmd {
					h.Form = HoldSettle
					if settled := h.Opened.Add(WaitSettle); settled.Before(h.Until) {
						h.Until = settled
					}
				}
				// The hold the run before took in one caller's sequence, under
				// this waiter's own token, is a settle that caller has waived for
				// its own next run (WaitRequest.Sequence): it does not shut this
				// waiter, and it stays in place until this waiter takes the gate,
				// when this run's own hold replaces it (the atomic write below),
				// so every other waiter still waits it out, past a look of this
				// waiter's that does not take.
				if gate == GateNarrow && req.Narrow && req.Sequence != "" && h.Sequence == req.Sequence {
					free = append(free, gate)
					continue
				}
				if holdInForce(h, snap, args, procsOK, runs, t) || raceHoldSettling(h, res, gate, t) {
					if res.Holder == nil {
						res.Holder = &h
					}
					if !slices.Contains(shut, WaitOnLock) {
						shut = append(shut, WaitOnLock)
					}
					continue
				}
				if err := root.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
					return fmt.Errorf("%s: %w", abcdhome.Display(name), err)
				}
			}
			free = append(free, gate)
		}
		if req.NoHold {
			free = nil
		}
		if len(shut) > 0 || !take || len(free) == 0 || stopped(req.Stop) {
			return nil
		}
		// The memory admission is written first, before the hold, so no later
		// waiter can look past this one's open inside an episode without
		// seeing it.
		if mem.admit(root, res, t, self, ancestor) {
			shut = append(shut, WaitOnMemory)
			return nil
		}
		own := WaitHolder{PID: req.Self.PID, Opened: t, Until: t.Add(WaitSettle), Form: HoldSettle, Gate: res.Gate, Dir: req.Dir, Server: req.server}
		if req.Narrow {
			own.Until, own.Sequence = t.Add(WaitNarrowSettle), req.Sequence
		}
		if s, ok := procStart(snap, req.Self.PID, t); ok {
			own.StartUnix = s
			// The command form rests on its holder's life, so it needs the
			// holder's start time to be proven later; without one it takes the
			// plain form's bounded hold instead. Above one slot a command that
			// is not a race run (a whole preflight, `--wait -- make preflight`)
			// takes the settle hold, as the plain first gate inside a preflight
			// did: the units running past the gate are counted from the process
			// table (machineload.Ahead.Shut), and a command hold would keep the
			// account's next slot shut until this run reached its race stage.
			if req.Command && !req.Narrow && (res.Slots <= 1 || raceCmd) {
				own.Until, own.Form = t.Add(WaitCommandCap), HoldCommand
			}
		}
		// The checkout is only for naming the holder: a record past
		// maxHoldBytes reads as no hold at all, which would admit a second
		// holder, so a checkout too long for the record, as written with its
		// escapes, is left out of it.
		probe := own
		probe.Gate = GateTests // the longer gate name, so every gate's record fits
		if raw, err := json.Marshal(probe); err == nil && len(raw)+1 > maxHoldBytes {
			own.Dir = ""
		}
		for _, gate := range free {
			rec := own
			rec.Gate = gate
			raw, err := json.Marshal(rec)
			if err != nil {
				return err
			}
			if err := fsutil.WriteFileAtomicInRoot(root, holdFileName(gate), append(raw, '\n'), abcdhome.FileMode); err != nil {
				return fmt.Errorf("%s: %w", abcdhome.Display(holdFileName(gate)), err)
			}
		}
		res.Hold, res.HoldGates = &own, free
		return nil
	})
	switch {
	case errors.Is(err, fsutil.ErrLockContention):
		shut = append(shut, WaitOnLock)
	case errors.Is(err, fsutil.ErrLockPathUnsafe):
		return nil, false, crossedLook{}, fmt.Errorf("the hold's lock %s is not a regular file (a symlink, or something else), so it is refused; remove it, and the next wait creates it afresh",
			abcdhome.Display(waitLockFileName))
	case err != nil:
		return nil, false, crossedLook{}, fmt.Errorf("the hold could not be judged or written: %w", err)
	}
	// A look that could not read the table, or the hold (another waiter had
	// the flock), cannot judge the holder's tree: the watch keeps its
	// baseline, and the verdict of the last look that could stands, so a
	// passing unreadable look neither clears a quiet nor says it again.
	if procsOK && err == nil {
		res.Quiet = judgeHolder(&watch.quiet, res.Holder, snap, req.Self, args, t)
		// A unit that takes no slot (above one, a preflight parked at its own
		// race gate, running nothing) is not holding anything, so it is never
		// named as a holder.
		slots := ahead.TakingSlots(res.Slots).Busy
		if req.Race {
			slots = racing
		}
		if req.Narrow {
			slots = narrowRunning
		}
		res.Holders = measureHolders(watch, res.Holder, slots, snap, req.Self, args, t)
		if req.Race {
			queue := slices.Concat(racing, raceAhead)
			slices.Sort(queue)
			queue = slices.Compact(queue)
			res.Progress = raceQueueProgress(shut, res.Holders, res.Holder, queue, watch.raceQueue, watch.raceSeen)
			watch.raceQueue, watch.raceSeen = queue, true
		}
	}
	if len(crossed) > 0 && (len(shut) == 0 || (crossedShut && slices.Equal(shut, []string{WaitOnWaiter}))) {
		crossedOnly = crossedLook{n: len(crossed), crossed: crossed, queued: queued}
	}
	if len(shut) > 0 || !take {
		return shut, false, crossedOnly, nil
	}
	res.Status = WaitOpen
	return nil, true, crossedOnly, nil
}

// raceQueueProgress judges one readable look at the race gate: whether the
// race queue holds the gate shut and is progressing, which pauses the race
// gate's clock (see the race gate's timeout above). shut is what held the gate
// shut, holders the holders ahead as this look measured them, holder the hold
// in force, queue the race runs and race waiters ahead, sorted, and prev the
// queue at the previous readable look, which seen says there was.
func raceQueueProgress(shut []string, holders []GateHolder, holder *WaitHolder, queue, prev []int, seen bool) bool {
	if !slices.Contains(shut, WaitOnRaceRun) && !slices.Contains(shut, WaitOnWaiter) && !slices.Contains(shut, WaitOnLock) {
		return false
	}
	if seen && !slices.Equal(queue, prev) {
		return true
	}
	if slices.ContainsFunc(holders, func(h GateHolder) bool { return !h.Measured || !h.Quiet }) {
		return true
	}
	return holder != nil && holder.Form == HoldSettle && slices.Contains(shut, WaitOnLock)
}

// holdInForce judges a hold at time t against the snapshot. Past its Until it
// has lapsed. A settle hold is otherwise in force. A command hold is in force
// while its holder is alive as the same process (its pid in the table with the
// start time the record carries), its command is not a records-only preflight,
// which holds no whole run's place (machineload.RecordsOnlyWaiter, read from
// args), and it has not started its own race run; a table that could not be
// read cannot disprove the holder, so the hold stands until its Until.
func holdInForce(h WaitHolder, snap machineload.Snapshot, args map[int][]string, procsOK bool, runs []int, t time.Time) bool {
	if !t.Before(h.Until) {
		return false
	}
	if h.Form != HoldCommand {
		return true
	}
	if !procsOK {
		return true
	}
	start, ok := procStart(snap, h.PID, t)
	if !ok || h.StartUnix == 0 || start-h.StartUnix > holdStartSlack || h.StartUnix-start > holdStartSlack {
		return false
	}
	if machineload.RecordsOnlyWaiter(snap, args, h.PID) {
		return false
	}
	for _, r := range runs {
		if machineload.Descends(snap.Procs, r, h.PID) {
			return false
		}
	}
	return true
}

// procStart is pid's start time in Unix seconds, from its age in the snapshot
// read at t.
func procStart(snap machineload.Snapshot, pid int, t time.Time) (int64, bool) {
	if !snap.HasProcs {
		return 0, false
	}
	for _, p := range snap.Procs {
		if p.PID == pid {
			return t.Add(-p.Age).Unix(), true
		}
	}
	return 0, false
}

// readHoldIn reads gate's hold record through root. A record that is absent,
// not a regular file, too large or unreadable holds nothing, and is replaced by
// the next hold taken. A record is its file's gate's, whatever it says.
func readHoldIn(root *os.Root, gate string) (WaitHolder, bool) {
	name := holdFileName(gate)
	fi, err := root.Lstat(name)
	if err != nil || !fi.Mode().IsRegular() {
		return WaitHolder{}, false
	}
	f, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return WaitHolder{}, false
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxHoldBytes+1))
	if err != nil || len(raw) > maxHoldBytes {
		return WaitHolder{}, false
	}
	var h WaitHolder
	if json.Unmarshal(raw, &h) != nil || h.PID <= 0 || (h.Form != HoldSettle && h.Form != HoldCommand) {
		return WaitHolder{}, false
	}
	h.Gate = gate
	return h, true
}

// ReleaseWaitHold removes the hold h wherever it is still the record in
// force: the command form calls it when its command exits. A hold another
// waiter has since taken is left alone.
func ReleaseWaitHold(home string, h WaitHolder) error {
	// The whole run's marker goes with the hold: its command has ended. A
	// marker left behind counts for nothing once its process is gone, and
	// the next whole run's write sweeps it.
	removeWholeRunMarker(home, h.PID, h.StartUnix)
	root, err := fsutil.OpenHomeScope(home, abcdhome.Rel())
	if err != nil {
		return err
	}
	defer root.Close()
	return releaseHoldIn(root, h)
}

// releaseHoldIn removes the hold h through root from each gate's record that
// is still h, whatever gate h names: one wait may hold more than one gate.
func releaseHoldIn(root *os.Root, h WaitHolder) error {
	return fsutil.WithFileLockIn(root, waitLockFileName, waitLockTimeout, func() error {
		for _, gate := range []string{GateTests, GateRace} {
			cur, ok := readHoldIn(root, gate)
			if !ok || cur.PID != h.PID || cur.StartUnix != h.StartUnix || !cur.Opened.Equal(h.Opened) {
				continue
			}
			if err := root.Remove(holdFileName(gate)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		return nil
	})
}

// PreflightParallelism is the -p `make preflight` gives its test and race
// stages (cmd/test-parallelism prints it), derived from the online cores and
// the one-minute load as they are when the stage starts, the cores divided
// among the preflights the person's count admits at once
// (machineload.GoTestParallelism, PersonPreflightSlots, never the run-lowered
// preflightSlots, which would give runs already going more of the machine as
// it fell). On a CI runner the machine
// is not read and go's own default, GOMAXPROCS, stands, as it does when the
// machine cannot be read.
func PreflightParallelism(getenv func(string) string, read func() (machineload.Snapshot, error), slots int) int {
	if getenv == nil {
		getenv = os.Getenv
	}
	if read == nil {
		read = machineload.Read
	}
	if _, ci := cienv.Runner(getenv); ci {
		return runtime.GOMAXPROCS(0)
	}
	snap, err := read()
	if !snap.HasLoad || (err != nil && errors.Is(err, machineload.ErrUnsupported)) {
		return runtime.GOMAXPROCS(0)
	}
	return machineload.GoTestParallelism(snap, slots)
}

// PreflightTimeout is the -timeout `make preflight` gives each package of its
// test and race stages (cmd/test-parallelism -timeout prints it): base scaled
// with the one-minute load as the stage starts (machineload.GoTestTimeout). On
// a CI runner the machine is not read and base stands, as it does when the
// machine cannot be read.
func PreflightTimeout(getenv func(string) string, read func() (machineload.Snapshot, error), base time.Duration) time.Duration {
	if getenv == nil {
		getenv = os.Getenv
	}
	if read == nil {
		read = machineload.Read
	}
	if _, ci := cienv.Runner(getenv); ci {
		return base
	}
	snap, err := read()
	if !snap.HasLoad || (err != nil && errors.Is(err, machineload.ErrUnsupported)) {
		return base
	}
	return machineload.GoTestTimeout(snap, base)
}

// The whole-run marker (the away mode's live work, autonomy's livework.go).
// While the person is away, the stop check holds an unchanged set of owed
// items to two wakes in a row, which is wrong for an item whose next step is
// its preflight, queued at this gate or running for an hour. Every full
// preflight (a records-only preflight waits at no whole-run gate and writes no marker)
// runs its whole run through this waiter's command form, which lives until
// its command exits and knows its checkout and its command, so that waiter
// records itself: ~/.abcd.noindex/whole-runs/<pid>.json, written
// at its first reading of the process table that holds it and removed when
// its command ends (WaitResult.EndMark, and ReleaseWaitHold for the command
// hold) or when the wait does not open. The marker names the checkout, the
// commit the checkout's HEAD was at when it was written, and that the
// command is the preflight's stages; a reader counts it only for that
// commit. That commit is the HEAD at the waiter's first reading, which can be
// hours before the stages start, so the marker says the run was queued or
// started at that commit: the commit the stages test is not known, and a
// commit made while the run is queued leaves the run uncounted. Its start time is measured back
// from the moment the table read began, as sessionname.Table measures a
// host's, so it is early by up to the read's length and never late, and that
// length is recorded as its slack, which widens the start-time tolerance on
// that side. A marker left behind by a waiter killed is swept by the next
// whole run's write, and counts for nothing meanwhile: a reader takes a
// marker only for a live abcd process of its own account whose start time
// matches. The marker is the waiter's word about itself: it does not say
// whether the run is queued or running, and a process of this account can
// write one and run under abcd's name. That the marker proves a run of
// abcd's own gate is a must nothing enforces: the proof holds against other
// accounts and stale state, not against this account's own agent.
//
// A marker that cannot be written is said in WaitResult.MarkNote, and at the
// look that tried to write it through WaitRequest.OnMarkNote, which the
// command form prints on standard error, and the wait goes on: the marker
// never fails a preflight and can delay its first look by up to the HEAD
// read's bound (wholeRunHeadTimeout). Only the preflight's stages write one
// (machineload.IsPreflightStagesCommand, the Makefile's exact shape); another
// whole-form command writes none and says nothing.

// WholeRunsLeaf is the markers' folder under abcd's home.
const WholeRunsLeaf = "whole-runs"

// WholeRunKind is the kind a whole run's marker carries; a reader counts no
// other.
const WholeRunKind = "whole"

// wholeRunSchema is the marker's schema version: 2 added the commit, that the
// command is the preflight, and the start's slack.
const wholeRunSchema = 2

// maxWholeRunMarkerBytes bounds one marker's read and write.
const maxWholeRunMarkerBytes = 4 << 10

// MaxWholeRunMarkers bounds how many folder entries one read or sweep looks
// at: a machine runs a handful of whole runs at once. It bounds the look, not
// the folder: past it a marker may go unread, which counts its run as not
// live, today's rule. Two kinds of file the sweep leaves can take up those
// entries: a later build's marker (a higher schema version), which this build
// never removes whatever its pid, and a refused file named for a pid the
// reading holds, which stays while that pid lives. Both fail safe: the reader
// counts neither, and a marker crowded out falls back to the two-wake rule.
const MaxWholeRunMarkers = 256

// maxWholeRunSlack bounds a marker's recorded slack: sessionname caps a
// reading's slack lower still.
const maxWholeRunSlack = time.Minute

// wholeRunHeadTimeout bounds the one git read of the checkout's HEAD.
const wholeRunHeadTimeout = 10 * time.Second

// wholeRunLaterAllowance is how much later than a sweeper's reading a
// marker's Began may be and still be left as written after that reading: it
// covers the process read's length (bounded by the read's own timeout,
// machineload's psTimeout where ps is run) and the HEAD read
// (wholeRunHeadTimeout) that come between a reading and the sweep, with room
// to spare. A marker dated later still is judged as an old one.
const wholeRunLaterAllowance = 5 * time.Minute

// WholeRunMarker is one whole run's record of itself.
type WholeRunMarker struct {
	SchemaVersion int `json:"schema_version"`
	// PID is the waiter's process id, and the file's name.
	PID int `json:"pid"`
	// StartUnix is its start time in Unix seconds, measured back from the
	// moment the table read that held it began.
	StartUnix int64 `json:"start_unix"`
	// StartSlack is how far StartUnix may be early: that read's length
	// (sessionname.Host.Slack).
	StartSlack time.Duration `json:"start_slack"`
	// Dir is the checkout it runs in (WaitRequest.Dir), absolute and clean.
	Dir string `json:"dir"`
	// Head is the commit Dir's HEAD was at when the marker was written, a
	// full object name.
	Head string `json:"head"`
	// Preflight says the waiter's command is the preflight's stages
	// (machineload.IsPreflightStagesCommand), the only command that writes a
	// marker; a reader counts only a marker that says so, and refuses one
	// without the field.
	Preflight *bool `json:"preflight"`
	// Kind is WholeRunKind.
	Kind string `json:"kind"`
	// Began is when the marker was written.
	Began time.Time `json:"began"`
}

// valid reports whether m is a marker of the shape a writer writes, under the
// file name leaf.
func (m WholeRunMarker) valid(leaf string) bool {
	return m.SchemaVersion == wholeRunSchema && m.PID > 1 && leaf == strconv.Itoa(m.PID)+".json" &&
		m.StartUnix > 0 && m.StartSlack >= 0 && m.StartSlack <= maxWholeRunSlack && m.Kind == WholeRunKind &&
		filepath.IsAbs(m.Dir) && filepath.Clean(m.Dir) == m.Dir && gitutil.IsFullSHA(m.Head) && m.Preflight != nil &&
		!m.Began.IsZero()
}

// host is m's process as sessionname judges one.
func (m WholeRunMarker) host() sessionname.Host {
	return sessionname.Host{PID: m.PID, StartUnix: m.StartUnix, Slack: m.StartSlack}
}

// wholeRunMark is one wait's marker as it is written and ended.
type wholeRunMark struct {
	home     string
	pid      int
	dir      string
	readHead func(dir string) (string, error)
	now      func() time.Time
	res      *WaitResult
	onNote   func(string)
	// tried is set once a write was made or failed: a wait writes at most once.
	tried bool
	start int64
	slack time.Duration
}

// reading wraps the wait's machine reader: the first reading that holds this
// waiter writes its marker, after which the reader is read as before. The
// moment the read began, and its length, are the reading's (sessionname.Table).
func (m *wholeRunMark) reading(read func() (machineload.Snapshot, error)) func() (machineload.Snapshot, error) {
	return func() (machineload.Snapshot, error) {
		before := m.now()
		snap, err := read()
		tab := sessionname.Table{Procs: snap.Procs, ReadAt: before, Took: m.now().Sub(before), BootID: snap.BootID}
		if !m.tried {
			if start, ok := procStart(snap, m.pid, before); ok {
				m.tried = true
				slack := min(max(tab.Took, 0), maxWholeRunSlack)
				if werr := m.write(snap, tab, start, slack); werr != nil {
					m.res.MarkNote = fmt.Sprintf("the whole run's marker %s could not be written (%s), so the away mode's stop check cannot see this run; the run goes on",
						abcdhome.Display(WholeRunsLeaf, strconv.Itoa(m.pid)+".json"), termsafe.CleanProseLine(fsutil.RedactHome(werr.Error()), 256))
					if m.onNote != nil {
						m.onNote(m.res.MarkNote)
					}
				} else {
					m.start, m.slack = start, slack
				}
			}
		}
		return snap, err
	}
}

// write sweeps the markers the reading tab shows ended, then writes this
// waiter's, through a folder walked as a reader of it walks it, so a writer
// never writes where its reader would refuse to read.
func (m *wholeRunMark) write(snap machineload.Snapshot, tab sessionname.Table, start int64, slack time.Duration) error {
	dir := m.dir
	if !filepath.IsAbs(dir) {
		return errors.New("the checkout is not an absolute path")
	}
	head, err := m.readHead(filepath.Clean(dir))
	if err != nil {
		return fmt.Errorf("the checkout's HEAD was not read: %w", err)
	}
	if !gitutil.IsFullSHA(head) {
		return errors.New("the checkout's HEAD is not a commit")
	}
	preflight := true
	rec := WholeRunMarker{SchemaVersion: wholeRunSchema, PID: m.pid, StartUnix: start, StartSlack: slack, Dir: filepath.Clean(dir),
		Head: head, Preflight: &preflight, Kind: WholeRunKind, Began: m.now().UTC()}
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	if len(raw)+1 > maxWholeRunMarkerBytes {
		return fmt.Errorf("the checkout's path is too long for a marker of %d bytes", maxWholeRunMarkerBytes)
	}
	root, err := fsutil.EnsureHomeDeclarationScope(m.home, abcdhome.Rel(WholeRunsLeaf), abcdhome.DirMode)
	if err != nil {
		return err
	}
	defer root.Close()
	if snap.HasProcs {
		sweepWholeRunMarkers(root, tab)
	}
	return fsutil.WriteFileAtomicInRoot(root, strconv.Itoa(m.pid)+".json", append(raw, '\n'), abcdhome.FileMode)
}

// end removes this wait's marker, when it wrote one. It may be called more
// than once.
func (m *wholeRunMark) end() {
	if m.start != 0 {
		removeWholeRunMarker(m.home, m.pid, m.start)
	}
}

// readCheckoutHead is the commit dir's HEAD is at, under its own bound: the
// waiter runs on no caller's deadline.
func readCheckoutHead(dir string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), wholeRunHeadTimeout)
	defer cancel()
	out, err := gitutil.RunLimitedContext(ctx, dir, 4096, "rev-parse", "--verify", "--quiet", "HEAD^{commit}", "--")
	return strings.TrimSpace(out), err
}

// sweepWholeRunMarkers removes each marker in root whose run tab, one reading
// of the table, shows ended: one whose pid tab does not hold with the start
// time it names (sessionname.Table.Alive, within the start tolerance widened
// by each reading's slack). A marker written after tab's read began is left,
// whatever tab holds, since its waiter may have started after the read; one
// dated later than the read by more than wholeRunLaterAllowance is judged as
// an old one, so a date in the future cannot keep it. A file named as a
// marker that a reader would refuse (it does not parse, or is not of the
// marker's shape) is removed, so such files cannot fill the entries a look
// takes in, unless it is a later build's marker (it parses as JSON with a
// higher schema version, which that build sweeps) or the pid its name gives
// is in tab: checkouts on one machine run different builds, and neither
// removes a live marker whose pid the reading holds. Those two kinds stay
// unswept (see MaxWholeRunMarkers).
func sweepWholeRunMarkers(root *os.Root, tab sessionname.Table) {
	held := make(map[int]bool, len(tab.Procs))
	for _, p := range tab.Procs {
		held[p.PID] = true
	}
	for _, leaf := range wholeRunLeaves(root) {
		raw, err := fsutil.ReadGuardedInRoot(root, leaf, maxWholeRunMarkerBytes)
		var mk WholeRunMarker
		if err != nil || jsonstrict.Decode(raw, &mk) != nil || !mk.valid(leaf) {
			if pid, _ := strconv.Atoi(strings.TrimSuffix(leaf, ".json")); held[pid] || (err == nil && laterSchema(raw)) {
				continue
			}
			_ = root.Remove(leaf)
			continue
		}
		later := !mk.Began.Before(tab.ReadAt) && !mk.Began.After(tab.ReadAt.Add(wholeRunLaterAllowance))
		if later || tab.Alive(mk.host()) {
			continue
		}
		_ = root.Remove(leaf)
	}
}

// laterSchema reports whether raw parses as a JSON object whose
// schema_version is higher than wholeRunSchema: a marker a later build wrote.
func laterSchema(raw []byte) bool {
	var v struct {
		SchemaVersion int `json:"schema_version"`
	}
	return json.Unmarshal(raw, &v) == nil && v.SchemaVersion > wholeRunSchema
}

// removeWholeRunMarker removes pid's marker when it names start (within
// holdStartSlack, widened by the marker's own slack): a marker a later
// process of the same pid wrote is left. It reports nothing: a marker left
// behind counts for nothing once its process is gone.
func removeWholeRunMarker(home string, pid int, start int64) {
	if pid <= 1 || home == "" {
		return
	}
	if _, err := os.Lstat(abcdhome.Path(home, WholeRunsLeaf)); err != nil {
		return
	}
	root, err := fsutil.OpenHomeScope(home, abcdhome.Rel(WholeRunsLeaf))
	if err != nil {
		return
	}
	defer root.Close()
	leaf := strconv.Itoa(pid) + ".json"
	raw, err := fsutil.ReadGuardedInRoot(root, leaf, maxWholeRunMarkerBytes)
	if err != nil {
		return
	}
	var mk WholeRunMarker
	if json.Unmarshal(raw, &mk) != nil || mk.PID != pid {
		return
	}
	tol := holdStartSlack + int64((min(max(mk.StartSlack, 0), maxWholeRunSlack)+time.Second-1)/time.Second)
	if start != 0 && (mk.StartUnix-start > tol || start-mk.StartUnix > tol) {
		return
	}
	_ = root.Remove(leaf)
}

// wholeRunLeaves are the regular-file names in root shaped as a marker's,
// at most MaxWholeRunMarkers of the folder's entries looked at: the cap
// bounds the look, not the folder.
func wholeRunLeaves(root *os.Root) []string {
	f, err := root.Open(".")
	if err != nil {
		return nil
	}
	entries, _ := f.ReadDir(MaxWholeRunMarkers)
	f.Close()
	var out []string
	for _, e := range entries {
		name := e.Name()
		digits, ok := strings.CutSuffix(name, ".json")
		if !e.Type().IsRegular() || !ok || digits == "" || len(digits) > 10 || strings.Trim(digits, "0123456789") != "" || digits[0] == '0' {
			continue
		}
		out = append(out, name)
	}
	return out
}

// ReadWholeRunMarkers reads the whole runs' markers under home, untrusted:
// the folder is walked as a declaration's is (a symlinked level, or one
// another account owns or every account can write, is refused with an
// error), each file must be a regular file this account alone owns and can
// write, at most maxWholeRunMarkerBytes, exactly one JSON document of the
// marker's shape with no unknown or repeated field, named for its own pid,
// of the whole kind, with an absolute clean checkout, a full commit, whether
// its command is the preflight, and a slack within its bound; one that is not
// counts for nothing. An absent folder is none. It reads no process: whether
// a marker's process is live, and this account's, is the caller's to judge.
// It looks at MaxWholeRunMarkers entries, which two kinds of file the sweep
// leaves can fill: a later build's marker and a refused file named for a pid
// the reading holds. A marker past the look counts its run as not live.
func ReadWholeRunMarkers(home string) ([]WholeRunMarker, error) {
	if home == "" || !filepath.IsAbs(home) {
		return nil, errors.New("there is no home folder to read the whole runs' markers from")
	}
	if _, err := os.Lstat(abcdhome.Path(home, WholeRunsLeaf)); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	root, err := fsutil.OpenHomeDeclarationScope(home, abcdhome.Rel(WholeRunsLeaf))
	if err != nil {
		return nil, fmt.Errorf("the whole runs' markers %s were not read: %w", abcdhome.Display(WholeRunsLeaf), err)
	}
	defer root.Close()
	var out []WholeRunMarker
	for _, leaf := range wholeRunLeaves(root) {
		raw, refusal, err := fsutil.ReadHomeDeclarationDenyingIn(root, home, abcdhome.Rel(WholeRunsLeaf, leaf), maxWholeRunMarkerBytes, 0)
		if err != nil || refusal != fsutil.DeclarationOK {
			continue
		}
		var mk WholeRunMarker
		if jsonstrict.Decode(raw, &mk) != nil || !mk.valid(leaf) {
			continue
		}
		out = append(out, mk)
	}
	return out, nil
}
