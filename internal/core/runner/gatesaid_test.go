package runner

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// A removal that needs more listings or more time than one is given leaves the
// directory, marked as left, and every sweep after it names the directory.
func TestARemovalEndsAtItsBudgetAndIsNamed(t *testing.T) {
	for name, spend := range map[string]func(){
		"listings": func() { gateRemovePasses = 1 },
		"time":     func() { gateRemoveFor = -time.Second },
	} {
		t.Run(name, func(t *testing.T) {
			passes, long := gateRemovePasses, gateRemoveFor
			t.Cleanup(func() { gateRemovePasses, gateRemoveFor = passes, long })
			spend()
			tmp := t.TempDir()
			dir := gateLeft(t, tmp, "much")
			if err := os.WriteFile(filepath.Join(dir, gateAskDir, "f"), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			for _, sweep := range []string{"the sweep that left it", "a later sweep"} {
				stay := sweepGateDirs(tmp)
				if len(stay) != 1 || !strings.Contains(stay[0], filepath.Base(dir)) {
					t.Errorf("%s says %q", sweep, stay)
				}
				if _, err := os.Lstat(filepath.Join(dir, gateLeftLock)); err != nil {
					t.Fatalf("%s: not marked as left: %v", sweep, err)
				}
				gateRemovePasses, gateRemoveFor = passes, long
			}
		})
	}
}

// A served full run abcd cannot hold for a release is said once, and so is
// what a waiter outside could not do, after the harness's own error text.
func TestWhatAServedRunGoesWithoutIsSaidOnce(t *testing.T) {
	bin, _ := standInGate(t)
	t.Setenv("GATE_SAY", "abcd implement load: could not mark this waiter as release v1.0.0's run")
	t.Chdir(t.TempDir())
	args := map[int][]string{
		7001: {"implement", "load", "--asking=wait"},
		7002: {"implement", "load", "--asking=race"},
	}
	gateTable(t, func() []machineload.Proc {
		return []machineload.Proc{gateProc(gateRoot, 1, time.Hour), gateProc(7001, gateRoot, time.Minute),
			gateProc(7002, gateRoot, time.Minute)}
	}, args)
	s := served(t, bin)
	for asker, body := range map[int]string{7001: waitRequest, 7002: raceRequest} {
		id := askAs(t, s, args, asker, body)
		if a := look(t, s, id); a.Refused != "" {
			t.Fatalf("refused: %s", a.Refused)
		}
		s.end(id, "the test ended")
	}
	out := bytes.NewBufferString("the harness's own")
	s.appendSaid(out, errors.New("the gate directory stayed"))
	got := out.String()
	if !strings.HasPrefix(got, "the harness's own\nabcd: the gate directory stayed\n") {
		t.Errorf("appended as %q", got)
	}
	for _, line := range []string{"not held for a release being cut, and carries no mark: abcd runs in no checkout",
		"could not mark this waiter as release v1.0.0's run"} {
		if n := strings.Count(got, line); n != 1 {
			t.Errorf("%q said %d times in %q", line, n, got)
		}
	}
}
