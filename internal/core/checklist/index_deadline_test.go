package checklist_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// index_deadline_test.go — how long matching a large git index may hold its caller
// (iss-2612241040232726).

// indexEntries is the entries of the large index, and entryAsk how long the
// slow volume takes over each.
const (
	indexEntries = 500
	entryAsk     = 20 * time.Millisecond
)

// manySpellings stands in an index of n entries, each of which the volume has to
// be asked about, and a volume slow to answer.
func manySpellings(t *testing.T, n int) {
	t.Helper()
	entries := make([]string, n)
	for i := range entries {
		entries[i] = fmt.Sprintf("é%d/file", i)
	}
	t.Cleanup(checklist.SwapGitForTest(func(_ string, args ...string) (string, error) {
		if len(args) > 0 && args[0] == "ls-files" {
			return strings.Join(entries, "\x00"), nil
		}
		return "", nil
	}))
	t.Cleanup(checklist.SwapSameNameForTest(func(string, string) bool {
		time.Sleep(entryAsk)
		return false
	}))
}

func TestTheIndexComparisonEndsWithinTheDeadline(t *testing.T) {
	for name, run := range map[string]func(ctx context.Context, t *testing.T, root string){
		"a read": func(ctx context.Context, t *testing.T, root string) {
			res := checklist.ReadContext(ctx, root)
			if res.Source != checklist.FromNothing {
				t.Errorf("an unfinished answer was taken for untracked: read from %q (%s)", res.Source, res.Reason)
			}
			if !strings.Contains(res.Reason, "time given ran out") {
				t.Errorf("the reason is %q", res.Reason)
			}
		},
		"a move": func(ctx context.Context, t *testing.T, root string) {
			before := tierFiles(t, root)
			if _, err := checklist.Protect(ctx, root); !errors.Is(err, checklist.ErrLate) {
				t.Errorf("Protect = %v, want ErrLate", err)
			}
			if after := tierFiles(t, root); !maps.Equal(before, after) {
				t.Errorf("files changed: %q", after)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := unmoved(t, sample())
			manySpellings(t, indexEntries)
			ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
			defer cancel()
			started := time.Now()
			run(ctx, t, root)
			// Against asking about every entry, which the deadline cuts short.
			if err := testtiming.CutShort.Check("the answer", time.Since(started), indexEntries*entryAsk); err != nil {
				t.Error(err)
			}
		})
	}
}
