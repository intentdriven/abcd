package autonomy

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// The home folder's watched directories (iss-2612201912320408). The away
// sentinel (sentinel.go) sees a delete only once it reaches abcd's own
// folder; on 17 Dec a delete removed ~/.config whole and most of ~/go and was
// stopped before it got there, so nothing was said. So the away mode, as it
// begins, also records in the away record the home folder's top-level real
// directories (Record.HomeDirs): judged by Lstat, so links and plain files,
// which programs make and remove all the time, are left out; each by its
// name and, when it is on the home folder's own device, its inode number,
// never what is in it; and
// at most MaxHomeDirs within homeDirsBudget, the rest counted in
// Record.HomeDirsUnwatched and not watched, like a name that is not valid
// UTF-8 or not one plain path element. The stop check, while the record is
// watched (Record.Watched), Lstats each name and raises the sentinel's alarm, naming every one
// that is absent, no longer a directory, or a different directory made
// under the same name on the home's device (replaced: a new inode number).
// The device number is never compared: it is not stable over a restart, and
// a mount point (a directory on another device) is watched by its name
// alone, so mounting or unmounting it is no alarm. A read that fails for any
// other reason is
// no alarm, and the check reads and writes nothing else. A record with no
// list (one an older abcd wrote) is never checked, and a lost or unreadable
// record ends the check, as it ends the sentinel's. Setting the mode again
// over a record the person has not yet ended or read carries its whole watch,
// adding to it only, and tells the person what is already missing; `abcd mode
// back` names what is missing as it ends the mode, with what an unread
// agent's close found (ShownHomeDirsAlarm). The check sees a directory removed or
// replaced, not one emptied: a delete stopped inside a directory leaves it
// standing, and nothing is said.

// MaxHomeDirs is the most top-level directories of the home folder the away
// mode records and the stop check watches.
const MaxHomeDirs = 64

// homeDirsBudget bounds the list in the record's indented JSON (homeDirCost
// per directory): 64 directories with short names and their identities fit.
// Entries past it are counted as not watched, like those past MaxHomeDirs.
// The queue's, stops' and hand-backs' budgets are each counted on the part
// alone, without the indent the part carries inside the record, so the four
// budgets do not by themselves bound the whole; every write fits the whole
// record instead (Store.update calls Record.Fit), the oldest stops and
// hand-backs giving way, counted.
const homeDirsBudget = 6 << 10

// shownHomeDirs is how many missing directories the alarm names before it
// counts the rest.
const shownHomeDirs = 8

// shownNameBytes is the most of a name the alarm shows; a longer name is cut
// at a rune boundary, marked, and told apart by a short hash of the whole.
const shownNameBytes = 96

// HomeDir is one watched directory: its name below the home folder and its
// inode number when the mode began, which a directory made again under the
// same name does not share. Ino is zero for a directory on another device
// than the home folder's (a mount point) and where the platform gives none,
// and the directory is then watched by its name alone.
type HomeDir struct {
	Name string `json:"name"`
	Ino  uint64 `json:"ino,omitempty"`
}

// homeDirCost is what one directory adds to the record's indented JSON: the
// object at two levels deep, its four spaces of leading indent, a comma and
// a newline.
func homeDirCost(h HomeDir) int {
	raw, _ := json.MarshalIndent(h, "    ", "  ")
	return len(raw) + 6
}

// HomeDirNames are the names of the directories the record watches.
func (r *Record) HomeDirNames() []string {
	if r == nil {
		return nil
	}
	names := make([]string, 0, len(r.HomeDirs))
	for _, h := range r.HomeDirs {
		names = append(names, h.Name)
	}
	return names
}

// listHomeDirs is the home folder's top-level real directories, judged by
// Lstat, in name order, with their identities, and how many real directories
// it leaves unwatched. A directory whose name is not one plain path element
// or not valid UTF-8 (which the record's JSON would rewrite, so that it read
// as gone at every check) is counted as unwatched and never recorded, and so
// is an entry whose Lstat fails for any reason but its absence. fitHomeDirs
// caps the result.
func (s Store) listHomeDirs() ([]HomeDir, int, error) {
	entries, err := os.ReadDir(s.home)
	if err != nil {
		return nil, 0, err
	}
	homeDev, homeOK := s.homeDev()
	var dirs []HomeDir
	unwatched := 0
	for _, e := range entries {
		name := e.Name()
		fi, err := os.Lstat(filepath.Join(s.home, name))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			continue // gone since the read: nothing to watch
		case err != nil:
			unwatched++ // it cannot be seen, so it may be a directory
			continue
		case !fi.IsDir():
			continue
		case !homeDirName(name) || !utf8.ValidString(name):
			unwatched++
			continue
		}
		dirs = append(dirs, homeDirEntry(name, fi, homeDev, homeOK))
	}
	dirs, over := fitHomeDirs(dirs)
	return dirs, unwatched + over, nil
}

// fitHomeDirs keeps dirs in order, once per name, at most MaxHomeDirs and
// within homeDirsBudget of the record's JSON, and counts those it leaves
// out.
func fitHomeDirs(dirs []HomeDir) ([]HomeDir, int) {
	var kept []HomeDir
	seen := map[string]bool{}
	over, size := 0, 0
	for _, h := range dirs {
		if seen[h.Name] {
			continue
		}
		seen[h.Name] = true
		if len(kept) == MaxHomeDirs || size+homeDirCost(h) > homeDirsBudget {
			over++
			continue
		}
		kept = append(kept, h)
		size += homeDirCost(h)
	}
	return kept, over
}

// homeDirName reports whether name is one path element below the home
// folder, so a recorded name never reads outside it.
func homeDirName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\\\x00")
}

// homeDirState is what the check found of a missing watched directory.
type homeDirState int

const (
	homeDirGone homeDirState = iota
	homeDirNotDir
	homeDirReplaced
)

// missingHomeDir is one watched directory the check found missing.
type missingHomeDir struct {
	name  string
	state homeDirState
}

func (m missingHomeDir) String() string {
	how := "gone"
	switch m.state {
	case homeDirNotDir:
		how = "no longer a directory"
	case homeDirReplaced:
		how = "replaced"
	}
	return showHomeDir(m.name) + " (" + how + ")"
}

// showHomeDir is a name as the alarm shows it: quoted, so a name chosen
// elsewhere (a clone, an unpacked archive) reads as data and never as abcd's
// own words, with every control and invisible rune escaped by the quoting;
// a name past shownNameBytes is cut at a rune boundary, marked with an
// ellipsis outside the quotes, and told apart by a short hash of the whole.
func showHomeDir(name string) string {
	if len(name) <= shownNameBytes {
		return strconv.Quote("~/" + name)
	}
	cut := name[:shownNameBytes]
	for !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	return strconv.Quote("~/"+cut) + "… [" + shortHash(name) + "]"
}

// missingHomeDirs is every directory rec watches that is now absent, no
// longer a directory, or a directory other than the one recorded. A read
// that fails for any other reason is not missing.
func (s Store) missingHomeDirs(rec *Record) []missingHomeDir {
	homeDev, homeOK := s.homeDev()
	var missing []missingHomeDir
	for _, h := range rec.HomeDirs[:min(len(rec.HomeDirs), MaxHomeDirs)] {
		if !homeDirName(h.Name) {
			continue
		}
		fi, err := os.Lstat(filepath.Join(s.home, h.Name))
		if state, ok := judgeHomeDir(h, fi, err, homeDev, homeOK); ok {
			missing = append(missing, missingHomeDir{name: h.Name, state: state})
		}
	}
	return missing
}

// homeDevOf reads the home folder's device; a test stands in for a second
// volume through it.
var homeDevOf = dirID

// homeDev is the device the home folder is on, read from the folder the home
// path leads to, so a home reached through a link keeps its directories'
// inode numbers; ok is false when it cannot be read or the platform gives
// none.
func (s Store) homeDev() (uint64, bool) {
	fi, err := os.Stat(s.home)
	if err != nil {
		return 0, false
	}
	dev, _, ok := homeDevOf(fi)
	return dev, ok
}

// homeDirEntry is the watch entry for the top-level directory name that fi,
// its Lstat, describes: its inode number only when it is on the home
// folder's own device (homeDev, when homeOK), so a mount point is watched by
// its name alone.
func homeDirEntry(name string, fi fs.FileInfo, homeDev uint64, homeOK bool) HomeDir {
	h := HomeDir{Name: name}
	if dev, ino, ok := dirID(fi); ok && homeOK && dev == homeDev {
		h.Ino = ino
	}
	return h
}

// judgeHomeDir is what the check makes of the watched directory h from its
// Lstat now (fi, err): the state it is missing in, or ok false when it is
// not missing. A read that fails for any reason but absence is not missing.
// Replaced is judged by the inode number alone, and only for a directory now
// on the home folder's own device: a device number renumbered by a restart
// changes nothing, and neither does something mounted over the directory.
func judgeHomeDir(h HomeDir, fi fs.FileInfo, err error, homeDev uint64, homeOK bool) (homeDirState, bool) {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return homeDirGone, true
	case err != nil:
		return 0, false
	case !fi.IsDir():
		return homeDirNotDir, true
	case h.Ino != 0 && homeOK:
		if dev, ino, ok := dirID(fi); ok && dev == homeDev && ino != h.Ino {
			return homeDirReplaced, true
		}
	}
	return 0, false
}

// HomeDirsAlarm is the stop check's read of the watched directories: "" unless
// rec is watched at now (Record.Watched), recorded some, and at least one is
// now absent, no longer a directory, or replaced, each such named. Any other
// failure to read one (a home folder this account cannot search) is no
// alarm: the alarm is for a directory that has gone, not for one that
// cannot be seen.
func (s Store) HomeDirsAlarm(rec *Record, now time.Time) string {
	return awayWords(rec, now, s.watchedFound(rec, now))
}

// watchedFound is what the stop check finds of the watched directories for
// rec at now, "" when it is not watched or none is missing.
func (s Store) watchedFound(rec *Record, now time.Time) string {
	if rec == nil || len(rec.HomeDirs) == 0 || !rec.Watched(now) {
		return ""
	}
	return homeDirsFound(s.missingHomeDirs(rec))
}

// homeDirsFound says which directories are missing, "" when missing is empty.
// It dates nothing: a directory carried from an earlier record may have gone
// before the record now holding was set.
func homeDirsFound(missing []missingHomeDir) string {
	if len(missing) == 0 {
		return ""
	}
	parts := make([]string, 0, shownHomeDirs)
	for _, m := range missing[:min(len(missing), shownHomeDirs)] {
		parts = append(parts, m.String())
	}
	shown := strings.Join(parts, ", ")
	if n := len(missing) - shownHomeDirs; n > 0 {
		shown += fmt.Sprintf(" and %d more", n)
	}
	return "Of the home folder's top-level directories the away mode watches, " + shown +
		": part of the home folder may have been deleted."
}

// homeDirsAlarm is the alarm naming missing, "" when it is empty.
func homeDirsAlarm(missing []missingHomeDir) string {
	return awayWords(nil, time.Time{}, homeDirsFound(missing))
}

// watchHomeDirs is the list SetAway records over cur, the record stored
// before it, and how many real directories it leaves unwatched. When cur is
// carried, its whole watch comes first, with the identities it recorded, so
// a directory already missing goes on raising the alarm and a re-set only
// ever adds; alarm names what is already missing, for the person. The home
// folder's top-level real directories now follow. When the home folder
// cannot be listed, err says why and cur's watch alone is kept.
func (s Store) watchHomeDirs(cur *Record) (dirs []HomeDir, unwatched int, alarm string, err error) {
	var kept []HomeDir
	carried := cur.unreadByPerson()
	if carried {
		kept = append(kept, cur.HomeDirs[:min(len(cur.HomeDirs), MaxHomeDirs)]...)
		alarm = homeDirsAlarm(s.missingHomeDirs(cur))
	}
	fresh, unwatched, err := s.listHomeDirs()
	if err != nil && carried {
		unwatched = cur.HomeDirsUnwatched
	}
	// A fresh directory under a name already kept is that name's entry,
	// with the identity first recorded, and is neither added nor counted.
	dirs, over := fitHomeDirs(append(kept, fresh...))
	return dirs, unwatched + over, alarm, err
}

// ShownHomeDirsAlarm is what a view shows the person of the watched
// directories at now. While rec shows them an agent's closing
// (Record.AgentClosing), or holds carrying one they have not read: what that
// close found missing beside what is missing now (closingHomeDirsAlarm).
// While it holds otherwise: the stop check's alarm. Once it has ended by its
// time unclosed, where the stop check no longer looks: what is missing now
// and how the person ends the record. Otherwise "".
func (s Store) ShownHomeDirsAlarm(rec *Record, now time.Time) string {
	if c := rec.AgentClosing(now); c != nil {
		return s.closingHomeDirsAlarm(rec, c)
	}
	switch {
	case rec.Holds(now) && rec.carriedUnread():
		return s.closingHomeDirsAlarm(rec, rec.CarriedFromAgent)
	case rec.Holds(now):
		return s.HomeDirsAlarm(rec, now)
	case rec.Lapsed(now):
		found := homeDirsFound(s.missingHomeDirs(rec))
		if found == "" {
			return ""
		}
		return fmt.Sprintf("%s The away window ended at %s and its record is not yet closed: `abcd mode back` at the person's own terminal closes it, which is also what to do if they made the change themselves. %s",
			found, showTime(rec.Ends()), alarmAdvice)
	}
	return ""
}

// closingHomeDirsAlarm is what the closing c of rec says of the watched
// directories, for the person (closedThenNow).
func (s Store) closingHomeDirsAlarm(rec *Record, c *Closing) string {
	return closedThenNow(c, s.missingHomeDirs(rec), len(rec.HomeDirs) > 0)
}

// closedThenNow is the watched directories missing when c was made, as it
// kept them, then those missing now (missing). A directory made again under
// its name since the close stays told by the first part. c nil keeps none;
// "" when neither names one. watched says the record still has a watch to
// read now from: with none, nothing says whether any is missing.
func closedThenNow(c *Closing, missing []missingHomeDir, watched bool) string {
	then, now := closedHomeDirsWords(c), homeDirsAlarm(missing)
	switch {
	case then == "":
		return now
	case now == "" && !watched:
		return then + " The record no longer watches them, so whether any is missing now is not known. " + alarmAdvice
	case now == "":
		return then + " None of them is missing now. " + alarmAdvice
	}
	return then + " " + now
}

// closedHomeDirsWords is the watched directories c found missing, in the
// words a view shows: "" when it found none. A list longer than a close
// keeps is cut there, the rest counted.
func closedHomeDirsWords(c *Closing) string {
	if c == nil || len(c.HomeDirsMissing) == 0 {
		return ""
	}
	shown := c.HomeDirsMissing[:min(len(c.HomeDirsMissing), shownHomeDirs)]
	list := strings.Join(shown, ", ")
	if n := c.HomeDirsMissingMore + len(c.HomeDirsMissing) - len(shown); n > 0 {
		list += fmt.Sprintf(" and %d more", n)
	}
	return "When the away mode was closed at " + showTime(c.At) +
		", of the home folder's top-level directories it watched, these had been found missing: " + list + "."
}

// keepHomeDirsMissing keeps on c what was missing when it was made, as the
// alarm shows each, at most shownHomeDirs, the rest counted. earlier is the
// unread agent's closing that the closed record carries, or nil: its list
// comes first, so a directory made again since then stays told, and each name
// is kept once. The directories earlier only counted have no names to match,
// so the count is the larger of its total and the names held, never their
// sum.
func (c *Closing) keepHomeDirsMissing(earlier *Closing, missing []missingHomeDir) {
	var all []string
	named := map[string]bool{}
	add := func(entry string) {
		// An entry is the quoted name, then its state in brackets.
		name := entry
		if i := strings.LastIndex(entry, " ("); i >= 0 {
			name = entry[:i]
		}
		if !named[name] {
			named[name] = true
			all = append(all, entry)
		}
	}
	total := 0
	if earlier != nil {
		for _, e := range earlier.HomeDirsMissing {
			add(e)
		}
		total = len(earlier.HomeDirsMissing) + earlier.HomeDirsMissingMore
	}
	for _, m := range missing {
		add(m.String())
	}
	c.HomeDirsMissing = nil
	if n := min(len(all), shownHomeDirs); n > 0 {
		c.HomeDirsMissing = all[:n]
	}
	c.HomeDirsMissingMore = max(total, len(all)) - len(c.HomeDirsMissing)
}
