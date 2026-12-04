package cli

// record_open.go is `abcd <id> --edit`: the record view's local link, which
// opens the record's file in the person's own editor ($VISUAL, else $EDITOR)
// in a new terminal window. On macOS that window is Terminal's, given a
// one-shot script through `open -a Terminal`; on Linux it is
// x-terminal-emulator's, when there is a display and the alternative is
// installed; anywhere else the editor runs in place, on this terminal. The
// editor's value is run by sh, as git runs core.editor, so a value carrying
// arguments ("code -w") works; the path is quoted.

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// editorOpener is what opening a file in the editor needs from the system:
// the platform, the environment, where a program is on PATH, a directory for
// the one-shot script, and how a command is run. Tests replace all of them.
type editorOpener struct {
	goos     string
	getenv   func(string) string
	lookPath func(string) (string, error)
	tempDir  string
	run      func(*exec.Cmd) error
}

// systemOpener is the editorOpener of the running system.
func systemOpener() editorOpener {
	return editorOpener{goos: runtime.GOOS, getenv: os.Getenv, lookPath: exec.LookPath, tempDir: os.TempDir(), run: func(c *exec.Cmd) error {
		c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
		return c.Run()
	}}
}

// errNoEditor is the refusal of an --edit with neither VISUAL nor EDITOR set.
var errNoEditor = errors.New("--edit runs $VISUAL or $EDITOR, and neither is set; set one (nothing opened)")

// shellQuote is s as one sh word, single-quoted.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// open opens path in the editor, in a new terminal window where the platform
// has one to ask for, else in place.
func (o editorOpener) open(path string) error {
	editor := strings.TrimSpace(o.getenv("VISUAL"))
	if editor == "" {
		editor = strings.TrimSpace(o.getenv("EDITOR"))
	}
	if editor == "" {
		return errNoEditor
	}
	// The editor's value is the person's own, run by sh as git runs it; the
	// path reaches sh as a positional, never as script text.
	script := "exec " + editor + ` "$1"`
	switch {
	case o.goos == "darwin":
		return o.openInTerminalApp(editor, path)
	case o.goos == "linux" && (o.getenv("DISPLAY") != "" || o.getenv("WAYLAND_DISPLAY") != ""):
		if term, err := o.lookPath("x-terminal-emulator"); err == nil {
			return o.run(exec.Command(term, "-e", "sh", "-c", script, "sh", path))
		}
	}
	return o.run(exec.Command("sh", "-c", script, "sh", path))
}

// openInTerminalApp opens a new Terminal window running the editor on path:
// `open -a Terminal` runs an executable file it is given in a new window, so
// the editor's command is written to a one-shot script, private to this
// account, which removes itself as it starts.
func (o editorOpener) openInTerminalApp(editor, path string) error {
	f, err := os.CreateTemp(o.tempDir, "abcd-edit-*.command")
	if err != nil {
		return fmt.Errorf("--edit could not write the script that opens the editor: %w", err)
	}
	body := "#!/bin/sh\nrm -f \"$0\"\nexec " + editor + " " + shellQuote(path) + "\n"
	_, werr := f.WriteString(body)
	cerr := f.Close()
	if err := errors.Join(werr, cerr, os.Chmod(f.Name(), 0o700)); err != nil {
		_ = os.Remove(f.Name())
		return fmt.Errorf("--edit could not write the script that opens the editor: %w", err)
	}
	if err := o.run(exec.Command("open", "-a", "Terminal", f.Name())); err != nil {
		_ = os.Remove(f.Name())
		return fmt.Errorf("--edit could not open a Terminal window: %w", err)
	}
	return nil
}
