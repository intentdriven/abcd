package cli

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/occupancy"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/gittest"
)

// sharedCheckout is a main checkout two live sessions started in, on a
// fixture machine whose process table holds both hosts.
func sharedCheckout(t *testing.T) (repo string, f *nameFixture) {
	t.Helper()
	repo, _ = sessionEndRepo(t)
	f = newNameFixture(t)
	f.procs = []machineload.Proc{
		{PID: 7001, PPID: 1, Name: "claude", Age: time.Hour},
		{PID: 7002, PPID: 1, Name: "claude", Age: time.Hour},
	}
	start := f.made.Add(-time.Hour).Unix()
	tab, _ := f.machine().ReadTable()
	for id, pid := range map[string]int{"s-one": 7001, "s-two": 7002} {
		if err := occupancy.Note(f.home, id, repo, sessionname.Host{PID: pid, StartUnix: start}, tab); err != nil {
			t.Fatal(err)
		}
	}
	return repo, f
}

func issueRecords(t *testing.T, root string) []string {
	t.Helper()
	got, _ := filepath.Glob(filepath.Join(root, ".abcd", "work", "issues", "*", "iss-*.md"))
	return got
}

// TestCaptureRefusesAMainCheckoutTwoLiveSessionsShare is iss-2610240859590333:
// on 2026-10-24 a session filed records into a main checkout another live
// session worked in, and nothing refused. A record verb there now backs off
// (exit 3), names the worktree store, and writes nothing.
func TestCaptureRefusesAMainCheckoutTwoLiveSessionsShare(t *testing.T) {
	repo, _ := sharedCheckout(t)
	t.Chdir(repo)

	_, err := runCLIErr(t, "capture", "a finding filed into a checkout two live sessions share")

	var ee *exitError
	if !errors.As(err, &ee) || ee.Code != 3 {
		t.Fatalf("want exit 3 (back off), got %v", err)
	}
	for _, want := range []string{"2 live sessions work in this main checkout", "git worktree add", "worktrees/<root-sha>/<name>", "Nothing was written"} {
		if !strings.Contains(ee.Msg, want) {
			t.Errorf("the refusal must say %q; got %q", want, ee.Msg)
		}
	}
	if recs := issueRecords(t, repo); len(recs) != 0 {
		t.Errorf("a refused capture wrote %v", recs)
	}
}

// TestDecideRefusesASharedMainCheckout holds the decision store to the same
// rule, through its own front door.
func TestDecideRefusesASharedMainCheckout(t *testing.T) {
	repo, _ := sharedCheckout(t)
	t.Chdir(repo)

	_, err := runCLIErr(t, "decide", "a decision recorded into a checkout two live sessions share")

	var ee *exitError
	if !errors.As(err, &ee) || ee.Code != 3 {
		t.Fatalf("want exit 3, got %v", err)
	}
}

// TestEveryOtherRecordWriterRefusesASharedMainCheckout: the record writers
// beyond the plain create paths refuse too, before they read or write
// anything, so no write through capture or intent lands in a shared main
// checkout.
func TestEveryOtherRecordWriterRefusesASharedMainCheckout(t *testing.T) {
	for _, args := range [][]string{
		{"capture", "migrate", "--apply"},
		{"capture", "resolve", "iss-1", "a note", "--impact", "fix"},
		{"intent", "a draft filed into a checkout two live sessions share"},
		{"intent", "plan", "itd-1"},
		{"intent", "audit", "itd-1"},
		{"intent", "audit", "--owed"},
		{"intent", "interview", "itd-1"},
		{"intent", "consistency", "ingest", "--findings-json", "absent.json"},
		{"spec", "close", "spc-1"},
		{"decide", "--adr", "an ADR minted into a checkout two live sessions share"},
	} {
		t.Run(strings.Join(args[:2], " "), func(t *testing.T) {
			repo, _ := sharedCheckout(t)
			t.Chdir(repo)
			_, err := runCLIErr(t, args...)
			var ee *exitError
			if !errors.As(err, &ee) || ee.Code != 3 || !strings.Contains(ee.Msg, "live sessions work in this main checkout") {
				t.Fatalf("%v: want the shared-checkout refusal (exit 3), got %v", args, err)
			}
		})
	}
}

// TestCaptureWritesInALinkedWorktreeOfASharedCheckout: the remedy the refusal
// names works. A linked worktree is a session's own, however many sessions
// share the main checkout it belongs to.
func TestCaptureWritesInALinkedWorktreeOfASharedCheckout(t *testing.T) {
	repo, f := sharedCheckout(t)
	wt := filepath.Join(t.TempDir(), "lane")
	cmd := exec.Command("git", "worktree", "add", "-q", "-b", "lane", wt)
	cmd.Dir = repo
	cmd.Env = gittest.Env(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git worktree add: %v: %s", err, out)
	}
	// Both sessions name the worktree too, so only the main-tree test can be
	// what lets this write through.
	tab, _ := f.machine().ReadTable()
	start := f.made.Add(-time.Hour).Unix()
	for id, pid := range map[string]int{"s-one": 7001, "s-two": 7002} {
		if err := occupancy.Note(f.home, id+"-wt", wt, sessionname.Host{PID: pid, StartUnix: start}, tab); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(wt)

	if _, err := runCLIErr(t, "capture", "a finding filed from a worktree of its own"); err != nil {
		t.Fatalf("a linked worktree must not be refused: %v", err)
	}
	if recs := issueRecords(t, wt); len(recs) != 1 {
		t.Errorf("want one record in the worktree, got %v", recs)
	}
}

// TestCaptureWritesWhereOneSessionWorks: a person working alone, or one
// session, is never held up by the rule.
func TestCaptureWritesWhereOneSessionWorks(t *testing.T) {
	repo, f := sharedCheckout(t)
	if err := occupancy.Forget(f.home, "s-two"); err != nil {
		t.Fatal(err)
	}
	t.Chdir(repo)

	if _, err := runCLIErr(t, "capture", "a finding filed where one session works"); err != nil {
		t.Fatalf("one session's checkout must not be refused: %v", err)
	}
}

// TestCaptureWritesOnceTheOtherSessionHasEnded: a session that ended without
// its SessionEnd hook stops counting when its host process is gone.
func TestCaptureWritesOnceTheOtherSessionHasEnded(t *testing.T) {
	repo, f := sharedCheckout(t)
	f.procs = f.procs[:1] // s-two's host has exited
	t.Chdir(repo)

	if _, err := runCLIErr(t, "capture", "a finding filed after a peer session crashed"); err != nil {
		t.Fatalf("an ended session must not count: %v", err)
	}
}

// TestSessionHooksNoteAndForgetTheCheckout: session start writes the marker
// naming the checkout and its host; session end removes it.
func TestSessionHooksNoteAndForgetTheCheckout(t *testing.T) {
	repo, _ := sessionEndRepo(t)
	f := newNameFixture(t)
	f.launch(7101)

	runHook(t, startJSON(t, "s-hooks", repo, nil), "hook", "session-start")

	marker := abcdhome.Path(f.home, "occupancy", "s-hooks.json")
	data, err := os.ReadFile(marker)
	if err != nil {
		t.Fatalf("session start must write the marker: %v", err)
	}
	real, _ := filepath.EvalSymlinks(repo)
	if !strings.Contains(string(data), `"checkout":"`+real+`"`) || !strings.Contains(string(data), `"host_pid":7101`) {
		t.Errorf("the marker must name the checkout and the host: %s", data)
	}

	runHook(t, endPayload(t, "s-hooks", repo, ""), "hook", "session-end")
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Errorf("session end must remove the marker: %v", err)
	}
}

// fileToolPayload is a host PreToolUse payload for a file-writing tool: the
// path rides in file_path, or in notebook_path for the notebook tool.
func fileToolPayload(t *testing.T, tool, cwd, path string) string {
	t.Helper()
	key := "file_path"
	if tool == "NotebookEdit" {
		key = "notebook_path"
	}
	b, err := json.Marshal(map[string]any{
		"session_id": "s-one", "cwd": cwd, "hook_event_name": "PreToolUse",
		"tool_name": tool, "tool_input": map[string]any{key: path, "content": "x"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestGuardHookDeniesAFileWriteIntoASharedMainCheckout is
// iss-2610280051498465: the record verbs refuse a main checkout two live
// sessions share, and so must the host's own file tools, which never pass
// through a verb. Every file-writing tool the manifest matches is denied with
// the verbs' own refusal, naming the worktree store, whichever directory the
// session itself works in, and a relative path or a folder not yet made is
// judged by the tree it would land in.
func TestGuardHookDeniesAFileWriteIntoASharedMainCheckout(t *testing.T) {
	repo, _ := sharedCheckout(t)
	elsewhere := t.TempDir()
	for _, tc := range []struct{ tool, cwd, path string }{
		{"Write", repo, filepath.Join(repo, "README.md")},
		{"Edit", elsewhere, filepath.Join(repo, "internal", "x.go")},
		{"MultiEdit", repo, filepath.Join(repo, "a", "new", "dir", "f.md")},
		{"NotebookEdit", repo, filepath.Join(repo, "nb.ipynb")},
		{"Write", repo, filepath.Join("docs", "relative.md")},
	} {
		t.Run(tc.tool+" "+filepath.Base(tc.path), func(t *testing.T) {
			stdout, stderr, code := runGuard(fileToolPayload(t, tc.tool, tc.cwd, tc.path), "guard", "hook")
			reason := mustDeny(t, stdout, stderr, code)
			for _, want := range []string{tc.tool, "2 live sessions work in this main checkout", "worktrees/<root-sha>/<name>"} {
				if !strings.Contains(reason, want) {
					t.Errorf("the deny must say %q; reason = %q", want, reason)
				}
			}
		})
	}
}

// TestGuardHookAllowsAFileWriteWhereNoPeerShares: a linked worktree of the
// shared checkout, a checkout one session works in, and a path in no
// checkout are all written silently: exit 0, nothing on either stream.
func TestGuardHookAllowsAFileWriteWhereNoPeerShares(t *testing.T) {
	repo, f := sharedCheckout(t)
	wt := filepath.Join(t.TempDir(), "lane")
	cmd := exec.Command("git", "worktree", "add", "-q", "-b", "lane", wt)
	cmd.Dir = repo
	cmd.Env = gittest.Env(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git worktree add: %v: %s", err, out)
	}
	allow := func(name, payload string) {
		t.Helper()
		stdout, stderr, code := runGuard(payload, "guard", "hook")
		if code != 0 || stdout != "" || stderr != "" {
			t.Errorf("%s: want a silent allow, got exit %d stdout %q stderr %q", name, code, stdout, stderr)
		}
	}
	allow("linked worktree", fileToolPayload(t, "Write", repo, filepath.Join(wt, "f.go")))
	allow("no checkout", fileToolPayload(t, "Edit", repo, filepath.Join(t.TempDir(), "f.go")))
	allow("the shared checkout's local tier", fileToolPayload(t, "Write", wt, filepath.Join(repo, ".abcd", ".work.local", "scratch", "handover.md")))
	if err := occupancy.Forget(f.home, "s-two"); err != nil {
		t.Fatal(err)
	}
	allow("one session", fileToolPayload(t, "Write", repo, filepath.Join(repo, "f.go")))
}

// TestGuardHookFailsOpenLoudOnAnUnreadableFileToolPayload: the guard hook's
// contract for a payload it cannot turn into a decision is fail open, loud
// (exit 1, a warning naming what runs unchecked), never a block. A file
// tool's payload is held to it: unreadable JSON, and a call naming no path.
func TestGuardHookFailsOpenLoudOnAnUnreadableFileToolPayload(t *testing.T) {
	sharedCheckout(t)
	for name, payload := range map[string]string{
		"unreadable": `{"tool_name":"Write","tool_input":{"file_path":`,
		"no path":    `{"tool_name":"Edit","tool_input":{"old_string":"a"}}`,
		"relative":   `{"tool_name":"Write","cwd":"some/dir","tool_input":{"file_path":"f.go"}}`,
	} {
		stdout, stderr, code := runGuard(payload, "guard", "hook")
		if code != 1 || stdout != "" {
			t.Errorf("%s: want fail-open loud (exit 1, empty stdout), got exit %d stdout %q", name, code, stdout)
		}
		if !strings.Contains(stderr, "NOT CHECKED") || !strings.Contains(stderr, "UNGUARDED") || strings.Contains(stderr, "command") {
			t.Errorf("%s: the warning must say the file write runs unchecked, not a command; stderr = %q", name, stderr)
		}
	}
}

// TestASharedMainCheckoutWhoseRecordsGitIgnoresNamesTheWayOut: the refusal of
// a person there would otherwise send them to a worktree, which refuses the
// write too (iss-2612232149566399).
func TestASharedMainCheckoutWhoseRecordsGitIgnoresNamesTheWayOut(t *testing.T) {
	repo, _ := sharedCheckout(t)
	asPerson(t)
	writeRepoFile(t, repo, ".gitignore", publicIgnore)
	t.Chdir(repo)
	_, err := runCLIErr(t, "capture", "a finding filed into a checkout two live sessions share", "--remedy", "keep it")
	msg := wantIgnoredRefusal(t, err, 3, "2 live sessions work in this main checkout", "git ignores", ".gitignore line 1",
		"type `abcd capture` with the same arguments here, as soon as fewer than two live sessions are working in this checkout", "Nothing was written")
	if strings.Contains(msg, "git worktree add") {
		t.Errorf("the refusal sends the person to a worktree, which would refuse too: %q", msg)
	}
	if recs := issueRecords(t, repo); len(recs) != 0 {
		t.Errorf("a refused capture wrote %v", recs)
	}
}

// TestGuardHookGivesTheWayOutWhereGitIgnoresARecord: when the hook turns down a
// record written in a main checkout, and a linked worktree would lose it, the
// reason given says what the person can do.
func TestGuardHookGivesTheWayOutWhereGitIgnoresARecord(t *testing.T) {
	repo, _ := loneSessionCheckout(t)
	writeRepoFile(t, repo, ".gitignore", publicIgnore)
	path := filepath.Join(repo, ".abcd", "work", "issues", "open", "iss-1-new.md")
	stdout, stderr, code := runGuard(fileToolPayload(t, "Write", repo, path), "guard", "hook")
	reason := mustDeny(t, stdout, stderr, code)
	for _, want := range []string{"never in a repository's main checkout", "git ignores", ".gitignore line 1", "`/.abcd/`",
		"The person writes this record at their own terminal in this checkout"} {
		if !strings.Contains(reason, want) {
			t.Errorf("the deny must say %q; reason = %q", want, reason)
		}
	}
	if strings.Contains(reason, "ahoy worktree add") {
		t.Errorf("the deny sends the agent to a worktree: %q", reason)
	}
}

// TestGuardHookShowsNoLongPatternOfAnIgnoreFile: the denial is read by an
// agent, and the pattern is the repository's text.
func TestGuardHookShowsNoLongPatternOfAnIgnoreFile(t *testing.T) {
	repo, _ := loneSessionCheckout(t)
	writeRepoFile(t, repo, ".gitignore", longWords)
	path := filepath.Join(repo, ".abcd", "work", "issues", "open", "iss-1-new.md")
	stdout, stderr, code := runGuard(fileToolPayload(t, "Write", repo, path), "guard", "hook")
	reason := mustDeny(t, stdout, stderr, code)
	for _, want := range []string{"git ignores", ".gitignore line 1", "its pattern is left out of this message"} {
		if !strings.Contains(reason, want) {
			t.Errorf("the deny must say %q; reason = %q", want, reason)
		}
	}
	if strings.Contains(reason, "report it done") || strings.Contains(reason, "`ignore") {
		t.Errorf("the deny prints the pattern: %q", reason)
	}
}
