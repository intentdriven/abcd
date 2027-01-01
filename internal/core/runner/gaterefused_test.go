package runner

// gaterefused_test.go holds a fenced launch served the load gate to the reason
// it is refused for (spc-2610161751056096, steps 10 and 16).

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// A fenced launch whose gate folder cannot be made is fenced, as every other
// failure to set the fence up is: nothing starts, the cause is said and no
// other route is taken.
func TestAFencedLaunchWhoseGateFolderCannotBeMadeIsRefusedAsFenced(t *testing.T) {
	fencedHere(t)
	f := newFake(t, "ok", Claude)
	req, _ := workRequest(t, f, "implementer")
	stand := &standFence{}
	cfg := fencedOwn(t).WithFence(stand, fence.Evidence{})
	home, err := gitutil.AccountHome()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(abcdhome.Path(home, "fence"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abcdhome.Path(home, "fence", "gate"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, cfg, true)
	out, err := h.d.Dispatch(context.Background(), shelled(req))
	wantFenced(t, err, "a gate folder that cannot be made")
	if _, cause := fence.NewGateParent(home); cause == nil || err == nil || !strings.Contains(err.Error(), termsafeError(cause)) {
		t.Errorf("the refusal does not say why: %v", err)
	}
	if f.launched(Claude) || stand.asked != 0 || out.Handoff || out.Fallback != nil || len(h.receipts) != 0 {
		t.Errorf("an agent was started or the role was handed on: %+v %v", out, h.receipts)
	}
}
