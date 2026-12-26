package scanner

import "testing"

type plainAugmenter struct{ ran *bool }

func (plainAugmenter) Available() error             { return nil }
func (a plainAugmenter) Scan(_, _ string) []Finding { *a.ran = true; return nil }

// An augmenter that cannot be told to honour no exemption degrades the scanner
// that was asked for one, and is not run.
func TestIgnoreExemptionsDegradesAnAugmenterThatCannot(t *testing.T) {
	ran := false
	sc, err := New(t.TempDir(), WithAugmenter(plainAugmenter{&ran}))
	if err != nil {
		t.Fatal(err)
	}
	sc.IgnoreExemptions()
	sc.ScanText("some text\n", "t")
	if unavailable, _ := sc.Unavailable(); !unavailable || ran {
		t.Errorf("unavailable = %v, ran = %v; want degraded and not run", unavailable, ran)
	}
}
