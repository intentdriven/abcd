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
