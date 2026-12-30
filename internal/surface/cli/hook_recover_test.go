package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/history"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/sessionname"
)

// recoverFixture is a repository, a hermetic home and a process table whose
// hosts the test starts and kills.
type recoverFixture struct {
	t             *testing.T
	repo, rootSHA string
	f             *nameFixture
}

func newRecoverFixture(t *testing.T) *recoverFixture {
	t.Helper()
	repo, rootSHA := sessionEndRepo(t)
	t.Setenv("ABCD_RULES_STATE_DIR", t.TempDir())
	noAmbientPluginRoot(t)
	f := &nameFixture{home: os.Getenv("HOME"), cwd: repo, made: time.Now()}
	prev := sessionNameMachine
	sessionNameMachine = func() (sessionname.Machine, bool) { return f.machine(), true }
	t.Cleanup(func() { sessionNameMachine = prev })
	return &recoverFixture{t: t, repo: repo, rootSHA: rootSHA, f: f}
}

// running makes hosts the live host processes, the first of them the one the
// next hook runs under.
func (r *recoverFixture) running(hosts ...int) {
	r.f.launch(hosts[0])
	for _, h := range hosts[1:] {
		r.f.procs = append(r.f.procs, machineload.Proc{PID: h, PPID: 1, Name: "claude", Age: time.Hour})
	}
}

func (r *recoverFixture) transcript(session, body string) string {
	r.t.Helper()
	path := filepath.Join(r.f.home, session+".jsonl")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		r.t.Fatal(err)
	}
	return path
}

func (r *recoverFixture) start(session, cwd, transcript string) (stdout, stderr string) {
	r.t.Helper()
	b, err := json.Marshal(map[string]string{"session_id": session, "cwd": cwd,
		"transcript_path": transcript, "hook_event_name": "SessionStart"})
	if err != nil {
		r.t.Fatal(err)
	}
	return runHook(r.t, string(b), "hook", "session-start")
}

// stored is the session ids the store holds a record of.
func (r *recoverFixture) stored() string {
	r.t.Helper()
	recs, err := history.List(r.repo, r.rootSHA)
	if err != nil {
		r.t.Fatal(err)
	}
	var ids []string
	for _, rec := range recs {
		ids = append(ids, rec.SessionID)
	}
	return strings.Join(ids, ",")
}

const recoveredLine = "abcd history: saved 1 session transcript(s) whose end had not been recorded; 0 could not be saved."

// recoveredWords stands in every line that reports ended sessions.
const recoveredWords = "whose end had not been recorded"

// A session killed before its end hook is staged by the next start, through
// the ordinary staging and drain, and only once (iss-2608210934566224).
func TestHookSessionStartSavesAKilledSession(t *testing.T) {
	r := newRecoverFixture(t)
	tp := r.transcript("s-killed", `{"role":"user","text":"hello"}`+"\n")
	r.running(7001)
	r.start("s-killed", r.repo, tp)

	r.running(7002) // 7001 is gone and its end hook never ran
	stdout, stderr := r.start("s-next", r.repo, "")

	if !strings.Contains(stdout, recoveredLine) {
		t.Errorf("stdout does not say one was saved:\n%s\nstderr:\n%s", stdout, stderr)
	}
	if got := r.stored(); got != "s-killed" {
		t.Fatalf("stored = %q, want s-killed (stderr: %s)", got, stderr)
	}
	r.running(7003)
	if stdout, _ := r.start("s-later", r.repo, ""); strings.Contains(stdout, recoveredWords) {
		t.Errorf("a saved session was reported again:\n%s", stdout)
	}
}

// A running session, another live session and a resumed one are never taken
// for ended.
func TestHookSessionStartLeavesRunningSessionsAlone(t *testing.T) {
	r := newRecoverFixture(t)
	tp := r.transcript("s-live", `{"role":"user","text":"hello"}`+"\n")
	quiet := func(session string) {
		t.Helper()
		stdout, stderr := r.start(session, r.repo, "")
		if strings.Contains(stdout, recoveredWords) || r.stored() != "" {
			t.Fatalf("at %s's start a running session was saved: stored %q\n%s\n%s", session, r.stored(), stdout, stderr)
		}
	}
	r.running(7001)
	r.start("s-live", r.repo, tp)
	quiet("s-live") // the session's own start again, as after a compaction
	quiet("s-cleared")

	r.running(7002, 7001) // another session beside it
	quiet("s-peer")

	r.running(7003) // resumed under a new host, the first one gone
	r.start("s-live", r.repo, tp)
	r.running(7004, 7003)
	quiet("s-other")

	// Killed, then resumed by a start that cannot identify its host, and by
	// one outside any repository: the earlier marker no longer speaks for it.
	r.running(7006)
	r.f.tableErr = errors.New("no process table")
	r.start("s-live", r.repo, tp)
	r.f.tableErr = nil
	quiet("s-beside")
	r.start("s-live", r.repo, tp)
	r.running(7007)
	r.start("s-live", t.TempDir(), tp)
	quiet("s-besides")

	r.start("s-live", r.repo, tp)
	r.running(7005) // and then killed
	stdout, stderr := r.start("s-last", r.repo, "")
	if got := r.stored(); got != "s-live" || !strings.Contains(stdout, recoveredLine) {
		t.Fatalf("stored = %q, want s-live\n%s\n%s", got, stdout, stderr)
	}
}

// The marker is cleared by a session end that staged, and by no other.
func TestHookSessionEndClearsTheMarkerOnlyWhenItStaged(t *testing.T) {
	r := newRecoverFixture(t)
	marker := func(session string) bool {
		_, err := os.Stat(abcdhome.Path(r.f.home, "transcripts", "begun", session+".json"))
		return err == nil
	}
	ok := r.transcript("s-ok", `{"role":"user","text":"fine"}`+"\n")
	r.running(7001)
	r.start("s-ok", r.repo, ok)
	if !marker("s-ok") {
		t.Fatal("the start left no marker")
	}
	runHook(t, endPayload(t, "s-ok", r.repo, ok), "hook", "session-end")
	if marker("s-ok") {
		t.Error("a staged session kept its marker")
	}

	failed := r.transcript("s-failed", `{"role":"user","text":"lost"}`+"\n")
	r.start("s-failed", r.repo, failed)
	pending := abcdhome.Path(r.f.home, "transcripts", "pending")
	if err := os.RemoveAll(pending); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pending, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	runHook(t, endPayload(t, "s-failed", r.repo, failed), "hook", "session-end")
	if !marker("s-failed") {
		t.Fatal("a session whose stage failed lost its marker")
	}
	if err := os.Remove(pending); err != nil {
		t.Fatal(err)
	}
	r.running(7002)
	_, stderr := r.start("s-next", r.repo, "")
	if got := r.stored(); !strings.Contains(got, "s-failed") {
		t.Fatalf("stored = %q, want s-failed among them\n%s", got, stderr)
	}
}

// Where capture does not run, a start leaves no marker, saves nothing and says
// nothing.
func TestHookSessionStartOutsideARepositoryMarksAndSaysNothing(t *testing.T) {
	r := newRecoverFixture(t)
	begun := abcdhome.Path(r.f.home, "transcripts", "begun")
	outside := t.TempDir()
	tp := r.transcript("s-outside", "x\n")
	r.running(7001)
	r.start("s-outside", outside, tp)
	if _, err := os.Stat(filepath.Join(begun, "s-outside.json")); err == nil {
		t.Error("a session outside any repository was marked")
	}
	inside := r.transcript("s-inside", "y\n")
	r.start("s-inside", r.repo, inside)

	r.running(7002)
	stdout, stderr := r.start("s-outside-2", outside, "")
	if strings.Contains(stdout+stderr, recoveredWords) {
		t.Errorf("a start outside any repository spoke of ended sessions:\n%s\n%s", stdout, stderr)
	}
	if _, err := os.Stat(filepath.Join(begun, "s-inside.json")); err != nil {
		t.Errorf("the ended session's marker was taken: %v", err)
	}
}
