package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/history"
)

// marker is a session's start marker on disk, "" when there is none.
func (r *recoverFixture) marker(session string) string {
	data, err := os.ReadFile(abcdhome.Path(r.f.home, "transcripts", "begun", session+".json"))
	if err != nil {
		return ""
	}
	return string(data)
}

// A session open under two hosts has ended only once both are gone, and an
// end hook speaks for its own host alone.
func TestHookSessionStartWaitsForEveryHostOfASession(t *testing.T) {
	r := newRecoverFixture(t)
	first := `{"role":"user","text":"first"}` + "\n"
	tp := r.transcript("s-two", first)
	quiet := func(session, why string) {
		t.Helper()
		if stdout, stderr := r.start(session, r.repo, ""); strings.Contains(stdout, recoveredWords) {
			t.Fatalf("%s: a session still open was saved:\n%s\n%s", why, stdout, stderr)
		}
	}
	r.running(7001)
	r.start("s-two", r.repo, tp)
	r.running(7002, 7001)
	r.start("s-two", r.repo, tp)

	r.running(7003, 7001) // the newer host dies
	quiet("s-peer", "after the newer host died")

	r.running(7004, 7001)
	r.start("s-two", r.repo, tp)
	if got := strings.Count(r.marker("s-two"), `"host_pid"`); got != 2 {
		t.Fatalf("the marker names %d hosts, want the two alive: %s", got, r.marker("s-two"))
	}
	runHook(t, endPayload(t, "s-two", r.repo, tp), "hook", "session-end") // the newer one ends
	if r.marker("s-two") == "" {
		t.Fatal("an end in one host removed the marker of the other, still running")
	}
	quiet("s-peer-2", "after the newer host ended")

	r.transcript("s-two", first+`{"role":"user","text":"second"}`+"\n")
	r.running(7005) // and the older one is killed
	if stdout, stderr := r.start("s-last", r.repo, ""); !strings.Contains(stdout, recoveredLine) {
		t.Fatalf("the session was not saved once every host was gone:\n%s\n%s", stdout, stderr)
	}
}

// A session whose transcript always fails to read neither holds back the ones
// after it nor stays for ever, and is named on stderr alone.
func TestHookSessionStartGivesUpASaveThatKeepsFailing(t *testing.T) {
	r := newRecoverFixture(t)
	prev := sessionStartRecoverBound
	sessionStartRecoverBound = -time.Hour // every start is a slow one
	t.Cleanup(func() { sessionStartRecoverBound = prev })
	// A path below a regular file cannot be examined, by any account.
	notDir := r.transcript("a-file", "x\n")
	r.running(7001)
	r.start("s-a-bad", r.repo, filepath.Join(notDir, "gone.jsonl"))
	r.start("s-b-bad", r.repo, filepath.Join(notDir, "also.jsonl"))
	r.start("s-z-good", r.repo, r.transcript("s-z-good", `{"role":"user","text":"hi"}`+"\n"))

	gaveUp := 0
	for i := range 8 {
		r.running(7100 + i)
		stdout, stderr := r.start(fmt.Sprintf("s-next-%d", i), r.repo, "")
		if strings.Contains(stdout, "-bad") {
			t.Fatalf("stdout names a session: %s", stdout)
		}
		if i == 0 {
			for _, id := range []string{"s-a-bad", "s-b-bad"} {
				if !strings.Contains(stderr, id) {
					t.Errorf("stderr does not name %s:\n%s", id, stderr)
				}
			}
			if got := r.stored(); got != "s-z-good" {
				t.Fatalf("stored = %q, want s-z-good behind two failing ones\n%s", got, stderr)
			}
		}
		gaveUp += strings.Count(stderr, "is not tried again")
	}
	if r.marker("s-a-bad") != "" || r.marker("s-b-bad") != "" {
		t.Error("a save that keeps failing was never given up")
	}
	if gaveUp != 2 {
		t.Errorf("giving up was said %d times, want once for each of the two", gaveUp)
	}
}

// One start meets a bounded number of failing saves and leaves the rest.
func TestHookSessionStartBoundsTheFailuresOfOneStart(t *testing.T) {
	r := newRecoverFixture(t)
	notDir := r.transcript("a-file", "x\n")
	r.running(7001)
	for i := range 7 {
		r.start(fmt.Sprintf("s-bad-%d", i), r.repo, filepath.Join(notDir, "gone.jsonl"))
	}
	r.running(7002)
	stdout, stderr := r.start("s-next", r.repo, "")
	if want := "saved 0 session transcript(s) whose end had not been recorded; 5 could not be saved. 2 more wait"; !strings.Contains(stdout, want) {
		t.Fatalf("stdout does not hold %q:\n%s\n%s", want, stdout, stderr)
	}
	// Those not yet tried come first at the next start.
	_, stderr = r.start("s-later", r.repo, "")
	for _, id := range []string{"s-bad-5", "s-bad-6"} {
		if !strings.Contains(stderr, id) {
			t.Errorf("stderr does not name %s:\n%s", id, stderr)
		}
	}
}

// A transcript the person discards takes its start marker with it, so no later
// start stages it again; a marker that cannot be cleared stops the discard.
func TestDiscardClearsTheStartMarker(t *testing.T) {
	r := newRecoverFixture(t)
	body := `{"role":"user","text":"unwanted"}` + "\n"
	r.running(7001)
	r.start("s-pend", r.repo, r.transcript("s-pend", body))
	r.start("s-staged", r.repo, r.transcript("s-staged", body))
	// An end hook cut off between staging and clearing leaves both.
	if _, err := history.StagePending(history.PendingMeta{SessionID: "s-pend", Cwd: r.repo}, []byte(body)); err != nil {
		t.Fatal(err)
	}
	staged, err := history.Stage(r.repo, r.rootSHA, history.StageMeta{Lineage: history.CaptureMeta{SessionID: "s-staged"}}, []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := history.DiscardPending("s-pend.raw"); err != nil {
		t.Fatal(err)
	}
	if _, err := history.Discard(r.repo, r.rootSHA, filepath.Base(staged.Staged.Path)); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"s-pend", "s-staged"} {
		if r.marker(id) != "" {
			t.Errorf("%s kept its start marker through the discard", id)
		}
	}
	r.running(7002)
	if stdout, _ := r.start("s-next", r.repo, ""); strings.Contains(stdout, recoveredWords) || r.stored() != "" {
		t.Errorf("a discarded transcript came back: stored %q, %s", r.stored(), stdout)
	}

	// A marker that cannot be removed: the discard fails and deletes nothing.
	stuck := abcdhome.Path(r.f.home, "transcripts", "begun", "s-stuck.json")
	if err := os.MkdirAll(filepath.Join(stuck, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := history.StagePending(history.PendingMeta{SessionID: "s-stuck", Cwd: r.repo}, []byte(body)); err != nil {
		t.Fatal(err)
	}
	if _, err := history.DiscardPending("s-stuck.raw"); err == nil {
		t.Error("a discard that could not clear the marker reported success")
	}
	if p, err := history.ListPending(); err != nil || len(p) != 1 {
		t.Errorf("the transcript was deleted all the same: %v %v", p, err)
	}
}

// A pending transcript dropped as belonging to no repository takes its marker
// with it.
func TestDroppingAPendingTranscriptClearsTheStartMarker(t *testing.T) {
	r := newRecoverFixture(t)
	r.running(7001)
	r.start("s-drop", r.repo, r.transcript("s-drop", "x\n"))
	// No store noted the session, so only its cwd could place it.
	if err := os.RemoveAll(abcdhome.Path(r.f.home, "transcripts", r.rootSHA, "sessions")); err != nil {
		t.Fatal(err)
	}
	if _, err := history.StagePending(history.PendingMeta{SessionID: "s-drop", Cwd: r.f.home}, []byte("x\n")); err != nil {
		t.Fatal(err)
	}
	res, err := history.PlacePending(func(string) (string, string, error) { return "", "", history.ErrNoRepository })
	if err != nil || len(res.Dropped) != 1 {
		t.Fatalf("dropped = %+v, err %v", res.Dropped, err)
	}
	if r.marker("s-drop") != "" {
		t.Error("a dropped transcript kept its start marker")
	}
}

// An end hook that staged but could not clear the marker leaves nothing for the
// next start to call saved.
func TestHookSessionStartDoesNotCountAStagedSessionAsSaved(t *testing.T) {
	r := newRecoverFixture(t)
	tp := r.transcript("s-staged", `{"role":"user","text":"hello"}`+"\n")
	r.running(7001)
	r.start("s-staged", r.repo, tp)
	r.f.tableErr = errors.New("no process table")
	runHook(t, endPayload(t, "s-staged", r.repo, tp), "hook", "session-end")
	r.f.tableErr = nil
	r.running(7002)
	stdout, stderr := r.start("s-next", r.repo, "")
	if strings.Contains(stdout, "session transcript(s)") || r.marker("s-staged") != "" || r.stored() != "s-staged" {
		t.Fatalf("stored %q, marker %q\n%s\n%s", r.stored(), r.marker("s-staged"), stdout, stderr)
	}
}

// A start that removes a marker says the session is no longer covered.
func TestHookSessionStartSaysWhenItDropsAMarker(t *testing.T) {
	r := newRecoverFixture(t)
	const uncovered = "its transcript is not saved"
	tp := r.transcript("s-one", "x\n")
	r.running(7001)
	drops := map[string]func() string{
		"outside a repository": func() string { _, e := r.start("s-one", t.TempDir(), tp); return e },
		"with no host": func() string {
			r.f.tableErr = errors.New("no process table")
			defer func() { r.f.tableErr = nil }()
			_, e := r.start("s-one", r.repo, tp)
			return e
		},
	}
	for name, start := range drops {
		r.start("s-one", r.repo, tp)
		if stderr := start(); r.marker("s-one") != "" || !strings.Contains(stderr, uncovered) {
			t.Errorf("a start %s: marker %q, stderr %s", name, r.marker("s-one"), stderr)
		}
		if stderr := start(); strings.Contains(stderr, "marker an earlier run left") {
			t.Errorf("a start %s with no marker spoke of one: %s", name, stderr)
		}
	}
}

// The advice for a session given up is one that can work.
func TestHookSessionStartAdvisesOnlyWhatCanWork(t *testing.T) {
	r := newRecoverFixture(t)
	big := r.transcript("s-big", "x")
	if err := os.Truncate(big, 64<<20+1); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(r.f.home, "s-link.jsonl")
	if err := os.Symlink(r.transcript("elsewhere", "x\n"), link); err != nil {
		t.Fatal(err)
	}
	r.running(7001)
	r.start("s-big", r.repo, big)
	r.start("s-link", r.repo, link)
	r.running(7002)
	_, stderr := r.start("s-next", r.repo, "")
	said := map[string]string{}
	for _, l := range strings.Split(stderr, "\n") {
		for _, id := range []string{"s-big", "s-link"} {
			if strings.Contains(l, "session "+id+" ") {
				said[id] = l
			}
		}
	}
	if l := said["s-big"]; !strings.Contains(l, "abcd cannot store it") || strings.Contains(l, "by hand") {
		t.Errorf("over the cap: %q", l)
	}
	if l := said["s-link"]; !strings.Contains(l, "--session s-link") || !strings.Contains(l, "regular file that holds it") {
		t.Errorf("a link: %q", l)
	}
}
