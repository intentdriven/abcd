package lint_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// stillCall is the check preflight-stages runs between its stages, stopping a
// run whose checkout changed since it began (iss-2612050806308979).
const stillCall = `@scripts/preflight-receipt.sh still "$$ABCD_PREFLIGHT_BEGAN"`

// TestPreflightGivesUpOnAChangedCheckout: make preflight hands the state it
// recorded as it began to both of its waiters and to the stages' make, and
// the stages check it before the build and before the unit stage, so a run
// whose HEAD moved or whose tree went dirty gives up its place in the queue
// and stops before its next stage, never running on to a receipt it cannot
// mint.
func TestPreflightGivesUpOnAChangedCheckout(t *testing.T) {
	makefile := readRepoFile(t, filepath.Join("..", "..", ".."), "Makefile")
	lines := strings.Split(makefile, "\n")
	if !slices.Contains(lines, "preflight: export ABCD_PREFLIGHT_BEGAN := $(PREFLIGHT_BEGAN)") {
		t.Error("make preflight does not export the state it began at to the stages' make")
	}
	recipe, ok := makeRecipe(makefile, "preflight")
	if !ok || !strings.Contains(recipe, loadGateCall+" --timeout 12h --preflight-state='$(PREFLIGHT_BEGAN)'$(if $(UNPROTECTED), --unprotected) --before-the-wall=preflight-wall-tests -- ") {
		t.Errorf("preflight's first gate is not passed the state it began at:\n%s", recipe)
	}
	stages, ok := makeRecipe(makefile, preflightStages)
	if !ok {
		t.Fatalf("Makefile declares no `%s:` recipe", preflightStages)
	}
	var body []string
	for _, l := range strings.Split(stages, "\n") {
		body = append(body, strings.TrimSpace(l))
	}
	build := slices.Index(body, "go build ./...")
	unit := slices.IndexFunc(body, func(l string) bool { return l == parallelismCall })
	if build < 1 || body[build-1] != stillCall || unit < 1 || body[unit-1] != stillCall {
		t.Errorf("%s does not check the checkout (%s) straight before the build and the unit stage:\n%s", preflightStages, stillCall, stages)
	}
	gate := slices.IndexFunc(body, func(l string) bool { return strings.HasPrefix(l, raceGateCall) })
	if gate < 0 || !strings.Contains(body[gate], ` --preflight-state="$$ABCD_PREFLIGHT_BEGAN" `) {
		t.Errorf("the race gate is not passed the state the run began at:\n%s", stages)
	}
}
