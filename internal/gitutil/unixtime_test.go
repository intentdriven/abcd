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

// TestParseUnixTimeReadsACountPastInt64AsFarAhead: a count git prints past
// the top of int64 reads as far ahead, as strconv.ParseInt saturates it, and
// text that is no count does not read.
func TestParseUnixTimeReadsACountPastInt64AsFarAhead(t *testing.T) {
	now := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	for _, s := range []string{"18446744073709551615", "9223372036854775808", "9223372036854775807"} {
		if got, ok := ParseUnixTime(s); !ok || !got.After(now.AddDate(1000, 0, 0)) {
			t.Errorf("ParseUnixTime(%q) = %s, %v; want a time far ahead of %s", s, got, ok, now)
		}
	}
	if _, ok := ParseUnixTime("soon"); ok {
		t.Error("ParseUnixTime read text that is no count")
	}
}
