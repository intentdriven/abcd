//go:build fence

package srt_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/fence/srt"
)

const helperEnv = "ABCD_FENCE_HELPER"

// checked is what the check that decided on the lane found.
var checked fence.Evidence

// TestMain runs the lane where the fence passes its own check, and says why
// where it does not. ABCD_FENCE_REQUIRE makes that a failure, for the machine
// whose job is to run the lane. Either way it names the runtime it met.
func TestMain(m *testing.M) {
	if os.Getenv(helperEnv) != "" {
		helper(os.Args[1:])
		os.Exit(0)
	}
	why := notHere()
	if line := srt.RuntimeLineForTest(checked); line != "" {
		fmt.Println(line)
	}
	if why == "" {
		os.Exit(m.Run())
	}
	fmt.Println("fence: SKIPPED, the fenced lane did not run in this step: " + why)
	fmt.Println("fence: `make fence` runs it outside any fence or write protection, as a whole preflight does before its protection goes up")
	if os.Getenv("ABCD_FENCE_REQUIRE") != "" {
		os.Exit(1)
	}
	os.Exit(0)
}
