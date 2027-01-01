package landreview

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
)

var updatePages = flag.Bool("update-pages", false, "write the reviewer pages this package carries from agents/")

// TestTheCarriedPagesAreThePluginPages: a Go package embeds only files below
// itself, so the two reviewer pages are carried here as copies, byte for byte
// those a host's agent runs on.
func TestTheCarriedPagesAreThePluginPages(t *testing.T) {
	for role, agent := range codexAgents {
		source := filepath.Join("..", "..", "..", "agents", agent+".md")
		carried := filepath.Join("pages", agent+".md")
		if *updatePages {
			if err := os.WriteFile(carried, []byte(mustRead(t, source)), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if mustRead(t, carried) != mustRead(t, source) {
			t.Errorf("the %s review's page in %s differs from %s; run this test with -update-pages", role, carried, source)
		}
		if got := reviewerPage(agent); got != pageBody(t, agent) {
			t.Errorf("reviewerPage(%q) is not the page without its frontmatter: %.80q", agent, got)
		}
	}
}
