package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeReturnFile writes a reviewer's return with no findings and returns its
// path, outside the repository as a cut keeps it.
func writeReturnFile(t *testing.T, dir, name, judge string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	body := `{"schema_version":1,"judge_model":"` + judge + `","tier":"full","findings":[]}` + "\n"
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestLaunchReceiptsWritePassesTheReleaseGate is iss-2612130843500460 at the
// front door: the practice run composes both receipts and writes neither, the
// real run writes both, the release job's gate admits them once committed,
// and a second write refuses rather than replace them.
func TestLaunchReceiptsWritePassesTheReleaseGate(t *testing.T) {
	r, roll := receiptsRepo(t)
	dir := t.TempDir()
	docs := writeReturnFile(t, dir, "docs.json", "claude-opus-4-8")
	cross := writeReturnFile(t, dir, "cross.json", "claude-opus-4-8")
	call := []string{"launch", "receipts", "write",
		"--return-json", "docs-currency-reviewer=" + docs, "--return-json", "iss35-brief-surface-crosscheck=" + cross}

	out, err := shipIn(t, r, append(call, "--dry-run")...)
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("practice run exit = %d, want 0\n%s", code, out)
	}
	receiptsDir := filepath.Join(r.Root(), ".abcd", "work", "reviews", roll)
	for _, want := range []string{"would create .abcd/work/reviews/" + roll + "/docs-currency-reviewer.json",
		"iss35-brief-surface-crosscheck: PROMOTE, 0 finding(s)"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the practice run does not say %q:\n%s", want, out)
		}
	}
	if _, err := os.Stat(receiptsDir); !os.IsNotExist(err) {
		t.Fatalf("a practice run must write no receipt (stat: %v)", err)
	}

	out, err = shipIn(t, r, call...)
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("write exit = %d, want 0\n%s", code, out)
	}
	if !strings.Contains(string(out), "wrote 2 receipt(s)") {
		t.Errorf("the write does not report both receipts:\n%s", out)
	}
	if out, err := shipIn(t, r, call...); exitCodeOf(err) != 1 || !strings.Contains(string(out), "never replaces") {
		t.Errorf("a second write must refuse with exit 1, got %d\n%s", exitCodeOf(err), out)
	}
	r.Commit("receipts")
	if out, err := shipIn(t, r, "launch", "receipts"); exitCodeOf(err) != 0 {
		t.Fatalf("the release job's gate must admit the written receipts, exit %d\n%s", exitCodeOf(err), out)
	}
}

// TestLaunchReceiptsWriteRefusesAFloatingJudgeAndStdin refuses a return the
// gate would refuse, and a return it cannot read from a file, writing nothing.
func TestLaunchReceiptsWriteRefusesAFloatingJudgeAndStdin(t *testing.T) {
	r, roll := receiptsRepo(t)
	dir := t.TempDir()
	docs := writeReturnFile(t, dir, "docs.json", "claude-opus-4-8")
	cross := writeReturnFile(t, dir, "cross.json", "opus")
	call := []string{"launch", "receipts", "write",
		"--return-json", "docs-currency-reviewer=" + docs, "--return-json", "iss35-brief-surface-crosscheck=" + cross}
	if out, err := shipIn(t, r, call...); exitCodeOf(err) != 2 || !strings.Contains(err.Error(), "pinned") {
		t.Errorf("a floating judge must refuse with exit 2, got %d: %v\n%s", exitCodeOf(err), err, out)
	}
	if out, err := shipIn(t, r, "launch", "receipts", "write", "--return-json", "docs-currency-reviewer=-"); exitCodeOf(err) != 2 {
		t.Errorf("a return read from stdin must refuse with exit 2, got %d\n%s", exitCodeOf(err), out)
	}
	if _, err := os.Stat(filepath.Join(r.Root(), ".abcd", "work", "reviews", roll)); !os.IsNotExist(err) {
		t.Errorf("a refused write must write nothing (stat: %v)", err)
	}
}
