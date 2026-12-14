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

// A write for one gate is held only to what that gate reads: a later commit
// that changes a path only the other gate reads does not refuse it, and a fix
// named for one gate is that gate's alone.
func TestWriteReceiptsHoldsOnlyTheWrittenGatesToChangesSinceTheRead(t *testing.T) {
	r, read := carryFixture(t)
	for _, g := range []string{docsGate, crossGate} {
		r.Remove(".abcd/work/reviews/" + read + "/" + g + ".json")
	}
	brief := advance(t, r, ".abcd/development/brief/04-surfaces/01-a.md")
	fix := advance(t, r, "docs/guide.md")
	r.Write(".abcd/work/reviews/"+fix+"/"+crossGate+".json", promote(crossGate, fix))
	docsOnly := map[string][]byte{docsGate: writeReturn(`[]`)}

	w := planWrite(t, r, lint.ReceiptWriteRequest{Returns: docsOnly, Read: read, Fixes: []string{fix}})
	if len(w.Problems) != 0 {
		t.Fatalf("a brief change only the cross-check reads must not refuse the docs write, got %+v", w.Problems)
	}
	w = planWrite(t, r, lint.ReceiptWriteRequest{Returns: docsOnly, Read: read, Fixes: []string{docsGate + "=" + fix}})
	if len(w.Problems) != 0 || len(w.Fixes[docsGate]) != 1 {
		t.Fatalf("a fix named for the docs gate covers it, got %+v", w)
	}
	if _, err := lint.PlanReceiptWrite(r.Root(), lint.ReceiptWriteRequest{Returns: docsOnly, Read: read,
		Fixes: []string{crossGate + "=" + fix}, Now: writeNow}, carryCutOutputs); err == nil {
		t.Error("a fix named for a gate this run does not write must refuse")
	}

	r.Remove(".abcd/work/reviews/" + fix + "/" + crossGate + ".json")
	both := bothReturns(writeReturn(`[]`), writeReturn(`[]`))
	w = planWrite(t, r, lint.ReceiptWriteRequest{Returns: both, Read: read, Fixes: []string{fix}})
	if len(w.Problems) != 1 || w.Problems[0].Gate != crossGate || !strings.Contains(w.Problems[0].Message, "commit "+brief) {
		t.Fatalf("the cross-check reads the brief change no fix names for it, got %+v", w.Problems)
	}
	w = planWrite(t, r, lint.ReceiptWriteRequest{Returns: both, Read: read, Fixes: []string{fix, crossGate + "=" + brief}})
	if len(w.Problems) != 0 {
		t.Fatalf("the brief change named for the cross-check covers it, got %+v", w.Problems)
	}
	var docs, cross map[string]any
	for _, p := range w.Receipts {
		var m map[string]any
		if err := json.Unmarshal(p.Content, &m); err != nil {
			t.Fatal(err)
		}
		if p.Gate == docsGate {
			docs = m
		} else {
			cross = m
		}
	}
	if f, _ := docs["fixCommits"].([]any); len(f) != 1 || f[0] != fix {
		t.Errorf("the docs receipt names only its own fixes, got %v", docs["fixCommits"])
	}
	if f, _ := cross["fixCommits"].([]any); len(f) != 2 {
		t.Errorf("the cross-check receipt names both of its fixes, got %v", cross["fixCommits"])
	}
}

// promptManifest is a release-gate manifest pinning a prompt, whose
// promptHash is computed by the definition or given.
func promptManifest(promptHash string) string {
	m := map[string]any{
		"schemaVersion": 2, "detector": crossGate,
		"prompt":     map[string]string{"context": "the context", "directionA": "direction A", "directionB": "direction B"},
		"promptHash": promptHash,
	}
	b, _ := json.Marshal(m)
	return string(b) + "\n"
}

// promptFixture is releaseFixture with a manifest that pins a prompt.
func promptFixture(t *testing.T, manifest string) (*gittest.Repo, string) {
	t.Helper()
	r := gittest.NewRepo(t)
	r.Write(lint.ReleaseWorkflowPath, armedWorkflow)
	r.Write(".abcd/record-lint.json", minimalRecordLintConfig)
	r.Write("CHANGELOG.md", "## [Unreleased]\n")
	r.Write(".abcd/development/release-gate/manifest.json", manifest)
	r.Commit("base")
	r.Git("switch", "-c", "release")
	r.Write("CHANGELOG.md", "## [Unreleased]\n\n## [1.0.0] - 2026-01-01\n")
	r.Commit("roll (content)")
	return r, r.Git("rev-parse", "HEAD")
}

func TestWriteReceiptsPinsTheCrossChecksPromptHash(t *testing.T) {
	want := lint.ReleaseGatePromptHashForTest("the context", "direction A", "direction B")
	r, _ := promptFixture(t, promptManifest(want))
	w := planWrite(t, r, lint.ReceiptWriteRequest{Returns: bothReturns(writeReturn(`[]`), writeReturn(`[]`))})
	if len(w.Problems) != 0 {
		t.Fatalf("a clean plan, got %+v", w.Problems)
	}
	for _, p := range w.Receipts {
		var m struct {
			Policy struct {
				PromptHash string `json:"promptHash"`
			} `json:"policy"`
		}
		if err := json.Unmarshal(p.Content, &m); err != nil {
			t.Fatal(err)
		}
		expect := "sha256:host-run-agent-harness-review-no-pinned-prompt"
		if p.Gate == crossGate {
			expect = want
		}
		if m.Policy.PromptHash != expect {
			t.Errorf("%s receipt promptHash = %q, want %q", p.Gate, m.Policy.PromptHash, expect)
		}
	}
	done, err := lint.WriteReceipts(r.Root(), w)
	if err != nil || !done.Written {
		t.Fatalf("the gate must admit the receipts, got %+v, %v", done, err)
	}

	bad, _ := promptFixture(t, promptManifest("sha256:0000"))
	if _, err := lint.PlanReceiptWrite(bad.Root(), lint.ReceiptWriteRequest{
		Returns: bothReturns(writeReturn(`[]`), writeReturn(`[]`)), Now: writeNow}, carryCutOutputs); err == nil ||
		!strings.Contains(err.Error(), "promptHash") {
		t.Errorf("a manifest whose promptHash its prompt does not hash to must refuse, got %v", err)
	}
}

func TestPlanReceiptWriteRefusesAReadOrFixOffTheReleaseLine(t *testing.T) {
	r, roll := releaseFixture(t)
	base := r.Git("rev-parse", "HEAD~1")
	r.Git("switch", "-q", "-c", "side", base)
	r.Write("side.txt", "a side commit\n")
	r.Commit("side")
	side := r.Git("rev-parse", "HEAD")
	r.Git("switch", "-q", "release")
	head := advance(t, r, "internal/a/a.go")
	clean := bothReturns(writeReturn(`[]`), writeReturn(`[]`))
	cases := map[string]struct {
		req  lint.ReceiptWriteRequest
		want string
	}{
		"a read naming no commit":          {lint.ReceiptWriteRequest{Returns: clean, Read: strings.Repeat("0", 40)}, "names no commit"},
		"a read off the first-parent line": {lint.ReceiptWriteRequest{Returns: clean, Read: side}, "first-parent line"},
		"a fix before the read commit":     {lint.ReceiptWriteRequest{Returns: clean, Read: roll, Fixes: []string{base}}, "not a commit between"},
	}
	for name, c := range cases {
		c.req.Now = writeNow
		if _, err := lint.PlanReceiptWrite(r.Root(), c.req, carryCutOutputs); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: want a refusal saying %q, got %v", name, c.want, err)
		}
	}
	if w := planWrite(t, r, lint.ReceiptWriteRequest{Returns: clean, Read: roll, Fixes: []string{head}}); len(w.Problems) != 0 {
		t.Errorf("the same read with its fix named is clean, got %+v", w.Problems)
	}
}

func TestCheckReceiptReturnRefusesHiddenRunesAndEchoesShort(t *testing.T) {
	for name, raw := range map[string]string{
		"a bidi override":    `{"schema_version":1,"judge_model":"claude-opus-4-8","tier":"full","findings":[{"category":"c","where":"a\u202eb","summary":"s","disposition":"fixed"}]}`,
		"a zero-width space": `{"schema_version":1,"judge_model":"claude-opus-4-8","tier":"full","findings":[{"category":"c","where":"a","summary":"s\u200b","disposition":"fixed"}]}`,
		"a line separator":   `{"schema_version":1,"judge_model":"claude-opus-4-8","tier":"full","provenance":"a\u2028b","findings":[]}`,
	} {
		if err := lint.CheckReceiptReturn([]byte(raw)); err == nil {
			t.Errorf("%s: want a refusal", name)
		}
	}
	long := strings.Repeat("x", 5000)
	for name, raw := range map[string]string{
		"tier":        `{"schema_version":1,"judge_model":"claude-opus-4-8","tier":"` + long + `","findings":[]}`,
		"disposition": `{"schema_version":1,"judge_model":"claude-opus-4-8","tier":"full","findings":[{"category":"c","where":"a","summary":"s","disposition":"` + long + `"}]}`,
		"record":      `{"schema_version":1,"judge_model":"claude-opus-4-8","tier":"full","findings":[{"category":"c","where":"a","summary":"s","disposition":"deferred","record":"` + long + `"}]}`,
		"category":    `{"schema_version":1,"judge_model":"claude-opus-4-8","tier":"full","findings":[{"category":"` + long + `","where":"a","summary":"s","disposition":"fixed"}]}`,
	} {
		err := lint.CheckReceiptReturn([]byte(raw))
		if err == nil || len(err.Error()) > 400 || !strings.Contains(err.Error(), "...") {
			t.Errorf("a long %s must refuse with a short, clipped echo, got %d bytes: %.120v", name, len(fmtLen(err)), err)
		}
	}
}

func fmtLen(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// TestCheckReceiptReturnRefusesEveryInvisibleRune holds returnText to every
// rune that draws nothing or changes how its neighbours draw: the format
// controls, the variation selectors, the deprecated format range, the other
// default-ignorable code points (the Hangul fillers, the Khmer inherent
// vowels, U+FFF0-U+FFF8, the unassigned tag and selector block up to
// U+E0FFF), the braille blank and the object replacement character, with
// U+00AD and a tag character, which termsafe.IsHidden already lists, as
// pins. Each is written as an escape so a reader sees what is held.
func TestCheckReceiptReturnRefusesEveryInvisibleRune(t *testing.T) {
	for _, r := range []rune{
		'\uFE00', '\uFE0F', '\U000E0100', '\U000E01EF',
		'\u2065', '\u206A', '\u206F',
		'\u115F', '\u1160', '\u3164', '\uFFA0',
		'\uFFFC', '\u00AD', '\U000E0041',
		'\u17B4', '\u17B5', '\uFFF0', '\uFFF8',
		'\U000E0080', '\U000E00FF', '\U000E01F0', '\U000E0FFF',
		'\u2800',
	} {
		raw := `{"schema_version":1,"judge_model":"claude-opus-4-8","tier":"full","findings":[{"category":"c","where":"a` + string(r) + `b","summary":"s","disposition":"fixed"}]}`
		if err := lint.CheckReceiptReturn([]byte(raw)); err == nil {
			t.Errorf("%U: want a refusal", r)
		}
	}
}

// TestCheckReceiptReturnClipsAnUnknownKey holds the strict decode's refusal
// to a short echo: a return's key names are untrusted, and one of any length
// must not reach the terminal whole.
func TestCheckReceiptReturnClipsAnUnknownKey(t *testing.T) {
	long := strings.Repeat("k", 5000)
	for name, raw := range map[string]string{
		"an unknown key": `{"schema_version":1,"judge_model":"claude-opus-4-8","tier":"full","findings":[],"` + long + `":1}`,
		"a repeated key": `{"schema_version":1,"judge_model":"claude-opus-4-8","tier":"full","findings":[],"` + long + `":1,"` + long + `":1}`,
	} {
		err := lint.CheckReceiptReturn([]byte(raw))
		if err == nil || len(err.Error()) > 400 || !strings.Contains(err.Error(), "...") {
			t.Errorf("%s of 5000 bytes must refuse with a short, clipped echo, got %d bytes: %.120v", name, len(fmtLen(err)), err)
		}
	}
}
