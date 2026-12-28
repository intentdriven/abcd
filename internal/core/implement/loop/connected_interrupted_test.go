package loop

import (
	"context"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
)

// cancelOn cancels the step on the first text holding mark, so a screening is
// stopped part way through.
type cancelOn struct {
	mark   string
	cancel context.CancelFunc
}

func (cancelOn) Available() error                       { return nil }
func (a cancelOn) WithoutExemptions() scanner.Augmenter { return a }
func (a cancelOn) Scan(text, _ string) []scanner.Finding {
	if strings.Contains(text, a.mark) {
		a.cancel()
	}
	return nil
}

// A step stopped while it screens a review has not read every rule that keeps
// the change at home: the review waits, and a later step settles it.
func TestAStoppedScreeningLeavesTheReviewWaiting(t *testing.T) {
	for name, tc := range map[string]struct {
		change      map[string]string
		model, says string
	}{
		"with a cause in the change already found": {
			change: map[string]string{"blob.bin": notText, "b.txt": "cancel-here\n"}, says: "not sent as text"},
		"by a model that wrote the change": {
			change: map[string]string{"b.txt": "cancel-here\n"}, model: "grok-test-1", says: "wrote the change"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newChangedRun(t, nil, tc.change)
			if tc.model != "" {
				c.o.Connected.Model = tc.model
			}
			res, err := advance(c.repo.Root(), c.id, DefaultStages(), c.o)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			t.Cleanup(scanner.SetDefaultAugmenter(func(string) scanner.Augmenter { return cancelOn{"cancel-here", cancel} }))
			if _, err := ConnectedReview(ctx, c.repo.Root(), c.id, res, DefaultStages(), c.o, c.route); err != nil {
				t.Fatal(err)
			}
			p := c.place(RoleRuthless, 0).Connected
			if p == nil || p.Status != ConnectedWaiting || !strings.Contains(p.Why, "stopped") {
				t.Fatalf("connected = %+v", p)
			}
			c.step()
			if p = c.place(RoleRuthless, 0).Connected; p.Status != ConnectedHeld || !strings.Contains(p.Why, tc.says) {
				t.Fatalf("a later step: %+v", p)
			}
			if n := len(c.in.requests()); n != 0 {
				t.Fatalf("requests = %d", n)
			}
		})
	}
}
