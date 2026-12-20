package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writer_summaries_test.go — iss-2612071743154964: the four commands the drain
// move and mode summaries name whose own text was not yet a summary
// (`abcd implement outage`, `abcd implement step --run`, `abcd implement step
// --discard` and `abcd mode queue`) draw it through the summary frame, so a
// person who runs the command a summary names gets the same layout back.

// summaryLines splits a command's plain stdout into its lines, the trailing
// newline's empty last line dropped.
func summaryLines(out string) []string {
	return strings.Split(strings.TrimSuffix(out, "\n"), "\n")
}

// TestModeQueueDrawsTheSummary: bare `abcd mode queue` is the title, the
// count of steps queued and each step on its own line; queuing a step is the
// title and the count; with no record it is the title and a count of none.
func TestModeQueueDrawsTheSummary(t *testing.T) {
	awayCheckout(t)
	stdout, stderr, err := runSplit(t, "", "mode", "queue")
	if err != nil {
		t.Fatalf("mode queue with no record: %v\n%s", err, stderr)
	}
	sameLines(t, "no record", summaryLines(stdout), []string{"", "  abcd mode queue", "", "  0 queued steps"})
	if _, err := runCLIErr(t, "mode", "autonomous"); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, err = runSplit(t, "", "mode", "queue", "approve the embargo close")
	if err != nil {
		t.Fatalf("mode queue <step>: %v\n%s", err, stderr)
	}
	sameLines(t, "queue a step", summaryLines(stdout), []string{"", "  abcd mode queue", "", "  1 queued step", "  for the person's return"})
	if _, err := runCLIErr(t, "mode", "queue", "push feat/x"); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, err = runSplit(t, "", "mode", "queue")
	if err != nil {
		t.Fatalf("mode queue: %v\n%s", err, stderr)
	}
	_, _, handles := queueListing(t)
	sameLines(t, "the queue", summaryLines(stdout), []string{
		"", "  abcd mode queue", "",
		"  2 queued steps",
		"",
		"  " + handles[0] + " approve the embargo close",
		"  " + handles[1] + " push feat/x",
	})
}

// TestImplementOutageDrawsTheSummary: bare `abcd implement outage` with no
// outage says so in the summary's layout, and with one open names what is
// down since when, the probes, the next one and what waits to be retried.
func TestImplementOutageDrawsTheSummary(t *testing.T) {
	smallUTC(t)
	outageFixture(t)
	sameLines(t, "no outage", summaryLines(mustImplement(t, "implement", "outage")), []string{
		"", "  abcd implement outage", "",
		"  No outage",
		"  nothing to wait on",
	})
	mustImplement(t, "implement", "outage", "record", "--session", "alpha", "--service", "network", "--kind", "tool",
		"--lane", "lane-1", "--what", "git push", "--json")
	sameLines(t, "an outage open", summaryLines(mustImplement(t, "implement", "outage")), []string{
		"", "  abcd implement outage", "",
		"  network down",
		"  since 23:00",
		"  0 probes",
		"  23:01 next probe",
		"  1 move waiting",
		"     └─ git push                  1",
	})
}

// TestImplementStepDrawsTheSummary: a step's plain text is the summary — the
// stage it completed and the lane, then the step to run next — and a
// --discard's is the lane discarded with the bundle its commits went to.
func TestImplementStepDrawsTheSummary(t *testing.T) {
	repo := buildRepo(t)
	repo.Write("AGENTS.md", "# AGENTS.md\n\n- Run make check.\n")
	repo.Commit("conventions")
	var start struct {
		RunID string `json:"run_id"`
		State string `json:"state"`
	}
	if err := json.Unmarshal([]byte(mustImplement(t, "build", "itd-10", "--json")), &start); err != nil {
		t.Fatal(err)
	}
	sameLines(t, "a stage", summaryLines(mustImplement(t, "implement", "step")), []string{
		"", "  abcd implement step", "",
		"  worktree stage done",
		"  lane-1",
		"",
		"  Run abcd implement step --run " + start.RunID,
	})
	mustStep(t, "implement", "step", "--json") // brief
	raw, err := os.ReadFile(filepath.Join(repo.Root(), filepath.FromSlash(start.State)))
	if err != nil {
		t.Fatal(err)
	}
	var st struct {
		Lanes []struct{ Worktree string } `json:"lanes"`
	}
	if err := json.Unmarshal(raw, &st); err != nil || len(st.Lanes) != 1 {
		t.Fatalf("premise: one lane: %v %+v", err, st)
	}
	wt := st.Lanes[0].Worktree
	if err := os.WriteFile(filepath.Join(wt, "partial.txt"), []byte("partial\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	repo.Git("-C", wt, "add", "partial.txt")
	repo.Git("-C", wt, "commit", "-q", "-m", "partial work")
	got := summaryLines(mustImplement(t, "implement", "step", "--run", start.RunID, "--discard", "lane-1"))
	bundle := ".abcd/.work.local/run/" + start.RunID + "/lane-1-"
	if len(got) != 9 || !strings.HasPrefix(got[6], "  Bundle · "+bundle) {
		t.Fatalf("the discard's bundle line:\n%s", strings.Join(got, "\n"))
	}
	got[6] = "  Bundle · " + bundle
	sameLines(t, "a discard", got, []string{
		"", "  abcd implement step discard", "",
		"  lane-1 discarded",
		"  its worktree and branch removed",
		"",
		"  Bundle · " + bundle,
		"",
		"  Run abcd implement step --run " + start.RunID,
	})
}

// TestImplementStepReleaseDrawsTheSummary: a --release's plain text is the
// lane released back to its landing, then the step to run next, never
// "Nothing moved" (the release performs no stage and awaits no agent).
func TestImplementStepReleaseDrawsTheSummary(t *testing.T) {
	repo := buildRepo(t)
	repo.Write("AGENTS.md", "# AGENTS.md\n\n- Run make check.\n")
	repo.Commit("conventions")
	var start struct {
		RunID string `json:"run_id"`
		State string `json:"state"`
	}
	if err := json.Unmarshal([]byte(mustImplement(t, "build", "itd-10", "--json")), &start); err != nil {
		t.Fatal(err)
	}
	mustStep(t, "implement", "step", "--json") // worktree
	path := filepath.Join(repo.Root(), filepath.FromSlash(start.State))
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var st map[string]any
	if err := json.Unmarshal(raw, &st); err != nil {
		t.Fatal(err)
	}
	lanes, _ := st["lanes"].([]any)
	if len(lanes) != 1 {
		t.Fatalf("premise: one lane: %s", raw)
	}
	lane := lanes[0].(map[string]any)
	head := strings.TrimSpace(repo.Git("-C", lane["worktree"].(string), "rev-parse", "HEAD"))
	// The lane is held before its push, as a sibling's hand-back holds it.
	lane["stage"] = "held"
	lane["hold"] = map[string]any{"since": "2026-12-08T09:00:00Z", "cause": "lane-2", "head": head, "before": "push"}
	if raw, err = json.Marshal(st); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	sameLines(t, "a release", summaryLines(mustImplement(t, "implement", "step", "--run", start.RunID, "--release", "lane-1")), []string{
		"", "  abcd implement step release", "",
		"  lane-1 released",
		"  its landing resumes",
		"",
		"  Run abcd implement step --run " + start.RunID,
	})
}
