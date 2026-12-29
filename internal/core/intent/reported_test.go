package intent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/spec"
)

// badReports are frontmatter lines whose reported_in the address rule refuses.
// Each holds "jane" where its value is, so a test can see it repeated.
var badReports = map[string]string{
	"a name":            "reported_in: [Jane Reporter]\n",
	"a mail":            "reported_in: [\"jane@example.org\"]\n",
	"plain http":        "reported_in: [\"http://github.com/o/r/issues/1?jane\"]\n",
	"an advisory":       "reported_in: [\"https://github.com/o/r/security/advisories/GHSA-jane\"]\n",
	"a comment link":    "reported_in: [\"https://github.com/o/r/issues/1#issuecomment-jane\"]\n",
	"a scalar":          "reported_in: jane@example.org\n",
	"a block":           "reported_in:\n  - jane@example.org\n",
	"a list and a line": "reported_in: [\"https://github.com/o/r/issues/1\"]\n  - jane@example.org\n",
	"the key twice":     "reported_in: [\"https://github.com/o/r/issues/1\"]\nreported_in: [jane@example.org]\n",
}

const badReport = "reported_in: [\"jane@example.org\"]\n"

// withBadReport adds a refused reported_in to a record's frontmatter.
func withBadReport(record string) string {
	return strings.Replace(record, "---\n", "---\n"+badReport, 1)
}

func noValue(t *testing.T, where, got string) {
	t.Helper()
	if strings.Contains(strings.ToLower(got), "jane") {
		t.Errorf("%s repeats the value: %s", where, got)
	}
}

// refusesNaming fails unless err is a refusal naming the field and not the value.
func refusesNaming(t *testing.T, verb string, err error) {
	t.Helper()
	if err == nil {
		t.Errorf("%s: the record was not refused", verb)
		return
	}
	if !strings.Contains(err.Error(), "reported_in") || !strings.Contains(err.Error(), "address rule") {
		t.Errorf("%s: the refusal does not name the rule: %v", verb, err)
	}
	noValue(t, verb, err.Error())
}

// A written intent whose reported_in fails the address rule loads, marked and
// with no address, and every other record is served (dcn-2612251330480581).
func TestAMalformedReportedInMarksItsRecordAndLoadsTheRest(t *testing.T) {
	for name, extra := range badReports {
		root := t.TempDir()
		writeFile(t, root, draftsDir+"/itd-5-five.md", "---\nid: itd-5\nslug: five\nspec_id: null\nkind: null\n"+extra+"---\n\n# Five\n")
		writeFile(t, root, draftsDir+"/itd-10-alpha.md", draftWithAC("itd-10", "alpha"))
		c, err := Load(root)
		if err != nil {
			t.Errorf("%s: one bad record stopped the read of every intent: %v", name, err)
			continue
		}
		bad, _ := c.Lookup("itd-5")
		if len(bad.ReportedIn) != 0 || bad.ReportedInMalformed == "" {
			t.Errorf("%s: ReportedIn = %v, ReportedInMalformed = %q, want no address and the rule", name, bad.ReportedIn, bad.ReportedInMalformed)
		}
		out, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		noValue(t, name+": the corpus", string(out))
		if _, err := Plan(root, "itd-10", PlanOptions{}); err != nil {
			t.Errorf("%s: a sound record was not planned beside the bad one: %v", name, err)
		}
	}

	root := t.TempDir()
	writeFile(t, root, draftsDir+"/itd-5-five.md", "---\nid: itd-5\nslug: five\nspec_id: null\nkind: null\nreported_in: [\"https://github.com/o/other/issues/1\"]\n---\n\n# Five\n")
	c, err := Load(root)
	if err != nil {
		t.Fatalf("a record holding another repository's address must read: %v", err)
	}
	if got := c.Intents[0]; strings.Join(got.ReportedIn, " ") != "https://github.com/o/other/issues/1" || got.ReportedInMalformed != "" {
		t.Errorf("ReportedIn = %v, ReportedInMalformed = %q", got.ReportedIn, got.ReportedInMalformed)
	}
}

func TestPlanRefusesAMalformedReportedInAndMovesNothing(t *testing.T) {
	root := t.TempDir()
	draft := draftsDir + "/itd-10-alpha.md"
	planned := plannedDir + "/itd-11-beta.md"
	writeFile(t, root, draft, withBadReport(draftWithAC("itd-10", "alpha")))
	writeFile(t, root, planned, withBadReport(plannedLinked("itd-11", "beta", "spc-1")))
	writeFile(t, root, specsOpen+"/spc-1-beta.md", specNaming("spc-1", "beta", "itd-11"))
	before := readIntent(t, root, draft)
	plannedBefore := readIntent(t, root, planned)

	_, err := Plan(root, "itd-10", PlanOptions{})
	refusesNaming(t, "plan of a draft", err)
	_, err = Plan(root, "itd-11", PlanOptions{})
	refusesNaming(t, "plan of a planned record", err)
	writeFile(t, root, draftsDir+"/itd-12-gamma.md", draftWithAC("itd-12", "gamma"))
	_, err = PlanBundle(root, []string{"itd-12", "itd-10"}, BundleOptions{Bundle: "pair"})
	refusesNaming(t, "a bundle plan", err)
	if got := readIntent(t, root, draft); got != before {
		t.Errorf("the draft changed:\n%s", got)
	}
	if got := readIntent(t, root, planned); got != plannedBefore {
		t.Errorf("the planned record changed:\n%s", got)
	}
	if specs, _ := os.ReadDir(filepath.Join(root, specsOpen)); len(specs) != 1 {
		t.Errorf("a refused plan minted a spec: %d files", len(specs))
	}
}

func TestSpecCloseRefusesAMalformedReportedInAndMovesNothing(t *testing.T) {
	root := t.TempDir()
	intentRel := plannedDir + "/itd-10-alpha.md"
	specRel := specsOpen + "/spc-1-alpha.md"
	writeFile(t, root, intentRel, withBadReport(plannedLinked("itd-10", "alpha", "spc-1")))
	writeFile(t, root, specRel, specNaming("spc-1", "alpha", "itd-10"))
	intentBefore := readIntent(t, root, intentRel)
	specBefore := readIntent(t, root, specRel)

	_, err := Reconcile(root, "spc-1", "", RemainderRequest{})
	refusesNaming(t, "spec close", err)
	if got := readIntent(t, root, intentRel); got != intentBefore {
		t.Errorf("the intent changed, or moved:\n%s", got)
	}
	if got := readIntent(t, root, specRel); got != specBefore {
		t.Errorf("the spec changed, or closed:\n%s", got)
	}
}

func TestTheStartCheckRefusesAMalformedReportedIn(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, plannedDir+"/itd-10-alpha.md", withBadReport(plannedLinked("itd-10", "alpha", "spc-1")))
	writeFile(t, root, specsOpen+"/spc-1-alpha.md", specNaming("spc-1", "alpha", "itd-10"))
	corpus, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	store, err := spec.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	ready, err := Ready(root, "itd-10")
	if err != nil {
		t.Fatal(err)
	}
	start, err := StartChecksIn(root, corpus, store, ready)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range start.Rows {
		noValue(t, "the start row "+row.Name, row.Detail+" "+row.Remedy)
		if row.Name == StartCheckReported {
			found = !row.OK && row.Detail != ""
		}
	}
	if !found || start.OK() {
		t.Errorf("the start check let the record start: %+v", start.Rows)
	}
}

func TestAPromotionOntoAMalformedReportedInIsRefused(t *testing.T) {
	root := t.TempDir()
	rel := draftsDir + "/itd-10-alpha.md"
	writeFile(t, root, rel, withBadReport(draftWithAC("itd-10", "alpha")))
	before := readIntent(t, root, rel)

	_, err := AddRelatedIssue(root, "itd-10", "iss-1")
	refusesNaming(t, "promote --intent, no address", err)
	_, err = AddRelatedIssue(root, "itd-10", "iss-1", "https://github.com/o/r/issues/2")
	refusesNaming(t, "promote --intent, with an address", err)
	if got := readIntent(t, root, rel); got != before {
		t.Errorf("the intent changed:\n%s", got)
	}
}

// The read a plan and a close take under the store lock judges the addresses on
// the bytes it writes from, so one pasted after the corpus load is refused.
func TestTheLockedReadRefusesAMalformedReportedIn(t *testing.T) {
	root := t.TempDir()
	rel := draftsDir + "/itd-10-alpha.md"
	writeFile(t, root, rel, withBadReport(draftWithAC("itd-10", "alpha")))
	abs := filepath.Join(root, rel)
	for _, verb := range []string{"plan", "spec close"} {
		_, err := readIntentRefusingHold(abs, rel, "itd-10", verb)
		refusesNaming(t, "the locked read of "+verb, err)
	}
	if _, err := readIntentRefusingHold(abs, rel, "itd-10", "reclassify"); err != nil {
		t.Errorf("a verb that moves nothing into a build or a release was refused: %v", err)
	}
}

func TestCreateDraftRefusesAReportedInOfAWrongShape(t *testing.T) {
	root := t.TempDir()
	_, err := CreateDraft(root, DraftOptions{Slug: "x", Title: "X", SeedBody: "why", ReportedIn: []string{"jane@example.org"}})
	if err == nil || strings.Contains(err.Error(), "jane") {
		t.Fatalf("err = %v, want a refusal that does not repeat the value", err)
	}
	if _, err := os.Stat(filepath.Join(root, IntentsRelDir, BucketDrafts)); !os.IsNotExist(err) {
		t.Errorf("a refused mint wrote the store (%v)", err)
	}
}

func TestAutoPlanRefusesAMalformedReportedIn(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, autoPlanDraftRel, withBadReport(autoPlanDraft))
	res, err := AutoPlanChecks(root, "itd-10")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range res.Rows {
		noValue(t, "the auto-plan row "+row.Name, row.Detail+" "+row.Remedy)
		if row.Name == StartCheckReported {
			found = !row.OK && row.Detail != ""
		}
	}
	if !found || res.OK() {
		t.Errorf("the auto-plan let the record through: %+v", res.Rows)
	}
}

func TestTheReviewBeforeACloseRefusesAMalformedReportedIn(t *testing.T) {
	const rel = plannedDir + "/itd-10-alpha.md"
	record := plannedLinked("itd-10", "alpha", "spc-1")
	if _, err := ComposeDeliveryAudit("itd-10", rel, record, []string{"spc-1"}); err != nil {
		t.Fatalf("precondition: a sound record composes: %v", err)
	}
	_, err := ComposeDeliveryAudit("itd-10", rel, withBadReport(record), []string{"spc-1"})
	refusesNaming(t, "the review before a close", err)
}

func TestABundleCloseRefusesAMalformedReportedInAndMovesNothing(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, draftsDir+"/itd-10-alpha.md", draftWithAC("itd-10", "alpha"))
	writeFile(t, root, draftsDir+"/itd-11-beta.md", draftWithAC("itd-11", "beta"))
	planned, err := PlanBundle(root, []string{"itd-10", "itd-11"}, BundleOptions{Bundle: "alpha-beta", Impact: "additive"})
	if err != nil {
		t.Fatal(err)
	}
	second := plannedDir + "/itd-11-beta.md"
	writeFile(t, root, second, strings.Replace(readIntent(t, root, second), "---\n", "---\n"+badReport, 1))
	first := readIntent(t, root, plannedDir+"/itd-10-alpha.md")
	bad := readIntent(t, root, second)

	_, err = Reconcile(root, planned.Spec.ID, "", RemainderRequest{})
	refusesNaming(t, "a bundle close", err)
	if readIntent(t, root, plannedDir+"/itd-10-alpha.md") != first || readIntent(t, root, second) != bad {
		t.Error("a member changed, or moved")
	}
	if _, err := os.Stat(filepath.Join(root, planned.Spec.Path)); err != nil {
		t.Errorf("the shared spec must stay open: %v", err)
	}
}

// Where an intent has no `## Why This Matters`, the sentence goes ahead of
// `## Audit Notes`, and where it has neither, at the end.
func TestTheSentenceOnAnIntentWithoutWhyThisMatters(t *testing.T) {
	for name, c := range map[string]struct{ body, want string }{
		"before the audit notes": {"# Ten\n\nBody.\n\n## Audit Notes\n\n_Empty._\n",
			"# Ten\n\nBody.\n\nPlease credit whoever reported this in the same change that fixes it.\n\n## Audit Notes\n\n_Empty._\n"},
		"at the end": {"# Ten\n\nBody.\n",
			"# Ten\n\nBody.\n\nPlease credit whoever reported this in the same change that fixes it.\n"},
	} {
		root := t.TempDir()
		rel := draftsDir + "/itd-10-alpha.md"
		writeFile(t, root, rel, "---\nid: itd-10\nslug: alpha\nspec_id: null\nkind: null\n---\n\n"+c.body)
		if _, err := AddRelatedIssue(root, "itd-10", "iss-1", "https://github.com/o/r/issues/2"); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := readIntent(t, root, rel); !strings.HasSuffix(got, "---\n\n"+c.want) {
			t.Errorf("%s:\n%s", name, got)
		}
	}
}
