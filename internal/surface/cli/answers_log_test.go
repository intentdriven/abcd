package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/drainrule"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/mode"
)

// TestAnswersLogRecordsModeBack (spc-2610040741034208 step 8): `abcd mode
// back` writes one line of the answers log per queued step it hands back,
// each named by the step's key, never its words; a back that ends nothing
// writes none.
func TestAnswersLogRecordsModeBack(t *testing.T) {
	root := awayCheckout(t)
	setAway(t, "--until", "09:00")
	steps := []string{"push the release branch", "merge the docs pull request"}
	for _, s := range steps {
		if _, stderr, err := runSplit(t, "", "mode", "queue", s); err != nil {
			t.Fatalf("mode queue: %v\n%s", err, stderr)
		}
	}
	queued := readAway(t, root).Queue
	if _, stderr, err := runSplit(t, "", "mode", "back"); err != nil {
		t.Fatalf("mode back: %v\n%s", err, stderr)
	}
	got, err := autonomy.ReadAnswers(root)
	if err != nil {
		t.Fatal(err)
	}
	if got.Unread != 0 || len(got.Entries) != len(steps) {
		t.Fatalf("mode back logged %d answers (%d unread), want one per queued step: %+v", len(got.Entries), got.Unread, got)
	}
	want := map[string]bool{}
	for _, q := range queued {
		want[autonomy.QueuedStepKey(q)] = true
	}
	for _, a := range got.Entries {
		if a.Verb != autonomy.AnswerVerbModeBack || a.Outcome != autonomy.AnswerHandedBack || a.Role != string(mode.Facilitator) || !want[a.Subject] {
			t.Errorf("an answer mode back logged = %+v", a)
		}
	}
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(autonomy.AnswersRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range steps {
		if strings.Contains(string(raw), s) {
			t.Errorf("the answers log carries the step's words %q:\n%s", s, raw)
		}
	}
	if _, stderr, err := runSplit(t, "", "mode", "back"); err != nil {
		t.Fatalf("a second mode back: %v\n%s", err, stderr)
	}
	if again, err := autonomy.ReadAnswers(root); err != nil || len(again.Entries) != len(steps) {
		t.Errorf("a back that ended nothing logged an answer: %v %+v", err, again)
	}
}

// TestAnswersLogRecordsAHandBackAnswer: the answer `abcd drain --judgement`
// takes is one line of the answers log naming the issue, the facilitator
// whose session answers the request, and the outcome, a yes as an issue
// handed back; the reason given is not copied.
func TestAnswersLogRecordsAHandBackAnswer(t *testing.T) {
	repo := drainRuleRepo(t, drainrule.ProposalFrontmatter())
	if err := os.MkdirAll(filepath.Join(repo, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	id := captureWithRemedy(t, "a token is printed in the log", "--category", "bug", "--remedy", "mask the token")
	var judging struct {
		Judging struct {
			RemedySHA256 string `json:"remedy_sha256"`
			Answer       string `json:"answer"`
		} `json:"judging"`
	}
	if err := json.Unmarshal([]byte(mustImplement(t, "drain", "--max", "1", "--json")), &judging); err != nil || judging.Judging.Answer == "" {
		t.Fatalf("the drain awaits a judgement: %v", err)
	}
	if got, err := autonomy.ReadAnswers(repo); err != nil || len(got.Entries) != 0 {
		t.Fatalf("a move that took no answer logged one: %v %+v", err, got)
	}
	const reason = "may the log name a token at all?"
	answer, _ := json.Marshal(map[string]any{"schema_version": loop.DrainJudgementSchemaVersion, "issue": id,
		"remedy_sha256": judging.Judging.RemedySHA256, "answer": "yes", "kind": "trust-rule", "reason": reason})
	if err := os.WriteFile(filepath.Join(repo, filepath.FromSlash(judging.Judging.Answer)), answer, 0o644); err != nil {
		t.Fatal(err)
	}
	mustImplement(t, "drain", "--judgement", judging.Judging.Answer, "--json")
	got, err := autonomy.ReadAnswers(repo)
	if err != nil {
		t.Fatal(err)
	}
	if got.Unread != 0 || len(got.Entries) != 1 {
		t.Fatalf("the judged move logged %d answers (%d unread), want 1: %+v", len(got.Entries), got.Unread, got)
	}
	if a := got.Entries[0]; a.Verb != autonomy.AnswerVerbDrain || a.Subject != id || a.Role != string(mode.Facilitator) ||
		a.Outcome != autonomy.AnswerHandedBack || a.Wording != 0 || a.At.IsZero() {
		t.Errorf("the drain's answer = %+v", a)
	}
	raw, _ := os.ReadFile(filepath.Join(repo, filepath.FromSlash(autonomy.AnswersRelPath)))
	if strings.Contains(string(raw), reason) || strings.Contains(string(raw), "token") {
		t.Errorf("the answers log carries the answer's words:\n%s", raw)
	}
}
