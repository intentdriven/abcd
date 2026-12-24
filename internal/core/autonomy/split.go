package autonomy

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"time"
)

// split.go — the away record kept across three files of the store, so that
// nothing settled is ever let go and an older abcd's write erases nothing.
//
//   - record.json holds the record in the shape v0.19.1 reads and writes
//     (legacyRecord), at schema_version 1, with the open steps alone. Its
//     schema_version is never raised: `abcd mode back` in every release up
//     to v0.19.1 replaces a record of another number with an empty closed
//     one, and the whole queue would go with it.
//   - settled.json (SettledFile) holds every settled step whole: its words,
//     time, copy, class, handle, settling and mark. Settling a step moves it
//     there, out of record.json's queue, which frees the queue's room; a
//     settling that would take the file past MaxFileBytes is refused
//     (ErrSettledFull) and the step stays open. Its marker, printed, says
//     the person's own `abcd mode back` (or acknowledgement) of this build
//     has printed the settled steps; a settling clears it. v0.19.1's back
//     never reads this file, so a record it closed leaves the marker unset,
//     and setting the mode again carries every settled step that lacks it
//     into the new record, as it carries an unread record's queue, until
//     this build's back prints them. A file naming another record (one an
//     older build set over it) is read into the current one on the same
//     test.
//   - extras.json (ExtrasFile) holds every field added since v0.19.1 for the
//     steps, hand-backs and closing record.json still holds, and the record's
//     own (sentinel_laid, home_dirs, home_dirs_unwatched, shed_settled,
//     carried_from_agent), with the order of every step. v0.19.1 never reads,
//     writes or removes a file it does not know there, so its write of
//     record.json leaves both files as they were, and they are read back
//     over it.
//
// Each write goes settled.json, then extras.json, then record.json, under
// the store's lock. A write that gives the record a new stamp keeps the
// earlier record's extras inside the new extras.json (previous), so one cut
// short before record.json leaves the earlier record reading whole. With
// record.json absent the two files are read by themselves (orphan). A side
// file that is gone though its traces say it existed is named on the record
// (Record.Notices), and so is an agent's unacknowledged close an older
// abcd's set left behind. A file written before the split, its settled steps
// and newer fields inside record.json, is read whole, and the next write
// moves them out.

const (
	// SettledFile holds the settled steps, whole (split.go).
	SettledFile = "settled.json"
	// ExtrasFile holds the fields added since v0.19.1 (split.go).
	ExtrasFile = "extras.json"
	// sideSchema is the two files' own shape version.
	sideSchema = 1
)

// ErrSettledFull is a settling SettledFile has no room for: the step stays
// open and nothing changes.
var ErrSettledFull = errors.New("autonomy: the file of settled steps is full")

// recordStamp names one record by the fields an older abcd's write keeps:
// when it was set, by whom and from which copy.
type recordStamp struct {
	Start   time.Time `json:"start"`
	SetBy   string    `json:"set_by"`
	SetFrom string    `json:"set_from"`
}

func (r *Record) stamp() recordStamp {
	return recordStamp{Start: r.Start, SetBy: r.SetBy, SetFrom: r.SetFrom}
}

func (a recordStamp) is(b recordStamp) bool {
	return a.Start.Equal(b.Start) && a.SetBy == b.SetBy && a.SetFrom == b.SetFrom
}

// legacyRecord is record.json's shape: v0.19.1's fields and no other.
type legacyRecord struct {
	SchemaVersion    int              `json:"schema_version"`
	SetBy            string           `json:"set_by"`
	SetFrom          string           `json:"set_from"`
	Start            time.Time        `json:"start"`
	Until            time.Time        `json:"until"`
	OpenEnded        bool             `json:"open_ended"`
	HoldPushes       bool             `json:"hold_pushes"`
	Queue            []legacyStep     `json:"queue"`
	HandedBack       []legacyHandBack `json:"handed_back"`
	Stops            []Stop           `json:"stops"`
	Closed           *legacyClosing   `json:"closed,omitempty"`
	DroppedStops     int              `json:"dropped_stops,omitempty"`
	DroppedHandBacks int              `json:"dropped_handed_back,omitempty"`
	DroppedSteps     int              `json:"dropped_queue,omitempty"`
}

type legacyStep struct {
	Step string    `json:"step"`
	At   time.Time `json:"at"`
	From string    `json:"from"`
}

type legacyHandBack struct {
	Branch string    `json:"branch"`
	Head   string    `json:"head"`
	At     time.Time `json:"at"`
}

type legacyClosing struct {
	By   string    `json:"by"`
	From string    `json:"from"`
	At   time.Time `json:"at"`
}

// settledDoc is SettledFile's shape. Printed is the marker the file comment
// names: this build's back, the person's own, has printed the steps. Steps
// without it are carried into a record set over theirs rather than dropped.
type settledDoc struct {
	SchemaVersion int          `json:"schema_version"`
	Record        recordStamp  `json:"record"`
	Printed       bool         `json:"printed,omitempty"`
	Steps         []QueuedStep `json:"steps"`
}

// extrasDoc is ExtrasFile's shape. The record's own fields and the closing's
// apply only to the record the stamp names; a step's apply to the step of
// the same words, time and copy (its key), which a carry keeps. Previous is
// the extras of the record this one replaced, read while record.json still
// holds that record. SettledCount is what settled.json held, the trace of it.
type extrasDoc struct {
	SchemaVersion     int             `json:"schema_version"`
	Record            recordStamp     `json:"record"`
	SentinelLaid      bool            `json:"sentinel_laid,omitempty"`
	HomeDirs          []HomeDir       `json:"home_dirs,omitempty"`
	HomeDirsUnwatched int             `json:"home_dirs_unwatched,omitempty"`
	ShedSettled       int             `json:"shed_settled,omitempty"`
	CarriedFromAgent  *Closing        `json:"carried_from_agent,omitempty"`
	Closed            *Closing        `json:"closed,omitempty"`
	Order             []string        `json:"order,omitempty"`
	Steps             []stepExtra     `json:"steps,omitempty"`
	HandedBack        []handBackExtra `json:"handed_back,omitempty"`
	SettledCount      int             `json:"settled_count,omitempty"`
	Notices           []string        `json:"notices,omitempty"`
	Previous          *extrasDoc      `json:"previous,omitempty"`
}

// stepExtra is an open step's fields added since v0.19.1, by its key.
type stepExtra struct {
	Key    string `json:"key"`
	Handle string `json:"handle,omitempty"`
	Act    string `json:"act,omitempty"`
	Shown  bool   `json:"shown_to_person,omitempty"`
}

// handBackExtra is a hand-back's note, by its branch, head and time.
type handBackExtra struct {
	Branch string    `json:"branch"`
	Head   string    `json:"head"`
	At     time.Time `json:"at"`
	Note   string    `json:"note"`
}

// sideFiles is what the read found of the two files: the bytes of each that
// stood there, and each that could not be read, which no write replaces.
// applied is the extras that matched the record read, for the next write's
// previous; fresh are the notices this read found and no write holds yet;
// marker says why the last write left settled.json's printed marker unset.
type sideFiles struct {
	read       bool
	raw        map[string][]byte
	unreadable map[string]bool
	applied    *extrasDoc
	fresh      []string
	marker     string
}

// key is the step's words, time and copy, hashed: what ID gives a step with
// no stored handle, and what an older abcd's write leaves unchanged.
func (q QueuedStep) key() string {
	return shortHash(q.Step + "\x00" + q.At.UTC().Format(time.RFC3339) + "\x00" + q.From)
}

// withoutSettled is a shallow copy of r whose queue holds the open steps
// alone: what record.json and extras.json hold, for the bounds.
func (r *Record) withoutSettled() *Record {
	c := *r
	c.Queue = r.OpenSteps()
	return &c
}

func (r *Record) legacy() legacyRecord {
	l := legacyRecord{
		SchemaVersion: r.SchemaVersion, SetBy: r.SetBy, SetFrom: r.SetFrom, Start: r.Start, Until: r.Until,
		OpenEnded: r.OpenEnded, HoldPushes: r.HoldPushes, Stops: r.Stops,
		DroppedStops: r.DroppedStops, DroppedHandBacks: r.DroppedHandBacks, DroppedSteps: r.DroppedSteps,
	}
	for _, q := range r.Queue {
		if q.Open() {
			l.Queue = append(l.Queue, legacyStep{Step: q.Step, At: q.At, From: q.From})
		}
	}
	for _, h := range r.HandedBack {
		l.HandedBack = append(l.HandedBack, legacyHandBack{Branch: h.Branch, Head: h.Head, At: h.At})
	}
	if r.Closed != nil {
		l.Closed = &legacyClosing{By: r.Closed.By, From: r.Closed.From, At: r.Closed.At}
	}
	return l
}

func (r *Record) settledDoc() settledDoc {
	d := settledDoc{SchemaVersion: sideSchema, Record: r.stamp(), Printed: r.settledPrinted, Steps: []QueuedStep{}}
	for _, q := range r.Queue {
		if !q.Open() {
			d.Steps = append(d.Steps, q)
		}
	}
	return d
}

func (r *Record) extrasDoc() extrasDoc {
	d := extrasDoc{
		SchemaVersion: sideSchema, Record: r.stamp(), SentinelLaid: r.SentinelLaid,
		HomeDirs: r.HomeDirs, HomeDirsUnwatched: r.HomeDirsUnwatched, ShedSettled: r.ShedSettled,
		CarriedFromAgent: r.CarriedFromAgent, Closed: r.Closed,
		SettledCount: r.SettledCount(), Notices: r.Notices,
	}
	for _, q := range r.Queue {
		d.Order = append(d.Order, q.ID())
		if q.Open() && (q.Handle != "" || q.Act != "" || q.ShownToPerson) {
			d.Steps = append(d.Steps, stepExtra{Key: q.key(), Handle: q.Handle, Act: q.Act, Shown: q.ShownToPerson})
		}
	}
	// While settled.json does not read, its steps are not in the queue: their
	// count, and their places in the order, are kept as last read.
	if a := r.side.applied; a != nil && r.side.unreadable[SettledFile] && a.SettledCount > d.SettledCount {
		d.SettledCount = a.SettledCount
		for _, id := range a.Order {
			if !slices.Contains(d.Order, id) {
				d.Order = append(d.Order, id)
			}
		}
	}
	for _, h := range r.HandedBack {
		if h.Note != "" {
			d.HandedBack = append(d.HandedBack, handBackExtra{Branch: h.Branch, Head: h.Head, At: h.At, Note: h.Note})
		}
	}
	return d
}

// openHeld is how many open steps d's record held: every step of its order but
// the settled ones, whether or not d keeps anything beside each.
func (d *extrasDoc) openHeld() int { return max(len(d.Order)-d.SettledCount, len(d.Steps)) }

func (d extrasDoc) empty() bool {
	return !d.SentinelLaid && len(d.HomeDirs) == 0 && d.HomeDirsUnwatched == 0 && d.ShedSettled == 0 &&
		d.CarriedFromAgent == nil && d.Closed == nil && len(d.Order) == 0 && len(d.Steps) == 0 && len(d.HandedBack) == 0 &&
		d.SettledCount == 0 && len(d.Notices) == 0 && d.Previous == nil
}

func encodeDoc(v any) ([]byte, error) {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

// settledFileLen is how many bytes SettledFile would hold for r.
func (r *Record) settledFileLen() int {
	raw, err := encodeDoc(r.settledDoc())
	if err != nil {
		return 0
	}
	return len(raw)
}

// encodeExtras is extras.json for r: its own fields, and, when r is a new
// record over the one read, that record's (previous). A previous that would
// take the file near its bound gives up its order and its watch, which the
// new record's cover.
func (r *Record) encodeExtras() (extrasDoc, []byte, error) {
	d := r.extrasDoc()
	if p := r.side.applied; p != nil && !p.Record.is(r.stamp()) {
		prev := *p
		prev.Previous = nil
		d.Previous = &prev
	}
	raw, err := encodeDoc(d)
	if err == nil && d.Previous != nil && len(raw) > fitBudget {
		d.Previous.Order, d.Previous.HomeDirs = nil, nil
		raw, err = encodeDoc(d)
	}
	return d, raw, err
}

// writeRecord writes r across the store's three files, in the order the
// file comment gives. A side file that could not be read is left as it
// stands, one whose bytes would not change is not written again, and one
// that is absent and would hold nothing is not made. A settled.json that
// cannot take a change to its marker or stamp alone is left as it stood,
// which shows the steps again rather than never, and is no error. The caller
// holds the lock, or Back goes around one it cannot have (end.go).
func (s Store) writeRecord(r *Record) error {
	r.side.marker = ""
	settled, err := encodeDoc(r.settledDoc())
	if err != nil {
		return err
	}
	ex, extras, err := r.encodeExtras()
	if err != nil {
		return err
	}
	for _, f := range []struct {
		name  string
		raw   []byte
		empty bool
	}{
		{SettledFile, settled, r.SettledCount() == 0},
		{ExtrasFile, extras, ex.empty()},
	} {
		if r.side.unreadable[f.name] {
			continue
		}
		if r.side.read {
			old, present := r.side.raw[f.name]
			if (present && bytes.Equal(old, f.raw)) || (!present && f.empty) {
				continue
			}
		}
		if err := s.WriteFile(f.name, f.raw); err != nil {
			if f.name == SettledFile && r.holdsSettled(r.side.raw[f.name]) {
				r.side.marker = s.markerNote(err)
				continue
			}
			return err
		}
	}
	return s.writeRecordOnly(r)
}

// holdsSettled reports whether raw, a settled.json, holds r's settled steps
// as they are.
func (r *Record) holdsSettled(raw []byte) bool {
	var d settledDoc
	if raw == nil || json.Unmarshal(raw, &d) != nil {
		return false
	}
	have, err := encodeDoc(d.Steps)
	want, err2 := encodeDoc(r.settledDoc().Steps)
	return err == nil && err2 == nil && bytes.Equal(have, want)
}

func (s Store) markerNote(err error) string {
	return fmt.Sprintf("%s could not be marked as printed (%v), so its settled steps may be shown again", s.Display(SettledFile), err)
}

// writeExtras writes extras.json for r alone.
func (s Store) writeExtras(r *Record) error {
	_, raw, err := r.encodeExtras()
	if err != nil {
		return err
	}
	return s.WriteFile(ExtrasFile, raw)
}

// writeRecordOnly writes record.json alone, leaving the side files as they
// stand: for a closed record written in place of one that could not be read
// or written whole, whose side files still hold what it held.
func (s Store) writeRecordOnly(r *Record) error {
	raw, err := encodeDoc(r.legacy())
	if err != nil {
		return err
	}
	return s.WriteFile(RecordFile, raw)
}

// readDocs reads the two side files. strict refuses a file that cannot be
// read safely or does not parse, as ErrUnsafe naming it; otherwise such a
// file is left out, a note says so, and no write replaces it.
func (s Store) readDocs(strict bool) (*settledDoc, *extrasDoc, sideFiles, []string, error) {
	side := sideFiles{read: true, raw: map[string][]byte{}, unreadable: map[string]bool{}}
	var notes []string
	var settled *settledDoc
	var extras *extrasDoc
	for _, f := range []struct {
		name string
		into any
	}{{SettledFile, &settled}, {ExtrasFile, &extras}} {
		raw, err := s.ReadFile(f.name)
		if errors.Is(err, fs.ErrNotExist) && !errors.Is(err, ErrUnsafe) {
			continue
		}
		if err == nil {
			var v struct {
				SchemaVersion int `json:"schema_version"`
			}
			switch {
			case json.Unmarshal(raw, &v) != nil || json.Unmarshal(raw, f.into) != nil:
				err = fmt.Errorf("%w: %s does not parse", ErrUnsafe, s.Display(f.name))
			case v.SchemaVersion != sideSchema:
				err = fmt.Errorf("%w: %s has schema_version %d, this abcd reads %d", ErrUnsafe, s.Display(f.name), v.SchemaVersion, sideSchema)
			}
		}
		if err != nil {
			if strict {
				return nil, nil, side, nil, err
			}
			side.unreadable[f.name] = true
			notes = append(notes, fmt.Sprintf("%v, so nothing from it is printed; it is not written over", err))
			// A file that does not parse may have left a partial decode.
			if f.name == SettledFile {
				settled = nil
			} else {
				extras = nil
			}
			continue
		}
		side.raw[f.name] = raw
	}
	return settled, extras, side, notes, nil
}

// readSide reads the two side files and merges them into r (Record.merge),
// naming on r a file that is gone, and marking a closing whose closer they
// can no longer say (Closing.MarkLost). strict is as in readDocs.
func (s Store) readSide(r *Record, strict bool) ([]string, error) {
	settled, extras, side, notes, err := s.readDocs(strict)
	if err != nil {
		return nil, err
	}
	inline := r.hasNewerFields()
	r.side = side
	r.merge(settled, extras)
	lost := r.side.unreadable[ExtrasFile]
	if extras == nil && !lost && !inline && (settled != nil || r.side.unreadable[SettledFile] || s.sentinelStands()) {
		lost = true
		r.notice(fmt.Sprintf("%s is missing, so the classes, handles and notes of the open steps, and who closed the record, are not known", s.Display(ExtrasFile)))
	}
	if lost && r.Closed != nil && !r.Closed.Agent {
		r.Closed.MarkLost = true
	}
	if a := r.side.applied; a != nil && a.SettledCount > 0 && settled == nil && !r.side.unreadable[SettledFile] {
		r.notice(fmt.Sprintf("%s is missing, so the settled steps it held (%d) cannot be shown", s.Display(SettledFile), a.SettledCount))
	}
	return notes, nil
}

// sentinelStands reports whether the away sentinel is there: a trace that a
// build which writes extras.json set the mode here.
func (s Store) sentinelStands() bool {
	_, err := os.Lstat(s.SentinelPath())
	return err == nil
}

// hasNewerFields reports whether the record, as record.json held it, carries
// fields added since v0.19.1: a record written before the split.
func (r *Record) hasNewerFields() bool {
	if r.SentinelLaid || r.CarriedFromAgent != nil || (r.Closed != nil && (r.Closed.Agent || r.Closed.Session != "")) {
		return true
	}
	return slices.ContainsFunc(r.Queue, func(q QueuedStep) bool { return q.Handle != "" || q.Act != "" || q.Settled != nil })
}

// orphan is what the side files hold of a record whose record.json is
// absent: its settled steps, its closing, its watch and its notices, under
// its own stamp, ended at its start and, when no closing is kept, unclosed.
// Its open steps' words went with record.json. It is nil when the files hold
// nothing the person has not seen. strict is as in readDocs.
func (s Store) orphan(strict bool) (*Record, []string, sideFiles, error) {
	settled, extras, side, notes, err := s.readDocs(strict)
	if err != nil || (settled == nil && extras == nil) {
		return nil, notes, side, err
	}
	r := &Record{SchemaVersion: SchemaVersion, side: side}
	var stamp recordStamp
	if extras != nil {
		stamp = extras.Record
		if c := extras.Closed; c != nil {
			r.Closed = &Closing{By: c.By, From: c.From, At: c.At}
		}
	} else {
		stamp = settled.Record
	}
	r.Start, r.SetBy, r.SetFrom, r.Until = stamp.Start, stamp.SetBy, stamp.SetFrom, stamp.Start
	r.merge(settled, extras)
	// A record not yet closed is named whatever it held: its stops and its
	// watch went with record.json.
	if (extras == nil || extras.Closed != nil) && (r.settledPrinted || r.SettledCount() == 0) && !r.Unacknowledged() && !r.carriedUnread() {
		return nil, notes, side, nil
	}
	what := "the open steps, items handed back and stops it held are not known"
	if extras != nil && extras.openHeld() > 0 {
		what = fmt.Sprintf("the words of %s it held are not known", count(extras.openHeld(), "open step", "open steps"))
	}
	if n := r.SettledCount(); n > 0 && !r.settledPrinted {
		what += fmt.Sprintf("; %s not yet printed are in %s", count(n, "settled step", "settled steps"), s.Display(SettledFile))
	}
	r.notice(fmt.Sprintf("%s was missing, so %s", s.Display(RecordFile), what))
	return r, notes, r.side, nil
}

// noticesKept bounds Record.Notices, the oldest giving way.
const noticesKept = 12

// notice names on the record something lost or kept aside, once.
func (r *Record) notice(line string) {
	if slices.Contains(r.Notices, line) {
		return
	}
	r.Notices = append(r.Notices[:len(r.Notices):len(r.Notices)], line)
	if n := len(r.Notices); n > noticesKept {
		r.Notices = r.Notices[n-noticesKept:]
	}
	r.side.fresh = append(r.side.fresh, line)
}

// leftBehind carries what extras held of a record another replaced without
// it (an older abcd's set): its
// notes, while the person had not read it, and an agent's close they have not
// acknowledged, with the classes it held and the directories it found
// missing, and how many open steps lost their words. It reports whether it
// kept an unacknowledged close.
func (r *Record) leftBehind(extras *extrasDoc) bool {
	c := extras.Closed
	if c == nil || (c.Agent || c.MarkLost) && c.Acknowledged == nil {
		for _, n := range extras.Notices {
			r.notice(n)
		}
	}
	// A record replaced once closed carries none of its open steps over. One
	// replaced while open may, so only those not in this queue are counted.
	lost := extras.openHeld()
	if c == nil {
		lost = 0
		for _, e := range extras.Steps {
			if !slices.ContainsFunc(r.Queue, func(q QueuedStep) bool { return q.key() == e.Key }) {
				lost++
			}
		}
	}
	gone := ""
	if lost > 0 {
		gone = fmt.Sprintf("the words of %s it held are gone", count(lost, "open step", "open steps"))
	}
	switch {
	case c == nil:
		c = extras.CarriedFromAgent
	case !c.Agent && !c.MarkLost:
		return false
	}
	if c == nil || c.Acknowledged != nil {
		if extras.Closed == nil && gone != "" {
			r.notice("a newer record replaced an earlier away record; " + gone)
		}
		return false
	}
	var classes []string
	for _, e := range extras.Steps {
		if e.Act != "" && !slices.Contains(classes, clean(e.Act)) {
			classes = append(classes, clean(e.Act))
		}
	}
	line := c.endedWords() + ", closing an earlier away record, and you have not acknowledged it; a newer record replaced it"
	if len(classes) > 0 {
		line += ", which held steps queued under " + strings.Join(classes, ", ")
	}
	if gone != "" {
		line += "; " + gone
	}
	r.notice(line)
	if words := closedHomeDirsWords(c); words != "" {
		r.notice(words)
	}
	return true
}

// merge lays the side files over the record read from record.json. A field
// record.json itself carries (a record written before the split) is kept;
// one it lacks is taken from extras.json, or from the previous it holds
// while record.json is still the record before; and the settled steps of
// settled.json join the queue, each in place of an open copy of itself, when
// the file names this record or lacks the printed marker.
// The queue then takes the order extras gives, a step it does not name
// (one an older abcd queued) last.
func (r *Record) merge(settled *settledDoc, extras *extrasDoc) {
	mine := extras
	if extras != nil && !extras.Record.is(r.stamp()) && extras.Previous != nil && extras.Previous.Record.is(r.stamp()) {
		mine = extras.Previous
	}
	if mine != nil {
		if mine.Record.is(r.stamp()) {
			r.side.applied = mine
			r.SentinelLaid = r.SentinelLaid || mine.SentinelLaid
			if len(r.HomeDirs) == 0 {
				r.HomeDirs = mine.HomeDirs
			}
			if r.HomeDirsUnwatched == 0 {
				r.HomeDirsUnwatched = mine.HomeDirsUnwatched
			}
			if r.ShedSettled == 0 {
				r.ShedSettled = mine.ShedSettled
			}
			if r.CarriedFromAgent == nil {
				r.CarriedFromAgent = mine.CarriedFromAgent
			}
			if len(r.Notices) == 0 {
				r.Notices = mine.Notices
			}
			// A write cut short before record.json: what it noted holds.
			if mine != extras {
				for _, n := range extras.Notices {
					r.notice(n)
				}
			}
			if c, e := r.Closed, mine.Closed; c != nil && e != nil && c.By == e.By && c.From == e.From && c.At.Equal(e.At) {
				if c.Session == "" && !c.Agent && c.Acknowledged == nil && len(c.HomeDirsMissing) == 0 && c.HomeDirsMissingMore == 0 {
					c.Session, c.Agent, c.MarkLost, c.Acknowledged, c.HomeDirsMissing, c.HomeDirsMissingMore = e.Session, e.Agent, e.MarkLost, e.Acknowledged, e.HomeDirsMissing, e.HomeDirsMissingMore
				}
			}
			// Closed with no closing kept here: an older abcd closed it, and
			// printed no note.
			// Nor did it keep who closed it, so open steps the person may
			// not have seen wait for their acknowledgement.
			if r.Closed != nil && mine.Closed == nil {
				r.side.fresh = append(r.side.fresh, r.Notices...)
				r.Closed.MarkLost = !r.Closed.Agent && r.OpenCount() > 0
			}
		}
		used := make([]bool, len(mine.Steps))
		for i := range r.Queue {
			q := &r.Queue[i]
			if !q.Open() {
				continue
			}
			k := q.key()
			for j, e := range mine.Steps {
				if used[j] || e.Key != k {
					continue
				}
				used[j] = true
				if q.Handle == "" {
					q.Handle = e.Handle
				}
				if q.Act == "" {
					q.Act = e.Act
				}
				q.ShownToPerson = q.ShownToPerson || e.Shown
				break
			}
		}
		for i := range r.HandedBack {
			h := &r.HandedBack[i]
			if h.Note != "" {
				continue
			}
			for _, e := range mine.HandedBack {
				if e.Branch == h.Branch && e.Head == h.Head && e.At.Equal(h.At) {
					h.Note = e.Note
					break
				}
			}
		}
	}
	if same := settled != nil && settled.Record.is(r.stamp()); same || (settled != nil && !settled.Printed) {
		// The marker holds for this record's own file only: steps carried
		// from another record's are not yet printed for this one.
		r.settledPrinted = same && settled.Printed
		for _, s := range settled.Steps {
			if s.Open() {
				continue
			}
			id, k := s.ID(), s.key()
			r.Queue = slices.DeleteFunc(r.Queue, func(q QueuedStep) bool { return q.ID() == id && q.key() == k })
			r.Queue = append(r.Queue, s)
		}
	}
	if mine != nil && !mine.Record.is(r.stamp()) {
		kept := r.leftBehind(mine)
		// Another record than the one extras.json names, closed with steps
		// open or over an unacknowledged close: its closer is not known.
		if r.Closed != nil && !r.Closed.Agent && (kept || r.OpenCount() > 0) {
			r.Closed.MarkLost = true
		}
	}
	if mine != nil && len(mine.Order) > 0 {
		pos := make(map[string]int, len(mine.Order))
		for i, id := range mine.Order {
			if _, ok := pos[id]; !ok {
				pos[id] = i
			}
		}
		at := func(q QueuedStep) int {
			if i, ok := pos[q.ID()]; ok {
				return i
			}
			return len(mine.Order)
		}
		slices.SortStableFunc(r.Queue, func(a, b QueuedStep) int { return at(a) - at(b) })
	}
}

// SettledCount is the number of steps settled and kept.
func (r *Record) SettledCount() int { return len(r.Queue) - r.OpenCount() }

// UnshownSettled counts the settled steps of a record read as closed by the
// person that no `abcd mode back` of this build printed: one an older abcd's
// back closed. Zero for any other record, whose views list them.
func (r *Record) UnshownSettled() int {
	if r == nil || r.Closed == nil || r.Unacknowledged() || r.settledPrinted {
		return 0
	}
	return r.SettledCount()
}
