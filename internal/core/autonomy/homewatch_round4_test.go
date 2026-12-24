package autonomy

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// homewatch_round4_test.go — the fourth review round of iss-2612201912320408.

// resetOverAnAgentsClose sets the mode over a and b, removes a, lets an
// agent's session end it, sets it again and makes a again, so a fresh read
// finds nothing missing. a's recorded inode number is cleared, so the test
// does not depend on whether the file system hands the old one back.
func resetOverAnAgentsClose(t *testing.T) (root, home string, now time.Time) {
	t.Helper()
	root, home, now = awayLosingA(t)
	if _, err := Back(root, agentCaller, fixedOptions(home, now.Add(time.Minute))); err != nil {
		t.Fatal(err)
	}
	if _, err := SetAway(root, "", false, fixedOptions(home, now.Add(2*time.Minute))); err != nil {
		t.Fatal(err)
	}
	madeAgainUnseen(t, root, home, "a")
	return root, home, now
}

// madeAgainUnseen makes the watched directory name again and clears its
// recorded inode number, so a fresh read finds it in place whether or not the
// file system hands the old number back.
func madeAgainUnseen(t *testing.T, root, home, name string) {
	t.Helper()
	mkdirs(t, home, name)
	if _, err := storeOf(t, root, home).Update(func(cur *Record) (*Record, error) {
		for i := range cur.HomeDirs {
			if cur.HomeDirs[i].Name == name {
				cur.HomeDirs[i].Ino = 0
			}
		}
		return cur, nil
	}); err != nil {
		t.Fatal(err)
	}
}

// TestThePersonsBackAfterASetAgainNamesWhatTheAgentsCloseKept: once the mode
// is set again over an agent's close, the person's own `abcd mode back` and
// a view while the record holds still name what that close found missing,
// though the directory has since been made again.
func TestThePersonsBackAfterASetAgainNamesWhatTheAgentsCloseKept(t *testing.T) {
	root, home, now := resetOverAnAgentsClose(t)
	st := storeOf(t, root, home)
	rec, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	wantNamesAOnly(t, "view while the re-set mode holds", st.ShownHomeDirsAlarm(rec, now.Add(3*time.Minute)))
	res, err := Back(root, Caller{}, fixedOptions(home, now.Add(3*time.Minute)))
	if err != nil {
		t.Fatal(err)
	}
	wantNamesAOnly(t, "the person's back after a set again", res.HomeDirsAlarm)
}

// TestASecondAgentsCloseKeepsTheEarlierList: an agent's close over a record
// that carries an unread close keeps that close's list in its own, so a view,
// and a further set, lose nothing.
func TestASecondAgentsCloseKeepsTheEarlierList(t *testing.T) {
	root, home, now := resetOverAnAgentsClose(t)
	res, err := Back(root, agentCaller, fixedOptions(home, now.Add(3*time.Minute)))
	if err != nil {
		t.Fatal(err)
	}
	wantNamesAOnly(t, "the second agent's back", res.HomeDirsAlarm)
	st := storeOf(t, root, home)
	wantNamesAOnly(t, "view of the second agent's close", st.ShownHomeDirsAlarm(res.Record, now.Add(4*time.Minute)))
	rec, err := SetAway(root, "", false, fixedOptions(home, now.Add(5*time.Minute)))
	if err != nil {
		t.Fatal(err)
	}
	wantNamesAOnly(t, "view after a third set", st.ShownHomeDirsAlarm(rec, now.Add(6*time.Minute)))
}

// TestAFoldedListNamesEachOnceAndCountsTheRest: the folded list names each
// directory once, the earlier close's first, keeps eight and counts the rest,
// counting none twice.
func TestAFoldedListNamesEachOnceAndCountsTheRest(t *testing.T) {
	// Twelve go in all, ~/z after the first close: four past the eight,
	// whether or not the second close can still see that ~/a went.
	for _, tc := range []struct {
		name string
		made bool // ~/a is made again before the second close
	}{
		{"one made again, one more gone", true},
		{"all still gone, one more gone", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, home := managedCopy(t)
			names := []string{"a"}
			for i := range 10 {
				names = append(names, fmt.Sprintf("d%02d", i))
			}
			mkdirs(t, home, append(names, "z")...)
			now := time.Now().Truncate(time.Second)
			if _, err := SetAway(root, "", false, fixedOptions(home, now)); err != nil {
				t.Fatal(err)
			}
			for _, n := range names {
				if err := os.Remove(filepath.Join(home, n)); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := Back(root, agentCaller, fixedOptions(home, now.Add(time.Minute))); err != nil {
				t.Fatal(err)
			}
			if _, err := SetAway(root, "", false, fixedOptions(home, now.Add(2*time.Minute))); err != nil {
				t.Fatal(err)
			}
			if tc.made {
				madeAgainUnseen(t, root, home, "a")
			}
			if err := os.Remove(filepath.Join(home, "z")); err != nil {
				t.Fatal(err)
			}
			res, err := Back(root, agentCaller, fixedOptions(home, now.Add(3*time.Minute)))
			if err != nil {
				t.Fatal(err)
			}
			c := res.Record.Closed
			if len(c.HomeDirsMissing) != 8 || c.HomeDirsMissingMore != 4 {
				t.Fatalf("closing names %q and %d more, want eight and four more", c.HomeDirsMissing, c.HomeDirsMissingMore)
			}
			if n := strings.Count(strings.Join(c.HomeDirsMissing, ","), `"~/a"`); n != 1 || !strings.HasPrefix(c.HomeDirsMissing[0], `"~/a" `) {
				t.Errorf("closing names %q, want ~/a first and once", c.HomeDirsMissing)
			}
		})
	}
}

// wantSaysHowTheCheckEnds fails unless alarm says an agent's session ended
// the mode at at, and that the person's acknowledgement ends the check.
func wantSaysHowTheCheckEnds(t *testing.T, what, alarm string, at time.Time) {
	t.Helper()
	for _, w := range []string{"An agent's session ended the away mode at " + showTime(at), "`abcd mode back --ack`", "made the change themselves"} {
		if !strings.Contains(alarm, w) {
			t.Errorf("%s: alarm %q does not say %q", what, alarm, w)
		}
	}
	if n := strings.Count(alarm, alarmAdvice); n != 1 || strings.Count(alarm, "`abcd mode back --ack`") != 1 {
		t.Errorf("%s: alarm %q, want the advice and the way to end the check once each", what, alarm)
	}
}

// TestTheAlarmOverAnAgentsCloseSaysHowTheCheckEnds: while the check goes on
// only because an agent's session ended the mode, each alarm says so and
// names the command that ends it; while the mode holds, neither does.
func TestTheAlarmOverAnAgentsCloseSaysHowTheCheckEnds(t *testing.T) {
	root, home, now := awayLosingA(t)
	st := storeOf(t, root, home)
	if err := os.Remove(st.SentinelPath()); err != nil {
		t.Fatal(err)
	}
	rec, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	if got := st.AwayAlarm(rec, now); strings.Contains(got, "--ack") {
		t.Errorf("while the mode holds: alarm %q names --ack", got)
	}
	closedAt := now.Add(time.Minute)
	res, err := Back(root, agentCaller, fixedOptions(home, closedAt))
	if err != nil {
		t.Fatal(err)
	}
	at := now.Add(2 * time.Minute)
	wantSaysHowTheCheckEnds(t, "the directories' alarm", st.HomeDirsAlarm(res.Record, at), closedAt)
	wantSaysHowTheCheckEnds(t, "the sentinel's alarm", st.SentinelAlarm(res.Record, at), closedAt)
	wantSaysHowTheCheckEnds(t, "both", st.AwayAlarm(res.Record, at), closedAt)
}

// TestTheStopCheckWatchesACarriedRecordThatLapsedUnread: a record carried
// from an agent's close that lapsed unclosed is not itself an agent-closed
// record, but the close it carries is unread, so the check goes on.
func TestTheStopCheckWatchesACarriedRecordThatLapsedUnread(t *testing.T) {
	root, home := managedCopy(t)
	mkdirs(t, home, "a", "b")
	now := time.Now().Truncate(time.Second)
	if _, err := SetAway(root, "", false, fixedOptions(home, now)); err != nil {
		t.Fatal(err)
	}
	closedAt := now.Add(time.Minute)
	if _, err := Back(root, agentCaller, fixedOptions(home, closedAt)); err != nil {
		t.Fatal(err)
	}
	rec, err := SetAway(root, now.Add(time.Hour).Format(time.RFC3339), false, fixedOptions(home, now.Add(2*time.Minute)))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(home, "a")); err != nil {
		t.Fatal(err)
	}
	at := now.Add(2 * time.Hour)
	if !rec.Lapsed(at) || rec.Unacknowledged() {
		t.Fatalf("the record is not a lapsed, unclosed one: %+v", rec)
	}
	got := storeOf(t, root, home).AwayAlarm(rec, at)
	wantNamesAOnly(t, "a carried record lapsed unread", got)
	wantSaysHowTheCheckEnds(t, "a carried record lapsed unread", got, closedAt)
}

// TestAViewNamesAMissingHomeDirOnALapsedRecord: a record that ended by its
// time, not closed, ends the stop check, and a view still names what is
// missing and how the person ends the record.
func TestAViewNamesAMissingHomeDirOnALapsedRecord(t *testing.T) {
	root, home := managedCopy(t)
	mkdirs(t, home, "a", "b")
	now := time.Now().Truncate(time.Second)
	rec, err := SetAway(root, now.Add(time.Hour).Format(time.RFC3339), false, fixedOptions(home, now))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(home, "a")); err != nil {
		t.Fatal(err)
	}
	at := now.Add(2 * time.Hour)
	st := storeOf(t, root, home)
	if got := st.AwayAlarm(rec, at); got != "" {
		t.Errorf("the stop check after the window: alarm %q, want none", got)
	}
	got := st.ShownHomeDirsAlarm(rec, at)
	wantNamesAOnly(t, "view of a lapsed record", got)
	if !strings.Contains(got, "`abcd mode back`") {
		t.Errorf("view of a lapsed record: %q does not say how the person ends it", got)
	}
	wantNamesAOnly(t, "ShownHomeDirsAlarmAt", ShownHomeDirsAlarmAt(root, rec, fixedOptions(home, at)))
}
