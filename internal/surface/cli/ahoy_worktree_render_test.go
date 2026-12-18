package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
)

// TestWorktreeRowsDrawGitsWordsTerminalSafe: a branch name, a lock reason and
// a path come from git and the checkout, so a control byte in one is not
// drawn to the terminal.
func TestWorktreeRowsDrawGitsWordsTerminalSafe(t *testing.T) {
	var out bytes.Buffer
	renderWorktreeRows(&out, []worktree.Row{{
		Name: "w", Branch: "b\x1b[31mred", Where: "here", Path: "/p\x1b]0;x\x07",
		Locked: true, LockReason: "why\x1b[2J", Reason: "",
	}})
	if got := out.String(); strings.ContainsRune(got, 0x1b) || strings.ContainsRune(got, 0x07) {
		t.Errorf("a control byte reached the terminal: %q", got)
	}
}
