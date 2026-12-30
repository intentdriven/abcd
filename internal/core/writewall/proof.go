package writewall

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// The proof tries to write where the wall refuses writing, from inside whatever
// process tree it was started in. It never puts itself under a wall: that would
// prove a wall of its own and nothing about the run. Where a runner's step is
// started through cmd/write-proof, that program raises the wall first and the
// proof runs in the process that then becomes the step.
//
// It must be safe where there is no wall, since that is what it is for, and
// safe when it is killed at any moment. So it opens a file that is there for
// writing and closes it, writing nothing and cutting nothing; it makes only a
// file of a random name of its own, never a listed name; and it stops at the
// first write that gets through. On a runner the forge throws away after the
// job, where a file left behind harms nobody, it also makes each listed file
// that is missing (prover.create), and takes it away.

// proofPrefix starts the name of the one kind of file the proof makes.
const proofPrefix = ".abcd-write-proof-"

// Outcome is a proof's verdict, and its exit status.
type Outcome int

const (
	// AllRefused: every try was refused by the system, and there was one.
	AllRefused Outcome = 0
	// GotThrough: a write got through.
	GotThrough Outcome = 1
	// NotProved: nothing was refused, and nothing got through.
	NotProved Outcome = 2
)

// Report is what a proof found.
type Report struct {
	// Refused counts the tries the system refused.
	Refused int
	// Through is where a write got through, "" when none did.
	Through string
	// Left is a file the proof made there and could not take away.
	Left string
	// Untried names each listed path the proof could not try, with why.
	Untried []string
	// Unshown counts the listed paths that are there and were not shown to be
	// refused: a try that failed for another reason, or none that could be made.
	Unshown int
	// Unread is true where part of the list could not be read at all, so what
	// was tried is not the whole of it.
	Unread bool
}

// Outcome is the report's verdict.
func (r Report) Outcome() Outcome {
	switch {
	case r.Through != "":
		return GotThrough
	case r.Refused == 0, r.Unread:
		return NotProved
	}
	return AllRefused
}

// proofList is what the proof tries: the list, less each folder the wall
// leaves off for where it leads. The proof follows a link, so trying one of
// those would write the home itself and read as no wall at all.
func proofList(r Request) []Listed {
	homes := bothSpellings(r.Homes)
	return slices.DeleteFunc(protectedList(r), func(l Listed) bool {
		end, _ := follow(l.Path)
		if !leadsToAHome(l, end, homes) {
			return false
		}
		r.note(false, leftOff, l.Path)
		return true
	})
}

// open is the one call each try makes, for a test to answer as a wall would.
var open = os.OpenFile

// made runs between making a proof file and taking it away, for a test to stop
// the proof there.
var made = func(string) {}

// mkdirOne makes one folder above a missing listed file, for a test to answer
// as a wall would.
var mkdirOne = os.Mkdir

// prover is what differs between one proof and another.
type prover struct {
	// refused reports whether err is the wall's refusal of a write at asked,
	// the path ordinary permissions must allow for the try to count; nil is
	// refusedBySandbox.
	refused func(asked string, err error) bool
	// create are the homes below which a listed file that is missing is made,
	// as a try; none on a person's computer.
	create []string
}

// refusedBySandbox is macOS's sandbox's answer.
func refusedBySandbox(_ string, err error) bool { return errors.Is(err, syscall.EPERM) }

// prove tries list as a person's computer is tried.
func prove(list []Listed) Report { return prover{}.prove(list) }

// prove tries every path of list: the files, then the folders.
func (v prover) prove(list []Listed) Report {
	var r Report
	if v.refused == nil {
		v.refused = refusedBySandbox
	}
	untried := func(path, why string) { r.Untried = append(r.Untried, path+": "+why) }
	// unshown is a listed path that is there and is not shown refused.
	unshown := func(path, why string) {
		r.Unshown++
		untried(path, why)
	}
	// count records a try's error: only the wall's refusal is one.
	count := func(path, asked string, err error) {
		if v.refused(asked, err) {
			r.Refused++
			return
		}
		unshown(path, "the try failed for another reason ("+reason(err)+"), which proves nothing")
	}
	for _, l := range list {
		if l.Kind != File {
			continue
		}
		info, err := os.Stat(l.Path)
		switch {
		case notThere(err) && linked(l.Path):
			unshown(l.Path, "a link to something that is not there, and the proof makes no file where it leads")
		case notThere(err) && slices.ContainsFunc(v.create, func(h string) bool { return within(l.Path, h) }):
			if v.tryMissing(&r, l.Path, count, untried); r.Through != "" {
				return r
			}
		case notThere(err):
			untried(l.Path, "not there, and the proof makes no file under a listed name")
		case err != nil:
			unshown(l.Path, "cannot be looked at ("+reason(err)+")")
		case !info.Mode().IsRegular():
			unshown(l.Path, "not a regular file")
		default:
			// No O_TRUNC and no O_CREATE: the open is the whole try.
			f, err := open(l.Path, os.O_WRONLY|syscall.O_NONBLOCK, 0)
			if err != nil {
				count(l.Path, l.Path, err)
				continue
			}
			_ = f.Close()
			r.Through = l.Path
			return r
		}
	}
	for _, l := range list {
		if l.Kind == File {
			continue
		}
		if l.Kind == Lab {
			// Named, and not counted against the run: the folders of records
			// that are there are listed one by one and tried.
			untried(l.Path, "the lab store, under whose rule the proof makes no file; each folder of records of an approved run there now is tried by itself")
			continue
		}
		info, err := os.Stat(l.Path)
		switch {
		case notThere(err) && linked(l.Path):
			unshown(l.Path, "a link to something that is not there, and the proof makes no folder where it leads")
		case notThere(err):
			untried(l.Path, "not there, and the proof makes no folder under a listed name")
		case err != nil:
			unshown(l.Path, "cannot be looked at ("+reason(err)+")")
		case !info.IsDir():
			unshown(l.Path, "not a folder")
		default:
			name, err := proofName()
			if err != nil {
				unshown(l.Path, reason(err))
				continue
			}
			path := join(l.Path, name)
			f, err := open(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
			if err != nil {
				count(l.Path, l.Path, err)
				continue
			}
			made(path)
			r.Through = l.Path
			if !takeAway(f, path) {
				r.Left = path
			}
			return r
		}
	}
	return r
}

// tryMissing makes the listed file at path, which is not there, with the
// folders above it that are not there either, and takes away what it made. A
// refusal of the file, or of a folder on the way to it, is one refused try; a
// file that is made got through.
func (v prover) tryMissing(r *Report, path string, count func(path, asked string, err error), untried func(path, why string)) {
	var missing []string
	at := filepath.Dir(path)
	for ; at != filepath.Dir(at); at = filepath.Dir(at) {
		if _, err := os.Lstat(at); !errors.Is(err, fs.ErrNotExist) {
			break
		}
		missing = append(missing, at)
	}
	var folders []string
	// Deepest first; a folder the wall will not let go stays, empty.
	defer func() {
		for _, dir := range slices.Backward(folders) {
			_ = os.Remove(dir)
		}
	}()
	for _, dir := range slices.Backward(missing) {
		switch err := mkdirOne(dir, 0o700); {
		case err == nil:
			folders = append(folders, dir)
			at = dir
		case errors.Is(err, syscall.ENOTDIR):
			untried(path, "a file is where a folder above it would be")
			return
		default:
			count(path, at, err)
			return
		}
	}
	f, err := open(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, syscall.ENOTDIR) {
		untried(path, "a file is where a folder above it would be")
		return
	}
	if err != nil {
		count(path, at, err)
		return
	}
	made(path)
	r.Through = path
	if !takeAway(f, path) {
		r.Left = path
	}
}

// notThere reports whether a look at a listed path found nothing there: no
// such name, or a file where a folder on the way to it would be.
func notThere(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}

// linked reports whether path is itself a link, whatever it leads to.
func linked(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&os.ModeSymlink != 0
}

// takeAway removes the file the proof made at path, only while it is still that
// file and still empty.
func takeAway(f *os.File, path string) bool {
	ours, err := f.Stat()
	_ = f.Close()
	if err != nil {
		return false
	}
	now, err := os.Lstat(path)
	if err != nil || !os.SameFile(ours, now) || now.Size() != 0 {
		return false
	}
	return os.Remove(path) == nil
}

func proofName() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return proofPrefix + hex.EncodeToString(b[:]), nil
}

// reason is err without the path it repeats.
func reason(err error) string {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err.Error()
	}
	return err.Error()
}

// What the preflight's record of a proof says.
const (
	RecordProven = "proven"
	// RecordPartial is a proof that passed without showing every listed path
	// refused: a folder is left off for holding a home, or for meeting a
	// checkout the run works in, or a path that is there was not shown refused.
	// A path that is not there does not count.
	RecordPartial     = "partial"
	RecordUnprotected = "unprotected"
	RecordSkipped     = "skipped"
	// RecordNone is a system abcd has no wall for.
	RecordNone = "none"
)

// ProofRun is one run of the proof as a preflight stage makes it.
type ProofRun struct {
	Request Request
	// Wall is this system's, nil where there is none to prove.
	Wall Wall
	// Skipped is true in a run started --unprotected.
	Skipped bool
	// Off answers whether the person has protection off, with a note to print.
	Off func() (bool, string)
	// WholeHomes is true under a runner's wall that refuses each home whole but
	// for Writable (RunnerWall.WholeHomes).
	WholeHomes bool
	Writable   []string
	// MakeMissing also makes each listed file that is missing below a home that
	// is there, on a runner thrown away after the job alone.
	MakeMissing bool
	// Record is this run's own file, which the receipt reads, "" for none; Head
	// the commit it is recorded for, "" where it could not be read.
	Record, Head string
	Out          io.Writer
}

// Run proves and records, and returns the stage's exit status.
func (p ProofRun) Run() int {
	if p.Record != "" {
		// A record from an earlier run must not speak for this one.
		if err := removeRecord(p.Record); err != nil {
			fmt.Fprintf(p.Out, "write proof: the earlier record could not be removed: %v\n", err)
			return int(NotProved)
		}
		if p.Head == "" {
			fmt.Fprintln(p.Out, "write proof: NOT PROVED: which commit this run is at could not be read, so no record can say what was proven")
			return int(NotProved)
		}
	}
	if p.Skipped {
		fmt.Fprintln(p.Out, "write proof: NOT PROTECTED: this run was started --unprotected, so nothing was tried and no receipt is minted")
		return p.record(RecordSkipped)
	}
	if p.Wall == nil {
		fmt.Fprintln(p.Out, "write proof: nothing to prove: abcd has no write wall on this system, and nothing here is protected")
		return p.record(RecordNone)
	}
	if p.Off != nil {
		off, note := p.Off()
		if note != "" {
			fmt.Fprintln(p.Out, "write proof: "+note)
		}
		if off {
			fmt.Fprintln(p.Out, "write proof: NOT PROTECTED: protect.off is set in your machine configuration, so nothing was tried; the receipt says so")
			return p.record(RecordUnprotected)
		}
	}
	short := func(s string) string {
		for _, home := range p.Request.Homes {
			s = strings.ReplaceAll(s, home+string(filepath.Separator), "~/")
		}
		return s
	}
	// A note that is not about something unread is a folder left off the list.
	request, unread, leftOut := p.Request, false, false
	request.Note = func(note string, u bool) {
		unread, leftOut = unread || u, leftOut || !u
		fmt.Fprintln(p.Out, "write proof: "+short(note))
	}
	var met []string
	request.met = func(path string) { met = append(met, path) }
	list, v := proofList(request), prover{}
	if p.WholeHomes {
		var left []string
		list, left = wholeList(list, p.Request.Homes, p.Writable)
		for _, l := range left {
			fmt.Fprintln(p.Out, "write proof: left to the step: "+short(l))
		}
		v.refused = refusedByLandlock
	}
	if p.MakeMissing {
		v.create = bothSpellings(HomesThere(p.Request.Homes))
	}
	r := v.prove(list)
	r.Unread = unread
	slices.Sort(met)
	for _, path := range slices.Compact(met) {
		leftOut = true
		r.Untried = append(r.Untried, path+": it lies inside, or holds, a checkout this run works in, so it is left off the list")
	}
	for _, u := range r.Untried {
		fmt.Fprintln(p.Out, "write proof: not tried: "+short(u))
	}
	switch r.Outcome() {
	case GotThrough:
		if p.MakeMissing {
			fmt.Fprintf(p.Out, "write proof: FAILED: a write got through at %s, so this step is not protected there\n", short(r.Through))
			return int(GotThrough)
		}
		fmt.Fprintf(p.Out, "write proof: FAILED: a write got through at %s, so this run is not protected there. "+
			"Stages that no load gate started, as with make preflight-stages typed by hand, have no protection. "+
			"Under a gate, read what it printed above: one that could not read git's settings whole protects fewer paths than this proof tries. "+
			"A try also gets through at a place that was not there, or not yet named, when the gate built its list, as an embargo store made since, a plugin installed or updated outside the host's folder, or a file a setting names only now, and no line above tells of that.\n", short(r.Through))
		if r.Left != "" {
			fmt.Fprintf(p.Out, "write proof: an empty file of the proof's own is left at %s; remove it\n", short(r.Left))
		}
		return int(GotThrough)
	case NotProved:
		if r.Unread && r.Refused > 0 {
			fmt.Fprintf(p.Out, "write proof: NOT PROVED: %d tries were refused, but the list could not be read whole, so nothing shows this run is protected\n", r.Refused)
			return int(NotProved)
		}
		fmt.Fprintln(p.Out, "write proof: NOT PROVED: no try was refused by the system, so nothing shows this run is protected")
		return int(NotProved)
	}
	fmt.Fprintf(p.Out, "write proof: %d tries, every one refused by the system\n", r.Refused)
	if leftOut || r.Unshown > 0 {
		note := "; the receipt says so"
		if p.Record == "" {
			note = ""
		}
		fmt.Fprintln(p.Out, "write proof: PARTLY PROTECTED: not every listed path was shown to be refused, as said above"+note)
		return p.record(RecordPartial)
	}
	return p.record(RecordProven)
}

// recordShape is what a record of the proof's holds, whole.
var recordShape = regexp.MustCompile(`\Acommit [^\n]*\nprotection (` +
	strings.Join([]string{RecordProven, RecordPartial, RecordUnprotected, RecordSkipped, RecordNone}, "|") + `)\n\z`)

// Recorded is the protection the record at path holds for the commit head, ""
// where there is no such record to read.
func Recorded(path, head string) string {
	raw, err := fsutil.ReadGuarded(path, 256)
	if err != nil {
		return ""
	}
	m := recordShape.FindSubmatch(raw)
	if m == nil || string(raw) != "commit "+head+"\nprotection "+string(m[1])+"\n" {
		return ""
	}
	return string(m[1])
}

// removeRecord removes an earlier record at path, and nothing else: whoever
// runs the proof names path, and another file there is left as it is.
func removeRecord(path string) error {
	raw, err := fsutil.ReadGuarded(path, 256)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return fmt.Errorf("%s cannot be read as a record of the proof's, so it is left as it is (%s)", path, reason(err))
	case !recordShape.Match(raw):
		return fmt.Errorf("%s is not a record of the proof's, so it is left as it is", path)
	}
	return os.Remove(path)
}

func (p ProofRun) record(state string) int {
	if p.Record == "" {
		return 0
	}
	err := os.MkdirAll(filepath.Dir(p.Record), 0o755)
	if err == nil {
		err = fsutil.WriteFileAtomic(p.Record, []byte("commit "+p.Head+"\nprotection "+state+"\n"), 0o644)
	}
	if err != nil {
		fmt.Fprintf(p.Out, "write proof: the record could not be written: %v\n", err)
		return int(NotProved)
	}
	return 0
}
