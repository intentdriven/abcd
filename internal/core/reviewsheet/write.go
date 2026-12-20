package reviewsheet

// write.go is the writer: each call validates what it is handed, finds or
// opens the sheet, and adds one file. A value the sheet cannot hold reads
// unknown rather than refusing the round, so a round is lost only for a head,
// a branch or a verdict-less shape no sheet could name; a store that cannot be
// written is an error, which a caller says in one line and goes on past.

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

const (
	maxReviewers = 16
	maxFindings  = 500
	maxEntries   = 500
	maxBranch    = 255
)

var runRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/-]{0,127}$`)

// handLabelRe is a hand round's label.
var handLabelRe = regexp.MustCompile(`^h([0-9]+)$`)

func validTarget(t Target) (Target, error) {
	if t.Branch == "" || len(t.Branch) > maxBranch || strings.IndexFunc(t.Branch, unicode.IsControl) >= 0 {
		return t, errors.New("reviewsheet: the branch is empty, too long or not plain text")
	}
	switch t.Route {
	case RouteLoop:
		if !runRe.MatchString(t.Run) {
			return t, errors.New("reviewsheet: a loop lane names its run")
		}
	case RouteHand:
		t.Run = ""
	default:
		return t, fmt.Errorf("reviewsheet: the route %q is neither loop nor hand", t.Route)
	}
	return t, nil
}

func validCause(c Cause) bool {
	switch c {
	case "", CauseFirst, CauseFix, CauseSync, CauseFullCheckFix, CauseCIFix, CauseRecords, CauseDelta, CauseUnknown:
		return true
	}
	return false
}

func normRole(r Role) Role {
	switch r {
	case RoleRuthless, RoleSecurity, RoleAuditor, RoleOther:
		return r
	}
	return RoleUnknown
}

func normVerdict(v Verdict) Verdict {
	switch v {
	case VerdictPass, VerdictFail:
		return v
	}
	return VerdictUnknown
}

func normSeverity(v Severity) Severity {
	switch v {
	case SeverityCritical, SeverityMajor, SeverityMinor, SeverityNitpick, SeverityBlocking, SeverityNote:
		return v
	}
	return SeverityUnknown
}

func normStatus(s Status) Status {
	switch s {
	case StatusReported, StatusAsked, StatusNamed, StatusDeclared, StatusCommit:
		return s
	}
	return StatusUnknown
}

// normLocation keeps a location only when it names a file (and perhaps a
// line) or a criterion; anything else, being the return's own words, is
// unknown.
func normLocation(l string) string {
	if !locationRe.MatchString(l) {
		return LocationUnknown
	}
	if !strings.HasPrefix(l, "criterion:") {
		path, _, line := strings.Cut(l, ":")
		if !line && !strings.ContainsAny(path, "/.") {
			return LocationUnknown // a bare word is not a file
		}
	}
	return l
}

// normReviewer returns v as a sheet holds it. An unrecorded model, or one no
// model's name could be, reads unknown with an unknown status, never guessed.
func normReviewer(v Reviewer) Reviewer {
	v.Role, v.Verdict = normRole(v.Role), normVerdict(v.Verdict)
	if !digestRe.MatchString(v.Digest) {
		v.Digest = ""
	}
	if !modelRe.MatchString(v.Model) || v.Model == ModelUnknown {
		v.Model, v.ModelStatus = ModelUnknown, StatusUnknown
	} else {
		v.ModelStatus = normStatus(v.ModelStatus)
	}
	if !modelRe.MatchString(v.NamedModel) || v.NamedModel == v.Model {
		v.NamedModel = ""
	}
	if !tokenRe.MatchString(v.Tier) {
		v.Tier = ""
	}
	if !tokenRe.MatchString(v.ID) {
		v.ID = ""
		if v.Digest != "" {
			v.ID = v.Digest[:16]
		}
	}
	return v
}

// WriteRound records one round, or more returns of a round already recorded.
// It opens the branch's sheet when it has none open, and says so.
func (s *Store) WriteRound(in RoundInput) (Written, error) {
	t, err := validTarget(in.Target)
	if err != nil {
		return Written{}, err
	}
	in.Target = t
	if !commitRe.MatchString(in.Head) {
		return Written{}, errors.New("reviewsheet: the head is not a full commit id")
	}
	if !validCause(in.Cause) {
		return Written{}, fmt.Errorf("reviewsheet: the cause %q is not one a round has", in.Cause)
	}
	switch {
	case t.Route == RouteLoop && (in.Number < 1 || in.Cause == ""):
		return Written{}, errors.New("reviewsheet: a loop round carries the run state's number and its cause")
	case t.Route == RouteHand && in.Number != 0:
		return Written{}, errors.New("reviewsheet: a hand round has no number of its own")
	}
	if len(in.Reviewers) == 0 || len(in.Reviewers) > maxReviewers || len(in.Findings) > maxFindings {
		return Written{}, errors.New("reviewsheet: a round holds one to sixteen reviewers and at most 500 findings")
	}
	revs := make([]Reviewer, len(in.Reviewers))
	for i, v := range in.Reviewers {
		revs[i] = normReviewer(v)
		if revs[i].ID == "" {
			revs[i].ID = "r" + strconv.Itoa(i+1)
		}
		if j := slices.IndexFunc(revs[:i], func(o Reviewer) bool { return o.ID == revs[i].ID }); j >= 0 {
			return Written{}, fmt.Errorf("reviewsheet: two reviewers of one round are both named %q", revs[i].ID)
		}
	}
	finds, err := normFindings(in.Findings, revs)
	if err != nil {
		return Written{}, err
	}

	at := s.stamp()
	root, err := s.openStore(true)
	if err != nil {
		return Written{}, err
	}
	defer root.Close()
	stale := s.stale(root, at)
	id, st, opened, notice, err := s.pick(root, t, true, at, stale)
	if err != nil {
		return Written{}, err
	}
	fail := func(err error) (Written, error) {
		if opened {
			_ = root.RemoveAll(id)
		}
		return Written{}, err
	}

	rec := record{Schema: SchemaVersion, Kind: kindRound, Writer: t.Route, At: at, Head: in.Head, Cause: in.Cause}
	var round *roundState
	if t.Route == RouteLoop {
		rec.Round, rec.Number, rec.Full = strconv.Itoa(in.Number), in.Number, in.Full && fullCause(in.Cause)
		round = st.round(rec.Round, in.Head)
	} else {
		rec.Full = fullCause(in.Cause)
		round = resolveHand(st, in.Head, revs)
		if round != nil {
			rec.Round, rec.Number = round.Label, round.Number
		} else {
			n := 1
			for _, r := range st.Rounds {
				if m := handLabelRe.FindStringSubmatch(r.Label); m != nil {
					if k, _ := strconv.Atoi(m[1]); k >= n {
						n = k + 1
					}
				}
			}
			rec.Round, rec.Number = "h"+strconv.Itoa(n), n
		}
	}
	if !in.Started.IsZero() {
		d := in.Started.UTC()
		rec.Started = &d
	} else if round == nil {
		rec.Started = &at
	}

	// A return the round already holds is a re-recording: its entry joins the
	// held one, and findings it raises are the held entry's, which the loop
	// wrote from the run state; only a disposition a hand recording declares
	// goes on, as a set of dispositions.
	held := map[string]string{} // this write's reviewer id -> the held reviewer's id
	isHeld := make([]bool, len(revs))
	for i, v := range revs {
		if round != nil {
			if j := round.holds(v.Digest); j >= 0 {
				held[v.ID], isHeld[i] = round.Reviewers[j].ID, true
				revs[i].ID = round.Reviewers[j].ID
			}
		}
	}
	if round != nil {
		for i, v := range revs {
			if !isHeld[i] {
				// a new return takes no id a round reviewer already has, unless neither carries a digest
				if j := slices.IndexFunc(round.Reviewers, func(o Reviewer) bool { return o.ID == v.ID }); j >= 0 &&
					(v.Digest != "" || round.Reviewers[j].Digest != "") {
					return fail(fmt.Errorf("reviewsheet: the round already holds another return named %q", v.ID))
				}
			}
			if j := slices.IndexFunc(revs[:i], func(o Reviewer) bool { return o.ID == v.ID }); j >= 0 {
				return fail(fmt.Errorf("reviewsheet: two returns of one round both end up named %q", v.ID))
			}
		}
	}
	for _, f := range finds {
		if heldID, ok := held[f.Reviewer]; ok {
			if f.Disposition != "" && f.Location != LocationUnknown {
				rec.Entries = append(rec.Entries, dispEntry{Reviewer: heldID, Location: f.Location,
					Disposition: f.Disposition, Status: f.DispositionStatus})
			}
			continue
		}
		rec.Findings = append(rec.Findings, f)
	}
	rec.Reviewers = revs

	if err := putJSON(root, id+"/"+fileName(kindRound, at, t.Route), rec); err != nil {
		return fail(err)
	}
	s.prune(root, stale)
	w := Written{Sheet: id, Opened: opened, Round: rec.Round, Head: in.Head, Cause: cause(round, in.Cause), Notice: notice}
	for _, v := range revs {
		w.Returns = append(w.Returns, Returned{Reviewer: v.ID, Role: v.Role, Verdict: v.Verdict, Digest: v.Digest})
	}
	return w, nil
}

// cause is the cause a round carries after a write that declared declared.
func cause(r *roundState, declared Cause) Cause {
	switch {
	case declared != "":
		return declared
	case r != nil:
		return r.Cause
	}
	return CauseUnknown
}

// resolveHand finds the round a hand recording belongs to: the round already
// holding one of its returns at the head (a loop round's own return, recorded
// again from its receipt, included), else the hand round at the head, else none.
func resolveHand(st *sheetState, head string, revs []Reviewer) *roundState {
	for _, v := range revs {
		for _, r := range st.Rounds {
			if r.Head == head && r.holds(v.Digest) >= 0 {
				return r
			}
		}
	}
	for _, r := range st.Rounds {
		if r.Head == head && r.hand() {
			return r
		}
	}
	return nil
}

// normFindings numbers each reviewer's findings from one and reads each
// finding's values into the sheet's.
func normFindings(in []Finding, revs []Reviewer) ([]Finding, error) {
	out := make([]Finding, 0, len(in))
	count := map[string]int{}
	for _, f := range in {
		if !slices.ContainsFunc(revs, func(v Reviewer) bool { return v.ID == f.Reviewer }) {
			return nil, fmt.Errorf("reviewsheet: a finding names the reviewer %q, which the round does not hold", f.Reviewer)
		}
		count[f.Reviewer]++
		f.Ordinal = count[f.Reviewer]
		f.Location = normLocation(f.Location)
		f.Severity = normSeverity(f.Severity)
		if f.Location == LocationUnknown {
			// A finding at an unknown location takes no declared disposition:
			// nothing could key it, so a later recording could never reach it.
			f.Disposition, f.DispositionStatus = "", ""
		}
		switch f.Disposition {
		case "", DispFixed, DispFiled, DispLeft, DispStruck, DispUnknown:
		default:
			f.Disposition = DispUnknown
		}
		if f.Disposition == "" {
			f.DispositionStatus = ""
		} else if f.DispositionStatus != StatusDeclared {
			f.DispositionStatus = ""
		}
		out = append(out, f)
	}
	return out, nil
}

// SetDispositions records what became of a round's findings. The round must
// already be on an open sheet of the branch.
func (s *Store) SetDispositions(in DispositionInput) (Written, error) {
	t, err := validTarget(in.Target)
	if err != nil {
		return Written{}, err
	}
	if in.Round == "" || len(in.Entries) == 0 || len(in.Entries) > maxEntries {
		return Written{}, errors.New("reviewsheet: a disposition set names a round and one to 500 entries")
	}
	rec := record{Schema: SchemaVersion, Kind: kindDisp, Writer: t.Route, Round: in.Round}
	for _, e := range in.Entries {
		if e.Reviewer == "" && e.Location == "" {
			return Written{}, errors.New("reviewsheet: a disposition names a reviewer or a location")
		}
		switch e.Disposition {
		case DispFixed, DispFiled, DispLeft, DispStruck, DispUnknown:
		default:
			return Written{}, fmt.Errorf("reviewsheet: the disposition %q is not one a finding has", e.Disposition)
		}
		if e.Reviewer != "" && !tokenRe.MatchString(e.Reviewer) {
			return Written{}, errors.New("reviewsheet: a disposition names a reviewer by its id only")
		}
		if e.Location != "" && (e.Location == LocationUnknown || normLocation(e.Location) != e.Location) {
			return Written{}, errors.New("reviewsheet: a disposition is keyed on a file, a line or a criterion, never an unknown location")
		}
		var st Status
		if e.Status == StatusDeclared {
			st = StatusDeclared
		}
		rec.Entries = append(rec.Entries, dispEntry{Reviewer: e.Reviewer, Ordinal: max(e.Ordinal, 0),
			Location: e.Location, Disposition: e.Disposition, Status: st})
	}
	at := s.stamp()
	rec.At = at
	root, err := s.openStoreIfAny()
	if err != nil {
		return Written{}, err
	}
	defer root.Close()
	stale := s.stale(root, at)
	id, st, _, notice, err := s.pick(root, t, false, at, stale)
	if err != nil {
		return Written{}, err
	}
	if st.roundByLabel(in.Round) == nil {
		return Written{}, ErrNoRound
	}
	if err := putJSON(root, id+"/"+fileName(kindDisp, at, t.Route), rec); err != nil {
		return Written{}, err
	}
	s.prune(root, stale)
	return Written{Sheet: id, Round: in.Round, Notice: notice}, nil
}

// WriteEvent records an event of an open sheet.
func (s *Store) WriteEvent(in EventInput) (Written, error) {
	t, err := validTarget(in.Target)
	if err != nil {
		return Written{}, err
	}
	switch in.Name {
	case EventCapLanded, EventFullCheckFailed, EventTierMove, EventBuilder, EventLanded:
	default:
		return Written{}, fmt.Errorf("reviewsheet: %q is not an event a sheet records", in.Name)
	}
	if in.Head != "" && !commitRe.MatchString(in.Head) {
		return Written{}, errors.New("reviewsheet: the head is not a full commit id")
	}
	if in.Name == EventFullCheckFailed && in.Head == "" {
		return Written{}, errors.New("reviewsheet: a failed full check names the head it failed on")
	}
	at := s.stamp()
	rec := record{Schema: SchemaVersion, Kind: kindEvent, Writer: t.Route, At: at, Name: in.Name, Head: in.Head,
		ChangedFiles: max(in.ChangedFiles, 0)}
	if in.LogPath != "" && len(in.LogPath) <= 1024 && strings.IndexFunc(in.LogPath, unicode.IsControl) < 0 {
		rec.LogPath = in.LogPath
	}
	if in.Builder.Model != "" || in.Name == EventBuilder || in.Name == EventCapLanded {
		b := Builder{Model: ModelUnknown, Status: StatusUnknown}
		if modelRe.MatchString(in.Builder.Model) && in.Builder.Model != ModelUnknown {
			b = Builder{Model: in.Builder.Model, Status: normStatus(in.Builder.Status)}
		}
		rec.Builder = &b
	}
	root, err := s.openStoreIfAny()
	if err != nil {
		return Written{}, err
	}
	defer root.Close()
	stale := s.stale(root, at)
	id, _, _, notice, err := s.pick(root, t, false, at, stale)
	if err != nil {
		return Written{}, err
	}
	if err := putJSON(root, id+"/"+fileName(kindEvent, at, t.Route), rec); err != nil {
		return Written{}, err
	}
	s.prune(root, stale)
	return Written{Sheet: id, Head: in.Head, Notice: notice}, nil
}
