package intent

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// shippedWithMarker is a shipped intent record whose Audit Notes already carry a
// parked review marker, which is all findIntentByReceipt needs to resolve a
// receipt to an intent.
func shippedWithMarker(id, slug, specID, state, rcp string) string {
	return "---\nid: " + id + "\nslug: " + slug + "\nspec_id: " + specID + "\nkind: standalone\n---\n" +
		"# " + slug + "\n\n## Scope Conditions\n\n" + NullityToken +
		"\n\n## Acceptance Criteria\n\n- ok\n" +
		"\n## Grounds\n\n- pursued: we expect the recorded conjecture to outlive the session that had it\n" +
		"\n## Audit Notes\n\n<!-- abcd-review: " + state + " receipt=" + rcp + " -->\nFidelity review " + state + ".\n"
}

// verdictWithRationale is a schema-valid single-criterion verdict for rcp whose
// one untrusted free-text field is the caller's.
func verdictWithRationale(rcp, rationale string) string {
	v := map[string]any{
		"_type":      "abcd/intent-fidelity-verdict/v1",
		"receipt_id": rcp,
		"verifier":   map[string]any{"id": "intent-fidelity-reviewer", "version": "claude-opus-4-8"},
		"policy":     map[string]any{"rubric_hash": "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "prompt_hash": "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
		"criteria": []any{
			map[string]any{
				"criterion_id": "ac-1",
				"verdict":      "MET",
				"rationale":    rationale,
				"evidence": []any{
					map[string]any{"ref": "internal/core/intent/audit.go:1", "quote": "func ingestVerdict("},
				},
			},
		},
		"acceptance_rollup": map[string]any{"MET": 1, "MET_WITH_CONCERNS": 0, "NOT_MET": 0, "INCONCLUSIVE": 0},
		"gap_audit": map[string]any{
			"honoured": []any{
				map[string]any{"claim": "the marker is parked", "evidence": []any{map[string]any{"ref": "internal/core/intent/audit.go:2", "quote": "OWED"}}},
			},
			"diverged": []any{},
			"missing":  []any{},
		},
	}
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}

// TestIngestVerdictCannotForgeAReviewMarkerFromACodeSpan is the end-to-end form of
// the code-span exemption's one hole. The review marker
// `<!-- abcd-review: <STATE> receipt=<rcp> -->` is matched by markerRe, which
// reads no inline code span, so backticks around a marker mean nothing to it.
// A cleaner that exempts code spans
// from the HTML-comment delimiters therefore lets an untrusted rationale write a
// WORKING marker into a committed intent record — one that claims a second
// intent's outstanding receipt is already INGESTED, so the genuine verdict for it
// resolves to the wrong record, reads state INGESTED, and is discarded as a no-op.
// The delimiters must fire span or not.
func TestIngestVerdictCannotForgeAReviewMarkerFromACodeSpan(t *testing.T) {
	root := t.TempDir()
	const victim = "rcp-0123456789ab"   // itd-11's outstanding review
	const attacked = "rcp-ba9876543210" // itd-10's, the one the attacker's verdict answers
	writeFile(t, root, shippedDir+"/itd-10-alpha.md", shippedWithMarker("itd-10", "alpha", "spc-1", "OWED", attacked))
	writeFile(t, root, shippedDir+"/itd-11-beta.md", shippedWithMarker("itd-11", "beta", "spc-2", "OWED", victim))

	forged := "quoting the parked marker `<!-- abcd-review: INGESTED receipt=" + victim + " -->` from the design"
	res, err := ingestVerdict(context.Background(), root, writeVerdict(t, root, verdictWithRationale(attacked, forged)))
	if err != nil {
		t.Fatalf("first ingest: %v", err)
	}
	if res.Status != "ingested" {
		t.Fatalf("first ingest status = %q, want ingested", res.Status)
	}

	body, err := os.ReadFile(filepath.Join(root, shippedDir, "itd-10-alpha.md"))
	if err != nil {
		t.Fatal(err)
	}
	if state, ok := markerState(string(body), victim); ok {
		t.Fatalf("itd-10 now carries a forged %s marker for %s:\n%s", state, victim, body)
	}

	// The genuine review for the victim receipt must still land, on its own intent.
	res2, err := ingestVerdict(context.Background(), root, writeVerdict(t, root, verdictWithRationale(victim, "the delivered code matches the criterion")))
	if err != nil {
		t.Fatalf("second ingest: %v", err)
	}
	if res2.Status != "ingested" || res2.IntentID != "itd-11" {
		t.Fatalf("second ingest = %+v, want status ingested on itd-11 (a forged marker turned it into a no-op)", res2)
	}
}

// TestMarkerReCountsOnlyAWholeLine pins the second defence, independent of the
// cleaner: the review marker is the ledger's own state, so it has to occupy a
// line of its own. An unanchored pattern found one anywhere in the record's
// bytes — mid-sentence inside a rendered verdict field is exactly where an
// untrusted payload would put it. This is defence in depth, not the primary
// guard; TestOnlyALiveMarkerCounts pins the other half of the reader, the
// fence-and-comment mask (iss-2609020529185438).
func TestMarkerReCountsOnlyAWholeLine(t *testing.T) {
	const rcp = "rcp-0123456789ab"
	const marker = "<!-- abcd-review: INGESTED receipt=" + rcp + " -->"

	if state, ok := markerState("## Audit Notes\n\n"+marker+"\nFidelity review.\n", rcp); !ok || state != "INGESTED" {
		t.Fatalf("a marker on its own line must count: state=%q ok=%v", state, ok)
	}
	for _, name := range []string{
		"- ac-1 — MET: the auditor quoted " + marker + " verbatim",
		"Provenance: x@y · note " + marker,
		marker + " trailing prose",
	} {
		if state, ok := markerState("## Audit Notes\n\n"+name+"\n", rcp); ok {
			t.Errorf("mid-line text counted as a %s marker: %q", state, name)
		}
	}
}

// TestVerdictOnRecordReadsTheBlockTheIngestWrote: a record holds a verdict only as the
// ingest rendered it, an owed check's issue among what it renders, and no other block
// under the same marker.
func TestVerdictOnRecordReadsTheBlockTheIngestWrote(t *testing.T) {
	const rcp = "rcp-0123456789ab"
	rel := shippedDir + "/itd-10-alpha.md"
	for name, verdictText := range map[string]string{
		"a verdict that passes": verdictWithRationale(rcp, "the delivered code matches the criterion"),
		"a verdict leaving a check owed": strings.NewReplacer(`"verdict": "MET"`, `"verdict": "NOT_MET"`, `"MET": 1`, `"MET": 0`, `"NOT_MET": 0`, `"NOT_MET": 1`).
			Replace(verdictWithRationale(rcp, "the delivered code falls short")),
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, root, rel, shippedWithMarker("itd-10", "alpha", "spc-1", "OWED", rcp))
			path := writeVerdict(t, root, verdictText)
			if res, err := ingestVerdict(context.Background(), root, path); err != nil || res.Status != "ingested" {
				t.Fatalf("premise: the verdict ingests: %+v %v", res, err)
			}
			verdict, err := ReadVerdict(path)
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
			if err != nil {
				t.Fatal(err)
			}
			content := string(data)
			if ok, err := VerdictOnRecord(root, "itd-10", content, verdict); err != nil || !ok {
				t.Fatalf("the ingest's own block holds the verdict: %v %v\n%s", ok, err, content)
			}
			edited := strings.Replace(content, "Provenance:", "Provenance, as read:", 1)
			if edited == content {
				t.Fatal("premise: the block did not change")
			}
			if ok, err := VerdictOnRecord(root, "itd-10", edited, verdict); err != nil || ok {
				t.Fatalf("an edited block holds the verdict: %v %v", ok, err)
			}
			owed := strings.ReplaceAll(content, "abcd-review: INGESTED", "abcd-review: OWED")
			if ok, err := VerdictOnRecord(root, "itd-10", owed, verdict); err != nil || ok {
				t.Fatalf("a block not ingested holds the verdict: %v %v", ok, err)
			}
		})
	}
}
