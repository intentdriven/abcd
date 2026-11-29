package cli

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/dryrun/receipt"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// previewgate_test.go — iss-2611281623098395, step 1: every verb that moves,
// rewrites or deletes a record or a transcript and had no preview takes
// --dry-run, which reports exactly what the real run would do and changes
// nothing; and the real run refuses unless a dry run of the same call over the
// same state ran within the bound, consuming the receipt that dry run wrote.

// previewStoreDirs are the receipt stores, the one thing a dry run writes. A
// snapshot of the tree a dry run must leave as it was leaves them out.
var previewStoreDirs = []string{receipt.LocalRelDir, abcdhome.Rel(receipt.HomeLeaf)}

// previewSnapshot reads every file and directory under each root, keyed by its
// path, with .git and the receipt stores left out.
func previewSnapshot(t *testing.T, roots ...string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, root := range roots {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, p)
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				if d.Name() == ".git" {
					return fs.SkipDir
				}
				for _, s := range previewStoreDirs {
					if rel == s || strings.HasSuffix(rel, "/"+s) {
						return fs.SkipDir
					}
				}
				// A directory on the way to a store is made to hold the
				// receipt; a file in it is still compared.
				for _, s := range previewStoreDirs {
					if strings.HasPrefix(s, rel+"/") {
						return nil
					}
				}
				out[root+"|"+rel+"/"] = ""
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			out[root+"|"+rel] = string(b)
			return nil
		})
		if err != nil {
			t.Fatalf("snapshot %s: %v", root, err)
		}
	}
	return out
}

// previewSameTree fails t for every path whose bytes differ between before and after.
func previewSameTree(t *testing.T, what string, before, after map[string]string) {
	t.Helper()
	for k, v := range before {
		if got, ok := after[k]; !ok {
			t.Errorf("%s removed %s", what, k)
		} else if got != v {
			t.Errorf("%s changed %s", what, k)
		}
	}
	for k := range after {
		if _, ok := before[k]; !ok {
			t.Errorf("%s created %s", what, k)
		}
	}
}

// plannedWrite is one entry of a dry run's would_write.
type plannedWrite struct {
	Path   string `json:"path"`
	Action string `json:"action"`
	Bytes  int    `json:"bytes"`
	From   string `json:"from"`
}

// dryRunEnvelope is the part of a dry run's --json these tests read.
type dryRunEnvelope struct {
	DryRun     bool           `json:"dry_run"`
	WouldWrite []plannedWrite `json:"would_write"`
	WouldDo    []struct {
		Effect string `json:"effect"`
		Target string `json:"target"`
	} `json:"would_do"`
}

// previewJSON runs args with --dry-run --json and decodes the envelope.
func previewJSON(t *testing.T, args ...string) dryRunEnvelope {
	t.Helper()
	var stdout, stderr strings.Builder
	code := Run(append(append([]string{}, args...), "--dry-run", "--json"), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("%v --dry-run: exit %d\n%s%s", args, code, stdout.String(), stderr.String())
	}
	var env dryRunEnvelope
	if err := json.Unmarshal([]byte(stdout.String()), &env); err != nil {
		t.Fatalf("%v --dry-run --json is not one JSON document: %v\n%s", args, err, stdout.String())
	}
	if !env.DryRun {
		t.Fatalf("%v --dry-run --json carries no \"dry_run\": true:\n%s", args, stdout.String())
	}
	return env
}

// previewRealRun runs args through the front door as typed, with no dry run before it.
func previewRealRun(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var stdout, stderr strings.Builder
	code := Run(args, &stdout, &stderr)
	return code, stdout.String() + stderr.String()
}

// planned finds the entry of env acting on path with action, or fails t.
func previewPlanned(t *testing.T, env dryRunEnvelope, action, path string) plannedWrite {
	t.Helper()
	for _, w := range env.WouldWrite {
		if w.Action == action && w.Path == path {
			return w
		}
	}
	t.Fatalf("the dry run plans no %s of %s; it plans %+v", action, path, env.WouldWrite)
	return plannedWrite{}
}

// previewHoldsToPlan fails t unless the tree under base is what env said the real
// run would leave: every path a write lands on exists at the size its last
// entry names, every path a move leaves or a delete removes is gone. A path in
// ~/ form is read under home.
func previewHoldsToPlan(t *testing.T, env dryRunEnvelope, base, home string) {
	t.Helper()
	abs := func(p string) string {
		if rest, ok := strings.CutPrefix(p, "~/"); ok {
			return filepath.Join(home, filepath.FromSlash(rest))
		}
		return filepath.Join(base, filepath.FromSlash(p))
	}
	last := map[string]plannedWrite{}
	gone := map[string]bool{}
	for _, w := range env.WouldWrite {
		last[w.Path] = w
		delete(gone, w.Path)
		if w.Action == "move" {
			gone[w.From] = true
			delete(last, w.From)
		}
	}
	for p, w := range last {
		fi, err := os.Stat(abs(p))
		if w.Action == "delete" {
			if err == nil {
				t.Errorf("the dry run said the real run deletes %s, and it is still there", p)
			}
			continue
		}
		if err != nil {
			t.Errorf("the dry run said the real run writes %s, and it is not there: %v", p, err)
			continue
		}
		if w.Bytes > 0 && fi.Size() != int64(w.Bytes) {
			t.Errorf("the dry run said %s would be %d bytes, and the real run wrote %d", p, w.Bytes, fi.Size())
		}
	}
	for p := range gone {
		if _, err := os.Stat(abs(p)); err == nil {
			t.Errorf("the dry run said the real run moves %s away, and it is still there", p)
		}
	}
}

// captureWithLink files one issue and an ADR linking it, and returns the
// issue's id and repo-relative path and the ADR's path.
func captureWithLink(t *testing.T, repo string) (id, path, adr string) {
	t.Helper()
	capOut := runCLI(t, "capture", "an issue a decision links to", "--json")
	var minted struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	}
	if err := json.Unmarshal(capOut, &minted); err != nil || minted.ID == "" {
		t.Fatalf("capture envelope unreadable: %v\n%s", err, capOut)
	}
	adr = ".abcd/development/decisions/adrs/0001-x.md"
	writeRepoFile(t, repo, adr, "# x\n\n[it](../../../work/issues/open/"+filepath.Base(minted.Path)+")\n")
	return minted.ID, minted.Path, adr
}

// specCloseRepo is a checkout holding one planned intent, its open spec, and a
// plan linking the intent.
func specCloseRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	gitInitAt(t, repo)
	t.Chdir(repo)
	t.Setenv("HOME", t.TempDir())
	writeRepoFile(t, repo, cliPlanned+"/itd-10-alpha.md",
		"---\nid: itd-10\nslug: alpha\nspec_id: spc-1\nkind: standalone\nimpact: fix\n---\n# alpha\n\n## Acceptance Criteria\n\n- ok\n")
	writeRepoFile(t, repo, cliSpecsOpen+"/spc-1-alpha.md",
		"---\nid: spc-1\nslug: alpha\nintent: itd-10\n---\n# alpha\n")
	writeRepoFile(t, repo, ".abcd/development/plans/p.md",
		"# p\n\n[itd-10](../intents/planned/itd-10-alpha.md)\n")
	return repo
}

func TestCaptureResolveDryRunChangesNothingAndSaysWhatTheRunDoes(t *testing.T) {
	repo := captureLedgerRepo(t)
	id, path, adr := captureWithLink(t, repo)
	args := []string{"capture", "resolve", id, "fixed by the parser change", "--impact", "fix", "--grounds", cliGrounds}

	before := previewSnapshot(t, repo)
	env := previewJSON(t, args...)
	previewSameTree(t, "capture resolve --dry-run", before, previewSnapshot(t, repo))

	dst := strings.Replace(path, "/open/", "/resolved/", 1)
	if mv := previewPlanned(t, env, "move", dst); mv.From != path || mv.Bytes == 0 {
		t.Errorf("the planned move = %+v, want from %s with its size", mv, path)
	}
	previewPlanned(t, env, "replace", adr)

	if code, out := previewRealRun(t, append(args, "--json")...); code != 0 {
		t.Fatalf("the real run after the dry run: exit %d\n%s", code, out)
	}
	previewHoldsToPlan(t, env, repo, "")
}

func TestCaptureWontfixDryRunChangesNothingAndSaysWhatTheRunDoes(t *testing.T) {
	repo := captureLedgerRepo(t)
	id, path, adr := captureWithLink(t, repo)
	args := []string{"capture", "wontfix", id, "the parser is being replaced"}

	before := previewSnapshot(t, repo)
	env := previewJSON(t, args...)
	previewSameTree(t, "capture wontfix --dry-run", before, previewSnapshot(t, repo))

	dst := strings.Replace(path, "/open/", "/wontfix/", 1)
	if mv := previewPlanned(t, env, "move", dst); mv.From != path {
		t.Errorf("the planned move = %+v, want from %s", mv, path)
	}
	previewPlanned(t, env, "replace", adr)

	if code, out := previewRealRun(t, append(args, "--json")...); code != 0 {
		t.Fatalf("the real run after the dry run: exit %d\n%s", code, out)
	}
	previewHoldsToPlan(t, env, repo, "")
}

func TestSpecCloseDryRunChangesNothingAndNamesTheCloseHook(t *testing.T) {
	repo := specCloseRepo(t)
	before := previewSnapshot(t, repo)
	env := previewJSON(t, "spec", "close", "spc-1")
	previewSameTree(t, "spec close --dry-run", before, previewSnapshot(t, repo))

	// The close-hook: the intent the close ships moves with the spec.
	if mv := previewPlanned(t, env, "move", ".abcd/development/intents/shipped/itd-10-alpha.md"); mv.From != cliPlanned+"/itd-10-alpha.md" {
		t.Errorf("the planned intent move = %+v", mv)
	}
	if mv := previewPlanned(t, env, "move", ".abcd/development/specs/closed/spc-1-alpha.md"); mv.From != cliSpecsOpen+"/spc-1-alpha.md" {
		t.Errorf("the planned spec move = %+v", mv)
	}
	previewPlanned(t, env, "replace", ".abcd/development/plans/p.md")
	request := false
	for _, w := range env.WouldWrite {
		request = request || regexp.MustCompile(`^\.abcd/\.work\.local/reviews/rcp-[0-9a-f]{12}\.request\.md$`).MatchString(w.Path)
	}
	if !request {
		t.Errorf("the dry run does not name the review request the close writes: %+v", env.WouldWrite)
	}

	if code, out := previewRealRun(t, "spec", "close", "spc-1", "--json"); code != 0 {
		t.Fatalf("the real run after the dry run: exit %d\n%s", code, out)
	}
	previewHoldsToPlan(t, env, repo, "")
}

func TestHistoryDiscardDryRunChangesNothingAndNamesWhatGoes(t *testing.T) {
	repo, rootSHA := sessionEndRepo(t)
	t.Chdir(repo)
	home := os.Getenv("HOME")
	staged := stageRaw(t, repo, rootSHA, "sess-discard", "raw bytes\n")
	name := filepath.Base(staged)
	// Any first abcd command lays the home's own .gitignore once, and a
	// history read provisions the store; run one, so the snapshot is the
	// state a person's dry run meets.
	if code, out := previewRealRun(t, "history", "staged", "--json"); code != 0 {
		t.Fatalf("history staged: exit %d\n%s", code, out)
	}

	before := previewSnapshot(t, repo, home)
	// The dry run deletes nothing, so it needs no --yes.
	env := previewJSON(t, "history", "discard", name)
	previewSameTree(t, "history discard --dry-run", before, previewSnapshot(t, repo, home))
	previewPlanned(t, env, "delete", fsutil.RedactHome(staged))

	if code, out := previewRealRun(t, "history", "discard", name, "--yes", "--json"); code != 0 {
		t.Fatalf("the real run after the dry run: exit %d\n%s", code, out)
	}
	previewHoldsToPlan(t, env, repo, home)
}

// previewReceipts lists the receipts in the store under dir.
func previewReceipts(t *testing.T, dir string) []string {
	t.Helper()
	got, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// previewBackdate rewrites every receipt under dir as written d ago.
func previewBackdate(t *testing.T, dir string, d time.Duration) {
	t.Helper()
	for _, p := range previewReceipts(t, dir) {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(b, &doc); err != nil {
			t.Fatalf("receipt %s is not JSON: %v", p, err)
		}
		doc["at"] = time.Now().Add(-d).UTC().Format(time.RFC3339Nano)
		out, _ := json.Marshal(doc)
		if err := os.WriteFile(p, out, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// wantDryRunRefusal fails t unless args, run for real, refuse with the gate's
// code at exit 2, naming the dry run, and saying why in words matching why.
func wantDryRunRefusal(t *testing.T, why string, args ...string) {
	t.Helper()
	code, env, out := codedRefusal(t, args...)
	if code != 2 || env.Code != "dry-run/required" {
		t.Fatalf("%v without a matching dry run: exit %d code %q, want exit 2 dry-run/required\n%s", args, code, env.Code, out)
	}
	if !strings.Contains(env.Error, "--dry-run") {
		t.Errorf("the refusal does not name the dry run to run:\n%s", env.Error)
	}
	if !regexp.MustCompile(why).MatchString(env.Error) {
		t.Errorf("the refusal does not say %q:\n%s", why, env.Error)
	}
}

// TestTheRealRunADryRunNamesKeepsAFalseBooleanInOneWord: the command a dry
// run says it admits is typed back as given, so a boolean set false keeps its
// value in the same word (`--flag=false`); a separate `false` would be read as
// a positional argument and name another call.
func TestTheRealRunADryRunNamesKeepsAFalseBooleanInOneWord(t *testing.T) {
	root := &cobra.Command{Use: "abcd"}
	cmd := &cobra.Command{Use: "close", RunE: func(*cobra.Command, []string) error { return nil }}
	cmd.Flags().Bool("relink", true, "")
	cmd.Flags().Bool("force", false, "")
	cmd.Flags().Bool("dry-run", false, "")
	root.AddCommand(cmd)
	if err := cmd.ParseFlags([]string{"--relink=false", "--force", "--dry-run"}); err != nil {
		t.Fatal(err)
	}
	got := previewAgain(cmd, []string{"spc-1"})
	if want := "abcd close spc-1 --force --relink=false"; got != want {
		t.Errorf("the real run reads %q, want %q", got, want)
	}
}

// TestEmbargoTriageDryRunChangesNothingAndTheRunNeedsIt: a verdict the person
// types moves the private record to the store's wontfix/ and drafts its
// closing text, so it is gated like the other four: the real run refuses with
// no dry run, the dry run names the move, the draft and the state and changes
// nothing in the checkout or the home (the store lives there), and the real
// run after it does what it named. The verdict stays the person's.
func TestEmbargoTriageDryRunChangesNothingAndTheRunNeedsIt(t *testing.T) {
	r := embargoSurfaceRepo(t)
	seedEmbargo(t)
	home := os.Getenv("HOME")
	args := []string{"embargo", "triage", surfaceGHSA, "not-a-vulnerability", "--by", "Alice",
		"--reason", "the behaviour is documented"}
	wantDryRunRefusal(t, `no dry run`, args...)

	before := previewSnapshot(t, r.Root(), home)
	env := previewJSON(t, args...)
	previewSameTree(t, "embargo triage --dry-run", before, previewSnapshot(t, r.Root(), home))
	moved := false
	for _, w := range env.WouldWrite {
		moved = moved || (w.Action == "move" && strings.Contains(w.Path, "/wontfix/") && strings.Contains(w.From, "/open/"))
	}
	if !moved {
		t.Errorf("the dry run does not name the private record's move to wontfix/: %+v", env.WouldWrite)
	}
	if n := len(previewReceipts(t, abcdhome.Path(home, receipt.HomeLeaf))); n != 1 {
		t.Fatalf("the triage dry run left %d receipts in abcd's home, want 1", n)
	}

	if code, out := previewRealRun(t, append(slices.Clone(args), "--json")...); code != 0 {
		t.Fatalf("the triage after its dry run: exit %d\n%s", code, out)
	}
	previewHoldsToPlan(t, env, r.Root(), home)
}

func TestADestructiveRunRefusesWithoutAMatchingFreshDryRun(t *testing.T) {
	repo := captureLedgerRepo(t)
	id, path, adr := captureWithLink(t, repo)
	args := []string{"capture", "resolve", id, "fixed by the parser change", "--impact", "fix", "--grounds", cliGrounds}
	store := filepath.Join(repo, ".abcd", ".work.local", "dry-runs")
	stillOpen := func(when string) {
		t.Helper()
		if _, err := os.Stat(filepath.Join(repo, path)); err != nil {
			t.Fatalf("%s: the refused run moved the record: %v", when, err)
		}
	}

	wantDryRunRefusal(t, `no dry run`, args...)
	stillOpen("with no dry run")

	previewJSON(t, args...)
	if n := len(previewReceipts(t, store)); n != 1 {
		t.Fatalf("the dry run left %d receipts in the local tier, want 1", n)
	}
	previewBackdate(t, store, 31*time.Minute)
	wantDryRunRefusal(t, `older than`, args...)
	stillOpen("with a stale dry run")

	previewJSON(t, args...)
	// Another call is not this one: a dry run of different arguments vouches
	// for nothing here.
	wantDryRunRefusal(t, `no dry run`, "capture", "resolve", id, "another note", "--impact", "fix", "--grounds", cliGrounds)
	// The state the dry run read moves under it: the plan it showed is no
	// longer the run that would happen.
	writeRepoFile(t, repo, adr, "# x\n\nedited since the dry run\n\n[it](../../../work/issues/open/"+filepath.Base(path)+")\n")
	wantDryRunRefusal(t, `changed since`, args...)
	stillOpen("with a mismatched dry run")

	previewJSON(t, args...)
	if code, out := previewRealRun(t, append(args, "--json")...); code != 0 {
		t.Fatalf("the real run after a matching dry run: exit %d\n%s", code, out)
	}
	if n := len(previewReceipts(t, store)); n != 0 {
		t.Errorf("the real run left %d receipts; it consumes the one it ran on", n)
	}
}

func TestSpecCloseAndHistoryDiscardAreGatedToo(t *testing.T) {
	t.Run("spec close", func(t *testing.T) {
		repo := specCloseRepo(t)
		wantDryRunRefusal(t, `no dry run`, "spec", "close", "spc-1")
		if _, err := os.Stat(filepath.Join(repo, cliSpecsOpen, "spc-1-alpha.md")); err != nil {
			t.Fatalf("the refused close moved the spec: %v", err)
		}
		previewJSON(t, "spec", "close", "spc-1")
		if code, out := previewRealRun(t, "spec", "close", "spc-1", "--json"); code != 0 {
			t.Fatalf("the close after its dry run: exit %d\n%s", code, out)
		}
	})
	t.Run("history discard --root-sha", func(t *testing.T) {
		repo, _ := sessionEndRepo(t)
		t.Chdir(repo)
		home := os.Getenv("HOME")
		const goneSHA = "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
		gone := filepath.Join(t.TempDir(), "deleted-checkout")
		if err := os.MkdirAll(gone, 0o755); err != nil {
			t.Fatal(err)
		}
		staged := stageRaw(t, gone, goneSHA, "sess-orphan", "raw transcript text\n")
		name := filepath.Base(staged)
		wantDryRunRefusal(t, `no dry run`, "history", "discard", "--root-sha", goneSHA, name, "--yes")
		previewJSON(t, "history", "discard", "--root-sha", goneSHA, name)
		// A verb that acts on no checkout keeps its receipt in abcd's home.
		if n := len(previewReceipts(t, abcdhome.Path(home, receipt.HomeLeaf))); n != 1 {
			t.Fatalf("the --root-sha dry run left %d receipts in abcd's home, want 1", n)
		}
		if code, out := previewRealRun(t, "history", "discard", "--root-sha", goneSHA, name, "--yes", "--json"); code != 0 {
			t.Fatalf("the discard after its dry run: exit %d\n%s", code, out)
		}
		if _, err := os.Stat(staged); err == nil {
			t.Error("the discard after its dry run left the transcript in place")
		}
	})
}
