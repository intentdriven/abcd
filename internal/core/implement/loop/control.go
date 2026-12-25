package loop

// control.go is what a run records about who drives it, beside its state
// (itd-2611041549461012, spc-2611041706004822): the live driver, each in-flight
// launch with its route, and the stop that halted the run. A coordinator that
// dies leaves these for the next session to read. They live in a file of their
// own under the run's directory, written under the run's lock, so the state's
// schema does not move for them and an abcd that predates them reads the run
// as it always did.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/occupancy"
	"github.com/intentdriven/abcd/internal/core/runstop"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
)

const (
	// ControlFileName is the record, under the run's directory.
	ControlFileName = "control.json"
	controlVersion  = 1
	// maxControlBytes bounds a read of it: a driver, a stop naming each lane and
	// a launch per await.
	maxControlBytes = 1 << 20
	// StageDriver is the refusal stage and the record's stage for the driver.
	StageDriver = "driver"
	// runCheckoutsFile lists, in abcd's home, the checkouts a driver worked in,
	// which is how a listing finds a repository other than its own.
	runCheckoutsFile     = "run-checkouts"
	maxRunCheckoutsBytes = 256 << 10
)

// LiveDriver is the process driving a run: the host session a step runs under,
// or the plain terminal's own.
type LiveDriver struct {
	// Session is the host session's id where the session-start hook recorded
	// one; "" for a plain terminal.
	Session   string `json:"session,omitempty"`
	PID       int    `json:"pid"`
	StartUnix int64  `json:"start_unix"`
	SlackMS   int64  `json:"slack_ms,omitempty"`
	// StartTicks is the process's start on the boot clock where the process table
	// gives one (sessionname.Host.StartTicks), which a later reading judges it by; 0
	// where the table gave none, and in a record written before it was kept.
	StartTicks int64 `json:"start_ticks,omitempty"`
	// BootID names the boot StartTicks counts from (sessionname.Host.BootID): a
	// later reading judges the driver by StartTicks only where it names the same
	// boot. "" where the table gave none, and in a record written before it was kept.
	BootID string    `json:"boot_id,omitempty"`
	At     time.Time `json:"at"`
}

func (d LiveDriver) host() sessionname.Host {
	return sessionname.Host{PID: d.PID, StartUnix: d.StartUnix, Slack: time.Duration(d.SlackMS) * time.Millisecond, StartTicks: d.StartTicks, BootID: d.BootID}
}

// Launch is one in-flight launch: an agent a step started through a runner, the
// route it runs on, and the process that started it. It stands while the await
// names the same runner claim; a launch's own process is what says it is alive.
type Launch struct {
	Lane      string `json:"lane"`
	Role      string `json:"role"`
	Runner    string `json:"runner"`
	Route     string `json:"route,omitempty"`
	Session   string `json:"session"`
	PID       int    `json:"pid,omitempty"`
	StartUnix int64  `json:"start_unix,omitempty"`
	SlackMS   int64  `json:"slack_ms,omitempty"`
	// StartTicks is the process's start on the boot clock, as a driver's is kept
	// (LiveDriver.StartTicks), and the boot it counts from (LiveDriver.BootID).
	StartTicks int64     `json:"start_ticks,omitempty"`
	BootID     string    `json:"boot_id,omitempty"`
	At         time.Time `json:"at"`
}

func (l Launch) host() sessionname.Host {
	return sessionname.Host{PID: l.PID, StartUnix: l.StartUnix, Slack: time.Duration(l.SlackMS) * time.Millisecond, StartTicks: l.StartTicks, BootID: l.BootID}
}

// RunStop is the stop a run took: who set it and when, what is left of the
// halting, and what each lane left once it settled.
type RunStop struct {
	SetBy   string    `json:"set_by"`
	SetAt   time.Time `json:"set_at"`
	NotedAt time.Time `json:"noted_at"`
	// HaltedAt is when the last lane settled and the claims were let go; nil
	// while an agent is still in its call.
	HaltedAt *time.Time `json:"halted_at,omitempty"`
	// Released says what became of the run's reservation.
	Released string     `json:"released,omitempty"`
	Left     []StopLeft `json:"left,omitempty"`
	// FromFile says the stop was read from a stop file, which a lift removes; a
	// signal's stop has none, and stays until a take-over.
	FromFile bool `json:"from_file,omitempty"`
	// PageFailed says why the day's page could not be written, "" when it could.
	PageFailed string `json:"page_failed,omitempty"`
}

// StopLeft is what the stop left in one lane.
type StopLeft struct {
	Lane  string `json:"lane"`
	Stage Stage  `json:"stage"`
	// Settled is false while the lane's agent is still in its call.
	Settled bool `json:"settled"`
	// Aside is where its uncommitted work was saved, and Files how many files
	// that holds.
	Aside string `json:"aside,omitempty"`
	Files int    `json:"files,omitempty"`
	// Note says anything else: a receipt collected, an agent lost, work that
	// could not be saved.
	Note string `json:"note,omitempty"`
	// ArmedPR is the pull request armed before the stop, which the forge can still merge
	// under it, 0 when there is none.
	ArmedPR int `json:"armed_pr,omitempty"`
}

// control is the file's whole shape.
type control struct {
	SchemaVersion int         `json:"schema_version"`
	Driver        *LiveDriver `json:"driver,omitempty"`
	Launches      []Launch    `json:"launches,omitempty"`
	Stop          *RunStop    `json:"stop,omitempty"`
	// Shared is the shared folder the run started under (runstop.Pin).
	Shared *runstop.Pin `json:"shared,omitempty"`
}

func controlRel(runID string) string { return runRel(runID) + "/" + ControlFileName }

// removingControl is what a remedy says of removing a control record that cannot be
// read. A run with no record reads as one that names nothing (readControl), so the
// remedy for a record that does not read is to restore it, and a remedy that names
// removing it says what the run then reads as and when that is safe.
const removingControl = "Removing it instead makes the run read as one that names no driver, no stop's mark and no folder its stop is read from, " +
	"so remove it only once no session or drive is at work on the run and no stop is meant to hold it"

// controlRemedy is the remedy for a control record that cannot be read.
const controlRemedy = "the loop is the file's only writer; restore it as the loop last wrote it. " + removingControl

// readControl reads the run's control record; a run with none has an empty one.
func readControl(root *os.Root, runID string) (control, error) {
	rel := controlRel(runID)
	data, err := localtier.ReadInRoot(root, rel, maxControlBytes)
	if rf := tierRefusal("state", "", err); rf != nil {
		return control{}, rf
	}
	if errors.Is(err, fs.ErrNotExist) {
		return control{SchemaVersion: controlVersion}, nil
	}
	if err != nil {
		return control{}, refuse("state", "", "", fmt.Sprintf("%s cannot be read: %s", rel, fsutil.RedactHome(err.Error())), controlRemedy)
	}
	var c control
	if err := json.Unmarshal(data, &c); err != nil || c.SchemaVersion != controlVersion {
		return control{}, refuse("state", "", "", rel+" does not parse as this abcd's control record", controlRemedy)
	}
	return c, nil
}

// writeControl replaces the record whole; the caller holds the run's lock.
func writeControl(root *os.Root, runID string, c control) error {
	c.SchemaVersion = controlVersion
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	rel := controlRel(runID)
	if err := fsutil.WriteFileAtomicInRoot(root, rel, append(data, '\n'), filePerm); err != nil {
		return fmt.Errorf("writing %s: %w", rel, err)
	}
	return nil
}

// readProcs reads the machine's process table; a test stands one in.
var readProcs = func() (sessionname.Table, error) { return sessionname.Live().ReadTable() }

// hereFrom is the process a host walk starts from; a test stands one in.
var hereFrom = os.Getppid

// procOf is the table's reading of pid, as a Host a later read can judge; ok is
// false when the table does not hold it. The reading is the table's own
// (sessionname.Table.HostOf), so it holds all a later read judges it by.
func procOf(tab sessionname.Table, pid int) (sessionname.Host, bool) {
	return tab.HostOf(pid)
}

// ClaimDriver is the one call a driver makes before it steps a run: it records
// the host process this call runs under as the run's live driver, and refuses at
// exit 3 while another driver's process is alive (iss-2611022247128872). One gone
// is replaced, with an entry in the run's record, and so, for a drive's claim, is the
// process the drive's shell runs under where only shells run beneath it besides the
// drive, what it runs under and what it started (startedUnder). A table that cannot be
// read claims nothing and refuses nothing: a step is never stopped by the machine's
// process listing. A walk that names no host is a loop its session left behind
// (iss-2611022247128872): it claims nothing, and backs off from a live driver.
// Under a stop it claims nothing either: the stop is settled by the driver the run's
// agents ran under, and the move that follows gets the stop's refusal. Nor does it claim
// a run a stop halted, after the lift as before it: a step cannot move that run, and a
// session that tried must not stand in the way of the take-over the run waits for. The
// same holds of a run a drive stopped on (drive_stop.go), which no step moves either.
func ClaimDriver(repoRoot, runID string, o Options) error {
	_, err := claimRun(repoRoot, runID, o)
	return err
}

// claimMade is what one claim recorded, as decided under the run's lock: the driver it
// wrote to the control record, nil where it wrote none (it claimed nothing, or the run was
// already this session's), and whether it replaced a driver it named in the run's record.
type claimMade struct {
	driver   *LiveDriver
	replaced bool
}

// claimRun is ClaimDriver, saying what the claim recorded.
func claimRun(repoRoot, runID string, o Options) (claimMade, error) {
	c, err := runControl(repoRoot, runID)
	if err != nil {
		return claimMade{}, err
	}
	if driveStopped(runID) {
		return claimMade{}, nil
	}
	if o.stopRead(c.Shared).Stop != nil || (c.Stop != nil && (!c.Stop.FromFile || c.Stop.HaltedAt != nil)) {
		if _, err := stopCheck(repoRoot, runID, DefaultStages(), o); err != nil {
			if _, refused := AsRefusal(err); !refused {
				return claimMade{}, err
			}
		}
		return claimMade{}, nil
	}
	made, err := claimDriverMade(repoRoot, runID, o, false)
	if r, ok := AsRefusal(err); ok && r.driverUnjudged {
		// A step is never stopped by the machine's process listing: a driver its claim
		// could not judge stays the run's driver, and the step claims nothing.
		return claimMade{}, nil
	}
	return made, err
}

// driverUnjudged is the refusal of a claim over d, the run's recorded driver, where no
// reading of the process table judged it, for why none did and what the failed read
// said: the claim recorded nothing. The remedy is the claim's own; a caller that stops
// on it names its own way on.
func driverUnjudged(runID string, d LiveDriver, why string, tableErr error) *Refusal {
	return unjudged(why, driverName(d)+" still drives "+runID, tableErr)
}

// controlUnjudged is driverUnjudged where the run's control record could not be read
// either, for controlErr, so the claim cannot say whether the run names a driver at all.
// It is not a run that names none: only a record that was read says that.
func controlUnjudged(runID string, tableErr, controlErr error) *Refusal {
	return unjudged(fmt.Sprintf("the process table could not be read, and neither could the run's control record (%s)", safeCause(refusalReason(controlErr))),
		"a driver still holds "+termsafe.Sanitize(runID), tableErr)
}

// unjudged builds the refusal driverUnjudged and controlUnjudged give.
func unjudged(why, whether string, tableErr error) *Refusal {
	r := contend(StageDriver, "", "", fmt.Sprintf("%s, so whether %s cannot be told, and nothing was changed%s", why, whether, tableSaid(tableErr)),
		"run it again once the process table can be read")
	r.driverUnjudged = true
	return r
}

// tableSaid is the clause that gives, in a refusal's reason, what the failed read of the
// process table said, which is what tells a table that did not read this once from one
// that cannot.
func tableSaid(err error) string {
	return "; the read of the process table failed with: " + safeCause(err.Error())
}

// safeCause is a failed read's own words as a refusal may carry them: the home folder
// left out, and nothing a terminal would act on.
func safeCause(said string) string {
	return termsafe.Sanitize(fsutil.RedactHome(said))
}

// openRunRoot opens a checkout's root for a read of a run's control record made without
// the run's lock (controlRead, and runControl through it); a test stands one in.
var openRunRoot = os.OpenRoot

// controlRead is the run's control record as a read made now, without the run's lock,
// finds it. A record that could not be read is never one that names nothing: an id that
// names no run, a root that cannot be opened and a record that cannot be read are each an
// error, and a root that cannot be opened is refused, its home named as ~. A run with no
// record yet is read, and names nothing (readControl).
func controlRead(repoRoot, runID string) (control, error) {
	if !ValidRunID(runID) {
		return control{}, errors.New("its id names no run")
	}
	root, err := openRunRoot(repoRoot)
	if err != nil {
		// Refused as a record that cannot be read is (readControl), and so with the
		// home left out of what the failed open said.
		return control{}, refuse("state", "", "", fmt.Sprintf("the checkout could not be opened to read the control record of run %s: %s", runID, safeCause(err.Error())),
			"make the checkout readable by this account, then run it again")
	}
	defer root.Close()
	return readControl(root, runID)
}

// hereSelf is this process; a test stands one in.
var hereSelf = os.Getpid

// selfDriver is a drive as its run's driver: its own process, since one walked up to
// from its parent would be a terminal that outlives it, or the first process under nohup.
func selfDriver(tab sessionname.Table) (sessionname.Host, string, error) {
	if h, ok := procOf(tab, hereSelf()); ok {
		return h, "", nil
	}
	return sessionname.Host{}, "", errors.New("this process is not in the process table")
}

// driverOf is the process a step's run is driven by: the nearest one above it that
// holds a session, so a program a host wraps one step in does not stand as the driver,
// and without one the host walk's answer.
func driverOf(tab sessionname.Table, from int, home string) (sessionname.Host, string, error) {
	if home != "" {
		for _, h := range sessionname.Lineage(tab, from) {
			if s := occupancy.SessionOn(home, h); s != "" {
				return h, s, nil
			}
		}
	}
	h, err := sessionname.FindHost(tab, from)
	return h, "", err
}

// claimDriver is ClaimDriver's claim, which a take-over makes directly. overHalted
// lets a live driver give way where the run, as read under the lock, is halted and the
// driver claimed before the halt: every lane has settled, so no agent is in its call,
// and an idle session does not hold it from being taken over. One that claimed since
// is a take-over at work, which holds the run as any driver does. Unlike a step's claim
// it is refused where the process table could not judge the recorded driver
// (driverUnjudged): what follows it takes the run from that driver.
func claimDriver(repoRoot, runID string, o Options, overHalted bool) error {
	_, err := claimDriverMade(repoRoot, runID, o, overHalted)
	return err
}

// claimDriverMade is claimDriver, saying what the claim recorded. A recorded driver is
// replaced only once a reading of the process table has judged it: one whose reading
// failed is not judged, so it is not taken for gone, and the claim records nothing and
// answers driverUnjudged. A take-over stops on that (takeRun) and a step goes on past it
// (claimRun). A run that names no driver has none to judge, and only its control record,
// read, says it names none: where neither the table nor the record could be read the
// answer is the same refusal (controlUnjudged).
func claimDriverMade(repoRoot, runID string, o Options, overHalted bool) (made claimMade, err error) {
	tab, err := readProcs()
	if err != nil {
		// With no table this call cannot name its own process, so it claims nothing;
		// what is left to say is whether the run names a driver nothing judged. Only
		// a control record that was read and names none says it does not: one that
		// could not be read may name a driver, which is then unjudged too.
		c, cerr := controlRead(repoRoot, runID)
		switch {
		case cerr != nil:
			return claimMade{}, controlUnjudged(runID, err, cerr)
		case c.Driver == nil:
			return claimMade{}, nil
		}
		return claimMade{}, driverUnjudged(runID, *c.Driver, "the process table could not be read", err)
	}
	home := o.stopHomeOf()
	here, marked, hostErr := o.driverHere(tab)
	session := o.Session
	if session == "" {
		session = marked
	}
	// The claim adds a line to the run's record and nothing else of its state, so
	// the file keeps the version it states (saveRecord): a claim is what lets this
	// session save it whole after.
	err = saveRecord(repoRoot, runID, func(root *os.Root, st *State) (bool, error) {
		now := o.now()
		c, err := readControl(root, runID)
		if err != nil {
			return false, err
		}
		changed := false
		if d := c.Driver; d != nil {
			// Each reading measures a start time back from itself, so two of one
			// driver differ by a second: this process is the driver when it
			// holds the id and the table says the driver is alive.
			alive := tab.Alive(d.host())
			if hostErr == nil && d.PID == here.PID && alive {
				return false, nil
			}
			if !alive {
				// The table was read before the lock, so a driver that claimed
				// since is not in it and is not gone: it is judged by a reading
				// made under the lock, and not judged where that reading fails.
				fresh, err := readProcs()
				if err != nil {
					return false, driverUnjudged(st.RunID, *d, "the process table could not be read again under the run's lock", err)
				}
				alive = fresh.Alive(d.host())
			}
			over := alive && overHalted && c.Stop != nil && c.Stop.HaltedAt != nil && !d.At.After(*c.Stop.HaltedAt)
			terminal, kept := false, terminalKept{}
			if alive && !over && hostErr == nil && o.takesFromTerminal(*d) {
				// What runs beneath the recorded driver is judged as it stands under the
				// lock: a step started while this drive waited for the lock is what is
				// looked for.
				if fresh, err := readProcs(); err != nil {
					kept = terminalKept{
						why:    "the process table could not be read again under the run's lock, so what runs beneath that process cannot be told" + tableSaid(err),
						remedy: "nothing to do: this drive reads the process table again at its next look",
					}
				} else if alive = fresh.Alive(d.host()); alive {
					terminal, kept = o.startedUnder(fresh, *d)
				}
			}
			if alive && !over && !terminal {
				reason := fmt.Sprintf("%s is driven by %s, which has been alive since it took the run at %s",
					st.RunID, driverName(*d), d.At.UTC().Format(time.RFC3339))
				remedy := "back off: only one driver steps a run; once that driver is gone, `abcd implement resume` lists what it left"
				if kept.why != "" {
					reason += "; " + kept.why
				}
				if kept.remedy != "" {
					remedy = kept.remedy
				}
				r := contend(StageDriver, "", "", reason, remedy)
				r.personAct = kept.act
				return false, r
			}
			if hostErr != nil {
				return false, nil
			}
			said := fmt.Sprintf("the driver %s is gone", driverName(*d))
			switch {
			case over:
				said = fmt.Sprintf("a stop halted the run, so its idle driver %s gave way", driverName(*d))
			case terminal:
				said = fmt.Sprintf("the recorded driver %s is the process this drive's shell runs under, and only shells run beneath it besides this drive", driverName(*d))
			}
			st.Record = append(st.Record, Entry{At: now, Stage: StageDriver,
				Note: fmt.Sprintf("%s; %s took the run", said, driverName(LiveDriver{Session: session, PID: here.PID}))})
			st.UpdatedAt = now
			changed = true
		}
		if hostErr != nil {
			return false, nil
		}
		c.Driver = &LiveDriver{Session: session, PID: here.PID, StartUnix: here.StartUnix, SlackMS: here.Slack.Milliseconds(), StartTicks: here.StartTicks, BootID: here.BootID, At: now}
		if err := writeControl(root, runID, c); err != nil {
			return false, err
		}
		d := *c.Driver
		made = claimMade{driver: &d, replaced: changed}
		if home != "" {
			noteRunCheckout(home, repoRoot)
		}
		return changed, nil
	})
	return made, err
}

// takesFromTerminal reports whether this claim may take the run from d by startedUnder:
// a drive's claim to step or take the run (driverIsSelf, not a claim in passing), over a
// recorded driver that names no session.
func (o Options) takesFromTerminal(d LiveDriver) bool {
	return o.driverIsSelf && !o.inPassing && d.Session == ""
}

// startedUnder reports whether d, the run's live recorded driver, is the process this
// drive's shell runs under, with nothing but shells beneath it besides this drive
// (iss-2611140902531015). A take-over run from a plain terminal records, through
// driverOf with no session above it, the host walk's answer: the nearest process above it
// that is not a shell or abcd, which lives as long as the drive does. tab is the table read
// under the run's lock, and the whole answer is read from it.
//
// It holds when every one of these was found: the claim is one takesFromTerminal admits;
// there is a home to read session markers from; the walk up from this process reaches the
// machine's first process; no process on that walk is named by a session marker, and no
// file in the markers' folder was passed over unread (ReadSessionOnCounted); the walk's
// answer is d (the same process id and the same start, as sessionname.SameHost compares
// two readings of a process; the caller has already found d alive in tab, so this is the
// comparison Alive made, kept so the answer stands without the caller's); and every live
// process beneath d is a shell (sessionname.IsShell), leaving out this process, the
// processes it runs under (its ancestors) and the ones it started (its descendants).
//
// What it does not establish: that the process is a terminal rather than a host that
// left no marker and has no other process beneath it. An agent a host runs inside its own
// process is not in the table, so such a host at work reads as a terminal at rest.
//
// What it waits on that a person may not expect: a process beside the drive under the
// same shell keeps it waiting for as long as that process lives, so a drive whose output
// is piped to another program, or a long-lived helper under the same terminal, keeps the
// drive from taking the run. What it does not see: a step whose shell ended after it
// claimed is re-parented away from d and is no longer beneath it in the table.
//
// Anything unsure answers false, so the drive contends: no home, a marker passed over, a
// walk cut short or that names no host, a process the table does not hold. kept, where it
// is set, says what made the drive contend for the reader to act on, with the way on the
// code accepts: for a process beneath d, ending that process (the drive's next look takes
// the run where nothing else keeps it), or ending d itself by closing the terminal the run
// was taken over from, after which any drive replaces it as a gone driver; for a marker
// passed over, removing or repairing the file, which nothing else prunes. A take-over by
// `abcd implement resume --take` is no way on: it claims through claimDriver, where a live
// driver gives way only to a halted run's take-over, and this drive's driver is live.
func (o Options) startedUnder(tab sessionname.Table, d LiveDriver) (took bool, kept terminalKept) {
	if !o.takesFromTerminal(d) {
		return false, kept
	}
	home := o.stopHomeOf()
	if home == "" {
		return false, kept
	}
	from, self := hereFrom(), hereSelf()
	walk := sessionname.Ancestors(tab, from)
	if !walk.Finished {
		return false, kept
	}
	for _, h := range walk.Hosts {
		s, passed, err := occupancy.ReadSessionOnCounted(home, h)
		if err != nil || s != "" {
			return false, kept
		}
		if passed.Count > 0 {
			folder := abcdhome.Display("occupancy")
			return false, terminalKept{
				why: fmt.Sprintf("%d file(s) in %s could not be read as session markers, so whether a session runs above this drive cannot be told",
					passed.Count, folder),
				remedy: fmt.Sprintf("remove or repair each file in %s that cannot be read as a session marker, %s first; this drive reads them again at its next look",
					folder, bounded(passed.First, maxProcNameShown)),
				act: true,
			}
		}
	}
	h, err := sessionname.FindHost(tab, from)
	if err != nil || h.PID == self || h.PID != d.PID || !sessionname.SameHost(h, d.host()) {
		return false, kept
	}
	if p, ok := besideTheDrive(tab, d.PID, self, walk); ok {
		name := bounded(p.Name, maxProcNameShown)
		return false, terminalKept{
			why: fmt.Sprintf("process %d (%s) runs beneath it besides this drive, so this drive does not take the run from it",
				p.PID, name),
			remedy: fmt.Sprintf("end process %d (%s), and this drive's next look takes the run where nothing else runs beneath it; or close the terminal the run was taken over from, so that %s (%s) ends, and start the drive from another terminal",
				p.PID, name, driverName(d), bounded(procName(tab, d.PID), maxProcNameShown)),
			act: true,
		}
	}
	return true, kept
}

// procName is the name tab gives process pid, "" where it holds none.
func procName(tab sessionname.Table, pid int) string {
	for _, p := range tab.Procs {
		if p.PID == pid {
			return p.Name
		}
	}
	return ""
}

// terminalKept is what kept a drive from taking a run from the process its shell runs
// under (startedUnder), or what it could not read under the run's lock, for the contention
// to say: why, added to its reason, and the way on, in place of its remedy. Either may be
// empty. act says the way on is the person's to take at the drive's terminal, which the
// drive's state shows as their act (Refusal.personAct).
type terminalKept struct {
	why, remedy string
	act         bool
}

// maxProcNameShown bounds a process's name in a refusal.
const maxProcNameShown = 64

// besideTheDrive is the live process of lowest id beneath driver in tab that is not a
// shell and is neither the drive (self), one of its ancestors (walk) nor one of its
// descendants; ok is false when there is none. A process whose parent links leave the
// table or do not end within the walk's bound is not beneath driver as far as tab shows.
func besideTheDrive(tab sessionname.Table, driver, self int, walk sessionname.Ancestry) (machineload.Proc, bool) {
	parent := make(map[int]int, len(tab.Procs))
	for _, p := range tab.Procs {
		parent[p.PID] = p.PPID
	}
	above := make(map[int]bool, len(walk.Hosts))
	for _, h := range walk.Hosts {
		above[h.PID] = true
	}
	var found machineload.Proc
	ok := false
	for _, p := range tab.Procs {
		if p.PID == self || above[p.PID] || sessionname.IsShell(p.Name) || (ok && p.PID > found.PID) {
			continue
		}
		pid := p.PPID
		for range maxBesideWalk {
			if pid == self || pid <= 1 {
				break
			}
			if pid == driver {
				found, ok = p, true
				break
			}
			next, held := parent[pid]
			if !held {
				break
			}
			pid = next
		}
	}
	return found, ok
}

// maxBesideWalk bounds one process's walk up to the recorded driver, as the host walk is
// bounded: a table whose parent links loop would otherwise never end it.
const maxBesideWalk = 64

// driverHere is the process this call would claim a run as: a drive's own, or the host
// a step runs under (driverOf).
func (o Options) driverHere(tab sessionname.Table) (sessionname.Host, string, error) {
	if o.driverIsSelf {
		return selfDriver(tab)
	}
	return driverOf(tab, hereFrom(), o.stopHomeOf())
}

// wholeSave is the right to replace one run's state file whole (iss-2611110933196955).
// A whole save writes the file at this abcd's version, and an abcd refuses a file above
// its own, so a save over a file that states another version raises the run out of its
// driver's reach. storeState, the state file's one writer, refuses such a file unless it
// is handed the right for that run and that stated version, and mayWholeSave alone
// mints one: a field-for-field value, so no caller can grant itself one by setting a
// flag.
type wholeSave struct {
	runID  string
	stated int
}

// mayWholeSave is the one judge of whether this session may save a run's whole state:
// it returns the right storeState needs, or the refusal that leaves the run as its file
// stands. stated is the version the file states (readListedStated), never a read
// State's, which an older file reaches already raised; a version above this abcd's is
// refused by that read before anything comes here.
//
// A file at this abcd's version may be saved by any session: an older driver refuses
// it, so none drives it, and a newer one never wrote it. A file stating another
// version is saved only by the run's driver: the live process its control record
// names (claimDriver) is the one this call runs under. Nothing else tells a driver
// resumed by a newer abcd from a second session in its checkout, so a session that has
// not claimed the run leaves it, and the way to take it up is a claim: a step makes
// one, a resumed start and a drain over its lanes make one where no live driver holds
// the run, and a take-over makes one over a halted run. A renewal (o.afar) is never the
// driver: its waiter may run a lane's own abcd under the driver's own host session.
func mayWholeSave(root *os.Root, runID string, stated int, o Options) (wholeSave, error) {
	if stated == SchemaVersion {
		return wholeSave{runID: runID, stated: stated}, nil
	}
	id := termsafe.Sanitize(runID)
	// Each clause carries its own condition, when, so a line that leaves out
	// the step's (hostFreeNote) still reads whole.
	takeUpWhen := func(when string) string {
		return "`abcd implement step --run " + id + "` claims it for this abcd " + when + "no stop's mark stands on it and names the driver it replaces in the run's record; " +
			when + "a stop's mark stands on it, `abcd implement resume --take " + id + "` takes it over and names the driver it replaces in the run's record"
	}
	takeUp := takeUpWhen("where ")
	// said ends the reason with what a failed read of the process table said (tableSaid).
	var why, remedy, said string
	switch c, err := readControl(root, runID); {
	case o.afar:
		why = "a renewal may run a lane's own abcd, which never drives the run"
		remedy = "nothing is needed here: the run's driver saves it at its next step"
	case err != nil:
		why = "its control record cannot be read, so whether this session drives it cannot be told"
		remedy = "restore " + controlRel(id) + ", which the loop alone writes, as the loop last wrote it; then " + takeUp + ". " + removingControl
	case c.Driver == nil:
		why = "its control record names no driver, and this session has not claimed it"
		remedy = takeUp
	default:
		tab, err := readProcs()
		if err != nil {
			why = "the process table cannot be read, so whether this session drives it cannot be told"
			remedy, said = "run it again once the process table can be read", tableSaid(err)
			break
		}
		alive := tab.Alive(c.Driver.host())
		here, _, hostErr := o.driverHere(tab)
		switch {
		case hostErr != nil:
			why = "the session this call runs under cannot be found, so whether it is the run's driver cannot be told"
			remedy = "run it from the session that is to drive the run; there " + takeUp
		case alive && here.PID == c.Driver.PID:
			return wholeSave{runID: runID, stated: stated}, nil
		case alive:
			why = "it is driven by " + driverName(*c.Driver) + ", which is alive"
			// Both clauses wait for the live driver to be gone, each on its own.
			remedy = "back off: that session steps it on; " + takeUpWhen("once it is gone and ")
		default:
			why = "its driver " + driverName(*c.Driver) + " is gone, and this session has not claimed it"
			remedy = takeUp
		}
	}
	left := leftAt(id, stated, why, remedy)
	left.Reason += said
	return wholeSave{}, left
}

// leftAt is the refusal of a whole save over a file that states another version: the
// run is left as its file stands, and the refusal names the file and both versions.
func leftAt(id string, stated int, why, remedy string) *Refusal {
	r := contend(StageDriver, "", "", fmt.Sprintf("%s states schema version %d and this abcd writes %d, and %s, so the run is left as its file stands and nothing of it is written",
		StateRelPath(id), stated, SchemaVersion, why), remedy)
	r.leftAtVersion = true
	return r
}

// covers is storeState's check: nil where the file at the run's state path is absent (a
// new run), states this abcd's version, or states the version this right was minted for.
func (w wholeSave) covers(root *os.Root, runID string) error {
	stated, present, err := statedOnDisk(root, runID)
	if err != nil || !present || stated == SchemaVersion || (w.runID == runID && w.stated == stated) {
		return err
	}
	id := termsafe.Sanitize(runID)
	return leftAt(id, stated, "this save was not judged as its driver's",
		"this is a fault in abcd, so report it; the run's driver steps it on with `abcd implement step --run "+id+"`")
}

// saveRun is every whole save's frame: check the tier, take the lock, read the state and
// the version its file states, judge the save (mayWholeSave), let fn change the state,
// and write it only when fn says it changed. A run left is left whole: fn runs only
// once the save is judged, so nothing fn would have done is done.
func saveRun(repoRoot, runID string, o Options, fn func(root *os.Root, st *State) (bool, error)) error {
	return withRun(repoRoot, runID, func(root *os.Root) error {
		st, stated, err := readStatedIn(root, runID)
		if err != nil {
			return err
		}
		right, err := mayWholeSave(root, runID, stated, o)
		if err != nil {
			return err
		}
		changed, err := fn(root, &st)
		if err != nil || !changed {
			return err
		}
		return storeState(root, st, right)
	})
}

// saveFrame is a whole save's frame: saveRun as a session saves (Options.saver), or with a
// claim made first for a drain over a run it takes up (Options.laneSave).
type saveFrame func(repoRoot, runID string, fn func(root *os.Root, st *State) (bool, error)) error

// saver is saveRun as a frame.
func (o Options) saver() saveFrame {
	return func(repoRoot, runID string, fn func(root *os.Root, st *State) (bool, error)) error {
		return saveRun(repoRoot, runID, o, fn)
	}
}

// laneSave is the frame for a drain's save over a run: one it takes up (claim) is
// claimed first where its file states another version (claimToSave), and every save
// is judged as saveRun judges it.
func (o Options) laneSave(claim bool) saveFrame {
	return func(repoRoot, runID string, fn func(root *os.Root, st *State) (bool, error)) error {
		if claim {
			if err := claimToSave(repoRoot, runID, o); err != nil {
				if _, refused := AsRefusal(err); !refused {
					return err
				}
			}
		}
		return saveRun(repoRoot, runID, o, fn)
	}
}

// passingSave is the frame for a drain's save over a parked run that is not one of its
// lanes: a person's build, or an earlier drain's lane. It is claimed first, as laneSave
// claims, and a claim this call made is let go once the save is done (claimInPassing), so
// the run is the drain's for that save alone and a step from the person's own session
// is not refused for as long as the drain's session lives. The let-go is deferred before
// the claim's error is judged: a claim can record its driver and then fail to add its line
// to the run's record, and that claim is let go too, the save not made.
func (o Options) passingSave() saveFrame {
	return func(repoRoot, runID string, fn func(root *os.Root, st *State) (bool, error)) error {
		letGo, err := claimPassing(repoRoot, runID, o)
		defer letGo()
		if err != nil {
			if _, refused := AsRefusal(err); !refused {
				return err
			}
		}
		return saveRun(repoRoot, runID, o, fn)
	}
}

// claimPassing is the claim passingSave makes; a test stands one in to fail a claim
// after its driver is recorded. It is the package's, as its other seams are, so a test
// that swaps it, and every test that reaches passingSave (a drain's move finishing a
// parked run that is not its lane), must not run in parallel.
var claimPassing = claimInPassing

// claimInPassing is claimToSave for a run this session saves once and does not drive on:
// letGo lets go the claim this call recorded, as the claim itself reported it under the
// run's lock (claimMade), and does nothing where it recorded none (the run at this abcd's
// version, already this session's, another live session's, no host found, the process
// table unread), so a claim another session records meanwhile is never taken for this
// one's. Letting it go leaves the control record naming no driver, so the next session to
// step it claims it; where the claim named the driver it replaced in the run's record, the
// let-go is a line there too, and where it named none it adds none, so a run saved this
// way move after move does not grow its record. A let-go that fails leaves the claim,
// which then stands until this session ends, as any driver's does. A claim in passing never
// takes a run from the process a drive's shell runs under (startedUnder): the drive does
// not step the run, so the claim that process holds is left as it stands.
func claimInPassing(repoRoot, runID string, o Options) (letGo func(), err error) {
	letGo = func() {}
	if stated, err := statedAt(repoRoot, runID); err != nil || stated == SchemaVersion {
		return letGo, nil
	}
	o.inPassing = true
	made, err := claimRun(repoRoot, runID, o)
	if made.driver == nil {
		return letGo, err
	}
	d, said := *made.driver, made.replaced
	return func() { _ = letClaimGo(repoRoot, runID, d, said, o) }, err
}

// sameClaim reports whether a and b are one claim: one process, claimed at one instant.
func sameClaim(a, b LiveDriver) bool {
	return a.PID == b.PID && a.StartUnix == b.StartUnix && a.At.Equal(b.At)
}

// letClaimGo takes the claim made off the run's control record where it still stands
// there, judged under the run's lock against what that claim wrote (process, start time,
// instant), with a line in the run's record where said; the file keeps the version it
// states (saveRecord).
func letClaimGo(repoRoot, runID string, made LiveDriver, said bool, o Options) error {
	return saveRecord(repoRoot, runID, func(root *os.Root, st *State) (bool, error) {
		c, err := readControl(root, runID)
		if err != nil || c.Driver == nil || !sameClaim(*c.Driver, made) {
			return false, err
		}
		c.Driver = nil
		if err := writeControl(root, runID, c); err != nil || !said {
			return false, err
		}
		now := o.now()
		st.Record = append(st.Record, Entry{At: now, Stage: StageDriver,
			Note: fmt.Sprintf("%s let the run go once the drain's save was made: it is not one of the drain's lanes, so the next session to step it drives it", driverName(made))})
		st.UpdatedAt = now
		return true, nil
	})
}

// claimToSave makes this session the driver of a run whose file states another version,
// as a step claims a run (ClaimDriver), so the whole save that follows is its driver's: a
// gone driver is named in the run's record and replaced, one that names none is
// claimed, and one another live session drives is not, the claim refusing at exit 3. A
// run at this abcd's version, or whose file cannot be read, is not claimed: its save is
// judged, or refused by the read, as before.
func claimToSave(repoRoot, runID string, o Options) error {
	if stated, err := statedAt(repoRoot, runID); err != nil || stated == SchemaVersion {
		return nil
	}
	return ClaimDriver(repoRoot, runID, o)
}

// statedAt is the version the run's state file states (readListedStated).
func statedAt(repoRoot, runID string) (int, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return 0, err
	}
	defer root.Close()
	_, stated, err := readListedStated(root, runID)
	return stated, err
}

// wholeSaveLeft is mayWholeSave read outside the lock, for a route that asks before it
// does anything: nil where the run may be saved whole, or where its file cannot be read,
// which the save that follows refuses as it always has.
func wholeSaveLeft(repoRoot, runID string, o Options) *Refusal {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return nil
	}
	defer root.Close()
	_, stated, err := readListedStated(root, runID)
	if err != nil {
		return nil
	}
	if _, err := mayWholeSave(root, runID, stated, o); err != nil {
		if r, ok := AsRefusal(err); ok {
			return r
		}
	}
	return nil
}

// leftAtVersion is the refusal mayWholeSave gave in err, if it gave one.
func leftAtVersion(err error) (*Refusal, bool) {
	r, ok := AsRefusal(err)
	return r, ok && r.leftAtVersion
}

// driverName names a driver for a line: its session where there is one, and its
// process.
func driverName(d LiveDriver) string {
	if d.Session != "" {
		return fmt.Sprintf("session %s (process %d)", termsafe.Sanitize(d.Session), d.PID)
	}
	return fmt.Sprintf("process %d", d.PID)
}

// recordLaunch adds a launch to the run's record, under the run's lock, dropping
// any whose await no longer names its claim. A failure changes nothing about the
// launch: the await's own claim still holds the slot, and the agent then reads
// as alive for that claim's term.
func recordLaunch(root *os.Root, st *State, l Launch) {
	c, err := readControl(root, st.RunID)
	if err != nil {
		return
	}
	c.Launches = slices.DeleteFunc(c.Launches, func(old Launch) bool { return !st.claimStands(old) })
	if tab, err := readProcs(); err == nil {
		if h, ok := procOf(tab, os.Getpid()); ok {
			l.PID, l.StartUnix, l.SlackMS, l.StartTicks, l.BootID = h.PID, h.StartUnix, h.Slack.Milliseconds(), h.StartTicks, h.BootID
		}
	}
	c.Launches = append(c.Launches, l)
	_ = writeControl(root, st.RunID, c)
}

// claimStands reports whether an await still names the launch's runner claim.
func (s State) claimStands(l Launch) bool {
	for _, lane := range s.Lanes {
		if lane.ID != l.Lane {
			continue
		}
		for _, a := range lane.Awaits {
			if a.Running != nil && a.Running.Session == l.Session {
				return true
			}
		}
	}
	return false
}

// noteRunCheckout adds the checkout to the account's list once. The list is a
// convenience for a reader on the machine: a write that fails is no refusal.
func noteRunCheckout(home, repoRoot string) {
	for _, p := range runCheckouts(home) {
		if p == repoRoot {
			return
		}
	}
	root, err := fsutil.EnsureHomeScope(home, abcdhome.Rel(), abcdhome.DirMode)
	if err != nil {
		return
	}
	defer root.Close()
	_ = fsutil.AppendLineIn(root, runCheckoutsFile, []byte(repoRoot), abcdhome.FileMode)
}

// runCheckouts is the account's list, read as its own word; nothing when it
// cannot be.
func runCheckouts(home string) []string {
	data, refusal, err := fsutil.ReadHomeDeclaration(home, abcdhome.Rel(runCheckoutsFile), maxRunCheckoutsBytes)
	if err != nil || refusal != fsutil.DeclarationOK {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		if filepath.IsAbs(line) && filepath.Clean(line) == line {
			out = append(out, line)
		}
	}
	return out
}
