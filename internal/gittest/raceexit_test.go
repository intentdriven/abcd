package gittest

import (
	"os"
	"testing"
)

func TestNoExitSleepAddsToTheCallersGORACE(t *testing.T) {
	for _, c := range []struct{ was, want string }{
		{"", "atexit_sleep_ms=0"},
		{"halt_on_error=1 log_path=/x", "halt_on_error=1 log_path=/x atexit_sleep_ms=0"},
	} {
		t.Setenv("GORACE", c.was)
		NoExitSleep()
		if got := os.Getenv("GORACE"); got != c.want {
			t.Errorf("GORACE %q became %q, want %q", c.was, got, c.want)
		}
	}
}
