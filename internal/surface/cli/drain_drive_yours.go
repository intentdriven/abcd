package cli

// drain_drive_yours.go keeps what is the person's one step away
// (spc-2611251805244246, "One step away"; step 11): the drive's writer keeps
// .abcd/.work.local/logs/drive-yours.json, written whole by rename each time
// the set of issues that are the person's changes, and `abcd implement status`
// prints it under the drive's state line.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// driveYoursName is the yours file's name in the drive's logs folder, and
// driveYoursRel its path in the checkout.
const (
	driveYoursName = "drive-yours.json"
	driveYoursRel  = driveLogDir + "/" + driveYoursName
)

// driveYoursVersion is the yours file's version; a file of a newer one is
// read as no list.
const driveYoursVersion = 1

// driveYoursMax is the most bytes of a yours file that is read,
// driveYoursShown the most entries read (so the most shown, and the most
// named on stderr), driveYoursText the most bytes of a title or a sentence
// shown (an ask is one of the loop's own wordings, loop.DriveAsk), and
// driveRouteTargetMax the most bytes of a route's id, past the longest whole
// id (a prefix, a dash and twenty digits).
const (
	driveYoursMax       = 1 << 20
	driveYoursShown     = 100
	driveYoursText      = 400
	driveRouteTargetMax = 24
)

// driveLogNameRe is a log's path as the drive names it (driveLogFile): in its
// logs folder, stamped with the instant it opened, -001 to -099 after a name
// already held.
var driveLogNameRe = regexp.MustCompile(`^` + regexp.QuoteMeta(driveLogDir+"/") + `drain-drive-[0-9]{8}T[0-9]{6}Z(-[0-9]{3})?\.log$`)

// The outcomes a yours entry names: the drive's own words, which lead what is
// asked, as in the closing summary.
const (
	driveYoursHandedBack = "handed back"
	driveYoursHeld       = "held"
)

// The routes a yours entry's command is composed from: a record's
// (`abcd <iss-N|itd-N>`) or a run's (`abcd implement status <run-N>`).
const (
	driveRouteRecord = "record"
	driveRouteRun    = "run"
)

// driveYours is the yours file: its version, the drive's log, and each issue
// that is the person's.
type driveYours struct {
	Version int               `json:"version"`
	Log     string            `json:"log"`
	Entries []driveYoursEntry `json:"entries"`
}

// driveYoursEntry is one issue that is the person's: its whole id, its
// outcome's word, its title, what is asked, the route its command is composed
// from, its event's full sentence and when. The file holds no command: one is
// composed on read from the route's whole id alone (driveRouteCommand), so no
// words a file could carry are ever shown as a command to type. Command is
// that composition, set on read for the status and its --json, and never
// written.
type driveYoursEntry struct {
	ID       string    `json:"id"`
	Outcome  string    `json:"outcome"`
	Title    string    `json:"title"`
	Ask      string    `json:"ask"`
	Route    string    `json:"route,omitempty"`
	Target   string    `json:"target,omitempty"`
	Command  string    `json:"command,omitempty"`
	Sentence string    `json:"sentence"`
	At       time.Time `json:"at"`
}

// driveRoute is the route a composed command names: its kind and whole id,
// "" for a command that is not one driveCommand passes.
func driveRoute(command string) (route, target string) {
	c := driveCommand(command)
	if id, ok := strings.CutPrefix(c, "abcd implement status "); ok {
		return driveRouteRun, id
	}
	if id, ok := strings.CutPrefix(c, "abcd "); ok {
		return driveRouteRecord, id
	}
	return "", ""
}

// driveRouteCommand composes the command for an entry of issue id from its
// route: a run's status for a whole run id; the issue itself, or the intent
// draft it was promoted to, for a record. ok is false where the route names
// anything else, a target longer than any whole id among it.
func driveRouteCommand(id, route, target string) (command string, ok bool) {
	if len(target) > driveRouteTargetMax {
		return "", false
	}
	switch route {
	case "":
		return "", target == ""
	case driveRouteRun:
		if loop.ValidRunID(target) {
			return driveCommand("abcd implement status " + target), true
		}
	case driveRouteRecord:
		if (target == id && driveIssueRe.MatchString(target)) || recordid.ValidIntentID(target) {
			return driveCommand("abcd " + target), true
		}
	}
	return "", false
}

// driveYoursEntries are the model's issues that are the person's, as the file
// holds them.
func driveYoursEntries(m *drivescreen.Model) []driveYoursEntry {
	out := []driveYoursEntry{}
	for _, r := range m.Yours() {
		outcome := driveYoursHandedBack
		if r.Outcome == drivescreen.OutcomeHeld {
			outcome = driveYoursHeld
		}
		route, target := driveRoute(r.Command)
		out = append(out, driveYoursEntry{ID: r.Issue, Outcome: outcome, Title: r.Title, Ask: r.Ask, Route: route, Target: target, Sentence: r.Sentence, At: r.Ended})
	}
	return out
}

// keepYours writes the yours file whole where the set of the person's issues
// differs from the one last written: an issue handed back or held is added,
// and one that stops being the person's (opened again under a new run, landed
// later) is taken off. Before this drive has written one, a set with nothing
// in it leaves the last drive's file as it was. A file that cannot be written
// is said in the log once, and a write that succeeds after one is said once
// too, so a later failure is said again; the status reads the file afresh, so
// nothing more is needed there. The caller holds mu.
func (s *driveScreen) keepYours() {
	if s.repoRoot == "" {
		return
	}
	now := driveYoursEntries(s.model)
	if s.yoursWritten && slices.EqualFunc(now, s.yoursLast, func(a, b driveYoursEntry) bool { return a == b }) {
		return
	}
	if !s.yoursWritten && len(now) == 0 {
		return
	}
	if err := writeDriveYours(s.repoRoot, driveYours{Version: driveYoursVersion, Log: s.logPath, Entries: now}); err != nil {
		if !s.yoursFailed {
			s.yoursFailed = true
			s.logLine(s.now(), "the yours file could not be written: "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		}
		return
	}
	if s.yoursFailed {
		s.yoursFailed = false
		s.logLine(s.now(), "the yours file is written again")
	}
	s.yoursWritten, s.yoursLast = true, now
}

// driveYoursTemp is the name of the next temporary file, a seam the tests
// read to plant a link where it will be made.
var driveYoursTemp = func(n int) string {
	return driveYoursName + ".tmp-" + strconv.Itoa(os.Getpid()) + "-" + strconv.Itoa(n)
}

// writeDriveYours writes y whole to the yours file: in the logs folder, opened
// by the walk the log's is (a real directory under real directories, owned by
// this account and written by no other), from a temporary file created
// exclusively and never through a link, renamed over the old file, so a
// reader sees the old list or the new one and never a part.
func writeDriveYours(repoRoot string, y driveYours) error {
	data, err := json.MarshalIndent(y, "", "  ")
	if err != nil {
		return err
	}
	if err := fsutil.EnsureRealDirAll(repoRoot, driveLogDir, 0o700); err != nil {
		return err
	}
	dir, err := fsutil.OpenRealDirIn(repoRoot, driveLogDir)
	if err != nil {
		return err
	}
	defer dir.Close()
	if !driveOwnFolder(dir) {
		return errors.New(driveLogDir + " is not a folder only this account can write")
	}
	var tmp string
	var f *os.File
	for n := 0; ; n++ {
		tmp = driveYoursTemp(n)
		f, err = dir.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0o600)
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrExist) || n >= driveLogNames {
			return err
		}
	}
	_, werr := f.Write(append(data, '\n'))
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = dir.Rename(tmp, driveYoursName)
	}
	if werr != nil {
		_ = dir.Remove(tmp)
	}
	return werr
}

// driveYoursOwner is the user id that owns the yours file fi describes, ok
// false where the system names none: a seam the tests stand another owner of
// the file in with. Only the file's check reads it; the folder's
// (driveOwnFolder) reads its owner itself, so a test that stands another owner
// of the file in still has the folder checked against this account, and the
// file's check is reached past it.
var driveYoursOwner = func(fi fs.FileInfo) (uid int, ok bool) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return int(st.Uid), true
}

// errNoYoursFile is a yours file that is not there.
var errNoYoursFile = errors.New("no drive has kept a yours list in this checkout")

// readDriveYours reads the yours file, since it may have been changed since
// the drive wrote it, as words to show and never to trust: errNoYoursFile
// where there is none, and an error naming why where it cannot be read, is
// newer or is tracked by git. Every string is masked and cut; an entry whose
// id is not a whole issue id, whose outcome is not the drive's word, whose ask
// is not the loop's own wording (loop.DriveAsk) or whose route names anything
// a command may not be composed from is left out, a log that is not a path in
// the drive's logs folder, or that git tracks, is not shown, and each is named
// in notes.
func readDriveYours(repoRoot string) (y driveYours, notes []string, err error) {
	// An absent folder is no list, as a checkout no drive has logged in is.
	if ok, err := fsutil.ProbeRealDirAll(repoRoot, driveLogDir); !ok {
		if err == nil {
			err = errNoYoursFile
		}
		return driveYours{}, nil, err
	}
	dir, err := fsutil.OpenRealDirIn(repoRoot, driveLogDir)
	if err != nil {
		return driveYours{}, nil, err
	}
	defer dir.Close()
	// The writer keeps no list in a folder another account owns or can write
	// (writeDriveYours), so a list found there is not the drive's and is not
	// read; nor is a file there this account does not own. The folder being
	// this account's alone, no other can swap the file between the look and
	// the read.
	if !driveOwnFolder(dir) {
		return driveYours{}, nil, errors.New(driveLogDir + " is not a folder only this account can write, so no list kept there is read")
	}
	if fi, err := dir.Lstat(driveYoursName); err == nil {
		if uid, ok := driveYoursOwner(fi); !ok || uid != driveEuid() {
			return driveYours{}, nil, fmt.Errorf("%s is not this account's, so it is not read", driveYoursRel)
		}
	}
	// Read never blocking on a FIFO or a device at the name, and never
	// through a link (fsutil.ReadGuardedInRoot); and, since a drive keeps the
	// list for this checkout alone and never commits it, never where git
	// tracks it: a list a commit carried is not the drive's
	// (localtier.ReadInRoot).
	data, err := localtier.ReadInRoot(dir, driveYoursName, driveYoursMax)
	var tracked *localtier.Refused
	switch {
	case errors.As(err, &tracked) && tracked.Cause != nil:
		return driveYours{}, nil, fmt.Errorf("%s is refused: git could not say whether the repository tracks it", driveYoursRel)
	case errors.As(err, &tracked):
		return driveYours{}, nil, fmt.Errorf("%s is refused: the repository tracks it, and a drive keeps that list for this checkout alone", driveYoursRel)
	case errors.Is(err, fs.ErrNotExist):
		return driveYours{}, nil, errNoYoursFile
	case errors.Is(err, fsutil.ErrNotRegular):
		return driveYours{}, nil, fmt.Errorf("%s is not a regular file", driveYoursRel)
	case err != nil:
		return driveYours{}, nil, fmt.Errorf("%s cannot be read whole", driveYoursRel)
	}
	// The version is read first, so a newer file whose fields changed is
	// named newer and not malformed.
	var head struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return driveYours{}, nil, fmt.Errorf("%s is not a yours list", driveYoursRel)
	}
	if head.Version > driveYoursVersion {
		return driveYours{}, nil, fmt.Errorf("%s states version %d, newer than this abcd reads (%d)", driveYoursRel, head.Version, driveYoursVersion)
	}
	if head.Version < 1 {
		return driveYours{}, nil, fmt.Errorf("%s states no version", driveYoursRel)
	}
	var raw driveYours
	if err := json.Unmarshal(data, &raw); err != nil {
		return driveYours{}, nil, fmt.Errorf("%s is not a yours list", driveYoursRel)
	}
	mask := termsafe.SanitizeLine
	y = driveYours{Version: raw.Version, Entries: []driveYoursEntry{}}
	if raw.Log != "" {
		// The drive's log is this checkout's alone too: one git tracks, or
		// one git cannot say it does not, is not named.
		var logTracked *localtier.Refused
		switch {
		case !driveLogUnder(raw.Log):
			notes = append(notes, "its log is not a path in "+driveLogDir+" and is not shown")
		case errors.As(localtier.Untracked(repoRoot, raw.Log), &logTracked) && logTracked.Cause != nil:
			notes = append(notes, "git could not say whether the repository tracks its log, so it is not shown")
		case logTracked != nil:
			notes = append(notes, "its log is a file the repository tracks and is not shown")
		default:
			// Masked as well, though the drive's name shape admits nothing
			// to mask, so --json carries what the text shows.
			y.Log = mask(raw.Log)
		}
	}
	// Only the first driveYoursShown entries are read, so a file of many
	// entries left out names at most that many on stderr, and the rest in one
	// line.
	for i, e := range raw.Entries {
		if i == driveYoursShown {
			notes = append(notes, fmt.Sprintf("%d entries past the first %d are not shown", len(raw.Entries)-i, driveYoursShown))
			break
		}
		n := strconv.Itoa(i + 1)
		if !driveIssueRe.MatchString(e.ID) {
			notes = append(notes, "entry "+n+" is left out: its id is not a whole issue id")
			continue
		}
		if e.Command != "" {
			// The drive writes no command; one in the file was put there by
			// something else, and is never shown.
			notes = append(notes, "entry "+n+" ("+e.ID+") holds a command, which is not shown: a command is composed from the route")
		}
		if e.Outcome != driveYoursHandedBack && e.Outcome != driveYoursHeld {
			notes = append(notes, "entry "+n+" ("+e.ID+") is left out: its outcome is not the drive's word")
			continue
		}
		// What is asked is one of the loop's own wordings, word for word, or
		// nothing (dcn-2612051002087725): an entry asking in any other words was not
		// written by the drive, so none of it is shown.
		if e.Ask != "" && !loop.DriveAsk(e.Ask) {
			notes = append(notes, "entry "+n+" ("+e.ID+") is left out: its ask is not the drive's wording")
			continue
		}
		command, ok := driveRouteCommand(e.ID, e.Route, e.Target)
		if !ok {
			notes = append(notes, "entry "+n+" ("+e.ID+") is left out: its route names nothing a command may be composed from")
			continue
		}
		y.Entries = append(y.Entries, driveYoursEntry{ID: e.ID, Outcome: e.Outcome,
			Title: mask(driveCutBytes(e.Title, driveYoursText)), Ask: e.Ask,
			Route: e.Route, Target: e.Target, Command: command,
			Sentence: mask(driveCutBytes(e.Sentence, driveYoursText)), At: e.At})
	}
	return y, notes, nil
}

// driveLogUnder reports whether p is a path in the drive's logs folder, as
// the drive names its log: directly in that folder, and of the drive's own
// name shape, so no space, no rune a mask would change and no more than a
// stamp's length.
func driveLogUnder(p string) bool {
	return driveLogNameRe.MatchString(p) && fsutil.ValidRelPath(p) && termsafe.SanitizeLine(p) == p
}

// driveYoursIn is the yours list `abcd implement status` shows, nil where it
// shows none: a file that is not there, or a logs folder that is not, shows
// nothing and says nothing, as a missing state file does
// (dcn-2611280725158656); one that cannot be read or is newer shows nothing
// and says why on stderr, and what of a list was not shown is named there.
func driveYoursIn(root string, stderr io.Writer) *driveYours {
	y, notes, err := readDriveYours(root)
	switch {
	case errors.Is(err, errNoYoursFile):
		return nil
	case err != nil:
		fmt.Fprintf(stderr, "abcd: no yours list — %s\n", termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		return nil
	}
	for _, n := range notes {
		fmt.Fprintln(stderr, noteLine("yours list: "+n))
	}
	return &y
}

// driveYoursWidth is the width the yours list is wrapped to, a seam the
// tests pin.
var driveYoursWidth = boardWidth

// renderDriveYours prints the yours list under the drive's state line: the
// log's path, whole; then each entry with the yours mark, its whole id and
// its title; what is asked, led by the outcome's word (handed back or held),
// as the closing summary leads it; and its command whole on a line of its
// own, each wrapped at word breaks.
func renderDriveYours(w io.Writer, y *driveYours) {
	if y == nil {
		return
	}
	f := drivescreen.Frame{Look: drivescreen.LookPlain, UTF8: term.UTF8Locale(os.Getenv)}
	width := driveYoursWidth(w)
	if y.Log != "" {
		// A path is kept whole, as a command is, so it can be copied.
		fmt.Fprintf(w, "  log: %s\n", f.Mask(y.Log))
	}
	if len(y.Entries) == 0 {
		return
	}
	fmt.Fprintln(w, "  yours, to decide or to fix:")
	// Each wrapped row is drawn as a field: a title is another author's
	// words, and a row of it opening with the Run line's word is quoted, so
	// no row of the list reads as a command the person is told to run.
	sf := summaryFrame(w, false)
	for _, e := range y.Entries {
		// The id is one word, so the wrap never breaks it.
		for i, l := range f.Wrap(e.ID+" "+e.Title, width-6) {
			lead := "      "
			if i == 0 {
				lead = "    ! "
			}
			fmt.Fprintln(w, lead+wholeField(sf, l))
		}
		ask := e.Outcome
		if e.Ask != "" {
			ask += ": " + e.Ask
		}
		for _, l := range f.Wrap(ask, width-6) {
			fmt.Fprintln(w, "      "+wholeField(sf, l))
		}
		if e.Command != "" {
			fmt.Fprintln(w, "      "+f.Mask(e.Command))
		}
	}
}
