package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// intent_audit_conditions_test.go is spc-59's wiring proof: the scope-condition
// disposition surface is reachable through the front door
// (`abcd intent audit ingest --verdict-json`) and the per-disposition split it
// returns is rendered, not merely computed.

const auditConditionID = "cond-2608300000000009"

// conditionedIntent is a shipped intent carrying one identified scope condition.
const conditionedIntent = "---\nid: itd-10\nslug: alpha\nspec_id: spc-1\nkind: standalone\n---\n" +
	"# alpha\n\n## Scope Conditions\n\n" +
	"- holds below 10k records <!-- cond: " + auditConditionID + " -->\n\n" +
	"## Acceptance Criteria\n\n- the ship move parks an OWED stub\n\n## Audit Notes\n"

// conditionedVerdict is a schema-valid verdict disposing the one condition.
func conditionedVerdict(receiptID string) string {
	return `{
  "_type": "abcd/intent-fidelity-verdict/v1",
  "receipt_id": "` + receiptID + `",
  "verifier": {"id": "intent-auditor", "version": "test"},
  "policy": {"rubric_hash": "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "prompt_hash": "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
  "input_attestations": [],
  "criteria": [
    {"criterion_id": "ac-1", "verdict": "MET", "rationale": "the stub is parked",
     "evidence": [{"ref": "internal/core/intent/audit.go:230", "quote": "owedBlock"}]}
  ],
  "acceptance_rollup": {"MET": 1, "MET_WITH_CONCERNS": 0, "NOT_MET": 0, "INCONCLUSIVE": 0},
  "gap_audit": {"honoured": [], "diverged": [], "missing": []},
  "scope_conditions": [
    {"condition_id": "` + auditConditionID + `", "disposition": "narrowed",
     "rationale": "the delivered index is bounded tighter than the design assumed",
     "narrowing": "holds below 2k records, not 10k",
     "evidence": [{"ref": "internal/core/intent/audit.go:400", "quote": "validateVerdict"}]}
  ]
}`
}

// conditionedRepo stages a shipped intent carrying one identified scope
// condition, chdirs into it, emits its audit receipt through the CLI, and
// returns the repo root with the staged verdict's path.
func conditionedRepo(t *testing.T) (root, verdictPath string) {
	t.Helper()
	root = intentTestRepo(t)
	shipped := filepath.Join(root, ".abcd", "development", "intents", "shipped")
	if err := os.MkdirAll(shipped, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shipped, "itd-10-alpha.md"), []byte(conditionedIntent), 0o644); err != nil {
		t.Fatal(err)
	}
	var emitted struct {
		ReceiptID   string `json:"receipt_id"`
		RequestPath string `json:"request_path"`
	}
	if err := json.Unmarshal(runCLI(t, "intent", "audit", "itd-10", "--json"), &emitted); err != nil {
		t.Fatalf("intent audit output not JSON: %v", err)
	}
	if emitted.ReceiptID == "" {
		t.Fatal("intent audit emitted no receipt id")
	}
	payload := echoRequestPolicy(t, root, emitted.RequestPath, conditionedVerdict(emitted.ReceiptID))
	return root, writeVerdict(t, payload)
}

// echoRequestPolicy takes the two policy hashes out of the request the front door
// just emitted and puts them in the verdict, which is the whole loop
// iss-2609100505140261 was missing: the host issues the provenance, the auditor
// echoes it, and the ingest recomputes and checks it. Reading them from the
// request is how a real auditor gets them, so this doubles as the wiring proof
// that `intent audit` states them at all.
func echoRequestPolicy(t *testing.T, root, requestRel, payload string) string {
	t.Helper()
	if requestRel == "" {
		t.Fatal("intent audit reported no request path, so the auditor has no provenance to echo")
	}
	rb, err := os.ReadFile(filepath.Join(root, requestRel))
	if err != nil {
		t.Fatalf("reading the emitted request %s: %v", requestRel, err)
	}
	var n int
	for _, ln := range strings.Split(string(rb), "\n") {
		for _, f := range []struct{ prefix, placeholder string }{
			{"- rubric_hash: ", "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
			{"- prompt_hash: ", "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
		} {
			if v, ok := strings.CutPrefix(ln, f.prefix); ok {
				payload = strings.Replace(payload, f.placeholder, strings.TrimSpace(v), 1)
				n++
			}
		}
	}
	if n != 2 {
		t.Fatalf("the emitted request states %d of the 2 policy hashes an auditor must echo:\n%s", n, rb)
	}
	return payload
}

// TestIntentAuditIngestReportsTheDispositionSplit is the machine surface: the
// ingest result carries the per-disposition split, and the record carries the
// keyed disposition with its stated narrowing.
func TestIntentAuditIngestReportsTheDispositionSplit(t *testing.T) {
	root, vp := conditionedRepo(t)

	var res struct {
		Status     string `json:"status"`
		Conditions int    `json:"conditions"`
		Narrowed   int    `json:"narrowed"`
		Survived   int    `json:"survived"`
	}
	if err := json.Unmarshal(runCLI(t, "intent", "audit", "ingest", "--verdict-json", vp, "--json"), &res); err != nil {
		t.Fatalf("ingest output not JSON: %v", err)
	}
	if res.Status != "ingested" || res.Conditions != 1 || res.Narrowed != 1 || res.Survived != 0 {
		t.Fatalf("ingest result = %+v, want one narrowed condition ingested", res)
	}

	body, err := os.ReadFile(filepath.Join(root, ".abcd", "development", "intents", "shipped", "itd-10-alpha.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), auditConditionID+" — narrowed") ||
		!strings.Contains(string(body), "narrowing: holds below 2k records, not 10k") {
		t.Fatalf("the record must carry the keyed disposition and its stated narrowing:\n%s", body)
	}
}

// TestIntentAuditIngestRendersTheDispositionSplit is the human surface: the
// split is reported in the text render too, not only in --json.
func TestIntentAuditIngestRendersTheDispositionSplit(t *testing.T) {
	_, vp := conditionedRepo(t)
	text := string(runCLI(t, "intent", "audit", "ingest", "--verdict-json", vp))
	if !strings.Contains(text, "scope conditions 1: survived 0 · narrowed 1 · falsified 0 · untested 0") {
		t.Fatalf("the human render must report the disposition split:\n%s", text)
	}
}

// TestIntentAuditReingestReportsTheReplacement is the front door for a re-ingest
// for the same receipt: a payload that renders differently replaces the ingested
// verdict and says so, and the identical payload again is a noop.
func TestIntentAuditReingestReportsTheReplacement(t *testing.T) {
	root, vp := conditionedRepo(t)
	runCLI(t, "intent", "audit", "ingest", "--verdict-json", vp)
	raw, err := os.ReadFile(vp)
	if err != nil {
		t.Fatal(err)
	}
	changed := writeVerdict(t, strings.Replace(string(raw), "bounded tighter than the design assumed",
		"bounded tighter than the design assumed, weighed again", 1))
	text := string(runCLI(t, "intent", "audit", "ingest", "--verdict-json", changed))
	if !strings.Contains(text, "— ingested") || !strings.Contains(text, "replaced the verdict already ingested") {
		t.Fatalf("re-ingest render does not report the replacement:\n%s", text)
	}
	body, err := os.ReadFile(filepath.Join(root, ".abcd", "development", "intents", "shipped", "itd-10-alpha.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(body), "abcd-review: INGESTED") != 1 || !strings.Contains(string(body), "weighed again") {
		t.Fatalf("the record must carry the one replaced verdict:\n%s", body)
	}
	if text := string(runCLI(t, "intent", "audit", "ingest", "--verdict-json", changed)); !strings.Contains(text, "— noop") {
		t.Fatalf("an identical re-ingest must be a noop:\n%s", text)
	}
}

// TestIntentAuditDeadLetterRendersTheUntestedSplit: a quarantined verdict
// records every scope condition untested, and the JSON result reports that
// split; the human render reports it too, so the reader of either surface
// learns the conditions stand untested (iss-2608300927241768).
func TestIntentAuditDeadLetterRendersTheUntestedSplit(t *testing.T) {
	_, vp := conditionedRepo(t)
	body, err := os.ReadFile(vp)
	if err != nil {
		t.Fatal(err)
	}
	bad := strings.Replace(string(body), `"disposition": "narrowed"`, `"disposition": "not-a-disposition"`, 1)
	if err := os.WriteFile(vp, []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	text := string(runCLI(t, "intent", "audit", "ingest", "--verdict-json", vp))
	if !strings.Contains(text, "DEAD_LETTER") {
		t.Fatalf("an invalid disposition must dead-letter:\n%s", text)
	}
	if !strings.Contains(text, "scope conditions 1: untested 1") {
		t.Fatalf("the dead-letter render must report the untested split the JSON carries:\n%s", text)
	}
}

// TestIntentAuditIngestRefusesAnUnresolvableCitation is the front door's half of
// iss-2609231036448320: the CLI registers record-lint's prose-citation gate with
// the ingest, so a verdict whose prose cites a record that does not exist is
// refused, naming the id, with nothing written — in a repository whose
// record-lint arms the rule over the intent store.
func TestIntentAuditIngestRefusesAnUnresolvableCitation(t *testing.T) {
	root, vp := conditionedRepo(t)
	cfg := `{"roots": [".abcd/development"], "rules": {"prose_citation_resolves": {"enabled": true, "severity": "blocker",
  "record_stores": {"itd": ".abcd/development/intents"}}}}` + "\n"
	if err := os.WriteFile(filepath.Join(root, ".abcd", "record-lint.json"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(vp)
	if err != nil {
		t.Fatal(err)
	}
	const dangling = "spc-2609999999999999"
	cites := writeVerdict(t, strings.Replace(string(raw), "the stub is parked", "the stub is parked, as "+dangling+" asked", 1))
	path := filepath.Join(root, ".abcd", "development", "intents", "shipped", "itd-10-alpha.md")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out, err := runCLIErr(t, "intent", "audit", "ingest", "--verdict-json", cites)
	if err == nil || !strings.Contains(err.Error()+string(out), dangling) {
		t.Fatalf("ingest = %v\n%s\nwant a refusal naming %s", err, out, dangling)
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Fatalf("a refused ingest changed the record:\n%s", after)
	}
}

// TestIntentAuditReEmitNamesTheRequestItWrote is iss-2609190337598356 at the
// front door: a re-emit on an owed receipt says it rewrote the request, in both
// renders, and a re-emit on an ingested receipt names no request, because it
// wrote none.
func TestIntentAuditReEmitNamesTheRequestItWrote(t *testing.T) {
	root, vp := conditionedRepo(t)
	var again struct {
		Status         string `json:"status"`
		RequestPath    string `json:"request_path"`
		RequestWritten bool   `json:"request_written"`
	}
	if err := json.Unmarshal(runCLI(t, "intent", "audit", "itd-10", "--json"), &again); err != nil {
		t.Fatal(err)
	}
	if again.Status != "already_owed" || !again.RequestWritten || again.RequestPath == "" {
		t.Fatalf("an owed re-emit = %+v, want already_owed naming the request it wrote", again)
	}
	if text := string(runCLI(t, "intent", "audit", "itd-10")); !strings.Contains(text, "request rewritten: "+again.RequestPath) {
		t.Fatalf("the owed re-emit's render does not say it rewrote the request:\n%s", text)
	}

	runCLI(t, "intent", "audit", "ingest", "--verdict-json", vp)
	text := string(runCLI(t, "intent", "audit", "itd-10"))
	if !strings.Contains(text, "already_ingested") || !strings.Contains(text, "no request written: the review is ingested") ||
		strings.Contains(text, ".request.md") {
		t.Fatalf("an ingested re-emit's render must name no request:\n%s", text)
	}
	_ = root
}

// TestIntentAuditDeadLetterJSONRecordsNoVerdict is iss-2609190337545165 at the
// front door: a quarantined verdict's JSON says it recorded a quarantine,
// carries no acceptance rollup, and states the untested split the record holds.
func TestIntentAuditDeadLetterJSONRecordsNoVerdict(t *testing.T) {
	_, vp := conditionedRepo(t)
	body, err := os.ReadFile(vp)
	if err != nil {
		t.Fatal(err)
	}
	bad := strings.Replace(string(body), `"disposition": "narrowed"`, `"disposition": "not-a-disposition"`, 1)
	if err := os.WriteFile(vp, []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	var res map[string]any
	if err := json.Unmarshal(runCLI(t, "intent", "audit", "ingest", "--verdict-json", vp, "--json"), &res); err != nil {
		t.Fatal(err)
	}
	if res["status"] != "dead_letter" || res["recorded"] != "quarantine" || res["conditions_untested"] != float64(1) {
		t.Fatalf("dead-letter JSON = %v, want a recorded quarantine stating 1 condition untested", res)
	}
	for _, k := range []string{"criteria", "met", "conditions", "untested"} {
		if _, ok := res[k]; ok {
			t.Errorf("dead-letter JSON carries the rollup member %q: %v", k, res)
		}
	}
}

// TestIntentAuditIngestHelpNamesTheVerdictShape is iss-2609181121305984's other
// half: the ingest's help names where the shape it decodes is stated.
func TestIntentAuditIngestHelpNamesTheVerdictShape(t *testing.T) {
	intentTestRepo(t)
	if help := string(runCLI(t, "explain", "intent", "audit", "ingest")); !strings.Contains(help, "Verdict shape") {
		t.Fatalf("the ingest help does not say where the verdict shape is stated:\n%s", help)
	}
}
