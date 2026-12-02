package gitleaks

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
)

// stalledRunner is a gitleaks run that does not finish until its context
// ends, and then fails with the context's error, as exec.CommandContext's
// killed process does.
type stalledRunner struct{ sawStop bool }

func (r *stalledRunner) Run(ctx context.Context, _, _ string) ([]byte, error) {
	select {
	case <-ctx.Done():
		r.sawStop = true
		return nil, ctx.Err()
	case <-time.After(10 * time.Second):
		return []byte("[]"), nil
	}
}

// TestAugmenterScanContextStopsTheRun: the augmenter can be told to stop, so
// the scanner's run context reaches the gitleaks process. A run stopped that
// way returns nothing and is kept for Available, as any failed run is.
func TestAugmenterScanContextStopsTheRun(t *testing.T) {
	repo := t.TempDir()
	writeConfig(t, repo, `{"schema_version":1,"enabled":true}`)
	r := &stalledRunner{}
	a := &Adapter{LookPath: foundLookPath(t), Runner: r}
	aug, ok := a.AugmenterFor(repo).(scanner.ContextAugmenter)
	if !ok {
		t.Fatal("the gitleaks augmenter cannot be told to stop")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	if got := aug.ScanContext(ctx, "text", "doc.md"); got != nil {
		t.Fatalf("a stopped run returned findings: %v", got)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Fatalf("ScanContext took %s; its context ended after 100ms", took)
	}
	if !r.sawStop {
		t.Error("the run was not handed the context")
	}
	if err := aug.Available(); err == nil {
		t.Error("a stopped run left the augmenter available")
	}
}

// TestExecRunnerStartsNothingOnceItsContextHasEnded: a run whose context has
// already ended returns the context's error before it makes its scratch
// directory or writes the text anywhere, so nothing it would have made is
// left for the process's exit to strand.
func TestExecRunnerStartsNothingOnceItsContextHasEnded(t *testing.T) {
	bin := writeStub(t, `exit 0`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for name, tmp := range map[string]string{
		"a temp directory there":    t.TempDir(),
		"no temp directory to make": filepath.Join(t.TempDir(), "absent"),
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("TMPDIR", tmp)
			_, err := execRunner{}.Run(ctx, bin, "a command to scan")
			if !errors.Is(err, context.Canceled) {
				t.Errorf("err = %v, want the context's error", err)
			}
			entries, _ := os.ReadDir(tmp)
			for _, e := range entries {
				if strings.HasPrefix(e.Name(), "abcd-gitleaks-") {
					t.Errorf("the run left %s in TMPDIR", e.Name())
				}
			}
		})
	}
}
