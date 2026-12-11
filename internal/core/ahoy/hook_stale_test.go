package ahoy

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// lastReleasedGuardHook is the pre-commit template v0.14.0 to v0.18.3
// scaffolded: the current one with the byte-order mark spelled as an ANSI-C
// escape, as it was before it moved to printf (dcn-2612112130439811).
func lastReleasedGuardHook(t *testing.T) []byte {
	t.Helper()
	const current = "# A UTF-8 byte-order mark, written with printf's octal escapes, which bash\n" +
		"# and zsh read alike in every locale.\n" + currentBOMLine + "\n"
	if !bytes.Contains(guardHookTemplate, []byte(current)) {
		t.Fatalf("the scaffolded guard does not write the byte-order mark as %q", currentBOMLine)
	}
	old := bytes.Replace(guardHookTemplate, []byte(current), []byte(staleBOMLine+"\n"), 1)
	if !isStaleGuardHook(old) {
		t.Fatal("the last released template is not on staleGuardHookHashes")
	}
	return old
}

// TestAhoyReplacesAGuardHookAnEarlierReleaseWrote: a hook that is, byte for
// byte, a template an earlier release scaffolded raises banlist.hook_stale,
// install writes the current template over it, keeping it executable, and
// the gap is gone afterwards. A fresh scaffold raises neither gap.
func TestAhoyReplacesAGuardHookAnEarlierReleaseWrote(t *testing.T) {
	setupHermetic(t)
	if bytes.Contains(guardHookTemplate, []byte(staleBOMLine)) || isStaleGuardHook(guardHookTemplate) {
		t.Fatal("the scaffolded guard is itself a stale template")
	}
	repo := gittest.NewRepo(t).Root()
	if _, err := Install(repo, installOpts(), RefusingPrompter{}); err != nil {
		t.Fatal(err)
	}
	det, err := Detect(repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{hookStaleGapID, hookStaleEditedGapID} {
		if g := findGap(det.Gaps, id); g != nil {
			t.Fatalf("a freshly scaffolded hook raises %s: %+v", id, *g)
		}
	}

	hook := filepath.Join(repo, filepath.FromSlash(GuardHookRelPath))
	if err := os.WriteFile(hook, lastReleasedGuardHook(t), 0o755); err != nil {
		t.Fatal(err)
	}
	det, err = Detect(repo)
	if err != nil {
		t.Fatal(err)
	}
	g := findGap(det.Gaps, hookStaleGapID)
	if g == nil {
		t.Fatal("a hook an earlier release wrote raises no banlist.hook_stale gap")
	}
	if !g.Required || !g.Resolvable || g.Category != SafeAutocreate {
		t.Errorf("gap = %+v; want a required, resolvable safe-autocreate gap that install closes", *g)
	}

	if _, err := Install(repo, installOpts(), RefusingPrompter{}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(hook)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, guardHookTemplate) {
		t.Error("install did not replace the stale hook with the current template")
	}
	if fi, err := os.Stat(hook); err != nil || fi.Mode().Perm()&0o111 == 0 {
		t.Errorf("the replaced hook is not executable: %v, %v", fi, err)
	}
	det, err = Detect(repo)
	if err != nil {
		t.Fatal(err)
	}
	if g := findGap(det.Gaps, hookStaleGapID); g != nil {
		t.Errorf("the gap survives the install that replaced the hook: %+v", *g)
	}
}

// TestAhoyNamesAnEditedStaleGuardHookAndLeavesIt: a hook that spells the
// byte-order mark as the earlier templates did but carries a line of the
// maintainer's own is not one of them, so install leaves every byte of it
// and ahoy names it, with the line to change, under a gap it cannot close.
func TestAhoyNamesAnEditedStaleGuardHookAndLeavesIt(t *testing.T) {
	setupHermetic(t)
	repo := gittest.NewRepo(t).Root()
	if _, err := Install(repo, installOpts(), RefusingPrompter{}); err != nil {
		t.Fatal(err)
	}
	hook := filepath.Join(repo, filepath.FromSlash(GuardHookRelPath))
	edited := append(lastReleasedGuardHook(t), "# the maintainer's own gate\n"...)
	if err := os.WriteFile(hook, edited, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(repo, installOpts(), RefusingPrompter{}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(hook); !bytes.Equal(got, edited) {
		t.Error("install rewrote a hand-edited hook")
	}
	det, err := Detect(repo)
	if err != nil {
		t.Fatal(err)
	}
	if g := findGap(det.Gaps, hookStaleGapID); g != nil {
		t.Errorf("a hand-edited hook is reported as one install replaces: %+v", *g)
	}
	g := findGap(det.Gaps, hookStaleEditedGapID)
	if g == nil {
		t.Fatal("a hand-edited hook with the old byte-order mark is not named")
	}
	if g.Resolvable {
		t.Errorf("gap = %+v; want one install does not close", *g)
	}
	for _, want := range []string{GuardHookRelPath, staleBOMLine, currentBOMLine} {
		if !strings.Contains(g.Detail+g.FixHint, want) {
			t.Errorf("the gap does not name %q: %+v", want, *g)
		}
	}
}

// TestAhoyReplacesAStaleGuardHookItRewroteItself: a hook a release before
// v0.14.0 scaffolded, which an install since then rewrote in place to run
// `library sync-banlist` (rewriteRetiredVerb), holds no byte of the
// maintainer's, so it is reported as stale and replaced, never named as
// edited (dcn-2612112130439811).
func TestAhoyReplacesAStaleGuardHookItRewroteItself(t *testing.T) {
	setupHermetic(t)
	shipped, err := os.ReadFile(filepath.Join("testdata", "pre-commit-v0.13.4"))
	if err != nil {
		t.Fatal(err)
	}
	rewritten := bytes.ReplaceAll(shipped, []byte(retiredRefreshVerb), []byte(refreshVerb))
	if bytes.Equal(rewritten, shipped) {
		t.Fatal("the v0.13.4 template names no retired verb to rewrite")
	}
	repo := gittest.NewRepo(t).Root()
	if _, err := Install(repo, installOpts(), RefusingPrompter{}); err != nil {
		t.Fatal(err)
	}
	hook := filepath.Join(repo, filepath.FromSlash(GuardHookRelPath))
	if err := os.WriteFile(hook, rewritten, 0o755); err != nil {
		t.Fatal(err)
	}
	det, err := Detect(repo)
	if err != nil {
		t.Fatal(err)
	}
	if g := findGap(det.Gaps, hookStaleEditedGapID); g != nil {
		t.Errorf("a hook abcd rewrote is named as the maintainer's edit: %+v", *g)
	}
	if g := findGap(det.Gaps, hookStaleGapID); g == nil {
		t.Fatal("a hook abcd rewrote raises no banlist.hook_stale gap")
	}
	if _, err := Install(repo, installOpts(), RefusingPrompter{}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(hook); err != nil || !bytes.Equal(got, guardHookTemplate) {
		t.Errorf("install did not replace the rewritten hook with the current template (%v)", err)
	}
}
