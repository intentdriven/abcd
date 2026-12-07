package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/positioning"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// newIdentityCommand wires the `abcd identity` family: the repo's canonical
// self-description and the surfaces held to it.
//
//   - bare — counts the surfaces in step with, adrift from and absent from
//     the block, and lists the sub-verbs only where no block can be read; the
//     read-only status (the block, and every registered surface's verdict) is
//     `abcd lint identity`
//     (newLintIdentityCommand, itd-2609212130136102).
//   - render — the proposed correction for each drifted surface, as a unified
//     diff on stdout. It writes nothing, and no flag makes it: a deliberate
//     identity change is an edit to the block, after which the same proposal
//     flow chases the surfaces.
//   - init — the write path: scaffold the block and the pointer that records
//     where it lives. It adopts an existing block rather than re-interviewing.
//
// The drift check itself runs on every `abcd lint`; this family is where a
// maintainer looks at the canon and at what a fix would look like.
func newIdentityCommand(asJSON *bool) *cobra.Command {
	identityCmd := &cobra.Command{
		Use:  "identity",
		Args: cobra.NoArgs,
		RunE: stateRunE(asJSON, bareIdentity),
	}

	identityCmd.AddCommand(&cobra.Command{
		Use:  "render",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, cfg, err := loadPositioning()
			if err != nil {
				return err
			}
			prop, err := positioning.Propose(root, cfg)
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd identity render: " + scrubPaths(err)}
			}
			return render(cmd.OutOrStdout(), *asJSON, prop, func(w io.Writer) {
				renderProposal(w, prop)
			})
		},
	})

	var title, tagline, pitch, file, heading string
	initCmd := &cobra.Command{
		Use:  "init",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			res, err := positioning.Init(cwd, positioning.InitRequest{
				Title: title, Tagline: tagline, Pitch: pitch,
				Location: positioning.BlockLocation{File: file, Heading: heading},
			})
			if err != nil {
				// A fault, not a rendered refusal: init prints nothing on this
				// path, so it takes the tree-wide "could not be evaluated" code 2
				// (matching `identity`/`identity render` and loadPositioning), not
				// the code-1 an already-rendered refusal reserves.
				return &exitError{Code: 2, Msg: "abcd identity init: " + scrubPaths(err)}
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				renderIdentityInit(w, res)
			})
		},
	}
	initCmd.Flags().StringVar(&title, "title", "", "the project's title (required unless a block already exists)")
	initCmd.Flags().StringVar(&tagline, "tagline", "", "the project's one-line tagline (required unless a block already exists)")
	initCmd.Flags().StringVar(&pitch, "pitch", "", "the project's short elevator pitch (optional)")
	initCmd.Flags().StringVar(&file, "file", "", "repo-relative file the identity block lives in (default "+positioning.DefaultBlockLocation.File+")")
	initCmd.Flags().StringVar(&heading, "heading", "", "heading the identity block sits under (default \""+positioning.DefaultBlockLocation.Heading+"\")")
	identityCmd.AddCommand(initCmd)

	return identityCmd
}

// newLintIdentityCommand builds `lint identity`: the canonical block and every
// registered surface's verdict. A status render, not a gate: drift here exits 0
// and says so. The gate is bare `abcd lint`, whose identity rule carries the
// tri-state exit code.
func newLintIdentityCommand(asJSON *bool) *cobra.Command {
	return &cobra.Command{
		Use:  "identity",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, cfg, err := loadPositioning()
			if err != nil {
				return err
			}
			rep, err := positioning.Check(root, cfg)
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd lint identity: " + scrubPaths(err)}
			}
			return render(cmd.OutOrStdout(), *asJSON, rep, func(w io.Writer) {
				renderIdentity(w, rep)
			})
		},
	}
}

// loadPositioning resolves the working directory's registry. A repo that has not
// adopted the check is told how to, rather than shown an empty report that reads
// like a clean bill of health.
func loadPositioning() (string, positioning.Config, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", positioning.Config{}, err
	}
	cfg, ok, err := positioning.LoadConfig(cwd)
	if err != nil {
		return "", positioning.Config{}, &exitError{Code: 2, Msg: "abcd identity: " + scrubPaths(err)}
	}
	if !ok {
		return "", positioning.Config{}, &exitError{Code: 2, Msg: "abcd identity: this repo records no identity block (" +
			positioning.ConfigRelPath + " is absent) — run `abcd identity init` to record one"}
	}
	return cwd, cfg, nil
}

// identityGlyph marks a surface's verdict in the human render.
func identityGlyph(s positioning.Status) string {
	switch s {
	case positioning.StatusOK:
		return "✓"
	case positioning.StatusDrifted, positioning.StatusUnlocatable:
		return "⚠"
	default:
		return "•"
	}
}

// renderIdentity prints the canonical block and one line per surface. The block
// and every surface string is repo content, so it passes through the canonical
// terminal sanitiser.
func renderIdentity(w io.Writer, rep positioning.Report) {
	wf := summaryFrame(w, false)
	fmt.Fprintf(w, "abcd lint identity — %s (%s)\n", wholeField(wf, rep.Block.File), wholeField(wf, rep.Severity))
	renderBlockFields(w, rep.Block)
	for _, s := range rep.Surfaces {
		loc := termsafe.Sanitize(s.File)
		if loc == "" {
			loc = "(absent)"
		} else if s.Line > 0 {
			loc = fmt.Sprintf("%s:%d", loc, s.Line)
		}
		fmt.Fprintf(w, "%s [%s] %s — %s\n", wholeField(wf, identityGlyph(s.Status)), wholeField(wf, s.ID), wholeField(wf, loc), wholeField(wf, string(s.Status)))
		if s.Status == positioning.StatusDrifted {
			fmt.Fprintf(w, "    says:      %s\n", wholeField(wf, s.Found))
			fmt.Fprintf(w, "    canonical: %s\n", wholeField(wf, s.Canonical))
			if s.Reason != "" {
				fmt.Fprintf(w, "    reason:    %s\n", wholeField(wf, s.Reason))
			}
		}
	}
	fmt.Fprintf(w, "abcd lint identity — %d surface(s) adrift of the block\n", rep.Drifted())
}

// renderBlockFields prints the block's fields in the block's own order, the
// title and tagline always and every optional field only when the block carries
// it, and returns the label width it padded to. The values start one space past
// the longest label printed, never less than "tagline:", so a block written
// before the lockup fields existed prints byte for byte as it did, and a caller
// that prints more labelled lines below lines them up with that width.
func renderBlockFields(w io.Writer, b positioning.Block) int {
	wf := summaryFrame(w, false)
	type field struct{ name, value string }
	var fields []field
	width := len("tagline:")
	for _, name := range positioning.FieldNames {
		v, _ := b.Field(name)
		if v == "" && name != "title" && name != "tagline" {
			continue
		}
		fields = append(fields, field{name, v})
		width = max(width, len(name)+1)
	}
	for _, f := range fields {
		fmt.Fprintf(w, "  %-*s %s\n", width, wholeField(wf, f.name)+":", wholeField(wf, f.value))
	}
	return width
}

// renderProposal prints the unified diffs. The header states plainly that this
// is a proposal: adopting it is the human's move, and abcd never makes it.
func renderProposal(w io.Writer, p positioning.Proposal) {
	if len(p.Diffs) == 0 {
		fmt.Fprintf(w, "abcd identity render — nothing to propose (%d surface(s) adrift, none with a replaceable region)\n", p.Report.Drifted())
		return
	}
	fmt.Fprintf(w, "abcd identity render — %d proposed change(s), nothing written. Adopt what you agree with.\n\n", len(p.Diffs))
	for _, d := range p.Diffs {
		fmt.Fprint(w, proposalLines(w, d.Unified))
		fmt.Fprintln(w)
	}
}

// proposalLines is diff, a unified diff of the repository's own files, as
// the proposal draws it on w. It is made terminal-safe per line, because a
// diff IS lines and masking its newlines would smear it into one
// unreadable string, and kept line for line and byte for byte, so the
// patch still applies, except a line in the shape of the summary's Run
// line (blank cells, two at least, then the Run line's word: a context
// line of a file that says "Run" past a blank at its margin). That line is
// drawn past its leading spaces as summary.AtMargin draws text, quoted,
// its carriage return kept at its end, so no line of the proposal opens as
// the Run line does. A line with a diff mark of its own opens with that
// mark.
func proposalLines(w io.Writer, diff string) string {
	f := summaryFrame(w, false)
	lines := strings.Split(termsafe.SanitizeBlock(diff), "\n")
	for i, l := range lines {
		body, cr := strings.CutSuffix(l, "\r")
		if !summary.OpensAsRunLine(body) {
			continue
		}
		rest := strings.TrimLeft(body, " ")
		lines[i] = body[:len(body)-len(rest)] + summary.AtMargin(rest, f)
		if cr {
			lines[i] += "\r"
		}
	}
	return strings.Join(lines, "\n")
}

// renderIdentityInit prints what onboarding did.
func renderIdentityInit(w io.Writer, res positioning.InitResult) {
	switch {
	case res.NoOp:
		fmt.Fprintf(w, "abcd identity init — already recorded at %s (%q); nothing written\n",
			termsafe.Sanitize(res.Location.File), termsafe.Sanitize(res.Location.Heading))
	case res.AdoptedExisting:
		fmt.Fprintf(w, "abcd identity init — adopted the existing block at %s (%q)\n",
			termsafe.Sanitize(res.Location.File), termsafe.Sanitize(res.Location.Heading))
	default:
		fmt.Fprintf(w, "abcd identity init — recorded the identity block at %s (%q)\n",
			termsafe.Sanitize(res.Location.File), termsafe.Sanitize(res.Location.Heading))
	}
	width := renderBlockFields(w, res.Block)
	for _, p := range res.Wrote {
		fmt.Fprintf(w, "  %-*s %s\n", width, "wrote:", p)
	}
	fmt.Fprintln(w, "  `abcd lint` now holds every registered surface to this block.")
}
