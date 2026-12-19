package reviewsheet

// fold.go reads a sheet: its files in name order, folded into the rounds they
// say. Nothing here is exported, so nothing of the store's content leaves the
// package; the reader of a later step reads the same files through the types
// this package exports.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

const (
	openFile   = "open.json"
	kindRound  = "round"
	kindDisp   = "disp"
	kindEvent  = "event"
	stampLayou = "20060102T150405.000000Z"
	// maxFile bounds one file a sheet holds, written and read alike.
	maxFile = 256 << 10
)

// fileRe is the name of a round, disposition or event file: its kind, its
// moment, its writer and eight random hex digits.
var fileRe = regexp.MustCompile(`^(round|disp|event)-([0-9]{8}T[0-9]{6}\.[0-9]{6}Z)-(loop|hand)-[0-9a-f]{8}\.json$`)

// sheetRe is a sheet's directory name: sht-, the moment it opened to the
// microsecond, and eight random hex digits.
var sheetRe = regexp.MustCompile(`^sht-([0-9]{18})-[0-9a-f]{8}$`)

// meta is open.json, written once as the sheet opens.
type meta struct {
	Schema   int       `json:"schema_version"`
	ID       string    `json:"id"`
	Branch   string    `json:"branch"`
	Route    Route     `json:"route"`
	Run      string    `json:"run,omitempty"`
	OpenedAt time.Time `json:"opened_at"`
}

// dispEntry is a DispositionEntry as stored.
type dispEntry struct {
	Reviewer    string      `json:"reviewer,omitempty"`
	Ordinal     int         `json:"ordinal,omitempty"`
	Location    string      `json:"location,omitempty"`
	Disposition Disposition `json:"disposition"`
	Status      Status      `json:"status,omitempty"`
}

// record is one round, disposition or event file.
type record struct {
	Schema int       `json:"schema_version"`
	Kind   string    `json:"kind"`
	Writer Route     `json:"writer"`
	At     time.Time `json:"at"`

	// A round.
	Round     string     `json:"round,omitempty"`
	Number    int        `json:"number,omitempty"`
	Head      string     `json:"head,omitempty"`
	Cause     Cause      `json:"cause,omitempty"`
	Full      bool       `json:"full,omitempty"`
	Started   *time.Time `json:"started,omitempty"`
	Reviewers []Reviewer `json:"reviewers,omitempty"`
	Findings  []Finding  `json:"findings,omitempty"`

	// A disposition set (a round record may carry some too).
	Entries []dispEntry `json:"entries,omitempty"`

	// An event.
	Name         string   `json:"name,omitempty"`
	LogPath      string   `json:"log_path,omitempty"`
	Builder      *Builder `json:"builder,omitempty"`
	ChangedFiles int      `json:"changed_files,omitempty"`
}

// roundState is a round as its files fold.
type roundState struct {
	Label         string
	Number        int
	Head          string
	Cause         Cause
	CauseDeclared bool
	Full          bool
	Started       time.Time
	Reviewers     []Reviewer
	Findings      []Finding
	// writers tells which writer set each reviewer's entry, by index.
	writers []Route
}

func (r *roundState) hand() bool { return strings.HasPrefix(r.Label, "h") }

// holds reports the index of the reviewer whose return has digest.
func (r *roundState) holds(digest string) int {
	if digest == "" {
		return -1
	}
	return slices.IndexFunc(r.Reviewers, func(v Reviewer) bool { return v.Digest == digest })
}

// sheetState is a sheet as its files fold.
type sheetState struct {
	Meta   meta
	Rounds []*roundState
	Events []record
	// Last is the moment of the sheet's last write, from its files' names.
	Last time.Time
	// LastHead is the head of the round written last, "" before a round.
	LastHead string
	Landed   bool
	// Unreadable counts files that could not be read and were passed over.
	Unreadable int
}

func (st *sheetState) round(label, head string) *roundState {
	for _, r := range st.Rounds {
		if r.Label == label && r.Head == head {
			return r
		}
	}
	return nil
}

func (st *sheetState) roundByLabel(label string) *roundState {
	for _, r := range slices.Backward(st.Rounds) {
		if r.Label == label {
			return r
		}
	}
	return nil
}

// fullCause says whether a declared cause reads the lane's own change.
func fullCause(c Cause) bool {
	switch c {
	case CauseFirst, CauseFix, CauseSync, CauseFullCheckFix, CauseCIFix:
		return true
	}
	return false
}

func stampOf(name string) (time.Time, bool) {
	m := fileRe.FindStringSubmatch(name)
	if m == nil {
		return time.Time{}, false
	}
	t, err := time.Parse(stampLayou, m[2])
	return t, err == nil
}

func sheetTime(id string) time.Time {
	m := sheetRe.FindStringSubmatch(id)
	if m == nil {
		return time.Time{}
	}
	t, err := time.Parse("060102150405", m[1][:12])
	if err != nil {
		return time.Time{}
	}
	us, _ := strconv.Atoi(m[1][12:])
	return t.Add(time.Duration(us) * time.Microsecond)
}

// listSheets is the store's sheet folders, oldest first.
func listSheets(root *os.Root) ([]string, error) {
	names, err := listDir(root)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, n := range names {
		if sheetRe.MatchString(n) {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return out, nil
}

func listDir(root *os.Root) ([]string, error) {
	d, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	defer d.Close()
	entries, err := d.ReadDir(-1)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out, nil
}

// readMeta reads a sheet's open.json.
func readMeta(root *os.Root, id string) (meta, error) {
	sub, err := openSheet(root, id)
	if err != nil {
		return meta{}, err
	}
	defer sub.Close()
	return readMetaIn(sub, id)
}

func readMetaIn(sub *os.Root, id string) (meta, error) {
	b, err := fsutil.ReadGuardedInRoot(sub, openFile, maxFile)
	if err != nil {
		return meta{}, err
	}
	var m meta
	if err := json.Unmarshal(b, &m); err != nil {
		return meta{}, err
	}
	if m.Schema < 1 || m.ID != id || m.Branch == "" {
		return meta{}, errors.New("not a sheet's opening")
	}
	return m, nil
}

// openSheet opens a sheet's folder as a root, refusing anything that is not a
// plain folder.
func openSheet(root *os.Root, id string) (*os.Root, error) {
	fi, err := root.Lstat(id)
	if err != nil {
		return nil, err
	}
	if !fi.IsDir() {
		return nil, fmt.Errorf("%s is not a folder", id)
	}
	return root.OpenRoot(id)
}

// readSheet folds the sheet id's files. A file that cannot be read or parsed
// is counted and passed over: the sheet reads as the rest of its files say.
func readSheet(root *os.Root, id string) (*sheetState, error) {
	sub, err := openSheet(root, id)
	if err != nil {
		return nil, err
	}
	defer sub.Close()
	m, err := readMetaIn(sub, id)
	if err != nil {
		return nil, err
	}
	names, err := listDir(sub)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, n := range names {
		if fileRe.MatchString(n) {
			files = append(files, n)
		}
	}
	// the stamp leads after the kind, so order by it, then by name
	slices.SortFunc(files, func(a, b string) int {
		ta, _ := stampOf(a)
		tb, _ := stampOf(b)
		if c := ta.Compare(tb); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
	st := &sheetState{Meta: m, Last: sheetTime(id)}
	if m.OpenedAt.After(st.Last) {
		st.Last = m.OpenedAt
	}
	for _, n := range files {
		at, _ := stampOf(n)
		if at.After(st.Last) {
			st.Last = at
		}
		b, err := fsutil.ReadGuardedInRoot(sub, n, maxFile)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			st.Unreadable++
			continue
		}
		var rec record
		if err != nil || json.Unmarshal(b, &rec) != nil || rec.Schema < 1 {
			st.Unreadable++
			continue
		}
		st.apply(rec)
	}
	st.finish()
	return st, nil
}

func (st *sheetState) apply(rec record) {
	switch rec.Kind {
	case kindRound:
		r := st.round(rec.Round, rec.Head)
		if r == nil {
			r = &roundState{Label: rec.Round, Number: rec.Number, Head: rec.Head, Cause: CauseUnknown}
			st.Rounds = append(st.Rounds, r)
		}
		st.LastHead = rec.Head
		if rec.Cause != "" {
			r.Cause, r.CauseDeclared, r.Full = rec.Cause, true, rec.Full
		}
		if r.Started.IsZero() && rec.Started != nil {
			r.Started = *rec.Started
		}
		for _, v := range rec.Reviewers {
			r.mergeReviewer(v, rec.Writer)
		}
		for _, f := range rec.Findings {
			r.mergeFinding(f)
		}
		r.applyEntries(rec.Entries)
	case kindDisp:
		for _, r := range st.Rounds {
			if r.Label == rec.Round {
				r.applyEntries(rec.Entries)
			}
		}
	case kindEvent:
		st.Events = append(st.Events, rec)
		if rec.Name == EventLanded {
			st.Landed = true
		}
	}
}

// mergeReviewer adds a reviewer's entry, or updates the one that holds the
// same return. An update never takes a known value from a writer that knew
// one for an unknown, and a different writer never replaces a known model or
// role: the loop's own record of a return stands over the receipt's copy.
func (r *roundState) mergeReviewer(v Reviewer, w Route) {
	i := r.holds(v.Digest)
	if i < 0 && v.Digest == "" {
		i = slices.IndexFunc(r.Reviewers, func(o Reviewer) bool { return o.ID == v.ID })
	}
	if i < 0 {
		r.Reviewers = append(r.Reviewers, v)
		r.writers = append(r.writers, w)
		return
	}
	old, ow := r.Reviewers[i], r.writers[i]
	same := ow == w
	if v.Model != ModelUnknown && (same || old.Model == ModelUnknown) {
		old.Model, old.ModelStatus = v.Model, v.ModelStatus
	}
	if v.Role != RoleUnknown && (same || old.Role == RoleUnknown) {
		old.Role = v.Role
	}
	if v.Verdict != VerdictUnknown {
		old.Verdict = v.Verdict
	}
	if v.Tier != "" && (same || old.Tier == "") {
		old.Tier = v.Tier
	}
	if v.NamedModel != "" {
		old.NamedModel = v.NamedModel
	}
	if old.Digest == "" {
		old.Digest = v.Digest
	}
	r.Reviewers[i] = old
	if old.Model == v.Model {
		r.writers[i] = w
	}
}

// mergeFinding adds a finding, or updates the one at its reviewer and
// ordinal: an unknown never replaces a known location or severity, and a
// disposition is taken only where the write declares one.
func (r *roundState) mergeFinding(f Finding) {
	i := slices.IndexFunc(r.Findings, func(o Finding) bool { return o.Reviewer == f.Reviewer && o.Ordinal == f.Ordinal })
	if i < 0 {
		r.Findings = append(r.Findings, f)
		return
	}
	o := r.Findings[i]
	if f.Location != "" && (f.Location != LocationUnknown || o.Location == "" || o.Location == LocationUnknown) {
		o.Location = f.Location
	}
	if f.Severity != "" && (f.Severity != SeverityUnknown || o.Severity == "" || o.Severity == SeverityUnknown) {
		o.Severity = f.Severity
	}
	o.Security = o.Security || f.Security
	if f.Disposition != "" {
		o.Disposition, o.DispositionStatus = f.Disposition, f.DispositionStatus
	}
	r.Findings[i] = o
}

func (r *roundState) applyEntries(es []dispEntry) {
	for _, e := range es {
		for i, f := range r.Findings {
			if e.Reviewer != "" && f.Reviewer != e.Reviewer || e.Ordinal != 0 && f.Ordinal != e.Ordinal ||
				e.Location != "" && f.Location != e.Location {
				continue
			}
			r.Findings[i].Disposition, r.Findings[i].DispositionStatus = e.Disposition, e.Status
		}
	}
}

// finish gives what no file said its unknown.
func (st *sheetState) finish() {
	for _, r := range st.Rounds {
		for i := range r.Findings {
			if r.Findings[i].Disposition == "" {
				r.Findings[i].Disposition = DispUnknown
			}
			if r.Findings[i].Severity == "" {
				r.Findings[i].Severity = SeverityUnknown
			}
			if r.Findings[i].Location == "" {
				r.Findings[i].Location = LocationUnknown
			}
		}
	}
}
