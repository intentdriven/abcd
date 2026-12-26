package capture

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/forgerepo"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// The reported_in field (itd-2612251109551385): the address of the outside
// report an issue came from, in the repository origin names, with the sentence
// that says the fix acknowledges the reporter.

const (
	reportOrigin = "https://github.com/o/r.git"
	report7      = "https://github.com/o/r/issues/7"
	report9      = "https://github.com/o/r/pull/9"
	ackSentence  = "Please credit whoever reported this in the same change that fixes it."
)

// reportedLedger is a ledger in a repository whose origin is reportOrigin.
func reportedLedger(t *testing.T) (string, string) {
	t.Helper()
	repo := gittest.NewRepo(t)
	repo.Git("remote", "add", "origin", reportOrigin)
	return repo.Root(), filepath.Join(repo.Root(), LedgerRelPath)
}

func reportCapture(repo, ir string, addrs ...string) (CaptureResult, error) {
	return Capture(CaptureRequest{
		RepoRoot: repo, IssuesRoot: ir, Text: "the help text says colour", Severity: SeverityMinor,
		Category: "documentation", Source: "manual-test", Slug: "help-colour", FoundDuring: "t",
		Remedy: "spell colour the British way", ReportedIn: addrs,
	})
}

func readReportedRecord(t *testing.T, repo, rel string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repo, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func openIssue(t *testing.T, repo, ir, id string) Issue {
	t.Helper()
	lr, err := List(ListRequest{RepoRoot: repo, IssuesRoot: ir, State: StateOpen})
	if err != nil {
		t.Fatal(err)
	}
	for _, iss := range lr.Issues {
		if iss.ID == id {
			return iss
		}
	}
	t.Fatalf("%s is not readable: %+v", id, lr.Skipped)
	return Issue{}
}

func TestCaptureReportedInWritesTheFieldAndTheSentence(t *testing.T) {
	repo, ir := reportedLedger(t)
	res, err := reportCapture(repo, ir, "  "+strings.Replace(report7, "github.com", "GitHub.com", 1)+"  ", report7, report9)
	if err != nil {
		t.Fatalf("Capture: %v", err)
	}
	raw := readReportedRecord(t, repo, res.Path)
	if !strings.Contains(raw, "\nreported_in: [\""+report7+"\", \""+report9+"\"]\n") {
		t.Fatalf("the field is not written from the checked parts, without doubles:\n%s", raw)
	}
	if !strings.HasSuffix(raw, "\nthe help text says colour\n\n"+ackSentence+"\n") {
		t.Fatalf("the sentence is not the last body paragraph:\n%s", raw)
	}
	if strings.Join(res.ReportedIn, " ") != report7+" "+report9 {
		t.Errorf("result.ReportedIn = %v", res.ReportedIn)
	}
	got := openIssue(t, repo, ir, res.ID)
	if strings.Join(got.ReportedIn, " ") != report7+" "+report9 {
		t.Errorf("read back %v", got.ReportedIn)
	}
}

func TestCaptureRefusesAnAddressNamingTheRuleAndNotTheValue(t *testing.T) {
	for name, value := range map[string]string{
		"a name":            "Jane Reporter",
		"a mail address":    "jane@example.org",
		"an advisory":       "https://github.com/o/r/security/advisories/GHSA-aaaa-bbbb-cccc",
		"plain http":        "http://github.com/o/r/issues/1",
		"a query":           "https://github.com/o/r/issues/1?by=jane",
		"a fragment":        "https://github.com/o/r/issues/1#jane",
		"another host":      "https://forge.example.org/o/r/issues/1",
		"a look-alike host": "https://github.com.evil.example/o/r/issues/1",
		"another repo":      "https://github.com/o/other/issues/1",
		"empty":             "  ",
	} {
		repo, ir := reportedLedger(t)
		_, err := reportCapture(repo, ir, value)
		if !errors.Is(err, ErrRequestRefused) {
			t.Errorf("%s: err = %v, want a request refusal", name, err)
			continue
		}
		if v := strings.TrimSpace(value); v != "" && strings.Contains(err.Error(), v) {
			t.Errorf("%s: the refusal repeats the value: %v", name, err)
		}
		if _, err := os.Stat(ir); !os.IsNotExist(err) {
			t.Errorf("%s: a refused capture wrote the ledger (%v)", name, err)
		}
	}
	// No origin to compare with is its own rule, said only where git answers
	// that there is none.
	bare := gittest.NewRepo(t)
	_, err := reportCapture(bare.Root(), filepath.Join(bare.Root(), LedgerRelPath), report7)
	if !errors.Is(err, ErrRequestRefused) || !errors.Is(err, forgerepo.ErrReportNoOrigin) {
		t.Errorf("with no origin: err = %v", err)
	}
}

// A git that fails leaves the address unchecked: the refusal says that git
// could not read where origin is, never that there is no origin. An address
// that fails on its text alone is still refused for that.
func TestAReportAddressIsRefusedWhereGitCannotSayWhereOriginIs(t *testing.T) {
	repo, ir := ledger(t) // no checkout, so git fails
	_, err := reportCapture(repo, ir, report7)
	if !errors.Is(err, ErrRequestRefused) || !errors.Is(err, errOriginUnread) ||
		errors.Is(err, forgerepo.ErrReportNoOrigin) || errors.Is(err, gitutil.ErrGitTimedOut) {
		t.Fatalf("err = %v, want the refusal for an origin git could not read", err)
	}
	if strings.Contains(err.Error(), "o/r") {
		t.Errorf("the refusal repeats the address: %v", err)
	}
	if _, err := reportCapture(repo, ir, "jane@example.org"); !errors.Is(err, forgerepo.ErrReportNotHTTPS) {
		t.Errorf("a mail address: err = %v, want the rule on its text", err)
	}
	if _, err := os.Stat(ir); !os.IsNotExist(err) {
		t.Errorf("a refused capture wrote the ledger (%v)", err)
	}
}

func TestAddReportAddsAnAddressToAnOpenIssue(t *testing.T) {
	repo, ir := reportedLedger(t)
	res, err := reportCapture(repo, ir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := AddReport(ReportRequest{RepoRoot: repo, IssuesRoot: ir, ID: res.ID, Address: report7})
	if err != nil {
		t.Fatalf("AddReport: %v", err)
	}
	if got.AlreadyThere || got.Status != StateOpen || strings.Join(got.ReportedIn, " ") != report7 {
		t.Errorf("result = %+v", got)
	}
	raw := readReportedRecord(t, repo, res.Path)
	if !strings.Contains(raw, "\nreported_in: [\""+report7+"\"]\n") || !strings.HasSuffix(raw, "\n\n"+ackSentence+"\n") {
		t.Fatalf("record:\n%s", raw)
	}
	again, err := AddReport(ReportRequest{RepoRoot: repo, IssuesRoot: ir, ID: res.ID,
		Address: "https://GitHub.com/O/R/issues/7"})
	if err != nil || !again.AlreadyThere {
		t.Fatalf("an address already there: %+v, %v", again, err)
	}
	if readReportedRecord(t, repo, res.Path) != raw {
		t.Error("an address already there rewrote the record")
	}
	if _, err := AddReport(ReportRequest{RepoRoot: repo, IssuesRoot: ir, ID: res.ID, Address: report9}); err != nil {
		t.Fatal(err)
	}
	if got := openIssue(t, repo, ir, res.ID); strings.Join(got.ReportedIn, " ") != report7+" "+report9 {
		t.Errorf("after the second: %v", got.ReportedIn)
	}
	if n := strings.Count(readReportedRecord(t, repo, res.Path), ackSentence); n != 1 {
		t.Errorf("the sentence stands %d times", n)
	}
}

func TestAddReportRefusals(t *testing.T) {
	repo, ir := reportedLedger(t)
	res, err := reportCapture(repo, ir)
	if err != nil {
		t.Fatal(err)
	}
	before := readReportedRecord(t, repo, res.Path)
	for name, req := range map[string]ReportRequest{
		"a bad address":         {ID: res.ID, Address: "jane@example.org"},
		"another repository":    {ID: res.ID, Address: "https://github.com/o/other/issues/1"},
		"the arguments swapped": {ID: "https://github.com/o/r/issues/1", Address: res.ID},
	} {
		req.RepoRoot, req.IssuesRoot = repo, ir
		_, err := AddReport(req)
		if !errors.Is(err, ErrRequestRefused) {
			t.Errorf("%s: err = %v", name, err)
			continue
		}
		for _, v := range []string{"jane", "o/other", "o/r/issues"} {
			if strings.Contains(err.Error(), v) {
				t.Errorf("%s: the refusal repeats a value: %v", name, err)
			}
		}
	}
	if readReportedRecord(t, repo, res.Path) != before {
		t.Error("a refused call rewrote the record")
	}
	if _, err := Resolve(ResolveRequest{RepoRoot: repo, IssuesRoot: ir, ID: res.ID, Resolution: "spelt it",
		Impact: "fix", Grounds: "pursued: the help now spells colour, shown wrong if it does not"}); err != nil {
		t.Fatal(err)
	}
	if _, err := AddReport(ReportRequest{RepoRoot: repo, IssuesRoot: ir, ID: res.ID, Address: report7}); !errors.Is(err, ErrTransitionConflict) {
		t.Errorf("a resolved record: err = %v, want a transition conflict", err)
	}
	if _, err := AddReport(ReportRequest{RepoRoot: repo, IssuesRoot: ir, ID: "iss-999999", Address: report7}); !errors.Is(err, ErrUnknownIssueID) {
		t.Errorf("an unknown id: %v", err)
	}
}

// slowOrigin puts a git first on PATH that answers where origin is only after
// five seconds, and every other question at once, and gives the asking a fifth
// of a second.
func slowOrigin(t *testing.T) {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	script := "#!/bin/sh\n" +
		"case \"$*\" in\n" +
		"*'remote get-url origin') /bin/sleep 5 ;;\n" +
		"esac\n" +
		"exec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	was := originAskTimeout
	originAskTimeout = 200 * time.Millisecond
	t.Cleanup(func() { originAskTimeout = was })
}

// A git that does not say where origin is in time leaves the address
// unchecked: both writes that take one refuse it, say that git did not answer,
// and write nothing.
func TestAReportAddressIsRefusedWhereGitDoesNotAnswerInTime(t *testing.T) {
	repo, ir := reportedLedger(t)
	res, err := reportCapture(repo, ir)
	if err != nil {
		t.Fatal(err)
	}
	before := readReportedRecord(t, repo, res.Path)
	slowOrigin(t)

	_, addErr := AddReport(ReportRequest{RepoRoot: repo, IssuesRoot: ir, ID: res.ID, Address: report7})
	_, captureErr := reportCapture(repo, ir, report7)
	for name, err := range map[string]error{"AddReport": addErr, "Capture": captureErr} {
		if !errors.Is(err, ErrRequestRefused) || !errors.Is(err, errOriginUnread) ||
			!errors.Is(err, gitutil.ErrGitTimedOut) || errors.Is(err, forgerepo.ErrReportNoOrigin) {
			t.Errorf("%s: err = %v, want the refusal for a git that did not answer in time", name, err)
			continue
		}
		if strings.Contains(err.Error(), "o/r") {
			t.Errorf("%s: the refusal repeats the address: %v", name, err)
		}
	}
	if readReportedRecord(t, repo, res.Path) != before {
		t.Error("a refused call rewrote the record")
	}
	held, err := os.ReadDir(filepath.Join(ir, "open"))
	if err != nil {
		t.Fatal(err)
	}
	if len(held) != 1 {
		t.Errorf("%d open records, want the one filed before git stopped answering", len(held))
	}
}

// writeReported writes an open record by hand with the given extra frontmatter
// lines and body.
func writeReported(t *testing.T, ir, id, extra, body string) {
	t.Helper()
	p := filepath.Join(ir, "open", id+"-s.md")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	text := "---\nschema_version: 1\nid: " + id + "\nslug: s\nseverity: minor\ncategory: bug\nsource: manual-test\nfound_during: t\n" + extra + "---\n\n" + body
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReportedSentenceIsWrittenOnlyWhereTheBodyLacksIt(t *testing.T) {
	repo, ir := reportedLedger(t)
	carried := "Also reported in " + report7 + ". Please credit whoever reported this in the same change\nthat fixes it.\n"
	writeReported(t, ir, "iss-1", "", carried)
	writeReported(t, ir, "iss-2", "", "A body.\n\n## Grounds\n\n- pursued: the fix lands and the text shows it\n")
	for _, id := range []string{"iss-1", "iss-2"} {
		if _, err := AddReport(ReportRequest{RepoRoot: repo, IssuesRoot: ir, ID: id, Address: report7}); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
	one := readReportedRecord(t, repo, ".abcd/work/issues/open/iss-1-s.md")
	if strings.Contains(one, ackSentence) || strings.Count(one, "Please credit whoever reported this") != 1 {
		t.Errorf("a body that carries the sentence gained a second:\n%s", one)
	}
	two := readReportedRecord(t, repo, ".abcd/work/issues/open/iss-2-s.md")
	if !strings.Contains(two, "A body.\n\n"+ackSentence+"\n\n## Grounds\n\n- pursued: the fix lands and the text shows it\n") {
		t.Errorf("the sentence is not the last paragraph ahead of the Grounds section:\n%s", two)
	}
}

func TestAHandWrittenFieldOfAWrongShapeIsRefusedNamingTheRuleNotTheValue(t *testing.T) {
	repo, ir := reportedLedger(t)
	bad := map[string]string{
		"iss-1":  "reported_in: [\"Jane Reporter\"]\n",
		"iss-2":  "reported_in: [\"jane@example.org\"]\n",
		"iss-3":  "reported_in: [\"https://github.com/o/r/security/advisories/GHSA-jane\"]\n",
		"iss-4":  "reported_in: [\"http://github.com/o/r/issues/1?jane\"]\n",
		"iss-5":  "reported_in: [\"https://github.com/o/r/issues/1#jane\"]\n",
		"iss-6":  "reported_in: \"jane@example.org\"\n",
		"iss-7":  "reported_in:\n  - jane@example.org\n",
		"iss-8":  "reported_in:\n- jane@example.org\n",
		"iss-9":  "reported_in:\n  jane: x\n",
		"iss-10": "reported_in: []\n  - jane@example.org\n",
		"iss-11": "reported_in:\n- jane: example\n",
	}
	for id, extra := range bad {
		writeReported(t, ir, id, extra, "body\n")
	}
	writeReported(t, ir, "iss-12", "reported_in: [\"https://github.com/o/other/issues/1\"]\n", "body\n")
	lr, err := List(ListRequest{RepoRoot: repo, IssuesRoot: ir, State: StateAll})
	if err != nil {
		t.Fatal(err)
	}
	if len(lr.Issues) != 1 || lr.Issues[0].ID != "iss-12" {
		t.Errorf("want only the record of another repository to read, got %+v", lr.Issues)
	}
	if len(lr.Skipped) != len(bad) {
		t.Fatalf("skipped %d records, want %d: %+v", len(lr.Skipped), len(bad), lr.Skipped)
	}
	for _, s := range lr.Skipped {
		if strings.Contains(strings.ToLower(s.Error), "jane") {
			t.Errorf("%s: the refusal repeats the value: %s", s.Path, s.Error)
		}
		if !strings.Contains(s.Error, "reported_in") {
			t.Errorf("%s: the refusal does not name the field: %s", s.Path, s.Error)
		}
	}
}

func TestPromoteCarriesTheAddressIntoANewDraftAndAnExistingIntent(t *testing.T) {
	repo, ir := reportedLedger(t)
	res, err := reportCapture(repo, ir, report7)
	if err != nil {
		t.Fatal(err)
	}
	minted, err := Promote(PromoteRequest{RepoRoot: repo, IssuesRoot: ir, ID: res.ID})
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	draft := readReportedRecord(t, repo, minted.IntentPath)
	if !strings.Contains(draft, "\nreported_in: [\""+report7+"\"]\n") {
		t.Errorf("the draft carries no address:\n%s", draft)
	}
	why, _, _ := strings.Cut(draft, "## Mechanism")
	_, why, _ = strings.Cut(why, "## Why This Matters")
	if !strings.Contains(why, "\n\n"+ackSentence+"\n\n") {
		t.Errorf("the draft carries no sentence under Why This Matters:\n%s", draft)
	}

	// --intent on an intent that already holds another address keeps both, once.
	other, err := Capture(CaptureRequest{
		RepoRoot: repo, IssuesRoot: ir, Text: "the colour flag is missing", Severity: SeverityMinor,
		Category: "documentation", Source: "manual-test", Slug: "flag", FoundDuring: "t", Remedy: "add it",
		ReportedIn: []string{report9, report7},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Promote(PromoteRequest{RepoRoot: repo, IssuesRoot: ir, ID: other.ID, LinkIntent: minted.IntentID}); err != nil {
		t.Fatalf("Promote --intent: %v", err)
	}
	draft = readReportedRecord(t, repo, minted.IntentPath)
	if !strings.Contains(draft, "\nreported_in: [\""+report7+"\", \""+report9+"\"]\n") {
		t.Errorf("the intent does not hold both, once each:\n%s", draft)
	}
	if n := strings.Count(draft, ackSentence); n != 1 {
		t.Errorf("the sentence stands %d times:\n%s", n, draft)
	}
}

func TestPromoteOntoAHandWrittenIntentAddsTheSentenceAndTheField(t *testing.T) {
	repo, ir := reportedLedger(t)
	res, err := reportCapture(repo, ir, report7)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(repo, ".abcd", "development", "intents", "drafts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	const body = "---\nid: itd-3\nslug: hand\nspec_id: null\nkind: null\n---\n\n# Hand\n\n## Why This Matters\n\nBecause.\n\n## Audit Notes\n\n_Empty._\n"
	if err := os.WriteFile(filepath.Join(dir, "itd-3-hand.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Promote(PromoteRequest{RepoRoot: repo, IssuesRoot: ir, ID: res.ID, LinkIntent: "itd-3"}); err != nil {
		t.Fatal(err)
	}
	got := readReportedRecord(t, repo, ".abcd/development/intents/drafts/itd-3-hand.md")
	if !strings.Contains(got, "reported_in: [\""+report7+"\"]\n") {
		t.Errorf("no field:\n%s", got)
	}
	if !strings.Contains(got, "Because.\n\n"+ackSentence+"\n\n## Audit Notes\n") {
		t.Errorf("the sentence is not the last paragraph of Why This Matters:\n%s", got)
	}
}

// A repository whose records carry no address prints and writes what it did.
func TestNoAddressLeavesCaptureAndPromoteAlone(t *testing.T) {
	repo, ir := reportedLedger(t)
	res, err := reportCapture(repo, ir)
	if err != nil {
		t.Fatal(err)
	}
	raw := readReportedRecord(t, repo, res.Path)
	if strings.Contains(raw, "reported_in") || strings.Contains(raw, ackSentence) || res.ReportedIn != nil {
		t.Fatalf("a capture with no address gained one:\n%s", raw)
	}
	minted, err := Promote(PromoteRequest{RepoRoot: repo, IssuesRoot: ir, ID: res.ID})
	if err != nil {
		t.Fatal(err)
	}
	draft := readReportedRecord(t, repo, minted.IntentPath)
	if strings.Contains(draft, "reported_in") || strings.Contains(draft, ackSentence) {
		t.Errorf("a draft promoted from a record with no address gained one:\n%s", draft)
	}
}

// An intent whose reported_in the address rule refuses takes no promotion: the
// issue and the intent stay as they were (dcn-2612251330480581).
func TestPromoteOntoAMalformedReportedInWritesNothing(t *testing.T) {
	repo, ir := reportedLedger(t)
	res, err := reportCapture(repo, ir, report7)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(repo, ".abcd", "development", "intents", "drafts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	const rel = ".abcd/development/intents/drafts/itd-3-hand.md"
	const body = "---\nid: itd-3\nslug: hand\nspec_id: null\nkind: null\nreported_in: [\"jane@example.org\"]\n---\n\n# Hand\n"
	if err := os.WriteFile(filepath.Join(repo, rel), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	issue := readReportedRecord(t, repo, res.Path)

	_, err = Promote(PromoteRequest{RepoRoot: repo, IssuesRoot: ir, ID: res.ID, LinkIntent: "itd-3"})
	if err == nil || !strings.Contains(err.Error(), "reported_in") || strings.Contains(err.Error(), "jane") {
		t.Fatalf("err = %v, want a refusal naming the field and not the value", err)
	}
	if got := readReportedRecord(t, repo, rel); got != body {
		t.Errorf("the intent changed:\n%s", got)
	}
	if got := readReportedRecord(t, repo, res.Path); got != issue {
		t.Errorf("the issue changed, or moved:\n%s", got)
	}
}
