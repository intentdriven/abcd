package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// TestTheVariablesLineCoversAValueGivenOtherwise: the run's line names a
// variable an agent is given with another value as well as one it is not given,
// and says both.
func TestTheVariablesLineCoversAValueGivenOtherwise(t *testing.T) {
	t.Setenv("GOPROXY", "https://u:a-value@proxy.example")
	var errb bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetErr(&errb)
	fenceSayFenced(cmd, fenceAsk{prefix: "abcd build", repo: t.TempDir()})
	said := errb.String()
	if strings.Contains(said, "a-value") {
		t.Fatal("a value was said")
	}
	for line := range strings.Lines(said) {
		if strings.Contains(line, "GOPROXY") {
			if !strings.Contains(line, "or is given them with another value") {
				t.Errorf("the line: %s", line)
			}
			return
		}
	}
	t.Error("GOPROXY is not named")
}
