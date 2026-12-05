package ahoy

import (
	"path/filepath"
	"slices"
	"testing"
)

// shippedStatusLineWalkCeilings is statusLineWalkCeilings as the package ships
// them, read by TestMain before it sets the test value.
var shippedStatusLineWalkCeilings []string

// TestStatusLineTrustWalksToTheRoot: as shipped, the trust check takes no
// directory as judged, and the walk it judges stands in every directory from
// the filesystem root down to the one holding the binary. Only the tests take
// the folders they build in, and those above them, as judged (TestMain).
func TestStatusLineTrustWalksToTheRoot(t *testing.T) {
	if len(shippedStatusLineWalkCeilings) != 0 {
		t.Fatalf("as shipped, the trust check takes %q and every directory above them as judged; it must judge every directory up to the root",
			shippedStatusLineWalkCeilings)
	}
	bin := trustFixture(t)
	reach, reason := statusLineChain(bin)
	if reason != "" {
		t.Fatalf("statusLineChain(%s) = %q", bin, reason)
	}
	if len(reach.dirs) == 0 || reach.dirs[0] != string(filepath.Separator) {
		t.Fatalf("the walk's directories = %q, want the root first", reach.dirs)
	}
	for d := resolvePath(filepath.Dir(bin)); ; d = filepath.Dir(d) {
		if !slices.Contains(reach.dirs, d) {
			t.Errorf("the walk did not stand in %s; its directories are %q", d, reach.dirs)
		}
		if d == filepath.Dir(d) {
			break
		}
	}
	if want := resolvePath(filepath.Dir(bin)); !slices.Equal(reach.held, []string{want}) {
		t.Errorf("the hops' directories = %q, want %q", reach.held, want)
	}
}
