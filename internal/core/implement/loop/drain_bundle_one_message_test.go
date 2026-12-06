package loop

import (
	"strings"
	"testing"
)

// TestABundleOfOneMismatchNamesTheFileAndTheSwitch: a golden that differs
// names its file and the one command that regenerates it, so a deliberate
// change of rendered text is a three-second fix (iss-2612052312590004).
func TestABundleOfOneMismatchNamesTheFileAndTheSwitch(t *testing.T) {
	msg := bundleOneMismatch("a cap of one", "testdata/drain_bundle_one/cap-one.golden", "new\n", "old\n")
	for _, want := range []string{
		"testdata/drain_bundle_one/cap-one.golden",
		"ABCD_UPDATE_BUNDLE_ONE=1 go test -run TestABundleOfOneIsTodaysDrain ./internal/core/implement/loop",
		"--- got\nnew\n", "--- want\nold\n",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("the failure does not say %q:\n%s", want, msg)
		}
	}
}
