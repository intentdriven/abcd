package matrix

// groups.go keeps the run's records of the process groups a launch started
// (spc-2612160118357936 step 4). Every harness, judge, hidden-test run and local
// server a launch starts runs in a group abcd's supervisor leads (procgroup),
// which ends it once abcd is gone. What cannot be read from that is whether a
// group an earlier launch started has gone, so each is written down as it
// begins, a harness's before the harness is in it, the others' as soon as their
// leader has started, and again once it has ended: a record with no end is a
// group that may still live, named by its leader and the moment the leader
// started, which together tell it from a later process given the same id. A
// group that cannot be written down is ended.
//
// Lanes write these at once, each under a name of its own.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/procgroup"
)

// groupSchema is a group record's shape version.
const groupSchema = 1

// The stages of a group, each recorded once: a lab's records are written once
// and never replaced.
const (
	groupBegan = "began"
	groupEnded = "ended"
)

// groupRecord is one process group of a launch.
type groupRecord struct {
	SchemaVersion int    `json:"schema_version"`
	Run           string `json:"run"`
	// Leader is the process id of the group's leader, which is the group's.
	Leader int `json:"leader"`
	// StartedAt is a moment just before the leader started, so a process that
	// holds its id and started earlier, or long after, is another one.
	StartedAt time.Time `json:"started_at"`
	// EndedAt is when abcd had ended the group and reaped its leader; nil as it
	// begins.
	EndedAt *time.Time `json:"ended_at,omitempty"`
}

// groupRel is the record of the group named name of what, the work it was
// started for, at stage in run's state.
func groupRel(run, what, name, stage string) string {
	return run + "/groups/" + what + "/" + name + "." + stage + ".json"
}

// recordGroups is ctx with every supervised group started under it written to
// run's records as a group of what: a copy, a judge or a cell's server.
func (l *copyLauncher) recordGroups(ctx context.Context, run, what string) context.Context {
	return procgroup.OnGroup(ctx, func(leader int, at time.Time) (func(), error) {
		var b [8]byte
		if _, err := rand.Read(b[:]); err != nil {
			return nil, err
		}
		name := hex.EncodeToString(b[:])
		g := groupRecord{SchemaVersion: groupSchema, Run: run, Leader: leader, StartedAt: at.UTC()}
		if err := l.writeGroup(g, groupRel(run, what, name, groupBegan)); err != nil {
			return nil, fmt.Errorf("the run's records could not name it: %w", err)
		}
		return func() {
			// An end that cannot be written leaves the group's beginning alone,
			// and a reader that asks for the leader then finds it gone.
			now := time.Now().UTC()
			g.EndedAt = &now
			_ = l.writeGroup(g, groupRel(run, what, name, groupEnded))
		}, nil
	})
}

func (l *copyLauncher) writeGroup(g groupRecord, rel string) error {
	data, err := encodeCheck(g)
	if err != nil {
		return err
	}
	proc, err := lab.OpenProcedure(l.repoRoot, l.labID)
	if err != nil {
		return err
	}
	defer proc.Close()
	return proc.WriteState(rel, data)
}
