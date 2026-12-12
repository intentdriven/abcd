package cilimits

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// EnvelopeRelPath is the envelope's file, beside the ruleset mirror and not
// inside it: a mirror file is the forge's own ruleset body, compared with the
// live ruleset and sent back to it, so a key the forge does not know would be
// refused on apply or show as drift (dcn-2612070904170284). The envelope is
// written by the person's act at their own terminal; nothing in this package
// writes it.
const EnvelopeRelPath = ".abcd/work/rulesets/ci-limits-envelope.json"

// QueueCeilingMaxMinutes is the most the merge queue's check timeout is ever
// proposed at: the person's ruling of 8 December. An envelope naming a higher
// ceiling is refused, never trimmed, so the file says what is in force.
const QueueCeilingMaxMinutes = 120

// maxEnvelopeBytes bounds the envelope's read.
const maxEnvelopeBytes = 64 << 10

// Envelope is what the person set, once, for the limits: a ceiling for the
// merge queue's check timeout and for each job's cap, the margin rule that
// holds the chain together, and, optionally, the warning rule's numbers.
type Envelope struct {
	SchemaVersion int `json:"schema_version"`
	Queue         struct {
		CeilingMinutes int `json:"ceiling_minutes"`
	} `json:"queue"`
	// Jobs names a ceiling for a job's cap, by the job's name; a job it does
	// not name is bounded by the queue's ceiling less the queue's margin.
	Jobs map[string]struct {
		CeilingMinutes int `json:"ceiling_minutes"`
	} `json:"jobs,omitempty"`
	Margin struct {
		// QueueOverJobMinutes is how far a job's cap sits under the queue's.
		QueueOverJobMinutes int `json:"queue_over_job_minutes"`
		// RoomMinutes is the room a raise restores above the trend at the
		// horizon's end, under the first limit.
		RoomMinutes int `json:"room_minutes"`
	} `json:"margin"`
	// WindowDays, HorizonDays and Fraction restate the warning rule's
	// defaults; zero keeps the default.
	WindowDays  int     `json:"window_days,omitempty"`
	HorizonDays int     `json:"horizon_days,omitempty"`
	Fraction    float64 `json:"fraction,omitempty"`
}

// QueueCeiling is the queue's ceiling in force: the envelope's, never past
// QueueCeilingMaxMinutes.
func (e *Envelope) QueueCeiling() int {
	return min(e.Queue.CeilingMinutes, QueueCeilingMaxMinutes)
}

// JobCeiling is the ceiling on the named job's cap: the one the envelope
// names for it, and never above the queue's ceiling less the queue's margin.
func (e *Envelope) JobCeiling(job string) int {
	c := e.QueueCeiling() - e.Margin.QueueOverJobMinutes
	if j, ok := e.Jobs[job]; ok {
		c = min(c, j.CeilingMinutes)
	}
	return c
}

// Params is the warning rule's numbers with the envelope's restatements.
func (e *Envelope) Params(p Params) Params {
	if e == nil {
		return p
	}
	if e.WindowDays > 0 {
		p.Window = time.Duration(e.WindowDays) * 24 * time.Hour
	}
	if e.HorizonDays > 0 {
		p.Horizon = time.Duration(e.HorizonDays) * 24 * time.Hour
	}
	if e.Fraction > 0 {
		p.Fraction = e.Fraction
	}
	return p
}

// readEnvelope reads the envelope at the checkout root. An absent file is no
// envelope and no error: no raise is then proposed, and the warning still
// shows. A file that cannot be read, does not decode strictly, or breaks the
// rules below is an error, so a broken envelope is never read as an absent
// one.
func readEnvelope(root string) (*Envelope, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	data, err := fsutil.ReadGuardedInRoot(r, EnvelopeRelPath, maxEnvelopeBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s cannot be read: %v", EnvelopeRelPath, err)
	}
	var e Envelope
	if err := jsonstrict.Decode(data, &e); err != nil {
		return nil, fmt.Errorf("%s does not decode as the envelope: %v", EnvelopeRelPath, err)
	}
	if err := e.check(); err != nil {
		return nil, fmt.Errorf("%s: %v", EnvelopeRelPath, err)
	}
	return &e, nil
}

// check holds the envelope to its rules.
func (e *Envelope) check() error {
	switch {
	case e.SchemaVersion != 1:
		return fmt.Errorf("schema_version is %d; this abcd reads 1", e.SchemaVersion)
	case e.Queue.CeilingMinutes <= 0:
		return errors.New("queue.ceiling_minutes is not a positive number of minutes")
	case e.Queue.CeilingMinutes > QueueCeilingMaxMinutes:
		return fmt.Errorf("queue.ceiling_minutes is %d, past the %d minutes the merge queue's check timeout is ever proposed at",
			e.Queue.CeilingMinutes, QueueCeilingMaxMinutes)
	case e.Margin.QueueOverJobMinutes < 0 || e.Margin.RoomMinutes < 0:
		return errors.New("a margin is negative")
	case e.Margin.RoomMinutes > QueueCeilingMaxMinutes:
		return fmt.Errorf("margin.room_minutes is %d, past the %d-minute ceiling", e.Margin.RoomMinutes, QueueCeilingMaxMinutes)
	case e.Margin.QueueOverJobMinutes >= e.Queue.CeilingMinutes:
		return errors.New("margin.queue_over_job_minutes leaves no room for a job under the queue's ceiling")
	case e.WindowDays < 0 || e.WindowDays > 365 || e.HorizonDays < 0 || e.HorizonDays > 365:
		return errors.New("window_days and horizon_days are between 1 and 365 when set")
	case e.Fraction < 0 || e.Fraction >= 1:
		return errors.New("fraction is between 0 and 1 when set")
	}
	for name, j := range e.Jobs {
		if j.CeilingMinutes <= 0 {
			return fmt.Errorf("the job %q has no positive ceiling", name)
		}
		if j.CeilingMinutes > e.Queue.CeilingMinutes-e.Margin.QueueOverJobMinutes {
			return fmt.Errorf("the job %q's ceiling of %d minutes stands above the queue's ceiling less its margin", name, j.CeilingMinutes)
		}
	}
	return nil
}
