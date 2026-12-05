package gitutil

import (
	"errors"
	"math"
	"strconv"
	"time"
)

// maxUnixSeconds is the largest count of seconds since 1970 that time.Unix
// holds without wrapping: past it, the seconds added to reach year 1 overflow
// an int64 and the time reads as one in the far past.
const maxUnixSeconds = math.MaxInt64 - 62135596800

// UnixTime is the time sec seconds after 1970 in UTC, as git prints a commit
// date (%ct, %(committerdate:unix), a committer header's seconds). git stores
// any date up to the top of int64, so one past what a time.Time holds reads as
// the latest time it does hold, never as a wrapped one in the far past: a
// date ahead stays ahead.
func UnixTime(sec int64) time.Time {
	if sec > maxUnixSeconds {
		sec = maxUnixSeconds
	}
	return time.Unix(sec, 0).UTC()
}

// ParseUnixTime is the time git prints as s, a count of seconds since 1970,
// read through UnixTime; ok is false when s is no such count. A count past
// what an int64 holds reads as the largest it holds, as strconv.ParseInt
// answers it, so a date git prints past the top of int64 reads as far ahead
// here as everywhere else that reads it, never as the zero time.
func ParseUnixTime(s string) (t time.Time, ok bool) {
	sec, err := strconv.ParseInt(s, 10, 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return time.Time{}, false
	}
	return UnixTime(sec), true
}
