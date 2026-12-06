package cli

import (
	"strings"
	"testing"
)

// TestPreflightStillStopsARunWhoseCheckoutChanged (iss-2612050806308979): the
// check preflight-stages runs between its stages exits 1, naming what changed
// and that no receipt can be minted, once the checkout's HEAD moved or its
// tree went dirty since the run began clean; it passes while neither has,
// and checks nothing for a state that is empty or did not begin clean.
func TestPreflightStillStopsARunWhoseCheckoutChanged(t *testing.T) {
	c := newPrePushCase(t)
	began, err := c.receipt(c.dir, "state")
	if err != nil || !strings.HasSuffix(strings.TrimSpace(began), " clean") {
		t.Fatalf("state = %q, %v; want a clean start", began, err)
	}
	began = strings.TrimSpace(began)
	if out, err := c.receipt(c.dir, "still", began); err != nil {
		t.Fatalf("still on an unchanged checkout: %v\n%s", err, out)
	}
	for _, s := range []string{"", strings.Fields(began)[0] + " dirty"} {
		if out, err := c.receipt(c.dir, "still", s); err != nil {
			t.Fatalf("still %q: %v\n%s; want nothing checked", s, err, out)
		}
	}

	c.write("draft.md", "draft\n", 0o644)
	out, err := c.receipt(c.dir, "still", began)
	if err == nil || !strings.Contains(out, "preflight: GAVE UP") || !strings.Contains(out, "draft.md") || !strings.Contains(out, "could not mint a receipt") {
		t.Fatalf("still on a dirty tree = %v\n%s; want exit 1 naming draft.md and the receipt", err, out)
	}

	c.git("add", "draft.md")
	c.git("commit", "-q", "-m", "draft")
	now := c.git("rev-parse", "HEAD")
	out, err = c.receipt(c.dir, "still", began)
	if err == nil || !strings.Contains(out, "HEAD moved from "+began[:12]+" to "+now[:12]) {
		t.Fatalf("still after a commit = %v\n%s; want exit 1 naming both heads", err, out)
	}
}
