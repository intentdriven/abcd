package release

import (
	"testing"

	"github.com/intentdriven/abcd/internal/core/reviews"
)

// TestEmitCarriesTheDocsReviewOwed: a cut over a tree whose last pair of docs
// receipts read a commit the docs have changed since names both docs gates'
// reviews as owed against that commit, as a report that refuses nothing; a
// cut whose docs are those the receipts read owes none (iss-2612130843507901).
func TestEmitCarriesTheDocsReviewOwed(t *testing.T) {
	r := releasedRepo(t)
	r.Write("docs/guide.md", "guide\n")
	r.Commit("the guide")
	pin := r.Git("rev-parse", "HEAD")
	for _, g := range reviews.DocsGates {
		r.Write(reviews.Dir+"/"+pin+"/"+g+".json", "{}\n")
	}
	r.Commit("receipts")
	if cut := emit(t, r); cut.DocsReview == nil || !cut.DocsReview.Armed || cut.DocsReview.Owed {
		t.Fatalf("with the docs the receipts read: %+v, want armed and not owed", cut.DocsReview)
	}

	r.Write("docs/guide.md", "guide, changed\n")
	r.Commit("change the guide")
	cut := emit(t, r)
	d := cut.DocsReview
	if d == nil || !d.Owed || d.Ref != "HEAD" || cut.DocsReviewError != "" {
		t.Fatalf("after a docs commit: %+v (%s), want owed on HEAD", d, cut.DocsReviewError)
	}
	owed := d.OwedPins()
	if len(owed) != 1 || owed[0].Reviewed != pin || len(owed[0].Gates) != len(reviews.DocsGates) {
		t.Fatalf("owed pins %+v, want both gates owed against %s", owed, pin)
	}
}
