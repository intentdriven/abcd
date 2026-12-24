// Package sheetread is the reader of the fact sheet abcd keeps of how each
// change was reviewed (itd-2612181318193433, spc-2612181856357566, step 5): it
// reads the sheets the writer (internal/core/reviewsheet) keeps under abcd's
// home, joins each to the landing that merged it, and classes the failures
// that came after review as confirmed, unattributed or possible escapes (D4).
//
// It is the other half of a seam (D2). The writer exports nothing that returns
// a stored sheet's content; this package reads the same files through the
// vocabulary the writer exports, and so imports internal/core/landings, which
// reaches the forge, while neither the landings package nor the loop imports
// it. Nothing that picks a model or a tier may import it either: a test in a
// later step holds that.
//
// Every string read from a sheet or from the forge is cleaned before it is
// held, for a terminal and of the home directory's name, so no surface that
// prints a sheet needs to remember to.
package sheetread

import (
	"context"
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

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/reviewsheet"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The store's file shapes, as the writer names them. A test writes through the
// writer and reads through this package, so a drift between the two is found.
const (
	openFile    = "open.json"
	kindRound   = "round"
	kindDisp    = "disp"
	kindEvent   = "event"
	stampLayout = "20060102T150405.000000Z"
	maxFile     = 256 << 10
	maxText     = 300
)

var (
	fileRe     = regexp.MustCompile(`^(round|disp|event)-([0-9]{8}T[0-9]{6}\.[0-9]{6}Z)-(loop|hand)-[0-9a-f]{8}\.json$`)
	sheetRe    = regexp.MustCompile(`^sht-([0-9]{18})-[0-9a-f]{8}$`)
	commitRe   = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)
	tokenRe    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,63}$`)
	locationRe = regexp.MustCompile(`^(?:[A-Za-z0-9_./@+-]{1,300}(?::[0-9]{1,7}(?:-[0-9]{1,7})?)?|criterion:[A-Za-z0-9_.-]{1,80})$`)
	handRe     = regexp.MustCompile(`^h[0-9]+$`)
)

// clean is a string read from a sheet or from the forge as a surface may
// print it: the home directory's name redacted and every control, bidi and
// zero-width rune masked.
func clean(s string) string {
	if len(s) > maxText {
		s = s[:maxText]
	}
	return termsafe.SanitizeLine(fsutil.RedactHome(s))
}

// Round is one round of a sheet as its files fold: the round's number or
// label, the head it judged, the cause it was stored under and the cause the
// reader shows (a round that cured a failed CI run shows the cause fix of a
// failed CI run over the stored one), whether it was a full round over the
// lane's own change, its reviewers and its findings.
type Round struct {
	Label         string
	Number        int
	Head          string
	Cause         reviewsheet.Cause
	CauseShown    reviewsheet.Cause
	CauseDeclared bool
	Full          bool
	At            time.Time
	Reviewers     []reviewsheet.Reviewer
	Findings      []reviewsheet.Finding

	writers []reviewsheet.Route
}

// Hand reports whether the round is a hand-recorded one (the h series).
func (r *Round) Hand() bool { return handRe.MatchString(r.Label) }

// Passed reports whether every reviewer of the round passed the head, and at
// least one reviewed it.
func (r *Round) Passed() bool {
	return len(r.Reviewers) > 0 && !slices.ContainsFunc(r.Reviewers, func(v reviewsheet.Reviewer) bool {
		return v.Verdict != reviewsheet.VerdictPass
	})
}

// Event is one event a sheet records beside its rounds.
type Event struct {
	Name         string
	At           time.Time
	Head         string
	LogPath      string
	Builder      reviewsheet.Builder
	ChangedFiles int

	// logRaw is the log path as the sheet stored it, for the reader's own read
	// of the log: LogPath is redacted for display and no longer names the file.
	logRaw string
}

// Sheet is one sheet as its files fold.
type Sheet struct {
	ID     string
	Branch string
	Route  reviewsheet.Route
	Run    string
	Opened time.Time
	Last   time.Time
	Rounds []*Round
	Events []Event
	// Unreadable counts the files of the sheet that could not be read and were
	// passed over: the sheet's rounds then read unknown.
	Unreadable int

	lastHead string
}

// LastHead is the head of the round written last, "" before a round: the
// sheet's last reviewed head.
func (s *Sheet) LastHead() string {
	return s.lastHead
}

type meta struct {
	Schema   int               `json:"schema_version"`
	ID       string            `json:"id"`
	Branch   string            `json:"branch"`
	Route    reviewsheet.Route `json:"route"`
	Run      string            `json:"run,omitempty"`
	OpenedAt time.Time         `json:"opened_at"`
}

type dispEntry struct {
	Reviewer    string                  `json:"reviewer,omitempty"`
	Ordinal     int                     `json:"ordinal,omitempty"`
	Location    string                  `json:"location,omitempty"`
	Disposition reviewsheet.Disposition `json:"disposition"`
	Status      reviewsheet.Status      `json:"status,omitempty"`
}

type record struct {
	Schema int               `json:"schema_version"`
	Kind   string            `json:"kind"`
	Writer reviewsheet.Route `json:"writer"`
	At     time.Time         `json:"at"`

	Round     string                 `json:"round,omitempty"`
	Number    int                    `json:"number,omitempty"`
	Head      string                 `json:"head,omitempty"`
	Cause     reviewsheet.Cause      `json:"cause,omitempty"`
	Full      bool                   `json:"full,omitempty"`
	Reviewers []reviewsheet.Reviewer `json:"reviewers,omitempty"`
	Findings  []reviewsheet.Finding  `json:"findings,omitempty"`
	Entries   []dispEntry            `json:"entries,omitempty"`

	Name         string               `json:"name,omitempty"`
	LogPath      string               `json:"log_path,omitempty"`
	Builder      *reviewsheet.Builder `json:"builder,omitempty"`
	ChangedFiles int                  `json:"changed_files,omitempty"`
}

func stampOf(name string) (time.Time, bool) {
	m := fileRe.FindStringSubmatch(name)
	if m == nil {
		return time.Time{}, false
	}
	t, err := time.Parse(stampLayout, m[2])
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

// readStore reads every sheet of the repository's store. A sheet whose opening
// cannot be read is counted and passed over, said in the notice, so a lane
// whose sheet is lost reads as having none.
func (r *Reader) readStore(ctx context.Context) (sheets []*Sheet, notice string, err error) {
	rootSha, err := gitutil.RootCommitContext(ctx, r.Dir)
	if err != nil || !commitRe.MatchString(rootSha) {
		return nil, "", fmt.Errorf("reading the repository's root commit: %v", err)
	}
	if r.Home == "" {
		return nil, "", errors.New("this process has no home for the review sheet store")
	}
	store, err := fsutil.OpenHomeScope(r.Home, abcdhome.Rel(reviewsheet.StoreLeaf, rootSha))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) || os.IsNotExist(err) {
			return nil, "", nil
		}
		return nil, "", fmt.Errorf("opening the review sheet store: %s", clean(err.Error()))
	}
	defer store.Close()
	ids, err := listIDs(store)
	if err != nil {
		return nil, "", fmt.Errorf("listing the review sheet store: %s", clean(err.Error()))
	}
	lost := 0
	for _, id := range ids {
		sh, err := readSheet(store, id)
		if err != nil {
			lost++
			continue
		}
		sheets = append(sheets, sh)
	}
	if lost > 0 {
		notice = fmt.Sprintf("%d stored review sheet(s) could not be read; their lanes read as having none", lost)
	}
	return sheets, notice, nil
}

func listIDs(root *os.Root) ([]string, error) {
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
		if sheetRe.MatchString(e.Name()) {
			out = append(out, e.Name())
		}
	}
	slices.Sort(out)
	return out, nil
}

func readSheet(store *os.Root, id string) (*Sheet, error) {
	fi, err := store.Lstat(id)
	if err != nil {
		return nil, err
	}
	if !fi.IsDir() {
		return nil, fmt.Errorf("%s is not a folder", id)
	}
	sub, err := store.OpenRoot(id)
	if err != nil {
		return nil, err
	}
	defer sub.Close()
	b, err := fsutil.ReadGuardedInRoot(sub, openFile, maxFile)
	if err != nil {
		return nil, err
	}
	var m meta
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	if m.Schema < 1 || m.ID != id || m.Branch == "" || (m.Route != reviewsheet.RouteLoop && m.Route != reviewsheet.RouteHand) {
		return nil, errors.New("not a sheet's opening")
	}
	d, err := sub.Open(".")
	if err != nil {
		return nil, err
	}
	entries, err := d.ReadDir(-1)
	d.Close()
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if fileRe.MatchString(e.Name()) {
			files = append(files, e.Name())
		}
	}
	slices.SortFunc(files, func(a, b string) int {
		ta, _ := stampOf(a)
		tb, _ := stampOf(b)
		if c := ta.Compare(tb); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
	sh := &Sheet{ID: id, Branch: clean(m.Branch), Route: m.Route, Run: clean(m.Run), Opened: m.OpenedAt, Last: sheetTime(id)}
	if m.OpenedAt.After(sh.Last) {
		sh.Last = m.OpenedAt
	}
	for _, n := range files {
		at, _ := stampOf(n)
		if at.After(sh.Last) {
			sh.Last = at
		}
		raw, err := fsutil.ReadGuardedInRoot(sub, n, maxFile)
		var rec record
		if err != nil || json.Unmarshal(raw, &rec) != nil || rec.Schema < 1 {
			if err != nil && errors.Is(err, fs.ErrNotExist) {
				continue
			}
			sh.Unreadable++
			continue
		}
		sh.apply(rec)
	}
	sh.finish()
	return sh, nil
}

func (s *Sheet) round(label, head string) *Round {
	for _, r := range s.Rounds {
		if r.Label == label && r.Head == head {
			return r
		}
	}
	return nil
}

func fullCause(c reviewsheet.Cause) bool {
	switch c {
	case reviewsheet.CauseFirst, reviewsheet.CauseFix, reviewsheet.CauseSync, reviewsheet.CauseFullCheckFix, reviewsheet.CauseCIFix:
		return true
	}
	return false
}

func (s *Sheet) apply(rec record) {
	switch rec.Kind {
	case kindRound:
		if !commitRe.MatchString(rec.Head) || rec.Round == "" {
			s.Unreadable++
			return
		}
		r := s.round(rec.Round, rec.Head)
		if r == nil {
			r = &Round{Label: clean(rec.Round), Number: rec.Number, Head: rec.Head, Cause: reviewsheet.CauseUnknown, At: rec.At}
			s.Rounds = append(s.Rounds, r)
		}
		if rec.Cause != "" {
			r.Cause, r.CauseDeclared, r.Full = normCause(rec.Cause), true, rec.Full && fullCause(rec.Cause)
		}
		for _, v := range rec.Reviewers {
			r.mergeReviewer(cleanReviewer(v), rec.Writer)
		}
		for _, f := range rec.Findings {
			r.mergeFinding(cleanFinding(f))
		}
		r.applyEntries(rec.Entries)
		s.lastHead = rec.Head
	case kindDisp:
		for _, r := range s.Rounds {
			if r.Label == rec.Round {
				r.applyEntries(rec.Entries)
			}
		}
	case kindEvent:
		ev := Event{Name: clean(rec.Name), At: rec.At, ChangedFiles: max(rec.ChangedFiles, 0)}
		if commitRe.MatchString(rec.Head) {
			ev.Head = rec.Head
		}
		ev.LogPath = clean(rec.LogPath)
		if len(rec.LogPath) <= maxText {
			ev.logRaw = rec.LogPath
		}
		if rec.Builder != nil {
			ev.Builder = cleanBuilder(*rec.Builder)
		}
		s.Events = append(s.Events, ev)
	}
}

func (s *Sheet) finish() {
	for _, r := range s.Rounds {
		r.CauseShown = r.Cause
		for i := range r.Findings {
			if r.Findings[i].Disposition == "" {
				r.Findings[i].Disposition = reviewsheet.DispUnknown
			}
			if r.Findings[i].Severity == "" {
				r.Findings[i].Severity = reviewsheet.SeverityUnknown
			}
			if r.Findings[i].Location == "" {
				r.Findings[i].Location = reviewsheet.LocationUnknown
			}
		}
	}
}

func normCause(c reviewsheet.Cause) reviewsheet.Cause {
	switch c {
	case reviewsheet.CauseFirst, reviewsheet.CauseFix, reviewsheet.CauseSync, reviewsheet.CauseFullCheckFix,
		reviewsheet.CauseCIFix, reviewsheet.CauseRecords, reviewsheet.CauseDelta:
		return c
	}
	return reviewsheet.CauseUnknown
}

func normStatus(s reviewsheet.Status) reviewsheet.Status {
	switch s {
	case reviewsheet.StatusReported, reviewsheet.StatusAsked, reviewsheet.StatusNamed, reviewsheet.StatusDeclared, reviewsheet.StatusCommit:
		return s
	}
	return reviewsheet.StatusUnknown
}

var vendorRe = regexp.MustCompile(`^[A-Za-z]+:[A-Za-z0-9]`)

// canonModel is a model as one name: the trailer's Vendor:model and the run
// state's bare id are the same model, so a vendor of letters alone before a
// colon is dropped, and one model is never two rows of anything computed from
// the sheets.
func canonModel(m string) string {
	if vendorRe.MatchString(m) {
		_, id, _ := strings.Cut(m, ":")
		return id
	}
	return m
}

func cleanBuilder(b reviewsheet.Builder) reviewsheet.Builder {
	b.Model = canonModel(b.Model)
	if !reviewsheet.ValidModel(b.Model) {
		return reviewsheet.Builder{Model: reviewsheet.ModelUnknown, Status: reviewsheet.StatusUnknown}
	}
	return reviewsheet.Builder{Model: clean(b.Model), Status: normStatus(b.Status)}
}

func cleanReviewer(v reviewsheet.Reviewer) reviewsheet.Reviewer {
	v.Model, v.NamedModel = canonModel(v.Model), canonModel(v.NamedModel)
	switch v.Role {
	case reviewsheet.RoleRuthless, reviewsheet.RoleSecurity, reviewsheet.RoleAuditor, reviewsheet.RoleOther:
	default:
		v.Role = reviewsheet.RoleUnknown
	}
	switch v.Verdict {
	case reviewsheet.VerdictPass, reviewsheet.VerdictFail:
	default:
		v.Verdict = reviewsheet.VerdictUnknown
	}
	if !reviewsheet.ValidModel(v.Model) {
		v.Model, v.ModelStatus = reviewsheet.ModelUnknown, reviewsheet.StatusUnknown
	} else {
		v.Model, v.ModelStatus = clean(v.Model), normStatus(v.ModelStatus)
	}
	if !reviewsheet.ValidModel(v.NamedModel) || v.NamedModel == v.Model {
		v.NamedModel = ""
	} else {
		v.NamedModel = clean(v.NamedModel)
	}
	if !tokenRe.MatchString(v.Tier) {
		v.Tier = ""
	}
	if !tokenRe.MatchString(v.ID) {
		v.ID = ""
	}
	if len(v.Digest) != 64 || strings.Trim(v.Digest, "0123456789abcdef") != "" {
		v.Digest = ""
	}
	return v
}

func cleanFinding(f reviewsheet.Finding) reviewsheet.Finding {
	if !tokenRe.MatchString(f.Reviewer) {
		f.Reviewer = ""
	}
	if f.Location != "" && !locationRe.MatchString(f.Location) {
		f.Location = reviewsheet.LocationUnknown
	}
	switch f.Severity {
	case "", reviewsheet.SeverityCritical, reviewsheet.SeverityMajor, reviewsheet.SeverityMinor, reviewsheet.SeverityNitpick,
		reviewsheet.SeverityBlocking, reviewsheet.SeverityNote:
	default:
		f.Severity = reviewsheet.SeverityUnknown
	}
	switch f.Disposition {
	case "", reviewsheet.DispFixed, reviewsheet.DispFiled, reviewsheet.DispLeft, reviewsheet.DispStruck, reviewsheet.DispUnknown:
	default:
		f.Disposition = reviewsheet.DispUnknown
	}
	f.DispositionStatus = normStatus(f.DispositionStatus)
	if f.Disposition == "" {
		f.DispositionStatus = ""
	}
	return f
}

// mergeReviewer adds a reviewer's entry, or updates the one that holds the
// same return, on the writer's own rule (reviewsheet's fold): an update never
// takes a known value from a writer that knew one for an unknown, and a
// different writer never replaces a known model or role.
func (r *Round) mergeReviewer(v reviewsheet.Reviewer, w reviewsheet.Route) {
	i := -1
	if v.Digest != "" {
		i = slices.IndexFunc(r.Reviewers, func(o reviewsheet.Reviewer) bool { return o.Digest == v.Digest })
	}
	if i < 0 && v.Digest == "" {
		i = slices.IndexFunc(r.Reviewers, func(o reviewsheet.Reviewer) bool { return o.ID == v.ID })
	}
	if i < 0 {
		r.Reviewers = append(r.Reviewers, v)
		r.writers = append(r.writers, w)
		return
	}
	old, ow := r.Reviewers[i], r.writers[i]
	same := ow == w
	if v.Model != reviewsheet.ModelUnknown && (same || old.Model == reviewsheet.ModelUnknown) {
		old.Model, old.ModelStatus = v.Model, v.ModelStatus
	}
	if v.Role != reviewsheet.RoleUnknown && (same || old.Role == reviewsheet.RoleUnknown) {
		old.Role = v.Role
	}
	if v.Verdict != reviewsheet.VerdictUnknown {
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

func (r *Round) mergeFinding(f reviewsheet.Finding) {
	i := slices.IndexFunc(r.Findings, func(o reviewsheet.Finding) bool { return o.Reviewer == f.Reviewer && o.Ordinal == f.Ordinal })
	if i < 0 {
		r.Findings = append(r.Findings, f)
		return
	}
	o := r.Findings[i]
	if f.Location != "" && (f.Location != reviewsheet.LocationUnknown || o.Location == "" || o.Location == reviewsheet.LocationUnknown) {
		o.Location = f.Location
	}
	if f.Severity != "" && (f.Severity != reviewsheet.SeverityUnknown || o.Severity == "" || o.Severity == reviewsheet.SeverityUnknown) {
		o.Severity = f.Severity
	}
	o.Security = o.Security || f.Security
	if f.Disposition != "" {
		o.Disposition, o.DispositionStatus = f.Disposition, f.DispositionStatus
	}
	r.Findings[i] = o
}

func (r *Round) applyEntries(es []dispEntry) {
	for _, e := range es {
		disp := e.Disposition
		switch disp {
		case reviewsheet.DispFixed, reviewsheet.DispFiled, reviewsheet.DispLeft, reviewsheet.DispStruck, reviewsheet.DispUnknown:
		default:
			disp = reviewsheet.DispUnknown
		}
		for i, f := range r.Findings {
			if e.Reviewer != "" && f.Reviewer != e.Reviewer || e.Ordinal != 0 && f.Ordinal != e.Ordinal ||
				e.Location != "" && f.Location != e.Location {
				continue
			}
			r.Findings[i].Disposition, r.Findings[i].DispositionStatus = disp, normStatus(e.Status)
		}
	}
}

// SeverityCounts counts the sheet's findings by the severity their reviewers
// gave them, leaving out those the judge struck, and says how many carry the
// security mark.
func (s *Sheet) SeverityCounts() (map[reviewsheet.Severity]int, int) {
	by := map[reviewsheet.Severity]int{}
	security := 0
	for _, rd := range s.Rounds {
		for _, f := range rd.Findings {
			if f.Disposition == reviewsheet.DispStruck {
				continue
			}
			by[f.Severity]++
			if f.Security {
				security++
			}
		}
	}
	return by, security
}
