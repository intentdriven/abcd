package landing

import (
	"strings"
	"testing"
)

// A preview, experimental or dated build tag does not make a second model: the
// two ids below are one model, so two returns naming them are one reviewer
// twice.
func TestModelIdsDifferingByABuildTagFoldToOneModel(t *testing.T) {
	for _, row := range [][2]string{
		{"gemini-2.5-pro-preview-05-06", "gemini-2.5-pro"},
		{"gemini-2.0-flash-exp-0827", "gemini-2.0-flash"},
		{"gemini-2.0-flash-exp", "gemini-2.0-flash"},
		{"gemini-2.5-flash-preview-09-2025", "gemini-2.5-flash"},
		{"gemini-2.5-flash-preview", "gemini-2.5-flash-001"},
		{"gemini-2.5-pro-experimental", "gemini-2.5-pro"},
		{"gemini-2.5-pro-beta", "gemini-2.5-pro"},
		{"google/Gemini-2.5-Pro-Preview-05-06", "gemini-2.5-pro-preview"},
		{"gemini-2.5-pro-preview-0506", "gemini-2.5-pro"},
	} {
		if a, b := normalModel(row[0]), normalModel(row[1]); a != b {
			t.Errorf("%q folds to %q, %q to %q: one model read as two", row[0], a, row[1], b)
		}
	}
	for _, row := range [][2]string{
		{"gemini-2.5-pro", "gemini-2.5-flash"},
		{"gemini-2.5-pro-preview-05-06", "gemini-2.5-flash-preview-05-06"},
	} {
		if normalModel(row[0]) == normalModel(row[1]) {
			t.Errorf("%q and %q are two models but fold to one", row[0], row[1])
		}
	}
}

func TestTwoReturnsFromOneModelUnderBuildTagsAreRefused(t *testing.T) {
	repo, sha := reviewRepo(t)
	_, err := recordReview(repo.Root(), sha, []ReviewReturn{
		{Name: "a.md", Text: providerReturn(sha, "one", "gemini-2.5-pro-preview-05-06", "x")},
		{Name: "b.md", Text: providerReturn(sha, "two", "gemini-2.5-pro", "y")},
	})
	if err == nil || !strings.Contains(err.Error(), "same model") {
		t.Fatalf("not refused: %v", err)
	}
}
