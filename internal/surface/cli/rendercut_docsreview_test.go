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
	pin, newer := strings.Repeat("a", 40), strings.Repeat("b", 40)
	render := func(d *reviews.DocsReview) string {
		var buf bytes.Buffer
		renderCut(&buf, "abcd launch ship", release.Cut{BaseTag: "v0.19.0", Ready: true, NextTag: "v0.19.1", DocsReview: d})
		return buf.String()
	}
	out := render(&reviews.DocsReview{Armed: true, Ref: "HEAD", Owed: true, Gates: []reviews.GateReview{
		{Gate: reviews.DocsGates[0], Reviewed: pin, Owed: true, Merges: 3},
		{Gate: reviews.DocsGates[1], Reviewed: newer},
	}})
	want := "  docs owed:  " + reviews.DocsGates[0] + " — the brief, commands or docs changed since aaaaaaa, which its review read (3 commits on HEAD touched them); run abcd launch receipts --carry " + pin + "\n"
	if !strings.Contains(out, want) || strings.Count(out, "docs owed") != 1 {
		t.Fatalf("the render does not carry exactly %q:\n%s", want, out)
	}
	for _, d := range []*reviews.DocsReview{nil, {Armed: true, Ref: "HEAD", Gates: []reviews.GateReview{{Gate: reviews.DocsGates[0], Reviewed: pin}}}} {
		if out := render(d); strings.Contains(out, "docs owed") {
			t.Fatalf("with %+v the render names a docs review owed:\n%s", d, out)
		}
	}
}
