package loop

// record.go is the run record and the run's transcripts (spec piece 10;
// criterion 10). The state file accumulates the record as stages complete; at
// the end it is read back as one document naming every lane, the receipts the
// loop verified with the model each runner reported, every verdict the loop
// recorded, the landing, and the transcripts captured into the history store.
// The transcripts are captured by path, one history capture per path, once the
// run is complete: the host names the paths, since only the host knows where
// its sessions' transcripts are.

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// StageTranscript is the run record's stage for a captured transcript, and
// StageRecord the refusal stage of the record's own verb.
const (
	StageTranscript = "transcript"
	StageRecord     = "record"
)

// RunRecord is a run's record as it is read at the end.
type RunRecord struct {
	RunID  string `json:"run_id"`
	Key    string `json:"key"`
	Intent string `json:"intent"`
	Spec   string `json:"spec"`
	Driver Driver `json:"driver"`
	// Profile names the profile a drive ran the run on, by name; absent for a run no
	// drive named one for.
	Profile   string    `json:"profile,omitempty"`
	Complete  bool      `json:"complete"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	// Pace is the pace the run ran on, nil for a run started before the loop
	// paced a run.
	Pace *Pace `json:"pace"`
	// Review is the review set the run ran on, nil for a run started before
	// review sets.
	Review      *ReviewSet    `json:"review"`
	Lanes       []RecordLane  `json:"lanes"`
	Pending     []PendingStep `json:"pending"`
	Transcripts []Transcript  `json:"transcripts"`
	// Fallbacks are the run's fallback receipts, and FallbackCounts their
	// count per runner asked for and per role (itd-2609201916056194
	// criterion 4).
	Fallbacks      []runner.FallbackReceipt `json:"fallbacks"`
	FallbackCounts runner.Counts            `json:"fallback_counts"`
	// Outages are the lost connections the shared run's log records over the
	// run's lifetime, each with its minutes, its outcome and what was retried,
	// so a short outage nobody was told of still appears.
	Outages []implement.OutageSpan `json:"outages"`
	// Pick is the pick `abcd build next` started the run from, with its score
	// table and whether its falsifier was met; nil for a run `abcd build
	// <itd-N>` started.
	Pick   *RecordPick `json:"pick"`
	Record []Entry     `json:"record"`
}

// RecordPick is a run's pick as its record reads it (itd-2609211116005482
// criterion 6, spc-2609212015048113 scope 8): the candidates in the pick
// order with their scores, the rule, the runner-up and the falsifier, as the
// pick made them; the planned intents the checks excluded; and whether the
// lane's state has met the falsifier. The intent's grounds entry is never
// edited: a falsified pick is named here and in the run record's lines.
type RecordPick struct {
	Lane  string `json:"lane"`
	Entry string `json:"entry"`
	intent.Pick
	Excluded []Excluded `json:"excluded"`
	// Falsified is true once a lane of the run was handed back as
	// unachievable after the run's fix rounds, and FalsifiedBy names it.
	Falsified   bool   `json:"falsified"`
	FalsifiedBy string `json:"falsified_by,omitempty"`
}

// recordPick reads the pick out of a run's state, and judges its falsifier
// against the lanes as they stand.
func recordPick(st State) *RecordPick {
	if st.Pick == nil {
		return nil
	}
	p := &RecordPick{Lane: st.Pick.Lane, Entry: st.Pick.Entry, Pick: st.Pick.Pick, Excluded: st.Pick.Excluded}
	if p.Excluded == nil {
		p.Excluded = []Excluded{}
	}
	if p.Candidates == nil {
		p.Candidates = []intent.PickCandidate{}
	}
	if lane, hb, ok := pickFalsifiedBy(st); ok {
		p.Falsified = true
		p.FalsifiedBy = fmt.Sprintf("%s was handed back as %s after %s", lane, hb.Verdict, fixRoundsPhrase(hb.FixRounds))
	}
	return p
}

// pickFalsifiedBy finds the lane whose outcome meets the pick's falsifier:
// one handed back by the fix-round bound (a hand-back with no kind; one a
// lane's own receipt made names a decision, not an unachievable lane). A
// trial lane handed back as the cell's failure (VerdictCellFailed) met no
// bound and says nothing of the pick, as handBackLane writes no pick line
// for one.
func pickFalsifiedBy(st State) (string, HandBack, bool) {
	for _, l := range st.Lanes {
		if l.HandBack != nil && l.HandBack.Kind == "" && l.HandBack.Verdict != VerdictCellFailed {
			return l.ID, *l.HandBack, true
		}
	}
	return "", HandBack{}, false
}

// RecordLane is one lane of the run record.
type RecordLane struct {
	ID        string `json:"id"`
	Key       string `json:"key"`
	SpecStep  int    `json:"spec_step"`
	StepTitle string `json:"step_title"`
	Stage     Stage  `json:"stage"`
	Branch    string `json:"branch,omitempty"`
	BaseSHA   string `json:"base_sha,omitempty"`
	HeadSHA   string `json:"head_sha,omitempty"`
	// Receipts are the implementers' receipts the loop verified, each with the
	// model its runner reported.
	Receipts []ReceiptRecord `json:"receipts"`
	// Verdicts are every verdict the loop recorded, round by round.
	Verdicts []RecordVerdict `json:"verdicts"`
	// Comparisons are how each reviewer role's reviewers compared, round by
	// round, where a review set asked them for classes (reviewers.go).
	Comparisons []RecordComparison `json:"comparisons,omitempty"`
	// Judges are each round's judge, where a role's reviewers disagreed on a
	// run whose judge was active (judge.go): what it ruled and struck, or why
	// it was not launched.
	Judges []RecordJudge `json:"judges,omitempty"`
	// Resolves are the captures the lane fixed.
	Resolves []string `json:"resolves"`
	// PR is the lane's pull request, and Landing what its landing did.
	PR       int       `json:"pr,omitempty"`
	Landing  *Landing  `json:"landing,omitempty"`
	HandBack *HandBack `json:"hand_back,omitempty"`
	// AutoPlan is the auto-plan lane's record: the draft, its digest, the
	// plan reviews' verdicts as the loop recorded them, and what the plan
	// made. Absent on every other lane.
	AutoPlan *AutoPlan `json:"auto_plan,omitempty"`
}

// RecordVerdict is one verdict the loop recorded from a validator's return.
type RecordVerdict struct {
	Round   int    `json:"round"`
	HeadSHA string `json:"head_sha"`
	Role    string `json:"role"`
	Verdict string `json:"verdict"`
	Pass    bool   `json:"pass"`
	// Return is the validator's return the verdict was parsed from.
	Return string `json:"return"`
	// Route is the runner route that ran the validator; absent when the host
	// ran it.
	Route *runner.RouteRecord `json:"route,omitempty"`
	// Reviewer, Class, Model and ModelStatus are a review set's reviewer
	// (reviewers.go): its index among its role's reviewers, the class it was
	// asked for, the model the class resolved to, and whether that model was
	// only asked for, its runner reported one (beside it on Route), or the
	// reviewer route answered, which is sent no model (unsent); absent for a
	// validator no review set asked for a class.
	Reviewer    int    `json:"reviewer,omitempty"`
	Class       string `json:"class,omitempty"`
	Model       string `json:"model,omitempty"`
	Effort      string `json:"effort,omitempty"`
	ModelStatus string `json:"model_status,omitempty"`
	// Located and Findings are the reviewer's located findings (findings.go):
	// how many its return cites, 0 included, and each with what the fix
	// report said of it and who else in the round cites it; absent for the
	// intent-auditor and for a verdict recorded before the loop read them.
	Located  *int      `json:"located,omitempty"`
	Findings []Finding `json:"findings,omitempty"`
	// WriterModels, ReviewerModel and ReviewerNamed are every model that
	// wrote into the lane up to the round, the model the reviewer was asked
	// for or its runner reported, and the model its return named where that
	// is another (reviewers.go); absent on the intent-auditor and on a
	// reviewer handed out before they were recorded.
	WriterModels  []string `json:"writer_models,omitempty"`
	ReviewerModel string   `json:"reviewer_model,omitempty"`
	ReviewerNamed string   `json:"reviewer_named,omitempty"`
	// ModelsUnrecorded marks a reviewer handed out before reviewers' models
	// were recorded, whose record says so in words.
	ModelsUnrecorded bool `json:"models_unrecorded,omitempty"`
}

// ModelsPhrase names the writers' and the reviewer's models as the text
// surfaces show them, each cleaned, bounded and in a code span where it is
// shown; for a reviewer handed out before they were recorded, that they were
// not; "" when the verdict records none.
func (v RecordVerdict) ModelsPhrase() string {
	return modelsPhrase(v.WriterModels, v.ReviewerModel, v.ReviewerNamed, v.ModelStatus, v.Class != "", v.ModelsUnrecorded)
}

// ReviewerPhrase names the verdict's reviewer as the text surfaces show it:
// its index and its class with the model and effort the class held; "" for a
// validator no review set asked for a class.
func (v RecordVerdict) ReviewerPhrase() string {
	return reviewerPhrase(v.Reviewer, v.Class, v.Model, v.Effort)
}

// RecordComparison is how one role's reviewers compared in one round
// (reviewers.go).
type RecordComparison struct {
	Round int `json:"round"`
	Comparison
}

// RecordJudge is one round's judge (judge.go).
type RecordJudge struct {
	Round int `json:"round"`
	RoundJudge
}

// ClassPhrase names the judge's class as the text surfaces show it, with the
// model it held and the effort it ran at.
func (j RoundJudge) ClassPhrase() string { return classPhrase(j.Class, j.Model, j.Effort) }

// recordOf renders a run's state as its record.
func recordOf(st State) RunRecord {
	rec := RunRecord{RunID: st.RunID, Key: st.Key, Intent: st.Intent, Spec: st.Spec, Driver: st.Driver, Profile: st.Profile,
		Complete: st.Complete(), CreatedAt: st.CreatedAt, UpdatedAt: st.UpdatedAt, Pace: st.Pace, Review: st.Review,
		Lanes: []RecordLane{}, Pending: st.Pending, Transcripts: st.Transcripts, Record: st.Record,
		Fallbacks: st.Fallbacks, FallbackCounts: runner.Tally(st.Fallbacks), Outages: []implement.OutageSpan{},
		Pick: recordPick(st)}
	if rec.Fallbacks == nil {
		rec.Fallbacks = []runner.FallbackReceipt{}
	}
	if rec.Pending == nil {
		rec.Pending = []PendingStep{}
	}
	if rec.Transcripts == nil {
		rec.Transcripts = []Transcript{}
	}
	if rec.Record == nil {
		rec.Record = []Entry{}
	}
	for _, l := range st.Lanes {
		rl := RecordLane{ID: l.ID, Key: l.Key, SpecStep: l.SpecStep, StepTitle: l.StepTitle, Stage: l.Stage,
			Branch: l.Branch, BaseSHA: l.BaseSHA, HeadSHA: l.HeadSHA, Receipts: l.Receipts, Verdicts: []RecordVerdict{},
			Resolves: []string{}, PR: l.PR, Landing: l.Landing, HandBack: l.HandBack, AutoPlan: l.AutoPlan}
		if rl.Receipts == nil {
			rl.Receipts = []ReceiptRecord{}
		}
		for _, r := range l.Validation {
			for _, v := range r.Validators {
				if v.Verdict == "" {
					continue
				}
				rl.Verdicts = append(rl.Verdicts, RecordVerdict{Round: r.Round, HeadSHA: r.HeadSHA, Role: v.Role,
					Verdict: v.Verdict, Pass: v.Pass, Return: v.Return, Route: v.Route,
					Reviewer: v.Reviewer, Class: v.Class, Model: v.Model, Effort: v.Effort, ModelStatus: v.ModelStatus,
					Located: v.Located, Findings: v.Findings, WriterModels: v.WriterModels, ReviewerModel: v.ReviewerModel, ReviewerNamed: v.ReviewerNamed,
					ModelsUnrecorded: v.ModelsUnrecorded})
			}
			for _, c := range r.Comparisons {
				rl.Comparisons = append(rl.Comparisons, RecordComparison{Round: r.Round, Comparison: c})
			}
			if r.Judge != nil {
				rl.Judges = append(rl.Judges, RecordJudge{Round: r.Round, RoundJudge: *r.Judge})
			}
		}
		if l.AutoPlan != nil {
			for _, r := range l.AutoPlan.Reviews {
				if r.Verdict != "" {
					rl.Verdicts = append(rl.Verdicts, RecordVerdict{Round: 1, Role: r.Role + " (" + r.Lens + " lens)",
						Verdict: r.Verdict, Pass: r.Pass, Return: r.Return})
				}
			}
		}
		for _, r := range l.Resolves {
			rl.Resolves = append(rl.Resolves, r.Issue)
		}
		rec.Lanes = append(rec.Lanes, rl)
	}
	return rec
}

// ReadRecord reads a run's record.
func ReadRecord(repoRoot, runID string) (RunRecord, error) {
	st, err := ReadState(repoRoot, runID)
	if err != nil {
		return RunRecord{}, err
	}
	rec := recordOf(st)
	if rec.Outages, err = runOutages(repoRoot, st); err != nil {
		return RunRecord{}, err
	}
	return rec, nil
}

// LatestRun names the run a record read addresses when none is named: the one
// run in progress when there is one, else the most recently started run in
// this checkout. Several runs in progress are refused, naming them; a
// handed-back issue run a newer run of the issue followed is not one
// (superseded).
func LatestRun(repoRoot string) (string, error) {
	runs, err := Runs(repoRoot)
	if err != nil {
		return "", err
	}
	if len(runs) == 0 {
		return "", refuse(StageRecord, "", "", "no run in this checkout", "start one with `abcd build <itd-N>`")
	}
	var live []string
	for i, st := range runs {
		if !st.Complete() && !superseded(runs, i) {
			live = append(live, st.RunID)
		}
	}
	switch len(live) {
	case 0:
		return runs[len(runs)-1].RunID, nil
	case 1:
		return live[0], nil
	}
	return "", refuse(StageRecord, "", "", fmt.Sprintf("%d runs are in progress: %v", len(live), live), "name one with --run")
}

// TranscriptCapturer captures one transcript by path into the history store,
// as `abcd history capture <path>` does, and reports what it stored.
type TranscriptCapturer func(path string) (Transcript, error)

// maxTranscriptPaths caps the transcripts one call captures.
const maxTranscriptPaths = 256

// CaptureTranscripts captures each path into the history store through
// capture, one capture per path, and records each in the run's state. It is
// refused on a run that is not complete: the record's transcripts are the
// run's, captured at its end. A capture that fails stops the call: the ones
// before it are recorded, and the refusal names the path that failed, so the
// call can be made again with the rest. A path captured before is captured
// again (the store's capture is idempotent) and recorded once. A session that is not
// the run's driver leaves a run whose file states another version as it stands,
// capturing nothing (mayWholeSave): `implement record` makes no claim.
func CaptureTranscripts(repoRoot, runID string, paths []string, capture TranscriptCapturer, o Options) (RunRecord, error) {
	switch {
	case len(paths) == 0:
		return RunRecord{}, refuse(StageRecord, "", "", "no transcript path was named", "name each transcript with --transcript <path>")
	case len(paths) > maxTranscriptPaths:
		return RunRecord{}, refuse(StageRecord, "", "", fmt.Sprintf("%d transcript paths is more than one call captures (%d)", len(paths), maxTranscriptPaths),
			"capture them in several calls")
	case capture == nil:
		return RunRecord{}, errors.New("no transcript capturer")
	}
	var rec RunRecord
	var final State
	var failed error
	err := saveRun(repoRoot, runID, o, func(_ *os.Root, st *State) (bool, error) {
		if !st.Complete() {
			return false, refuse(StageRecord, "", "", st.RunID+" is not complete, and its transcripts are captured at its end",
				"finish the run with `abcd implement step`, then capture its transcripts")
		}
		now := o.now()
		changed := false
		for _, p := range paths {
			t, err := capture(p)
			if err != nil {
				failed = refuse(StageRecord, "", "", fmt.Sprintf("the history capture of a transcript failed: %s", termsafe.Sanitize(err.Error())),
					"settle what the capture names, then capture that transcript and the ones after it again")
				break
			}
			t.At = now
			t = t.masked(&homeRedaction{})
			if i := slices.IndexFunc(st.Transcripts, func(o Transcript) bool { return o.Path == t.Path }); i >= 0 {
				st.Transcripts[i] = t
			} else {
				st.Transcripts = append(st.Transcripts, t)
			}
			how := "stored"
			if !t.Wrote {
				how = "already stored"
			}
			st.Record = append(st.Record, Entry{At: now, Stage: StageTranscript, Note: fmt.Sprintf("captured %s into the history store as session %s (%s)", t.Path, t.Session, how)})
			changed = true
		}
		if changed {
			st.UpdatedAt = now
		}
		rec = recordOf(st.masked())
		final = *st
		return changed, nil
	})
	if err != nil {
		return RunRecord{}, err
	}
	if rec.Outages, err = runOutages(repoRoot, final); err != nil {
		return RunRecord{}, err
	}
	return rec, failed
}
