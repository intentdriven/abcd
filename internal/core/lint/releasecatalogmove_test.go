package lint_test

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The plugin marketplace entry moves only after the archive is published
// (iss-2612040956085416). The ship leaves .claude-plugin/marketplace.json on
// the previous release's archive; release.yml renders and publishes the new
// one and never writes the catalog (it pushes to no branch, and a commit it
// made would carry a bot author the attribution gate refuses); `abcd launch
// pin` moves the entry once the Release is published, in a change that lands
// through the merge queue. This test holds the workflow to that shape.
func TestReleaseRunNeverWritesTheCatalog(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	const file = ".github/workflows/release.yml"
	wf := readRepoFile(t, root, file)

	// Every `run:` line that names the catalog or the move is a write the
	// release run must not make.
	writes := regexp.MustCompile(`(?m)^\s+(?:run: )?.*\b(launch pin|marketplace\.json)\b`)
	for _, line := range strings.Split(wf, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		if writes.MatchString(line) {
			t.Errorf("%s writes the catalog or moves the entry itself: %q; the move is `abcd launch pin`, landed through the queue", file, trimmed)
		}
	}

	// Both archive steps still prove the committed pin, which the ship now
	// leaves on the previous release.
	for _, job := range []string{"verify", "release"} {
		block, ok := workflowJobBlock(wf, job)
		if !ok {
			t.Fatalf("%s has no %s job", file, job)
		}
		if !strings.Contains(block, "launch archive --out") || !strings.Contains(block, "--verify --repository") {
			t.Errorf("%s job %s no longer proves the committed pin with launch archive --verify --repository", file, job)
		}
	}

	// The release job says where the move happens, in place of the old
	// install-window note that accepted a 404 until the publish.
	release, _ := workflowJobBlock(wf, "release")
	if strings.Contains(release, "THE WINDOW") {
		t.Errorf("%s job release still documents the install window the move closed", file)
	}
	if !strings.Contains(release, "abcd launch pin") || !strings.Contains(release, "iss-2612040956085416") {
		t.Errorf("%s job release must name `abcd launch pin` as the move after the publish", file)
	}
}
