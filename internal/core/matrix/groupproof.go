package matrix

// groupproof.go proves the process groups a run recorded gone before a resume
// makes a copy (spc-2612160118357936 step 25). A run writes each group it
// starts down as it begins and again once it has ended (groups.go); a record
// with no end is a group that may still live. It is the run's only where its
// leader is the process that started when the record says: a recorded number
// now held by another program is neither the run's nor ended, and where the
// table that would tell cannot be read, or a record cannot, the group is named
// and the resume refused. A leader is told by its start on the boot clock where
// the record and the table both have one, which no setting of the wall clock
// moves; where only the wall clock tells, a miss on a number that still leads a
// group of its own is refused by name where the age is the boot clock's (Linux),
// never taken for another program's; elsewhere a miss is another program's. Nothing is ever signalled here: a group that lives is
// the person's to end, and a number another program holds is none of abcd's.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// ErrGroupsLive is a resume refused because a process group the run recorded
// may still live; the message names each one.
var ErrGroupsLive = errors.New("a process group the run recorded still lives")

// groupGrace is how long a resume waits for a group abcd's supervisor is ending
// (it ends it once abcd's end of its pipe is gone), and groupPoll how often it
// looks again. Vars so a test shortens them.
var (
	groupGrace = 10 * time.Second
	groupPoll  = 200 * time.Millisecond
)

// startLate is how long after the moment a group's record names its leader may
// have started: the record is made just before the leader starts.
const startLate = 10 * time.Second

// maxGroupDepth bounds how deep a run's group records sit under its groups
// folder: what, a copy's task, cell and repeat among them, then the record.
const maxGroupDepth = 8

// processTable is one reading of the process table and when it was taken.
type processTable struct {
	procs []machineload.Proc
	at    time.Time
	took  time.Duration
	// bootID names the boot the table was read in, "" where the reader has none.
	bootID string
	// ageFromBootClock says each Age was worked out from the boot clock, which no
	// setting of the wall clock moves, so that a start read from it (the read's
	// moment less the age) moves against a record's wall-clock start when the
	// wall clock was set. Only Linux's ages are: macOS's ps measures an age
	// against the same wall clock the read uses.
	ageFromBootClock bool
}

// readProcessTable reads the table; a var so a test can hold it.
var readProcessTable = func(ctx context.Context) (processTable, error) {
	at := time.Now()
	snap, err := machineload.ReadContext(ctx)
	if err == nil && !snap.HasProcs {
		err = errors.New("this system's process table is not read")
	}
	boot := snap.BootID
	if boot == "" {
		boot = machineload.BootSessionID()
	}
	return processTable{procs: snap.Procs, at: at, took: time.Since(at), bootID: boot, ageFromBootClock: runtime.GOOS == "linux"}, err
}

// openGroup is a group record with no end.
type openGroup struct {
	rel string
	groupRecord
}

// readOpenGroups is every group run recorded as begun and not ended, in order.
// A record that does not read as one is an error naming it.
func readOpenGroups(proc stateReader, run string) ([]openGroup, error) {
	var out []openGroup
	var walk func(dir string, depth int) error
	walk = func(dir string, depth int) error {
		names, err := proc.ListState(dir)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		for _, n := range names {
			rel := dir + "/" + n
			switch {
			case !strings.HasSuffix(n, ".json"):
				if depth >= maxGroupDepth {
					return fmt.Errorf("the run's group records sit deeper than %d folders, which no launch writes", maxGroupDepth)
				}
				if err := walk(rel, depth+1); err != nil {
					return err
				}
			case strings.HasSuffix(n, "."+groupBegan+".json"):
				ended := dir + "/" + strings.TrimSuffix(n, "."+groupBegan+".json") + "." + groupEnded + ".json"
				if _, err := proc.ReadState(ended); err == nil {
					continue
				} else if !errors.Is(err, fs.ErrNotExist) {
					return err
				}
				raw, err := proc.ReadState(rel)
				if err != nil {
					return err
				}
				var g groupRecord
				if err := jsonstrict.Decode(raw, &g); err != nil || g.SchemaVersion != groupSchema || g.Run != run || g.Leader < 2 ||
					g.StartedAt.IsZero() || g.EndedAt != nil {
					return fmt.Errorf("the group record %s does not read as the run's own, so no group of the run can be proved gone", termsafe.SanitizeLine(clip(rel)))
				}
				out = append(out, openGroup{rel: rel, groupRecord: g})
			case strings.HasSuffix(n, "."+groupEnded+".json"):
			default:
				return fmt.Errorf("the run's group records hold %s, which none is", termsafe.SanitizeLine(clip(rel)))
			}
		}
		return nil
	}
	if err := walk(run+"/groups", 0); err != nil {
		return nil, err
	}
	slices.SortFunc(out, func(a, b openGroup) int { return strings.Compare(a.rel, b.rel) })
	return out, nil
}

// liveness is what a table says of one recorded group.
type liveness struct {
	g openGroup
	// alive says the group lives and is the run's; unknown says the table
	// cannot tell; why names what was seen.
	alive, unknown bool
	why            string
}

// judgeGroup is what table says of g: the group lives where its leader is
// there and started when the record says, or where the leader is gone and
// others still hold the group's id, since an id is given to no other process
// while a group of it lives. A leader that started at another time is another
// program's, and the group, whose id it could not have been given, is gone.
func judgeGroup(t processTable, g openGroup) liveness {
	out := liveness{g: g}
	if g.BootID != "" && t.bootID != "" && g.BootID != t.bootID {
		out.why = "the machine has started again since the group began, which ended it"
		return out
	}
	var leader *machineload.Proc
	members := 0
	for i := range t.procs {
		p := &t.procs[i]
		if p.PID == g.Leader {
			leader = p
		} else if p.PGID == g.Leader {
			members++
		}
	}
	switch {
	case leader != nil && g.StartTicks > 0 && g.BootID != "" && g.BootID == t.bootID && leader.StartTicks > 0:
		// Both are readings of the boot clock, which no setting of the wall clock
		// moves: the leader is the group's where its start is the one recorded.
		if leader.StartTicks != g.StartTicks {
			out.why = fmt.Sprintf("process %d is another program's, started at another time than the group's leader", g.Leader)
			return out
		}
		out.alive = true
		out.why = fmt.Sprintf("its leader, process %d (%s), is running", g.Leader, termsafe.SanitizeLine(leader.Name))
	case leader != nil:
		// The table's start is its read's moment less the process's age, early
		// by up to the read's length and by the whole second an age is given in.
		start := t.at.Add(-leader.Age)
		slack := time.Duration(machineload.StartTolerance)*time.Second + min(max(t.took, 0), 30*time.Second)
		if start.Before(g.StartedAt.Add(-slack)) || start.After(g.StartedAt.Add(startLate+slack)) {
			if leader.PGID == leader.PID && t.ageFromBootClock {
				// Only the wall clock tells it (and only where the age is the boot
				// clock's, Linux: macOS's ps measures an age against the wall clock
				// the read uses, so there a miss is no artefact of a set clock and a
				// number another program holds is none of the run's), and a wall clock that was set since
				// the record makes the run's own leader look like this: one that
				// still leads a group cannot be told from the run's own.
				out.unknown = true
				out.why = fmt.Sprintf("process %d leads a group of its own and started at another time than the record says, which cannot be told from the run's own leader "+
					"after a change of the clock, so it is not taken for another program's", g.Leader)
				return out
			}
			out.why = fmt.Sprintf("process %d is another program's, started at another time than the group's leader", g.Leader)
			return out
		}
		out.alive = true
		out.why = fmt.Sprintf("its leader, process %d (%s), is running", g.Leader, termsafe.SanitizeLine(leader.Name))
	case members > 0:
		out.alive = true
		out.why = fmt.Sprintf("its leader has ended and %d of its processes are running", members)
	default:
		out.why = "its leader and members are gone"
	}
	return out
}

// proveGroupsGone proves every group run recorded as begun and not ended gone,
// waiting up to groupGrace for the supervisor to end one it is ending. It
// answers nil where each is gone, and otherwise ErrGroupsLive naming each that
// lives and each that could not be judged.
func proveGroupsGone(ctx context.Context, proc stateReader, run string) error {
	open, err := readOpenGroups(proc, run)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrGroupsLive, err)
	}
	if len(open) == 0 {
		return nil
	}
	deadline := time.Now().Add(groupGrace)
	for {
		table, terr := readProcessTable(ctx)
		var bad []string
		for _, g := range open {
			v := liveness{g: g, unknown: true, why: "the process table could not be read"}
			if terr == nil {
				v = judgeGroup(table, g)
			}
			if v.alive || v.unknown {
				bad = append(bad, fmt.Sprintf("the group led by process %d, begun at %s (%s)", g.Leader, g.StartedAt.UTC().Format(time.RFC3339), v.why))
			}
		}
		if len(bad) == 0 {
			return nil
		}
		if terr != nil || !time.Now().Before(deadline) {
			why := ""
			if terr != nil {
				why = fmt.Sprintf(": the process table could not be read (%s), so none can be proved gone", termsafe.SanitizeLine(clip(terr.Error())))
			}
			return fmt.Errorf("%w, or cannot be told gone: %s%s; end it or wait for it, and nothing was started", ErrGroupsLive, strings.Join(bad, "; "), why)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(groupPoll):
		}
	}
}

// groupsGone is proveGroupsGone for run in lab labID, opened to read.
func groupsGone(ctx context.Context, repoRoot, labID, run string) error {
	proc, err := lab.OpenProcedure(repoRoot, labID)
	if err != nil {
		return err
	}
	defer proc.Close()
	return proveGroupsGone(ctx, proc, run)
}
