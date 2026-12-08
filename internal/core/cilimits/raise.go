package cilimits

import (
	"fmt"
	"math"
	"time"
)

// Raise is a prepared raise: proposed only, never applied. It names the job's
// cap from and to and, where the job's new cap no longer fits under the merge
// queue's check timeout with the envelope's margin, the queue's from and to.
// The order is fixed: the forge's cap rises first and the mirror records it,
// and only then the job's.
type Raise struct {
	Job        string `json:"job"`
	JobCapFrom int    `json:"job_cap_from_minutes"`
	JobCapTo   int    `json:"job_cap_to_minutes"`
	// QueueFrom and QueueTo are 0 when the queue's timeout stays.
	QueueFrom int `json:"queue_from_minutes,omitempty"`
	QueueTo   int `json:"queue_to_minutes,omitempty"`
	// Cut says the ceiling cut the raise short of the room it should restore,
	// so speed work is owed beside it.
	Cut bool `json:"cut_at_ceiling"`
}

// raiseStep is what a raise is rounded up to.
const raiseStep = 5

// propose prepares the raise for figure f of limit l, under envelope e and the
// merge queue's current check timeout (0 when the mirror records none). It
// answers nil and why when none is proposed: no envelope, no warning, or the
// ceiling already reached, which leaves only speed work. A raise is sized to restore the envelope's room above
// the trend at the horizon's end, rounded up to five minutes, and cut to the
// job's ceiling; the queue's timeout moves only as far as the margin needs,
// never past the envelope's queue ceiling or QueueCeilingMaxMinutes.
func propose(f Figure, l Limit, e *Envelope, queueMinutes int) (*Raise, string) {
	if e == nil {
		return nil, "no envelope is set (" + EnvelopeRelPath + "), so no raise is proposed"
	}
	if !f.Warning {
		return nil, "no warning holds"
	}
	needFirst := f.projected + time.Duration(e.Margin.RoomMinutes)*time.Minute
	need := roundUp(int(math.Ceil(needFirst.Minutes())) + l.WatchdogMarginMinutes)
	ceiling := e.JobCeiling(l.Job)
	if need <= l.CapMinutes {
		return nil, fmt.Sprintf("the %s's cap of %d minutes already leaves the envelope's room above the trend, so no raise is proposed", l.Job, l.CapMinutes)
	}
	to := min(need, ceiling)
	if to <= l.CapMinutes {
		return nil, fmt.Sprintf("the %s's cap stands at its ceiling of %d minutes; only speed work remains", l.Job, ceiling)
	}
	r := &Raise{Job: l.Job, JobCapFrom: l.CapMinutes, JobCapTo: to, Cut: need > ceiling}
	// A repository with no merge queue recorded in the mirror (queueMinutes
	// 0) has no queue timeout to move.
	if q := to + e.Margin.QueueOverJobMinutes; queueMinutes > 0 && q > queueMinutes {
		r.QueueFrom, r.QueueTo = queueMinutes, min(roundUp(q), e.QueueCeiling())
	}
	return r, ""
}

// roundUp rounds m up to the raise step.
func roundUp(m int) int {
	return (m + raiseStep - 1) / raiseStep * raiseStep
}
