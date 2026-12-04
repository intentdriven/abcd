package lint

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// TestPersonQuotesOnALine is the pattern's table (iss-2611291032489366): a line
// that gives a human role (the product thinker, the technical facilitator, the
// person, PT, TF) a quoting word and then a quoted span is a quotation of a
// person, which no record and no commit message may carry. The false positives
// below are the shapes records legitimately hold: a press release's persona
// quote, an interface label, a record quoting another record's title, a
// reviewer quoting code, and the pattern shown inside a code span.
func TestPersonQuotesOnALine(t *testing.T) {
	for _, tc := range []struct {
		name string
		line string
		want bool
	}{
		// True positives.
		{"an entry 24-style line", `- 2026-11-28: the product thinker, verbatim: "the dashboard comes first, then the queue"`, true},
		{"said with a colon", `The product thinker said: "ship it on Friday".`, true},
		{"wrote with no punctuation", `the technical facilitator wrote "the gate stays red until the sweep"`, true},
		{"asked with a comma", `Then the person asked, "can the board show the queue?"`, true},
		{"ruled that", `The product thinker ruled that "no record carries a quotation".`, true},
		{"the abbreviation PT, word for word", `PT, word for word: "keep it plain"`, true},
		{"the abbreviation TF with curly quotes", "TF said " + string(rune(0x201C)) + "use the merge base" + string(rune(0x201D)), true},
		{"in their own words", `the person, in their own words: "I am away until nine"`, true},
		{"a possessive role", `the product thinker's answer, verbatim: "the dashboard first"`, true},
		{"the quote before the role", `"No exceptions," the product thinker ruled.`, true},
		{"the quote before an abbreviation", `"Use the merge base," TF wrote.`, true},
		{"a capitalised noun and a comma before the role", `- 2026-10-14: offered the criteria walk on the drafted Scope Conditions and Acceptance Criteria, the product thinker answered, verbatim: "accept them all".`, true},
		{"a sentence-opening adverb before the role", `Later, the product thinker said: "ship it on Friday".`, true},
		{"a long question and its options before in their own words", `7. 2026-10-04, the product thinker, asked how much of each item it shows (headline; headline and story; everything; decide later), answered in their own words: "everything, in one place".`, true},
		{"a quoted phrase in the question before in their own words", `10. 2026-10-04, the product thinker, asked what the first version shows besides "waiting on you, now, next" (summary and public pages; everything private too; decide later), answered in their own words: "everything private, brief first".`, true},
		{"as given after a long gap", `the person, offered the four layouts of the board and the queue on the left or the right of it, chose one, as given: "left, always"`, true},
		{"the quote before the quoting word and the role", `"No exceptions," said the product thinker.`, true},
		{"the quote before the quoting word and an abbreviation", `"Use the merge base", wrote TF in the thread.`, true},
		{"the quote before the role and a verb with words after it", `"Ship it Friday," the product thinker said in the meeting.`, true},
		{"the quote before the role asking whether", `"Ship it Friday?" the person asked whether anyone minded.`, true},
		{"a possessive lead in a sentence", `- 2026-10-14: In the product thinker's words: "ship the brief first".`, true},
		{"a possessive lead opening the line", `The product thinker's words: "keep it plain".`, true},
		{"the maintainer's words", `the maintainer's words: "merge it once it is green"`, true},
		{"their own words opening a line", `Their own words, "the queue goes second".`, true},
		{"their own words in bold opening a list item", `- **Their own words:** "the board comes first"`, true},
		{"the person's own words", `The person's own words: "I am away until nine".`, true},
		{"a single-quoted ruling after the role", `the product thinker ruled 'keep both sites'`, true},
		{"a single-quoted answer after said", `PT said: 'ship it on Friday'`, true},
		{"a single-quoted ruling after ruling", `the technical facilitator's ruling: 'skip that route'`, true},
		{"a single-quoted request after asked for", `the person asked for 'a single queue, nothing more'`, true},
		{"a ruling of a date and a quote", `Ruling CY2 of 2026-10-02, relayed by the interviewer, "SAME, DECLARED PAIRS".`, true},
		{"the ruling of a date and a quote", `the ruling of 2026-10-02, "keep both routes"`, true},
		{"in these words after a ruling", `The product thinker ruled it on 2026-10-14, in these words: "defer nothing past one cycle".`, true},
		{"the quote before the role after an inch mark", `The board is 27" wide. "Ship it," the product thinker said.`, true},
		{"the quote before the role opened curly and closed straight", string(rune(0x201C)) + `Ship it," the product thinker said.`, true},
		{"a quote straight after a colon", `the person said:"ship it on Friday"`, true},
		{"a quote in emphasis", `the person said *"ship it on Friday"*`, true},
		{"a curly opening mark straight after the verb", "TF said" + string(rune(0x201C)) + "use the merge base" + string(rune(0x201D)), true},
		{"a bare role, a colon and a quote in brackets", `(maintainer: "all I want is the queue first")`, true},
		{"the role, a colon and a quote", `the product thinker: "you could run the sweep first"`, true},
		{"an abbreviation, a dash and a single-quoted quote", `PT — 'show me the board'`, true},
		{"the user, a colon and a quote", `the user: "keep it short"`, true},
		{"the human, a bracket and a curly quote", "the human (" + string(rune(0x201C)) + "use the queue" + string(rune(0x201D)) + ")", true},
		{"a confirmation and a bracketed quote after a gap", `- The top class is a consult-only advisor, which the product thinker confirmed the same day ("yes, those are exactly the cases").`, true},
		{"agreed with a colon", `the person agreed: "ship it on Friday"`, true},
		{"a role asking a role, a colon and a quote", `The technical facilitator asked the product thinker: "Ship on Friday?"`, true},
		{"a role telling a role, a colon and a quote", `The product thinker told the maintainer: "no exceptions"`, true},
		{"a role saying to a role, a colon and a quote", `The product thinker said to the person: "ship it first"`, true},
		{"a role confirming in brackets", `Verdict at filing: kept, confirmed by the product thinker ("yes, file it").`, true},
		{"an abbreviation, two hyphens and a quote", `TF -- "merge it once it is green"`, true},
		{"the role's replies and quoted items", `The product thinker's replies: "yes", "later", "no"`, true},
		{"answers from the role and quoted items", `Answers from PT: "the board", "the queue"`, true},
		{"a list item of the role's answers", `- the person's answers — "board first"; "queue second"`, true},

		// False positives the gate must pass.
		{"a persona quote after the quote", `"I stopped losing decisions," said Iris, a product thinker.`, false},
		{"a persona named before the role", `Iris, the product thinker at a small studio, said: "I stopped losing decisions."`, false},
		{"an indefinite role is a persona's description", `A product thinker said: "I stopped losing decisions."`, false},
		{"interface labels", `The person clicks the "Ship" button, and the board shows "Ready".`, false},
		{"an interface label after a ruling", `the product thinker ruled that the "Ship" label stays`, false},
		{"a record quoting another record's title", `the person asked for itd-24, "A product thinker opens abcd's dashboard", to ship first`, false},
		{"a record title with no role", `See iss-2611291032489366, "Records quote people word for word".`, false},
		{"a reviewer quoting code", `The reviewer wrote: "if err != nil { return err }" is unreachable.`, false},
		{"the pattern inside a code span", "the lint refuses `the person said \"x\"` on an added line", false},
		{"a persona is not the person", `the persona said: "it just works"`, false},
		{"an interface label before a role asking for something", `When the board showed "Ready", the product thinker asked for the queue.`, false},
		{"a clear marker with no quoted span after it", `the product thinker asked for the "Ship" label, and no record keeps an answer word for word.`, false},
		{"ordinary single-quoted terms with no role", `Pass the 'force' flag, or pick 'Keep both' in the menu.`, false},
		{"an apostrophe after a joining word", `the product thinker said it's fine to ship on Friday`, false},
		{"a single-quoted label after a request", `the product thinker asked for the 'Ship' label to stay`, false},
		{"a ruling of a date that renames a label", `The ruling of 2026-10-02 renamed the "Ship" label.`, false},
		{"their own words with no quote", `Their own words are kept in the session log, never in a record.`, false},
		{"a record's own words before a ruling noun", `the route half said routes "may sit in either layer"; the product thinker's ruling kept it.`, false},
		{"an interface label after the words", `The product thinker ruled that the line keeps the words "can be cleared" as an estimate.`, false},
		{"a quote in the next sentence", `The product thinker ruled on it. The "Ship" label stays.`, false},
		{"a restatement", `The product thinker ruled that no record may quote a person.`, false},
		{"a waived line", `the person said: "x" <!-- abcd-lint:allow -->`, false},
		{"pt inside a word", `the script said: "done"`, false},
		{"a criterion's scenario in the present tense", `- **Given** the person writes "I'm away, carry on" in chat, **when** a session starts`, false},
		{"the role spoken to", `- The technical facilitator (Nia), who is asked "is it working?" and looks at the terminal`, false},
		{"a quoted phrase ending in the role and its verb", `The page told agents to "write down what the person said" and now asks for a restatement.`, false},
		{"a restated remedy in frontmatter", "remedy: \"Put the queue second, as the product thinker asked\"\nseverity: minor", false},
		{"a code line printing the words", `fmt.Println("the person said")`, false},
		{"a code line printing two strings", `fmt.Println("a","the person said")`, false},
		{"a quoted phrase ending in a clear marker", `The person asked that nothing be "kept verbatim" in a record.`, false},
		{"a label, a colon and a quoted value", `status: "Ready"`, false},
		{"a persona, a colon and a quote", `Iris, a product thinker: "the board is lovely"`, false},
		{"a role before a quoted label with a hyphen", `the user-facing "Ready" label`, false},
		{"a restated confirmation", `The product thinker confirmed the four cases the same day.`, false},
		{"a confirmation of a quoted label", `the product thinker confirmed the "Ready" label`, false},
		{"a confirmation and a bracketed pointer", `the product thinker confirmed the plan (see "Scope" below)`, false},
		{"a role asked by a hook in brackets", `The hook asks the person ("Allow this push?") and waits.`, false},
		{"a role shown a prompt in brackets", `The board shows the product thinker ("Ready to ship") first.`, false},
		{"a role shown an interface's words in brackets", `the summary leaves the commit to the person ('Commit README.md.')`, false},
		{"the role's replies restated", `The product thinker's replies are restated below, with no quotation.`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := PersonQuotes(tc.line)
			if (len(got) > 0) != tc.want {
				t.Fatalf("PersonQuotes(%q) = %+v, want a finding: %v", tc.line, got, tc.want)
			}
			if tc.want && got[0].Line != 1 {
				t.Errorf("PersonQuotes(%q) reports line %d, want 1", tc.line, got[0].Line)
			}
		})
	}
}

// TestPersonQuotesNamesEachLine: each finding names the line its quote opens
// on, once per line, at the column of the opening quotation mark.
func TestPersonQuotesNamesEachLine(t *testing.T) {
	text := "fix: keep the board plain\n\nThe product thinker said: \"keep it plain\".\nNothing else.\nPT wrote \"twice\" and TF wrote \"thrice\".\n"
	got := PersonQuotes(text)
	if len(got) != 2 || got[0].Line != 3 || got[1].Line != 5 {
		t.Fatalf("PersonQuotes = %+v, want one finding on line 3 and one on line 5", got)
	}
	if got[0].Column != 27 {
		t.Errorf("the finding on line 3 starts at column %d, want 27 (the opening quotation mark)", got[0].Column)
	}
}

// TestPersonQuotesReadsAListOfReplies: a line that ends by naming a role's
// replies or answers introduces the list items after it, and each item that
// opens with a quotation is one of the role's quoted replies. A list of quoted
// option labels with no role named before it passes.
func TestPersonQuotesReadsAListOfReplies(t *testing.T) {
	for _, tc := range []struct {
		name string
		text string
		want []int
	}{
		{"the role's answers and a list of quotes",
			"The person's answers:\n- \"the board first\"\n- \"then the queue\"\n", []int{2, 3}},
		{"replies from the role, a blank line and a numbered list",
			"Replies from the product thinker:\n\n1. \"yes\"\n2. **\"later\"**\n", []int{3, 4}},
		{"a list item of the role's replies and nested quotes",
			"- PT's replies:\n  - \"keep it\"\n  - plain words, no quote\n", []int{2}},
		{"the list ends at a paragraph",
			"The person's answers:\n- \"the board first\"\nThen the record moves on.\n- \"Later\"\n", []int{2}},
		{"a list of quoted option labels",
			"Options:\n- \"Ready\"\n- \"Later\"\n", nil},
		{"the role's replies restated in a list",
			"The product thinker's replies:\n- the board first\n- then the queue\n", nil},
		{"a code span in the list",
			"The person's answers:\n- `\"Ready\"` is the label\n", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var lines []int
			for _, q := range PersonQuotes(tc.text) {
				lines = append(lines, q.Line)
			}
			if fmt.Sprint(lines) != fmt.Sprint(tc.want) {
				t.Fatalf("PersonQuotes(%q) names lines %v, want %v", tc.text, lines, tc.want)
			}
		})
	}
}

// TestPersonQuotesAcrossTheLinesOfAParagraph: a paragraph, a run of lines up
// to a blank line, is judged as one text with its lines joined by a space, so
// a quote the writer wrapped is still a quote, refused at the line it opens
// on. A list item, a heading, a table row and a fence line start a block of
// their own, and a waived line passes and ends the paragraph.
func TestPersonQuotesAcrossTheLinesOfAParagraph(t *testing.T) {
	for _, tc := range []struct {
		name string
		text string
		want []int
	}{
		{"a commit body whose quote closes on the next line",
			"fix: keep the board plain\n\nThe product thinker said: \"keep the board\nplain and quiet\".\n\nRefs: iss-1\n", []int{3}},
		{"a quote over three lines of a list item",
			"- **A step waits for a helper (ruling DR1).**\n  The product thinker, verbatim: \"open a step's worktree ONLY\n  WHEN A HELPER IS FREE, and never\n  sooner.\" It reverses the eager opening.\n", []int{2}},
		{"the role split across lines too",
			"- **A missing receipt holds one lane (ruling DR2).** The\n  product thinker, verbatim: \"carry on, wait\n  shown\". Other lanes go on.\n", []int{2}},
		{"the quote opening on the line after the role",
			"The technical facilitator wrote:\n\"use the merge base\" in the thread.\n", []int{2}},
		{"a role and its ruling on one line, the quote on the next",
			"- 2026-10-14: the product thinker ruled\n  that \"the queue goes second\".\n", []int{2}},
		{"two paragraphs, each judged",
			"The person said: \"one\nmore\".\n\nPT wrote \"two\".\n", []int{1, 4}},
		{"a code span across lines passes",
			"The lint refuses `the person\nsaid \"x\"` on an added line.\n", nil},
		{"a blank line ends the paragraph",
			"The product thinker ruled on it.\n\n\"Ship\" stays the label.\n", nil},
		{"a new list item starts a block",
			"- the person said nothing more\n- \"Ready\" shows on the board\n", nil},
		{"a waived line passes and ends the paragraph",
			"The person said: \"x\" <!-- abcd-lint:allow -->\nand nothing else.\n", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := PersonQuotes(tc.text)
			var lines []int
			for _, q := range got {
				lines = append(lines, q.Line)
			}
			if fmt.Sprint(lines) != fmt.Sprint(tc.want) {
				t.Fatalf("PersonQuotes(%q) names lines %v, want %v", tc.text, lines, tc.want)
			}
		})
	}
}

// linearBoundFloor is the least time assertScalesLinearly gives the large
// run. The costs the timing tests guard against take seconds at their large
// sizes, so the floor stays well below them.
const linearBoundFloor = 500 * time.Millisecond

// linearAttempts is how many times scalesLinearly measures both sizes before
// it calls a cost not linear. One large run held up by a load spike on a
// shared runner went over its bound with the cost linear (iss-2611301329282941);
// a cost that is not linear is over its bound on every attempt.
const linearAttempts = 3

// linearStraggle is how many times its bound a large run is waited for in all.
// A run over its bound is waited for until then rather than abandoned, since
// the next attempt cannot start while it runs (judge's state is the caller's);
// a run still going then fails at once: it has taken that many times the
// bound, which is itself several times what a linear cost takes, and a further
// attempt would only add to the wait.
const linearStraggle = 4

// linearClock is where scalesLinearly reads time: the wall clock in the timing
// tests, and a fake one in the tests of scalesLinearly itself, so that no real
// time decides their verdicts.
type linearClock interface {
	// took runs fn and says how long it took.
	took(fn func()) time.Duration
	// tookWithin runs fn and says how long it took, giving up at limit, when
	// it returns limit and false and leaves fn running.
	tookWithin(fn func(), limit time.Duration) (time.Duration, bool)
}

// wallClock is the real time the timing tests are judged by.
type wallClock struct{}

func (wallClock) took(fn func()) time.Duration {
	start := time.Now()
	fn()
	return time.Since(start)
}

func (wallClock) tookWithin(fn func(), limit time.Duration) (time.Duration, bool) {
	done := make(chan struct{})
	start := time.Now()
	go func() { fn(); close(done) }()
	select {
	case <-done:
		return time.Since(start), true
	case <-time.After(limit):
		return limit, false
	}
}

// assertScalesLinearly fails t unless judge's cost on big is in line with its
// cost on small, as scalesLinearly judges it on the wall clock with
// linearBoundFloor.
func assertScalesLinearly(t *testing.T, what string, slack float64, judge func(string), small, big string) {
	t.Helper()
	report, err := scalesLinearly(wallClock{}, what, slack, linearBoundFloor, judge, small, big)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(report)
}

// scalesLinearly runs judge on small and then on big, and returns an error
// unless big takes at most slack times as much longer than small as big is
// longer than small. It compares two sizes of one shape rather than holding
// one size to a fixed bound, so the race detector's instrumentation and a
// loaded machine, which slow both sizes alike, cannot fail it, while a cost
// that grows faster than the length does: at a hundred times the length a
// linear cost takes about a hundred times as long, a cost in the length to the
// power 1.5 a thousand times, and a quadratic one ten thousand. small takes its
// fastest of five runs, so a pause in one does not count, and big is given
// only linearStraggle times the bound that follows from it, so a cost far from
// linear is cut off rather than judged when it ends. The bound is never less
// than floor, so a scheduler or collector pause of a few hundred milliseconds
// cannot fail a large run whose linear cost is only tens of milliseconds.
//
// big runs once an attempt against small's five, so a load spike over that one
// run could fail a linear cost on its own: a large run over its bound is
// followed by a fresh measurement of both sizes, up to linearAttempts in all.
// Any attempt within its bound passes; a cost that is not linear is over it on
// every one, and each attempt is bounded, so the verdict still comes in
// bounded time. judge's last run is big's, so a caller that keeps judge's
// result reads big's.
func scalesLinearly(clock linearClock, what string, slack float64, floor time.Duration, judge func(string), small, big string) (string, error) {
	sizes := float64(len(big)) / float64(len(small))
	var over []string
	for attempt := 1; attempt <= linearAttempts; attempt++ {
		smallTime := time.Duration(-1)
		for i := 0; i < 5; i++ {
			if d := clock.took(func() { judge(small) }); smallTime < 0 || d < smallTime {
				smallTime = d
			}
		}
		smallTime = max(smallTime, time.Microsecond)
		bound := testtiming.Bound{Ratio: slack * sizes, Floor: floor}.Limit(smallTime)
		bigTime, ended := clock.tookWithin(func() { judge(big) }, time.Duration(linearStraggle)*bound)
		if !ended {
			return "", fmt.Errorf("%s: %d bytes took %v, and %d bytes, %.0f times the length, ran on past %d times its bound of %v (%g times as long again, and never under %v) on attempt %d%s: the cost is not linear",
				what, len(small), smallTime, len(big), sizes, linearStraggle, bound, slack, floor, attempt, overSoFar(over))
		}
		if bigTime <= bound {
			return fmt.Sprintf("%s: %d bytes took %v, and %d bytes %v, within its bound of %v on attempt %d of %d%s",
				what, len(small), smallTime, len(big), bigTime, bound, attempt, linearAttempts, overSoFar(over)), nil
		}
		over = append(over, fmt.Sprintf("%v against a bound of %v from %v", bigTime, bound, smallTime))
	}
	return "", fmt.Errorf("%s: %d bytes, %.0f times the length of %d, took over its bound (%g times as long again as the small input's fastest run, and never under %v) on all %d attempts: %s: the cost is not linear",
		what, len(big), sizes, len(small), slack, floor, linearAttempts, strings.Join(over, "; "))
}

// overSoFar names the attempts that went over their bound before the one
// reported, or nothing when there were none.
func overSoFar(over []string) string {
	if len(over) == 0 {
		return ""
	}
	return ", after " + strings.Join(over, "; ")
}

// ignoredMatchesLine is a line of n bytes of matches the pattern finds and
// then ignores, each a persona in a closed appositive with its role: the shape
// that made each ignored match rescan the line before it.
func ignoredMatchesLine(n int) string {
	const unit = `Ab, PT of it, said "x" `
	return strings.Repeat(unit, n/len(unit))
}

// TestPersonQuotesStaysLinearOnIgnoredMatches: judging a match's persona and
// passive context reads a fixed window before it, never the whole paragraph
// ahead, so a line of ignored matches at the outbound lint's 1 MiB cap costs
// about a hundred times what one of 10 KiB does, and the bound allows twenty
// times that. The 1 MiB line spans sixteen of the 64 KiB windows and its
// context checks read the paragraph, so reading the text ahead of each match
// again, the fix this test guards, makes the cost quadratic in the whole line,
// ten thousand times the small line's, and fails it.
func TestPersonQuotesStaysLinearOnIgnoredMatches(t *testing.T) {
	var got []PersonQuote
	judge := func(s string) { got = PersonQuotes(s) }
	assertScalesLinearly(t, "PersonQuotes on a line of ignored matches", 20, judge, ignoredMatchesLine(10<<10), ignoredMatchesLine(1<<20))
	if len(got) != 0 {
		t.Fatalf("a line of persona-attributed matches reported %+v, want none", got)
	}
}

// unclosedRunsParagraph is one paragraph of at least n bytes of backtick runs
// of rising length, none of which closes, since a span closes only at a later
// run of its own length, then a quotation of a person after them.
func unclosedRunsParagraph(n int) string {
	var b strings.Builder
	for k := 1; b.Len() < n; k++ {
		b.WriteString(strings.Repeat("`", k))
		b.WriteString(" a ")
	}
	b.WriteString(`the person said: "ship it"`)
	return b.String()
}

// TestPersonQuotesStaysLinearOnUnclosedCodeSpans: blanking the code spans of
// a paragraph of many backtick runs that never close costs time in line with
// its length, not a scan to the paragraph's end for every run. It times
// blankCodeSpans alone, since the patterns' linear pass over the whole
// paragraph would hide a pairing cost in the length to the power 1.5: 4 MiB
// of such runs costs about 256 times what 16 KiB does, and the bound allows
// six times that, while pairing each run by a scan to its closer costs about
// 4,000 times as much. The quotation after the 4 MiB of runs is still found.
func TestPersonQuotesStaysLinearOnUnclosedCodeSpans(t *testing.T) {
	para := unclosedRunsParagraph(4 << 20)
	judge := func(s string) { blankCodeSpans(s) }
	assertScalesLinearly(t, "blankCodeSpans on a paragraph of unclosed backtick runs", 6, judge, unclosedRunsParagraph(16<<10), para)
	if got := PersonQuotes(para); len(got) != 1 {
		t.Fatalf("a quotation after %d bytes of unclosed backtick runs: got %+v, want one finding", len(para), got)
	}
}

// fakeClock is a linearClock whose time moves only when a fake judge spends
// it, so the tests of scalesLinearly read no real time and no load can move
// their verdicts.
type fakeClock struct{ now time.Duration }

func (c *fakeClock) spend(d time.Duration) { c.now += d }

func (c *fakeClock) took(fn func()) time.Duration {
	start := c.now
	fn()
	return c.now - start
}

func (c *fakeClock) tookWithin(fn func(), limit time.Duration) (time.Duration, bool) {
	if d := c.took(fn); d <= limit {
		return d, true
	}
	return limit, false
}

// TestScalesLinearlyReportsAQuadraticCost: a cost in the square of the length
// is reported as not linear however many times it is measured. Four times the
// length costs sixteen times as long, past a bound of six times and inside the
// four times the bound it is waited for, so all three attempts run and each is
// over; a hundred times the length, ten thousand times as long, runs on past
// the wait on the first attempt and is reported then.
func TestScalesLinearlyReportsAQuadraticCost(t *testing.T) {
	for _, c := range []struct {
		name            string
		slack           float64
		small, big      int
		wantBigRuns     int
		wantInTheReport string
	}{
		{"over its bound on every attempt", 1.5, 2000, 8000, linearAttempts, "on all 3 attempts"},
		{"past its wait on the first attempt", 6, 100, 10000, 1, "ran on past 4 times its bound"},
	} {
		t.Run(c.name, func(t *testing.T) {
			clock := &fakeClock{}
			bigRuns := 0
			judge := func(s string) {
				if len(s) == c.big {
					bigRuns++
				}
				clock.spend(time.Duration(len(s)*len(s)) * time.Nanosecond)
			}
			_, err := scalesLinearly(clock, "a quadratic judge", c.slack, time.Millisecond, judge, strings.Repeat("a", c.small), strings.Repeat("a", c.big))
			if err == nil || !strings.Contains(err.Error(), "not linear") || !strings.Contains(err.Error(), c.wantInTheReport) {
				t.Fatalf("a quadratic cost was judged %v, want it reported as not linear, %s", err, c.wantInTheReport)
			}
			if bigRuns != c.wantBigRuns {
				t.Fatalf("the large input ran %d times, want %d", bigRuns, c.wantBigRuns)
			}
			t.Log(err)
		})
	}
}

// TestScalesLinearlyOutlastsOneSlowLargeRun: one large run held up by a load
// spike, past its bound, does not fail a linear cost, since both sizes are
// measured again and the second large run is within its bound. The judge's
// last run is still the large input's. The fake judge spends a microsecond a
// byte, so the bound is a hundred milliseconds and the spike, four times the
// large run's fifty, is over it and inside the four times the bound it is
// waited for.
func TestScalesLinearlyOutlastsOneSlowLargeRun(t *testing.T) {
	const small, big = 5000, 50000
	clock := &fakeClock{}
	var bigRuns, last int
	judge := func(s string) {
		d := time.Duration(len(s)) * time.Microsecond
		if len(s) == big {
			bigRuns++
			if bigRuns == 1 {
				d *= 4
			}
		}
		clock.spend(d)
		last = len(s)
	}
	report, err := scalesLinearly(clock, "a linear judge with one spike", 2, time.Millisecond, judge, strings.Repeat("a", small), strings.Repeat("a", big))
	if err != nil {
		t.Fatalf("one slow large run failed a linear cost: %v", err)
	}
	if bigRuns != 2 || last != big {
		t.Fatalf("the large input ran %d times and the last run read %d bytes, want 2 and %d", bigRuns, last, big)
	}
	t.Log(report)
}

// BenchmarkPersonQuotesIgnoredMatches measures ignoredMatchesLine's shape.
func BenchmarkPersonQuotesIgnoredMatches(b *testing.B) {
	line := ignoredMatchesLine(1 << 20)
	b.SetBytes(int64(len(line)))
	for i := 0; i < b.N; i++ {
		PersonQuotes(line)
	}
}

// TestPersonQuotesReadsALongParagraphWhole: a paragraph longer than one 64 KiB
// window is judged in overlapping windows, so no padding lets a quote past:
// a quote after 64 KiB of padding, and one placed across each window boundary,
// is found, at its own column.
func TestPersonQuotesReadsALongParagraphWhole(t *testing.T) {
	const quote = `the person said: "ship it"`
	for _, at := range []int{64<<10 + 5, 64<<10 - 10, 60<<10 - 7, 60<<10 + 3, 120<<10 - 12, 200 << 10, 1<<20 - 64} {
		pad := strings.Repeat("x", at-1) + " "
		got := PersonQuotes(pad + quote + " and more after it")
		if len(got) != 1 || got[0].Column != at+len(`the person said: `)+1 {
			t.Errorf("a quote at byte %d of a long line: got %+v, want one finding at column %d", at, got, at+len(`the person said: `)+1)
		}
	}
}

// personQuoteCfg builds a one-rule person_quote config over the record root and
// the shared working tier.
func personQuoteCfg() Config {
	return Config{
		Roots: []string{".abcd/development"},
		Rules: map[string]RuleConfig{
			rulePersonQuote: {Enabled: true, Severity: severityBlocker, ExtraRoots: []string{".abcd/work"}},
		},
	}
}

const (
	quotedLine   = "- 2026-11-28: the product thinker, verbatim: \"the dashboard comes first\"\n"
	restatedLine = "- 2026-11-29: the product thinker ruled that the dashboard comes first.\n"
	intentRel    = ".abcd/development/intents/planned/itd-1-dashboard.md"
	decisionRel  = ".abcd/work/decisions/dcn-1-board.md"
)

// newQuoteRepo commits an intent that already quotes a person, the state the
// tree is in until the sweep, on main, and checks out a topic branch.
func newQuoteRepo(t *testing.T) *gittest.Repo {
	t.Helper()
	repo := gittest.NewRepo(t)
	repo.Write(intentRel, "# Dashboard\n\n## Decisions\n\n"+quotedLine)
	repo.Write(decisionRel, "2026-11-28 — the board stays plain\n")
	repo.Commit("seed")
	repo.Git("checkout", "-q", "-b", "topic")
	return repo
}

// TestPersonQuoteJudgesASpacedOrQuotedPath: git ends a +++ header with a tab
// when the path holds a space, and writes a path holding a quote mark in its
// C-quoted form; a quote added under either path is still refused, at its own
// file and line.
func TestPersonQuoteJudgesASpacedOrQuotedPath(t *testing.T) {
	for _, rel := range []string{
		".abcd/work/decisions/dcn-2 board.md",
		".abcd/work/decisions/dcn-3 \"board\".md",
	} {
		repo := newQuoteRepo(t)
		repo.Write(rel, "2026-11-29 — the technical facilitator wrote: \"the queue goes second\"\n")
		repo.Commit("quote")
		fs, err := Lint(ArmPersonQuoteDiff(personQuoteCfg(), "main...HEAD"), repo.Root())
		if err != nil {
			t.Fatal(err)
		}
		var hits []Finding
		for _, f := range fs {
			if f.RuleID == rulePersonQuote {
				hits = append(hits, f)
			}
		}
		if len(hits) != 1 || hits[0].File != rel || hits[0].Line != 1 {
			t.Errorf("%q: want one finding at line 1; got %+v", rel, hits)
		}
	}
}

// TestPersonQuoteJudgesAWrappedQuoteInAddedLines: a run of added lines is
// judged a paragraph at a time, so a quote the change wraps over lines is
// refused at the line it opens on, and an inherited paragraph stays unjudged.
func TestPersonQuoteJudgesAWrappedQuoteInAddedLines(t *testing.T) {
	repo := newQuoteRepo(t)
	repo.Write(decisionRel, "2026-11-28 — the board stays plain\n"+
		"2026-11-29 — the technical facilitator, verbatim: \"the queue\n"+
		"goes second, after the board\".\n\n"+
		"2026-11-30 — the product thinker ruled that the queue goes second.\n")
	repo.Commit("wrap")
	fs, err := Lint(ArmPersonQuoteDiff(personQuoteCfg(), "main...HEAD"), repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	var hits []Finding
	for _, f := range fs {
		if f.RuleID == rulePersonQuote {
			hits = append(hits, f)
		}
	}
	if len(hits) != 1 || hits[0].File != decisionRel || hits[0].Line != 2 {
		t.Fatalf("want one finding at %s:2, where the wrapped quote opens; got %+v", decisionRel, hits)
	}
}

// TestDiffPathReadsEveryHeaderForm: the trailing tab git writes after a
// spaced path is not part of the name, and a C-quoted path is unquoted.
func TestDiffPathReadsEveryHeaderForm(t *testing.T) {
	for h, want := range map[string]string{
		"b/a.md":               "a.md",
		"b/a b.md\t":           "a b.md",
		`"b/a \"b\".md"`:       `a "b".md`,
		`"b/caf\303\251 b.md"`: "café b.md",
		"/dev/null":            "",
		"/dev/null\t":          "",
	} {
		if got := diffPath(h); got != want {
			t.Errorf("diffPath(%q) = %q, want %q", h, got, want)
		}
	}
}

// TestPersonQuoteJudgesOnlyAddedLines: the record still holds quotes until the
// sweep, so the rule judges the lines a change adds, never the ones it
// inherits. An untouched quote and a quote in a file the change edits elsewhere
// both pass; a quote the change adds, in the record root or the working tier,
// is refused at its own line.
func TestPersonQuoteJudgesOnlyAddedLines(t *testing.T) {
	repo := newQuoteRepo(t)
	root := repo.Root()
	for _, rng := range []string{"HEAD", "main...HEAD", "main..HEAD"} {
		if fs, err := Lint(ArmPersonQuoteDiff(personQuoteCfg(), rng), root); err != nil || countRule(fs, rulePersonQuote) != 0 {
			t.Fatalf("%s: an unchanged tree must lint clean; got %v %+v", rng, err, fs)
		}
	}

	repo.Write(intentRel, "# Dashboard\n\n## Decisions\n\n"+quotedLine+restatedLine)
	repo.Commit("restate")
	for _, rng := range []string{"HEAD", "main...HEAD", "main..HEAD"} {
		if fs, err := Lint(ArmPersonQuoteDiff(personQuoteCfg(), rng), root); err != nil || countRule(fs, rulePersonQuote) != 0 {
			t.Fatalf("%s: an inherited quote in an edited file must pass; got %v %+v", rng, err, fs)
		}
	}

	repo.Write(decisionRel, "2026-11-28 — the board stays plain\n"+
		"2026-11-29 — the technical facilitator wrote: \"the queue goes second\"\n")
	repo.Commit("quote")
	for _, rng := range []string{"main...HEAD", "main..HEAD"} {
		fs, err := Lint(ArmPersonQuoteDiff(personQuoteCfg(), rng), root)
		if err != nil {
			t.Fatal(err)
		}
		var hits []Finding
		for _, f := range fs {
			if f.RuleID == rulePersonQuote {
				hits = append(hits, f)
			}
		}
		if len(hits) != 1 || hits[0].File != decisionRel || hits[0].Line != 2 || hits[0].Severity != severityBlocker {
			t.Fatalf("%s: want one blocker at %s:2; got %+v", rng, decisionRel, hits)
		}
		if !strings.Contains(hits[0].Message, "own plain words") {
			t.Errorf("%s: the finding does not say how to fix it: %s", rng, hits[0].Message)
		}
	}

	// A quote in the working tree is judged against a single revision, and a
	// non-markdown file under the roots is not a record page.
	repo.Write(intentRel, "# Dashboard\n\n## Decisions\n\n"+quotedLine+restatedLine+"The person said: \"ship it\".\n")
	repo.Write(filepath.ToSlash(".abcd/work/board.json"), "{\"note\": \"the person said: \\\"ship it\\\"\"}\n")
	repo.Git("add", "-N", ".abcd/work/board.json")
	fs, err := Lint(ArmPersonQuoteDiff(personQuoteCfg(), "HEAD"), root)
	if err != nil {
		t.Fatal(err)
	}
	var hits []Finding
	for _, f := range fs {
		if f.RuleID == rulePersonQuote {
			hits = append(hits, f)
		}
	}
	if len(hits) != 1 || hits[0].File != intentRel || hits[0].Line != 7 {
		t.Fatalf("HEAD: want the working tree's new quote reported once at %s:7; got %+v", intentRel, hits)
	}
}

// TestPersonQuotePassesAMovedRecord: a record a verb moves between status
// folders (an intent shipped, an issue resolved) carries its old lines with it,
// and a move is not a change that adds them, so the quotes it already held
// pass even where the repository turns rename detection off.
func TestPersonQuotePassesAMovedRecord(t *testing.T) {
	repo := newQuoteRepo(t)
	repo.Git("config", "diff.renames", "false")
	shipped := ".abcd/development/intents/shipped/itd-1-dashboard.md"
	repo.Write(shipped, "# Dashboard\n\n## Decisions\n\n"+quotedLine+restatedLine)
	repo.Git("rm", "-q", intentRel)
	repo.Commit("ship")
	for _, rng := range []string{"main...HEAD", "main..HEAD"} {
		if fs, err := Lint(ArmPersonQuoteDiff(personQuoteCfg(), rng), repo.Root()); err != nil || countRule(fs, rulePersonQuote) != 0 {
			t.Fatalf("%s: a moved record's inherited quote must pass; got %v %+v", rng, err, fs)
		}
	}
}

// TestPersonQuoteIsUnarmedWithoutADiff: with no range the rule has no change to
// judge, so a tree full of quotes lints clean: the sweep, not this gate, owns
// what the record already holds.
func TestPersonQuoteIsUnarmedWithoutADiff(t *testing.T) {
	repo := newQuoteRepo(t)
	repo.Write(decisionRel, "the person said: \"ship it\"\n")
	if fs, err := Lint(personQuoteCfg(), repo.Root()); err != nil || countRule(fs, rulePersonQuote) != 0 {
		t.Fatalf("unarmed, the rule must report nothing; got %v %+v", err, fs)
	}
}

// TestPersonQuoteRefusesHostileDiffRange: the range reaches a git subprocess,
// so a value git would read as an option is refused rather than run.
func TestPersonQuoteRefusesHostileDiffRange(t *testing.T) {
	repo := newQuoteRepo(t)
	if _, err := Lint(ArmPersonQuoteDiff(personQuoteCfg(), "--output=/tmp/pwned"), repo.Root()); err == nil {
		t.Fatal("expected an option-shaped diff range to be refused")
	}
}
