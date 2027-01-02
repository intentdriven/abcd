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

// WatchGateOpening is w with opened called as a line of a preflight's output
// says its load gate let it through (gateNote), on the goroutine writing it.
// opened may be called again by a later gate's lines, so it acts once itself.
func WatchGateOpening(w io.Writer, opened func()) io.Writer {
	return &gateWatch{w: w, say: func(note string) {
		if note == PreflightGateOpen {
			opened()
		}
	}}
}

// gateWatch passes every byte on to w and hands say each change in what the
// gate's lines say, a line at a time. It is safe for the preflight's two
// streams to write at once.
type gateWatch struct {
	w    io.Writer
	say  func(note string)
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
	var notes []string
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
		if note, ok := gateNote(string(line)); ok && (g.last == nil || *g.last != note) {
			g.last = &note
			notes = append(notes, note)
		}
	}
	g.mu.Unlock()
	for _, note := range notes {
		g.say(note)
	}
	return n, err
}

// PreflightOverran is the error a drive's preflight returns when the preflight
// was still running Bound after its load gate let it through, and the drive
// ended it. It is no pass and no failure a fix round can act on, and running it
// again would hold the drive as long again, so the lane is handed back at once.
// Err is what the ended run answered.
type PreflightOverran struct {
	Bound time.Duration
	Err   error
}

func (e *PreflightOverran) Error() string {
	return "its preflight was still running " + e.Bound.String() + " after its load gate let it through, so the drive ended it; that is no pass"
}

func (e *PreflightOverran) Unwrap() error { return e.Err }
