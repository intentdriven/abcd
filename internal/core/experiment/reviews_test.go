package experiment

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/matrix"
)

// Started once, an experiment ends with every try read, through the runners as
// they are.
func TestAnExperimentStartedOnceEndsWithEveryTryRead(t *testing.T) {
	r, h := machine(t)
	standInRunner(t)
	r.Write(".abcd/config.json", `{"experiment":{"check":["sh","-c","test -f made.txt"]}}`)
	r.Commit("declare the check")
	a := chosen()
	a.Tries = 1
	p, err := prepare(context.Background(), h, a)
	if err != nil {
		t.Fatal(err)
	}
	_, res, err := p.start(context.Background(), p.Plan.Digest, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Judges) != 4 || len(res.Undrawn) != 0 {
		t.Fatalf("the readings are %+v, undrawn %+v; want one for each of four tries", res.Judges, res.Undrawn)
	}
	for _, j := range res.Judges {
		if j.State != matrix.JudgeAnswered {
			t.Errorf("the reading %+v; want it answered", j)
		}
	}
}

// A reviewer that gives no verdict on one try still reads the rest, and that
// try is named with why.
func TestAReviewerThatFailsOnceStillReadsTheRest(t *testing.T) {
	r, h := machine(t)
	standInRunner(t)
	bin, _, _ := strings.Cut(os.Getenv("PATH"), ":")
	if err := os.WriteFile(filepath.Join(bin, "fail-one"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	r.Write(".abcd/config.json", `{"experiment":{"check":["sh","-c","test -f made.txt"]}}`)
	r.Commit("declare the check")
	a := chosen()
	a.Tries = 1
	p, err := prepare(context.Background(), h, a)
	if err != nil {
		t.Fatal(err)
	}
	rec, res, err := p.start(context.Background(), p.Plan.Digest, nil)
	if err != nil {
		t.Fatal(err)
	}
	states := map[matrix.JudgeState]int{}
	for _, j := range res.Judges {
		states[j.State]++
	}
	if len(res.Judges) != 4 || states[matrix.JudgeAnswered] != 3 || states[matrix.JudgeFailed] != 1 || res.CapReached {
		t.Fatalf("run %s's readings are %+v, cap reached %v; want three answered and one failed inside the cap", rec.RunID, res.Judges, res.CapReached)
	}
}

// Where no model can review, the experiment runs without reviews and its report
// says so; where one can, leaving the reviewer out is refused.
func TestAnExperimentRunsWithoutReviewsOnlyWhereNoModelCanReview(t *testing.T) {
	r, h := machine(t)
	standInRunner(t)
	r.Write(".abcd/config.json", `{"experiment":{"check":["sh","-c","test -f made.txt"]}}`)
	r.Commit("declare the check")
	cfg := abcdhome.Path(h.Home, "config.json")
	raw, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	priced := strings.Replace(string(raw), `"matrix":{`, `"matrix":{"cost_per_copy":{"paid/claude-opus-5-5":{"amount":0.15,"unit":"usd"}},`, 1)
	if err := os.WriteFile(cfg, []byte(priced), 0o600); err != nil {
		t.Fatal(err)
	}
	a := chosen()
	a.Work, a.Tries, a.Reviewer, a.NoReviews = a.Work[:1], 1, modelAnswer{}, true
	if _, err := prepare(context.Background(), h, a); err == nil || !strings.Contains(err.Error(), "can review here") {
		t.Fatalf("an experiment without reviews where a model can review = %v; want it refused", err)
	}
	noLabStands(t, h, 0)
	t.Setenv("ANTHROPIC_API_KEY", "")
	p, err := prepare(context.Background(), h, a)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Plan.Cells) != 2 {
		t.Errorf("the plan holds the cells %+v; want the two builders alone", p.Plan.Cells)
	}
	rec, res, err := p.start(context.Background(), p.Plan.Digest, nil)
	if err != nil || len(res.Copies) != 2 || len(res.Judges) != 0 || len(res.Undrawn) != 0 {
		t.Fatalf("the launch = %+v, %v; want two tries and no reading", res, err)
	}
	rep, err := matrix.BuildReport(h.RepoRoot, rec.Lab, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if said := strings.Join(rep.Limitations, "\n"); !strings.Contains(said, "the run has no reviewer, so nobody read the copies") {
		t.Errorf("the report does not say it has no reviews:\n%s", said)
	}

	a.Reviewer = chosen().Reviewer
	if _, err := prepare(context.Background(), h, a); err == nil || !strings.Contains(err.Error(), "names no reviewer") {
		t.Errorf("a reviewer named in an experiment without reviews = %v; want it refused", err)
	}
}
