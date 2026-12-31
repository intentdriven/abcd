package runner

// gatesaid.go is what the serving abcd has to say of one launch's gate. The
// lines follow the launch's own error text, which the run's record keeps.

import (
	"bytes"
	"slices"
	"strings"
	"sync"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// maxGateLines bounds the lines kept for one launch.
const maxGateLines = 32

// gateLines holds those lines, each once. The sweep beside a launch says into
// it as well as the server.
type gateLines struct {
	mu    sync.Mutex
	lines []string
}

func (g *gateLines) say(line string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.lines) < maxGateLines && !slices.Contains(g.lines, line) {
		g.lines = append(g.lines, line)
	}
}

// relay keeps the lines abcd itself wrote on the standard error of a waiter it
// started: a release mark it could not put on or take off among them.
func (g *gateLines) relay(stderr string) {
	for _, line := range strings.Split(stderr, "\n") {
		if strings.HasPrefix(line, "abcd") {
			g.say(termsafe.Sanitize(fsutil.RedactHome(line)))
		}
	}
}

// appendSaid writes onto out, the launch's error text, why the directory
// stayed, where closed says it did, and each line kept, each on its own. A nil
// server writes nothing.
func (s *GateServer) appendSaid(out *bytes.Buffer, closed error) {
	if s == nil {
		return
	}
	s.said.mu.Lock()
	lines := slices.Clone(s.said.lines)
	s.said.mu.Unlock()
	if closed != nil {
		lines = append([]string{"abcd: " + closed.Error()}, lines...)
	}
	if len(lines) == 0 {
		return
	}
	if n := out.Len(); n > 0 && out.Bytes()[n-1] != '\n' {
		out.WriteByte('\n')
	}
	for _, line := range lines {
		out.WriteString(line + "\n")
	}
}
