package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/drainrule"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// The front doors of the drain's field-only slice (itd-82,
// spc-2609212015054359): `capture --remedy` writes the field eligibility reads,
// `drain --dry-run` renders what a drain would do and writes nothing, and a
// bare `drain` performs one move of the drain run.

// captureWithRemedy files one issue through the CLI and returns its id.
func captureWithRemedy(t *testing.T, text string, flags ...string) string {
	t.Helper()
	out := runCLI(t, append([]string{"capture", text, "--json"}, flags...)...)
	var r struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatalf("capture output not JSON: %v\n%s", err, out)
	}
	return r.ID
}

// TestCaptureRemedyFlagWritesTheField: `--remedy` reaches the record as the
// `remedy:` key the drain reads.
func TestCaptureRemedyFlagWritesTheField(t *testing.T) {
	repo := captureLedgerRepo(t)
	id := captureWithRemedy(t, "the help text spells colour two ways",
		"--category", "documentation", "--remedy", "use the British spelling throughout")
	matches, _ := filepath.Glob(filepath.Join(repo, ".abcd", "work", "issues", "open", id+"-*.md"))
	if len(matches) != 1 {
		t.Fatalf("no record for %s", id)
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "\nremedy: use the British spelling throughout\n") &&
		!strings.Contains(string(raw), "\nremedy: \"use the British spelling throughout\"\n") {
		t.Fatalf("the record does not carry the remedy:\n%s", raw)
	}
}

// TestDrainDryRunRendersEveryDispositionAndWritesNothing: the dry run names
// each open issue once with its disposition and rule, states the order and the
// rule's record, in text and in --json, and leaves the ledger as it was.
func TestDrainDryRunRendersEveryDispositionAndWritesNothing(t *testing.T) {
	repo := drainRuleRepo(t, drainrule.ProposalFrontmatter())
	eligible := captureWithRemedy(t, "a nil map is written before it is made", "--category", "bug", "--remedy", "make the map first")
	// A legacy record: filed before the remedy was required, so it carries
	// none. capture refuses such a filing now (ruling BX3), so the key is taken
	// out of a filed record.
	bare := captureWithRemedy(t, "a flaky timeout in the parser test", "--category", "bug", "--remedy", "raise the timeout")
	stripRemedyLine(t, repo, bare)
	major := captureWithRemedy(t, "the parser drops a whole record", "--category", "bug", "--severity", "major", "--remedy", "rewrite it")

	before := ledgerIssueCount(t, repo)
	text := string(runCLI(t, "drain", "--list"))
	for _, want := range []string{eligible, bare, major, "eligible", "ineligible", "handback",
		"tech-debt, documentation, inconsistency, drift, bug, ux", "adr-", "writes nothing"} {
		if !strings.Contains(text, want) {
			t.Errorf("the dry-run text does not carry %q:\n%s", want, text)
		}
	}

	out := runCLI(t, "drain", "--dry-run", "--json")
	var plan struct {
		DryRun       bool   `json:"dry_run"`
		Record       string `json:"record"`
		Order        string `json:"order"`
		Dispositions []struct {
			ID      string `json:"id"`
			Outcome string `json:"outcome"`
			Rule    string `json:"rule"`
			Reason  string `json:"reason"`
		} `json:"dispositions"`
	}
	if err := json.Unmarshal(out, &plan); err != nil {
		t.Fatalf("--json is not JSON: %v\n%s", err, out)
	}
	if !plan.DryRun || plan.Record == "" || plan.Order == "" || len(plan.Dispositions) != 3 {
		t.Fatalf("--json plan = %+v", plan)
	}
	got := map[string]string{}
	for _, d := range plan.Dispositions {
		got[d.ID] = d.Outcome + "/" + d.Rule
	}
	want := map[string]string{eligible: "eligible/fields", bare: "ineligible/remedy", major: "handback/severity"}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("%s: %s, want %s", id, got[id], w)
		}
	}
	if after := ledgerIssueCount(t, repo); after != before {
		t.Fatalf("the dry run changed the ledger: %d records before, %d after", before, after)
	}
}

// TestTheBareDrainOpensALaneAndSaysWhatItDid: without --dry-run the drain
// performs one move: it first asks the host judgement over the first eligible
// issue's remedy and opens nothing; given the host's no through --judgement,
// it opens that issue's lane through the implement loop, names the run to
// drive, flags every issue the rule hands back naming the rule, and exits 0,
// all of it said with --full; --dry-run refuses --max and --judgement.
func TestTheBareDrainOpensALaneAndSaysWhatItDid(t *testing.T) {
	repo := drainRuleRepo(t, drainrule.ProposalFrontmatter())
	if err := os.MkdirAll(filepath.Join(repo, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	id := captureWithRemedy(t, "a nil map is written before it is made", "--category", "bug", "--remedy", "make the map first")
	major := captureWithRemedy(t, "the parser drops a record", "--category", "bug", "--severity", "major", "--remedy", "rewrite it")

	var stdout, stderr bytes.Buffer
	if code := Run([]string{"drain", "--max", "1", "--full"}, &stdout, &stderr); code != 0 {
		t.Fatalf("a bare drain exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	for _, want := range []string{"the drain begins", "cap:   --max 1", "awaiting the host judgement on " + id, loop.DrainJudgementRequestRel, major, "severity", "--judgement"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("the drain's first move does not carry %q:\n%s", want, stdout.String())
		}
	}
	if strings.Contains(stdout.String(), "in-progress") {
		t.Errorf("no lane opens before the judgement:\n%s", stdout.String())
	}
	// The person is told once, as the drain begins, that approval prompts
	// are refused while it runs (iss-2610171110154902).
	if n := strings.Count(stderr.String(), unattendedRefusalNotice); n != 1 {
		t.Errorf("the drain's first move carries the prompt notice %d times on stderr, want once:\n%s", n, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := Run([]string{"drain", "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("drain --json exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	var judging struct {
		Judging struct {
			Issue        string `json:"issue"`
			RemedySHA256 string `json:"remedy_sha256"`
			Answer       string `json:"answer"`
		} `json:"judging"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &judging); err != nil || judging.Judging.Issue != id {
		t.Fatalf("--json names the judgement awaited: %v\n%s", err, stdout.String())
	}
	if strings.Contains(stdout.String()+stderr.String(), unattendedRefusalNotice) {
		t.Errorf("a later move of the drain repeats the prompt notice:\n%s", stderr.String())
	}
	answer, _ := json.Marshal(map[string]any{"schema_version": 1, "issue": id, "remedy_sha256": judging.Judging.RemedySHA256,
		"answer": "no", "reason": "an internal ordering fix"})
	if err := os.WriteFile(filepath.Join(repo, filepath.FromSlash(judging.Judging.Answer)), answer, 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := Run([]string{"drain", "--judgement", judging.Judging.Answer, "--full"}, &stdout, &stderr); code != 0 {
		t.Fatalf("drain --judgement exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	for _, want := range []string{"judged: " + id + ": no", "in-progress", "abcd implement step"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("the judged move does not carry %q:\n%s", want, stdout.String())
		}
	}
	stdout.Reset()
	stderr.Reset()
	if code := Run([]string{"drain", "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("drain --json exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	var res struct {
		Started bool `json:"started"`
		Max     int  `json:"max"`
		Lane    struct {
			Issue string `json:"issue"`
		} `json:"lane"`
		Flags []struct {
			Issue string `json:"issue"`
			Route string `json:"route"`
		} `json:"flags"`
		Judgements []struct {
			Issue  string `json:"issue"`
			Answer string `json:"answer"`
		} `json:"judgements"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		t.Fatalf("--json is not JSON: %v\n%s", err, stdout.String())
	}
	if res.Started || res.Max != 1 || res.Lane.Issue != id || len(res.Flags) != 1 || res.Flags[0].Issue != major ||
		len(res.Judgements) != 1 || res.Judgements[0].Answer != "no" {
		t.Errorf("the move continues the drain, waits on its lane, flags the major issue and keeps the judgement: %+v", res)
	}
	for _, args := range [][]string{{"drain", "--dry-run", "--max", "2"}, {"drain", "--dry-run", "--judgement", "x.json"}} {
		stdout.Reset()
		stderr.Reset()
		if code := Run(args, &stdout, &stderr); code != 2 {
			t.Errorf("%v exited %d, want 2", args, code)
		}
	}
}

// stripRemedyLine takes the remedy: line out of one open record, leaving the
// legacy shape a record filed before the field was required has.
func stripRemedyLine(t *testing.T, repo, id string) {
	t.Helper()
	matches, _ := filepath.Glob(filepath.Join(repo, ".abcd", "work", "issues", "open", id+"-*.md"))
	if len(matches) != 1 {
		t.Fatalf("no open record for %s", id)
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	for _, ln := range strings.SplitAfter(string(raw), "\n") {
		if !strings.HasPrefix(ln, "remedy: ") {
			kept = append(kept, ln)
		}
	}
	if err := os.WriteFile(matches[0], []byte(strings.Join(kept, "")), 0o644); err != nil {
		t.Fatal(err)
	}
}

// drainRuleRepo is a ledger checkout holding its own drain eligibility record
// (ruling BX2), an accepted decision record carrying the drain fields given.
func drainRuleRepo(t *testing.T, fields string) string {
	t.Helper()
	repo := captureLedgerRepo(t)
	dir := filepath.Join(repo, filepath.FromSlash(drainrule.ADRsRelDir))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "---\nid: adr-2609300000000002\nslug: drain-rule\nstatus: accepted\ndate: 2026-09-30\n" + fields + "---\n\n# ADR\n"
	if err := os.WriteFile(filepath.Join(dir, "2609300000000002-drain-rule.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return repo
}

// TestDrainRefusesARepositoryWithoutItsOwnRule is ruling BX2 at the front door:
// with no eligibility record of the repository's own, the dry run and the bare
// verb both refuse (exit 2), name how to add the record, and write nothing.
func TestDrainRefusesARepositoryWithoutItsOwnRule(t *testing.T) {
	repo := captureLedgerRepo(t)
	captureWithRemedy(t, "a nil map is written before it is made", "--category", "bug", "--remedy", "make the map first")
	before := ledgerIssueCount(t, repo)
	for _, args := range [][]string{{"drain", "--dry-run"}, {"drain", "--dry-run", "--json"}, {"drain"}} {
		var stdout, stderr bytes.Buffer
		code := Run(args, &stdout, &stderr)
		msg := stdout.String() + stderr.String()
		if code != 2 {
			t.Fatalf("%v exited %d, want 2:\n%s", args, code, msg)
		}
		for _, want := range []string{"no drain eligibility record", "ahoy install", drainrule.FieldCategories, "nothing written"} {
			if !strings.Contains(msg, want) {
				t.Errorf("%v: the refusal does not say %q:\n%s", args, want, msg)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(repo, filepath.FromSlash(drainrule.ADRsRelDir))); !os.IsNotExist(err) {
		t.Errorf("a refused drain created the decision store: %v", err)
	}
	if after := ledgerIssueCount(t, repo); after != before {
		t.Fatalf("a refused drain changed the ledger")
	}
}

// TestDrainNamesEveryLoosenedFloor is ruling H11 at the front door: a project
// whose record lets a drain take major and security issues has every loosened
// floor named by the dry run's text, on stderr, in --json, and by the run.
func TestDrainNamesEveryLoosenedFloor(t *testing.T) {
	repo := drainRuleRepo(t, "drain_categories: [tech-debt, documentation, inconsistency, drift, bug, ux]\n"+
		"drain_severities: [nitpick, minor, major]\ndrain_security: take\ndrain_remedy: required\n")
	major := captureWithRemedy(t, "the parser drops a whole record", "--category", "bug", "--severity", "major", "--remedy", "rewrite it")

	var stdout, stderr bytes.Buffer
	if code := Run([]string{"drain", "--list"}, &stdout, &stderr); code != 0 {
		t.Fatalf("dry run exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	for _, want := range []string{"LOOSENED", "severity major", "security", "adr-2609300000000002", major} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("the dry-run text does not carry %q:\n%s", want, stdout.String())
		}
	}
	if !strings.Contains(stderr.String(), "loosens abcd's floors") || !strings.Contains(stderr.String(), "severity major, security") {
		t.Errorf("stderr does not warn of the loosened floors:\n%s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := Run([]string{"drain", "--dry-run", "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("--json dry run exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	var plan struct {
		Loosened []string `json:"loosened"`
		Rule     struct {
			Record     string   `json:"record"`
			Severities []string `json:"severities"`
			Security   string   `json:"security"`
		} `json:"rule"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &plan); err != nil {
		t.Fatalf("--json is not JSON: %v\n%s", err, stdout.String())
	}
	if strings.Join(plan.Loosened, ",") != "severity major,security" || plan.Rule.Security != "take" || plan.Rule.Record == "" {
		t.Errorf("--json plan = %+v", plan)
	}
	if !strings.Contains(stderr.String(), "loosens abcd's floors") {
		t.Errorf("--json does not warn of the loosened floors on stderr:\n%s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	t.Setenv("HOME", t.TempDir())
	if err := os.MkdirAll(filepath.Join(repo, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	code := Run([]string{"drain"}, &stdout, &stderr)
	msg := stdout.String() + stderr.String()
	if code != 0 || !strings.Contains(stdout.String(), "  ! The rule loosens severity major, security\n") || !strings.Contains(stderr.String(), "loosens abcd's floors") {
		t.Errorf("the run (exit %d) does not name the loosened floors:\n%s", code, msg)
	}
	stdout.Reset()
	stderr.Reset()
	code = Run([]string{"drain", "--full"}, &stdout, &stderr)
	msg = stdout.String() + stderr.String()
	if code != 0 || !strings.Contains(stdout.String(), "LOOSENED: severity major") || !strings.Contains(msg, "loosens abcd's floors") || !strings.Contains(msg, "severity major, security") {
		t.Errorf("the run's whole text (exit %d) does not name the loosened floors:\n%s", code, msg)
	}
}

// TestDrainOnTheStrictRuleNamesNoLoosening: the baseline says so in one line,
// and warns of nothing.
func TestDrainOnTheStrictRuleNamesNoLoosening(t *testing.T) {
	drainRuleRepo(t, drainrule.ProposalFrontmatter())
	captureWithRemedy(t, "a nil map is written before it is made", "--category", "bug", "--remedy", "make the map first")
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"drain", "--list"}, &stdout, &stderr); code != 0 {
		t.Fatalf("dry run exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "loosens none of abcd's floors") || strings.Contains(stdout.String(), "LOOSENED") {
		t.Errorf("the strict rule's dry run:\n%s", stdout.String())
	}
	if strings.Contains(stderr.String(), "loosens") {
		t.Errorf("the strict rule warns on stderr:\n%s", stderr.String())
	}
}

// TestEveryRefusalOfTheRuleExitsTwo: a rule the drain cannot read safely (a
// store or a record that is a symlink, inside the checkout or out) refuses with exit 2
// on the dry run and the bare verb alike, as every other refusal of the rule
// does, and writes nothing.
func TestEveryRefusalOfTheRuleExitsTwo(t *testing.T) {
	outside := t.TempDir()
	loose := filepath.Join(outside, "2609300000000003-rule.md")
	body := "---\nid: adr-2609300000000003\nstatus: accepted\ndrain_categories: [bug]\ndrain_severities: [minor]\ndrain_security: take\ndrain_remedy: required\n---\n"
	if err := os.WriteFile(loose, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, link := range map[string]func(repo string) error{
		"symlinked store": func(repo string) error {
			parent := filepath.Join(repo, ".abcd", "development", "decisions")
			if err := os.MkdirAll(parent, 0o755); err != nil {
				return err
			}
			return os.Symlink(outside, filepath.Join(parent, "adrs"))
		},
		"store symlinked inside the checkout": func(repo string) error {
			inside := filepath.Join(repo, "elsewhere")
			if err := os.MkdirAll(inside, 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(inside, "2609300000000003-rule.md"), []byte(body), 0o644); err != nil {
				return err
			}
			parent := filepath.Join(repo, ".abcd", "development", "decisions")
			if err := os.MkdirAll(parent, 0o755); err != nil {
				return err
			}
			return os.Symlink(filepath.FromSlash("../../../elsewhere"), filepath.Join(parent, "adrs"))
		},
		"symlinked record": func(repo string) error {
			dir := filepath.Join(repo, filepath.FromSlash(drainrule.ADRsRelDir))
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
			return os.Symlink(loose, filepath.Join(dir, "2609300000000003-rule.md"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			repo := captureLedgerRepo(t)
			if err := link(repo); err != nil {
				t.Fatal(err)
			}
			for _, args := range [][]string{{"drain", "--dry-run"}, {"drain", "--dry-run", "--json"}, {"drain"}} {
				var stdout, stderr bytes.Buffer
				code := Run(args, &stdout, &stderr)
				msg := stdout.String() + stderr.String()
				if code != 2 {
					t.Errorf("%v exited %d, want 2:\n%s", args, code, msg)
				}
				if !strings.Contains(msg, "nothing written") {
					t.Errorf("%v: the refusal does not say nothing was written:\n%s", args, msg)
				}
			}
		})
	}
}

// TestDrainDryRunSaysWhenTheAnchorIsUnknown: a checkout with no release tag
// cannot say whether a deferral is live, and the dry run says so above the
// records it hands back, naming how to fetch the tags.
func TestDrainDryRunSaysWhenTheAnchorIsUnknown(t *testing.T) {
	var buf bytes.Buffer
	renderDrainPlan(&buf, capture.DrainPlan{Record: "adr-1", Loosened: []string{}, AnchorUnknown: true})
	for _, want := range []string{"anchor: unknown", "no release tag", "git fetch --tags"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("the dry run does not say %q:\n%s", want, buf.String())
		}
	}
}

// TestDrainDryRunSaysWhenTheAnchorIsStale: a checkout lacking the tag a
// deferral names says its anchor is stale above the records it hands back,
// naming the tag and how to fetch it.
func TestDrainDryRunSaysWhenTheAnchorIsStale(t *testing.T) {
	var buf bytes.Buffer
	renderDrainPlan(&buf, capture.DrainPlan{Record: "adr-1", Loosened: []string{}, Anchor: "v0.1.0", AnchorStale: "v0.2.0"})
	for _, want := range []string{"anchor: v0.1.0 is stale", "v0.2.0", "git fetch --tags"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("the dry run does not say %q:\n%s", want, buf.String())
		}
	}
	if strings.Contains(buf.String(), "a deferral past it is live") {
		t.Errorf("a stale anchor is called the live one:\n%s", buf.String())
	}
}

// TestDrainHandsBackADeferralPastATagTheCheckoutLacks is the stale anchor at
// the front door: a checkout tagged v0.1.0 alone, holding a record deferred
// past v0.2.0, hands that record back in the dry run and in --json, and the
// bare verb still refuses to start with nothing written.
func TestDrainHandsBackADeferralPastATagTheCheckoutLacks(t *testing.T) {
	repo := drainRuleRepo(t, drainrule.ProposalFrontmatter())
	gitCommitAt(t, repo, "root")
	gitCmd(t, repo, "tag", "v0.1.0")
	id := captureWithRemedy(t, "a nil map is written before it is made", "--category", "bug", "--remedy", "make the map first")
	matches, _ := filepath.Glob(filepath.Join(repo, ".abcd", "work", "issues", "open", id+"-*.md"))
	if len(matches) != 1 {
		t.Fatalf("no record for %s", id)
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	deferred := strings.Replace(string(raw), "\nslug: ", "\ndeferred_after: \"v0.2.0\"\ndeferral_reason: a person's reason\nslug: ", 1)
	if err := os.WriteFile(matches[0], []byte(deferred), 0o644); err != nil {
		t.Fatal(err)
	}
	before := ledgerIssueCount(t, repo)

	var stdout, stderr bytes.Buffer
	if code := Run([]string{"drain", "--list"}, &stdout, &stderr); code != 0 {
		t.Fatalf("dry run exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	for _, want := range []string{"anchor: v0.1.0 is stale", "handback", id, "anchor stale", "git fetch --tags"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("the dry run does not say %q:\n%s", want, stdout.String())
		}
	}

	stdout.Reset()
	stderr.Reset()
	if code := Run([]string{"drain", "--dry-run", "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("--json exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	var out struct {
		Anchor       string `json:"anchor"`
		AnchorStale  string `json:"anchor_stale"`
		Dispositions []struct {
			ID, Outcome, Reason string
		} `json:"dispositions"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		t.Fatalf("--json is not JSON: %v\n%s", err, stdout.String())
	}
	if out.Anchor != "v0.1.0" || out.AnchorStale != "v0.2.0" {
		t.Errorf("--json anchor %q, anchor_stale %q; want v0.1.0 and v0.2.0", out.Anchor, out.AnchorStale)
	}
	if len(out.Dispositions) != 1 || out.Dispositions[0].Outcome != "handback" || !strings.Contains(out.Dispositions[0].Reason, "git fetch --tags") {
		t.Errorf("--json dispositions: %+v", out.Dispositions)
	}

	stdout.Reset()
	stderr.Reset()
	if code := Run([]string{"drain"}, &stdout, &stderr); code != 2 || !strings.Contains(stdout.String()+stderr.String(), "nothing written") {
		t.Errorf("the bare verb exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	if after := ledgerIssueCount(t, repo); after != before {
		t.Errorf("the ledger holds %d records after the drain, %d before", after, before)
	}
}

// TestDrainRefusesControlRunesInItsStoredText (iss-2610121505153157): a drain
// state whose judgement reason, or a hand-back's question or home, carries
// U+202E or U+009B is refused at the drain stage, exit 2, and no raw rune
// reaches the --json stream; the state the drain wrote still round-trips.
func TestDrainRefusesControlRunesInItsStoredText(t *testing.T) {
	repo := drainRuleRepo(t, drainrule.ProposalFrontmatter())
	if err := os.MkdirAll(filepath.Join(repo, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	homeIsTheAccounts(t)
	id := captureWithRemedy(t, "a nil map is written before it is made", "--category", "bug", "--remedy", "make the map first")
	var judging struct {
		Judging struct {
			RemedySHA256 string `json:"remedy_sha256"`
			Answer       string `json:"answer"`
		} `json:"judging"`
	}
	if err := json.Unmarshal([]byte(mustImplement(t, "drain", "--max", "1", "--json")), &judging); err != nil || judging.Judging.Answer == "" {
		t.Fatalf("the drain awaits a judgement: %v", err)
	}
	answer, _ := json.Marshal(map[string]any{"schema_version": 1, "issue": id, "remedy_sha256": judging.Judging.RemedySHA256,
		"answer": "no", "reason": "an internal ordering fix"})
	if err := os.WriteFile(filepath.Join(repo, filepath.FromSlash(judging.Judging.Answer)), answer, 0o644); err != nil {
		t.Fatal(err)
	}
	mustImplement(t, "drain", "--judgement", judging.Judging.Answer, "--json")
	if out := mustImplement(t, "drain", "--json"); !strings.Contains(out, `"reason": "an internal ordering fix"`) {
		t.Fatalf("the drain's stored judgement round-trips: %s", out)
	}
	path := filepath.Join(repo, filepath.FromSlash(loop.DrainStateRel))
	good, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	route := func(field, bad string) func(map[string]any) {
		return func(doc map[string]any) {
			r := map[string]any{"issue": id, "from": "lane", "kind": "trust-rule", "route": "decision-record",
				"question": "should it?", "reason": "should it?", "wrote": "nothing: a flag in this summary"}
			r[field] = bad
			doc["hand_backs"] = append(doc["hand_backs"].([]any), r)
		}
	}
	for name, forge := range map[string]func(map[string]any){
		"judgement reason": func(doc map[string]any) {
			j := doc["judgements"].([]any)[0].(map[string]any)
			j["reason"] = "‮" + j["reason"].(string)
		},
		"hand-back question": route("question", "should it?\u009b"),
		"hand-back home":     route("home", "‮the parser's ADR"),
	} {
		var doc map[string]any
		if err := json.Unmarshal(good, &doc); err != nil {
			t.Fatal(err)
		}
		forge(doc)
		data, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, out, _ := implementCLI(t, "drain", "--json"); strings.ContainsAny(out, "‮\u009b") {
			t.Fatalf("%s: a raw control rune reaches the --json stream: %q", name, out)
		}
		ref := refusalDocs(t, 2, "drain", "--json")
		if ref["stage"] != "drain" || !strings.Contains(ref["reason"].(string), "text the drain never writes") {
			t.Fatalf("%s: the forged text is refused at the drain: %v", name, ref)
		}
	}
}

// TestDrainJSONCarriesNoRawRuneFromTheLedger (iss-2610121516552317): a
// record deferred past a tag carrying U+202E and U+009B, read with no release
// tag to judge it by, and a record whose frontmatter carries them, reach
// `drain --dry-run --json` and `drain --json` masked, and the drain state the
// move writes reads back.
func TestDrainJSONCarriesNoRawRuneFromTheLedger(t *testing.T) {
	repo := drainRuleRepo(t, drainrule.ProposalFrontmatter())
	if err := os.MkdirAll(filepath.Join(repo, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	captureWithRemedy(t, "a nil map is written before it is made", "--category", "bug", "--remedy", "make the map first")
	deferred := captureWithRemedy(t, "the lexer drops a token", "--category", "bug", "--remedy", "rewrite it")
	open := filepath.Join(repo, filepath.FromSlash(capture.LedgerRelPath), "open")
	matches, _ := filepath.Glob(filepath.Join(open, deferred+"-*.md"))
	if len(matches) != 1 {
		t.Fatalf("no open record for %s", deferred)
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	withDeferral := strings.Replace(string(raw), "\nslug: ", "\ndeferred_after: \"v0.1.0\u202e\u009b\"\ndeferral_reason: a person's reason\nslug: ", 1)
	if withDeferral == string(raw) {
		t.Fatal("the record names its slug")
	}
	if err := os.WriteFile(matches[0], []byte(withDeferral), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(open, "iss-7-broken.md"), []byte("---\nschema_version: \"1\u202e\u009b\"\nid: \"iss-7\"\n---\n\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"drain", "--dry-run", "--json"}, {"drain", "--json"}, {"drain", "--json"}} {
		code, out, errOut := implementCLI(t, args...)
		if code != 0 {
			t.Fatalf("%v exited %d:\n%s%s", args, code, out, errOut)
		}
		if strings.ContainsAny(out, "\u202e\u009b") {
			t.Fatalf("%v: a raw control rune reaches the --json stream: %q", args, out)
		}
		if !strings.Contains(out, "anchor unknown") || !strings.Contains(out, "unsupported schema_version") {
			t.Fatalf("%v: both records keep their dispositions: %s", args, out)
		}
	}
}

// TestARunsForgedHandBackTextIsRefusedOnEveryStream
// (iss-2610121516559163): a drain lane's run state whose stored hand-back
// carries U+202E or U+009B in its reason, home or kind is refused as the run's
// state, exit 2, by the `drain --json` move that would route it and by
// `implement record --json`, and no raw rune reaches either stream.
func TestARunsForgedHandBackTextIsRefusedOnEveryStream(t *testing.T) {
	repo := drainRuleRepo(t, drainrule.ProposalFrontmatter())
	if err := os.MkdirAll(filepath.Join(repo, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	homeIsTheAccounts(t)
	id := captureWithRemedy(t, "a nil map is written before it is made", "--category", "bug", "--remedy", "make the map first")
	var judging struct {
		Judging struct {
			RemedySHA256 string `json:"remedy_sha256"`
			Answer       string `json:"answer"`
		} `json:"judging"`
	}
	if err := json.Unmarshal([]byte(mustImplement(t, "drain", "--json")), &judging); err != nil || judging.Judging.Answer == "" {
		t.Fatalf("the drain awaits a judgement: %v", err)
	}
	answer, _ := json.Marshal(map[string]any{"schema_version": 1, "issue": id, "remedy_sha256": judging.Judging.RemedySHA256,
		"answer": "no", "reason": "an internal ordering fix"})
	if err := os.WriteFile(filepath.Join(repo, filepath.FromSlash(judging.Judging.Answer)), answer, 0o644); err != nil {
		t.Fatal(err)
	}
	var moved struct {
		Start struct {
			RunID string `json:"run_id"`
		} `json:"start"`
	}
	if err := json.Unmarshal([]byte(mustImplement(t, "drain", "--judgement", judging.Judging.Answer, "--json")), &moved); err != nil || moved.Start.RunID == "" {
		t.Fatalf("the judged move opens a lane: %v", err)
	}
	run := moved.Start.RunID
	path := filepath.Join(repo, filepath.FromSlash(loop.StateRelPath(run)))
	good, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ field, bad string }{
		{"reason", "the fix changes the record's shape‮"},
		{"home", "\u009bthe parser's ADR"},
		{"kind", "design-finding‮"},
	} {
		var doc map[string]any
		if err := json.Unmarshal(good, &doc); err != nil {
			t.Fatal(err)
		}
		hb := map[string]any{"at": "2026-10-12T09:00:00Z", "kind": "design-finding", "reason": "the fix changes the record's shape",
			"home": "the parser's ADR", "discarded": strings.Repeat("a", 40)}
		hb[c.field] = c.bad
		lane := doc["lanes"].([]any)[0].(map[string]any)
		lane["hand_back"], lane["stage"] = hb, "handed-back"
		data, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{{"drain", "--json"}, {"implement", "record", "--run", run, "--json"}} {
			if _, out, _ := implementCLI(t, args...); strings.ContainsAny(out, "‮\u009b") {
				t.Fatalf("%s, %v: a raw control rune reaches the --json stream: %q", c.field, args, out)
			}
			ref := refusalDocs(t, 2, args...)
			if ref["stage"] != "state" || !strings.Contains(ref["reason"].(string), "a hand-back the loop never writes") {
				t.Fatalf("%s, %v: the forged hand-back is refused as the run's state: %v", c.field, args, ref)
			}
		}
	}
}

// TestDrainHelpStatesThePromotedRule: the drain's help lists every field the
// rule reads, related_intents among them, and every hand-back that holds
// whatever the repository's record says: an issue linked to an intent
// (promoted, a consistency finding aside) as well as "Waits on" and a live
// deferral. A person's own build takes a promoted issue only where no other
// rule would hand it back (iss-2610251559234988), so the help is held to that
// qualifier too. The generated reference renders this text, so it is held too.
func TestDrainHelpStatesThePromotedRule(t *testing.T) {
	var asJSON bool
	long := strings.Join(strings.Fields(newDrainCommand(&asJSON).Long), " ")
	for _, want := range []string{
		"nothing open in blocked_by; no intent in related_intents",
		"is handed back as promoted",
		"the consistency pass files",
		"a person's own `abcd build <iss-N>` still takes it where no other rule would hand it back",
	} {
		if !strings.Contains(long, want) {
			t.Errorf("the drain help does not say %q:\n%s", want, long)
		}
	}
}

// TestDrainHelpNamesItsWaitAndRefusalFields: the drain's help names the
// fields a reader of its state and its lane's run finds: waiting_until and
// waiting with its two values, and the lane's refused, with how the stuck
// bound counts it. The generated reference renders this text, so it is held
// too.
func TestDrainHelpNamesItsWaitAndRefusalFields(t *testing.T) {
	var asJSON bool
	long := strings.Join(strings.Fields(newDrainCommand(&asJSON).Long), " ")
	for _, want := range []string{
		"writes waiting_until fifteen minutes on",
		`waiting, "cap" or "held"`,
		"refused in the run's state",
		"kept refusing at one stage for sixty minutes",
		"a land fence that cannot read origin",
		"a release being cut that holds merges are never counted",
		"a lane handed back is renewed by none",
	} {
		if !strings.Contains(long, want) {
			t.Errorf("the drain help does not say %q:\n%s", want, long)
		}
	}
}

// TestDrainHelpNamesTheNoFoundAtHandBackAndTheMergedFinish: the drain's help
// says what every move does beyond its lane (iss-2610251559309480): an issue
// whose found_at names no path is handed back before any judgement, and a
// lane parked at land whose head is on the default branch is finished, one a
// squash or rebase merged named for the person instead. The generated
// reference renders this text, so it is held too.
func TestDrainHelpNamesTheNoFoundAtHandBackAndTheMergedFinish(t *testing.T) {
	var asJSON bool
	long := strings.Join(strings.Fields(newDrainCommand(&asJSON).Long), " ")
	for _, want := range []string{
		"handing back as no-found-at, before any judgement, one whose found_at names no path",
		"also finishes, before its window clock is read, each lane parked at land whose pushed head is on the default branch",
		"a squash or rebase merged",
	} {
		if !strings.Contains(long, want) {
			t.Errorf("the drain help does not say %q:\n%s", want, long)
		}
	}
}

// TestDrainHelpStatesItsClausesPrecisely: the seven clauses of the drain's
// help iss-2610251559345278 found imprecise say what the code does: the
// unreadable disposition, the dry run's fall-back to the checkout's ledger,
// the lapsed judgement's cool-down, the discard's lane id and pull request,
// which moves renew, a max_live that may lower the cap, and the run lock a
// lane's start meets. The generated reference renders this text, so it is
// held too.
func TestDrainHelpStatesItsClausesPrecisely(t *testing.T) {
	var asJSON bool
	long := strings.Join(strings.Fields(newDrainCommand(&asJSON).Long), " ")
	for _, want := range []string{
		"listed as ineligible or unreadable",
		"when that branch cannot be read, it plans from the checkout's own ledger and says why",
		"and no sooner than five minutes after it was dropped",
		"`abcd implement step --run <run-id> --discard <lane-id>` removes a stuck lane's worktree and branch, closes its pull request and ends its run",
		"Every move that neither waits on origin nor stops at a given-up outage renews",
		"from 1 to 100, or your machine's config.json lowers it",
		"except a run's lock met as a lane starts, which passes that issue over as held",
	} {
		if !strings.Contains(long, want) {
			t.Errorf("the drain help does not say %q:\n%s", want, long)
		}
	}
}

// TestDrainHelpNamesEveryWayADriveEnds: the drive's help names each way a drive
// ends, those a bounded drive meets and those only a drive with no end time
// meets, so its list never reads as whole while it leaves one out. A stop
// stands for TerminalStopped, TerminalHalted and TerminalKilled.
func TestDrainHelpNamesEveryWayADriveEnds(t *testing.T) {
	var asJSON bool
	long := strings.Join(strings.Fields(newDrainCommand(&asJSON).Long), " ")
	const pastEightHours = "One with no end time also ends on a wait that runs, or would run, past eight hours"
	for ending, want := range map[string]string{
		loop.TerminalCap:         "It ends at its own cap",
		loop.TerminalStopped:     "on a stop",
		loop.TerminalUntil:       "at its end time",
		loop.TerminalRefused:     "on a move refused in a way it cannot go past",
		loop.TerminalWall:        "when a check made before a stage does not hold",
		loop.TerminalPassedLanes: "when the only lanes left in progress are ones it passed over, since it may not save them; where one of those is a lane it set aside, having waited on it as long as pace.stuck_minutes, it waits instead and tries that lane again once an hour",
		loop.DrainStoppedEmpty:   "A drive with no end time, and a drain a session steps, still stop as empty",
		loop.TerminalOutage:      pastEightHours,
		loop.TerminalLimited:     pastEightHours,
		loop.TerminalWaited:      pastEightHours,
		loop.DrainStoppedOutage:  "when a run gives up on a lost connection",
		loop.DrainStoppedOrigin:  "the drain gives up waiting on origin",
	} {
		if !strings.Contains(long, want) {
			t.Errorf("the drive's help does not name the %q ending: want %q in\n%s", ending, want, long)
		}
	}
}

// TestDrainListsTakeOverInItsHelpAndTheReference: `--take-over` is a drain
// flag (spc-2610161044461448 step 15), listed in its help and in the
// generated CLI reference, and the dry run refuses it.
func TestDrainListsTakeOverInItsHelpAndTheReference(t *testing.T) {
	help := string(runCLI(t, "explain", "drain"))
	if !strings.Contains(help, "--take-over") {
		t.Fatalf("drain --help lists --take-over:\n%s", help)
	}
	ref := GenerateReference()
	start := strings.Index(ref, "## `abcd drain`")
	if start < 0 {
		t.Fatal("the reference has no drain section")
	}
	section := ref[start:]
	if end := strings.Index(section[1:], "\n## "); end > 0 {
		section = section[:end+1]
	}
	if !strings.Contains(section, "--take-over") {
		t.Fatalf("the reference's drain section lists --take-over:\n%s", section)
	}
}

// TestDrainSkipHoldsAnIssueBackWithItsReason (spc-2609212015054359 step 4;
// iss-2610090642385898): a bare drain given --skip and --reason passes the
// issue over with check "skipped" and the reason, in text and --json; --skip
// without --reason, and any skip flag on the dry run, exit 2.
func TestDrainSkipHoldsAnIssueBackWithItsReason(t *testing.T) {
	repo := drainRuleRepo(t, drainrule.ProposalFrontmatter())
	if err := os.MkdirAll(filepath.Join(repo, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	// The held issue's category comes first in the drain order, so the move
	// reaches it before the other's judgement whatever the ids' random tails:
	// two captures in one second would otherwise order by those alone.
	held := captureWithRemedy(t, "a nil map is written before it is made", "--category", "tech-debt", "--remedy", "make the map first")
	other := captureWithRemedy(t, "the page names the flag twice", "--category", "bug", "--remedy", "name it once")

	for _, args := range [][]string{
		{"drain", "--skip", held},
		{"drain", "--reason", "why"},
		{"drain", "--dry-run", "--skip", held, "--reason", "why"},
		{"drain", "--dry-run", "--unskip", held},
	} {
		var stdout, stderr bytes.Buffer
		if code := Run(args, &stdout, &stderr); code != 2 {
			t.Errorf("%v exited %d, want 2:\n%s%s", args, code, stdout.String(), stderr.String())
		}
	}
	if _, err := os.Stat(filepath.Join(repo, filepath.FromSlash(loop.DrainStateRel))); err == nil {
		t.Fatal("a refused skip writes no drain state")
	}

	var stdout, stderr bytes.Buffer
	if code := Run([]string{"drain", "--skip", held, "--reason", "a peer's fix is in flight", "--full"}, &stdout, &stderr); code != 0 {
		t.Fatalf("drain --skip exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	for _, want := range []string{"held back: " + held, "passed: " + held + " (skipped)", ", the reason given \"a peer's fix is in flight\"\n",
		", the reason given \"a peer's fix is in flight\"; passed over", "awaiting the host judgement on " + other} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("the move does not carry %q:\n%s", want, stdout.String())
		}
	}
	stdout.Reset()
	stderr.Reset()
	if code := Run([]string{"drain", "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("drain --json exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	var res struct {
		Passed []struct {
			ID     string `json:"id"`
			Check  string `json:"check"`
			Reason string `json:"reason"`
		} `json:"passed"`
		Skips []struct {
			Target string `json:"target"`
			Reason string `json:"reason"`
		} `json:"skips"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		t.Fatalf("--json is not JSON: %v\n%s", err, stdout.String())
	}
	if len(res.Skips) != 1 || res.Skips[0].Target != held || len(res.Passed) != 1 || res.Passed[0].ID != held ||
		res.Passed[0].Check != loop.CheckSkipped || !strings.Contains(res.Passed[0].Reason, "a peer's fix is in flight") {
		t.Fatalf("--json carries the skip list and the pass-over: %+v", res)
	}
}

// TestDrainDryRunShowsTheMembersEachLeadWouldTake: under drain.bundle_max of
// 3, the dry run shows, under the issue that would lead, the members of its
// kind and place its next lane would take, says what may make the bundle
// smaller, and the --json envelope carries the cap and the bundles; with no
// setting it shows none, its text as before.
func TestDrainDryRunShowsTheMembersEachLeadWouldTake(t *testing.T) {
	repo := drainRuleRepo(t, drainrule.ProposalFrontmatter())
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, f := range []string{"internal/a/one.go", "internal/a/two.go", "internal/a/three.go", "internal/b/four.go"} {
		p := filepath.Join(repo, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("package x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	same := []string{
		captureWithRemedy(t, "a nil map is written before it is made", "--category", "bug", "--remedy", "make the map first", "--found-at", "internal/a/one.go"),
		captureWithRemedy(t, "a loop reads one past the end", "--category", "bug", "--severity", "nitpick", "--remedy", "stop at the length", "--found-at", "internal/a/two.go"),
		captureWithRemedy(t, "an error is dropped on close", "--category", "bug", "--remedy", "return the close error", "--found-at", "internal/a/three.go"),
	}
	elsewhere := captureWithRemedy(t, "a timer is never stopped", "--category", "bug", "--remedy", "stop the timer", "--found-at", "internal/b/four.go")
	otherKind := captureWithRemedy(t, "the comment names the old flag", "--category", "documentation", "--remedy", "name the new flag", "--found-at", "internal/a/one.go")

	type preview struct {
		BundleMax struct {
			Value int    `json:"value"`
			Layer string `json:"layer"`
		} `json:"bundle_max"`
		Bundles []struct {
			Lead    string   `json:"lead"`
			Members []string `json:"members"`
		} `json:"bundles"`
		BundleNote string `json:"bundle_note"`
	}
	read := func() (string, preview, []byte) {
		text := string(runCLI(t, "drain", "--list"))
		out := runCLI(t, "drain", "--dry-run", "--json")
		var pv preview
		if err := json.Unmarshal(out, &pv); err != nil {
			t.Fatalf("--json is not JSON: %v\n%s", err, out)
		}
		return text, pv, out
	}

	text, pv, out := read()
	if pv.BundleMax.Value != 1 || pv.BundleMax.Layer != "bundled" || len(pv.Bundles) != 0 || strings.Contains(string(out), `"bundles"`) {
		t.Fatalf("with no setting the cap is the bundled 1 and no bundle is shown: %s", out)
	}
	if strings.Contains(text, "would also take") || strings.Contains(text, "bundle") {
		t.Fatalf("with no setting the text shows no bundle:\n%s", text)
	}

	// The machine sets the cap; the repository may lower it, never raise it.
	machine := abcdhome.Path(home, "config.json")
	cfg := filepath.Join(repo, ".abcd", "config.json")
	for _, f := range []string{machine, cfg} {
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(machine, []byte(`{"drain":{"bundle_max":3}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte(`{"drain":{"bundle_max":8}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	text, pv, out = read()
	if pv.BundleMax.Value != 3 || pv.BundleMax.Layer != "machine" || !strings.Contains(text, "may only lower the cap, so it is ignored") {
		t.Fatalf("a repository figure above the machine's is ignored and named:\n%s\n%s", text, out)
	}
	if err := os.WriteFile(cfg, []byte(`{"drain":{"bundle_max":3}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	text, pv, out = read()
	if pv.BundleMax.Value != 3 || pv.BundleMax.Layer != "repo" || len(pv.Bundles) != 1 || !strings.Contains(pv.BundleNote, "reservation.max_live") {
		t.Fatalf("the envelope carries the cap, one bundle and what may make it smaller: %s", out)
	}
	got := append([]string{pv.Bundles[0].Lead}, pv.Bundles[0].Members...)
	slices.Sort(got)
	want := slices.Clone(same)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("the bundle is the three bugs in internal/a, leaving %s and %s alone: %v", elsewhere, otherKind, got)
	}
	lead := pv.Bundles[0].Lead
	lines := strings.Split(text, "\n")
	i := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, lead) && strings.Contains(l, "eligible") })
	if i < 0 || i+1 >= len(lines) || !strings.Contains(lines[i+1], "its lane would also take "+strings.Join(pv.Bundles[0].Members, ", ")) {
		t.Fatalf("the members are shown under the issue that would lead:\n%s", text)
	}
	for _, w := range []string{"drain.bundle_max is 3 (repo", "may make a bundle smaller", "reservation.max_live"} {
		if !strings.Contains(text, w) {
			t.Errorf("the text does not say %q:\n%s", w, text)
		}
	}
}

// The drain's summary of its bundles (itd-2611201450052326,
// spc-2611201455051897 step 4): each lane's line names its lead and members,
// the bundle the drain is forming is shown, and --json carries both; a lane of
// one prints the line it always has.

// bundledDrainMove is a drain move with a lane of one, a bundle of three and
// a bundle forming.
func bundledDrainMove() drainMoveView {
	res := loop.DrainResult{State: loop.DrainStateRel, Rule: "adr-1", Order: "by category", Next: "drain again",
		Lanes: []loop.DrainLane{
			{Issue: "iss-2611010000000001", RunID: "run-2611010000000001", Outcome: loop.DrainLanePullRequest, PR: 7},
			{Issue: "iss-2611010000000002", RunID: "run-2611010000000002", Outcome: loop.DrainLaneInProgress,
				Bundle: []string{"iss-2611010000000003", "iss-2611010000000004"}},
		}}
	return drainMoveView{DrainResult: res, Forming: formingView(&loop.DrainForming{Lead: "iss-2611010000000005",
		Members: []loop.DrainFormingMember{{Issue: "iss-2611010000000006"}}})}
}

// TestADrainLaneLineNamesItsLeadAndMembers: a bundle's line names its lead
// and every member; a lane of one prints today's line, byte for byte.
func TestADrainLaneLineNamesItsLeadAndMembers(t *testing.T) {
	var b bytes.Buffer
	renderDrainMove(&b, bundledDrainMove())
	text := b.String()
	if !strings.Contains(text, "\n    iss-2611010000000001  run-2611010000000001  pull-request (pull request #7)\n") {
		t.Errorf("a lane of one prints the line it always has:\n%s", text)
	}
	want := "    iss-2611010000000002  run-2611010000000002  in-progress; a bundle of 3: lead iss-2611010000000002, members iss-2611010000000003, iss-2611010000000004\n"
	if !strings.Contains(text, want) {
		t.Errorf("a bundle's line names its lead and members, want %q:\n%s", want, text)
	}
}

// TestTheDrainSummaryShowsTheBundleForming: the text names the bundle forming,
// its lead and the members taken so far, or that none is yet; --json carries
// it in `forming` and each lane's members in `bundle`, and a move forming
// nothing carries no `forming` and no line.
func TestTheDrainSummaryShowsTheBundleForming(t *testing.T) {
	v := bundledDrainMove()
	var b bytes.Buffer
	renderDrainMove(&b, v)
	if want := "  forming: a bundle led by iss-2611010000000005, with iss-2611010000000006 so far, each held until its lane opens\n"; !strings.Contains(b.String(), want) {
		t.Errorf("the text shows the bundle forming, want %q:\n%s", want, b.String())
	}

	var j bytes.Buffer
	if err := render(&j, true, v, nil); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Lanes []struct {
			Issue  string   `json:"issue"`
			Bundle []string `json:"bundle"`
		} `json:"lanes"`
		Forming *struct {
			Lead    string   `json:"lead"`
			Members []string `json:"members"`
		} `json:"forming"`
		Next string `json:"next"`
	}
	if err := json.Unmarshal(j.Bytes(), &got); err != nil {
		t.Fatalf("--json is not JSON: %v\n%s", err, j.Bytes())
	}
	if got.Next != "drain again" || len(got.Lanes) != 2 || got.Lanes[0].Bundle != nil ||
		!slices.Equal(got.Lanes[1].Bundle, []string{"iss-2611010000000003", "iss-2611010000000004"}) {
		t.Errorf("--json keeps the move's payload and each lane's members: %s", j.Bytes())
	}
	if got.Forming == nil || got.Forming.Lead != "iss-2611010000000005" || !slices.Equal(got.Forming.Members, []string{"iss-2611010000000006"}) {
		t.Errorf("--json carries the bundle forming: %s", j.Bytes())
	}

	v.Forming = formingView(&loop.DrainForming{Lead: "iss-2611010000000005"})
	b.Reset()
	renderDrainMove(&b, v)
	if want := "  forming: a bundle led by iss-2611010000000005, no member yet, its hold kept until its lane opens\n"; !strings.Contains(b.String(), want) {
		t.Errorf("a bundle with no member yet says so, want %q:\n%s", want, b.String())
	}
	j.Reset()
	if err := render(&j, true, v, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(j.String(), `"members": []`) {
		t.Errorf("a bundle with no member yet carries an empty list, not null: %s", j.Bytes())
	}

	v.Forming = nil
	b.Reset()
	renderDrainMove(&b, v)
	j.Reset()
	if err := render(&j, true, v, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "forming") || strings.Contains(j.String(), `"forming"`) {
		t.Errorf("a move forming nothing shows no bundle forming:\n%s\n%s", b.String(), j.Bytes())
	}
}

// TestTheDrainVerbNamesTheBundleItIsForming: run as the verb, under a machine
// cap of 2, the move that takes the lead's no reads the bundle forming back
// from the drain's state and names it, in the text and in --json, while it
// asks over the candidate.
func TestTheDrainVerbNamesTheBundleItIsForming(t *testing.T) {
	repo := drainRuleRepo(t, drainrule.ProposalFrontmatter())
	if err := os.MkdirAll(filepath.Join(repo, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, f := range []string{"internal/a/one.go", "internal/a/two.go"} {
		p := filepath.Join(repo, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("package x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	machine := abcdhome.Path(home, "config.json")
	if err := os.MkdirAll(filepath.Dir(machine), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(machine, []byte(`{"drain":{"bundle_max":2}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	ids := []string{
		captureWithRemedy(t, "a nil map is written before it is made", "--category", "bug", "--remedy", "make the map first", "--found-at", "internal/a/one.go"),
		captureWithRemedy(t, "an error is dropped on close", "--category", "bug", "--remedy", "return the close error", "--found-at", "internal/a/two.go"),
	}
	// drain runs the verb, its stdout alone, as the person's terminal reads it.
	drain := func(args ...string) []byte {
		t.Helper()
		var stdout, stderr bytes.Buffer
		if code := Run(append([]string{"drain"}, args...), &stdout, &stderr); code != 0 {
			t.Fatalf("drain %v exited %d:\n%s%s", args, code, stdout.String(), stderr.String())
		}
		return stdout.Bytes()
	}
	type move struct {
		Judging struct {
			Issue        string `json:"issue"`
			RemedySHA256 string `json:"remedy_sha256"`
			Answer       string `json:"answer"`
		} `json:"judging"`
		Forming *struct {
			Lead    string   `json:"lead"`
			Members []string `json:"members"`
		} `json:"forming"`
	}
	var first move
	if err := json.Unmarshal(drain("--json"), &first); err != nil || !slices.Contains(ids, first.Judging.Issue) || first.Forming != nil {
		t.Fatalf("the first move asks over the lead and forms nothing yet: %v %+v", err, first)
	}
	lead := first.Judging.Issue
	answer, _ := json.Marshal(map[string]any{"schema_version": 1, "issue": lead, "remedy_sha256": first.Judging.RemedySHA256,
		"answer": "no", "reason": "an internal ordering fix"})
	if err := os.WriteFile(filepath.Join(repo, filepath.FromSlash(first.Judging.Answer)), answer, 0o644); err != nil {
		t.Fatal(err)
	}
	text := string(drain("--judgement", first.Judging.Answer, "--full"))
	if want := "  forming: a bundle led by " + lead + ", no member yet, its hold kept until its lane opens\n"; !strings.Contains(text, want) {
		t.Fatalf("the move that takes the lead's no names the bundle forming, want %q:\n%s", want, text)
	}
	var again move
	if err := json.Unmarshal(drain("--json"), &again); err != nil || again.Forming == nil || again.Forming.Lead != lead || len(again.Forming.Members) != 0 {
		t.Fatalf("--json carries the bundle forming on the lead: %v %+v", err, again)
	}
	if again.Judging.Issue == lead || !slices.Contains(ids, again.Judging.Issue) {
		t.Fatalf("the drain asks over the candidate while the bundle forms: %+v", again)
	}
}

// TestDrainTakesInWork (itd-2611251809580662 step 2): --in-work is parsed and
// kept on the drain it begins, shown in the move's summary and in --json, in
// the help and in the generated reference; it is refused with --dry-run, with
// --drive, and outside 1 to 10.
func TestDrainTakesInWork(t *testing.T) {
	repo := drainRuleRepo(t, drainrule.ProposalFrontmatter())
	if err := os.MkdirAll(filepath.Join(repo, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	captureWithRemedy(t, "a nil map is written before it is made", "--category", "bug", "--remedy", "make the map first")
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"drain", "--in-work", "3", "--full"}, &stdout, &stderr); code != 0 {
		t.Fatalf("drain --in-work 3 exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "lanes: 0 opened; 0 of 3 lanes in work (--in-work)") {
		t.Errorf("the summary names the lanes in work against the flag's limit:\n%s", stdout.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := Run([]string{"drain", "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("drain --json exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	var res struct {
		InWork struct {
			Count  int    `json:"count"`
			Limit  int    `json:"limit"`
			Layer  string `json:"layer"`
			Origin string `json:"origin"`
		} `json:"in_work"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil || res.InWork.Limit != 3 || res.InWork.Layer != "flag" || res.InWork.Origin != "--in-work 3" {
		t.Fatalf("--json carries the limit the drain began with: %v %+v\n%s", err, res, stdout.String())
	}
	for _, args := range [][]string{{"drain", "--dry-run", "--in-work", "2"}, {"drain", "--drive", "--in-work", "2"},
		{"drain", "--in-work", "0"}, {"drain", "--in-work", "11"}} {
		stdout.Reset()
		stderr.Reset()
		if code := Run(args, &stdout, &stderr); code != 2 {
			t.Errorf("%v exited %d, want 2:\n%s%s", args, code, stdout.String(), stderr.String())
		}
	}
	help := string(runCLI(t, "explain", "drain"))
	if !strings.Contains(help, "--in-work") || !strings.Contains(strings.Join(strings.Fields(help), " "), "drain.in_work_max") {
		t.Fatalf("drain --help lists --in-work and drain.in_work_max:\n%s", help)
	}
	if ref := GenerateReference(); !strings.Contains(ref, "--in-work") {
		t.Fatal("the generated reference lists --in-work")
	}
}
