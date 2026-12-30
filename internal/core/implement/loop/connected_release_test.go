package loop

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// A sum marked as released that cannot be given back is charged whole once the
// process is gone: the place is held as any charged try is, the place and the
// record say so, and no ordinary step tries again.
func TestASumThatCannotBeGivenBackIsSaidToBeCharged(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	res, err := advance(c.repo.Root(), c.id, DefaultStages(), c.o)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	spend := filepath.Join(abcdhome.Path(c.home), "spend")
	old := connectedAfterLeaving
	t.Cleanup(func() {
		connectedAfterLeaving = old
		_ = os.Chmod(spend, 0o700)
	})
	connectedAfterLeaving = func() {
		// The ledger can no longer be written, and the step is stopped before
		// its request.
		if err := os.Chmod(spend, 0o500); err != nil {
			t.Error(err)
		}
		cancel()
	}
	res, err = connectedPass(ctx, c.repo.Root(), c.id, res, DefaultStages(), c.o, c.route)
	if err != nil {
		t.Fatal(err)
	}
	p := c.place(RoleRuthless, 0).Connected
	if p == nil || p.Status != ConnectedHeld || p.SentAt == nil {
		t.Fatalf("connected = %+v (%s)", p, res.Next)
	}
	if !strings.Contains(res.Next, "--ask-again") {
		t.Errorf("the step does not say what moves it: %s", res.Next)
	}
	for where, text := range map[string]string{"the place": p.Why, "the step": res.Next, "the record": c.record()} {
		if !strings.Contains(text, "the whole $") ||
			!strings.Contains(text, "set aside is charged once this step has ended, since it could not be given back") {
			t.Errorf("%s does not say the sum is charged: %s", where, text)
		}
	}
	if err := os.Chmod(spend, 0o700); err != nil {
		t.Fatal(err)
	}
	connectedAfterLeaving = old
	c.step()
	if n := len(c.in.requests()); n != 0 {
		t.Fatalf("requests = %d", n)
	}
}

// What a waiting place's reason quotes, a file's name among it, does not decide
// the advice given with the wait.
func TestTheAdviceOnAWaitDoesNotTurnOnWhatItsReasonQuotes(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	connectedMoneyConfig(t, `["top"]`, c.in.srv.URL, "", "")
	c.step()
	if p := c.place(RoleRuthless, 0).Connected; p == nil || p.Status != ConnectedWaiting {
		t.Fatalf("connected = %+v", p)
	}
	if err := saveRun(c.repo.Root(), c.id, c.o, func(_ *os.Root, st *State) (bool, error) {
		for li := range st.Lanes {
			for ri := range st.Lanes[li].Validation {
				for _, v := range st.Lanes[li].Validation[ri].Validators {
					if v.Connected != nil {
						v.Connected.Why = "the file `notes on a sum set aside is charged.md` cannot be read"
					}
				}
			}
		}
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	// A pass that may not send says the kept reason.
	resting := time.Now().Add(time.Hour)
	res, err := connectedPass(context.Background(), c.repo.Root(), c.id, StepResult{NextEligibleAt: &resting}, DefaultStages(), c.o, c.route)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Next, "sends it once that is gone") || strings.Contains(res.Next, "charged again") {
		t.Errorf("the advice read the reason: %s", res.Next)
	}
}
