package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// TestShedSettledCountIsPrintedWhereverSettledStepsAreListed: a record that
// let settled steps go names the count in bare abcd mode, --list, --settled
// and mode back.
func TestShedSettledCountIsPrintedWhereverSettledStepsAreListed(t *testing.T) {
	root := awayForQueue(t)
	autoQueueMode(t, false)
	asAgent(t)
	h := queueThree(t)
	if _, err := runCLIErr(t, "mode", "queue", "--settle", h[0], "--by", "done"); err != nil {
		t.Fatal(err)
	}
	st := awayStore(t, root)
	if _, err := st.Update(func(cur *autonomy.Record) (*autonomy.Record, error) {
		cur.ShedSettled = 3
		return cur, nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"mode"}, {"mode", "--list"}, {"mode", "queue", "--settled"}} {
		stdout, _, err := runSplit(t, "", args...)
		if err != nil || !strings.Contains(stdout, "3 settled steps") {
			t.Errorf("%v: %q, err %v, want a line naming 3 settled steps let go", args, stdout, err)
		}
	}
	var bare struct {
		Away struct {
			ShedSettled int `json:"shed_settled"`
		} `json:"away"`
	}
	if err := json.Unmarshal(runCLI(t, "mode", "--json"), &bare); err != nil || bare.Away.ShedSettled != 3 {
		t.Errorf("mode --json away.shed_settled = %d, err %v, want 3", bare.Away.ShedSettled, err)
	}
	var listed struct {
		ShedSettled int `json:"shed_settled"`
	}
	if err := json.Unmarshal(runCLI(t, "mode", "queue", "--settled", "--json"), &listed); err != nil || listed.ShedSettled != 3 {
		t.Errorf("--settled --json shed_settled = %d, err %v, want 3", listed.ShedSettled, err)
	}
	if stdout, _, err := runSplit(t, "", "mode", "back"); err != nil || !strings.Contains(stdout, "3 settled steps") {
		t.Errorf("mode back: %q, err %v, want a line naming 3 settled steps let go", stdout, err)
	}
}

// TestASettledLineCarriesTheSessionAndWhetherAnAgentMarkerWasSet: settling
// from a session with the host's id set stores both, and every place that
// lists the settled step prints them.
func TestASettledLineCarriesTheSessionAndWhetherAnAgentMarkerWasSet(t *testing.T) {
	awayForQueue(t)
	autoQueueMode(t, false)
	asAgent(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "sess-r3")
	h := queueThree(t)
	if _, err := runCLIErr(t, "mode", "queue", "--settle", h[0], "--by", "the person approved this"); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"mode", "--list"}, {"mode", "queue", "--settled"}} {
		stdout, _, err := runSplit(t, "", args...)
		if err != nil || !strings.Contains(stdout, "sess-r3") || !strings.Contains(stdout, "agent marker set") {
			t.Errorf("%v: %q, err %v, want the session and the agent marker", args, stdout, err)
		}
	}
	var got struct {
		Settled []struct {
			Session string `json:"session"`
			Agent   bool   `json:"agent"`
		} `json:"settled"`
	}
	if err := json.Unmarshal(runCLI(t, "mode", "queue", "--settled", "--json"), &got); err != nil || len(got.Settled) != 1 || got.Settled[0].Session != "sess-r3" || !got.Settled[0].Agent {
		t.Errorf("--settled --json = %+v, err %v, want session sess-r3 and agent true", got, err)
	}
	if stdout, _, err := runSplit(t, "", "mode", "back"); err != nil || !strings.Contains(stdout, "sess-r3") || !strings.Contains(stdout, "agent marker set") {
		t.Errorf("mode back: %q, err %v, want the session and the agent marker", stdout, err)
	}
}
