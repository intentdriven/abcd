package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/drainrule"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// TestAMoveOverALaneInWorkNamesItsStepAndNoLeftWait: a drain left with a wait
// on a review, its lane since back in work, names the step of that lane and no
// time to look again.
func TestAMoveOverALaneInWorkNamesItsStepAndNoLeftWait(t *testing.T) {
	repo, answer := drainAwaitingAnswer(t)
	var judged struct {
		Lane struct {
			RunID string `json:"run_id"`
		} `json:"lane"`
	}
	// edit rewrites the JSON file at rel in the repository.
	edit := func(rel string, change func(doc map[string]any)) {
		t.Helper()
		path := filepath.Join(repo, filepath.FromSlash(rel))
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(body, &doc); err != nil {
			t.Fatal(err)
		}
		change(doc)
		if body, err = json.Marshal(doc); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	rel := answer()
	edit(rel, func(doc map[string]any) {
		doc["answer"] = "no"
		delete(doc, "kind")
	})
	out := mustImplement(t, "drain", "--judgement", rel, "--json")
	if err := json.Unmarshal([]byte(out), &judged); err != nil || judged.Lane.RunID == "" {
		t.Fatalf("premise: the drain opens a lane: %v\n%s", err, out)
	}
	edit(loop.DrainStateRel, func(doc map[string]any) {
		// A wait on a review is stored only at the newest version.
		doc["schema_version"] = loop.DrainSchemaVersion
		doc["waiting"], doc["waiting_until"] = loop.DrainWaitReview, time.Now().UTC().Add(10*time.Minute).Format(time.RFC3339)
	})
	text := mustImplement(t, "drain")
	if want := "  Run abcd implement step --run " + judged.Lane.RunID + "\n"; !strings.Contains(text, want) {
		t.Errorf("the summary lacks %q:\n%s", want, text)
	}
}

// TestTheBareDrainMovePrintsASummary is the front door of a move: plain
// `abcd drain` prints the summary in the approved style (an empty line, the
// title with the move made in grey, what the move did, one Run line), within
// 52 columns but for a command, and none of the old prose: no rule, order,
// cap or pace line, no flag the rule hands back, no `next:` paragraph. --full
// still says all of it, and refuses --json and the dry run's flags.
func TestTheBareDrainMovePrintsASummary(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("COLUMNS", "")
	repo := drainRuleRepo(t, drainrule.ProposalFrontmatter())
	if err := os.MkdirAll(filepath.Join(repo, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	id := captureWithRemedy(t, "a nil map is written before it is made", "--category", "bug", "--remedy", "make the map first")
	major := captureWithRemedy(t, "the parser drops a record", "--category", "bug", "--severity", "major", "--remedy", "rewrite it")

	var stdout, stderr bytes.Buffer
	if code := Run([]string{"drain", "--max", "1"}, &stdout, &stderr); code != 0 {
		t.Fatalf("a bare drain exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	text := stdout.String()
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if len(lines) < 3 || lines[0] != "" || lines[1] != "  abcd drain judgement asked" || lines[2] != "" {
		t.Fatalf("the move does not open with its title block:\n%s", text)
	}
	for _, want := range []string{"  1 judgement awaited\n  " + id + "\n", "  Run abcd drain --judgement " + loop.DrainJudgementAnswerRel + "\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("the summary lacks %q:\n%s", want, text)
		}
	}
	for _, never := range []string{"rule:", "order:", "cap:", "pace", "next:", major, "handed back by the rule", "WARNING"} {
		if strings.Contains(text, never) {
			t.Errorf("the summary carries %q:\n%s", never, text)
		}
	}
	for _, l := range lines {
		if w := len([]rune(l)); w > 52 && !strings.Contains(l, "Run abcd ") {
			t.Errorf("a line is %d columns wide: %q", w, l)
		}
	}

	stdout.Reset()
	stderr.Reset()
	if code := Run([]string{"drain", "--full"}, &stdout, &stderr); code != 0 {
		t.Fatalf("drain --full exited %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	for _, want := range []string{"abcd drain: the drain continues", "rule:", "awaiting the host judgement on " + id, major, "next: "} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("--full lacks %q:\n%s", want, stdout.String())
		}
	}
	for _, args := range [][]string{{"drain", "--full", "--json"}, {"drain", "--full", "--dry-run"}, {"drain", "--full", "--list"}, {"drain", "--full", "--show", "notes"}} {
		stdout.Reset()
		stderr.Reset()
		if code := Run(args, &stdout, &stderr); code != 2 || !strings.Contains(stdout.String()+stderr.String(), "nothing written") {
			t.Errorf("%v exited %d, want a refusal (2):\n%s%s", args, code, stdout.String(), stderr.String())
		}
	}
}
