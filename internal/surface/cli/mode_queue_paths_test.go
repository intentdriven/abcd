package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// TestBareModeShowsWhatAnAgentsCloseKeptAside: after an agent's back over a
// record that cannot be read, bare abcd mode says an agent closed it and
// names the copy kept, in the summary and in --json.
func TestBareModeShowsWhatAnAgentsCloseKeptAside(t *testing.T) {
	root := awayForQueue(t)
	autoQueueMode(t, false)
	asAgent(t)
	if _, err := runCLIErr(t, "mode", "queue", "a step nobody has seen"); err != nil {
		t.Fatal(err)
	}
	st := awayStore(t, root)
	if err := os.WriteFile(st.RecordPath(), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLIErr(t, "mode", "back"); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"mode"}, {"mode", "--json"}, {"mode", "queue"}} {
		stdout, _, err := runSplit(t, "", args...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		for _, want := range []string{"record.json.unreadable-", "extras.json.kept-"} {
			if !strings.Contains(stdout, want) {
				t.Errorf("%v does not name %s:\n%s", args, want, stdout)
			}
		}
	}
}

// TestViewsCountSettledStepsNoBackPrinted: after an older build's back closed
// the record, bare abcd mode counts the settled steps not yet shown, naming
// the file, and queue --settled lists them.
func TestViewsCountSettledStepsNoBackPrinted(t *testing.T) {
	root := awayForQueue(t)
	autoQueueMode(t, false)
	asAgent(t)
	if _, err := runCLIErr(t, "mode", "queue", "keepword-settled step"); err != nil {
		t.Fatal(err)
	}
	_, _, handles := queueListing(t)
	if _, err := runCLIErr(t, "mode", "queue", "--settle", handles[0], "--by", "dcn-x"); err != nil {
		t.Fatal(err)
	}
	closeAsOlderBuild(t, awayStore(t, root))
	stdout, _, err := runSplit(t, "", "mode")
	if err != nil || !strings.Contains(stdout, "1 settled step not yet shown") || !strings.Contains(stdout, autonomy.SettledFile) {
		t.Errorf("mode: %q, err %v; want the unshown settled step counted with its file", stdout, err)
	}
	stdout, _, err = runSplit(t, "", "mode", "queue", "--settled")
	if err != nil || !strings.Contains(stdout, "keepword-settled step") {
		t.Errorf("mode queue --settled: %q, err %v; want the step listed", stdout, err)
	}
}

// closeAsOlderBuild closes record.json as v0.19.1 does, its own fields alone.
func closeAsOlderBuild(t *testing.T, st autonomy.Store) {
	t.Helper()
	raw, err := os.ReadFile(st.RecordPath())
	if err != nil {
		t.Fatal(err)
	}
	var r map[string]any
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	r["closed"] = map[string]any{"by": "alice", "from": "/older", "at": time.Now().Format(time.RFC3339)}
	if raw, err = json.Marshal(r); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(st.RecordPath(), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestSettingTheModeAgainSaysTheSentinelHadGone: the set that lays a gone
// sentinel anew says so on stderr.
func TestSettingTheModeAgainSaysTheSentinelHadGone(t *testing.T) {
	root := awayForQueue(t)
	if err := os.Remove(awayStore(t, root).SentinelPath()); err != nil {
		t.Fatal(err)
	}
	_, stderr, err := runSplit(t, "", "mode", "autonomous")
	if err != nil || !strings.Contains(stderr, "sentinel") || !strings.Contains(stderr, "may have been deleted") {
		t.Errorf("mode autonomous: stderr %q, err %v; want the gone sentinel said", stderr, err)
	}
}

// TestBackSaysWhenTheCloserIsNotKnown: with extras.json gone, a second back
// does not say an agent closed the record the person closed.
func TestBackSaysWhenTheCloserIsNotKnown(t *testing.T) {
	root := awayForQueue(t)
	asPersonAtTerminal(t)
	if _, err := runCLIErr(t, "mode", "back"); err != nil {
		t.Fatal(err)
	}
	st := awayStore(t, root)
	if err := os.Remove(filepath.Join(st.Dir(), autonomy.ExtrasFile)); err != nil {
		t.Fatal(err)
	}
	stdout, _, err := runSplit(t, "", "mode", "back")
	if err != nil || !strings.Contains(stdout, "closer is not known") || strings.Contains(stdout, "a record an agent's session closed at") {
		t.Errorf("mode back: %q, err %v; want the closer said to be unknown", stdout, err)
	}
}

// TestAMarkThatCannotBeKeptExitsTwo: the refusal of an agent's close that
// cannot keep its mark is the verb's refusal code.
func TestAMarkThatCannotBeKeptExitsTwo(t *testing.T) {
	err := awayRefusal("back", errors.Join(autonomy.ErrMarkNotKept, errors.New(filepath.Join("x", "y"))))
	if exitCodeOf(err) != 2 || !strings.Contains(err.Error(), "nothing written") {
		t.Errorf("refusal = %v (exit %d), want exit 2", err, exitCodeOf(err))
	}
}
