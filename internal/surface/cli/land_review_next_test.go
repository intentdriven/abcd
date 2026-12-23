package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/landreview"
)

// The next command the verb prints is one a shell reads back as the same path:
// single quotes, with a quote inside the path escaped, so a space, a quote or a
// dollar sign in it cannot split or expand.
func TestLandReviewNextCommandIsShellQuoted(t *testing.T) {
	var b bytes.Buffer
	renderLandReview(&b, landreview.Result{Head: strings.Repeat("a", 40), Provider: "p", Model: "m", Verdict: "SHIP",
		Path: "/tmp/it's a $dir/return.md"})
	want := `--record-review '/tmp/it'\''s a $dir/return.md' --record-review`
	if !strings.Contains(b.String(), want) {
		t.Fatalf("want %s in:\n%s", want, b.String())
	}
}
