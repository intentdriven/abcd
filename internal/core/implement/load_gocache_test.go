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

// stubGo puts a go on PATH that counts its calls and runs script, a shell
// script that sees the count as $n; it returns the count so far.
func stubGo(t *testing.T, script string) func() int {
	t.Helper()
	bin := t.TempDir()
	asked := filepath.Join(t.TempDir(), "asked")
	body := "#!/bin/sh\necho x >>'" + asked + "'\nn=$(/usr/bin/wc -l <'" + asked + "' | /usr/bin/tr -d ' ')\n" + script + "\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	return func() int {
		raw, err := os.ReadFile(asked)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(string(raw), "x")
	}
}

// TestAGoCacheQuestionGoDidNotAnswerIsAskedAgain: the guess a waiter makes
// where go did not answer is not kept as go's answer, or the disk floor and a
// trim would be judged on the wrong folder for the whole wait.
func TestAGoCacheQuestionGoDidNotAnswerIsAskedAgain(t *testing.T) {
	guess, cache := t.TempDir(), t.TempDir()
	t.Setenv("GOCACHE", guess)
	count := stubGo(t, "[ \"$n\" = 1 ] && exit 1\necho '"+cache+"'")
	if got := goCacheDir(); got != guess {
		t.Fatalf("goCacheDir() with go failing = %q, want the guess %q", got, guess)
	}
	if got := goCacheDir(); got != cache {
		t.Errorf("goCacheDir() once go answers = %q, want its answer %q", got, cache)
	}
	goCacheDir()
	if n := count(); n != 2 {
		t.Errorf("go was asked %d times, want the failed question and one more", n)
	}
}

// TestAnAnswerOfNoGoCacheIsKeptToo: go saying the cache is off, or naming a
// folder that is not there yet, is an answer, so go is not asked again; the
// folder counts once it is there.
func TestAnAnswerOfNoGoCacheIsKeptToo(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "cache")
	for name, c := range map[string]struct {
		answer string
		later  string
	}{
		"off":           {answer: "off"},
		"not there yet": {answer: missing, later: missing},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("GOCACHE", "")
			count := stubGo(t, "echo '"+c.answer+"'")
			for range 3 {
				if got := goCacheDir(); got != "" {
					t.Fatalf("goCacheDir() = %q, want none", got)
				}
			}
			if c.later != "" {
				if err := os.Mkdir(c.later, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if got := goCacheDir(); got != c.later {
				t.Errorf("goCacheDir() = %q, want %q", got, c.later)
			}
			if n := count(); n != 1 {
				t.Errorf("go was asked %d times, want once", n)
			}
		})
	}
}
