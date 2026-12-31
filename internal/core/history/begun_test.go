package history

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// begunFixture is a hermetic home, a process table holding one live host, and
// marked sessions whose transcripts sit in a folder of their own.
type begunFixture struct {
	t    *testing.T
	dir  string
	tab  sessionname.Table
	live sessionname.Host
	dead sessionname.Host
}

func newBegunFixture(t *testing.T) *begunFixture {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	tab := sessionname.Table{ReadAt: time.Now(), Procs: []machineload.Proc{{PID: 700, PPID: 1, Name: "claude", Age: time.Hour}}}
	live, ok := tab.HostOf(700)
	if !ok {
		t.Fatal("no live host in the fixture table")
	}
	return &begunFixture{t: t, dir: t.TempDir(), tab: tab, live: live, dead: sessionname.Host{PID: 701, StartUnix: live.StartUnix}}
}

// note marks id under host, with body as its transcript; an empty body writes
// no transcript file.
func (f *begunFixture) note(id, body string, host sessionname.Host) string {
	f.t.Helper()
	path := filepath.Join(f.dir, id+".jsonl")
	if body != "" {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			f.t.Fatal(err)
		}
	}
	if err := NoteBegun(id, f.dir, path, host, f.table); err != nil {
		f.t.Fatal(err)
	}
	return path
}

func (f *begunFixture) table() (sessionname.Table, error) { return f.tab, nil }

func (f *begunFixture) recover(current string, deadline time.Time) Recovery {
	f.t.Helper()
	res, err := RecoverBegun(current, deadline, f.table)
	if err != nil {
		f.t.Fatal(err)
	}
	return res
}

// marked lists the sessions that still hold a marker.
func (f *begunFixture) marked() []string {
	f.t.Helper()
	dir, err := begunDirPath()
	if err != nil {
		f.t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		f.t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if id, ok := strings.CutSuffix(e.Name(), begunSuffix); ok {
			out = append(out, id)
		}
	}
	return out
}

func pendingIDs(t *testing.T) []string {
	t.Helper()
	p, err := ListPending()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range p {
		out = append(out, e.SessionID)
	}
	slices.Sort(out)
	return out
}

// Only an ended session is saved, one that cannot be saved does not stop the
// rest, and a marker leaves only once nothing more can come of it.
func TestRecoverBegunSavesEndedSessionsAlone(t *testing.T) {
	f := newBegunFixture(t)
	f.note("s-current", "current\n", f.dead)
	f.note("s-ended", "ended\n", f.dead)
	f.note("s-empty", "", f.dead)
	f.note("s-live", "live\n", f.live)
	big := f.note("s-big", "x", f.dead)
	if err := os.Truncate(big, maxTranscriptBytes+1); err != nil {
		t.Fatal(err)
	}
	locked := f.note("s-locked", "locked\n", f.dead)
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(f.dir, "s-link.jsonl")
	if err := os.Symlink(filepath.Join(f.dir, "s-ended.jsonl"), link); err != nil {
		t.Fatal(err)
	}
	f.note("s-link", "", f.dead)
	f.note("s-zlast", "last\n", f.dead)

	res := f.recover("s-current", time.Now().Add(time.Minute))
	// Root reads a mode-0 file, so the locked transcript is saved there.
	wantSaved, wantFailed, kept := 2, 3, []string{"s-current", "s-live", "s-locked"}
	if os.Geteuid() == 0 {
		wantSaved, wantFailed, kept = 3, 2, []string{"s-current", "s-live"}
	}
	if res.Saved != wantSaved || len(res.Failures) != wantFailed {
		t.Fatalf("saved %d, failures %+v; want %d saved and %d failures", res.Saved, res.Failures, wantSaved, wantFailed)
	}
	for _, failure := range res.Failures {
		// A locked transcript is tried again; a link and one over the cap never are.
		if strings.Contains(failure.Reason, f.dir) || failure.GivenUp == (failure.SessionID == "s-locked") {
			t.Errorf("failure %+v", failure)
		}
	}
	if got := f.marked(); !slices.Equal(got, kept) {
		t.Errorf("markers left = %v, want %v", got, kept)
	}
	if os.Geteuid() != 0 {
		if got := pendingIDs(t); !slices.Equal(got, []string{"s-ended", "s-zlast"}) {
			t.Errorf("staged = %v", got)
		}
	}
}

func TestRecoverBegunTornAndMissingMarkers(t *testing.T) {
	f := newBegunFixture(t)
	// A transcript with no marker is never looked for.
	if err := os.WriteFile(filepath.Join(f.dir, "s-unmarked.jsonl"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if res := f.recover("", time.Now().Add(time.Minute)); !reflect.DeepEqual(res, Recovery{}) {
		t.Fatalf("with no marker at all: %+v", res)
	}
	f.note("s-torn", "torn\n", f.dead)
	f.note("s-whole", "whole\n", f.dead)
	f.note("s-newer", "newer\n", f.dead)
	dir, _ := begunDirPath()
	if err := os.WriteFile(filepath.Join(dir, "s-torn"+begunSuffix), []byte(`{"schema":1,"sess`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "s-newer"+begunSuffix),
		[]byte(`{"schema":2,"session_id":"s-newer"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	res := f.recover("", time.Now().Add(time.Minute))
	if res.Saved != 1 || len(res.Failures) != 1 || res.Failures[0].SessionID != "s-torn" {
		t.Fatalf("%+v, want one saved and s-torn failed", res)
	}
	if got := pendingIDs(t); !slices.Equal(got, []string{"s-whole"}) {
		t.Errorf("staged = %v", got)
	}
	if got := f.marked(); !slices.Equal(got, []string{"s-newer"}) {
		t.Errorf("markers left = %v, want the newer schema's alone", got)
	}
}

func TestRecoverBegunWaitsForALaterPass(t *testing.T) {
	f := newBegunFixture(t)
	f.note("s-a", "a\n", f.dead)
	f.note("s-b", "b\n", f.dead)
	f.note("s-c", "c\n", f.live)

	// The transcript grows between the read and the second look: not saved,
	// and the marker stays.
	grown := f.note("s-grows", "one\n", f.dead)
	prev := afterEndedRead
	t.Cleanup(func() { afterEndedRead = prev })
	afterEndedRead = func(path string) {
		if path == grown {
			if err := os.WriteFile(path, []byte("one\ntwo\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}

	// A spent deadline still saves one, and counts the ended ones it left.
	res := f.recover("", time.Now().Add(-time.Second))
	if res.Saved != 1 || len(res.Failures) != 0 || res.Waiting != 2 {
		t.Fatalf("spent deadline: %+v, want one saved and two waiting", res)
	}
	res = f.recover("", time.Now().Add(time.Minute))
	if res.Saved != 1 || res.Waiting != 0 || len(res.Failures) != 0 {
		t.Fatalf("second pass: %+v", res)
	}
	if got := f.marked(); !slices.Equal(got, []string{"s-c", "s-grows"}) {
		t.Errorf("markers left = %v", got)
	}
}

// A marker rewritten after the pass listed it belongs to a session that started
// again, which the table the pass read may not show.
func TestRecoverBegunLeavesAMarkerRewrittenSinceTheListing(t *testing.T) {
	f := newBegunFixture(t)
	path := f.note("s-resumed", "one\n", f.dead)
	res, err := RecoverBegun("", time.Now().Add(time.Minute), func() (sessionname.Table, error) {
		if err := NoteBegun("s-resumed", f.dir, path, sessionname.Host{PID: 702, StartUnix: f.live.StartUnix}, f.table); err != nil {
			t.Fatal(err)
		}
		return f.tab, nil
	})
	if err != nil || !reflect.DeepEqual(res, Recovery{}) {
		t.Fatalf("res %+v err %v", res, err)
	}
	if got := f.marked(); !slices.Equal(got, []string{"s-resumed"}) {
		t.Errorf("markers left = %v", got)
	}
}

// A marker keeps the hosts still running as a new one is noted, drops those
// gone, and keeps them all where the table cannot be read.
func TestNoteBegunKeepsTheRunningHosts(t *testing.T) {
	f := newBegunFixture(t)
	path := f.note("s-hosts", "x\n", f.dead)
	hosts := func() (pids []int) {
		marker, err := begunPath("s-hosts")
		if err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(marker)
		if err != nil {
			t.Fatal(err)
		}
		m, ok := readBegun(raw, "s-hosts")
		if !ok {
			t.Fatalf("unreadable marker %s", raw)
		}
		for _, h := range m.Hosts {
			pids = append(pids, h.PID)
		}
		return pids
	}
	note := func(host sessionname.Host, read func() (sessionname.Table, error)) {
		if err := NoteBegun("s-hosts", f.dir, path, host, read); err != nil {
			t.Fatal(err)
		}
	}
	note(f.live, f.table)
	note(f.live, f.table)
	if got := hosts(); !slices.Equal(got, []int{700}) {
		t.Fatalf("hosts = %v, want the live one once", got)
	}
	unread := func() (sessionname.Table, error) { return sessionname.Table{}, os.ErrPermission }
	other := sessionname.Host{PID: 702, StartUnix: f.live.StartUnix}
	note(other, unread)
	if got := hosts(); !slices.Equal(got, []int{700, 702}) {
		t.Fatalf("hosts = %v, want both where the table cannot be read", got)
	}
	note(sessionname.Host{PID: 703, StartUnix: f.live.StartUnix}, f.table)
	if got := hosts(); !slices.Equal(got, []int{700, 703}) {
		t.Fatalf("hosts = %v, want the dead one dropped", got)
	}
}

// A transcript the end hook already staged is not counted again.
func TestRecoverBegunCountsOnlyWhatItStaged(t *testing.T) {
	f := newBegunFixture(t)
	path := f.note("s-staged", "x\n", f.dead)
	if _, err := StagePending(PendingMeta{SessionID: "s-staged", Cwd: f.dir, SourcePath: path}, []byte("x\n")); err != nil {
		t.Fatal(err)
	}
	if res := f.recover("", time.Now().Add(time.Minute)); !reflect.DeepEqual(res, Recovery{}) {
		t.Fatalf("res %+v", res)
	}
	if got := f.marked(); len(got) != 0 {
		t.Errorf("markers left = %v", got)
	}
}

// A lock another process holds says nothing about its session: a running one is
// not waited for, the rest are reported as not examined, and the pass is bounded.
func TestRecoverBegunDoesNotJudgeByALockItCannotTake(t *testing.T) {
	f := newBegunFixture(t)
	ids := []string{"s-0-running"}
	f.note("s-0-running", "x\n", f.live)
	for i := range 7 {
		ids = append(ids, fmt.Sprintf("s-%d-held", i+1))
		f.note(ids[i+1], "x\n", f.dead)
	}
	dir, err := begunDirPath()
	if err != nil {
		t.Fatal(err)
	}
	var res Recovery
	var took time.Duration
	var hold func(rest []string)
	hold = func(rest []string) {
		if len(rest) == 0 {
			start := time.Now()
			res = f.recover("", start.Add(time.Minute))
			took = time.Since(start)
			return
		}
		if err := fsutil.WithFileLock(stagingLockPath(dir, rest[0]), time.Second, func() error {
			hold(rest[1:])
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	hold(ids)
	if res.Saved != 0 || len(res.Failures) != 0 || len(res.Unexamined) != 5 || res.Waiting != 2 {
		t.Fatalf("took %s: %+v", took, res)
	}
	// The alternative the pass must cut short is a writer's patience with each
	// of the locks it gets to.
	if err := testtiming.CutShort.Check("the pass over held locks", took, maxBegunFailuresPerPass*stagingLockTimeout); err != nil {
		t.Error(err)
	}
	for _, u := range res.Unexamined {
		if u.SessionID == "s-0-running" {
			t.Errorf("a running session was named: %+v", u)
		}
	}
}

// A read that does not answer is given a bounded wait and counted, and no
// further read is begun behind it.
func TestRecoverBegunDoesNotWaitOnAReadThatDoesNotAnswer(t *testing.T) {
	f := newBegunFixture(t)
	stalls := f.note("s-a-stalls", "a\n", f.dead)
	f.note("s-b", "b\n", f.dead)
	release, entered := make(chan struct{}), make(chan struct{}, 8)
	prev, bound := afterEndedRead, endedReadBound
	t.Cleanup(func() { afterEndedRead, endedReadBound = prev, bound })
	endedReadBound = 100 * time.Millisecond
	afterEndedRead = func(path string) {
		if path == stalls {
			entered <- struct{}{}
			<-release
		}
	}
	defer close(release)
	done := make(chan Recovery, 1)
	go func() {
		res, _ := RecoverBegun("", time.Now().Add(time.Minute), f.table)
		done <- res
	}()
	var res Recovery
	select {
	case res = <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("the pass was held by a read that does not answer")
	}
	<-entered
	if res.Saved != 0 || len(res.Failures) != 1 || res.Failures[0].GivenUp || res.Waiting != 1 {
		t.Fatalf("%+v", res)
	}
	// It has failed once, so the other is read first at the next pass.
	if res = f.recover("", time.Now().Add(time.Minute)); res.Saved != 1 || len(res.Failures) != 1 {
		t.Fatalf("next pass: %+v", res)
	}
	<-entered
}

// Dropping a pending copy leaves the marker of a run noted after it was staged,
// and the marker where the copy is no longer the one judged.
func TestPlacePendingKeepsTheMarkerOfANewerRun(t *testing.T) {
	f := newBegunFixture(t)
	stage := func(id, body string) {
		if _, err := StagePending(PendingMeta{SessionID: id, Cwd: f.dir}, []byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	stage("s-resumed", "old\n")
	f.note("s-resumed", "new\n", f.live)
	f.note("s-restaged", "one\n", f.dead)
	stage("s-restaged", "one\n")
	_, err := PlacePending(func(string) (string, string, error) {
		stage("s-restaged", "two\n")
		return "", "", ErrNoRepository
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.marked(); !slices.Equal(got, []string{"s-restaged", "s-resumed"}) {
		t.Errorf("markers left = %v", got)
	}
}
