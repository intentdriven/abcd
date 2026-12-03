package runner

// activity.go says what a launched agent last did, as the claude runner reads
// its stream (spc-2611251805244246 step 3; the intent's decision 9). An event
// of the stream becomes a kind from a closed list and the time abcd read it,
// and nothing else: no tool argument, path or text of the agent's is carried,
// since the agent's output is untrusted and a drive's screen shows only words
// abcd wrote. The time is abcd's own clock, never the event's timestamp, which
// the agent's harness writes.

import (
	"bytes"
	"encoding/json"
	"strings"
	"sync"
	"time"
)

// ActivityKind is the kind of step an agent took, one of ActivityKinds.
type ActivityKind string

// The closed list of kinds. A tool the list does not name is ActivityTool.
const (
	ActivityCommand ActivityKind = "ran a command"
	ActivityEdit    ActivityKind = "edited a file"
	ActivityRead    ActivityKind = "read a file"
	ActivitySearch  ActivityKind = "searched"
	ActivityAgent   ActivityKind = "started an agent"
	ActivityReply   ActivityKind = "wrote a reply"
	ActivityTool    ActivityKind = "ran a tool"
)

// ActivityKinds is every kind an Activity may carry.
var ActivityKinds = []ActivityKind{ActivityCommand, ActivityEdit, ActivityRead, ActivitySearch, ActivityAgent,
	ActivityReply, ActivityTool}

// Activity is one step an agent took: when abcd read it, and its kind.
type Activity struct {
	At   time.Time
	Kind ActivityKind
}

// claudeToolKinds maps the claude harness's own tool names to their kinds. A
// name is matched whole and exactly; any other is ActivityTool.
var claudeToolKinds = map[string]ActivityKind{
	"Bash":         ActivityCommand,
	"BashOutput":   ActivityCommand,
	"Edit":         ActivityEdit,
	"MultiEdit":    ActivityEdit,
	"Write":        ActivityEdit,
	"NotebookEdit": ActivityEdit,
	"Read":         ActivityRead,
	"Grep":         ActivitySearch,
	"Glob":         ActivitySearch,
	"LS":           ActivitySearch,
	"WebSearch":    ActivitySearch,
	"Task":         ActivityAgent,
	"Agent":        ActivityAgent,
}

// claudeActivity is the kind of step one line of the claude harness's stream
// shows, ok false when it shows none. Only an assistant message does: a tool
// it calls gives that tool's kind, and text with anything but white space in
// it gives ActivityReply; a message with both gives its last tool's. Every
// other event, and a line that is no event, gives none.
func claudeActivity(line []byte) (kind ActivityKind, ok bool) {
	var ev struct {
		Type    string `json:"type"`
		Message struct {
			Content []struct {
				Type string `json:"type"`
				Name string `json:"name"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &ev) != nil || ev.Type != "assistant" {
		return "", false
	}
	tool, reply := ActivityKind(""), false
	for _, b := range ev.Message.Content {
		switch b.Type {
		case "tool_use":
			tool = ActivityTool
			if k, known := claudeToolKinds[b.Name]; known {
				tool = k
			}
		case "text":
			reply = reply || strings.TrimSpace(b.Text) != ""
		}
	}
	switch {
	case tool != "":
		return tool, true
	case reply:
		return ActivityReply, true
	}
	return "", false
}

// Bounds on the tap. A line longer than activityMaxLine (a write of a large
// file) is passed over; at most activityQueue activities wait for a callback
// that is slow, the oldest dropped first; and Close gives up on one call of
// the callback that has run for activityDrain, looking every activityLook.
const (
	activityMaxLine = 4 << 20
	activityQueue   = 64
	activityDrain   = time.Second
	activityLook    = 20 * time.Millisecond
)

// activityTap reads a claude launch's stdout as it is written, line by line,
// and hands each activity to a callback on a goroutine of its own, so a
// callback that blocks never holds the read of the stream. Write is called
// from one goroutine, and Close after the last Write.
type activityTap struct {
	on   func(Activity)
	now  func() time.Time
	line []byte
	over bool

	mu       sync.Mutex
	queue    []Activity
	stopping bool
	// calling is when the call of the callback in progress began, by the
	// wall clock; the zero time when none is.
	calling time.Time
	wake    chan struct{}
	done    chan struct{}
}

// newActivityTap is a tap handing on's activities, timed by now; nil when on
// is nil, so a request with no callback reads its stream as it always has.
func newActivityTap(on func(Activity), now func() time.Time) *activityTap {
	if on == nil {
		return nil
	}
	t := &activityTap{on: on, now: now, wake: make(chan struct{}, 1), done: make(chan struct{})}
	go t.deliver()
	return t
}

// Write takes the next bytes of the stream. It never fails and never waits on
// the callback.
func (t *activityTap) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		i := bytes.IndexByte(p, '\n')
		if i < 0 {
			t.hold(p)
			break
		}
		t.hold(p[:i])
		t.endLine()
		p = p[i+1:]
	}
	return n, nil
}

// hold adds a piece of the current line, or passes the line over once it is
// past the bound.
func (t *activityTap) hold(p []byte) {
	if t.over {
		return
	}
	if len(t.line)+len(p) > activityMaxLine {
		t.over, t.line = true, nil
		return
	}
	t.line = append(t.line, p...)
}

// endLine reads the line held and starts the next.
func (t *activityTap) endLine() {
	if !t.over && len(t.line) > 0 {
		if kind, ok := claudeActivity(t.line); ok {
			t.enqueue(Activity{At: t.now(), Kind: kind})
		}
	}
	t.over = false
	if cap(t.line) > 64<<10 {
		t.line = nil
	} else {
		t.line = t.line[:0]
	}
}

func (t *activityTap) enqueue(a Activity) {
	t.mu.Lock()
	if len(t.queue) == activityQueue {
		t.queue = t.queue[1:]
	}
	t.queue = append(t.queue, a)
	t.mu.Unlock()
	select {
	case t.wake <- struct{}{}:
	default:
	}
}

// deliver hands each waiting activity to the callback, in order, until the
// tap is closed and nothing waits.
func (t *activityTap) deliver() {
	defer close(t.done)
	for {
		t.mu.Lock()
		if len(t.queue) == 0 {
			stopping := t.stopping
			t.mu.Unlock()
			if stopping {
				return
			}
			<-t.wake
			continue
		}
		a := t.queue[0]
		t.queue = t.queue[1:]
		t.calling = time.Now()
		t.mu.Unlock()
		t.call(a)
		t.mu.Lock()
		t.calling = time.Time{}
		t.mu.Unlock()
	}
}

// call hands one activity to the callback. A panic in it is recovered and
// that activity dropped, so a bug in the consumer never ends the process the
// run belongs to (a drive, with its harnesses' groups still running); the
// activities after it are still handed on.
func (t *activityTap) call(a Activity) {
	defer func() { _ = recover() }()
	t.on(a)
}

// Close reads a last line the stream did not end, then waits for the callback
// to take everything waiting. It gives up only on a call of the callback that
// has run for activityDrain, dropping whatever still waits, so a callback that
// blocks holds the run's end that long at most. No call begins after Close has
// returned, but the one it gave up on may still be running and return after
// it. A nil tap's Close does nothing.
func (t *activityTap) Close() {
	if t == nil {
		return
	}
	t.endLine()
	t.mu.Lock()
	t.stopping = true
	t.mu.Unlock()
	select {
	case t.wake <- struct{}{}:
	default:
	}
	look := time.NewTicker(activityLook)
	defer look.Stop()
	for {
		select {
		case <-t.done:
			return
		case <-look.C:
			t.mu.Lock()
			stuck := !t.calling.IsZero() && time.Since(t.calling) >= activityDrain
			if stuck {
				// Dropped while the call is in progress, so the deliverer
				// finds nothing when it returns, and ends.
				t.queue = nil
			}
			t.mu.Unlock()
			if stuck {
				return
			}
		}
	}
}
