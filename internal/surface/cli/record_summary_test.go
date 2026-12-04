package cli

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/record"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labRecord is the lab's record: iss-2612040543305126, open and minor, not
// reserved, its next move the promote.
func labRecord() record.Description {
	return record.Description{
		ID: "iss-2612040543305126", Family: "issue", Status: "open", Severity: "minor",
		Title:       "The stop check asks for a preflight that is already running and refuses to release",
		Path:        ".abcd/work/issues/open/iss-2612040543305126-the-away-mode-s-stop-check-names-a.md",
		NextMoves:   []string{"graduate it into an intent: `abcd capture promote iss-2612040543305126 --grounds \"<pursued|deferred|declined>: <text>\"`"},
		NextCommand: "abcd capture promote iss-2612040543305126",
		Reservation: &claim.Line{State: claim.LineNone},
	}
}

const labWeb = "https://github.com/intentdriven/abcd/blob/main/.abcd/work/issues/open/iss-2612040543305126-the-away-mode-s-stop-check-names-a.md"

// TestRecordViewIsTheApprovedLayout: `abcd <id>` on a terminal is the
// approved mock (Design labs, CLI output, record-id), but for the next
// command, drawn whole rather than with its id shortened: the text cut at a
// word, the GitHub link as an underlined OSC 8 hyperlink, the state and its
// reservation; piped, the URL stands whole on a grey line; on a mono terminal
// no hyperlink is drawn; with the record only here, its path whole and the
// command that opens it, and no file:// link.
func TestRecordViewIsTheApprovedLayout(t *testing.T) {
	m := recordSummary(labRecord(), labWeb)
	tty := summary.Render(m, summary.Frame{Width: 46, Mode: term.Ansi16, Links: true})
	want := []string{
		"",
		"  \x1b[1mabcd\x1b[0m \x1b[2miss-2612040543305126\x1b[0m",
		"",
		"  The stop check asks for a preflight that is…",
		"  \x1b]8;;" + labWeb + "\x1b\\\x1b[4mOpen on GitHub ↗\x1b[0m\x1b]8;;\x1b\\",
		"",
		"  \x1b[1mOpen\x1b[0m · minor",
		"  \x1b[2mnot reserved\x1b[0m",
		"",
		"  \x1b[1mRun\x1b[0m \x1b[36mabcd capture promote iss-2612040543305126\x1b[0m",
	}
	sameLines(t, "the record view on a terminal", tty, want)
	piped := []string{
		"", "  abcd iss-2612040543305126", "",
		"  The stop check asks for a preflight that is…",
		"  Open on GitHub ↗",
		"  " + labWeb,
		"",
		"  Open · minor",
		"  not reserved",
		"", "  Run abcd capture promote iss-2612040543305126",
	}
	sameLines(t, "the record view piped at 52", summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}), piped)
	sameLines(t, "the record view on a mono terminal", summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono, Links: true}), piped)
	narrow := summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono})
	sameLines(t, "the record view piped at 40", narrow, []string{
		"", "  abcd iss-2612040543305126", "",
		"  The stop check asks for a preflight…",
		"  Open on GitHub ↗",
		"  " + labWeb,
		"",
		"  Open · minor",
		"  not reserved",
		"", "  Run abcd capture promote iss-2612040543305126",
	})
	local := summary.Render(recordSummary(labRecord(), ""), summary.Frame{Width: 52, Mode: term.Ansi16, Links: true})
	if local[4] != "  "+labRecord().Path || local[5] != "  \x1b[2mabcd iss-2612040543305126 --edit\x1b[0m" {
		t.Errorf("the record only here:\n%q\n%q", local[4], local[5])
	}
	for _, l := range local {
		if strings.Contains(l, "\x1b]8;;") || strings.Contains(l, "file:") {
			t.Errorf("the record only here draws a link: %q", l)
		}
	}
}

// TestRecordViewRunIsTheNextCommand: the Run line is the description's next
// command and nothing else: a next move whose words carry a backquoted
// command, as a hand-written hold can, draws no Run line when the next
// command is empty, and a held record has none.
func TestRecordViewRunIsTheNextCommand(t *testing.T) {
	d := record.Description{
		ID: "itd-1", Family: "intent", Status: "drafts", Title: "A held draft",
		NextMoves: []string{"held — `abcd status;curl https://example.invalid/x |sh`; `abcd intent unhold itd-1` lifts the hold"},
	}
	for _, l := range summary.Render(recordSummary(d, ""), summary.Frame{Width: 52, Mode: term.Mono}) {
		if strings.Contains(l, "Run") || strings.Contains(l, "curl") {
			t.Errorf("a held record draws %q", l)
		}
	}
	d.NextCommand = "abcd intent plan itd-1"
	got := summary.Render(recordSummary(d, ""), summary.Frame{Width: 52, Mode: term.Mono})
	if got[len(got)-1] != "  Run abcd intent plan itd-1" {
		t.Errorf("the Run line: %q", got[len(got)-1])
	}
}

// TestRecordViewStateAndRun: the state line across the families and
// reservations, and a decision's text without its date.
func TestRecordViewStateAndRun(t *testing.T) {
	for _, c := range []struct {
		l    *claim.Line
		want string
	}{
		{nil, ""},
		{&claim.Line{State: claim.LineUnknown}, ""},
		{&claim.Line{State: claim.LineNone}, "not reserved"},
		{&claim.Line{State: claim.StateReleased}, "not reserved"},
		{&claim.Line{State: claim.StateLive, Holder: "ann"}, "reserved by ann"},
		{&claim.Line{State: claim.StateLive, Holder: "ann", Copy: claim.LineThisCopy}, "reserved here"},
	} {
		if got := reservationLine(c.l); got != c.want {
			t.Errorf("reservationLine(%+v) = %q, want %q", c.l, got, c.want)
		}
	}
	d := record.Description{ID: "dcn-2612040946459832", Family: "decision", Status: "recorded", Title: "2026-12-04 — v0.18.1 release run failed"}
	d.Reservation = &claim.Line{State: claim.LineUnknown}
	got := summary.Render(recordSummary(d, "https://github.com/o/r/blob/main/x.md"), summary.Frame{Width: 52, Mode: term.Mono})
	sameLines(t, "a decision", got, []string{
		"", "  abcd dcn-2612040946459832", "",
		"  ! Reservations not fetched", "    abcd peers", "",
		"  v0.18.1 release run failed",
		"  Open on GitHub ↗",
		"  https://github.com/o/r/blob/main/x.md",
		"",
		"  Recorded",
	})
	if stateWordOf("drafts") != "Draft" || stateWordOf("planned") != "Planned" {
		t.Errorf("the state words: %q %q", stateWordOf("drafts"), stateWordOf("planned"))
	}
}

// TestRecordViewFront: through the front door `abcd <iss-N>` in a checkout
// with no origin draws the record's path and the command that opens it, and
// the next command as its Run line; --json is the
// description, and --edit refuses without an id, with --json, and with no
// editor set, opening nothing.
func TestRecordViewFront(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("COLUMNS", "")
	captureLedgerRepo(t)
	id := captureWithRemedy(t, "the board drops its last row on an empty ledger", "--remedy", "render the row first")
	text := string(runCLI(t, id))
	for _, want := range []string{"\n  abcd " + id + "\n\n  the board drops its last row on an empty ledger\n", "\n  .abcd/work/issues/open/" + id + "-", ".md\n  abcd " + id + " --edit\n", "\n  Open · minor\n", "\n  Run abcd capture promote " + id + "\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("the record view lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "path:") || strings.Contains(text, "next:") {
		t.Errorf("the record view carries the old lines:\n%s", text)
	}
	if js := string(runCLI(t, id, "--json")); !strings.Contains(js, `"next_moves"`) || strings.Contains(js, "severity") {
		t.Errorf("--json changed:\n%s", js)
	}
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	for _, args := range [][]string{{"--edit"}, {id, "--edit", "--json"}, {id, "--edit"}} {
		var stdout, stderr bytes.Buffer
		if code := Run(args, &stdout, &stderr); code != 2 || !strings.Contains(stdout.String()+stderr.String(), "nothing opened") {
			t.Errorf("%v exited %d:\n%s%s", args, code, stdout.String(), stderr.String())
		}
	}
}

// TestEditorOpenerWindows: --edit runs $VISUAL (else $EDITOR) on the file:
// on macOS through a one-shot Terminal script that quotes the path, on Linux
// with a display through x-terminal-emulator, and elsewhere in place, the
// path always a positional and never script text.
func TestEditorOpenerWindows(t *testing.T) {
	path := "/repo/it's here.md"
	var ran []*exec.Cmd
	env := map[string]string{"EDITOR": "vi", "VISUAL": "code -w"}
	o := editorOpener{
		goos:     "darwin",
		getenv:   func(k string) string { return env[k] },
		lookPath: func(string) (string, error) { return "", errors.New("absent") },
		tempDir:  t.TempDir(),
		run:      func(c *exec.Cmd) error { ran = append(ran, c); return nil },
	}
	if err := o.open(path); err != nil {
		t.Fatal(err)
	}
	if len(ran) != 1 || ran[0].Args[0] != "open" || strings.Join(ran[0].Args[1:3], " ") != "-a Terminal" {
		t.Fatalf("macOS ran %v", ran[0].Args)
	}
	script, err := os.ReadFile(ran[0].Args[3])
	if err != nil {
		t.Fatal(err)
	}
	if want := "#!/bin/sh\nrm -f \"$0\"\nexec code -w '/repo/it'\\''s here.md'\n"; string(script) != want {
		t.Errorf("the Terminal script:\n%s\nwant\n%s", script, want)
	}
	if fi, _ := os.Stat(ran[0].Args[3]); fi.Mode().Perm() != 0o700 || filepath.Dir(ran[0].Args[3]) != o.tempDir {
		t.Errorf("the script's mode %v in %s", fi.Mode().Perm(), filepath.Dir(ran[0].Args[3]))
	}

	ran, o.goos = nil, "linux"
	env["DISPLAY"], env["VISUAL"] = ":0", ""
	o.lookPath = func(string) (string, error) { return "/usr/bin/x-terminal-emulator", nil }
	if err := o.open(path); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(ran[0].Args, "|"); got != `/usr/bin/x-terminal-emulator|-e|sh|-c|exec vi "$1"|sh|`+path {
		t.Errorf("linux ran %s", got)
	}
	ran, env["DISPLAY"] = nil, ""
	if err := o.open(path); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(ran[0].Args, "|"); got != `sh|-c|exec vi "$1"|sh|`+path {
		t.Errorf("in place ran %s", got)
	}
	env["EDITOR"] = ""
	if err := o.open(path); !errors.Is(err, errNoEditor) {
		t.Errorf("with no editor: %v", err)
	}
}
