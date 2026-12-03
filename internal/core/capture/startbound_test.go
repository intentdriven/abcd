package capture

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/procgroup"
)

// deferredLedger is a checkout holding the release tag v0.1.0 and a drain rule,
// whose one open record is deferred past that tag, so its plan lists the
// release tags to judge the deferral. It returns the checkout and its ledger.
func deferredLedger(t *testing.T) (repo, ir string) {
	t.Helper()
	src := gittest.NewRepo(t)
	src.Commit("root")
	src.Git("tag", "v0.1.0")
	repo = src.Root()
	ir = filepath.Join(repo, LedgerRelPath)
	writeRuleRecord(t, repo, loosenedFields)
	f := drainFixture{t: t, repo: repo, ir: ir}
	f.file("iss-2", SeverityMajor, "bug", "rewrite the parser")
	setDeferral(t, ir, "iss-2", "v0.1.0")
	return repo, ir
}

// TestPlanDrainContextAbandonsAStalledTagListing: the drain's plan lists the
// release tags a live deferral is judged against under its context, through
// procgroup.RunToEOF's start bound, so a listing whose start never returns is
// abandoned at the bound and refuses the plan as procgroup.ErrStartStalled
// rather than holding the drain (iss-2612022354309162). Only the listing's
// start stalls (its arguments hold "tag"); every other git the plan starts
// starts as it would. The 2s bound leaves a real start on a loaded machine
// time to return.
func TestPlanDrainContextAbandonsAStalledTagListing(t *testing.T) {
	repo, ir := deferredLedger(t)

	release := procgroup.StallStartsForTest(2*time.Second, func(c *exec.Cmd) bool {
		return slices.Contains(c.Args, "tag")
	})
	t.Cleanup(release)
	answer := make(chan error, 1)
	go func() {
		_, err := PlanDrainContext(context.Background(), DrainPlanRequest{RepoRoot: repo, IssuesRoot: ir})
		answer <- err
	}()
	select {
	case err := <-answer:
		release()
		if !errors.Is(err, procgroup.ErrStartStalled) {
			t.Errorf("PlanDrainContext = %v; want procgroup.ErrStartStalled", err)
		}
	case <-time.After(15 * time.Second):
		release()
		t.Fatal("the plan had not returned 15s after its tag listing's start stalled")
	}
}

// TestPlanDrainContextRefusesUnderAnEndedContextBeforeListingTags: a plan
// whose context has already ended (a drain interrupted before it planned)
// refuses with that context's error when a deferral needs judging, and never
// starts the tag listing: the start seam (procgroup.StallStartsForTest, which
// stalls nothing here) sees no start whose arguments hold "tag".
func TestPlanDrainContextRefusesUnderAnEndedContextBeforeListingTags(t *testing.T) {
	repo, ir := deferredLedger(t)

	var listed atomic.Bool
	release := procgroup.StallStartsForTest(time.Hour, func(c *exec.Cmd) bool {
		if slices.Contains(c.Args, "tag") {
			listed.Store(true)
		}
		return false
	})
	t.Cleanup(release)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := PlanDrainContext(ctx, DrainPlanRequest{RepoRoot: repo, IssuesRoot: ir})
	release()
	if !errors.Is(err, context.Canceled) {
		t.Errorf("PlanDrainContext = %v; want context.Canceled", err)
	}
	if listed.Load() {
		t.Error("the tag listing was started under a context that had already ended")
	}
}
