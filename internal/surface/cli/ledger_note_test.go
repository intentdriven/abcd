package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/spf13/cobra"
)

// TestLedgerLineIsHeldBesideTheRunNotInItsStderr: a text run's ledger line is
// written after what the run drew, and still when the run refuses, while the
// run's stderr stays the very writer it was given, so a verb that asks whether
// its stderr is a terminal still reads the terminal.
func TestLedgerLineIsHeldBesideTheRunNotInItsStderr(t *testing.T) {
	for _, refuse := range []bool{false, true} {
		var both bytes.Buffer
		var seen io.Writer
		cmd := &cobra.Command{Use: "x", SilenceErrors: true, SilenceUsage: true, RunE: func(c *cobra.Command, _ []string) error {
			seen = c.ErrOrStderr()
			sayLedger(c, "abcd x: ledger of here")
			fmt.Fprintln(c.OutOrStdout(), "the summary")
			if refuse {
				return errors.New("refused")
			}
			return nil
		}}
		cmd.SetOut(&both)
		cmd.SetErr(&both)
		cmd.SetArgs([]string{})
		installLedgerNotes(cmd, false)
		err := cmd.Execute()
		if (err != nil) != refuse {
			t.Fatalf("refuse=%v: the run returned %v", refuse, err)
		}
		if seen != io.Writer(&both) {
			t.Errorf("refuse=%v: the run's stderr is %T, not the writer it was given, so a terminal check on it reads no terminal", refuse, seen)
		}
		if got := both.String(); got != "the summary\nabcd x: ledger of here\n" {
			t.Errorf("refuse=%v: the ledger line does not follow what the run drew: %q", refuse, got)
		}
		if _, held := heldLedgerLines.Load(cmd); held {
			t.Errorf("refuse=%v: the run's held lines outlive it", refuse)
		}
	}
}
