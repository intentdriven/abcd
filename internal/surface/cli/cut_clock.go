package cli

import (
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/dryrun"
	"github.com/intentdriven/abcd/internal/core/reflect"
	"github.com/spf13/cobra"
)

// cutClock times the phases of a release cut that this run of `abcd launch`
// makes, into the main checkout's cut-timing log (reflect.RecordCutPhase,
// iss-2612170911480630), so `abcd reflect` can show the cut beside the
// previous one. The cut is named by its base, the newest release tag, which
// is known before any phase runs. A nil clock times nothing: a practice run
// writes nothing, timing included. A failed record is one line on stderr,
// never a refusal.
type cutClock struct {
	root, base string
	stderr     io.Writer
	phase      string
	start      time.Time
}

// newCutClock is the clock for a cut of the repository at root, nil where the
// base cannot be read, so the cut is never timed under a wrong name.
func newCutClock(cmd *cobra.Command, root string) *cutClock {
	tag, found, err := changelog.LatestReleaseTag(root)
	if err != nil {
		return nil
	}
	c := &cutClock{root: root, stderr: cmd.ErrOrStderr()}
	if found {
		c.base = tag.Tag()
	}
	return c
}

// begin starts phase.
func (c *cutClock) begin(phase string) {
	if c == nil {
		return
	}
	c.phase, c.start = phase, time.Now()
}

// end records the open phase, if any, as done or refused.
func (c *cutClock) end(refused bool) {
	if c == nil || c.phase == "" {
		return
	}
	p := reflect.CutPhase{Base: c.base, Phase: c.phase, Start: c.start.UTC(), End: time.Now().UTC(), Refused: refused}
	c.phase = ""
	if err := reflect.RecordCutPhase(c.root, p); err != nil {
		fmt.Fprintf(c.stderr, "abcd launch: the cut's %s phase was not timed: %s\n", p.Phase, scrubPaths(err))
	}
}

// close records a phase still open as refused: deferred, it times a phase a
// refusal returned from.
func (c *cutClock) close() { c.end(true) }

// cutTimingLineBytes is about one timed phase's line in the log.
const cutTimingLineBytes = 150

// cutTimingWrite is the timing log in a practice run's plan: the real run
// appends a line for each of phases it times, in the main checkout. The path
// is named from root when the log is inside it, and as the main checkout's
// otherwise, so no directory above root is named. ok is false where the
// writer would refuse the log, which the real run then leaves alone.
func cutTimingWrite(root string, phases int) (w dryrun.Write, ok bool) {
	size, exists, ok := reflect.CutTimingState(root)
	if !ok {
		return dryrun.Write{}, false
	}
	rel, err := filepath.Rel(root, reflect.CutTimingPath(root))
	if err != nil || !filepath.IsLocal(rel) {
		rel = cutTimingMainLabel + reflect.CutTimingRel
	}
	w = dryrun.Write{Path: filepath.ToSlash(rel), Action: dryrun.Create, Bytes: phases * cutTimingLineBytes}
	if exists {
		w.Action, w.Bytes = dryrun.Replace, w.Bytes+int(size)
	}
	return w, true
}

// cutTimingMainLabel stands for the main checkout in a planned path read from
// a linked worktree.
const cutTimingMainLabel = "<main checkout>/"

// drop forgets the open phase, timing nothing: a refusal of the verb's own
// input writes nothing (the dry-run rule).
func (c *cutClock) drop() {
	if c != nil {
		c.phase = ""
	}
}
