package cli

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// previewgate_apply_test.go — iss-2611281623098395, step 2: the verbs whose
// preview existed before the gate (capture migrate, sweep and reserve --sweep
// without --apply, ahoy worktree prune --dry-run) stand their real run on that
// preview's receipt, as the step-1 verbs stand theirs on --dry-run's.

// wantPreviewRefusal fails t unless args, run for real, refuse with the gate's
// code at exit 2, naming the preview to run as preview, and saying why in
// words containing why.
func wantPreviewRefusal(t *testing.T, why, preview string, args ...string) {
	t.Helper()
	code, env, out := codedRefusal(t, args...)
	if code != 2 || env.Code != "dry-run/required" {
		t.Fatalf("%v without a matching dry run: exit %d code %q, want exit 2 dry-run/required\n%s", args, code, env.Code, out)
	}
	if !strings.Contains(env.Error, "`"+preview+"`") {
		t.Errorf("the refusal does not name the dry run to run, `%s`:\n%s", preview, env.Error)
	}
	if !strings.Contains(env.Error, why) {
		t.Errorf("the refusal does not say %q:\n%s", why, env.Error)
	}
}

// migrateRepo is a checkout whose issue and intent carry the promote join's
// retired spellings, so capture migrate --apply rewrites both.
func migrateRepo(t *testing.T) (repo, issRel, itdRel string) {
	t.Helper()
	repo = captureLedgerRepo(t)
	issRel = ".abcd/work/issues/open/iss-3-three.md"
	itdRel = ".abcd/development/intents/drafts/itd-3-three.md"
	writeRepoFile(t, repo, issRel, driftIssueText("iss-3", "three", "promoted_to: itd-3\n"))
	writeRepoFile(t, repo, itdRel,
		"---\nid: itd-3\nslug: three\nspec_id: null\nkind: null\npromoted_from: iss-3\n---\n\n# Three\n")
	return repo, issRel, itdRel
}

// TestCaptureMigrateApplyStandsOnItsReport: --apply with no report before it
// refuses and rewrites nothing; the report, which writes only its receipt,
// admits one --apply; a record the report read that changed since refuses
// the --apply as mismatched, naming it.
func TestCaptureMigrateApplyStandsOnItsReport(t *testing.T) {
	repo, issRel, itdRel := migrateRepo(t)
	unmigrated := func(when string) {
		t.Helper()
		if b, _ := os.ReadFile(filepath.Join(repo, issRel)); !strings.Contains(string(b), "promoted_to") {
			t.Fatalf("%s: the refused --apply rewrote the issue:\n%s", when, b)
		}
	}

	wantPreviewRefusal(t, "no dry run", "abcd capture migrate", "capture", "migrate", "--apply")
	unmigrated("with no report")

	before := previewSnapshot(t, repo)
	if code, out := previewRealRun(t, "capture", "migrate"); code != 0 || !strings.Contains(out, "capture migrate --apply") {
		t.Fatalf("the report: exit %d, or it does not name the run it admits:\n%s", code, out)
	}
	previewSameTree(t, "capture migrate", before, previewSnapshot(t, repo))
	if n := len(previewReceipts(t, filepath.Join(repo, ".abcd", ".work.local", "dry-runs"))); n != 1 {
		t.Fatalf("the report left %d receipts, want 1", n)
	}

	writeRepoFile(t, repo, itdRel,
		"---\nid: itd-3\nslug: three\nspec_id: null\nkind: null\npromoted_from: iss-3\n---\n\n# Three, edited since the report\n")
	wantPreviewRefusal(t, itdRel, "abcd capture migrate", "capture", "migrate", "--apply")
	unmigrated("with a mismatched report")

	if code, out := previewRealRun(t, "capture", "migrate", "--json"); code != 0 {
		t.Fatalf("the report in JSON: exit %d\n%s", code, out)
	}
	if code, out := previewRealRun(t, "capture", "migrate", "--apply"); code != 0 || !strings.Contains(out, "applied") {
		t.Fatalf("--apply after its report: exit %d\n%s", code, out)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, issRel)); !strings.Contains(string(b), "\nrelated_intents: [itd-3]\n") {
		t.Fatalf("the issue was not migrated:\n%s", b)
	}
	wantPreviewRefusal(t, "no dry run", "abcd capture migrate", "capture", "migrate", "--apply")
}

// TestAReportOnlyRunKeysAsTheApplyItAdmits: on a verb whose dry run is its
// run without --apply, the two calls key alike and the real run named is the
// call with --apply; a --yes that names worktrees is part of the call, and is
// typed back once a name.
func TestAReportOnlyRunKeysAsTheApplyItAdmits(t *testing.T) {
	root := &cobra.Command{Use: "abcd"}
	sweepCmd := &cobra.Command{Use: "sweep", RunE: func(*cobra.Command, []string) error { return nil }}
	sweepCmd.Flags().Bool("apply", false, "")
	sweepCmd.Flags().Int("older-than", 7, "")
	pruneCmd := &cobra.Command{Use: "prune", RunE: func(*cobra.Command, []string) error { return nil }}
	pruneCmd.Flags().Bool("dry-run", false, "")
	pruneCmd.Flags().StringArray("yes", nil, "")
	root.AddCommand(sweepCmd, pruneCmd)

	if err := sweepCmd.ParseFlags([]string{"--older-than", "9"}); err != nil {
		t.Fatal(err)
	}
	dry := previewCall(sweepCmd, nil)
	if got, want := previewAgain(sweepCmd, nil), "abcd sweep --older-than 9 --apply"; got != want {
		t.Errorf("the report admits %q, want %q", got, want)
	}
	if got, want := previewDryRun(sweepCmd, nil), "abcd sweep --older-than 9"; got != want {
		t.Errorf("the dry run reads %q, want %q", got, want)
	}
	if err := sweepCmd.ParseFlags([]string{"--apply"}); err != nil {
		t.Fatal(err)
	}
	if real := previewCall(sweepCmd, nil); !slices.Equal(real.Args, dry.Args) || real.Command != dry.Command {
		t.Errorf("--apply keys as %+v, its report as %+v; they must be one call", real, dry)
	}

	if err := pruneCmd.ParseFlags([]string{"--yes", "idle", "--yes", "old one", "--dry-run"}); err != nil {
		t.Fatal(err)
	}
	if call := previewCall(pruneCmd, nil); len(call.Args) != 1 || !strings.HasPrefix(call.Args[0], "--yes=") {
		t.Errorf("prune's --yes names worktrees and must key the call: %+v", call)
	}
	if got, want := previewAgain(pruneCmd, nil), "abcd prune --yes idle --yes 'old one'"; got != want {
		t.Errorf("the prune admitted reads %q, want %q", got, want)
	}
}

// TestAhoyWorktreePruneStandsOnItsDryRun: prune with no dry run before it
// refuses and removes nothing; its dry run, which writes only its receipt,
// admits one prune; a worktree the prune would reclaim that the dry run did
// not name refuses the prune as mismatched, naming it.
func TestAhoyWorktreePruneStandsOnItsDryRun(t *testing.T) {
	repo := worktreeFixture(t)
	done := mergedLaneWorktree(t, repo, "done")
	standing := func(when, p string) {
		t.Helper()
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("%s: the refused prune removed %s: %v", when, p, err)
		}
	}

	wantPreviewRefusal(t, "no dry run", "abcd ahoy worktree prune <the same arguments> --dry-run", "ahoy", "worktree", "prune")
	standing("with no dry run", done)

	before := previewSnapshot(t, repo.Root())
	if code, out := previewRealRun(t, "ahoy", "worktree", "prune", "--dry-run"); code != 0 || !strings.Contains(out, "abcd ahoy worktree prune\n") {
		t.Fatalf("the dry run: exit %d, or it does not name the prune it admits:\n%s", code, out)
	}
	previewSameTree(t, "ahoy worktree prune --dry-run", before, previewSnapshot(t, repo.Root()))
	standing("after the dry run", done)

	more := mergedLaneWorktree(t, repo, "more")
	wantPreviewRefusal(t, "worktree more", "abcd ahoy worktree prune <the same arguments> --dry-run", "ahoy", "worktree", "prune")
	standing("with a mismatched dry run", done)
	standing("with a mismatched dry run", more)

	if code, out := previewRealRun(t, "ahoy", "worktree", "prune", "--dry-run", "--json"); code != 0 {
		t.Fatalf("the dry run in JSON: exit %d\n%s", code, out)
	}
	if code, out := previewRealRun(t, "ahoy", "worktree", "prune"); code != 0 || !strings.Contains(out, "reclaimed") {
		t.Fatalf("the prune after its dry run: exit %d\n%s", code, out)
	}
	for _, p := range []string{done, more} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("the prune after its dry run left %s", p)
		}
	}
}

// TestSweepApplyStandsOnItsDryRun: sweep --apply with no bare sweep before it
// refuses and clears nothing; the bare sweep, which writes only the fetch and
// its receipt, admits one --apply; an item the --apply would act on that the
// dry run did not list refuses it as mismatched, naming the item.
func TestSweepApplyStandsOnItsDryRun(t *testing.T) {
	repo, done := sweepFixture(t)
	standing := func(when string) {
		t.Helper()
		if _, err := os.Stat(done); err != nil {
			t.Fatalf("%s: the refused sweep removed the worktree: %v", when, err)
		}
		if _, err := gitutil.Run(repo.Root(), "rev-parse", "--verify", "refs/heads/loc"); err != nil {
			t.Fatalf("%s: the refused sweep deleted the branch: %v", when, err)
		}
	}

	wantPreviewRefusal(t, "no dry run", "abcd sweep", "sweep", "--apply")
	standing("with no dry run")

	if code, out := previewRealRun(t, "sweep"); code != 0 || !strings.Contains(out, "abcd sweep --apply\n") {
		t.Fatalf("the dry run: exit %d, or it does not name the --apply it admits:\n%s", code, out)
	}
	standing("after the dry run")

	// A second merged branch, as the fixture's loc is: one more the --apply
	// would delete, which the dry run did not list.
	repo.Git("switch", "-q", "-c", "loc2")
	repo.Git("commit", "-q", "--allow-empty", "-m", "work on loc2")
	repo.Git("switch", "-q", "main")
	repo.Git("merge", "-q", "--ff-only", "loc2")
	repo.Git("push", "-q", "origin", "main")
	wantPreviewRefusal(t, "branch loc2", "abcd sweep", "sweep", "--apply")
	standing("with a mismatched dry run")

	if code, out := previewRealRun(t, "sweep", "--json"); code != 0 {
		t.Fatalf("the dry run in JSON: exit %d\n%s", code, out)
	}
	if code, out := previewRealRun(t, "sweep", "--apply"); code != 0 {
		t.Fatalf("--apply after its dry run: exit %d\n%s", code, out)
	}
	if _, err := os.Stat(done); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("--apply after its dry run left the worktree: %v", err)
	}
	if _, err := gitutil.Run(repo.Root(), "rev-parse", "--verify", "refs/heads/loc"); err == nil {
		t.Error("--apply after its dry run left the branch")
	}
}

// TestReserveSweepApplyStandsOnItsDryRun: reserve --sweep --apply with no
// dry run before it refuses and deletes nothing on origin; reserve --sweep,
// which deletes nothing, admits one --apply; a spent branch the --apply would
// delete that the dry run did not list refuses it as mismatched, naming it.
func TestReserveSweepApplyStandsOnItsDryRun(t *testing.T) {
	w := newReserveWorld(t)
	dir := w.clone(t, "copy", "1234+octo@users.noreply.github.com")
	for _, args := range [][]string{
		{"reserve", "iss-7", "--footprint", "x.go"}, {"reserve", "iss-7", "--release"},
	} {
		if code, _, stderr := reserveRun(t, dir, args...); code != 0 {
			t.Fatalf("%v: %d %s", args, code, stderr)
		}
	}
	tip := w.remoteTip(t, "iss-7")
	sweepAt(t, time.Now().Add(8*24*time.Hour))

	wantPreviewRefusal(t, "no dry run", "abcd reserve --sweep", "reserve", "--sweep", "--apply")
	if w.remoteTip(t, "iss-7") != tip {
		t.Fatal("the refused --apply moved or deleted the branch")
	}

	if code, out := previewRealRun(t, "reserve", "--sweep"); code != 0 || !strings.Contains(out, "abcd reserve --sweep --apply\n") {
		t.Fatalf("the dry run: exit %d, or it does not name the --apply it admits:\n%s", code, out)
	}
	for _, args := range [][]string{
		{"reserve", "iss-8", "--footprint", "y.go"}, {"reserve", "iss-8", "--release"},
	} {
		if code, _, stderr := reserveRun(t, dir, args...); code != 0 {
			t.Fatalf("%v: %d %s", args, code, stderr)
		}
	}
	wantPreviewRefusal(t, "abcd-reserved/iss-8", "abcd reserve --sweep", "reserve", "--sweep", "--apply")
	if w.remoteTip(t, "iss-7") != tip || w.remoteTip(t, "iss-8") == "" {
		t.Fatal("the mismatched --apply deleted a branch")
	}

	if code, out := previewRealRun(t, "reserve", "--sweep", "--json"); code != 0 {
		t.Fatalf("the dry run in JSON: exit %d\n%s", code, out)
	}
	if code, out := previewRealRun(t, "reserve", "--sweep", "--apply"); code != 0 || !strings.Contains(out, "deleted") {
		t.Fatalf("--apply after its dry run: exit %d\n%s", code, out)
	}
	if w.remoteTip(t, "iss-7") != "" || w.remoteTip(t, "iss-8") != "" {
		t.Fatal("--apply after its dry run left a spent branch on origin")
	}
}

// previewChangeOnAdmit has fn run in the window after the gate admits a real
// run and before it acts, for the rest of t.
func previewChangeOnAdmit(t *testing.T, fn func()) {
	t.Helper()
	previewAdmitted = func(string) { fn() }
	t.Cleanup(func() { previewAdmitted = nil })
}

// TestAPruneReclaimsOnlyWhatItsDryRunListed: a worktree that becomes one to
// reclaim after the gate admitted the prune — merged in that window — is kept,
// naming the dry run, while the worktree the dry run listed is reclaimed.
func TestAPruneReclaimsOnlyWhatItsDryRunListed(t *testing.T) {
	repo := worktreeFixture(t)
	done := mergedLaneWorktree(t, repo, "done")
	wip := laneWorktree(t, repo, "wip")
	repo.Git("-C", wip, "commit", "-q", "--allow-empty", "-m", "work on wip")

	if code, out := previewRealRun(t, "ahoy", "worktree", "prune", "--dry-run"); code != 0 || !strings.Contains(out, "unmerged") {
		t.Fatalf("the dry run: exit %d, or it does not keep wip unmerged:\n%s", code, out)
	}
	previewChangeOnAdmit(t, func() { repo.Git("merge", "-q", "--ff-only", "wip") })
	code, out := previewRealRun(t, "ahoy", "worktree", "prune")
	if code != 0 {
		t.Fatalf("the prune after its dry run: exit %d\n%s", code, out)
	}
	if _, err := os.Stat(done); err == nil {
		t.Errorf("the prune left the worktree its dry run listed:\n%s", out)
	}
	if _, err := os.Stat(wip); err != nil {
		t.Fatalf("the prune reclaimed a worktree its dry run kept: %v\n%s", err, out)
	}
	if !strings.Contains(out, "not in the dry run") {
		t.Errorf("the prune does not say why it kept wip:\n%s", out)
	}
}

// TestAPruneKeepsAListedWorktreeJudgedOtherwise: the prune is bound to what
// its dry run judged, not to the name alone. A listed worktree that gains an
// ignored file after the gate admitted the prune — a file its removal would
// take unarchived, which the dry run never showed — is kept, naming the dry run.
func TestAPruneKeepsAListedWorktreeJudgedOtherwise(t *testing.T) {
	repo := worktreeFixture(t)
	done := mergedLaneWorktree(t, repo, "done")
	exclude := filepath.Join(repo.Root(), ".git", "info", "exclude")
	if err := os.MkdirAll(filepath.Dir(exclude), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exclude, []byte("build.out\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := previewRealRun(t, "ahoy", "worktree", "prune", "--dry-run"); code != 0 || !strings.Contains(out, "would reclaim") {
		t.Fatalf("the dry run: exit %d, or it does not list done:\n%s", code, out)
	}
	previewChangeOnAdmit(t, func() {
		if err := os.WriteFile(filepath.Join(done, "build.out"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	})
	_, out := previewRealRun(t, "ahoy", "worktree", "prune")
	if _, err := os.Stat(filepath.Join(done, "build.out")); err != nil {
		t.Fatalf("the prune reclaimed a listed worktree its dry run judged otherwise: %v\n%s", err, out)
	}
	if !strings.Contains(out, "dry run this prune stands on") {
		t.Errorf("the prune does not say the dry run did not show done so:\n%s", out)
	}
}

// TestAMigrateRewritesOnlyWhatItsReportListed: a record that comes to carry a
// retired key after the gate admitted --apply is a rewrite the report never
// showed, so the run refuses and writes nothing, the listed records included.
func TestAMigrateRewritesOnlyWhatItsReportListed(t *testing.T) {
	repo, issRel, _ := migrateRepo(t)
	const lateRel = ".abcd/work/issues/open/iss-5-five.md"
	if code, out := previewRealRun(t, "capture", "migrate"); code != 0 {
		t.Fatalf("the report: exit %d\n%s", code, out)
	}
	issBefore, _ := os.ReadFile(filepath.Join(repo, issRel))
	previewChangeOnAdmit(t, func() {
		writeRepoFile(t, repo, lateRel, driftIssueText("iss-5", "five", "promoted_to: itd-3\n"))
	})
	code, out := previewRealRun(t, "capture", "migrate", "--apply")
	if code != 2 || !strings.Contains(out, "dry-run/required") || !strings.Contains(out, "iss-5") {
		t.Fatalf("--apply over a record its report never listed: exit %d, want 2 naming iss-5\n%s", code, out)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, issRel)); string(b) != string(issBefore) {
		t.Errorf("--apply rewrote a listed record although the report no longer held:\n%s", b)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, lateRel)); !strings.Contains(string(b), "promoted_to: itd-3") {
		t.Errorf("--apply rewrote a record its report never listed:\n%s", b)
	}
}

// TestAMigrateHeldAnywhereRewritesNothing: a promote join written from one
// end only is completed as a pair, so when one end's rewrite changes after the
// gate admitted --apply, the whole rewrite is held: nothing is written, the
// run refuses, and each held record is named, so the join is never split.
func TestAMigrateHeldAnywhereRewritesNothing(t *testing.T) {
	repo := captureLedgerRepo(t)
	const issRel = ".abcd/work/issues/open/iss-3-three.md"
	const itdRel = ".abcd/development/intents/drafts/itd-3-three.md"
	writeRepoFile(t, repo, issRel, driftIssueText("iss-3", "three", "promoted_to: itd-3\n"))
	writeRepoFile(t, repo, itdRel, "---\nid: itd-3\nslug: three\nspec_id: null\nkind: null\n---\n\n# Three\n")
	if code, out := previewRealRun(t, "capture", "migrate"); code != 0 || !strings.Contains(out, "2 record(s) to rewrite") {
		t.Fatalf("the report: exit %d, want both ends of the join listed:\n%s", code, out)
	}
	issBefore, _ := os.ReadFile(filepath.Join(repo, issRel))
	previewChangeOnAdmit(t, func() {
		writeRepoFile(t, repo, itdRel, "---\nid: itd-3\nslug: three\nspec_id: null\nkind: null\nrelated_issues: [iss-9]\n---\n\n# Three\n")
	})
	code, out := previewRealRun(t, "capture", "migrate", "--apply")
	if code != 2 {
		t.Fatalf("--apply whose report no longer holds: exit %d, want 2\n%s", code, out)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, issRel)); string(b) != string(issBefore) {
		t.Errorf("--apply rewrote one end of a join whose other end it held:\n%s", b)
	}
	for _, id := range []string{"iss-3", "itd-3"} {
		if !strings.Contains(out, id) {
			t.Errorf("the refusal does not name %s:\n%s", id, out)
		}
	}
}
