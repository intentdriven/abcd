package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/reviewsheet"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// `abcd land` records a hand-run lane's review rounds on the review fact sheet
// (itd-2612181318193433, spc-2612181856357566 step 4).

// withSheetHome points the review sheets at a home of the test's own.
func withSheetHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	was := landing.SheetHome
	landing.SheetHome = func() (string, error) { return home, nil }
	t.Cleanup(func() { landing.SheetHome = was })
	return home
}

// sheetStoreFiles lists the files of every sheet the repository at dir has,
// round files first by name.
func sheetStoreFiles(t *testing.T, home, dir string) []string {
	t.Helper()
	root, err := gitutil.RootCommit(dir)
	if err != nil {
		t.Fatal(err)
	}
	store := abcdhome.Path(home, reviewsheet.StoreLeaf, root)
	var out []string
	_ = filepath.WalkDir(store, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() != "open.json" {
			out = append(out, p)
		}
		return nil
	})
	return out
}

// writeFindingReturn lays a return that cites two findings and states verdict.
func writeFindingReturn(t *testing.T, path, head, verdict string) {
	t.Helper()
	body := "Reviewed head: " + head[:9] + "\n\n# return\n\n## Findings\n\n- **change.txt:1** [major] the first\n- **change.txt:2** (minor) the second\n\n### Verdict\n\nHead: " + head + "\n" + verdict + "\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func receiptExists(dir, head string) bool {
	_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(landing.ReviewReceiptsRelDir), head))
	return err == nil
}

func TestLandRecordRoundWritesAFailingReturnToTheSheetAlone(t *testing.T) {
	dir, origin := landWorld(t)
	home := withSheetHome(t)
	head := strings.TrimSpace(gitCmd(t, dir, "rev-parse", "HEAD"))
	a := filepath.Join(t.TempDir(), "ruthless.md")
	writeFindingReturn(t, a, head, "FIX FIRST")
	code, stdout, stderr := reserveRun(t, dir, "land", "--record-round", a, "--reviewer", "ruthless:claude-opus-5-5",
		"--cause", "first", "--disposition", "change.txt:1=fixed", "--builder", "claude-sonnet-5-5", "--json")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	var got struct {
		Sheet   string `json:"sheet"`
		Round   string `json:"round"`
		Head    string `json:"head"`
		Cause   string `json:"cause"`
		Returns []struct {
			Role    string `json:"role"`
			Verdict string `json:"verdict"`
		} `json:"returns"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("%v in %q", err, stdout)
	}
	if got.Round != "h1" || got.Head != head || got.Cause != "first" || got.Sheet == "" || len(got.Returns) != 1 ||
		got.Returns[0].Role != "ruthless" || got.Returns[0].Verdict != "fail" {
		t.Fatalf("--json = %+v", got)
	}
	if receiptExists(dir, head) {
		t.Fatal("--record-round wrote a receipt the merge gate could read")
	}
	if files := sheetStoreFiles(t, home, dir); len(files) != 2 { // the round and the builder event
		t.Fatalf("sheet files = %v", files)
	}
	if strings.Contains(gitCmd(t, origin, "branch", "--list", "feat/x"), "feat/x") {
		t.Fatal("recording a round pushed the branch")
	}
}

func TestLandRecordRoundExitsOneOnAStoreItCannotWrite(t *testing.T) {
	dir, _ := landWorld(t)
	bad := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(bad, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	was := landing.SheetHome
	landing.SheetHome = func() (string, error) { return bad, nil }
	t.Cleanup(func() { landing.SheetHome = was })
	head := strings.TrimSpace(gitCmd(t, dir, "rev-parse", "HEAD"))
	a := filepath.Join(t.TempDir(), "ruthless.md")
	writeFindingReturn(t, a, head, "FIX FIRST")
	if code, _, stderr := reserveRun(t, dir, "land", "--record-round", a); code != 1 || !strings.Contains(stderr, "nothing was written") {
		t.Fatalf("exit %d, stderr %q; want 1 writing nothing", code, stderr)
	}
	// a process with no home for the store is the same
	landing.SheetHome = func() (string, error) { return "", nil }
	if code, _, stderr := reserveRun(t, dir, "land", "--record-round", a); code != 1 {
		t.Fatalf("no home: exit %d, stderr %q; want 1", code, stderr)
	}
}

func TestLandRecordRoundExitsTwoOnAReturnItCannotRead(t *testing.T) {
	dir, _ := landWorld(t)
	home := withSheetHome(t)
	head := strings.TrimSpace(gitCmd(t, dir, "rev-parse", "HEAD"))
	tmp := t.TempDir()
	noVerdict := filepath.Join(tmp, "a.md")
	if err := os.WriteFile(noVerdict, []byte("Head: "+head+"\nSHIP\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	noHead := filepath.Join(tmp, "b.md")
	if err := os.WriteFile(noHead, []byte("### Verdict\n\nSHIP\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{noVerdict, noHead, filepath.Join(tmp, "absent.md")} {
		if code, _, stderr := reserveRun(t, dir, "land", "--record-round", p); code != 2 || !strings.Contains(stderr, "nothing was written") {
			t.Fatalf("%s: exit %d, stderr %q; want 2 writing nothing", filepath.Base(p), code, stderr)
		}
	}
	if files := sheetStoreFiles(t, home, dir); len(files) != 0 {
		t.Fatalf("a refused call wrote %v", files)
	}
}

func TestLandRecordReviewWritesTheReceiptAndTheRoundInOneAct(t *testing.T) {
	dir, _ := landWorld(t)
	home := withSheetHome(t)
	if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(landing.TierRelDir)), 0o700); err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(gitCmd(t, dir, "rev-parse", "HEAD"))
	tmp := t.TempDir()
	a, b := filepath.Join(tmp, "ruthless.md"), filepath.Join(tmp, "security.md")
	writeFindingReturn(t, a, head, "SHIP")
	writeReturn(t, b, head, "APPROVE")
	code, stdout, stderr := reserveRun(t, dir, "land", "--record-review", a, "--record-review", b,
		"--reviewer", "ruthless:claude-opus-5-5", "--reviewer", "security:claude-opus-5-5", "--cause", "first", "--json")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	var got struct {
		Receipt string `json:"receipt"`
		Sheet   struct {
			Round   string `json:"round"`
			Cause   string `json:"cause"`
			Returns []struct {
				Verdict string `json:"verdict"`
			} `json:"returns"`
		} `json:"sheet"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("%v in %q", err, stdout)
	}
	if !receiptExists(dir, head) || got.Sheet.Round != "h1" || got.Sheet.Cause != "first" || len(got.Sheet.Returns) != 2 {
		t.Fatalf("--json = %+v; want the receipt and round h1 of two returns", got)
	}
	if files := sheetStoreFiles(t, home, dir); len(files) != 1 {
		t.Fatalf("sheet files = %v", files)
	}
}

func TestLandRecordReviewStillRefusesAFailingReturnAndWritesNothing(t *testing.T) {
	dir, _ := landWorld(t)
	home := withSheetHome(t)
	if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(landing.TierRelDir)), 0o700); err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(gitCmd(t, dir, "rev-parse", "HEAD"))
	tmp := t.TempDir()
	a, b := filepath.Join(tmp, "ruthless.md"), filepath.Join(tmp, "security.md")
	writeReturn(t, a, head, "SHIP")
	writeReturn(t, b, head, "FIX FIRST")
	if code, _, stderr := reserveRun(t, dir, "land", "--record-review", a, "--record-review", b); code != 2 {
		t.Fatalf("exit %d, stderr %q; want 2", code, stderr)
	}
	if receiptExists(dir, head) || len(sheetStoreFiles(t, home, dir)) != 0 {
		t.Fatal("a refused pair wrote a receipt or a round")
	}
}

func TestLandRecordingFlagsMisusedAreRefusedWritingNothing(t *testing.T) {
	dir, _ := landWorld(t)
	home := withSheetHome(t)
	if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(landing.TierRelDir)), 0o700); err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(gitCmd(t, dir, "rev-parse", "HEAD"))
	tmp := t.TempDir()
	a, b := filepath.Join(tmp, "ruthless.md"), filepath.Join(tmp, "security.md")
	writeFindingReturn(t, a, head, "SHIP")
	writeReturn(t, b, head, "APPROVE")
	cases := map[string][]string{
		"a recording flag with nothing to record": {"land", "--cause", "first"},
		"--reviewer with nothing to record":       {"land", "--reviewer", "ruthless:m"},
		"--new-sheet with nothing to record":      {"land", "--new-sheet"},
		"--record-round beside --record-review":   {"land", "--record-round", a, "--record-review", a, "--record-review", b},
		"--record-round with --no-push":           {"land", "--record-round", a, "--no-push"},
		"--record-round with --no-enqueue":        {"land", "--record-round", a, "--no-enqueue"},
		"--record-round with --approve":           {"land", "--record-round", a, "--approve"},
		"--record-round with --review-brief":      {"land", "--record-round", a, "--review-brief"},
		"--record-round with --state":             {"land", "--record-round", a, "--state"},
		"a recording flag with --state":           {"land", "--state", "--cause", "first"},
		"a recording flag with --review-brief":    {"land", "--review-brief", "--builder", "m"},
		"--rests-on beside --cause":               {"land", "--record-round", a, "--rests-on", head, "--cause", "first"},
		"--rests-on beside --cause, a pair":       {"land", "--record-review", a, "--record-review", b, "--rests-on", head, "--cause", "fix"},
		"a cause outside its set":                 {"land", "--record-round", a, "--cause", "delta"},
		"an empty cause":                          {"land", "--record-round", a, "--cause="},
		"a role outside its set":                  {"land", "--record-round", a, "--reviewer", "judge:m"},
		"a reviewer with no model":                {"land", "--record-round", a, "--reviewer", "ruthless"},
		"more --reviewer pairs than returns":      {"land", "--record-round", a, "--reviewer", "ruthless:m", "--reviewer", "security:m"},
		"a disposition outside its set":           {"land", "--record-round", a, "--disposition", "change.txt:1=struck"},
		"a disposition with no value":             {"land", "--record-round", a, "--disposition", "change.txt:1"},
		"a disposition matching no finding":       {"land", "--record-round", a, "--disposition", "change.txt:9=fixed"},
		"one location given two values":           {"land", "--record-round", a, "--disposition", "change.txt:1=fixed", "--disposition", "change.txt:1=left"},
		"a builder that is no model's name":       {"land", "--record-round", a, "--builder", "two words"},
		"the same return twice in one call":       {"land", "--record-round", a, "--record-round", a},
		"the same misuse beside a passing pair":   {"land", "--record-review", a, "--record-review", b, "--disposition", "change.txt:9=fixed"},
		"--rests-on alone":                        {"land", "--rests-on", head},
	}
	for name, args := range cases {
		if code, _, stderr := reserveRun(t, dir, args...); code != 2 {
			t.Errorf("%s: exit %d, stderr %q; want 2", name, code, stderr)
		}
	}
	if receiptExists(dir, head) || len(sheetStoreFiles(t, home, dir)) != 0 {
		t.Fatal("a refused call wrote a receipt or a round")
	}
}
