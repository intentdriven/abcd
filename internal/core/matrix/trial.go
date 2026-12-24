package matrix

// trial.go is one copy's record (decision 4, the trial interface of the SOTA
// note's path 2): from a frozen commit, a task and a cell to what came back.
// It carries the runners' role receipts, the routes' receipts and the fallback
// receipts as those packages write them (itd-166's asked and served sides,
// decision 14), never a parallel shape, beside the copy's own outcome.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// TrialSchema is the trial record's schema version.
const TrialSchema = 1

// A trial record is read at a trust boundary (an imported Harbor or Inspect
// document becomes one), so what it counts and says is bounded: a token count
// to maxTokens (about a trillion, past any copy's spend, and small enough that
// any sum a mapping takes cannot overflow), a time to maxMS milliseconds, a
// score to maxTests tests, abcd's account of a status to maxReasonBytes, and
// each list of receipts to maxReceipts.
const (
	maxTokens      = 1 << 40
	maxMS          = 1 << 40
	maxTests       = 1 << 20
	maxReasonBytes = 1 << 10
	maxReceipts    = 256
	// maxServedBytes is a served model or provider as its producer writes
	// it: at most oracle.MaxModelBytes, cut with "..." after it.
	maxServedBytes = oracle.MaxModelBytes + len("...")
)

// TrialKey is what a copy is a copy of: the task (for a code task, the task
// that builds its intent), the cell and the repeat, counted from one.
type TrialKey struct {
	Task   string `json:"task"`
	Cell   string `json:"cell"`
	Repeat int    `json:"repeat"`
}

// String is the key as one token.
func (k TrialKey) String() string { return k.Task + "/" + k.Cell + "/" + strconv.Itoa(k.Repeat) }

// rel is the trial record's path in its run's directory: the seam the step
// that writes a trial writes through. That writer passes the record through
// screen first, as writeRun does a run's: reason and score.detail are bounded
// plain text but carry what a runner said, so only the scanner can tell a
// credential in them.
func (k TrialKey) rel() string {
	return "trials/" + k.Task + "/" + k.Cell + "/" + strconv.Itoa(k.Repeat) + ".json"
}

func (k TrialKey) validate() error {
	if !validID(k.Task) || !validID(k.Cell) || k.Repeat < 1 || k.Repeat > MaxRepeats {
		return fmt.Errorf("%q is not a trial key (task and cell ids, a repeat from 1 to %d)", clip(k.String()), MaxRepeats)
	}
	return nil
}

// TrialStatus is how a copy came out.
type TrialStatus string

const (
	// StatusPassed: the copy passed its judging (a code copy, its hidden
	// tests).
	StatusPassed TrialStatus = "passed"
	// StatusFailed: the copy was attempted and did not pass, including a
	// runner that failed, refused or answered unparsably inside its cell, and
	// a copy that reached its limit. A run recorded before a failure said
	// whose it was holds launch faults here too, which nothing in its records
	// tells apart, so they are read as they were scored.
	StatusFailed TrialStatus = "failed"
	// StatusNotStarted: the copy did not run: something apart from its model
	// refused or ended its launch (runner.Failure.NotRun), however far the
	// model had got, or its provider was down, or throttling it, on every try
	// (decision 6). Never scored, checked or reviewed; its reason says why.
	StatusNotStarted TrialStatus = "not_started"
	// StatusExcluded: the copy broke a rule and is named. One that carries a
	// fallback receipt counts as its cell's failure, never the model's pass
	// (the acceptance criterion on fallback copies); one the compliance check
	// excluded broke a rule of the run rather than failing the task, so it is
	// counted apart, neither a pass nor a failure (rule-breaking runs are
	// rejected before ranking; dcn-2610230216139961).
	StatusExcluded TrialStatus = "excluded"
	// StatusUnexamined: the compliance check could not examine the copy;
	// reported apart, never ranked as compliant.
	StatusUnexamined TrialStatus = "unexamined"
)

func (s TrialStatus) valid() bool {
	switch s {
	case StatusPassed, StatusFailed, StatusNotStarted, StatusExcluded, StatusUnexamined:
		return true
	}
	return false
}

// Score is a copy's judged result: for a code copy, the hidden tests it passed
// of those run.
type Score struct {
	Passed int    `json:"passed"`
	Total  int    `json:"total"`
	Detail string `json:"detail,omitempty"`
}

// TrialRecord is one copy's record.
type TrialRecord struct {
	SchemaVersion int      `json:"schema_version"`
	Run           string   `json:"run"`
	Key           TrialKey `json:"key"`
	Kind          TaskKind `json:"kind"`
	// Intent is a code task's intent; empty for any other kind.
	Intent       string `json:"intent,omitempty"`
	FrozenCommit string `json:"frozen_commit"`
	// The cell as it ran: its source, the runner (or host) whose harness made
	// the copy and that harness's version, the model asked for and the one
	// that served, the provider that served it, and the settings sent.
	Source         Source          `json:"source"`
	Runner         string          `json:"runner"`
	HarnessVersion string          `json:"harness_version"`
	ModelAsked     string          `json:"model_asked"`
	ModelServed    string          `json:"model_served"`
	ServedProvider string          `json:"served_provider"`
	Settings       oracle.Settings `json:"settings"`
	Status         TrialStatus     `json:"status"`
	// Reason is abcd's own account of the status: one line of plain text of
	// at most maxReasonBytes.
	Reason string `json:"reason"`
	// RefusedPath is the path, as the model wrote it, its session ended on
	// refused, on a failed copy whose model chose it: the copy is tried, not
	// passed, and flagged with it. Empty for every other copy, and for every
	// record an earlier abcd wrote.
	RefusedPath string `json:"refused_path,omitempty"`
	// MadeAgain is how many times the copy was made again, in a fresh clone,
	// before this one, because a resume found the one before cut short
	// (resume.go); 0 for a copy made once, and for every record an earlier abcd
	// wrote.
	MadeAgain int    `json:"made_again,omitempty"`
	Score     *Score `json:"score"`
	// HiddenTests is HiddenTestsByAbcd for a code copy whose hidden tests are
	// abcd's to place and run (step 10): placed outside every clone at the
	// run's start and run by abcd in an export of the copy, so its score is
	// abcd's own run, never the host's word. Empty for a copy whose score the
	// host reported, and for every other kind.
	HiddenTests string `json:"hidden_tests,omitempty"`
	// ScoredBy is ScoredByDeclaredCheck for a code copy the repository's own
	// check is to score (declaredcheck.go), and empty for every other: a copy
	// scored by hidden tests says so in HiddenTests. CheckUsed reads both.
	ScoredBy ScoreCheck `json:"scored_by,omitempty"`
	// TreeDigest is a code copy's tree as its export reads it
	// (copyTreeDigest), taken when the copy was handed back or its launch
	// ended and before its compliance check, so the tree the check judged and
	// the tree its hidden tests ran in are proved to be one. Empty where abcd
	// did not read the tree.
	TreeDigest string `json:"tree_digest,omitempty"`
	// Compliance is the compliance check's result (compliance.go), run before
	// the copy is ranked: nil for a copy that was never made, so has nothing
	// to check. A ranked copy, and one the check set apart, carries it.
	Compliance *Compliance `json:"compliance"`
	// The receipts of every role the copy ran and every routed call, both
	// sides each (itd-166), and every fallback (which excludes the copy).
	Roles     []runner.RoleReceipt     `json:"roles"`
	Calls     []oracle.ReceiptRoute    `json:"calls"`
	Fallbacks []runner.FallbackReceipt `json:"fallbacks"`
	// Usage and Cost are the copy's totals; a count or cost not reported is
	// listed in Unpinned.
	Usage oracle.Usage `json:"usage"`
	Cost  *oracle.Cost `json:"cost"`
	// CostFloor says the copy may have spent more than Cost records: it was
	// ended or cut off before all it spent was reported, it ended inside a
	// step, or it gave work to a sub-agent.
	CostFloor  bool      `json:"cost_floor,omitempty"`
	StartedAt  time.Time `json:"started_at,omitzero"`
	FinishedAt time.Time `json:"finished_at,omitzero"`
	// ModelTimeMS is the time the models spent, excluding GateWaitMS, the
	// time spent waiting on gates (the code report's criterion).
	ModelTimeMS int64             `json:"model_time_ms"`
	GateWaitMS  int64             `json:"gate_wait_ms"`
	Unpinned    []oracle.Unpinned `json:"unpinned"`
}

// The fields of a trial, beside the fixed lists of a call's record, that a
// trial lists in Unpinned where only its maker reported them: its hidden
// tests' result (TrialScore), the receipts of its calls (TrialCalls) and its
// times (TrialTimes). A copy made in the host's harness lists the first as
// self-reported, the second as not reported, since the host hands back no
// call receipts, and the third as self-reported where the host gave them. A
// copy its runner made on a launch lists none of the three for its making: its
// served side is the runner's role receipt, and its times are abcd's clock.
const (
	TrialScore oracle.Field = "trial.score"
	TrialCalls oracle.Field = "trial.calls"
	TrialTimes oracle.Field = "trial.times"
)

// HiddenTestsByAbcd is a trial's hidden_tests where abcd placed and ran the
// copy's hidden tests itself.
const HiddenTestsByAbcd = "placed_and_run_by_abcd"

// AbcdRanHiddenTests reports whether the copy's hidden tests were abcd's to
// place and run, so its score, where it has one, is abcd's own run.
func (t TrialRecord) AbcdRanHiddenTests() bool { return t.HiddenTests == HiddenTestsByAbcd }

// HostReportedScore reports whether the copy's hidden tests' result is its
// maker's own report, which abcd neither placed nor ran: a score its trial
// lists as self-reported.
func (t TrialRecord) HostReportedScore() bool {
	return t.Score != nil && slices.Contains(t.Unpinned, oracle.Unpinned{Field: TrialScore, Reason: oracle.SelfReported})
}

// Attempted reports whether the copy counts as an attempt of its cell: every
// copy but one that did not run.
func (t TrialRecord) Attempted() bool { return t.Status != StatusNotStarted }

// began reports whether the copy's model worked, so the copy may have spent: a
// copy that did not run says so by the time it took.
func (t TrialRecord) began() bool { return t.Attempted() || t.ModelTimeMS > 0 }

// Passed reports whether the copy counts as its cell's pass.
func (t TrialRecord) Passed() bool { return t.Status == StatusPassed }

// Failed reports whether the copy counts as its cell's failure: a failed
// attempt, or one excluded for carrying a fallback receipt (a fallback is never
// the model's pass). A copy the compliance check excluded is not a failure.
func (t TrialRecord) Failed() bool {
	return t.Status == StatusFailed || t.Status == StatusExcluded && len(t.Fallbacks) > 0
}

// Apart reports whether the copy is reported apart from the cell's ranking,
// neither a pass nor a failure: one the compliance check excluded, or one it
// could not examine.
func (t TrialRecord) Apart() bool {
	return t.Status == StatusUnexamined || t.Status == StatusExcluded && len(t.Fallbacks) == 0
}

func (t TrialRecord) validate() error {
	if t.SchemaVersion != TrialSchema {
		return fmt.Errorf("trial schema_version %d; this abcd reads %d", t.SchemaVersion, TrialSchema)
	}
	if !runIDRe.MatchString(t.Run) {
		return fmt.Errorf("%q is not a run id", clip(t.Run))
	}
	if err := t.Key.validate(); err != nil {
		return err
	}
	switch t.Kind {
	case KindCode:
		if !intentRe.MatchString(t.Intent) {
			return fmt.Errorf("the code trial %s names no intent", t.Key)
		}
	case KindWriting, KindCheck:
		if t.Intent != "" {
			return fmt.Errorf("the %s trial %s names an intent", t.Kind, t.Key)
		}
	default:
		return fmt.Errorf("the trial %s has kind %q", t.Key, clip(string(t.Kind)))
	}
	if !gitutil.IsFullSHA(t.FrozenCommit) {
		return fmt.Errorf("the trial %s names no frozen commit", t.Key)
	}
	if !t.Source.valid() || text("runner", t.Runner) != nil {
		return fmt.Errorf("the trial %s names no valid source and runner", t.Key)
	}
	if !t.Status.valid() {
		return fmt.Errorf("the trial %s has status %q", t.Key, clip(string(t.Status)))
	}
	if t.MadeAgain < 0 || t.MadeAgain > maxAgain {
		return fmt.Errorf("the trial %s was made again %d times; a copy is made again at most %d", t.Key, t.MadeAgain, maxAgain)
	}
	if t.Status == StatusNotStarted && t.Score != nil {
		return fmt.Errorf("the trial %s did not run, so it carries no score", t.Key)
	}
	if !t.began() && (t.Usage != (oracle.Usage{}) || t.Cost != nil || t.CostFloor) {
		return fmt.Errorf("the trial %s never began, so it carries no tokens or cost", t.Key)
	}
	if len(t.Fallbacks) > 0 && t.Status != StatusExcluded {
		return fmt.Errorf("the trial %s carries a fallback receipt, so it is excluded, never %s", t.Key, t.Status)
	}
	ct := t
	if t.abcdScores() && t.Status == StatusUnexamined && t.Score == nil && t.Compliance != nil {
		// abcd's own run of its check could not examine a copy its
		// compliance check left ranked (a run past its deadline, a tree an
		// export cannot carry whole): held to its check as an unscored
		// failure is, which any verdict but an exclusion allows.
		ct.Status = StatusFailed
	}
	if err := ct.compliance(); err != nil {
		return err
	}
	if s := t.Score; s != nil {
		if s.Total < 0 || s.Passed < 0 || s.Passed > s.Total || s.Total > maxTests {
			return fmt.Errorf("the trial %s's score %d of %d is not a score of at most %d tests", t.Key, s.Passed, s.Total, maxTests)
		}
		if err := line("score.detail", s.Detail, maxReasonBytes); err != nil {
			return fmt.Errorf("the trial %s: %w", t.Key, err)
		}
	}
	if err := t.hiddenTests(); err != nil {
		return err
	}
	if t.ModelTimeMS < 0 || t.GateWaitMS < 0 || t.ModelTimeMS > maxMS || t.GateWaitMS > maxMS {
		return fmt.Errorf("the trial %s's times are from 0 to %d ms", t.Key, int64(maxMS))
	}
	if !t.FinishedAt.IsZero() && t.FinishedAt.Before(t.StartedAt) {
		return fmt.Errorf("the trial %s finished before it started", t.Key)
	}
	if (t.Status == StatusFailed || t.Status == StatusExcluded) && t.Score == nil && (t.Reason == "" || t.FinishedAt.IsZero()) {
		return fmt.Errorf("the trial %s is %s with no score, so it names its reason and when it finished; either target exports it as an error", t.Key, t.Status)
	}
	for field, v := range map[string]string{"harness_version": t.HarnessVersion, "model_asked": t.ModelAsked} {
		if err := optional(field, v); err != nil {
			return fmt.Errorf("the trial %s: %w", t.Key, err)
		}
	}
	// The served side is the source's to name: held to the bound its
	// producer writes (a provider's display name may carry spaces, and a
	// served id past oracle.MaxModelBytes arrives cut with "..." after it),
	// as the trial's own receipts carry it.
	for field, v := range map[string]string{"model_served": t.ModelServed, "served_provider": t.ServedProvider} {
		if err := line(field, v, maxServedBytes); err != nil {
			return fmt.Errorf("the trial %s: %w", t.Key, err)
		}
	}
	if err := line("refused_path", t.RefusedPath, maxReasonBytes); err != nil {
		return fmt.Errorf("the trial %s: %w", t.Key, err)
	}
	if err := line("reason", t.Reason, maxReasonBytes); err != nil {
		return fmt.Errorf("the trial %s: %w", t.Key, err)
	}
	if err := checkUsage(t.Usage); err != nil {
		return fmt.Errorf("the trial %s: %w", t.Key, err)
	}
	if err := checkCost(t.Cost); err != nil {
		return fmt.Errorf("the trial %s: %w", t.Key, err)
	}
	if err := settingsBounded("settings", t.Settings); err != nil {
		return fmt.Errorf("the trial %s: %w", t.Key, err)
	}
	for field, v := range map[string]any{"roles": t.Roles, "calls": t.Calls, "fallbacks": t.Fallbacks, "unpinned": t.Unpinned} {
		if err := plain(field, reflect.ValueOf(v)); err != nil {
			return fmt.Errorf("the trial %s: %w", t.Key, err)
		}
	}
	return nil
}

// hiddenTests holds what a trial says of who ran its hidden tests to one
// account: a tree digest only on a code trial, and abcd's run only on a code
// trial whose score, where it has one, is abcd's and never also the host's
// report, and whose pass or failure stands on the tree it names.
func (t TrialRecord) hiddenTests() error {
	if t.TreeDigest != "" && (t.Kind != KindCode || !sha256Re.MatchString(t.TreeDigest)) {
		return fmt.Errorf("the trial %s names a tree digest, which only a code trial carries, as a sha256 in hex", t.Key)
	}
	if err := t.declaredCheck(); err != nil {
		return err
	}
	switch t.HiddenTests {
	case "":
		return nil
	case HiddenTestsByAbcd:
	default:
		return fmt.Errorf("the trial %s says its hidden tests were %q", t.Key, clip(t.HiddenTests))
	}
	if t.Kind != KindCode {
		return fmt.Errorf("the %s trial %s says abcd ran its hidden tests; only a code copy has them", t.Kind, t.Key)
	}
	if t.HostReportedScore() || t.Score != nil && t.Score.Detail != AbcdScoreDetail {
		return fmt.Errorf("the trial %s says abcd ran its hidden tests, and its score is another's report", t.Key)
	}
	if t.Score != nil && t.TreeDigest == "" {
		return fmt.Errorf("the trial %s is scored by abcd's run of its hidden tests and names no tree that run read", t.Key)
	}
	return nil
}

// declaredCheck holds what a trial says of the repository's own check to one
// account: only a code trial names it, never beside hidden tests; its score is
// that check's, on the tree the trial names; and only under it is an edited
// file flagged rather than a broken rule.
func (t TrialRecord) declaredCheck() error {
	switch t.ScoredBy {
	case "":
		if t.Compliance != nil && slices.ContainsFunc(t.Compliance.Checks, func(c ComplianceCheck) bool { return c.State == StateFlagged }) {
			return fmt.Errorf("the trial %s flags an edited file, which only a copy the declared check scores does", t.Key)
		}
		return nil
	case ScoredByDeclaredCheck:
	default:
		return fmt.Errorf("the trial %s says it was scored by %q", t.Key, clip(string(t.ScoredBy)))
	}
	if t.Kind != KindCode || t.HiddenTests != "" {
		return fmt.Errorf("the trial %s names the declared check, which scores only a code copy whose task has no hidden tests", t.Key)
	}
	if t.HostReportedScore() || t.Score != nil && (t.TreeDigest == "" || t.Score.Detail != declaredScoreDetail && t.Score.Detail != unchangedScoreDetail) {
		return fmt.Errorf("the trial %s names the declared check, and its score is another's report or names no tree that run read", t.Key)
	}
	if t.Score != nil && t.Score.Detail == unchangedScoreDetail && t.Score.Passed != 0 {
		return fmt.Errorf("the trial %s changed nothing, so it is never a pass", t.Key)
	}
	return nil
}

// checkUsage holds every token count to zero or more and at most maxTokens.
func checkUsage(u oracle.Usage) error {
	for field, n := range map[string]int{"prompt_tokens": u.PromptTokens, "completion_tokens": u.CompletionTokens,
		"reasoning_tokens": u.ReasoningTokens, "cache_read_tokens": u.CacheReadTokens, "cache_write_tokens": u.CacheWriteTokens} {
		if !countOK(int64(n)) {
			return fmt.Errorf("usage.%s is %d; a token count is from 0 to %d", field, n, int64(maxTokens))
		}
	}
	return nil
}

func countOK(n int64) bool { return n >= 0 && n <= maxTokens }

// checkCost holds a cost to a readable figure (oracle.ReadableCost) in a unit
// a route reports.
func checkCost(c *oracle.Cost) error {
	if c == nil {
		return nil
	}
	if c.Unit != oracle.CostUSD && c.Unit != oracle.CostCredits {
		return fmt.Errorf("cost.unit %q is not %s or %s", clip(c.Unit), oracle.CostUSD, oracle.CostCredits)
	}
	if !oracle.ReadableCost(c.Amount) {
		return fmt.Errorf("cost.amount %v is not a readable cost", c.Amount)
	}
	return nil
}

// line holds a prose field a record may leave empty to one line of plain
// text: valid UTF-8, at most limit bytes, and nothing termsafe would mask (a
// newline, a control, bidirectional or zero-width character).
func line(field, s string, limit int) error {
	if len(s) > limit || !utf8.ValidString(s) || termsafe.Sanitize(s) != s {
		return fmt.Errorf("%s is longer than %d bytes or is not one line of plain text", field, limit)
	}
	return nil
}

// settingsBounded holds settings as a record carries them to the oracle's own
// check (oracle.CheckSettings: at most oracle.MaxSettings, each a
// parameter-shaped name and a bounded, plain JSON scalar), and each value to
// its bytes as sent, with no space around it, so the record carries a setting
// exactly as the oracle would.
func settingsBounded(field string, s oracle.Settings) error {
	checked, err := oracle.CheckSettings(s)
	if err != nil {
		return fmt.Errorf("%s: %w", field, err)
	}
	for k, v := range s {
		if !bytes.Equal(checked[k], v) {
			return fmt.Errorf("%s: the setting %s carries space around its value", field, k)
		}
	}
	return nil
}

var (
	timeType     = reflect.TypeOf(time.Time{})
	rawType      = reflect.TypeOf(json.RawMessage(nil))
	settingsType = reflect.TypeOf(oracle.Settings(nil))
)

// plain walks a receipt the trial carries as its package wrote it, so that no
// field of it, now or added later, escapes the bounds: every string is one
// line of plain text of at most oracle.MaxRouteBytes (the longest a receipt
// carries, a --route verbatim), every count is from 0 to maxTokens, every
// figure is a readable cost, every list holds at most maxReceipts entries,
// and every settings map is bounded as settingsBounded holds it.
func plain(field string, v reflect.Value) error {
	switch {
	case v.Type() == timeType:
		return nil
	case v.Type() == settingsType:
		return settingsBounded(field, v.Interface().(oracle.Settings))
	case v.Type() == rawType:
		if v.Len() > oracle.MaxSettingBytes || !json.Valid(v.Bytes()) {
			return fmt.Errorf("%s is not JSON of at most %d bytes", field, oracle.MaxSettingBytes)
		}
		return nil
	}
	switch v.Kind() {
	case reflect.String:
		return line(field, v.String(), oracle.MaxRouteBytes)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if !countOK(v.Int()) {
			return fmt.Errorf("%s is %d; a count is from 0 to %d", field, v.Int(), int64(maxTokens))
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if v.Uint() > maxTokens {
			return fmt.Errorf("%s is %d; a count is at most %d", field, v.Uint(), int64(maxTokens))
		}
	case reflect.Float32, reflect.Float64:
		if f := v.Float(); math.IsNaN(f) || !oracle.ReadableCost(f) {
			return fmt.Errorf("%s is %v; a figure is zero or more and finite", field, f)
		}
	case reflect.Bool:
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			return plain(field, v.Elem())
		}
	case reflect.Slice, reflect.Array:
		if v.Len() > maxReceipts {
			return fmt.Errorf("%s holds %d entries; at most %d", field, v.Len(), maxReceipts)
		}
		for i := range v.Len() {
			if err := plain(fmt.Sprintf("%s[%d]", field, i), v.Index(i)); err != nil {
				return err
			}
		}
	case reflect.Map:
		if v.Len() > maxReceipts {
			return fmt.Errorf("%s holds %d entries; at most %d", field, v.Len(), maxReceipts)
		}
		for it := v.MapRange(); it.Next(); {
			k := fmt.Sprintf("%s[%q]", field, clip(fmt.Sprint(it.Key())))
			if err := plain(k, it.Key()); err != nil {
				return err
			}
			if err := plain(k, it.Value()); err != nil {
				return err
			}
		}
	case reflect.Struct:
		for i := range v.NumField() {
			sf := v.Type().Field(i)
			if !sf.IsExported() {
				continue
			}
			if err := plain(field+"."+sf.Name, v.Field(i)); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("%s is a %s, which a trial record does not carry", field, v.Kind())
	}
	return nil
}
