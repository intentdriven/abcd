package cli

import (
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
// commit of the session's checkout and the time; the exported reader reads
// them back; the prompt hook still reads the share; and the file holds no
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

	got, err := statusline.ReadLastPayloads(home)
	if err != nil {
		t.Fatalf("ReadLastPayloads: %v", err)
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
