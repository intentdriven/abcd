package cli

// needs.go is the front door of a repository's tool list (itd-2611041815429986,
// spc-2611042207343783 step 2): `abcd needs` bare reads the list and what this
// computer has registered or waived for it, and the person's three acts write:
// `add` puts a tool on the list, `register` records where a copy lives on this
// computer with its fingerprint, and `waive` passes a tool for one repository on
// this computer. Each act refuses a caller whose input or output is not a
// terminal, and the shell guard refuses each to an agent. That is a filter
// against mistakes (adr-42), not a boundary: nothing here can tell a person
// from a program that made itself a terminal.

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/needs"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// needsTerminal reports whether a person could be typing: standard input and
// standard output are both terminals. A test stands it in.
var needsTerminal = func() bool { return term.IsTerminal(os.Stdin) && term.IsTerminal(os.Stdout) }

// needsNow is the clock a registration or a waiver is stamped from.
var needsNow = time.Now

// needsPersonOnly is the refusal of an act off a terminal.
func needsPersonOnly(prefix, act string) error {
	return refused(2, refusal.NeedsPersonOnly, prefix+": "+act+" is the person's own act, typed at a terminal, "+
		"and this caller has none (a pipe, a routine, CI and an agent's shell have none): nothing was written")
}

// needsFailText is the text of a refusal whose text may carry a path from the home folder:
// made safe for a terminal, with the home spelled ~.
func needsFailText(prefix string, err error, nothing string) string {
	return prefix + ": " + termsafe.Sanitize(fsutil.RedactHome(err.Error())) + "; " + nothing
}

// needsHome is this account's home directory, refused when it cannot be found.
func needsHome(prefix, nothing string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return "", refused(2, refusal.NeedsHomeRefused, prefix+": this account's home cannot be found; "+nothing)
	}
	return home, nil
}

// needsCheckout is the working tree the verb runs in, "" outside one.
func needsCheckout() string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	root, err := gitutil.Toplevel(cwd)
	if err != nil {
		return ""
	}
	return root
}

// needsListing is the --json shape of the bare verb.
type needsListing struct {
	// Listed says the repository holds a tool list.
	Listed bool         `json:"listed"`
	Tools  []needsEntry `json:"tools"`
}

// needsEntry is one listed tool and what this computer holds for it.
type needsEntry struct {
	Name        string          `json:"name"`
	Reason      string          `json:"reason"`
	VersionFile string          `json:"version_file,omitempty"`
	Registered  bool            `json:"registered"`
	Programs    []needs.Program `json:"programs,omitempty"`
	Waived      bool            `json:"waived"`
}

// newNeedsCommand builds `abcd needs` and its three acts.
func newNeedsCommand(asJSON *bool) *cobra.Command {
	cmd := &cobra.Command{
		Use: "needs",
		Long: "Read this repository's list of the outside tools it needs (" + needs.ListPath + ") and what\n" +
			"this computer holds for each: where a registered copy lives, or that the tool is waived\n" +
			"for this repository. The list holds a tool's name, why it is needed and, for Go, the file\n" +
			"that declares its version, and never where a copy lives: only a person says that, on\n" +
			"each computer, with `abcd needs register`.\n\n" +
			"Bare it reads and writes nothing else. The only program it runs is git, to find the\n" +
			"checkout and its first commit, and it makes no network request; a reason is shown as\n" +
			"data. It checks no fingerprint: a registered copy is named as it was registered.\n\n" +
			"Exit 0, or 2 when the list or the registrations cannot be read.",
		Example: "  abcd needs\n  abcd needs --json\n  abcd needs register go /usr/local/go/bin/go",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runNeedsBare(cmd, *asJSON)
		},
	}
	cmd.AddCommand(newNeedsAddCommand(asJSON), newNeedsRegisterCommand(asJSON), newNeedsWaiveCommand(asJSON))
	return cmd
}

// runNeedsBare reads the list and this computer's registrations and waivers.
func runNeedsBare(cmd *cobra.Command, asJSON bool) error {
	const prefix, nothing = "abcd needs", "nothing was read"
	home, err := needsHome(prefix, nothing)
	if err != nil {
		return err
	}
	h, err := needs.ReadHome(home)
	if err != nil {
		return refused(2, refusal.NeedsHomeRefused, needsFailText(prefix, err, nothing))
	}
	out := needsListing{Tools: []needsEntry{}}
	repo := needsCheckout()
	var first string
	var keyErr error
	if repo != "" {
		l, ok, err := needs.ReadListFile(repo)
		if err != nil {
			return refused(2, refusal.NeedsListRefused, needsFailText(prefix, err, nothing))
		}
		out.Listed = ok
		// A waiver applies only where one can be written: a full history
		// with one root commit, read as stored.
		first, keyErr = needs.RepositoryKey(repo)
		for _, t := range l.Tools {
			e := needsEntry{Name: t.Name, Reason: t.Reason, VersionFile: t.VersionFile, Waived: h.Waived(t.Name, first)}
			if reg, ok := h.Registered(t.Name); ok {
				e.Registered, e.Programs = true, reg.Programs
			}
			out.Tools = append(out.Tools, e)
		}
	}
	return render(cmd.OutOrStdout(), asJSON, out, func(w io.Writer) {
		f := summaryFrame(w, false)
		switch {
		case repo == "":
			fmt.Fprintln(w, "not inside a git checkout, so there is no tool list to read")
			return
		case !out.Listed:
			fmt.Fprintln(w, "this repository has no tool list ("+needs.ListPath+"); a person adds a tool with `abcd needs add <tool> --why <reason>`")
			return
		case len(out.Tools) == 0:
			fmt.Fprintln(w, "the tool list ("+needs.ListPath+") lists no tool")
			return
		}
		switch {
		case errors.Is(keyErr, gitutil.ErrShallowCheckout):
			fmt.Fprintln(w, "no waiver applies here: this checkout is shallow, so its first commit is not known")
		case errors.Is(keyErr, needs.ErrManyRootCommits):
			fmt.Fprintln(w, "no waiver applies here: this repository's history holds more than one first commit")
		case keyErr != nil:
			fmt.Fprintln(w, "no waiver applies here: this repository's first commit cannot be read")
		}
		for _, e := range out.Tools {
			// The reason is the repository's text, shown as data.
			fmt.Fprintf(w, "%s: reason \"%s\"", e.Name, wholeField(f, e.Reason))
			if e.VersionFile != "" {
				fmt.Fprintf(w, ", version declared in %s", e.VersionFile)
			}
			fmt.Fprintln(w)
			switch {
			case e.Waived:
				fmt.Fprintln(w, "  waived for this repository on this computer: a command needing it may fail mid-run")
			case e.Registered:
				for _, p := range e.Programs {
					fmt.Fprintf(w, "  %s registered at %s\n", p.Name, wholeField(f, p.Path))
				}
			default:
				fmt.Fprintf(w, "  not registered on this computer: a person registers it with `abcd needs register %s <path>`, typing where it lives\n", e.Name)
			}
		}
	})
}

// needsRegistered is the --json shape of a registration.
type needsRegistered struct {
	Tool     string          `json:"tool"`
	Programs []needs.Program `json:"programs"`
	// Listed says add put the tool on the list.
	Listed bool `json:"listed,omitempty"`
}

// confirmRegistration judges what registering tool at typed would record,
// shows the person its facts and asks; it returns the facts shown on a yes,
// and the refusal or the no otherwise. Nothing is written here.
func confirmRegistration(cmd *cobra.Command, prefix, tool, typed, repo, home string) ([]needs.Fact, needs.Rule, error) {
	rule := needs.Rule{Guards: needs.Trees(repo, home)}
	facts, err := needs.Examine(rule, tool, typed)
	if err != nil {
		var r *needs.Refusal
		if errors.As(err, &r) {
			return nil, rule, refused(2, refusal.NeedsRefusedCopy, prefix+": "+r.Said(typed)+"; nothing was registered")
		}
		return nil, rule, refused(2, refusal.NeedsInvalidEntry, prefix+": "+termsafe.Sanitize(err.Error())+"; nothing was registered")
	}
	// The question goes to the error stream, so --json leaves standard output one document.
	w := cmd.ErrOrStderr()
	fmt.Fprintf(w, "Registering %s on this computer records each program below, as the file system shows it now:\n", tool)
	for _, f := range facts {
		for _, line := range f.Lines() {
			fmt.Fprintln(w, line)
		}
	}
	fmt.Fprintf(w, "Every repository that lists %s may choose these files, and any change to them voids this until a person registers them again.\n", tool)
	fmt.Fprintf(w, "Register %s as shown? [y/N] ", tool)
	line, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
	fmt.Fprintln(w)
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes":
		return facts, rule, nil
	}
	return nil, rule, exitWith(1, refusal.None, prefix+": not confirmed, so nothing was registered")
}

// newNeedsRegisterCommand builds `abcd needs register <tool> <path>`.
func newNeedsRegisterCommand(asJSON *bool) *cobra.Command {
	return &cobra.Command{
		Use: "register <tool> <path>",
		Long: "Record where a tool lives on this computer: the absolute path a person types, the file it\n" +
			"resolves to and that file's SHA-256, in " + "~/" + needs.HomeRel + ". Registering Go records go at the\n" +
			"path and the gofmt beside it, each with its own fingerprint; any other tool records its one\n" +
			"file. A copy registered once serves every repository that lists the tool.\n\n" +
			"Before anything is written it shows, for each program, the path, where each link on the way\n" +
			"points, the file's owner and when its contents and its metadata last changed, all read from\n" +
			"the file itself, and asks; only a yes records it. It refuses a relative path, a path whose\n" +
			"last part is not the tool's name, a copy inside this repository, any of its checkouts or the\n" +
			"worktree store, one reached through a folder others can write, and one owned by an account\n" +
			"other than this one or root (a package manager's prefix that its own account owns cannot be\n" +
			"registered, only waived). A link and what it points at are held to the same rule. A refusal\n" +
			"names the path typed, or a folder above it, and no other. It downloads nothing, runs nothing\n" +
			"and makes no network request.\n\n" +
			"It is the person's own act: it refuses a caller whose input or output is not a terminal, and\n" +
			"the shell guard refuses it to an agent. That is a filter against mistakes, not a boundary.\n\n" +
			"Exit 0 when registered, 1 when not confirmed, 2 on a refusal, with nothing written.",
		Example: "  abcd needs register go /usr/local/go/bin/go\n  abcd needs register make /usr/bin/make",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			const prefix = "abcd needs register"
			if !needsTerminal() {
				return needsPersonOnly(prefix, "registering where a tool lives")
			}
			home, err := needsHome(prefix, "nothing was registered")
			if err != nil {
				return err
			}
			return registerTool(cmd, *asJSON, prefix, args[0], args[1], needsCheckout(), home, false)
		},
	}
}

// registerTool asks the person and, on a yes, records the registration;
// listed says add has put the tool on the list.
func registerTool(cmd *cobra.Command, asJSON bool, prefix, tool, typed, repo, home string, listed bool) error {
	if err := needs.CheckName(tool); err != nil {
		return refused(2, refusal.NeedsInvalidEntry, prefix+": "+termsafe.Sanitize(err.Error())+"; nothing was registered")
	}
	facts, rule, err := confirmRegistration(cmd, prefix, tool, typed, repo, home)
	if err != nil {
		return err
	}
	if err := needs.Register(home, rule, tool, facts, needsNow()); err != nil {
		var r *needs.Refusal
		if errors.As(err, &r) {
			return refused(2, refusal.NeedsRefusedCopy, prefix+": "+r.Said(typed)+"; nothing was registered")
		}
		if errors.Is(err, needs.ErrChanged) {
			return refused(2, refusal.NeedsRefusedCopy, prefix+": a file changed after it was shown, cause unknown; nothing was registered")
		}
		return refused(2, refusal.NeedsHomeRefused, needsFailText(prefix, err, "nothing was registered"))
	}
	out := needsRegistered{Tool: tool, Listed: listed}
	for _, f := range facts {
		out.Programs = append(out.Programs, f.Program)
	}
	if listed {
		return nil
	}
	return render(cmd.OutOrStdout(), asJSON, out, func(w io.Writer) {
		fmt.Fprintf(w, "registered %s on this computer; a change to its files voids this until it is registered again\n", tool)
	})
}

// newNeedsAddCommand builds `abcd needs add <tool> --why <reason>`.
func newNeedsAddCommand(asJSON *bool) *cobra.Command {
	var why, at, versionFile string
	cmd := &cobra.Command{
		Use: "add <tool> --why <reason> [--path <path>] [--version-file <file>]",
		Long: "Put a tool on this repository's list (" + needs.ListPath + "), with why it is needed and, for\n" +
			"Go, the file that declares its version (go.mod, or go.work; go.mod by default when it\n" +
			"exists). The list never holds a path: --path registers where the copy lives on this\n" +
			"computer, as `abcd needs register` does, and is needed only when this computer has not\n" +
			"registered the tool already.\n\n" +
			"A name is a lowercase program name, never a shell, git, abcd, node or a command a runner\n" +
			"starts. A reason is at most " + fmt.Sprint(needs.MaxReasonRunes) + " characters of letters, digits, spaces and plain\n" +
			"punctuation, with no path separator, ~, $, backtick or quote, so it can describe a place\n" +
			"in words but never carry a path to type.\n\n" +
			"It is the person's own act: it refuses a caller whose input or output is not a terminal,\n" +
			"and the shell guard refuses it to an agent. That is a filter against mistakes, not a\n" +
			"boundary. The list is a file in the working tree, committed as any change is.\n\n" +
			"Exit 0 when listed, 1 when the registration was not confirmed, 2 on a refusal, with\n" +
			"nothing written.",
		Example: "  abcd needs add go --why 'builds and tests the binary' --path /usr/local/go/bin/go\n" +
			"  abcd needs add make --why 'runs the gates'",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			const prefix, nothing = "abcd needs add", "nothing was written"
			if !needsTerminal() {
				return needsPersonOnly(prefix, "adding a tool to the list")
			}
			tool := args[0]
			repo := needsCheckout()
			if repo == "" {
				return refused(2, refusal.NeedsOutsideCheckout, prefix+": not inside a git checkout, so there is no list to add to; "+nothing)
			}
			home, err := needsHome(prefix, nothing)
			if err != nil {
				return err
			}
			l, _, err := needs.ReadListFile(repo)
			if err != nil {
				return refused(2, refusal.NeedsListRefused, needsFailText(prefix, err, nothing))
			}
			for _, t := range l.Tools {
				if t.Name == tool {
					return refused(2, refusal.NeedsAlreadyListed, prefix+": "+tool+" is already listed in "+needs.ListPath+"; "+nothing)
				}
			}
			if versionFile == "" && len(needs.VersionFiles(tool)) > 0 {
				for _, f := range needs.VersionFiles(tool) {
					if fi, err := os.Lstat(filepath.Join(repo, f)); err == nil && fi.Mode().IsRegular() {
						versionFile = f
						break
					}
				}
				if versionFile == "" {
					return refused(2, refusal.NeedsInvalidEntry, prefix+": "+tool+"'s version is declared in one of "+
						strings.Join(needs.VersionFiles(tool), ", ")+" at the repository's root, and none is there; "+nothing)
				}
			}
			entry := needs.Tool{Name: tool, Reason: why, VersionFile: versionFile}
			for _, err := range []error{needs.CheckName(tool), needs.CheckReason(why), needs.CheckVersionFile(tool, versionFile)} {
				if err != nil {
					return refused(2, refusal.NeedsInvalidEntry, prefix+": "+termsafe.Sanitize(err.Error())+"; "+nothing)
				}
			}
			h, err := needs.ReadHome(home)
			if err != nil {
				return refused(2, refusal.NeedsHomeRefused, needsFailText(prefix, err, nothing))
			}
			reg, registered := h.Registered(tool)
			switch {
			case at != "":
				if err := registerTool(cmd, *asJSON, prefix, tool, at, repo, home, true); err != nil {
					return err
				}
				if h, err = needs.ReadHome(home); err != nil {
					return refused(2, refusal.NeedsHomeRefused, needsFailText(prefix, err, nothing))
				}
				reg, _ = h.Registered(tool)
			case !registered:
				return refused(2, refusal.NeedsNotRegistered, prefix+": "+tool+" is not registered on this computer: give --path with where it lives, "+
					"typed by you, or register it first with `abcd needs register "+tool+" <path>`; "+nothing)
			}
			if err := needs.AddTool(repo, entry); err != nil {
				return refused(2, refusal.NeedsListRefused, needsFailText(prefix, err, "the list was left as it was"))
			}
			out := needsRegistered{Tool: tool, Programs: reg.Programs, Listed: true}
			return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
				f := summaryFrame(w, false)
				fmt.Fprintf(w, "listed %s in %s; commit the list as any change is\n", tool, needs.ListPath)
				for _, p := range reg.Programs {
					fmt.Fprintf(w, "  %s registered on this computer at %s\n", p.Name, wholeField(f, p.Path))
				}
			})
		},
	}
	cmd.Flags().StringVar(&why, "why", "", "why the repository needs the tool, shown as data; no path separator, ~, $, backtick or quote")
	cmd.Flags().StringVar(&at, "path", "", "where the copy lives on this computer, typed by you; needed only when it is not registered here")
	cmd.Flags().StringVar(&versionFile, "version-file", "", "for Go, the file at the repository's root that declares its version: go.mod or go.work")
	return cmd
}

// needsWaived is the --json shape of a waiver.
type needsWaived struct {
	Tool       string `json:"tool"`
	Repository string `json:"repository"`
}

// newNeedsWaiveCommand builds `abcd needs waive <tool>`.
func newNeedsWaiveCommand(asJSON *bool) *cobra.Command {
	return &cobra.Command{
		Use: "waive <tool>",
		Long: "Pass a tool for this repository on this computer, recorded in ~/" + needs.HomeRel + " against\n" +
			"the repository's first commit: the person's word that this computer does not need the tool\n" +
			"for this repository, so a command needing it may fail mid-run. It is the answer for a tool\n" +
			"this computer does not need, or a copy that cannot be registered. No repository configuration\n" +
			"and no flag can set a waiver. The first commit is read as the commits store it, which no\n" +
			"replace ref or graft moves; a shallow checkout, whose first commit is not known, and a\n" +
			"history with more than one first commit get none.\n\n" +
			"It is the person's own act: it refuses a caller whose input or output is not a terminal,\n" +
			"and the shell guard refuses it to an agent. That is a filter against mistakes, not a\n" +
			"boundary.\n\n" +
			"Exit 0 when waived, 2 on a refusal, with nothing written.",
		Example: "  abcd needs waive golangci-lint",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			const prefix, nothing = "abcd needs waive", "nothing was waived"
			if !needsTerminal() {
				return needsPersonOnly(prefix, "waiving a tool")
			}
			tool := args[0]
			if err := needs.CheckName(tool); err != nil {
				return refused(2, refusal.NeedsInvalidEntry, prefix+": "+termsafe.Sanitize(err.Error())+"; "+nothing)
			}
			repo := needsCheckout()
			if repo == "" {
				return refused(2, refusal.NeedsOutsideCheckout, prefix+": not inside a git checkout, so there is no repository to waive it for; "+nothing)
			}
			first, err := needs.RepositoryKey(repo)
			switch {
			case errors.Is(err, gitutil.ErrShallowCheckout):
				return refused(2, refusal.NeedsMissingRootCommit, prefix+": a shallow checkout gets no waiver, since its first commit is not known; fetch the whole history first; "+nothing)
			case errors.Is(err, needs.ErrManyRootCommits):
				return refused(2, refusal.NeedsMissingRootCommit, prefix+": this repository's history holds more than one first commit, so none names it alone, and a waiver is recorded against one; "+nothing)
			case err != nil:
				return refused(2, refusal.NeedsMissingRootCommit, prefix+": this repository's first commit cannot be read, and a waiver is recorded against it; "+nothing)
			}
			home, err := needsHome(prefix, nothing)
			if err != nil {
				return err
			}
			if err := needs.Waive(home, tool, first, needsNow()); err != nil {
				return refused(2, refusal.NeedsHomeRefused, needsFailText(prefix, err, nothing))
			}
			out := needsWaived{Tool: tool, Repository: first}
			return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
				fmt.Fprintf(w, "waived %s for this repository on this computer, recorded for later steps to honour: once the test before a run is built it passes the tool here, and a command needing it may fail mid-run\n", tool)
			})
		},
	}
}
