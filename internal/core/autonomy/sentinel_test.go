package autonomy

import (
	"strings"
	"testing"
	"time"
)

// TestSentinelAlarmOnlyForALaidSentinelGoneWhileAway: the alarm is raised for
// a holding record that laid its sentinel and whose file is absent, and for
// nothing else: no record, an older record that laid none, a record ended by
// the person, or a sentinel in place.
func TestSentinelAlarmOnlyForALaidSentinelGoneWhileAway(t *testing.T) {
	now := time.Date(2026, 12, 17, 7, 0, 0, 0, time.UTC)
	st, err := StoreAt(t.TempDir(), strings.Repeat("ab", 20))
	if err != nil {
		t.Fatal(err)
	}
	holding := func(laid bool) *Record {
		return &Record{SchemaVersion: SchemaVersion, Start: now.Add(-time.Hour), Until: now.Add(time.Hour), SentinelLaid: laid}
	}
	closed := holding(true)
	closed.Closed = &Closing{At: now.Add(-time.Minute)}

	for _, tc := range []struct {
		name string
		rec  *Record
		want bool
	}{
		{"no record", nil, false},
		{"a record that laid none", holding(false), false},
		{"a record the person ended", closed, false},
		{"a laid sentinel gone while away", holding(true), true},
	} {
		got := st.SentinelAlarm(tc.rec, now)
		if (got != "") != tc.want {
			t.Errorf("%s: alarm %q, want one: %v", tc.name, got, tc.want)
		}
		if tc.want && !strings.Contains(got, "home folder may have been deleted") {
			t.Errorf("%s: alarm %q does not name the home folder", tc.name, got)
		}
	}

	if err := st.laySentinel(now); err != nil {
		t.Fatal(err)
	}
	if got := st.SentinelAlarm(holding(true), now); got != "" {
		t.Errorf("sentinel in place: alarm %q, want none", got)
	}
}

// TestFoldSentinelAlarmGoesFirst: the alarm leads the agent's reason on a
// held stop and the person's line otherwise, and no alarm changes nothing.
func TestFoldSentinelAlarmGoesFirst(t *testing.T) {
	if got := FoldSentinelAlarm(Verdict{Block: true, Reason: "owed"}, ""); got.Reason != "owed" || got.SystemMessage != "" {
		t.Errorf("no alarm changed the verdict: %+v", got)
	}
	if got := FoldSentinelAlarm(Verdict{Block: true, Reason: "owed"}, "gone"); got.Reason != "abcd: gone\n\nowed" || got.SystemMessage != "" {
		t.Errorf("held stop: %+v", got)
	}
	if got := FoldSentinelAlarm(Verdict{SystemMessage: "flagged"}, "gone"); got.SystemMessage != "abcd: gone flagged" {
		t.Errorf("allowed stop with a line: %+v", got)
	}
	if got := FoldSentinelAlarm(Verdict{}, "gone"); got.SystemMessage != "abcd: gone" || got.Block {
		t.Errorf("allowed silent stop: %+v", got)
	}
}
