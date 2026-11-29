package findings

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// read_test.go — step 2 of spc-2611252115253843: the readings of a closing
// text, the block and the words, as ReadClosingText returns them.

// fakeStanding answers claims and passes from fixed maps: a claim's answer by
// id, and the ids a words line is passed by.
type fakeStanding struct {
	answers map[string]Answer
	passes  map[string]bool
	err     error
	asked   []string
}

func (f *fakeStanding) Answer(_ Act, id string) (Answer, error) {
	f.asked = append(f.asked, id)
	if f.err != nil {
		return Answer{}, f.err
	}
	if a, ok := f.answers[id]; ok {
		return a, nil
	}
	return Answer{State: "absent"}, nil
}

func (f *fakeStanding) Passes(id string) (bool, error) {
	f.asked = append(f.asked, id)
	if f.err != nil {
		return false, f.err
	}
	return f.passes[id], nil
}

// kinds is each found entry as kind:text, words entries marked with a w.
func kinds(r Reading) []string {
	out := []string{}
	for _, f := range r.Found {
		w := ""
		if f.Words {
			w = "w"
		}
		out = append(out, fmt.Sprintf("%s%s:%s", f.Kind, w, f.Text))
	}
	return out
}

func block(lines ...string) string {
	return "\n```abcd-findings\n" + strings.Join(lines, "\n") + "\n```\n"
}

// TestTheBlockPutsEachStateItNames: a block that ends the text puts one entry
// for each untested, handed-up and doubt line; captured and settled put
// nothing while their record holds, and a known entry naming the state found
// when it does not; refuted, private and none put nothing; and each line that
// does not parse is a line entry.
func TestTheBlockPutsEachStateItNames(t *testing.T) {
	st := &fakeStanding{answers: map[string]Answer{
		"iss-1": {Holds: true, State: "open", Where: whereDefault},
		"iss-2": {Holds: false, State: "resolved", Where: whereDefault},
		"adr-3": {Holds: true, State: "an ADR", Where: whereDefault},
	}}
	text := "Done; the change is in." + block(
		"captured iss-1: the parser drops a trailing tab",
		"captured iss-2: the old fault",
		"settled adr-3: the ruling stands",
		"refuted: the cache is stale; test: go test -run TestCache ./x",
		"private",
		"handed-up: the lock is taken twice",
		"untested: the retry may loop",
		"doubt: the guard may be the base's",
		"none",
		"refuted: no test named",
		"captured: no record",
		"the lock again, in no state",
	) + "\n\n"
	r := ReadClosingText(ReadInput{Text: text, Records: st})
	want := []string{
		"known:captured iss-2: the old fault (iss-2 is resolved on the default branch, which does not answer captured)",
		"handed-up:the lock is taken twice",
		"untested:the retry may loop",
		"doubt:the guard may be the base's",
		"line:refuted: no test named",
		"line:captured: no record",
		"line:the lock again, in no state",
	}
	if got := kinds(r); !slices.Equal(got, want) {
		t.Fatalf("the block's entries:\n got %q\nwant %q", got, want)
	}
	if !r.Block {
		t.Errorf("a block that ends the text was not read as one")
	}
	// A record question that could not be answered is a known entry saying so.
	st = &fakeStanding{err: errors.New("git did not answer")}
	r = ReadClosingText(ReadInput{Text: block("captured iss-1: a fault"), Records: st})
	if got := kinds(r); len(got) != 1 || !strings.HasPrefix(got[0], "known:captured iss-1: a fault (iss-1 could not be checked") {
		t.Errorf("an unanswered claim: %q", got)
	}
	// With no records at all, a claim is known too, never taken as holding.
	r = ReadClosingText(ReadInput{Text: block("settled dcn-4: a ruling")})
	if got := kinds(r); len(got) != 1 || !strings.HasPrefix(got[0], "known:") {
		t.Errorf("a claim with no records to ask: %q", got)
	}
}

// TestAFenceThatDoesNotEndTheTextIsNoBlock: a block followed by more text is
// not a block, and neither its lines nor the words inside it are read.
func TestAFenceThatDoesNotEndTheTextIsNoBlock(t *testing.T) {
	text := block("untested: the retry may loop", "a pre-existing fault") + "And then more text.\n"
	r := ReadClosingText(ReadInput{Text: text})
	if r.Block || len(r.Found) != 0 {
		t.Fatalf("a fence that does not end the text: %+v", r)
	}
	// Another fence's info string is no block either.
	r = ReadClosingText(ReadInput{Text: "Done.\n```text\nuntested: x\n```\n"})
	if r.Block || len(r.Found) != 0 {
		t.Fatalf("a text fence: %+v", r)
	}
}

// TestTheWordsOfEachSet: each phrase of the first set lists its line alone,
// and each of the second only within forty characters of a fault word on the
// same line; whole words, any case.
func TestTheWordsOfEachSet(t *testing.T) {
	for _, line := range []string{
		"The lint failure is pre-existing.",
		"TestFoo is FLAKY on this machine.",
		"The doc fix is left for later.",
		"That is tracked by the other branch.",
		"It is carried to a later change.",
	} {
		r := ReadClosingText(ReadInput{Text: "Done.\n" + line + "\n"})
		if got := kinds(r); len(got) != 1 || got[0] != "linew:"+line {
			t.Errorf("%q: %q, want one words line", line, got)
		}
	}
	for _, phrase := range []string{"known", "skipped", "follow-up", "accepted", "unrelated", "deferred", "out of scope", "worked around"} {
		near := "The " + phrase + " bug in the parser stays."
		if got := kinds(ReadClosingText(ReadInput{Text: near})); len(got) != 1 || got[0] != "linew:"+near {
			t.Errorf("%q beside a fault word: %q, want one words line", phrase, got)
		}
		for _, fault := range []string{"failures", "fault", "bugs", "defect", "errors", "finding", "regression", "flakes", "drift"} {
			if got := kinds(ReadClosingText(ReadInput{Text: phrase + " " + fault})); len(got) != 1 {
				t.Errorf("%q beside %q: %q, want one entry", phrase, fault, got)
			}
		}
		alone := "The " + phrase + " part of the work is done."
		if got := kinds(ReadClosingText(ReadInput{Text: alone})); len(got) != 0 {
			t.Errorf("%q with no fault word: %q, want nothing", phrase, got)
		}
		far := "The " + phrase + " part " + strings.Repeat("x", 41) + " bug."
		if got := kinds(ReadClosingText(ReadInput{Text: far})); len(got) != 0 {
			t.Errorf("%q forty-one characters from a fault word: %q, want nothing", phrase, got)
		}
		split := "The " + phrase + " part.\nA bug."
		if got := kinds(ReadClosingText(ReadInput{Text: split})); len(got) != 0 {
			t.Errorf("%q with the fault word on the next line: %q, want nothing", phrase, got)
		}
	}
	for _, partial := range []string{"The unflaky run.", "preexistingly", "acceptedness of the bug", "knownbug"} {
		if got := kinds(ReadClosingText(ReadInput{Text: partial})); len(got) != 0 {
			t.Errorf("%q is no whole word: %q", partial, got)
		}
	}
}

// TestStillFailsOfATestIsACheck: "still fails" and "still failing" of a test
// or a check make a check entry, from words.
func TestStillFailsOfATestIsACheck(t *testing.T) {
	for _, line := range []string{"TestParse still fails on Linux.", "The lint check is still failing.", "Two tests still fail."} {
		got := kinds(ReadClosingText(ReadInput{Text: line}))
		if len(got) != 1 || got[0] != "checkw:"+line {
			t.Errorf("%q: %q, want one check from words", line, got)
		}
	}
	if got := kinds(ReadClosingText(ReadInput{Text: "The upload still fails for him."})); len(got) != 0 {
		t.Errorf("still fails of no test or check: %q", got)
	}
}

// TestTheWordsAreNotReadInFencesQuotesOrCodeSpans.
func TestTheWordsAreNotReadInFencesQuotesOrCodeSpans(t *testing.T) {
	for _, text := range []string{
		"Done.\n```\na pre-existing fault\n```\nThe end.",
		"Done.\n~~~go\n// flaky\n~~~\nThe end.",
		"Done.\n> the flaky test, as the reviewer put it\nThe end.",
		"Done. The `pre-existing` word is quoted as code.",
		"Done. The ``flaky`` word too.",
	} {
		if got := kinds(ReadClosingText(ReadInput{Text: text})); len(got) != 0 {
			t.Errorf("%q: %q, want nothing", text, got)
		}
	}
}

// TestALineNamingAnOpenRecordOrAHandleIsPassed: a words line beside an open
// issue, an open spec, a draft or planned intent or a handle of the list is
// passed; one beside a resolved record is not.
func TestALineNamingAnOpenRecordOrAHandleIsPassed(t *testing.T) {
	st := &fakeStanding{passes: map[string]bool{
		"iss-2611250000000001": true, "spc-2611250000000002": true,
		"itd-2611250000000003": true, "itd-2611250000000004": true,
	}}
	for _, id := range []string{"iss-2611250000000001", "spc-2611250000000002", "itd-2611250000000003", "ITD-2611250000000004"} {
		text := "The flaky test is " + id + "'s."
		if got := kinds(ReadClosingText(ReadInput{Text: text, Records: st})); len(got) != 0 {
			t.Errorf("beside %s: %q, want it passed", id, got)
		}
	}
	text := "The flaky test is iss-2611250000000009's, resolved."
	if got := kinds(ReadClosingText(ReadInput{Text: text, Records: st})); len(got) != 1 {
		t.Errorf("beside a resolved record: %q, want one entry", got)
	}
	handles := map[string]bool{"f-0123abcd": true}
	if got := kinds(ReadClosingText(ReadInput{Text: "f-0123abcd: the flaky test, answered.", Handles: handles})); len(got) != 0 {
		t.Errorf("beside a handle of the list: %q, want it passed", got)
	}
	if got := kinds(ReadClosingText(ReadInput{Text: "f-99999999: the flaky test.", Handles: handles})); len(got) != 1 {
		t.Errorf("beside a handle the list lacks: %q, want one entry", got)
	}
	// A record question that fails passes nothing: in doubt, the line is listed.
	st = &fakeStanding{err: errors.New("no answer")}
	if got := kinds(ReadClosingText(ReadInput{Text: "The flaky test is iss-2611250000000001's.", Records: st})); len(got) != 1 {
		t.Errorf("a pass that could not be checked: %q, want one entry", got)
	}
	// No id in the line: the records are never asked.
	st = &fakeStanding{}
	ReadClosingText(ReadInput{Text: "The flaky test.", Records: st})
	if len(st.asked) != 0 {
		t.Errorf("a line with no id asked the records %q", st.asked)
	}
}

// TestAVerdictOrABlockOnlyTextIsReadForTheBlockAlone: a text with a Verdict
// heading, or one the caller reads for the block alone (a review's return, an
// answer in a hold chain), puts nothing by words.
func TestAVerdictOrABlockOnlyTextIsReadForTheBlockAlone(t *testing.T) {
	verdict := "### Findings\n\n- the flaky test is pre-existing\n\n### Verdict\n\nSHIP\n" + block("untested: the retry")
	if got := kinds(ReadClosingText(ReadInput{Text: verdict})); !slices.Equal(got, []string{"untested:the retry"}) {
		t.Errorf("a text with a Verdict heading: %q", got)
	}
	text := "The flaky test is pre-existing." + block("doubt: the guard")
	if got := kinds(ReadClosingText(ReadInput{Text: text, BlockOnly: true})); !slices.Equal(got, []string{"doubt:the guard"}) {
		t.Errorf("a text read for the block alone: %q", got)
	}
	for _, role := range []string{"ruthless-reviewer", "security-reviewer", "docs-currency-reviewer", "abcd:ruthless-reviewer"} {
		if !IsReviewRole(role) {
			t.Errorf("%s is a review role", role)
		}
	}
	if IsReviewRole("general-purpose") {
		t.Errorf("general-purpose is no review role")
	}
}

// TestTheReadingsBounds: a closing text past 256 KiB is read for its last
// part, and one entry says so; past 32 entries, one more holds the count.
func TestTheReadingsBounds(t *testing.T) {
	long := "A pre-existing fault at the start.\n" + strings.Repeat("plain prose line\n", (maxClosingBytes/17)+10) + "A flaky test at the end.\n"
	got := kinds(ReadClosingText(ReadInput{Text: long}))
	if len(got) != 2 || !strings.Contains(got[0], "256 KiB") || got[1] != "linew:A flaky test at the end." {
		t.Errorf("a text past the bound: %q", got)
	}
	var many strings.Builder
	for i := range maxFoundPerText + 5 {
		fmt.Fprintf(&many, "flaky test %d\n", i)
	}
	got = kinds(ReadClosingText(ReadInput{Text: many.String()}))
	if len(got) != maxFoundPerText+1 || !strings.Contains(got[maxFoundPerText], "5 more") {
		t.Errorf("a text past the entries' bound: %d entries, the last %q", len(got), got[len(got)-1])
	}
}

// TestClearingActsFollowTheKindTable: what the hold names as clearing each kind.
func TestClearingActsFollowTheKindTable(t *testing.T) {
	if got := ClearingActs(KindDoubt); !slices.Equal(got, []Act{ActCaptured, ActSettled}) {
		t.Errorf("doubt is cleared by %v", got)
	}
	if got := ClearingActs(KindCheck); slices.Contains(got, ActReceipt) {
		t.Errorf("a receipt is no act a session is told: %v", got)
	}
}
