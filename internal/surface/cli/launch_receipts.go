package cli

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/lint"
	"github.com/intentdriven/abcd/internal/core/release"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// newLaunchReceiptsCommand builds `abcd launch receipts` (itd-93 AC7, iss-327):
// the release job's receipt gate, run locally on the release branch before the
// merge. A red result here costs an amend; the same result in the release job
// costs a release run.
//
// It is the release job's reader, not a model of it (lint.CheckReleaseReceipts):
// the content commit is derived from the receipts directory the way the job
// derives it, the required gates are read from the committed release workflow
// the job runs, and the verdict is the job's own check. So the two cannot
// disagree about a repository state, and a test holds them to that.
//
// Exit codes:
//
//   - 0 — the release job's receipt gate admits this state, or the release
//     workflow arms no receipt gate (nothing is required).
//   - 1 — it refuses; the report names each missing or non-PROMOTE receipt and
//     the commit it must name, each finding whose disposition the release gate
//     refuses, each uncommitted receipt or capture, and each gate whose reads
//     changed between the commit its receipt names and HEAD.
//   - 2 — a structural fault (the repository or its workflow could not be read).
//
// With --carry <sha> it carries the receipts instead (iss-2612022218233502):
// each required gate's receipt naming <sha> moves to HEAD when nothing that
// gate reads differs between the two commits (lint.CarryReceipts). It exits 0
// when every gate's receipt was carried, 1 when any was left, naming the paths
// its reviewer reads again, and 2 on a structural fault or a <sha> that is not
// an ancestor of HEAD.
func newLaunchReceiptsCommand(asJSON *bool) *cobra.Command {
	var carry string
	cmd := &cobra.Command{
		Use: "receipts [--carry <sha>]",
		Long: "Run the release job's receipt gate on this branch before the merge. It also refuses a\n" +
			"gate whose reads changed between the commit its receipt names and HEAD, naming the paths\n" +
			"and the carry, since the release job judges a receipt by the commit it names.\n\n" +
			"With --carry <sha>, carry the receipts instead: each required gate's receipt under\n" +
			".abcd/work/reviews/<sha>/ moves to HEAD, its subject rewritten to HEAD and carriedFrom\n" +
			"naming the commit its reviewer read, when no path that gate reads differs between <sha>\n" +
			"and HEAD as git stores them. <sha> must be an ancestor of HEAD, and what each gate reads is\n" +
			"read from HEAD's tree. A gate whose reads changed keeps its receipt where it was, and\n" +
			"the report names each changed path, so its reviewer reads only those. No gate reads the\n" +
			"working tier (.abcd/work/); the docs-currency reviewer reads none of the design record\n" +
			"(.abcd/development/) but its releases/ and release-gate/; the brief cross-check reads\n" +
			"neither docs/ nor the cut's own outputs (the changelog, the release page, the archived\n" +
			"release pages, the release digest, the catalog and the surface snapshot); any other gate\n" +
			"reads every path but the working tier. A receipt already naming HEAD is never replaced.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			if _, err := launchArtefact("abcd launch receipts", cwd); err != nil {
				return err
			}
			if cmd.Flags().Changed("carry") {
				return runReceiptsCarry(cmd, cwd, carry, *asJSON)
			}
			// The check reads the workflow, the config and the receipts at the
			// repository's root, so a run from a subdirectory judges the same
			// repository as one from the root, never a directory that arms nothing.
			root, err := gitutil.CheckoutRoot(cwd, "the release receipts")
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd launch receipts: " + scrubPaths(err)}
			}
			check, err := lint.CheckReleaseReceipts(root, func(commit string) ([]string, error) {
				return release.CutOutputsAt(root, commit)
			})
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd launch receipts: " + scrubPaths(err)}
			}
			if rerr := render(cmd.OutOrStdout(), *asJSON, check, func(w io.Writer) {
				renderReceiptCheck(w, check)
			}); rerr != nil {
				return rerr
			}
			if !check.Pass {
				return &exitError{Code: 1}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&carry, "carry", "",
		"the full sha the receipts name: move each gate's receipt to HEAD when nothing that gate reads changed since")
	cmd.AddCommand(newLaunchReceiptsWriteCommand(asJSON))
	return cmd
}

// runReceiptsCarry is `launch receipts --carry <sha>`: the carry, its report,
// and its exit code.
func runReceiptsCarry(cmd *cobra.Command, cwd, from string, asJSON bool) error {
	root, err := gitutil.CheckoutRoot(cwd, "the release receipts")
	if err != nil {
		return &exitError{Code: 2, Msg: "abcd launch receipts: " + scrubPaths(err)}
	}
	c, err := lint.CarryReceipts(root, from, func(commit string) ([]string, error) {
		return release.CutOutputsAt(root, commit)
	})
	if err != nil {
		return &exitError{Code: 2, Msg: "abcd launch receipts: --carry: " + termsafe.Sanitize(scrubPaths(err)) + " (nothing was moved)"}
	}
	if rerr := render(cmd.OutOrStdout(), asJSON, c, func(w io.Writer) { renderReceiptCarry(w, c) }); rerr != nil {
		return rerr
	}
	if !c.Complete() {
		return &exitError{Code: 1}
	}
	return nil
}

// renderReceiptCarry prints what the carry did for each gate: carried, or
// left, with the reason and each changed path the gate's reviewer reads again.
// Gate names, reasons and paths come from the working tree and git, so each
// is written whole through the summary's field, as the board that names this
// command promises (wholeField).
func renderReceiptCarry(w io.Writer, c lint.ReceiptCarry) {
	f := summaryFrame(w, false)
	carried := 0
	for _, g := range c.Gates {
		if g.Carried {
			carried++
		}
	}
	fmt.Fprintf(w, "abcd launch receipts --carry — carried %d of %d\n", carried, len(c.Gates))
	if !c.Gate.Armed {
		fmt.Fprintf(w, "  %s requires no semantic gate, so there is no receipt to carry.\n", wholeField(f, c.Gate.Workflow))
		return
	}
	fmt.Fprintf(w, "  from: %s (the commit the receipts name)\n  to:   %s (HEAD)\n", wholeField(f, c.From), wholeField(f, c.To))
	for _, g := range c.Gates {
		if g.Carried {
			fmt.Fprintf(w, "  - %s: carried to %s\n", wholeField(f, g.Gate), wholeField(f, g.Path))
			if g.Reason != "" {
				fmt.Fprintf(w, "    note: %s\n", wholeField(f, scrubMessage(g.Reason)))
			}
			continue
		}
		fmt.Fprintf(w, "  - %s: left: %s\n", wholeField(f, g.Gate), wholeField(f, scrubMessage(g.Reason)))
		for _, p := range g.Changed {
			fmt.Fprintf(w, "      %s\n", wholeField(f, p))
		}
		if g.MoreChanged > 0 {
			fmt.Fprintf(w, "      and %s more\n", wholeField(f, strconv.Itoa(g.MoreChanged)))
		}
	}
	if c.Complete() {
		fmt.Fprintln(w, "  every receipt names HEAD: commit them, then run `abcd launch receipts`.")
		fmt.Fprintln(w, "  "+release.CommitPlace)
	} else {
		fmt.Fprintln(w, "  a gate left behind is reviewed again over the paths named, and its receipt recorded for HEAD.")
	}
}

// renderReceiptCheck prints the local verdict: the gate list and where it came
// from, the commit the receipts must name, and every refusal. Receipt contents
// and paths come from the working tree, so every one is sanitised.
func renderReceiptCheck(w io.Writer, c lint.ReceiptCheck) {
	verdict := "PASS"
	if !c.Pass {
		verdict = "REFUSED"
	}
	fmt.Fprintf(w, "abcd launch receipts — %s\n", verdict)
	switch {
	case !c.Gate.Present:
		fmt.Fprintf(w, "  %s is absent, so no receipt gate is armed and no receipt is required.\n", c.Gate.Workflow)
		return
	case !c.Gate.Armed:
		fmt.Fprintf(w, "  %s requires no semantic gate: the deterministic gates alone admit the release.\n", c.Gate.Workflow)
		return
	}
	fmt.Fprintf(w, "  required gates: %s (from %s)\n",
		termsafe.Sanitize(strings.Join(c.Gate.Gates, ", ")), c.Gate.Workflow)
	if c.Commit != "" {
		how := "derived from the receipts directory, as the release job derives it"
		if !c.Derived {
			how = "HEAD, the roll: no receipts directory names a commit on this branch yet"
		}
		fmt.Fprintf(w, "  receipts must name: %s (%s)\n", c.Commit, how)
	}
	if c.DeriveError != "" {
		fmt.Fprintf(w, "  release job's derivation refuses: %s\n", termsafe.Sanitize(scrubMessage(c.DeriveError)))
	}
	for _, p := range c.Problems {
		label := p.Gate
		if label == "" {
			label = "gate"
		}
		fmt.Fprintf(w, "  - %s: %s\n", termsafe.Sanitize(label), termsafe.Sanitize(scrubMessage(p.Message)))
	}
	if len(c.Uncommitted) > 0 {
		fmt.Fprintln(w, "  uncommitted receipt or capture changes (the release job reads the committed tree, so commit them first):")
		for _, u := range c.Uncommitted {
			fmt.Fprintf(w, "    %s\n", termsafe.Sanitize(u))
		}
		fmt.Fprintln(w, "  "+release.CommitPlace)
	}
	for _, warning := range c.Warnings {
		fmt.Fprintf(w, "  warning: %s\n", termsafe.Sanitize(scrubMessage(warning)))
	}
	if c.Pass {
		fmt.Fprintln(w, "  the release job's receipt gate admits this state.")
	}
}

// scrubMessage redacts the two developer-identity roots — the working
// directory and the home directory — out of a message that is text rather than
// an error, the way scrubPaths does for an error.
func scrubMessage(msg string) string {
	if cwd, e := os.Getwd(); e == nil {
		msg = fsutil.RedactRoot(msg, cwd, ".")
	}
	return fsutil.RedactHome(msg)
}

// renderReceiptsProtocol ends the emit step's render with the receipts protocol
// as a numbered checklist (itd-93 AC8). The steps are composed in core, from
// the release workflow's own required-gate list.
func renderReceiptsProtocol(w io.Writer, p release.ReceiptsProtocol) {
	fmt.Fprintln(w, "  receipts protocol (before you merge the release):")
	for i, step := range p.Steps {
		fmt.Fprintf(w, "  %d. %s\n", i+1, termsafe.Sanitize(step))
	}
}
