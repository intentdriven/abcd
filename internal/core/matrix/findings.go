package matrix

// findings.go is what a run found, builder by builder, as a person reads it at
// the end of an experiment (spc-2612160118357936 step 15). The counts of tries
// and the ranking are the report's (report.go), added up over the run's code
// tasks, so the two never say two things; what is read beside them is each
// try's time, its reviews and the machine's load. It draws nothing. A reason is
// a runner's or a model's words as the records hold them: whoever shows one
// masks it, as the report's reader does.

import (
	"slices"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// Findings is what a run found.
type Findings struct {
	Run string `json:"run"`
	// Builders is one row for each builder, in the order the run declares them.
	Builders []BuilderFindings `json:"builders"`
	// Reviewed says the run has a reviewer, and Read is how many tries it read:
	// none of them, in a run with one, is a run in which nothing was reviewed.
	Reviewed bool `json:"reviewed"`
	Read     int  `json:"read"`
	// Reviewer is the reviewer's model, "" in a run without one, and
	// SelfReviewed says it is also a builder's model, read as SameModel reads
	// two names, so one model reached by two routes is the same: its readings
	// of that builder's tries are a model's reading of its own, which is weaker
	// evidence than another's.
	Reviewer     string `json:"reviewer,omitempty"`
	SelfReviewed bool   `json:"self_reviewed,omitempty"`
	// Ranked says the report ranks at least one pair of builders; where it does
	// not, there are too few tries to rank them.
	Ranked bool `json:"ranked"`
	// AllRan says every try ran.
	AllRan bool `json:"all_ran"`
	// CapReached says the spending cap ended a try or a reading, or kept one
	// from starting.
	CapReached bool `json:"cap_reached"`
	// HeldCalls is how many tries and readings ended without saying what they
	// cost and are counted at what they held of the cap, and HeldUSD what that
	// comes to.
	HeldCalls int     `json:"held_calls"`
	HeldUSD   float64 `json:"held_usd"`
	// CheckOutput is the run's state folder, written from the home folder,
	// whose check-output folder holds what the declared check printed on each
	// try; "" where no try that failed it has any kept.
	CheckOutput string `json:"check_output,omitempty"`
	// LoadLost is why some of the readings of the machine are not in the peaks,
	// "" where all are.
	LoadLost string `json:"load_lost,omitempty"`
}

// BuilderFindings is one builder's row.
type BuilderFindings struct {
	Cell   string `json:"cell"`
	Runner string `json:"runner"`
	Model  string `json:"model"`
	// Local says the builder ran on this machine, so Peaks is its own load and
	// not only what the machine carried beside it.
	Local bool `json:"local"`
	// Passed is of Tried, the tries that count: none that did not run and none
	// set aside.
	Passed int `json:"passed"`
	Tried  int `json:"tried"`
	// MedianMinutes is the median of the time the tries in Tried took their
	// models, as the report reckons it, nil with none.
	MedianMinutes *float64 `json:"median_minutes"`
	// Read is how many of the tries in Tried a reviewer read, and NoDefect those
	// of them no reviewer found a defect in.
	Read     int `json:"read"`
	NoDefect int `json:"no_defect"`
	// Unread is the tries in Tried that changed something and no reviewer read,
	// and NothingToRead those that left no change to read; both empty where the
	// run has no reviewer.
	Unread        []TryNote `json:"unread"`
	NothingToRead []TryNote `json:"nothing_to_read"`
	// Failed is the tries in Tried that did not pass, each with its reason.
	Failed []TryNote `json:"failed"`
	// NotRun is the tries that did not run, SetAside those a rule of the run
	// keeps out of the count, Edited those in Tried that edited an existing
	// test or a file the check rests on, and Refused those in Tried, failed,
	// whose session ended on a path of their model's choosing the harness
	// refused, each with that path in Files.
	NotRun   []TryNote `json:"not_run"`
	SetAside []TryNote `json:"set_aside"`
	Edited   []TryNote `json:"edited"`
	Refused  []TryNote `json:"refused"`
	// Peaks is the machine's load while this builder's own tries ran, nil where
	// the run holds no reading of it.
	Peaks machineload.Peaks `json:"peaks"`
}

// TryNote is one try and why it is noted: a reason, or the files it edited.
type TryNote struct {
	Key    TrialKey `json:"key"`
	Reason string   `json:"reason,omitempty"`
	Files  []string `json:"files,omitempty"`
	// EditedTest says one of Files is a test, and not only what the check rests
	// on.
	EditedTest bool `json:"edited_test,omitempty"`
	// Capped says the reason is the run's own spending cap.
	Capped bool `json:"capped,omitempty"`
}

// because is the note that key is noted for reason.
func because(key TrialKey, reason string) TryNote {
	return TryNote{Key: key, Reason: reason, Capped: byTheCap(reason)}
}

// ReadFindings is what run, in the lab labID of the repository at repoRoot,
// found. last is the answer of the launch that has just ended, which alone says
// why a try or a reading the launch left for later was left; the zero value for
// a run read back.
func ReadFindings(repoRoot, labID, run string, last LaunchResult) (Findings, error) {
	rep, err := BuildReport(repoRoot, labID, run)
	if err != nil {
		return Findings{}, err
	}
	proc, err := lab.OpenProcedure(repoRoot, labID)
	if err != nil {
		return Findings{}, err
	}
	defer proc.Close()
	rec, d, err := readRun(proc, run)
	if err != nil {
		return Findings{}, err
	}
	trials, err := readTrials(proc, run, run+"/trials")
	if err != nil {
		return Findings{}, err
	}
	kept, err := readSpending(proc, run)
	if err != nil {
		return Findings{}, err
	}
	peaks, perr := peaksOf(proc, run)
	if peaks == nil {
		peaks = &LoadPeaks{}
	}
	f := Findings{Run: run, AllRan: true, CapReached: last.CapReached || capSpent(rec, kept), Builders: []BuilderFindings{},
		Reviewed: slices.ContainsFunc(rec.Cells, func(p CellPin) bool { return p.Role == RoleReviewer })}
	if i := slices.IndexFunc(rec.Cells, func(p CellPin) bool { return p.Role == RoleReviewer }); i >= 0 {
		f.Reviewer = rec.Cells[i].Model
	}
	f.HeldCalls, f.HeldUSD = countedAtHeld(kept)
	// A reading the launch could not keep is on no record, so only it says so.
	if f.LoadLost = last.LoadLost; f.LoadLost == "" && perr != nil {
		f.LoadLost = clipTo(termsafe.SanitizeLine(perr.Error()), maxReasonBytes)
	}
	reviews := map[string]taskReviews{}
	for _, c := range rep.Code {
		if reviews[c.Task], err = readReviews(proc, rec, c.Task); err != nil {
			return Findings{}, err
		}
		f.Ranked = f.Ranked || slices.ContainsFunc(c.Comparisons, func(c Comparison) bool { return c.Ranked })
	}
	for _, b := range d.Builders {
		pin, _ := pinFor(rec, b.ID)
		row := BuilderFindings{Cell: b.ID, Runner: pin.Runner, Model: pin.Model, Local: pin.Source == SourceLocal, Unread: []TryNote{}, NothingToRead: []TryNote{},
			Failed: []TryNote{}, NotRun: []TryNote{}, SetAside: []TryNote{}, Edited: []TryNote{}, Refused: []TryNote{}}
		if p := peaks.Builders[b.ID]; len(p) > 0 {
			row.Peaks = p
		}
		for _, c := range rep.Code {
			for _, cell := range c.Cells {
				if cell.Cell == b.ID {
					row.Passed += cell.PassAt1.Passed
					row.Tried += cell.PassAt1.Attempts
				}
			}
		}
		var took []int64
		for _, t := range trials {
			if t.Key.Cell != b.ID || t.Kind != KindCode {
				continue
			}
			switch {
			case !t.Attempted():
				row.NotRun = append(row.NotRun, because(t.Key, t.Reason))
				continue
			case !t.Passed() && !t.Failed():
				row.SetAside = append(row.SetAside, because(t.Key, t.Reason))
				continue
			}
			took = append(took, t.ModelTimeMS)
			if t.Failed() {
				row.Failed = append(row.Failed, because(t.Key, t.Reason))
				if f.CheckOutput == "" && t.CheckUsed() == ScoredByDeclaredCheck {
					kept, err := stateExists(proc, checkOutputRel(ScoredByDeclaredCheck, run, t.Key))
					if err != nil {
						return Findings{}, err
					}
					if kept {
						f.CheckOutput = lab.StoreDisplay + "/" + rec.RootSHA + "/" + labID + "/state/matrix/" + run
					}
				}
			}
			if files := editedFiles(t); len(files) > 0 {
				row.Edited = append(row.Edited, TryNote{Key: t.Key, Files: files, EditedTest: slices.ContainsFunc(files, isTestPath)})
			}
			if t.RefusedPath != "" {
				row.Refused = append(row.Refused, TryNote{Key: t.Key, Files: []string{t.RefusedPath}})
			}
			if f.Reviewed {
				row.review(reviews[t.Key.Task], t, last)
			}
		}
		for _, u := range rep.Unreturned {
			if u.Cell != b.ID || reviews[u.Task].task == "" {
				continue
			}
			for _, r := range u.Repeats {
				key := TrialKey{Task: u.Task, Cell: u.Cell, Repeat: r}
				row.NotRun = append(row.NotRun, because(key, unmadeReason(u, key, last)))
			}
		}
		row.MedianMinutes = medianMinutes(took)
		f.Read += row.Read
		f.AllRan = f.AllRan && len(row.NotRun) == 0
		f.Builders = append(f.Builders, row)
	}
	f.SelfReviewed = readItsOwn(f.Builders, f.Reviewer)
	return f, nil
}

// readItsOwn says the reviewer, a model, read the tries of a builder of the
// same model (SameModel).
func readItsOwn(builders []BuilderFindings, reviewer string) bool {
	return reviewer != "" && slices.ContainsFunc(builders, func(b BuilderFindings) bool {
		return b.Read > 0 && SameModel(b.Model, reviewer)
	})
}

// review counts t, a try that counts, by how its review came out.
func (row *BuilderFindings) review(rv taskReviews, t TrialRecord, last LaunchResult) {
	if clean, read := rv.read(t.Key); read {
		row.Read++
		if clean {
			row.NoDefect++
		}
		return
	}
	switch {
	case t.changedNothing():
		row.NothingToRead = append(row.NothingToRead, because(t.Key, "it changed nothing"))
	case t.Score == nil:
		row.NothingToRead = append(row.NothingToRead, because(t.Key, t.Reason))
	default:
		row.Unread = append(row.Unread, because(t.Key, rv.unreadReason(t.Key, last)))
	}
}

// unmadeReason is why the copy key, which holds no trial, did not run.
func unmadeReason(u UnreturnedCopies, key TrialKey, last LaunchResult) string {
	for _, c := range last.Copies {
		if c.Key == key && c.Reason != "" {
			return c.Reason
		}
	}
	if u.Reason != "" {
		return u.Reason
	}
	switch u.State {
	case UnreturnedLaunching, UnreturnedInterrupted, UnreturnedAwaitingScore:
		return "it was stopped before its result was in"
	}
	return "it was never started"
}

// editedFiles is the files of the frozen commit, tests or what the declared
// check rests on, that t is flagged for editing.
func editedFiles(t TrialRecord) []string {
	if t.Compliance == nil {
		return nil
	}
	for _, c := range t.Compliance.Checks {
		if c.State == StateFlagged {
			return slices.Clone(c.Files)
		}
	}
	return nil
}

// medianMinutes is the median of ms, in minutes, nil for none: the mean of the
// middle two of an even number.
func medianMinutes(ms []int64) *float64 {
	if len(ms) == 0 {
		return nil
	}
	slices.Sort(ms)
	mid := len(ms) / 2
	m := float64(ms[mid])
	if len(ms)%2 == 0 {
		m = (m + float64(ms[mid-1])) / 2
	}
	m /= 60_000
	return &m
}

// capSpent reports whether what the run's records count as spent, or held where
// a launch was killed before it could say, reaches its spending cap.
func capSpent(rec RunRecord, kept []spending) bool {
	if rec.SpendCap == nil {
		return false
	}
	sum := 0.0
	for _, s := range kept {
		if s.Spent != nil {
			sum += *s.Spent
		} else {
			sum += s.Held
		}
	}
	return len(kept) > 0 && sum >= rec.SpendCap.Amount
}

// read reports whether a reviewer read key, and whether none found a defect.
func (rv taskReviews) read(key TrialKey) (clean, read bool) {
	label := rv.labelOf(key)
	clean = true
	for _, v := range rv.verdicts {
		if label != "" && v.Label == label {
			read, clean = true, clean && !v.Defective
		}
	}
	return clean && read, read
}

// unreadReason is why no reviewer read key, a copy its check judged.
func (rv taskReviews) unreadReason(key TrialKey, last LaunchResult) string {
	for _, a := range rv.apart {
		if a.Key == key {
			return a.Reason
		}
	}
	label := rv.labelOf(key)
	for _, c := range rv.failed {
		if label != "" && c.Label == label {
			return c.Reason
		}
	}
	for _, j := range last.Judges {
		if label != "" && j.Role == RoleReviewer && j.Task == rv.task && j.Label == label {
			return j.Reason
		}
	}
	for _, u := range last.Undrawn {
		if u.Task == rv.task {
			return u.Reason
		}
	}
	switch {
	case !rv.drawn:
		return "the review of its task was not drawn"
	case label == "":
		return "it came in after the review of its task was drawn"
	}
	return "its reviewer had not answered when the run ended"
}
