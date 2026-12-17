package experiment

// earlier.go is the runs an experiment may repeat (spc-2612160118357936 step
// 20): every run the repository's labs hold, those made by the lab's own verbs
// among them, newest first, and what a repeat starts from. It only reads: no
// record of a lab or a run is written, and a lab or a run that cannot be read
// is left out and counted, never an error that ends the listing. Every text it
// holds came from a record and is for the front door to mask.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// The listing is bounded: the newest labs are read, and from them the newest
// runs, so a repository with a long history of labs costs what a short one does.
var (
	maxLabsRead = 60
	maxRunsRead = 40
)

// HiddenTests are a task's hidden tests as the earlier run kept them: the
// folder and the command that runs them.
type HiddenTests struct {
	Folder  string
	Command []string
}

// EarlierModel is a model an earlier run used in one role, and the thinking
// level it was set to, "" where none was.
type EarlierModel struct {
	Runner, Model, Level string
}

// EarlierRun is one run read back for a repeat.
type EarlierRun struct {
	Run, Lab string
	// Started is when the run was recorded, read from its id.
	Started time.Time
	// Commit is the commit its tries started from.
	Commit string
	// LimitMinutes is how long a try was let run, 0 for a run recorded before
	// experiments recorded one.
	LimitMinutes int
	Tries        int
	Work         []Item
	// Hidden is each item's hidden tests, where the run kept some.
	Hidden map[string]HiddenTests
	// Reviewer is nil for a run made without reviews.
	Reviewer *EarlierModel
	Builders []EarlierModel
	// Local and Metrics are how local models ran and what was recorded.
	Metrics []matrix.Metric
	// Reason is why it cannot be repeated, "" where it can.
	Reason string
}

// Earlier is the runs of the repository's labs, newest first, and a note for
// each kind of thing left out: a lab or a run that could not be read.
func (h Host) Earlier(ctx context.Context) ([]EarlierRun, []string, error) {
	if has, err := hasCommit(h.RepoRoot); err != nil || !has {
		return nil, nil, err
	}
	ls, err := lab.List(h.RepoRoot)
	if err != nil {
		return nil, nil, err
	}
	type found struct{ lab, run string }
	var runs []found
	unread, old := ls.Unparsed, 0
	labs := slices.SortedFunc(slices.Values(ls.Labs), func(a, b lab.Summary) int { return strings.Compare(b.ID, a.ID) })
	for i, l := range labs {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		switch {
		case l.Missing:
			continue // its home is gone, and its runs with it
		case i >= maxLabsRead:
			old++
			continue
		case len(l.Halted) > 0:
			unread++
			continue
		}
		ids, err := lab.RecordFolders(h.RepoRoot, l.ID, runRecord)
		if err != nil {
			unread++
			continue
		}
		for _, id := range ids {
			if runID.MatchString(id) {
				runs = append(runs, found{l.ID, id})
			}
		}
	}
	slices.SortFunc(runs, func(a, b found) int { return strings.Compare(b.run, a.run) })
	if len(runs) > maxRunsRead {
		old, runs = old+len(runs)-maxRunsRead, runs[:maxRunsRead]
	}
	var out []EarlierRun
	exists := map[string]bool{}
	for _, f := range runs {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		e, err := h.readEarlier(f.lab, f.run)
		if err != nil {
			unread++
			continue
		}
		have, seen := exists[e.Commit]
		if !seen {
			_, cerr := gitutil.ResolveCommit(h.RepoRoot, e.Commit)
			have = cerr == nil
			exists[e.Commit] = have
		}
		if !have && e.Reason == "" {
			e.Reason = "its commit is not in this checkout any more"
		}
		out = append(out, e)
	}
	var notes []string
	if unread > 0 {
		notes = append(notes, fmt.Sprintf("%s could not be read and left out of the earlier experiments", count(unread, "lab or run")))
	}
	if old > 0 {
		notes = append(notes, fmt.Sprintf("only the newest %d runs of the newest %d labs are listed; %s older not shown", maxRunsRead, maxLabsRead, count(old, "lab or run")))
	}
	return out, notes, nil
}

// readEarlier is run, as lab labID holds it.
func (h Host) readEarlier(labID, run string) (EarlierRun, error) {
	proc, err := lab.OpenProcedure(h.RepoRoot, labID)
	if err != nil {
		return EarlierRun{}, err
	}
	defer proc.Close()
	read := func(name string, into any) error {
		raw, err := proc.ReadState(run + "/" + name)
		if err == nil {
			err = json.Unmarshal(raw, into)
		}
		return err
	}
	var rec matrix.RunRecord
	var d matrix.Declaration
	if err := read("run.json", &rec); err != nil {
		return EarlierRun{}, err
	}
	if err := read("declaration.json", &d); err != nil {
		return EarlierRun{}, err
	}
	e := EarlierRun{Run: run, Lab: labID, Commit: rec.FrozenCommit, Tries: d.Repeats.Pilot, Hidden: map[string]HiddenTests{}}
	e.Started, _ = time.Parse("060102150405", run[3:15])
	if x := d.Experiment; x != nil {
		e.LimitMinutes, e.Metrics = x.LimitMinutes, slices.Clone(x.Metrics)
	}
	for _, t := range d.Tasks {
		id := t.Intent
		if id == "" {
			id = t.ID
		}
		var kind Kind
		switch {
		case t.Kind != matrix.KindCode:
		case intentID.MatchString(id):
			kind = KindIntent
		case issueID.MatchString(id):
			kind = KindIssue
		}
		if kind == "" {
			e.Reason = "its work is not issues or intents"
			continue
		}
		e.Work = append(e.Work, Item{Kind: kind, ID: id})
		if t.HiddenTests != "" {
			e.Hidden[id] = HiddenTests{Folder: t.HiddenTests, Command: slices.Clone(t.TestCommand)}
			if _, err := os.Stat(t.HiddenTests); err != nil && e.Reason == "" {
				e.Reason = "its hidden tests are not there any more"
			}
		}
	}
	for _, c := range rec.Cells {
		m := EarlierModel{Runner: c.Runner, Model: c.Model}
		if d.Experiment != nil {
			m.Level = d.Experiment.Levels[c.Cell]
		}
		switch c.Role {
		case matrix.RoleBuilder:
			e.Builders = append(e.Builders, m)
		case matrix.RoleReviewer:
			e.Reviewer = &m
		}
	}
	switch {
	case e.Reason != "":
	case len(e.Work) == 0:
		e.Reason = "it had no work"
	case len(e.Builders) < 2:
		e.Reason = "it compared fewer than two builders"
	case e.Tries < 1:
		e.Reason = "it recorded no number of tries"
	}
	if e.Reason == "" && len(e.Hidden) < len(e.Work) {
		// Without hidden tests for every item the check at its commit decides.
		if check, err := matrix.ExperimentCheck(h.RepoRoot, e.Commit); err != nil || check == nil {
			e.Reason = "no " + matrix.ExperimentCheckKey + " is committed at its commit to score a try by"
		}
	}
	return e, nil
}

// Reviewer says where the reviewer of a repeat stands.
type Reviewer int

const (
	// ReviewerKept: the earlier run's reviewer is on offer, and is kept.
	ReviewerKept Reviewer = iota
	// ReviewerGone: the earlier run had one that is not on offer now.
	ReviewerGone
	// ReviewerNone: the earlier run was made without reviews.
	ReviewerNone
)

// Repeat is the starting answers of a repeat of an earlier run, against the
// models on offer now.
type Repeat struct {
	Answers  Answers
	Reviewer Reviewer
	// GoneReviewer and GoneBuilders are the models of the earlier run that are
	// not on offer for their role now, as the run named them.
	GoneReviewer string
	GoneBuilders []string
}

// Repeat is what repeating e starts from: its work, commit, hidden tests,
// reviewer, builders, levels, tries and limit, as the models on offer now take
// them. Each model is priced as the person prices it now, so the declaration of
// a repeat is the earlier one's where nothing else changed. A model of e that is
// not on offer for its role is left out and named.
func (e EarlierRun) Repeat(models []matrix.ModelOffer) Repeat {
	a := Answers{Pick: PickRepeat, Earlier: e.Run, Commit: e.Commit, Work: slices.Clone(e.Work), Tries: e.Tries,
		LimitMinutes: e.LimitMinutes, Metrics: slices.Clone(e.Metrics)}
	switch kinds := e.kinds(); {
	case kinds[KindIssue] && kinds[KindIntent]:
		a.Build = BuildBoth
	case kinds[KindIssue]:
		a.Build = BuildIssues
	default:
		a.Build = BuildIntents
	}
	if len(e.Hidden) > 0 {
		a.Hidden = map[string]HiddenTests{}
		for id, t := range e.Hidden {
			a.Hidden[id] = HiddenTests{Folder: t.Folder, Command: slices.Clone(t.Command)}
		}
	}
	take := func(m EarlierModel, role matrix.Role) (ModelAnswer, bool) {
		i := slices.IndexFunc(models, func(o matrix.ModelOffer) bool { return o.Model == m.Model })
		if i < 0 {
			return ModelAnswer{}, false
		}
		got, err := ChosenModel(models[i], role)
		got.Level = m.Level
		return got, err == nil
	}
	r := Repeat{Answers: a, Reviewer: ReviewerNone}
	if m := e.Reviewer; m != nil {
		if got, ok := take(*m, matrix.RoleReviewer); ok {
			r.Answers.Reviewer, r.Reviewer = got, ReviewerKept
		} else {
			r.Reviewer, r.GoneReviewer = ReviewerGone, m.Model
		}
	}
	for _, m := range e.Builders {
		if got, ok := take(m, matrix.RoleBuilder); ok {
			r.Answers.Builders = append(r.Answers.Builders, got)
		} else {
			r.GoneBuilders = append(r.GoneBuilders, m.Model)
		}
	}
	if local := localCount(r.Answers.Builders, models); local > 1 {
		r.Answers.Local = LocalOneAtATime
	}
	// With no reviewer before and none that can run now there are no reviews.
	r.Answers.NoReviews = r.Reviewer == ReviewerNone && !slices.ContainsFunc(models, func(o matrix.ModelOffer) bool { return o.Reviewer.Runner != "" })
	return r
}

// kinds is which kinds of work e had.
func (e EarlierRun) kinds() map[Kind]bool {
	out := map[Kind]bool{}
	for _, w := range e.Work {
		out[w.Kind] = true
	}
	return out
}

// localCount is how many of the builders run on this machine.
func localCount(builders []ModelAnswer, models []matrix.ModelOffer) int {
	n := 0
	for _, b := range builders {
		if slices.ContainsFunc(models, func(o matrix.ModelOffer) bool { return o.Model == b.Model && o.Local }) {
			n++
		}
	}
	return n
}
