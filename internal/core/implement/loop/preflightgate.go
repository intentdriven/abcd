package loop

// preflightgate.go reads the load gate's own lines out of a lane's preflight
// as they are written, so a screen can say the preflight waits at the gate
// rather than leave the lane looking idle (iss-2612111525367881's run: a
// landing preflight queued 15 minutes behind other runs drew nothing).

import (
	"bytes"
	"io"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// gateWaiting begins each line the gate writes while it holds a run back;
// gateOpen names the lines it writes as it lets one through. gateAhead and
// gateOne read how many runs stand ahead, in the words the gate's
// waitConditions writes (a test in the cli package feeds this its real
// lines through GateNoteForTest, so a reworded gate fails it).
const gateWaiting = "waiting for capacity:"

var (
	gateOpen  = regexp.MustCompile(`^(load|narrow|race) gate open\b`)
	gateAhead = regexp.MustCompile(`(\d+) (?:narrow runs are running or queued ahead|waiters are ahead|make preflights are running)`)
	gateOne   = regexp.MustCompile(`a narrow run is running or queued ahead|another waiter is ahead|another waiter holds the gate|another make preflight is running`)
)

// PreflightGateOpen is the cause of the still-running event a lane's
// preflight emits as the load gate lets it through: never empty, so the
// screen tells it from a still-running event that says nothing of the gate
// (a long call's heartbeat), which leaves what the gate last said standing.
const PreflightGateOpen = "let through the load gate"

// The words check-tests opens its line with as a stage begins to wait for the
// check directory and as that wait ends (internal/testreuse's WaitingLine and
// NoLongerWaitingLine; a test of this package feeds this both).
const (
	checkWaiting    = "check-tests: waiting for another check"
	checkNotWaiting = "check-tests: no longer waiting for the check directory"
)

// preflightTurn is what one line of a preflight's output says of a wait for its
// turn, at a load gate or for the check directory: ok with waiting while one
// begins or goes on, ok without it as one ends, and not ok for any other line.
// A line counts only from its first column: a test's log is indented and a
// quoted audit run is prefixed, and neither is the preflight's own wait.
func preflightTurn(line string) (waiting, ok bool) {
	switch {
	case strings.HasPrefix(line, gateWaiting), strings.HasPrefix(line, checkWaiting):
		return true, true
	case gateOpen.MatchString(line), strings.HasPrefix(line, checkNotWaiting):
		return false, true
	}
	return false, false
}

// gateNote is what one line of a preflight's output says of the load gate:
// ok with a short note while the gate holds the run back ("waiting for the
// load gate, 5 ahead"), ok with PreflightGateOpen once it lets it through,
// and not ok for any other line.
func gateNote(line string) (note string, ok bool) {
	line = strings.TrimSpace(line)
	if gateOpen.MatchString(line) {
		return PreflightGateOpen, true
	}
	if !strings.HasPrefix(line, gateWaiting) {
		return "", false
	}
	note = "waiting for the load gate"
	ahead := 0
	for _, m := range gateAhead.FindAllStringSubmatch(line, -1) {
		if n, err := strconv.Atoi(m[1]); err == nil {
			ahead = max(ahead, n)
		}
	}
	if ahead == 0 && gateOne.MatchString(line) {
		ahead = 1
	}
	if ahead > 0 {
		note += ", " + strconv.Itoa(ahead) + " ahead"
	}
	return note, true
}

// GateNoteForTest is gateNote, for the cli package's test that feeds it the
// load gate's own lines.
func GateNoteForTest(line string) (note string, ok bool) { return gateNote(line) }

// WatchPreflightTurns is w with opened called at each line of a preflight's
// output that says a load gate let it through, and turn at each that says a
// wait for its turn begins, goes on or ends (preflightTurn), opened first on a
// line that says both. Both are called on the goroutine writing the line, and
// more than once.
func WatchPreflightTurns(w io.Writer, opened func(), turn func(waiting bool)) io.Writer {
	return &gateWatch{w: w, line: func(line string) {
		if gateOpen.MatchString(line) {
			opened()
		}
		if waiting, ok := preflightTurn(line); ok {
			turn(waiting)
		}
	}}
}

// gateWatch passes every byte on to w, hands line each whole line, and hands
// say each change in what the gate's lines say; either may be nil. It is safe
// for the preflight's two streams to write at once.
type gateWatch struct {
	w    io.Writer
	say  func(note string)
	line func(line string)
	mu   sync.Mutex
	part []byte
	// long is set from a line's passing gateLineBound to its end: the rest
	// of that line is no line of the gate's either.
	long bool
	last *string
}

// gateLineBound is the most of one line gateWatch holds while it waits for
// the line's end; a longer line is no line of the gate's, to its end.
const gateLineBound = 4096

func (g *gateWatch) Write(p []byte) (int, error) {
	n, err := g.w.Write(p)
	g.mu.Lock()
	var notes, lines []string
	rest := p[:n]
	for len(rest) > 0 {
		i := bytes.IndexByte(rest, '\n')
		if i < 0 {
			if !g.long && len(g.part)+len(rest) <= gateLineBound {
				g.part = append(g.part, rest...)
			} else {
				g.part, g.long = g.part[:0], true
			}
			break
		}
		line := append(g.part, rest[:i]...)
		long := g.long || len(line) > gateLineBound
		g.part, g.long = g.part[:0], false
		rest = rest[i+1:]
		if long {
			continue
		}
		if g.line != nil {
			lines = append(lines, string(line))
		}
		if g.say == nil {
			continue
		}
		if note, ok := gateNote(string(line)); ok && (g.last == nil || *g.last != note) {
			g.last = &note
			notes = append(notes, note)
		}
	}
	g.mu.Unlock()
	for _, l := range lines {
		g.line(l)
	}
	for _, note := range notes {
		g.say(note)
	}
	return n, err
}

// PreflightOverran is the error a drive's preflight returns when the drive
// ended it: Bound had been counted since its load gate let it through, and
// Waited, its waits for a turn, had not been counted. It is no pass and no
// failure a fix round can act on, and running it again would hold the drive as
// long again, so the lane is handed back at once. Err is what the ended run
// answered.
type PreflightOverran struct {
	Bound  time.Duration
	Waited time.Duration
	Err    error
}

func (e *PreflightOverran) Error() string {
	return "its preflight was still running once " + e.Bound.String() + " had been counted since its load gate let it through, " +
		e.Waited.Round(time.Second).String() + " of waiting its turn at a gate or for the check directory not counted, so the drive ended it; that is no pass"
}

func (e *PreflightOverran) Unwrap() error { return e.Err }
