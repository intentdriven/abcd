package release

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/afterupdate"
)

// breakingDigestRepo is digestRepo with a breaking intent, itd-80, shipped
// beside the base cut's records, and the payload that tells all of them.
func breakingDigestRepo(t *testing.T) (root string, payload []byte) {
	t.Helper()
	r := digestRepo(t, existingDigest)
	r.Record(shippedDir+"itd-80-scope-required.md", "itd-80", "breaking")
	r.Commit("ship a breaking intent")
	entries := append(goodEntries(), ChangelogEntry{
		Section: SectionAdded, Records: []string{"itd-80"},
		Text: "**`--scope` is required.** An invocation without one is refused; scripts add a scope.",
	})
	return r.Root(), marshalPayload(t, "v0.5.0", entries)
}

// swapNewsActionsApply holds the cut to abcd's update-news table, or not,
// for the length of the test.
func swapNewsActionsApply(t *testing.T, applies bool) {
	t.Helper()
	prev := newsActionsApply
	newsActionsApply = func(string) bool { return applies }
	t.Cleanup(func() { newsActionsApply = prev })
}

// TestABreakingChangeWithNoNewsActionStopsTheCut (iss-2612130843481342): in
// the repository whose digest the binary embeds, a cut whose breaking entry
// has no update-news action is stopped by the practice run and by the ingest
// before either writes anything, naming the record and the table's file.
func TestABreakingChangeWithNoNewsActionStopsTheCut(t *testing.T) {
	swapNewsActionsApply(t, true)
	root, payload := breakingDigestRepo(t)
	before := treeDigest(t, root)
	plan, err := PlanIngest(root, liveSurface(), payload, cutAt)
	if err == nil {
		t.Fatalf("the practice run passed a breaking change with no action: %+v", plan.Result)
	}
	for _, want := range []string{"itd-80", afterupdate.ActsFile, "nothing was written"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the practice run's refusal does not name %q: %v", want, err)
		}
	}
	ops := newRecordingOps(root)
	if _, err := ingest(root, liveSurface(), payload, cutAt, ops); err == nil || !strings.Contains(err.Error(), "itd-80") {
		t.Fatalf("the ingest passed a breaking change with no action: %v", err)
	}
	if len(ops.log) > 0 {
		t.Errorf("writes were made before the refusal: %v", ops.log)
	}
	if after := treeDigest(t, root); after != before {
		t.Error("the refused cut changed the tree")
	}
}

// TestAnotherRepositorysBreakingChangeNeedsNoNewsAction: abcd's update-news
// table speaks only for abcd's own releases, so a repository whose digest no
// abcd binary embeds cuts a breaking change as before.
func TestAnotherRepositorysBreakingChangeNeedsNoNewsAction(t *testing.T) {
	root, payload := breakingDigestRepo(t)
	if newsActionsApply(root) {
		t.Fatal("a fixture repository is held to abcd's update-news table")
	}
	res, err := Ingest(root, liveSurface(), payload, cutAt)
	if err != nil || !res.Written {
		t.Fatalf("Ingest: written=%v, %v", res.Written, err)
	}
}
