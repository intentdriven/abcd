package loop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A launch refused for the fence goes to no other route and to no session
// (spc-2610161751056096, step 10): a drain's judge and a codex review end their
// move with that reason.

func TestADrainJudgeRefusedForTheFenceHandsNothingToTheHost(t *testing.T) {
	repo := issueRepo(t)
	e := judgeEnv(t, "judge-no")
	cfg := runnerConfig(t, `{"roles":{"drain-judge":{"runner":"claude"}},"runner":{"claude":{},"sandbox":{"off":false}}}`, "")
	res, err := Drain(repo.Root(), Options{Runners: cfg}, DrainOptions{Transcripts: &memTranscripts{}})
	var r *Refusal
	if !errors.As(err, &r) || r.Stage != "fence" || !strings.Contains(r.Reason, "no check of the fence passed") {
		t.Fatalf("the move ends on the fence's reason: %+v %v", res, err)
	}
	if strings.Contains(res.Next, "abcd drain --judgement") {
		t.Errorf("the judgement was handed to the host: %s", res.Next)
	}
	if _, err := os.Stat(filepath.Join(e.log, "claude.argv.json")); err == nil {
		t.Error("the judge was started")
	}
}

func TestACodexReviewRefusedForTheFenceHandsNothingToTheHost(t *testing.T) {
	c := newCodexRun(t, RoleRuthless)
	c.top = map[string]any{"runner": map[string]any{
		"codex":   map[string]any{"profile": "reviewer", "model": "openai/gpt-5.1-codex", "repositories": c.repositories},
		"sandbox": map[string]any{"off": false},
	}}
	c.configure()
	cfg := c.config()
	res, err := Drive(context.Background(), c.repo.Root(), c.id, DefaultStages(), c.o, Runners{Config: cfg})
	res, err = ConnectedAfterStep(context.Background(), c.repo.Root(), c.id, res, err, DefaultStages(), c.o, c.pass(cfg))
	var r *Refusal
	if !errors.As(err, &r) || r.Stage != "fence" {
		t.Fatalf("the move ends on the fence's reason: %+v %v", res, err)
	}
	if n := c.launches(); n != 0 {
		t.Errorf("codex was started %d times", n)
	}
	if v := c.place(RoleRuthless, 0); v.Connected != nil && v.Connected.Status == ConnectedHost {
		t.Errorf("the review was handed to the host: %+v", v.Connected)
	}
	if res.Connected != nil && res.Connected.Status == ConnectedHost {
		t.Errorf("the step hands the role to the host: %+v", res.Connected)
	}
}
