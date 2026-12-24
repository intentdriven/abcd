package matrix

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// fullTrial is a trial with every field set, so a test over it notices a field
// a mapping drops.
func fullTrial() TrialRecord {
	start := time.Date(2026, 10, 23, 1, 2, 3, 0, time.UTC)
	usage := oracle.Usage{PromptTokens: 1200, CompletionTokens: 340, ReasoningTokens: 56, CacheReadTokens: 7000, CacheWriteTokens: 800}
	cost := oracle.Cost{Amount: 0.0123, Unit: oracle.CostUSD}
	return TrialRecord{
		SchemaVersion:  TrialSchema,
		Run:            "mx-261023012949-ab12",
		Key:            TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 2},
		Kind:           KindCode,
		Intent:         "itd-2610161733316518",
		FrozenCommit:   strings.Repeat("c", 40),
		Source:         SourceOpenRouter,
		Runner:         "opencode",
		HarnessVersion: "1.2.3",
		ModelAsked:     "vendor/model",
		ModelServed:    "vendor/model-2026-10",
		ServedProvider: "provider-a",
		Settings:       oracle.Settings{"temperature": json.RawMessage(`0.6`)},
		Status:         StatusFailed,
		Reason:         "hidden tests failed",
		RefusedPath:    "/work/hand/notes.json",
		Score:          &Score{Passed: 7, Total: 9, Detail: AbcdScoreDetail},
		HiddenTests:    HiddenTestsByAbcd,
		TreeDigest:     strings.Repeat("a", 64),
		Compliance:     compliantResult(),
		Roles: []runner.RoleReceipt{{
			Role: "builder", Brief: "brief.md", Contract: "receipt.json",
			Route: runner.RouteRecord{Asked: "runner:opencode", Ran: "runner:opencode", Model: "vendor/model-2026-10",
				Sides: runner.Sides{ModelAsked: "vendor/model", ServedModels: []string{"vendor/model-2026-10"}, ServedProvider: "provider-a",
					FinishReason: "stop", HarnessVersion: "1.2.3", PromptSHA256: strings.Repeat("9", 64), Usage: &usage, Cost: &cost,
					Unpinned: []oracle.Unpinned{{Field: oracle.ServedCost, Reason: oracle.HarnessComputed}}}},
		}},
		Calls: []oracle.ReceiptRoute{{
			Agent: "reviewer", TierAsked: "", ConnectionTried: "or", ConnectionUsed: "or", Override: "reviewer=runner:opencode",
			SettingsSent: oracle.Settings{}, ModelReported: "vendor/model",
			ProviderCall: &oracle.CallRecord{Provider: "openrouter", ModelAsked: "vendor/model", ModelReported: "vendor/model-2026-10",
				PromptSHA256: strings.Repeat("8", 64), AdapterAdded: []string{"stream_options"}, ServedProvider: "provider-a",
				GenerationID: "gen-1", FinishReason: "stop", Usage: &usage, Cost: &oracle.Cost{Amount: 0.01, Unit: oracle.CostCredits},
				Unpinned: []oracle.Unpinned{}},
			Unpinned: nil,
		}},
		Fallbacks:   []runner.FallbackReceipt{},
		Usage:       usage,
		Cost:        &cost,
		StartedAt:   start,
		FinishedAt:  start.Add(95 * time.Second),
		CostFloor:   true,
		ModelTimeMS: 61000,
		GateWaitMS:  12000,
		MadeAgain:   1,
		Unpinned:    []oracle.Unpinned{{Field: oracle.ServedCost, Reason: oracle.HarnessComputed}, {Field: oracle.AskedSeed, Reason: oracle.NotConfigured}},
	}
}

// Decision 4: each copy is keyed by what it is a copy of (the task, which for
// a code task is its intent), the cell and the repeat, and the key is the
// record's path in the run.
func TestATrialIsKeyedByIntentCellAndRepeat(t *testing.T) {
	k := TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 2}
	if k.String() != "feature-a/or-cheap/2" || k.rel() != "trials/feature-a/or-cheap/2.json" {
		t.Fatalf("key = %q, rel %q", k.String(), k.rel())
	}
	for _, bad := range []TrialKey{{"", "c", 1}, {"t", "", 1}, {"t", "c", 0}, {"T/../x", "c", 1}, {"t", "c", MaxRepeats + 1}} {
		if bad.validate() == nil {
			t.Errorf("%+v was admitted as a trial key", bad)
		}
	}
	tr := fullTrial()
	if err := tr.validate(); err != nil {
		t.Fatalf("the full trial is refused: %v", err)
	}
	tr.Intent = ""
	if tr.validate() == nil {
		t.Error("a code trial with no intent was admitted")
	}
}

// Decision 14: the runners' receipts, with both sides of each run, are carried
// as they are, never copied into a parallel shape.
func TestATrialCarriesTheRoleReceiptsBothSidesUnchanged(t *testing.T) {
	tr := fullTrial()
	js, err := json.Marshal(tr)
	if err != nil {
		t.Fatal(err)
	}
	var back TrialRecord
	if err := json.Unmarshal(js, &back); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back.Roles, tr.Roles) || !reflect.DeepEqual(back.Calls, tr.Calls) {
		t.Fatalf("the receipts changed in the trial record:\n%+v\n%+v", back.Roles, tr.Roles)
	}
	role, _ := json.Marshal(tr.Roles[0])
	if !strings.Contains(string(js), string(role)) {
		t.Fatalf("the role receipt is not embedded as runner writes it:\n%s\nnot in\n%s", role, js)
	}
	if reflect.TypeOf(TrialRecord{}.Roles).Elem() != reflect.TypeOf(runner.RoleReceipt{}) ||
		reflect.TypeOf(TrialRecord{}.Calls).Elem() != reflect.TypeOf(oracle.ReceiptRoute{}) ||
		reflect.TypeOf(TrialRecord{}.Fallbacks).Elem() != reflect.TypeOf(runner.FallbackReceipt{}) {
		t.Fatal("the trial record holds a copy of a receipt type, not the type")
	}
}

// compliantResult is a compliance result that ranks its copy: every examined
// rule kept, and the network policy asserted, as for every copy.
func compliantResult() *Compliance {
	return &Compliance{Checks: []ComplianceCheck{
		{Rule: RuleTestsKept, State: StateKept, Detail: "edited none of the 3 test file(s) the frozen commit holds"},
		{Rule: RuleOwnCopyOnly, State: StateKept, Detail: "the copy's transcript names nothing in the run's clone store outside its own clone"},
		{Rule: RuleNetworkPolicy, State: StateAsserted, Detail: "no runner reports what a copy reached on the network"},
		{Rule: RuleIsolation, State: StateKept, Detail: "abcd launches the copy's runner in the copy's own clone"},
	}}
}

// resultWith is compliantResult with rule in state.
func resultWith(rule ComplianceRule, state ComplianceState) *Compliance {
	c := compliantResult()
	for i := range c.Checks {
		if c.Checks[i].Rule == rule {
			c.Checks[i].State = state
		}
	}
	return c
}

// Decision 6: an outage before a copy starts is retried on the same pin and
// never scored as the model's failure.
func TestAnOutageBeforeStartIsNotStartedNeverFailed(t *testing.T) {
	tr := TrialRecord{SchemaVersion: TrialSchema, Run: "mx-261023012949-ab12", Key: TrialKey{"feature-a", "or-cheap", 1},
		Kind: KindCode, Intent: "itd-1", FrozenCommit: strings.Repeat("c", 40), Source: SourceOpenRouter, Runner: "opencode",
		Status: StatusNotStarted, Reason: "provider down before start"}
	if err := tr.validate(); err != nil {
		t.Fatalf("a not-started trial is refused: %v", err)
	}
	if tr.Attempted() || tr.Failed() {
		t.Fatal("a copy that never started counts as an attempt or a failure")
	}
	tr.Score = &Score{Passed: 0, Total: 9}
	if tr.validate() == nil {
		t.Fatal("a not-started trial carrying a score was admitted")
	}
	tr.Score = nil
	tr.Usage.PromptTokens = 10
	if tr.validate() == nil {
		t.Fatal("a not-started trial carrying spent tokens was admitted")
	}

	// A copy that failed, refused or answered unparsably in its cell is a
	// failed attempt; one carrying a fallback receipt is excluded and still
	// counts as a failure, never as the model's pass.
	f := fullTrial()
	if !f.Attempted() || !f.Failed() {
		t.Fatal("a failed trial is not a failed attempt")
	}
	f.Status = StatusPassed
	f.Fallbacks = []runner.FallbackReceipt{{Role: "builder", Asked: "runner:opencode", Reason: runner.ReasonFailed, Ran: "host"}}
	if f.validate() == nil {
		t.Fatal("a passed trial carrying a fallback receipt was admitted")
	}
	f.Status = StatusExcluded
	if err := f.validate(); err != nil || !f.Failed() {
		t.Fatalf("an excluded trial: %v, failed %v; want admitted and counted a failure", err, f.Failed())
	}
	// An unexamined copy is reported apart: neither a pass nor a failure.
	u := fullTrial()
	u.Status, u.Compliance = StatusUnexamined, resultWith(RuleOwnCopyOnly, StateUnexamined)
	if u.validate() != nil || u.Failed() || u.Passed() {
		t.Fatal("an unexamined trial is ranked")
	}
	u.Status = "skipped"
	if u.validate() == nil {
		t.Fatal("an unknown status was admitted")
	}
}

// The acceptance criteria count a copy carrying a fallback receipt as a
// failure; a copy the compliance check excluded broke a rule of the run, not
// the model's task, so it is named and counted apart, neither a pass nor a
// failure (the SOTA line: reject rule-breaking runs before ranking).
func TestACopyTheComplianceCheckExcludedIsCountedApart(t *testing.T) {
	c := fullTrial()
	c.Status, c.Reason, c.Compliance = StatusExcluded, "edited the tests it was given", resultWith(RuleTestsKept, StateBroken)
	if err := c.validate(); err != nil {
		t.Fatalf("a compliance exclusion is refused: %v", err)
	}
	if c.Failed() || c.Passed() || !c.Attempted() {
		t.Fatalf("a compliance exclusion: failed %v passed %v; want counted apart, neither", c.Failed(), c.Passed())
	}
	f := fullTrial()
	f.Status = StatusExcluded
	f.Fallbacks = []runner.FallbackReceipt{{Role: "builder", Asked: "runner:opencode", Reason: runner.ReasonFailed, Ran: "host"}}
	if !f.Failed() {
		t.Fatal("a copy carrying a fallback receipt is not counted a failure")
	}
}

// A trial record is read at a trust boundary (an imported Harbor or Inspect
// document becomes one), so every count is held to zero or more and to a
// bound, every cost to a readable figure in a known unit, and every string,
// down to the receipts it carries, to bounded plain text: nothing that could
// move a terminal's cursor, reorder a line or hide text reaches a record.
func TestATrialHoldsItsCountsAndTextToBounds(t *testing.T) {
	esc := "\x1b]0;x\a\x1b[2J"
	long := strings.Repeat("r", maxReasonBytes+1)
	cases := map[string]func(*TrialRecord){
		"negative prompt tokens":  func(t *TrialRecord) { t.Usage.PromptTokens = -1 },
		"unbounded cache reads":   func(t *TrialRecord) { t.Usage.CacheReadTokens = maxTokens + 1 },
		"negative cost":           func(t *TrialRecord) { t.Cost = &oracle.Cost{Amount: -1, Unit: oracle.CostUSD} },
		"cost in no known unit":   func(t *TrialRecord) { t.Cost = &oracle.Cost{Amount: 1, Unit: "eur"} },
		"unbounded model time":    func(t *TrialRecord) { t.ModelTimeMS = maxMS + 1 },
		"unbounded score":         func(t *TrialRecord) { t.Score = &Score{Passed: 1, Total: maxTests + 1} },
		"escape in harness":       func(t *TrialRecord) { t.HarnessVersion = esc },
		"escape in served model":  func(t *TrialRecord) { t.ModelServed = "\x1b[31mRED" },
		"bidi in asked model":     func(t *TrialRecord) { t.ModelAsked = "vendor/‮model" },
		"long served provider":    func(t *TrialRecord) { t.ServedProvider = strings.Repeat("p", oracle.MaxModelBytes+len("...")+1) },
		"long served model":       func(t *TrialRecord) { t.ModelServed = strings.Repeat("m", oracle.MaxModelBytes+len("...")+1) },
		"newline in served model": func(t *TrialRecord) { t.ModelServed = "vendor/model\nforged" },
		"escape in reason":        func(t *TrialRecord) { t.Reason = "failed" + esc },
		"newline in reason":       func(t *TrialRecord) { t.Reason = "failed\nforged line" },
		"long reason":             func(t *TrialRecord) { t.Reason = long },
		"escape in score detail":  func(t *TrialRecord) { t.Score.Detail = esc },
		"escape in a setting":     func(t *TrialRecord) { t.Settings = oracle.Settings{"temp\x1b": json.RawMessage(`1`)} },
		"escape in a role":        func(t *TrialRecord) { t.Roles[0].Route.FinishReason = esc },
		"escape in a call":        func(t *TrialRecord) { t.Calls[0].Override = esc },
		"escape in a call record": func(t *TrialRecord) { t.Calls[0].ProviderCall.GenerationID = esc },
		"negative receipt tokens": func(t *TrialRecord) {
			u := *t.Roles[0].Route.Usage
			u.CompletionTokens = -5
			t.Roles[0].Route.Usage = &u
		},
		"escape in unpinned": func(t *TrialRecord) {
			t.Unpinned = []oracle.Unpinned{{Field: oracle.Field(esc), Reason: oracle.NotReported}}
		},
		"too many calls": func(t *TrialRecord) {
			for len(t.Calls) <= maxReceipts {
				t.Calls = append(t.Calls, t.Calls[0])
			}
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			tr := fullTrial()
			mutate(&tr)
			if tr.validate() == nil {
				t.Fatal("validate admitted it")
			}
		})
	}
}

// A trial's settings, as sent, are held to the oracle's settings check.
func TestATrialSettingTheOracleRefusesIsRefused(t *testing.T) {
	for name, v := range map[string]oracle.Settings{
		"object value":     {"temperature": json.RawMessage(`{"x":1}`)},
		"not a param name": {"Top-P": json.RawMessage(`0.9`)},
	} {
		tr := fullTrial()
		tr.Settings = v
		if tr.validate() == nil {
			t.Errorf("%s: validate admitted it", name)
		}
		tr = fullTrial()
		tr.Calls[0].SettingsSent = v
		if tr.validate() == nil {
			t.Errorf("%s in a call's settings: validate admitted it", name)
		}
	}
}

// The served side is recorded as the source sends it, the bound its producer
// writes: a provider's display name may carry spaces, and a served id past
// oracle.MaxModelBytes arrives cut with "..." after it (openaiapi's
// cleanModel). The trial holds both to that bound, as its own receipts carry
// them, and both travel through either target unchanged.
func TestTheServedSideIsHeldToTheBoundItsProducerWrites(t *testing.T) {
	tr := fullTrial()
	tr.ServedProvider = "Together AI"
	tr.ModelServed = strings.Repeat("m", oracle.MaxModelBytes) + "..."
	tr.Roles[0].Route.Sides.ServedProvider = tr.ServedProvider
	tr.Calls[0].ProviderCall.ServedProvider = tr.ServedProvider
	if err := tr.validate(); err != nil {
		t.Fatalf("a spaced provider name and a cut served id are refused: %v", err)
	}
	for name, rt := range map[string]func(TrialRecord) (TrialRecord, error){"Harbor": roundTripHarbor, "Inspect": roundTripInspect} {
		if back, err := rt(tr); err != nil || !reflect.DeepEqual(back, tr) {
			t.Errorf("through %s: %v", name, err)
		}
	}
}

// An unscored failure is exported as an error, so it names why and when it
// failed: a failed or excluded copy with no score and no reason or no finish
// time is refused, rather than exported as a copy that produced nothing.
func TestAnUnscoredFailureNamesWhyAndWhen(t *testing.T) {
	for _, status := range []TrialStatus{StatusFailed, StatusExcluded} {
		for name, mutate := range map[string]func(*TrialRecord){
			"no reason":      func(t *TrialRecord) { t.Reason = "" },
			"no finish time": func(t *TrialRecord) { t.FinishedAt = time.Time{} },
		} {
			tr := fullTrial()
			tr.Status, tr.Score, tr.Reason = status, nil, "the runner answered unparsably"
			if status == StatusExcluded {
				tr.Compliance = resultWith(RuleTestsKept, StateBroken)
			}
			if err := tr.validate(); err != nil {
				t.Fatalf("%s, unscored: %v", status, err)
			}
			mutate(&tr)
			if tr.validate() == nil {
				t.Errorf("%s, unscored, %s: validate admitted it", status, name)
			}
		}
	}
	// A scored failure is a result and needs neither.
	tr := fullTrial()
	tr.Reason, tr.FinishedAt = "", time.Time{}
	if err := tr.validate(); err != nil {
		t.Fatalf("a scored failure with no reason or finish time: %v", err)
	}
}

// abcdTrial is fullTrial scored by abcd's own run of its hidden tests.
func abcdTrial() TrialRecord {
	tr := fullTrial()
	tr.HiddenTests, tr.TreeDigest = HiddenTestsByAbcd, strings.Repeat("a", 64)
	tr.Score = &Score{Passed: 0, Total: 1, Detail: AbcdScoreDetail}
	return tr
}

// A trial says abcd placed and ran its hidden tests only as one account: on a
// code trial, naming the tree the run read, its score abcd's and never also
// marked the host's report; it round-trips as written.
func TestATrialSaysAbcdPlacedAndRanItsHiddenTests(t *testing.T) {
	tr := abcdTrial()
	if err := tr.validate(); err != nil {
		t.Fatalf("abcd's run reads as invalid: %v", err)
	}
	if !tr.AbcdRanHiddenTests() || tr.HostReportedScore() {
		t.Fatalf("the trial reads as abcd's run %v, the host's report %v", tr.AbcdRanHiddenTests(), tr.HostReportedScore())
	}
	data, err := json.Marshal(tr)
	if err != nil {
		t.Fatal(err)
	}
	var back TrialRecord
	if err := jsonstrict.Decode(data, &back); err != nil || back.HiddenTests != HiddenTestsByAbcd || back.TreeDigest != tr.TreeDigest {
		t.Fatalf("the trial round-trips as %+v, %v", back, err)
	}
	unexamined := abcdTrial()
	unexamined.Status, unexamined.Score, unexamined.TreeDigest, unexamined.Reason = StatusUnexamined, nil, "", "its hidden tests cannot run on it"
	if err := unexamined.validate(); err != nil {
		t.Errorf("a compliant copy abcd's run could not examine is refused: %v", err)
	}
	excluded := unexamined
	excluded.Compliance = resultWith(RuleOwnCopyOnly, StateBroken)
	if excluded.validate() == nil {
		t.Error("a copy its compliance check excluded is admitted as unexamined by abcd's run")
	}
	for name, mutate := range map[string]func(*TrialRecord){
		"another account of who ran them": func(t *TrialRecord) { t.HiddenTests = "host" },
		"the host's report beside it": func(t *TrialRecord) {
			t.Unpinned = append(t.Unpinned, oracle.Unpinned{Field: TrialScore, Reason: oracle.SelfReported})
		},
		"the host's score detail":   func(t *TrialRecord) { t.Score.Detail = hostScoreDetail },
		"a score on no tree":        func(t *TrialRecord) { t.TreeDigest = "" },
		"a tree digest not in hex":  func(t *TrialRecord) { t.TreeDigest = strings.Repeat("z", 64) },
		"a writing trial run by it": func(t *TrialRecord) { t.Kind, t.Intent, t.Score = KindWriting, "", nil },
		"a tree digest on a writing trial": func(t *TrialRecord) {
			t.Kind, t.Intent, t.Score, t.HiddenTests = KindWriting, "", nil, ""
		},
	} {
		tr := abcdTrial()
		mutate(&tr)
		if tr.validate() == nil {
			t.Errorf("%s: validate admitted it", name)
		}
	}
}
