package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// The line naming the ledger a verb addressed (iss-2609202053570475) goes to
// stderr. Written as the verb started, it came ahead of the verb's summary, so
// in a terminal the output no longer opened with the summary's title block.
// For a text run it is held instead and written when the run ends: after the
// summary when the run succeeds, and ahead of a refusal's message when it does
// not, since the front door prints that message only after the run returns.

// heldNotes is the stderr of a text run while its ledger line is held: every
// other write passes straight through.
type heldNotes struct {
	io.Writer
	lines []string
}

// installLedgerNotes is the root's pre-run hook for a text run: it gives the
// command about to run a stderr that holds its ledger line, and wraps its run
// so the line is written as the run ends, however it ends. Under --json the
// identity is the envelope's `ledger` member and nothing is held.
func installLedgerNotes(cmd *cobra.Command, asJSON bool) {
	if asJSON {
		return
	}
	run, restore := cmd.RunE, cmd.RunE
	if run == nil && cmd.Run != nil {
		plain := cmd.Run
		run = func(c *cobra.Command, args []string) error { plain(c, args); return nil }
	}
	if run == nil {
		return
	}
	stderr := cmd.ErrOrStderr()
	// A root executed again keeps the stderr of the run before: it is taken
	// off rather than wrapped a second time.
	if h, ok := stderr.(*heldNotes); ok {
		stderr = h.Writer
	}
	h := &heldNotes{Writer: stderr}
	cmd.SetErr(h)
	cmd.RunE = func(c *cobra.Command, args []string) error {
		cmd.RunE = restore
		defer func() {
			cmd.SetErr(stderr)
			for _, line := range h.lines {
				fmt.Fprintln(stderr, line)
			}
		}()
		return run(c, args)
	}
}

// sayLedger writes line, the one naming the ledger cmd addressed, to cmd's
// stderr: held for the run's end when the run holds it, at once otherwise.
func sayLedger(cmd *cobra.Command, line string) {
	if h, ok := cmd.ErrOrStderr().(*heldNotes); ok {
		h.lines = append(h.lines, line)
		return
	}
	fmt.Fprintln(cmd.ErrOrStderr(), line)
}
