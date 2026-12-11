package runner

import (
	"slices"
	"testing"

	"github.com/intentdriven/abcd/internal/core/guard"
)

// TestTheGuardRefusesTheVariablesALaunchRefuses: the variables an opencode
// launch refuses (personsConfigVars) and the ones the guard registry refuses
// on a line that starts opencode directly are one set, so neither list can
// gain a name the other lacks. The registry's side is every variable an entry
// for the opencode command names, but agent-launch-opencode-xdg-env's: the XDG
// homes are refused on a line that sets them for opencode, and a launch passes
// on the ones the person's own environment holds, as their own opencode reads
// them (dcn-2612100943315087).
func TestTheGuardRefusesTheVariablesALaunchRefuses(t *testing.T) {
	const homesOnly = "agent-launch-opencode-xdg-env"
	var guarded []string
	for id, e := range guard.Defaults().Entries {
		if e.Pattern.Command != "opencode" || id == homesOnly {
			continue
		}
		for _, name := range e.Pattern.Env {
			if slices.Contains(guarded, name) {
				t.Errorf("%s names %s, which another opencode entry names too", id, name)
				continue
			}
			guarded = append(guarded, name)
		}
	}
	if _, ok := guard.Defaults().Entries[homesOnly]; !ok {
		t.Errorf("the defaults hold no %s, which this test exempts", homesOnly)
	}
	launch := slices.Clone(personsConfigVars)
	slices.Sort(guarded)
	slices.Sort(launch)
	if !slices.Equal(guarded, launch) {
		t.Errorf("the guard's opencode entries refuse %v, and a launch refuses %v; they must be one set", guarded, launch)
	}
}
