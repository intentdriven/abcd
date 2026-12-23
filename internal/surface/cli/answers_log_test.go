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

// answersLogged is every line of the answers log in the checkout at root,
// decoded; none when there is no log.
func answersLogged(t *testing.T, root string) []autonomy.Answer {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(autonomy.AnswersRelPath)))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out []autonomy.Answer
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		var a autonomy.Answer
		if err := json.Unmarshal([]byte(l), &a); err != nil || a.Schema != autonomy.AnswersSchema {
			t.Fatalf("the answers log holds a line that is not an answer: %v %q", err, l)
		}
		out = append(out, a)
	}
	return out
}

// TestAnswersLogRecordsModeBack (spc-2610040741034208 step 8): `abcd mode
// back` writes one line of the answers log per queued step it hands back,
// each named by the step's key, never its words; a back that ends nothing
// writes none.
func TestAnswersLogRecordsModeBack(t *testing.T) {
	root := awayCheckout(t)
	atOwnTerminal(t)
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
	got := answersLogged(t, root)
	if len(queued) != len(steps) || len(got) != len(steps) {
		t.Fatalf("mode back logged %d answers over %d queued steps, want one per queued step: %+v", len(got), len(queued), got)
	}
	seen := map[string]bool{}
	for _, a := range got {
		if a.Verb != autonomy.AnswerVerbModeBack || a.Outcome != autonomy.AnswerHandedBack || a.Role != string(mode.Facilitator) ||
			!strings.HasPrefix(a.Subject, "step-") || seen[a.Subject] || a.At.IsZero() {
			t.Errorf("an answer mode back logged = %+v", a)
		}
		seen[a.Subject] = true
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
	if again := answersLogged(t, root); len(again) != len(steps) {
		t.Errorf("a back that ended nothing logged an answer: %+v", again)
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
	if got := answersLogged(t, repo); len(got) != 0 {
		t.Fatalf("a move that took no answer logged one: %+v", got)
	}
	const reason = "may the log name a token at all?"
	answer, _ := json.Marshal(map[string]any{"schema_version": loop.DrainJudgementSchemaVersion, "issue": id,
		"remedy_sha256": judging.Judging.RemedySHA256, "answer": "yes", "kind": "trust-rule", "reason": reason})
	if err := os.WriteFile(filepath.Join(repo, filepath.FromSlash(judging.Judging.Answer)), answer, 0o644); err != nil {
		t.Fatal(err)
	}
	mustImplement(t, "drain", "--judgement", judging.Judging.Answer, "--json")
	got := answersLogged(t, repo)
	if len(got) != 1 {
		t.Fatalf("the judged move logged %d answers, want 1: %+v", len(got), got)
	}
	if a := got[0]; a.Verb != autonomy.AnswerVerbDrain || a.Subject != id || a.Role != string(mode.Facilitator) ||
		a.Outcome != autonomy.AnswerHandedBack || a.Wording != 0 || a.At.IsZero() {
		t.Errorf("the drain's answer = %+v", a)
	}
	raw, _ := os.ReadFile(filepath.Join(repo, filepath.FromSlash(autonomy.AnswersRelPath)))
	if strings.Contains(string(raw), reason) || strings.Contains(string(raw), "token") {
		t.Errorf("the answers log carries the answer's words:\n%s", raw)
	}
}

// drainAwaitingAnswer is a drain awaiting a judgement over a fresh issue,
// and a writer of a yes trust-rule answer to it, which returns the answer's
// path for `abcd drain --judgement`.
func drainAwaitingAnswer(t *testing.T) (repo string, answer func() string) {
	t.Helper()
	repo = drainRuleRepo(t, drainrule.ProposalFrontmatter())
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
	return repo, func() string {
		t.Helper()
		raw, _ := json.Marshal(map[string]any{"schema_version": loop.DrainJudgementSchemaVersion, "issue": id,
			"remedy_sha256": judging.Judging.RemedySHA256, "answer": "yes", "kind": "trust-rule", "reason": "may the log name a token at all?"})
		if err := os.WriteFile(filepath.Join(repo, filepath.FromSlash(judging.Judging.Answer)), raw, 0o644); err != nil {
			t.Fatal(err)
		}
		return judging.Judging.Answer
	}
}

// TestAnswersLogUnwritableLeavesVerbsSucceeding: an answers log that cannot
// be written fails neither `abcd mode back` nor `abcd drain --judgement`;
// each says the log was not written and does its own work.
func TestAnswersLogUnwritableLeavesVerbsSucceeding(t *testing.T) {
	t.Run("mode back", func(t *testing.T) {
		root := awayCheckout(t)
		atOwnTerminal(t)
		setAway(t, "--until", "09:00")
		if _, stderr, err := runSplit(t, "", "mode", "queue", "push the release branch"); err != nil {
			t.Fatalf("mode queue: %v\n%s", err, stderr)
		}
		if err := os.Mkdir(filepath.Join(root, filepath.FromSlash(autonomy.AnswersRelPath)), 0o700); err != nil {
			t.Fatal(err)
		}
		stdout, stderr, err := runSplit(t, "", "mode", "back")
		if err != nil {
			t.Fatalf("mode back failed over an unwritable answers log: %v\n%s", err, stderr)
		}
		if !strings.Contains(stdout+stderr, "the answers log was not written") {
			t.Errorf("mode back did not say the answers log was not written:\n%s%s", stdout, stderr)
		}
		if rec := readAway(t, root); rec.Closed == nil {
			t.Errorf("mode back did not end the mode")
		}
	})
	t.Run("drain", func(t *testing.T) {
		repo, answer := drainAwaitingAnswer(t)
		path := answer()
		if err := os.Mkdir(filepath.Join(repo, filepath.FromSlash(autonomy.AnswersRelPath)), 0o700); err != nil {
			t.Fatal(err)
		}
		_, stderr, err := runSplit(t, "", "drain", "--judgement", path, "--json")
		if err != nil {
			t.Fatalf("the drain failed over an unwritable answers log: %v\n%s", err, stderr)
		}
		if !strings.Contains(stderr, "abcd drain: the answers log was not written") {
			t.Errorf("the drain did not say the answers log was not written:\n%s", stderr)
		}
	})
}
