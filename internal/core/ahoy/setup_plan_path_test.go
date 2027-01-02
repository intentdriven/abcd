package ahoy

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// The plan lists each change to abcd's PATH entry the run makes, and none it
// does not (iss-2612301119044112).

// recordedCopy writes at target a copy of abcd as the install line leaves it:
// the file, and abcd's record naming it with its hash.
func recordedCopy(t *testing.T, target string) {
	t.Helper()
	bin := []byte("#!/bin/sh\necho one-liner-install\n")
	writeFixture(t, filepath.Dir(target), filepath.Base(target), string(bin), 0o755)
	sum := sha256.Sum256(bin)
	writeUserPathEntry(t, "path="+target+"\nbinary_sha256="+hex.EncodeToString(sum[:])+"\n")
}

// TestPlanListsTheRecordAPinnedLinkGetsOnAColdCache: with no verified copy to
// hand the pinned link stays, and the run records it, which is what makes the
// plugin's hooks run it. The plan says the record, and not a replacement.
func TestPlanListsTheRecordAPinnedLinkGetsOnAColdCache(t *testing.T) {
	home, pluginRoot := setupUserScope(t)
	coldCache(t)
	binDir := filepath.Join(home, ".local", "bin")
	t.Setenv("PATH", binDir)
	gitOnPath(t)
	linkOwned(t, filepath.Join(binDir, "abcd"), pluginRoot)

	plan, res := proceed(t, gittest.NewRepo(t).Root(), planOpts())
	if !pathEntryNames(filepath.Join(binDir, "abcd")) {
		t.Fatalf("the fixture recorded nothing; notes %q", res.Notes)
	}
	items := planItems(plan)
	if !strings.Contains(items, "not recorded") {
		t.Errorf("the run wrote abcd's record of its PATH entry, and the plan does not say so:\n%s", items)
	}
	if strings.Contains(items, "symlink into the plugin root") {
		t.Errorf("the plan lists replacing a link the run leaves as it is:\n%s", items)
	}
}

// TestPlanListsTheDeadLinkItRemoves: an installed copy answers, one of abcd's
// dead links stands ahead of it and there is no verified copy to hand. The run
// removes the link, the plan says so, and the report lists it as done.
func TestPlanListsTheDeadLinkItRemoves(t *testing.T) {
	home, pluginRoot := setupUserScope(t)
	coldCache(t)
	stale := filepath.Join(t.TempDir(), "usr-local-bin")
	binDir := filepath.Join(home, ".local", "bin")
	t.Setenv("PATH", stale+string(os.PathListSeparator)+binDir)
	gitOnPath(t)
	stranded := filepath.Join(stale, "abcd")
	linkStranded(t, stranded, pluginRoot)
	recordedCopy(t, filepath.Join(binDir, "abcd"))

	plan, res := proceed(t, gittest.NewRepo(t).Root(), planOpts())
	if _, err := os.Lstat(stranded); !os.IsNotExist(err) {
		t.Fatalf("the fixture's dead link was not removed (%v); notes %q", err, res.Notes)
	}
	items := planItems(plan)
	if !strings.Contains(items, "remove abcd's own dead PATH entry "+displayPath(stranded)) {
		t.Errorf("the run removed %s, and the plan does not say so:\n%s", stranded, items)
	}
	if strings.Contains(items, "abcd is not on PATH") || strings.Contains(items, "points at a binary that is gone") {
		t.Errorf("the plan lists placing an entry the run does not write:\n%s", items)
	}
	done := strings.Join(res.Report.Done, "\n")
	if !strings.Contains(done, "removed a dead abcd entry from your PATH: "+displayPath(stranded)) {
		t.Errorf("the report does not list the removal:\n%s", done)
	}
}

// TestPlanLeavesOutTheEntryAnUnattestedCacheCannotGive: a cache is there and
// nothing vouches for it, so nothing is copied from it and the plan lists no
// entry.
func TestPlanLeavesOutTheEntryAnUnattestedCacheCannotGive(t *testing.T) {
	setupHermetic(t)
	if err := os.Remove(userCacheAttestationPath()); err != nil {
		t.Fatal(err)
	}
	repo := gittest.NewRepo(t).Root()
	plan, res := proceed(t, repo, planOpts())
	if _, err := os.Lstat(os.Getenv("ABCD_BIN_TARGET")); !os.IsNotExist(err) {
		t.Fatalf("the fixture wrote an entry from an unattested cache (%v)", err)
	}
	if items := planItems(plan); strings.Contains(items, "abcd is not on PATH") {
		t.Errorf("the plan lists putting abcd on the PATH, which the run refused (%q):\n%s", res.Notes, items)
	}
}
