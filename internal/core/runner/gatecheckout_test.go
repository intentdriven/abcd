package runner

// gatecheckout_test.go holds the check on the checkout abcd runs in, for a
// launch served the load gate (spc-2610161751056096, step 10).

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// gitLater finds git while PATH still names it, and puts it back after newFake,
// which leaves PATH the fakes alone: abcd asks git which checkout it runs in.
func gitLater(t *testing.T) func() {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	return func() {
		t.Setenv("PATH", os.Getenv("PATH")+string(os.PathListSeparator)+filepath.Dir(git))
	}
}

// A launch served a gate is refused where abcd cannot tell which checkout it
// runs in.
func TestALaunchServedAGateIsRefusedWhereAbcdsCheckoutCannotBeTold(t *testing.T) {
	fencedHere(t)
	f := newFake(t, "ok", Claude) // PATH names the fakes alone: abcd finds no git
	req, _ := workRequest(t, f, "implementer")
	stand := &standFence{}
	_, err := fencedDispatch(t, stand, shelled(req))
	wantFenced(t, err, "a checkout abcd cannot tell")
	if stand.asked != 0 || f.launched(Claude) {
		t.Errorf("%d wraps were asked for", stand.asked)
	}
}
