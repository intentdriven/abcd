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
// tracked: they can run for a long time and still be working, but they are
// kept for ordering. The host runs one turn's calls one after another, so a
// call queued behind a sibling of its turn still open has not begun and is
// not aged, and a call's start is the later of its own line's time and the
// time of the last result written after it. What is left, older than the
// threshold, is held. It reads only, and the clock is the caller's.
//
// The reading is bounded: a transcript is read from the complete lines of its
// last MaxBytes only, since the sub-agent writes nothing while it waits. One
// not written to in the last day, which is what a transcript held that long
// looks like, is read from its last StaleTailBytes, doubled back until the
// read is settled, holding the start of the turn of its first unanswered call
// (a held Write's line carries its whole content, and can be longer than the
// tail) or, with every call answered, the end of a turn, and never past
// MaxBytes. Each widening scans and parses its window
// again, so a stale transcript that never settles costs about four times
// MaxBytes of reading in all. A line that does not decode
// is passed over; at most MaxHolds holds are listed, the rest counted; and no
// link is followed, neither the subagents directory nor a transcript in it.
// The directory listing itself is not bounded: a session holds one transcript
// per sub-agent it started.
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
	// it to be read up to MaxBytes. An older one is read from its last
	// StaleTailBytes, doubled back until the read holds the start of the turn
	// of its first unanswered call, never past MaxBytes, and about four times
	// MaxBytes read in all when it never does: a sub-agent held on a person
	// writes nothing, so its transcript ages while the hold lasts, and the hold
	// is in its last turn.
	FreshWithin = 24 * time.Hour
	// StaleTailBytes is how much of a transcript older than FreshWithin is
	// read first.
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
	Tool string `json:"tool"`
	// ToolUseID is the call's id in its printed form (printedID), the form
	// Options.Skip matches.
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
		calls, capped, malformed, err := readFile(root, name, fi, limit, stale)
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
			id := printedID(c.id)
			if slices.Contains(o.Skip, id) || slices.Contains(o.Skip, c.id) {
				r.HoldsSkipped++
				continue
			}
			cmd, clipped := clip(c.command)
			holds = append(holds, Hold{Agent: name, Tool: c.tool, ToolUseID: id, Started: c.started, Age: age,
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

// pendingCall is a call with no result yet. An untracked one is kept only so
// a tracked call queued behind it in its turn is known not to have begun.
type pendingCall struct {
	id, tool, command string
	turn              string
	tracked           bool
	started           time.Time
	// results is how many timed result lines came before the call, so the
	// ones after it are those its start moves to.
	results int
}

// readFile opens name inside root, held to the file lstat saw, and reads the
// calls with no result from the complete lines of its last limit bytes. A
// stale transcript is read from its last StaleTailBytes, doubled back until
// the read is settled (pending) and never past limit: a held call's own line,
// or a long queued sibling's, can be longer than the tail, and a call the tail
// does hold may be queued behind one further back. It reports whether a fresh
// transcript was capped.
func readFile(root *os.Root, name string, seen os.FileInfo, limit int64, stale bool) ([]pendingCall, bool, int, error) {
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
	size := fi.Size()
	window := limit
	if stale {
		window = min(int64(StaleTailBytes), limit)
	}
	for {
		from, err := lineStart(f, size, window)
		if err != nil {
			return nil, false, 0, err
		}
		more := stale && window < size && window < limit
		// A read naming no call cannot be settled, so it widens unparsed.
		if more {
			has, err := holdsCall(f, from, size)
			if err != nil {
				return nil, false, 0, err
			}
			if !has {
				window = min(window*2, limit)
				continue
			}
		}
		res, err := pending(io.NewSectionReader(f, from, size-from))
		if err != nil {
			return nil, false, 0, err
		}
		if !more || res.settled {
			return res.calls, !stale && size > limit, res.malformed, nil
		}
		window = min(window*2, limit)
	}
}

// lineStart is where the first complete line of f's last window bytes
// starts: the window's own start when a line begins there, else just past
// the first newline in it, or size when the window holds no line's start.
func lineStart(f *os.File, size, window int64) (int64, error) {
	if window >= size {
		return 0, nil
	}
	off := size - window
	var prev [1]byte
	if _, err := f.ReadAt(prev[:], off-1); err != nil {
		return 0, err
	}
	if prev[0] == '\n' {
		return off, nil
	}
	br := bufio.NewReader(io.NewSectionReader(f, off, size-off))
	n := off
	for {
		chunk, err := br.ReadSlice('\n')
		n += int64(len(chunk))
		if err == nil {
			return n, nil
		}
		if errors.Is(err, io.EOF) {
			return size, nil
		}
		if !errors.Is(err, bufio.ErrBufferFull) {
			return 0, err
		}
	}
}

// holdsCall reports whether f from from to size names a tool call.
func holdsCall(f *os.File, from, size int64) (bool, error) {
	key := toolKeys[0]
	const chunk = 64 << 10
	buf := make([]byte, len(key)-1+chunk)
	keep := 0 // bytes carried from the last read, so a key split across two is found
	for off := from; off < size; {
		n, err := f.ReadAt(buf[keep:keep+int(min(chunk, size-off))], off)
		if n > 0 {
			end := keep + n
			if bytes.Contains(buf[:end], key) {
				return true, nil
			}
			off += int64(n)
			keep = min(len(key)-1, end)
			copy(buf, buf[end-keep:end])
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return false, err
		}
		if n == 0 {
			break
		}
	}
	return false, nil
}

// toolKeys are the item types a line must name to be worth decoding.
var toolKeys = [][]byte{[]byte(`"tool_use"`), []byte(`"tool_result"`)}

// reading is one transcript's calls as its lines are read.
type reading struct {
	calls     []pendingCall
	open      map[string]bool
	answered  map[string]bool
	lines     int
	malformed int
	// resultTimes holds the time of each timed line carrying a result, in
	// file order; a call starts no earlier than the last one after it.
	resultTimes []time.Time
	// sawUse says the read held a call; firstTurn is the turn of its first
	// assistant line, the one turn that may have begun before the read; and
	// laterTurn says an assistant line of another turn came after it, so the
	// first turn had ended. A copy of a turn's calls (api-request-blob) is no
	// assistant line and counts as no turn.
	sawUse    bool
	firstTurn string
	laterTurn bool
}

// pendingResult is what pending read: the calls held so far, the lines
// passed over, and whether the read reaches back far enough to be judged.
type pendingResult struct {
	calls     []pendingCall
	malformed int
	settled   bool
}

// compareHook, nil but in a test, is called at each comparison of a call
// against a result or another call, so a test can bound that work by count
// rather than by time.
var compareHook func()

func compared() {
	if compareHook != nil {
		compareHook()
	}
}

// pending reads a transcript's lines and returns the tracked calls still
// without a result that have begun, in the order they were made: a tracked
// call queued behind an earlier call of its turn still open has not. The
// read is settled when its first call with no result belongs to a turn that
// provably begins inside it, an assistant line of another turn coming before
// that turn's first line, or when every call it holds is answered and it
// holds assistant lines of two turns or more, so its first turn had ended;
// otherwise a sibling the call waits behind, or a held call answered out of
// order, may sit further back. A result line proves nothing on its own, since
// the host writes a sibling's result between a turn's own calls.
func pending(r io.Reader) (pendingResult, error) {
	rd := reading{open: map[string]bool{}, answered: map[string]bool{}}
	br := bufio.NewReader(r)
	for {
		line, err := br.ReadBytes('\n')
		rd.lines++
		if len(bytes.TrimSpace(line)) > 0 && hasAny(line, toolKeys) {
			if !rd.take(line) {
				rd.malformed++
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return pendingResult{malformed: rd.malformed}, err
		}
	}
	// latest[k] is the last time among resultTimes[k:].
	latest := make([]time.Time, len(rd.resultTimes)+1)
	for k := len(rd.resultTimes) - 1; k >= 0; k-- {
		latest[k] = rd.resultTimes[k]
		compared()
		if latest[k+1].After(latest[k]) {
			latest[k] = latest[k+1]
		}
	}
	// With every call answered, the read settles only past a turn's end: the
	// host runs a turn's read-only calls side by side, so a later sibling can
	// be answered while an earlier call before the read is held.
	res := pendingResult{malformed: rd.malformed, settled: rd.sawUse && rd.laterTurn}
	first := true
	turnOpen := map[string]bool{} // a turn with an earlier call still open
	for _, c := range rd.calls {
		if rd.answered[c.id] {
			continue
		}
		if first {
			res.settled, first = c.turn != rd.firstTurn, false
		}
		compared() // against the earlier calls of its turn, as one entry
		queued := turnOpen[c.turn]
		turnOpen[c.turn] = true
		if !c.tracked || queued {
			continue
		}
		compared() // against the results after it, as one entry
		if latest[c.results].After(c.started) {
			c.started = latest[c.results]
		}
		res.calls = append(res.calls, c)
	}
	return res, nil
}

func hasAny(line []byte, keys [][]byte) bool {
	for _, k := range keys {
		if bytes.Contains(line, k) {
			return true
		}
	}
	return false
}

// take reads one line, adding the calls an assistant turn makes and answering
// those a result names. A call once answered is never added again, nor one
// already open, since the host copies calls into later lines. A result's time
// is kept, for pending to move each call still open to start no earlier than
// the last result after it. A call whose
// time falls outside the years JSON can write, in UTC, is dropped and counted
// as malformed. It reports false for a line that does not decode.
func (rd *reading) take(line []byte) bool {
	var rec struct {
		Type      string `json:"type"`
		Timestamp string `json:"timestamp"`
		Message   struct {
			ID      string          `json:"id"`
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
	at = at.UTC()
	badYear := err == nil && (at.Year() < 0 || at.Year() > 9999)
	timed := err == nil && !badYear
	// The host writes each item of one turn on a line of its own, all carrying
	// the turn's message id; a line with none is a turn of its own.
	turn := "msg:" + rec.Message.ID
	if rec.Message.ID == "" {
		turn = fmt.Sprintf("line:%d", rd.lines)
	}
	// The first assistant turn read may have begun before the read did; any
	// later one began inside it. A result line proves nothing: the host
	// writes a sibling's result between a turn's own calls.
	if rec.Type == "assistant" {
		if rd.firstTurn == "" {
			rd.firstTurn = turn
		} else if turn != rd.firstTurn {
			rd.laterTurn = true
		}
	}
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
			if rec.Type != "assistant" || item.ID == "" || rd.answered[item.ID] || rd.open[item.ID] {
				continue
			}
			rd.sawUse = true
			if badYear {
				rd.malformed++
				continue
			}
			if !timed {
				continue // a call with no time cannot be aged
			}
			subject, ok := tracked(item.Name, item.Input)
			rd.open[item.ID] = true
			rd.calls = append(rd.calls, pendingCall{id: item.ID, tool: item.Name, command: subject, turn: turn, tracked: ok,
				started: at, results: len(rd.resultTimes)})
		}
	}
	if resulted && timed {
		rd.resultTimes = append(rd.resultTimes, at)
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

// IDMax bounds a tool_use id as a hold carries it, in bytes.
const IDMax = 128

// printedID is a tool_use id as a hold carries it, printed and written to
// --json alike: clipped to IDMax bytes, every byte outside letters, digits
// and _ . : - masked as an underscore. No renderer redraws such a form, and
// none of it is active in a shell, so an id read off a report and passed to
// Skip always skips its call.
func printedID(id string) string {
	clipped, _ := clipTo(id, IDMax)
	b := []byte(clipped)
	for i, c := range b {
		if !idByte(c) {
			b[i] = '_'
		}
	}
	return string(b)
}

// idByte reports whether c stands as itself in a printed id.
func idByte(c byte) bool {
	switch {
	case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9':
		return true
	}
	return c == '_' || c == '.' || c == ':' || c == '-'
}

// clip bounds s to CommandMax bytes of valid text.
func clip(s string) (string, bool) {
	return clipTo(s, CommandMax)
}

// clipTo bounds s to at most n bytes, cut back to the start of a rune, and
// says whether it cut.
func clipTo(s string, n int) (string, bool) {
	if len(s) <= n {
		return s, false
	}
	cut := n
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut], true
}
