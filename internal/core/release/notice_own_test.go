package release

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// abcd's own changelog still says when the limit the notice states ends.
func TestAbcdsOwnSectionNamesTheComposer(t *testing.T) {
	r := smallRepo(t, "v0.4.0")
	sha, err := gitutil.RootCommit(r.Root())
	if err != nil {
		t.Fatal(err)
	}
	was := abcdRootCommit
	abcdRootCommit = sha
	t.Cleanup(func() { abcdRootCommit = was })
	if got := noticeFor(r.Root()); !strings.HasSuffix(got, "until the composer can see the previous release.") {
		t.Errorf("abcd's own notice = %q", got)
	}
}
