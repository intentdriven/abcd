package implement

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// A served wait reads the releases being cut in the checkout abcd runs in,
// never in the launch's, and the asking side is told of them. With no checkout
// of abcd's own it reads none.
func TestAServedWaitReadsReleasesWhereAbcdRuns(t *testing.T) {
	for own, want := range map[string]int{"/own": 1, "": 0} {
		var read []string
		outer := waitReq(t.TempDir(), 90, &fakeClock{now: waitT0}, poll{load: 1})
		outer.ReadReleases = func(dir string, _ time.Time) ([]ReleaseCut, error) {
			read = append(read, dir)
			return []ReleaseCut{{Release: "v0.16.0", Holder: "pat", Until: waitT0.Add(time.Hour)}}, nil
		}
		o := order(GateTests)
		o.Own = own
		res, _ := serveOnce(t, o, outer)
		if slices.ContainsFunc(read, func(d string) bool { return d != own }) || (want > 0) != (len(read) > 0) {
			t.Errorf("own %q: releases read in %q", own, read)
		}
		if len(res.ReleaseCuts) != want {
			t.Errorf("own %q: the answer names %+v", own, res.ReleaseCuts)
		}
	}
}

// An asking waiter whose own limit passes says a waiter outside was still at
// its gate where abcd started one, and that nothing answered where none did.
func TestAnUnansweredAskSaysWhetherAWaiterWasStarted(t *testing.T) {
	for want, started := range map[string]bool{"had not opened its gate": true, "did not answer": false} {
		dir := t.TempDir()
		for _, d := range []string{"ask", filepath.Join("answer", "00112233aabbccdd")} {
			if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		if started {
			raw, err := json.Marshal(order(GateTests))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "answer", "00112233aabbccdd", "order.json"), raw, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		clock := &fakeClock{now: waitT0}
		req := waitReq(t.TempDir(), 90, clock, poll{load: 1})
		req.AskID, req.Timeout = "00112233aabbccdd", time.Minute
		res, err := askGate(req, dir, WaitResult{Gate: GateTests}, clock.Now, clock.Sleep)
		if err != nil || res.Status != WaitTimedOut || !strings.Contains(res.Reason, want) {
			t.Errorf("a waiter started %v: status %q, reason %q, %v; want %q", started, res.Status, res.Reason, err, want)
		}
	}
}
