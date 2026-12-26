package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/capture"
)

// capture_reported.go is the front door of the `reported_in` field
// (itd-2612251109551385): `capture --reported-in` names the outside report a
// new issue came from, and `capture reported` adds one to an open issue. Core
// judges the address and writes the sentence; no refusal repeats the value.

// reportedInFlag is the flag capture files a new issue's report address with.
const reportedInFlag = "reported-in"

const reportedInFlagHelp = "the address of the outside report the issue came from, in origin's repository " +
	"(a numbered issue, pull request or discussion); repeat for more; the release note acknowledges the reporter"

// writeReportedIn names the report addresses a record now holds, when it holds
// any.
func writeReportedIn(w io.Writer, addrs []string) {
	if len(addrs) > 0 {
		fmt.Fprintf(w, "  reported in: %s\n", wholeField(summaryFrame(w, false), strings.Join(addrs, ", ")))
	}
}

// newCaptureReportedCommand builds `capture reported <iss-N> <address>`.
func newCaptureReportedCommand(asJSON *bool) *cobra.Command {
	return &cobra.Command{
		Use:  "reported <iss-N> <address>",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := captureLedgerRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd capture reported", repoRoot); err != nil {
				return err
			}
			res, err := capture.AddReport(capture.ReportRequest{RepoRoot: repoRoot, ID: args[0], Address: args[1]})
			if err != nil {
				return captureRefusal("reported", err)
			}
			return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, res, func(w io.Writer) {
				verb := "report address added"
				if res.AlreadyThere {
					verb = "already holds that address, nothing written"
				}
				fmt.Fprintf(w, "%s  %s (stays %s) — %s\n", res.ID, verb, res.Status, wholeField(summaryFrame(w, false), res.Path))
				writeReportedIn(w, res.ReportedIn)
			})
		},
	}
}
