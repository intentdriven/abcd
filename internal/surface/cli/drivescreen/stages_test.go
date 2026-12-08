package drivescreen

import (
	"slices"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// TestTheRunsStagesAreTheLoops: the stages an opened run lists are the loop's,
// in its order. The package imports nothing of the loop, so this test holds
// the two together.
func TestTheRunsStagesAreTheLoops(t *testing.T) {
	want := []string{string(loop.StageWorktree), string(loop.StageBrief), string(loop.StageImplement), string(loop.StageValidate), string(loop.StageLand)}
	if !slices.Equal(laneStages, want) {
		t.Fatalf("the board's stages %v, the loop's %v", laneStages, want)
	}
}
