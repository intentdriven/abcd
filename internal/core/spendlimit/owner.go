package spendlimit

import (
	"context"
	"errors"
	"os"
	"sync"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/sessionname"
)

// owner.go says whether the process that holds a reservation is still there. An
// owner is a process id and when it started, read and compared as the load gate
// reads its holders (internal/core/machineload through sessionname), so a later
// process given the same id is not taken for it.

// tableTimeout bounds the read of the process table, which happens under the
// ledger's lock: an entry is on disk before the lock is taken, so a table read
// after that holds its owner if it runs. A read cut off counts as none.
const tableTimeout = 3 * time.Second

// owner is the process that made a reservation.
type owner struct {
	PID int `json:"pid"`
	// StartUnix is when it started, 0 where that could not be read; the id
	// alone then says whether it runs.
	StartUnix  int64  `json:"start_unix,omitempty"`
	SlackMS    int64  `json:"slack_ms,omitempty"`
	StartTicks int64  `json:"start_ticks,omitempty"`
	BootID     string `json:"boot_id,omitempty"`
}

func (o owner) host() sessionname.Host {
	return sessionname.Host{PID: o.PID, StartUnix: o.StartUnix, Slack: time.Duration(o.SlackMS) * time.Millisecond, StartTicks: o.StartTicks, BootID: o.BootID}
}

// runs reports whether o is the process h.
func (o owner) runs(h sessionname.Host) bool {
	return o.PID == h.PID && (o.StartUnix == 0 || h.StartUnix == 0 || sessionname.SameHost(h, o.host()))
}

// readTable reads the machine's processes. The moment is taken before the read,
// as sessionname.Table asks.
func readTable() (sessionname.Table, error) {
	ctx, cancel := context.WithTimeout(context.Background(), tableTimeout)
	defer cancel()
	before := time.Now()
	snap, err := machineload.ReadContext(ctx)
	if err != nil {
		return sessionname.Table{}, err
	}
	if !snap.HasProcs {
		return sessionname.Table{}, errors.New("the process table was not read")
	}
	return sessionname.Table{Procs: snap.Procs, ReadAt: before, Took: time.Since(before), BootID: snap.BootID}, nil
}

// thisProcess is the owner of what this process reserves, read once.
var thisProcess = sync.OnceValue(func() owner {
	o := owner{PID: os.Getpid()}
	if tab, err := readTable(); err == nil {
		if h, ok := tab.HostOf(o.PID); ok {
			o.StartUnix, o.SlackMS, o.StartTicks, o.BootID = h.StartUnix, h.Slack.Milliseconds(), h.StartTicks, h.BootID
		}
	}
	return o
})

func (l *Ledger) me() owner {
	if l.self != nil {
		return *l.self
	}
	return thisProcess()
}

// settleAbandoned charges, in every ledger that reads whole, each reservation
// whose process is gone: its whole ceiling, or nothing where it was made for a
// key it never recorded as handed over. The process table is read at most once,
// and only where another process holds a reservation; where it cannot be read, or
// does not even hold this process, every owner counts as running.
func (l *Ledger) settleAbandoned(files []*ledgerFile, now time.Time) {
	var tab sessionname.Table
	read, usable := false, false
	gone := func(o owner) bool {
		me := l.me()
		if o.runs(me.host()) {
			return false
		}
		if !read {
			read = true
			table := l.table
			if table == nil {
				table = readTable
			}
			if t, err := table(); err == nil {
				if _, holds := t.HostOf(me.PID); holds {
					tab, usable = t, true
				}
			}
		}
		if !usable {
			return false
		}
		h, holds := tab.HostOf(o.PID)
		return !holds || !o.runs(h)
	}
	for _, f := range files {
		var kept []entry
		for _, e := range f.entries {
			if !e.Open || e.Owner == nil || e.At.After(now.Add(maxAhead)) || !gone(*e.Owner) {
				kept = append(kept, e)
				continue
			}
			f.changed = true
			if (e.Key != "" || e.Gated) && !e.Released {
				continue
			}
			kept = append(kept, e.settled(now, e.MicroUSD, chargeWhole))
		}
		if f.changed {
			f.entries = kept
		}
	}
}

// settled is the open entry e charged cost at now. A clock set back since it was
// opened settles it the moment it was opened.
func (e entry) settled(now time.Time, cost int64, charge string) entry {
	if now.Before(e.At) {
		now = e.At
	}
	return entry{At: e.At, Settled: now, MicroUSD: cost, Block: e.Block, Key: e.Key, Gated: e.Gated, Charge: charge, line: e.line}
}
