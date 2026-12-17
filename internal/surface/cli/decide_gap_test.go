package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/decisions"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// decide_gap_test.go — what a decision keeps beyond its line
// (spc-2610040741034208, step 6, D39): its door, risk and reversal, the files
// it touched, the run, agent and intent it was taken in, a mark when it was
// taken on auto and a hold on a one-way door there, and a review mark that
// only a person typing at a terminal can make.

// gapRepo is a checkout with the shared and local tiers and one commit, so
// the away store has a key, chdir'd into, under a home of its own.
func gapRepo(t *testing.T) string {
	t.Helper()
	root := decisionsRepo(t)
	if err := os.MkdirAll(filepath.Join(root, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".abcd/.work.local/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".abcd", "work", "CONTEXT.md"), []byte("# Context\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, root, "add", "-A")
	gitCommit(t, root, "commit", "-q", "-m", "base")
	return root
}

// decideJSON records text with extra flags and returns the record as --json
// reports it.
func decideJSON(t *testing.T, text string, extra ...string) decisions.Decision {
	t.Helper()
	var d decisions.Decision
	out := runCLI(t, append([]string{"decide", text, "--json"}, extra...)...)
	if err := json.Unmarshal(out, &d); err != nil {
		t.Fatalf("decide --json is not a record: %v\n%s", err, out)
	}
	return d
}

// folderState is every file in the decisions folder with its bytes, so a
// refused call can be shown to have written nothing.
func folderState(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	dir := filepath.Join(root, filepath.FromSlash(decisions.RelDir))
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out[e.Name()] = string(raw)
	}
	return out
}

func sameFolder(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// TestDecideRecordsDoorRiskAndReversal: --door, --risk and --reverse land in
// the record and read back; a value outside a closed set, and a reversal
// holding a control character, are refused with nothing written.
func TestDecideRecordsDoorRiskAndReversal(t *testing.T) {
	root := gapRepo(t)
	d := decideJSON(t, "Keep the parser as it stands", "--door", "one-way", "--risk", "high", "--reverse", "revert the parser change\nand rerun the gate")
	if d.Door != "one-way" || d.Risk != "high" || d.Reverse != "revert the parser change and rerun the gate" {
		t.Fatalf("the record does not carry the door, risk and reversal: %+v", d)
	}
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(d.Path)))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"\ndoor: one-way\n", "\nrisk: high\n", "\nreverse: \"revert the parser change and rerun the gate\"\n"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the record file lacks %q:\n%s", want, raw)
		}
	}
	var listed []decisions.Decision
	if err := json.Unmarshal(runCLI(t, "decide", "--json"), &listed); err != nil || len(listed) != 1 || listed[0].Door != "one-way" || listed[0].Risk != "high" {
		t.Fatalf("the listing does not read the fields back: %v %+v", err, listed)
	}
	text := string(runCLI(t, "decide", "A second decision", "--door", "two-way", "--risk", "low"))
	if !strings.Contains(text, "door:   two-way") || !strings.Contains(text, "risk:   low") {
		t.Errorf("the text render does not name the door and risk:\n%s", text)
	}

	before := folderState(t, root)
	for _, c := range []struct {
		args []string
		code string
	}{
		{[]string{"decide", "A third decision", "--door", "sideways"}, "usage/invalid-flag-value"},
		{[]string{"decide", "A third decision", "--risk", "medium"}, "usage/invalid-flag-value"},
		{[]string{"decide", "A third decision", "--reverse", "undo \x1b[2J it"}, "usage/invalid-flag-value"},
		{[]string{"decide", "--door", "one-way"}, "usage/missing-argument"},
		{[]string{"decide", "--adr", "A title", "--risk", "high"}, "usage/flag-conflict"},
	} {
		code, env, out := codedRefusal(t, c.args...)
		if code != 2 || env.Code != c.code {
			t.Errorf("abcd %s: exit %d code %q, want 2 and %s:\n%s", strings.Join(c.args, " "), code, env.Code, c.code, out)
		}
	}
	if after := folderState(t, root); !sameFolder(before, after) {
		t.Errorf("a refused recording wrote to the folder")
	}
}

// TestDecideFileTakesRepositoryPathsOnly: --file is repeatable and takes a
// path relative to the repository's root; an absolute path, one that climbs
// out of the repository, and one the record cannot carry are refused, with
// nothing written.
func TestDecideFileTakesRepositoryPathsOnly(t *testing.T) {
	root := gapRepo(t)
	d := decideJSON(t, "Move the reader", "--file", "internal/a.go", "--file", "./docs//b.md")
	if !slices.Equal(d.Files, []string{"internal/a.go", "docs/b.md"}) {
		t.Fatalf("files = %q, want the two paths, cleaned", d.Files)
	}
	before := folderState(t, root)
	token := "ghp_" + strings.Repeat("a", 36)
	for _, bad := range []string{filepath.Join(t.TempDir(), "a.go"), "../outside.go", "a/../../b.go", "..", "a,b.go", "a\x1b.go",
		"https://example.invalid/x", "file:///x", "javascript:alert(1)", "~/secret", "~other/x", "-rf", "docs/" + token + "/x.md"} {
		code, env, out := codedRefusal(t, "decide", "Move the writer", "--file", bad)
		if code != 2 || env.Code != "usage/invalid-flag-value" {
			t.Errorf("--file %q: exit %d code %q, want 2 and usage/invalid-flag-value:\n%s", bad, code, env.Code, out)
		}
		if strings.Contains(out, bad) {
			t.Errorf("the refusal of --file %q repeats the path it refused:\n%s", bad, out)
		}
	}
	if after := folderState(t, root); !sameFolder(before, after) {
		t.Errorf("a refused --file wrote to the folder")
	}
}

// TestDecideStampsTheRunAndIntent: a decision recorded while a run is live in
// the checkout carries the run, its intent and the agent (the host session
// here); one recorded in the run's lane worktree carries the lane as its
// agent; one recorded with no run carries none.
//
// The host session marker is set, so every recording is an agent's, and the
// record writers refuse an agent's write in a main working tree
// (dcn-2612111200395493): each decision here is recorded from a linked
// worktree of the fixture, never from its main checkout.
func TestDecideStampsTheRunAndIntent(t *testing.T) {
	// A run live in a linked worktree stamps a decision recorded there; the
	// run is started in that worktree, since a run's state is the local tier
	// of the checkout that started it.
	repo := stampRepo(t)
	t.Setenv(hostSessionIDEnv, "s-decide-7f3a")
	t.Chdir(stampWorktree(t, repo, "decide-here"))

	none := decideJSON(t, "Before any run")
	if none.Run != "" || none.Intent != "" || none.Agent != "" {
		t.Errorf("a decision with no run live was stamped: %+v", none)
	}

	start := startBuild(t)
	d := decideJSON(t, "Inside the run")
	if d.Run != start || d.Intent != "itd-10" || d.Agent != "s-decide-7f3a" {
		t.Errorf("the decision was not stamped from the live run: %+v (run %s)", d, start)
	}

	// A lane names its run from the main checkout that started it, so this
	// case starts the run in a second fixture's main checkout (starting a run
	// is no record write) and records only in the lane's linked worktree.
	repo = stampRepo(t)
	start = startBuild(t)
	if res := mustStep(t, "implement", "step", "--json"); res.PerformedStage != "worktree" {
		t.Fatalf("step = %+v, want worktree", res)
	}
	st, err := loop.ReadState(repo.Root(), start)
	if err != nil || len(st.Lanes) == 0 || st.Lanes[0].Worktree == "" {
		t.Fatalf("the run has no lane worktree: %v %+v", err, st.Lanes)
	}
	t.Chdir(st.Lanes[0].Worktree)
	lane := decideJSON(t, "Inside the lane")
	if lane.Run != start || lane.Intent != "itd-10" || lane.Agent != st.Lanes[0].ID {
		t.Errorf("the lane's decision was not stamped with its run, intent and lane: %+v", lane)
	}
}

// stampRepo is buildRepo with the shared tier and an AGENTS.md committed,
// chdir'd into its main checkout.
func stampRepo(t *testing.T) *gittest.Repo {
	t.Helper()
	repo := buildRepo(t)
	repo.Write(".abcd/work/CONTEXT.md", "# Context\n")
	repo.Write("AGENTS.md", "# AGENTS.md\n\n- Run make check.\n")
	repo.Commit("tiers")
	return repo
}

// stampWorktree adds a linked worktree of repo on a branch of its own, with
// the local tier made, and returns its path.
func stampWorktree(t *testing.T, repo *gittest.Repo, name string) string {
	t.Helper()
	wt := filepath.Join(t.TempDir(), name)
	repo.Git("worktree", "add", "-q", "-b", name, wt)
	if err := os.MkdirAll(filepath.Join(wt, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	return wt
}

// startBuild starts the build of itd-10 in the working directory and returns
// its run.
func startBuild(t *testing.T) string {
	t.Helper()
	var start struct {
		RunID string `json:"run_id"`
	}
	if err := json.Unmarshal([]byte(mustImplement(t, "build", "itd-10", "--json")), &start); err != nil || start.RunID == "" {
		t.Fatalf("start: %v %+v", err, start)
	}
	return start.RunID
}

// TestDecideMarksDecisionsTakenOnAuto: with facilitator.mode auto on the
// default branch, a recording is marked as taken on auto; with human, it is
// not.
func TestDecideMarksDecisionsTakenOnAuto(t *testing.T) {
	root := gapRepo(t)
	if d := decideJSON(t, "Taken with no mode set"); d.OnAuto {
		t.Errorf("a decision with no mode set was marked on auto: %+v", d)
	}
	commitConfig(t, root, `{"facilitator":{"mode":"auto"}}`+"\n")
	d := decideJSON(t, "Taken on auto")
	if !d.OnAuto {
		t.Fatalf("a decision taken on auto was not marked: %+v", d)
	}
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(d.Path)))
	if err != nil || !strings.Contains(string(raw), "\non_auto: true\n") {
		t.Errorf("the record file does not carry the mark (%v):\n%s", err, raw)
	}
	commitConfig(t, root, `{"facilitator":{"mode":"human"}}`+"\n")
	if d := decideJSON(t, "Taken by a person's facilitator"); d.OnAuto {
		t.Errorf("a decision taken with the human mode was marked on auto: %+v", d)
	}
}

// TestDecideHoldsAOneWayDoorOnAuto: on auto a one-way door is recorded as
// held for the facilitator and the agent is told it waits, in the text form
// and, on stderr, beside --json; a two-way door on auto and a one-way door
// with the human mode are not held.
func TestDecideHoldsAOneWayDoorOnAuto(t *testing.T) {
	root := gapRepo(t)
	commitConfig(t, root, `{"facilitator":{"mode":"auto"}}`+"\n")
	var stdout, stderr strings.Builder
	if code := run([]string{"decide", "Drop the old store", "--door", "one-way", "--json"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	var d decisions.Decision
	if err := json.Unmarshal([]byte(stdout.String()), &d); err != nil {
		t.Fatalf("not a record: %v\n%s", err, stdout.String())
	}
	if d.HeldFor != "facilitator" || !d.OnAuto {
		t.Fatalf("a one-way door on auto was not held for the facilitator: %+v", d)
	}
	if !strings.Contains(stderr.String(), "waits for the technical facilitator") {
		t.Errorf("beside --json the agent is not told the door waits:\n%s", stderr.String())
	}
	text := string(runCLI(t, "decide", "Drop the second store", "--door", "one-way"))
	if !strings.Contains(text, "waits for the technical facilitator") || !strings.Contains(text, "do not act on it") {
		t.Errorf("the text form does not tell the agent the door waits:\n%s", text)
	}
	if d := decideJSON(t, "Rename the flag", "--door", "two-way"); d.HeldFor != "" {
		t.Errorf("a two-way door on auto was held: %+v", d)
	}
	commitConfig(t, root, `{"facilitator":{"mode":"human"}}`+"\n")
	if d := decideJSON(t, "Drop the third store", "--door", "one-way"); d.HeldFor != "" || d.OnAuto {
		t.Errorf("a one-way door with the human mode was held: %+v", d)
	}
}

// atPersonsTerminal clears every host session marker and stage variable, and
// makes standard input a terminal when inTTY and every other stream one when
// outTTY.
func atPersonsTerminal(t *testing.T, inTTY, outTTY bool) {
	t.Helper()
	terminals(t, inTTY, outTTY, true)
}

// terminals is atPersonsTerminal with standard error told apart: reviewRun
// hands the verb a *bytes.Buffer for it alone.
func terminals(t *testing.T, inTTY, outTTY, errTTY bool) {
	t.Helper()
	for _, k := range owedSessionMarkers {
		t.Setenv(k, "")
	}
	t.Setenv(runner.StageWritesEnv, "")
	t.Setenv(runner.StageHomeEnv, "")
	was := connectIsTerminal
	t.Cleanup(func() { connectIsTerminal = was })
	connectIsTerminal = func(s any) bool {
		if _, ok := s.(*strings.Reader); ok {
			return inTTY
		}
		if _, ok := s.(*bytes.Buffer); ok {
			return errTTY
		}
		return outTTY
	}
}

// reviewRun runs args with stdin as standard input and returns the exit, the
// output and the error stream.
func reviewRun(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var stdout strings.Builder
	var stderr bytes.Buffer
	code := run(args, strings.NewReader(stdin), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// TestDecideMarksReviewed: at a terminal, with no marker, no stage and no
// away record, the id typed back marks the decision reviewed with the git
// author's name and the instant; the listing reads the mark; a second mark is
// refused, and so is an id naming no decision, each with nothing written.
func TestDecideMarksReviewed(t *testing.T) {
	root := gapRepo(t)
	d := decideJSON(t, "Keep the reader strict")
	other := decideJSON(t, "Keep the writer strict")
	t.Setenv("GIT_AUTHOR_NAME", "Ada Example")
	atPersonsTerminal(t, true, true)

	before := time.Now().UTC().Add(-time.Second)
	code, out, errOut := reviewRun(t, d.ID+"\n", "decide", "--reviewed", d.ID)
	after := time.Now().UTC().Add(time.Second)
	if code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	if !strings.Contains(out, "Keep the reader strict") || !strings.Contains(out, "type its id") {
		t.Errorf("the decision's line and the ask were not printed:\n%s", out)
	}
	if !strings.Contains(out, "reviewed by: the person") || strings.Contains(out, "Ada Example") {
		t.Errorf("the mark does not read as the fixed words:\n%s", out)
	}
	var listed []decisions.Decision
	if err := json.Unmarshal(runCLI(t, "decide", "--json"), &listed); err != nil {
		t.Fatal(err)
	}
	var got decisions.Decision
	for _, l := range listed {
		if l.ID == d.ID {
			got = l
		}
		if l.ID == other.ID && l.ReviewedBy != "" {
			t.Errorf("the other decision was marked too: %+v", l)
		}
	}
	at, err := time.Parse(time.RFC3339, got.ReviewedAt)
	if got.ReviewedBy != "the person" || err != nil || at.Before(before) || at.After(after) || at.Location() != time.UTC {
		t.Errorf("the mark is not the fixed words and the instant in UTC: %+v (%v)", got, err)
	}

	snapshot := folderState(t, root)
	if code, out, errOut := reviewRun(t, d.ID+"\n", "decide", "--reviewed", d.ID, "--json"); code != 2 || !strings.Contains(out, "decide/already-reviewed") {
		t.Errorf("a second mark: exit %d, want 2 and decide/already-reviewed:\n%s%s", code, out, errOut)
	}
	for _, id := range []string{"dcn-2601010101010101", "dcn-x", "adr-58"} {
		if code, out, errOut := reviewRun(t, id+"\n", "decide", "--reviewed", id, "--json"); code != 2 || !strings.Contains(out, "decide/unknown-decision") {
			t.Errorf("--reviewed %s: exit %d, want 2 and decide/unknown-decision:\n%s%s", id, code, out, errOut)
		}
	}
	if !sameFolder(snapshot, folderState(t, root)) {
		t.Error("a refused mark wrote to the folder")
	}
}

// TestDecideReviewedIsAPersonsAct: each case D39 lists is refused with
// nothing written, and the one case where every check passes writes the mark.
func TestDecideReviewedIsAPersonsAct(t *testing.T) {
	cases := []struct {
		name      string
		setup     func(t *testing.T, root string)
		inTTY     bool
		outTTY    bool
		typed     func(id string) string
		args      []string
		code      string
		mentions  string
		marker    bool
		stageVar  string
		awayHolds bool
		errNotTTY bool
	}{
		{name: "a host session with the away record holding and no live run", marker: true, awayHolds: true, inTTY: true, outTTY: true, mentions: "abcd mode back"},
		{name: "the away record holding at a terminal with no marker", awayHolds: true, inTTY: true, outTTY: true, mentions: "abcd mode back"},
		{name: "the away record unreadable", inTTY: true, outTTY: true, mentions: "abcd mode back", setup: func(t *testing.T, root string) {
			sha, err := gitutil.RootCommit(root)
			if err != nil {
				t.Fatal(err)
			}
			st, err := autonomy.StoreAt(os.Getenv("HOME"), sha)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(st.Dir(), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(st.RecordPath(), []byte("not a record"), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "a run's stage set", stageVar: runner.StageWritesEnv, inTTY: true, outTTY: true, mentions: "stage"},
		{name: "a stage's home set", stageVar: runner.StageHomeEnv, inTTY: true, outTTY: true, mentions: "stage"},
		{name: "a host session marker set at a terminal", marker: true, inTTY: true, outTTY: true, mentions: "session"},
		{name: "standard input not a terminal", outTTY: true, mentions: "terminal"},
		{name: "standard output not a terminal", inTTY: true, mentions: "terminal"},
		{name: "the id typed wrong", inTTY: true, outTTY: true, typed: func(string) string { return "dcn-2601010101010101\n" }, mentions: "not the decision's id"},
		{name: "the id typed empty", inTTY: true, outTTY: true, typed: func(string) string { return "\n" }, mentions: "not the decision's id"},
		{name: "input ended", inTTY: true, outTTY: true, typed: func(string) string { return "" }, mentions: "ended"},
		{name: "input ended after the id, with no newline", inTTY: true, outTTY: true, typed: func(id string) string { return id }, mentions: "ended"},
		{name: "standard error not a terminal beside --json, where the line is shown", inTTY: true, outTTY: true, errNotTTY: true, mentions: "standard error"},
		{name: "a --yes flag", inTTY: true, outTTY: true, args: []string{"--yes"}, code: "usage/unknown-flag"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := gapRepo(t)
			d := decideJSON(t, "Keep the reader strict")
			t.Setenv("GIT_AUTHOR_NAME", "Ada Example")
			terminals(t, c.inTTY, c.outTTY, !c.errNotTTY)
			if c.marker {
				t.Setenv("CLAUDECODE", "1")
			}
			if c.stageVar != "" {
				t.Setenv(c.stageVar, t.TempDir())
			}
			if c.awayHolds {
				if _, err := autonomy.SetAway(root, "", false, autonomy.Options{}); err != nil {
					t.Fatalf("SetAway: %v", err)
				}
			}
			if c.setup != nil {
				c.setup(t, root)
			}
			typed := d.ID + "\n"
			if c.typed != nil {
				typed = c.typed(d.ID)
			}
			want := c.code
			if want == "" {
				want = "decide/person-only"
			}
			before := folderState(t, root)
			args := append([]string{"decide", "--reviewed", d.ID, "--json"}, c.args...)
			code, out, errOut := reviewRun(t, typed, args...)
			if code != 2 || !strings.Contains(out, want) {
				t.Fatalf("exit %d, want 2 and %s:\n%s%s", code, want, out, errOut)
			}
			if c.mentions != "" && !strings.Contains(out+errOut, c.mentions) {
				t.Errorf("the refusal does not name %q:\n%s%s", c.mentions, out, errOut)
			}
			if !sameFolder(before, folderState(t, root)) {
				t.Error("a refused mark wrote to the folder")
			}
		})
	}

	t.Run("a control sequence in the line is printed inert", func(t *testing.T) {
		gapRepo(t)
		d := decideJSON(t, "Keep the \x1b[2J\x1b[31mreader strict")
		t.Setenv("GIT_AUTHOR_NAME", "Ada Example")
		atPersonsTerminal(t, true, true)
		code, out, errOut := reviewRun(t, d.ID+"\n", "decide", "--reviewed", d.ID)
		if code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		if strings.ContainsRune(out, '\x1b') || !strings.Contains(out, "reader strict") {
			t.Errorf("the line was not printed with its control sequence made inert:\n%q", out)
		}
	})

	t.Run("a C1 control or a bidi override in a record written by hand reaches no terminal raw", func(t *testing.T) {
		root := gapRepo(t)
		const id = "dcn-2612040000000009"
		body := "---\nid: " + id + "\nslug: a-hand-written-decision\ndate: 2026-12-04\nreverse: \"undo \u202eit\"\n---\n2026-12-04 — Keep the \u009b2J\u202ereader strict\n"
		dir := filepath.Join(root, filepath.FromSlash(decisions.RelDir))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, id+"-a-hand-written-decision.md"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Setenv("GIT_AUTHOR_NAME", "Ada Example")
		atPersonsTerminal(t, true, true)
		code, out, errOut := reviewRun(t, id+"\n", "decide", "--reviewed", id, "--json")
		if code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		if strings.IndexFunc(out+errOut, func(r rune) bool { return (r >= 0x80 && r <= 0x9f) || r == '\u202e' }) >= 0 {
			t.Errorf("a C1 control or a bidi override reached the terminal raw:\n%q", out+errOut)
		}
		if !strings.Contains(out, "reader strict") {
			t.Errorf("the marked record is not in the output:\n%s", out)
		}
	})

	t.Run("at a terminal with no marker, no stage and no away record", func(t *testing.T) {
		root := gapRepo(t)
		d := decideJSON(t, "Keep the reader strict")
		t.Setenv("GIT_AUTHOR_NAME", "Ada Example")
		atPersonsTerminal(t, true, true)
		code, out, errOut := reviewRun(t, d.ID+"\n", "decide", "--reviewed", d.ID, "--json")
		if code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(d.Path)))
		if err != nil || !strings.Contains(string(raw), "\nreviewed_by: \"the person\"\n") || strings.Contains(string(raw), "Ada Example") || !strings.Contains(string(raw), "\nreviewed_at: ") {
			t.Errorf("the mark was not written with the fixed words and the instant (%v):\n%s", err, raw)
		}
	})

	t.Run("at a terminal with no git author name", func(t *testing.T) {
		root := gapRepo(t)
		d := decideJSON(t, "Keep the reader strict")
		t.Setenv("GIT_AUTHOR_NAME", "")
		t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
		t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "absent-gitconfig"))
		atPersonsTerminal(t, true, true)
		code, out, errOut := reviewRun(t, d.ID+"\n", "decide", "--reviewed", d.ID, "--json")
		if code != 0 {
			t.Fatalf("exit %d, want 0 with no author name:\n%s%s", code, out, errOut)
		}
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(d.Path)))
		if err != nil || !strings.Contains(string(raw), "\nreviewed_by: \"the person\"\n") {
			t.Errorf("the mark was not written with the fixed words (%v):\n%s", err, raw)
		}
	})
}
