package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	cliReport7 = "https://github.com/o/r/issues/7"
	cliReport9 = "https://github.com/o/r/pull/9"
)

// reportedCLIRepo is a capture ledger whose origin is o/r.
func reportedCLIRepo(t *testing.T) string {
	t.Helper()
	repo := captureLedgerRepo(t)
	runGitT(t, repo, "remote", "add", "origin", "https://github.com/o/r.git")
	return repo
}

// TestCaptureReportedInFlagAndVerb drives both front-door writes: the flag on a
// new issue, then the sub-verb on the open one (itd-2612251109551385).
func TestCaptureReportedInFlagAndVerb(t *testing.T) {
	repo := reportedCLIRepo(t)
	out, _, err := runCLISplit(t, "capture", "the parser drops a line", "--remedy", "keep it",
		"--reported-in", cliReport7, "--json")
	if err != nil {
		t.Fatalf("capture --reported-in: %v\n%s", err, out)
	}
	var made struct {
		ID         string   `json:"id"`
		Path       string   `json:"path"`
		ReportedIn []string `json:"reported_in"`
	}
	if err := json.Unmarshal([]byte(out), &made); err != nil {
		t.Fatalf("decode: %v\n%s", err, out)
	}
	if len(made.ReportedIn) != 1 || made.ReportedIn[0] != cliReport7 {
		t.Fatalf("reported_in = %v", made.ReportedIn)
	}

	out, _, err = runCLISplit(t, "capture", "reported", made.ID, cliReport9)
	if err != nil {
		t.Fatalf("capture reported: %v\n%s", err, out)
	}
	if !strings.Contains(out, made.ID+"  report address added") || !strings.Contains(out, cliReport7+", "+cliReport9) {
		t.Errorf("the render does not name what the record holds:\n%s", out)
	}
	raw, err := os.ReadFile(filepath.Join(repo, made.Path))
	if err != nil {
		t.Fatal(err)
	}
	if want := `reported_in: ["` + cliReport7 + `", "` + cliReport9 + `"]`; !strings.Contains(string(raw), want) {
		t.Errorf("the record lacks %s:\n%s", want, raw)
	}

	out, _, err = runCLISplit(t, "capture", "reported", made.ID, cliReport9)
	if err != nil || !strings.Contains(out, "nothing written") {
		t.Errorf("a held address: err %v\n%s", err, out)
	}
}

// TestCaptureReportedRefusalsNeverRepeatTheValue: exit 2 and nothing written,
// with the refused value in neither stream nor the error.
func TestCaptureReportedRefusalsNeverRepeatTheValue(t *testing.T) {
	repo := reportedCLIRepo(t)
	for name, args := range map[string][]string{
		"flag":          {"capture", "the parser drops a line", "--remedy", "keep it", "--reported-in", "jane@example.org"},
		"other repo":    {"capture", "the parser drops a line", "--remedy", "keep it", "--reported-in", "https://github.com/jane/r/issues/1"},
		"verb":          {"capture", "reported", "iss-1", "jane@example.org"},
		"swapped":       {"capture", "reported", "jane@example.org", "iss-1"},
		"json surfaces": {"capture", "reported", "iss-1", "https://jane@github.com/o/r/issues/1", "--json"},
	} {
		out, errOut, err := runCLISplit(t, args...)
		if code := exitCodeOf(err); code != 2 {
			t.Errorf("%s: exit %d (err %v), want 2", name, code, err)
			continue
		}
		if all := out + errOut + err.Error(); strings.Contains(all, "jane") {
			t.Errorf("%s: the refused value is repeated: %s", name, all)
		}
	}
	if n := ledgerIssueCount(t, repo); n != 0 {
		t.Fatalf("a refused capture wrote %d record(s)", n)
	}
}
