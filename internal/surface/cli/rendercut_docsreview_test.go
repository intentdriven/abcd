package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/release"
	"github.com/intentdriven/abcd/internal/core/reviews"
)

// TestRenderCutNamesAnOwedDocsReview: the cut's report, which the ship's dry
// run and the launch preview share, names the docs review as owed when a
// commit since the last docs receipts touched the brief, commands or docs,
// with the command that starts it, so the reviews run before cut day
// (iss-2612130843507901); a review not owed, or a check not armed, adds no
// line.
func TestRenderCutNamesAnOwedDocsReview(t *testing.T) {
	pin := strings.Repeat("a", 40)
	render := func(d *reviews.DocsReview) string {
		var buf bytes.Buffer
		renderCut(&buf, "abcd launch ship", release.Cut{BaseTag: "v0.19.0", Ready: true, NextTag: "v0.19.1", DocsReview: d})
		return buf.String()
	}
	out := render(&reviews.DocsReview{Armed: true, Ref: "HEAD", Reviewed: pin, Merges: 3, Owed: true, Command: "abcd launch receipts --carry " + pin})
	want := "  docs owed:  3 commits since aaaaaaa, which the last docs reviews read, touched the brief, commands or docs; run abcd launch receipts --carry " + pin + "\n"
	if !strings.Contains(out, want) {
		t.Fatalf("the render does not carry %q:\n%s", want, out)
	}
	for _, d := range []*reviews.DocsReview{nil, {Armed: true, Ref: "HEAD", Reviewed: pin}} {
		if out := render(d); strings.Contains(out, "docs owed") {
			t.Fatalf("with %+v the render names a docs review owed:\n%s", d, out)
		}
	}
}
