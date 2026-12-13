package cli

import (
	"os"
	"strings"
	"testing"
)

// TestAStepsRouteToARunnerTheMachineDoesNotAssignIsRefused: the machine file
// enables opencode and assigns no role to it, so a step's --route handing the
// implementer to opencode is refused at exit 2 before the step runs, naming
// the key that would assign it, and the run's state is left byte for byte.
func TestAStepsRouteToARunnerTheMachineDoesNotAssignIsRefused(t *testing.T) {
	path := runToImplement(t)
	writeMachineConfig(t, `{"oracle":{"api":{"local":{"base_url":"http://localhost:11434/v1","models":["qwen3-coder","devstral"]}}},`+
		`"runner":{"opencode":{"model":"local/qwen3-coder"}}}`)
	onlyGitOnPath(t)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ref := refusalDocs(t, 2, "implement", "step", "--json", "--route", "implementer=runner:opencode@local/devstral")
	for _, want := range []string{"assigns it to no runner", "roles.implementer.runner", "nothing was routed"} {
		if !strings.Contains(ref["reason"].(string), want) {
			t.Fatalf("the refusal names %q: %+v", want, ref)
		}
	}
	stateUnchanged(t, path, before)
}
