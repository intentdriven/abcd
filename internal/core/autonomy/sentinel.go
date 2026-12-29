package autonomy

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The away sentinel (iss-2612170710530084, the retrospective's fix 6). A
// program an agent started deleted part of the home folder while a session
// worked, and it was found two minutes later only because a forge call
// happened to fail. While the person is away nobody would notice at all. So
// the away mode lays one small file of its own under abcd's home as it
// begins, apart from the away store, and records that it did
// (Record.SentinelLaid); the stop check, while the record holds, looks for it
// with one Lstat and, when it has gone, says so loudly. The check writes
// nothing. A record that has ended, or that never laid one (a record an older
// abcd wrote), is never checked, so the person ending the mode, or removing
// the away store by hand, raises no alarm. The file is left in place when
// the mode ends, and laid again at the next start.

// SentinelDir is the sentinels' folder below abcd's home: one file per
// repository, named by its root commit, outside the away store's folder, so
// a delete that reaches one need not reach the other first.
const SentinelDir = "away-sentinels"

// SentinelPath is the repository's sentinel file below home.
func (s Store) SentinelPath() string { return abcdhome.Path(s.home, SentinelDir, s.rootSHA) }

// laySentinel writes the repository's sentinel through fsutil's atomic
// writer, making the folder owner-only on the way.
func (s Store) laySentinel(now time.Time) error {
	dir, err := fsutil.EnsureHomeScope(s.home, abcdhome.Rel(SentinelDir), abcdhome.DirMode)
	if err != nil {
		return err
	}
	defer dir.Close()
	body := "abcd away sentinel: laid when the away mode began at " + now.UTC().Format(time.RFC3339) +
		"; the stop check looks for it while the mode holds, and its absence says part of the home folder may have been deleted.\n"
	return fsutil.WriteFileAtomicInRoot(dir, s.rootSHA, []byte(body), abcdhome.FileMode)
}

// sentinelGone reports whether rec, not yet ended or read by the person,
// laid a sentinel that is now absent.
func (s Store) sentinelGone(rec *Record) bool {
	if !rec.unreadByPerson() || !rec.SentinelLaid {
		return false
	}
	_, err := os.Lstat(s.SentinelPath())
	return errors.Is(err, fs.ErrNotExist)
}

// sentinelGoneNote is what the person is told when the mode is ended,
// acknowledged or set again (did) over a sentinel that has gone, "" when
// sentinelGone is false. It is called before the write that ends the
// record's unread state.
func (s Store) sentinelGoneNote(rec *Record, did string, now time.Time) string {
	if !s.sentinelGone(rec) {
		return ""
	}
	return fmt.Sprintf("the away sentinel %s had gone when %s at %s: part of the home folder may have been deleted",
		abcdhome.Display(SentinelDir, s.rootSHA), did, showTime(now))
}

// SentinelAlarm is the stop check's read of the sentinel: "" unless rec is
// watched at now (Record.Watched), laid a sentinel, and the file is absent.
// Any other failure to read it (a folder this account cannot search) is no
// alarm: the alarm is for a file that has gone, not for one that cannot be
// seen.
func (s Store) SentinelAlarm(rec *Record, now time.Time) string {
	return awayWords(rec, now, s.sentinelFound(rec, now))
}

// sentinelFound says the sentinel has gone, "" when rec is not watched, laid
// none, or it stands.
func (s Store) sentinelFound(rec *Record, now time.Time) string {
	if rec == nil || !rec.SentinelLaid || !rec.Watched(now) {
		return ""
	}
	if _, err := os.Lstat(s.SentinelPath()); !errors.Is(err, fs.ErrNotExist) {
		return ""
	}
	return fmt.Sprintf("%s, which the away mode laid when it began at %s, has gone: part of the home folder may have been deleted.",
		abcdhome.Display(SentinelDir, s.rootSHA), showTime(rec.Start))
}

// alarmAdvice closes each away alarm: what the agent does on reading it.
const alarmAdvice = "Stop starting programs, check what is left of the home folder, and leave this for the person."

// AwayAlarm is the stop check's whole read of the home folder while away:
// the sentinel's alarm and the watched directories' (homewatch.go), either or
// both, the advice said once. "" when neither is raised.
func (s Store) AwayAlarm(rec *Record, now time.Time) string {
	return awayWords(rec, now, s.sentinelFound(rec, now), s.watchedFound(rec, now))
}

// awayWords is an alarm over what was found: each finding that is not empty,
// then the advice, once. "" when nothing was found. Where rec is watched at
// now only because an agent's session closed the away mode, the alarm opens
// by saying so and naming what ends the check: the person may be back and
// moving folders, and nothing else tells them. It goes first so that a front
// door that cuts a long line keeps it.
func awayWords(rec *Record, now time.Time, found ...string) string {
	var said []string
	for _, f := range found {
		if f != "" {
			said = append(said, f)
		}
	}
	if len(said) == 0 {
		return ""
	}
	if c := rec.AgentClosing(now); c != nil {
		who := "An agent's session ended the away mode at " + showTime(c.At)
		if c.MarkLost {
			who = "Who ended the away mode at " + showTime(c.At) + " is not known"
		}
		said = append([]string{who + ", and this check goes on until the person runs `abcd mode back --ack` at their own terminal, which is also what to do if they made the change themselves."}, said...)
	}
	return strings.Join(append(said, alarmAdvice), " ")
}

// JudgeAlarm is the stop's verdict while the away record holds and the
// home-folder alarm is raised, in place of every other judgement
// (iss-2612222340007263). The stop is held once for a session, the alarm the
// whole reason. After that, or where the block would pass the host's cap, it
// lets the stop go, giving the person the alarm and recording the stop.
// Nothing but the alarm is judged or marked as shown: AlarmHeldFor, the alarm
// under this record, is set only where the hold is made. The session's wakes
// are kept.
func JudgeAlarm(alarm string, rec *Record, in StopInput, st SessionState, now time.Time) Verdict {
	next, _ := KeepWakes(st, in.SessionCrons, now)
	next, _ = NewChain(next, in.StopHookActive)
	next.SchemaVersion = SchemaVersion
	line := "abcd: " + alarm
	held := hashText(rec.Start.UTC().Format(time.RFC3339Nano) + "\x00" + alarm)
	v := Verdict{Save: true, State: next}
	forced := false
	if next.AlarmHeldFor != held {
		if h, ok := heldAfterAll(v, in, st); ok {
			h.Reason, h.State.AlarmHeldFor = line, held
			return h
		}
		forced = true
	}
	v.SystemMessage = line
	v.State.State, v.State.NextLook, v.State.Blocks = StateStopped, time.Time{}, 0
	v.Stop = &Stop{Kind: StopAlarm, PossiblyForcedByCap: forced}
	return v
}

// FoldSentinelAlarm puts the alarm, headed "abcd: ", ahead of everything
// else the verdict says: first in the agent's reason on a held stop,
// otherwise as the person's line, ahead of any line already there.
func FoldSentinelAlarm(v Verdict, alarm string) Verdict {
	if alarm == "" {
		return v
	}
	alarm = "abcd: " + alarm
	switch {
	case v.Block:
		v.Reason = alarm + "\n\n" + v.Reason
	case v.SystemMessage != "":
		v.SystemMessage = alarm + " " + v.SystemMessage
	default:
		v.SystemMessage = alarm
	}
	return v
}
