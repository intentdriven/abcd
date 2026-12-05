package cli

// drain_drive_yours.go keeps what is the person's one step away
// (spc-2611251805244246, "One step away"; step 11): the drive's writer keeps
// .abcd/.work.local/logs/drive-yours.json, written whole by rename each time
// an event makes an issue the person's, and `abcd implement status` prints it
// under the drive's state line.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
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

// driveYoursMax is the most bytes of a yours file that is read.
const driveYoursMax = 1 << 20

// driveYours is the yours file: its version, the drive's log, and each issue
// that is the person's.
type driveYours struct {
	Version int               `json:"version"`
	Log     string            `json:"log"`
	Entries []driveYoursEntry `json:"entries"`
}

// driveYoursEntry is one issue that is the person's: its whole id, its title,
// what is asked, the command for it, its event's full sentence and when.
type driveYoursEntry struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Ask      string    `json:"ask"`
	Command  string    `json:"command"`
	Sentence string    `json:"sentence"`
	At       time.Time `json:"at"`
}

// keepYours writes the yours file whole where ev, an event that may need a
// person, made its issue the person's; any other event leaves the file as it
// was. A file that cannot be written is said in the log. The caller holds mu.
func (s *driveScreen) keepYours(ev drivescreen.Event) {
	if !ev.Acts || ev.Issue == "" || s.repoRoot == "" {
		return
	}
	if r := s.model.Find(ev.Issue); r == nil || !r.Yours() {
		return
	}
	y := driveYours{Version: driveYoursVersion, Log: s.logPath, Entries: []driveYoursEntry{}}
	for _, r := range s.model.Yours() {
		y.Entries = append(y.Entries, driveYoursEntry{ID: r.Issue, Title: r.Title, Ask: r.Ask, Command: r.Command, Sentence: r.Sentence, At: r.Ended})
	}
	if err := writeDriveYours(s.repoRoot, y); err != nil {
		s.logLine(s.now(), "the yours file could not be written: "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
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

// errNoYoursFile is a yours file that is not there.
var errNoYoursFile = errors.New("no drive has kept a yours list in this checkout")

// readDriveYours reads the yours file, every string masked, since the file
// may have been changed since the drive wrote it: errNoYoursFile where there
// is none, and an error naming why where it cannot be read or is newer.
func readDriveYours(repoRoot string) (driveYours, error) {
	dir, err := fsutil.OpenRealDirIn(repoRoot, driveLogDir)
	if errors.Is(err, fs.ErrNotExist) {
		return driveYours{}, errNoYoursFile
	}
	if err != nil {
		return driveYours{}, err
	}
	defer dir.Close()
	f, err := dir.OpenFile(driveYoursName, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return driveYours{}, errNoYoursFile
	}
	if err != nil {
		return driveYours{}, fmt.Errorf("%s cannot be read", driveYoursRel)
	}
	defer f.Close()
	if fi, err := f.Stat(); err != nil || !fi.Mode().IsRegular() {
		return driveYours{}, fmt.Errorf("%s is not a regular file", driveYoursRel)
	}
	data, err := io.ReadAll(io.LimitReader(f, driveYoursMax+1))
	if err != nil || len(data) > driveYoursMax {
		return driveYours{}, fmt.Errorf("%s cannot be read whole", driveYoursRel)
	}
	var y driveYours
	if err := json.Unmarshal(data, &y); err != nil {
		return driveYours{}, fmt.Errorf("%s is not a yours list", driveYoursRel)
	}
	if y.Version > driveYoursVersion {
		return driveYours{}, fmt.Errorf("%s states version %d, newer than this abcd reads (%d)", driveYoursRel, y.Version, driveYoursVersion)
	}
	if y.Version < 1 {
		return driveYours{}, fmt.Errorf("%s states no version", driveYoursRel)
	}
	mask := termsafe.SanitizeLine
	y.Log = mask(y.Log)
	for i, e := range y.Entries {
		y.Entries[i] = driveYoursEntry{ID: mask(e.ID), Title: mask(e.Title), Ask: mask(e.Ask), Command: mask(e.Command), Sentence: mask(e.Sentence), At: e.At}
	}
	return y, nil
}

// driveYoursIn is the yours list `abcd implement status` shows, nil where it
// shows none: a file that is not there shows nothing and says nothing, as a
// missing state file does (dcn-2611280725158656); one that cannot be read or
// is newer shows nothing and says why on stderr.
func driveYoursIn(root string, stderr io.Writer) *driveYours {
	y, err := readDriveYours(root)
	switch {
	case errors.Is(err, errNoYoursFile):
		return nil
	case err != nil:
		fmt.Fprintf(stderr, "abcd: no yours list — %s\n", termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		return nil
	}
	return &y
}

// driveYoursWidth is the width the yours list is wrapped to, a seam the
// tests pin.
var driveYoursWidth = boardWidth

// renderDriveYours prints the yours list under the drive's state line: the
// log's path, then each entry with its mark and whole id, its title, what is
// asked wrapped at word breaks, and its command whole on a line of its own.
func renderDriveYours(w io.Writer, y *driveYours) {
	if y == nil {
		return
	}
	f := drivescreen.Frame{Look: drivescreen.LookPlain, UTF8: term.UTF8Locale(os.Getenv)}
	width := driveYoursWidth(w)
	if y.Log != "" {
		fmt.Fprintf(w, "  log: %s\n", f.Mask(y.Log))
	}
	if len(y.Entries) == 0 {
		return
	}
	fmt.Fprintln(w, "  yours, to decide or to fix:")
	for _, e := range y.Entries {
		// The id is one word, so the wrap never breaks it.
		for i, l := range f.Wrap(e.ID+" "+e.Title, width-6) {
			lead := "      "
			if i == 0 {
				lead = "    ! "
			}
			fmt.Fprintln(w, lead+l)
		}
		if e.Ask != "" {
			for _, l := range f.Wrap(e.Ask, width-6) {
				fmt.Fprintln(w, "      "+l)
			}
		}
		if e.Command != "" {
			fmt.Fprintln(w, "      "+f.Mask(e.Command))
		}
	}
}
