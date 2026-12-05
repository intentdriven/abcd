package gitutil

import (
	"math"
	"testing"
	"time"
)

// TestUnixTimeKeepsADateAheadAhead: a commit date git stores near the top of
// int64 reads as the latest time a time.Time holds, after any honest date,
// never wrapped into the far past.
func TestUnixTimeKeepsADateAheadAhead(t *testing.T) {
	now := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	for _, sec := range []int64{math.MaxInt64, 9223371974719179008, maxUnixSeconds} {
		if got := UnixTime(sec); !got.After(now.AddDate(1000, 0, 0)) {
			t.Errorf("UnixTime(%d) = %s; want a time far ahead of %s", sec, got, now)
		}
	}
	if got := UnixTime(now.Unix()); !got.Equal(now) {
		t.Errorf("UnixTime(%d) = %s; want %s", now.Unix(), got, now)
	}
}
