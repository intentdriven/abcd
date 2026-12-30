// Package probe runs shell lines to see what they do, and is the one route an
// agent has for that (iss-2612170710530084): an agent's own driver fed a file
// of lines to a real shell, and one of them deleted part of the person's home
// folder.
//
// Every line is judged before any starts (Judge), and each then runs in its own
// shell under writewall's confinement, which the operating system holds: the
// system's own programs are read, one new folder is read and written, and
// nothing else, the network included. The confinement is proven before the
// first line (writewall.ProveConfined), and where it cannot be nothing runs.
//
// The sandbox, not the reading of a line, is what keeps a line from reaching
// anything. The reading is a second refusal in front of it.
//
// A line's processes end with the line, or with abcd, through the group abcd's
// supervisor leads (procgroup.Supervise). A process the line moves to a group of
// its own (a shell's job control) is beyond that: it stays confined, and runs
// on.
package probe

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/core/writewall"
	"github.com/intentdriven/abcd/internal/procgroup"
)

// The limits of one run.
const (
	MaxLines      = 64
	MaxLineBytes  = 4 << 10
	MaxInputBytes = 64 << 10
	// LineLimit bounds one line and what stays in its process group, and
	// RunLimit all of a run's lines together.
	LineLimit = 10 * time.Second
	RunLimit  = 60 * time.Second
	// OutputBytes is what is kept of each output of a line.
	OutputBytes = 32 << 10
	// FileBytes is the largest file a line may write. The number of files and
	// of processes is not limited.
	FileBytes = 64 << 20
)

// backstopPast is how long past a line's limit the supervisor waits before it
// ends the group itself: abcd ends it at the limit while abcd is there to.
const backstopPast = 5 * time.Second

// limitScript sets the file-size limit, which nothing under it can raise, and
// becomes the line's shell. The line stays an argument, never read here. The
// system's bash counts the limit in blocks of 1024 bytes.
var limitScript = fmt.Sprintf(`ulimit -f %d && exec "$@"`, FileBytes/1024)

// limited is argv started under the file-size limit.
func limited(argv []string) []string {
	return append([]string{"/bin/bash", "--noprofile", "--norc", "-c", limitScript, "sh"}, argv...)
}

// searchPath holds the system's own program folders and no other.
const searchPath = "/usr/bin:/bin:/usr/sbin:/sbin"

// shells are the shells a line can be handed to, with the arguments that keep
// each from reading the account's start-up files. zsh reads the machine's
// /etc/zshenv, where there is one, whatever its arguments; it runs confined.
var shells = map[string][]string{
	"bash": {"/bin/bash", "--noprofile", "--norc", "-c"},
	"sh":   {"/bin/sh", "-c"},
	"zsh":  {"/bin/zsh", "-f", "-c"},
}

// DefaultShell is the shell of a run that names none.
const DefaultShell = "bash"

// ErrUnproven is a run that could not prove its sandbox, so nothing ran.
var ErrUnproven = errors.New("no sandbox could be proven, so nothing was run")

// Line is one line of the input, with its number there.
type Line struct {
	N    int
	Text string
}

// Refused is a line that keeps the whole run from starting, and why.
type Refused struct {
	Line int    `json:"line"`
	Why  string `json:"why"`
}

// Ran is what one line did. Exit is -1 for a line that a signal ended, that was
// stopped with the run, or that never ran.
type Ran struct {
	Line      int    `json:"line"`
	Command   string `json:"command"`
	Exit      int    `json:"exit"`
	Stdout    string `json:"stdout"`
	Stderr    string `json:"stderr"`
	TimedOut  bool   `json:"timed_out,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
	// Stopped is a line that was running when the run was stopped.
	Stopped bool `json:"stopped,omitempty"`
	// NotRun is a line that was not started: the run's limit left no time for
	// it, the run was stopped, or Why says what kept it from starting.
	NotRun bool `json:"not_run,omitempty"`
	// Why is what kept a line from starting where that is neither the run's
	// limit nor its stop. A run with such a line has failed.
	Why string `json:"why,omitempty"`
}

// Result is one run: the lines refused, and then nothing ran, or what each line
// did, with the folder they ran in.
type Result struct {
	Shell   string    `json:"shell"`
	Folder  string    `json:"folder,omitempty"`
	Refused []Refused `json:"refused,omitempty"`
	Lines   []Ran     `json:"lines,omitempty"`
}

// Options is what a run is made with.
type Options struct {
	// Shell is bash, sh or zsh, "" for DefaultShell.
	Shell string
	// Check is the shell guard's verdict on one line. A run needs one.
	Check func(line string) (guard.Decision, error)
	// Wall is this system's, nil where abcd has none.
	Wall writewall.Wall
	// Homes are the homes no line reads or writes.
	Homes []string
}

// Lines reads an input into the lines that run: one command to a line, with
// blank lines and comment lines passed over. An input past a limit, or holding
// anything but printable text and tabs, is refused whole, so no line is judged
// as one thing and run as another.
func Lines(input []byte) ([]Line, error) {
	if len(input) > MaxInputBytes {
		return nil, fmt.Errorf("the input is over %d bytes", MaxInputBytes)
	}
	if !utf8.Valid(input) {
		return nil, errors.New("the input is not UTF-8 text")
	}
	var out []Line
	for i, text := range strings.Split(string(input), "\n") {
		n := i + 1
		text = strings.TrimSuffix(text, "\r")
		if at := strings.IndexFunc(text, func(r rune) bool { return r != '\t' && !unicode.IsPrint(r) }); at >= 0 {
			return nil, fmt.Errorf("line %d holds a character that is not printable", n)
		}
		if t := strings.TrimSpace(text); t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if len(text) > MaxLineBytes {
			return nil, fmt.Errorf("line %d is over %d bytes", n, MaxLineBytes)
		}
		out = append(out, Line{N: n, Text: text})
	}
	switch {
	case len(out) == 0:
		return nil, errors.New("the input holds no line to run")
	case len(out) > MaxLines:
		return nil, fmt.Errorf("the input holds %d lines, over the %d a run takes", len(out), MaxLines)
	}
	return out, nil
}

// Judge is the lines a run refuses: each that holds a delete
// (guard.HoldsDelete), that check blocks, or that check cannot read. It reads
// text and starts nothing.
func Judge(lines []Line, check func(string) (guard.Decision, error)) []Refused {
	var out []Refused
	for _, l := range lines {
		if found := guard.HoldsDelete(l.Text); found != "" {
			out = append(out, Refused{Line: l.N, Why: fmt.Sprintf("it holds a delete (%q), and a probe runs none", found)})
			continue
		}
		d, err := check(l.Text)
		switch {
		case err != nil:
			out = append(out, Refused{Line: l.N, Why: "the shell guard cannot read it: " + err.Error()})
		case d.Verdict == guard.VerdictBlock:
			out = append(out, Refused{Line: l.N, Why: "the shell guard blocks it (" + d.EntryID + "): " + d.Message})
		}
	}
	return out
}

// notRun is a line that was never started.
func notRun(l Line) Ran { return Ran{Line: l.N, Command: l.Text, Exit: -1, NotRun: true} }

// Run judges lines and, where none is refused, runs each in the confinement.
// The new folder stays after the run for what the lines made to be read. An
// error that is ErrUnproven, or any other, means no line ran. A run stopped
// before its first line is no error, and each line is reported as not run: one
// stopped during the proof leaves no folder, and one stopped after it keeps its
// folder, with nothing a line made in it.
func Run(ctx context.Context, o Options, lines []Line) (Result, error) {
	name := o.Shell
	if name == "" {
		name = DefaultShell
	}
	shell, ok := shells[name]
	res := Result{Shell: name}
	switch {
	case !ok:
		return res, fmt.Errorf("the shell %q is not one a probe runs: bash, sh or zsh", name)
	case o.Check == nil:
		return res, errors.New("a probe runs no line the shell guard has not judged")
	}
	if res.Refused = Judge(lines, o.Check); len(res.Refused) > 0 {
		return res, nil
	}
	wall, ok := o.Wall.(writewall.Confiner)
	if !ok {
		return res, fmt.Errorf("%w: abcd has no sandbox on this system", ErrUnproven)
	}
	folder, err := newFolder()
	if err != nil {
		return res, fmt.Errorf("%w: %w", ErrUnproven, err)
	}
	c := writewall.Confinement{Folder: folder, Reads: writewall.SystemReads(),
		Programs: writewall.SystemPrograms(), Homes: o.Homes}
	var prefix []string
	if err = writewall.ProveConfined(ctx, wall, c); err == nil {
		prefix, err = wall.Confine(ctx, c, nil)
	}
	if err != nil {
		// Empty folders of this run's own, by name.
		for _, sub := range []string{"work", "home", "tmp", ""} {
			_ = os.Remove(filepath.Join(folder, sub))
		}
		// A proof that the run's stop cut short says nothing of the sandbox.
		if ctx.Err() != nil {
			for _, l := range lines {
				res.Lines = append(res.Lines, notRun(l))
			}
			return res, nil
		}
		return res, fmt.Errorf("%w: %w", ErrUnproven, err)
	}
	res.Folder = folder

	ctx, cancel := context.WithTimeout(ctx, RunLimit)
	defer cancel()
	env := environment(folder, shell[0])
	for _, l := range lines {
		if ctx.Err() != nil {
			res.Lines = append(res.Lines, notRun(l))
			continue
		}
		argv := slices.Concat(prefix, limited(append(slices.Clone(shell), l.Text)))
		ran := runOne(ctx, argv, filepath.Join(folder, "work"), env, LineLimit)
		ran.Line, ran.Command = l.N, l.Text
		res.Lines = append(res.Lines, ran)
	}
	return res, nil
}

// newFolder makes a run's one folder, resolved, with its work, home and
// temporary folders.
func newFolder() (string, error) {
	made, err := os.MkdirTemp("", "abcd-probe-")
	if err != nil {
		return "", err
	}
	folder, err := filepath.EvalSymlinks(made)
	if err != nil {
		return "", err
	}
	for _, sub := range []string{"work", "home", "tmp"} {
		if err := os.Mkdir(filepath.Join(folder, sub), 0o700); err != nil {
			return "", err
		}
	}
	return folder, nil
}

// environment is all a line is handed: nothing of the caller's.
func environment(folder, shell string) []string {
	return []string{
		"HOME=" + filepath.Join(folder, "home"),
		"TMPDIR=" + filepath.Join(folder, "tmp"),
		// zsh makes its temporary files under this rather than under TMPDIR.
		"TMPPREFIX=" + filepath.Join(folder, "tmp", "zsh"),
		"PATH=" + searchPath,
		"LC_ALL=C",
		"SHELL=" + shell,
	}
}

// ownLimit is why no line is started where abcd itself runs under a fixed
// file-size limit below FileBytes, "" otherwise: the shell that sets a line's
// limit cannot raise it, and would end in the line's place.
func ownLimit() string {
	var held syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &held); err != nil || held.Max >= FileBytes {
		return ""
	}
	return fmt.Sprintf("abcd itself runs under a fixed file-size limit of %d bytes and cannot raise it to the %d a line runs under",
		held.Max, FileBytes)
}

// runOne runs one line's command in a group abcd's supervisor leads, which is
// ended at limit, once the command has exited and closed its outputs, when ctx
// ends, and by the supervisor itself once abcd is gone.
func runOne(ctx context.Context, argv []string, dir string, env []string, limit time.Duration) Ran {
	if why := ownLimit(); why != "" {
		return Ran{Exit: -1, NotRun: true, Why: why}
	}
	run := ctx
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	group, err := procgroup.Supervise(ctx, limit+backstopPast)
	if err != nil {
		// With no group to end it in, the line is not started.
		return Ran{Exit: -1, NotRun: true, Why: "no supervisor could be started for its processes: " + err.Error()}
	}
	defer group.End()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
	// A nil environment would be the caller's own.
	cmd.Env = append([]string{}, env...)
	group.Take(cmd)
	// The command does not lead its group, so it is killed by its own handle too.
	cmd.Cancel = func() error {
		group.End()
		return cmd.Process.Kill()
	}
	cmd.WaitDelay = time.Second
	stdout, stderr := &capped{limit: OutputBytes}, &capped{limit: OutputBytes}
	err = procgroup.RunToEOF(ctx, cmd, stdout, stderr)
	group.End()
	ran := Ran{Exit: -1, Stdout: stdout.String(), Stderr: stderr.String(), Truncated: stdout.cut || stderr.cut,
		TimedOut: errors.Is(ctx.Err(), context.DeadlineExceeded),
		Stopped:  errors.Is(run.Err(), context.Canceled)}
	var exit *exec.ExitError
	switch {
	case ran.TimedOut || ran.Stopped:
	case err == nil:
		ran.Exit = 0
	case errors.As(err, &exit):
		ran.Exit = exit.ExitCode()
	case cmd.Process == nil:
		ran.NotRun, ran.Why = true, "it could not be started: "+err.Error()
	default:
		ran.Stderr += err.Error()
	}
	return ran
}

// capped keeps the first limit bytes written to it and drops the rest, saying
// it did.
type capped struct {
	buf   bytes.Buffer
	limit int
	cut   bool
}

var _ io.Writer = (*capped)(nil)

func (c *capped) Write(p []byte) (int, error) {
	n := len(p)
	if room := c.limit - c.buf.Len(); n > room {
		p, c.cut = p[:room], true
	}
	c.buf.Write(p)
	return n, nil
}

func (c *capped) String() string { return c.buf.String() }
