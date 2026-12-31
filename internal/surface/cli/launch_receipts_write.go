package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/dryrun"
	"github.com/intentdriven/abcd/internal/core/lint"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/release"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// newLaunchReceiptsWriteCommand builds `abcd launch receipts write`
// (iss-2612130843500460): it writes each required gate's receipt for HEAD, the
// roll, from its reviewer's return, computing what the cut used to write by
// hand — the manifest hash, the policy, the category tally and carriedFrom —
// with the functions the release gate judges with (lint.PlanReceiptWrite),
// and keeps a receipt only once the gate admits it (lint.WriteReceipts).
//
// Its --dry-run is the launch family's practice run (dryrun.go), as `launch
// ship --changelog-json` has: it composes the receipts through the same plan
// the real run writes from and writes nothing, so the practice run and the
// real write cannot disagree about the returns (dcn-2612131315476864). The
// real write creates each receipt exclusively and keeps it only
// once the release gate admits it.
//
// Exit codes:
//
//   - 0 — every receipt was written and the release gate admits it (or, with
//     --dry-run, every receipt would be).
//   - 1 — the gate would refuse the receipts, or a receipt already names
//     HEAD; the report names each problem and nothing was written.
//   - 2 — malformed input, a return missing or extra, HEAD no untagged roll,
//     a --read or --fix that is not a commit on HEAD's first-parent line, or
//     a repository that cannot be read. Nothing was written.
func newLaunchReceiptsWriteCommand(asJSON *bool) *cobra.Command {
	var returns, fixes []string
	var read string
	var dryRun bool
	cmd := &cobra.Command{
		Use: "write --return-json <gate>=<file> [--return-json <gate>=<file>...] [--read <sha>] [--fix [<gate>=]<sha>...] [--dry-run]",
		Long: "Write each required gate's receipt for HEAD, the roll, from its reviewer's return. The\n" +
			"return carries the judge model, the tier and each finding with its disposition; the\n" +
			"receipt's subject, policy, manifest hash, category tally and carriedFrom are computed\n" +
			"here, by the functions the release gate judges with, and a written receipt is judged by\n" +
			"that gate before it is kept.\n\n" +
			"--read names the commit the reviewers read when it is not HEAD: the receipts then carry\n" +
			"it as carriedFrom, and every commit after it that changes a path a written gate reads\n" +
			"must be named with --fix, a commit whose changes that gate's reviewer read again:\n" +
			"--fix <sha> for every gate written, --fix <gate>=<sha> for one. --dry-run composes the\n" +
			"receipts and writes nothing; it does not run the release gate over receipts already\n" +
			"kept at HEAD, which the write does.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const verb = "abcd launch receipts write"
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			if _, err := launchArtefact(verb, cwd); err != nil {
				return err
			}
			root, err := gitutil.CheckoutRoot(cwd, "the release receipts")
			if err != nil {
				return refused(2, refusal.LaunchOutsideCheckout, verb+": "+scrubPaths(err))
			}
			raw, err := readReceiptReturns(cwd, returns)
			if err != nil {
				return refused(2, refusal.LaunchInvalidReturn, verb+": "+termsafe.Sanitize(scrubPaths(err))+" (nothing was written)")
			}
			req := lint.ReceiptWriteRequest{Returns: raw, Read: read, Fixes: fixes, Now: time.Now()}
			planned, err := lint.PlanReceiptWrite(root, req, func(commit string) ([]string, error) {
				return release.CutOutputsAt(root, commit)
			})
			if err != nil {
				return refused(2, refusal.LaunchReceiptsRefused, verb+": "+termsafe.Sanitize(scrubPaths(err))+" (nothing was written)")
			}
			if len(planned.Problems) > 0 {
				if rerr := render(cmd.OutOrStdout(), *asJSON, planned, func(w io.Writer) {
					renderReceiptWrite(w, verb, planned)
				}); rerr != nil {
					return rerr
				}
				return exitWith(1, refusal.None, "")
			}
			plan := dryrun.Plan{}
			for _, p := range planned.Receipts {
				plan.Writes = append(plan.Writes, dryrun.Write{Path: p.Path, Action: dryrun.Create, Bytes: len(p.Content), Content: p.Content})
			}
			if dryRun {
				return renderDryRun(cmd.OutOrStdout(), *asJSON, verb, planned, plan, func(w io.Writer) {
					renderReceiptWritePlan(w, planned)
				})
			}
			done, err := lint.WriteReceipts(root, planned)
			if err != nil {
				return refused(2, refusal.LaunchReceiptsRefused, verb+": "+termsafe.Sanitize(scrubPaths(err))+" (nothing was kept)")
			}
			if rerr := render(cmd.OutOrStdout(), *asJSON, done, func(w io.Writer) {
				renderReceiptWrite(w, verb, done)
			}); rerr != nil {
				return rerr
			}
			if !done.Written {
				return exitWith(1, refusal.None, "")
			}
			return nil
		},
	}
	cmd.Flags().StringArrayVar(&returns, "return-json", nil,
		"a required gate's reviewer return, as <gate>=<file>; once per gate the release workflow requires")
	cmd.Flags().StringVar(&read, "read", "",
		"the full sha of the commit the reviewers read, when it is not HEAD; the receipts carry it as carriedFrom")
	cmd.Flags().StringArrayVar(&fixes, "fix", nil,
		"a commit after --read whose changes the reviewers read again, as <sha> for every gate written or <gate>=<sha> for one; once per commit")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, dryRunFlagUsage)
	return cmd
}

// readReceiptReturns reads each --return-json <gate>=<file>: a gate named
// once, and a file read guarded within the return's bound — never stdin, so
// two returns cannot both claim it and a practice run and the real write read
// the same bytes. It returns the raw returns by gate.
func readReceiptReturns(cwd string, specs []string) (map[string][]byte, error) {
	if len(specs) == 0 {
		return nil, fmt.Errorf("--return-json <gate>=<file> is required, once per gate the release workflow requires")
	}
	raw := map[string][]byte{}
	for _, s := range specs {
		gate, file, ok := strings.Cut(s, "=")
		if !ok || gate == "" || file == "" {
			return nil, fmt.Errorf("--return-json %q is not <gate>=<file>", s)
		}
		if file == "-" {
			return nil, fmt.Errorf("--return-json %s=- reads stdin; name the file the return is in", gate)
		}
		if _, dup := raw[gate]; dup {
			return nil, fmt.Errorf("--return-json names %s twice", gate)
		}
		abs := file
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(cwd, file)
		}
		data, err := fsutil.ReadGuarded(abs, lint.MaxReceiptReturnBytes)
		if err != nil {
			return nil, fmt.Errorf("reading the return for %s: %w", gate, err)
		}
		raw[gate] = data
	}
	return raw, nil
}

// renderReceiptWritePlan is a dry run's own lines: what each receipt records.
// Gate names come from the release workflow, so each is sanitised.
func renderReceiptWritePlan(w io.Writer, p lint.ReceiptWrite) {
	wf := summaryFrame(w, false)
	head := "for " + p.Commit + " (v" + p.Version + ")"
	if p.CarriedFrom != "" {
		distinct := map[string]bool{}
		for _, shas := range p.Fixes {
			for _, s := range shas {
				distinct[s] = true
			}
		}
		head += fmt.Sprintf(", carried from %s over %d fix commit(s)", p.CarriedFrom, len(distinct))
	}
	fmt.Fprintf(w, "  %s\n", wholeField(wf, head))
	for _, r := range p.Receipts {
		fmt.Fprintf(w, "  - %s\n", wholeField(wf, fmt.Sprintf("%s: PROMOTE, %d finding(s)%s", r.Gate, r.Findings, categoryTally(r.Categories))))
	}
}

// renderReceiptWrite is the report of a write, or of a plan the gate would
// refuse: each receipt, then each problem.
func renderReceiptWrite(w io.Writer, verb string, p lint.ReceiptWrite) {
	switch {
	case p.Written:
		fmt.Fprintf(w, "%s — wrote %d receipt(s)\n", verb, len(p.Receipts))
	default:
		fmt.Fprintf(w, "%s — REFUSED: nothing was written\n", verb)
	}
	renderReceiptWritePlan(w, p)
	wf := summaryFrame(w, false)
	for _, r := range p.Receipts {
		if p.Written {
			fmt.Fprintf(w, "    %s\n", wholeField(wf, r.Path))
		}
	}
	for _, pr := range p.Problems {
		label := pr.Gate
		if label == "" {
			label = "gate"
		}
		fmt.Fprintf(w, "  - %s\n", wholeField(wf, label+": "+scrubMessage(pr.Message)))
	}
	if p.Written {
		fmt.Fprintln(w, "  commit the receipts on top of the roll, then run `abcd launch receipts`.")
		fmt.Fprintln(w, "  "+release.CommitPlace)
	}
}

// categoryTally renders a receipt's categories as ` (false-claim 3, …)`.
func categoryTally(cats map[string]int) string {
	if len(cats) == 0 {
		return ""
	}
	names := make([]string, 0, len(cats))
	for k := range cats {
		names = append(names, k)
	}
	sort.Strings(names)
	parts := make([]string, 0, len(names))
	for _, k := range names {
		parts = append(parts, fmt.Sprintf("%s %d", k, cats[k]))
	}
	return " (" + strings.Join(parts, ", ") + ")"
}
