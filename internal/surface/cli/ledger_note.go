package cli

import (
	"fmt"
	"sync"

	"github.com/spf13/cobra"
)

// The line naming the ledger a verb addressed (iss-2609202053570475) goes to
// stderr. Written as the verb started, it came ahead of the verb's summary, so
// in a terminal the output no longer opened with the summary's title block.
// For a text run it is held instead and written when the run ends: after the
// summary when the run succeeds, and ahead of a refusal's message when it does
// not, since the front door prints that message only after the run returns.
//
// The held lines live beside the command, never in a wrapper around its
// stderr: a verb asks whether its stderr is a terminal (the connect picker,
// the class question, the question drawer), and a wrapper would answer no.

// heldLedgerLines holds, for each command running a text run, the ledger
// lines it said, until the run ends.
var heldLedgerLines sync.Map // *cobra.Command -> *ledgerLines

type ledgerLines struct {
	mu    sync.Mutex
	lines []string
}

// installLedgerNotes is the root's pre-run hook for a text run: it holds the
// ledger lines the command about to run says, and wraps its run so they are
// written to its stderr as the run ends, however it ends. Under --json the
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
	held := &ledgerLines{}
	heldLedgerLines.Store(cmd, held)
	cmd.RunE = func(c *cobra.Command, args []string) error {
		cmd.RunE = restore
		defer func() {
			heldLedgerLines.Delete(cmd)
			held.mu.Lock()
			defer held.mu.Unlock()
			for _, line := range held.lines {
				fmt.Fprintln(cmd.ErrOrStderr(), line)
			}
		}()
		return run(c, args)
	}
}

// sayLedger writes line, the one naming the ledger cmd addressed, to cmd's
// stderr: held for the run's end when the run holds it, at once otherwise.
func sayLedger(cmd *cobra.Command, line string) {
	if v, ok := heldLedgerLines.Load(cmd); ok {
		held := v.(*ledgerLines)
		held.mu.Lock()
		held.lines = append(held.lines, line)
		held.mu.Unlock()
		return
	}
	fmt.Fprintln(cmd.ErrOrStderr(), line)
}
