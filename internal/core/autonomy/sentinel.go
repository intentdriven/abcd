package autonomy

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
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

// SentinelAlarm is the stop check's read of the sentinel: "" unless rec holds
// at now, laid a sentinel, and the file is absent. Any other failure to read
// it (a folder this account cannot search) is no alarm: the alarm is for a
// file that has gone, not for one that cannot be seen.
func (s Store) SentinelAlarm(rec *Record, now time.Time) string {
	if rec == nil || !rec.SentinelLaid || !rec.Holds(now) {
		return ""
	}
	if _, err := os.Lstat(s.SentinelPath()); !errors.Is(err, fs.ErrNotExist) {
		return ""
	}
	return fmt.Sprintf("%s, which the away mode laid when it began at %s, has gone: part of the home folder may have been deleted. "+
		"Stop starting programs, check what is left of the home folder, and leave this for the person.",
		abcdhome.Display(SentinelDir, s.rootSHA), showTime(rec.Start))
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
