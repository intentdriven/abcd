package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/launch/scaffold"
	"github.com/intentdriven/abcd/internal/core/site"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// newLaunchScaffoldCommand builds `abcd launch scaffold` (itd-93, spc-14): it
// writes the changelog-driven release machinery into a managed repo that lacks
// it, wired to the repo's own default branch and pull-request CI check names,
// GITHUB_TOKEN-only and injection-safe. The file set follows the artefact kind
// the repository declares (itd-2609150819432059): a plugin receives release.yml,
// auto-release.yml, the adr-37 runbook and the reviews-charter check; any other
// kind receives the gate workflow abcd-release-gate.yml with a named empty build
// job, the runbook, the charter check, the empty [Unreleased] anchor when it has
// no changelog, and auto-release.yml unless its own release workflow — left
// byte-for-byte — stays in charge. --dependency-reauthor (or a declaration already
// present) adds the dependency-bump re-authoring workflow, its script and the
// seeded declaration (itd-2609221842494980). A repository that has declared no kind, or a
// kind abcd does not know, is refused before anything is written (exit 2).
//
// It is idempotent and fail-safe (AC4): a re-run on current machinery is a no-op,
// and a hand-edited file is refused (exit 1) rather than clobbered unless
// --confirm is passed. Exit codes are the machine seam an operator gates on:
//
//   - 0 — every file written or already current (a clean scaffold or a no-op).
//   - 1 — a file exists and differs; the report names it and nothing was written.
//     Re-run with --confirm to overwrite (the rendered report is the output).
//   - 2 — a structural fault (the repository or a template could not be read).
func newLaunchScaffoldCommand(asJSON *bool) *cobra.Command {
	var confirm, reauthor bool
	cmd := &cobra.Command{
		Use:  "scaffold [--confirm] [--dependency-reauthor]",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			req := scaffold.Request{RepoRoot: cwd, Confirm: confirm, DependencyReauthor: reauthor}
			// The forge names the default branch, as site setup reads it; a
			// checkout naming no GitHub repository is not asked.
			if forge, ferr := site.GitHubForge(cwd); ferr == nil {
				req.Forge = forge
			}
			rep, err := scaffold.Scaffold(req)
			if err != nil && !errors.Is(err, scaffold.ErrScaffoldBlocked) {
				// A structural fault (unreadable repo/template, failed write): exit 2,
				// scrubbed to one line so no absolute path leaks (iss-81). A mid-write
				// fault still carries a partial per-file report (which files landed
				// before the fault, which were skipped) — render it first so the
				// operator sees the disk state; a pure preflight fault has none.
				if len(rep.Files) > 0 {
					_ = renderRefused(cmd.OutOrStdout(), *asJSON, rep, func(w io.Writer) {
						renderScaffold(w, rep, false)
					})
				}
				return &exitError{Code: 2, Msg: "abcd launch scaffold: " + scrubPaths(err)}
			}
			blocked := errors.Is(err, scaffold.ErrScaffoldBlocked)
			if rerr := render(cmd.OutOrStdout(), *asJSON, rep, func(w io.Writer) {
				renderScaffold(w, rep, blocked)
			}); rerr != nil {
				return rerr
			}
			if blocked {
				// A refusal is an expected outcome, not a crash: the report is the
				// output and exit 1 the only extra signal (the embark-conflicts
				// precedent).
				return &exitError{Code: 1}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&confirm, "confirm", false, "overwrite a hand-edited scaffolded file with the current machinery")
	cmd.Flags().BoolVar(&reauthor, "dependency-reauthor", false,
		"opt in to re-authoring bot-opened dependency bumps as the repository owner (seeds "+scaffold.ReauthorConfPath+")")
	return cmd
}

// renderScaffold prints the human summary of a scaffold run: the derived repo
// facts, each file's disposition, and the overall verdict.
func renderScaffold(w io.Writer, rep scaffold.Report, blocked bool) {
	verdict := "scaffolded"
	switch {
	case blocked:
		verdict = "REFUSED"
	case rep.NoOp:
		verdict = "no-op (already current)"
	}
	// The toolchain is named only for a Go module; a repository with no go.mod
	// resolves none (the report leaves GoVersion empty).
	toolchain := ""
	if rep.GoVersion != "" {
		toolchain = ", go " + termsafe.Sanitize(rep.GoVersion)
	}
	fmt.Fprintf(w, "abcd launch scaffold — %s (kind %s, branch %s%s)\n",
		verdict, termsafe.Sanitize(string(rep.Kind)), termsafe.Sanitize(rep.DefaultBranch), toolchain)
	if rep.BranchNote != "" {
		fmt.Fprintf(w, "  %s\n", wholeField(summaryFrame(w, false), rep.BranchNote))
	}
	if len(rep.UnreadWorkflows) > 0 {
		fmt.Fprintf(w, "  merge gate: could not read %s, so any check those report is missing below (the runbook says what to do)\n",
			termsafe.Sanitize(strings.Join(rep.UnreadWorkflows, ", ")))
	}
	if len(rep.CIChecks) > 0 {
		fmt.Fprintf(w, "  merge gate: %s (require these on %s)\n",
			termsafe.Sanitize(strings.Join(rep.CIChecks, ", ")), termsafe.Sanitize(rep.DefaultBranch))
	} else if len(rep.UnreadWorkflows) == 0 {
		fmt.Fprintln(w, "  merge gate: no pull-request CI workflow found (the runbook says how to add one)")
	}
	for _, f := range rep.Files {
		// f.Path is a fixed repo-relative constant; f.Detail interpolates a reason.
		fmt.Fprintf(w, "  [%s] %s", f.Status, f.Path)
		if f.Detail != "" {
			fmt.Fprintf(w, " — %s", termsafe.Sanitize(f.Detail))
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "  %d written, %d refused\n", rep.Wrote, rep.Refused)
	// The version is digits and dots: the changelog reader matches nothing else.
	if rep.WillNotRelease != "" {
		fmt.Fprintf(w, "  CHANGELOG.md: auto-release will not release %s, dated before auto-release.yml arrives;\n",
			rep.WillNotRelease)
		fmt.Fprintln(w, "    add the next dated version heading to release")
	}
	if rep.ChangelogUnread {
		fmt.Fprintln(w, "  CHANGELOG.md: could not be read, so no version is named; auto-release releases none dated before it arrives")
	}
	// The repository's own release workflow is left alone, so what to add to it
	// is printed rather than written: the stanza is abcd's own text.
	if rep.CallStanza != "" {
		fmt.Fprintln(w, "  to call the gate, add this to your own release workflow:")
		for _, line := range strings.Split(strings.TrimRight(rep.CallStanza, "\n"), "\n") {
			fmt.Fprintf(w, "    %s\n", line)
		}
	}
	// The release workflow or gate as abcd writes it builds nothing. Beside a
	// release workflow of the repository's own, its build job does not run.
	switch {
	case rep.EmptyBuildJob == "":
	case rep.CallStanza != "":
		fmt.Fprintf(w, "  %s: its build job is empty; with publish: false it does not run, and your own release workflow builds\n",
			rep.EmptyBuildJob)
	default:
		fmt.Fprintf(w, "  %s: its build job is empty, so a release carries no files until this project's build is in it\n",
			rep.EmptyBuildJob)
	}
	// A job calls a workflow only as a whole, which the build job cannot do, so
	// a workflow of the repository's own follows auto-release instead. A
	// left-over release workflow is given the two choices below alone.
	follow := slices.DeleteFunc(slices.Clone(rep.NotStartedWorkflows),
		func(name string) bool { return name == rep.LeftoverAutoRelease })
	if len(follow) > 0 {
		fmt.Fprintf(w, "  releases made by auto-release.yml do not start %s\n",
			wholeField(summaryFrame(w, false), strings.Join(follow, ", ")))
		fmt.Fprintln(w, "    have it also run on `workflow_run` of `auto-release`, `types: [completed]`, and there go on only when that run")
		fmt.Fprintln(w, "    succeeded, was started by a push (`github.event.workflow_run.event == 'push'`)")
		fmt.Fprintf(w, "    on the default branch (`github.event.workflow_run.head_branch == '%s'`) and a new release exists\n",
			wholeField(summaryFrame(w, false), rep.DefaultBranch))
		fmt.Fprintln(w, "    (auto-release also ends on ordinary pushes); check out the new tag, since such a run starts on the default")
		fmt.Fprintln(w, "    branch, and never check out that run's own commit")
		fmt.Fprintln(w, "    a job with `if: startsWith(github.ref, 'refs/tags/')` is skipped on such a start")
	}
	if rep.LeftoverAutoRelease != "" {
		own := wholeField(summaryFrame(w, false), rep.LeftoverAutoRelease)
		fmt.Fprintf(w, "  auto-release.yml is left over from an earlier scaffold beside your own %s: choose one, so that only one of them makes the release\n", own)
		fmt.Fprintln(w, "    either delete auto-release.yml, and from then on tag each merged version yourself,")
		fmt.Fprintf(w, "    or move your build out of %s, delete that file and run `abcd launch scaffold --confirm`, which writes\n", own)
		fmt.Fprintln(w, "    auto-release.yml anew and overwrites every other file of abcd's edited by hand; then put your build in")
		fmt.Fprintf(w, "    the build job of %s\n", scaffold.GateWorkflowPath)
	}
	if rep.DependencyReauthor {
		fmt.Fprintf(w, "  dependency re-authoring: opted in; the owner in %s and the Dependabot secrets\n", scaffold.ReauthorConfPath)
		fmt.Fprintln(w, "    DEPENDENCY_REAUTHOR_APP_ID and DEPENDENCY_REAUTHOR_APP_KEY are the person's to set;")
		fmt.Fprintln(w, "    until they are, an in-bound bump is refused and left for a person to land.")
	}
	if blocked {
		fmt.Fprintln(w, "  re-run with --confirm to overwrite the hand-edited file(s) with the machinery.")
	}
}
