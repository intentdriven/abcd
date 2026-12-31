package loop

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/oracle"
)

// A sum a step could not give back (spc-2612281014127771 steps 4 and 5).

// closeLedger makes the spending ledger's directory unwritable until the test
// ends.
func (c *connectedRun) closeLedger() {
	c.t.Helper()
	spend := filepath.Join(abcdhome.Path(c.home), "spend")
	c.t.Cleanup(func() { _ = os.Chmod(spend, 0o700) })
	if err := os.Chmod(spend, 0o500); err != nil {
		c.t.Error(err)
	}
}

// discardLane takes lane out of the run's validate stage, as another process's
// discard does, so no connected place of it is found.
func (c *connectedRun) discardLane(lane string) {
	c.t.Helper()
	if err := saveRun(c.repo.Root(), c.id, c.o, func(_ *os.Root, st *State) (bool, error) {
		for i := range st.Lanes {
			if st.Lanes[i].ID == lane {
				st.Lanes[i].Stage = StageDiscarded
			}
		}
		return true, nil
	}); err != nil {
		c.t.Error(err)
	}
}

// TestASumThatStaysBookedIsSaidWhenThePlaceIsGone: a step that could not write
// its sum back says so though its place went meanwhile and it ends with no
// result for it.
func TestASumThatStaysBookedIsSaidWhenThePlaceIsGone(t *testing.T) {
	for name, tc := range map[string]struct {
		at      *func()
		stopped bool
		says    string
	}{
		"stopped before the request left": {&connectedAfterLeaving, true, "since it could not be given back"},
		"after the call":                  {&connectedAfterCall, false, "since it could not be settled"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, `["top"]`, "code", "")
			res, err := advance(c.repo.Root(), c.id, DefaultStages(), c.o)
			if err != nil {
				t.Fatal(err)
			}
			lane := currentLane(t, c.repo, c.id).ID
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			old := *tc.at
			t.Cleanup(func() { *tc.at = old })
			*tc.at = func() {
				c.closeLedger()
				c.discardLane(lane)
				if tc.stopped {
					cancel()
				}
			}
			out, err := connectedPass(ctx, c.repo.Root(), c.id, res, DefaultStages(), c.o, c.route)
			if err != nil {
				t.Fatal(err)
			}
			wantSays(t, "next", out.Next, "set aside is charged once this step has ended", tc.says)
			if n := strings.Count(out.Next, "set aside is charged"); n != 1 {
				t.Errorf("the sum is said %d times: %s", n, out.Next)
			}
		})
	}
}

// TestACallWhosePlaceIsGoneIsNamedWithItsCost: another process discards the
// lane while the request is out. No result holds the request, so the step's
// answer names who was asked and what it cost.
func TestACallWhosePlaceIsGoneIsNamedWithItsCost(t *testing.T) {
	for name, tc := range map[string]struct {
		fail func(w http.ResponseWriter)
		cost string
	}{
		"answered": {nil, "cost $"},
		"failed": {func(w http.ResponseWriter) {
			if conn, _, err := w.(http.Hijacker).Hijack(); err == nil {
				conn.Close()
			}
		}, "set aside is charged"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, `["top"]`, "code", "")
			c.in.fail = tc.fail
			res, err := advance(c.repo.Root(), c.id, DefaultStages(), c.o)
			if err != nil {
				t.Fatal(err)
			}
			lane := currentLane(t, c.repo, c.id).ID
			old := connectedAfterCall
			t.Cleanup(func() { connectedAfterCall = old })
			connectedAfterCall = func() { c.discardLane(lane) }
			out, err := connectedPass(context.Background(), c.repo.Root(), c.id, res, DefaultStages(), c.o, c.route)
			if err != nil {
				t.Fatal(err)
			}
			if n := len(c.in.requests()); n != 1 {
				t.Fatalf("premise: requests = %d", n)
			}
			wantSays(t, "next", out.Next, lane+": this step asked "+c.o.Connected.Provider+" ("+c.o.Connected.Model+")",
				"filed no result of it", tc.cost)
		})
	}
}

// TestAChargedTryThatReachedNothingIsNotSaidToHaveAsked: a failed handshake is
// charged though nothing reached the model, and with the place gone meanwhile
// the step's answer does not say the model was asked.
func TestAChargedTryThatReachedNothingIsNotSaidToHaveAsked(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	srv := httptest.NewUnstartedServer(http.NotFoundHandler())
	srv.Config.ErrorLog = log.New(io.Discard, "", 0)
	srv.StartTLS()
	t.Cleanup(srv.Close)
	connectedMoneyConfig(t, `["top"]`, srv.URL, connectedKeyMember, connectedSpending)
	res, err := advance(c.repo.Root(), c.id, DefaultStages(), c.o)
	if err != nil {
		t.Fatal(err)
	}
	lane := currentLane(t, c.repo, c.id).ID
	old := connectedAfterCall
	t.Cleanup(func() { connectedAfterCall = old })
	connectedAfterCall = func() { c.discardLane(lane) }
	out, err := connectedPass(context.Background(), c.repo.Root(), c.id, res, DefaultStages(), c.o, c.route)
	if err != nil {
		t.Fatal(err)
	}
	wantSays(t, "next", out.Next, lane+": this step's call to "+c.o.Connected.Provider+" ("+c.o.Connected.Model+")",
		"reached no model and left no result", "set aside is charged")
	if strings.Contains(out.Next, "this step asked") {
		t.Errorf("a call that reached nothing is said to have asked: %s", out.Next)
	}
}

// TestASumThatStaysBookedIsSaidOnABusyLock: a step that ends on the busy run
// lock and could not give its sum back says that as well.
func TestASumThatStaysBookedIsSaidOnABusyLock(t *testing.T) {
	for name, tc := range map[string]struct {
		keyless bool
		// at is the hook the lock is taken and the ledger closed at.
		at *func()
	}{
		"as the place is marked, a block with no key": {true, &connectedAfterSetAside},
		"as a request that did not leave is put back": {false, &connectedAfterLeaving},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, `["top"]`, "code", "")
			if tc.keyless {
				t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindOpenAI))
				machineConfig(t, `{"review":{"reviewers":["top"]},"oracle":{"api":{"local":{"base_url":"`+c.in.srv.URL+
					`/v1","models":["gemini-2.5-flash"]}}},"spending":{"local":`+connectedSpending+`}}`)
				c.o.Connected.Provider = "local"
			}
			res, err := advance(c.repo.Root(), c.id, DefaultStages(), c.o)
			if err != nil {
				t.Fatal(err)
			}
			shortLockTimeout(t)
			lockPatience(t, 0)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			spend := filepath.Join(abcdhome.Path(c.home), "spend")
			release := func() {}
			old := *tc.at
			t.Cleanup(func() {
				*tc.at = old
				release()
				_ = os.Chmod(spend, 0o700)
			})
			*tc.at = func() {
				release = holdRunLock(t, c.repo.Root())
				if err := os.Chmod(spend, 0o500); err != nil {
					t.Error(err)
				}
				if !tc.keyless {
					cancel()
				}
			}
			_, err = connectedPass(ctx, c.repo.Root(), c.id, res, DefaultStages(), c.o, c.route)
			rf, ok := AsRefusal(err)
			if !ok || !rf.Contention {
				t.Fatalf("premise: the step ends on the busy lock: %v", err)
			}
			wantSays(t, "the refusal", rf.Wrote, "the whole $",
				"set aside is charged once this step has ended, since it could not be given back")
			if n := len(c.in.requests()); n != 0 {
				t.Fatalf("requests = %d", n)
			}
		})
	}
}
