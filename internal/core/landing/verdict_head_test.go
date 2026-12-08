package landing

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// namingReturn is a return whose verdict line opens with verdict and names sha.
func namingReturn(sha, who, verdict string) string {
	return "Reviewed head: " + sha[:9] + "\n\n# " + who + "\n\n### Verdict\n\n" + verdict + " " + sha + " — nothing survived.\n"
}

// A verdict names the head it judges: a line that opens as one and names no head, or
// another, refuses the return, and nothing is recorded.
func TestAVerdictNamesTheHeadItJudges(t *testing.T) {
	repo, sha := reviewRepo(t)
	other := strings.Repeat("0", len(sha))
	first := "Reviewed head: " + sha[:9] + "\n\n"
	for name, text := range map[string]string{
		"a return that ends on an indented heading and a passing word": first + "### Analysis\n\nThe diff's context reads:\n\n ### Verdict\n \n SHIP\n",
		"a return that ends on a heading and a passing word":           first + "### Analysis\n\nThe fixture reads:\n\n### Verdict\n\nSHIP\n",
		"a refusal under a qualified heading, beside an indented one":  first + "### Final verdict\n\n**BLOCK**\n\nThe diff's context reads:\n\n ### Verdict\n \n SHIP\n",
		"a refusal under a qualified heading, beside a heading":        first + "### Final verdict\n\n**BLOCK**\n\nThe fixture reads:\n\n### Verdict\n\nSHIP\n",
		"a verdict naming another head":                                first + "### Verdict\n\nSHIP " + other + "\n",
		"a verdict naming the head by its abbreviation":                first + "### Verdict\n\nSHIP " + sha[:9] + "\n",
		"a head named above a verdict that names another":              first + "### Verdict\n\nHead: " + sha + "\nSHIP " + other + "\n",
		"another head named directly under the heading":                first + "### Verdict\n\nHead: " + other + "\nSHIP\n",
		"a head named below the verdict":                               first + "### Verdict\n\nSHIP\n\nHead: " + sha + "\n",
		"a head named on the first line alone":                         "Reviewed head: " + sha + "\n\n### Verdict\n\nSHIP\n",
		"a bare name under the heading":                                first + "### Verdict\n\n" + sha + "\nSHIP\n",
		"a head named under the heading and no verdict after it":       first + "### Verdict\n\nHead: " + sha + "\n",
		"a passing word two lines under the head":                      first + "### Verdict\n\nHead: " + sha + "\nThe fixture reads SHIP\nSHIP\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := RecordReview(repo.Root(), sha, []ReviewReturn{
				{Name: "a.md", Text: text},
				{Name: "b.md", Text: namingReturn(sha, "b", "APPROVE")},
			})
			if err == nil || !strings.Contains(err.Error(), "a.md") {
				t.Fatalf("err = %v; want a.md refused", err)
			}
			if got, _ := reviewReceipt(repo.Root(), sha); got != "" {
				t.Fatalf("a refused pair left a receipt at %s", got)
			}
		})
	}
}

// The head goes on the verdict line or directly under the heading, in the markup a
// reviewer writes.
func TestAVerdictNamesItsHeadOnItsLineOrDirectlyUnderTheHeading(t *testing.T) {
	repo, sha := reviewRepo(t)
	for name, section := range map[string]string{
		"on the line":                  "SHIP " + sha,
		"emphasis around the word":     "**SHIP** " + sha,
		"emphasis around both":         "**SHIP " + sha + "**",
		"code around the name":         "**SHIP** `" + sha + "`",
		"a reason after":               "**SHIP** " + sha + " — nothing survived.",
		"a list item":                  "- **SHIP** " + sha + " — nothing survived.",
		"a colon before the name":      "SHIP: " + sha,
		"a dash before the name":       "**SHIP** — " + sha,
		"brackets around the name":     "SHIP (" + sha + ")",
		"labelled under the heading":   "Head: " + sha + "\nSHIP",
		"emphasised label, then a gap": "**Head:** `" + sha + "`\n\n**SHIP** — nothing survived.",
		"under the heading and on it":  "Head: " + sha + "\n**SHIP** " + sha,
		"abbreviated under the name":   "Head: " + sha + "\n**SHIP** " + sha[:9],
	} {
		t.Run(name, func(t *testing.T) {
			text := "Reviewed head: " + sha[:9] + "\n\n### Findings\n\nNone.\n\n### Verdict\n\n" + section + "\n"
			if _, err := RecordReview(repo.Root(), sha, []ReviewReturn{
				{Name: "a.md", Text: text},
				{Name: "b.md", Text: namingReturn(sha, "b", "APPROVE")},
			}); err != nil {
				t.Fatalf("the return was refused: %v", err)
			}
		})
	}
}

// A line that opens a verdict in any common shape counts, a qualifier included, so a
// return holding one beside its Verdict section is refused, naming it.
func TestAQualifiedVerdictLineCounts(t *testing.T) {
	repo, sha := reviewRepo(t)
	for _, line := range []string{
		"### Final verdict",
		"### Final Verdict: BLOCK",
		"## Overall verdict",
		"# My verdict",
		"#### The reviewers' final overall verdict",
		"> ### Final verdict",
		"**Verdict:**",
		"**Final verdict**",
		"**Final verdict (round 2):** BLOCK",
		"**Final verdict:** BLOCK",
		"**Final verdict**: BLOCK",
		"__Overall verdict__ BLOCK",
		"*My verdict*: BLOCK",
		"- **Final verdict:** BLOCK",
		"> **Overall verdict** — BLOCK",
		"1. **Final verdict:** BLOCK",
		"Final verdict: BLOCK",
		"final verdict - BLOCK",
		"Overall verdict — BLOCK",
		"Review verdict = BLOCK",
		"| Final verdict | BLOCK |",
		"| Reviewer | Verdict |",
		"My verdict is BLOCK",
		"The final verdict is FIX FIRST",
		"Overall verdict (round 2): BLOCK",
		"Final verdict\n=====",
		"Security verdict\n-----",
		"Final verdict",
		"### Verdicts",
		"1. Verdict: BLOCK",
		"Verdict: 52",
		"Verdict:BLOCK",
		"Verdict. BLOCK",
		"_Verdict_ BLOCK",
		"Verdict.BLOCK",
		"Verdict_BLOCK",
		"verdict:1 BLOCK",
		"verdict.md:14 — Verdict: BLOCK",
		"| Verdict.BLOCK |",
		"- **verdict:52** FIX FIRST",
		" ### Verdict",
		"   ### Verdict",
	} {
		t.Run(line, func(t *testing.T) {
			_, err := RecordReview(repo.Root(), sha, []ReviewReturn{
				{Name: "a.md", Text: namingReturn(sha, "a", "SHIP") + "\n" + line + "\n"},
				{Name: "b.md", Text: namingReturn(sha, "b", "APPROVE")},
			})
			if err == nil || !strings.Contains(err.Error(), "a.md") || !strings.Contains(err.Error(), "Verdict") {
				t.Fatalf("err = %v; want a.md refused for a second Verdict line", err)
			}
			if got, _ := reviewReceipt(repo.Root(), sha); got != "" {
				t.Fatalf("a refused pair left a receipt at %s", got)
			}
		})
		t.Run("alone "+line, func(t *testing.T) {
			text := "Reviewed head: " + sha[:9] + "\n\n" + line + "\n\nSHIP " + sha + "\n"
			if _, err := RecordReview(repo.Root(), sha, []ReviewReturn{
				{Name: "a.md", Text: text},
				{Name: "b.md", Text: namingReturn(sha, "b", "APPROVE")},
			}); err == nil || !strings.Contains(err.Error(), "### Verdict") {
				t.Fatalf("err = %v; want no exact heading named", err)
			}
		})
	}
}

// A line that only mentions the word opens nothing, and a line break of any kind ends
// a line.
func TestAVerdictLineIsReadLineByLine(t *testing.T) {
	repo, sha := reviewRepo(t)
	for _, prose := range []string{
		"The verdict is plain, and **a verdict** in a sentence is none.",
		"An earlier note: the loop records the verdict",
		"Whether the verdict stands is the gate's to say.",
		"- The verdict reader was read line by line.",
		"The reader takes a verdict from one section, and a reviewer writes it there.",
	} {
		t.Run(prose, func(t *testing.T) {
			if _, err := RecordReview(repo.Root(), sha, []ReviewReturn{
				{Name: "a.md", Text: "Reviewed head: " + sha[:9] + "\n\n### Analysis\n\n" + prose + "\n\n### Verdict\n\nSHIP " + sha + "\n"},
				{Name: "b.md", Text: namingReturn(sha, "b", "APPROVE")},
			}); err != nil {
				t.Fatalf("a line that only mentions the word was refused: %v", err)
			}
		})
	}
	for name, brk := range map[string]string{"a carriage return": "\r", "a form feed": "\f", "a line separator": " ", "a next line": "\u0085"} {
		t.Run(name, func(t *testing.T) {
			_, err := RecordReview(repo.Root(), sha, []ReviewReturn{
				{Name: "a.md", Text: namingReturn(sha, "a", "SHIP") + "A note." + brk + "### Final verdict" + brk + "BLOCK\n"},
				{Name: "b.md", Text: namingReturn(sha, "b", "APPROVE")},
			})
			if err == nil || !strings.Contains(err.Error(), "a.md") {
				t.Fatalf("err = %v; want a.md refused for a second Verdict line", err)
			}
		})
	}
	t.Run("windows line ends", func(t *testing.T) {
		if _, err := RecordReview(repo.Root(), sha, []ReviewReturn{
			{Name: "a.md", Text: strings.ReplaceAll(namingReturn(sha, "a", "SHIP"), "\n", "\r\n")},
			{Name: "b.md", Text: namingReturn(sha, "b", "APPROVE")},
		}); err != nil {
			t.Fatalf("a return with windows line ends was refused: %v", err)
		}
	})
}

// A repository whose object names are SHA-256 records and reads the same way: its
// reviewers name the head by its longer name.
func TestAVerdictNamesAHeadOfAnyObjectFormat(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=A Tester", "-c", "user.email=tester@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Env = gittest.Env(t)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Skipf("git cannot make a SHA-256 repository here: %v (%s)", err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "--object-format=sha256", "--initial-branch=main")
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".abcd/.work.local/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(TierRelDir)), 0o700); err != nil {
		t.Fatal(err)
	}
	git("add", "-A")
	git("commit", "-q", "-m", "the change")
	sha := git("rev-parse", "HEAD")
	if len(sha) != 64 {
		t.Fatalf("want a SHA-256 name, got %q", sha)
	}
	if _, err := RecordReview(dir, sha, []ReviewReturn{
		{Name: "a.md", Text: namingReturn(sha, "a", "SHIP")},
		{Name: "b.md", Text: namingReturn(sha, "b", "APPROVE")},
	}); err != nil {
		t.Fatalf("the pair naming a SHA-256 head was refused: %v", err)
	}
	if _, err := RecordReview(dir, sha, []ReviewReturn{
		{Name: "a.md", Text: "Reviewed head: " + sha[:9] + "\n\n### Verdict\n\nSHIP " + sha[:40] + "\n"},
		{Name: "b.md", Text: namingReturn(sha, "b", "APPROVE")},
	}); err == nil {
		t.Fatal("a name of SHA-1's length is the whole of no SHA-256 head")
	}
}

// A finding that mentions a verdict, in a reviewer's own format, opens none: emphasis
// makes a line open a verdict only where it wraps the word itself.
func TestAFindingThatMentionsAVerdictOpensNone(t *testing.T) {
	_, sha := reviewRepo(t)
	for _, line := range []string{
		"  - *Failure scenario:* a verdict naming no head is refused.",
		"- **review.go:83** — the verdict reader drops a line.",
		"1. **review.go:83** — the verdict reader drops a line.",
		"_Failure scenario:_ a verdict naming no head is refused.",
		"**The verdict reader drops a line.**",
		"*The verdict reader drops a line.*",
		"- **verdict:52 and :111-116 at this head** — informational: the figures stay in history.",
		"- verdict:188 no longer states the blocker as judged.",
		"verdict.md:14 names the draft intent as the source.",
		"- **verdict_head_test.go:20** — the reader drops a line.",
		"- `verdict.go` reads the heading.",
	} {
		text := "Reviewed head: " + sha[:9] + "\n\n### Analysis\n\n" + line + "\n\n### Verdict\n\nSHIP " + sha + "\n"
		if word, err := ReadVerdict(text, sha); err != nil || word != "SHIP" {
			t.Errorf("a return with the finding %q: %q, %v; want SHIP", line, word, err)
		}
	}
}

// A verdict directly under the head's line, with no heading, is refused naming the
// heading it is read under, and the same line under that heading is recorded. The
// reviewers' pages name the heading too.
func TestAVerdictIsReadUnderItsHeadingAndTheRefusalNamesIt(t *testing.T) {
	repo, sha := reviewRepo(t)
	first := "Reviewed head: " + sha[:9] + "\n\n"
	bare := []ReviewReturn{
		{Name: "a.md", Text: first + "SHIP " + sha + "\n"},
		{Name: "b.md", Text: first + "APPROVE " + sha + "\n"},
	}
	if _, err := RecordReview(repo.Root(), sha, bare); err == nil || !strings.Contains(err.Error(), "### Verdict") {
		t.Errorf("a verdict under the head's line: %v; want a refusal naming the heading", err)
	}
	headed := []ReviewReturn{
		{Name: "a.md", Text: first + "### Verdict\n\nSHIP " + sha + "\n"},
		{Name: "b.md", Text: first + "### Verdict\n\nAPPROVE " + sha + "\n"},
	}
	if _, err := RecordReview(repo.Root(), sha, headed); err != nil {
		t.Errorf("the same verdict under the heading: %v", err)
	}
	for _, page := range []string{"ruthless-reviewer.md", "security-reviewer.md"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "..", "agents", page))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "the first line under `### Verdict` opens with the verdict") {
			t.Errorf("%s does not name the heading a verdict is read under", page)
		}
	}
}

// A delta's return holds no Reviewed head line, and its verdict names the head: the
// pages say both, as the reader holds them.
func TestTheDeltaWordingSaysWhatTheReaderHolds(t *testing.T) {
	for _, path := range []string{
		"commands/land.md", "agents/ruthless-reviewer.md", "agents/security-reviewer.md",
	} {
		data, err := os.ReadFile(filepath.Join("..", "..", "..", path))
		if err != nil {
			t.Fatal(err)
		}
		flat := strings.Join(strings.Fields(string(data)), " ")
		if strings.Contains(flat, "no line states a head") || strings.Contains(flat, "no line of it states a head") {
			t.Errorf("%s says no line of a delta's return states a head, and its verdict names one", path)
		}
		if !strings.Contains(flat, "no line reads `Reviewed head:`") {
			t.Errorf("%s does not say a delta's return holds no Reviewed head line", path)
		}
	}
}

// A record id on the verdict line is not a second name: its number is digits after
// the family and a hyphen. A run that is not a record id's number, or holds a letter,
// still names another ahead of the head, and the head abbreviated still abbreviates it
// (iss-2611101222229613). The head is the first full name after the verdict, so what
// follows it on the line is not read (iss-2611141504118241).
func TestARecordIDOnTheVerdictLineNamesNoOtherCommit(t *testing.T) {
	sha := "4f2c9a1be07d3e5f6a8b9c0d1e2f3a4b5c6d7e8f"
	other := "0123456789abcdef0123456789abcdef01234567"
	for name, line := range map[string]string{
		"an issue it fixes":         "SHIP " + sha + " — the change fixes iss-2611060835372141 and nothing survived.",
		"several records":           "**SHIP** `" + sha + "` (iss-2611060835372141, itd-2611011230226453 iss-2611101222229613).",
		"a run and a spec":          "APPROVE " + sha + " — run-2611100851356293 delivers spc-2610161609350616",
		"a record in capitals":      "SHIP " + sha + " — ISS-2611060835372141",
		"a record's file name":      "SHIP " + sha + " — iss-2611060835372141-a-slug.md",
		"an adr by its old ordinal": "SHIP " + sha + " \u2014 per adr-0045 and dcn-2611031722512037",
		"a twenty-digit record id":  "SHIP " + sha + " \u2014 iss-26110608353721410000",
		"another commit after it":   "SHIP " + sha + " — the record's resolved_by matches " + other,
		"a short run after it":      "SHIP " + sha + " — iss-2611060835372141abc, 2611060835372141",
		"the head in underscores":   "**SHIP** _" + sha + "_",
		"the head in capitals":      "SHIP — " + strings.ToUpper(sha),
	} {
		t.Run(name, func(t *testing.T) {
			text := "### Verdict\n\n" + line + "\n"
			if word, err := ReadVerdict(text, sha); err != nil || (word != "SHIP" && word != "APPROVE") {
				t.Fatalf("ReadVerdict = %q, %v; want the verdict read", word, err)
			}
		})
	}
	for name, line := range map[string]string{
		"another commit beside a record":             "SHIP — fixes iss-2611060835372141, as " + other + " did, at " + sha,
		"another commit after a family":              "SHIP — iss-" + other + " at " + sha,
		"a record number running into letters":       "SHIP — iss-2611060835372141abc at " + sha,
		"a family inside a word":                     "SHIP — xiss-2611060835372141 at " + sha,
		"a bare digit run":                           "SHIP — 2611060835372141 at " + sha,
		"a commit's length of digits after a family": "SHIP — iss-" + strings.Repeat("1234567890", 4) + " at " + sha,
		"a digest's length of digits after a family": "SHIP — iss-" + strings.Repeat("1234567890", 6) + "1234 at " + sha,
		"the head abbreviated beside a record":       "SHIP " + sha[:9] + " — fixes iss-2611060835372141",
		"the head abbreviated after a family":        "SHIP iss-" + sha[:9],
		"a twenty-one-digit run after a family":      "SHIP — iss-" + strings.Repeat("1234567", 3) + " at " + sha,
		"another commit in underscores first":        "**SHIP** _" + other + "_ — " + sha,
		"another commit in capitals first":           "SHIP — " + strings.ToUpper(other) + " " + sha,
	} {
		t.Run(name, func(t *testing.T) {
			if word, err := ReadVerdict("### Verdict\n\n"+line+"\n", sha); err == nil {
				t.Fatalf("ReadVerdict = %q; want the line refused", word)
			}
		})
	}
	// A Head: line names the head, and the verdict line under it names
	// another in underscores: the verdict is of that other.
	if word, err := ReadVerdict("### Verdict\n\nHead: "+sha+"\n**SHIP** _"+other+"_\n", sha); err == nil {
		t.Fatalf("ReadVerdict = %q; want a Head: line over another commit in underscores refused", word)
	}
}

// TestTheAtFormCountsAndTheRefusalNamesTheForm (iss-2612080930497114): the
// verdict written as the bold word, then at and the full head, is the same
// verdict as the word and the head in one bold span; a line that states no
// verdict a validator writes is refused naming the accepted form and quoting
// the line it read.
func TestTheAtFormCountsAndTheRefusalNamesTheForm(t *testing.T) {
	sha := strings.Repeat("ab12", 10)
	section := func(line string) string { return "Reviewed head: " + sha[:9] + "\n\n### Verdict\n\n" + line + "\n" }
	for line, want := range map[string]string{
		"**APPROVE " + sha + "**":     "APPROVE",
		"**APPROVE** at " + sha:       "APPROVE",
		"**SHIP** at `" + sha + "`":   "SHIP",
		"APPROVE at " + sha + " — ok": "APPROVE",
	} {
		got, err := ReadVerdict(section(line), sha)
		if err != nil || got != want {
			t.Errorf("%q: got %q, %v; want %s", line, got, err, want)
		}
	}
	for _, line := range []string{"APPROVE at noon", "**APPROVE** at " + sha[:9]} {
		if got, err := ReadVerdict(section(line), sha); err == nil {
			t.Errorf("%q read as %q; want it refused", line, got)
		}
	}
	line := "**LGTM** at " + sha
	_, err := ReadVerdict(section(line), sha)
	if err == nil {
		t.Fatalf("%q was not refused", line)
	}
	for _, want := range []string{"**APPROVE <full sha>**", "### Verdict", "**APPROVE** at <full sha>", `"**LGTM** at ` + sha[:20]} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not carry %q: %v", want, err)
		}
	}
}
