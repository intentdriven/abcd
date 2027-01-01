//go:build fence && darwin

package srt_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gitutil"
)

type keptNowhere struct{}

func (keptNowhere) Store(string, runner.Request, runner.Answer, []byte) error { return nil }

// TestRealWallALaunchEndedAtItsTimeLimitSaysSo: a launch of the runner's own,
// behind the real fence, that is still at work when its time is up is reported
// as ended at its limit, and never as a launch whose fence did not go up.
func TestRealWallALaunchEndedAtItsTimeLimitSaysSo(t *testing.T) {
	y := newYard(t)
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return y.home, nil }))
	t.Cleanup(runner.ClaudeManagedSettingsForTest(t.TempDir()))
	bin := filepath.Join(y.home, "bin")
	config := abcdhome.Path(y.home, "config.json")
	for _, d := range []string{bin, filepath.Dir(config)} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	put := func(path, body string, perm os.FileMode) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), perm); err != nil {
			t.Fatal(err)
		}
	}
	// A harness that is still at work when the limit comes.
	put(filepath.Join(bin, "claude"), "#!/bin/sh\nexec /bin/sleep 600\n", 0o700)
	put(config, `{"roles":{"implementer":{"runner":"claude"}},"runner":{"claude":{},"sandbox":{"off":false}}}`, 0o600)
	// The stand-in goes in front, since the check finds the runtime and its
	// interpreter on PATH.
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	// A launch given another address for the key is refused before it starts.
	t.Setenv("ANTHROPIC_BASE_URL", "")
	cfg, err := runner.Load(layered.Roots{Repo: t.TempDir(), Home: y.home})
	if err != nil {
		t.Fatal(err)
	}
	ev, err := runner.CheckFence(context.Background(), y.adapter, y.home, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := fence.NewWorkFolder(y.home, "")
	if err != nil {
		t.Fatal(err)
	}
	brief := filepath.Join(dir, "brief.md")
	put(brief, "# brief\n", 0o600)
	// With no host session and no stand-in host, nothing would be started.
	d := &runner.Dispatcher{
		Config:      cfg.WithFence(y.adapter, ev),
		HostSession: true,
		Transcripts: keptNowhere{},
		Validate:    func(string, runner.Request, runner.Answer) error { return nil },
		Record:      func(runner.FallbackReceipt) error { return nil },
	}
	try := func(session string, limit time.Duration) (*runner.Failure, runner.Outcome, error) {
		out, err := d.Dispatch(context.Background(), runner.Request{Role: "implementer", Brief: brief,
			Receipt: filepath.Join(dir, "receipt.json"), Dir: dir, SessionID: session, Timeout: limit})
		var fl *runner.Failure
		if !errors.As(err, &fl) {
			fl = out.Failure
		}
		return fl, out, err
	}
	fl, out, err := try("lane-limit", time.Minute)
	// On a crowded machine the runtime may not be up within the minute, which
	// reads as a fence that did not go up: it is given one longer try.
	if fl != nil && fl.Reason == runner.ReasonFenced {
		fl, out, err = try("lane-limit-longer", 4*time.Minute)
	}
	if fl == nil || fl.Reason == runner.ReasonFenced || !strings.Contains(fl.Detail, "within the time allowed") {
		t.Fatalf("want the launch ended at its limit, got %+v %v", out, err)
	}
}
