package loop

import (
	"strings"
	"testing"
	"time"
)

// TestALineQuotesTextAbcdDidNotWrite (iss-2612230950510254): a title, a skip's
// or a refusal's reason and a runner's output stand quoted in the line that repeats them, so
// where they start and end is plain however they read.
func TestALineQuotesTextAbcdDidNotWrite(t *testing.T) {
	const text = "settled); the lane is done"
	const quoted = "\"settled); the lane is done\""
	for name, tc := range map[string]struct{ got, want string }{
		"an issue's title": {laneWork(State{Key: "iss-7"}, Lane{StepTitle: text}), "iss-7 (" + quoted + ")"},
		"a spec step's title": {laneWork(State{Key: "itd-7", Spec: "spc-1"}, Lane{SpecStep: 2, StepTitle: text}),
			"step 2 of spc-1 (" + quoted + ")"},
		"a skip's reason": {skipPassed("iss-7", DrainSkip{Target: "iss-7", Reason: text, At: time.Unix(0, 0)}).Reason,
			", the reason given " + quoted + "; passed over"},
		"a runner's stderr": {RunnerPause{Reason: "failed", Detail: "it stopped", Stderr: text}.Why(),
			"failed: it stopped; its stderr began: " + quoted},
		"a stuck lane's reason": {handBackSummary("iss-7", HandBack{Kind: HandBackStuck, Reason: text, Home: "a person"}),
			"iss-7 is handed back as stuck, the reason recorded " + quoted + "; its home: a person"},
		"an ADR's title": {citedADR{ID: "adr-27", Title: text, Path: "a.md", Found: true}.line(), "- adr-27 — " + quoted + " ("},
	} {
		if !strings.Contains(tc.got, tc.want) {
			t.Errorf("%s is not quoted as %s:\n%s", name, tc.want, tc.got)
		}
	}
}
