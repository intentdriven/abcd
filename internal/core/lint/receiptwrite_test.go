package lint_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/lint"
	"github.com/intentdriven/abcd/internal/gittest"
)

// The receipt writer (iss-2612130843500460): the cut hands abcd each
// reviewer's return, and abcd writes the receipts the release gate reads,
// computing the manifest hash, the policy and carriedFrom itself.

// writeReturn is a return the writer reads, carrying the findings given.
func writeReturn(findings string) []byte {
	return []byte(`{"schema_version":1,"judge_model":"claude-opus-4-8","tier":"full",` +
		`"provenance":"a host-run review","findings":` + findings + `}`)
}

// bothReturns is a clean return for each gate the fixture workflow requires.
func bothReturns(docs, cross []byte) map[string][]byte {
	return map[string][]byte{docsGate: docs, crossGate: cross}
}

var writeNow = time.Date(2026, 12, 13, 7, 25, 42, 0, time.UTC)

func planWrite(t *testing.T, r *gittest.Repo, req lint.ReceiptWriteRequest) lint.ReceiptWrite {
	t.Helper()
	req.Now = writeNow
	w, err := lint.PlanReceiptWrite(r.Root(), req, carryCutOutputs)
	if err != nil {
		t.Fatalf("PlanReceiptWrite: %v", err)
	}
	return w
}

func TestWriteReceiptsWritesBothReceiptsTheGateAdmits(t *testing.T) {
	r, roll := releaseFixture(t)
	fixed := `[{"id":"dc-001","category":"false-claim","severity":"minor","where":"docs/a.md:3",` +
		`"summary":"the page said one thing","disposition":"fixed","note":"fixed before the roll"},` +
		`{"category":"false-claim","where":"docs/b.md:9","summary":"not a defect","disposition":"invalid"}]`
	w := planWrite(t, r, lint.ReceiptWriteRequest{Returns: bothReturns(writeReturn(fixed), writeReturn(`[]`))})
	if len(w.Problems) != 0 || w.Commit != roll || w.Version != "1.0.0" || w.CarriedFrom != "" {
		t.Fatalf("a clean plan for the roll, got %+v", w)
	}
	if _, err := os.Stat(filepath.Join(r.Root(), ".abcd", "work", "reviews", roll)); !os.IsNotExist(err) {
		t.Fatalf("planning must write nothing, stat: %v", err)
	}
	done, err := lint.WriteReceipts(r.Root(), w)
	if err != nil || !done.Written || len(done.Problems) != 0 {
		t.Fatalf("WriteReceipts = %+v, %v; want both written", done, err)
	}

	got := readCarried(t, r, ".abcd/work/reviews/"+roll+"/"+docsGate+".json")
	if subjectOf(got) != roll || got["manifestHash"] != fixtureManifestHash() || got["verificationResult"] != "PROMOTE" ||
		got["judgeModel"] != "claude-opus-4-8" || got["tier"] != "full" || got["timeVerified"] != "2026-12-13T07:25:42Z" {
		t.Errorf("the docs receipt's computed fields are wrong: %v", got)
	}
	policy, _ := got["policy"].(map[string]any)
	if policy["detector"] != docsGate || policy["briefVersion"] != "1.0.0" || policy["promptHash"] == "" {
		t.Errorf("the docs receipt's policy is wrong: %v", policy)
	}
	if cats, _ := got["categories"].(map[string]any); cats["false-claim"] != float64(2) {
		t.Errorf("categories must tally the findings, got %v", got["categories"])
	}
	if _, carried := got["carriedFrom"]; carried {
		t.Errorf("a receipt for the commit its reviewer read carries no carriedFrom: %v", got)
	}

	r.Commit("receipts")
	check, err := lint.CheckReleaseReceipts(r.Root(), carryCutOutputs)
	if err != nil {
		t.Fatal(err)
	}
	if !check.Pass || check.Commit != roll {
		t.Fatalf("the release job's gate must admit what the writer wrote, got %+v", check)
	}
}

func TestWriteReceiptsCarriesFromTheReadCommitOnlyOverNamedFixes(t *testing.T) {
	r, read := carryFixture(t)
	for _, g := range []string{docsGate, crossGate} {
		r.Remove(".abcd/work/reviews/" + read + "/" + g + ".json")
	}
	fix := advance(t, r, "internal/a/a.go")
	returns := bothReturns(writeReturn(`[]`), writeReturn(`[]`))

	w := planWrite(t, r, lint.ReceiptWriteRequest{Returns: returns, Read: read})
	if len(w.Problems) != 2 {
		t.Fatalf("a code change no fix names is unread by both gates, got %+v", w.Problems)
	}
	for _, p := range w.Problems {
		if !strings.Contains(p.Message, "commit "+fix) || !strings.Contains(p.Message, "internal/a/a.go") {
			t.Errorf("the problem must name the commit and the path: %+v", p)
		}
	}

	w = planWrite(t, r, lint.ReceiptWriteRequest{Returns: returns, Read: read, Fixes: []string{fix}})
	if len(w.Problems) != 0 || w.CarriedFrom != read {
		t.Fatalf("with the fix named the plan is clean and carried from %s, got %+v", read, w)
	}
	done, err := lint.WriteReceipts(r.Root(), w)
	if err != nil || !done.Written {
		t.Fatalf("WriteReceipts = %+v, %v", done, err)
	}
	got := readCarried(t, r, ".abcd/work/reviews/"+fix+"/"+crossGate+".json")
	if subjectOf(got) != fix || got["carriedFrom"] != read {
		t.Errorf("the receipt names HEAD and carries the read commit, got %v", got)
	}
	if fixes, _ := got["fixCommits"].([]any); len(fixes) != 1 || fixes[0] != fix {
		t.Errorf("the receipt records the fix commits, got %v", got["fixCommits"])
	}
	r.Commit("receipts")
	if check, err := lint.CheckReleaseReceipts(r.Root(), carryCutOutputs); err != nil || !check.Pass {
		t.Fatalf("the gate must admit the carried receipts, got %+v, %v", check, err)
	}
}

func TestWriteReceiptsRefusesWhatTheGateWouldRefuse(t *testing.T) {
	r, roll := releaseFixture(t)
	clean := writeReturn(`[]`)

	deferred := writeReturn(`[{"category":"stale-count","where":"a","summary":"b","disposition":"deferred","record":"iss-9"}]`)
	w := planWrite(t, r, lint.ReceiptWriteRequest{Returns: bothReturns(deferred, clean)})
	if len(w.Problems) != 1 || !strings.Contains(w.Problems[0].Message, "iss-9") {
		t.Errorf("a deferral to a record the ledger lacks is a problem, got %+v", w.Problems)
	}
	if _, err := lint.WriteReceipts(r.Root(), w); err == nil {
		t.Error("a plan with problems must not be written")
	}

	shallow := []byte(strings.Replace(string(clean), `"full"`, `"shallow"`, 1))
	w = planWrite(t, r, lint.ReceiptWriteRequest{Returns: bothReturns(clean, shallow)})
	if len(w.Problems) != 1 || !strings.Contains(w.Problems[0].Message, "insufficient") {
		t.Errorf("a shallow review of a full-tier release is a problem, got %+v", w.Problems)
	}

	dir := ".abcd/work/reviews/" + roll + "/"
	r.Write(dir+crossGate+".json", promote(crossGate, roll))
	w = planWrite(t, r, lint.ReceiptWriteRequest{Returns: bothReturns(clean, clean)})
	if len(w.Problems) != 1 || !strings.Contains(w.Problems[0].Message, "never replaces") {
		t.Errorf("a receipt already naming HEAD is a problem, got %+v", w.Problems)
	}
	// A gate with no return keeps the receipt already naming HEAD; with none
	// there, the plan says the gate would refuse.
	w = planWrite(t, r, lint.ReceiptWriteRequest{Returns: map[string][]byte{docsGate: clean}})
	if len(w.Problems) != 0 || len(w.Receipts) != 1 || w.Receipts[0].Gate != docsGate {
		t.Errorf("a return for the one gate whose receipt is missing plans that receipt alone, got %+v", w)
	}
	r.Remove(dir + crossGate + ".json")
	w = planWrite(t, r, lint.ReceiptWriteRequest{Returns: map[string][]byte{docsGate: clean}})
	if len(w.Problems) != 1 || !strings.Contains(w.Problems[0].Message, "no return for "+crossGate) {
		t.Errorf("a gate with neither a return nor a receipt is a problem, got %+v", w.Problems)
	}

	// The gate reads the working tree's manifest: an uncommitted edit makes
	// the hash the writer computed from HEAD one the gate refuses, so what
	// was written is taken back.
	w = planWrite(t, r, lint.ReceiptWriteRequest{Returns: bothReturns(clean, clean)})
	r.Write(".abcd/development/release-gate/manifest.json", `{"schemaVersion":2,"detector":"edited"}`+"\n")
	done, err := lint.WriteReceipts(r.Root(), w)
	if err != nil || done.Written || len(done.Problems) == 0 {
		t.Fatalf("a receipt the gate refuses must not be kept, got %+v, %v", done, err)
	}
	if exists(t, r, dir+docsGate+".json") || exists(t, r, dir+crossGate+".json") {
		t.Error("a refused write must leave no receipt behind")
	}
}

func TestPlanReceiptWriteRefusesInputItCannotStandOn(t *testing.T) {
	r, roll := releaseFixture(t)
	clean := writeReturn(`[]`)
	cases := map[string]lint.ReceiptWriteRequest{
		"no return":            {Returns: map[string][]byte{}},
		"an extra return":      {Returns: map[string][]byte{docsGate: clean, crossGate: clean, "other": clean}},
		"a floating judge":     {Returns: bothReturns(clean, []byte(strings.Replace(string(clean), "claude-opus-4-8", "opus", 1)))},
		"a repeated key":       {Returns: bothReturns(clean, []byte(`{"tier":"full",`+string(clean)[1:]))},
		"an unknown field":     {Returns: bothReturns(clean, []byte(`{"verdict":"PROMOTE",`+string(clean)[1:]))},
		"trailing data":        {Returns: bothReturns(clean, append(append([]byte{}, clean...), []byte(` {}`)...))},
		"no findings list":     {Returns: bothReturns(clean, []byte(`{"schema_version":1,"judge_model":"claude-opus-4-8","tier":"full"}`))},
		"a free disposition":   {Returns: bothReturns(clean, writeReturn(`[{"category":"c","where":"a","summary":"b","disposition":"accepted"}]`))},
		"a control character":  {Returns: bothReturns(clean, writeReturn(`[{"category":"c","where":"a\u001b[2J","summary":"b","disposition":"fixed"}]`))},
		"a fix with no read":   {Returns: bothReturns(clean, clean), Fixes: []string{roll}},
		"a read that is short": {Returns: bothReturns(clean, clean), Read: roll[:12]},
	}
	for name, req := range cases {
		req.Now = writeNow
		if _, err := lint.PlanReceiptWrite(r.Root(), req, carryCutOutputs); err == nil {
			t.Errorf("%s: want a refusal, got none", name)
		}
	}

	// HEAD whose release is already tagged is no roll.
	r.Git("tag", "v1.0.0")
	if _, err := lint.PlanReceiptWrite(r.Root(), lint.ReceiptWriteRequest{Returns: bothReturns(clean, clean), Now: writeNow}, carryCutOutputs); err == nil ||
		!strings.Contains(err.Error(), "already tagged") {
		t.Errorf("a tagged release is no roll, got %v", err)
	}
}

func TestReceiptReturnExamplePassesItsCheck(t *testing.T) {
	if err := lint.CheckReceiptReturn([]byte(lint.ReceiptReturnExample)); err != nil {
		t.Fatalf("the example return must pass its check: %v", err)
	}
	var v map[string]any
	if err := json.Unmarshal([]byte(lint.ReceiptReturnExample), &v); err != nil {
		t.Fatal(err)
	}
}
