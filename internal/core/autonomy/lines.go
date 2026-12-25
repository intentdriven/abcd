package autonomy

import (
	"fmt"
	"strings"
)

// PersonLine is the one line the prompt hook shows the person on every prompt
// while the record holds: until when, set by whom and from which working
// copy, the counts of queued steps and handed-back items, and the literal
// `abcd mode back` as the way to end it (dcn-2610181035355741).
func (r *Record) PersonLine() string {
	until := showTime(r.Ends())
	if r.OpenEnded {
		until += " (open-ended)"
	}
	hold := ""
	if r.HoldPushes {
		hold = "; pushes wait for you"
	}
	return fmt.Sprintf("abcd: away until %s, set by %s from %s%s; %s queued, %s handed back. `abcd mode back` ends it.",
		until, showWho(r.SetBy), showCopy(r.SetFrom), hold,
		count(r.OpenCount(), "step", "steps"), count(len(r.HandedBack), "item", "items"))
}

// StandingLine is the one line the prompt hook gives the session in place of
// the away block it was already sent, on the prompts after it
// (iss-2612230853209315). It stands by itself: the mode still holds and until
// when, never ask the person, queue what the block reserves to them and decide
// the rest, the block sent earlier stands, and the command that shows the block
// again. It names no act of its own, so it holds under either facilitator mode:
// what is reserved is whatever that mode's block lists.
func (r *Record) StandingLine() string {
	until := showTime(r.Ends())
	if r.OpenEnded {
		until += " (open-ended)"
	}
	return fmt.Sprintf("The away mode still holds, until %s. Never ask the person: queue what the AWAY block reserves to them, decide and record the rest with `abcd decide`. The AWAY block sent earlier in this session stands unchanged; `abcd mode --list` shows it.", until)
}

// LapsedLine is the one line the prompt hook shows the person on every prompt
// while the record has lapsed unclosed holding a queued or settled step, a
// recorded stop or a note, or with a watched home-folder directory to tell of (homeDirs,
// iss-2612201912320408), and "" otherwise (dcn-2610181003474765). It says what is unread and
// what the end means: the checks the away mode adds are gone, so sessions ask
// and stop again (iss-2611211733085834).
func (r *Record) LapsedLine(homeDirs bool) string {
	if !r.lapsedUnread(homeDirs) {
		return ""
	}
	var parts []string
	if homeDirs {
		parts = append(parts, "watched home-folder directories reported missing")
	}
	if n := r.OpenCount(); n > 0 {
		parts = append(parts, count(n, "step", "steps")+" queued")
	}
	if n := len(r.SettledSteps()); n > 0 {
		parts = append(parts, count(n, "settled step", "settled steps")+" kept")
	}
	if n := len(r.Stops); n > 0 {
		parts = append(parts, count(n, "stop", "stops")+" recorded")
	}
	if n := len(r.Notices); n > 0 {
		parts = append(parts, count(n, "note", "notes")+" kept")
	}
	return fmt.Sprintf("abcd: the away window ended at %s with %s, not yet read, and sessions ask and stop again. `abcd mode back` prints them and closes it.",
		showTime(r.Ends()), strings.Join(parts, " and "))
}

// LapsedSessionLine is the one line the prompt hook gives the session on
// every prompt in the same case as LapsedLine, and "" otherwise
// (iss-2611211733085834): the window ended, the checks the away mode adds no
// longer hold, and only the person's word sets it again. Without it a session
// cannot tell that its questions and turn ends are no longer checked.
func (r *Record) LapsedSessionLine(homeDirs bool) string {
	if !r.lapsedUnread(homeDirs) {
		return ""
	}
	return fmt.Sprintf("The away window ended at %s and its record is not yet closed: in this repository the checks the away mode adds (a question refused, a turn's end checked) no longer hold, and the mode is set again only on the person's word in this session.",
		showTime(r.Ends()))
}

// EndedLine is the one line the prompt hook shows the person while a record an
// agent's session closed, or may have closed, waits for their
// acknowledgement (Record.Unacknowledged), and "" otherwise.
func (r *Record) EndedLine() string {
	if !r.Unacknowledged() {
		return ""
	}
	return fmt.Sprintf("abcd: %s, with %s queued, and you have not acknowledged it. `abcd mode` shows what it held.",
		r.Closed.endedWords(), count(r.OpenCount(), "step", "steps"))
}

// EndedSessionLine is what the same prompt tells the session: a session sent
// the away block, or its one line, would otherwise never learn that it no
// longer stands.
func (r *Record) EndedSessionLine() string {
	if !r.Unacknowledged() {
		return ""
	}
	return fmt.Sprintf("The away mode has ended in this repository: %s. The checks the away mode adds (a question refused, a turn's end held for owed work) no longer hold, and the mode is set again only on the person's word in this session.",
		r.Closed.endedWords())
}

// ModeEndedLine is what a session sent the away block is told once the mode no
// longer holds and no other line says why. Like the other lines of an end it
// names this repository: a session moves between repositories, and the mode may
// still hold in another.
func ModeEndedLine() string {
	return "The away mode has ended in this repository: the checks it adds (a question refused, a turn's end held for owed work) no longer hold, and it is set again only on the person's word in this session."
}

// UnreadLines are what a prompt says while the away record cannot be read: the
// person's line and the session's.
func UnreadLines() (person, session string) {
	return "abcd: the away record cannot be read, so sessions are not told that the mode holds. `abcd mode back` says what stands.",
		"The away record cannot be read, so the checks the away mode adds (a question refused, a turn's end held for owed work) do not hold for this session in this repository."
}

// lapsedUnread reports whether the record holds something the person has not
// read: a queued step, a settled step kept for the person to see, a recorded
// stop, a note of something lost or kept aside, or a watched home-folder directory to tell of (homeDirs, which the
// caller reads from the store: Store.ShownHomeDirsAlarm).
func (r *Record) lapsedUnread(homeDirs bool) bool {
	return homeDirs || r.OpenCount() > 0 || len(r.SettledSteps()) > 0 || len(r.Stops) > 0 || len(r.Notices) > 0
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
