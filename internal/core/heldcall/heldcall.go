// Package heldcall finds a host session's sub-agent tool calls that are
// waiting on a person (iss-2612011407194598, dcn-2612141233545122).
//
// The host runs a foreground shell call for at most its own limit, ten
// minutes by default, and then writes the call's result; a file edit finishes
// in seconds. A call of either kind that has had no result for longer than
// that never started: the host is holding it for a person to confirm. In an
// unattended session nobody answers, and the sub-agent, and the lane it
// works, stands still with nothing to say so.
//
// Scan reads each sub-agent transcript in a session's subagents directory, one
// JSON line at a time, and keeps every tracked call (a Bash call that does not
// ask to run in the background, an Edit, a Write or a NotebookEdit) until a
// tool_result with its id appears. The agent tool and a server's tools are not
// tracked: they can run for a long time and still be working. A call's start
// is the later of its own line's time and the time of the last result written
// after it, since the host runs one turn's calls one after another and a call
// queued behind a sibling only begins when the sibling ends. What is left,
// older than the threshold, is held. It reads only, and the clock is the
// caller's.
//
// The reading is bounded: a transcript is read from its last MaxBytes only (a
// hold sits at the end of one, since the sub-agent writes nothing while it
// waits); one not written to in the last day, which is what a transcript held
// that long looks like, is read from its last StaleTailBytes only; a line that
// does not decode is passed over; at most MaxHolds holds are listed, the rest
// counted; and no link is followed, neither the subagents directory nor a
// transcript in it. The directory listing itself is not bounded: a session
// holds one transcript per sub-agent it started.
package heldcall

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/fsutil"
)

const (
	// HostForegroundLimit is the host's default limit on a foreground shell
	// call: it ends the call then and writes its result. A machine that raises
	// the host's limit raises the threshold to match.
	HostForegroundLimit = 10 * time.Minute
	// Floor is the smallest threshold accepted: the host's limit and a minute
	// for it to write the result, so a call still running is never reported.
	Floor = HostForegroundLimit + time.Minute
	// DefaultAfter is the threshold when the caller names none.
	DefaultAfter = 12 * time.Minute
	// FreshWithin is how recently a transcript must have been written to for
	// it to be read in full. An older one is read from its last StaleTailBytes
	// only: a sub-agent held on a person writes nothing, so its transcript ages
	// while the hold lasts, and its last lines are where the hold is.
	FreshWithin = 24 * time.Hour
	// StaleTailBytes is how much of a transcript older than FreshWithin is read.
	StaleTailBytes = 64 << 10
	// DefaultMaxBytes is how much of a fresh transcript is read, from its end.
	DefaultMaxBytes = 64 << 20
	// MaxHolds is how many holds one scan lists; the rest are counted.
	MaxHolds = 50
	// CommandMax bounds the command a hold carries, in bytes of valid text.
	CommandMax = 600
	// SubagentsDir is the session directory's folder of sub-agent transcripts.
	SubagentsDir = "subagents"
	// transcriptExt is a sub-agent transcript's extension.
	transcriptExt = ".jsonl"
	// shellTool is the host's shell tool.
	shellTool = "Bash"
)

// fileTools are the host's file tools a permission question can hold, each
// with the input field naming its file.
var fileTools = map[string]string{"Edit": "file_path", "Write": "file_path", "NotebookEdit": "notebook_path"}

// ErrBelowFloor is a threshold at or under the host's own limit.
var ErrBelowFloor = fmt.Errorf("a threshold under %v could report a call the host is still running, since it runs a foreground call for up to %v", Floor, HostForegroundLimit)

// Options is one scan.
type Options struct {
	// SessionDir is the host session's transcript directory, the one holding
	// subagents/.
	SessionDir string
	// Now is the clock the ages are read against.
	Now time.Time
	// After is the threshold; under Floor is refused.
	After time.Duration
	// MaxBytes is how much of each fresh transcript is read; 0 is
	// DefaultMaxBytes.
	MaxBytes int64
	// Skip names calls, by tool_use id, left out of the report: holds a
	// caller has already reported.
	Skip []string
}

// Hold is one tracked call with no result past the threshold.
type Hold struct {
	// Agent is the transcript's file name.
	Agent string `json:"agent"`
	// Tool is the host's tool the call is to: Bash, Edit, Write or
	// NotebookEdit.
	Tool      string `json:"tool"`
	ToolUseID string `json:"tool_use_id"`
	// Started is when the call began, in UTC: its own line's time, or the
	// last result written after it, whichever is later.
	Started time.Time `json:"started"`
	// Age is Now less Started; AgeSeconds is the same in whole seconds.
	Age        time.Duration `json:"-"`
	AgeSeconds int64         `json:"age_seconds"`
	// Command is a shell call's command, or a file tool's file, as the
	// transcript holds it, clipped to CommandMax bytes; it is the
	// transcript's text, never sanitised here.
	Command        string `json:"command"`
	CommandClipped bool   `json:"command_clipped,omitempty"`
}

// Skipped is a transcript not read, and why.
type Skipped struct {
	File string `json:"file"`
	Why  string `json:"why"`
}

// Report is what one scan found.
type Report struct {
	// Read counts the transcripts read in full, up to MaxBytes; Stale those
	// read from their last StaleTailBytes as not written to within
	// FreshWithin.
	Read  int `json:"files_read"`
	Stale int `json:"files_stale"`
	// NoSubagents is a session directory with no subagents folder yet.
	NoSubagents bool `json:"no_subagents,omitempty"`
	// Capped names each fresh transcript read from its last MaxBytes only.
	Capped []string `json:"capped,omitempty"`
	// Skipped names each transcript not read: a link, not a regular file, or
	// one that could not be opened.
	Skipped []Skipped `json:"skipped,omitempty"`
	// MalformedLines counts the lines passed over as not decoding.
	MalformedLines int `json:"malformed_lines,omitempty"`
	// Holds is every held call, oldest first, at most MaxHolds of them.
	Holds []Hold `json:"holds"`
	// HoldsOmitted counts the holds past MaxHolds; HoldsSkipped those left
	// out because Options.Skip named them.
	HoldsOmitted int `json:"holds_omitted,omitempty"`
	HoldsSkipped int `json:"holds_skipped,omitempty"`
}

// CheckAfter refuses a threshold under Floor.
func CheckAfter(d time.Duration) error {
	if d < Floor {
		return ErrBelowFloor
	}
	return nil
}

// Scan reads the session's sub-agent transcripts and reports each held call.
func Scan(o Options) (Report, error) {
	r := Report{Holds: []Hold{}}
	if err := CheckAfter(o.After); err != nil {
		return r, err
	}
	limit := o.MaxBytes
	if limit <= 0 {
		limit = DefaultMaxBytes
	}
	if fi, err := os.Stat(o.SessionDir); err != nil {
		return r, err
	} else if !fi.IsDir() {
		return r, fmt.Errorf("%s is not a directory", o.SessionDir)
	}
	if _, err := os.Lstat(filepath.Join(o.SessionDir, SubagentsDir)); errors.Is(err, fs.ErrNotExist) {
		r.NoSubagents = true
		return r, nil
	}
	root, err := fsutil.OpenRealDirIn(o.SessionDir, SubagentsDir)
	if err != nil {
		return r, fmt.Errorf("the session's %s folder is not a real directory, and a link is never followed: %w", SubagentsDir, err)
	}
	defer root.Close()
	// The listing is read whole: a session holds one transcript per sub-agent.
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return r, err
	}
	var holds []Hold
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, transcriptExt) {
			continue
		}
		fi, err := root.Lstat(name)
		switch {
		case err != nil:
			r.Skipped = append(r.Skipped, Skipped{File: name, Why: err.Error()})
			continue
		case fi.Mode()&fs.ModeSymlink != 0:
			r.Skipped = append(r.Skipped, Skipped{File: name, Why: "a link, which is never followed"})
			continue
		case !fi.Mode().IsRegular():
			r.Skipped = append(r.Skipped, Skipped{File: name, Why: "not a regular file"})
			continue
		}
		stale := o.Now.Sub(fi.ModTime()) > FreshWithin
		read := limit
		if stale {
			read = StaleTailBytes
		}
		calls, capped, malformed, err := readFile(root, name, fi, read)
		if err != nil {
			r.Skipped = append(r.Skipped, Skipped{File: name, Why: err.Error()})
			continue
		}
		if stale {
			r.Stale++
		} else {
			r.Read++
			if capped {
				r.Capped = append(r.Capped, name)
			}
		}
		r.MalformedLines += malformed
		for _, c := range calls {
			age := o.Now.Sub(c.started)
			if age < o.After {
				continue
			}
			if slices.Contains(o.Skip, c.id) {
				r.HoldsSkipped++
				continue
			}
			cmd, clipped := clip(c.command)
			holds = append(holds, Hold{Agent: name, Tool: c.tool, ToolUseID: c.id, Started: c.started, Age: age,
				AgeSeconds: int64(age / time.Second), Command: cmd, CommandClipped: clipped})
		}
	}
	slices.SortStableFunc(holds, func(a, b Hold) int {
		if c := a.Started.Compare(b.Started); c != 0 {
			return c
		}
		return strings.Compare(a.Agent, b.Agent)
	})
	if len(holds) > MaxHolds {
		r.HoldsOmitted = len(holds) - MaxHolds
		holds = holds[:MaxHolds]
	}
	r.Holds = append(r.Holds, holds...)
	return r, nil
}

// pendingCall is a tracked call with no result yet.
type pendingCall struct {
	id, tool, command string
	started           time.Time
}

// readFile opens name inside root, held to the file lstat saw, and reads its
// last limit bytes for the calls with no result.
func readFile(root *os.Root, name string, seen os.FileInfo, limit int64) ([]pendingCall, bool, int, error) {
	f, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, false, 0, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, false, 0, err
	}
	if !fi.Mode().IsRegular() || !os.SameFile(seen, fi) {
		return nil, false, 0, errors.New("replaced between its check and its open")
	}
	capped := fi.Size() > limit
	if capped {
		if _, err := f.Seek(fi.Size()-limit, io.SeekStart); err != nil {
			return nil, false, 0, err
		}
	}
	calls, malformed, err := pending(io.LimitReader(f, limit), capped)
	return calls, capped, malformed, err
}

// toolKeys are the item types a line must name to be worth decoding.
var toolKeys = [][]byte{[]byte(`"tool_use"`), []byte(`"tool_result"`)}

// reading is one transcript's calls as its lines are read.
type reading struct {
	calls    []pendingCall
	open     map[string]int
	answered map[string]bool
}

// pending reads a transcript's lines and returns the tracked calls still
// without a result, in the order they were made. partial says the first line
// was cut by the cap and is passed over unread.
func pending(r io.Reader, partial bool) ([]pendingCall, int, error) {
	rd := reading{open: map[string]int{}, answered: map[string]bool{}}
	malformed := 0
	br := bufio.NewReader(r)
	for {
		line, err := br.ReadBytes('\n')
		if partial {
			partial = false
		} else if len(bytes.TrimSpace(line)) > 0 && hasAny(line, toolKeys) {
			if !rd.take(line) {
				malformed++
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, malformed, err
		}
	}
	var out []pendingCall
	for _, c := range rd.calls {
		if !rd.answered[c.id] {
			out = append(out, c)
		}
	}
	return out, malformed, nil
}

func hasAny(line []byte, keys [][]byte) bool {
	for _, k := range keys {
		if bytes.Contains(line, k) {
			return true
		}
	}
	return false
}

// take reads one line, adding the tracked calls an assistant turn makes and
// answering those a result names. A call once answered is never added again,
// nor one already open, since the host copies calls into later lines. A
// result moves every call still open to start no earlier than the result. It
// reports false for a line that does not decode.
func (rd *reading) take(line []byte) bool {
	var rec struct {
		Type      string `json:"type"`
		Timestamp string `json:"timestamp"`
		Message   struct {
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &rec) != nil {
		return false
	}
	var items []json.RawMessage
	if json.Unmarshal(rec.Message.Content, &items) != nil {
		return true // a turn of plain text, not of tool items
	}
	at, err := time.Parse(time.RFC3339Nano, rec.Timestamp)
	timed := err == nil
	at = at.UTC()
	resulted := false
	for _, raw := range items {
		var item struct {
			Type      string          `json:"type"`
			ID        string          `json:"id"`
			Name      string          `json:"name"`
			ToolUseID string          `json:"tool_use_id"`
			Input     json.RawMessage `json:"input"`
		}
		if json.Unmarshal(raw, &item) != nil {
			continue
		}
		switch item.Type {
		case "tool_result":
			if item.ToolUseID != "" {
				rd.answered[item.ToolUseID] = true
				delete(rd.open, item.ToolUseID)
				resulted = true
			}
		case "tool_use":
			if rec.Type != "assistant" || item.ID == "" || rd.answered[item.ID] || !timed {
				continue // a call with no time cannot be aged
			}
			if _, dup := rd.open[item.ID]; dup {
				continue
			}
			subject, ok := tracked(item.Name, item.Input)
			if !ok {
				continue
			}
			rd.open[item.ID] = len(rd.calls)
			rd.calls = append(rd.calls, pendingCall{id: item.ID, tool: item.Name, command: subject, started: at})
		}
	}
	if resulted && timed {
		for _, i := range rd.open {
			if at.After(rd.calls[i].started) {
				rd.calls[i].started = at
			}
		}
	}
	return true
}

// tracked reports whether a call to tool can be held on a person, and its
// subject: a foreground shell call's command, or a file tool's file.
func tracked(tool string, input json.RawMessage) (string, bool) {
	if tool == shellTool {
		var in struct {
			Command         string `json:"command"`
			RunInBackground any    `json:"run_in_background"`
		}
		if json.Unmarshal(input, &in) != nil || in.RunInBackground == true {
			return "", false
		}
		return in.Command, true
	}
	field, ok := fileTools[tool]
	if !ok {
		return "", false
	}
	var in map[string]any
	if json.Unmarshal(input, &in) != nil {
		return "", false
	}
	path, _ := in[field].(string)
	return path, true
}

// clip bounds s to CommandMax bytes of valid text.
func clip(s string) (string, bool) {
	return Clip(s, CommandMax)
}

// Clip bounds s to at most n bytes, cut back to the start of a rune, and says
// whether it cut.
func Clip(s string, n int) (string, bool) {
	if len(s) <= n {
		return s, false
	}
	cut := n
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut], true
}
