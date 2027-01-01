package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/codextest"
)

// `abcd land review folder` (itd-2612090324132384) from the command line: it
// writes the folder every reader is given and says where each part is.

func TestLandReviewFolderSaysWhatItWrote(t *testing.T) {
	dir, record := codexLandWorld(t)
	at := filepath.Join(t.TempDir(), "review")
	code, stdout, stderr := reserveRun(t, dir, "land", "review", "folder", "--out", at)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"land review folder: written for " + headOf(t, dir), "folder:", "task-code.md",
		"task-security.md", "redacted: 0 span(s)"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout %q lacks %q", stdout, want)
		}
	}
	for _, path := range []string{"project/change.txt", "task-code.md", "task-security.md"} {
		if _, err := os.Stat(filepath.Join(at, filepath.FromSlash(path))); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
	if got := codextest.Calls(record); len(got) != 0 {
		t.Errorf("codex was started: %q", got)
	}

	again := filepath.Join(t.TempDir(), "review")
	code, stdout, stderr = reserveRun(t, dir, "land", "review", "folder", "--out", again, "--json")
	if code != 0 {
		t.Fatalf("--json: exit %d, stderr %q", code, stderr)
	}
	var got struct {
		Path, Folder, Head, Base string
		Tasks                    []string
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("%v in %q", err, stdout)
	}
	if len(got.Folder) != 64 || got.Head != headOf(t, dir) || got.Base == "" || len(got.Tasks) != 2 || got.Path == "" {
		t.Errorf("--json gave %+v", got)
	}
}

func TestLandReviewFolderRefusesTheFlagsOfACall(t *testing.T) {
	dir, _ := codexLandWorld(t)
	for name, flags := range map[string][]string{
		"--first-byte-wait": {"--first-byte-wait", "1m"},
		"--model":           {"--model", "openai/gpt-5.1-codex"},
		"--role":            {"--role", "code"},
		"--effort":          {"--effort", "high"},
		"--project":         {"--project"},
	} {
		at := filepath.Join(t.TempDir(), "review")
		code, _, stderr := reserveRun(t, dir, append([]string{"land", "review", "folder", "--out", at}, flags...)...)
		if code != 2 || !strings.Contains(stderr, name) {
			t.Errorf("%s: exit %d, stderr %q", name, code, stderr)
		}
		if _, err := os.Lstat(at); err == nil {
			t.Errorf("%s: the folder was made", name)
		}
	}
}

// The help says what the folder holds, and that it is what codex reads too.
func TestLandReviewHelpSaysWhatTheFolderHolds(t *testing.T) {
	asJSON := false
	long := newLandReviewCommand(&asJSON).Long
	for _, want := range []string{"land review folder --out <dir>", "outside every checkout", "task-code.md",
		"task-security.md", "with the change in it", "digest", "Folder read:", "LEFT OUT OF THE PROJECT FOLDER"} {
		if !strings.Contains(long, want) {
			t.Errorf("land review --help does not say %q", want)
		}
	}
	if strings.Contains(long, "the project as it stood before the change") {
		t.Error("the help still says codex reads the project before the change")
	}
}
