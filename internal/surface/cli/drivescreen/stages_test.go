package drivescreen

import (
	"slices"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// TestTheRunsStagesAreTheLoops: the stages an opened run lists are the loop's,
// in its order, its land stage drawn as the landing's review, pull request
// and merge queue. The package imports nothing of the loop, so this test
// holds the two together, and the landing's words to the loop's.
func TestTheRunsStagesAreTheLoops(t *testing.T) {
	want := []string{string(loop.StageWorktree), string(loop.StageBrief), string(loop.StageImplement), string(loop.StageValidate),
		StageReview, StagePullRequest, StageQueue}
	if !slices.Equal(laneStages, want) {
		t.Fatalf("the board's stages %v, want %v", laneStages, want)
	}
	if e := (Event{Stage: string(loop.StageLand)}); e.screenStage() != StageReview {
		t.Fatalf("the land stage with no landing word draws as %q, want the review", e.screenStage())
	}
	words := [][2]string{{LandingReview, loop.LandingReview}, {LandingOpen, loop.LandingOpen}, {LandingQueued, loop.LandingQueued}, {LandingDropped, loop.LandingDropped}}
	for _, w := range words {
		if w[0] != w[1] {
			t.Errorf("the screen's landing word %q, the loop's %q", w[0], w[1])
		}
	}
}
