package intent

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/decisions"
	"github.com/intentdriven/abcd/internal/core/spec"
)

// The check's name and the reconciliation marker as the record and the
// refusal spell them; keptcite_rework_test.go holds them to the package's.
const (
	keptCheckName = "kept_decisions"
	keptMark      = " (kept)"
)

// keptDecision writes a decision record answered with verdict ("" for one
// never reviewed) and returns its id.
func keptDecision(t *testing.T, root, id, verdict string) string {
	t.Helper()
	mark := ""
	if verdict != "" {
		mark = "reviewed_by: \"Ada Example\"\nreviewed_at: 2026-12-17T09:00:00Z\nverdict: " + verdict + "\n"
	}
	writeFile(t, root, decisions.RelDir+"/"+id+"-lift-the-refusal.md",
		"---\nid: "+id+"\nslug: lift-the-refusal\ndate: 2026-12-17\ndoor: one-way\nheld_for: facilitator\n"+mark+"---\n2026-12-17 — Lift the refusal of a runner route to any provider.\n")
	return id
}

// citingIntent is plannedLinked with a second criterion and a decisions log
// that each cite dcn as written.
func citingIntent(id, specID, criterionCite, logCite string) string {
	base := plannedLinked(id, "alpha", specID)
	base = strings.Replace(base, "- ok\n", "- ok\n- **Given** a runner, **when** it reaches any provider, **then** it runs ("+criterionCite+").\n", 1)
	return base + "\n## Decisions\n\n- " + logCite + ": the refusal is lifted.\n"
}

// TestKeptDecisionWithholdsReadinessAndTheBuild is iss-2612162232239900: an
// intent whose criterion and decisions log cite a decision the person kept is
// NOT READY, its kept_decisions row naming the decision, the criterion by its
// number and the section, and the build's start row says the same. Writing
// every mention as `<id> (kept)` reconciles it and readiness passes; a
// decision accepted, or never reviewed, withholds nothing.
func TestKeptDecisionWithholdsReadinessAndTheBuild(t *testing.T) {
	const dcn = "dcn-2612170000000001"
	for _, c := range []struct {
		name, verdict string
		wantReady     bool
	}{
		{"kept", "kept", false},
		{"accepted", "accepted", true},
		{"not reviewed", "", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			keptDecision(t, root, dcn, c.verdict)
			writeFile(t, root, plannedDir+"/itd-10-alpha.md", citingIntent("itd-10", "spc-1", dcn, dcn))
			writeFile(t, root, specsOpen+"/spc-1-alpha.md", specNaming("spc-1", "alpha", "itd-10"))

			res, err := ReadyWithQuestions(root, "itd-10")
			if err != nil {
				t.Fatal(err)
			}
			k := checkByName(t, res, keptCheckName)
			if res.Ready != c.wantReady || k.OK != c.wantReady {
				t.Fatalf("Ready=%v kept_decisions=%+v, want ready %v", res.Ready, k, c.wantReady)
			}
			if c.wantReady {
				return
			}
			for _, want := range []string{dcn, "criterion 2", "## Decisions", "abcd intent ready itd-10"} {
				if !strings.Contains(k.Detail+k.Remedy, want) {
					t.Errorf("the row does not name %q: %+v", want, k)
				}
			}
			plain, err := Ready(root, "itd-10")
			if err != nil {
				t.Fatal(err)
			}
			corpus, err := Load(root)
			if err != nil {
				t.Fatal(err)
			}
			store, err := spec.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			start, err := StartChecksIn(root, corpus, store, plain)
			if err != nil {
				t.Fatal(err)
			}
			if start.OK() {
				t.Fatal("the build would start a plan that still relies on a kept decision")
			}
			last := start.Rows[len(start.Rows)-1]
			if last.Name != keptCheckName || last.OK || last.Detail != k.Detail {
				t.Fatalf("the build's row %+v disagrees with the verb's %+v", last, k)
			}

			// Half reconciled: the criterion struck of it, the log still citing it.
			writeFile(t, root, plannedDir+"/itd-10-alpha.md", citingIntent("itd-10", "spc-1", "no decision", dcn))
			if res, _ := ReadyWithQuestions(root, "itd-10"); res.Ready || strings.Contains(checkByName(t, res, keptCheckName).Detail, "criterion") {
				t.Fatalf("a plan whose log still cites the kept decision: %+v", checkByName(t, res, keptCheckName))
			}
			// Reconciled: every mention marked kept.
			writeFile(t, root, plannedDir+"/itd-10-alpha.md", citingIntent("itd-10", "spc-1", "no decision", dcn+keptMark))
			if res, _ := ReadyWithQuestions(root, "itd-10"); !res.Ready {
				t.Fatalf("a reconciled plan is still withheld: %+v", checkByName(t, res, keptCheckName))
			}
			// The spec citing it as in force withholds it again.
			writeFile(t, root, specsOpen+"/spc-1-alpha.md", specNaming("spc-1", "alpha", "itd-10")+"\n## Steps\n\n1. Lift the refusal ("+dcn+").\n")
			res, err = ReadyWithQuestions(root, "itd-10")
			if err != nil {
				t.Fatal(err)
			}
			if k := checkByName(t, res, keptCheckName); k.OK || !strings.Contains(k.Detail, "spc-1") {
				t.Fatalf("a spec citing the kept decision: %+v", k)
			}
		})
	}
}
