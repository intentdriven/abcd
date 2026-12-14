package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/refusal"
)

// newImplementAdoptCommand builds `implement adopt`: a pull request opened
// outside the loop for a lane's work is recorded as the lane's landing, so
// a run whose lane was finished by hand stops waiting where the loop left it
// and a drain moves on (iss-2610261739363732).
func newImplementAdoptCommand(asJSON *bool) *cobra.Command {
	var runID, laneID string
	var pr int
	cmd := &cobra.Command{
		Use: "adopt --pr <number> [--lane <lane-id>] [--run <run-id>]",
		Long: "Adopt a pull request opened outside the loop as a lane's landing, for a lane whose\n" +
			"work was finished by hand, on the lane's branch or another one built on it. The forge\n" +
			"is asked for the pull request, and it is adopted only when it is this repository's,\n" +
			"merges into the default branch, is open or merged (and then its head is on the default\n" +
			"branch, which a squash or a rebase leaves it off), its head carries the lane's head,\n" +
			"and that head holds the lane's work recorded: each issue an issue's lane carries\n" +
			"resolved (or won't-fixed) there, or, in an intent's lane, the loop's own records\n" +
			"commit. A lane with no commit of its own yet adopts only a pull request from its own\n" +
			"branch. A run a stop holds or something still drives is not adopted under it.\n\n" +
			"The lane then waits at its landing for the pull request's merge, as a lane whose own\n" +
			"pull request is open does: a drain reads it there and opens its next lane, and the\n" +
			"lane's next step (`abcd implement step`) removes its worktree and branch once the pull\n" +
			"request has merged. The loop never arms, syncs or pushes to a pull request it\n" +
			"adopted: its merge is yours, on the forge's own gates. To give a lane up instead, end\n" +
			"it with `abcd implement step --discard <lane-id>`, which leaves an adopted pull request\n" +
			"open.\n\n" +
			"Run it from the checkout the run lives in. --run names the run; without it, the one run\n" +
			"in progress in this checkout. --lane names the lane; without it, the run's current lane,\n" +
			"the only one that adopts. Exit 2 on a refusal, which leaves the run as it was; exit 3\n" +
			"on a locked run state.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const prefix = "abcd implement adopt"
			if pr <= 0 {
				return refused(2, refusal.UsageMissingRequiredFlag, prefix+": --pr is required: name the pull request that carries the lane's work (nothing written)")
			}
			root, err := loopRoot()
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			id, err := loop.Resolve(root, runID)
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			res, err := loop.Adopt(root, id, laneID, pr, loop.Options{})
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			return renderFinal(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) { renderAdopt(w, res) })
		},
	}
	cmd.Flags().IntVar(&pr, "pr", 0, "the pull request that carries the lane's work")
	cmd.Flags().StringVar(&laneID, "lane", "", "the lane whose work the pull request carries (lane-<n>); the run's current lane when omitted")
	cmd.Flags().StringVar(&runID, "run", "", "the run the lane belongs to (run-<16 digits>); the one run in progress when omitted")
	return cmd
}

// renderAdopt is an adoption's text form.
func renderAdopt(w io.Writer, res loop.AdoptResult) {
	fmt.Fprintf(w, "adopt: %s's %s lands through pull request #%d\n", res.RunID, res.Lane, res.PR)
	fmt.Fprintf(w, "  %s\n", wholeField(summaryFrame(w, false), res.Note))
	fmt.Fprintf(w, "  next: `abcd implement step --run %s` once it has merged\n", res.RunID)
}
