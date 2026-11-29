package cli

// `abcd history resweep`: the front door onto internal/core/remask, which
// re-masks the home path in the records abcd's local stores hold, the way the
// redacting writers mask it today. It reports by default and rewrites only
// with --apply; --dry-run names the default, so a caller that runs every
// changing command's practice run first has one to run.

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/history"
	"github.com/intentdriven/abcd/internal/core/remask"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// newHistoryResweepCommand builds `abcd history resweep`.
func newHistoryResweepCommand(asJSON *bool) *cobra.Command {
	var apply, dryRun bool
	cmd := &cobra.Command{
		Use: "resweep [--dry-run | --apply]",
		Long: "Re-mask the home path in the records abcd's local stores hold, the way the redacting\n" +
			"writers mask it today: the transcript records (in abcd's home, at their earlier location,\n" +
			"and in this checkout's local tier when the checkout is declared in\n" +
			history.LocalRootsDisplay + "), the findings list, the private idea verdicts and\n" +
			"the memory notes. A file git tracks is never rewritten. By default, and with --dry-run, it lists each file it would\n" +
			"rewrite with how many spans it would mask, and changes nothing; --apply rewrites them, each\n" +
			"atomically and keeping its permissions. A symlink is never followed and a file that is not\n" +
			"text is left alone; both are listed. Files are named by their path inside the store and the\n" +
			"home as ~.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			home, err := abcdhome.MachineHome()
			if err != nil || home == "" {
				return errors.New("history resweep: the home directory is unresolved, so there is no store to sweep")
			}
			opts := remask.Options{Home: home, Homes: resweepHomes(home), Apply: apply}
			if cwd, err := os.Getwd(); err == nil {
				if top, err := gitutil.Toplevel(cwd); err == nil {
					opts.Checkout = top
				}
			}
			res, err := remask.Run(opts)
			if err != nil {
				return fmt.Errorf("history resweep: %s", fsutil.RedactHome(err.Error()))
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				renderResweep(w, res)
			})
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "list what a rewrite would change and change nothing (the default)")
	cmd.Flags().BoolVar(&apply, "apply", false, "rewrite the files the practice run lists")
	cmd.MarkFlagsMutuallyExclusive("dry-run", "apply")
	return cmd
}

// resweepHomes is every spelling of the home the writers mask: the person's
// home, the home the environment names, and, inside a walled stage, the
// person's home as the environment writes it.
func resweepHomes(home string) []string {
	homes := []string{home}
	for _, h := range []string{scanner.CallerHome(), os.Getenv("HOME"), os.Getenv(abcdhome.PersonHomeEnv)} {
		if h != "" && !slices.Contains(homes, h) {
			homes = append(homes, h)
		}
	}
	return homes
}

// renderResweep writes the human report.
func renderResweep(w io.Writer, res remask.Result) {
	switch {
	case res.Applied:
		fmt.Fprintf(w, "abcd history resweep — rewrote %d of %d file(s) holding the home path, %d span(s) masked\n",
			res.Wrote, res.Files, res.Spans)
	case res.Files == 0:
		fmt.Fprintln(w, "abcd history resweep — practice run: no record holds the home path; nothing to rewrite")
	default:
		fmt.Fprintf(w, "abcd history resweep — practice run: %d file(s) hold the home path, %d span(s) to mask; nothing was changed; run with --apply to rewrite them\n",
			res.Files, res.Spans)
	}
	for _, s := range res.Stores {
		where := termsafe.Sanitize(s.Where)
		switch {
		case s.Refused != "":
			fmt.Fprintf(w, "  %s (%s): not swept: %s\n", s.Store, where, termsafe.Sanitize(s.Refused))
			continue
		case s.Absent:
			fmt.Fprintf(w, "  %s (%s): absent\n", s.Store, where)
			continue
		}
		fmt.Fprintf(w, "  %s (%s): %d read, %d holding the home path, %d skipped\n",
			s.Store, where, s.Read, len(s.Files), len(s.Skipped))
		for _, f := range s.Files {
			state := "would mask"
			if f.Wrote {
				state = "masked"
			} else if res.Applied {
				state = "NOT rewritten, would mask"
			}
			fmt.Fprintf(w, "    %s  %s %d span(s)\n", termsafe.Sanitize(f.Path), state, f.Spans)
		}
		for _, k := range s.Skipped {
			fmt.Fprintf(w, "    skipped %s: %s\n", termsafe.Sanitize(k.Path), termsafe.Sanitize(k.Reason))
		}
	}
}
