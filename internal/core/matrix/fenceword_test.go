package matrix

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// TestARunHoldsToWhatItStartedWith: a launch holds to what the switch said when
// it began, whichever way the person changes it meanwhile, and asks again that
// a cell can run before it claims each copy, so a copy it then refuses still
// waits for its runner.
func TestARunHoldsToWhatItStartedWith(t *testing.T) {
	for name, tc := range map[string]struct {
		// start is the switch at the start, then what it is changed to and
		// moved a variable changed, while the first copy is being made.
		start, then, moved string
		// stand has the test answer for readiness: every matrix cell told to
		// fence is refused as not ready, so no launch can yet start fenced.
		stand bool
	}{
		"the fence asked for during the run":    {start: "true", then: "false"},
		"the fence given up during the run":     {start: "false", then: "true", stand: true},
		"what the cell runs on moved during it": {start: "true", moved: "XDG_CONFIG_HOME"},
	} {
		t.Run(name, func(t *testing.T) {
			r, m, rec, key, _ := refusalLab(t, "https://api.anthropic.com/v1", "")
			home := os.Getenv("HOME")
			t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil }))
			second := TrialKey{Task: key.Task, Cell: key.Cell, Repeat: 2}
			awaitRunner(t, r, home, m, rec, second, KindCode)
			machine := abcdhome.Path(home, "config.json")
			body, err := os.ReadFile(machine)
			if err != nil {
				t.Fatal(err)
			}
			switchTo := func(off string) {
				set := strings.Replace(string(body), `"claude":{}}`, `"claude":{},"sandbox":{"off":`+off+`}}`, 1)
				if set == string(body) {
					t.Errorf("no runner block to set the switch in: %s", body)
				}
				if err := os.WriteFile(machine, []byte(set), 0o600); err != nil {
					t.Error(err)
				}
			}
			switchTo(tc.start)

			f := &fakeCell{answer: madeReceipt, transcript: func(req runner.Request) string {
				if tc.then != "" {
					switchTo(tc.then)
				}
				if tc.moved != "" {
					t.Setenv(tc.moved, t.TempDir())
				}
				return "read " + req.Brief + "\n"
			}}
			l := &copyLauncher{repoRoot: r.Root(), home: home, labID: m.ID, server: personsServer(r.Root(), home),
				wait: noWait, now: func() time.Time { return time.Now().UTC() }}
			cells := l.personsRun(r.Root())
			_, err = l.launch(context.Background(), rec.RunID, nil, func(rec RunRecord, d Declaration) func(CellPin) (cellDispatch, error) {
				configure := cells(rec, d)
				if tc.stand {
					l.ready = func(_ context.Context, pin CellPin) error {
						_, err := configure(pin)
						return err
					}
				}
				return func(pin CellPin) (cellDispatch, error) {
					if _, err := configure(pin); err != nil {
						return nil, err
					}
					return f.dispatch, nil
				}
			})

			var fl *runner.Failure
			switch {
			case tc.moved != "" && (err == nil || !strings.Contains(err.Error(), tc.moved)):
				t.Fatalf("want the run stopped naming %s, got %v", tc.moved, err)
			case tc.then != "" && (!errors.As(err, &fl) || fl.Reason != runner.ReasonFenced):
				t.Fatalf("want the run stopped for the fence, got %v", err)
			}
			if len(f.reqs) != 1 {
				t.Fatalf("%d copies were dispatched, want the first alone", len(f.reqs))
			}
			states := map[HandOffState]TrialKey{}
			for _, k := range []TrialKey{key, second} {
				states[handOffNow(t, r, m, rec, k).State] = k
			}
			left, ok := states[HandOffAwaitingRunner]
			if !ok || len(states) != 2 {
				t.Fatalf("want one copy made and one still waiting for its runner: %v", states)
			}
			own := handoffDir(handoffStore(home, rec.RootSHA), rec.RunID, cloneAlias(t, home, m, rec, left))
			if _, err := os.Lstat(filepath.Join(own, launchClaimName)); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("the waiting copy was claimed: %v", err)
			}
		})
	}
}
