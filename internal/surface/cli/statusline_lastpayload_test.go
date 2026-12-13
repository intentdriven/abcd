package cli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/core/statusline"
	"github.com/intentdriven/abcd/internal/gittest"
)

// TestStatuslineKeepsTheLastPayload: on the path that renders abcd's row,
// the session's fill file keeps, beside the context share, the payload's
// model, effort, both usage windows with when each starts again, the root
// commit of the session's checkout and the time; the rules reader the status
// package reads through reads them back; the prompt hook still reads the share; and the file holds no
// path, no session id and no project text.
func TestStatuslineKeepsTheLastPayload(t *testing.T) {
	widenBudgets(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ABCD_PLUGIN_ROOT", "")
	t.Setenv("CLAUDE_PLUGIN_ROOT", "")
	t.Setenv(statuslineFallbackEnv, "")
	repo := readonlyCheckout(t)
	manageByMarker(t, repo)
	layFillDir(t, home)
	t.Chdir(realPath(t, t.TempDir()))
	at := time.Date(2026, 12, 4, 21, 15, 0, 0, time.UTC)
	prev := statusFillClock
	statusFillClock = func() time.Time { return at }
	t.Cleanup(func() { statusFillClock = prev })

	cmd := exec.Command("git", "-C", repo, "rev-list", "-n", "1", "--max-parents=0", "HEAD")
	cmd.Env = gittest.Env(t)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("root commit: %v", err)
	}
	rootCommit := strings.TrimSpace(string(out))

	payload := `{"cwd":"` + repo + `","session_id":"` + fillSession + `",` +
		`"model":{"id":"model-id","display_name":"Opus"},"effort":{"level":"high"},` +
		`"context_window":{"used_percentage":40},` +
		`"rate_limits":{"five_hour":{"used_percentage":12.5,"resets_at":1796000000},` +
		`"seven_day":{"used_percentage":30,"resets_at":1796400000}}}`
	if _, stderr, code := runStatuslineFrontDoor(payload); code != 0 {
		t.Fatalf("statusline: exit %d, stderr %q", code, stderr)
	}

	got, err := rules.ReadFillRecords(home)
	if err != nil {
		t.Fatalf("ReadFillRecords: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("read %d records, want the session's one: %+v", len(got), got)
	}
	r := got[0]
	if r.UsedPercentage == nil || *r.UsedPercentage != 40 || r.At != "2026-12-04T21:15:00Z" {
		t.Errorf("share and time = %+v", r)
	}
	if r.Model != "Opus" || r.Effort != "high" {
		t.Errorf("model and effort = %q, %q", r.Model, r.Effort)
	}
	if r.RootCommit != rootCommit {
		t.Errorf("root commit = %q, want the checkout's %q", r.RootCommit, rootCommit)
	}
	for _, w := range []struct {
		name   string
		got    *rules.UsageWindow
		pct    float64
		resets int64
	}{{"five-hour", r.FiveHour, 12.5, 1796000000}, {"seven-day", r.SevenDay, 30, 1796400000}} {
		want := time.Unix(w.resets, 0).UTC().Format(time.RFC3339)
		if w.got == nil || w.got.UsedPercentage == nil || *w.got.UsedPercentage != w.pct || w.got.ResetsAt != want {
			t.Errorf("%s window = %+v, want %v resetting %s", w.name, w.got, w.pct, want)
		}
	}
	if f := rules.ReadFill(home, fillSession, ""); f.UsedPercentage == nil || *f.UsedPercentage != 40 {
		t.Errorf("the prompt hook reads %+v, want the share 40", f)
	}

	data, err := os.ReadFile(fillPath(home, fillSession))
	if err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{repo, home, fillSession, "/", "model-id"} {
		if strings.Contains(string(data), banned) {
			t.Errorf("the fill file holds %q: %s", banned, data)
		}
	}
	fi, err := os.Lstat(fillPath(home, fillSession))
	if err != nil {
		t.Fatal(err)
	}
	if perm := fi.Mode().Perm(); perm != 0o600 {
		t.Errorf("the fill file's mode = %04o, want 0600 as before", perm)
	}
}

// TestStatuslineKeepsTheRootCommitWhenGitDoesNotAnswer: a refresh whose git
// share ends before the root commit is named keeps the root commit the
// session's record already holds, so the session stays with its project; a
// session with no record yet keeps none; and with no fill directory nothing
// is written.
func TestStatuslineKeepsTheRootCommitWhenGitDoesNotAnswer(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	repo := readonlyCheckout(t)
	const root = "0123456789abcdef0123456789abcdef01234567"
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	pct := 22.0
	p := statusline.Payload{SessionID: fillSession, ContextPct: &pct, Model: "Opus"}

	asked := 0
	prevAsk := statusRootCommit
	statusRootCommit = func(ctx context.Context, dir string) (string, error) {
		asked++
		return prevAsk(ctx, dir)
	}
	t.Cleanup(func() { statusRootCommit = prevAsk })
	if n := recordStatusFill(ended, repo, p); n != "" {
		t.Fatalf("no fill directory: note %q", n)
	}
	if asked != 0 {
		t.Errorf("with no fill directory the refresh asked git %d time(s) for a record it does not write", asked)
	}
	if _, err := os.Lstat(fillPath(home, fillSession)); !os.IsNotExist(err) {
		t.Fatalf("written with no fill directory: %v", err)
	}

	layFillDir(t, home)
	if n := recordStatusFill(ended, repo, p); n != "" {
		t.Fatalf("note %q", n)
	}
	if got, ok := rules.ReadFillRecord(home, fillSession); !ok || got.RootCommit != "" {
		t.Errorf("a session with no record and no git answer = %+v, ok=%v; want a record with no root commit", got, ok)
	}

	prior := 10.0
	if err := rules.WriteFillRecord(home, fillSession, rules.FillRecord{UsedPercentage: &prior, At: "2026-12-04T21:00:00Z", RootCommit: root}); err != nil {
		t.Fatal(err)
	}
	if n := recordStatusFill(ended, repo, p); n != "" {
		t.Fatalf("note %q", n)
	}
	got, ok := rules.ReadFillRecord(home, fillSession)
	if !ok || got.RootCommit != root || got.UsedPercentage == nil || *got.UsedPercentage != 22 {
		t.Errorf("after a refresh git did not answer: %+v, ok=%v; want the share 22 and the root commit kept", got, ok)
	}
}

// TestStatuslineDropsTheRootCommitWhenGitRefuses: the root commit the
// session's record held is kept only when git's question ran out of time; a
// git that answers with any other failure, or names no commit, writes the
// record with no root commit, so a session that moved to another checkout is
// never drawn under the project it left.
func TestStatuslineDropsTheRootCommitWhenGitRefuses(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	repo := readonlyCheckout(t)
	layFillDir(t, home)
	const root = "0123456789abcdef0123456789abcdef01234567"
	pct := 31.0
	p := statusline.Payload{SessionID: fillSession, ContextPct: &pct, Model: "Opus"}
	prevAsk := statusRootCommit
	t.Cleanup(func() { statusRootCommit = prevAsk })

	for _, tc := range []struct {
		name string
		ask  func(context.Context, string) (string, error)
	}{
		{"a failure that is no timeout", func(context.Context, string) (string, error) {
			return "", errors.New("fatal: not a git repository")
		}},
		{"no commit named", func(context.Context, string) (string, error) { return "", nil }},
		{"a word that is no object name", func(context.Context, string) (string, error) { return "HEAD", nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prior := 10.0
			if err := rules.WriteFillRecord(home, fillSession, rules.FillRecord{UsedPercentage: &prior, At: "2026-12-04T21:00:00Z", RootCommit: root}); err != nil {
				t.Fatal(err)
			}
			statusRootCommit = tc.ask
			if n := recordStatusFill(context.Background(), repo, p); n != "" {
				t.Fatalf("note %q", n)
			}
			got, ok := rules.ReadFillRecord(home, fillSession)
			if !ok || got.RootCommit != "" || got.UsedPercentage == nil || *got.UsedPercentage != 31 {
				t.Errorf("after git refused: %+v, ok=%v; want the share 31 and no root commit", got, ok)
			}
		})
	}

	t.Run("a deadline keeps it", func(t *testing.T) {
		prior := 10.0
		if err := rules.WriteFillRecord(home, fillSession, rules.FillRecord{UsedPercentage: &prior, At: "2026-12-04T21:00:00Z", RootCommit: root}); err != nil {
			t.Fatal(err)
		}
		statusRootCommit = func(context.Context, string) (string, error) { return "", context.DeadlineExceeded }
		if n := recordStatusFill(context.Background(), repo, p); n != "" {
			t.Fatalf("note %q", n)
		}
		if got, ok := rules.ReadFillRecord(home, fillSession); !ok || got.RootCommit != root {
			t.Errorf("after git ran out of time: %+v, ok=%v; want the root commit kept", got, ok)
		}
	})
}
