package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/landreview"
)

// TestTheLandReviewSummaryNamesAFolderNotRemoved: a folder the review could not
// remove is named in the text form.
func TestTheLandReviewSummaryNamesAFolderNotRemoved(t *testing.T) {
	var out bytes.Buffer
	renderLandReview(&out, landreview.Result{Provider: "work", Model: "m", Head: "0123", Verdict: "SHIP",
		NotRemoved: []string{"/tmp/abcd-review-1"}})
	if !strings.Contains(out.String(), "could not be removed") || !strings.Contains(out.String(), "/tmp/abcd-review-1") {
		t.Errorf("the summary does not name the folder:\n%s", out.String())
	}
}
