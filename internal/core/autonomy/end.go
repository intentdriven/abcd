package autonomy

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// end.go — ending the away mode whatever state its record is in (the diff
// review's major 3, spc-2610180914469489 "Diff review round 1"): a record
// past its bound, partly or wholly unparsable, not safely this account's, or
// behind a lock held past its timeout never keeps the person from ending
// the mode. Setting the mode again carries a record past its bound too.

// lenientCap bounds the lenient read: far past MaxFileBytes, so a record a
// harness or an older build left over its bound is still read and closed.
const lenientCap = 4 << 20

// lenientRead is the record as far as it could be read, and notes saying
// what could not.
type lenientRead struct {
	rec *Record
	// unreadable is a file that stands there but yielded no record to trust:
	// it does not parse, names another schema, is past lenientCap, or is not
	// safely this account's. Nothing from it is printed.
	unreadable bool
	// absent says there is no record.json.
	absent bool
	// partial is a record that parsed with parts of it of the wrong shape,
	// which were left out.
	partial bool
	// sideUnreadable is a settled.json or extras.json that could not be
	// read: it was left out, and no write replaces it (split.go).
	sideUnreadable bool
	notes          []string
}

// readLenient reads the record as Back needs it: whatever can be trusted,
// with a note for everything else. An absent record.json reads as what the
// side files hold of it (orphan), or as none.
func (s Store) readLenient() lenientRead {
	name := s.Display(RecordFile)
	raw, refusal, err := fsutil.ReadHomeDeclaration(s.home, s.Rel()+"/"+RecordFile, lenientCap)
	switch {
	case refusal == fsutil.DeclarationAbsent && errors.Is(err, fs.ErrNotExist):
		rec, notes, side, _ := s.orphan(false)
		return lenientRead{rec: rec, notes: notes, absent: true, sideUnreadable: len(side.unreadable) > 0}
	case refusal == fsutil.DeclarationOK:
	case refusal == fsutil.DeclarationAbsent || refusal == fsutil.DeclarationUnreadable:
		return lenientRead{unreadable: true, notes: []string{fmt.Sprintf("%s could not be read (%s), so nothing from it is printed", name, refusalWords(refusal, err))}}
	default:
		return lenientRead{unreadable: true, notes: []string{fmt.Sprintf("%s is not safely this account's (it %s), so nothing from it is printed", name, refusalWords(refusal, err))}}
	}
	var r Record
	err = json.Unmarshal(raw, &r)
	var typeErr *json.UnmarshalTypeError
	out := lenientRead{rec: &r}
	switch {
	case errors.As(err, &typeErr):
		out.partial = true
		out.notes = append(out.notes, fmt.Sprintf("parts of %s could not be read (the field %q is not of its shape) and are left out", name, typeErr.Field))
	case err != nil:
		return lenientRead{unreadable: true, notes: []string{fmt.Sprintf("%s could not be read (it does not parse), so nothing from it is printed", name)}}
	}
	if r.SchemaVersion != SchemaVersion {
		return lenientRead{unreadable: true, notes: []string{fmt.Sprintf("%s could not be read (schema_version %d, this abcd reads %d), so nothing from it is printed", name, r.SchemaVersion, SchemaVersion)}}
	}
	if len(raw) > MaxFileBytes {
		out.notes = append(out.notes, fmt.Sprintf("%s held %d bytes, past its %d KiB; every line is printed, and the oldest are let go from the record kept", name, len(raw), MaxFileBytes>>10))
	}
	// A side file that cannot be read is named, left out and left as it
	// stands (split.go); the record's own lines are still printed.
	sideNotes, _ := s.readSide(&r, false)
	out.notes = append(out.notes, sideNotes...)
	out.sideUnreadable = len(sideNotes) > 0
	return out
}

// The marks of a file Back kept aside, before the UTC time it was kept
// (record.json.unreadable-20261223T040500Z): one it could not read whole,
// and one it replaced that could be read.
const (
	asideUnreadable = ".unreadable-"
	asideKept       = ".kept-"
)

// ErrMarkNotKept is an agent's close that could not keep its mark, or a
// copy of what it would replace: nothing is closed.
var ErrMarkNotKept = errors.New("autonomy: the close could not be marked as an agent's")

// keptAside is a store file kept under another name, which putBack returns;
// copy is "" for a file that was not there, which putBack removes.
type keptAside struct{ name, copy string }

// setAside keeps the store file name under a name of its own, the kind and
// the time after it, and returns the copy's name; "" with no error when the
// file is absent. The file is renamed, never opened.
func (s Store) setAside(name, kind string, now time.Time) (string, error) {
	dir, err := fsutil.EnsureHomeScope(s.home, s.Rel(), abcdhome.DirMode)
	if err != nil {
		return "", fmt.Errorf("the store's folder could not be opened: %w", err)
	}
	defer dir.Close()
	if _, err := dir.Lstat(name); errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	base := name + kind + now.UTC().Format("20060102T150405Z")
	copyName := base
	for i := 2; ; i++ {
		if _, err := dir.Lstat(copyName); errors.Is(err, fs.ErrNotExist) {
			break
		}
		if i > 99 {
			return "", fmt.Errorf("no free name to keep %s under", name)
		}
		copyName = fmt.Sprintf("%s-%d", base, i)
	}
	if err := dir.Rename(name, copyName); err != nil {
		return "", fmt.Errorf("%s could not be renamed: %w", name, err)
	}
	return copyName, nil
}

// keptNameRe is a name setAside gives a kept copy.
var keptNameRe = regexp.MustCompile("^(" + regexp.QuoteMeta(RecordFile) + "|" + regexp.QuoteMeta(ExtrasFile) + ")(" +
	regexp.QuoteMeta(asideUnreadable) + "|" + regexp.QuoteMeta(asideKept) + `)[0-9]{8}T[0-9]{6}Z(-[0-9]+)?$`)

// keptCopyNames lists the copies closes have kept aside in the store's
// folder, "" for none.
func (s Store) keptCopyNames() string {
	entries, err := os.ReadDir(s.Dir())
	if err != nil {
		return ""
	}
	var names []string
	for _, e := range entries {
		if n := e.Name(); keptNameRe.MatchString(n) {
			names = append(names, n)
		}
	}
	return strings.Join(names, ", ")
}

// putBack returns every file kept aside to its name, newest first, over
// whatever was written there, for a close that did not happen.
func (s Store) putBack(held []keptAside) {
	dir, err := fsutil.EnsureHomeScope(s.home, s.Rel(), abcdhome.DirMode)
	if err != nil {
		return
	}
	defer dir.Close()
	for i := len(held) - 1; i >= 0; i-- {
		if held[i].copy == "" {
			_ = dir.Remove(held[i].name)
			continue
		}
		_ = dir.Rename(held[i].copy, held[i].name)
	}
}

// closing is one close's work on the files it replaces: what is kept aside,
// and whether an agent closes, which may then lose nothing.
type closing struct {
	s     Store
	res   *BackResult
	now   time.Time
	agent bool
	held  []keptAside
}

// keep sets name aside before it is replaced, names the copy in a note and on
// target, and refuses an agent's close when no copy can be kept. lost ends
// that one line with what the closed record no longer holds.
func (c *closing) keep(target *Record, name, kind, why string, lost ...string) error {
	tail := strings.Join(lost, "")
	copyName, err := c.s.setAside(name, kind, c.now)
	switch {
	case err != nil && c.agent:
		return c.refuse(err)
	case err != nil:
		c.res.Notes = append(c.res.Notes, fmt.Sprintf("no copy of %s was kept (%v)", name, err)+tail)
	case copyName == "":
		c.held = append(c.held, keptAside{name: name})
	default:
		c.held = append(c.held, keptAside{name: name, copy: copyName})
		line := fmt.Sprintf("%s %s was kept as %s, to read with care", name, why, c.s.Display(copyName)) + tail
		c.res.Notes = append(c.res.Notes, line)
		// An agent's close leaves the person nothing but the record to read.
		if c.agent {
			target.notice(line)
		}
	}
	return nil
}

// extras writes extras.json for r, the closing's agent mark and session with
// it: an agent's close that cannot is refused, a person's goes on.
func (c *closing) extras(r *Record) error {
	err := c.s.writeExtras(r)
	switch {
	case err != nil && c.agent:
		return c.refuse(err)
	case err != nil:
		c.res.Notes = append(c.res.Notes, fmt.Sprintf("the closing's newer fields could not be kept in %s (%v)", c.s.Display(ExtrasFile), err))
	}
	return nil
}

func (c *closing) refuse(err error) error {
	return fmt.Errorf("%w (%v), so the away mode was not ended and nothing it holds is let go: the person runs `abcd mode back` at their own terminal, which ends it", ErrMarkNotKept, err)
}

// showSettled hands the person, on their own close, the settled steps no
// back printed of a record there is nothing to end in: one an older abcd's
// back closed, or one that replaced a record that could not be read. The
// printed marker is then set; one that cannot be written shows them again.
func (s Store) showSettled(res *BackResult, rec *Record) {
	if rec == nil || rec.settledPrinted || rec.SettledCount() == 0 || rec.Unacknowledged() {
		return
	}
	res.Lines = rec.SettledLines()
	rec.settledPrinted = true
	raw, err := encodeDoc(rec.settledDoc())
	if err == nil {
		err = s.WriteFile(SettledFile, raw)
	}
	if err != nil {
		res.Notes = append(res.Notes, s.markerNote(err))
	}
}

// closedStub is the least closed record that ends the mode: prev's who,
// from where and window when prev is known, and the closing, which names
// the caller as Record.Close does. prev's sentinel and home-folder watch go
// with it while the stub still fits (Record.Fit's bound), so a delete after
// the close is still told.
func closedStub(prev *Record, who Who, c Caller, now time.Time) *Record {
	r := &Record{SchemaVersion: SchemaVersion, Start: now.Truncate(time.Second), Until: now.Truncate(time.Second)}
	if prev != nil {
		r.SetBy, r.SetFrom, r.Start, r.Until, r.OpenEnded, r.HoldPushes = prev.SetBy, prev.SetFrom, prev.Start, prev.Until, prev.OpenEnded, prev.HoldPushes
	}
	r.Close(who, c, now)
	if prev != nil {
		watched := *r
		watched.SentinelLaid, watched.HomeDirs, watched.HomeDirsUnwatched = prev.SentinelLaid, prev.HomeDirs, prev.HomeDirsUnwatched
		if jsonLen(&watched) <= fitBudget {
			return &watched
		}
	}
	return r
}

// endRecord is Back's work on the record, under the lock or, when the lock
// cannot be had, without it: it prints what can be read, closes, fits and
// writes; a record it cannot write whole, or cannot read at all, is replaced
// by a closed stub. A file it replaces that it could not read whole, or whose
// lines it does not write again, is first kept under a name of its own,
// record.json and extras.json together, named in a note and on the closed
// record. An agent's close that cannot keep them, or cannot write its mark,
// is refused (ErrMarkNotKept) and every file put back. c is the caller the
// closing names (Record.Close). hand is given the open steps the close shows
// the person for the first time (none for an agent's close) before the write
// that marks them shown, so the answers log has a step's line before the
// record says it was shown. seen is what an unlocked close read on an earlier
// pass (endUnlocked), nil under the lock.
func (s Store) endRecord(res *BackResult, who Who, c Caller, now time.Time, hand func([]QueuedStep), seen *seenSteps) (rec *Record, err error) {
	lr := s.readLenient()
	res.Notes = append(res.Notes, lr.notes...)
	w := &closing{s: s, res: res, now: now, agent: c.Agent != ""}
	defer func() {
		if err != nil {
			s.putBack(w.held)
		}
	}()
	if lr.unreadable || lr.absent {
		if kept := s.keptCopyNames(); kept != "" {
			res.Notes = append(res.Notes, fmt.Sprintf("copies earlier closes kept stand in %s: %s", s.Display(""), kept))
		}
	}
	if lr.unreadable {
		res.State = "unreadable"
		stub := closedStub(nil, who, c, now)
		// Nothing of it is read, so nothing says what it watched: the
		// closed record watches nothing.
		if err := w.keep(stub, RecordFile, asideUnreadable, "could not be read and",
			"; its queue is not in the closed record, and any watch it held over the home folder has ended with it"); err != nil {
			return nil, err
		}
		if err := w.keep(stub, ExtrasFile, asideKept, "held the fields beside it and"); err != nil {
			return nil, err
		}
		if err := w.extras(stub); err != nil {
			return nil, err
		}
		if err := s.writeRecordOnly(stub); err != nil {
			return nil, err
		}
		// A folder another account can write takes the writes and refuses
		// the reads: a mark nobody can read is not kept.
		if c.Agent != "" && s.readLenient().unreadable {
			return nil, w.refuse(errors.New("the closed record it writes cannot be read back"))
		}
		res.Notes = append(res.Notes, "it was replaced with a closed record")
		if c.Agent == "" {
			// The settled steps stand in settled.json, whatever became of
			// the record.
			again := s.readLenient()
			res.Notes = append(res.Notes, again.notes...)
			s.showSettled(res, again.rec)
		}
		return stub, nil
	}
	cur := lr.rec
	if cur != nil {
		seen.restore(cur)
	}
	if cur == nil || cur.Closed != nil {
		res.State = "none"
		// A close the person has not read still names what it found.
		res.HomeDirsAlarm = s.ShownHomeDirsAlarm(cur, now)
		if c.Agent == "" && cur != nil {
			for _, n := range cur.side.fresh {
				res.Notes = append(res.Notes, noticeWords(n))
			}
			s.showSettled(res, cur)
			// The open steps are printed here while bare mode, the queue
			// listing and the acknowledgement refuse the files.
			if cur.Unacknowledged() {
				for _, f := range []string{SettledFile, ExtrasFile} {
					if cur.side.unreadable[f] {
						res.Unreadable = append(res.Unreadable, f)
					}
				}
				if len(res.Unreadable) > 0 {
					res.Lines, res.Dir = cur.Lines(), s.Display("")
				}
			}
			// The closing and its notes are stored as printed, so no later
			// call says them again; a write that fails refuses nothing.
			if len(cur.side.fresh) > 0 && !cur.side.unreadable[ExtrasFile] {
				if err := s.writeExtras(cur); err != nil {
					res.Notes = append(res.Notes, fmt.Sprintf("the notes could not be marked as printed (%v), so they are shown again", err))
				}
			}
		}
		return cur, nil
	}
	res.State = "lapsed"
	if cur.Holds(now) {
		res.State = "away"
	}
	// A record read in part, or one whose extras.json cannot be read, is
	// kept before it is written over.
	lostExtras := cur.side.unreadable[ExtrasFile]
	if lr.partial || lostExtras {
		recKind, recWhy := asideKept, "was closed without the fields beside it and"
		extrasKind, extrasWhy := asideKept, "held the fields beside it and"
		if lr.partial {
			recKind, recWhy = asideUnreadable, "could not be read whole and"
		}
		if lostExtras {
			extrasKind, extrasWhy = asideUnreadable, "could not be read and"
		}
		if err := w.keep(cur, RecordFile, recKind, recWhy); err != nil {
			return nil, err
		}
		if err := w.keep(cur, ExtrasFile, extrasKind, extrasWhy); err != nil {
			return nil, err
		}
		delete(cur.side.unreadable, ExtrasFile)
		delete(cur.side.raw, ExtrasFile)
	}
	res.Lines = cur.Lines()
	// A sentinel gone is told to whoever closes, and kept on a record an
	// agent's session closes, for the person.
	if line := s.sentinelGoneNote(cur, "the mode was ended", now); line != "" {
		res.Notes = append(res.Notes, line)
		if c.Agent != "" {
			cur.notice(line)
		}
	}
	var missing []missingHomeDir
	if len(cur.HomeDirs) > 0 {
		missing = s.missingHomeDirs(cur)
	}
	// An agent's close the person has not read, carried into this record,
	// keeps its list: this close tells it beside what is missing now, and
	// folds it into its own.
	var earlier *Closing
	if cur.carriedUnread() {
		earlier = cur.CarriedFromAgent
	}
	res.HomeDirsAlarm = closedThenNow(earlier, missing, len(cur.HomeDirs) > 0)
	if earlier != nil && c.Agent == "" {
		res.Notes = append(res.Notes, carriedWords(earlier))
	}
	// Only the person's own close shows them the steps: an agent's close
	// hands nothing back, and a step already shown is not handed back again.
	if c.Agent == "" {
		// The lines printed the settled steps too: settled.json's marker
		// says so, and setting the mode again carries none of them.
		cur.settledPrinted = true
		res.Queued = cur.markShown()
		if len(res.Queued) > 0 {
			hand(res.Queued)
		}
	}
	cur.Close(who, c, now)
	cur.Closed.keepHomeDirsMissing(earlier, missing)
	cur.Fit()
	werr := s.writeRecord(cur)
	if werr == nil {
		if cur.side.marker != "" {
			res.Notes = append(res.Notes, cur.side.marker)
		}
		return cur, nil
	}
	stub := closedStub(cur, who, c, now)
	stub.Closed.keepHomeDirsMissing(earlier, missing)
	stub.Notices = cur.Notices
	if err := w.keep(stub, RecordFile, asideKept, "held the lines and"); err != nil {
		return nil, err
	}
	if err := w.keep(stub, ExtrasFile, asideKept, "held the fields beside it and"); err != nil {
		return nil, err
	}
	// extras.json takes the record's own newer fields (the watch an agent's
	// closing still runs among them) and the entries of its open steps with
	// the closing's agent mark and session, before record.json is written;
	// settled.json is left as it stands.
	full := *cur
	full.Queue, full.Closed, full.Notices = cur.OpenSteps(), stub.Closed, stub.Notices
	if err := w.extras(&full); err != nil {
		return nil, err
	}
	if err := s.writeRecordOnly(stub); err != nil {
		return nil, err
	}
	res.Notes = append(res.Notes, fmt.Sprintf("the closed record could not be written whole (%s); a closed record without its lines was written instead", werr))
	return stub, nil
}

// seenSteps are the open steps an unlocked close read, by handle, under the
// record they stood in: a settling that wrote between that close's writes can
// leave one in neither file.
type seenSteps struct {
	stamp recordStamp
	steps []QueuedStep
}

// restore gives cur back every step seen that it holds neither open nor
// settled, and notes what cur holds open now.
func (n *seenSteps) restore(cur *Record) {
	if n == nil {
		return
	}
	if n.steps != nil && n.stamp.is(cur.stamp()) {
		for _, q := range n.steps {
			id := q.ID()
			if !slices.ContainsFunc(cur.Queue, func(h QueuedStep) bool { return h.ID() == id }) {
				cur.Queue = append(cur.Queue, q)
			}
		}
	}
	n.stamp, n.steps = cur.stamp(), cur.OpenSteps()
}

// unlockedWritten runs after each of an unlocked close's passes, for a test
// to stand in for a writer that wrote beside it.
var unlockedWritten = func() {}

// endUnlocked is endRecord for a lock that could not be had: the write is
// atomic, and a writer that held the lock and wrote after it is caught by
// re-reading and closing again, a few times. res keeps the first pass's
// state and notes, and every pass's lines and steps: a line or a step a
// later pass reads that res does not hold yet is added to it, so what that
// pass marks shown is printed and handed back too, each step once.
func (s Store) endUnlocked(res *BackResult, who Who, c Caller, now time.Time, hand func([]QueuedStep)) (*Record, error) {
	handed := map[string]bool{}
	once := func(steps []QueuedStep) {
		var fresh []QueuedStep
		for _, q := range steps {
			if !handed[q.ID()] {
				handed[q.ID()] = true
				fresh = append(fresh, q)
			}
		}
		if len(fresh) > 0 {
			res.Queued = append(res.Queued, fresh...)
			hand(fresh)
		}
	}
	var rec *Record
	seen := &seenSteps{}
	for try := 0; try < 3; try++ {
		if try > 0 {
			time.Sleep(100 * time.Millisecond)
		}
		var r BackResult
		var err error
		rec, err = s.endRecord(&r, who, c, now, once, seen)
		if err != nil {
			return nil, err
		}
		unlockedWritten()
		if try == 0 {
			res.State = r.State
			res.Notes = append(res.Notes, r.Notes...)
			res.HomeDirsAlarm = r.HomeDirsAlarm
			res.Unreadable, res.Dir = r.Unreadable, r.Dir
		}
		res.Lines = mergeLines(res.Lines, r.Lines)
		time.Sleep(50 * time.Millisecond)
		if again := s.readLenient(); again.unreadable || again.rec == nil || again.rec.Closed != nil {
			// A writer that stalled between this close's writes leaves
			// extras.json without the agent's mark: write it again.
			if c.Agent != "" && rec.Unacknowledged() && rec.Closed.Agent && again.rec != nil && again.rec.Closed != nil && !again.rec.Closed.Agent && again.rec.Closed.Acknowledged == nil {
				if err := s.writeExtras(rec); err != nil {
					res.Notes = append(res.Notes, fmt.Sprintf("the closing's agent mark could not be written again (%v)", err))
				}
			}
			return rec, nil
		}
	}
	return rec, nil
}

// mergeLines is have with each line of more it does not already hold
// appended, in more's order.
func mergeLines(have, more []string) []string {
	seen := make(map[string]bool, len(have))
	for _, l := range have {
		seen[l] = true
	}
	for _, l := range more {
		if !seen[l] {
			seen[l] = true
			have = append(have, l)
		}
	}
	return have
}

// carryRead is SetAway's read under the lock: a record past its bound is
// carried (begin fits it); one that is unreadable, partial or not safely
// this account's is refused, naming the file, for `abcd mode back` to end.
func (s Store) carryRead() (*Record, error) {
	lr := s.readLenient()
	if lr.unreadable || lr.partial {
		return nil, fmt.Errorf("%w: %s; `abcd mode back` ends it and keeps the old file in the store's folder, under a name it prints, where queued steps may be left", ErrUnsafe, lr.notes[0])
	}
	if lr.sideUnreadable {
		// Setting the mode would write over what it holds: the person moves
		// it out of the store's folder first.
		return nil, fmt.Errorf("%w: %s; move it out of %s to set the mode again", ErrUnsafe, lr.notes[len(lr.notes)-1], s.Display(""))
	}
	if lr.rec != nil {
		if err := s.vetLock(); err != nil {
			return nil, err
		}
	}
	return lr.rec, nil
}
