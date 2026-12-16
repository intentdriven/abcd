package matrix

// loadtools.go runs the system's own tools for the load recorder's gauges
// (machineload.Tool). They share one process group that abcd's supervisor leads
// (procgroup) and that the run's records name (groups.go), so whatever a tool
// does, it is gone once the recorder has stopped, once abcd is, killed outright
// included, or once the backstop has passed; and each is killed by itself when
// its reading's time is up. One group for all of them keeps the run's records to
// one entry and a reading's cost to the tools' own. None is asked for an
// administrator's right.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/intentdriven/abcd/internal/procgroup"
)

// maxToolBytes bounds what is read of a tool's output. The largest, the graphics
// driver's entry, is some tens of KiB.
const maxToolBytes = 4 << 20

// toolOutput keeps the first maxToolBytes written to it and says whether there
// were more.
type toolOutput struct {
	buf  bytes.Buffer
	over bool
}

func (o *toolOutput) Write(p []byte) (int, error) {
	kept := p
	if room := maxToolBytes - o.buf.Len(); len(p) > room {
		o.over, kept = true, p[:room]
	}
	o.buf.Write(kept)
	return len(p), nil
}

// toolbox holds the group its tools run in, made with the first of them.
type toolbox struct {
	// ctx names who records the group (procgroup.OnGroup).
	ctx      context.Context
	backstop time.Duration

	mu     sync.Mutex
	group  *procgroup.Supervisor
	closed bool
}

func (b *toolbox) led() (*procgroup.Supervisor, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil, errors.New("the reading of the machine has ended")
	}
	if b.group == nil {
		g, err := procgroup.Supervise(b.ctx, b.backstop)
		if err != nil {
			return nil, fmt.Errorf("the system's tools cannot be run held to abcd: %w", err)
		}
		b.group = g
	}
	return b.group, nil
}

// run is the box's machineload.Tool.
func (b *toolbox) run(ctx context.Context, path string, args ...string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	group, err := b.led()
	if err != nil {
		return nil, err
	}
	// #nosec G204 -- a system tool by its absolute path, its arguments abcd's own.
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir, cmd.Env, cmd.WaitDelay = "/", []string{"LC_ALL=C"}, time.Second
	group.Take(cmd)
	var out, said toolOutput
	err = procgroup.RunToEOF(ctx, cmd, &out, &said)
	name := filepath.Base(path)
	var exit *exec.ExitError
	switch {
	case err == nil && out.over:
		return nil, fmt.Errorf("%s wrote more than %d bytes", name, maxToolBytes)
	case errors.As(err, &exit) && ctx.Err() == nil:
		if words := strings.TrimSpace(said.buf.String()); words != "" {
			err = fmt.Errorf("%w: %s", err, words)
		}
		return out.buf.Bytes(), fmt.Errorf("%s failed: %w", name, err)
	case err != nil:
		return nil, fmt.Errorf("%s could not be run: %w", name, err)
	}
	return out.buf.Bytes(), nil
}

// close ends the group and everything in it; the box runs nothing after it.
func (b *toolbox) close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
	if b.group != nil {
		b.group.End()
	}
}
