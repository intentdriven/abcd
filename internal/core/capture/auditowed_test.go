package capture

import (
	"context"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/drainrule"
	"github.com/intentdriven/abcd/internal/core/dryrun"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/gittest"
)

// auditowed_test.go covers the ledger half of ruling DQ1c: an after-merge
// audit that fails or comes back undecided captures ONE issue carrying the
// owed check, a second one links to it, and a passing re-audit resolves it. A
// failed one links only to an issue the release gate stops for.

const aoShipped = ".abcd/development/intents/shipped/itd-10-alpha.md"

// auditOwedRepo ships itd-10 through the real close, so its Audit Notes carry
// an OWED receipt and the request the host would read, and returns the root
// and the receipt.
func auditOwedRepo(t *testing.T) (string, string) {
	t.Helper()
	r, rcp := auditOwedGitRepo(t)
	return r.Root(), rcp
}

// auditOwedGitRepo is auditOwedRepo keeping the repository, for a case that
// commits and tags it.
func auditOwedGitRepo(t *testing.T) (*gittest.Repo, string) {
	t.Helper()
	r := gittest.NewRepo(t)
	r.Write(".abcd/development/intents/planned/itd-10-alpha.md",
		"---\nid: itd-10\nslug: alpha\nspec_id: spc-1\nkind: standalone\nimpact: fix\n---\n# alpha\n\n"+
			"## Scope Conditions\n\n"+intent.NullityToken+"\n\n## Acceptance Criteria\n\n- ok\n\n"+
			"## Grounds\n\n- pursued: we expect the recorded conjecture to outlive the session that had it\n\n## Audit Notes\n")
	r.Write(".abcd/development/specs/open/spc-1-alpha.md", "---\nid: spc-1\nslug: alpha\nintent: itd-10\n---\n# alpha\n")
	r.Write(".abcd/work/issues/open/.gitkeep", "")
	r.Commit("fixture")
	res, err := intent.Reconcile(r.Root(), "spc-1", "", intent.RemainderRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if res.ReceiptID == "" {
		t.Fatal("the close must park a receipt")
	}
	return r, res.ReceiptID
}

// auditVerdict is a valid one-criterion verdict for rcp, judging ac-1 v and
// echoing the policy the request issued.
func auditVerdict(t *testing.T, root, rcp, v string) []byte {
	t.Helper()
	req, err := os.ReadFile(filepath.Join(root, ".abcd/.work.local/reviews", rcp+".request.md"))
	if err != nil {
		t.Fatal(err)
	}
	rubric := regexp.MustCompile(`(?m)^- rubric_hash: (\S+)$`).FindStringSubmatch(string(req))[1]
	prompt := regexp.MustCompile(`(?m)^- prompt_hash: (\S+)$`).FindStringSubmatch(string(req))[1]
	rollup := map[string]any{"MET": 0, "MET_WITH_CONCERNS": 0, "NOT_MET": 0, "INCONCLUSIVE": 0}
	rollup[v] = 1
	b, err := json.Marshal(map[string]any{
		"_type":      intent.VerdictType,
		"receipt_id": rcp,
		"verifier":   map[string]any{"id": "intent-auditor", "version": "claude-opus-5-5"},
		"policy":     map[string]any{"rubric_hash": rubric, "prompt_hash": prompt},
		"criteria": []any{map[string]any{
			"criterion_id": "ac-1", "verdict": v, "rationale": "judged against the delivered code",
			"evidence": []any{map[string]any{"ref": "internal/example.go:1", "quote": "package example"}},
		}},
		"acceptance_rollup": rollup,
		"gap_audit":         map[string]any{"honoured": []any{}, "diverged": []any{}, "missing": []any{}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func openIssues(t *testing.T, root string) []Issue {
	t.Helper()
	l, err := List(ListRequest{RepoRoot: root, State: StateOpen})
	if err != nil {
		t.Fatal(err)
	}
	return l.Issues
}

func TestAnUndecidedAuditCapturesOneIssueAndAPassingReAuditResolvesIt(t *testing.T) {
	root, rcp := auditOwedRepo(t)
	res, err := intent.IngestVerdictBytes(context.Background(), root, auditVerdict(t, root, rcp, "INCONCLUSIVE"))
	if err != nil {
		t.Fatalf("ingest: %v", err)
	}
	open := openIssues(t, root)
	if len(open) != 1 {
		t.Fatalf("an undecided audit captures exactly one issue, found %d", len(open))
	}
	iss := open[0]
	if res.OwedIssue != iss.ID || res.OwedIssueLinked {
		t.Fatalf("the result must name the issue filed: %+v, issue %s", res, iss.ID)
	}
	if iss.Severity != auditUndecidedSeverity || iss.Category != auditUndecidedCategory || iss.Source != "agent-finding" ||
		!contains(iss.RelatedIntents, "itd-10") || !strings.HasPrefix(iss.Remedy, "re-run the audit: ") ||
		!strings.Contains(iss.Body, "(receipt "+rcp+")") || iss.FoundAt != aoShipped {
		t.Fatalf("the captured issue = %+v", iss)
	}
	// The drain hands it back as promoted: the issue names the audited intent
	// in related_intents, so the owed check is that intent's, paid through
	// `abcd intent audit`, never by a drain alone (spc-2610161044461448 step 4).
	if v := eligibility(iss, drainrule.Baseline(), deferralAnchor{}); v.Outcome != DrainHandBack || v.Rule != RulePromoted ||
		!slices.Equal(slices.Compact(intentTokens(v.Reason)), []string{"itd-10"}) {
		t.Fatalf("the drain must hand an undecided audit's issue back to its intent: %+v", v)
	}

	// The same undecided verdict again links to the open issue.
	res2, err := intent.IngestVerdictBytes(context.Background(), root, auditVerdict(t, root, rcp, "INCONCLUSIVE"))
	if err != nil {
		t.Fatal(err)
	}
	if !res2.OwedIssueLinked || res2.OwedIssue != iss.ID || len(openIssues(t, root)) != 1 {
		t.Fatalf("a second undecided audit must link, not file a double: %+v", res2)
	}

	// A failed re-run of the same receipt does NOT link to that minor issue.
	// This case once required the same issue, which let a failed audit pass
	// the release gate: the gate stops only for a major or critical issue, so
	// the failure is filed as a major and the minor declined as its duplicate.
	res3, err := intent.IngestVerdictBytes(context.Background(), root, auditVerdict(t, root, rcp, "NOT_MET"))
	if err != nil {
		t.Fatal(err)
	}
	major := onlyMajorCarrier(t, root)
	if res3.OwedIssueLinked || res3.OwedIssue != major.ID || major.ID == iss.ID {
		t.Fatalf("a failed re-audit of an undecided receipt must file a major: %+v, open %+v", res3, major)
	}
	assertDeclinedAs(t, root, major.ID, iss.ID)

	// A passing re-run clears the flag and resolves the issue, with impact fix.
	res4, err := intent.IngestVerdictBytes(context.Background(), root, auditVerdict(t, root, rcp, "MET"))
	if err != nil {
		t.Fatal(err)
	}
	if res4.FlagCleared != major.ID || len(openIssues(t, root)) != 0 {
		t.Fatalf("a passing re-audit must resolve %s: %+v", major.ID, res4)
	}
	resolved, err := List(ListRequest{RepoRoot: root, State: StateResolved})
	if err != nil {
		t.Fatal(err)
	}
	if len(resolved.Issues) != 1 || resolved.Issues[0].ID != major.ID || resolved.Issues[0].ResolvedBy == nil ||
		resolved.Issues[0].ResolvedBy.Intent != "itd-10" {
		t.Fatalf("the resolution = %+v", resolved.Issues)
	}
	rec, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(resolved.Issues[0].Path)))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`(?m)^impact: "?fix"?$`).Match(rec) {
		t.Fatalf("the resolution must carry impact fix:\n%s", rec)
	}
	body, err := os.ReadFile(filepath.Join(root, aoShipped))
	if err != nil {
		t.Fatalf("the intent must still be shipped: %v", err)
	}
	if strings.Contains(string(body), "Audit owed (receipt") || !strings.Contains(string(body), "Audit owed flag cleared ") {
		t.Fatalf("the flag must be cleared by a dated line:\n%s", body)
	}
}

func TestAFailedAuditCapturesAMajorBugWithAFixRemedy(t *testing.T) {
	root, rcp := auditOwedRepo(t)
	if _, err := intent.IngestVerdictBytes(context.Background(), root, auditVerdict(t, root, rcp, "NOT_MET")); err != nil {
		t.Fatal(err)
	}
	open := openIssues(t, root)
	if len(open) != 1 {
		t.Fatalf("a failed audit captures exactly one issue, found %d", len(open))
	}
	iss := open[0]
	if iss.Severity != auditFailedSeverity || iss.Category != auditFailedCategory ||
		!strings.HasPrefix(iss.Remedy, "fix, then re-run the audit: ") || !strings.Contains(iss.Remedy, "ac-1 NOT_MET") {
		t.Fatalf("the captured issue = %+v", iss)
	}
	// Its remedy is real, so a drain judges it by its fields: a major issue
	// is handed back on severity under the baseline, never on the remedy.
	if v := eligibility(iss, drainrule.Baseline(), deferralAnchor{}); v.Rule == RuleRemedy {
		t.Fatalf("a failed audit's issue must not be ineligible on its remedy: %+v", v)
	}
}

// TestConcurrentFailedIngestsOfOneReceiptFileOneIssue is the reviewer's probe
// of the "link, never double" rule: the open-issue scan and the filing are one
// step under the ledger lock, so four ingests of one NOT_MET verdict racing
// each other file ONE issue and every other one links to it.
func TestConcurrentFailedIngestsOfOneReceiptFileOneIssue(t *testing.T) {
	root, rcp := auditOwedRepo(t)
	verdict := auditVerdict(t, root, rcp, "NOT_MET")
	const n = 4
	results := make([]intent.IngestVerdictResult, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i], errs[i] = intent.IngestVerdictBytes(context.Background(), root, verdict)
		}(i)
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("ingest %d: %v", i, err)
		}
	}
	open := openIssues(t, root)
	if len(open) != 1 {
		t.Fatalf("four concurrent ingests of one failed audit must file ONE issue, found %d", len(open))
	}
	filed := 0
	for i, r := range results {
		if r.OwedIssue != open[0].ID {
			t.Fatalf("ingest %d names %q, want the one open issue %s", i, r.OwedIssue, open[0].ID)
		}
		if !r.OwedIssueLinked {
			filed++
		}
	}
	if filed != 1 {
		t.Fatalf("exactly one ingest files and every other links, got %d filings: %+v", filed, results)
	}
}

// plantCarrier captures an open issue at severity that names itd-10 and rcp,
// as a lost race, a failed intent write or anyone's hand can leave one.
func plantCarrier(t *testing.T, root, rcp, id string, severity Severity) {
	t.Helper()
	if _, err := Capture(CaptureRequest{
		RepoRoot: root, ForceID: id,
		Text:     "The after-merge fidelity audit of itd-10 judged a criterion unmet\n\nThe audit of itd-10 (receipt " + rcp + ") judged ac-1 NOT_MET.\n",
		Severity: severity, Category: "bug", Source: "agent-finding",
		FoundDuring: "abcd intent audit ingest", RelatedIntents: []string{"itd-10"},
		Remedy: "fix, then re-run the audit",
	}); err != nil {
		t.Fatal(err)
	}
}

// orphanCarriers plants extra open major carriers of rcp's owed check beside
// the one the first failed ingest filed. Their ids sort after the filed one,
// so it stays the oldest.
func orphanCarriers(t *testing.T, root, rcp string, ids ...string) {
	t.Helper()
	for _, id := range ids {
		plantCarrier(t, root, rcp, id, SeverityMajor)
	}
}

func TestAFailedIngestLinksTheOldestCarrierAndDeclinesTheOthersAsDuplicates(t *testing.T) {
	root, rcp := auditOwedRepo(t)
	first, err := intent.IngestVerdictBytes(context.Background(), root, auditVerdict(t, root, rcp, "NOT_MET"))
	if err != nil {
		t.Fatal(err)
	}
	orphanCarriers(t, root, rcp, "iss-9912312359590001", "iss-9912312359590002")
	res, err := intent.IngestVerdictBytes(context.Background(), root, auditVerdict(t, root, rcp, "NOT_MET"))
	if err != nil {
		t.Fatal(err)
	}
	open := openIssues(t, root)
	if len(open) != 1 || open[0].ID != first.OwedIssue || !res.OwedIssueLinked || res.OwedIssue != first.OwedIssue {
		t.Fatalf("the ingest must link the oldest carrier %s and leave it the only open one: %+v, open %+v", first.OwedIssue, res, open)
	}
	wf, err := List(ListRequest{RepoRoot: root, State: StateWontfix})
	if err != nil {
		t.Fatal(err)
	}
	if len(wf.Issues) != 2 {
		t.Fatalf("the two extra carriers must be declined as duplicates, found %d in wontfix/", len(wf.Issues))
	}
	for _, iss := range wf.Issues {
		if !contains(iss.Duplicates, first.OwedIssue) {
			t.Fatalf("%s must carry duplicates: %s, got %+v", iss.ID, first.OwedIssue, iss.Duplicates)
		}
	}
}

func TestAPassingReAuditResolvesEveryOpenCarrier(t *testing.T) {
	root, rcp := auditOwedRepo(t)
	if _, err := intent.IngestVerdictBytes(context.Background(), root, auditVerdict(t, root, rcp, "NOT_MET")); err != nil {
		t.Fatal(err)
	}
	orphanCarriers(t, root, rcp, "iss-9912312359590001", "iss-9912312359590002")
	if n := len(openIssues(t, root)); n != 3 {
		t.Fatalf("fixture: want 3 open carriers, found %d", n)
	}
	res, err := intent.IngestVerdictBytes(context.Background(), root, auditVerdict(t, root, rcp, "MET"))
	if err != nil {
		t.Fatal(err)
	}
	if open := openIssues(t, root); len(open) != 0 || res.FlagCleared == "" {
		t.Fatalf("a passing re-audit must resolve every open carrier: %+v, open %+v", res, open)
	}
}

// TestAPassingAuditResolvesAnOrphanCarrierOfAnUnflaggedReceipt: an ingest whose
// intent write failed after its filing leaves an open carrier while the
// receipt carries no flag. A passing audit of that receipt sweeps the open
// carriers of its check all the same, so the orphan does not outlive it.
func TestAPassingAuditResolvesAnOrphanCarrierOfAnUnflaggedReceipt(t *testing.T) {
	root, rcp := auditOwedRepo(t)
	orphanCarriers(t, root, rcp, "iss-9912312359590001")
	res, err := intent.IngestVerdictBytes(context.Background(), root, auditVerdict(t, root, rcp, "MET"))
	if err != nil {
		t.Fatal(err)
	}
	if open := openIssues(t, root); len(open) != 0 {
		t.Fatalf("a passing audit must resolve the orphan carrier of its receipt: %+v, open %+v", res, open)
	}
}

// treeHashes maps every file under root, outside .git, to its bytes.
func treeHashes(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out[p] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestThePlanOfAFailedReIngestLinksTheOpenCarrier: through the real ledger, a
// failing verdict planned again after its ingest links the issue the ingest
// filed and plans the ingest's noop, writing nothing; extra carriers left open
// beside it are planned as the duplicates the filer declines.
func TestThePlanOfAFailedReIngestLinksTheOpenCarrier(t *testing.T) {
	root, rcp := auditOwedRepo(t)
	raw := auditVerdict(t, root, rcp, "NOT_MET")
	first, err := intent.IngestVerdictBytes(context.Background(), root, raw)
	if err != nil || first.OwedIssue == "" {
		t.Fatalf("ingest = %+v (%v)", first, err)
	}

	before := treeHashes(t, root)
	plan, err := intent.PlanVerdictIngest(context.Background(), root, raw)
	if err != nil {
		t.Fatalf("PlanVerdictIngest: %v", err)
	}
	if after := treeHashes(t, root); !maps.Equal(before, after) {
		t.Fatal("the plan wrote")
	}
	if plan.Result.Status != "noop" || plan.Result.OwedIssue != first.OwedIssue || !plan.Result.OwedIssueLinked ||
		len(plan.Plan.Writes) != 0 || len(plan.Plan.Effects) != 0 {
		t.Fatalf("the plan of a re-ingest must be the noop linking %s: %+v", first.OwedIssue, plan)
	}

	orphanCarriers(t, root, rcp, "iss-9912312359590001", "iss-9912312359590002")
	before = treeHashes(t, root)
	plan, err = intent.PlanVerdictIngest(context.Background(), root, raw)
	if err != nil {
		t.Fatalf("PlanVerdictIngest: %v", err)
	}
	if after := treeHashes(t, root); !maps.Equal(before, after) {
		t.Fatal("the plan wrote")
	}
	var declined []string
	for _, e := range plan.Plan.Effects {
		if strings.HasPrefix(e.Effect, "decline as a duplicate of "+first.OwedIssue) {
			declined = append(declined, e.Target)
		}
	}
	if plan.Result.Status != "noop" || plan.Result.OwedIssue != first.OwedIssue ||
		!slices.Equal(declined, []string{"iss-9912312359590001", "iss-9912312359590002"}) {
		t.Fatalf("the plan must link the oldest carrier and decline the others: %+v", plan)
	}
	res, err := intent.IngestVerdictBytes(context.Background(), root, raw)
	if err != nil || res.Status != "noop" || res.OwedIssue != first.OwedIssue {
		t.Fatalf("the ingest = %+v (%v), planned %+v", res, err, plan.Result)
	}
}

// ingestAs ingests a verdict judging ac-1 v.
func ingestAs(t *testing.T, root, rcp, v string) intent.IngestVerdictResult {
	t.Helper()
	res, err := intent.IngestVerdictBytes(context.Background(), root, auditVerdict(t, root, rcp, v))
	if err != nil {
		t.Fatalf("ingest %s: %v", v, err)
	}
	return res
}

// onlyMajorCarrier is the one open issue, which must be a major bug.
func onlyMajorCarrier(t *testing.T, root string) Issue {
	t.Helper()
	open := openIssues(t, root)
	if len(open) != 1 || open[0].Severity != SeverityMajor || open[0].Category != auditFailedCategory {
		t.Fatalf("want exactly one open issue, a major bug, found %+v", open)
	}
	return open[0]
}

// assertDeclinedAs checks that wontfix/ holds exactly the ids declined, each
// linked as a duplicate of keep.
func assertDeclinedAs(t *testing.T, root, keep string, declined ...string) {
	t.Helper()
	wf, err := List(ListRequest{RepoRoot: root, State: StateWontfix})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, iss := range wf.Issues {
		if !contains(iss.Duplicates, keep) {
			t.Fatalf("%s must carry duplicates: %s, got %+v", iss.ID, keep, iss.Duplicates)
		}
		got = append(got, iss.ID)
	}
	slices.Sort(got)
	slices.Sort(declined)
	if !slices.Equal(got, declined) {
		t.Fatalf("declined = %v, want %v", got, declined)
	}
}

// assertFlagCarriedBy checks that the intent's audit-owed flag names id.
func assertFlagCarriedBy(t *testing.T, root, id string) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(root, aoShipped))
	if err != nil {
		t.Fatal(err)
	}
	flags := regexp.MustCompile(`(?m)^Audit owed \(receipt .*Carried by (iss-[0-9]+)\.$`).FindAllStringSubmatch(string(body), -1)
	if len(flags) != 1 || flags[0][1] != id {
		t.Fatalf("the flag must name %s, flags %q", id, flags)
	}
}

// TestTheReleaseGateStopsAFailedReRunOfAnUndecidedAudit: an undecided audit
// files a minor, which the gate passes; the failed re-run must leave a major
// that is new since the last tag, whether the minor was filed before that tag
// or after it. A later undecided or failed audit stays on the major, and a
// passing one resolves it.
func TestTheReleaseGateStopsAFailedReRunOfAnUndecidedAudit(t *testing.T) {
	for name, minorAtTag := range map[string]bool{"the minor is new since the tag": false, "the minor is in the ledger at the tag": true} {
		t.Run(name, func(t *testing.T) {
			r, rcp := auditOwedGitRepo(t)
			root := r.Root()
			r.Commit("ship itd-10")
			if !minorAtTag {
				r.Git("tag", "v0.1.0")
			}
			minor := ingestAs(t, root, rcp, "INCONCLUSIVE").OwedIssue
			r.Commit("an undecided audit")
			if minorAtTag {
				r.Git("tag", "v0.1.0")
			}

			res := ingestAs(t, root, rcp, "NOT_MET")
			r.Commit("its failed re-run")
			g, err := changelog.GuardFindings(root, "v0.1.0")
			if err != nil {
				t.Fatal(err)
			}
			if g.Status != changelog.FindingGuardFailed || len(g.Unfixed) != 1 {
				t.Fatalf("the release gate must stop for the failed audit: %+v", g)
			}
			major := onlyMajorCarrier(t, root)
			if g.Unfixed[0].ID != major.ID || res.OwedIssue != major.ID || res.OwedIssueLinked {
				t.Fatalf("the failed re-run must file the major the gate stops for: %+v, gate %+v", res, g)
			}
			assertDeclinedAs(t, root, major.ID, minor)
			assertFlagCarriedBy(t, root, major.ID)

			for _, v := range []string{"NOT_MET", "INCONCLUSIVE", "NOT_MET"} {
				again := ingestAs(t, root, rcp, v)
				if !again.OwedIssueLinked || again.OwedIssue != major.ID || onlyMajorCarrier(t, root).ID != major.ID {
					t.Fatalf("a later %s audit must link to %s and file nothing: %+v", v, major.ID, again)
				}
				assertDeclinedAs(t, root, major.ID, minor)
				assertFlagCarriedBy(t, root, major.ID)
			}

			passed := ingestAs(t, root, rcp, "MET")
			if passed.FlagCleared != major.ID || len(openIssues(t, root)) != 0 {
				t.Fatalf("a passing re-audit must resolve %s: %+v", major.ID, passed)
			}
			body, err := os.ReadFile(filepath.Join(root, aoShipped))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(body), "Audit owed (receipt") || !strings.Contains(string(body), "and "+major.ID+" is resolved.") {
				t.Fatalf("the flag must be cleared, naming %s:\n%s", major.ID, body)
			}
		})
	}
}

// TestAPlantedMinorDoesNotAbsorbAFailedAudit: an open issue anyone wrote,
// naming the intent and the receipt at minor, is not what carries a failure.
func TestAPlantedMinorDoesNotAbsorbAFailedAudit(t *testing.T) {
	root, rcp := auditOwedRepo(t)
	plantCarrier(t, root, rcp, "iss-7", SeverityMinor)
	res := ingestAs(t, root, rcp, "NOT_MET")
	major := onlyMajorCarrier(t, root)
	if res.OwedIssue != major.ID || res.OwedIssueLinked || major.ID == "iss-7" {
		t.Fatalf("a planted minor must not absorb a failure: %+v", res)
	}
	assertDeclinedAs(t, root, major.ID, "iss-7")
	assertFlagCarriedBy(t, root, major.ID)
}

// TestAnUndecidedAuditLinksAnyCarrierAndLowersNone: an undecided verdict asks
// only that the check is carried, so any open carrier does, at its own grade.
func TestAnUndecidedAuditLinksAnyCarrierAndLowersNone(t *testing.T) {
	for _, severity := range []Severity{SeverityNitpick, SeverityMinor, SeverityMajor, SeverityCritical} {
		t.Run(string(severity), func(t *testing.T) {
			root, rcp := auditOwedRepo(t)
			plantCarrier(t, root, rcp, "iss-7", severity)
			res := ingestAs(t, root, rcp, "INCONCLUSIVE")
			open := openIssues(t, root)
			if !res.OwedIssueLinked || res.OwedIssue != "iss-7" || len(open) != 1 || open[0].Severity != severity {
				t.Fatalf("an undecided audit must link the %s carrier as it stands: %+v, open %+v", severity, res, open)
			}
		})
	}
}

// TestTheCarrierKeptIsTheMostSevereThenTheOldest: severity is judged before
// age, so a younger major is kept over an older minor, and a younger critical
// over an older major.
func TestTheCarrierKeptIsTheMostSevereThenTheOldest(t *testing.T) {
	for _, tc := range []struct {
		verdict        string
		older, younger Severity
	}{
		{"NOT_MET", SeverityMinor, SeverityMajor},
		{"INCONCLUSIVE", SeverityMinor, SeverityMajor},
		{"NOT_MET", SeverityMajor, SeverityCritical},
	} {
		t.Run(tc.verdict+" "+string(tc.older)+" then "+string(tc.younger), func(t *testing.T) {
			root, rcp := auditOwedRepo(t)
			plantCarrier(t, root, rcp, "iss-7", tc.older)
			plantCarrier(t, root, rcp, "iss-9912312359590001", tc.younger)
			res := ingestAs(t, root, rcp, tc.verdict)
			if !res.OwedIssueLinked || res.OwedIssue != "iss-9912312359590001" {
				t.Fatalf("the %s carrier must be kept: %+v", tc.younger, res)
			}
			assertDeclinedAs(t, root, "iss-9912312359590001", "iss-7")
		})
	}
}

// TestAReIngestOfAFailureCarriedBelowMajorRefilesAndRenamesTheFlag: a record
// whose flag already names an issue the gate does not stop for, as one written
// before this rule can, gets a major on the same verdict's next ingest, and
// the flag is rewritten to name it.
func TestAReIngestOfAFailureCarriedBelowMajorRefilesAndRenamesTheFlag(t *testing.T) {
	root, rcp := auditOwedRepo(t)
	first := ingestAs(t, root, rcp, "NOT_MET")
	path := filepath.Join(root, filepath.FromSlash(onlyMajorCarrier(t, root).Path))
	rec, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lowered := regexp.MustCompile(`(?m)^severity: .*$`).ReplaceAll(rec, []byte(`severity: "minor"`))
	if err := os.WriteFile(path, lowered, 0o644); err != nil {
		t.Fatal(err)
	}
	res := ingestAs(t, root, rcp, "NOT_MET")
	major := onlyMajorCarrier(t, root)
	if res.Status != "ingested" || res.OwedIssueLinked || res.OwedIssue != major.ID || major.ID == first.OwedIssue {
		t.Fatalf("the re-ingest must file a new major: %+v", res)
	}
	assertDeclinedAs(t, root, major.ID, first.OwedIssue)
	assertFlagCarriedBy(t, root, major.ID)
}

// TestConcurrentFailedReRunsOfAnUndecidedAuditFileOneMajor: with the minor
// open, racing failed ingests file one major between them.
func TestConcurrentFailedReRunsOfAnUndecidedAuditFileOneMajor(t *testing.T) {
	root, rcp := auditOwedRepo(t)
	minor := ingestAs(t, root, rcp, "INCONCLUSIVE").OwedIssue
	verdict := auditVerdict(t, root, rcp, "NOT_MET")
	const n = 4
	results := make([]intent.IngestVerdictResult, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i], errs[i] = intent.IngestVerdictBytes(context.Background(), root, verdict)
		}(i)
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("ingest %d: %v", i, err)
		}
	}
	major := onlyMajorCarrier(t, root)
	filed := 0
	for i, r := range results {
		if r.OwedIssue != major.ID {
			t.Fatalf("ingest %d names %q, want the one major %s", i, r.OwedIssue, major.ID)
		}
		if !r.OwedIssueLinked {
			filed++
		}
	}
	if filed != 1 {
		t.Fatalf("exactly one ingest files and every other links, got %d filings: %+v", filed, results)
	}
	assertDeclinedAs(t, root, major.ID, minor)
	assertFlagCarriedBy(t, root, major.ID)
}

// TestThePlanOfAFailedReRunSaysAMajorIsFiledAndTheMinorDeclined: the practice
// run's words are what the real run then does.
func TestThePlanOfAFailedReRunSaysAMajorIsFiledAndTheMinorDeclined(t *testing.T) {
	root, rcp := auditOwedRepo(t)
	minor := ingestAs(t, root, rcp, "INCONCLUSIVE").OwedIssue
	raw := auditVerdict(t, root, rcp, "NOT_MET")

	before := treeHashes(t, root)
	plan, err := intent.PlanVerdictIngest(context.Background(), root, raw)
	if err != nil {
		t.Fatalf("PlanVerdictIngest: %v", err)
	}
	if after := treeHashes(t, root); !maps.Equal(before, after) {
		t.Fatal("the plan wrote")
	}
	planned := "iss-" + dryrun.MintedID
	want := []dryrun.Effect{
		{Effect: "file a new major issue carrying the owed check, critical where one it replaces is: no open issue carrying it would hold the next release",
			Target: "itd-10 " + rcp},
		{Effect: "decline as a duplicate of " + planned + ", the new issue carrying the same owed check", Target: minor},
	}
	if plan.Result.Status != "ingested" || plan.Result.OwedIssue != planned || plan.Result.OwedIssueLinked ||
		!slices.Equal(plan.Plan.Effects, want) {
		t.Fatalf("the plan = %+v, want effects %+v", plan, want)
	}

	res, err := intent.IngestVerdictBytes(context.Background(), root, raw)
	if err != nil {
		t.Fatal(err)
	}
	major := onlyMajorCarrier(t, root)
	if res.Status != plan.Result.Status || res.OwedIssueLinked != plan.Result.OwedIssueLinked ||
		res.OwedIssue != major.ID || major.ID == minor {
		t.Fatalf("the ingest = %+v, planned %+v", res, plan.Result)
	}
	assertDeclinedAs(t, root, major.ID, minor)
}
