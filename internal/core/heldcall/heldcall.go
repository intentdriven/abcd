// Package heldcall finds a host session's sub-agent shell calls that are
// waiting on a person (iss-2612011407194598, dcn-2612141233545122).
//
// The host runs a foreground shell call for at most its own limit, ten
// minutes, and then writes the call's result. A foreground call that has had no
// result for longer than that never started: the host is holding it for a
// person to confirm. In an unattended session nobody answers, and the
// sub-agent, and the lane it works, stands still with nothing to say so.
//
// Scan reads each sub-agent transcript in a session's subagents directory, one
// JSON line at a time, and keeps every Bash tool_use that does not ask to run
// in the background until a tool_result with its id appears. What is left,
// older than the threshold by its line's own timestamp, is held. It reads
// only, and the clock is the caller's.
//
// The reading is bounded: a transcript not written to in the last day is
// skipped, a transcript is read from its last MaxBytes only (a hold sits at
// the end of one, since the sub-agent writes nothing while it waits), a line
// that does not decode is passed over, and no link is followed, neither the
// subagents directory nor a transcript in it.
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
	// HostForegroundLimit is the longest the host runs a foreground shell
	// call before it ends it and writes its result.
	HostForegroundLimit = 10 * time.Minute
	// Floor is the smallest threshold accepted: the host's limit and a minute
	// for it to write the result, so a call still running is never reported.
	Floor = HostForegroundLimit + time.Minute
	// DefaultAfter is the threshold when the caller names none.
	DefaultAfter = 12 * time.Minute
	// FreshWithin is how recently a transcript must have been written to for
	// it to be read; an older one has no live sub-agent behind it.
	FreshWithin = 24 * time.Hour
	// DefaultMaxBytes is how much of one transcript is read, from its end.
	DefaultMaxBytes = 64 << 20
	// CommandMax bounds the command a hold carries, in bytes of valid text.
	CommandMax = 600
	// SubagentsDir is the session directory's folder of sub-agent transcripts.
	SubagentsDir = "subagents"
	// transcriptExt is a sub-agent transcript's extension.
	transcriptExt = ".jsonl"
	// shellTool is the host's shell tool.
	shellTool = "Bash"
)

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
	// MaxBytes is how much of each transcript is read; 0 is DefaultMaxBytes.
	MaxBytes int64
}

// Hold is one foreground shell call with no result past the threshold.
type Hold struct {
	// Agent is the transcript's file name.
	Agent     string    `json:"agent"`
	ToolUseID string    `json:"tool_use_id"`
	Started   time.Time `json:"started"`
	// Age is Now less Started; AgeSeconds is the same in whole seconds.
	Age        time.Duration `json:"-"`
	AgeSeconds int64         `json:"age_seconds"`
	// Command is the call's command as the transcript holds it, clipped to
	// CommandMax bytes; it is the transcript's text, never sanitised here.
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
	// Read counts the transcripts read; Stale those skipped as not written
	// to within FreshWithin.
	Read  int `json:"files_read"`
	Stale int `json:"files_stale"`
	// NoSubagents is a session directory with no subagents folder yet.
	NoSubagents bool `json:"no_subagents,omitempty"`
	// Capped names each transcript read from its last MaxBytes only.
	Capped []string `json:"capped,omitempty"`
	// Skipped names each transcript not read: a link, not a regular file, or
	// one that could not be opened.
	Skipped []Skipped `json:"skipped,omitempty"`
	// MalformedLines counts the lines passed over as not decoding.
	MalformedLines int `json:"malformed_lines,omitempty"`
	// Holds is every held call, oldest first.
	Holds []Hold `json:"holds"`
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
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return r, err
	}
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
		case o.Now.Sub(fi.ModTime()) > FreshWithin:
			r.Stale++
			continue
		}
		calls, capped, malformed, err := readFile(root, name, fi, limit)
		if err != nil {
			r.Skipped = append(r.Skipped, Skipped{File: name, Why: err.Error()})
			continue
		}
		r.Read++
		r.MalformedLines += malformed
		if capped {
			r.Capped = append(r.Capped, name)
		}
		for _, c := range calls {
			age := o.Now.Sub(c.started)
			if age < o.After {
				continue
			}
			cmd, clipped := clip(c.command)
			r.Holds = append(r.Holds, Hold{Agent: name, ToolUseID: c.id, Started: c.started, Age: age,
				AgeSeconds: int64(age / time.Second), Command: cmd, CommandClipped: clipped})
		}
	}
	slices.SortStableFunc(r.Holds, func(a, b Hold) int {
		if c := a.Started.Compare(b.Started); c != 0 {
			return c
		}
		return strings.Compare(a.Agent, b.Agent)
	})
	return r, nil
}

// pendingCall is a foreground shell call with no result yet.
type pendingCall struct {
	id, command string
	started     time.Time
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

// toolUseKeys are the spellings of a tool_use item a line must hold to be
// worth decoding for one; a result is looked for the same way.
var (
	toolUseKeys    = [][]byte{[]byte(`"tool_use"`)}
	toolResultKeys = [][]byte{[]byte(`"tool_result"`)}
)

// pending reads a transcript's lines and returns the foreground shell calls
// still without a result, in the order they were made. partial says the
// first line was cut by the cap and is passed over unread.
func pending(r io.Reader, partial bool) ([]pendingCall, int, error) {
	open := map[string]int{}
	answered := map[string]bool{}
	var calls []pendingCall
	malformed := 0
	br := bufio.NewReader(r)
	for {
		line, err := br.ReadBytes('\n')
		if partial {
			partial = false
		} else if len(bytes.TrimSpace(line)) > 0 && (hasAny(line, toolUseKeys) || hasAny(line, toolResultKeys)) {
			if !take(line, open, answered, &calls) {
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
	out := calls[:0]
	for _, c := range calls {
		if !answered[c.id] {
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

// take reads one line, adding the shell calls an assistant turn makes and
// answering those a result names. A call once answered is never added again,
// since the host copies calls into later lines. It reports false for a line
// that does not decode.
func take(line []byte, open map[string]int, answered map[string]bool, calls *[]pendingCall) bool {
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
				answered[item.ToolUseID] = true
			}
		case "tool_use":
			if rec.Type != "assistant" || item.Name != shellTool || item.ID == "" || answered[item.ID] {
				continue
			}
			if _, dup := open[item.ID]; dup {
				continue
			}
			var in struct {
				Command         string `json:"command"`
				RunInBackground any    `json:"run_in_background"`
			}
			if json.Unmarshal(item.Input, &in) != nil || in.RunInBackground == true {
				continue
			}
			at, err := time.Parse(time.RFC3339Nano, rec.Timestamp)
			if err != nil {
				continue // a call with no time cannot be aged
			}
			open[item.ID] = len(*calls)
			*calls = append(*calls, pendingCall{id: item.ID, command: in.Command, started: at})
		}
	}
	return true
}

// clip bounds s to CommandMax bytes of valid text.
func clip(s string) (string, bool) {
	if len(s) <= CommandMax {
		return s, false
	}
	cut := CommandMax
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut], true
}
