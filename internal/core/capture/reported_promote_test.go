package capture

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// What a promotion does with the addresses an issue holds, and how many one
// record holds (itd-2612251109551385).

const (
	elsewhere  = "https://github.com/o/other/issues/1"
	aliasOrig  = "git@work:o/r.git"
	draftsPath = ".abcd/development/intents/drafts"
)

// writeHandIntent writes a draft by hand, with extra frontmatter lines.
func writeHandIntent(t *testing.T, repo, extra string) string {
	t.Helper()
	rel := draftsPath + "/itd-3-hand.md"
	if err := os.MkdirAll(filepath.Join(repo, draftsPath), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "---\nid: itd-3\nslug: hand\nspec_id: null\nkind: null\n" + extra + "---\n\n# Hand\n\n## Why This Matters\n\nBecause.\n"
	if err := os.WriteFile(filepath.Join(repo, rel), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return rel
}

// noIntent asserts that no draft was minted.
func noIntent(t *testing.T, repo string) {
	t.Helper()
	if files, _ := os.ReadDir(filepath.Join(repo, draftsPath)); len(files) != 0 {
		t.Errorf("a refused promotion minted %d drafts", len(files))
	}
}

func TestPromoteCarriesOnlyTheAddressesOfOrigin(t *testing.T) {
	repo, ir := reportedLedger(t)
	writeReported(t, ir, "iss-1", "reported_in: [\""+report7+"\", \""+elsewhere+"\"]\n", "one\n")
	writeReported(t, ir, "iss-2", "reported_in: [\""+elsewhere+"\"]\n", "two\n")

	got, err := Promote(PromoteRequest{RepoRoot: repo, IssuesRoot: ir, ID: "iss-1"})
	if err != nil {
		t.Fatal(err)
	}
	draft := readReportedRecord(t, repo, got.IntentPath)
	if strings.Join(got.ReportedIn, " ") != report7 || !strings.Contains(draft, "\nreported_in: [\""+report7+"\"]\n") || strings.Contains(draft, "o/other") {
		t.Errorf("ReportedIn = %v, want origin's address alone:\n%s", got.ReportedIn, draft)
	}

	got, err = Promote(PromoteRequest{RepoRoot: repo, IssuesRoot: ir, ID: "iss-2"})
	if err != nil {
		t.Fatal(err)
	}
	draft = readReportedRecord(t, repo, got.IntentPath)
	if got.ReportedIn != nil || strings.Contains(draft, "reported_in") || strings.Contains(draft, ackSentence) {
		t.Errorf("another repository's address reached the intent: %v\n%s", got.ReportedIn, draft)
	}
}

func TestPromoteOntoAnIntentCarriesNoAddressOfAnotherRepository(t *testing.T) {
	repo, ir := reportedLedger(t)
	writeReported(t, ir, "iss-2", "reported_in: [\""+elsewhere+"\"]\n", "two\n")
	rel := writeHandIntent(t, repo, "")
	got, err := Promote(PromoteRequest{RepoRoot: repo, IssuesRoot: ir, ID: "iss-2", LinkIntent: "itd-3"})
	if err != nil {
		t.Fatal(err)
	}
	if intent := readReportedRecord(t, repo, rel); got.ReportedIn != nil || strings.Contains(intent, "reported_in") || strings.Contains(intent, ackSentence) {
		t.Errorf("another repository's address reached the intent: %v\n%s", got.ReportedIn, intent)
	}
}

func TestPromoteWithNoOriginCarriesNoAddress(t *testing.T) {
	r := gittest.NewRepo(t)
	repo, ir := r.Root(), filepath.Join(r.Root(), LedgerRelPath)
	writeReported(t, ir, "iss-1", "reported_in: [\""+report7+"\"]\n", "one\n")
	got, err := Promote(PromoteRequest{RepoRoot: repo, IssuesRoot: ir, ID: "iss-1"})
	if err != nil {
		t.Fatal(err)
	}
	if draft := readReportedRecord(t, repo, got.IntentPath); got.ReportedIn != nil || strings.Contains(draft, "reported_in") || strings.Contains(draft, ackSentence) {
		t.Errorf("with no origin an address reached the intent: %v\n%s", got.ReportedIn, draft)
	}
}

func TestPromoteIsRefusedWhereOriginCannotBeAsked(t *testing.T) {
	repo, ir := reportedLedger(t)
	writeReported(t, ir, "iss-1", "reported_in: [\""+report7+"\"]\n", "one\n")
	issue := readReportedRecord(t, repo, ".abcd/work/issues/open/iss-1-s.md")
	slowOrigin(t)
	_, err := Promote(PromoteRequest{RepoRoot: repo, IssuesRoot: ir, ID: "iss-1"})
	if !errors.Is(err, ErrRequestRefused) || !errors.Is(err, gitutil.ErrGitTimedOut) || !errors.Is(err, errOriginUnread) {
		t.Fatalf("err = %v, want the refusal the other writes give", err)
	}
	noIntent(t, repo)
	if got := readReportedRecord(t, repo, ".abcd/work/issues/open/iss-1-s.md"); got != issue {
		t.Errorf("the issue changed:\n%s", got)
	}
}

// The reader accepts a key with blanks before its colon and the writer finds
// only the plain spelling: a promotion that has to write such a key writes
// nothing at all, and one that does not leaves the line as it stands.
func TestPromoteOntoAHandSpelledKeyWritesNothingOrKeepsOneKey(t *testing.T) {
	const issuePath = ".abcd/work/issues/open/iss-1-s.md"
	for key, line := range map[string]string{
		"reported_in":    "reported_in : [\"" + addresses(1)[0] + "\"]\n",
		"related_issues": "related_issues\t: [iss-9]\n",
	} {
		t.Run(key, func(t *testing.T) {
			repo, ir := reportedLedger(t)
			writeReported(t, ir, "iss-1", "reported_in: [\""+report7+"\"]\n", "one\n")
			rel := writeHandIntent(t, repo, line)
			intentBefore := readReportedRecord(t, repo, rel)
			issueBefore := readReportedRecord(t, repo, issuePath)
			_, err := Promote(PromoteRequest{RepoRoot: repo, IssuesRoot: ir, ID: "iss-1", LinkIntent: "itd-3"})
			if err == nil || !strings.Contains(err.Error(), "blanks before its colon") || !strings.Contains(err.Error(), "`"+key+"`") {
				t.Errorf("err = %v, want the refusal naming the key's spelling", err)
			}
			if got := readReportedRecord(t, repo, rel); got != intentBefore {
				t.Errorf("the intent changed:\n%s", got)
			}
			if got := readReportedRecord(t, repo, issuePath); got != issueBefore {
				t.Errorf("the issue changed:\n%s", got)
			}
		})
	}
	t.Run("nothing to write to the key", func(t *testing.T) {
		repo, ir := reportedLedger(t)
		writeReported(t, ir, "iss-1", "reported_in: [\""+report7+"\"]\n", "one\n")
		rel := writeHandIntent(t, repo, "reported_in : [\""+report7+"\"]\n")
		if _, err := Promote(PromoteRequest{RepoRoot: repo, IssuesRoot: ir, ID: "iss-1", LinkIntent: "itd-3"}); err != nil {
			t.Fatal(err)
		}
		got := readReportedRecord(t, repo, rel)
		if strings.Count(got, "\nreported_in") != 1 || !strings.Contains(got, "\nreported_in : [\""+report7+"\"]\n") || !strings.Contains(got, "\nrelated_issues: [iss-1]\n") {
			t.Errorf("the intent holds:\n%s", got)
		}
	})
}

// The reader takes a key's value from its own line, so a list that goes on below
// it reads as empty or short: a promotion that would rewrite that line writes
// nothing at all. Where only blank lines and comments stand between the key and
// the next one, or the block's end, the record is sound and is written, whatever
// ends its lines.
func TestPromoteOntoAListOverSeveralLinesWritesNothing(t *testing.T) {
	const issuePath = ".abcd/work/issues/open/iss-1-s.md"
	// promote writes a draft holding lines, its endings turned to CRLF where
	// asked, and promotes an issue onto it.
	promote := func(t *testing.T, lines string, crlf bool) (repo, rel, intentBefore, issueBefore string, err error) {
		t.Helper()
		repo, ir := reportedLedger(t)
		writeReported(t, ir, "iss-1", "", "one\n")
		rel = writeHandIntent(t, repo, lines)
		intentBefore = readReportedRecord(t, repo, rel)
		if crlf {
			intentBefore = strings.ReplaceAll(intentBefore, "\n", "\r\n")
			if err := os.WriteFile(filepath.Join(repo, rel), []byte(intentBefore), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		issueBefore = readReportedRecord(t, repo, issuePath)
		_, err = Promote(PromoteRequest{RepoRoot: repo, IssuesRoot: ir, ID: "iss-1", LinkIntent: "itd-3"})
		return repo, rel, intentBefore, issueBefore, err
	}
	for name, c := range map[string]struct {
		lines string
		crlf  bool
	}{
		"indented items":                         {lines: "related_issues:\n  - iss-9\n  - iss-8\n"},
		"items at the margin":                    {lines: "related_issues:\n- iss-9\n"},
		"items below a comment and a blank line": {lines: "related_issues:\n# a note\n\n  - iss-9\n"},
		"a list closed on an indented line":      {lines: "related_issues: [iss-9,\n  iss-8]\n"},
		"a list closed at the margin":            {lines: "related_issues: [iss-9,\niss-8]\n"},
		"items in a CRLF record":                 {lines: "related_issues:\n- iss-9\n", crlf: true},
		"a continuation that holds a colon":      {lines: "related_issues: [iss-9,\niss-8: old]\n"},
		"a continuation shaped like a key":       {lines: "related_issues: [iss-9,\nnote: iss-8]\n"},
	} {
		t.Run(name, func(t *testing.T) {
			repo, rel, intentBefore, issueBefore, err := promote(t, c.lines, c.crlf)
			if err == nil || !strings.Contains(err.Error(), "over more than one line") || !strings.Contains(err.Error(), "`related_issues`") {
				t.Errorf("err = %v, want the refusal naming the key's shape", err)
			}
			if got := readReportedRecord(t, repo, rel); got != intentBefore {
				t.Errorf("the intent changed:\n%s", got)
			}
			if got := readReportedRecord(t, repo, issuePath); got != issueBefore {
				t.Errorf("the issue changed:\n%s", got)
			}
		})
	}
	for name, c := range map[string]struct {
		lines string
		crlf  bool
	}{
		"an empty key":                        {lines: "related_issues:\nseverity: minor\n"},
		"a key at the block's end":            {lines: "related_issues: []\n"},
		"a comment below the key":             {lines: "related_issues: []\n# a note\nseverity: minor\n"},
		"an indented comment below the key":   {lines: "related_issues: []\n  # a note\n"},
		"a blank line below the key":          {lines: "related_issues: []\n\nseverity: minor\n"},
		"a list of its own under a later key": {lines: "related_issues: []\nrelated_adrs:\n  - adr-1\n"},
		"a CRLF record":                       {lines: "related_issues: []\n\n# a note\nseverity: minor\n", crlf: true},
		"a later key with a hyphen":           {lines: "related_issues: []\nx-note: a\n"},
		"a later key with a dot":              {lines: "related_issues:\nx.note: a\n"},
	} {
		t.Run(name, func(t *testing.T) {
			repo, rel, _, _, err := promote(t, c.lines, c.crlf)
			if err != nil {
				t.Fatal(err)
			}
			if got := readReportedRecord(t, repo, rel); !strings.Contains(got, "\nrelated_issues: [iss-1]") {
				t.Errorf("the intent holds:\n%s", got)
			}
		})
	}
	t.Run("a later key with a hyphen below reported_in", func(t *testing.T) {
		repo, ir := reportedLedger(t)
		writeReported(t, ir, "iss-1", "reported_in: [\""+report7+"\"]\n", "one\n")
		rel := writeHandIntent(t, repo, "reported_in: [\""+addresses(1)[0]+"\"]\nx-note: a\n")
		if _, err := Promote(PromoteRequest{RepoRoot: repo, IssuesRoot: ir, ID: "iss-1", LinkIntent: "itd-3"}); err != nil {
			t.Fatal(err)
		}
		want := "\nreported_in: [\"" + addresses(1)[0] + "\", \"" + report7 + "\"]\nx-note: a\n"
		if got := readReportedRecord(t, repo, rel); !strings.Contains(got, want) {
			t.Errorf("the intent holds:\n%s", got)
		}
	})
}

// An origin whose host is a name from the ssh config cannot be compared with an address: a
// write says so, and never that the address lies in another repository.
func TestAnSSHAliasOriginIsItsOwnRefusal(t *testing.T) {
	r := gittest.NewRepo(t)
	r.Git("remote", "add", "origin", aliasOrig)
	repo, ir := r.Root(), filepath.Join(r.Root(), LedgerRelPath)
	writeReported(t, ir, "iss-1", "reported_in: [\""+report7+"\"]\n", "one\n")
	writeReported(t, ir, "iss-2", "", "two\n")

	_, promoteErr := Promote(PromoteRequest{RepoRoot: repo, IssuesRoot: ir, ID: "iss-1"})
	_, captureErr := reportCapture(repo, ir, report7)
	_, addErr := AddReport(ReportRequest{RepoRoot: repo, IssuesRoot: ir, ID: "iss-2", Address: report7})
	for verb, err := range map[string]error{"promote": promoteErr, "capture": captureErr, "reported": addErr} {
		if !errors.Is(err, ErrRequestRefused) || !strings.Contains(err.Error(), "ssh alias") {
			t.Errorf("%s: err = %v, want the refusal naming the ssh alias", verb, err)
			continue
		}
		if strings.Contains(err.Error(), "not in the repository") || strings.Contains(err.Error(), "o/r") {
			t.Errorf("%s: the refusal claims more than is known, or repeats the value: %v", verb, err)
		}
	}
	noIntent(t, repo)
	if got := readReportedRecord(t, repo, ".abcd/work/issues/open/iss-2-s.md"); strings.Contains(got, "reported_in") {
		t.Errorf("a refused write changed the record:\n%s", got)
	}
}

// addresses are n addresses of origin.
func addresses(n int) []string {
	var out []string
	for i := 1; i <= n; i++ {
		out = append(out, fmt.Sprintf("https://github.com/o/r/issues/%d", 100+i))
	}
	return out
}

// refusesCount asserts the refusal of an eleventh address: it names the rule
// and repeats no address.
func refusesCount(t *testing.T, verb string, err error) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), "at most 10") || strings.Contains(err.Error(), "o/r") {
		t.Errorf("%s: err = %v, want the rule on the count and no address", verb, err)
	}
}

func TestARecordTakesAtMostTenAddresses(t *testing.T) {
	repo, ir := reportedLedger(t)
	_, err := reportCapture(repo, ir, addresses(11)...)
	refusesCount(t, "capture", err)
	if _, statErr := os.Stat(ir); !os.IsNotExist(statErr) {
		t.Errorf("a refused capture wrote the ledger (%v)", statErr)
	}

	// Ten distinct addresses are taken, however often one is given.
	res, err := reportCapture(repo, ir, append(addresses(10), addresses(2)...)...)
	if err != nil {
		t.Fatalf("ten addresses: %v", err)
	}
	before := readReportedRecord(t, repo, res.Path)
	_, err = AddReport(ReportRequest{RepoRoot: repo, IssuesRoot: ir, ID: res.ID, Address: report7})
	refusesCount(t, "reported", err)
	if got := readReportedRecord(t, repo, res.Path); got != before {
		t.Errorf("a refused address changed the record:\n%s", got)
	}

	// An intent that holds ten takes no eleventh by promotion.
	var quoted []string
	for _, a := range addresses(10) {
		quoted = append(quoted, `"`+a+`"`)
	}
	rel := writeHandIntent(t, repo, "reported_in: ["+strings.Join(quoted, ", ")+"]\n")
	writeReported(t, ir, "iss-7", "reported_in: [\""+report7+"\"]\n", "one\n")
	intentBefore := readReportedRecord(t, repo, rel)
	issueBefore := readReportedRecord(t, repo, ".abcd/work/issues/open/iss-7-s.md")
	_, err = Promote(PromoteRequest{RepoRoot: repo, IssuesRoot: ir, ID: "iss-7", LinkIntent: "itd-3"})
	refusesCount(t, "promote --intent", err)
	if got := readReportedRecord(t, repo, rel); got != intentBefore {
		t.Errorf("the intent changed:\n%s", got)
	}
	if got := readReportedRecord(t, repo, ".abcd/work/issues/open/iss-7-s.md"); got != issueBefore {
		t.Errorf("the issue changed:\n%s", got)
	}
}
