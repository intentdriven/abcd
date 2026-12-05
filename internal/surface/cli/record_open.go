package cli

// record_open.go is `abcd <id> --edit`: the record view's local link, which
// opens the record's file. At a terminal of its own (stdin and stdout both
// terminals) it runs the person's editor ($VISUAL, else $EDITOR) in place,
// on that terminal; the editor's value is run by sh, as git runs
// core.editor, so a value carrying arguments ("code -w") works, and the path
// reaches sh as a positional, never as script text. Without a terminal it
// hands the file to the system's own handler for text files: `open -t` on
// macOS, `xdg-open` on Linux with a display. That branch runs nothing taken
// from the environment and writes no file; anywhere else it refuses.

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/intentdriven/abcd/internal/term"
)

// editorOpener is what opening a file needs from the system: the platform,
// the environment, whether this process has a terminal of its own, and how
// a command is run. Tests replace all of them.
type editorOpener struct {
	goos     string
	getenv   func(string) string
	terminal bool
	run      func(*exec.Cmd) error
}

// systemOpener is the editorOpener of the running system.
func systemOpener() editorOpener {
	return editorOpener{
		goos:     runtime.GOOS,
		getenv:   os.Getenv,
		terminal: term.IsTerminal(os.Stdin) && term.IsTerminal(os.Stdout),
		run: func(c *exec.Cmd) error {
			c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
			return c.Run()
		},
	}
}

// recordOpener is the opener --edit uses; a test replaces it so no editor or
// file handler runs.
var recordOpener = systemOpener

// errNoEditor is the refusal of an --edit at a terminal with neither VISUAL
// nor EDITOR set.
var errNoEditor = errors.New("--edit runs $VISUAL or $EDITOR at a terminal, and neither is set; set one (nothing opened)")

// errNoHandler is the refusal of an --edit with no terminal and no system
// handler for text files to hand the file to.
var errNoHandler = errors.New("--edit needs a terminal to run your editor in, or a desktop whose text-file handler can open the file; this has neither (nothing opened)")

// open opens path: in the editor at a terminal, else with the system's
// text-file handler.
func (o editorOpener) open(path string) error {
	if o.terminal {
		editor := strings.TrimSpace(o.getenv("VISUAL"))
		if editor == "" {
			editor = strings.TrimSpace(o.getenv("EDITOR"))
		}
		if editor == "" {
			return errNoEditor
		}
		// The editor's value is the person's own, run by sh as git runs it;
		// the path reaches sh as a positional, never as script text.
		return o.run(exec.Command("sh", "-c", "exec "+editor+` "$1"`, "sh", path))
	}
	switch {
	case o.goos == "darwin":
		return o.run(exec.Command("open", "-t", path))
	case o.goos == "linux" && (o.getenv("DISPLAY") != "" || o.getenv("WAYLAND_DISPLAY") != ""):
		return o.run(exec.Command("xdg-open", path))
	}
	return errNoHandler
}
