//go:build unix

package implement

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestTheGoCachesPathIsAskedForOnce: a waiter reads the Go build cache's path
// with `go env` before it queues and keeps the answer, so it starts no go of
// its own at later looks, which every other gate would see beneath it
// (iss-2612042056121798). Another environment is asked again.
func TestTheGoCachesPathIsAskedForOnce(t *testing.T) {
	cache, bin := t.TempDir(), t.TempDir()
	asked := filepath.Join(t.TempDir(), "asked")
	stub := "#!/bin/sh\necho x >>'" + asked + "'\necho '" + cache + "'\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	count := func() int {
		raw, err := os.ReadFile(asked)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(string(raw), "x")
	}
	for range 3 {
		if got := goCacheDir(); got != cache {
			t.Fatalf("goCacheDir() = %q, want %q", got, cache)
		}
	}
	if n := count(); n != 1 {
		t.Errorf("go was asked %d times for one environment, want once", n)
	}
	t.Setenv("GOCACHE", t.TempDir())
	goCacheDir()
	if n := count(); n != 2 {
		t.Errorf("go was asked %d times after GOCACHE changed, want twice", n)
	}
}
