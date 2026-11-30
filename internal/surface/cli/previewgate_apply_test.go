package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// previewgate_apply_test.go — iss-2611281623098395, step 2: the verbs whose
// preview existed before the gate (capture migrate, sweep and reserve --sweep
// without --apply, ahoy worktree prune --dry-run) stand their real run on that
// preview's receipt, as the step-1 verbs stand theirs on --dry-run's.

// TestAReportOnlyRunKeysAsTheApplyItAdmits: on a verb whose dry run is its
// run without --apply, the two calls key alike and the real run named is the
// call with --apply; a --yes that names worktrees is part of the call, and is
// typed back once a name.
func TestAReportOnlyRunKeysAsTheApplyItAdmits(t *testing.T) {
	root := &cobra.Command{Use: "abcd"}
	sweepCmd := &cobra.Command{Use: "sweep", RunE: func(*cobra.Command, []string) error { return nil }}
	sweepCmd.Flags().Bool("apply", false, "")
	sweepCmd.Flags().Int("older-than", 7, "")
	pruneCmd := &cobra.Command{Use: "prune", RunE: func(*cobra.Command, []string) error { return nil }}
	pruneCmd.Flags().Bool("dry-run", false, "")
	pruneCmd.Flags().StringArray("yes", nil, "")
	root.AddCommand(sweepCmd, pruneCmd)

	if err := sweepCmd.ParseFlags([]string{"--older-than", "9"}); err != nil {
		t.Fatal(err)
	}
	dry := previewCall(sweepCmd, nil)
	if got, want := previewAgain(sweepCmd, nil), "abcd sweep --older-than 9 --apply"; got != want {
		t.Errorf("the report admits %q, want %q", got, want)
	}
	if got, want := previewDryRun(sweepCmd, nil), "abcd sweep --older-than 9"; got != want {
		t.Errorf("the dry run reads %q, want %q", got, want)
	}
	if err := sweepCmd.ParseFlags([]string{"--apply"}); err != nil {
		t.Fatal(err)
	}
	if real := previewCall(sweepCmd, nil); !slices.Equal(real.Args, dry.Args) || real.Command != dry.Command {
		t.Errorf("--apply keys as %+v, its report as %+v; they must be one call", real, dry)
	}

	if err := pruneCmd.ParseFlags([]string{"--yes", "idle", "--yes", "old one", "--dry-run"}); err != nil {
		t.Fatal(err)
	}
	if call := previewCall(pruneCmd, nil); len(call.Args) != 1 || !strings.HasPrefix(call.Args[0], "--yes=") {
		t.Errorf("prune's --yes names worktrees and must key the call: %+v", call)
	}
	if got, want := previewAgain(pruneCmd, nil), "abcd prune --yes idle --yes 'old one'"; got != want {
		t.Errorf("the prune admitted reads %q, want %q", got, want)
	}
}
