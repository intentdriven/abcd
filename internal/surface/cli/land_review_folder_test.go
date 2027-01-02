package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/codextest"
	"github.com/intentdriven/abcd/internal/testsecret"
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
		"--max-cost":        {"--max-cost", "default"},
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
	// An empty or a false value names the flag all the same.
	for _, flag := range []string{"--project=false", "--model=", "--role=", "--effort="} {
		at := filepath.Join(t.TempDir(), "review")
		code, _, stderr := reserveRun(t, dir, "land", "review", "folder", "--out", at, flag)
		name, _, _ := strings.Cut(flag, "=")
		if code != 2 || !strings.Contains(stderr, name+" is not for the folder") {
			t.Errorf("%s: exit %d, stderr %q", flag, code, stderr)
		}
		if _, err := os.Lstat(at); err == nil {
			t.Errorf("%s: the folder was made", flag)
		}
	}
}

// A Codex project run whose folder left a file out says so in the terminal, as
// the folder command does.
func TestLandReviewCodexNamesALeftOutFile(t *testing.T) {
	dir, record := codexLandWorld(t)
	path := "sk-or-v1-" + testsecret.SyntheticHex(2701010210, 64) + ".txt"
	if err := os.WriteFile(filepath.Join(dir, path), []byte("a line the diff shows\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, dir, "add", "-A")
	gitCmd(t, dir, "commit", "-q", "-m", "one more file")
	codextest.Answered(t, record, codexShip(headOf(t, dir)))
	code, stdout, stderr := reserveRun(t, dir, "land", "review", "codex", "--project")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "left out: ") {
		t.Errorf("stdout %q names no file left out", stdout)
	}
	if strings.Contains(stdout, path) {
		t.Errorf("stdout shows the name as the head has it")
	}
}

// An interrupt or a termination while the folder is written leaves nothing of it.
func TestLandReviewFolderStopsOnASignal(t *testing.T) {
	for name, sig := range map[string]syscall.Signal{"interrupt": syscall.SIGINT, "termination": syscall.SIGTERM,
		"hangup": syscall.SIGHUP} {
		t.Run(name, func(t *testing.T) {
			dir, _ := codexLandWorld(t)
			git, err := exec.LookPath("git")
			if err != nil {
				t.Fatal(err)
			}
			at := filepath.Join(t.TempDir(), "review")
			bin := t.TempDir()
			reached, going := filepath.Join(t.TempDir(), "reached"), filepath.Join(t.TempDir(), "going")
			// git waits, once the folder to lay the files in is there, for the
			// signal to have been sent.
			script := "#!/bin/sh\nfor a in \"$@\"; do if [ \"$a\" = --batch ] && [ -d '" + at + "/project' ]; then echo > '" +
				reached + "'; while [ ! -e '" + going + "' ]; do /bin/sleep 0.02; done; fi; done\nexec '" + git + "' \"$@\"\n"
			if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			// The test's own catch keeps the signal from ending the test binary
			// where the command takes none.
			caught := make(chan os.Signal, 1)
			signal.Notify(caught, sig)
			defer signal.Stop(caught)
			done, sent := make(chan struct{}), make(chan struct{})
			go func() {
				defer close(sent)
				for {
					if _, err := os.Stat(reached); err == nil {
						if self, err := os.FindProcess(os.Getpid()); err == nil {
							_ = self.Signal(sig)
						}
						// The signal has arrived, and the command has time to end
						// git, before git is let go on.
						<-caught
						time.Sleep(500 * time.Millisecond)
						_ = os.WriteFile(going, nil, 0o600)
						return
					}
					select {
					case <-done:
						return
					case <-time.After(10 * time.Millisecond):
					}
				}
			}()
			code, _, stderr := reserveRun(t, dir, "land", "review", "folder", "--out", at)
			close(done)
			<-sent
			if code != 1 || !strings.Contains(stderr, "was stopped") || !strings.Contains(stderr, "was not kept") {
				t.Errorf("exit %d, stderr %q", code, stderr)
			}
			if _, err := os.Lstat(at); !os.IsNotExist(err) {
				t.Errorf("the folder was left: %v", err)
			}
		})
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
