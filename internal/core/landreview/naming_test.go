package landreview

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"
)

// namedOften is a checkout with a private names list, and a material holding
// the listed name on every twentieth of its lines, times over.
func namedOften(t *testing.T, times int) (root, material string) {
	t.Helper()
	root = t.TempDir()
	gitAt(t, root, "init", "-q")
	privateNames(t, root)
	t.Setenv("HOME", t.TempDir())
	return root, strings.Repeat(strings.Repeat("filler\n", 19)+"for zorbelfex\n", times)
}

// Naming the matches reads the material once, not once for each match.
func TestNamingManyMatchesReadsTheMaterialOnce(t *testing.T) {
	root, material := namedOften(t, 2000)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	err := withheld(context.Background(), root, "tok0123456789abcdef", []judged{{text: material}}, nil, true)
	runtime.ReadMemStats(&after)
	var r *Refusal
	if !errors.As(err, &r) || !r.Home || !strings.Contains(r.Msg, "line 20 of the material") || !strings.Contains(r.Msg, "1990 more") {
		t.Fatalf("err = %v", err)
	}
	if spent := after.TotalAlloc - before.TotalAlloc; spent > 200<<20 {
		t.Fatalf("naming the matches allocated %d MB", spent>>20)
	}
}

// Naming ends when the run is stopped, and the matches still keep the change
// at home.
func TestNamingTheMatchesEndsWhenTheRunIsStopped(t *testing.T) {
	root, material := namedOften(t, 30)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := withheld(ctx, root, "tok0123456789abcdef", []judged{{text: material}}, nil, true)
	var r *Refusal
	if !errors.As(err, &r) || !r.Home || !strings.Contains(r.Msg, "not all named") || strings.Contains(r.Msg, "20 more") {
		t.Fatalf("err = %v", err)
	}
}
