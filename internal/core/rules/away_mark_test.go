package rules

import "testing"

// TestMarkAwaySent: the mark is the one field changed, over whatever ledgers
// were saved since, and a state a reset cleared is not marked again.
func TestMarkAwaySent(t *testing.T) {
	t.Setenv("ABCD_RULES_STATE_DIR", t.TempDir())
	saved := SessionState{Count: 4, Ledger: map[string]string{"PII": "a"}, Recalled: map[string]string{"mem-1": "b"}, FillUnknownSaid: true}
	if err := SaveState("s", saved); err != nil {
		t.Fatal(err)
	}
	if err := MarkAwaySent("s", "repo", "sig"); err != nil {
		t.Fatal(err)
	}
	got := LoadState("s")
	if got.AwaySent["repo"] != "sig" || got.Count != 4 || got.Ledger["PII"] != "a" || got.Recalled["mem-1"] != "b" || !got.FillUnknownSaid {
		t.Errorf("after the mark the state is %+v", got)
	}
	if err := ResetState("s"); err != nil {
		t.Fatal(err)
	}
	if err := MarkAwaySent("s", "repo", "sig"); err != nil {
		t.Fatal(err)
	}
	if got := LoadState("s"); got.AwaySent["repo"] != AwayUnsigned || got.Count != 0 {
		t.Errorf("a reset state was marked again: %+v", got)
	}
}

// TestResetKeepsAMarkThatSignsNoBlock: a reset clears every ledger and keeps of
// a mark, signed or a start's, only that there was one; with none it leaves
// none, and no file.
func TestResetKeepsAMarkThatSignsNoBlock(t *testing.T) {
	t.Setenv("ABCD_RULES_STATE_DIR", t.TempDir())
	for _, c := range []struct {
		name, mark, want string
		given            bool
	}{
		{name: "no block", want: ""},
		{name: "a block a prompt sent", mark: "sig", want: AwayUnsigned},
		{name: "a block the start gave", given: true, want: AwayUnsigned},
		{name: "one of each", mark: "sig", given: true, want: AwayUnsigned},
	} {
		saved := SessionState{Count: 4, Ledger: map[string]string{"PII": "a"}, Recalled: map[string]string{"mem-1": "b"}, FillUnknownSaid: true}
		saved.MarkAway("repo", c.mark)
		if err := SaveState(c.name, saved); err != nil {
			t.Fatal(err)
		}
		if c.given {
			if err := NoteAwayGiven(c.name, "repo"); err != nil {
				t.Fatal(err)
			}
		}
		// The second reset is the one a compaction adds to a start's.
		for range 2 {
			if err := ResetState(c.name); err != nil {
				t.Fatal(err)
			}
			got := LoadState(c.name)
			if got.AwaySent["repo"] != c.want || got.Count != 0 || len(got.Ledger) != 0 || len(got.Recalled) != 0 || got.FillUnknownSaid {
				t.Errorf("%s: the state is %+v, want the mark %q alone", c.name, got, c.want)
			}
			if got.AwayStands("repo", "sig", 0) {
				t.Errorf("%s: after a reset the mark stands for a signed block", c.name)
			}
		}
	}
}
