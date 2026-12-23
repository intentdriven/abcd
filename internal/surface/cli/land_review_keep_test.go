package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A return already written is never overwritten: a second review of the same
// head lands beside it, and the first stays as it was.
func TestLandReviewNeverOverwritesAnEarlierReturn(t *testing.T) {
	dir, _ := landWorld(t)
	head := headOf(t, dir)
	answer := shipAnswer("FIX FIRST", head)
	f := newReviewFake(t, func() string { return answer })
	reviewHome(t, f, false)
	paths := map[string]string{}
	for i := 0; i < 2; i++ {
		code, stdout, stderr := reserveRun(t, dir, "land", "review", "work-gemini", "--json")
		if code != 0 {
			t.Fatalf("run %d: exit %d, stderr %q", i, code, stderr)
		}
		var got struct{ Path string }
		if err := json.Unmarshal([]byte(stdout), &got); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(got.Path)
		if err != nil {
			t.Fatal(err)
		}
		paths[got.Path] = string(data)
		answer = shipAnswer("SHIP", head)
	}
	if len(paths) != 2 {
		t.Fatalf("the second return overwrote the first: %v", paths)
	}
	for p, text := range paths {
		if strings.Contains(text, "**SHIP**") && strings.Contains(p, "return-work-gemini-"+head[:12]+".md") && !strings.HasSuffix(p, head[:12]+".md") {
			t.Fatalf("odd path %s", p)
		}
		if strings.HasSuffix(p, "return-work-gemini-"+head[:12]+".md") && !strings.Contains(text, "**FIX FIRST**") {
			t.Fatalf("the first return was replaced: %s", text)
		}
	}
	// An --out that already exists is refused before any call.
	out := filepath.Join(t.TempDir(), "mine.md")
	if err := os.WriteFile(out, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	calls := f.calls.Load()
	if code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini", "--out", out); code != 2 || !strings.Contains(stderr, "already exists") || f.calls.Load() != calls {
		t.Fatalf("--out over a file: exit %d, stderr %q, calls %d -> %d", code, stderr, calls, f.calls.Load())
	}
}
