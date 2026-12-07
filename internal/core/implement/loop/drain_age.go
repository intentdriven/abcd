package loop

import (
	"fmt"
	"time"

	"github.com/intentdriven/abcd/internal/termsafe"
)

// drainAge is the drain a drive finds at its start, as the full plan's `drain`
// line and the line after the yes name it (spc-2611251810508418 step 4): a
// drain left by an earlier start is named with its age, so a stale one is
// seen before it is driven.
type drainAge struct {
	// Found is false when the checkout holds no drain state at all.
	Found bool
	// Live is true while the drain is in progress, false once it has ended.
	Live      bool
	StartedAt time.Time
	// UpdatedAt is when the drain last moved.
	UpdatedAt time.Time
	// EndedAt and Stopped are when and why an ended drain ended.
	EndedAt *time.Time
	Stopped string
	// Lanes is how many lanes the drain has opened; Max its own cap, zero for
	// none; Pace the pace it started on, nil when it carries none.
	Lanes int
	Max   int
	Pace  *Pace
}

// readDrainAge reads the drain in this checkout's local tier, through the
// drain's own reader, so a state the drain never writes, one a commit
// carries, one larger than the drain's bound or a newer abcd's is refused
// here as it is anywhere the drain is read.
func readDrainAge(repoRoot string) (drainAge, error) {
	st, live, err := readDrain(repoRoot)
	if err != nil {
		return drainAge{}, err
	}
	if st.StartedAt.IsZero() {
		return drainAge{}, nil
	}
	return drainAge{Found: true, Live: live, StartedAt: st.StartedAt, UpdatedAt: st.UpdatedAt, EndedAt: st.EndedAt,
		Stopped: st.Stopped, Lanes: len(st.Lanes), Max: st.Max, Pace: st.Pace}, nil
}

// DrainAgeLine is the drain this checkout holds, in the one line a drive's
// start names it with (drainAge.line), made safe for a terminal: the line is
// composed of numbers, times and fixed words, and is sanitised whole on the
// way out, so nothing a state file carries reaches the terminal raw.
func DrainAgeLine(repoRoot string, now time.Time) (string, error) {
	a, err := readDrainAge(repoRoot)
	if err != nil {
		return "", err
	}
	return termsafe.Sanitize(a.line(now)), nil
}

// DrainShortLine is the drain this checkout holds as short facts, its times the
// day and the hour and minute here (in at now's location): the line a drive says
// after the yes, where the full line, with its instants in UTC, stays in the plan
// and its log (iss-2612071558432120).
func DrainShortLine(repoRoot string, now time.Time) (string, error) {
	a, err := readDrainAge(repoRoot)
	if err != nil {
		return "", err
	}
	return termsafe.Sanitize(a.short(now.Location())), nil
}

// short is the drain as DrainShortLine says it, its times in loc.
func (a drainAge) short(loc *time.Location) string {
	at := func(t time.Time) string { return t.In(loc).Format("2 Jan 15:04") }
	lanes := func(n int) string { return fmt.Sprintf("%d %s", n, plural(n, "lane", "lanes")) }
	switch {
	case !a.Found:
		return "drain: none yet, so a new one begins"
	case !a.Live:
		end := a.UpdatedAt
		if a.EndedAt != nil {
			end = *a.EndedAt
		}
		return fmt.Sprintf("drain: the last %s %s, %s; a new one begins", drainEndedWords(a.Stopped), at(end), lanes(a.Lanes))
	}
	line := "drain: since " + at(a.StartedAt) + ", " + lanes(a.Lanes)
	if a.Max > 0 {
		line += fmt.Sprintf(", cap %d", a.Max)
	}
	return line
}

// line is the drain in one line, its times in UTC with their ages at now. A
// drain in progress is named with when it began, when it last moved, the
// lanes it has opened, its pace and its cap; an ended one as ended, with
// when and why, and that a new drain begins. Only numbers, times and fixed
// words reach the line: the pace is named by its figures, never by the layer
// or origin text its file stores.
func (a drainAge) line(now time.Time) string {
	if !a.Found {
		return "drain: none in this checkout; a new drain begins"
	}
	if !a.Live {
		at := a.UpdatedAt
		if a.EndedAt != nil {
			at = *a.EndedAt
		}
		return fmt.Sprintf("drain: the last %s, %s (%s), after opening %d %s; a new drain begins",
			drainEndedWords(a.Stopped), utcStamp(at), drainAgeWords(now.Sub(at)), a.Lanes, plural(a.Lanes, "lane", "lanes"))
	}
	pace := "no pace"
	if a.Pace != nil {
		pace = fmt.Sprintf("pace %d/%d minutes with %d %s", a.Pace.WorkMinutes.Value, a.Pace.PauseMinutes.Value,
			a.Pace.SubAgents.Value, plural(a.Pace.SubAgents.Value, "sub-agent", "sub-agents"))
	}
	capWords := "no cap"
	if a.Max > 0 {
		capWords = fmt.Sprintf("a cap of %d %s", a.Max, plural(a.Max, "lane", "lanes"))
	}
	return fmt.Sprintf("drain: in progress, began %s (%s), last moved %s (%s), %d %s opened, %s, %s",
		utcStamp(a.StartedAt), drainAgeWords(now.Sub(a.StartedAt)), utcStamp(a.UpdatedAt), drainAgeWords(now.Sub(a.UpdatedAt)),
		a.Lanes, plural(a.Lanes, "lane", "lanes"), pace, capWords)
}

// utcStamp is t in RFC 3339 UTC to the second.
func utcStamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// drainAgeWords is how long ago a time d before now was, in whole units read
// at a glance: minutes under an hour, hours under two days, days beyond. A
// time ahead of the clock reads as just now.
func drainAgeWords(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		n := int(d / time.Minute)
		return fmt.Sprintf("%d %s ago", n, plural(n, "minute", "minutes"))
	case d < 48*time.Hour:
		n := int(d / time.Hour)
		return fmt.Sprintf("%d %s ago", n, plural(n, "hour", "hours"))
	}
	n := int(d / (24 * time.Hour))
	return fmt.Sprintf("%d days ago", n)
}
