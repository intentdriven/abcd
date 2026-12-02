package findings

import (
	"fmt"
	"strings"
	"testing"
)

// hold_test.go — step 2 of spc-2611252115253843: what of the list holds a
// session's stop, and the words the hold says.

func named(n int, kind Kind, text string) Entry {
	return Entry{Kind: kind, Session: "s1", Text: text, Name: fmt.Sprintf("%08x", n) + strings.Repeat("0", 56), At: t0}
}

// TestASessionOwesItsOwnEntriesAndTheWordsOnlyWhereAsked: the entries that
// count toward a session's hold are its own open ones; another session's
// never; one the words alone made only where every entry counts (away, or in
// an implementer's stage).
func TestASessionOwesItsOwnEntriesAndTheWordsOnlyWhereAsked(t *testing.T) {
	mine := named(1, KindUntested, "mine")
	words := named(2, KindLine, "a flaky test")
	words.Words = true
	other := named(3, KindUntested, "theirs")
	other.Session = "s2"
	v := View{Open: []Entry{mine, words, other}}
	if got := v.SessionOwed("s1", true); len(got) != 2 {
		t.Errorf("every entry counting: %d, want 2", len(got))
	}
	if got := v.SessionOwed("s1", false); len(got) != 1 || got[0].Text != "mine" {
		t.Errorf("the words not counting: %+v, want the one confirmed", got)
	}
	if got := v.SessionOwed("s3", true); len(got) != 0 {
		t.Errorf("a session with none: %+v", got)
	}
}

// TestTheHoldNamesEachEntryWithinItsBytes: ten entries at most by handle,
// kind and 120 bytes of text, then the count, within 3,000 bytes; the acts
// each kind takes, after the hook's own executable; and the word to name the
// handle on each line that answers. The short form is the count and the
// command.
func TestTheHoldNamesEachEntryWithinItsBytes(t *testing.T) {
	var owed []Entry
	fresh := map[string]bool{}
	for i := range 15 {
		e := named(i+1, KindUntested, strings.Repeat("é", 200)+fmt.Sprint(i))
		if i == 3 {
			e.Kind = KindDoubt
		}
		owed = append(owed, e)
		fresh[e.Name] = i < 2
	}
	reason, short := HoldWords(owed, fresh, "/opt/abcd/bin/abcd")
	if len(reason) > MaxHoldBytes {
		t.Errorf("the hold is %d bytes, past %d", len(reason), MaxHoldBytes)
	}
	if !strings.Contains(reason, owed[0].Handle()+" (untested, new)") || !strings.Contains(reason, owed[3].Handle()+" (doubt)") {
		t.Errorf("the hold does not name the entries by handle and kind:\n%s", reason)
	}
	if strings.Contains(reason, owed[10].Handle()) || !strings.Contains(reason, "and 5 more") {
		t.Errorf("the hold names more than ten, or does not count the rest:\n%s", reason)
	}
	for _, ln := range strings.Split(reason, "\n") {
		if strings.HasPrefix(ln, "- f-") {
			if _, text, _ := strings.Cut(ln, ": "); len(text) > 120 {
				t.Errorf("an entry's text is %d bytes, past 120: %q", len(text), text)
			}
		}
	}
	for _, want := range []string{"/opt/abcd/bin/abcd capture owed <handle>", "untested: --captured <iss-N>", "doubt: --captured <iss-N> | --settled <record>", "name the handle on each line that answers"} {
		if !strings.Contains(reason, want) {
			t.Errorf("the hold lacks %q:\n%s", want, reason)
		}
	}
	if !strings.Contains(short, "15") || !strings.Contains(short, "/opt/abcd/bin/abcd capture owed") || len(short) > 400 {
		t.Errorf("the short form: %q", short)
	}
	// A withheld entry says why in place of its text.
	w := named(99, KindLine, "")
	w.Withheld = WithheldScan
	reason, _ = HoldWords([]Entry{w}, map[string]bool{w.Name: true}, "abcd")
	if !strings.Contains(reason, "its text was withheld because the full scan could not run") || !strings.Contains(reason, ".abcd/config/pii.json") {
		t.Errorf("a withheld entry's hold:\n%s", reason)
	}
}

// TestThePersonsLineIsTheCountAndTheCommand.
func TestThePersonsLineIsTheCountAndTheCommand(t *testing.T) {
	if got := OwedLine(0, "abcd"); got != "" {
		t.Errorf("no entry: %q", got)
	}
	got := OwedLine(3, "abcd")
	if !strings.Contains(got, "3 findings") || !strings.Contains(got, "abcd capture owed") {
		t.Errorf("the person's line: %q", got)
	}
}
