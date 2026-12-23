package rules

import "testing"

// TestMarkAwaySent: the mark is the one field changed, over whatever ledgers
// were saved since, and a state a reset removed is not made again.
func TestMarkAwaySent(t *testing.T) {
	t.Setenv("ABCD_RULES_STATE_DIR", t.TempDir())
	saved := SessionState{Count: 4, Ledger: map[string]string{"PII": "a"}, Recalled: map[string]string{"mem-1": "b"}, FillUnknownSaid: true}
	if err := SaveState("s", saved); err != nil {
		t.Fatal(err)
	}
	if err := MarkAwaySent("s", "sig"); err != nil {
		t.Fatal(err)
	}
	got := LoadState("s")
	if got.AwaySent != "sig" || got.Count != 4 || got.Ledger["PII"] != "a" || got.Recalled["mem-1"] != "b" || !got.FillUnknownSaid {
		t.Errorf("after the mark the state is %+v", got)
	}
	if err := ResetState("s"); err != nil {
		t.Fatal(err)
	}
	if err := MarkAwaySent("s", "sig"); err != nil {
		t.Fatal(err)
	}
	if got := LoadState("s"); got.AwaySent != "" || got.Count != 0 {
		t.Errorf("a reset state was made again: %+v", got)
	}
}

// TestResetAtStartKeepsTheStartsMarkAlone: the reset at a session's start keeps
// the mark the start left, and nothing else; a mark that signs a block, and
// every ledger, goes with it, and so does the start's mark at any other reset.
func TestResetAtStartKeepsTheStartsMarkAlone(t *testing.T) {
	t.Setenv("ABCD_RULES_STATE_DIR", t.TempDir())
	saved := SessionState{Count: 4, Ledger: map[string]string{"PII": "a"}, Recalled: map[string]string{"mem-1": "b"}, FillUnknownSaid: true, AwaySent: "sig"}
	save := func() {
		t.Helper()
		if err := SaveState("s", saved); err != nil {
			t.Fatal(err)
		}
	}
	want := func(where, mark string) {
		t.Helper()
		if got := LoadState("s"); got.AwaySent != mark || got.Count != 0 || len(got.Ledger) != 0 || len(got.Recalled) != 0 || got.FillUnknownSaid {
			t.Errorf("%s: the state is %+v, want the mark %q alone", where, got, mark)
		}
	}
	save()
	if err := ResetAtStart("s"); err != nil {
		t.Fatal(err)
	}
	want("a signed mark", "")

	save()
	if err := NoteAwayGiven("s"); err != nil {
		t.Fatal(err)
	}
	if err := ResetAtStart("s"); err != nil {
		t.Fatal(err)
	}
	want("the start's mark", AwayUnsigned)
	if LoadState("s").AwayStands("sig", 0) {
		t.Error("the start's mark stands for a signed block")
	}
	if err := ResetState("s"); err != nil {
		t.Fatal(err)
	}
	want("another reset", "")
}
