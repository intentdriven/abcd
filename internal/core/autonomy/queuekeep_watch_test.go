package autonomy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// watchedAway is awayFor with one directory in the home folder to watch.
func watchedAway(t *testing.T) (string, Options, string) {
	t.Helper()
	root, home := managedCopy(t)
	dir := filepath.Join(home, "watched")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	o := fixedOptions(home, time.Now().Truncate(time.Second))
	if _, err := SetAway(root, "", false, o); err != nil {
		t.Fatal(err)
	}
	return root, o, dir
}

// TestALongCloserNameKeepsTheWatch: git's name for the closer is cut to 128
// bytes, so however long it is the close is written whole and the home
// folder stays watched.
func TestALongCloserNameKeepsTheWatch(t *testing.T) {
	root, o, dir := watchedAway(t)
	st := storeFor(t, root, o)
	t.Setenv("GIT_AUTHOR_NAME", strings.Repeat("n", 70_000))
	o.Who = nil
	if _, err := Back(root, Caller{Agent: "CLAUDECODE", Session: "sess-long"}, o); err != nil {
		t.Fatal(err)
	}
	rec := mustRead(t, st)
	if n := len(rec.Closed.By); n == 0 || n > 128 {
		t.Errorf("the closer's name holds %d bytes, want 1 to 128", n)
	}
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	if got := st.ShownHomeDirsAlarm(rec, o.now()); !strings.Contains(got, `"~/watched"`) {
		t.Errorf("after the close, with the directory removed, the views say %q", got)
	}
}

// TestTheFallbackStubCarriesTheWatch: the closed record written without its
// lines still carries the sentinel and the watch.
func TestTheFallbackStubCarriesTheWatch(t *testing.T) {
	root, o, _ := watchedAway(t)
	st := storeFor(t, root, o)
	now := o.now()
	cur := mustRead(t, st)
	for n := 0; n < 140; n++ {
		cur.Queue = append(cur.Queue, QueuedStep{Step: keepWord(n), At: now, From: root, Handle: shortHash(keepWord(n)),
			Settled: &Settling{By: strings.Repeat("r", 150), From: root, At: now}})
	}
	raw, err := json.MarshalIndent(cur, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, st.RecordPath(), append(raw, '\n'))
	res, err := Back(root, Caller{Agent: "CLAUDECODE", Session: "sess-stub"}, o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Record == nil || !res.Record.SentinelLaid ||
		!slices.ContainsFunc(res.Record.HomeDirs, func(d HomeDir) bool { return d.Name == "watched" }) {
		t.Errorf("the stub = %+v, want the sentinel and the watch", res.Record)
	}
}

// TestNoViewSaysNoneIsMissingWithoutAWatch: a closing that kept a missing
// directory, on a record that lost its watch, does not say that none is
// missing now.
func TestNoViewSaysNoneIsMissingWithoutAWatch(t *testing.T) {
	root, o, _ := watchedAway(t)
	st := storeFor(t, root, o)
	rec := &Record{Closed: &Closing{At: o.now(), Agent: true, HomeDirsMissing: []string{`"gone" (gone)`}}}
	got := st.ShownHomeDirsAlarm(rec, o.now())
	if !strings.Contains(got, `"gone"`) || strings.Contains(got, "None of them is missing now") {
		t.Errorf("with no watch the views say %q", got)
	}
}

// TestAReplacedRecordSaysTheWatchWentWithIt: the close that replaces a record
// it cannot read says, in one note, that the queue and the watch are not in
// the closed record.
func TestAReplacedRecordSaysTheWatchWentWithIt(t *testing.T) {
	for name, c := range map[string]Caller{"the person": {}, "an agent": {Agent: "CLAUDECODE", Session: "sess-lost"}} {
		t.Run(name, func(t *testing.T) {
			root, o, _ := watchedAway(t)
			st := storeFor(t, root, o)
			mustWrite(t, st.RecordPath(), []byte("{"))
			res, err := Back(root, c, o)
			if err != nil {
				t.Fatal(err)
			}
			said := false
			for _, n := range res.Notes {
				said = said || (strings.Contains(n, "queue") && strings.Contains(n, "watch"))
			}
			if !said {
				t.Errorf("no note names both the queue and the watch: %q", res.Notes)
			}
			if c.Agent != "" {
				if lines := strings.Join(mustRead(t, st).Lines(), "\n"); !strings.Contains(lines, "watch") {
					t.Errorf("the closed record does not say the watch was lost:\n%s", lines)
				}
			}
		})
	}
}

// TestSettingAgainSaysTheSentinelHadGone: a sentinel gone when the mode is
// set again is laid anew, and the record keeps that it had gone, for the
// person to read on return.
func TestSettingAgainSaysTheSentinelHadGone(t *testing.T) {
	root, o, _ := watchedAway(t)
	st := storeFor(t, root, o)
	if err := os.Remove(st.SentinelPath()); err != nil {
		t.Fatal(err)
	}
	later := after(o, time.Minute)
	if _, err := SetAway(root, "", false, later); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(st.SentinelPath()); err != nil {
		t.Errorf("the sentinel was not laid anew: %v", err)
	}
	res, err := Back(root, Caller{}, later)
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Join(res.Lines, "\n"); !strings.Contains(lines, "sentinel") || !strings.Contains(lines, "may have been deleted") {
		t.Errorf("the person's back does not say the sentinel had gone:\n%s", lines)
	}
}
