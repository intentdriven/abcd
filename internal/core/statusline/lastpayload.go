package statusline

// The status line's last payload (spc-2610040741034208 step 3, D25): what the
// row was last handed for a session, kept beside the context share in the
// session's fill file, so the dashboard's Model, Context and Usage tiles read
// a record the status line owns rather than asking the harness themselves.
// The fill file is rules' (its name, writer, reader, reset and sweep live in
// internal/core/rules/fill.go); this file says which of the payload's values
// go into it, and holds the dashboard's read. Nothing here writes: the one
// write is the front door's (recordStatusFill), which the read-only guard
// admits once.

import (
	"time"

	"github.com/intentdriven/abcd/internal/core/rules"
)

// LastPayload is one session's last payload as its fill file keeps it.
type LastPayload = rules.FillRecord

// LastPayloadOf is the fill record the status line keeps for payload p, read
// at the instant at, for the checkout whose root commit is rootCommit. ok is
// false when the payload carries no context share: the share is the field
// every fill file holds and the prompt hook reads, so a payload without one
// keeps nothing. A root commit that is not a full object name is not kept.
func LastPayloadOf(p Payload, rootCommit string, at time.Time) (LastPayload, bool) {
	if p.ContextPct == nil {
		return LastPayload{}, false
	}
	pct := *p.ContextPct
	rec := LastPayload{
		UsedPercentage: &pct,
		At:             at.UTC().Format(time.RFC3339),
		Model:          p.Model,
		Effort:         p.Effort,
		FiveHour:       usageWindow(p.FiveHourPct, p.FiveHourResetsAt),
		SevenDay:       usageWindow(p.SevenDayPct, p.SevenDayResetsAt),
		RootCommit:     rootCommit,
	}
	return rules.NormaliseFillRecord(rec), true
}

// usageWindow is one window's share and reset, nil when the payload carried
// neither.
func usageWindow(pct *float64, resets time.Time) *rules.UsageWindow {
	if pct == nil && resets.IsZero() {
		return nil
	}
	w := &rules.UsageWindow{UsedPercentage: copyPct(pct)}
	if !resets.IsZero() {
		w.ResetsAt = resets.UTC().Format(time.RFC3339)
	}
	return w
}

// readLastPayloads is the dashboard's read of every session's last payload on
// this account, newest first (spc-2610040741034208 step 11 exports it when the
// dashboard's status tiles call it; an exported function nothing outside its
// package reaches fails the reach audit until then): each fill file in the fill directory under
// abcd's home, read through the guarded walk the prompt hook's read takes. A
// file written before the last payload was kept reads with its share and time
// alone. No fill directory is nothing recorded yet, with no error; a fill
// directory abcd refuses is an error that names no path. It writes nothing.
// A caller keeps the records whose RootCommit is its own project's.
func readLastPayloads(home string) ([]LastPayload, error) {
	return rules.ReadFillRecords(home)
}
