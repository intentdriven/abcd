package runner

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/fence"
)

// TestALaunchWhoseMarkCouldNotBeWrittenSaysSo: the script ends such a launch at
// once, and the failure says that it ended for that reason.
func TestALaunchWhoseMarkCouldNotBeWrittenSaysSo(t *testing.T) {
	fencedHere(t)
	f := newFake(t, "ok", Claude)
	req, _ := workRequest(t, f, "implementer")
	stand := &standFence{down: true, as: []string{"/bin/sh", "-c",
		`echo "abcd fence: the fence's mark could not be written, so the launch was ended: no space left" >&2; exit 1`}}
	cfg := fencedOwn(t).WithFence(stand, fence.Evidence{Version: "test"})
	_, err := newHarness(t, cfg, true).d.Dispatch(context.Background(), req)
	var fl *Failure
	if !errors.As(err, &fl) || fl.Reason != ReasonFenced {
		t.Fatalf("want the launch refused for the fence, got %v", err)
	}
	if !strings.Contains(fl.Detail, "could not write the mark") || strings.Contains(fl.Detail, "nothing was started") {
		t.Errorf("it says %q", fl.Detail)
	}
}
