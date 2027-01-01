package runner

// gatesaid.go is what the serving abcd has to say of one launch's gate. The
// lines are abcd's own: the launch's result carries them apart from what the
// harness wrote, and the run's record keeps them under their own marker.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

const (
	// maxGateLines bounds the lines kept for one launch, gateOwnPlaces of them
	// kept for the server's own.
	maxGateLines  = 32
	gateOwnPlaces = 4
	// maxGateNamed bounds the directories left that one launch names, and
	// maxGateLine the bytes of one line.
	maxGateNamed = 3
	maxGateLine  = 1024
)

// gateLine is line as a launch's result carries it: one line, the person's home
// and a password in an address masked, and bounded. Every line of abcd's passes
// through here.
func gateLine(line string) string {
	line = termsafe.SanitizeLine(fsutil.RedactHome(gitutil.ScrubURLCredentials(line)))
	if cut := "..."; len(line) > maxGateLine {
		line = strings.ToValidUTF8(line[:maxGateLine-len(cut)], "") + cut
	}
	return line
}

// gateWhy is what stopped a removal, without the names err carries.
func gateWhy(err error) error {
	var path *fs.PathError
	if errors.As(err, &path) {
		return path.Err
	}
	var link *os.LinkError
	if errors.As(err, &link) {
		return link.Err
	}
	return err
}

// gateLines holds what there is to say, each line once. The sweep beside a
// launch says into it as well as the server.
type gateLines struct {
	mu    sync.Mutex
	lines []string
	// more says a line found no place.
	more bool
	// left counts the gate directories that stay for good, and named holds the
	// first of them.
	left  int
	named []string
}

// say keeps a line of the server's own.
func (g *gateLines) say(line string) { g.keep(line, maxGateLines) }

// keep keeps line where fewer than places lines are held.
func (g *gateLines) keep(line string, places int) {
	line = gateLine(line)
	g.mu.Lock()
	defer g.mu.Unlock()
	switch {
	case slices.Contains(g.lines, line):
	case len(g.lines) < places:
		g.lines = append(g.lines, line)
	default:
		g.more = true
	}
}

// relay keeps the lines abcd itself wrote on the standard error of a waiter it
// started: a release mark it could not put on or take off among them.
func (g *gateLines) relay(stderr string) {
	for _, line := range strings.Split(stderr, "\n") {
		if strings.HasPrefix(line, "abcd") {
			g.keep(line, maxGateLines-gateOwnPlaces)
		}
	}
}

// leftover counts a gate directory that stays for good, as a sweep finds it. A
// nil gateLines counts nothing.
func (g *gateLines) leftover(dir string, why error) {
	if g == nil {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.left++
	if len(g.named) < maxGateNamed {
		g.named = append(g.named, fmt.Sprintf("%q (%v)", fsutil.RedactHome(dir), gateWhy(why)))
	}
}

// take is every line to say: why this launch's directory stayed, where closed
// says it did, the lines kept, the directories left in one line, and a word
// where a line found no place.
func (g *gateLines) take(closed error) []string {
	var out []string
	if closed != nil {
		for _, err := range joined(closed) {
			out = append(out, gateLine("abcd: "+err.Error()))
		}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	out = append(out, g.lines...)
	if g.left > 0 {
		line := "abcd: 1 gate directory stays until it is removed by hand: "
		if g.left > 1 {
			line = fmt.Sprintf("abcd: %d gate directories stay until they are removed by hand: ", g.left)
		}
		line += strings.Join(g.named, "; ")
		if n := g.left - len(g.named); n > 0 {
			line += fmt.Sprintf("; and %d more", n)
		}
		out = append(out, gateLine(line))
	}
	if g.more {
		out = append(out, "abcd: the gate had more lines than are kept here")
	}
	return out
}

// joined is the errors err joins, or err alone.
func joined(err error) []error {
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		return j.Unwrap()
	}
	return []error{err}
}

// saidLines is what there is to say of the gate, closed being what Close
// returned. A nil server says nothing.
func (s *GateServer) saidLines(closed error) []string {
	if s == nil {
		return nil
	}
	return s.said.take(closed)
}
