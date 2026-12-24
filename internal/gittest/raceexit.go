package gittest

import (
	"os"
	"strings"
)

// NoExitSleep: a race build sleeps 1s at each clean exit, so the fakes a test binary starts from itself are
// told not to. This process has read GORACE and keeps its sleep; call it after testshard starts its shards.
func NoExitSleep() {
	_ = os.Setenv("GORACE", strings.TrimSpace(os.Getenv("GORACE")+" atexit_sleep_ms=0"))
}
