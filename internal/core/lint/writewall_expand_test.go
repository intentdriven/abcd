package lint_test

// What make makes of the preflight chain's recipe lines, which a test reading
// the Makefile's text cannot see: make ends a variable's value at a `#`, and
// reads `$` before the shell does. A copy of the Makefile is read in a temporary
// folder, under `make -n`, with stand-ins for the programs its `$(shell …)`
// parts and its lines start, so no stage, gate, proof or sandbox is started.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// recordingStandIn is a program that notes the words it was given.
const recordingStandIn = "#!/bin/sh\n{ printf '%s\\037' \"${0##*/}\" \"$@\"; echo; } >> \"$CALLS\"\n"

// standInCheckout is a folder holding the Makefile, what reading it reads, and
// a stand-in for each script and for go.
func standInCheckout(t *testing.T) string {
	t.Helper()
	root := filepath.Join("..", "..", "..")
	dir := t.TempDir()
	write := func(rel, body string) {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, rel := range []string{"Makefile", "go.mod", ".github/workflows/ci.yml"} {
		write(rel, readRepoFile(t, root, rel))
	}
	write("bin/go", recordingStandIn+"echo 1\n")
	write("scripts/preflight-receipt.sh", recordingStandIn+
		"case \"$1:${2:-}\" in\nstate:) echo '0123 clean' ;;\nclock:new) echo /nonexistent/clock ;;\nesac\n")
	write("scripts/records-only.sh", "#!/bin/sh\nexit 1\n")
	basename, err := exec.LookPath("basename")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(basename, filepath.Join(dir, "bin", "basename")); err != nil {
		t.Fatal(err)
	}
	return dir
}

// expandedCommands is each command `make -n` prints for target in dir, one that
// runs over several lines kept whole.
func expandedCommands(t *testing.T, dir, target string, settings ...string) []string {
	t.Helper()
	// The full rule, whatever the change: the records-only rule's line names
	// MAKE, which make runs even under -n.
	args := append([]string{"--no-print-directory", "-n", "PREFLIGHT_RECORDS_ONLY="}, settings...)
	cmd := exec.Command("make", append(args, target)...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + filepath.Join(dir, "bin") + ":/usr/bin:/bin", "HOME=" + dir, "CALLS=" + filepath.Join(dir, "calls")}
	var errOut strings.Builder
	cmd.Stderr = &errOut
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("make -n %s: %v\n%s", target, err, errOut.String())
	}
	var commands []string
	held := ""
	for _, line := range strings.Split(string(out), "\n") {
		held += line
		if strings.HasSuffix(line, `\`) {
			held += "\n"
			continue
		}
		if held != "" {
			commands = append(commands, held)
		}
		held = ""
	}
	return commands
}

// wordsGiven runs command in dir with nothing on PATH but the stand-ins, and
// returns the words each was given. clock is the run's clock, "" for none.
func wordsGiven(t *testing.T, dir, command, clock string) [][]string {
	t.Helper()
	calls := filepath.Join(dir, "calls")
	if err := os.WriteFile(calls, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/bin/sh", "-c", command)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + filepath.Join(dir, "bin"), "HOME=" + dir, "CALLS=" + calls}
	if clock != "" {
		cmd.Env = append(cmd.Env, "ABCD_PREFLIGHT_CLOCK="+clock)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s\n%s", err, out, command)
	}
	raw, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	var given [][]string
	for _, line := range strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n") {
		given = append(given, strings.Split(strings.TrimSuffix(line, "\x1f"), "\x1f"))
	}
	return given
}

// after is the word following flag in words.
func after(words []string, flag string) (string, bool) {
	for i := 0; i+1 < len(words); i++ {
		if words[i] == flag {
			return words[i+1], true
		}
	}
	return "", false
}

// TestEveryPreflightLineExpandsWholeAndNamesTheRunsRecord
// (iss-2612241040255608): every recipe line of the preflight chain reaches the
// shell as a whole command, and the proof, each test stage and the mint are each
// told this run's record, by its whole path or name, and none where no clock is
// named.
func TestEveryPreflightLineExpandsWholeAndNamesTheRunsRecord(t *testing.T) {
	const name = "1700000000-42"
	const record = ".abcd/.work.local/preflight-protection/" + name
	dir := standInCheckout(t)
	for _, settings := range [][]string{nil, {"UNPROTECTED=1", "PREFLIGHT_FRESH=1"}} {
		var commands []string
		for _, target := range []string{"preflight", "preflight-wall-tests", preflightStages} {
			commands = append(commands, expandedCommands(t, dir, target, settings...)...)
		}
		told := map[string]int{}
		for _, command := range commands {
			if out, err := exec.Command("/bin/sh", "-n", "-c", command).CombinedOutput(); err != nil {
				t.Errorf("make %v hands the shell no whole command: %v: %s\n%s", settings, err, out, command)
				continue
			}
			if !strings.Contains(command, "cmd/check-tests") && !strings.Contains(command, "cmd/write-proof") &&
				!strings.Contains(command, "preflight-receipt.sh mint ") {
				continue
			}
			// The folder of a checkout may hold a space.
			for _, clock := range []string{"/nonexistent/a checkout/.abcd/.work.local/preflight-clock/" + name, ""} {
				for _, words := range wordsGiven(t, dir, command, clock) {
					var kind, got, want string
					var ok bool
					switch line := strings.Join(words, " "); {
					case strings.HasPrefix(line, "go run ./cmd/write-proof "):
						kind, want = "proof", record
						got, ok = after(words, "-record")
					case strings.HasPrefix(line, "go run ./cmd/check-tests "):
						kind, want = "stage", record
						got, ok = after(words, "-protection-record")
					case strings.HasPrefix(line, "preflight-receipt.sh mint "):
						kind, want = "mint", name
						got, ok = after(words, "proof")
					default:
						continue
					}
					if clock == "" {
						want = ""
					} else {
						told[kind]++
					}
					if !ok || got != want {
						t.Errorf("with the clock %q the %s is told the record %q (%v), want %q: %q", clock, kind, got, ok, want, words)
					}
				}
			}
		}
		// Two unit lines and the race line.
		for kind, want := range map[string]int{"proof": 1, "stage": 3, "mint": 1} {
			if told[kind] != want {
				t.Errorf("make %v: the %s was told a record %d times, want %d", settings, kind, told[kind], want)
			}
		}
	}
}
