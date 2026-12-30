package runner

import (
	"errors"
	"testing"
	"time"
)

// Only codex's own wording for a sign-in that failed makes a failed turn a
// wait; another error that speaks of signing in is a failed run.
func TestOnlyCodexsOwnSignInWordingWaits(t *testing.T) {
	for name, tc := range map[string]struct {
		said, stderr string
		waits        bool
	}{
		"a refused token refresh": {said: "Your access token could not be refreshed because your refresh token has expired. Please log out and sign in again.", waits: true},
		"no credits left":         {said: "Your workspace is out of credits. Add credits to continue.", waits: true},
		"a 401":                   {said: "unexpected status 401 Unauthorized: the token is expired, url: https://chatgpt.example/x", waits: true},
		"a 401 after retries":     {said: "exceeded retry limit, last status: 401 Unauthorized", waits: true},
		"nobody signed in":        {stderr: "Error: Not logged in. Run `codex login` or set CODEX_API_KEY.\n", waits: true},
		"a proxy's sign-in":       {said: "authentication with the proxy failed"},
		"a tool asking to log in": {said: "the registry asks you to log in first"},
		"a 401 quoted later":      {said: "stream disconnected: a tool reported 401 Unauthorized"},
	} {
		t.Run(name, func(t *testing.T) {
			ev := codexEvents{failed: tc.said}
			why, waits, _ := codexBroke(ev, errors.New("exit status 1"), tc.stderr, "reviewer", nil)
			if (waits != "") != tc.waits || why == "" {
				t.Fatalf("waits %q, why %q", waits, why)
			}
		})
	}
}

// The time codex names for an allowance is read in the zone codex is started
// in, whatever zone abcd's own clock is in: a time alone is today's there, a
// dated one carries its date, and none is none.
func TestTheResetTimeCodexNamesIsRead(t *testing.T) {
	now := time.Date(2030, time.March, 4, 9, 0, 0, 0, time.UTC)
	// Later the same UTC day, on a clock nine hours east, where the next day
	// has begun: today is still codex's day.
	east := now.Add(11 * time.Hour).In(time.FixedZone("east", 9*60*60))
	for name, tc := range map[string]struct {
		said string
		now  time.Time
		want time.Time
	}{
		"today": {"You've hit your usage limit. Try again at 3:05 PM.", now, time.Date(2030, time.March, 4, 15, 5, 0, 0, time.UTC)},
		"dated": {"Upgrade, or try again at Jan 2nd, 2031 11:59 AM.", now, time.Date(2031, time.January, 2, 11, 59, 0, 0, time.UTC)},
		"none":  {"You've hit your usage limit. Try again later.", now, time.Time{}},
		"another zone, dated": {"Try again at Jan 2nd, 2031 11:59 AM.", east,
			time.Date(2031, time.January, 2, 11, 59, 0, 0, time.UTC)},
		"another zone, today": {"Try again at 11:05 PM.", east, time.Date(2030, time.March, 4, 23, 5, 0, 0, time.UTC)},
	} {
		t.Run(name, func(t *testing.T) {
			if got := codexResetsAt(tc.said, tc.now); !got.Equal(tc.want) {
				t.Fatalf("read %v, want %v", got, tc.want)
			}
		})
	}
}
