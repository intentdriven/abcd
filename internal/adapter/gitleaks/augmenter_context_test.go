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
	"github.com/intentdriven/abcd/internal/testtiming"
)

// stalledRunner is a gitleaks run that does not finish until its context
// ends, or for stalledFor, and then fails with the context's error, as
// exec.CommandContext's killed process does. It closes started on entry, so a
// test can end the context once the run has begun rather than on a timer a
// slow runner can spend before the run starts, as the scanner's own test of
// its run context once did (9a5bfd431, iss-2612022218392055).
type stalledRunner struct {
	sawStop bool
	started chan struct{}
}

// stalledFor is how long a stalled run lasts if its context never ends.
const stalledFor = time.Minute

func (r *stalledRunner) Run(ctx context.Context, _, _ string) ([]byte, error) {
	close(r.started)
	select {
	case <-ctx.Done():
		r.sawStop = true
		return nil, ctx.Err()
	case <-time.After(stalledFor):
		return []byte("[]"), nil
	}
}

// TestAugmenterScanContextStopsTheRun: the augmenter can be told to stop, so
// the scanner's run context reaches the gitleaks process. A run stopped that
// way returns nothing and is kept for Available, as any failed run is.
func TestAugmenterScanContextStopsTheRun(t *testing.T) {
	repo := t.TempDir()
	writeConfig(t, repo, `{"schema_version":1,"enabled":true}`)
	r := &stalledRunner{started: make(chan struct{})}
	a := &Adapter{LookPath: foundLookPath(t), Runner: r}
	aug, ok := a.AugmenterFor(repo).(scanner.ContextAugmenter)
	if !ok {
		t.Fatal("the gitleaks augmenter cannot be told to stop")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		<-r.started
		cancel()
	}()
	start := time.Now()
	if got := aug.ScanContext(ctx, "text", "doc.md"); got != nil {
		t.Fatalf("a stopped run returned findings: %v", got)
	}
	if err := testtiming.CutShort.Check("ScanContext, its context ended as the run started,", time.Since(start), stalledFor); err != nil {
		t.Fatal(err)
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
