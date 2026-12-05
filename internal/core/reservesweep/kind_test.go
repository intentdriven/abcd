package reservesweep

import (
	"testing"
	"time"
)

// TestACommitterDatePastWhatATimeHoldsReadsAhead: a committer date git stores
// near the top of int64 reads as far ahead, so the sweep judges the tip
// recent, as it judges any date ahead, never as one settled long ago.
func TestACommitterDatePastWhatATimeHoldsReadsAhead(t *testing.T) {
	now := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	for _, v := range []string{"Mal <mal@example.invalid> 9223372036854775807 +0000", "Mal <mal@example.invalid> 9223371974719179008 +0000",
		"Mal <mal@example.invalid> 18446744073709551615 +0000"} {
		if got := committerTime(v); !got.After(now.AddDate(1000, 0, 0)) {
			t.Errorf("committerTime(%q) = %s; want a time far ahead of %s", v, got, now)
		}
	}
	if got := committerTime("Pat <pat@example.invalid> 1796428800 +0000"); !got.Equal(time.Unix(1796428800, 0).UTC()) {
		t.Errorf("an honest date read as %s", got)
	}
}
