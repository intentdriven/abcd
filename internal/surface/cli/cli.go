// Package cli is abcd's default front door: a Cobra command tree that marshals
// internal/core results to the terminal (human text or, with --json, machine
// output). It holds no business logic — every command delegates to core and
// only formats the result, so an MCP or other front door can expose the same
// core verbs without duplicating behaviour.
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/board"
	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/condition"
	"github.com/intentdriven/abcd/internal/core/dryrun"
	"github.com/intentdriven/abcd/internal/core/dryrun/receipt"
	"github.com/intentdriven/abcd/internal/core/grounds"
	"github.com/intentdriven/abcd/internal/core/history"
	"github.com/intentdriven/abcd/internal/core/identity"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/interview"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/lifeboat"
	"github.com/intentdriven/abcd/internal/core/lint"
	"github.com/intentdriven/abcd/internal/core/memory"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/provenance"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/core/recall"
	"github.com/intentdriven/abcd/internal/core/record"
	"github.com/intentdriven/abcd/internal/core/record/match"
	"github.com/intentdriven/abcd/internal/core/reflect"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/core/surface"
	"github.com/intentdriven/abcd/internal/core/tools"
	"github.com/intentdriven/abcd/internal/core/update"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// exitError carries a specific process exit code out of a command. The root
// command sets SilenceErrors, so main inspects this to choose the exit code and
// (when Msg is non-empty) print a single diagnostic line. An empty Msg means the
// command already rendered its output and only the exit code should propagate.
//
// A refusal (exit 2, or 3 when someone else holds what the call needs) also
// carries its refusal code (internal/core/refusal), which Run turns into the
// hint and the next command (spc-2610301431108175). It is built only through
// refused or exitWith. The files listed in refusalUncodedPath still build
// literals while the migration runs, and the literal test exempts only those
// (refusal_codes_test.go); once the list is gone the two fields below become
// unexported with it.
type exitError struct {
	Code int
	Msg  string
	// ref is the refusal code, refusal.None for a fault or for a refusal
	// built by a file the migration has not reached.
	ref refusal.Code
	// wall says a comparison ended a drive, which another attempt must not write over.
	wall bool
	// fence says the fence refused a drive's start. That is the machine's setting
	// and no failure of the release, so a drive that started itself again neither
	// tries again nor puts an older abcd back.
	fence bool
	// own is text in Msg that abcd made itself, a path it wrote, which the
	// argument pass at the error boundary leaves as it is (withholdAroundOwn).
	own []string
	// next, when set, is the next step of this refusal in place of the one its
	// code holds.
	next string
}

func (e *exitError) Error() string { return e.Msg }
func (e *exitError) ExitCode() int { return e.Code }

// refused builds a refusal at exit 2, or 3 when someone else holds what the
// call needs, carrying the registered code ref. The literal test holds that
// ref names a registered constant.
func refused(exit int, ref refusal.Code, msg string) *exitError {
	return &exitError{Code: exit, Msg: msg, ref: ref}
}

// exitWith builds an exit whose code is known only at run time. ref is
// required: it may be refusal.None only when the exit turns out to be 1, a
// fault. An exit of 2 or 3 with refusal.None is still returned, carrying
// refusal.Uncoded, which is never registered, so the tests that hold the
// registry and the front door fail on it.
func exitWith(exit int, ref refusal.Code, msg string) *exitError {
	if ref == refusal.None && (exit == 2 || exit == 3) {
		ref = refusal.Uncoded
	}
	return &exitError{Code: exit, Msg: msg, ref: ref}
}

// argCountCode is the usage code of a call that gave got positional
// arguments where the command takes want: too few, or too many.
func argCountCode(got, want int) refusal.Code {
	if got < want {
		return refusal.UsageMissingArgument
	}
	return refusal.UsageExtraArgument
}

// helpRunE is the RunE every sub-verb parent carries. A cobra parent with no RunE
// is not Runnable, so cobra prints help and exits 0 WITHOUT running the command's
// Args validator: an unknown sub-verb — a typo, or a retired spelling like the
// pre-spc-30 `disembark oracle` — then reads as SUCCESS to a script (iss-266).
// Giving the parent a RunE keeps bare invocation showing help while letting its
// declared Args validator run and refuse a stray token at the usual exit 2. A
// parent must therefore have BOTH: with Args nil, cobra's legacyArgs falls
// through to ArbitraryArgs and a Runnable parent still exits 0. Most parents
// declare cobra.NoArgs; `banlist` declares a custom validator, and `capture` and
// `intent` are deliberately cobra.ArbitraryArgs because their positional is free
// text (they guard typos themselves). TestEveryParentRefusesAnUnknownSubverb
// holds both halves tree-wide, so a parent added later cannot reintroduce the
// hole by missing either one.
func helpRunE(cmd *cobra.Command, _ []string) error { return cmd.Help() }

// failOpenNoArgs is cobra.NoArgs for the two parents a HOST HOOK reaches: `guard`
// (PreToolUse runs `guard hook` before every shell command) and `hook`
// (UserPromptSubmit runs `hook prompt-router` before every prompt).
//
// On the hook plane an exit status is not a diagnostic, it is an INSTRUCTION: the
// host reads 2 as "block this action". Cobra's usage error exits 2, which is
// right in a terminal and wrong here — it makes abcd answer a question it did not
// evaluate. `guard hook`'s contract (spc-16, itd-103 AC 1) is fail-open-loud:
// only the guard's own decision blocks (the host's deny, exit 0 with the
// decision on stdout), and every path that is NOT a decision exits 1 so the
// command still runs and the warning is still seen. An unknown sub-verb is not
// a decision.
//
// This is reachable because the manifest and the binary can skew — hooks/hooks.json
// ships with the plugin git clone while hooks/bootstrap.sh fetches the binary from
// the latest release — so a renamed hook sub-verb would otherwise block every
// shell command in the session, and the PreToolUse wrapper cannot rescue it: that
// wrapper treats 2 as a recognised code, so its "FAILED TO RUN … UNGUARDED" net
// never fires (iss-267).
//
// The refusal stays loud and non-zero, so iss-266's guarantee is intact: a
// mistyped sub-verb never reads as success. Only the code moves, from the host's
// blocking status to its non-blocking one.
//
// SCOPE, stated plainly because the gap matters more than the fix: this covers
// the unknown-SUB-VERB path under these two parents, and nothing else. Three
// neighbouring paths still exit 2, deliberately — an unknown TOP-LEVEL token hits
// the root's validator (root's exit-2 contract is pinned by three other tests and
// inverting it is a larger change than this), a stray positional on a LEAF such
// as `guard hook` exits 2, and any unknown FLAG exits 2 through FlagErrorFunc.
// None is reachable from today's manifest. What keeps them unreachable is not
// this function but the doctrine the manifest test enforces: hooks.json's
// spellings are frozen, and a rename is absorbed by an alias in the binary. That
// is iss-269.
// failOpenFlagError is FlagErrorFunc for the hook plane, for the same reason as
// failOpenNoArgs: an unknown flag is a usage error abcd cannot answer, and on this
// plane cobra's exit 2 is the host's instruction to BLOCK. This is the half
// iss-267 left behind, and it is the one a future manifest change makes
// reachable — add a flag to a hooks.json invocation and it skews against every
// older binary that has never heard of it (iss-269).
func failOpenFlagError(_ *cobra.Command, err error) error {
	return &exitError{Code: 1, Msg: err.Error() + hookPlaneSkewNote}
}

// hookPlaneSkewNote is the second line both hook-plane refusals carry: what the
// exit code means here, and the one thing that actually fixes it.
const hookPlaneSkewNote = "\nabcd: refusing at exit 1, not the host's blocking status — a usage error abcd" +
	" cannot answer is not a decision to block. If a hook invoked this, the plugin manifest and the" +
	" binary have skewed; re-run hooks/bootstrap.sh or reinstall the plugin."

// applyHookPlaneFailOpen installs the fail-open usage handling on every command a
// host hook can reach — the paths named in hooks/hooks.json, plus the parents on
// the way to them. It runs AFTER markUsageErrorsExitTwo, which sets a
// FlagErrorFunc, an Args wrapper and a flag-group PreRunE on every command and
// would otherwise replace these; the same ordering applyBanlistFlagErrors needs,
// and for the same reason.
//
// The set is spelled out rather than "everything under guard and hook" because
// `guard check` sits under the same parent and its contract is the OPPOSITE: it
// is the human/scriptable verb, where a fault exits 2 so a caller never reads
// silence as clearance (spc-16). Sweeping the subtree would quietly invert it.
// TestHookPlaneFailsOpenOnEveryUsageError derives the same set from the manifest
// and would fail if this list drifted from it.
func applyHookPlaneFailOpen(root *cobra.Command) {
	for _, path := range [][]string{
		{"guard"}, {"guard", "hook"},
		{"hook"}, {"hook", "prompt-router"}, {"hook", "prompt-router-reset"},
		{"hook", "session-start"}, {"hook", "session-end"},
		{"hook", "subagent-stop"}, {"hook", "question-answered"},
		{"hook", "subagent-start"},
		{"hook", "permission-request"}, {"hook", "notification"},
		{"hook", "stop"}, {"hook", "stop-failure"},
		{"hook", "dogfood-binary"},
	} {
		if cmd := findByPath(root, path); cmd != nil {
			cmd.SetFlagErrorFunc(failOpenFlagError)
			cmd.Args = failOpenNoArgs
			cmd.PreRunE = failOpenFlagGroups(cmd.PreRunE)
		}
	}
}

// failOpenFlagGroups wraps the PreRunE markUsageErrorsExitTwo installs, which
// refuses a flag-group violation (two flags of a mutually exclusive group set
// at once) at exit 2. The group check runs here first and refuses at 1, as the
// other two hook-plane usage errors do, so the wrapped PreRunE's own check then
// passes and it goes on to the command's own. No hook command declares a group
// today; the first one declared would otherwise have been the host's BLOCK
// (iss-2609251755278758, iss-269).
func failOpenFlagGroups(next func(*cobra.Command, []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		if err := cmd.ValidateFlagGroups(); err != nil {
			return &exitError{Code: 1, Msg: err.Error() + hookPlaneSkewNote}
		}
		if next != nil {
			return next(cmd, args)
		}
		return nil
	}
}

// findByPath walks the tree by name. Deliberately NOT cobra's Find: that calls
// stripFlags, which calls mergePersistentFlags, which makes HasAvailableFlags()
// true — so merely LOOKING UP a command at construction time appends " [flags]"
// to its UseLine and silently rewrites the generated CLI reference. The drift
// gate caught it; this walk has no side effect at all.
func findByPath(root *cobra.Command, path []string) *cobra.Command {
	cur := root
	for _, name := range path {
		var next *cobra.Command
		for _, sub := range cur.Commands() {
			if sub.Name() == name {
				next = sub
				break
			}
		}
		if next == nil {
			return nil
		}
		cur = next
	}
	return cur
}

func failOpenNoArgs(cmd *cobra.Command, args []string) error {
	if err := cobra.NoArgs(cmd, args); err != nil {
		return &exitError{Code: 1, Msg: err.Error() + hookPlaneSkewNote}
	}
	return nil
}

// NewRootCommand builds the abcd command tree. Bare `abcd` renders a read-only
// status board (abcd's convention: bare invocation never mutates); subcommands
// carry the actions.
func NewRootCommand() *cobra.Command {
	return newRootCommand(surface.NextFor)
}

// newRootCommand is NewRootCommand with the next-steps lookup injected, so a
// test can give a fixture verb an entry without swapping the binary's table.
func newRootCommand(nextFor func(path string) (surface.Next, bool)) *cobra.Command {
	var asJSON bool
	var noColor bool
	var viewFlag, formatFlag string
	var agentHelp bool
	var showVersion bool
	var editRecord bool
	var listItems bool

	root := &cobra.Command{
		Use: "abcd [<record-id>]",
		Long: "Agent-based configuration for development.\n\n" +
			"Bare `abcd` renders the read-only status board — what can I do. A single\n" +
			"positional matching a record id (`iss-N`, `itd-N`, `spc-N`, `adr-N`, `dcn-N`,\n" +
			"`adm-N`, `srp-N` or `rfm-N`) instead reports what that record is, where it\n" +
			"lives, and the next move for its lifecycle state — what is this. N is either\n" +
			"a short ordinal from before ids were minted or the sixteen-digit stamp minted\n" +
			"since; both resolve. The bare and the id form are strictly read-only; any\n" +
			"other positional is refused as an unknown command.\n\n" +
			"`--version` reports the running binary's version, install mode and vintage.\n" +
			"When that binary sits in a plugin root other than the one this session\n" +
			"resolves, the report — like bare `abcd ahoy` — adds a `superseded_root` note\n" +
			"naming both roots by the commit each was installed from; the version, vintage\n" +
			"and staleness it reports are unchanged.",
		SilenceUsage:  true,
		SilenceErrors: true,
		// Under --json, a visible command's stdout carries its path and its
		// next steps, so render can add them to a successful result
		// (spc-2610301431108175 step 6, next_steps.go). No sub-command
		// declares a pre-run hook of its own, which would replace this one.
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			installNextSteps(cmd, asJSON, nextFor)
			installLedgerNotes(cmd, asJSON)
			return nil
		},
		// Bare answers "what can I do"; `abcd <id>` answers "what is this, and
		// what is my next move" (spc-26). The positional is accepted iff it
		// matches the record-id shape — any other positional reproduces
		// cobra.NoArgs' unknown-command error byte-for-byte, so the id gate
		// never widens the root's surface.
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 && record.IDRe.MatchString(args[0]) {
				return nil
			}
			return cobra.NoArgs(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			// --agent modifies the help and nothing else; on the board it would
			// be a flag that silently does nothing (itd-146).
			if agentHelp {
				return &exitError{Code: 2, Msg: helpAgentRefusal}
			}
			// --version is where every tool keeps its version
			// (itd-2609212130136102). It answers alone: a record id beside it
			// would be a second question the flag silently drops.
			if showVersion {
				if len(args) > 0 {
					return &exitError{Code: 2, Msg: "--version takes no argument; run `abcd --version`"}
				}
				for _, f := range []string{"view", "format", "list"} {
					if cmd.Flags().Changed(f) {
						return &exitError{Code: 2, Msg: fmt.Sprintf("--version answers alone; --%s chooses how the board is drawn, so pass one or the other", f)}
					}
				}
				return runVersion(cmd, asJSON, false)
			}
			// The board's view and form (spc-2610031844142274): --json beside
			// --format is two answers to one question, and a record id's answer
			// has one form, so either flag beside one is refused too.
			view, err := boardView(viewFlag)
			if err != nil {
				return err
			}
			form, err := boardForm(formatFlag)
			if err != nil {
				return err
			}
			if asJSON && cmd.Flags().Changed("format") {
				return &exitError{Code: 2, Msg: "--json and --format each choose the board's form; pass one of them"}
			}
			// --list draws the summary's items as rows; --format names another
			// form, so the two are one question asked twice. --json carries
			// every item whichever is asked.
			if listItems && cmd.Flags().Changed("format") {
				return &exitError{Code: 2, Msg: "--list and --format each choose the board's form; pass one of them"}
			}
			if len(args) == 1 {
				for _, f := range []string{"view", "format", "list"} {
					if cmd.Flags().Changed(f) {
						return &exitError{Code: 2, Msg: fmt.Sprintf("--%s chooses how the board is drawn; a record id's answer has one form, so pass one or the other", f)}
					}
				}
			}
			// --edit opens a record's file, so it needs the record and answers
			// in the editor, not on stdout.
			switch {
			case editRecord && len(args) == 0:
				return &exitError{Code: 2, Msg: "--edit opens one record's file; name it: abcd <id> --edit (nothing opened)"}
			case editRecord && asJSON:
				return &exitError{Code: 2, Msg: "--edit opens the record in your editor and prints nothing, so it takes no --json (nothing opened)"}
			}
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			// Record-id dispatch: read-only describe, never a write.
			if len(args) == 1 {
				d, err := record.Describe(cwd, args[0])
				if err != nil {
					// Not here is not "not found" when a peer holds it
					// (itd-2609091416295622): the consult runs only now.
					return peerHeldRefusal(cwd, "", args[0], refusal.None, err)
				}
				// An issue is read from this checkout's ledger, so the answer
				// names that ledger as every capture verb does
				// (iss-2609202053570475): the same id may sit in another
				// worktree's ledger, in another state.
				emit := render
				if strings.HasPrefix(args[0], "iss-") {
					if root, rerr := capture.LedgerRoot(cwd); rerr == nil {
						if !asJSON {
							id := ledgerIdentityOf(root)
							sayLedger(cmd, fmt.Sprintf("abcd: ledger of %s%s",
								termsafe.Sanitize(id.Checkout), branchPhrase(id.Branch)))
						}
						emit = func(w io.Writer, asJSON bool, v any, text func(io.Writer)) error {
							return renderLedger(w, asJSON, root, v, text)
						}
					}
				}
				// The file's root: the ledger's for an issue, the checkout's
				// for every other family; d.Path is relative to it.
				fileRoot := cwd
				if r, rerr := gitutil.CheckoutRoot(cwd, "the record"); rerr == nil {
					fileRoot = r
				}
				if strings.HasPrefix(args[0], "iss-") {
					if r, rerr := capture.LedgerRoot(cwd); rerr == nil {
						fileRoot = r
					}
				}
				abs := filepath.Join(fileRoot, filepath.FromSlash(d.Path))
				if editRecord {
					if err := recordOpener().open(abs); err != nil {
						return &exitError{Code: 2, Msg: "abcd " + args[0] + ": " + err.Error()}
					}
					return nil
				}
				return emit(cmd.OutOrStdout(), asJSON, d, func(w io.Writer) {
					// The text is a summary (record_summary.go): the record's
					// text, its link, its state and its next move; the links
					// and every next move are --json's. Title and link values
					// come from record files a hostile clone can shape, so the
					// renderer masks every string before the terminal.
					writeSummary(w, recordSummary(d, record.WebLink(fileRoot, d.Path)), noColor)
				})
			}
			// The banner: interactive-TTY bare invocation only, per adr-49 —
			// --json, pipes, and hooks never receive a decoration byte, and
			// the status board below renders exactly as it always has.
			if !asJSON && bannerTTY(cmd.OutOrStdout()) {
				writeBanner(cmd.OutOrStdout(), noColor, os.Getenv)
			}
			st, err := core.Status(cwd)
			if err != nil {
				return err
			}
			// The board is the output most often pasted, so it names the
			// checkout by the display rule — home-relative under HOME, the
			// directory's base name outside it — in the text form and in
			// --json alike (iss-2609281613094952). No consumer acts on dir: the
			// plugin page relays it, and a reader that needs the path already
			// has its own working directory.
			st.Dir = fsutil.DisplayPath(st.Dir)
			ver := core.NewVersion()
			peersLine, worktreesLine := boardScan(cwd, cmd.ErrOrStderr())
			bo := boardOutput{StatusInfo: st, View: viewName(view), Version: ver.Version, Statusline: boardPresence(cwd, cmd.ErrOrStderr()), Peers: peersLine, Worktrees: worktreesLine, Inbox: boardInbox(cmd.ErrOrStderr()), Oracle: boardOracle(cwd, cmd.ErrOrStderr()), Reviews: boardReviews(cwd, cmd.ErrOrStderr()), Status: boardStatus(cwd, cmd.ErrOrStderr()), Facilitator: readBoardFacilitator(cwd), Bumps: boardBumps(cwd, cmd.ErrOrStderr()), Findings: boardFindings(cwd, cmd.ErrOrStderr()), CILimits: boardCILimits(cwd, cmd.ErrOrStderr()), Retrospectives: boardRetrospectives(cwd, cmd.ErrOrStderr()), Drive: boardDrive(cwd, cmd.ErrOrStderr()), InUse: boardInUse(cwd)}
			// One renderer draws both views in both forms; the surface reads
			// the window, the colour rung and the locale and hands them in
			// (spc-2610031844142274). In a pipe the board is drawn at Mono and
			// 80 columns (A2). Every line is laid at the window's width
			// (iss-2610031207397996), and the directory and every title are
			// masked before they are measured (iss-2609281736483740).
			frame := board.Frame{
				View:  view,
				Form:  form,
				Width: boardWidth(cmd.OutOrStdout()),
				Rung:  boardRung(cmd.OutOrStdout(), noColor),
				ASCII: !term.UTF8Locale(os.Getenv),
			}
			return render(cmd.OutOrStdout(), asJSON, bo, func(w io.Writer) {
				// The board, its form not named, is a summary in either view
				// (board_summary.go), and --list its items as rows; `--format
				// text` keeps the full rows, and the markdown form is the
				// board's own render.
				switch {
				case listItems:
					writeSummary(w, boardListSummary(bo), noColor)
					return
				case cmd.Flags().Changed("format"):
				case view == board.Facilitator:
					writeSummary(w, facilitatorSummary(st, bo), noColor)
					return
				default:
					writeSummary(w, productSummary(st, bo), noColor)
					return
				}
				for _, l := range board.Render(board.Input{Dir: st.Dir, Status: bo.Status, Rows: boardRows(st, bo), Version: ver, Merges: bo.Facilitator.merges(), Drive: bo.Drive.forBoard(), InUse: bo.InUse}, frame) {
					fmt.Fprintln(w, l)
				}
			})
		},
	}
	// The help states WHERE the outcome lands and how a refusal is recognised,
	// because this flag's whole audience is a consumer that has to tell one from
	// the other without reading prose (iss-2609100519128005). It is the one line
	// the generated reference page carries about the contract.
	root.PersistentFlags().BoolVar(&asJSON, "json", false,
		`emit machine-readable JSON on stdout; a refusal is a {"abcd":"error","error":…,"exit_code":…} object on stdout too, with "code", "hint" and "next" once the refusal is coded (abcd explain <code>), and exits non-zero`)
	// Root-local by design: colour exists only on the bare invocation, so a
	// persistent flag would be dead surface on every subcommand (itd-112).
	root.Flags().BoolVar(&noColor, "no-color", false, "render the banner and the board without color")
	// Root-local for the same reason: the board's view and form exist only on
	// the bare invocation (spc-2610031844142274, open question 1).
	enumFlag(root.Flags(), &viewFlag, "view", "", "the board's view: ", boardViews, " (default product)")
	enumFlag(root.Flags(), &formatFlag, "format", "", "the board's form: ", boardForms,
		" (default text); markdown is a list a host session pastes unchanged; with no form named either view is a summary, and text names its full rows")
	// Root-local for the same reason: the board's items exist only on the bare
	// invocation.
	root.Flags().BoolVar(&listItems, "list", false,
		"list the board's items, one row each: what is building, then what is ready to build in pick order, by id and title")
	// Root-local for the same reason: only the root's help has blocks (itd-146).
	root.Flags().BoolVar(&agentHelp, "agent", false,
		"with --help, list the verbs agents and hosts call as well, each naming the page to read next")
	// Root-local: the version is the binary's, not any verb's. It prints what
	// the `version` verb printed — version, install mode, vintage — from disk
	// alone; the network check is `update --check`.
	// No backquotes in a flag's usage string: cobra reads the first backquoted
	// word as the flag's argument placeholder.
	root.Flags().BoolVar(&showVersion, "version", false,
		"print abcd's version, install mode, and vintage, from disk alone (the release check is: abcd update --check)")
	// Root-local: only a record id's answer has a file to open.
	root.Flags().BoolVar(&editRecord, "edit", false,
		"with a record id, open the record's file: in $VISUAL or $EDITOR at a terminal, else with the system's text-file handler")

	root.AddCommand(newUpdateCommand(&asJSON))
	root.AddCommand(newModeCommand(&asJSON))
	root.AddCommand(newChecklistCommand(&asJSON))
	root.AddCommand(newPeersCommand(&asJSON))
	root.AddCommand(newReserveCommand(&asJSON))
	root.AddCommand(newAnnounceCommand(&asJSON))
	root.AddCommand(newStatusCommand(&asJSON))
	root.AddCommand(newSweepCommand(&asJSON))
	root.AddCommand(newNeedsCommand(&asJSON))
	root.AddCommand(newStartCommand())
	root.AddCommand(newLandingsCommand(&asJSON))
	root.AddCommand(newAgentsCommand(&asJSON))
	root.AddCommand(newExplainCommand(&asJSON))
	root.AddCommand(newLandCommand(&asJSON))
	root.AddCommand(newDrainCommand(&asJSON))
	root.AddCommand(newBuildCommand(&asJSON))
	root.AddCommand(newLabCommand(&asJSON))
	root.AddCommand(newExperimentCommand(&asJSON))
	root.AddCommand(newImplementCommand(&asJSON))
	root.AddCommand(newReportCommand(&asJSON))
	root.AddCommand(newMemoryCommand(&asJSON))
	root.AddCommand(newInboxCommand(&asJSON))
	root.AddCommand(newDashboardCommand(&asJSON))
	root.AddCommand(newSessionCommand(&asJSON))
	root.AddCommand(newStatuslineCommand(&asJSON))

	root.AddCommand(newAhoyCommand(&asJSON))
	root.AddCommand(newLintCommand(&asJSON))
	root.AddCommand(newGuardCommand(&asJSON))
	root.AddCommand(newIdentityCommand(&asJSON))

	var launchDryRun, launchDeepSmoke, launchFetchBaseline, launchList bool
	var launchBaseline, launchShow string
	launchCmd := &cobra.Command{
		Use: "launch [--dry-run [--list | --show <part>]]",
		Long: "Preview the release bundle and run the release gates with --dry-run; nothing is\n" +
			"published. The preview also renders the release cut the next `launch ship` would\n" +
			"make: the derived version, the deciding impact, the records, and the guard verdict.\n" +
			"A refused cut is reported, and changes nothing about the preview's exit.\n\n" +
			"The text is a summary: a short warning for each gate not run or verdict not known,\n" +
			"then the secret or PII hits and the other refusals a cut would meet, the checks\n" +
			"that passed, the stale markers and the records in the next cut, each with the\n" +
			"command that shows it, and the command to run next. --show <part> lists one part\n" +
			"(" + strings.Join(launchShowParts, ", ") + "); --list prints the whole bundle\n" +
			"report and the cut. --json carries everything whichever is asked.\n\n" +
			"The dirty-tree gate compares the working tree with HEAD byte for byte. The repository's\n" +
			"content filters (filter.<name>.clean, .smudge and .process) are switched off for that\n" +
			"comparison, so no program a filter names runs. A filter the repository marks required\n" +
			"(filter.<name>.required, which `git lfs install --local` sets) makes git refuse the\n" +
			"comparison instead wherever the file timestamps git saved do not match the working\n" +
			"tree (a copied or restored checkout, say): the gate then reports the tree unreadable,\n" +
			"never clean.\n\n" +
			"The comparison does not look inside a checked-out submodule, so uncommitted content\n" +
			"inside one does not make the tree dirty and no program the submodule's own\n" +
			"configuration names runs; a submodule moved to a different commit still does.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			if !launchDryRun {
				return fmt.Errorf("abcd launch: pass --dry-run to preview the bundle (publishing is not wired at this stage)")
			}
			switch {
			case launchList && cmd.Flags().Changed(launchShowFlag):
				return &exitError{Code: 2, Msg: "abcd launch --dry-run: --list shows the whole preview and --show one part of it; give one of them"}
			case cmd.Flags().Changed(launchShowFlag) && !slices.Contains(launchShowParts, launchShow):
				return &exitError{Code: 2, Msg: "abcd launch --dry-run: --show takes " + strings.Join(launchShowParts, ", ") + " (the value given is not repeated here)"}
			case cmd.Flags().Changed(launchShowFlag) && asJSON:
				return &exitError{Code: 2, Msg: "abcd launch --dry-run: --show narrows the text to one part, and --json already carries every part; leave one out"}
			}
			// The preview carries the release cut, which is a fact about the
			// repository, so the whole preview reads the checkout root wherever
			// it is run, as the cut always has (iss-2609251713073532): from a
			// subdirectory it no longer reads the subdirectory as a repository
			// that declares nothing. Outside a checkout it reads the working
			// directory, as it did, and refuses there as it did.
			if root, rerr := gitutil.CheckoutRoot(cwd, "the release record"); rerr == nil {
				cwd = root
			}
			// The parity diff measures the payload against the previous
			// release's, rendered fresh at its tag unless --fetch-baseline asks
			// for the published archive (adr-38: the network answers only an
			// explicit ask). A configured baseline that is wrong is an operand
			// error, never a first launch.
			parity, err := launchParityInput(cwd, launchBaseline, launchFetchBaseline, cmd.ErrOrStderr())
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd launch --dry-run: " + scrubPaths(err)}
			}
			var deep launch.PageRunner
			if launchDeepSmoke {
				deep = subprocessPageRunner
			}
			// The preview is the first phase of a cut, and is timed as one
			// (iss-2612170911480630) once it reports: a refused cut is timed
			// refused, and a preview that cannot report writes nothing.
			clock := newCutClock(cmd, cwd)
			clock.begin(reflect.PhasePreview)
			rep, err := launch.DryRun(launch.DryRunRequest{
				RepoRoot:  cwd,
				Parity:    parity,
				DeepSmoke: deep,
				Version:   publishedVersion(cwd),
				// Grading the citation baseline needs the lint engine, which
				// imports launch for its semver — so the measurement is taken
				// HERE, where both are already in scope, and handed in as data.
				Citations: citationPreflight(cwd),
				// The rate table's reader sits above launch too.
				RateTable: rateTablePreflight(cwd, time.Now()),
				// Same reason, same shape: measured here, handed in as data.
				Receipts: receiptPreflight(cwd),
				// The documentation audit is the docs-lint engine, which also
				// imports launch: measured here, handed in as data.
				DocAudit: docAuditPreflight(cwd),
				// The targeted intents live in the intent store, which also
				// sits above launch: read here, handed in as data.
				Targets: launchTargets(cwd, cmd.ErrOrStderr()),
				// The macOS suite's latest verdict, from what `abcd status`
				// kept of the forge's answer: the reader is the reservation
				// package's, which sits above launch. It asks the forge nothing.
				MacOSSuite: launchMacOSSuite(cwd),
			})
			if err != nil {
				return errors.New("abcd launch --dry-run: " + launchPayloadRefusal(err))
			}
			// Beside the bundle, the cut the release would make
			// (spc-2610100613109045, decision 5). It is read after the bundle
			// report, so a dry run that refuses still refuses as it did.
			cut, cutErr := previewCut(cwd)
			clock.end(cut == nil || !cut.Ready)
			// Every preview leaves its pre-flight report in the local logs tier
			// (itd-65), the cut's tags and guard findings in it
			// (spc-2610040741034208 step 4); the preview still refuses nothing
			// and exits 0.
			pre := rep.PreflightReport(time.Now())
			pre.Cut = reportCut(cut)
			rep.ReportPath, rep.ReportError = writePreflight(cwd, pre)
			preview := launchPreview{DryRunReport: rep, Cut: cut, CutError: cutErr}
			if b, why := cutBlockers(cwd); why == "" {
				preview.Blockers = &b
			} else {
				preview.BlockersError = why
			}
			return render(cmd.OutOrStdout(), asJSON, preview, func(w io.Writer) {
				switch {
				case launchList:
					renderLaunchList(w, preview)
				case cmd.Flags().Changed(launchShowFlag):
					renderLaunchShow(w, preview, launchShow)
				default:
					writeSummary(w, launchSummary(preview), false)
				}
			})
		},
	}
	launchCmd.Flags().BoolVar(&launchDryRun, "dry-run", false, "preview the launch bundle, its gates and the release cut without publishing")
	launchCmd.Flags().BoolVar(&launchList, launchListFlag, false, "with --dry-run, print the whole bundle report and the release cut")
	launchCmd.Flags().StringVar(&launchShow, launchShowFlag, "", "with --dry-run, list one part of the preview: "+strings.Join(launchShowParts, ", "))
	launchCmd.Flags().BoolVar(&launchDeepSmoke, "deep-smoke", false,
		"also run the installability smoke's deep tier: render every command, skill and agent page's help in an isolated subprocess (always on in the cut)")
	launchCmd.Flags().StringVar(&launchBaseline, "baseline", "",
		"the release tag the payload parity diff measures against (default: the newest release tag)")
	launchCmd.Flags().BoolVar(&launchFetchBaseline, "fetch-baseline", false,
		"read the parity baseline from the tag's published plugin archive, verified against the release's checksums.txt (a network fetch; default: a fresh render at the tag)")
	// `ship` is the release-cut verb: the dry-run above previews the launch
	// BUNDLE, this cuts the RELEASE (version + changelog record set). They hang
	// off one command because they gate the same event.
	launchCmd.AddCommand(newLaunchShipCommand(&asJSON))
	// `archive` is the release gate's half of the pinned plugin archive
	// (adr-2609231048308186): the release workflow renders it from the tagged
	// commit and publishes it, and `pin` moves the marketplace entry to it once
	// the release serves it (iss-2612040956085416).
	launchCmd.AddCommand(newLaunchArchiveCommand(&asJSON))
	launchCmd.AddCommand(newLaunchPinCommand(&asJSON))
	// `scaffold` writes the changelog-driven release machinery (release.yml,
	// auto-release.yml, runbook) into a managed repo that lacks it (itd-93). It
	// extends 04-launch because launch already owns how a release is cut and gated.
	launchCmd.AddCommand(newLaunchScaffoldCommand(&asJSON))
	// `reland` is the person's way to land a bot's dependency bump while the
	// workflow `scaffold --dependency-reauthor` lays cannot re-author it
	// (iss-2611220952509874): judged by that workflow's own script.
	launchCmd.AddCommand(newLaunchRelandCommand(&asJSON))
	// `receipts` runs the release job's semantic-receipt gate locally, before
	// the merge, through the same reader the job runs (itd-93 AC7).
	launchCmd.AddCommand(newLaunchReceiptsCommand(&asJSON))
	// `manifests` is the manifest lockstep checker's own front door (itd-69):
	// the check the preview, the cut and the render run, over a named tree at
	// the polarity the caller chooses.
	launchCmd.AddCommand(newLaunchManifestsCommand(&asJSON))
	// `smoke-pages` is the deep installability tier's child process (itd-66):
	// hidden and operator-internal, re-executed by the preview and the cut.
	launchCmd.AddCommand(newLaunchSmokePagesCommand())
	root.AddCommand(launchCmd)

	// `reflect` is the release retrospective (itd-24): the seed a cut release's
	// interview opens from, and the one write that files it.
	root.AddCommand(newReflectCommand(&asJSON))
	root.AddCommand(newEmbargoCommand(&asJSON))

	root.AddCommand(newCaptureCommand(&asJSON))
	root.AddCommand(newBanlistCommand(&asJSON))
	root.AddCommand(newLibraryCommand(&asJSON))
	root.AddCommand(newRulesCommand(&asJSON))
	root.AddCommand(newHookCommand(&asJSON))
	root.AddCommand(newHistoryCommand(&asJSON))
	root.AddCommand(newDocsCommand(&asJSON))
	root.AddCommand(newIntentCommand(&asJSON))
	root.AddCommand(newIdeateCommand(&asJSON))
	root.AddCommand(newDecideCommand(&asJSON))
	root.AddCommand(newSpecCommand(&asJSON))
	root.AddCommand(newDisembarkCommand(&asJSON))
	root.AddCommand(newEmbarkCommand(&asJSON))
	root.AddCommand(newSiteCommand(&asJSON))
	root.AddCommand(newReadingCommand(&asJSON))
	root.AddCommand(newScribeCommand(&asJSON))

	// Every visible verb's sentence (itd-2609212113220149), set from the surface
	// manifest before anything renders a list, so the one declaration is what
	// every command list, help and page shows.
	applySentences(root, surface.SentenceFor)
	// One worked example per verb that takes a required input, from the same
	// manifest (iss-2609100508565741).
	applyExamples(root, surface.ExampleFor)

	// The grouped help (itd-146): every visible verb filed under a group, and
	// the root's help rendering the person's groups, or both blocks with --agent.
	applyHelpPlacement(root, &agentHelp)

	// A cobra usage error (unknown flag, unknown subcommand, stray positional
	// argument) is a plain error with no ExitCode(), so Run() would map it to
	// exit 1 — but `abcd lint` documents Conftest's tri-state where exit 1 means
	// "warnings only" (lint.go). A mistyped invocation must not masquerade as a
	// clean-ish gate pass: usage errors exit 2, like every usage error abcd raises
	// itself. Flag-parse errors route through FlagErrorFunc; argument errors come
	// from each command's Args validator — wrap both across the whole tree (B13).
	// A refusal names every unmet requirement the verb's Use line declares at
	// once (requirements.go, iss-2609100531051385). Before the generic tagging,
	// which would otherwise hand it cobra's positional error already coded and
	// indistinguishable from a validator's own chosen refusal.
	aggregateUsageRequirements(root)
	markUsageErrorsExitTwo(root)
	// AFTER the generic tagging, which sets a FlagErrorFunc on every command: the
	// banlist verbs need one that does NOT quote the offending token, because for
	// them the token may be a private pattern. Applied here rather than in the verb
	// so the ordering is explicit — the generic pass would otherwise overwrite it.
	applyBanlistFlagErrors(root)
	applySourceFlagErrors(root)
	// Also after the generic tagging: the assemble verb's flag refusal names the
	// two operands the design admits, because the operand it most often refuses
	// is one it used to take (adr-2609021016286571).
	applyReadingFlagErrors(root)
	// Also after the generic tagging: the two flags the one outbound switch
	// replaced are refused naming it (iss-2610152024327989).
	applyRetiredInstallFlags(root)
	// Also after the generic tagging: cobra's help verb inherits the root's
	// flag-error function, and `abcd help --agent` names the spelling that works.
	applyHelpVerbAgentRefusal(root)
	// Also after the generic tagging, and last: on the hook plane exit 2 is the
	// host's instruction to BLOCK, so every usage error a hook can provoke refuses
	// at exit 1 instead (iss-269).
	applyHookPlaneFailOpen(root)
	// After every pass that sets a flag-error function: each receives the
	// parser's error reworded to name the flag, never the text passed with it
	// (usage_errors.go).
	applyUsageFlagErrors(root)
	// Truly last: every flag-error function above is wrapped so Run can tell a
	// flag-parse refusal from any other, and answer it in JSON when the caller
	// typed --json (iss-2609292352131344).
	markFlagParseErrors(root)

	return root
}

// flagParseError marks a refusal raised while cobra parsed the flags. The parse
// stops at the first bad flag, so a --json after it is never read and the
// persistent flag still reads false when Run renders the refusal. It unwraps to
// the refusal each flag-error function chose, whose exit code and wording stand.
//
// It also carries the refusal's usage code, read from the parser's own error
// type before any pass rewords it (usage_errors.go, flagErrorCode).
type flagParseError struct {
	err  error
	code refusal.Code
}

func (e *flagParseError) Error() string { return e.err.Error() }
func (e *flagParseError) Unwrap() error { return e.err }

// markFlagParseErrors wraps the flag-error function of every command in the
// tree, whichever function the passes above left there, so the one decision
// below it (the --json fallback in Run) sees every flag-parse refusal.
func markFlagParseErrors(c *cobra.Command) {
	inner := c.FlagErrorFunc()
	c.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		if out := inner(cmd, err); out != nil {
			return &flagParseError{err: out, code: flagErrorCode(err)}
		}
		return nil
	})
	for _, sub := range c.Commands() {
		markFlagParseErrors(sub)
	}
}

// jsonRequestedIn reports whether the raw arguments carry a --json the caller
// typed as a flag: a bare --json or --json=<true> before any -- terminator.
// It is read only for a flag-parse refusal, where the parse never reached the
// flag (iss-2609292352131344).
func jsonRequestedIn(args []string) bool {
	for _, a := range args {
		if a == "--" {
			return false
		}
		if a == "--json" {
			return true
		}
		if v, ok := strings.CutPrefix(a, "--json="); ok {
			if b, err := strconv.ParseBool(v); err == nil && b {
				return true
			}
		}
	}
	return false
}

// markUsageErrorsExitTwo walks the command tree and tags every cobra usage error
// with exit code 2, so a parse/usage failure never lands on the ambiguous exit 1
// that the audit tri-state reserves for "warnings only" (B13). Flag-parse errors
// are routed through FlagErrorFunc (inherited by children, but set on each for
// clarity); argument-validation errors (cobra.NoArgs violations, unknown
// subcommands) surface from each command's Args validator, which is wrapped.
// Flag-group errors (two flags of a mutually exclusive group set at once) come
// from neither: cobra checks the groups after PreRunE and returns a plain
// error, so each command's PreRunE runs that same check first and tags its
// refusal (iss-2609251734057081).
//
// A validator that ALREADY chose an exit code keeps it. Exit 2 is the right
// default for a usage error, but it is not universal: on the hook plane 2 is the
// host's blocking status, so the `guard` and `hook` parents refuse at 1 instead
// (failOpenNoArgs, iss-267). Re-stamping every validator error here would silently
// undo that — which it did, until this branch.
func markUsageErrorsExitTwo(c *cobra.Command) {
	c.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return &exitError{Code: 2, Msg: err.Error()}
	})
	if validate := c.Args; validate != nil {
		c.Args = func(cmd *cobra.Command, args []string) error {
			if err := validate(cmd, args); err != nil {
				var coded *exitError
				if errors.As(err, &coded) {
					return err
				}
				return &exitError{Code: 2, Msg: err.Error()}
			}
			return nil
		}
	}
	preRunE, preRun := c.PreRunE, c.PreRun
	c.PreRunE = func(cmd *cobra.Command, args []string) error {
		if err := cmd.ValidateFlagGroups(); err != nil {
			return &exitError{Code: 2, Msg: err.Error()}
		}
		if preRunE != nil {
			return preRunE(cmd, args)
		}
		if preRun != nil {
			// cobra runs PreRun only when PreRunE is unset, so the one this
			// wrapper replaces is called here.
			preRun(cmd, args)
		}
		return nil
	}
	for _, sub := range c.Commands() {
		markUsageErrorsExitTwo(sub)
	}
}

// docsLintResult is the machine-readable envelope for `abcd lint docs`: the
// findings plus the blocker count that decides the exit status.
type docsLintResult struct {
	Findings []lint.Finding `json:"findings"`
	Blockers int            `json:"blockers"`
	// Checks is how many checks the configuration armed (banned tokens plus
	// enabled rules). Zero means nothing was checked, and an empty findings list
	// beside it is not a pass (iss-2609150805167646).
	Checks int `json:"checks"`
	// Documents is how many markdown documents the roots held for the
	// per-document rules to read. Zero means those rules read nothing.
	Documents int `json:"documents"`
	// NothingChecked is true when the lint checked nothing: no rule is armed,
	// or the roots hold no document. The exit status stays 0 there (ruling G2,
	// 2026-09-23), so this and Warning are how a caller tells it from a pass.
	NothingChecked bool `json:"nothing_checked"`
	// Warning says that nothing was checked, and why. Empty otherwise.
	Warning string `json:"warning,omitempty"`
	// Pruned names the gitignored paths under the roots the lint did not read,
	// a wholly ignored directory once with its trailing slash. A gitignored path
	// is not the repository's documentation (iss-2609151952353626), and a lint
	// that skipped one says so rather than reading as a smaller tree.
	Pruned []string `json:"pruned,omitempty"`
}

// docsLintNothingCheckedWarning returns the loud warning for a lint that
// checked nothing, naming why, or "" when it checked something. ref is the
// config as the user knows it.
func docsLintNothingCheckedWarning(checks, documents int, roots []string, ref string) string {
	const lead = "nothing was checked: "
	const tail = "; the exit status is 0 because no rule was broken, which is not a pass"
	switch {
	case checks == 0:
		return lead + "no rules are configured in " + ref + tail
	case len(roots) == 0:
		return lead + "no roots are configured in " + ref + ", so no document was read" + tail
	case documents == 0:
		return lead + "the configured roots (" + strings.Join(roots, ", ") + ") hold no markdown document, so no per-document rule read anything" + tail
	}
	return ""
}

// newDocsCommand builds the `docs` sub-tree: `cite`, which maintains the
// citation baseline the docs lint enforces. The lint itself is `abcd lint docs`
// (itd-2609212130136102).
func newDocsCommand(asJSON *bool) *cobra.Command {
	docsCmd := &cobra.Command{
		Use:  "docs",
		Args: cobra.NoArgs,
		RunE: stateRunE(asJSON, bareDocs),
	}
	// `cite` maintains the baseline `lint docs` enforces: the refresh does the
	// live fetching the gate refuses to do, and confirm closes the manual queue.
	docsCmd.AddCommand(newCiteCommand(asJSON))
	// `fidelity` is the doc-fidelity gate over the brief (itd-60), run on its
	// own: the judgement `spec close` and `launch ship` enforce.
	docsCmd.AddCommand(newDocsFidelityCommand(asJSON))

	return docsCmd
}

// newLintDocsCommand builds `lint docs`, the docs-currency drift gate: it loads
// .abcd/docs-lint.json (or --config), runs the shared internal/core/lint engine
// over the repo, renders the findings (text or --json), and exits non-zero when
// any blocker survives — the same engine record-lint uses.
func newLintDocsCommand(asJSON *bool) *cobra.Command {
	var configPath string
	var rootDir string
	var releaseGate, list bool
	var show string
	lintCmd := &cobra.Command{
		Use: "docs [--list | --show <family>]",
		Long: "Check the documentation against .abcd/docs-lint.json: change-narration, broken links,\n" +
			"banned words and the other rules it arms, over the roots it names.\n\n" +
			"At a terminal the text counts the findings by severity, each broken into rule families,\n" +
			"largest first, with the command that lists a family's locations under it.\n" +
			"--show <family> lists those locations; --list prints every finding, one\n" +
			"`path:line: [SEVERITY rule] message` row each, then the count, which is what it prints\n" +
			"whenever its output is not a terminal, so the gate's log in CI names each finding.\n" +
			"--json carries every finding whichever is asked.\n\n" +
			"Exit 0 when no blocker survives, 1 on a blocker, 2 when the lint could not run.",
		Example: "  abcd lint docs\n  abcd lint docs --show present_tense\n  abcd lint docs --list\n  abcd lint docs --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			switch {
			case list && cmd.Flags().Changed(lintShowFlag):
				return &exitError{Code: 2, Msg: "abcd lint docs: --list shows every finding and --show the findings of one family; give one of them"}
			case cmd.Flags().Changed(lintShowFlag) && *asJSON:
				return &exitError{Code: 2, Msg: "abcd lint docs: --show narrows the text to one family, and --json already carries every finding; leave one out"}
			}
			wf := summaryFrame(cmd.ErrOrStderr(), false)
			root := rootDir
			if root == "" {
				cwd, err := os.Getwd()
				if err != nil {
					// A fault, not a rendered refusal: exit 2 (could not be
					// evaluated), consistent with the engine-fault path below.
					return &exitError{Code: 2, Msg: "lint docs: " + scrubPaths(err)}
				}
				root = cwd
			}
			root, err := filepath.Abs(root)
			if err != nil {
				return &exitError{Code: 2, Msg: "lint docs: " + scrubPaths(err)}
			}
			cfgPath := configPath
			if cfgPath == "" {
				cfgPath = filepath.Join(root, ".abcd", "docs-lint.json")
			}
			cfg, err := lint.LoadConfig(cfgPath)
			if err != nil {
				// Surface config-load failures as clean, repo-relative
				// diagnostics — never a raw os.Open/os.ReadFile error, whose
				// *PathError embeds the absolute path (iss-29: no absolute path
				// in machine output). Name a --config path by its flag, never
				// by what was typed, else the relative default.
				ref := filepath.Join(".abcd", "docs-lint.json")
				if configPath != "" {
					ref = "the --config path (not repeated here)"
				}
				if os.IsNotExist(err) {
					return &exitError{Code: 2, Msg: fmt.Sprintf(
						"lint docs: config not found at %s — run in a prepared repo or pass --config", ref)}
				}
				// Strip the path-bearing wrapper: a *PathError's inner Err is the
				// bare cause ("is a directory", "permission denied"), no path.
				detail := err.Error()
				var pe *os.PathError
				if errors.As(err, &pe) {
					detail = pe.Err.Error()
				}
				// docs-lint's words name the config's own values: keep them to
				// one line, so a line break in a committed value never starts a
				// line of its own.
				return &exitError{Code: 2, Msg: fmt.Sprintf("lint docs: cannot read config at %s: %s", ref, termsafe.Sanitize(detail))}
			}
			// --release-gate promotes the citation staleness finding from the
			// commit gate's warn to a blocker (spc-17: commits are never
			// calendar-blocked; a release is). The FLAG is the trust root, the
			// way `record-lint --release-gate` arms the receipt gate: a repo
			// must not be able to defang its own release by editing the
			// committed config.
			if releaseGate {
				cfg = lint.ArmCitationOverdue(cfg)
			}
			findings, err := lint.Lint(cfg, root)
			if err != nil {
				// A lint the engine could not run is "could not be evaluated",
				// exit 2 — the same tri-state code `abcd lint` and record-lint
				// return, never the code-1 a blocker finding reserves, so a CI
				// gate keying on >=2 does not read a lint that never happened as
				// an ordinary findings-pass. scrubPaths keeps an absolute path
				// out of the message.
				return &exitError{Code: 2, Msg: "lint docs: " + scrubPaths(err)}
			}
			blockers := 0
			for _, f := range findings {
				if f.Severity == "blocker" {
					blockers++
				}
			}
			documents, err := lint.DocumentsInRoots(cfg, root)
			if err != nil {
				return &exitError{Code: 2, Msg: "lint docs: " + scrubPaths(err)}
			}
			ref := filepath.Join(".abcd", "docs-lint.json")
			if configPath != "" {
				ref = configPath
			}
			pruned, err := lint.PrunedInRoots(cfg, root)
			if err != nil {
				return &exitError{Code: 2, Msg: "lint docs: " + scrubPaths(err)}
			}
			res := docsLintResult{Findings: findings, Blockers: blockers, Checks: cfg.ArmedChecks(), Documents: documents, Pruned: pruned}
			res.Warning = docsLintNothingCheckedWarning(res.Checks, documents, cfg.Roots, ref)
			res.NothingChecked = res.Warning != ""
			// A lint that checked nothing is WARNED about loudly, on stderr in
			// both renders, and still exits 0 (ruling G2, 2026-09-23): the
			// config was read and no rule it declares was broken, so a nonzero
			// exit would turn every older prepared repository's CI red, but a
			// quiet 0 is a green that means nothing (loud-staging).
			if res.NothingChecked {
				fmt.Fprintf(cmd.ErrOrStderr(), "abcd lint docs: WARNING: %s\n", wholeField(wf, res.Warning))
			}
			if err := render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				switch {
				case cmd.Flags().Changed(lintShowFlag):
					renderDocsLintShow(w, res, show)
				case !list && bannerTTY(w):
					writeSummary(w, docsLintSummary(res, ref), false)
				default:
					renderDocsLintRows(w, res, ref)
				}
			}); err != nil {
				return err
			}
			if blockers > 0 {
				return fmt.Errorf("lint docs: %d blocker finding(s)", blockers)
			}
			return nil
		},
	}
	lintCmd.Flags().StringVar(&configPath, "config", "", "path to docs-lint.json (default: <root>/.abcd/docs-lint.json)")
	lintCmd.Flags().StringVar(&rootDir, "root", "", "repo root to lint (default: current working directory)")
	lintCmd.Flags().BoolVar(&list, lintListFlag, false, "print every finding, one row each, then the count: the text a pipe or CI always gets")
	lintCmd.Flags().StringVar(&show, lintShowFlag, "", "list the locations of one rule family's findings, named as the summary's commands name it")
	lintCmd.Flags().BoolVar(&releaseGate, "release-gate", false,
		"run as the release gate: a citation past its staleness threshold blocks instead of warning (release-time only)")
	return lintCmd
}

// ignoredScope turns the --include-ignored flag into the probe options it means.
// The narrow scan passes NO option, so the default lives in one place — the core
// — and the front door cannot drift into asserting its own.
func ignoredScope(include bool) []lifeboat.ProbeOption {
	if !include {
		return nil
	}
	return []lifeboat.ProbeOption{lifeboat.IncludeIgnored()}
}

// newDisembarkCommand builds the operator `disembark` sub-tree:
//
//   - `probe <repo>` walks a repository read-only and reports, per brief
//     section, whether a lifeboat could ground it, at what tier and confidence,
//     citing the evidence — and, for a blank, what was searched and the question
//     a human must answer.
//   - `coverage <report.json>...` reduces several probe reports to the cross-repo
//     table (section × repo) that answers whether the brief structure is sound.
//   - `plan <repo>` shows the full file set a pack would write, without writing.
//   - `pack <repo> <dest>` writes that file set to <dest> — never to the source.
//
// `pack` is the packer M3b ships, backed by the `/abcd:disembark` command
// surface (`commands/disembark.md`), so the surface-registry row is
// `shipped`. probe/coverage/plan are read-only; pack writes only to <dest>,
// behind a destination safety gate, and never mutates the source repository.
func newDisembarkCommand(asJSON *bool) *cobra.Command {
	disembarkCmd := &cobra.Command{
		Use:  "disembark",
		Args: cobra.NoArgs,
		RunE: stateRunE(asJSON, disembarkModel),
	}

	// --include-ignored widens the walk to files git ignores. Off by default:
	// disembark reads a working tree and a packed lifeboat cites evidence by
	// path:line, so a file the user told git to ignore stays out of scope until
	// they say otherwise (iss-2608241828356533). It is offered on all three verbs
	// because the salvage case — a dead or archived repository whose uncommitted
	// residue is the only thing left — is a PACK, not just a report.
	var probeIgnored, planIgnored, packIgnored, packReplace, probeList bool

	probeCmd := &cobra.Command{
		Use: "probe [repo] [--list]",
		Long: "Probe a repository for what a lifeboat would carry: how many brief sections its\n" +
			"git history, conventions and abcd record ground, leave partial or leave blank. The\n" +
			"text counts the sections and the commits, says where they were read from, and names\n" +
			"the plan as the command to run next; --list prints every section with its status,\n" +
			"tier, confidence and evidence. --json is the coverage report, whichever is asked.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := "."
			if len(args) == 1 {
				target = args[0]
			}
			abs, err := filepath.Abs(target)
			if err != nil {
				return err
			}
			if info, err := os.Stat(abs); err != nil || !info.IsDir() {
				return &exitError{Code: 2, Msg: "disembark probe: the repository named is not a directory (it is not repeated here)"}
			}
			cov, err := lifeboat.Probe(abs, ignoredScope(probeIgnored)...)
			if err != nil {
				return &exitError{Code: 2, Msg: fmt.Sprintf("disembark probe: %s", scrubPaths(err))}
			}
			return render(cmd.OutOrStdout(), *asJSON, cov, func(w io.Writer) {
				if probeList {
					fmt.Fprint(w, cov.Render())
					return
				}
				writeSummary(w, disembarkProbeSummary(cov, target), false)
			})
		},
	}

	coverageCmd := &cobra.Command{
		Use:  "coverage <report.json>...",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			covs := make([]lifeboat.Coverage, 0, len(args))
			for i, path := range args {
				// Each report is named by its position, never by the path typed.
				which := fmt.Sprintf("report %d (argument %d, not repeated here)", i+1, i+1)
				// A probe report is a cross-repo artifact (produced by `probe` on
				// other repos), so its content is untrusted: read it behind the same
				// guards as every other operand (O_NOFOLLOW, regular-file, size cap),
				// never a raw os.ReadFile that follows a symlink or reads unbounded.
				data, err := fsutil.ReadGuarded(path, maxOperandJSONBytes)
				if err != nil {
					// Name the report by its position, not by a PathError's path.
					detail := err.Error()
					switch {
					case errors.Is(err, fsutil.ErrNotRegular) || errors.Is(err, syscall.ELOOP):
						detail = "not a readable regular file (a symlink or non-regular operand is refused)"
					case errors.Is(err, fsutil.ErrTooBig):
						detail = fmt.Sprintf("exceeds the %d-byte cap", maxOperandJSONBytes)
					default:
						var pe *os.PathError
						if errors.As(err, &pe) {
							detail = pe.Err.Error()
						}
					}
					return &exitError{Code: 2, Msg: fmt.Sprintf("disembark coverage: cannot read %s: %s", which, detail)}
				}
				var cov lifeboat.Coverage
				if err := json.Unmarshal(data, &cov); err != nil {
					return &exitError{Code: 2, Msg: fmt.Sprintf("disembark coverage: %s is not a coverage report: %s", which, err)}
				}
				// A probe report always stamps schema_version >= 1; json.Unmarshal
				// of any other JSON object succeeds with the zero value (schema
				// version 0), which would otherwise sail past the guard as an
				// all-blank phantom repo (B38). Reject it as not a coverage report,
				// mirroring the type-mismatch message above.
				if cov.SchemaVersion < 1 {
					return &exitError{Code: 2, Msg: fmt.Sprintf(
						"disembark coverage: %s is not a coverage report: missing schema_version", which)}
				}
				if cov.SchemaVersion > lifeboat.SchemaVersion {
					return &exitError{Code: 2, Msg: "disembark coverage: " +
						update.TooNew(which, cov.SchemaVersion, lifeboat.SchemaVersion).Error()}
				}
				covs = append(covs, cov)
			}
			agg := lifeboat.Aggregate(covs)
			return render(cmd.OutOrStdout(), *asJSON, agg, func(w io.Writer) {
				fmt.Fprint(w, agg.Render())
			})
		},
	}

	planCmd := &cobra.Command{
		Use:  "plan [repo]",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := "."
			if len(args) == 1 {
				target = args[0]
			}
			abs, err := filepath.Abs(target)
			if err != nil {
				return err
			}
			if info, err := os.Stat(abs); err != nil || !info.IsDir() {
				return &exitError{Code: 2, Msg: "disembark plan: the repository named is not a directory (it is not repeated here)"}
			}
			lb, err := lifeboat.Plan(abs, ignoredScope(planIgnored)...)
			if err != nil {
				return &exitError{Code: 2, Msg: fmt.Sprintf("disembark plan: %s", scrubPaths(err))}
			}
			scanned := planScan(abs, lb.Files)
			manifest := lb.Manifest().Masked(scanned.Matched)
			manifest.Scan = &scanned
			return render(cmd.OutOrStdout(), *asJSON, manifest, func(w io.Writer) {
				fmt.Fprint(w, manifest.Render())
				fmt.Fprint(w, scanned.Render())
			})
		},
	}

	packCmd := &cobra.Command{
		Use:  "pack <repo> <dest> [--replace]",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoAbs, err := filepath.Abs(args[0])
			if err != nil {
				return err
			}
			if info, err := os.Stat(repoAbs); err != nil || !info.IsDir() {
				return &exitError{Code: 2, Msg: "disembark pack: the <repo> argument is not a directory (it is not repeated here)"}
			}
			scan, err := lifeboatSecretScan(repoAbs)
			if err != nil {
				return &exitError{Code: 2, Msg: "disembark pack: " + scrubPaths(err)}
			}
			pack := lifeboat.Pack
			if packReplace {
				pack = lifeboat.PackReplacing
			}
			res, err := pack(repoAbs, args[1], scan, ignoredScope(packIgnored)...)
			if err != nil {
				msg := fmt.Sprintf("disembark pack: %s", scrubPaths(err))
				var later *lifeboat.LaterWorkError
				if errors.As(err, &later) {
					return refused(2, refusal.DisembarkLaterWork, msg+
						"; nothing was packed. To keep them, pack to another folder; to remove them, pass --replace")
				}
				var aside *lifeboat.MovedAsideError
				if errors.As(err, &aside) {
					return refused(2, refusal.DisembarkMovedAside, msg+
						"; nothing was packed. To leave it where it is, pack to another folder")
				}
				return &exitError{Code: 2, Msg: msg}
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				fmt.Fprint(w, res.Render())
			})
		},
	}

	var lessonsJSON string
	var graveyardRoute *routeFlag
	var graveyardDryRun bool
	graveyardCmd := &cobra.Command{
		Use:  "graveyard <lifeboat-dir> --lessons-json <file|-> [--dry-run]",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if lessonsJSON == "" {
				return &exitError{Code: 2, Msg: "disembark graveyard: --lessons-json <file|-> is required"}
			}
			route, err := graveyardRoute.resolve(cmd, "disembark graveyard", graveyardAgent)
			if err != nil {
				return err
			}
			if err := hostPayloadOnProvider("disembark graveyard", route, disembarkNoDispatch); err != nil {
				return err
			}
			dirAbs, err := filepath.Abs(args[0])
			if err != nil {
				return err
			}
			raw, err := readLessonsPayload(cmd, lessonsJSON)
			if err != nil {
				return &exitError{Code: 2, Msg: "disembark graveyard: " + scrubPaths(err)}
			}
			// Exit 0 even when every entry was dropped or nothing was written:
			// a drop is reported honestly, not a failure. Only structural faults
			// (not a lifeboat, unreadable graveyard, unparseable/oversize payload)
			// return an error and exit 2.
			if graveyardDryRun {
				plan, err := lifeboat.PlanIngestLessons(dirAbs, raw, deferredLifeboatSecretScan(dirAbs))
				if err != nil {
					return &exitError{Code: 2, Msg: "disembark graveyard: " + scrubPaths(err)}
				}
				return renderLifeboatDryRun(cmd, *asJSON, "abcd disembark graveyard", plan.Result, plan.Result.LifeboatDir,
					plan.Result.Render(), plan.Plan, route, raw)
			}
			res, err := lifeboat.IngestLessons(dirAbs, raw, deferredLifeboatSecretScan(dirAbs))
			if err != nil {
				return &exitError{Code: 2, Msg: "disembark graveyard: " + scrubPaths(err)}
			}
			return render(cmd.OutOrStdout(), *asJSON, withReceipt(res, route, raw), func(w io.Writer) {
				fmt.Fprint(w, res.Render())
				renderReceiptLine(w, route, raw)
			})
		},
	}
	graveyardCmd.Flags().StringVar(&lessonsJSON, "lessons-json", "", "path to the host-produced lesson JSON (or - for stdin)")
	graveyardCmd.Flags().BoolVar(&graveyardDryRun, "dry-run", false, dryRunFlagUsage)
	graveyardRoute = addRouteFlag(graveyardCmd, graveyardAgent)

	// The three M6 synthesis verbs (itd-88) share one dual-mode shape: WITHOUT the
	// --*-json flag they run the core's deterministic evidence-only fallback (raw ==
	// nil); WITH the flag they validate an untrusted host-delegated payload. Every
	// core error — including the press-release whole-document refusal
	// (ErrPressReleaseUncited) — is a scrubbed exit 2; a per-entry drop is reported
	// honestly and stays exit 0.
	var principlesJSON string
	var principlesRoute *routeFlag
	var principlesDryRun bool
	principlesCmd := &cobra.Command{
		Use:  "principles <lifeboat-dir> [--principles-json <file|->] [--dry-run]",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			route, err := principlesRoute.resolve(cmd, "disembark principles", delegatedAgent(principlesJSON, principlesAgent))
			if err != nil {
				return err
			}
			if err := hostPayloadOnProvider("disembark principles", route, disembarkNoDispatch); err != nil {
				return err
			}
			dirAbs, err := filepath.Abs(args[0])
			if err != nil {
				return err
			}
			raw, err := readSynthesisPayload(cmd, principlesJSON)
			if err != nil {
				return &exitError{Code: 2, Msg: "disembark principles: " + scrubPaths(err)}
			}
			if principlesDryRun {
				plan, err := lifeboat.PlanPrinciples(dirAbs, raw, deferredLifeboatSecretScan(dirAbs))
				if err != nil {
					return &exitError{Code: 2, Msg: "disembark principles: " + scrubPaths(err)}
				}
				return renderLifeboatDryRun(cmd, *asJSON, "abcd disembark principles", plan.Result, plan.Result.LifeboatDir,
					plan.Result.Render(), plan.Plan, route, raw)
			}
			res, err := lifeboat.SynthesizePrinciples(dirAbs, raw, deferredLifeboatSecretScan(dirAbs))
			if err != nil {
				return &exitError{Code: 2, Msg: "disembark principles: " + scrubPaths(err)}
			}
			return render(cmd.OutOrStdout(), *asJSON, withReceipt(res, route, raw), func(w io.Writer) {
				fmt.Fprint(w, res.Render())
				renderReceiptLine(w, route, raw)
			})
		},
	}
	principlesCmd.Flags().StringVar(&principlesJSON, "principles-json", "", "path to host-produced principle JSON (or - for stdin); absent runs deterministic mode")
	principlesCmd.Flags().BoolVar(&principlesDryRun, "dry-run", false, dryRunFlagUsage)
	principlesRoute = addRouteFlag(principlesCmd, principlesAgent)

	var pressReleaseJSON string
	var pressReleaseRoute *routeFlag
	var pressReleaseDryRun bool
	pressReleaseCmd := &cobra.Command{
		Use:  "press-release <lifeboat-dir> [--press-release-json <file|->] [--dry-run]",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			route, err := pressReleaseRoute.resolve(cmd, "disembark press-release", delegatedAgent(pressReleaseJSON, pressReleaseAgent))
			if err != nil {
				return err
			}
			if err := hostPayloadOnProvider("disembark press-release", route, disembarkNoDispatch); err != nil {
				return err
			}
			dirAbs, err := filepath.Abs(args[0])
			if err != nil {
				return err
			}
			raw, err := readSynthesisPayload(cmd, pressReleaseJSON)
			if err != nil {
				return &exitError{Code: 2, Msg: "disembark press-release: " + scrubPaths(err)}
			}
			// A delegated press release citing nothing resolvable is a whole-document
			// refusal (ErrPressReleaseUncited): exit 2, the derived file left untouched
			// (design §5 exception). It flows through the generic exit-2 wrapping like
			// every other structural fault.
			if pressReleaseDryRun {
				plan, err := lifeboat.PlanPressRelease(dirAbs, raw, deferredLifeboatSecretScan(dirAbs))
				if err != nil {
					return &exitError{Code: 2, Msg: "disembark press-release: " + scrubPaths(err)}
				}
				return renderLifeboatDryRun(cmd, *asJSON, "abcd disembark press-release", plan.Result, plan.Result.LifeboatDir,
					plan.Result.Render(), plan.Plan, route, raw)
			}
			res, err := lifeboat.ComposePressRelease(dirAbs, raw, deferredLifeboatSecretScan(dirAbs))
			if err != nil {
				return &exitError{Code: 2, Msg: "disembark press-release: " + scrubPaths(err)}
			}
			return render(cmd.OutOrStdout(), *asJSON, withReceipt(res, route, raw), func(w io.Writer) {
				fmt.Fprint(w, res.Render())
				renderReceiptLine(w, route, raw)
			})
		},
	}
	pressReleaseCmd.Flags().StringVar(&pressReleaseJSON, "press-release-json", "", "path to host-produced press-release JSON (or - for stdin); absent runs deterministic mode")
	pressReleaseCmd.Flags().BoolVar(&pressReleaseDryRun, "dry-run", false, dryRunFlagUsage)
	pressReleaseRoute = addRouteFlag(pressReleaseCmd, pressReleaseAgent)

	var reviewJSON string
	var reviewRoute *routeFlag
	var reviewDryRun bool
	reviewCmd := &cobra.Command{
		Use: "review <lifeboat-dir> <source-repo> [--review-json <file|->] [--dry-run]",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 2 {
				return &exitError{Code: 2, Msg: "disembark review: <lifeboat-dir> <source-repo> are both required"}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			route, err := reviewRoute.resolve(cmd, "disembark review", delegatedAgent(reviewJSON, reviewAgent))
			if err != nil {
				return err
			}
			if err := hostPayloadOnProvider("disembark review", route, disembarkNoDispatch); err != nil {
				return err
			}
			dirAbs, err := filepath.Abs(args[0])
			if err != nil {
				return err
			}
			raw, err := readSynthesisPayload(cmd, reviewJSON)
			if err != nil {
				return &exitError{Code: 2, Msg: "disembark review: " + scrubPaths(err)}
			}
			// The review is handed the source repository, so its scanner settings
			// apply as they do to pack, beside the built-in scan over the lifeboat
			// the other ingests run: the review refuses what either refuses, so
			// nothing the source declares can clear a hit the built-in scan makes.
			// The source is read for that scan only, once the core has gated it as
			// a real directory; a manifest failure is a MAJOR_RETHINK verdict
			// input, exit 0.
			srcAbs, err := filepath.Abs(args[1])
			if err != nil {
				return err
			}
			scan := bothSecretScans(deferredLifeboatSecretScan(dirAbs), deferredLifeboatSecretScan(srcAbs))
			if reviewDryRun {
				plan, err := lifeboat.PlanReview(dirAbs, srcAbs, raw, scan)
				if err != nil {
					return &exitError{Code: 2, Msg: "disembark review: " + scrubPaths(err)}
				}
				return renderLifeboatDryRun(cmd, *asJSON, "abcd disembark review", plan.Result, plan.Result.LifeboatDir,
					plan.Result.Render(), plan.Plan, route, raw)
			}
			res, err := lifeboat.ReviewLifeboat(dirAbs, srcAbs, raw, scan)
			if err != nil {
				return &exitError{Code: 2, Msg: "disembark review: " + scrubPaths(err)}
			}
			return render(cmd.OutOrStdout(), *asJSON, withReceipt(res, route, raw), func(w io.Writer) {
				fmt.Fprint(w, res.Render())
				renderReceiptLine(w, route, raw)
			})
		},
	}
	reviewCmd.Flags().StringVar(&reviewJSON, "review-json", "", "path to the host-produced review verdict JSON (or - for stdin); absent runs deterministic mode")
	reviewCmd.Flags().BoolVar(&reviewDryRun, "dry-run", false, dryRunFlagUsage)
	reviewRoute = addRouteFlag(reviewCmd, reviewAgent)

	disembarkCmd.AddCommand(probeCmd)
	disembarkCmd.AddCommand(coverageCmd)
	const includeIgnoredUsage = "also read files git ignores (widens the scan; the report says so)"
	probeCmd.Flags().BoolVar(&probeIgnored, "include-ignored", false, includeIgnoredUsage)
	probeCmd.Flags().BoolVar(&probeList, "list", false, "print every section with its status, tier, confidence and evidence")
	planCmd.Flags().BoolVar(&planIgnored, "include-ignored", false, includeIgnoredUsage)
	packCmd.Flags().BoolVar(&packIgnored, "include-ignored", false, includeIgnoredUsage)
	packCmd.Flags().BoolVar(&packReplace, "replace", false, "pack over a lifeboat holding later work or files of your own, removing them; the report names each")

	disembarkCmd.AddCommand(planCmd)
	disembarkCmd.AddCommand(packCmd)
	disembarkCmd.AddCommand(graveyardCmd)
	disembarkCmd.AddCommand(principlesCmd)
	disembarkCmd.AddCommand(pressReleaseCmd)
	disembarkCmd.AddCommand(reviewCmd)
	return disembarkCmd
}

// lifeboatSecretScan builds the secret scan every verb that writes into a
// lifeboat hands the core: pack over its planned bytes, and graveyard,
// principles, press-release and review over the host payload they would write.
// It builds the scanner over root and fails closed when the scanner's config is
// degraded, since a lifeboat must not be written
// under a weakened ruleset. A lifeboat is written OUT of the repository, as a
// release is, so a scanner augmenter root configured and nobody installed
// refuses as it refuses a launch (the 2026-09-25 ruling on
// iss-2608291814575788). The returned scan refuses on any hard-fail finding:
// refuse, never redact.
func lifeboatSecretScan(root string) (lifeboat.SecretScan, error) {
	sc, err := scanner.New(root)
	if err != nil {
		return nil, err
	}
	if bad, reason := sc.Unavailable(); bad {
		return nil, fmt.Errorf("secret scanner unavailable, refusing: %s", reason)
	}
	if gap := sc.AugmenterGap(); gap != "" {
		return nil, fmt.Errorf("the scanner augmenter this repository configured is not installed, refusing: %s", gap)
	}
	return func(files []lifeboat.PlannedFile) error {
		refusal := &lifeboat.MatchError{}
		var matched []string // of every match, to keep them out of a listed path
		note := func(fnd scanner.Finding, f lifeboat.PlannedFile, m lifeboat.ScanMatch) {
			refusal.Total++
			matched = append(matched, fnd.Matched)
			if len(refusal.Matches) == lifeboat.MaxListedMatches {
				return
			}
			m.Path, m.Kind = f.Source, fnd.Kind
			if m.Path == "" {
				m.Path = f.Path
			}
			refusal.Matches = append(refusal.Matches, m)
		}
		// A packed file's name travels as its text does. So does an omitted
		// record's, which the provenance and the plan write. The names are
		// scanned as one text, a line each, so a finding's line says whose it is.
		named := slices.Clone(files)
		for _, f := range files {
			var p lifeboat.Provenance
			// Provenance that does not parse is still scanned as content below.
			if f.Path == lifeboat.ProvenanceName && json.Unmarshal(f.Content, &p) == nil {
				for _, o := range p.Omissions {
					named = append(named, lifeboat.PlannedFile{Path: o.Path})
				}
			}
		}
		names := make([]string, len(named))
		for i, f := range named {
			names[i] = strings.ReplaceAll(f.Path, "\n", " ")
		}
		for _, fnd := range sc.ScanText(strings.Join(names, "\n"), "planned file names") {
			if fnd.Severity == scanner.SeverityHardFail && fnd.Line >= 1 && fnd.Line <= len(named) {
				refusal.Named = true
				note(fnd, named[fnd.Line-1], lifeboat.ScanMatch{InName: true})
			}
		}
		for _, f := range files {
			for _, fnd := range sc.ScanText(string(f.Content), f.Path) {
				if fnd.Severity != scanner.SeverityHardFail {
					continue
				}
				refusal.Composed = refusal.Composed || lifeboat.ComposedPath(f.Path)
				note(fnd, f, lifeboat.ScanMatch{Line: fnd.Line, Unmarked: f.Unmarked})
			}
		}
		// The augmenter runs inside ScanText, and a run that failed
		// degrades the scanner during the walk: refuse, never read the
		// shorter list as clean.
		if bad, reason := sc.Unavailable(); bad {
			return fmt.Errorf("secret scanner unavailable, refusing: %s", reason)
		}
		if refusal.Total == 0 {
			return nil
		}
		// A file named after what it holds must not print it through its path.
		mask := lifeboat.Masker(matched)
		for i := range refusal.Matches {
			refusal.Matches[i].Path = mask(refusal.Matches[i].Path)
		}
		refusal.Matched = matched
		return refusal
	}, nil
}

// planScan runs pack's secret scan over the planned files and says what it
// found, or why it did not run. It never fails the plan.
func planScan(root string, files []lifeboat.PlannedFile) lifeboat.PlanScan {
	scan, err := lifeboatSecretScan(root)
	if err == nil {
		err = scan(files)
	}
	var found *lifeboat.MatchError
	switch {
	case errors.As(err, &found):
		return lifeboat.PlanScan{Ran: true, Total: found.Total, Matches: found.Matches, Advice: found.Advice(), Matched: found.Matched}
	case err != nil:
		return lifeboat.PlanScan{Reason: scrubPaths(err)}
	}
	return lifeboat.PlanScan{Ran: true}
}

// deferredLifeboatSecretScan is lifeboatSecretScan over root, built when the
// core first scans rather than up front, so the core's own gates (not a
// directory, not a lifeboat) still answer first for an operand that is not
// one, and the scanner is built over a directory the core has gated. root is
// the lifeboat for every ingest, which carries no scanner settings of its own,
// so abcd's built-in rules judge; review also scans with root the source
// repository it is handed, so its extra patterns and augmenter apply as they
// do at pack (bothSecretScans). A call that would write nothing has nothing to
// scan, and no scanner is built for it.
func deferredLifeboatSecretScan(root string) lifeboat.SecretScan {
	return func(files []lifeboat.PlannedFile) error {
		if len(files) == 0 {
			return nil
		}
		scan, err := lifeboatSecretScan(root)
		if err != nil {
			return err
		}
		return scan(files)
	}
}

// renderLifeboatDryRun renders a post-pack verb's practice run: the planned
// writes and removals, each path inside the lifeboat, then the report the real
// run would give and its receipt line. v is the result the real run would
// return, carried under --json with the plan beside it.
func renderLifeboatDryRun(cmd *cobra.Command, asJSON bool, verb string, v any, lifeboatDir, report string,
	plan dryrun.Plan, route *oracle.Route, raw []byte) error {
	return renderDryRun(cmd.OutOrStdout(), asJSON, verb, withReceipt(v, route, raw), plan, func(w io.Writer) {
		fmt.Fprintf(w, "  each path is inside the lifeboat %s\n", termsafe.Sanitize(lifeboatDir))
		fmt.Fprintln(w, "  the real run would report:")
		for _, line := range strings.Split(strings.TrimRight(report, "\n"), "\n") {
			fmt.Fprintf(w, "    %s\n", line)
		}
		renderReceiptLine(w, route, raw)
	})
}

// bothSecretScans is a scan that refuses what either a or b refuses, a first,
// so a review's scan under the source's settings adds to the built-in scan and
// can clear nothing it finds.
func bothSecretScans(a, b lifeboat.SecretScan) lifeboat.SecretScan {
	return func(files []lifeboat.PlannedFile) error {
		if err := a(files); err != nil {
			return err
		}
		return b(files)
	}
}

// newEmbarkCommand builds the operator `embark` sub-tree — the write half of the
// M5 record round-trip (itd-88, adr-35), the inverse of `disembark`:
//
//   - `probe <lifeboat-dir> [target-dir]` inspects a packed lifeboat against a
//     target read-only and reports what would land where, what conflicts would
//     block a write, which files are not embarked, the marker action, and the
//     coverage handoff. A plan WITH conflicts is a success (a report, exit 0).
//   - `from <lifeboat-dir> [target-dir]` writes the record families back into the
//     target through two-layer containment; on ANY conflict it refuses and writes
//     nothing (exit 1, one bulk report), re-injecting the current marker block
//     (never foreign prose) into the target AGENTS.md.
//
// The target defaults to the working directory. Structural faults (not a lifeboat,
// schema too new, failed manifest verification, bad target) exit 2 with a scrubbed
// diagnostic; the conflict refusal exits 1 after rendering the report. `embark`
// backs the `/abcd:embark` command surface (commands/embark.md), so its
// surface-registry row is shipped.
func newEmbarkCommand(asJSON *bool) *cobra.Command {
	embarkCmd := &cobra.Command{
		Use:  "embark",
		Args: cobra.NoArgs,
		RunE: stateRunE(asJSON, embarkModel),
	}

	// resolveDirs turns the args into absolute lifeboat + target dirs; the target
	// defaults to the working directory when omitted.
	resolveDirs := func(args []string) (lbAbs, tgtAbs string, err error) {
		lbAbs, err = filepath.Abs(args[0])
		if err != nil {
			return "", "", err
		}
		target := "."
		if len(args) == 2 {
			target = args[1]
		}
		tgtAbs, err = filepath.Abs(target)
		return lbAbs, tgtAbs, err
	}

	probeCmd := &cobra.Command{
		Use:  "probe <lifeboat-dir> [target-dir]",
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			lbAbs, tgtAbs, err := resolveDirs(args)
			if err != nil {
				return err
			}
			plan, err := lifeboat.EmbarkProbe(lbAbs, tgtAbs)
			if err != nil {
				return &exitError{Code: 2, Msg: fmt.Sprintf("embark probe: %s", scrubPaths(err))}
			}
			return render(cmd.OutOrStdout(), *asJSON, plan, func(w io.Writer) {
				fmt.Fprint(w, plan.Render())
			})
		},
	}

	fromCmd := &cobra.Command{
		Use:  "from <lifeboat-dir> [target-dir]",
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			lbAbs, tgtAbs, err := resolveDirs(args)
			if err != nil {
				return err
			}
			res, err := lifeboat.EmbarkFrom(lbAbs, tgtAbs)
			if err != nil {
				// A conflict refusal is an EXPECTED outcome, not a fault: render the
				// bulk report, then propagate exit 1 with an empty message (the report
				// is the output, the exit code the only extra signal). Every other
				// error is a structural fault: exit 2, scrubbed to one line.
				if errors.Is(err, lifeboat.ErrEmbarkConflicts) {
					if rerr := render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
						fmt.Fprint(w, res.Render())
					}); rerr != nil {
						return rerr
					}
					return &exitError{Code: 1}
				}
				return &exitError{Code: 2, Msg: fmt.Sprintf("embark from: %s", scrubPaths(err))}
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				fmt.Fprint(w, res.Render())
			})
		},
	}

	// `lessons` is the predecessor's lessons the press-release interview shows
	// (itd-24 criterion 6), and embark's lesson ranking as a judgement
	// (embark_lessons.go).
	lessonsCmd := newEmbarkLessonsCommand(asJSON, resolveDirs)

	embarkCmd.AddCommand(probeCmd)
	embarkCmd.AddCommand(fromCmd)
	embarkCmd.AddCommand(lessonsCmd)
	return embarkCmd
}

// readLessonsPayload reads the untrusted lesson JSON behind the trust guards,
// mirroring the intent verdict reader: a file must be a regular, non-symlink,
// size-capped file; "-" reads stdin bounded to the same cap. The cap is the
// exported lifeboat.MaxLessonsBytes. The file read uses fsutil.ReadGuarded so
// the symlink refusal, regular-file check, and size cap all happen on the open
// fd in one call — no lstat→ReadFile swap window.
func readLessonsPayload(cmd *cobra.Command, spec string) ([]byte, error) {
	if spec == "-" {
		return readCappedStdin(cmd, lifeboat.MaxLessonsBytes)
	}
	return readGuardedOperand(spec, lifeboat.MaxLessonsBytes)
}

// readSynthesisPayload reads an untrusted synthesis payload (principles,
// press-release, or review verdict JSON) behind the same trust guards as
// readLessonsPayload, capped at the exported lifeboat.MaxSynthesisBytes. An EMPTY
// spec (the flag absent) returns a nil slice — the sentinel the dual-mode cores
// read as "run deterministic mode", never a delegated payload. A "-" spec reads
// stdin bounded to the cap; a file must be regular, non-symlink, and under the cap.
func readSynthesisPayload(cmd *cobra.Command, spec string) ([]byte, error) {
	if spec == "" {
		return nil, nil // flag absent → deterministic mode (nil raw)
	}
	if spec == "-" {
		return readCappedStdin(cmd, lifeboat.MaxSynthesisBytes)
	}
	return readGuardedOperand(spec, lifeboat.MaxSynthesisBytes)
}

// readGuardedOperand reads an untrusted operand file behind fsutil.ReadGuarded
// (O_NOFOLLOW + regular-file on the open fd + size cap, one call, no lstat→read
// TOCTOU) and maps the guard's sentinels to clean, path-scrubbed messages —
// the shared body behind readLessonsPayload/readSynthesisPayload's file branch.
func readGuardedOperand(spec string, cap int64) ([]byte, error) {
	data, err := fsutil.ReadGuarded(spec, cap)
	if err != nil {
		switch {
		case errors.Is(err, fsutil.ErrNotRegular) || errors.Is(err, syscall.ELOOP):
			return nil, errors.New("the operand file is not a readable regular file (a symlink or non-regular operand is refused; its path is not repeated here)")
		case errors.Is(err, fsutil.ErrTooBig):
			return nil, fmt.Errorf("the operand file exceeds the %d-byte cap (its path is not repeated here)", cap)
		default:
			return nil, fmt.Errorf("cannot read the operand file (its path is not repeated here): %w", pathErrorCause(err))
		}
	}
	return data, nil
}

// rulesForHook is the rules a hook injects: on a walled launch, as they stood at
// the commit its lane was cut from, since what the lane writes is not what the
// agents reading its work are told. There GRILL keeps abcd's default question
// limits, since the working tree's .abcd/config.json is the lane's own writing.
// On any stage (a walled launch, or a base to read the rules at) the domains
// no stage carries are dropped (rules.RuleSet.ForStage): LEAVING acts on the
// person's word, and a lane's prompt is never that.
func rulesForHook(root string, errOut io.Writer) (rules.RuleSet, error) {
	if base := os.Getenv(runner.StageBaseEnv); base != "" {
		rs, err := rules.LoadAt(root, base)
		return rs.ForStage(), err
	}
	rs, err := rulesWithLimits(root, errOut)
	if stageActive() {
		rs = rs.ForStage()
	}
	return rs, err
}

// rulesWithLimits loads the rules for root with the GRILL domain stating the
// question limits in force there, resolved through the one resolver at the
// rules root, the file the question check reads (spc-2610301950037469,
// approach 9). In force, GRILL states them and names the file that set each.
// Refused, it states abcd's defaults and the refusal in closed fields
// (refusedLimitOf), and the loader's notes carry the resolver's words.
// Unread, it states the defaults, and one line on errOut names the file. A
// home MachineRoots declines is named on errOut, since the person's own file
// is then not read. Every other domain loads as before, and a configuration
// fault never injects nothing.
func rulesWithLimits(root string, errOut io.Writer) (rules.RuleSet, error) {
	roots, note := layered.HomeRoots()
	if note != "" {
		diagnosticLine(errOut, "abcd: %s", note)
	}
	roots.Repo = root
	v, err := layered.QuestionLimits(roots)
	var unread *layered.UnreadError
	switch {
	case err == nil:
		return rules.LoadWith(root, v.V, v.Note())
	case errors.As(err, &unread):
		diagnosticLine(errOut, "abcd rules: %s: the question limits were not read (%s)", rules.GrillDomain, scrubPaths(err))
		return rules.LoadWith(root, v.V, question.LimitsNote{})
	}
	return rules.LoadWith(root, question.Default, question.LimitsNote{Refused: refusedLimitOf(err)})
}

// refusedLimitOf is the resolver's refusal in the closed fields the layout
// rule states it from: the key, the file, whether the value is a whole
// number, and for a personal value that loosens, the limit in force and its
// file, each from *layered.KeyRefusedError; any other refusal (an unclaimed
// key, a question that is not an object) carries none of them. The
// resolver's words go in Reason, sanitised, for the loader's note alone.
func refusedLimitOf(err error) *question.RefusedLimit {
	r := &question.RefusedLimit{Reason: termsafe.Sanitize(fsutil.RedactHome(err.Error()))}
	var kr *layered.KeyRefusedError
	if errors.As(err, &kr) {
		r.Key, r.File, r.NotInteger = kr.Key, kr.Origin, kr.NotInteger
		if kr.Loosens() {
			r.Limit, r.LimitFile = kr.Limit, kr.LimitOrigin
		}
	}
	return r
}

// maxHookStdinBytes caps the hook payload read from stdin (trust boundary).
const maxHookStdinBytes = 1 << 20 // 1 MiB

// hookInput is the subset of the Claude Code hook stdin payload the hook
// entrypoints read. Unknown fields are ignored.
type hookInput struct {
	SessionID string `json:"session_id"`
	Cwd       string `json:"cwd"`
	Prompt    string `json:"prompt"`
	Source    string `json:"source"`
	Event     string `json:"hook_event_name"`
	// Trigger is the PreCompact payload's "manual" or "auto", read by the
	// checklist's event sidecar (hook_checklist.go's recordCompaction).
	Trigger string `json:"trigger"`
	// SessionTitle is the session's custom title on the session-start and
	// prompt payloads: a name the person gave it or one a hook set earlier,
	// never a generated one. Read by session naming (hook_session_name.go).
	SessionTitle string `json:"session_title"`
	// ToolName is supplied by the PostToolUse and PermissionRequest hooks;
	// read by `hook question-answered` and `hook permission-request`.
	ToolName string `json:"tool_name"`
	// ToolInput is the PermissionRequest payload's tool input, kept raw so a
	// shape another tool gives it never fails the parse; `hook
	// permission-request` reads its command for the record of a refusal and
	// the record of every shell prompt.
	ToolInput json.RawMessage `json:"tool_input"`
	// TranscriptPath names the session transcript on disk. It has two
	// readers: `hook session-end`, which the Stop hook supplies it to and
	// which captures the transcript, and `hook prompt-router`, which reads at
	// most the transcript's last 256 KiB, through the guarded read, to learn
	// how full the session is when the status line kept no fill file for it
	// (rules.ReadFill, spc-2610111627213138 step 5).
	TranscriptPath string `json:"transcript_path"`

	// The SubagentStop fields, read by `hook subagent-stop` only. The event
	// carries the finished sub-agent's own transcript path, which is the whole
	// reason a sub-agent can be captured without reading the harness's on-disk
	// layout; agent_id and agent_type are the lineage it carries directly.
	// parent_agent_id is deliberately absent here — this event does not carry
	// one, which is why there is an attribution ladder. `hook
	// permission-request` reads agent_type too, for the record of every
	// shell prompt, when a sub-agent's prompt carries it.
	AgentID             string `json:"agent_id"`
	AgentTranscriptPath string `json:"agent_transcript_path"`
	AgentType           string `json:"agent_type"`
}

// readCappedStdin reads a "-" operand one byte past the cap so an over-cap
// payload is refused whole rather than truncated into a severed prefix — the
// same refuse-whole guarantee readGuardedOperand gives the file transport
// (iss-201's class; spc-4's refuse-whole invariant on the transcript path). A
// bare LimitReader(cap) reads exactly cap bytes, so an over-cap payload is
// silently cut and its length-cap refusal never fires; the cap+1 probe closes
// that.
func readCappedStdin(cmd *cobra.Command, cap int64) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(cmd.InOrStdin(), cap+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > cap {
		return nil, fmt.Errorf("stdin payload exceeds the %d-byte cap", cap)
	}
	return raw, nil
}

// readHookInput reads and size-caps the hook stdin payload. It reads one byte
// past the cap so an over-cap payload is reported as such rather than
// truncated into a severed prefix that json.Unmarshal misblames as malformed
// host JSON (iss-201's class; guardCandidate is the pattern).
func readHookInput(cmd *cobra.Command) (hookInput, error) {
	raw, err := io.ReadAll(io.LimitReader(cmd.InOrStdin(), maxHookStdinBytes+1))
	if err != nil {
		return hookInput{}, err
	}
	if len(raw) > maxHookStdinBytes {
		return hookInput{}, fmt.Errorf("payload is over the %d-byte cap; it was discarded unparsed", maxHookStdinBytes)
	}
	var in hookInput
	if err := json.Unmarshal(raw, &in); err != nil {
		return hookInput{}, err
	}
	return in, nil
}

// hookSession returns a stable session key, defaulting when the harness omits
// the id (the hash in the state layer neutralises any hostile value). The
// harness supplies session_id in practice; the "default" fallback means two
// concurrent id-less sessions would share one dedup ledger — an accepted
// edge-case degradation, never a correctness or safety issue.
func hookSession(in hookInput) string {
	if in.SessionID == "" {
		return "default"
	}
	return in.SessionID
}

// routerView is the prompt router's machine-reader envelope, emitted instead
// of the bare injected block when the hook is invoked with --json (ruling J15,
// iss-2608261550580260). Text is byte for byte what the plain form writes to
// the host's context; Injected names the domains whose text it carries; Active
// is the full set of domain names in force this turn, present on every
// evaluated prompt and an empty list when nothing is in force, so a client
// that snapshots injected rules prunes every name it holds that Active omits.
// Active is absent only when the router could not evaluate the prompt — an
// unreadable payload or a rules.json that will not load — and Error says why:
// that is "unknown, change nothing", never "every domain stopped".
//
// Recalled names each memory item text carries after the rules block
// (spc-2610111627213138), an empty list on a turn that recalls nothing,
// beside Injected for the domains, so a reader can tell what came back.
// RecalledLayers maps each of those ids to its layer, "project" or "machine",
// the word the stderr line puts in brackets after it, read from the same
// recall so the two cannot disagree (iss-2610142220581750). It is always an
// object, {} when nothing was recalled and on an envelope whose prompt could
// not be evaluated, so a reader can tell the repository's committed note
// from the person's own. The field is additive: Recalled keeps its shape.
//
// Fill says how full the session is and where that came from: the status
// line's fill file, the transcript's tail, or unknown with the reason
// (rules.ReadFill, spc-2610111627213138 step 5). Bracket names the context
// bracket that fill put the prompt in (rules.BracketFor, step 6), which
// decided the form the rules, notes and pages were sent in. Both are present
// on every evaluated prompt and absent when the prompt could not be
// evaluated.
type routerView struct {
	Text           string            `json:"text"`
	Injected       []string          `json:"injected"`
	Recalled       []string          `json:"recalled"`
	RecalledLayers map[string]string `json:"recalled_layers"`
	Fill           *rules.Fill       `json:"fill,omitempty"`
	Bracket        string            `json:"bracket,omitempty"`
	Active         *[]string         `json:"active,omitempty"`
	Error          string            `json:"error,omitempty"`
	// SessionTitle is the session's title when this prompt set it
	// (hook_session_name.go), and absent on every other prompt.
	SessionTitle string `json:"session_title,omitempty"`
	// SystemMessage is the one line the person is shown while the away
	// record holds, or once it lapsed unclosed with anything unread
	// (spc-2610180914469489 step 2), with naming's notice on the prompt
	// that gives the session a new name (hook_session_name.go), and absent
	// otherwise.
	SystemMessage string `json:"system_message,omitempty"`
}

// routerRefused is the prompt router's fail-open exit when it cannot evaluate
// a prompt: nothing is injected and the process exits 0 either way, and a
// machine reader is handed an envelope naming the error with no active set.
func routerRefused(cmd *cobra.Command, asJSON bool, msg string) error {
	if !asJSON {
		return nil
	}
	return routerEmit(cmd, routerView{Injected: []string{}, Recalled: []string{}, RecalledLayers: map[string]string{}, Error: msg})
}

// watchedWriter notes whether a hook's output was written whole: the emitters
// name a failed write on stderr and carry on, so their caller cannot tell from
// them.
type watchedWriter struct {
	w      io.Writer
	n      int
	failed bool
}

func (w *watchedWriter) Write(p []byte) (int, error) {
	n, err := w.w.Write(p)
	w.n += n
	w.failed = w.failed || err != nil || n < len(p)
	return n, err
}

// wrote reports that something was written and no write fell short.
func (w *watchedWriter) wrote() bool { return w.n > 0 && !w.failed }

// routerEmit writes the envelope and fails open like every other hook verb
// (emitHookResult): an envelope that cannot be written — a host that closed
// its end of the pipe — is named on stderr and the process still exits 0, as
// the plain form does when its own write fails. The hook's exit-0 contract
// outranks its report.
func routerEmit(cmd *cobra.Command, v routerView) error {
	if err := render(cmd.OutOrStdout(), true, v, nil); err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "abcd rules: envelope not written (%s)\n", termsafe.Sanitize(err.Error()))
	}
	return nil
}

// newHookCommand builds the operator-internal `hook` sub-tree: the Claude Code
// prompt-router entrypoints (itd-3). These are NOT a user surface — they are the
// injection transport, one front door onto internal/core/rules alongside the
// `abcd rules` verb. Every path is fail-closed and NON-blocking: a malformed
// payload, an unreadable rules.json, or a state error injects nothing, logs a
// diagnostic to stderr (out-of-band, per D3), and exits 0 so it can never wedge
// a session.
func newHookCommand(asJSON *bool) *cobra.Command {
	hookCmd := &cobra.Command{
		Use:    "hook",
		Short:  "Claude Code hook entrypoints (operator-internal)",
		Hidden: true,
		Args:   failOpenNoArgs,
		RunE:   helpRunE,
	}

	// prompt-router — UserPromptSubmit: recall-match, dedup, inject.
	hookCmd.AddCommand(&cobra.Command{
		Use:   "prompt-router",
		Short: "UserPromptSubmit: inject the rules, memory notes and pages matching the prompt",
		Long: `Plain, stdout is the rendered rule block the host injects, followed by a
"## MEMORY" block of the memory notes and pages the prompt recalls, and nothing
on a turn with nothing new. With --json, stdout is one envelope in place of the
generic machine-reader shape:

  {"text": ..., "injected": [...], "recalled": [...], "recalled_layers": {...}, "fill": {...}, "bracket": ..., "active": [...], "error": ...}

text is byte for byte what the plain form writes; injected names the domains
text carries, and recalled the notes and pages (a note by its id, a page as
page:<filename>); recalled_layers maps each recalled id to its layer,
"project" or "machine", and is {} when nothing was recalled; active is the full set of domains in
force this turn, so a name missing from it has stopped. fill says how full the
session is and where that came from: its source is "status-line" (the
percentage the status line recorded for this session in
` + rules.FillDirDisplay + `), "transcript" (the last response's input in the
transcript the payload names, at most its last ` + fmt.Sprint(rules.TranscriptTailBytes/1024) + ` KiB read, over the window
abcd's table holds for that response's model, with the model named), or
"unknown" with the reason; used_percentage is absent when it is unknown.
bracket names the context bracket the fill puts the prompt in, which decides
the form the rules, notes and pages come back in:

` + bracketHelp() + `

A domain, note or page comes back once a session in whatever form its
bracket gave it, and not again in a larger or smaller form when the bracket
changes, until a reset. A domain sent as its heading and command alone,
for want of room, carried none of its rules, so it is tried again the next
time it matches. An unknown fill is said on stderr once a session.
error is present only when the prompt could not be evaluated, and then
active, fill and bracket are absent: the set is unknown. A memory.json,
page store or page that cannot be read is named on stderr and recalls
nothing, and the rules still inject. Every outcome, an error included,
exits 0, so the hook can never wedge a session.

After them comes a "## STATUS" block when the last fetch of the status
branches brought something this checkout has not shown: each new
announcement, release hold, doubtful branch and failed fetch, once, newest
first, at most ten lines and one more that counts the rest. It is read from
disk alone, inside the one-second deadline the hook sets when it starts,
and says the status is unavailable when the deadline passes first. A rules.json that will not load
does not switch it off: text then carries the block alone, beside the error.

On the first prompt of a session whose start reserved it a name, when the
session has no title yet, plain stdout is instead one object that sets the
title, with the text above as its additional context (the status block
alone, or empty, when the rules could not be loaded):

  {"hookSpecificOutput": {"hookEventName": "UserPromptSubmit",
   "additionalContext": ..., "sessionTitle": ...}}

The title opens with the repository's name, the folder of its main checkout,
and carries the session's name and a version of abcd, as
"myproject: Alice (v0.18.1)"; outside a git repository it names none. The
--json envelope carries it as session_title.

A later prompt sets the title again the same way when the title is the session's
name followed by a version of abcd, with or without a repository in front, and
the version of the abcd running differs or the title names no repository the
session has: the same name, the version running, and no notice. A repository
the title names is kept. A title without a version, one with another name, and
a sub-agent's prompt are left as they are, as is a title whose version is not
read within one second.

While the away record holds (abcd mode autonomous), a session's prompt text
ends with the "## AWAY" block the first time, outside the dedup ledger. Each
later prompt's ends with one line in its place: the mode still holds and until
when, never ask the person, queue what the block reserves to them and decide
the rest, the block sent earlier stands, and abcd mode --list shows it. The
block goes whole again when its text or its window has changed (another end,
the facilitator's mode, the mode set again), after a compaction or a new start,
on the dedup ledger's refresh backstop (at least every ` + fmt.Sprint(rules.DefaultRefreshBackstop) + `th prompt,
whatever the repository configures), and on every prompt that carries no
session id or whose session state cannot be kept. It counts as sent once it is
written and the transcript step below is over, so a hook the host ends before
then sends it whole again. On every prompt the person is shown
one line naming who set it, from which working copy, the steps queued and
items handed back, and abcd mode back; once its window has lapsed unclosed
with a step, a settled step, a stop or a note unread, or a watched home-folder
directory missing, one line naming abcd mode back instead, and the session is
given one line saying that the window ended and its checks no longer hold.
Once an agent's session has ended the mode, every prompt gives the session one
line saying it has ended and its checks no longer hold, and the person one
saying who ended it, when and how many steps are queued, pointing at bare abcd
mode. Both go once the person acknowledges the record or the mode is set
again. A session that was sent the block, by a prompt or at its start, is told
once that the mode has ended, and while the away record cannot be read each
prompt says so. Plain stdout is then one object carrying that line as systemMessage
beside the additional context (and sessionTitle when owed), and the --json
envelope carries it as system_message.

Beside that work, once the root commit is known, one staged session
transcript is redacted into the store per prompt, on stderr only. It is
redacted in parts of whole transcript records, and a transcript begun is
finished at that prompt, part after part: a later part starts until
` + promptTranscriptBound.String() + ` after abcd's start, under the host's ` + promptHookLimit.String() + `, and none
starts after that; the parts finished are kept, and the next prompt
continues where it stopped. The first part always runs, whatever its size,
and a part has no upper size, so a part that outlasts the host's limit still
ends the hook without its output, as redacting the whole transcript did, and
the next prompt starts from that part. One stderr line says what was left, and abcd
history drain finishes it at once. The hook exits when both are done.

When a stop while the person was present found the session's checklist
behind the work it owns (abcd hook stop), the next prompt's text carries
that note once, under a "## CHECKLIST" heading, beside the away block and
outside the dedup ledger.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			// The hook's one deadline (C12), set before anything else runs:
			// the status block is read, rendered and kept shown inside it,
			// and the rules and the memory notes follow.
			start := time.Now()
			deadline := start.Add(hookBudget)
			in, err := readHookInput(cmd)
			if err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "abcd rules: unreadable hook payload (%s); injecting nothing\n", termsafe.Sanitize(err.Error()))
				return routerRefused(cmd, *asJSON, "unreadable hook payload: "+err.Error())
			}
			cwd := in.Cwd
			if cwd == "" {
				if wd, err := os.Getwd(); err == nil {
					cwd = wd
				}
			}
			// The LIVE drain (iss-2609090722466403). Everything else in this
			// verb is the rules loader; this is transcript capture, and it runs
			// from this hook because UserPromptSubmit is the only hook that
			// fires while a session is still going. Before it, the drain ran at
			// session start alone, which meant a repository nobody opened again
			// kept its raw transcripts for as long as the disk lasted — and
			// sub-agent capture stages DURING a session, so the raw text of a
			// session now sits on disk while that same session is still running.
			//
			// It starts HERE, right after the root-commit lookup, as it did
			// when it ran first, but beside the rest of the hook rather than
			// ahead of it (iss-2611101302324425), and the hook waits for it on
			// every return after this point, so a rules.json this repository
			// cannot load (the error path below, which returns early) still
			// does not switch off transcript redaction. Run ahead of the rest,
			// a slow drain took the status block's one-second deadline and,
			// past the host's limit, the whole output, which the host discards
			// when it ends a hook. Beside it, the drain no longer takes the
			// status block's deadline: it finishes the transcript it begins,
			// part after part, starting a later part until
			// promptTranscriptBound after the binary's start, which sits under
			// the host's limit, and none after; what it finished is kept for
			// the next prompt. So a transcript whose drain ended at least the
			// margin before the host's limit is finished at the same prompt as
			// when the drain ran first, and the hook's output is delivered when
			// the part in progress at the bound ends inside the margin. A part
			// has no upper size and the first runs whatever the time, so a
			// part that outlasts the host's limit still ends the hook without
			// its output, as the whole transcript did, and the next prompt
			// starts from that part.
			//
			// Nothing it produces goes to stdout. A UserPromptSubmit hook's
			// stdout is injected into the session's context, and this drain's
			// strings are transcript paths and capture errors, which are the
			// least appropriate text in the program to hand to a model. Its
			// stderr lines are held until it ends and written after the
			// hook's own.
			//
			// The root-commit lookup it needs is made here, once, and shared
			// with the away block, the status and the recall (promptRoot).
			drained := promptRootLookup(cwd)
			// Deferred first, so it runs last, once the transcript step
			// below is over: a host that ends the hook before then discards
			// what it wrote, so nothing is recorded as having reached the
			// session until then.
			var reached func()
			defer func() {
				if reached != nil {
					reached()
				}
			}()
			transcripts := startPromptTranscripts(cwd, drained, start)
			defer transcripts(cmd.ErrOrStderr())
			// The badge's reset (itd-2609212130146198): a human message after
			// an admitted question is its answer. Before the rules work, for
			// the drain's reason: a rules.json that will not load must not
			// also leave the badge parked.
			resetModeOnAnswer(cmd.ErrOrStderr(), cwd)
			// The away record (spc-2610180914469489 step 2): its block goes to
			// the session once and is then named in one line
			// (iss-2612230853209315), and its line is shown to the person on
			// every prompt. Read before the rules, for the drain's
			// reason, from the drain's root-commit lookup, and inside the
			// hook's one deadline: the status read below takes what it leaves.
			root := rulesRoot(cwd, cmd.ErrOrStderr())
			// The facilitator's mode, read once inside the hook's one
			// deadline: under auto the away block's route grants the
			// agent's own landing (iss-2612080902589719), and the
			// facilitator line (iss-2611211700231699), while it is auto,
			// rides every prompt, beside the away block or its line.
			facCtx, facCancel := context.WithDeadline(context.Background(), deadline)
			fac := promptFacilitator(facCtx, cmd.ErrOrStderr(), root)
			facCancel()
			away := readPromptAway(cmd.ErrOrStderr(), drained, root, fac.Mode == landing.ModeAuto)
			beside := promptFacilitatorLine(fac)
			// The conversation window (iss-2611260602137306): a prompt the
			// person typed while away has this session read them as present
			// for a while, and the agent is told so.
			if away.Holds {
				convCtx, convCancel := context.WithDeadline(context.Background(), deadline)
				beside = joinBlocks(beside, promptConversation(convCtx, cmd.ErrOrStderr(), cwd, in.SessionID, in.Prompt, in.Source, away.Record))
				convCancel()
			}
			// The checklist's behind note a present session's last stop left
			// (spc-2610230805429429 step 4), carried once, beside the away
			// block and outside the dedup ledger.
			noteCtx, noteCancel := context.WithDeadline(context.Background(), deadline)
			note := checklistPromptNote(noteCtx, cmd.ErrOrStderr(), cwd, in.SessionID)
			noteCancel()
			// What the away mode and its neighbours add to this prompt, with
			// block, whole or in one line, as the away record's part.
			withAway := func(block string) string { return joinBlocks(note, joinBlocks(block, beside)) }
			whole := away.Block
			away.Block = withAway(whole)
			rs, err := rulesForHook(root, cmd.ErrOrStderr())
			if err != nil {
				// rules load errors already carry their own "rules:" prefix, so
				// wrap with a bare "abcd" to avoid "abcd rules: rules: …"
				// (iss-2608261550491547).
				fmt.Fprintf(cmd.ErrOrStderr(), "abcd %s; injecting nothing\n", termsafe.Sanitize(err.Error()))
				// The status block is the status reader's, not the rules':
				// a rules.json that will not load does not switch it off
				// (spc-2610150728396006 step 3).
				status := routerStatus(cmd, root, hookSession(in), promptRoot(drained, root), deadline)
				defer status.MarkShown()
				// Nor does it switch off the away block and line.
				text := joinBlocks(status.Text, away.Block)
				// The title owed on this prompt is set even so: naming does
				// not depend on the rules (hook_session_name.go). The status
				// block, when there is one, is the context it is set with.
				title, notice := promptSessionName(cmd, in, root)
				if title != "" {
					text, message := withNotice(text, away.Message, notice)
					if *asJSON {
						return routerEmit(cmd, routerView{Text: text, Injected: []string{}, Recalled: []string{}, RecalledLayers: map[string]string{}, Error: err.Error(), SessionTitle: title, SystemMessage: message})
					}
					emitPrompt(cmd, text, title, message)
					return nil
				}
				if (text != "" || away.Message != "") && !*asJSON {
					emitPrompt(cmd, text, "", away.Message)
					return nil
				}
				if text != "" || away.Message != "" {
					return routerEmit(cmd, routerView{Text: text, Injected: []string{}, Recalled: []string{}, RecalledLayers: map[string]string{}, Error: err.Error(), SystemMessage: away.Message})
				}
				return routerRefused(cmd, *asJSON, err.Error())
			}
			// A domain Load dropped (no rules of its own) is skipped, not
			// fatal — but silently missing is the shape the drop exists to
			// prevent, so each one is named here, out of band.
			for _, note := range rs.Notes() {
				diagnosticLine(cmd.ErrOrStderr(), "abcd %s", note)
			}
			session := hookSession(in)
			// How full the session is, and so the context bracket the rules
			// and the recall are sent in (spc-2610111627213138 steps 5 and
			// 6): the status line's fill file for the session, else the
			// transcript's tail, else unknown, which keeps the rules in full
			// and sends notes and pages as one line each.
			fill := rules.ReadFill(rules.UserHome(), in.SessionID, in.TranscriptPath)
			bracket := rules.BracketFor(fill)
			// The fixed-N backstop comes from the repo's config (default 15 when
			// unset); event-driven reset is the primary refresh (D1).
			// The status block (itd-2609151838312703 C6, C8, C10 to C12, C18):
			// what the last fetch of the status branches brought that this
			// checkout has not shown, from disk alone. It and the away block
			// are read first, so the rules and notes share what they leave of
			// the host's cap on the hook's whole output.
			status := routerStatus(cmd, root, session, promptRoot(drained, root), deadline)
			defer status.MarkShown()
			// The away block goes whole once, and is then named in one line
			// until it changes, a reset takes the session's state or the
			// backstop comes round (iss-2612230853209315). With no session
			// id there is nothing to remember it by, so it goes whole.
			backstop := rules.LoadBackstop(root)
			state := rules.LoadState(session)
			// The mark of the repository this prompt stands in. Another's is
			// carried through as it is: its mode is not this one's to end.
			marked := state.AwaySent[away.Repo]
			awaySent, named := "", false
			if away.Holds && in.SessionID != "" {
				// The whole text is signed, so anything the block gains or
				// loses, a new line of its own included, is meant to send
				// it whole again at the next prompt.
				awaySent = rules.BlockSignature(away.Record.Start.UTC().Format(time.RFC3339Nano), whole)
				if named = state.AwayStands(away.Repo, awaySent, backstop); named {
					away.Block = withAway(asBlock(away.Record.StandingLine()))
				}
			}
			// A session sent the block, by a prompt or by its start, is told
			// once that the mode has ended, and this save drops the mark. A
			// record not read says nothing of an end: the mark stays, as one
			// that signs no block, so the block goes whole once the record
			// reads and the end is told later.
			if !away.Holds && marked != "" {
				switch {
				case !away.Read:
					awaySent = rules.AwayUnsigned
				case whole == "":
					away.Block = withAway(modeEndedBlock())
				}
			}
			// The rules, then the memory recall within what they left of the one
			// per-turn budget (spc-2610111627213138), in the same bracket. The
			// recall shares the session's state file through its own ledger.
			inject := func() (rules.InjectResult, recall.Result, int) {
				reserved := len(status.Text) + len(away.Block)
				res, mem := injectWithRecall(rs, in.Prompt, state, backstop, bracket, reserved, func(ledger map[string]string, budget int) recall.Result {
					return recallMemory(cmd.ErrOrStderr(), rs, root, in.Prompt, ledger, budget, promptRoot(drained, root), bracket)
				})
				return res, mem, reserved
			}
			res, mem, reserved := inject()
			// An unknown fill is said once a session, on stderr; the state
			// saved below records that it was. Under the kill switch nothing
			// comes back, so there is nothing to say about its form.
			if !rs.Disabled {
				if line := rules.UnknownFillNotice(&res.State, fill); line != "" {
					diagnosticLine(cmd.ErrOrStderr(), "abcd %s", line)
				}
			}
			res.State.Recalled = mem.Ledger
			// A block going whole has not reached the session yet, so the
			// state is saved without its mark, which follows the output
			// (rules.MarkAwaySent). An earlier mark is not kept as it is:
			// on the backstop's prompt it has the same signature, and
			// would have the next prompt send the line. The mark that
			// signs no block takes its place, since the session has had
			// a block and is still to be told of the end.
			mark := awaySent
			owed := away.Holds && awaySent != "" && !named
			if owed {
				mark = ""
				if marked != "" {
					mark = rules.AwayUnsigned
				}
			}
			// Where no repository is named, no word of its away mode goes out,
			// and a backstop's prompt brings back the block of the one
			// repository it stands in: the next prompt in any other gets its
			// block whole.
			if away.Repo == "" || state.AwayBackstop(backstop) {
				res.State.UnsignAway()
			}
			if away.Repo != "" {
				res.State.MarkAway(away.Repo, mark)
			}
			if err := rules.SaveState(session, res.State); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "abcd rules: state save failed (%s)\n", termsafe.Sanitize(err.Error()))
				// A state that cannot be written would hold the block as
				// sent and the backstop's count still, so it goes whole, and
				// the rules take what that leaves.
				owed = false
				if named {
					away.Block = withAway(whole)
					res, mem, reserved = inject()
				}
			}
			// The names carry their layer ("PII (repo override)"), the same
			// label the injected heading bears, so the out-of-band log says
			// whose words went into the context (GHSA-22f8-qf5r-gjgq).
			fmt.Fprintf(cmd.ErrOrStderr(), "abcd rules: turn %d, injected %d domain(s) %v, %d bytes", res.State.Count, len(res.Injected), res.Labels(), len(res.Text))
			if len(res.Shrunk) > 0 {
				fmt.Fprintf(cmd.ErrOrStderr(), "; %d shrunk to heading and first rule %v (%s bracket, %d bytes left of the turn)", len(res.Shrunk), res.Shrunk, bracket,
					max(0, rules.InjectionBudgetBytes-reserved-len(res.Text)-len(mem.Text)))
			}
			if len(res.Pointed) > 0 {
				fmt.Fprintf(cmd.ErrOrStderr(), "; %d sent as heading and command alone %v, no room for a rule", len(res.Pointed), res.Pointed)
			}
			fmt.Fprintln(cmd.ErrOrStderr())
			// Each item carries its layer ("mem-… (project)", "page:… (machine)"),
			// as the rules line's names carry theirs, so the log says whether
			// the words came from this repository's committed files or from
			// the person's own.
			if len(mem.Recalled) > 0 || len(mem.Omitted) > 0 || len(mem.TooLarge) > 0 {
				fmt.Fprintf(cmd.ErrOrStderr(), "abcd memory: recalled %d item(s) [%s], %d bytes", len(mem.Recalled),
					strings.Join(mem.Labels(mem.Recalled), ", "), len(mem.Text))
				if lines := mem.Lines(); len(lines) > 0 {
					fmt.Fprintf(cmd.ErrOrStderr(), "; %d as one line [%s] (%s bracket)", len(lines), strings.Join(lines, ", "), bracket)
				}
				if len(mem.Omitted) > 0 {
					fmt.Fprintf(cmd.ErrOrStderr(), "; %d matched item(s) [%s] did not fit this turn's budget and are tried again on the next",
						len(mem.Omitted), strings.Join(mem.Labels(mem.Omitted), ", "))
				}
				if len(mem.TooLarge) > 0 {
					fmt.Fprintf(cmd.ErrOrStderr(), "; %d matched item(s) [%s] are too long for any turn even as one line and do not come back",
						len(mem.TooLarge), strings.Join(mem.Labels(mem.TooLarge), ", "))
				}
				fmt.Fprintln(cmd.ErrOrStderr())
			}
			text := res.Text + mem.Text
			// The status block joins text before the title is read, so both
			// emit paths below carry it.
			text = joinBlocks(text, status.Text)
			text = joinBlocks(text, away.Block)
			// The name this session's start reserved, set once at its first
			// prompt, and the session's hold on its name re-asserted, with
			// the one notice when it now has a new name
			// (hook_session_name.go).
			title, notice := promptSessionName(cmd, in, root)
			text, message := withNotice(text, away.Message, notice)
			if owed {
				out := &watchedWriter{w: cmd.OutOrStdout()}
				cmd.SetOut(out)
				reached = func() {
					if !out.wrote() {
						return
					}
					if err := rules.MarkAwaySent(session, away.Repo, awaySent); err != nil {
						diagnosticLine(cmd.ErrOrStderr(), "abcd rules: state save failed (%s)", fsutil.RedactHome(err.Error()))
					}
				}
			}
			if *asJSON {
				injected := res.Injected
				if injected == nil {
					injected = []string{}
				}
				recalled := mem.Recalled
				if recalled == nil {
					recalled = []string{}
				}
				layers := make(map[string]string, len(recalled))
				for _, key := range recalled {
					layers[key] = mem.Layer(key)
				}
				return routerEmit(cmd, routerView{Text: text, Injected: injected, Recalled: recalled, RecalledLayers: layers, Fill: &fill, Bracket: bracket.String(),
					Active: &res.Active, SessionTitle: title, SystemMessage: message})
			}
			emitPrompt(cmd, text, title, message)
			return nil
		},
	})

	// prompt-router-reset — SessionStart / PreCompact: clear the dedup ledger so
	// the next prompt re-injects (the event-driven refresh, D1/B2), and on
	// PreCompact record the compaction in the checklist's event sidecar.
	hookCmd.AddCommand(&cobra.Command{
		Use:   "prompt-router-reset",
		Short: "SessionStart/PreCompact: clear the dedup ledger and the session's fill file, and record a compaction",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			in, err := readHookInput(cmd)
			if err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "abcd rules: unreadable reset payload (%s)\n", termsafe.Sanitize(err.Error()))
				return nil
			}
			// The checklist's event sidecar (spc-2610230805429429 step 6):
			// PreCompact runs this verb, and the compaction is recorded
			// first, so nothing the reset meets keeps it from the file.
			if in.Event == "PreCompact" {
				recordCompaction(cmd.ErrOrStderr(), in.Cwd, in.Trigger)
			}
			session := hookSession(in)
			// The fill's half of the reset (spc-2610111627213138 step 5):
			// the fill directory the status line writes into is made here,
			// never by the status line, and the session's fill file goes
			// with its ledgers, so a compaction does not leave the hook
			// reading the full session's figure. Before the ledger's reset,
			// so a ledger that will not reset does not also keep the old
			// figure. A symlinked ~/.abcd.noindex is refused quietly: it is
			// the machine's layout, and the status line keeps no fill there.
			if err := rules.ResetFill(rules.UserHome(), in.SessionID); err != nil && !errors.Is(err, fsutil.ErrHomeScopeSymlinked) {
				// ResetFill's errors carry their own "rules:" prefix
				// (iss-2608261550491547's reason).
				fmt.Fprintf(cmd.ErrOrStderr(), "abcd %s\n", termsafe.Sanitize(err.Error()))
			}
			if err := rules.ResetState(session); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "abcd rules: reset failed (%s)\n", termsafe.Sanitize(err.Error()))
				return nil
			}
			// SessionStart is a natural sweep point for stale ledgers.
			rules.PruneState(rules.StateTTL)
			// %q quotes the untrusted hook_event_name so an embedded newline or
			// ANSI escape cannot spoof the operator's diagnostic stream.
			fmt.Fprintf(cmd.ErrOrStderr(), "abcd rules: reset session (%q)\n", in.Event)
			return nil
		},
	})

	// question-answered — PostToolUse on the question tool: the answer has come
	// back, so the badge's reset runs now rather than on the next prompt
	// (iss-2610100626211810). The prompt router runs the same reset as the
	// fallback for a host that does not run PostToolUse; whichever runs first
	// clears the marker, so the other changes nothing. Fail-open like every
	// hook verb: an unreadable payload is named on stderr and exits 0, and
	// nothing goes to stdout, which the host hands the agent.
	hookCmd.AddCommand(&cobra.Command{
		Use:   "question-answered",
		Short: "PostToolUse on the question tool: reset the mode once the answer is back",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			in, err := readHookInput(cmd)
			if err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "abcd mode: unreadable hook payload (%s); the mode resets on the next message instead\n", termsafe.Sanitize(err.Error()))
				return nil
			}
			if !isQuestionTool(in.ToolName) {
				return nil
			}
			cwd := in.Cwd
			if cwd == "" {
				if wd, err := os.Getwd(); err == nil {
					cwd = wd
				}
			}
			resetModeOnAnswer(cmd.ErrOrStderr(), cwd)
			return nil
		},
	})

	// session-end — SessionEnd: redact and store the session transcript (adr-29).
	//
	// Wired to SessionEnd, NOT Stop. The plan said Stop, but Stop fires once per
	// assistant *turn*: a 40-turn session would store 40 growing supersets of one
	// transcript, since Capture's sha256 dedup only collapses byte-identical
	// re-captures and a live transcript grows between turns. SessionEnd fires once
	// when the session terminates, which is the session-granular record the gate
	// asks for. SessionEnd also ignores exit code and stdout by contract, which
	// matches this verb's fail-closed, non-blocking shape exactly.
	//
	// This is a new verb because `history capture` cannot be wired to a hook: from
	// stdin it *requires* --session <id>, and the hook delivers its session id
	// inside a JSON payload, not as a flag.
	//
	// It is the only irreversible thing abcd does. A session that ends without
	// being captured is gone: no later code can reconstruct a transcript that was
	// never stored. That asymmetry — a missed capture is permanent, a failed
	// capture is merely a lost session — is why every path here degrades to "log
	// and exit 0" rather than surfacing an error to the host.
	hookCmd.AddCommand(&cobra.Command{
		Use:   "session-end",
		Short: "SessionEnd: stage the raw transcript for the next session to redact and store",
		Args:  cobra.NoArgs,
		RunE:  runHookSessionEnd, // hook_session_end.go
	})

	// session-start — SessionStart: warn, visibly, when the transcript store is
	// not bootstrapped for this repo (iss-95).
	//
	// The session-end hook cannot say this at session end — SessionEnd ignores a
	// hook's exit code and stdout, so a not-installed session captures nothing and
	// no one is told. SessionStart is the session hook whose output is read, so
	// the warning is raised here.
	//
	// The entrypoint exits 0 on every path and delivers its notices on stderr
	// with a constant count line on stdout: a fixed sentence and the number of
	// notices, which says they exist and names the verbs that hold the detail.
	// A path with nothing to report prints neither. A notice is not a hook
	// failure, and the host shows a failing SessionStart hook as an error banner
	// with the stderr text dropped; the comment where the notices are written
	// out, further down, carries the whole reason (iss-2608241115201044).
	//
	// `ahoy install` and `ahoy doctor` already handle the installed and
	// health-check cases; this covers the plugin-enabled-but-never-installed gap
	// that was otherwise silent.
	hookCmd.AddCommand(&cobra.Command{
		Use:   "session-start",
		Short: "SessionStart: drain staged transcripts into the store, and warn about an unbootstrapped store or a stale binary",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			// The hook's start, as the binary sees it, from which the
			// drain's bound is counted; the host counts its limit from the
			// wrapper's start (see promptHookLimit).
			hookStart := sessionStartNow()
			// The checklist part's deadline, set before anything else runs:
			// that part's reads, last, run under what is left of it; the
			// hook's other reads are not yet bound to it (hook_checklist.go,
			// sessionStartBudget).
			ctx, cancel := context.WithTimeout(context.Background(), sessionStartBudget)
			defer cancel()
			in, err := readHookInput(cmd)
			if err != nil {
				return nil // malformed payload: not a store problem, stay silent
			}
			cwd := in.Cwd
			if cwd == "" {
				if wd, err := os.Getwd(); err == nil {
					cwd = wd
				}
			}
			// The hook's one output is composed here and written once, with the
			// checklist last, in what the rest leaves of the host's cap
			// (hook_checklist.go).
			out := new(strings.Builder)
			// The person's one line about the copies of abcd on this computer
			// (itd-2611251834407931): read from disk, shown as the host's
			// systemMessage, never in what the model is handed.
			person := sessionStartCopiesLine(ctx, cwd)
			// A session given the away block here is marked once the output is
			// written, so that a prompt after the mode's end says so
			// (iss-2612231859162549).
			awayGiven := ""
			defer func() {
				written := &watchedWriter{w: cmd.OutOrStdout()}
				cmd.SetOut(written)
				emitSessionStart(ctx, cmd, out.String(), person, cwd)
				if awayGiven == "" || !written.wrote() {
					return
				}
				if err := rules.NoteAwayGiven(hookSession(in), awayGiven); err != nil {
					diagnosticLine(cmd.ErrOrStderr(), "abcd rules: state save failed (%s)", fsutil.RedactHome(err.Error()))
				}
			}()
			// Naming first, before the drain's time budget: it reserves the
			// name the first prompt sets, and writes nothing to stdout
			// (hook_session_name.go).
			startSessionName(cmd, in, cwd)
			// Which checkout this session works in, for the record verbs' count
			// of sessions sharing a main checkout (hook_occupancy.go).
			host, hosted := noteOccupancy(cmd, in, cwd)
			// A waiting mode an agent's question set, whose asking session is
			// this one or has ended, is set back to managed before the row
			// renders; it runs after noteOccupancy, so a clear's earlier
			// session already reads as gone (hook_occupancy.go).
			resetModeAtSessionStart(ctx, cmd.ErrOrStderr(), in, cwd)
			// The away block, on every source, compaction included, and the
			// session's start copy noted (spc-2610180914469489 step 2). The
			// block is the home store's own words, never a tracked file's.
			if block, repo := sessionStartAway(cmd.ErrOrStderr(), in, cwd); block != "" {
				awayGiven = repo
				fmt.Fprint(out, block)
			}
			sessionStartForgetWhole(ctx, cmd.ErrOrStderr(), in, cwd)
			// The findings an earlier session left in this checkout, by
			// handle and kind alone (spc-2611252115253843 step 2).
			if n := sessionStartFindings(ctx, cmd.ErrOrStderr(), in.SessionID, cwd); n != "" {
				fmt.Fprint(out, n)
			}
			var notices []string
			// currentSHA is remembered so the cross-repository survey below can
			// leave this repository out: the drain reports it entry by entry,
			// and a summary line repeating it would say the same backlog twice.
			var currentSHA string
			det, detErr := ahoy.Detect(cwd)
			// Capture runs in a repository with a root commit, and where git
			// did not say it is taken to. Elsewhere this start leaves no
			// marker and says nothing about ended sessions.
			captures := detErr == nil && (det.RootSHA != "" || det.RepoIdentity.RootErr() != nil)
			// The sessions whose end hook never ran are staged as that hook
			// would have, before the placement below files them
			// (iss-2608210934566224).
			recovered, unrecovered := recoverUnsavedSessions(cmd, in, cwd, host, hosted, hookStart, captures)
			if recovered != "" {
				fmt.Fprintln(out, recovered)
			}
			notices = append(notices, unrecovered...)
			// Drain first: SessionEnd only stages the raw transcript, because
			// redaction at exit loses the race with the host's shutdown
			// cancellation (iss-2608230817034768). This is where the previous
			// session's transcript actually becomes a record, and it is the one
			// hook with a time budget to do it in.
			//
			// The budget bounds an interactive stall: a repo with a backlog would
			// otherwise redact all of it before the user's first prompt. Whatever
			// it leaves is said out loud rather than dropped, so a partial pass
			// never reads as a complete one.
			// The transcripts session-end left pending go to their stores
			// first, so this repository's drain below stores its own
			// (iss-2610241519088123).
			notices = append(notices, placePendingNotices()...)
			if rerr := det.RepoIdentity.RootErr(); detErr == nil && rerr != nil {
				// git did not answer for this repository: nothing is
				// drained or noted this start, and it is said, rather than
				// read as a folder with no store (iss-2610051434156079).
				notices = append(notices, fmt.Sprintf(
					"abcd: git gave no root commit for this repository (%s), so staged transcripts were not drained this time; `abcd history drain` finishes them.",
					termsafe.Sanitize(fsutil.RedactHome(rerr.Error()))))
			}
			if detErr == nil && det.RootSHA != "" {
				currentSHA = det.RootSHA
				// Record which store this session belongs to while a real
				// working directory is still available to say so. A sub-agent
				// given its own worktree loses that directory when the harness
				// removes the worktree at the agent's exit, and this note is
				// how `hook subagent-stop` still finds the store. Best effort:
				// it degrades a fallback, never a capture.
				if in.SessionID != "" {
					_ = history.NoteSessionRepo(captureRoot(cwd), det.RootSHA, in.SessionID)
				}
				// Resolving bootstraps the store for this repo — the reason a
				// machine that never ran `ahoy install` still captures (iss-95)
				// — and carries out any migration off the legacy location. Its
				// notes are user-visible facts about where their transcripts
				// now are, so they are notices, not stderr chatter.
				if st, err := history.Resolve(captureRoot(cwd), det.RootSHA); err == nil {
					for _, n := range st.Notes {
						notices = append(notices, "abcd "+termsafe.Sanitize(n))
					}
				} else {
					notices = append(notices, fmt.Sprintf(
						"abcd: the transcript store could not be opened (%s); this session will not be captured.",
						termsafe.Sanitize(fsutil.RedactHome(err.Error()))))
				}
				// The lines sub-agents' stops kept since the last notice, each
				// counted once (spc-2611251757228271).
				notices = append(notices, subagentLineNotices(captureRoot(cwd), det.RootSHA)...)
				// The drain finishes the entries it begins, and starts no part
				// and no entry once sessionStartTranscriptBound has passed
				// since the binary started in this hook, under the host's
				// limit for it.
				// A panic in it ends the drain alone, as the prompt's step
				// does: recovered, named by its type, and the hook goes on.
				dr, fault, err := drainRecovering(hookStart.Add(sessionStartTranscriptBound), captureRoot(cwd), det.RootSHA, sessionStartDrainBudget)
				if fault != "" {
					notices = append(notices, fmt.Sprintf(
						"abcd history: the transcript drain stopped on an internal fault (%s); staged transcripts wait for the next prompt or session start, and `abcd history drain` finishes them.", fault))
				} else if err == nil {
					notices = append(notices, drainLeftLines(dr, "this session start's "+sessionStartTranscriptBound.String()+" transcript bound", "the next prompt or session start")...)
					if l := keepFaultLine(dr, true); l != "" {
						notices = append(notices, l)
					}
					for _, f := range dr.Failed {
						// Rendered by the shared helper so the permanent and
						// the retryable failure keep saying different things
						// here and on the live drain both.
						notices = append(notices, drainFailureNotice(f))
					}
					if lines := scanGapLines(dr.ScanGap); len(lines) > 0 {
						notices = append(notices, "abcd history: "+strings.Join(lines, "\n"))
					}
					if dr.Overdue > 0 {
						// Age is reported, never acted on: an overdue entry is
						// drained through the same fail-closed path as any
						// other, and nothing deletes it for being old. What the
						// age buys is this sentence and a place at the front of
						// the queue.
						notices = append(notices, fmt.Sprintf(
							"abcd: %d staged transcript(s) in this repo are older than %s and still hold UNREDACTED text. They are drained first; `abcd history drain` finishes now.",
							dr.Overdue, history.StagedTTL))
					}
					if dr.Remaining > 0 {
						// The second sentence is the privacy fact, not a
						// scheduling one: what is left is raw transcript text
						// sitting at 0o700, and a count of it belongs where the
						// backlog is announced rather than only in a verb the
						// reader has to think to run.
						notices = append(notices, fmt.Sprintf(
							"abcd: %d earlier transcript(s) are still awaiting capture — run `abcd history drain` to finish, or start another session. Until then they hold UNREDACTED text on disk.",
							dr.Remaining))
					}
				} else {
					notices = append(notices, fmt.Sprintf(
						"abcd: could not drain staged transcripts (%s); previously ended sessions are not yet stored.",
						termsafe.Sanitize(err.Error())))
				}
			}
			// The CROSS-REPOSITORY backlog. Everything above answers for this
			// repository, which is the one repository whose staged files are
			// certainly being drained — a session is starting in it. The pile
			// that grows without bound is in the repository nobody opens, and
			// until this line nothing in abcd could see it from anywhere
			// (iss-2609090722466403).
			notices = append(notices, backlogNotices(currentSHA)...)
			// There is no "the store is not set up for this repo" notice any
			// more, and there must not be one: the store creates itself on the
			// line above, so a notice telling the user to run `ahoy install`
			// before transcripts are captured would now be false (iss-95).
			// The skew notice is a plugin-root fact, not a repo one, so it stands
			// whatever the repo detection above could answer (itd-105).
			if n := binarySkewNotice(); n != "" {
				notices = append(notices, n)
			}
			// Committed hooks git does not run in this clone
			// (iss-2610241133284600): commits and pushes pass unchecked, and
			// until this notice nothing said so before a gate failed afterwards.
			hooksOff := false
			if detErr == nil {
				if n := ahoy.HooksUnrunNotice(det.Gaps); n != "" {
					notices = append(notices, n)
				}
				// Only the certain case reaches the session's context: a hooks
				// path set elsewhere may still run the checks.
				hooksOff = ahoy.HooksUnarmed(det.Gaps)
			}
			// The harness's user settings (iss-2610050556323779): a hook there
			// that runs abcd, or an abcd status line that is gone or fails the
			// trust checks, runs (or blanks) in every session. Named here, read
			// only — abcd never edits that file — and a machine fact, so it
			// stands whatever the repo detection above could answer.
			if n := ahoy.HarnessNotice(); n != "" {
				notices = append(notices, n)
			}
			// itd-111: a dogfood binary behind (or dirty against) its own source
			// checkout tip. os.Executable names the binary; the comparison is
			// git-only and never touches the network (adr-38 tier 1).
			if exe, err := os.Executable(); err == nil {
				if n := stalenessNotice(cwd, exe); n != "" {
					notices = append(notices, n)
				}
			}
			// itd-111 (AC6): an update is announced once, by whatever swapped
			// the binary, when the swap completes (the ruling CJ1b), so session
			// start shows nothing about it — except the one swap whose output
			// no one read: the bootstrap salvage the per-prompt, per-command and
			// pre-compaction hooks run with their output discarded. That one is
			// shown here once, and its marker is this hook's single write.
			pluginRoot := os.Getenv("ABCD_PLUGIN_ROOT")
			if pluginRoot == "" {
				pluginRoot = os.Getenv("CLAUDE_PLUGIN_ROOT")
			}
			if from, to, ok := ahoy.TakeUnseenUpdate(pluginRoot, cwd); ok {
				notices = append(notices, update.UpdatedLine(termsafe.Sanitize(from), termsafe.Sanitize(to))+
					" — the update ran while a hook discarded its output, so it is reported here, once.")
			}
			// The inbox greeting (itd-2609221656361680): one line saying how
			// many reports wait and from how many repositories, and nothing
			// else. It goes to STDOUT, where the session reads it, because it
			// is counts only — no sender name and no word a report wrote, which
			// is what the paragraph below keeps off that channel.
			// An inbox that cannot be counted says so among the notices, on
			// stderr: the reason names a path, and stdout carries counts only.
			if g, n := inboxGreeting(); g != "" {
				fmt.Fprintln(out, g)
			} else if n != "" {
				notices = append(notices, n)
			}
			// The moment after an update (spc-2610170635097509): one constant
			// line, read only, from the detection above (update_news.go).
			if detErr == nil {
				notices = append(notices, updateNewsSessionStart(out, cwd, det)...)
			}
			if len(notices) == 0 {
				return nil
			}
			// Exit ZERO, and put the notices where a SessionStart hook's output is
			// actually read (iss-2608241115201044).
			//
			// This returned exit 2 on the documented assumption that a non-zero
			// SessionStart surfaces stderr without blocking. It does not: the
			// harness renders the non-zero exit as an opaque "SessionStart:startup
			// hook error" banner followed by a truncated echo of the hooks.json
			// command string, and DROPS the stderr text. So every notice this hook
			// exists to deliver — transcript-capture gaps, staged-drain failures,
			// the backlog count, binary skew — reached the user as an error with no
			// content, which is worse than silence: it reports a fault in abcd
			// rather than the condition it was trying to report.
			//
			// The notice TEXT goes to stderr, sanitised. Only a CONSTANT goes to
			// stdout.
			//
			// SessionStart's stdout is injected into the session's context, and the
			// notices interpolate repo-derived strings — `meta.setup_version` from
			// .abcd/config.json is a TRACKED file, so a pull request or a fork can
			// set it, and an adversarial review demonstrated a directive payload
			// reaching context through exactly this line. termsafe.Sanitize defends a
			// terminal, not a context window: it masks control bytes and leaves prose
			// untouched, which is the whole of an injection. Nothing repo-derived is
			// worth putting on that channel for a notice.
			//
			// So stdout carries a fixed sentence and a count — enough for the session
			// to know notices exist and say where to look — and the content stays on
			// stderr where it has always been. The exit code stays 0 because a notice
			// is not a hook failure, which is the delivery bug this fixes
			// (iss-2608241115201044): a non-zero exit renders as an opaque error
			// banner with the text dropped.
			for _, n := range notices {
				diagnosticLine(cmd.ErrOrStderr(), "%s", n)
			}
			// Name the verbs that actually hold the detail. An earlier draft sent
			// the reader to `abcd ahoy` alone, which renders install state and a
			// gap COUNT and says nothing about a staged transcript or a failed
			// drain — so the one notice naming a privacy artefact was the one it
			// lost. `abcd history staged` is where that lives.
			fmt.Fprintf(out,
				"abcd: %d session-start notice(s) on this hook's stderr; "+
					"run `abcd history staged` for transcript backlog or `abcd ahoy` for install state.\n",
				len(notices))
			// The one notice the session itself must act on before it commits,
			// so its gist reaches the context too. A constant, like the line
			// above: the notice's own words stay on stderr.
			if hooksOff {
				fmt.Fprintln(out,
					"abcd: git does not run this repository's committed commit checks in this clone, so no commit made here is checked; `abcd ahoy` names the fix.")
			}
			return nil
		},
	})

	// subagent-stop — SubagentStop: stage a finished sub-agent's transcript.
	// Its body lives in hook_subagent.go, with the attribution ladder and the
	// store resolution it needs.
	hookCmd.AddCommand(newSubagentStopCommand())

	// subagent-start — SubagentStart: tell a starting sub-agent where the
	// conventions and the rules are.
	hookCmd.AddCommand(newSubagentStartCommand())

	// permission-request — PermissionRequest on the shell tool: refuse the
	// host's approval prompt while a build or drain runs with nobody at the
	// terminal (hook_permission_request.go).
	hookCmd.AddCommand(newPermissionRequestCommand())
	// notification — Notification on the host's permission_prompt: record an
	// approval prompt left waiting while the person is away or a build or
	// drain runs (hook_notification.go).
	hookCmd.AddCommand(newNotificationCommand())
	// stop and stop-failure — Stop and StopFailure: the away mode's stop
	// check (spc-2610180914469489 step 5). Their bodies live in hook_stop.go.
	hookCmd.AddCommand(newHookStopCommand(), newHookStopFailureCommand())
	// dogfood-binary and dogfood-build — the hook shims' dogfood rung
	// (hook_dogfood.go): which build a listed checkout runs, and making it.
	hookCmd.AddCommand(newDogfoodBinaryCommand(), newDogfoodBuildCommand())
	// scheduled-refresh — what the prompt router starts in the background when
	// the kept answer about a scheduled workflow has aged (hook_scheduled.go).
	hookCmd.AddCommand(newScheduledRefreshCommand())

	return hookCmd
}

// maxTranscriptBytes caps the transcript read from disk. Generous for a JSONL
// session log, and bounded so a pathological file cannot stall the Stop hook
// while the scanner walks it.
const maxTranscriptBytes = 64 << 20 // 64 MiB

// sessionStartDrainBudget bounds how much staged transcript one SessionStart
// redacts before handing control back to the user. Redaction runs at roughly
// 0.7s per MB, so an unbounded drain of a backlog would stall the first prompt
// by however long the backlog happens to be.
//
// The bound is bytes AND count, not count alone. It was four entries, tuned
// when a session staged exactly one transcript at its end. A session that
// delegates stages one per sub-agent completion as well, so four would leave
// the rest of a busy session's branches sitting unredacted at 0o700 for as many
// starts as it took to work through them — and a pile of raw transcript text is
// a privacy fact, not a scheduling detail. So the byte bound is the one that
// protects the prompt (4 MiB is under three seconds of redaction), and the
// count bound is raised to 32 to keep a many-tiny-transcripts pass bounded
// without throttling the ordinary case. Anything left is reported, never
// dropped — `abcd history drain` finishes it without waiting for a new session.
var sessionStartDrainBudget = history.DrainBudget{MaxEntries: 32, MaxBytes: 4 << 20}

// livePromptDrainBudget bounds the drain that runs on every prompt of a live
// session. It is deliberately TINY: one entry, and nothing at all in the
// ordinary case, because the staging directory is usually empty and the pass
// then costs a directory listing. A pass always attempts its first entry
// whatever its size, so the half megabyte bounds nothing at one entry; it is
// kept so a pass given more entries stays small.
//
// One entry, not four, because the cost here is paid by a human waiting to be
// answered, and it is paid on EVERY prompt rather than once at a session start.
// A session that spawns sub-agents stages one transcript per completion, and a
// prompt-by-prompt drain of one entry keeps pace with that comfortably: an
// agent that delegates four times has four prompts' worth of drains to get
// through four transcripts, and anything it does not reach is drained by the
// next prompt, the session's end, or `abcd history drain`. The budget's job is
// to bound a stall, not to clear a backlog in one go.
var livePromptDrainBudget = history.DrainBudget{MaxEntries: 1, MaxBytes: 512 << 10}

// The host's limits on the two hooks that drain staged transcripts, as
// hooks/hooks.json declares them (a test reads that file, so the two cannot
// drift), and the margin each drain leaves under its hook's limit
// (iss-2611101302324425).
//
// A drain finishes the entry it begins, part after part, and starts no part
// and no entry once its bound, the limit less the margin, has passed since
// the binary's start; what it finished is kept for the next pass. The first
// part of an entry runs whatever the time, and a part has no upper size (one
// long transcript record is one part), so a part that outlasts the host's
// limit still ends the hook without its output, as the whole transcript did,
// and the next pass starts from that part. The margin is what must still fit
// after the bound: the end of the part in progress, the records lock and the
// record write, the hook's own output, and the time the host's clock ran
// before the binary started. The bound counts from the binary's start, while
// the host counts from the wrapper's (hooks/user-prompt-submit.sh and its
// session-start sibling), so the margin assumes the wrapper started the
// binary well inside it; a first run that downloads the binary, or the
// dogfood route's build check, is outside that assumption, and a drain that
// uses its whole bound then can still lose the hook's output. The session
// start's margin also covers the work that follows its drain (the backlog
// survey and the notices). A margin larger than this would leave unfinished,
// at that prompt, a transcript the drain finished in its last seconds when it
// had no bound; a smaller one would let the host end the hook and discard its
// output.
const (
	promptHookLimit              = 120 * time.Second
	promptTranscriptMargin       = 10 * time.Second
	sessionStartHookLimit        = 240 * time.Second
	sessionStartTranscriptMargin = 20 * time.Second
)

// promptTranscriptBound and sessionStartTranscriptBound are how long after
// the binary's start in its hook each drain may still start a part or an
// entry. Vars only so a test can shorten them.
var (
	promptTranscriptBound       = promptHookLimit - promptTranscriptMargin
	sessionStartTranscriptBound = sessionStartHookLimit - sessionStartTranscriptMargin
)

// sessionStartNow reads the session-start hook's start; a test replaces it.
var sessionStartNow = time.Now

// drainStaged is the drain the hooks run; a test replaces it to stand in for
// a slow one, or one that panics or meets a fault.
var drainStaged = history.DrainContext

// drainRecovering runs drainStaged under a deadline, recovering a panic in
// it: fault is then the panic's type, never its value, which could quote the
// text being redacted.
func drainRecovering(deadline time.Time, repoRoot, rootSHA string, budget history.DrainBudget) (dr history.DrainResult, fault string, err error) {
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	defer func() {
		if r := recover(); r != nil {
			dr, fault, err = history.DrainResult{}, fmt.Sprintf("%T", r), nil
		}
	}()
	dr, err = drainStaged(ctx, repoRoot, rootSHA, budget)
	return dr, "", err
}

// promptRootLookup resolves the repository's key with gitutil.RootCommit
// rather than ahoy.Detect. Detect is the right call at a session start, where
// it also answers install-state questions and its cost is paid once; on a
// per-prompt hook it would run a dozen gap probes to obtain one field.
// RootCommit is the single git call that field actually needs, and its result
// is shared by the away block, the status, the recall and the drain, so one
// prompt spawns that full-history rev-list once. The lookup is bounded
// (boundedRootCommit): a git that does not answer in time drains nothing this
// turn and leaves the recall's tied notes out.
func promptRootLookup(cwd string) rootLookup {
	if cwd == "" {
		return rootLookup{}
	}
	rootSHA, rootErr := boundedRootCommit(cwd)
	return rootLookup{sha: rootSHA, err: rootErr, asked: true}
}

// startPromptTranscripts starts the prompt's transcript step (drainWhileLive)
// beside the rest of the hook, under a deadline promptTranscriptBound after
// start, the binary's start in this hook. It returns the wait: it blocks until
// the step has ended, then writes what the step said to w. A panic in the step ends the
// step alone: it is recovered, named in one line, and the hook goes on to exit
// 0 with its own output, as it does whatever else the step meets.
func startPromptTranscripts(cwd string, looked rootLookup, start time.Time) (wait func(w io.Writer)) {
	var said bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() {
			if r := recover(); r != nil {
				// The fault's type only: its value could quote the text
				// being redacted.
				diagnosticLine(&said, "abcd history: the transcript step stopped on an internal fault (%T); staged transcripts wait for the next prompt, and `abcd history drain` finishes them", r)
			}
		}()
		ctx, cancel := context.WithDeadline(context.Background(), start.Add(promptTranscriptBound))
		defer cancel()
		drainWhileLive(ctx, &said, cwd, looked)
	}()
	return func(w io.Writer) {
		<-done
		_, _ = w.Write(said.Bytes())
	}
}

// drainWhileLive runs one small drain pass from the UserPromptSubmit hook,
// under ctx, and reports it on w.
//
// EVERY output goes to stderr and nothing to stdout — see the call site. A
// failure to drain is never a failure of the prompt: the hook exits 0
// whatever happened here, because a transcript backlog must not be able to
// wedge a session.
//
// It runs whenever the repository has a store, staged transcripts or not: a
// pass with nothing staged costs a listing and the sweep of parts whose staged
// file is gone, and builds no scanner.
func drainWhileLive(ctx context.Context, w io.Writer, cwd string, looked rootLookup) {
	if cwd == "" || !looked.asked {
		return
	}
	if looked.err != nil {
		// git did not answer, in time or at all: nothing is drained this
		// turn, and the staged transcripts wait for the next one.
		diagnosticLine(w, "abcd history: this repository's root commit: %s; draining no staged transcripts this turn",
			fsutil.RedactHome(looked.err.Error()))
		return
	}
	rootSHA := looked.sha
	if rootSHA == "" {
		return // not a git repo with commits: nothing here has a store
	}
	dr, err := drainStaged(ctx, captureRoot(cwd), rootSHA, livePromptDrainBudget)
	if err != nil {
		fmt.Fprintf(w,
			"abcd history: could not drain staged transcripts this turn (%s); they hold UNREDACTED text until one succeeds.\n",
			termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		return
	}
	for _, f := range dr.Failed {
		fmt.Fprintln(w, drainFailureNotice(f))
	}
	if dr.Overdue > 0 {
		fmt.Fprintf(w,
			"abcd history: %d staged transcript(s) here are older than %s and still hold UNREDACTED text; run `abcd history drain`.\n",
			dr.Overdue, history.StagedTTL)
	}
	if len(dr.Captured) > 0 {
		fmt.Fprintf(w, "abcd history: redacted and stored %d staged transcript(s) mid-session.\n", len(dr.Captured))
	}
	for _, l := range drainLeftLines(dr, "the prompt's "+promptTranscriptBound.String()+" transcript bound", "the next prompt") {
		fmt.Fprintln(w, l)
	}
	if l := keepFaultLine(dr, true); l != "" {
		fmt.Fprintln(w, l)
	}
	for _, l := range scanGapLines(dr.ScanGap) {
		fmt.Fprintln(w, "abcd history: "+l)
	}
}

// drainLeftLines says what a drain pass under a deadline left part-redacted:
// one line naming each transcript and how much of it is done, and the verb
// that finishes the work outside the hook. Nothing when nothing was left.
func drainLeftLines(dr history.DrainResult, budget, next string) []string {
	if len(dr.Unfinished) == 0 {
		return nil
	}
	var left []string
	for _, u := range dr.Unfinished {
		who := termsafe.Sanitize(u.SessionID)
		if u.AgentID != "" {
			who += " (agent " + termsafe.Sanitize(u.AgentID) + ")"
		}
		left = append(left, fmt.Sprintf("session %s with %s of %s redacted and kept", who, mib(u.Done), mib(u.Total)))
	}
	return []string{fmt.Sprintf(
		"abcd history: %s left %s; %s continues from there, and `abcd history drain` finishes now.",
		budget, strings.Join(left, ", "), next)}
}

// keepFaultLine says, once, that a drain pass could not keep a redacted part
// and finished that transcript in memory; empty when it met no such fault.
// bounded is whether the pass ran under a hook's bound, which it then went
// past when it had to, since a later pass could have used none of it; the
// drain verb has no bound, so its line names none.
func keepFaultLine(dr history.DrainResult, bounded bool) string {
	if dr.KeepFault == "" {
		return ""
	}
	tail := "; a drain a hook stops could not continue it later."
	if bounded {
		tail = ", past the bound when it had to be, since a later pass could not continue it."
	}
	return fmt.Sprintf(
		"abcd history: a redacted transcript part could not be kept (%s); the transcript that met it was finished in memory instead%s",
		termsafe.Sanitize(fsutil.RedactHome(dr.KeepFault)), tail)
}

// mib renders a byte count in MiB to one decimal.
func mib(n int64) string {
	return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
}

// drainFailureNotice renders one DrainFailure as the operator-facing sentence,
// shared by the live drain and the session-start one so the two cannot drift.
//
// The permanent and the retryable case say DIFFERENT things because they ask
// for different actions, which is the whole point of separating them
// (iss-2609090722466403). A retryable failure asks the reader to wait or to
// rerun. A permanent one asks them to decide: the transcript will never pass
// redaction, nothing will retry it, and only `abcd history discard` removes the
// raw bytes it is still holding.
func drainFailureNotice(f history.DrainFailure) string {
	who := termsafe.Sanitize(f.SessionID)
	why := termsafe.Sanitize(fsutil.RedactHome(f.Err))
	if f.Permanent && f.Quarantined {
		return fmt.Sprintf(
			"abcd: session %s can NEVER be stored — redaction leaves blocking spans in it (%s). Its raw transcript is quarantined at %s; nothing will retry it. Inspect it, then `abcd history discard` it when you are done: it is unredacted.",
			who, why, termsafe.Sanitize(fsutil.RedactHome(f.QuarantinePath)))
	}
	if f.Permanent {
		return fmt.Sprintf(
			"abcd: session %s can NEVER be stored (%s), and its raw copy could not be quarantined, so it stays staged at %s and every drain will refuse it again. It is unredacted.",
			who, why, termsafe.Sanitize(fsutil.RedactHome(f.Path)))
	}
	return fmt.Sprintf(
		"abcd: session %s ended but could not be stored (%s). Its raw transcript is kept at %s — capture it by hand or delete it; it is unredacted.",
		who, why, termsafe.Sanitize(fsutil.RedactHome(f.Path)))
}

// backlogNotices renders the CROSS-REPOSITORY backlog as session-start notices.
//
// This is the half no per-repo verb can reach (iss-2609090722466403). `abcd
// history staged` answers for the repository the operator is standing in, which
// is by construction a repository being used and therefore drained. The pile
// that grows without bound is in the repository nobody has opened in a
// fortnight, and it was invisible from everywhere.
//
// skipSHA is the current repository, already reported line by line by the drain
// above; repeating it here would say the same backlog twice.
//
// The notice carries counts, sizes and a repository NAME, and no session ids or
// paths from another repository: this text is read inside a session belonging to
// a different repository, and a store that redacts transcripts should not leak
// one repository's session identifiers into another's notices.
func backlogNotices(skipSHA string) []string {
	repos, err := history.SurveyBacklog()
	if err != nil || len(repos) == 0 {
		return nil
	}
	var others int
	var bytesHeld int64
	var overdue, quarantined int
	var oldest time.Time
	var names, orphans []string
	for _, b := range repos {
		if b.RootSHA == skipSHA {
			continue
		}
		// A pile whose checkout is gone is named on its own line with the
		// commands that remove it: the aggregate below tells the reader to
		// open the repository, which for this pile cannot be done
		// (iss-2609091717146700).
		if b.Orphaned {
			orphans = append(orphans, orphanedPileNotice(b))
			continue
		}
		others++
		bytesHeld += b.Total()
		overdue += b.Overdue
		quarantined += b.Quarantined
		if !b.OldestStagedAt.IsZero() && (oldest.IsZero() || b.OldestStagedAt.Before(oldest)) {
			oldest = b.OldestStagedAt
		}
		if b.Name != "" && len(names) < 5 {
			names = append(names, termsafe.Sanitize(b.Name))
		}
	}
	if others == 0 {
		return orphans
	}
	where := ""
	if len(names) > 0 {
		where = " (" + strings.Join(names, ", ")
		if others > len(names) {
			where += fmt.Sprintf(" and %d more", others-len(names))
		}
		where += ")"
	}
	age := ""
	if !oldest.IsZero() {
		age = fmt.Sprintf(" The oldest has been staged since %s.", oldest.Format("2006-01-02"))
	}
	extra := ""
	if overdue > 0 {
		extra += fmt.Sprintf(" %d are past the %s staging limit.", overdue, history.StagedTTL)
	}
	if quarantined > 0 {
		extra += fmt.Sprintf(" %d can never be redacted and are quarantined, awaiting `abcd history discard`.", quarantined)
	}
	return append(orphans, fmt.Sprintf(
		"abcd: %d OTHER repositor(y/ies)%s are holding %s of UNREDACTED transcript text that no session here will ever drain — the drain runs per repository.%s%s Run `abcd history staged --all-repos` to see them.",
		others, where, humanBytes(int(bytesHeld)), age, extra))
}

// readTranscript reads the file named by the Stop payload's transcript_path.
//
// The path is external input, so the read goes through fsutil.ReadGuarded —
// O_NOFOLLOW so a planted symlink is refused rather than followed, O_NONBLOCK
// so a FIFO or device node cannot hang the hook (a hung Stop hook wedges the
// user's session), a regular-file check on the opened descriptor, and a cap+1
// probe so a file that grows past the cap between stat and read is refused
// whole instead of stored silently truncated (iss-347).
func readTranscript(path string) ([]byte, error) {
	raw, err := fsutil.ReadGuarded(path, maxTranscriptBytes)
	if err != nil {
		switch {
		case errors.Is(err, fsutil.ErrNotRegular) || errors.Is(err, syscall.ELOOP):
			return nil, errors.New("the file the transcript path names is not a readable regular file (a symlink or non-regular transcript is refused; the path is not repeated here)")
		case errors.Is(err, fsutil.ErrTooBig):
			return nil, fmt.Errorf("the file the transcript path names is over the %d-byte cap (the path is not repeated here)", maxTranscriptBytes)
		default:
			return nil, fmt.Errorf("cannot read the file the transcript path names (%v; the path is not repeated here)", pathErrorCause(err))
		}
	}
	if len(raw) == 0 {
		return nil, errors.New("the file the transcript path names is empty (the path is not repeated here)")
	}
	return raw, nil
}

// rulesView is the machine-readable envelope for bare `abcd rules`: the kill
// switch plus the active domains.
type rulesView struct {
	Disabled bool                   `json:"disabled"`
	Domains  []rules.ResolvedDomain `json:"domains"`
}

// newRulesCommand builds the `rules` verb — the vendor-neutral front door onto
// internal/core/rules (itd-3). Bare `abcd rules` renders the active rule set;
// a positional DOMAIN scopes to one domain (case-insensitive). Read-only,
// diagnostic — it never mutates and there is no `show` sub-verb (the positional
// argument is the scope, per the bare-command-as-render discipline).
func newRulesCommand(asJSON *bool) *cobra.Command {
	var prompt string
	var fillUsed float64
	var full bool
	cmd := &cobra.Command{
		Use: "rules [domain] [--full]",
		Long: `Render the rule set the modular-rules loader injects: the bundled default
domains, overridden by this machine's ` + abcdhome.Display("rules.json") + ` and then by this repo's
.abcd/rules.json, each layer per field, so the repo wins a field both set.
Either file may be absent. Bare, it renders every active domain; a positional
DOMAIN (case-insensitive) renders that one domain regardless of its state or the
kill switch, so a dormant domain is still inspectable.

At a terminal, bare it counts the domains active and dormant and the overrides
by layer, with a tree of the domains and each one's rule count; with a DOMAIN
it counts that domain's rules and shows each rule's first line. --full prints
the whole listing there instead, every rule's full text, which is what it
prints whenever its output is not a terminal: an agent reads it, and the hook
names this command for the rules it could not send.

Every domain says which layer it came from. A domain an override names — its
rules replaced, its state changed, or a custom domain declared — renders as
"## NAME (user override)" or "## NAME (repo override)" here, in the injected
block and in the hook's diagnostic, and carries "source": "user" or "repo" in
--json; the last layer to name a domain labels it. An untouched bundled domain
renders bare and carries "source": "bundled".

A list an override sets replaces the one it would inherit, so an override can
hold back an entry abcd ships or, in SHELL, one the repository's
.abcd/guard.json only warns about. For the guardrail domains (COMMITTING, LOAD, PII,
SHELL), every such recall keyword, alias or rule that an override's list leaves
out is named on stderr, with the file that set the list, here and on every hook
prompt. To keep an entry, restate it in the list, or leave the field out to
inherit the list.

SHELL is generated from the shell-hazard registry that "abcd guard" enforces
in this repository, the bundled entries and the repository's own
.abcd/guard.json entries alike, recalled by the commands the registry names.
Only part of it is sent as shell work starts: a line saying a guard judges each
command, and the rules of the entries that only warn, since a warned command
still runs. What it refuses, a delete it cannot prove safe included, is
explained at the refusal, and this command lists those rules after the rest; --json carries them as
"checked", with each list's size in "rules_bytes" and "checked_bytes". With the
guard switched off, every rule is steering, more than one turn holds, so a line
saying the guard is off is sent and this command lists the rest. A rule in the
repository's words is marked "(repo)" after its entry id. A guard.json the guard
refuses is named on stderr and left out; SHELL then lists the registry the guard
enforces in its place. A new rule a machine can catch in a shell command goes in
.abcd/guard.json, and any other in .abcd/rules.json.

GRILL is generated from the asking rules every abcd interview follows, every
limit they state (the header chip's width, the options per question, the words
per label, the rows at eighty columns) filled from the one value the question
check in "abcd guard hook" enforces, so the rules and the check cannot state a
limit differently. It recalls on words of asking and choosing, so it lands in
most sessions; a repository silences it with {"GRILL": {"state": "dormant"}} in
its .abcd/rules.json.

--prompt "<text>" shows what that one prompt would bring back to a fresh
session: each rule domain it matches, with the recall words that hit, and
each memory note it recalls from ` + abcdhome.Display("memory.json") + ` and .abcd/memory.json,
and each memory page from .abcd/memory/ and ` + abcdhome.Display("memory") + `/, with its
layer and the recall words that hit. Each comes back in the form the
context bracket and the per-turn budget give it — a domain in full, as its
heading and first rule, or as its heading and the command that renders it,
a note or page in full or as one line — or as not fitting the per-turn
budget, or as too long for any turn even as one line. The budget sits just under
what the host keeps of one hook's output, so a domain that does not fit is sent
short and never cut, and the away block the hook reads first takes its share
of it here too, whole, as a session's first prompt gets it; on the later
prompts the hook sends one line in its place, which leaves the rules more.
The status block it also reads first is not counted, since reading it would
write this checkout's status state. Notes and pages share one ranked order, a
BM25F relevance score that decides which of them fit the budget: each shows
its rank and
score and, under it, every matched term with the fields it was found in
(recall words, title, body) and what it added to the score. It reads
against an empty ledger and writes nothing. On a drive's stage it reads the
rules as the lane's base commit holds them and recalls no notes or pages, as
the hook does there, and says so: the JSON form's stage is true there, so its
empty notes and pages read apart from a prompt that matched none.

--fill <percent-used>, with --prompt, sets how full the context window is,
and so the bracket shown; without it the diagnostic has no session, so the
fill is unknown and it renders the unknown-fill form. The brackets, read as
the share of the window still free, are the loader's one table:

` + bracketHelp() + `

--prompt and a DOMAIN are two forms and are refused together, exit 2, as are
--prompt and --full, and --fill without --prompt or outside 0 to 100.
Read-only.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			byPrompt := cmd.Flags().Changed("prompt")
			if byPrompt && full {
				return refused(2, refusal.UsageFlagConflict, `abcd rules: --prompt shows what one prompt brings back and --full every rule of the set or a domain; give one of them (nothing rendered)`)
			}
			if byPrompt && len(args) == 1 {
				return refused(2, refusal.UsageFlagConflict, `abcd rules: --prompt and a DOMAIN are two forms; run abcd rules <DOMAIN> to render one domain, or abcd rules --prompt "<text>" to see what one prompt brings back (nothing rendered)`)
			}
			var used *float64
			if cmd.Flags().Changed("fill") {
				if !byPrompt {
					return refused(2, refusal.UsageMissingRequiredFlag, `abcd rules: --fill goes with --prompt; run abcd rules --prompt "<text>" --fill <percent-used> (nothing rendered)`)
				}
				if rules.BracketForUsed(fillUsed) == rules.BracketUnknown {
					return refused(2, refusal.UsageInvalidFlagValue, "abcd rules: --fill takes the share of the context window used, from 0 to 100 (nothing rendered)")
				}
				used = &fillUsed
			}
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			root := rulesRoot(cwd, cmd.ErrOrStderr())
			// The rules load at the question limits in force here, as the
			// hook loads them (spc-2610301950037469, approach 9).
			load := rulesWithLimits
			if byPrompt {
				// The preview loads the rules as the hook does: on a drive's
				// stage, as they stood at the lane's base commit.
				load = rulesForHook
			}
			rs, err := load(root, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			// Stderr, never stdout: --json renders one document, and a
			// diagnostic mixed into it would break every parser reading it.
			for _, note := range rs.Notes() {
				diagnosticLine(cmd.ErrOrStderr(), "abcd %s", note)
			}
			if byPrompt {
				v := rulesPrompt(cmd.ErrOrStderr(), rs, root, prompt, used)
				return render(cmd.OutOrStdout(), *asJSON, v, func(w io.Writer) { renderRulesPrompt(w, rs, v) })
			}
			// Scoped: inspect one domain's configured content regardless of its
			// state OR the kill switch — this diagnostic shows what a domain holds,
			// not what would inject right now (bare `abcd rules` reports disabled).
			if len(args) == 1 {
				name := strings.ToUpper(args[0])
				d, ok := rs.Lookup(name)
				if !ok {
					known := slices.Sorted(maps.Keys(rs.Domains))
					return refused(2, refusal.RulesUnknownDomain, "abcd rules: no domain of that name (the name is not repeated here); the domains are "+strings.Join(known, ", "))
				}
				return render(cmd.OutOrStdout(), *asJSON, d, func(w io.Writer) {
					if rulesDrawSummary(w, full) {
						writeSummary(w, rulesDomainSummary(d), false)
						return
					}
					fmt.Fprint(w, wholeLines(summaryFrame(w, false), rules.RenderListing([]rules.ResolvedDomain{d})))
				})
			}
			// Bare: render the full active set.
			active := rs.Active()
			return render(cmd.OutOrStdout(), *asJSON, rulesView{Disabled: rs.Disabled, Domains: active}, func(w io.Writer) {
				if rulesDrawSummary(w, full) {
					var all []rules.ResolvedDomain
					for _, name := range slices.Sorted(maps.Keys(rs.Domains)) {
						d, _ := rs.Lookup(name)
						all = append(all, d)
					}
					killedBy := ""
					if rs.Disabled {
						killedBy = strings.Join(killSwitchFiles(rs), " and ")
					}
					writeSummary(w, rulesSummary(all, killedBy), false)
					return
				}
				if rs.Disabled {
					// The switch is sticky across layers, so name every file
					// that set it: each has to clear it.
					fmt.Fprintf(w, "abcd rules — disabled (kill switch set in %s)\n", wholeField(summaryFrame(w, false), strings.Join(killSwitchFiles(rs), " and ")))
					return
				}
				if out := rules.RenderListing(active); out != "" {
					fmt.Fprint(w, wholeLines(summaryFrame(w, false), out))
					return
				}
				fmt.Fprintln(w, "abcd rules — no active domains")
			})
		},
	}
	cmd.Flags().StringVar(&prompt, "prompt", "", "show what this one prompt would bring back to a fresh session: the domains it matches and the memory notes and pages it recalls")
	cmd.Flags().BoolVar(&full, rulesFullFlag, false, "print every rule's full text, as an agent or a pipe reads it, instead of the summary a terminal shows")
	cmd.Flags().Float64Var(&fillUsed, "fill", 0, "with --prompt, the share of the context window used, 0 to 100, which sets the context bracket shown; without it the fill is unknown")
	return cmd
}

// intentStoreRoot is the shared front-door step for every `intent` verb: the
// checkout whose intent store the verb addresses, resolved from the working
// directory rather than taken to BE it.
//
// Every verb below used to hand os.Getwd() straight to the core, which joins the
// store's relative directory onto whatever it is given and reads or creates the
// tree there. A verb run from a subdirectory then addressed a store that was not
// there, silently in both directions: `abcd intent` reported drafts 0 against a
// checkout holding one, and `abcd intent "<text>"` minted a SECOND store beneath
// the subdirectory and reported success with a repo-relative path that reads
// exactly like the checkout store's. Outside every repository it exited 0 and
// laid the whole intent skeleton in whatever plain directory the caller stood in
// (iss-2609091729516940). A draft filed either way is invisible to every gate,
// to the release cut and to whoever filed it — and its spec can never be closed
// against it, because the reconcile step looks in the checkout.
//
// gitutil.CheckoutRoot owns the resolution and both refusals — the same one the
// capture verbs resolve their ledger through and `decide` its decision store,
// with only the store's noun differing. Refusing is the whole point outside a
// checkout: there is no intent store to address, and laying one where the caller
// stood is the defect rather than a lenient fallback.
//
// Resolving is a QUESTION, not a write, so the bare read-only status board stays
// read-only: nothing here creates a directory, and on a refusal the core is
// never reached at all.
//
// The stray-store note rides the same step, on stderr, exactly as the ledger's
// and the decision store's do: a resolution that silently steps over a store the
// defect already laid would leave those drafts where nothing will ever look
// again. It REPORTS and moves nothing.
func intentStoreRoot(cmd *cobra.Command) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root, err := gitutil.CheckoutRoot(cwd, "the intent store")
	if err != nil {
		return "", refused(2, refusal.IntentOutsideCheckout, "abcd intent: "+err.Error()+" (nothing read, nothing written)")
	}
	for _, note := range strayStoreNotes(cwd, root, intent.IntentsRelDir, "intent store") {
		fmt.Fprintf(cmd.ErrOrStderr(), "abcd intent: %s\n", termsafe.Sanitize(note))
	}
	return root, nil
}

// intentRefusalCode is the code of a refusal the intent core decided: the
// code the core put on the error (refusal.Wrap), such as
// intent/unknown-intent for an id no bucket holds, and otherwise
// intent/invalid-request, the message naming the reason. The code is never
// read from the wording (spc-2610301431108175 approach 1).
func intentRefusalCode(err error) refusal.Code {
	if c := refusal.CodeOf(err); c != refusal.None {
		return c
	}
	return refusal.IntentInvalidRequest
}

// specRefusalCode is intentRefusalCode for `spec close`, whose core is the
// intent store's reconcile: it codes a spec id no folder holds and a ship
// whose intent records no impact, and every other refusal of the close is
// spec/invalid-request.
func specRefusalCode(err error) refusal.Code {
	if c := refusal.CodeOf(err); c != refusal.None {
		return c
	}
	return refusal.SpecInvalidRequest
}

// newIntentCommand builds the `intent` verb — the front door onto
// internal/core/intent (itd-80). Bare `abcd intent` renders the read-only
// lifecycle status board (never mutates); the `plan` and `link` sub-verbs carry
// the mutations. Usage/lookup failures exit 2.
func newIntentCommand(asJSON *bool) *cobra.Command {
	var intentTitle, intentImpact, intentProductionMode string
	intentCmd := &cobra.Command{
		Use: "intent [text]",
		Long: "File a draft intent from quoted text, or show the intent store bare.\n\n" +
			"Bare, abcd intent writes nothing: it counts the intents ready to build and those parked\n" +
			"(drafts not yet planned, planned intents not yet ready), each with its share, any a lane is\n" +
			"building, and the shipped ones with the reviews owed, and names the build of the next intent\n" +
			"up as the command to run. --json carries the buckets, the links and every intent.\n\n" +
			ledgerDecisionRule + ideateRoutingRule,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := intentStoreRoot(cmd)
			if err != nil {
				return err
			}
			if len(args) > 0 {
				if err := refuseSharedMainCheckout(cmd, "abcd intent", repoRoot); err != nil {
					return err
				}
			}
			// Quoted text (no sub-verb) files a new draft — the symmetric create path
			// (itd-46). Bare invocation stays read-only status + help (never mutates).
			if len(args) > 0 {
				// Guard: a subcommand call (e.g. `intent lnk itd-5`) must not be
				// swallowed as draft text and filed. Mirrors the capture guard
				// (unrecognized-input-never-writes, iss-29); genuine prose still files.
				// A far miss names no sub-verb, so the refusal lists them all rather
				// than filing the words as a draft title (iss-2609091647589392).
				if instead, ok := removedSubverbs["intent"][args[0]]; ok {
					return refused(2, refusal.UsageUnknownCommand, fmt.Sprintf(
						"unknown intent subcommand (the first argument, not repeated here); %s (nothing created)", instead))
				}
				if hint := recordReadHint("intent", args); hint != "" {
					return refused(2, refusal.UsageUnknownCommand, fmt.Sprintf(
						"unknown intent subcommand (the first argument, not repeated here); %s (nothing created)", hint))
				}
				if sug, refuse := unrecognizedSubverb(cmd, args); refuse {
					if sug == "" {
						return refused(2, refusal.UsageUnknownCommand, fmt.Sprintf(
							"unknown intent subcommand (the first argument, not repeated here); the sub-verbs are: %s (nothing created — reword the text if you meant to file a draft)",
							strings.Join(subverbNames(cmd), ", ")))
					}
					return refused(2, refusal.UsageUnknownCommand, fmt.Sprintf(
						"unknown intent subcommand (the first argument, not repeated here); did you mean %q? (nothing created — reword the text if you meant to file a draft)",
						sug))
				}
				// Guard: a lone bare word near NO sub-verb fell through the
				// did-you-mean above and was filed as a draft title
				// (iss-2608221328552172). A one-word positional is a sub-verb by
				// shape; only prose is a draft title.
				if loneBareToken(args) {
					if args[0] == "" {
						return refused(2, refusal.UsageMissingArgument, "abcd intent: the draft title is empty (nothing created)")
					}
					return refused(2, refusal.UsageUnknownCommand, "unknown intent subcommand (the first argument, not repeated here; nothing created — a lone word is read as a sub-verb, never as a draft title; a draft title must contain a space, so write the whole sentence)")
				}
				// Changed, not the value: `--title ""` is a title the user gave and
				// the core refuses it, where an unset flag leaves the H1 derived.
				return createIntentFromText(cmd, repoRoot, strings.Join(args, " "), intent.TextOptions{
					Title: intentTitle, TitleSet: cmd.Flags().Changed("title"),
					Impact: intentImpact, ProductionMode: intentProductionMode,
				}, *asJSON)
			}
			v, err := intent.Status(repoRoot)
			if err != nil {
				return err
			}
			// The text is a summary (intent_summary.go): ready and parked by the
			// board's own readiness read, shipped with the reviews owed (bare
			// `abcd intent audit`'s owed total, read by the same reader). The
			// links and every listing are --json's.
			return render(cmd.OutOrStdout(), *asJSON, v, func(w io.Writer) {
				writeSummary(w, intentSummary(v, boardStatus(repoRoot, cmd.ErrOrStderr())), false)
			})
		},
	}
	// --impact stamps an optional product judgement onto the seeded draft. It is
	// optional (a draft is "not judged yet"), but when set it is validated and
	// travels unchanged to shipped/, where intent_impact_valid requires it — so the
	// tool's own create->plan->ship path can produce a record that clears the gate.
	enumFlag(intentCmd.Flags(), &intentImpact, "impact", "", "stamp the draft's product impact: ", changelog.IntentImpactNames(), " (optional)")
	// --title replaces the H1 the create derives from the text's first sentence.
	// The text itself always seeds the Press Release; the title is only the
	// heading over it, held to the same bar as the text (non-empty, one line,
	// redacted).
	intentCmd.Flags().StringVar(&intentTitle, "title", "", "the draft's H1 title (default: the first sentence of the text, cut on a word boundary at 60 characters)")
	// --production-mode is a CLOSED CHOICE, refused outright outside the
	// vocabulary — the same shape as --impact and --severity, both of which
	// already stamp machine-read enums. There is no flag for `origin`: it is
	// derived from which command ran (itd-178).
	productionModeFlag(intentCmd.Flags(), &intentProductionMode, productionModeLead, productionModeTail)

	// plan <itd-N> — mint the spec, write both link sides, move drafts -> planned.
	// plan <itd-A> <itd-B> … --bundle <name> — the bundle command (itd-34): one
	// shared spec for every member, all moved together.
	var planProductionMode, planImpact, planBundle, planTarget string
	planCmd := &cobra.Command{
		Use:  "plan <itd-N> [<itd-N>…] [--bundle <name>] [--target <vX.Y.Z|next>]",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// The bundle's name is the planner's to give: the plugin page asks for
			// it, and this door refuses its absence rather than inventing one.
			if len(args) > 1 && planBundle == "" {
				return refused(2, refusal.UsageMissingRequiredFlag, "abcd intent plan: several intents are planned as one bundle, and --bundle <name> names it; re-run with --bundle (nothing moved)")
			}
			if len(args) == 1 && planBundle != "" {
				return refused(2, refusal.UsageFlagConflict, "abcd intent plan: --bundle names a bundle of two or more intents; plan one intent without it (nothing moved)")
			}
			// A target is one intent's promise, not a bundle's: each member is
			// targeted on its own once planned (itd-2609212103572513).
			if len(args) > 1 && planTarget != "" {
				return refused(2, refusal.UsageFlagConflict, "abcd intent plan: --target names the release one intent must land by; plan the bundle without it, then target each member with `abcd intent target <itd-N> <version>` (nothing moved)")
			}
			repoRoot, err := intentStoreRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd intent plan", repoRoot); err != nil {
				return err
			}
			// The mode belongs to the SPEC this mints; the intent's own stamp was
			// written when its draft was created and is never rewritten.
			mode, err := resolveProductionMode(repoRoot, planProductionMode, refusal.IntentInvalidRequest)
			if err != nil {
				return err
			}
			if len(args) > 1 {
				return planIntentBundle(cmd, repoRoot, args, intent.BundleOptions{Bundle: planBundle, ProductionMode: mode, Impact: planImpact}, *asJSON)
			}
			// The impact belongs to the INTENT: plan is the verb that runs when the
			// planning interview settles the judgement, so it is where a draft filed
			// without one gets it (iss-2609170726457256). The core validates it at
			// the create path's bar and refuses a value that disagrees with what the
			// record already carries, before anything moves.
			res, err := intent.Plan(repoRoot, args[0], intent.PlanOptions{ProductionMode: mode, Impact: planImpact, Target: planTarget})
			if err != nil {
				return exitWith(2, intentRefusalCode(err), "abcd intent plan: "+err.Error())
			}
			emitRelinkError(cmd.ErrOrStderr(), "intent plan", res.RelinkError, "record-lint's links_resolve names each link left behind")
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				if res.StampOnly {
					// The identity step alone, over a record already planned: say what
					// was done and nothing more, so the line cannot read as a move.
					fmt.Fprintf(w, "abcd intent plan — %s already planned; stamped in place\n", res.Intent.ID)
				} else if res.LinkedInPlace {
					// A planned record that had no spec: minted and linked, no move
					// (iss-2609211738504433).
					fmt.Fprintf(w, "abcd intent plan — %s already planned; linked %s in place\n", res.Intent.ID, res.Spec.ID)
				} else {
					fmt.Fprintf(w, "abcd intent plan — %s drafts -> planned, linked %s\n", res.Intent.ID, res.Spec.ID)
				}
				fmt.Fprintf(w, "  intent: %s\n", termsafe.Sanitize(res.Intent.Path))
				if res.Spec.Path != "" {
					fmt.Fprintf(w, "  spec:   %s\n", termsafe.Sanitize(res.Spec.Path))
				}
				if res.ConditionsStamped > 0 {
					fmt.Fprintf(w, "  scope-condition identities stamped: %d\n", res.ConditionsStamped)
				}
				if res.ImpactStamped != "" {
					fmt.Fprintf(w, "  impact stamped: %s\n", res.ImpactStamped)
				}
				if res.TargetStamped != "" {
					fmt.Fprintf(w, "  target stamped: %s\n", res.TargetStamped)
				}
				emitRelinked(w, res.Relinked)
			})
		},
	}
	productionModeFlag(planCmd.Flags(), &planProductionMode, productionModeLead, productionModeTail)
	// --impact on plan is the same closed choice the create path and `spec close`
	// carry, taken at the moment the judgement is actually made.
	enumFlag(planCmd.Flags(), &planImpact, "impact", "", "stamp the intent's product impact: ", changelog.IntentImpactNames(),
		" (optional; refused when it disagrees with one already recorded)")
	planCmd.Flags().StringVar(&planBundle, "bundle", "", "the name of the bundle several intents are planned as: kebab-case, required with two or more intents and refused with one")
	planCmd.Flags().StringVar(&planTarget, "target", "", "the release the planned intent must land by: vX.Y.Z or next, written as target_release (optional; one intent only)")
	intentCmd.AddCommand(planCmd)
	intentCmd.AddCommand(newIntentReclassifyCommand(asJSON))

	// ready <itd-N> — the read-only implement-readiness gate. Exit codes are the
	// machine seam an autonomous run gates on: 0 ready, 1 not ready (the rendered
	// report is the output, empty message — the embark-conflicts precedent), 2
	// structural fault.
	//
	// --grounds is wired here as TWO calls rather than as a parameter of the gate:
	// intent.Ready is documented and tested as a reporter that never mutates the
	// store, and that contract is worth more than flag placement (spc-57). So the
	// flag records first through intent.RecordGrounds and then reports through the
	// unchanged Ready. A failed write is a STRUCTURAL fault (exit 2), never the
	// gate's own exit 1: a caller that maps 1 to SKIP must not read a lost write
	// as a skipped item.
	var readyGrounds string
	readyCmd := &cobra.Command{
		Use:  "ready <itd-N> [--grounds \"" + grounds.UsageSpelling() + ": <conjecture>\"]",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := intentStoreRoot(cmd)
			if err != nil {
				return err
			}
			if strings.TrimSpace(readyGrounds) != "" {
				if err := refuseSharedMainCheckout(cmd, "abcd intent ready", repoRoot); err != nil {
					return err
				}
			}
			var recorded *intent.GroundsResult
			if strings.TrimSpace(readyGrounds) != "" {
				g, perr := grounds.Parse(readyGrounds)
				if perr != nil {
					return refused(2, refusal.IntentInsufficientGrounds, "abcd intent ready: "+perr.Error()+" (nothing recorded)")
				}
				rec, rerr := intent.RecordGrounds(repoRoot, args[0], g)
				if rerr != nil {
					return exitWith(2, intentRefusalCode(rerr), "abcd intent ready: "+rerr.Error())
				}
				recorded = &rec
				// The receipt is emitted HERE, before the gate is consulted. A
				// structural fault in the gate exits 2 carrying no result at all, and
				// a caller who never learns the write happened retries and appends a
				// second entry to a record that is append-only by design
				// (iss-2608300930057882). In --json the receipt goes to stderr, so
				// stdout stays a single machine payload and the news still survives a
				// fault that emits no envelope.
				emitGroundsReceipt(cmd, *asJSON, rec)
			}
			// The gate plus the build's open-questions check, so READY means the
			// build will not refuse the record for a question it still asks
			// (iss-2610101610446956).
			res, err := intent.ReadyWithQuestions(repoRoot, args[0])
			if err != nil {
				return exitWith(2, intentRefusalCode(err), "abcd intent ready: "+err.Error())
			}
			// With the flag, the payload is an envelope carrying BOTH halves: the
			// write the flag performed and the report the verb makes. Without it the
			// payload is the readiness result unchanged, so no existing consumer's
			// shape moves under it.
			var payload any = res
			if recorded != nil {
				payload = readyGroundsEnvelope{Grounds: recorded, Ready: res}
			}
			if rerr := render(cmd.OutOrStdout(), *asJSON, payload, func(w io.Writer) {
				verdict := "READY"
				if !res.Ready {
					verdict = "NOT READY"
				}
				fmt.Fprintf(w, "abcd intent ready — %s %s (%s)\n", termsafe.Sanitize(res.IntentID), verdict, termsafe.Sanitize(res.Bucket))
				for _, c := range res.Checks {
					mark := "[ ok ]"
					if !c.OK {
						mark = "[fail]"
						if c.Advisory {
							// Reported, not gating: the verdict above does not
							// rest on this row.
							mark = "[warn]"
						}
					}
					// Detail/remedy interpolate frontmatter values, not charset-validated.
					fmt.Fprintf(w, "  %s %s: %s\n", mark, c.Name, termsafe.Sanitize(c.Detail))
					if c.Remedy != "" {
						fmt.Fprintf(w, "         remedy: %s\n", termsafe.Sanitize(c.Remedy))
					}
				}
				// The scope conditions with their stamped identities: what a later
				// fidelity disposition attaches to, shown so a human reading the
				// report sees the same claims the machine seam carries.
				for _, cond := range res.Conditions {
					id := cond.ID
					if id == "" {
						id = "unstamped"
					}
					// The condition's prose is a human's, not a validated charset.
					fmt.Fprintf(w, "  cond %d [%s] %s\n", cond.Ordinal, termsafe.Sanitize(id), termsafe.Sanitize(cond.Text))
				}
			}); rerr != nil {
				return rerr
			}
			if !res.Ready {
				return exitWith(1, refusal.None, "")
			}
			return nil
		},
	}
	readyCmd.Flags().StringVar(&readyGrounds, "grounds", "",
		"record the conjecture behind this gate decision: \""+grounds.UsageSpelling()+": <what is expected, and what would show it wrong>\"")
	intentCmd.AddCommand(readyCmd)

	// link <itd-N> <spc-N> — retroactively set spec_id on a planned intent.
	intentCmd.AddCommand(&cobra.Command{
		Use:  "link <itd-N> <spc-N>",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := intentStoreRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd intent link", repoRoot); err != nil {
				return err
			}
			res, err := intent.Link(repoRoot, args[0], args[1])
			if err != nil {
				return exitWith(2, intentRefusalCode(err), "abcd intent link: "+err.Error())
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				fmt.Fprintf(w, "abcd intent link — %s -> %s\n  intent: %s\n", res.Intent.ID, res.Spec.ID, termsafe.Sanitize(res.Intent.Path))
			})
		},
	})

	// edge <itd-N> — add or remove an intent's blocked_by and builds_on edges
	// (iss-2610040758579292), the intent store's counterpart of `capture
	// link`: the build's blocked check reads blocked_by, and no verb wrote it.
	var edgeBlockedBy, edgeUnblock, edgeBuildsOn, edgeDropBuildsOn string
	edgeCmd := &cobra.Command{
		Use:  "edge <itd-N> [--blocked-by <itd-M,...>] [--unblock <itd-M,...>] [--builds-on <itd-M,...>] [--drop-builds-on <itd-M,...>]",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := intentStoreRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd intent edge", repoRoot); err != nil {
				return err
			}
			res, err := intent.Edge(repoRoot, intent.EdgeRequest{
				ID:        args[0],
				BlockedBy: splitIDList(edgeBlockedBy), Unblock: splitIDList(edgeUnblock),
				BuildsOn: splitIDList(edgeBuildsOn), DropBuildsOn: splitIDList(edgeDropBuildsOn),
			})
			if err != nil {
				return exitWith(2, intentRefusalCode(err), "abcd intent edge: "+err.Error())
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				fmt.Fprintf(w, "abcd intent edge — %s  blocked_by: [%s]  builds_on: [%s]\n",
					res.IntentID, termsafe.Sanitize(strings.Join(res.BlockedBy, ", ")), termsafe.Sanitize(strings.Join(res.BuildsOn, ", ")))
				fmt.Fprintf(w, "  intent: %s\n", termsafe.Sanitize(res.Path))
			})
		},
	}
	edgeCmd.Flags().StringVar(&edgeBlockedBy, "blocked-by", "", "append: comma-separated itd-N ids this intent cannot ship before; each must exist in the intent store")
	edgeCmd.Flags().StringVar(&edgeUnblock, "unblock", "", "remove: comma-separated itd-N ids to drop from blocked_by; each must currently be in the list")
	edgeCmd.Flags().StringVar(&edgeBuildsOn, "builds-on", "", "append: comma-separated itd-N ids this intent builds on; each must exist in the intent store")
	edgeCmd.Flags().StringVar(&edgeDropBuildsOn, "drop-builds-on", "", "remove: comma-separated itd-N ids to drop from builds_on; each must currently be in the list")
	intentCmd.AddCommand(edgeCmd)

	// hold <itd-N> --reason "<text>" / unhold <itd-N> — the hold is a
	// frontmatter STATE the plan verb refuses on, written and lifted only here
	// (iss-2609200830076665). The reason is validated at this door as well as in
	// the core, so an empty one is refused before the store is even loaded.
	var holdReason string
	holdCmd := &cobra.Command{
		Use:  "hold <itd-N> --reason \"<text>\"",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := intentStoreRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd intent hold", repoRoot); err != nil {
				return err
			}
			if strings.TrimSpace(holdReason) == "" {
				return refused(2, refusal.UsageMissingRequiredFlag, "abcd intent hold: --reason is required — a hold with no reason is a state nobody can lift on its merits (nothing written)")
			}
			res, err := intent.Hold(repoRoot, args[0], holdReason)
			if err != nil {
				return exitWith(2, intentRefusalCode(err), "abcd intent hold: "+err.Error())
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				// The reason is the operator's prose and the path is a filename
				// tail, neither charset-validated.
				fmt.Fprintf(w, "abcd intent hold — %s held (%s): %s\n", res.IntentID, termsafe.Sanitize(res.Bucket), termsafe.Sanitize(res.Reason))
				fmt.Fprintf(w, "  intent: %s\n", termsafe.Sanitize(res.Path))
				emitRedactionNote(w, res.Redacted, "")
			})
		},
	}
	holdCmd.Flags().StringVar(&holdReason, "reason", "", "why the record is held: one line, required; redacted before it is written")
	intentCmd.AddCommand(holdCmd)

	intentCmd.AddCommand(&cobra.Command{
		Use:  "unhold <itd-N>",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := intentStoreRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd intent unhold", repoRoot); err != nil {
				return err
			}
			res, err := intent.Unhold(repoRoot, args[0])
			if err != nil {
				return exitWith(2, intentRefusalCode(err), "abcd intent unhold: "+err.Error())
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				fmt.Fprintf(w, "abcd intent unhold — %s lifted (%s); the hold was: %s\n", res.IntentID, termsafe.Sanitize(res.Bucket), termsafe.Sanitize(res.Reason))
				fmt.Fprintf(w, "  intent: %s\n", termsafe.Sanitize(res.Path))
			})
		},
	})

	// target <itd-N> <version> — the release a planned intent must land by
	// (itd-2609212103572513): reported by the preview and the cut, never
	// refused on.
	intentCmd.AddCommand(&cobra.Command{
		Use:  "target <itd-N> <vX.Y.Z|next>",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := intentStoreRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd intent target", repoRoot); err != nil {
				return err
			}
			res, err := intent.Target(repoRoot, args[0], args[1])
			if err != nil {
				return exitWith(2, intentRefusalCode(err), "abcd intent target: "+err.Error())
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				switch {
				case !res.Written:
					fmt.Fprintf(w, "abcd intent target — %s already targets %s; nothing written\n", res.IntentID, termsafe.Sanitize(res.Target))
				case res.Previous != "":
					fmt.Fprintf(w, "abcd intent target — %s targets %s (was %s)\n", res.IntentID, termsafe.Sanitize(res.Target), termsafe.Sanitize(res.Previous))
				default:
					fmt.Fprintf(w, "abcd intent target — %s targets %s\n", res.IntentID, termsafe.Sanitize(res.Target))
				}
				fmt.Fprintf(w, "  intent: %s\n", termsafe.Sanitize(res.Path))
			})
		},
	})

	intentCmd.AddCommand(newIntentAuditCommand(asJSON))
	intentCmd.AddCommand(newIntentConditionCommand(asJSON))
	intentCmd.AddCommand(newIntentConsistencyCommand(asJSON))
	intentCmd.AddCommand(newIntentPrepassCommand(asJSON))
	intentCmd.AddCommand(newIntentInterviewCommand(asJSON))
	return intentCmd
}

// closeReviewResults is the close's fidelity-review outcome per shipped
// intent: the one intent of an ordinary close, or each member of a bundle's,
// shaped as the close result routeCloseRequest reads.
func closeReviewResults(res intent.ReconcileResult) []intent.ReconcileResult {
	if len(res.Members) == 0 {
		return []intent.ReconcileResult{res}
	}
	out := make([]intent.ReconcileResult, 0, len(res.Members))
	for _, m := range res.Members {
		out = append(out, intent.ReconcileResult{Intent: m.Intent, ReceiptID: m.ReceiptID, ReceiptStatus: m.ReceiptStatus, AuditEmitError: m.AuditEmitError})
	}
	return out
}

// planIntentBundle runs the bundle command and renders what it did: the shared
// spec and each member's move.
func planIntentBundle(cmd *cobra.Command, repoRoot string, ids []string, opts intent.BundleOptions, asJSON bool) error {
	res, err := intent.PlanBundle(repoRoot, ids, opts)
	if err != nil {
		return exitWith(2, intentRefusalCode(err), "abcd intent plan: "+err.Error())
	}
	emitRelinkError(cmd.ErrOrStderr(), "intent plan", res.RelinkError, "record-lint's links_resolve names each link left behind")
	return render(cmd.OutOrStdout(), asJSON, res, func(w io.Writer) {
		fmt.Fprintf(w, "abcd intent plan — bundle %s: %d intents drafts -> planned, sharing %s\n", res.Bundle, len(res.Members), res.Spec.ID)
		fmt.Fprintf(w, "  spec:   %s\n", termsafe.Sanitize(res.Spec.Path))
		for _, m := range res.Members {
			fmt.Fprintf(w, "  intent: %s\n", termsafe.Sanitize(m.Intent.Path))
			if m.ConditionsStamped > 0 {
				fmt.Fprintf(w, "    scope-condition identities stamped: %d\n", m.ConditionsStamped)
			}
			if m.ImpactStamped != "" {
				fmt.Fprintf(w, "    impact stamped: %s\n", m.ImpactStamped)
			}
		}
		emitRelinked(w, res.Relinked)
	})
}

// newIntentReclassifyCommand builds `abcd intent reclassify` (itd-34): a late
// kind change, or a supersession that writes both directions of the link, in
// one write. Every refusal exits 2 with nothing written.
func newIntentReclassifyCommand(asJSON *bool) *cobra.Command {
	var kind, bundle, by, reason string
	cmd := &cobra.Command{
		Use:  "reclassify <itd-N> --kind <standalone|bundle-member --bundle <name>|superseded --by <itd-M|adr-N> --reason \"<why>\">",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if kind == "" {
				return refused(2, refusal.UsageMissingRequiredFlag, "abcd intent reclassify: --kind is required: standalone, bundle-member (with --bundle) or superseded (with --by and --reason) (nothing written)")
			}
			repoRoot, err := intentStoreRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd intent reclassify", repoRoot); err != nil {
				return err
			}
			res, err := intent.Reclassify(repoRoot, args[0], intent.ReclassifyRequest{Kind: kind, Bundle: bundle, By: by, Reason: reason})
			if err != nil {
				return exitWith(2, intentRefusalCode(err), "abcd intent reclassify: "+err.Error())
			}
			emitRelinkError(cmd.ErrOrStderr(), "intent reclassify", res.RelinkError, "record-lint's links_resolve names each link left behind")
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				fmt.Fprintf(w, "abcd intent reclassify — %s %s -> %s\n", res.IntentID, termsafe.Sanitize(res.FromKind), res.ToKind)
				for _, m := range res.Moved {
					fmt.Fprintf(w, "  moved: %s -> %s\n", termsafe.Sanitize(m.From), termsafe.Sanitize(m.To))
				}
				for _, p := range res.Written {
					fmt.Fprintf(w, "  wrote: %s\n", termsafe.Sanitize(p))
				}
				if res.Survivor != "" {
					fmt.Fprintf(w, "  %s stays a bundle-member; its history records that the bundle now has one member\n", res.Survivor)
				}
				if len(res.OpenSpecs) > 0 {
					fmt.Fprintf(w, "  note: %s still open and naming %s\n", strings.Join(res.OpenSpecs, ", "), res.IntentID)
				}
				emitRedactionNote(w, res.Redacted, "")
				emitRelinked(w, res.Relinked)
			})
		},
	}
	enumFlag(cmd.Flags(), &kind, "kind", "", "the new kind: ", intent.ReclassifyKinds(), " (a discipline is filed, never reclassified into)")
	cmd.Flags().StringVar(&bundle, "bundle", "", "with --kind bundle-member: the bundle to join, one another record already names")
	cmd.Flags().StringVar(&by, "by", "", "with --kind superseded: the successor, an intent (itd-M) or an ADR (adr-N)")
	cmd.Flags().StringVar(&reason, "reason", "", "why, one line, redacted before it is written; required with --kind superseded")
	return cmd
}

// newIntentConditionCommand builds `abcd intent condition`, the second writer
// into the scope-condition disposition surface (spc-2609020626046252). With one
// operand it renders every condition the intent carries with its standing
// disposition and the block it came from, and writes nothing; with a condition
// id it writes one dated disposition block, joined to the reading item or the
// shipped intent that occasioned it. Both forms are front doors onto
// internal/core/intent; every refusal exits 2 with nothing written.
func newIntentConditionCommand(asJSON *bool) *cobra.Command {
	var disposition, occasionedBy, groundsText, narrowing string
	cmd := &cobra.Command{
		Use:   "condition <itd-N> [<cond-id> --disposition <survived|narrowed|falsified|untested> --occasioned-by <rdi-N|itd-N> --grounds \"<why>\" [--narrowing \"<what now holds>\"]]",
		Short: "Read a shipped intent's scope-condition standing, or disposition one condition from a reading item or a delivered intent",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := intentStoreRoot(cmd)
			if err != nil {
				return err
			}
			if len(args) > 1 {
				if err := refuseSharedMainCheckout(cmd, "abcd intent condition", repoRoot); err != nil {
					return err
				}
			}
			if len(args) == 1 {
				for _, f := range []string{"disposition", "occasioned-by", "grounds", "narrowing"} {
					if cmd.Flags().Changed(f) {
						return refused(2, refusal.UsageMissingArgument, fmt.Sprintf("abcd intent condition: --%s writes a disposition and needs the condition id: `abcd intent condition <itd-N> <cond-id> ...` (nothing written)", f))
					}
				}
				v, err := intent.ConditionStanding(repoRoot, args[0])
				if err != nil {
					return exitWith(2, intentRefusalCode(err), "abcd intent condition: "+err.Error())
				}
				return render(cmd.OutOrStdout(), *asJSON, v, func(w io.Writer) {
					fmt.Fprintf(w, "abcd intent condition — %s: %d condition(s), %d disposition(s) recorded\n", v.IntentID, len(v.Standing), len(v.Dispositions))
					fmt.Fprintf(w, "  intent: %s\n", termsafe.Sanitize(v.Path))
					renderConditionStanding(w, v.Standing)
				})
			}
			res, err := intent.DispositionCondition(repoRoot, intent.ConditionRequest{
				IntentID: args[0], ConditionID: args[1], Disposition: disposition,
				Narrowing: narrowing, OccasionedBy: occasionedBy, Grounds: groundsText,
				Date: time.Now().UTC().Format(time.DateOnly),
			})
			if err != nil {
				return exitWith(2, intentRefusalCode(err), "abcd intent condition: "+err.Error())
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				fmt.Fprintf(w, "abcd intent condition — %s on %s: %s, occasioned by %s (%s)\n",
					res.ConditionID, res.IntentID, res.Disposition, res.OccasionedBy, res.Date)
				fmt.Fprintf(w, "  intent: %s\n", termsafe.Sanitize(res.Path))
				renderConditionStanding(w, res.Standing)
				if c := res.OccasionCitation; c != nil {
					fmt.Fprintf(w, "  note: %s cites %s, not %s — reported, not refused: the item is the reading's word and the mark is yours\n",
						c.Occasion, c.Cited, c.Dispositioned)
				}
				emitRedactionNote(w, res.Redacted, "")
			})
		},
	}
	enumFlag(cmd.Flags(), &disposition, "disposition", "", "the condition's disposition: ", condition.Enum, "")
	cmd.Flags().StringVar(&occasionedBy, "occasioned-by", "", "what occasioned it: a reading item (rdi-N) or a shipped intent (itd-N)")
	cmd.Flags().StringVar(&groundsText, "grounds", "", "why: held to the grounds substance floor, redacted before it is written")
	cmd.Flags().StringVar(&narrowing, "narrowing", "", "what now holds: required on narrowed and refused on every other value")
	return cmd
}

// renderConditionStanding writes one line per condition: its standing value and
// the block it came from, or `untested (no block)` for one no block names.
func renderConditionStanding(w io.Writer, standing []intent.StandingEntry) {
	for _, e := range standing {
		if e.Source == "" {
			fmt.Fprintf(w, "  %s — %s (no block)\n", e.ConditionID, e.Disposition)
			continue
		}
		from := e.Source
		if e.Date != "" {
			from += ", " + e.Date
		}
		fmt.Fprintf(w, "  %s — %s (from %s)\n", e.ConditionID, e.Disposition, termsafe.Sanitize(from))
	}
}

// ledgerDecisionRule is the one-line capture-vs-intent decision rule shown in
// both ledgers' help (itd-46 AC5), so a user knows which ledger to reach for.
// The bare forms draw state alone (Design labs, CLI output, rule 16), so the
// rule sits in the help each one's --help prints. It stays host-agnostic
// (binary command forms, no plugin/tool names).
const ledgerDecisionRule = "which ledger? half-formed observation, question, or nitpick -> `abcd capture \"…\" --remedy \"…\"`; a user-facing change you want to ship -> `abcd intent \"…\"`\n"

// ideateRoutingRule sits beside the ledger rule and names the optional third
// route: a big, unproven idea can go through the admission gauntlet first
// (itd-104 AC1).
//
// It is a POINTER, and the wording is load-bearing. Ideate is never a
// precondition for capture or intent, so this line offers a route and never
// implies one is missed — no "should", no "first", no warning when it is skipped.
// The one line of capture friction the ledgers promise stays one line.
const ideateRoutingRule = "a big, unproven idea? `abcd ideate` runs the optional admission gauntlet and records the verdict either way\n"

// resolveProductionMode turns the --production-mode flag into the value a MINT
// path stamps: the operator's declared choice, or the repo's own declared
// default (provenance.DeclaredMode: .abcd/config/provenance.json, else the
// legacy identity pin's member), which is hand-written when neither declares
// one.
//
// The value is validated HERE as well as in the core, because a surface refusal
// costs nothing and names the closed set before any id is minted — and because
// "the operator supplies a closed choice, never free text" is the property
// itd-178 rests on, which belongs at the door the operator types at.
//
// It is deliberately NOT used by the ledger transitions: a resolve or wontfix
// that declares no mode must leave the record's existing stamp alone, and
// defaulting there would silently overwrite it.
func resolveProductionMode(repoRoot, flag string, ref refusal.Code) (string, error) {
	if flag != "" {
		m, err := provenance.ParseMode(flag)
		if err != nil {
			return "", refused(2, refusal.UsageInvalidFlagValue, "abcd: "+err.Error()+" (nothing written)")
		}
		return string(m), nil
	}
	m, err := provenance.DeclaredMode(repoRoot)
	if err != nil {
		return "", exitWith(2, ref, "abcd: "+err.Error()+" (nothing written)")
	}
	return string(m), nil
}

// productionModeFlag declares a --production-mode flag on fs, its help lead,
// the closed set provenance.ParseMode reads, then tail, so every verb carrying
// the flag shows one help composed from the vocabulary. A minting verb's tail
// names the default; a restamping verb's says an absent flag leaves the stamp
// alone.
func productionModeFlag(fs *pflag.FlagSet, p *string, lead, tail string) {
	enumFlag(fs, p, "production-mode", "", lead, provenance.ModeNames(), tail)
}

// The help of --production-mode around the set: the minting verbs' lead and
// the restamping verbs' lead and tail.
const (
	productionModeLead = "how this record's text was produced: "
	restampModeLead    = "restamp how this record's text was produced: "
	restampModeTail    = " (default: leave the record's existing stamp alone; refused on a record that predates disclosure)"
)

// productionModeTail is the minting verbs' tail, naming the default.
var productionModeTail = " (default: the repo's declared mode, else " + string(provenance.DefaultMode) + ")"

// createIntentFromText is the quoted-text create path behind
// `abcd intent "<text>"`: it files a new draft via intent.CreateFromText and
// renders the created record. The engine refuses empty/whitespace text and
// mints the id under the store lock, so this surface stays a thin marshaller.
func createIntentFromText(cmd *cobra.Command, repoRoot, text string, opts intent.TextOptions, asJSON bool) error {
	mode, err := resolveProductionMode(repoRoot, opts.ProductionMode, refusal.IntentInvalidRequest)
	if err != nil {
		return err
	}
	opts.ProductionMode = mode
	// The filing-time match (itd-2609212137116617): the ledger gathers the
	// candidates, the create runs the match under its mint lock.
	var m *intent.Matcher
	cfg, refused := resolveMatch(cmd.ErrOrStderr(), "intent", repoRoot)
	if cfg != nil {
		m = &intent.Matcher{Threshold: cfg.Threshold, Candidates: func() ([]match.Candidate, error) {
			return capture.MatchCandidates(repoRoot, *cfg)
		}}
	}
	it, err := intent.CreateFromTextMatched(repoRoot, text, opts, m)
	if err != nil {
		return exitWith(2, intentRefusalCode(err), "abcd intent: "+err.Error())
	}
	if it.Match == nil {
		it.Match = refused
	}
	return render(cmd.OutOrStdout(), asJSON, it, func(w io.Writer) {
		fmt.Fprintf(w, "created %s (%s) — %s\n", it.ID, it.Bucket, termsafe.Sanitize(it.Path))
		emitRedactionNote(w, it.Redacted, "")
		renderMatch(w, it.Match)
	})
}

// newIntentAuditCommand builds `abcd intent audit`: `ingest --verdict-json`
// applies a host-produced intent-audit verdict to the shipped intent's Audit
// Notes (fail-closed: ingested | dead_letter | noop; a re-ingest that renders
// differently replaces the ingested verdict); `audit <itd-N>` re-emits the OWED
// stub + ephemeral request for a shipped intent; bare `audit` is the read-only
// listing of the owed fidelity reviews (itd-2609150819445595).
func newIntentAuditCommand(asJSON *bool) *cobra.Command {
	var issueDrift, strict, owed bool
	var maxOwed int
	var auditRoute, ingestRoute *routeFlag
	auditCmd := &cobra.Command{
		Use:  "audit [<itd-N>] | audit --owed [--max <n>] | audit --issue-drift [--strict]",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if owed {
				switch {
				case issueDrift:
					return refused(2, refusal.UsageFlagConflict, "abcd intent audit --owed: the drain and --issue-drift are separate passes; run one at a time")
				case strict:
					return refused(2, refusal.UsageFlagConflict, "abcd intent audit: --strict applies to --issue-drift only")
				case len(args) > 0:
					return refused(2, refusal.UsageExtraArgument, "abcd intent audit --owed: the drain walks the whole owed set and takes no <itd-N>; "+
						"`abcd intent audit "+args[0]+"` emits that one intent's request")
				}
				return runOwedDrain(cmd, *asJSON, maxOwed, auditRoute)
			}
			if cmd.Flags().Changed("max") {
				return refused(2, refusal.UsageFlagConflict, "abcd intent audit: --max applies to --owed only (it caps the drain queue)")
			}
			if issueDrift {
				if len(args) > 0 {
					return refused(2, refusal.UsageExtraArgument, "abcd intent audit --issue-drift: the drift check walks the whole corpus and takes no <itd-N>")
				}
				if _, err := auditRoute.resolve(cmd, "abcd intent audit --issue-drift", ""); err != nil {
					return err
				}
				return runIssueDrift(cmd, *asJSON, strict)
			}
			if strict {
				return refused(2, refusal.UsageFlagConflict, "abcd intent audit: --strict applies to --issue-drift only")
			}
			if len(args) == 0 {
				// The listing is read-only and dispatches no agent: a --route is refused.
				if _, err := auditRoute.resolve(cmd, "abcd intent audit", ""); err != nil {
					return err
				}
				return runOwedReviews(cmd, *asJSON)
			}
			repoRoot, err := intentStoreRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd intent audit", repoRoot); err != nil {
				return err
			}
			route, err := auditRoute.resolve(cmd, "abcd intent audit", auditAgent)
			if err != nil {
				return err
			}
			// No provider is sent the audit of one intent, so a route to one
			// is refused before anything is written.
			if err := refuseAuditOnProvider("abcd intent audit", route); err != nil {
				return err
			}
			res, err := intent.ReEmitAuditWith(repoRoot, args[0],
				intent.AuditEmitOptions{RoutingSection: oracle.RenderRequestSection(route.Request())})
			if err != nil {
				return peerHeldRefusal(repoRoot, "abcd intent audit: ", args[0], refusal.IntentHeldByPeer,
					exitWith(2, intentRefusalCode(err), "abcd intent audit: "+fsutil.RedactHome(err.Error())))
			}
			// Only a receipt still owed has a request for the host to act on; a
			// terminal one is reported as it stands, with no request block.
			if res.Status != "owed" && res.Status != "already_owed" && res.Status != "check_owed" {
				route = nil
			}
			return render(cmd.OutOrStdout(), *asJSON, withRequest(res, route), func(w io.Writer) {
				fmt.Fprintf(w, "abcd intent audit — %s %s (receipt %s)\n", res.IntentID, res.Status, res.ReceiptID)
				// The status is the receipt's state and the request line is the
				// act: an owed receipt's request is rewritten on every re-emit,
				// and a terminal one's is not written at all (iss-2609190337598356).
				switch {
				case !res.RequestWritten:
					fmt.Fprintf(w, "  no request written: the review is %s\n",
						strings.ReplaceAll(strings.TrimPrefix(res.Status, "already_"), "_", "-"))
				case res.Status == "already_owed":
					fmt.Fprintf(w, "  request rewritten: %s\n", res.RequestPath)
				case res.Status == "check_owed":
					// An ingested verdict that left a check owed (ruling DQ1c)
					// is re-run from the same receipt.
					fmt.Fprintf(w, "  request rewritten for the re-run the audit-owed flag asks for: %s\n", res.RequestPath)
				default:
					fmt.Fprintf(w, "  request: %s\n", res.RequestPath)
				}
				renderRequestLine(w, route)
			})
		},
	}
	auditRoute = addRouteFlag(auditCmd, auditAgent)

	var verdictJSON string
	var ingestDryRun bool
	ingestCmd := &cobra.Command{
		Use:  "ingest --verdict-json <path> [--dry-run]",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			repoRoot, err := intentStoreRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd intent audit ingest", repoRoot); err != nil {
				return err
			}
			if verdictJSON == "" {
				return refused(2, refusal.UsageMissingRequiredFlag, "abcd intent audit ingest: --verdict-json <path> is required")
			}
			route, err := ingestRoute.resolve(cmd, "abcd intent audit ingest", auditAgent)
			if err != nil {
				return err
			}
			// A verdict is never recorded under a provider's name: no provider is
			// sent this audit, so the host's own says so with --route.
			if why := auditProviderReason(route); why != "" {
				return &exitError{Code: 2, Msg: "abcd intent audit ingest: " + why + ", so a verdict is refused on that route: pass " +
					auditHostRoute + " to ingest the host auditor's verdict"}
			}
			// Read once: the ingest validates these bytes and the receipt's
			// model_reported is read from them, so the two describe one read.
			payload, err := intent.ReadVerdict(verdictJSON)
			if err != nil {
				return refused(2, refusal.IntentInvalidVerdict, "abcd intent audit ingest: "+err.Error())
			}
			if ingestDryRun {
				plan, err := intent.PlanVerdictIngest(cmd.Context(), repoRoot, payload)
				if err != nil {
					return refused(2, refusal.IntentInvalidVerdict, "abcd intent audit ingest: "+err.Error())
				}
				res := plan.Result
				return renderDryRun(cmd.OutOrStdout(), *asJSON, "abcd intent audit ingest", withReceipt(res, route, payload), plan.Plan, func(w io.Writer) {
					fmt.Fprintf(w, "  would be %s (receipt %s, intent %s)\n", res.Status, res.ReceiptID, res.IntentID)
					if res.Status == "dead_letter" {
						fmt.Fprintf(w, "  DEAD_LETTER: %s\n", res.Reason)
					}
				})
			}
			res, err := intent.IngestVerdictBytes(cmd.Context(), repoRoot, payload)
			if err != nil {
				return ingestRefusal(err)
			}
			return render(cmd.OutOrStdout(), *asJSON, withReceipt(res, route, payload), func(w io.Writer) {
				fmt.Fprintf(w, "abcd intent audit ingest — %s (receipt %s, intent %s)\n", res.Status, res.ReceiptID, res.IntentID)
				switch res.Status {
				case "ingested":
					if res.Replaced {
						fmt.Fprintf(w, "  replaced the verdict already ingested for %s\n", res.ReceiptID)
					}
					fmt.Fprintf(w, "  criteria %d: MET %d · MET_WITH_CONCERNS %d · NOT_MET %d · INCONCLUSIVE %d\n",
						res.Criteria, res.Met, res.MetWithConcern, res.NotMet, res.Inconclusive)
					// Only an intent that records scope conditions has a disposition
					// split to report; a conditionless one has no surface here.
					if res.Conditions > 0 {
						fmt.Fprintf(w, "  scope conditions %d: survived %d · narrowed %d · falsified %d · untested %d\n",
							res.Conditions, res.Survived, res.Narrowed, res.Falsified, res.Untested)
					}
				case "dead_letter":
					fmt.Fprintf(w, "  DEAD_LETTER: %s\n  raw payload: %s\n", res.Reason, res.DeadLetterPath)
					// The quarantine records every scope condition untested; the
					// JSON reports that split, and so does this render.
					if res.Conditions > 0 {
						fmt.Fprintf(w, "  scope conditions %d: untested %d (a quarantined verdict disposes none)\n",
							res.Conditions, res.Untested)
					}
				}
				renderAuditOwed(w, res)
				emitRedactionNote(w, res.Redacted, "")
				// The condition blocks this verdict did not override: its rationale
				// named none of their occasions (spc-2609020626046252). A re-ingest
				// for the same receipt naming one replaces the ingested verdict.
				for _, d := range res.ReadingOccasionedStanding {
					fmt.Fprintf(w, "  still standing: %s — %s (from %s); name %s in the rationale and ingest again to override it\n",
						d.ConditionID, d.Disposition, termsafe.Sanitize(d.Source), d.Occasion)
				}
				renderReceiptLine(w, route, payload)
			})
		},
	}
	ingestCmd.Flags().StringVar(&verdictJSON, "verdict-json", "", "path to the intent-audit verdict JSON, in the shape the Verdict shape section of its review request states")
	ingestCmd.Flags().BoolVar(&ingestDryRun, "dry-run", false, dryRunFlagUsage)
	ingestRoute = addRouteFlag(ingestCmd, auditAgent)
	auditCmd.AddCommand(ingestCmd)
	auditCmd.Flags().BoolVar(&issueDrift, "issue-drift", false,
		"walk the intent store and the issue ledger for promote joins that do not read the same from both ends (related_issues ↔ related_intents); warns on stderr, exits 0")
	auditCmd.Flags().BoolVar(&strict, "strict", false, "with --issue-drift: exit 1 when any finding is reported (the CI mode)")
	auditCmd.Flags().BoolVar(&owed, "owed", false,
		"drain the owed fidelity reviews: list them oldest shipped first and emit the oldest's request; writes (parks an OWED stub in a markerless intent, a committed record, and rewrites its request); runs no reviewer itself, and refuses an auditor routed to a provider")
	auditCmd.Flags().IntVar(&maxOwed, "max", 0, "with --owed: list at most n owed reviews (0: no cap); the summary names how many remain")
	return auditCmd
}

// renderAuditOwed prints what an ingest left owed or cleared (ruling DQ1c):
// the intent stays shipped, the flag names the unmet or undecided criteria,
// and one issue carries the check until a passing re-audit resolves it.
func renderAuditOwed(w io.Writer, res intent.IngestVerdictResult) {
	if len(res.AuditOwed) > 0 {
		fmt.Fprintf(w, "  audit owed: %s — the intent stays shipped and its Audit Notes carry the flag\n",
			strings.Join(res.AuditOwed, " · "))
		switch {
		case res.OwedIssue == "":
			fmt.Fprintln(w, "  no issue carries the check: no ledger is linked to file one")
		case res.OwedIssueLinked:
			fmt.Fprintf(w, "  carried by %s, already open\n", res.OwedIssue)
		default:
			fmt.Fprintf(w, "  captured %s to carry the check; commit it with the record\n", res.OwedIssue)
		}
	}
	if res.FlagCleared != "" {
		fmt.Fprintf(w, "  audit-owed flag cleared: resolved %s\n", res.FlagCleared)
	}
}

// runOwedReviews is bare `abcd intent audit`: the read-only listing of every
// shipped intent's fidelity-review debt, from the intent store's one reader of
// the review marker (itd-2609150819445595). The owed set is OWED plus no marker;
// a dead-lettered review is listed under its own heading with its reason and is
// not counted; an ingested one is listed only when its verdict left a check
// owed (ruling DQ1c), under its own heading. It writes nothing and exits 0,
// and no gate reads it. It names the re-emit command, never the request file:
// the request lives in the gitignored local tier and may have been swept.
func runOwedReviews(cmd *cobra.Command, asJSON bool) error {
	repoRoot, err := intentStoreRoot(cmd)
	if err != nil {
		return err
	}
	l, err := intent.Reviews(repoRoot)
	if err != nil {
		return refused(2, refusal.IntentInvalidRequest, "abcd intent audit: "+err.Error())
	}
	return render(cmd.OutOrStdout(), asJSON, l, func(w io.Writer) {
		fmt.Fprintf(w, "abcd intent audit — fidelity reviews owed %d · dead-lettered %d · ingested %d · hand-audited %d (of %d shipped)\n",
			l.Owed, l.DeadLettered, l.Ingested, l.HandAudited, len(l.Entries))
		fmt.Fprintln(w, "owed:")
		if l.Owed == 0 {
			fmt.Fprintln(w, "  none")
		}
		for _, e := range l.Entries {
			switch {
			case e.State == intent.ReviewOwed:
				fmt.Fprintf(w, "  %s  receipt %s — re-emit: %s\n", e.IntentID, e.ReceiptID, e.ReEmit)
			case e.State == intent.ReviewNone:
				fmt.Fprintf(w, "  %s  no receipt (one is minted on re-emit) — re-emit: %s\n", e.IntentID, e.ReEmit)
			}
		}
		if l.AuditOwed > 0 {
			// Ruling DQ1c: an ingested verdict that failed or could not
			// decide a criterion leaves a check owed, carried by an issue.
			fmt.Fprintln(w, "audit owed (reviewed, flagged; not counted as owed):")
			for _, e := range l.Entries {
				if !e.AuditOwed {
					continue
				}
				carried := "no issue carries it"
				if e.AuditOwedIssue != "" {
					carried = "carried by " + e.AuditOwedIssue
				}
				fmt.Fprintf(w, "  %s  receipt %s — %s — re-run: %s\n", e.IntentID, e.ReceiptID, carried, e.ReEmit)
			}
		}
		if l.DeadLettered > 0 {
			fmt.Fprintln(w, "dead-lettered (unreviewed; not counted as owed):")
			for _, e := range l.Entries {
				if e.State != intent.ReviewDeadLetter {
					continue
				}
				reason := termsafe.Sanitize(e.Reason)
				if reason == "" {
					reason = "the quarantine block records no reason"
				}
				fmt.Fprintf(w, "  %s  receipt %s — %s\n", e.IntentID, e.ReceiptID, reason)
			}
		}
	})
}

// runIssueDrift is `abcd intent audit --issue-drift`: the bidirectional
// cross-reference check between the intent store and the issue ledger (itd-4
// AC3, in the predecessor store's spc-23 shape). Each finding is a warning on
// stderr and the summary names the receipt the run left in the local tier; the
// exit is 0 unless --strict, which exits 1 on any finding so a CI gate can
// stand on it.
func runIssueDrift(cmd *cobra.Command, asJSON, strict bool) error {
	repoRoot, err := intentStoreRoot(cmd)
	if err != nil {
		return err
	}
	// The check reads this checkout's issue ledger, so it names the ledger it
	// read as every capture verb does (iss-2609251235119402): on stderr before
	// the read in the text render, as the `ledger` member under --json.
	if !asJSON {
		id := ledgerIdentityOf(repoRoot)
		sayLedger(cmd, fmt.Sprintf("abcd intent audit --issue-drift: ledger of %s%s",
			termsafe.Sanitize(id.Checkout), branchPhrase(id.Branch)))
	}
	res, err := capture.IssueDrift(capture.IssueDriftRequest{RepoRoot: repoRoot})
	if err != nil {
		return refused(2, refusal.IntentInvalidRequest, "abcd intent audit --issue-drift: "+err.Error())
	}
	// The warnings are the human rendering's; --json carries the same findings
	// in the envelope on stdout, and a machine reader needs them once.
	for _, f := range res.Findings {
		if asJSON {
			break
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: issue-drift %s %s -> %s (%s): %s\n",
			f.Kind, f.Record, f.Other, termsafe.Sanitize(f.Path), termsafe.Sanitize(f.Message))
	}
	if err := renderLedger(cmd.OutOrStdout(), asJSON, repoRoot, res, func(w io.Writer) {
		fmt.Fprintf(w, "abcd intent audit --issue-drift — %d record(s) scanned, %d finding(s) (receipt %s)\n",
			res.Scanned, len(res.Findings), termsafe.Sanitize(res.ReceiptPath))
	}); err != nil {
		return err
	}
	if strict && len(res.Findings) > 0 {
		return exitWith(1, refusal.None, "")
	}
	return nil
}

// specStatusView is the machine-readable envelope for bare `abcd spec`: the
// open/closed counts and every discovered spec record.
type specStatusView struct {
	Open   int         `json:"open"`
	Closed int         `json:"closed"`
	Specs  []spec.Spec `json:"specs"`
}

// specStoreRoot is the spec front door's first step: the checkout whose spec
// store the verb addresses, resolved from the working directory rather than
// taken to BE it.
//
// Both verbs handed os.Getwd() to a core that joins the store's relative
// directory onto whatever it is given, so from a subdirectory bare `spec`
// reported `open 0 · closed 0` against a populated checkout and `spec close`
// refused with "spec spc-N not found" for a spec sitting right there
// (iss-2609091729516940). Neither answer looks wrong: a zero count and a
// missing record are both ordinary facts about a repository, which is what
// makes the read the more dangerous half — the refusal at least stops the
// caller, while the count is believed.
//
// gitutil.CheckoutRoot owns the resolution and both refusals — the same one the
// capture and decide front doors resolve through, with only the store's noun
// differing. Refusing outside a checkout is the whole point: `spec` is
// per-repository, and answering `open 0 · closed 0` for a directory that has no
// spec store is a statement about a repository that is not there. Nothing is
// read and nothing is written on a refusal, because the core is never reached.
//
// The stray-store note rides the same step, on stderr, exactly as the ledger's
// and the decision store's do: a resolution that silently steps over a store an
// unresolved door already laid would leave those records where nothing will ever
// look again. It REPORTS and moves nothing, and the bare board stays read-only.
func specStoreRoot(cmd *cobra.Command) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root, err := gitutil.CheckoutRoot(cwd, "the spec store")
	if err != nil {
		return "", refused(2, refusal.SpecOutsideCheckout, "abcd spec: "+err.Error()+" (nothing read, nothing written)")
	}
	for _, note := range strayStoreNotes(cwd, root, spec.SpecsRelDir, "spec store") {
		fmt.Fprintf(cmd.ErrOrStderr(), "abcd spec: %s\n", termsafe.Sanitize(note))
	}
	return root, nil
}

// newSpecCommand builds the `spec` verb — the front door onto internal/core/spec
// (itd-80). Bare `abcd spec` renders the read-only spec-store status; the `close`
// sub-verb closes a spec AND reconciles its linked intent (planned -> shipped)
// via intent.Reconcile, so one command completes the lifecycle transition.
func newSpecCommand(asJSON *bool) *cobra.Command {
	specCmd := &cobra.Command{
		Use:  "spec",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			repoRoot, err := specStoreRoot(cmd)
			if err != nil {
				return err
			}
			store, err := spec.Load(repoRoot)
			if err != nil {
				return err
			}
			view := specStatusView{Specs: store.Specs}
			for _, sp := range store.Specs {
				if sp.Status == spec.StatusClosed {
					view.Closed++
				} else {
					view.Open++
				}
			}
			// The text is a summary (intent_summary.go): the open specs by
			// where each one's intent stands, the closed counted; every spec
			// is --json's.
			return render(cmd.OutOrStdout(), *asJSON, view, func(w io.Writer) {
				writeSummary(w, specSummary(store.Specs, boardStatus(repoRoot, cmd.ErrOrStderr())), false)
			})
		},
	}

	// close <spc-N> — closes the spec AND, when no open spec is left naming the
	// linked intent, ships it (planned -> shipped). Fail-closed and idempotent
	// (see intent.Reconcile).
	//
	// --impact is the judgement the shipped intent carries. It is optional
	// because a record that already declares one needs nothing here, and it
	// exists because shipped/ is the one bucket intent_impact_valid requires an
	// impact in: without it the ship verb could only either move an impactless
	// record into the bucket that refuses it or refuse forever, with no way for
	// the tool to supply the missing judgement (iss-126). It is demanded at the
	// close that ships and refused at an earlier one, which ships nothing
	// (adr-2609151513118583).
	//
	// --remainder mints the follow-on spec for what this spec did not deliver and
	// attaches it to the same intent, so the partial-delivery state — spec closed
	// X, spec open Y, intent still planned — is reached in one operation rather
	// than by a hand-mint afterwards that nothing enforces.
	var (
		closeImpact    string
		closeRemainder string
		closeMode      string
		closeDryRun    bool
	)
	closeCmd := &cobra.Command{
		Use: "close <spc-N> [--dry-run]",
		Long: "Moves the spec to closed/ and, when no open spec still names its intent, moves the intent to shipped/.\n\n" +
			"The close that ships an intent also makes its fidelity review owed: it mints an OWED receipt (rcp-…), " +
			"parks an `<!-- abcd-review: OWED receipt=rcp-… -->` marker in the intent's Audit Notes, and writes the " +
			"review request to `.abcd/.work.local/reviews/<rcp>.request.md`, the input `abcd intent audit ingest` " +
			"answers. A failed emit is a warning on stderr; the intent ships regardless.\n\n" +
			"A close that ships an intent first runs issue-drift's check over it: an issue its `related_issues` names " +
			"that is not in resolved/ refuses the close, naming each one and the ways out, and nothing moves.\n\n" +
			"In the repository whose brief describes the binary, a close that ships an intent first runs the " +
			"doc-fidelity gate (`abcd docs fidelity`): a surface no brief chapter names, a missing or stale docs " +
			"review, or a confirmed false sentence refuses the close, and nothing moves. A close that ships no " +
			"intent, a --remainder close included, still refuses a surface no brief chapter names, and needs no docs review.\n\n" +
			"A close runs only after `abcd spec close <spc-N> --dry-run` of the same call: the dry run makes every check " +
			"the close makes and names each move, rewrite and write it would make, the intent's move included, changing " +
			"nothing; the close then refuses (dry-run/required) unless that dry run ran within the last " + receipt.BoundText +
			" over the same HEAD and the same files.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := specStoreRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd spec close", repoRoot); err != nil {
				return err
			}
			// A production mode stamps the MINTED remainder and nothing else, so
			// without --remainder there is no record for it to describe: refuse
			// rather than accept a disclosure that goes nowhere.
			if closeMode != "" && closeRemainder == "" {
				return refused(2, refusal.UsageMissingRequiredFlag, "abcd spec close: --production-mode stamps the spec --remainder mints, and no remainder was asked for (nothing written)")
			}
			rem := intent.RemainderRequest{Slug: closeRemainder}
			if closeRemainder != "" {
				mode, err := resolveProductionMode(repoRoot, closeMode, refusal.SpecInvalidRequest)
				if err != nil {
					return err
				}
				rem.ProductionMode = mode
			}
			// The doc-fidelity gate's first enforcement point (itd-60): a
			// close that ships an intent is refused while the brief lags the
			// surface it delivered. A --remainder close ships nothing, so it
			// meets the coverage floor alone (iss-2610020728118137).
			var ships []string
			if closeRemainder == "" {
				ships = spec.CloseShips(repoRoot, args[0])
			}
			// Before the doc-fidelity gate: answering this one changes the tree, and
			// a docs review saved first would be stale by the time the close ran.
			if err := enforceShipLinks(repoRoot, "abcd spec close", ships); err != nil {
				return err
			}
			if err := enforceDocFidelity(cmd.ErrOrStderr(), repoRoot, "abcd spec close", ships); err != nil {
				return err
			}
			// The real run plans first, so it refuses exactly as its dry run
			// did, then stands on the dry run's receipt (iss-2611281623098395).
			planned, plan, err := intent.PlanReconcile(repoRoot, args[0], closeImpact, rem)
			if err != nil {
				return exitWith(2, specRefusalCode(err), "abcd spec close: "+err.Error())
			}
			plan = withCloseRouting(plan, planned)
			gate, err := newPreviewGate(cmd, args, repoRoot, plan)
			if err != nil {
				return err
			}
			if closeDryRun {
				return renderClosePreview(cmd, *asJSON, gate, planned, plan)
			}
			if err := gate.admit(); err != nil {
				return err
			}
			res, err := intent.Reconcile(repoRoot, args[0], closeImpact, rem)
			if err != nil {
				return exitWith(2, specRefusalCode(err), "abcd spec close: "+err.Error())
			}
			// The fidelity-review emit is report-only: a failure does NOT fail the
			// close (the intent already shipped), but it is surfaced loudly on stderr.
			// A bundle's close emits one request per member it shipped (itd-34), so
			// each is reported and routed on its own.
			for _, r := range closeReviewResults(res) {
				if r.AuditEmitError != "" {
					fmt.Fprintf(cmd.ErrOrStderr(), "WARNING: abcd spec close — fidelity-review emit failed for %s (intent shipped anyway): %s\n", r.Intent.ID, termsafe.Sanitize(r.AuditEmitError))
				}
				routeCloseRequest(cmd, repoRoot, r)
			}
			emitRelinkError(cmd.ErrOrStderr(), "spec close", res.RelinkError, "re-run `abcd spec close "+args[0]+" --dry-run`, then the same call without --dry-run, to repoint the links other files hold; record-lint's links_resolve names each link left behind")
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				fmt.Fprintf(w, "abcd spec close — %s open -> closed\n  %s\n", res.Spec.ID, termsafe.Sanitize(res.Spec.Path))
				if res.Remainder.ID != "" {
					// The mint is idempotent, so a retry after a failure downstream of
					// it finds the remainder a previous attempt wrote. Saying "minted"
					// there would credit this invocation with a record it did not write.
					verb := "minted remainder"
					if !res.RemainderMinted {
						verb = "reused existing remainder"
					}
					fmt.Fprintf(w, "  %s %s for %s\n  %s\n", verb, res.Remainder.ID, res.Remainder.Intent, termsafe.Sanitize(res.Remainder.Path))
					// The steps not marked landed travel with the remainder
					// (itd-2609212103565953); name them, renumbered as the
					// remainder now lists them. Titles are an author's prose.
					if n := len(res.RemainderSteps); n > 0 {
						fmt.Fprintf(w, "  carried %d unlanded step(s) into %s:\n", n, res.Remainder.ID)
						for _, st := range res.RemainderSteps {
							fmt.Fprintf(w, "    %d. %s\n", st.Number, termsafe.Sanitize(st.Title))
						}
						for _, rw := range res.NeedsRewritten {
							fmt.Fprintf(w, "  rewrote step %d's needs line: %s -> %s\n", rw.Step, termsafe.Sanitize(rw.Before), termsafe.Sanitize(rw.After))
						}
					}
				}
				if len(res.Members) > 0 {
					// A bundle's shared spec: every member it shipped, together.
					for _, m := range res.Members {
						if m.Moved {
							fmt.Fprintf(w, "  reconciled intent %s: %s -> %s\n", m.Intent.ID, m.From, m.To)
						} else {
							fmt.Fprintf(w, "  intent %s already %s (no move)\n", m.Intent.ID, m.To)
						}
						if m.ReceiptID != "" {
							fmt.Fprintf(w, "  fidelity review for %s: receipt %s (%s)\n", m.Intent.ID, m.ReceiptID, m.ReceiptStatus)
						}
					}
					for _, id := range res.Skipped {
						fmt.Fprintf(w, "  passed over %s: no longer a member of this bundle\n", id)
					}
					emitRelinked(w, res.Relinked)
					return
				}
				switch {
				case res.IntentMoved:
					fmt.Fprintf(w, "  reconciled intent %s: %s -> %s\n", res.Intent.ID, res.From, res.To)
				case len(res.OpenSpecs) > 0 && res.To == intent.BucketShipped:
					// A SHIPPED intent with an open spec naming it is not an
					// outcome, it is a record that disagrees with itself: an intent
					// ships on the close after which no open spec names it
					// (invariant 17). Rendering it as "stays shipped — still open"
					// stated the contradiction in the register of a normal result,
					// so it is named as the anomaly it is.
					fmt.Fprintf(w, "  WARNING: intent %s is already shipped, yet %s still names it — a shipped intent has no open spec left (adr-2609151513118583); the record disagrees with itself\n", res.Intent.ID, strings.Join(res.OpenSpecs, ", "))
				case len(res.OpenSpecs) > 0:
					// The intent did not move, and the reason is a fact about the
					// store, not a judgement: name the specs that still hold it.
					fmt.Fprintf(w, "  intent %s stays %s — still open: %s\n", res.Intent.ID, res.To, strings.Join(res.OpenSpecs, ", "))
				default:
					fmt.Fprintf(w, "  intent %s already %s (no move)\n", res.Intent.ID, res.To)
				}
				emitRelinked(w, res.Relinked)
				// A close is idempotent, so a re-run against an already-shipped
				// intent gets the SAME receipt back. Announcing "OWED" each time
				// reads as a fresh obligation; only the close that actually parked
				// the stub owes one, and the rest report the state they found.
				if res.ReceiptID != "" {
					switch res.ReceiptStatus {
					case "owed", "":
						fmt.Fprintf(w, "  fidelity review OWED: receipt %s\n", res.ReceiptID)
					case "already_dead_letter":
						fmt.Fprintf(w, "  fidelity review already dead-lettered: receipt %s\n", res.ReceiptID)
					default:
						fmt.Fprintf(w, "  fidelity review already %s: receipt %s\n", strings.TrimPrefix(res.ReceiptStatus, "already_"), res.ReceiptID)
					}
				}
			})
		},
	}
	enumFlag(closeCmd.Flags(), &closeImpact, "impact", "", "product impact to stamp on an intent that declares none: ", changelog.IntentImpactNames(),
		" (an intent may not be internal); accepted only at the close that ships the intent")
	closeCmd.Flags().StringVar(&closeRemainder, "remainder", "", "kebab-case slug of a follow-on spec to mint for what this spec did not deliver, attached to the same intent (which then stays planned); it carries the steps not marked landed")
	productionModeFlag(closeCmd.Flags(), &closeMode, productionModeLead, productionModeTail)
	closeCmd.Flags().BoolVar(&closeDryRun, "dry-run", false, previewFlagUsage)
	specCmd.AddCommand(closeCmd)

	return specCmd
}

// newAhoyCommand builds the `ahoy` sub-tree. Bare `ahoy` runs the read-only
// detection pass (abcd's convention: bare invocation never mutates); the
// install/uninstall/doctor sub-verbs are thin consumers of the same core engine
// (detect -> contract -> apply), matching 04-surfaces/01-ahoy.md. The read-only
// modes of the one act — the dry run's JSON envelope, the identity check, the
// remote report — are flags rather than sub-verbs (itd-2609212130136102): a
// sub-verb is a distinct action, a flag a mode of the same one.
func newAhoyCommand(asJSON *bool) *cobra.Command {
	var dryRun, identityMode, remoteMode, providersMode, ahoyList bool
	var ahoyShow string
	ahoyCmd := &cobra.Command{
		Use: "ahoy [--list | --show <part>]",
		Long: "Detect abcd's install state in this folder and list its gaps.\n\n" +
			"The text is a summary: a short warning for what was not checked or is out of date,\n" +
			"how far this binary is behind what it is compared with, and the gaps by what\n" +
			"clears them, largest first: every gap an install closes in one row under\n" +
			"`abcd ahoy install`, every other gap in a row with its own step. --show gaps lists\n" +
			"every gap with its step, --show banlist the banlist's hooks, layers and reach, and\n" +
			"--list prints the whole detection. --json carries everything whichever is asked.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			switch {
			case ahoyList && cmd.Flags().Changed(ahoyShowFlag):
				return &exitError{Code: 2, Msg: "abcd ahoy: --list shows the whole detection and --show one part of it; give one of them"}
			case cmd.Flags().Changed(ahoyShowFlag) && !slices.Contains(ahoyShowParts, ahoyShow):
				return &exitError{Code: 2, Msg: "abcd ahoy: --show takes " + strings.Join(ahoyShowParts, ", ") + " (the value given is not repeated here)"}
			case cmd.Flags().Changed(ahoyShowFlag) && *asJSON:
				return &exitError{Code: 2, Msg: "abcd ahoy: --show narrows the text to one part, and --json already carries every part; leave one out"}
			}
			switch {
			case dryRun:
				return runAhoyDryRun(cmd, cwd)
			case identityMode:
				return runAhoyIdentity(cmd, cwd)
			case remoteMode:
				return runAhoyRemote(cmd, cwd, *asJSON)
			case providersMode:
				return runAhoyProviders(cmd, cwd, *asJSON)
			}
			res, err := ahoy.DryRun(cwd)
			if err != nil {
				return err
			}
			// Vintage + staleness from the shared comparator (itd-111): the same
			// source `abcd --version` and the session-start notice read. Computed
			// once and carried in both the JSON and the text render.
			vin := ahoy.Vintage(cwd)
			out := ahoyOutput{DetectionResult: res, Vintage: vin.DisplayVintage(), Staleness: vin.Staleness(),
				// The same note `abcd --version` carries, for the same reason:
				// this render reports the same comparator's verdict, so a
				// superseded plugin root answers here just as confidently
				// (iss-2609020113012227).
				SupersededRoot: supersededRootNote(), Copies: readCopiesView(cwd)}
			if res.Readme != nil {
				for _, a := range res.Readme.Asks {
					out.ReadmeTool = append(out.ReadmeTool, hostCall(a))
				}
			}
			if res.Sessions != nil {
				for _, a := range res.Sessions.Asks {
					out.SessionsTool = append(out.SessionsTool, hostCall(a))
				}
			}
			return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
				switch {
				case ahoyList:
					renderAhoyList(w, res, out)
				case cmd.Flags().Changed(ahoyShowFlag):
					renderAhoyShow(w, res, ahoyShow)
				default:
					writeSummary(w, ahoySummary(out, vin), false)
				}
				// Every copy of abcd, beneath the report and its version
				// block, in its own render (copies_render.go).
				renderCopies(w, out.Copies, greyFor(cmd.OutOrStdout()))
			})
		},
	}

	ahoyCmd.Flags().BoolVar(&dryRun, "dry-run", false, "print the detection result as its JSON envelope, whether or not --json is passed")
	ahoyCmd.Flags().BoolVar(&identityMode, "identity", false,
		"check git's commit author and committer against the identity you recorded on this machine, exiting non-zero when either diverges or is a machine identity (for a pre-commit hook or CI)")
	ahoyCmd.Flags().BoolVar(&remoteMode, "remote", false,
		"audit this repository's GitHub settings against abcd's baseline, one line per setting, and say what the remote apply sub-verb would change")
	ahoyCmd.Flags().BoolVar(&providersMode, "providers", false,
		"explain the optional OpenAI-compatible provider adapter, list the providers configured on this machine and where a key can live")
	ahoyCmd.Flags().BoolVar(&ahoyList, ahoyListFlag, false, "print the whole detection: plugin root, vintage, every gap, the guard and the banlist")
	ahoyCmd.Flags().StringVar(&ahoyShow, ahoyShowFlag, "", "list one part of the detection: "+strings.Join(ahoyShowParts, ", "))
	ahoyCmd.MarkFlagsMutuallyExclusive("dry-run", "identity", "remote", "providers", ahoyListFlag)
	ahoyCmd.MarkFlagsMutuallyExclusive("dry-run", "identity", "remote", "providers", ahoyShowFlag)

	// install
	var (
		yes           bool
		adopt         bool
		refuseAdopt   bool
		dev           bool
		attribution   bool
		outbound      bool
		allowStale    bool
		binDir        string
		visibility    string
		docsTarget    string
		oracleBackend string
		scanDeep      string
		installTools  []string
		answersPath   string
		answeredIn    string
		readmeParts   string
		liveSessions  string
		details       bool
	)
	installCmd := &cobra.Command{
		Use:  "install",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			opts, err := installOptionsFromFlags(cmd, yes, adopt, refuseAdopt, dev, attribution, allowStale, binDir, visibility, docsTarget, oracleBackend, scanDeep)
			if err != nil {
				return err
			}
			// The README question's answer (spc-2610031704338417): refused,
			// naming the parts abcd writes, before anything is written.
			if cmd.Flags().Changed("readme-parts") {
				if _, perr := ahoy.ParseReadmeParts(readmeParts); perr != nil {
					return &exitError{Code: 2, Msg: "abcd ahoy install: " + perr.Error() + "; nothing was written"}
				}
				opts.ReadmeParts = readmeParts
			}
			// The live brief session answer (spc-2610141709430146 step 6):
			// refused, naming the answers, before anything is written.
			if cmd.Flags().Changed("live-sessions") {
				if perr := ahoy.ParseLiveSessions(liveSessions); perr != nil {
					return &exitError{Code: 2, Msg: "abcd ahoy install: " + perr.Error() + "; nothing was written"}
				}
				opts.LiveSessions = liveSessions
			}
			opts.Outbound = outbound
			opts.OnlyWaiting = onlyWaiting(cmd)
			opts.VerifyProvenance = ahoyReleaseProvenance
			opts.DownloadAbcd = ahoyDownloadRelease
			named, err := installToolNames(installTools)
			if err != nil {
				return err
			}
			if !interview.ValidAnsweredIn(answeredIn) {
				return &exitError{Code: 2, Msg: fmt.Sprintf("abcd ahoy install: --answered-in must be %q or %q (nothing written)",
					interview.Terminal, interview.ClaudeCode)}
			}
			// The setup interview's door (spc-2610030911534855): an answers
			// file answers it wherever it runs; otherwise the drawn questions at
			// a terminal, or the line-per-answer stream off one (iss-167).
			var p ahoy.Prompter
			if answersPath != "" {
				file, err := readSetupAnswers(answersPath)
				if err != nil {
					return err
				}
				if err := settleSetupAnswers(cwd, opts, file); err != nil {
					return err
				}
				p = &answersPrompter{
					setupQuestions: setupQuestions{cwd: cwd, w: cmd.ErrOrStderr(), yesApproved: yes},
					file:           file, stamp: answeredIn, ascii: !term.UTF8Locale(os.Getenv),
				}
			} else {
				p = newPrompter(cmd)
			}
			switch sp := p.(type) {
			case *stdinPrompter:
				// --yes answers the category questions and no value question, so
				// the first value question still asked says so (iss-2609120447486547).
				sp.yesApproved = yes
				// The help is the repository's: a caveat that holds only in some
				// repositories is shown only in those (iss-2610031236155833).
				sp.cwd = cwd
			case *drawnPrompter:
				sp.yesApproved, sp.cwd = yes, cwd
			}
			opts.ConfirmTool = toolConfirm(p, named, yes, cmd.ErrOrStderr())
			opts.ApproveDependency = len(named) > 0
			res, err := runSetup(cwd, p, cmd.ErrOrStderr(), func() (ahoy.InstallResult, error) {
				return ahoy.Install(cwd, opts, p)
			})
			if err != nil {
				return err
			}
			if rerr := render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				// A repository already fully set up is one line
				// (itd-2610240823055889, criterion 8).
				if res.Report.OneLine != "" && !details {
					fmt.Fprintln(w, res.Report.OneLine)
					return
				}
				// The warnings come first, before the headline: each names a
				// thing that keeps abcd's rules from an agent tool here, which
				// only the person can end (itd-2610030814013772).
				for _, warn := range res.Warnings {
					fmt.Fprintf(w, "warning: %s\n", termsafe.Sanitize(warn))
				}
				if len(res.Warnings) > 0 {
					fmt.Fprintln(w)
				}
				fmt.Fprintf(w, "abcd ahoy install — %s\n", res.Status)
				if res.Headline != "" {
					fmt.Fprintf(w, "\n%s\n", res.Headline)
				}
				// A refusal's message is the one thing to read.
				if res.Status == "refused" {
					fmt.Fprintln(w)
					for _, n := range res.Notes {
						fmt.Fprintf(w, "  note: %s\n", termsafe.SanitizeLine(n))
					}
				}
				renderSetupReport(w, res.Report)
				if !details {
					if len(res.Notes) > 0 && res.Status != "refused" {
						fmt.Fprint(w, "\nabcd ahoy install --details shows the full record, with every note.\n")
					}
					renderOffersNotTaken(w, res)
					return
				}
				// The exact record of paths and identifiers, with core's plain
				// summary of each (iss-164), under --details.
				for _, it := range res.Summary {
					fmt.Fprintf(w, "\n  - %s\n    %s\n    %s\n", it.What, it.Why, it.Action)
				}
				fmt.Fprint(w, "\ndetail:\n")
				writeDetail(w, "changed", res.Changes)
				writeDetail(w, "wrote", res.Writes)
				// A refusal is louder than an unexplained missing write: it says
				// what abcd did not do and why (a dangling PATH entry it declined
				// to create, a directory it could not write).
				for _, n := range res.Notes {
					fmt.Fprintf(w, "  note: %s\n", termsafe.SanitizeLine(n))
				}
				if len(res.DeclinedCategories) > 0 {
					fmt.Fprintf(w, "  declined: %s\n", strings.Join(res.DeclinedCategories, ", "))
				}
				if len(res.Remaining) > 0 {
					fmt.Fprintf(w, "  remaining gaps: %s\n", strings.Join(res.Remaining, ", "))
				}
				// --yes approves every category but never writes the identity
				// pin, the status-line wiring, a routing table or the drain
				// rule, and off a terminal the drain rule is not asked at all,
				// so say which optional work it left, why each needs an answer,
				// and how to apply it.
				if len(res.OptionalSkipped) > 0 {
					label := "optional, not covered by --yes"
					if !yes {
						label = "optional, not asked in this run"
					}
					fmt.Fprintf(w, "  %s: %s\n", label, strings.Join(res.OptionalSkipped, ", "))
					for _, id := range res.OptionalSkipped {
						if why := optionalSkipReason(id); why != "" {
							fmt.Fprintf(w, "    %s\n", why)
						}
					}
					if yes {
						fmt.Fprint(w, "    run `abcd ahoy install` (no --yes) and answer y at each prompt — non-interactively, `yes | abcd ahoy install`\n")
					}
					if slices.Contains(res.OptionalSkipped, ahoy.IgnoreLineGapID) {
						fmt.Fprint(w, "    replacing the line /.abcd/ is asked only of a person at a terminal: run `abcd ahoy install` there, without --yes, and answer it\n")
					}
					if slices.Contains(res.OptionalSkipped, ahoy.DrainRuleOfferGapID) {
						fmt.Fprint(w, "    the drain rule is asked only of a person at a terminal: run `abcd ahoy install` there, without --yes, and answer it\n")
					}
					if slices.Contains(res.OptionalSkipped, ahoy.ConventionsRetireGapID) {
						fmt.Fprint(w, "    removing a file that only repeats AGENTS.md is asked only of a person at a terminal: run `abcd ahoy install` there, without --yes, and answer it\n")
					}
					switch {
					case !slices.Contains(res.OptionalSkipped, ahoy.ReadmeOfferGapID):
					case res.ReadmeAwaitsConfig():
						// Neither route below works without the config the
						// answer is kept in (iss-2610120505551170).
						fmt.Fprint(w, "    the README answer is kept in .abcd/config.json, which does not exist yet: answer y to creating abcd's starter files first, then answer the README question at a terminal, or answer it with --readme-parts "+ahoy.ReadmePartsChoices+"\n")
					default:
						fmt.Fprint(w, "    the README question is asked only of a person at a terminal, without --yes: run `abcd ahoy install` there and answer it, or answer it with --readme-parts "+ahoy.ReadmePartsChoices+"\n")
					}
					switch {
					case !slices.Contains(res.OptionalSkipped, ahoy.SessionsOfferGapID):
					case res.SessionsAwaitsConfig():
						fmt.Fprint(w, "    the live brief session answer is kept in .abcd/config.json, which does not exist yet: answer y to creating abcd's starter files first, then answer the question at a terminal, or answer it with --live-sessions "+ahoy.LiveSessionsChoices+"\n")
					default:
						fmt.Fprint(w, "    the live brief session question is asked only of a person at a terminal, without --yes: run `abcd ahoy install` there and answer it, or answer it with --live-sessions "+ahoy.LiveSessionsChoices+"\n")
					}
				}
			}); rerr != nil {
				return rerr
			}
			// A refused install wrote nothing, so it exits 2, the code every
			// other verb gives a refusal and the one `ahoy remote apply` gives
			// its own: exiting 0 let a script read an install that wrote nothing
			// as one that landed (iss-2610031915386832). The reason is on stdout
			// above. An aborted install (the adoption declined) is the run the
			// caller asked for and keeps exit 0.
			if res.Status == "refused" {
				return &exitError{Code: 2, Msg: "abcd ahoy install: refused — nothing was changed (the reason is in the result's notes above)"}
			}
			return nil
		},
	}
	// No backquotes in a flag's usage string: cobra reads the first backquoted
	// word as the flag's argument placeholder, so a quoted answer would render
	// this boolean as "--yes y" in the help and the generated reference.
	installCmd.Flags().BoolVar(&yes, "yes", false, "approve every resolvable change category without prompting; excludes recording who you commit as on this machine (asked only at a terminal), the status line and the model-tier routing tables, which need an answered prompt (run without --yes, or answer every prompt with: yes | abcd ahoy install); it never changes the repository's git identity, which is proposed only to a person at a terminal")
	installCmd.Flags().BoolVar(&details, "details", false, "print the full record after the report: core's summary of every write and every note, each path written, the declined kinds of change and the gaps left")
	installCmd.Flags().BoolVar(&adopt, "adopt", false, "adopt an unmanaged repo without prompting")
	installCmd.Flags().BoolVar(&refuseAdopt, "refuse-adopt", false, "decline to adopt an unmanaged repo")
	installCmd.Flags().BoolVar(&dev, "dev", false, "track-latest dogfood mode: the PATH entry rebuilds from the source tip on every call instead of pinning the built binary")
	installCmd.Flags().BoolVar(&attribution, "attribution", false, "opt this repo into the committed prepare-commit-msg prompt asking every commit to declare whether a tool assisted it; the choice is recorded, so a later install without the flag keeps the hook")
	installCmd.Flags().BoolVar(&outbound, "outbound", false, "opt this repo into both outbound checks, which refuse a live agent-session URL or a tool attribution footer: the committed commit-msg hook over every commit message, and the shell guard's check of the title, body and body file a posting gh pr or gh issue command hands the forge, which also refuses a pull request body (gh pr create, new or edit) with no Assisted-by line in an accepted form, or one carrying a Co-authored-by line; it also sets this clone's git config --local abcd.binary to the abcd copy whose build provenance it verified and, where no core.hooksPath is set and no commit-msg hook is there, writes abcd's copy of that hook into the clone's git hooks directory, and says so when it cannot do either; the choice is recorded in .abcd/config.json as outbound.hook and outbound.forge, so a later install without the flag keeps both")
	installCmd.Flags().BoolVar(&allowStale, "allow-stale-binary", false, "proceed even when the running binary is stale against its source tip or its vintage cannot be determined; the default is to refuse before any write and name the rebuild fix")
	installCmd.Flags().StringVar(&binDir, "bin-dir", "", "directory for the PATH entry (default ~/.local/bin, or an existing abcd install adopted in place); fails when it is not writable — abcd never escalates privileges")
	enumFlag(installCmd.Flags(), &visibility, "visibility", "", "repo visibility: ", ahoy.VisibilityChoices(), "; the .gitignore line /.abcd/ is replaced only on a yes at a terminal")
	enumFlag(installCmd.Flags(), &docsTarget, "docs-target", "", "whether AGENTS.md carries the managed block, which names abcd: ", ahoy.DocsTargetWritable(),
		" (default skip); claude_md and both are refused, with the one setting to change")
	enumFlag(installCmd.Flags(), &oracleBackend, "oracle-backend", "", "oracle backend: ", ahoy.OracleBackendChoices(), "")
	enumFlag(installCmd.Flags(), &scanDeep, "scan-deep", "", "enable deep scan: ", ahoy.ScanDeepChoices(), "")
	enumSliceFlag(installCmd.Flags(), &installTools, "install-tool", "answer yes to installing this missing tool, one of ", ahoy.DependencyTools,
		" (repeatable): the answer a host's question tool relays; without it a tool is installed only on an answer typed at a terminal, never on the approve-everything flag, a piped answer or CI")
	installCmd.Flags().StringVar(&answersPath, "answers", "", "answer the setup questions from this answers file (JSON: schema_version, interview \"setup\", answers by question id), wherever the install runs; answering the plan screen (approve.plan) with proceed takes the plan's default for every value and offer it lists that the file does not answer, visibility, docs_target and the model routing tables among them; any other question the run asks that the file and no flag answers refuses with exit 2, naming its id, the flag and the file key")
	enumListFlag(installCmd.Flags(), &readmeParts, "readme-parts", "answer the README question: the parts of README.md abcd keeps current, comma-separated, each one of ", ahoy.ReadmePartsMembers(),
		", where none stands alone, answers no and is not asked again; stored in .abcd/config.json and honoured in any run, the approve-everything flag included")
	enumFlag(installCmd.Flags(), &liveSessions, "live-sessions", "", "answer the live brief session question: ", ahoy.LiveSessionsValues(),
		"; local, cloud or both say where sessions may run, and none answers no and is not asked again; stored in .abcd/config.json as sessions.live and honoured in any run, the approve-everything flag included; abcd session setup then does the setting up")
	answeredInFlag(installCmd.Flags(), &answeredIn)
	addOnlyWaitingFlag(installCmd)
	ahoyCmd.AddCommand(installCmd)

	// uninstall
	var uninstallBinDir string
	uninstallCmd := &cobra.Command{
		Use:  "uninstall",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			receipt, err := ahoy.Uninstall(cwd, uninstallBinDir)
			if err != nil {
				return err
			}
			return render(cmd.OutOrStdout(), *asJSON, receipt, func(w io.Writer) {
				fmt.Fprintf(w, "abcd ahoy uninstall\n")
				fmt.Fprintf(w, "  marker removed: %v\n", receipt.Marker.Removed)
				fmt.Fprintf(w, "  readme: %s\n", termsafe.Sanitize(receipt.Readme.Note))
				fmt.Fprintf(w, "  symlink: %s\n", symlinkNote(receipt))
				fmt.Fprintf(w, "  status line: %s\n", receipt.StatusLine.Note)
				fmt.Fprintf(w, "  shell settings: %s\n", termsafe.Sanitize(receipt.ShellPath.Note))
				for _, r := range receipt.Tools {
					fmt.Fprintf(w, "  tool %s: %s (%s)\n", r.Tool, termsafe.Sanitize(r.Note), termsafe.Sanitize(r.Path))
				}
				if receipt.ToolsNote != "" {
					fmt.Fprintf(w, "  tools: %s\n", termsafe.Sanitize(receipt.ToolsNote))
				}
			})
		},
	}
	uninstallCmd.Flags().StringVar(&uninstallBinDir, "bin-dir", "", "directory holding the PATH entry to remove; needed only when it was installed with --bin-dir into a directory that is not on PATH")
	ahoyCmd.AddCommand(uninstallCmd)

	// doctor
	ahoyCmd.AddCommand(&cobra.Command{
		Use:  "doctor",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			report, err := ahoy.Doctor(cwd)
			if err != nil {
				return err
			}
			return render(cmd.OutOrStdout(), *asJSON, report, func(w io.Writer) {
				fmt.Fprintf(w, "abcd ahoy doctor — %s\n", report.Detection.FolderKind)
				fmt.Fprintf(w, "  detection gaps: %d\n", len(report.Detection.Gaps))
				fmt.Fprintf(w, "  audit gaps:     %d\n", len(report.AuditGaps))
				// A required gap that is NOT resolvable is the one no later
				// `ahoy install` will ever clear — a config.json abcd refuses to
				// touch until a human repairs it is the case that matters. Inside
				// a count it is indistinguishable from work the next install does
				// for you, so name each one and what is wrong with it. The detail
				// quotes a parser's own error over the user's file, so it is
				// sanitised like any other input rendered to a terminal.
				// An advisory gap no install closes is named too, by its
				// title, and either kind carries its step on the line
				// under it: otherwise only --json says what to do about
				// it (iss-2611252138558553).
				for _, g := range report.Detection.Gaps {
					step := unresolvableGapStep(g)
					switch {
					case g.Required && !g.Resolvable:
						fmt.Fprintf(w, "  diagnostic:     %s — %s\n",
							termsafe.Sanitize(g.ID), termsafe.Sanitize(g.Detail))
					case step != "":
						fmt.Fprintf(w, "  advisory:       %s\n", termsafe.Sanitize(g.Title))
					}
					if step != "" {
						fmt.Fprintf(w, "                  %s\n", termsafe.Sanitize(step))
					}
				}
			})
		},
	})

	ahoyCmd.AddCommand(newAhoyRemoteCommand(asJSON))
	ahoyCmd.AddCommand(newAhoyConnectCommand(asJSON))
	ahoyCmd.AddCommand(newAhoyCredentialCommand(asJSON))
	ahoyCmd.AddCommand(newAhoyWorktreeCommand(asJSON))
	ahoyCmd.AddCommand(newAhoySharedFolderCommand(asJSON))

	return ahoyCmd
}

// renderAhoyList is bare ahoy's whole detection, --list: the folder kind, the
// plugin root, the vintage, every gap by title with the step of one no install
// closes, the report-only lines, the guard and the banlist, and the next step
// per folder kind.
func renderAhoyList(w io.Writer, res ahoy.DetectionResult, out ahoyOutput) {
	f := summaryFrame(w, false)
	fmt.Fprintf(w, "abcd ahoy — %s\n", wholeField(f, string(res.FolderKind)))
	fmt.Fprintf(w, "  plugin root: %s\n", wholeField(f, string(res.PluginRootStatus)))
	fmt.Fprintf(w, "  root sha:    %s\n", wholeField(f, res.RootSHA))
	if mode, _ := res.Signals["install_mode"].(string); mode != "" {
		fmt.Fprintf(w, "  install:     %s\n", wholeField(f, mode))
	}
	// The host's status line as abcd sees it (spc-70): wired, absent,
	// foreign, dangling, or no harness detected at all.
	if sl, _ := res.Signals["statusline"].(string); sl != "" {
		fmt.Fprintf(w, "  statusline:  %s\n", wholeField(f, sl))
	}
	fmt.Fprintf(w, "  vintage:     %s\n", wholeField(f, string(out.Vintage)))
	fmt.Fprintf(w, "  staleness:   %s\n", wholeField(f, string(out.Staleness)))
	if out.SupersededRoot != "" {
		fmt.Fprintf(w, "  note:        %s\n", wholeField(f, out.SupersededRoot))
	}
	// The citation baseline's coverage and age, present only in a repo
	// that has armed the citation gate. The line embeds counts and a
	// date derived from repo content, so it is sanitised.
	if citations, _ := res.Signals["citations"].(string); citations != "" {
		fmt.Fprintf(w, "  citations:   %s\n", wholeField(f, citations))
	}
	if shared, _ := res.Signals["shared_folder"].(string); shared != "" {
		fmt.Fprintf(w, "  shared:      %s\n", wholeField(f, shared))
	}
	fmt.Fprintf(w, "  gaps:        %d\n", len(res.Gaps))
	// Each gap by its title, the words the install's approvals
	// list (iss-2610071528375981), and under the title of a gap
	// no install closes the step that does, so the text render
	// is not the one without a way on (iss-2611252138558553).
	for _, g := range res.Gaps {
		fmt.Fprintf(w, "               %s\n", wholeField(f, g.Title))
		if step := unresolvableGapStep(g); step != "" && !ahoyGapStepPrintedBelow(g) {
			fmt.Fprintf(w, "                 %s\n", wholeField(f, step))
		}
	}
	// The provider adapter's explanation (itd-2609081951381895
	// criterion 6): optional, and named so a person meets it here.
	for _, g := range res.Gaps {
		// abcd commands in the harness's user settings: report-only,
		// so the board is the place a person learns of them, and a
		// count alone would hide which entry and what to do. The
		// command is the person's own text, so it is sanitised.
		if strings.HasPrefix(g.ID, ahoy.HarnessStrayHookGapPrefix+".") || g.ID == ahoy.StatusLineUntrustedGapID {
			fmt.Fprintf(w, "  harness:     %s — %s\n", wholeField(f, g.Detail), wholeField(f, g.FixHint))
		}
		switch g.ID {
		case ahoy.ProviderAdapterGapID:
			fmt.Fprintf(w, "  provider:    none configured (optional); every delegated step runs on the host — `abcd ahoy --providers` explains the adapter\n")
		case ahoy.ProviderAdapterRefusedGapID:
			fmt.Fprintf(w, "  provider:    configuration refused — %s\n", wholeField(f, g.Detail))
		case ahoy.ProviderAdapterRouteSkippedGapID:
			for _, d := range strings.Split(g.Detail, "\n") {
				fmt.Fprintf(w, "  provider:    route skipped — %s\n", wholeField(f, d))
			}
		case ahoy.StoreWorktreeUnlinkedGapID:
			// Report-only, so `ahoy install` never closes it and
			// this line is where a person meets it: the worktree,
			// home-relative, and the one repair for it
			// (iss-2610050728100598).
			fmt.Fprintf(w, "  worktree:    unlinked — %s %s\n", wholeField(f, g.Detail), wholeField(f, g.FixHint))
		case ahoy.FilterRootsIgnoredGapID:
			// Report-only too: the check the file failed and its
			// repair (iss-2610091920437492).
			fmt.Fprintf(w, "  filters:     %s %s\n", wholeField(f, g.Detail), wholeField(f, g.FixHint))
		case ahoy.MainCheckoutBehindGapID:
			// Report-only: how far behind the main checkout is,
			// and the way on (iss-2612022220481334).
			fmt.Fprintf(w, "  checkout:    %s %s\n", wholeField(f, g.Detail), wholeField(f, g.FixHint))
		}
	}
	if res.FolderKind != ahoy.UnmanagedFolder {
		fmt.Fprintf(w, "  guard:       %s\n", wholeField(f, guardHealthLine(*res.Guard)))
		for i, line := range banlistHealthLines(*res.Banlist) {
			if i == 0 {
				fmt.Fprintf(w, "  banlist:     %s\n", wholeField(f, line))
			} else {
				fmt.Fprintf(w, "               %s\n", wholeField(f, line))
			}
		}
		fmt.Fprintf(w, "               reach: %s\n", wholeField(f, res.Banlist.Reach))
	}
	// Classification is read-only; the human report names the
	// next step per folder kind (itd-40 AC2/AC3).
	switch rerr := res.RepoIdentity.RootErr(); {
	case res.RootSHA == "" && rerr != nil:
		// git not answering is not a repository abcd does not
		// manage: it may be registered (iss-2610051434156079).
		fmt.Fprintf(w, "  git gave no root commit for this repository (%s), so abcd cannot tell whether it manages it; run this again.\n",
			wholeField(f, fsutil.RedactHome(rerr.Error())))
	case res.FolderKind == ahoy.UnmanagedRepo:
		fmt.Fprintf(w, "  unmanaged git repo — run `/abcd:ahoy install` to adopt it.\n")
	case res.FolderKind == ahoy.UnmanagedFolder:
		fmt.Fprintf(w, "  not a git repository — nothing to act on.\n")
	}
}

// unresolvableGapStep is the step a person takes for a gap no `ahoy install`
// closes: its fix hint, or "" for a gap the install resolves (its step is the
// install) or one that names none (iss-2611252138558553).
func unresolvableGapStep(g ahoy.Gap) string {
	if g.Resolvable {
		return ""
	}
	return strings.TrimSpace(g.FixHint)
}

// ahoyGapStepPrintedBelow reports a gap whose own line further down bare
// ahoy's board already carries its step, so the step is not printed twice.
func ahoyGapStepPrintedBelow(g ahoy.Gap) bool {
	switch g.ID {
	case ahoy.StatusLineUntrustedGapID, ahoy.StoreWorktreeUnlinkedGapID,
		ahoy.FilterRootsIgnoredGapID, ahoy.ProviderAdapterGapID, ahoy.MainCheckoutBehindGapID:
		return true
	}
	return strings.HasPrefix(g.ID, ahoy.HarnessStrayHookGapPrefix+".")
}

// renderSetupReport prints setup's three-part report (itd-2610240823055889,
// criterion 7): done, one line per change with where; needs you, a numbered
// checklist, each step with why; and the one next step.
func renderSetupReport(w io.Writer, rep ahoy.SetupReport) {
	if len(rep.Done) > 0 {
		fmt.Fprint(w, "\nDone:\n")
		for _, d := range rep.Done {
			fmt.Fprintf(w, "  %s\n", termsafe.Sanitize(d))
		}
	}
	if len(rep.Noted) > 0 {
		fmt.Fprint(w, "\nNoted:\n")
		f := summaryFrame(w, false)
		for _, n := range rep.Noted {
			fmt.Fprintf(w, "  %s\n", wholeField(f, n))
		}
	}
	if len(rep.NeedsYou) > 0 {
		fmt.Fprint(w, "\nNeeds you:\n")
		for i, s := range rep.NeedsYou {
			fmt.Fprintf(w, "  %d. %s\n     Why: %s\n", i+1, termsafe.Sanitize(s.Step), termsafe.Sanitize(s.Why))
		}
	}
	if rep.Next != "" {
		fmt.Fprintf(w, "\nNext: %s\n", termsafe.Sanitize(rep.Next))
	}
}

// renderOffersNotTaken names each optional offer the run passed over, with how
// to take it, apart from what needs the person: none of them is left to do.
// The commit checks left unarmed are, and stand under needs you already; the
// kept ignore line is said under noted.
func renderOffersNotTaken(w io.Writer, res ahoy.InstallResult) {
	var offers []string
	for _, it := range res.Summary {
		if len(it.Refs) == 1 && it.Refs[0] != ahoy.HooksArmGapID && it.Refs[0] != ahoy.IgnoreLineGapID &&
			slices.Contains(res.OptionalSkipped, it.Refs[0]) {
			offers = append(offers, it.Action)
		}
	}
	if len(offers) == 0 {
		return
	}
	fmt.Fprint(w, "\nOptional, not taken:\n")
	f := summaryFrame(w, false)
	for _, o := range offers {
		fmt.Fprintf(w, "  %s\n", wholeField(f, o))
	}
}

// writeDetail writes one line of the full record for each of lines, safe for
// the terminal: a path or a name in them is the repository's own text.
func writeDetail(w io.Writer, label string, lines []string) {
	f := summaryFrame(w, false)
	for _, l := range lines {
		fmt.Fprintf(w, "  %s: %s\n", label, wholeField(f, l))
	}
}

// runAhoyDryRun is `ahoy --dry-run`: the detection result as its canonical JSON
// envelope, always, whether or not --json is passed (spc-16 T1).
func runAhoyDryRun(cmd *cobra.Command, cwd string) error {
	res, err := ahoy.DryRun(cwd)
	if err != nil {
		return err
	}
	return render(cmd.OutOrStdout(), true, res, nil)
}

// runAhoyIdentity is `ahoy --identity`, the identity gate's canonical,
// testable entrypoint. It exits non-zero when the commit's author or committer
// is not the identity the person recorded on their own machine, or is a
// machine identity in either role (itd-2610240918547728), so a pre-commit hook
// (or CI) can fail closed. A match, or a human identity with no record yet,
// exits zero. Nothing it prints names anyone but the person running it.
func runAhoyIdentity(cmd *cobra.Command, cwd string) error {
	res, err := identity.Check(cwd)
	if err != nil {
		return err
	}
	if res.Blocks() {
		var why, fix []string
		if res.Status == identity.StatusMismatch || res.Status == identity.StatusUnset {
			why = append(why, res.Reason)
		}
		for _, t := range []struct {
			is  bool
			who identity.Effective
			as  string
		}{{res.AuthorIsTool, res.Effective, "author"}, {res.CommitterIsTool, res.Committer, "committer"}} {
			if t.is {
				why = append(why, "the "+t.as+" "+t.who.Name+" <"+t.who.Email+"> is a machine identity; the human is the author of record")
			}
		}
		if res.Recorded {
			fix = append(fix, fmt.Sprintf("git config user.name %q && git config user.email %q", res.Record.Name, res.Record.Email))
		} else {
			fix = append(fix, "set user.name and user.email (or the GIT_AUTHOR_*/GIT_COMMITTER_* an unattended run's launcher supplies) to your own identity")
		}
		if res.CommitterDiverges && res.Recorded {
			why = append(why, res.CommitterReason)
			fix = append(fix, "unset any GIT_COMMITTER_NAME/GIT_COMMITTER_EMAIL override and committer.name/committer.email key")
		}
		if res.Recorded {
			fix = append(fix, "if your record is wrong, edit "+res.RecordAt.Display+", or remove it and run abcd ahoy install at a terminal to be asked again")
		}
		return fmt.Errorf("%s\n  fix: %s", termsafe.Sanitize(strings.Join(why, "; ")), termsafe.Sanitize(strings.Join(fix, "; ")))
	}
	fmt.Fprintf(cmd.OutOrStdout(), "identity ok (%s)\n", res.Status)
	if res.CommitterDiverges {
		fmt.Fprintf(cmd.OutOrStdout(), "  note: %s\n", termsafe.Sanitize(res.CommitterReason))
	}
	return nil
}

// runAhoyRemote is `ahoy --remote`, abcd's remote config READ for a managed repo
// (itd-153): it reports GitHub's native secret-scanning toggles and what an
// apply would change, and changes nothing on the remote.
//
// Beside the settings it reads the CI time limits (iss-2612060929398072): each
// test job's measured durations against the first limit it would meet, the
// warning while there is still room, and any raise the envelope allows, which
// it prints and never applies. The reading is kept in the local tier for the
// bare board, the one file the read writes.
func runAhoyRemote(cmd *cobra.Command, cwd string, asJSON bool) error {
	res, err := ahoy.RemoteRead(cwd)
	if err != nil {
		return err
	}
	out := remoteReadOutput{RemoteResult: res}
	// A read the gates refused (no managed checkout, no GitHub origin) asks
	// the forge nothing more.
	if res.Status != "refused" {
		out.CILimits = ciLimitsRead(cmd.Context(), cwd)
		keepCILimits(cwd, out.CILimits, cmd.ErrOrStderr())
	}
	return render(cmd.OutOrStdout(), asJSON, out, func(w io.Writer) {
		renderRemoteResult(w, "abcd ahoy --remote", res)
		renderCILimits(w, out.CILimits)
	})
}

// newAhoyRemoteCommand builds `ahoy remote apply` — the write half of abcd's
// remote config surface for a managed repo (itd-153), and the only thing in abcd
// that mutates state outside this machine, so it is a verb a person types rather
// than a step any other command performs. The read half is `ahoy --remote`
// (itd-2609212130136102); bare, `ahoy remote` prints its sub-verb.
func newAhoyRemoteCommand(asJSON *bool) *cobra.Command {
	remoteCmd := &cobra.Command{
		Use:  "remote",
		Args: cobra.NoArgs,
		RunE: helpRunE,
	}
	var remoteYes bool
	applyCmd := &cobra.Command{
		Use:  "apply",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) (err error) {
			// A question drawn at a terminal and stopped by Ctrl-C ends the verb (exit 130).
			defer endOnStop(&err)
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			// adr-44 / invariant 10: the remote write is CONFIRMED as well as
			// invoked. An unanswered run declines, so a script that pipes nothing
			// changes nothing; --yes is the explicit way to say yes in advance.
			//
			// A missing gh is offered for install only to a person at a
			// terminal: --yes answers the settings change, never the install
			// of a program (the DQ3 ruling), so the offer's confirmation is
			// built from the prompter before --yes replaces it.
			p := stoppingWith(newPrompter(cmd), stopStepsStayDone)
			confirmTool := terminalToolConfirm(p, remoteYes, cmd.ErrOrStderr())
			if remoteYes {
				p = alwaysConfirm{}
			}
			res, err := ahoy.RemoteApply(cwd, p, confirmTool)
			if err != nil {
				return err
			}
			if rerr := render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				renderRemoteResult(w, "abcd ahoy remote apply", res)
			}); rerr != nil {
				return rerr
			}
			// A change that did not happen exits non-zero. `aborted` is on this list
			// deliberately: a non-interactive run without --yes reads EOF, declines,
			// and would otherwise print "aborted" and exit 0 — which to a script is
			// indistinguishable from a write that landed. A run with nothing to
			// change exits clean, settings the repo keeps included, because leaving
			// them alone IS what the repo asked for. The reason is on stdout above
			// either way. A refusal
			// exits 2, the code every other verb and `ahoy install` give one; an
			// abort keeps exit 1, where scripts already read it
			// (iss-2610031915386832).
			if res.Status == "refused" || res.Status == "aborted" {
				code := 1
				if res.Status == "refused" {
					code = 2
				}
				// A refusal can come AFTER a toggle landed (a later step failed, or
				// the mirror could not be written), and then "nothing was changed"
				// is false: name what landed instead (iss-2610072347230409). The
				// change lines quote GitHub's own status words, so they are sanitised.
				outcome := " — nothing was changed"
				if len(res.Changes) > 0 {
					outcome = " — already changed on GitHub before it stopped: " +
						termsafe.Sanitize(strings.Join(res.Changes, "; "))
				}
				return &exitError{Code: code, Msg: "abcd ahoy remote apply: " + res.Status +
					outcome + " (the reason is in the result's notes above)"}
			}
			return nil
		},
	}
	applyCmd.Flags().BoolVar(&remoteYes, "yes", false, "confirm the remote change without being asked (never the install of a missing gh); without it an unanswered run declines and changes nothing")
	remoteCmd.AddCommand(applyCmd)
	return remoteCmd
}

// alwaysConfirm is the --yes answer to the remote apply's confirmation. It lives
// in the front door rather than beside RefusingPrompter in the core, because a
// core type that says yes to everything is a seam any future caller could reach
// for by accident — and the one thing this confirmation guards is the only abcd
// operation that changes state outside the machine.
type alwaysConfirm struct{}

func (alwaysConfirm) Confirm(string) bool                            { return true }
func (alwaysConfirm) Prompt(_ string, _ []string, def string) string { return def }

// renderRemoteResult prints one remote result. Every path is sanitised: the repo
// name comes from a git remote and the notes carry a subprocess's own stderr, both
// of which are input rather than abcd's own words.
func renderRemoteResult(w io.Writer, verb string, res ahoy.RemoteResult) {
	fmt.Fprintf(w, "%s — %s\n", verb, res.Status)
	if res.Repo != "" {
		fmt.Fprintf(w, "  repo:     %s\n", termsafe.Sanitize(res.Repo))
	}
	fmt.Fprintf(w, "  observed: secret scanning %s, push protection %s\n",
		termsafe.Sanitize(remoteStatusWord(res.Observed.SecretScanning)),
		termsafe.Sanitize(remoteStatusWord(res.Observed.PushProtection)))
	renderSettingsAudit(w, res.Audit)
	// The read's changes are the audit's differences, already printed above
	// one per setting; an apply's are what it changed.
	if res.Audit == nil || res.Status != "pending" {
		for _, c := range res.Changes {
			fmt.Fprintf(w, "  change:   %s\n", termsafe.Sanitize(c))
		}
	}
	for _, p := range res.Writes {
		fmt.Fprintf(w, "  wrote:    %s\n", termsafe.Sanitize(p))
	}
	// A refusal that showed up only as an unchanged toggle would read as a silent
	// failure, so the reason is printed whatever the status.
	for _, n := range res.Notes {
		fmt.Fprintf(w, "  note:     %s\n", termsafe.SanitizeLine(n))
	}
}

// renderSettingsAudit prints the settings audit (itd-2610290746077716): the
// visibility and plan, the checks the baseline requires, then one
// `setting: current -> target [state] note` line per setting not at its
// target, and the rest as one count. Every value is sanitised: it is GitHub's
// answer or the tree's, not abcd's own words.
func renderSettingsAudit(w io.Writer, a *ahoy.SettingsAudit) {
	if a == nil {
		return
	}
	plan := a.Plan
	if plan == "" {
		plan = "unknown"
	}
	fmt.Fprintf(w, "  visibility: %s (declared %s), plan %s\n",
		termsafe.Sanitize(remoteStatusWord(a.Visibility)), termsafe.Sanitize(remoteStatusWord(a.DeclaredVisibility)),
		termsafe.Sanitize(plan))
	if len(a.RequiredChecks) > 0 {
		fmt.Fprintf(w, "  required checks: %s\n", termsafe.Sanitize(strings.Join(a.RequiredChecks, ", ")))
	}
	ok := 0
	for _, f := range a.Findings {
		if f.State == "ok" {
			ok++
			continue
		}
		line := fmt.Sprintf("  setting:  %s: %s -> %s [%s]", f.Setting, f.Current, f.Target, f.State)
		if f.Note != "" {
			line += " " + f.Note
		}
		fmt.Fprintln(w, termsafe.Sanitize(line))
	}
	fmt.Fprintf(w, "  baseline: %d settings at their target\n", ok)
	for _, n := range a.Notes {
		fmt.Fprintf(w, "  workflow: %s\n", termsafe.Sanitize(n))
	}
}

// remoteStatusWord words a toggle abcd could not read. "unknown" and "disabled"
// need opposite responses, so they are never collapsed into one word.
func remoteStatusWord(s string) string {
	if s == "" {
		return "unknown"
	}
	return s
}

// installOptionsFromFlags validates the install flags and builds InstallOptions.
// Only explicitly-set value flags become overrides; unset values fall through to
// the prompter (interactive) or its default (non-interactive).
func installOptionsFromFlags(cmd *cobra.Command, yes, adopt, refuseAdopt, dev, attribution, allowStale bool, binDir, visibility, docsTarget, oracleBackend, scanDeep string) (ahoy.InstallOptions, error) {
	opts := ahoy.InstallOptions{Yes: yes, Dev: dev, Attribution: attribution, BinDir: binDir, AllowStaleBinary: allowStale}
	if adopt && refuseAdopt {
		return opts, fmt.Errorf("abcd ahoy install: --adopt and --refuse-adopt are mutually exclusive")
	}
	switch {
	case adopt:
		v := true
		opts.Adopt = &v
	case refuseAdopt:
		v := false
		opts.Adopt = &v
	}
	overrides := map[string]string{}
	set := func(key, val string, allowed []string) error {
		if !cmd.Flags().Changed(flagName(key)) {
			return nil
		}
		if len(allowed) > 0 && !contains(allowed, val) {
			return fmt.Errorf("abcd ahoy install: --%s must be one of %s", flagName(key), strings.Join(allowed, " | "))
		}
		overrides[key] = val
		return nil
	}
	if err := set("visibility", visibility, ahoy.VisibilityChoices()); err != nil {
		return opts, err
	}
	// claude_md and both are read in a saved setting but never written, so the
	// flag refuses them with the core's one explanation (itd-2610030814013772).
	if cmd.Flags().Changed("docs-target") {
		if why, retired := ahoy.RetiredDocsTarget(docsTarget); retired {
			return opts, fmt.Errorf("abcd ahoy install: --docs-target %s is refused: %s", docsTarget, why)
		}
	}
	if err := set("docs_target", docsTarget, ahoy.DocsTargetWritable()); err != nil {
		return opts, err
	}
	if err := set("oracle_backend", oracleBackend, ahoy.OracleBackendChoices()); err != nil {
		return opts, err
	}
	if err := set("scan_deep", scanDeep, ahoy.ScanDeepChoices()); err != nil {
		return opts, err
	}
	if len(overrides) > 0 {
		opts.ValueOverrides = overrides
	}
	return opts, nil
}

// flagName maps an override key to its CLI flag name (underscore -> dash).
func flagName(key string) string { return strings.ReplaceAll(key, "_", "-") }

func contains(set []string, v string) bool {
	for _, s := range set {
		if s == v {
			return true
		}
	}
	return false
}

func symlinkNote(r ahoy.UninstallReceipt) string {
	if r.Symlink.Removed {
		return "removed " + r.Symlink.Target
	}
	return r.Symlink.Note
}

// optionalSkipReason says, for one optional gap --yes left alone, why only an
// answered prompt writes it. The ids are the core's own (ahoy.optionalGapIDs),
// so an id this switch does not know renders no reason rather than a wrong one.
func optionalSkipReason(id string) string {
	switch id {
	case ahoy.UnrecordedGapID:
		return "it records who you commit as, which only you answer, so it is only written against a prompt answered at a terminal"
	case ahoy.LegacyPinGapID:
		return "moving the stored identity writes to your home directory and removes a committed file, so it is only done against a prompt answered at a terminal"
	case ahoy.StatusLineOfferGapID:
		return "the status line rewrites a setting of the host harness and takes element choices, so it is only written against an answered prompt"
	case ahoy.OracleRoutingMachineGapID, ahoy.OracleRoutingRepoGapID:
		return "a routing table decides which model every delegated step asks for, so abcd's proposal is only accepted against an answered prompt"
	case ahoy.DrainRuleOfferGapID:
		return "the drain eligibility record decides what an unattended agent may change in this repository, so it is only added against a prompt answered at a terminal"
	case ahoy.ConventionsRetireGapID:
		return "an agent tool's own conventions file that only repeats AGENTS.md is removed from the project only against a prompt answered at a terminal"
	case ahoy.ReadmeOfferGapID:
		return "which parts of README.md abcd keeps current is the owner's choice, so abcd writes none until --readme-parts or the README question answers it"
	case ahoy.SessionsOfferGapID:
		return "whether the team edits its brief live, and where sessions may run, is the owner's choice, so abcd records nothing until --live-sessions or the question answers it"
	case ahoy.HooksArmGapID:
		return "core.hooksPath chooses every hook git runs in this clone, so it is only set against a prompt answered at a terminal; or run " + ahoy.ArmHooksCommand
	case ahoy.IgnoreLineGapID:
		return "replacing the line /.abcd/ lets git commit what it keeps out, so it is only done against a prompt answered at a terminal"
	}
	return ""
}

// installToolNames validates the --install-tool names against the tools
// `ahoy install` checks for, refusing any other with the names it accepts.
func installToolNames(names []string) (map[string]bool, error) {
	accepted := map[string]bool{}
	for _, n := range ahoy.DependencyTools {
		accepted[n] = true
	}
	named := map[string]bool{}
	for _, n := range names {
		n = strings.TrimSpace(n)
		if !accepted[n] {
			return nil, &exitError{Code: 2, Msg: fmt.Sprintf("abcd ahoy install: an --install-tool name is not a tool ahoy install checks for (the name is not repeated here); it checks for %s (nothing read, nothing written)",
				strings.Join(ahoy.DependencyTools, ", "))}
		}
		named[n] = true
	}
	return named, nil
}

// toolConfirm is the CLI's answer to the explain-then-install question
// (itd-63). It is deliberately narrower than the category prompter: a piped
// answer approves categories (iss-167), but installing a program is asked only
// of a person at a terminal, or answered by naming the tool with
// --install-tool, which is how a host relays the answer its own question tool
// got. --yes never installs a tool. Every no carries the way to say yes.
func toolConfirm(p ahoy.Prompter, named map[string]bool, yes bool, w io.Writer) tools.Confirm {
	confirm := askToolAtTerminal(p, yes, w, func(e tools.Explanation) string { return "name it with --install-tool " + e.Tool })
	return func(e tools.Explanation) tools.Answer {
		if named[e.Tool] {
			return tools.Answer{Yes: true, Why: "named with --install-tool"}
		}
		return confirm(e)
	}
}

// terminalToolConfirm is the install question at a verb with no
// --install-tool: the gh offer at ahoy remote apply (the product thinker's
// DQ3 ruling, 2026-09-29). Its only yes is one typed at a terminal; --yes, a
// piped stream and a caller with no terminal each decline, carrying the
// by-hand install the person can make themselves (the URL, the sha256 to check
// and where the program goes: never a step that needs admin rights).
func terminalToolConfirm(p ahoy.Prompter, yes bool, w io.Writer) tools.Confirm {
	return askToolAtTerminal(p, yes, w, func(e tools.Explanation) string { return "install it yourself: " + e.ManualText() })
}

// askToolAtTerminal asks the install question of a person at a terminal and
// declines everywhere else. otherwise names the other way to a yes, for every
// decline to carry. The explanation and the exact step are shown before the
// question, and the step is announced as it starts.
func askToolAtTerminal(p ahoy.Prompter, yes bool, w io.Writer, otherwise func(tools.Explanation) string) tools.Confirm {
	return func(e tools.Explanation) tools.Answer {
		if yes {
			return tools.Answer{Why: "--yes never installs a tool; " + otherwise(e) + ", or run without --yes at a terminal"}
		}
		if dp, ok := p.(*drawnPrompter); ok {
			// The question is its one line; the explanation is its material,
			// which ? shows (itd-2610240823055889, criterion 6).
			if !dp.confirmTool(e.Tool, strings.Join(e.Lines(), "\n")+"\nInstall "+e.Tool+" now: "+e.StepText()+"?") {
				return tools.Answer{Why: "answered no at the terminal"}
			}
			fmt.Fprintf(w, "downloading %s; nothing is written until it passes its check\n", e.Tool)
			return tools.Answer{Yes: true, Why: "answered yes at the terminal"}
		}
		sp, ok := p.(*stdinPrompter)
		if !ok || !sp.tty {
			return tools.Answer{Why: "no terminal to ask at: abcd installs a tool only on an answer typed at a terminal; " + otherwise(e)}
		}
		for _, line := range e.Lines() {
			fmt.Fprintln(w, termsafe.Sanitize(line))
		}
		if sp.r.Confirm(w, fmt.Sprintf("Install %s now: %s? [y/N] ", e.Tool, e.StepText())) {
			fmt.Fprintf(w, "downloading %s; nothing is written until it passes its check\n", e.Tool)
			return tools.Answer{Yes: true, Why: "answered yes at the terminal"}
		}
		return tools.Answer{Why: "answered no at the terminal"}
	}
}

// newPrompter returns the stdin-reading prompter. On a terminal it is the
// interactive path, unchanged. When stdin is NOT a terminal the same prompter
// reads the piped answers (iss-167): `yes | abcd ahoy install` is what a host
// agent reaches for, and a TTY-only prompt turned every such answer into a
// decline, so the interactive path could not be driven at all. One answer
// answers one question, and the questions come in a fixed order
// (ahoy.categoryPromptOrder), so a piped stream lines up with them.
//
// The safe default survives: answers that run out — an empty pipe, a closed
// stdin, /dev/null — read as EOF, and EOF declines every confirm and takes the
// default for every prompt, exactly as the refusing prompter did.
func newPrompter(cmd *cobra.Command) ahoy.Prompter {
	in := cmd.InOrStdin()
	if in == nil {
		return ahoy.RefusingPrompter{}
	}
	// With stdin, stdout and stderr all terminals the questions are drawn
	// (spc-2610030911534855); anywhere else the stream below reads them.
	cwd, _ := os.Getwd()
	if t, notes, ok := drawnTerminal(in, cmd.OutOrStdout(), cmd.ErrOrStderr(), cwd); ok {
		for _, n := range notes {
			fmt.Fprintln(cmd.ErrOrStderr(), noteLine(n))
		}
		return &drawnPrompter{setupQuestions: setupQuestions{cwd: cwd, w: t.Out}, term: t}
	}
	p := &stdinPrompter{r: ask.NewLines(in), w: cmd.ErrOrStderr()}
	if f, ok := in.(*os.File); ok && term.IsTerminal(f) {
		p.tty = true
	}
	return p
}

// stdinPrompter is the Prompter: it reads answers from stdin, whether a human
// types them or a caller pipes them in.
type stdinPrompter struct {
	r *ask.Lines
	w io.Writer
	// tty records that a human is answering: the terminal echoes their own
	// typing, so the prompter must not echo it a second time. Off a terminal
	// nothing echoes, so the prompter writes the answer it read — a piped run
	// leaves a transcript of what was asked and what it was answered, instead
	// of a column of unanswered-looking questions.
	tty bool
	// yesApproved records an install run under --yes, which approves each kind
	// of change and chooses no value; yesTold that the run has said so, once,
	// above the first value question it still asks.
	yesApproved, yesTold bool
	// cwd is the repository the install runs in, so each question's help is
	// the one core gives for it (ahoy.HelpIn); empty, the help is the same
	// in every repository.
	cwd string
}

// echo reports the answer read off a non-terminal stdin. The bytes come from
// the caller, so they are sanitised before reaching the terminal.
func (p *stdinPrompter) echo(answer string) {
	if p.tty {
		return
	}
	if answer == "" {
		answer = "<no answer>"
	}
	fmt.Fprintf(p.w, "%s\n", termsafe.Sanitize(answer))
}

// AtTerminal reports whether a person is answering at a terminal, which makes
// the prompter an ahoy.TerminalPrompter: the questions abcd asks only of a
// person (whether to change who commits, itd-131, whether to record the drain
// eligibility rule, and whether to remove a tool's own conventions file that
// only repeats AGENTS.md) are never put to a pipe.
func (p *stdinPrompter) AtTerminal() bool { return p.tty }

// Plan puts the plan screen to a person typing at a terminal, which makes
// the stdin door an ahoy.PlanPrompter there: the plan in counts, then its one
// line, and ? lists every item the counts count and what each answer does
// before asking again. Off a terminal the
// plan is not put (asked false): a piped stream answers the approvals one
// by one, in their fixed order, as before.
func (p *stdinPrompter) Plan(plan ahoy.SetupPlan) (ahoy.PlanChoice, bool) {
	if !p.tty {
		return "", false
	}
	q := ahoy.SetupPlanQuestion(0, plan)
	for _, b := range q.Material {
		if b.Kind == question.KindList {
			for _, it := range b.Items {
				fmt.Fprintf(p.w, "  - %s\n", termsafe.Sanitize(it))
			}
			continue
		}
		fmt.Fprintf(p.w, "\n%s\n", termsafe.Sanitize(b.Text))
	}
	for {
		line, err := p.r.Ask(p.w, fmt.Sprintf("\n%s [proceed/customise/cancel] %s: ", q.Ask, ahoy.ExplainHint))
		if line == "?" {
			writeInFull(p.w, planInFullHeading, ahoy.PlanInFull(plan))
			for _, o := range q.Options {
				fmt.Fprintf(p.w, "  %s — %s\n", strings.ToLower(o.Label), o.Meaning)
			}
			continue
		}
		if c, ok := ahoy.PlanChoiceOf(line); ok {
			return c, true
		}
		// A bare Enter is no answer, as at every [y/N] question here: the
		// screen asks again, and end of input cancels.
		if line == "" && err == nil {
			fmt.Fprint(p.w, "Type proceed, customise or cancel.\n")
			continue
		}
		return ahoy.PlanCancel, true
	}
}

// Confirm asks question on a line. It offers no ?, so what the drawn question
// lists behind one, the commit-checks question's hooks or the files a yes to
// the /.abcd/ line uncovers, is written above it. The question can carry the
// repository's own names, so it is made safe for the terminal.
func (p *stdinPrompter) Confirm(question string) bool {
	heading, full := confirmInFull(ahoy.SetupConfirmQuestion(0, question).ID, p.cwd)
	writeInFull(p.w, heading, full)
	line, _ := p.r.Ask(p.w, wholeLines(summaryFrame(p.w, false), question)+" [y/N] ")
	p.echo(strings.ToLower(line))
	return ask.Yes(line)
}

// Prompt renders core's canonical explanation of the question above it (what
// is being decided, then what each answer means), so the person answering, or
// the host agent relaying the question to them, reads abcd's own words rather
// than inventing them (iss-163). The question line itself is unchanged, so a
// scripted answer stream and a transcript still line up with it. A key core
// has no help for is asked bare: the door never writes help of its own.
func (p *stdinPrompter) Prompt(key string, choices []string, def string) string {
	if h, ok := ahoy.HelpIn(p.cwd, key); ok {
		p.help(h)
	}
	return p.ask(key, choices, def)
}

// PromptHelped asks the value question h with the help a run built for it,
// which makes the prompter an ahoy.HelpedPrompter: the help Prompt prints,
// then its current setting and the lines an answer would write here, or why
// it writes none (spc-2610031704338417). The question line is Prompt's, so a
// transcript lines up as before. The example is read from the repository, so
// every line is sanitised.
func (p *stdinPrompter) PromptHelped(h ahoy.PromptHelp, choices []string, def string) string {
	p.help(h)
	if h.Now != "" {
		fmt.Fprintf(p.w, "  %s %s\n", question.Default.NowPrefix, termsafe.Sanitize(h.Now))
	}
	if intro := h.ExampleIntro(); intro != "" {
		fmt.Fprintf(p.w, "  %s\n", termsafe.Sanitize(intro))
	}
	for _, ln := range h.Example {
		fmt.Fprintf(p.w, "    %s\n", termsafe.Sanitize(ln))
	}
	return p.ask(h.Key, choices, def)
}

// help prints core's explanation of a value question above it.
func (p *stdinPrompter) help(h ahoy.PromptHelp) {
	if h.Flag != "" && p.yesApproved && !p.yesTold {
		p.yesTold = true
		fmt.Fprintf(p.w, "\n%s\n", ahoy.YesStillAsksValues)
	}
	fmt.Fprintf(p.w, "\n%s\n", h.About)
	for _, c := range h.Choices {
		fmt.Fprintf(p.w, "  %s — %s\n", c.Value, c.Meaning)
	}
	if hint := h.FlagHint(); hint != "" {
		fmt.Fprintf(p.w, "  (%s)\n", hint)
	} else if h.ChangeLater != "" {
		fmt.Fprintf(p.w, "  (%s %s)\n", question.Default.ChangeLaterPrefix, h.ChangeLater)
	}
}

// ask writes the question line and reads its answer: the default for an
// empty line or end of input.
func (p *stdinPrompter) ask(key string, choices []string, def string) string {
	line, _ := p.r.Ask(p.w, fmt.Sprintf("%s (%s) [%s]: ", key, strings.Join(choices, "/"), def))
	p.echo(line)
	if line == "" {
		return def
	}
	return line
}

// captureLedgerRoot is the shared front-door step for every `capture` verb: the
// checkout whose ledger the verb acts on, resolved from the working directory
// rather than taken to BE it.
//
// Every verb below used to build its request with `RepoRoot: cwd`, which the
// core reads as an explicit root and therefore never resolves. A verb run from a
// subdirectory then addressed a ledger that was not there — silently in both
// directions: a read reported open 0 against a populated checkout, and a write
// minted a second ledger under the subdirectory and reported success with a
// repo-relative path nothing about which looked unusual. Records filed that way
// are invisible to every gate that reads the real ledger, to the release cut,
// and to whoever filed them (iss-2609090951291524). capture.LedgerRoot owns the
// resolution and owns the refusals; this is the door that calls it, the way the
// reading verbs already resolve their toplevel before they call.
//
// The stray-ledger note rides the same step, on stderr, for the reason
// historyStore prints its own diagnostics there: a resolution that silently
// steps over a store the defect already minted would leave those records where
// nothing will ever look again. It REPORTS and moves nothing — no verb here
// migrates a record, and the bare board stays read-only.
func captureLedgerRoot(cmd *cobra.Command) (string, error) {
	return ledgerRootFor(cmd, "abcd capture")
}

// ledgerRootFor is captureLedgerRoot for any verb that reads the ledger, its
// refusals and notes prefixed with that verb (`abcd drain` reads the same
// ledger through the same resolution).
func ledgerRootFor(cmd *cobra.Command, verb string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root, err := capture.LedgerRoot(cwd)
	if err != nil {
		msg := verb + ": " + err.Error() + " (nothing read, nothing written)"
		if verb != "abcd capture" {
			// The drain reads the ledger through this door too; its codes are
			// step 4's (spc-2610301431108175), so its refusal stays uncoded here.
			return "", &exitError{Code: 2, Msg: msg}
		}
		return "", refused(2, refusal.CaptureOutsideCheckout, msg)
	}
	for _, note := range strayStoreNotes(cwd, root, capture.LedgerRelPath, "ledger") {
		fmt.Fprintf(cmd.ErrOrStderr(), "%s: %s\n", verb, termsafe.Sanitize(note))
	}
	// The ledger is per checkout, so every verb says which one it addressed
	// (iss-2609202053570475): a record filed in another worktree is otherwise
	// "not found" here with nothing naming where "here" is. The text render
	// says it on stderr as the run ends (sayLedger), after the summary and
	// ahead of a refusal's message, so a refusal carries it too; --json
	// carries it as the envelope's `ledger` member instead (renderLedger).
	if asJSON, _ := cmd.Flags().GetBool("json"); !asJSON {
		id := ledgerIdentityOf(root)
		sayLedger(cmd, fmt.Sprintf("%s: ledger of %s%s",
			verb, termsafe.Sanitize(id.Checkout), branchPhrase(id.Branch)))
	}
	return root, nil
}

// ledgerIdentity names the checkout whose ledger a verb addressed and the
// branch checked out there (iss-2609202053570475). The checkout is home-
// relative where it can be, and its directory name where it cannot, so the line
// never carries an absolute path (iss-2609251823560369).
type ledgerIdentity struct {
	Checkout string `json:"checkout"`
	Branch   string `json:"branch"`
}

// ledgerIdentityOf reads root's identity: its home-redacted path, and the
// branch git reports ("HEAD" when detached, "" when git cannot answer).
//
// A checkout outside HOME survives RedactHome whole, and printed whole it is an
// absolute local path in output a person pastes elsewhere. fsutil.DisplayPath
// reduces it to its directory name instead, the rule scrubPaths applies to an
// absolute path outside both identity roots, so the two surfaces agree on what
// is safe to print.
func ledgerIdentityOf(root string) ledgerIdentity {
	// symbolic-ref answers on an unborn branch too, where rev-parse cannot; it
	// fails only when HEAD is detached, which rev-parse then names.
	branch, err := gitutil.Run(root, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		if head, herr := gitutil.Run(root, "rev-parse", "--abbrev-ref", "HEAD"); herr == nil {
			branch = head
		} else {
			branch = ""
		}
	}
	return ledgerIdentity{Checkout: fsutil.DisplayPath(root), Branch: branch}
}

// branchPhrase renders the branch half of the identity line.
func branchPhrase(branch string) string {
	switch branch {
	case "":
		return " (branch unknown)"
	case "HEAD":
		return " (detached HEAD)"
	}
	return " on branch " + termsafe.Sanitize(branch)
}

// renderLedger is render for a capture verb: the --json envelope gains a
// `ledger` member naming the checkout and branch addressed, appended after the
// result's own members, and the text render is unchanged (captureLedgerRoot
// says it on stderr, sayLedger).
func renderLedger(w io.Writer, asJSON bool, root string, v any, text func(io.Writer)) error {
	if !asJSON {
		text(w)
		return nil
	}
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	ident, err := json.Marshal(ledgerIdentityOf(root))
	if err != nil {
		return err
	}
	// json.Marshal emits compact JSON, so an object result is exactly the bytes
	// between its own braces and the member is appended before the closing one,
	// keeping the result's member order. A result that is not an object has no
	// member to carry the identity, and dropping it silently would ship the
	// envelope without the one thing it exists to say — so it is an error.
	n := len(body)
	if n < 2 || body[0] != '{' || body[n-1] != '}' {
		return fmt.Errorf("internal: a capture verb's --json result must be an object to carry its ledger member, got %T", v)
	}
	sep := ","
	if n == 2 {
		sep = ""
	}
	body = append(append(append(body[:n-1:n-1], []byte(sep+`"ledger":`)...), ident...), '}')
	var buf bytes.Buffer
	if err := json.Indent(&buf, body, "", "  "); err != nil {
		return err
	}
	buf.WriteByte('\n')
	return writeDocument(w, buf.Bytes(), docOne, renderStyle)
}

// strayStoreNotes names a record store sitting BELOW the checkout root, between
// the caller and it — the exact deposit an unresolved front door leaves behind
// (iss-2609090951291524 for the ledger, iss-2609091707224329 for the decision
// store), and the one place a front door can name with certainty and at no cost.
//
// It is one walk for every store: `relPath` is the store's repo-relative
// directory and `noun` is what it is called in the note, because the shape of
// the deposit and what is owed the person standing over it do not vary by
// family.
//
// The walk is bounded to the chain from cwd up to (not including) the root, so
// it fires for the person who created the stray store, on their next run from
// the directory that created it. A sweep of the whole checkout would find stray
// stores this walk cannot see; that belongs to a lint rule that reads the tree,
// not to a verb that has one directory to look at.
//
// The note STATES what is there and never accuses: a checkout can hold a store
// below its root on purpose (this repository's own cold-reading eval fixtures
// hold a ledger), and only the person standing in it can tell a fixture from an
// orphan. What the note owes them is the fact that two stores exist and which
// one the verb just used.
func strayStoreNotes(cwd, root, relPath, noun string) []string {
	dir, err := filepath.EvalSymlinks(cwd)
	if err != nil {
		dir = filepath.Clean(cwd)
	}
	top, err := filepath.EvalSymlinks(root)
	if err != nil {
		top = filepath.Clean(root)
	}
	// The root is recognised by identity, not spelling: on a case-insensitive
	// filesystem the caller's directory can name the root in another case, which
	// EvalSymlinks keeps, and a string comparison would walk past the root and
	// report its own store as a stray one (iss-2609260057123452).
	topInfo, topErr := os.Stat(top)
	isTop := func(d string) bool {
		if d == top {
			return true
		}
		if topErr != nil {
			return false
		}
		fi, err := os.Stat(d)
		return err == nil && os.SameFile(fi, topInfo)
	}
	var strays []string
	for !isTop(dir) {
		store := filepath.Join(dir, filepath.FromSlash(relPath))
		if fi, statErr := os.Stat(store); statErr == nil && fi.IsDir() {
			strays = append(strays, store)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	// Paths are named relative to the root as the caller spelt it, when the walk
	// reached it, so a case-variant spelling does not read as "../<root>/...".
	base := top
	if isTop(dir) {
		base = dir
	}
	var notes []string
	for _, store := range strays {
		rel, relErr := filepath.Rel(base, store)
		if relErr != nil {
			rel = store
		}
		notes = append(notes, indefiniteArticle(noun)+" "+noun+" also exists below the checkout root, at "+filepath.ToSlash(rel)+
			" — this verb addressed the checkout's "+noun+" and left that one untouched; records filed there reach no gate and no release cut")
	}
	return notes
}

// indefiniteArticle picks the article for a store noun the note names. It exists
// because the note is composed from a caller-supplied noun and "a intent store"
// is what a bare "a " produces for the intent family. The rule is the written
// one — the vowel-letter test — which is exact over the closed set of nouns this
// package passes ("ledger", "decision store", "intent store", "research store")
// and is not asked to judge prose it has never been given.
func indefiniteArticle(noun string) string {
	if noun == "" {
		return "a"
	}
	switch noun[0] {
	case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
		return "an"
	}
	return "a"
}

// newCaptureCommand builds the `capture` sub-tree — the write side of the issue
// ledger. Bare `capture` renders read-only status; a free-text positional
// appends an issue; list/resolve/wontfix/promote are thin consumers of capture
// core.
func newCaptureCommand(asJSON *bool) *cobra.Command {
	var severity, category, source, slug, foundDuring, foundAt, lapsedAt, remedy, blockedBy, captureProductionMode string
	var fixed, fixedImpact, captureShow string
	var reportedIn []string

	captureCmd := &cobra.Command{
		Use: "capture [text]",
		Long: "File an issue from quoted text, or show the ledger bare.\n\n" +
			"Bare, abcd capture writes nothing: it counts the open issues, by severity, the resolved and\n" +
			"the wontfix, and the reading items nobody has answered, with a short warning for records the\n" +
			"reader refused or that are not committed. abcd capture list --open (or --major, …) lists the\n" +
			"rows, abcd capture list --skipped the refused records, and abcd capture --show reading the\n" +
			"reading items; --json carries every count, recent issue and outstanding item.\n\n" +
			ledgerDecisionRule + ideateRoutingRule,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := captureLedgerRoot(cmd)
			if err != nil {
				return err
			}
			if cmd.Flags().Changed(captureShowFlag) {
				switch {
				case len(args) > 0:
					return refused(2, refusal.UsageExtraArgument, "capture: --show lists what the bare board counts and files nothing; give it without text")
				case captureShow != captureShowReading:
					return refused(2, refusal.UsageInvalidFlagValue, "capture: --show takes "+captureShowReading+" (the value given is not repeated here)")
				case *asJSON:
					return refused(2, refusal.UsageFlagConflict, "capture: --show narrows the text to the reading items, and --json already carries every one of them; leave one out")
				}
				report, err := lint.ReadReadingOutstanding(repoRoot, capture.LedgerRelPath)
				if err != nil {
					return err
				}
				writeReadingItems(cmd.OutOrStdout(), report)
				return nil
			}
			if len(args) > 0 {
				if err := refuseSharedMainCheckout(cmd, "abcd capture", repoRoot); err != nil {
					return err
				}
			}
			// Bare invocation: read-only status render (never mutates).
			if len(args) == 0 {
				st, err := capture.Status(capture.StatusRequest{RepoRoot: repoRoot})
				if err != nil {
					return err
				}
				st = st.Shown()
				// The outstanding-readings report rides the same board. It is the
				// SAME function the lint rule calls, not a second scan: an item
				// nobody has answered has no state to sit in, and two readings of
				// that one question would be two answers to it.
				board, err := captureBoardOf(repoRoot, st)
				if err != nil {
					return err
				}
				// The text is a summary (capture_summary.go): the three counts, the
				// open issues by severity, the unanswered reading items counted,
				// and each doubt about a count as a short warning. The rows,
				// the skipped roster and each outstanding item are --json's.
				return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, board, func(w io.Writer) {
					var open []capture.Issue
					if l, lerr := capture.List(capture.ListRequest{RepoRoot: repoRoot, State: capture.StateOpen}); lerr == nil {
						open = l.Issues
					}
					writeSummary(w, captureBoardSummary(board, open), false)
				})
			}
			// Guard: a mistyped subcommand (e.g. `capture resovle iss-1 …`)
			// must not be swallowed as free text and filed. When the shape looks
			// like a subcommand call — a lone token, or a token followed by an
			// issue id — refuse and write nothing (unrecognized-input-never-
			// writes, iss-29): with a did-you-mean when a real sub-verb is near,
			// and with the sub-verb list when none is, because a far miss is a
			// subcommand call too (iss-2609091647589392). Genuine prose still files.
			if hint := recordReadHint("capture", args); hint != "" {
				return refused(2, refusal.UsageUnknownCommand, fmt.Sprintf(
					"unknown capture subcommand (the first argument, not repeated here); %s (nothing captured)", hint))
			}
			if sug, refuse := unrecognizedSubverb(cmd, args); refuse {
				if sug == "" {
					return refused(2, refusal.UsageUnknownCommand, fmt.Sprintf(
						"unknown capture subcommand (the first argument, not repeated here); the sub-verbs are: %s (nothing captured — reword the text if you meant to file it)",
						strings.Join(subverbNames(cmd), ", ")))
				}
				return refused(2, refusal.UsageUnknownCommand, fmt.Sprintf(
					"unknown capture subcommand (the first argument, not repeated here); did you mean %q? (nothing captured — reword the text if you meant to file it)",
					sug))
			}
			// Guard: a lone bare word near NO sub-verb fell through the
			// did-you-mean above and was filed as an issue
			// (iss-2608221328552172). A one-word positional is a sub-verb by
			// shape; only prose is issue text.
			if loneBareToken(args) {
				if args[0] == "" {
					return refused(2, refusal.UsageMissingArgument, "abcd capture: the issue text is empty (nothing captured)")
				}
				return refused(2, refusal.UsageUnknownCommand, "unknown capture subcommand (the first argument, not repeated here; nothing captured — a lone word is read as a sub-verb, never as issue text; issue text must contain a space, so write the whole sentence)")
			}
			// Every new issue carries a remedy (ruling BX3 of 2026-09-29): the
			// fix it proposes, one line. The machine value is refused from a
			// person, so it always means one of abcd's automatic filers wrote
			// the record (ruling H12). Refused before anything is written.
			if strings.TrimSpace(remedy) == "" {
				return refused(2, refusal.CaptureMissingRemedy, fmt.Sprintf(
					"abcd capture: --remedy is required — every new issue carries the fix it proposes, one line (--remedy \"<fix>\"); "+
						"%q is written only by abcd's automatic filers (nothing captured)", issueschema.MachineRemedy))
			}
			if issueschema.IsMachineRemedy(remedy) {
				return refused(2, refusal.CaptureRemedyMachineSpecific, fmt.Sprintf(
					"abcd capture: --remedy %q is the value abcd's automatic filers write when they have no fix, and a drain skips it; "+
						"name the fix the issue proposes (nothing captured)", issueschema.MachineRemedy))
			}
			// --fixed given names what fixed the finding; given empty it names
			// nothing, and is refused rather than read as no --fixed at all.
			if cmd.Flags().Changed("fixed") && strings.TrimSpace(fixed) == "" {
				return refused(2, refusal.CaptureInvalidInput,
					"abcd capture: --fixed names what fixed the finding, and it is empty (nothing captured)")
			}
			// Fast path: append a structured issue from the free-form text.
			text := strings.Join(args, " ")
			// The slug is NOT derived here. Deriving it from the raw text before
			// core redacts the inputs kebab-cases a /Users/<name>/… home path into
			// "users-<name>-…", where nothing looks like a path any more, so the
			// ledger redactor leaves the username in the committed filename even as
			// it scrubs the body (gh-485). Core derives from the redacted text when
			// this is empty; an explicit --slug is passed through and redacted there
			// too.
			req := capture.CaptureRequest{
				RepoRoot:    repoRoot,
				Text:        text,
				Severity:    capture.Severity(orDefault(severity, "minor")),
				Category:    capture.Category(orDefault(category, "observation")),
				Source:      capture.Source(orDefault(source, "user-observation")),
				Slug:        slug,
				FoundDuring: orDefault(foundDuring, "manual-capture"),
				FoundAt:     foundAt,
				LapsedAt:    lapsedAt,
				Remedy:      remedy,
				BlockedBy:   splitIDList(blockedBy),
				ReportedIn:  reportedIn,
				Fixed:       fixed,
				FixedImpact: fixedImpact,
			}
			if req.ProductionMode, err = resolveProductionMode(repoRoot, captureProductionMode, refusal.CaptureInvalidInput); err != nil {
				return err
			}
			// The filing-time match (itd-2609212137116617): configured through the
			// layered reader, run by core under the ledger lock, never a refusal.
			var matchRefused *match.Outcome
			req.Match, matchRefused = resolveMatch(cmd.ErrOrStderr(), "capture", repoRoot)
			// --lapsed-at has NO default and is never filled in for the caller: a
			// lapse capture that omits the instant records none. The refusal that
			// stood here is parked, not lifted (iss-2609091009111294): the instant stays
			// optional until the rethink of the reading work settles what a lapse
			// record must carry.
			res, err := capture.Capture(req)
			if err != nil {
				// A closed-set value is the caller's flag, so the refusal names
				// the flag and the set it accepts (iss-2608290810037524).
				var fv *capture.FieldValueError
				if errors.As(err, &fv) {
					return refused(2, refusal.UsageInvalidFlagValue, fmt.Sprintf("abcd capture: the --%s value is not accepted (it is not repeated here); accepted values: %s (nothing captured)",
						fv.Field, enumHelp(fv.Accepted)))
				}
				return captureRefusal("", err)
			}
			if res.Match == nil {
				res.Match = matchRefused
			}
			return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, res, func(w io.Writer) {
				fmt.Fprintf(w, "captured %s (%s) — %s\n", res.ID, res.Status, termsafe.Sanitize(res.Path))
				writeReportedIn(w, res.ReportedIn)
				renderMatch(w, res.Match)
				// Folder membership is a status only once the file is committed
				// (iss-2609100508570527): say so at the write, where it is cheap.
				if res.Uncommitted {
					fmt.Fprintf(w, "  uncommitted: the record is not in git yet — commit it, or no other branch, worktree or gate will see it\n")
				}
				// A nudge, never a refusal (iss-2609231156260287): a capture with
				// no location is legitimate, and it is also the shape a finding
				// filed into the wrong repository has.
				if res.NoLocation {
					fmt.Fprintf(cmd.ErrOrStderr(), "abcd capture: no --found-at given — the record names no location in this checkout, so nothing ties it to the repository it is filed into\n")
				}
				if res.HoldsCut {
					fmt.Fprintf(cmd.ErrOrStderr(), "abcd capture: %s is %s, so once committed it holds the next release cut until it is fixed, wontfixed or deferred with `abcd capture defer`\n", res.ID, orDefault(severity, "minor"))
				}
				// Redaction alters what the caller filed, so it is never silent: the
				// text on disk differs from the text handed in, and only the caller
				// can judge whether the redacted record still says what they meant.
				if res.Redacted > 0 {
					fmt.Fprintf(w, "  redacted %d span(s) before writing (home paths and identifiers are never committed); read what was written to see where words were replaced\n", res.Redacted)
				}
				if res.Degraded != "" {
					fmt.Fprintf(w, "  WARNING: %s\n", termsafe.Sanitize(res.Degraded))
				}
			})
		},
	}
	// Every closed enum's help NAMES ITS SET, rendered from the one copy in
	// core/issueschema. --severity always did; --category and --source did not,
	// and an operator who typed an unknown category had the accepted values in
	// neither the help nor the refusal (iss-2609100519128005).
	enumFlag(captureCmd.Flags(), &severity, "severity", "", "severity: ", issueschema.Severities, " (default minor)")
	enumFlag(captureCmd.Flags(), &category, "category", "", "issue category: ", issueschema.Categories, " (default observation)")
	enumFlag(captureCmd.Flags(), &source, "source", "", "surfacing channel: ", issueschema.Sources, " (default user-observation)")
	captureCmd.Flags().StringVar(&captureShow, captureShowFlag, "", "bare, list what the board counts: "+captureShowReading+" names each reading item nobody has answered, each held one and each tree not read")
	captureCmd.Flags().StringVar(&slug, "slug", "", "override the slug derived from the text")
	captureCmd.Flags().StringVar(&foundDuring, "found-during", "", "session/command context (default manual-capture)")
	captureCmd.Flags().StringVar(&foundAt, "found-at", "", "optional repo-relative path, which must exist in this checkout, or a conceptual location in words")
	// No default, deliberately: an unsupplied lapse time would default to the wall
	// clock at write-up, which is the one value the lapse log exists to rule out.
	captureCmd.Flags().StringVar(&lapsedAt, "lapsed-at", "", "RFC 3339 instant a discipline gave way (the lapse, not the write-up)")
	// The field `abcd drain` reads (itd-82 decision 6): required of every new
	// issue (ruling BX3 of 2026-09-29). A record filed before the rule carries
	// none, stays readable, and is listed by a drain as ineligible.
	captureCmd.Flags().StringVar(&remedy, "remedy", "", "the proposed fix, one line (required); `abcd capture remedy` rewrites it later")
	// The help names where the field is documented, as the refusal does: the
	// session behind iss-2609200951237670 found the key's shape by running
	// strings on the binary, with two documents already carrying it.
	captureCmd.Flags().StringVar(&blockedBy, "blocked-by", "", capture.BlockedByFlagHelp)
	captureCmd.Flags().StringArrayVar(&reportedIn, reportedInFlag, nil, reportedInFlagHelp)
	// A closed choice, refused outright outside the vocabulary — the same shape
	// as --severity. There is no flag for `origin`: a capture is
	// researcher-authored by construction (itd-178).
	productionModeFlag(captureCmd.Flags(), &captureProductionMode, productionModeLead, productionModeTail)
	// A finding the change at hand fixes is filed and resolved in one command
	// (criterion 9 of itd-2611251831138387): capture's and resolve's checks are
	// all made first and the record is written straight into resolved/, so a
	// refusal writes nothing and the change's Resolves: trailer is accepted.
	captureCmd.Flags().StringVar(&fixed, "fixed", "", "what fixed the finding in the change at hand: the record is written straight into resolved/ (needs --impact)")
	enumFlag(captureCmd.Flags(), &fixedImpact, "impact", "", "with --fixed, the product impact the resolved record carries: ", changelog.ImpactNames(), "")
	captureCmd.AddCommand(newCaptureOwedCommand(asJSON))

	// list — the earned SD001 exception: a filter flag is REQUIRED. A state,
	// a severity (alone it means the open issues) or both list the matching
	// rows, and a severity narrows --json to them. --skipped lists the records
	// the reader refused instead.
	var lsOpen, lsResolved, lsWontfix, lsAll, lsSkipped bool
	lsSeverity := map[capture.Severity]*bool{}
	listCmd := &cobra.Command{
		Use:  "list (--open | --resolved | --wontfix | --all | --skipped) [--critical] [--major] [--minor] [--nitpick]",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			repoRoot, err := captureLedgerRoot(cmd)
			if err != nil {
				return err
			}
			var severities []capture.Severity
			for _, sv := range captureSeverities {
				if *lsSeverity[sv] {
					severities = append(severities, sv)
				}
			}
			if lsSkipped {
				if len(severities) > 0 || lsOpen || lsResolved || lsWontfix || lsAll {
					return refused(2, refusal.UsageFlagConflict, "capture list: --skipped lists the records the reader refused, across every state; give it alone")
				}
				res, err := capture.List(capture.ListRequest{RepoRoot: repoRoot, State: capture.StateAll})
				if err != nil {
					return err
				}
				res = res.Shown()
				return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, res, func(w io.Writer) {
					writeSkippedRecords(w, res.Skipped)
				})
			}
			if len(severities) > 0 && !lsOpen && !lsResolved && !lsWontfix && !lsAll {
				lsOpen = true
			}
			state, err := listState(lsOpen, lsResolved, lsWontfix, lsAll)
			if err != nil {
				return err
			}
			res, err := capture.List(capture.ListRequest{RepoRoot: repoRoot, State: state})
			if err != nil {
				return err
			}
			res = res.Shown()
			if len(severities) > 0 {
				res.Issues = filterSeverities(res.Issues, severities)
				if res.Issues == nil {
					res.Issues = []capture.Issue{}
				}
			}
			return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, res, func(w io.Writer) {
				writeSummary(w, captureRowsSummary(state, severities, res), false)
			})
		},
	}
	listCmd.Flags().BoolVar(&lsOpen, "open", false, "issues currently in open/, one row each")
	listCmd.Flags().BoolVar(&lsResolved, "resolved", false, "issues currently in resolved/, one row each")
	listCmd.Flags().BoolVar(&lsWontfix, "wontfix", false, "issues currently in wontfix/, one row each")
	listCmd.Flags().BoolVar(&lsAll, "all", false, "issues across all three states, one row each")
	listCmd.Flags().BoolVar(&lsSkipped, "skipped", false, "the records the reader refused, each with its path, the layer that refused it and the error")
	for _, sv := range captureSeverities {
		lsSeverity[sv] = listCmd.Flags().Bool(string(sv), false, "list the "+string(sv)+" issues, one row each (alone: the open ones); combines with the other severities and a state")
	}
	captureCmd.AddCommand(listCmd)

	// mentions — the advisory listing (iss-2609100507421759). Strictly
	// read-only: it reads the default branch's history and the ledger, and
	// resolves nothing. The operator reads the row and decides; that division is
	// the point, and it is why this is a listing rather than a lint that closes
	// records.
	var mentionsRef string
	var mentionsCode, mentionsRecord bool
	mentionsCmd := &cobra.Command{
		Use:  "mentions [--ref <branch>] [--code | --record]",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if mentionsCode && mentionsRecord {
				return refused(2, refusal.UsageFlagConflict, "capture mentions: --code lists the issues named in code and --record those named in a record; give one of them")
			}
			repoRoot, err := captureLedgerRoot(cmd)
			if err != nil {
				return err
			}
			res, err := capture.Mentions(capture.MentionsRequest{RepoRoot: repoRoot, Ref: mentionsRef})
			if err != nil {
				return captureRefusal("mentions", err)
			}
			// The text is a summary (capture_summary.go): the count, the walk
			// beneath it, a tree by how each issue was named; --code and
			// --record list the rows. --json carries every row and its evidence.
			return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, res, func(w io.Writer) {
				switch {
				case mentionsCode:
					writeSummary(w, mentionRowsSummary(res, capture.StrengthTree, "code"), false)
				case mentionsRecord:
					writeSummary(w, mentionRowsSummary(res, capture.StrengthRecord, "record"), false)
				default:
					writeSummary(w, mentionsSummary(res), false)
				}
			})
		},
	}
	mentionsCmd.Flags().StringVar(&mentionsRef, "ref", "", "history to walk (default: the repository's default branch)")
	mentionsCmd.Flags().BoolVar(&mentionsCode, "code", false, "list the issues a commit named while changing something outside the ledger, one row each")
	mentionsCmd.Flags().BoolVar(&mentionsRecord, "record", false, "list the issues named only by commits that touched the record, one row each")
	captureCmd.AddCommand(mentionsCmd)

	// resolve — open -> resolved with a note, a required product impact, and
	// optional resolved_by provenance (spc-25): the intent, spec, or commit
	// that fixed it.
	var resolveImpact, resolveByIntent, resolveBySpec, resolveByCommit, resolveShippedIn string
	var resolveGrounds, resolveModeRestamp string
	var resolveDryRun bool
	resolveCmd := &cobra.Command{
		Use:  "resolve <iss-N> <note> --impact <additive|breaking|fix|internal> [--grounds \"<token>: <text>\"] [--intent itd-N] [--spec spc-N] [--commit sha] [--shipped-in vX.Y.Z] [--dry-run]",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := captureLedgerRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd capture resolve", repoRoot); err != nil {
				return err
			}
			req := capture.ResolveRequest{
				RepoRoot: repoRoot, ID: args[0], Resolution: args[1], Impact: resolveImpact,
				ByIntent: resolveByIntent, BySpec: resolveBySpec, ByCommit: resolveByCommit,
				ShippedIn: resolveShippedIn, Grounds: resolveGrounds,
				ProductionMode: resolveModeRestamp,
			}
			// The real run plans first, so it refuses exactly as its dry run
			// did, then stands on the dry run's receipt (iss-2611281623098395).
			planned, plan, err := capture.PlanResolve(req)
			if errors.Is(err, capture.ErrUnknownIssueID) {
				err = peerHeldRefusal(repoRoot, "abcd capture resolve: ", args[0], refusal.None, err)
			}
			if err != nil {
				return captureRefusal("resolve", err)
			}
			gate, err := newPreviewGate(cmd, args, repoRoot, plan)
			if err != nil {
				return err
			}
			if resolveDryRun {
				return renderTransitionPreview(cmd, *asJSON, repoRoot, gate, planned, plan)
			}
			if err := gate.admit(); err != nil {
				return err
			}
			res, err := capture.Resolve(req)
			if err != nil {
				return captureRefusal("resolve", err)
			}
			emitRelinkError(cmd.ErrOrStderr(), "capture resolve", res.RelinkError, "record-lint's links_resolve names each link left behind")
			return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, res, func(w io.Writer) {
				fmt.Fprintf(w, "%s  %s -> %s — %s%s\n", res.ID, res.FromStatus, res.ToStatus, termsafe.Sanitize(res.Path), resolvedByNote(res.ResolvedBy))
				emitRedactionNote(w, res.Redacted, res.Degraded)
				emitRelinked(w, res.Relinked)
			})
		},
	}
	// resolved/ is gated by issue_impact_valid: the record carries the product
	// judgement the version derivation reads, and there is no default. The flag is
	// mandatory in effect — the core (capture.Resolve -> changelog.ParseImpact)
	// refuses an empty impact — but it is not marked cobra-required, to keep the
	// tree's no-required-flags invariant (TestLiveTreeMarksNoFlagRequired): the
	// requirement is enforced semantically in the core, not by a usage annotation.
	enumFlag(resolveCmd.Flags(), &resolveImpact, "impact", "", "product impact: ", changelog.ImpactNames(), " (required)")
	resolveCmd.Flags().StringVar(&resolveGrounds, "grounds", "", groundsFlagUsage)
	resolveCmd.Flags().StringVar(&resolveByIntent, "intent", "", "resolved_by provenance: the itd-N that fixed it (must exist)")
	resolveCmd.Flags().StringVar(&resolveBySpec, "spec", "", "resolved_by provenance: the spc-N that fixed it (must exist)")
	resolveCmd.Flags().StringVar(&resolveByCommit, "commit", "", "resolved_by provenance: the fixing commit sha (7-64 hex chars, a commit HEAD reaches)")
	// --shipped-in is a MIGRATION flag, for the ledger-hygiene case only: closing a
	// record whose fix was released long ago. A repo abcd managed from its first
	// commit should never reach for it — RS001 makes resolution ride the fixing
	// commit, so the cut is right without it. The derivation leaves such a record out of the current
	// cut, so the release record cannot announce old work as new. Absent by
	// default, and never inferred — a record that says nothing belongs to this cut.
	// A transition RESTAMPS production_mode, so the flag is passed through
	// unresolved: an undeclared mode must leave the record's existing stamp alone,
	// and taking the repo default here would silently overwrite it (itd-178).
	productionModeFlag(resolveCmd.Flags(), &resolveModeRestamp, restampModeLead, restampModeTail)
	resolveCmd.Flags().StringVar(&resolveShippedIn, "shipped-in", "", "MIGRATION USE: the release that already carried this work (vX.Y.Z), leaving the record out of the current cut; unnecessary in a repo abcd managed from the start")
	resolveCmd.Flags().BoolVar(&resolveDryRun, "dry-run", false, previewFlagUsage)
	captureCmd.AddCommand(resolveCmd)

	// link — edit one record's blocked_by AFTER capture (iss-2609200951237670).
	// The create-time flag serves only the case where the blocker already
	// exists; this is the verb for the ordinary one, where the blocker was
	// captured later or in another lane. The subject keeps its status folder —
	// a resolved record's edges are history, still editable — and the targets
	// go through the same validator the create-time flag runs.
	var linkBlockedBy, linkUnblock string
	linkCmd := &cobra.Command{
		Use:  "link <iss-N> [--blocked-by <iss-M,...>] [--unblock <iss-M,...>]",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := captureLedgerRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd capture link", repoRoot); err != nil {
				return err
			}
			res, err := capture.Link(capture.LinkRequest{
				RepoRoot: repoRoot, ID: args[0],
				BlockedBy: splitIDList(linkBlockedBy), Unblock: splitIDList(linkUnblock),
			})
			if err != nil {
				return captureRefusal("link", err)
			}
			return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, res, func(w io.Writer) {
				list := "[]"
				if len(res.BlockedBy) > 0 {
					list = "[" + termsafe.Sanitize(strings.Join(res.BlockedBy, ", ")) + "]"
				}
				fmt.Fprintf(w, "%s  blocked_by: %s — %s\n", res.ID, list, termsafe.Sanitize(res.Path))
			})
		},
	}
	linkCmd.Flags().StringVar(&linkBlockedBy, "blocked-by", "", "append: "+capture.BlockedByFlagHelp)
	linkCmd.Flags().StringVar(&linkUnblock, "unblock", "", "remove: comma-separated iss-N ids to drop from blocked_by; each must currently be in the list. With --blocked-by in the same call the removals are applied first, then the additions")
	captureCmd.AddCommand(linkCmd)

	// promote — graduate an issue, or a dispositioned reading item, into an
	// intent draft (spc-24, step 2 of the record walk; spc-58 for the reading
	// item). Default mode mints a draft naming the source record in its
	// related_issues and stamps the minted itd-N into the source record's
	// related_intents in one invocation — both halves of itd-4 AC3's join;
	// --intent links an existing draft, writing both halves the same way. The issue keeps its status folder — promotion is not resolution —
	// and an undispositioned rdi-N is refused before anything is minted.
	var promoteIntent, promoteGrounds, promoteProductionMode string
	promoteCmd := &cobra.Command{
		Use:  "promote <iss-N> [--grounds \"<token>: <text>\"] | promote <rdi-N>",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := captureLedgerRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd capture promote", repoRoot); err != nil {
				return err
			}
			// The grounds argument belongs to the ISSUE route, which has no
			// other place to say why the conjecture is being pursued. A reading
			// item records that in its DISPOSITION, a separate record promote
			// already refuses to act without, so demanding a second conjecture
			// here would collect a value nothing writes.
			if !strings.HasPrefix(args[0], issueschema.ReadingItemFamily+"-") {
			}
			// The mode belongs to the DRAFT this mints; stamp-only mode mints
			// nothing, so it carries none.
			mode, err := resolveProductionMode(repoRoot, promoteProductionMode, refusal.CaptureInvalidInput)
			if err != nil {
				return err
			}
			// A reading item's promotion matches the draft it mints (ruling
			// DQ2b, adr-2609300821558671), configured as the capture verb's is
			// and never a refusal. The issue route and link mode mint nothing
			// the match would compare.
			var mc *match.Config
			var matchRefused *match.Outcome
			readingMint := strings.HasPrefix(args[0], issueschema.ReadingItemFamily+"-") && promoteIntent == ""
			if readingMint {
				mc, matchRefused = resolveMatch(cmd.ErrOrStderr(), "capture promote", repoRoot)
			}
			res, err := capture.Promote(capture.PromoteRequest{
				RepoRoot: repoRoot, ID: args[0], LinkIntent: promoteIntent, Grounds: promoteGrounds,
				ProductionMode: mode, Match: mc,
			})
			if err != nil {
				return captureRefusal("promote", err)
			}
			if readingMint && res.Match == nil {
				res.Match = matchRefused
			}
			return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, res, func(w io.Writer) {
				verb := "minted"
				if res.Linked {
					verb = "linked"
				}
				// Paths echo ledger/corpus filenames (attacker-shapeable in a
				// hostile clone), so sanitise before the terminal.
				fmt.Fprintf(w, "%s (%s, %s) promoted — %s %s — %s\n",
					res.IssueID, res.IssueStatus, termsafe.Sanitize(res.IssuePath),
					verb, res.IntentID, termsafe.Sanitize(res.IntentPath))
				// The draft's first back-edge stayed first: an intent occasioned
				// by several records is promoted from one, and the record this
				// call linked joins it in related_issues and points forward.
				if res.BackEdgeKept != "" {
					fmt.Fprintf(w, "back_edge: kept %s\n", termsafe.Sanitize(res.BackEdgeKept))
				}
				writeReportedIn(w, res.ReportedIn)
				renderMatch(w, res.Match)
				emitRedactionNote(w, res.Redacted, res.Degraded)
			})
		},
	}
	promoteCmd.Flags().StringVar(&promoteIntent, "intent", "", "link mode: link this existing itd-N instead of minting a draft (writes both halves of the join)")
	promoteCmd.Flags().StringVar(&promoteGrounds, "grounds", "", groundsFlagUsage)
	productionModeFlag(promoteCmd.Flags(), &promoteProductionMode, productionModeLead, productionModeTail)
	captureCmd.AddCommand(promoteCmd)

	// migrate — rewrite the promote join's retired back-links (`promoted_to` on
	// a ledger record, `promoted_from` on an intent) into the names itd-4 AC3
	// gives them, completing a join an older abcd wrote from one end only. It
	// reports by default: the records are the only copy, so writing is the
	// explicit ask and never the default. The report is the dry run --apply
	// stands on (iss-2611281623098395): it leaves a receipt keyed on the
	// checkout's HEAD and the bytes of every record it would rewrite.
	var migrateApply bool
	migrateCmd := &cobra.Command{
		Use:  "migrate [--apply]",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := captureLedgerRoot(cmd)
			if err != nil {
				return err
			}
			if migrateApply {
				if err := refuseSharedMainCheckout(cmd, "abcd capture migrate --apply", repoRoot); err != nil {
					return err
				}
			}
			// The report first, whichever the call: it is the dry run, and the
			// --apply plans through it so a record that changed since the
			// dry run refuses the rewrite before anything is written.
			res, err := capture.Migrate(capture.MigrateRequest{RepoRoot: repoRoot})
			// Migrate takes no input it could refuse, so what fails here is a
			// fault and exits 1, as every ledger verb's fault does.
			if err != nil {
				return fmt.Errorf("abcd capture migrate: %w", err)
			}
			var plan dryrun.Plan
			for _, c := range res.Changes {
				plan.Writes = append(plan.Writes, dryrun.Write{Path: c.Path, Action: dryrun.Replace})
			}
			gate, err := newPreviewGate(cmd, args, repoRoot, plan)
			if err != nil {
				return err
			}
			var doc any = res
			var rec *receipt.Receipt
			if migrateApply {
				if err := gate.admit(); err != nil {
					return err
				}
				// The rewrite is held to the report the gate admitted: when any
				// rewrite differs from it, nothing is written and every record is
				// named, since a promote join is rewritten as a pair.
				admitted := map[string]capture.MigrateChange{}
				for _, c := range res.Changes {
					admitted[c.Path] = c
				}
				if res, err = capture.Migrate(capture.MigrateRequest{RepoRoot: repoRoot, Apply: true, Admitted: admitted}); err != nil {
					return fmt.Errorf("abcd capture migrate: %w", err)
				}
				if len(res.Held) > 0 {
					names := make([]string, 0, len(res.Held))
					for _, h := range res.Held {
						names = append(names, fmt.Sprintf("%s (%s): %s", h.ID, h.Path, h.Reason))
					}
					return refused(2, refusal.DryRunRequired, termsafe.Sanitize(fmt.Sprintf(
						"abcd capture migrate: refused — the report this --apply stands on no longer holds, so nothing was written: %s. Run `abcd capture migrate` again, read what it would rewrite, then run `abcd capture migrate --apply`",
						strings.Join(names, "; "))))
				}
				doc = res
			} else {
				r, err := gate.record()
				if err != nil {
					return err
				}
				rec, doc = &r, withMember{v: res, key: "real_run", val: gate.realRun(r)}
			}
			return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, doc, func(w io.Writer) {
				mode := "report only — nothing was written; re-run with --apply to write"
				if res.Applied {
					mode = "applied"
				}
				fmt.Fprintf(w, "abcd capture migrate — %d record(s) scanned, %d record(s) to rewrite (%s)\n",
					res.Scanned, len(res.Changes), mode)
				if len(res.Changes) == 0 {
					fmt.Fprintln(w, "  nothing to migrate")
				}
				for _, c := range res.Changes {
					from := "joined from the other end"
					if c.Retired != "" {
						from = termsafe.Sanitize(c.Retired)
					}
					fmt.Fprintf(w, "  %s (%s): %s -> %s: [%s]\n", c.ID, termsafe.Sanitize(c.Path), from,
						c.Key, termsafe.Sanitize(strings.Join(c.List, ", ")))
				}
				for _, n := range res.Notes {
					fmt.Fprintf(w, "  NOTE: %s\n", termsafe.Sanitize(n))
				}
				if rec != nil {
					previewAdmits(w, gate, *rec)
				}
			})
		},
	}
	migrateCmd.Flags().BoolVar(&migrateApply, "apply", false, "write the rewritten records (default: report only, the dry run --apply needs from within the last "+receipt.BoundText+")")
	captureCmd.AddCommand(migrateCmd)

	// disposition — the researcher's answer to ONE reading item, written as a
	// separate record keyed to that item (spc-58). It is a distinct verb rather
	// than a flag on anything else because the reading and the answer are two
	// acts: collapsing them into one write would leave nothing able to show that
	// a finding existed before it was answered.
	var dispState, dispGrounds, dispExit, dispSupersedes, dispRecurs string
	var dispHoldFrame, dispHoldMoscow string
	dispositionCmd := &cobra.Command{
		Use:  "disposition <rdi-N> --state <accepted|rejected|declined|held> (--grounds <text>, or --exit-condition <text> when held) [--supersedes <dsp-N>] [--recurs <rdi-N,...>]",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := captureLedgerRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd capture disposition", repoRoot); err != nil {
				return err
			}
			recurs, err := parseRecurs(dispRecurs)
			if err != nil {
				return err
			}
			res, err := capture.Disposition(capture.DispositionRequest{
				RepoRoot: repoRoot, Item: args[0], State: dispState,
				Grounds: dispGrounds, ExitCondition: dispExit,
				Supersedes: dispSupersedes, Recurs: recurs,
				HoldFrameLocation: dispHoldFrame, HoldMoscow: dispHoldMoscow,
			})
			if err != nil {
				return captureRefusal("disposition", err)
			}
			return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, res, func(w io.Writer) {
				fmt.Fprintf(w, "%s  %s %s (%s) — %s\n",
					res.ID, res.Item, res.State, res.Position, termsafe.Sanitize(res.Path))
				if res.Redacted > 0 {
					fmt.Fprintf(w, "  redacted %d span(s) before writing (home paths and identifiers are never committed); read what was written to see where words were replaced\n", res.Redacted)
				}
				if res.Degraded != "" {
					fmt.Fprintf(w, "  WARNING: %s\n", termsafe.Sanitize(res.Degraded))
				}
			})
		},
	}
	// --state carries no default. Which answer a researcher gave is the whole
	// content of the record, and a defaulted judgement is a judgement nobody
	// made; the core refuses an empty state rather than inventing one. It stays
	// unmarked as cobra-required to keep the tree's no-required-flags invariant.
	enumFlag(dispositionCmd.Flags(), &dispState, "state", "", "the answer: ", issueschema.DispositionStates, " (availability varies by the item's position)")
	declareClosedSet(dispositionCmd.Flags(), "state", issueschema.DispositionStates...)
	dispositionCmd.Flags().StringVar(&dispGrounds, "grounds", "", "disposition_grounds: why this answer (free text; required on every state except held)")
	dispositionCmd.Flags().StringVar(&dispExit, "exit-condition", "", "what would end a held disposition (required on held; a hold exits only through a superseding disposition that cites it)")
	dispositionCmd.Flags().StringVar(&dispSupersedes, "supersedes", "", "the standing dsp-N this answer replaces; required once an item already carries one")
	dispositionCmd.Flags().StringVar(&dispRecurs, "recurs", "", "comma-separated prior rdi-ids this item recurs from — the researcher's confirmed recognition; the ingest's duplicates/refines link is only a proposal")
	// The two-axis hold field is RESERVED and dormant. The flags exist so the
	// reservation is a behaviour a caller meets rather than a comment nobody
	// reads: a populated value is refused, and the refusal states the grammar.
	dispositionCmd.Flags().StringVar(&dispHoldFrame, "hold-frame-location", "", "RESERVED (dormant): the frame element a hold sits at; a populated value is refused until activation is ruled")
	dispositionCmd.Flags().StringVar(&dispHoldMoscow, "hold-moscow", "", "RESERVED (dormant): must | should | could | wont; a populated value is refused until activation is ruled")
	captureCmd.AddCommand(dispositionCmd)

	// admit — one admission as one act (spc-2609020626040342): the widening
	// item's `accepted` disposition and the admission record joining it to its
	// run's candidate set, under one lock, carrying one ground. The ruled order
	// (characterise first, admit second) is the core's refusal, not this door's.
	var admitGrounds string
	admitCmd := &cobra.Command{
		Use:   "admit <rdi-N> --grounds \"<why>\"",
		Short: "Admit one widening proposal: its accepted disposition and its admission record, as one act",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := captureLedgerRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd capture admit", repoRoot); err != nil {
				return err
			}
			res, err := capture.Admit(capture.AdmitRequest{RepoRoot: repoRoot, Item: args[0], Grounds: admitGrounds})
			if err != nil {
				return captureRefusal("admit", err)
			}
			return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, res, func(w io.Writer) {
				fmt.Fprintf(w, "%s  %s admitted into %s — %s\n",
					res.Admission, res.Item, res.Run, termsafe.Sanitize(res.Path))
				if res.DispositionWritten {
					fmt.Fprintf(w, "  %s  accepted — %s\n", res.Disposition, termsafe.Sanitize(res.DispositionPath))
				} else {
					fmt.Fprintf(w, "  %s  accepted (already standing; the admission is written alone)\n", res.Disposition)
				}
				if res.Redacted > 0 {
					fmt.Fprintf(w, "  redacted %d span(s) before writing (home paths and identifiers are never committed); read what was written to see where words were replaced\n", res.Redacted)
				}
				if res.Degraded != "" {
					fmt.Fprintf(w, "  WARNING: %s\n", termsafe.Sanitize(res.Degraded))
				}
			})
		},
	}
	// --grounds carries no default and is not cobra-required, on the disposition
	// verb's shape: the core refuses an empty or degenerate ground and writes
	// nothing.
	admitCmd.Flags().StringVar(&admitGrounds, "grounds", "", "why the proposal is admitted (free text, held to the grounds floor; on a standing acceptance it must be that acceptance's ground)")
	captureCmd.AddCommand(admitCmd)

	// surprise — one surprise entry, its own record keyed to the reading item,
	// admission or disposition that occasioned it (spc-2609020626040342). Never
	// a field on a disposition.
	var surpriseOccasion string
	surpriseCmd := &cobra.Command{
		Use:   "surprise --occasioned-by <rdi-N|adm-N|dsp-N> \"<what was unexpected>\"",
		Short: "Record one surprise as its own record, keyed to the item, admission or disposition that occasioned it",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(surpriseOccasion) == "" {
				return refused(2, refusal.UsageMissingRequiredFlag, "abcd capture surprise: --occasioned-by <rdi-N|adm-N|dsp-N> is required — a surprise is keyed to the record that occasioned it (nothing written)")
			}
			repoRoot, err := captureLedgerRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd capture surprise", repoRoot); err != nil {
				return err
			}
			res, err := capture.Surprise(capture.SurpriseRequest{RepoRoot: repoRoot, OccasionedBy: surpriseOccasion, Text: args[0]})
			if err != nil {
				return captureRefusal("surprise", err)
			}
			return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, res, func(w io.Writer) {
				fmt.Fprintf(w, "%s  occasioned by %s — %s\n", res.ID, res.OccasionedBy, termsafe.Sanitize(res.Path))
				if res.Redacted > 0 {
					fmt.Fprintf(w, "  redacted %d span(s) before writing (home paths and identifiers are never committed); read what was written to see where words were replaced\n", res.Redacted)
				}
				if res.Degraded != "" {
					fmt.Fprintf(w, "  WARNING: %s\n", termsafe.Sanitize(res.Degraded))
				}
			})
		},
	}
	surpriseCmd.Flags().StringVar(&surpriseOccasion, "occasioned-by", "", "the record that occasioned it: a reading item (rdi-N), an admission (adm-N) or a disposition (dsp-N)")
	captureCmd.AddCommand(surpriseCmd)

	// reframe — one reframe occasioned by a reading, recorded as a reframe
	// (spc-2609020626048705): the occasion, the fingerprints of the frame's
	// three committed surfaces before and after, which moved, and the ground.
	// `--open` writes the before half ahead of the rewrite's commit and
	// `--complete rfm-N` finishes it after; every render names the half it wrote.
	var reframeOccasion, reframeGrounds, reframeComplete string
	var reframeOpen bool
	reframeCmd := &cobra.Command{
		Use:   "reframe --occasioned-by <rdi-N|dsp-N|srp-N> --grounds \"<why>\" [--open] | --complete <rfm-N>",
		Short: "Record a reframe a reading occasioned: the frame's fingerprints before and after, and which surfaces moved",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if reframeComplete == "" && strings.TrimSpace(reframeOccasion) == "" {
				return refused(2, refusal.UsageMissingRequiredFlag, "abcd capture reframe: --occasioned-by <rdi-N|dsp-N|srp-N> is required, or --complete <rfm-N> to finish an open record (nothing written)")
			}
			if reframeComplete != "" && (reframeOccasion != "" || reframeGrounds != "" || reframeOpen) {
				return refused(2, refusal.UsageFlagConflict, "abcd capture reframe: --complete takes the record id alone; the occasion and the ground are the first half's (nothing written)")
			}
			repoRoot, err := captureLedgerRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd capture reframe", repoRoot); err != nil {
				return err
			}
			res, err := capture.Reframe(capture.ReframeRequest{
				RepoRoot: repoRoot, OccasionedBy: reframeOccasion, Grounds: reframeGrounds,
				Open: reframeOpen, Complete: reframeComplete,
			})
			if err != nil {
				return captureRefusal("reframe", err)
			}
			return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, res, func(w io.Writer) {
				switch res.Half {
				case capture.ReframeHalfOpen:
					fmt.Fprintf(w, "%s  first half written; commit the rewrite, then `abcd capture reframe --complete %s` — %s\n",
						res.ID, res.ID, termsafe.Sanitize(res.Path))
				case capture.ReframeHalfCompleted:
					fmt.Fprintf(w, "%s  completed across %d commit(s): %s moved — %s\n",
						res.ID, res.Commits, strings.Join(res.Changed, ", "), termsafe.Sanitize(res.Path))
				default:
					fmt.Fprintf(w, "%s  reframe written whole across %d commit(s): %s moved — %s\n",
						res.ID, res.Commits, strings.Join(res.Changed, ", "), termsafe.Sanitize(res.Path))
				}
				fmt.Fprintf(w, "  occasioned by %s\n", res.OccasionedBy)
				emitRedactionNote(w, res.Redacted, res.Degraded)
			})
		},
	}
	reframeCmd.Flags().StringVar(&reframeOccasion, "occasioned-by", "", "the record that occasioned the reframe: a reading item (rdi-N), a disposition (dsp-N) or a surprise (srp-N)")
	reframeCmd.Flags().StringVar(&reframeGrounds, "grounds", "", "why the frame moved (free text, held to the grounds floor)")
	reframeCmd.Flags().BoolVar(&reframeOpen, "open", false, "record the first half before the rewrite is committed; complete it after with --complete")
	reframeCmd.Flags().StringVar(&reframeComplete, "complete", "", "the open reframe record (rfm-N) to finish once the rewrite is committed")
	captureCmd.AddCommand(reframeCmd)

	// wontfix — open -> wontfix with a reason. It needs no required --grounds:
	// the reason is already mandatory, so a wontfix could never be recorded
	// without grounds — what it lacked was the TYPE, which it stamps as
	// `declined: <reason>`. The flag overrides the TEXT for the case where the
	// conjecture is worth stating separately from the user-facing reason.
	var wontfixGrounds, wontfixProductionMode, wontfixDuplicates string
	var wontfixDryRun bool
	wontfixCmd := &cobra.Command{
		Use:  "wontfix <iss-N> <reason> [--grounds \"declined: <text>\"] [--duplicates <iss-N|itd-N,...>] [--dry-run]",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := captureLedgerRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd capture wontfix", repoRoot); err != nil {
				return err
			}
			req := capture.WontfixRequest{
				RepoRoot: repoRoot, ID: args[0], Reason: args[1], Grounds: wontfixGrounds,
				ProductionMode: wontfixProductionMode, Duplicates: splitIDList(wontfixDuplicates),
			}
			planned, plan, err := capture.PlanWontfix(req)
			if err != nil {
				return captureRefusal("wontfix", err)
			}
			gate, err := newPreviewGate(cmd, args, repoRoot, plan)
			if err != nil {
				return err
			}
			if wontfixDryRun {
				return renderTransitionPreview(cmd, *asJSON, repoRoot, gate, planned, plan)
			}
			if err := gate.admit(); err != nil {
				return err
			}
			res, err := capture.Wontfix(req)
			if err != nil {
				return captureRefusal("wontfix", err)
			}
			emitRelinkError(cmd.ErrOrStderr(), "capture wontfix", res.RelinkError, "record-lint's links_resolve names each link left behind")
			return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, res, func(w io.Writer) {
				fmt.Fprintf(w, "%s  %s -> %s — %s\n", res.ID, res.FromStatus, res.ToStatus, termsafe.Sanitize(res.Path))
				emitRedactionNote(w, res.Redacted, res.Degraded)
				emitRelinked(w, res.Relinked)
			})
		},
	}
	// No backticks: cobra's UnquoteUsage reads the first backquoted word as the
	// flag's value placeholder and strips it from the prose, which printed
	// `--grounds declined` and lost the word (iss-2608301212428844).
	wontfixCmd.Flags().StringVar(&wontfixGrounds, "grounds", "",
		"override the recorded grounds text (the token stays declined — a wontfix IS that non-action)")
	productionModeFlag(wontfixCmd.Flags(), &wontfixProductionMode, restampModeLead, restampModeTail)
	wontfixCmd.Flags().StringVar(&wontfixDuplicates, "duplicates", "", capture.DuplicatesFlagHelp)
	wontfixCmd.Flags().BoolVar(&wontfixDryRun, "dry-run", false, previewFlagUsage)
	captureCmd.AddCommand(wontfixCmd)

	// defer — the release cut's waiver, written by a verb (iss-2609181223260994).
	// The cut's finding guard reads deferred_after and deferral_reason; before
	// this verb they were a hand edit of frontmatter that no validator saw. The
	// record stays in open/: a deferral carries a finding past one cut, it
	// neither fixes nor declines it.
	var deferAfter, deferReason string
	deferCmd := &cobra.Command{
		Use:  "defer <iss-N> --after <vX.Y.Z> --reason <text>",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := captureLedgerRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd capture defer", repoRoot); err != nil {
				return err
			}
			res, err := capture.Defer(capture.DeferRequest{
				RepoRoot: repoRoot, ID: args[0], After: deferAfter, Reason: deferReason,
			})
			if err != nil {
				return captureRefusal("defer", err)
			}
			return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, res, func(w io.Writer) {
				fmt.Fprintf(w, "%s  deferred past %s (stays %s) — %s\n", res.ID, res.DeferredAfter, res.Status, termsafe.Sanitize(res.Path))
				fmt.Fprintf(w, "  reason: %s\n", termsafe.Sanitize(res.DeferralReason))
				fmt.Fprintf(w, "  the waiver lapses when the next release re-anchors; renew it then, or fix the finding\n")
				emitRedactionNote(w, res.Redacted, res.Degraded)
			})
		},
	}
	deferCmd.Flags().StringVar(&deferAfter, "after", "", "the current anchor: the newest vX.Y.Z release tag, which the cut measures from (required)")
	deferCmd.Flags().StringVar(&deferReason, "reason", "", "why the finding is carried past this cut rather than fixed (required)")
	captureCmd.AddCommand(deferCmd)

	// remedy — writes or replaces the fix an open issue proposes. It is how a
	// person answers a record an automatic filer wrote with the machine value
	// (ruling H12), which a drain skips until then, and how a record filed
	// before the remedy was required gains one.
	remedyCmd := &cobra.Command{
		Use:  "remedy <iss-N> <text>",
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := captureLedgerRoot(cmd)
			if err != nil {
				return err
			}
			if err := refuseSharedMainCheckout(cmd, "abcd capture remedy", repoRoot); err != nil {
				return err
			}
			res, err := capture.SetRemedy(capture.RemedyRequest{
				RepoRoot: repoRoot, ID: args[0], Remedy: strings.Join(args[1:], " "),
			})
			if err != nil {
				return captureRefusal("remedy", err)
			}
			return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, res, func(w io.Writer) {
				fmt.Fprintf(w, "%s  remedy written (stays %s) — %s\n", res.ID, res.Status, termsafe.Sanitize(res.Path))
				fmt.Fprintf(w, "  remedy: %s\n", termsafe.Sanitize(res.Remedy))
				if res.Previous != "" {
					fmt.Fprintf(w, "  replaced: %s\n", termsafe.Sanitize(res.Previous))
				}
				emitRedactionNote(w, res.Redacted, res.Degraded)
			})
		},
	}
	captureCmd.AddCommand(remedyCmd)
	captureCmd.AddCommand(newCaptureReportedCommand(asJSON))

	return captureCmd
}

// readyGroundsEnvelope is `abcd intent ready --grounds --json`'s payload: the
// grounds write beside the readiness report.
//
// It exists because the plugin surface tells the host to report the redaction
// count, and the redaction-is-never-silent promise cannot be kept by a stderr
// line on the plane a machine consumer reads. Without the flag the payload stays
// the bare ReadyResult, so the envelope appears exactly when there is a write to
// describe (iss-2608300930057882).
//
// There is deliberately no `degraded` member. The intent-side redactor is
// FAIL-CLOSED: a scanner that cannot be built, or whose pattern set a per-repo
// override weakened, refuses the write and exits 2 rather than writing under a
// weakened detector. The ledger's redactor degrades and reports, and carries the
// member for it; here a degraded scanner is an error, and a member that could
// only ever be empty would be a second promise nothing keeps.
type readyGroundsEnvelope struct {
	Grounds *intent.GroundsResult `json:"grounds"`
	Ready   intent.ReadyResult    `json:"ready"`
}

// emitGroundsReceipt says that a record was written, on the plane the caller can
// still read after a later fault: stdout in text mode (before the report), stderr
// in --json mode (where stdout must stay a single machine payload).
func emitGroundsReceipt(cmd *cobra.Command, asJSON bool, rec intent.GroundsResult) {
	w := cmd.OutOrStdout()
	if asJSON {
		w = cmd.ErrOrStderr()
	}
	// The path is a corpus filename, attacker-shapeable in a hostile clone.
	fmt.Fprintf(w, "abcd intent ready — recorded grounds on %s (%d entries)\n",
		termsafe.Sanitize(rec.Path), rec.Entries)
	if rec.Redacted > 0 {
		fmt.Fprintf(w, "  redacted %d span(s) before writing (home paths and identifiers are never committed); read what was written to see where words were replaced\n",
			rec.Redacted)
	}
}

// groundsFlagUsage is the one spelling of the argument's help text, so promote
// and resolve cannot describe the same closed vocabulary differently.
var groundsFlagUsage = "optional; recorded when given — the conjecture being acted on, not the route taken: " +
	"\"" + grounds.UsageSpelling() + ": <what is expected, and what would show it wrong>\""

// captureRefusal maps every refusal of a ledger verb's own input to exit 2 (verb
// "" is the capture write itself): a
// malformed grounds value (iss-2608300930057882), an unknown id or one a peer
// holds, a transition conflict, a request member outside its shape, and on the
// reading ledger an admission or disposition asked for before characterisation. They
// are one thing to a script — the request was not usable and nothing was
// written — so they share one code, and exit 1 stays a fault's
// (iss-2609260552251398). The core carries a sentinel for each class, so this
// needs no second copy of any vocabulary or grammar. Every other error passes
// through unchanged.
func captureRefusal(verb string, err error) error {
	if !errors.Is(err, capture.ErrGroundsRefused) && !errors.Is(err, capture.ErrUnknownIssueID) &&
		!errors.Is(err, capture.ErrTransitionConflict) && !errors.Is(err, capture.ErrRequestRefused) &&
		!errors.Is(err, capture.ErrNotCharacterised) {
		return err
	}
	msg := scrubPaths(err)
	// The peer-held refusal already names the verb. It is raised by every
	// verb that looks a record up (peers.go), so its code is named with the
	// rest of those verbs' refusals, not here (spc-2610301431108175 step 3).
	var held *peerHeldError
	if errors.As(err, &held) {
		return refused(2, refusal.CaptureHeldByPeer, msg)
	}
	// The core's own messages carry the verb, some as "capture link:", so it is
	// trimmed before the surface names it once.
	name := "capture"
	if verb != "" {
		name += " " + verb
	}
	msg = strings.TrimPrefix(msg, name+": ")
	if verb != "" {
		msg = strings.TrimPrefix(msg, verb+": ")
	}
	return exitWith(2, captureRefusalCode(err), "abcd "+name+": "+msg)
}

// captureRefusalCode is the code of a refusal the capture core decided: the
// code the core put on the error where it named one (refusal.Wrap), and
// otherwise the one the front door maps the sentinel captureRefusal refuses
// on to.
func captureRefusalCode(err error) refusal.Code {
	if c := refusal.CodeOf(err); c != refusal.None {
		return c
	}
	switch {
	case errors.Is(err, capture.ErrUnknownIssueID):
		return refusal.CaptureUnknownIssue
	case errors.Is(err, capture.ErrTransitionConflict):
		return refusal.CaptureNotOpen
	case errors.Is(err, capture.ErrGroundsRefused):
		return refusal.CaptureInsufficientGrounds
	case errors.Is(err, capture.ErrNotCharacterised):
		return refusal.CaptureNotCharacterized
	}
	return refusal.CaptureInvalidInput
}

// emitRedactionNote says, on the human surface, that the written text differs
// from the text handed in. Redaction is never silent: only the caller can judge
// whether the rewritten record still says what they meant.
func emitRedactionNote(w io.Writer, redacted int, degraded string) {
	if redacted > 0 {
		fmt.Fprintf(w, "  redacted %d span(s) before writing (home paths and identifiers are never committed); read what was written to see where words were replaced\n", redacted)
	}
	if degraded != "" {
		fmt.Fprintf(w, "  WARNING: %s\n", termsafe.Sanitize(degraded))
	}
}

// resolvedByNote renders the stamped provenance members for the resolve text
// surface ("" when none were written). Members are regex-validated ids/shas,
// so no sanitisation is needed.
func resolvedByNote(rb *capture.ResolvedBy) string {
	if rb == nil {
		return ""
	}
	var parts []string
	if rb.Intent != "" {
		parts = append(parts, "intent="+rb.Intent)
	}
	if rb.Spec != "" {
		parts = append(parts, "spec="+rb.Spec)
	}
	if rb.Commit != "" {
		parts = append(parts, "commit="+rb.Commit)
	}
	return " — resolved_by " + strings.Join(parts, " ")
}

// listState maps the mutually-exclusive filter flags to a capture.State, or
// returns the exit-2 "choose a filter" usage error the brief mandates for the
// unfiltered `abcd capture list` form (04-surfaces/06 § 1).
func listState(open, resolved, wontfix, all bool) (capture.State, error) {
	var chosen capture.State
	n := 0
	if open {
		chosen, n = capture.StateOpen, n+1
	}
	if resolved {
		chosen, n = capture.StateResolved, n+1
	}
	if wontfix {
		chosen, n = capture.StateWontfix, n+1
	}
	if all {
		chosen, n = capture.StateAll, n+1
	}
	if n == 0 {
		return "", refused(2, refusal.UsageMissingRequiredFlag, "capture list: choose a filter: --open / --resolved / --wontfix / --all")
	}
	if n > 1 {
		return "", refused(2, refusal.UsageFlagConflict, "capture list: the filter flags are mutually exclusive")
	}
	return chosen, nil
}

// readingItemIDRe validates a --recurs token at the CLI boundary (mirrors the
// core ^rdi-[0-9]+$ schema constraint).
var readingItemIDRe = regexp.MustCompile(`^rdi-[0-9]+$`)

// recordIDRe matches any abcd record id (issue, intent, or spec). It is used
// only by unrecognizedSubverb's shape check — an iss-only --blocked-by token
// is judged by the core's shared blocked_by validator, not here — so the typo
// guard recognises a subcommand call in either verb family (capture's iss-N
// ids, intent's itd/spc ids) without loosening iss-id validation elsewhere.
var recordIDRe = regexp.MustCompile(`^(iss|itd|spc)-[0-9]+$`)

// retiredSubverbs maps a parent command to sub-verb spellings that were
// renamed in a clean break (no alias): an invocation shaped like a subcommand
// call using a retired spelling is refused with the successor named, so it can
// never be swallowed as free text and silently filed (the same
// unrecognized-input-never-writes contract as the typo guard, iss-29).
var retiredSubverbs = map[string]map[string]string{
	"intent": {"review": "audit"}, // spc-28 (adr-40)
}

// removedSubverbs maps a parent command to sub-verb spellings deleted with no
// successor sub-verb: `intent new` was a dead alias of the quoted-text create
// (itd-2609212130136102). A call whose first word is one is refused as an
// unknown sub-verb in every shape — a lone token and a token before prose
// alike — so `intent new "some text"` can never be filed as a draft titled
// "new some text". The value says what to run instead.
var removedSubverbs = map[string]map[string]string{
	"intent": {"new": "file a draft with `abcd intent \"<text>\"`"},
}

// unrecognizedSubverb reports whether a free-text create verb's positionals
// must be refused as a sub-verb call rather than filed as prose, and names the
// nearest real sub-verb when one is close enough to suggest ("" when none is).
//
// The SHAPE decides, not the suggestion. An invocation shaped like a
// subcommand call — a single whitespace-free token followed by a record id —
// is refused whether or not any registered sub-verb lies within an edit
// distance of two. The earlier form returned "no refusal" once its
// did-you-mean search came up empty, so a far miss (`intent grill itd-5`) was
// filed as the title of a durable record by a guard that had already concluded
// the input was a subcommand call (iss-2609091647589392). A refusal with no
// name to suggest lists the registered sub-verbs instead; the callers format
// that, since only they know what "nothing created" is called on their path.
//
// Two shapes deliberately stay outside this test. Free-text prose — several
// words, or one argument carrying whitespace — is never a sub-verb call, so a
// legitimate create whose first word merely resembles a verb still files. And a
// LONE unknown token is left to loneBareToken below, whose message is written
// for exactly that shape; a near-miss lone token is still named here first.
func unrecognizedSubverb(parent *cobra.Command, args []string) (string, bool) {
	if len(args) == 0 {
		return "", false
	}
	// A first word carrying whitespace is prose the shell handed over whole
	// (`abcd intent "widen the public api"`), never a sub-verb spelling.
	if strings.IndexFunc(args[0], unicode.IsSpace) >= 0 {
		return "", false
	}
	idShaped := len(args) > 1 && recordIDRe.MatchString(args[1])
	if successor, ok := retiredSubverbs[parent.Name()][args[0]]; ok {
		// A retired spelling is refused in every shape a subcommand call takes:
		// a lone token, a token before a record id, or the retired verb followed
		// by one of the SUCCESSOR's own registered sub-verbs (`review ingest`
		// must refuse just as `review itd-N` does — the pre-rename two-word
		// invocation may never be swallowed as free text and filed). It is
		// resolved before the distance search, so a retired verb keeps naming
		// its successor rather than falling into the far-miss listing.
		if len(args) == 1 || idShaped || isSubverbOf(parent, successor, args[1]) {
			return successor, true
		}
	}
	if len(args) > 1 && !idShaped {
		return "", false
	}
	best, bestDist := "", 3 // accept edit distances 1 and 2
	for _, name := range subverbNames(parent) {
		if d := levenshtein(args[0], name); d > 0 && d < bestDist {
			best, bestDist = name, d
		}
	}
	if best != "" {
		return best, true
	}
	// Far miss. The token+record-id shape is a subcommand call whatever the
	// distance, so it is refused with no name to offer; the lone-token shape
	// falls through to loneBareToken.
	return "", idShaped
}

// subverbNames lists parent's registered sub-verbs in cobra's own order,
// dropping hidden commands and the generated help/completion pair — the set the
// distance search measures against, and the set a far-miss refusal names so the
// caller learns what the verb actually has.
func subverbNames(parent *cobra.Command) []string {
	var names []string
	for _, c := range parent.Commands() {
		name := c.Name()
		if c.Hidden || name == "help" || name == "completion" {
			continue
		}
		names = append(names, name)
	}
	return names
}

// loneBareToken reports whether the positional is one whitespace-free word — the
// single invocation shape a free-text create verb cannot tell apart from a
// sub-verb call. `abcd capture nosuchthing` and `abcd capture resolve` are the
// same shape; only the second happens to reach cobra's dispatcher first, so the
// first was swallowed as issue text and minted a durable record at exit 0
// (iss-2608221328552172). unrecognizedSubverb catches a lone token NEAR a
// real sub-verb (edit distance 1–2); this catches every other lone token, which
// is the half that had no guard at all. The far-miss branch there deliberately
// leaves this shape alone, so the message below — written for a lone word — is
// the one a lone word gets.
//
// Prose is unambiguous and still files. The canonical create path passes ONE
// argument carrying whitespace — the shell has already eaten the quotes around
// `abcd intent "widen the public api"` — and an unquoted title arrives as
// several arguments. What is refused is a one-word record title, and a one-word
// title is neither a press release nor an issue report. An empty positional
// (`abcd capture ""` — a script whose variable expanded to nothing) is caught by
// the same rule. Core refused that one too, but two layers down as "slug
// normalises to empty" and at exit 1, so the callers name it here instead: an
// empty text is not an unknown sub-verb, and a usage refusal is exit 2.
//
// unicode.IsSpace rather than an ASCII test, so a non-breaking space between two
// words of a genuine title is read as the whitespace it is.
func loneBareToken(args []string) bool {
	return len(args) == 1 && strings.IndexFunc(args[0], unicode.IsSpace) < 0
}

// isSubverbOf reports whether token names a registered sub-command of parent's
// child command named successor (e.g. is "ingest" a sub-verb of "audit").
func isSubverbOf(parent *cobra.Command, successor, token string) bool {
	for _, c := range parent.Commands() {
		if c.Name() != successor {
			continue
		}
		for _, sub := range c.Commands() {
			if sub.Name() == token {
				return true
			}
		}
	}
	return false
}

// levenshtein is the classic edit distance (insert/delete/substitute each cost
// 1). Inputs are subcommand-name sized, so the simple O(n·m) two-row form is
// more than fast enough.
func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}

// splitIDList splits a comma-separated id flag value into tokens, dropping
// blanks. It judges nothing: the shape, the self-edge, the existence probe and
// the duplicate collapse are the core's one blocked_by validator, shared by
// `capture --blocked-by` and `capture link`, so this front door cannot come to
// refuse a value the other accepts. An empty input yields a nil slice (the
// field is omitted).
func splitIDList(raw string) []string {
	var ids []string
	for _, tok := range strings.Split(raw, ",") {
		if tok = strings.TrimSpace(tok); tok != "" {
			ids = append(ids, tok)
		}
	}
	return ids
}

// captureBoard is the bare status board: the ledger counts and the
// outstanding-readings report, flattened into one envelope so the --json and
// text renders answer the same question. The report is embedded rather than
// re-derived — ReadReadingOutstanding is the one implementation, shared with the
// reading_outstanding lint rule.
type captureBoard struct {
	capture.StatusResult
	Outstanding lint.OutstandingReadings `json:"reading_outstanding"`
}

// captureBoardOf composes the board, normalising the report's collections to
// empty slices: a collection is never null in this surface's envelope.
func captureBoardOf(repoRoot string, st capture.StatusResult) (captureBoard, error) {
	// repoRoot is the SAME value handed to capture.Status, so the two halves of
	// one board can never resolve two different ledgers.
	report, err := lint.ReadReadingOutstanding(repoRoot, capture.LedgerRelPath)
	if err != nil {
		return captureBoard{}, err
	}
	if report.Undispositioned == nil {
		report.Undispositioned = []lint.OutstandingItem{}
	}
	if report.Unadmitted == nil {
		report.Unadmitted = []lint.OutstandingItem{}
	}
	if report.OpenHolds == nil {
		report.OpenHolds = []lint.OpenHold{}
	}
	if report.Unsafe == nil {
		report.Unsafe = []lint.UnsafePath{}
	}
	if report.WideningRuns == nil {
		report.WideningRuns = []lint.WideningRun{}
	}
	if report.Cyclic == nil {
		report.Cyclic = []lint.OutstandingItem{}
	}
	if report.Contested == nil {
		report.Contested = []lint.ContestedItem{}
	}
	if report.Unreadable == nil {
		report.Unreadable = []lint.UnreadableAnswer{}
	}
	return captureBoard{StatusResult: st, Outstanding: report}, nil
}

// parseRecurs splits the comma-separated --recurs list into prior reading-item
// ids. Shape is checked here so a typo is a usage error rather than a refusal
// from deep inside the ledger writer; membership (does the item exist) is
// deliberately NOT checked, because a recurrence may cite an item from a run
// this ledger no longer carries.
func parseRecurs(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var ids []string
	for _, tok := range strings.Split(raw, ",") {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		if !readingItemIDRe.MatchString(tok) {
			return nil, refused(2, refusal.UsageInvalidFlagValue, fmt.Sprintf("abcd capture disposition: --recurs token %d must match rdi-N (it is not repeated here; nothing written)", len(ids)+1))
		}
		ids = append(ids, tok)
	}
	return ids, nil
}

// listSummaryRunes caps the one-line summary a `capture list` row carries.
const listSummaryRunes = 80

// summaryNote renders the tail of a `capture list` row: the first non-blank
// line of the record's body, less a leading markdown heading or blockquote
// marker, sanitised for the terminal and clipped to listSummaryRunes, so each
// row carries the one-line summary itd-4's AC5 names and stays one line. The
// whole body is in --json.
func summaryNote(body string) string {
	var line string
	for _, l := range strings.Split(body, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			line = l
			break
		}
	}
	line = strings.TrimSpace(termsafe.Sanitize(stripMarkdownMarker(line)))
	if line == "" {
		return ""
	}
	if r := []rune(line); len(r) > listSummaryRunes {
		line = strings.TrimSpace(string(r[:listSummaryRunes])) + "…"
	}
	return " — " + line
}

// stripMarkdownMarker removes one leading CommonMark marker from a trimmed
// line: an ATX heading's run of one to six "#" when a space, a tab or the end
// of the line follows it, or a blockquote's ">" with its optional space. A
// longer hash run or one glued to a word is text, and is left alone.
func stripMarkdownMarker(line string) string {
	if strings.HasPrefix(line, ">") {
		return strings.TrimPrefix(line[1:], " ")
	}
	n := len(line) - len(strings.TrimLeft(line, "#"))
	if n == 0 || n > 6 {
		return line
	}
	if rest := line[n:]; rest == "" || rest[0] == ' ' || rest[0] == '\t' {
		return rest
	}
	return line
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

// memoryStoreRoot is the memory front door's first step: the checkout whose
// substrate the verb addresses, resolved from the working directory rather than
// taken to BE it.
//
// Every verb below built its request with the raw working directory, which the
// core reads as an explicit root and therefore never resolves
// (iss-2609091729516940). Both halves failed, and quietly. From a subdirectory
// bare `memory` reported "store not present" against a checkout whose store
// holds pages — a sentence that reads as a true fact about the repository — and
// `memory lint` read that absent store, reported a clean bill of health for
// pages it never opened, and wrote its run log under the caller. `memory ingest`
// went further: it exited 0 and laid a COMPLETE second substrate — pages, index,
// registry, log — under the subdirectory, and outside every repository it laid
// one in whatever plain directory the caller stood in. Pages filed that way are
// read by no ask, no lint, and nobody looking for them.
//
// gitutil.CheckoutRoot owns the resolution and both refusals, the same ones the
// capture, decide and spec front doors ask for. Refusing outside a checkout is
// the whole point: the substrate is per-repository, and a store laid where the
// caller stood is the defect rather than a lenient fallback. Nothing is read and
// nothing is written on a refusal, because the core is never reached.
//
// The stray-store note rides the same step, on stderr: a resolution that
// silently steps over a substrate the defect already laid would leave those
// pages where nothing will ever look again. It REPORTS and moves nothing, and
// the bare board stays read-only.
func memoryStoreRoot(cmd *cobra.Command) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root, err := gitutil.CheckoutRoot(cwd, "the memory store")
	if err != nil {
		return "", &exitError{Code: 2, Msg: "abcd library: " + err.Error() + " (nothing read, nothing written)"}
	}
	for _, note := range strayStoreNotes(cwd, root, memory.RelDir, "memory store") {
		fmt.Fprintf(cmd.ErrOrStderr(), "abcd library: %s\n", termsafe.Sanitize(note))
	}
	return root, nil
}

// addMemorySubcommands puts the memory store's verbs under `library`, over
// internal/core/memory: ingest/ask/lint are the mutating and diagnostic verbs
// (04-surfaces/07-library.md), and the store's status is half of bare
// `library`. The distiller (ingest) and synthesizer (ask) are host-delegated
// seams: the host emits validated DistilledPage JSON, which this surface feeds
// through --pages-json / --page-json.
func addMemorySubcommands(lib *cobra.Command, asJSON *bool) {
	// ingest <path-or-https-url> [--keep-original] [--pages-json <file|->]
	var pagesJSON string
	var keepOriginalFlag, ingestDryRun bool
	ingestCmd := &cobra.Command{
		Use:  "ingest <path-or-https-url> [--dry-run]",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoRoot, err := memoryStoreRoot(cmd)
			if err != nil {
				return err
			}
			req := memory.IngestRequest{
				RepoRoot:     repoRoot,
				Source:       args[0],
				KeepOriginal: keepOriginalFlag,
				Distiller:    pagesJSONDistiller(cmd, pagesJSON),
			}
			if ingestDryRun {
				// The source is read as the real ingest reads it, a URL
				// fetched included; nothing is stored.
				plan, err := memory.PlanIngest(req)
				if err != nil {
					return err
				}
				res := plan.Result
				return renderDryRun(cmd.OutOrStdout(), *asJSON, "abcd library ingest", res, plan.Plan, func(w io.Writer) {
					fmt.Fprintf(w, "  would be %s, content hash %s\n", res.Status, res.ContentHash)
					fmt.Fprintf(w, "  licence:      %s\n", termsafe.Sanitize(res.Licence))
				})
			}
			res, err := memory.Ingest(req)
			if err != nil {
				return err
			}
			if err := render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				fmt.Fprintf(w, "abcd library ingest — %s\n", res.Status)
				fmt.Fprintf(w, "  content hash: %s\n", res.ContentHash)
				// The licence is free text lifted verbatim from the ingested
				// source's bytes (an SPDX line or an HTTP License: header), not a
				// validated SPDX token, so it can carry raw terminal control/escape/
				// bidi/zero-width runes and must be defanged like the sibling memory
				// render fields before it reaches the TTY (gh-262).
				fmt.Fprintf(w, "  licence:      %s\n", termsafe.Sanitize(res.Licence))
				if len(res.Pages) > 0 {
					fmt.Fprintf(w, "  pages:        %s\n", strings.Join(res.Pages, ", "))
				}
				if res.KeptOriginal != "" {
					fmt.Fprintf(w, "  kept original: %s\n", res.KeptOriginal)
				}
				if res.KeepOriginalError != "" {
					fmt.Fprintf(w, "  warning: --keep-original failed (the source was still ingested): %s\n", res.KeepOriginalError)
				}
				emitRedactionNote(w, res.Redacted, "")
			}); err != nil {
				return err
			}
			// The ingest succeeded but an explicitly-requested --keep-original
			// copy did not: signal it with a non-zero exit while leaving the
			// rendered result (which reports what was durably written) intact.
			if res.KeepOriginalError != "" {
				return &exitError{Code: 1}
			}
			return nil
		},
	}
	ingestCmd.Flags().BoolVar(&keepOriginalFlag, "keep-original", false, "store the original at .abcd/memory/sources/<sha256>.<ext>")
	ingestCmd.Flags().StringVar(&pagesJSON, "pages-json", "", "DistilledPage JSON array (file path, or - for stdin)")
	ingestCmd.Flags().BoolVar(&ingestDryRun, "dry-run", false, dryRunFlagUsage)
	lib.AddCommand(ingestCmd)

	// ask <question> [--top-n N] [--file-back] [--page-json <file|->]
	var topN int
	var fileBack, askDryRun bool
	var pageJSON string
	askCmd := &cobra.Command{
		Use:  "ask <question> [--dry-run]",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// An ask that files nothing back writes nothing already, so a
			// practice run beside it is refused rather than ignored.
			if askDryRun && !fileBack {
				return &exitError{Code: 2, Msg: "abcd library ask: --dry-run checks the page a --file-back would file, and an " +
					"ask without --file-back writes nothing already; pass --file-back --page-json <file|->"}
			}
			repoRoot, err := memoryStoreRoot(cmd)
			if err != nil {
				return err
			}
			req := memory.AskRequest{RepoRoot: repoRoot, Question: strings.Join(args, " "), TopN: topN}
			if fileBack {
				page, err := readPageJSON(cmd, pageJSON)
				if err != nil {
					return err
				}
				req.FileBackPage = page
				req.DecideFileBack = func(memory.DistilledPage) bool { return true }
			}
			if askDryRun {
				plan, err := memory.PlanAsk(req)
				if err != nil {
					return err
				}
				res := plan.Result
				return renderDryRun(cmd.OutOrStdout(), *asJSON, "abcd library ask", res, plan.Plan, func(w io.Writer) {
					if res.FileBack != nil {
						fmt.Fprintf(w, "  the file-back would be %s: %s\n", res.FileBack.Status, strings.Join(res.FileBack.Pages, ", "))
					}
				})
			}
			res, err := memory.Ask(req)
			if err != nil {
				return err
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				fmt.Fprintln(w, res.Answer)
				if res.FileBack != nil {
					fmt.Fprintf(w, "\nfiled back (%s): %s\n", res.FileBack.Status, strings.Join(res.FileBack.Pages, ", "))
				}
				emitRedactionNote(w, res.Redacted, "")
			})
		},
	}
	askCmd.Flags().IntVar(&topN, "top-n", 0, "retrieval depth (0 uses the pinned default)")
	askCmd.Flags().BoolVar(&fileBack, "file-back", false, "file the synthesised answer back as a new memory page")
	askCmd.Flags().StringVar(&pageJSON, "page-json", "", "the answer page dict as JSON (file path, or - for stdin)")
	askCmd.Flags().BoolVar(&askDryRun, "dry-run", false, "with --file-back: "+dryRunFlagUsage)
	lib.AddCommand(askCmd)

	// lint — full-store curator health-check; blockers exit nonzero.
	lib.AddCommand(&cobra.Command{
		Use:  "lint",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			repoRoot, err := memoryStoreRoot(cmd)
			if err != nil {
				return err
			}
			res, err := memory.Lint(memory.LintRequest{RepoRoot: repoRoot})
			if err != nil {
				return err
			}
			if err := render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				fmt.Fprintf(w, "abcd library lint — %d blocker(s), %d warning(s), %d info(s)\n",
					res.Summary.Blockers, res.Summary.Warnings, res.Summary.Infos)
				for _, f := range res.Findings {
					fmt.Fprintf(w, "  %s [%s] %s:%d %s\n", f.Code, f.Severity, termsafe.Sanitize(f.File), f.Line, termsafe.Sanitize(f.Message))
				}
				fmt.Fprintf(w, "  report: %s\n", res.ReportDir)
			}); err != nil {
				return err
			}
			// Propagate the curator exit contract: blockers -> nonzero.
			if res.ExitCode != 0 {
				return &exitError{Code: res.ExitCode}
			}
			return nil
		},
	})
}

// pagesJSONDistiller is the ingest transport seam: it lazily reads the
// DistilledPage JSON array from --pages-json (a file, or - for stdin) only when
// distillation is actually needed. A registry-only hit never invokes it, so an
// already-known source re-ingests with no payload.
func pagesJSONDistiller(cmd *cobra.Command, pagesJSON string) memory.Distiller {
	return func(_ string, _ map[string]any) ([]map[string]any, error) {
		if pagesJSON == "" {
			return nil, fmt.Errorf("no distiller output supplied: pass --pages-json <file|-> with the DistilledPage JSON array")
		}
		raw, err := readSource(cmd, pagesJSON)
		if err != nil {
			return nil, fmt.Errorf("cannot read --pages-json: %w", err)
		}
		arr, err := memory.DecodePages(raw)
		if err != nil {
			return nil, fmt.Errorf("--pages-json must be a JSON array of page dicts: %w", err)
		}
		return arr, nil
	}
}

// readPageJSON reads ONE DistilledPage dict for ask file-back from --page-json.
func readPageJSON(cmd *cobra.Command, pageJSON string) (map[string]any, error) {
	if pageJSON == "" {
		return nil, fmt.Errorf("--file-back requires --page-json <file|-> with the answer page dict")
	}
	raw, err := readSource(cmd, pageJSON)
	if err != nil {
		return nil, fmt.Errorf("cannot read --page-json: %w", err)
	}
	obj, err := memory.DecodeAnswerPage(raw)
	if err != nil {
		return nil, fmt.Errorf("--page-json must be one JSON object (a DistilledPage dict): %w", err)
	}
	return obj, nil
}

// maxOperandJSONBytes is the house cap (8 MiB, matching the registry/graveyard
// JSON caps) for an untrusted JSON operand read from a file path or stdin.
const maxOperandJSONBytes = 8 << 20

// readSource reads a JSON payload from a file path, or from stdin when spec is
// "-" (the streaming transport the .5 skill uses). The operand is untrusted
// content (host-produced pages, cross-machine artifacts), so both transports are
// bounded and the file path is read behind the trust guards: stdin is refused
// whole when over-cap (a cap+1 probe, never a severed prefix), and a file is
// read with fsutil.ReadGuarded (O_NOFOLLOW so a symlink operand is never
// followed, regular-file on the open fd, and the size cap — all in one call, no
// lstat→read TOCTOU). Refusing the over-cap prefix matters most on the history
// capture path, where a truncated transcript would be stored under a sha256
// idempotency key computed over the prefix (spc-4's refuse-whole invariant).
func readSource(cmd *cobra.Command, spec string) ([]byte, error) {
	return readSourceCapped(cmd, spec, maxOperandJSONBytes)
}

// readSourceCapped is readSource with the cap named by the caller, because the
// right bound depends on what is being read and there is more than one answer.
//
// maxOperandJSONBytes is a JSON-operand cap — the registry/graveyard payload
// size — and applying it to a transcript was a wrong-constant bug
// (iss-2608231029040602). It made `history capture` refuse at 8 MiB while the
// SessionEnd path accepted 64 MiB, so a transcript the hooks would store
// automatically could not be recovered by hand: the recovery verb was bounded
// eight times tighter than the thing it exists to recover from. Real sessions
// in this repo reach 11.8 MB, so that was not a pathology guard but a
// functional limit on ordinary work.
//
// The caps themselves stay. Both transports read whole into memory before the
// scanner walks them, and both refuse an over-cap file WHOLE rather than
// truncating, because a severed prefix would be stored under a sha256
// idempotency key computed over the prefix (spc-4's refuse-whole invariant).
func readSourceCapped(cmd *cobra.Command, spec string, limit int64) ([]byte, error) {
	if spec == "-" {
		return readCappedStdin(cmd, limit)
	}
	return readGuardedOperand(spec, limit)
}

// repoRootSHA resolves the current repo's root-commit SHA (the history store
// key) via the ahoy detection pass. An empty SHA means cwd is not a git repo
// with commits, which the history verbs cannot key on.
// captureRoot resolves the git working-tree root containing cwd so history
// capture honours the per-repo redaction override (the scanner resolves it at
// <root>/.abcd/config/pii.json, without walking up). Without this, a capture run
// from a subdirectory hands the subdirectory to scanner.New, which finds no
// override there and silently redacts with defaults only (B12).
//
// Three states, not two (iss-2609020224230967): git's toplevel when git
// answers; else, for a repository git will not answer for (an ownership
// refusal under the isolated env, git absent from PATH, a corrupt .git), the
// checkout the .git marker names, through the rules root's resolution, which
// admits a marker only when it is a plausible repository the caller owns (or
// has declared trusted) and otherwise stays at cwd; else cwd, where there is
// no repository at all and the scanner behaves exactly as before. Collapsing
// the middle state onto cwd treated a real working tree as no repository.
func captureRoot(cwd string) string {
	if top, err := gitutil.Toplevel(cwd); err == nil {
		return top
	}
	return rules.ResolveRoot(cwd)
}

// historyStore is the shared front-door step for every `history` verb: resolve
// this repo's root-commit SHA and its transcript store, and print the store's
// own out-of-band diagnostics on stderr.
//
// Resolving here is what makes the store exist for a machine that never ran
// `abcd ahoy install` (iss-95), and it is also where a corpus at the legacy
// location is migrated. The notes are printed rather than swallowed for the
// reason rulesRoot prints its own: a resolution that moved a corpus, or that
// declined to honour an opt-in the caller wrote, must not be silent about it.
// stderr, never stdout — the JSON envelope on stdout stays machine-readable.
func historyStore(cmd *cobra.Command) (string, string, error) {
	rootSHA, err := repoRootSHA()
	if err != nil {
		return "", "", err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", "", err
	}
	repoRoot := captureRoot(cwd)
	if err := printStoreNotes(cmd, repoRoot, rootSHA); err != nil {
		return "", "", err
	}
	return repoRoot, rootSHA, nil
}

// printStoreNotes resolves one repo's store and prints whatever the resolution
// had to say out loud. It is the half of historyStore a verb that names its own
// destination — `history ingest`, whose repository is an operand and never the
// working directory — still owes the seam: the migration and the declined
// opt-in are facts about the caller's disk, and a verb that resolved silently
// would move a corpus without saying so.
func printStoreNotes(cmd *cobra.Command, repoRoot, rootSHA string) error {
	store, err := history.Resolve(repoRoot, rootSHA)
	if err != nil {
		return err
	}
	for _, n := range store.Notes {
		fmt.Fprintf(cmd.ErrOrStderr(), "abcd %s\n", termsafe.Sanitize(n))
	}
	return nil
}

// rulesRoot resolves the repo root the modular-rules loader (and the shell
// guard, which shares it) must read: the nearest directory holding a .abcd,
// searched from cwd upward but never past the git working tree, and cwd itself
// outside git. rules.LoadWith/LoadBackstop join ".abcd/rules.json" onto the path
// they are given, so handing them a subdirectory silently ignored the per-repo
// overrides AND the kill switch; an unbounded walk instead let a .abcd planted
// above the working tree govern the session (GHSA-vvqc-3mv2-5p49). The
// resolution lives in core (rules.ResolveRoot) because it is behaviour, not
// formatting; this front door only hands it cwd.
// notes carries the resolver's own diagnostics (the ownership refusal, an
// ignored trust declaration) out of band on w — stderr, never the injected
// context — because a resolution that declined to read a repository's own
// configuration must not be silent about it.
func rulesRoot(cwd string, w io.Writer) string {
	res := rules.Resolve(cwd)
	for _, note := range res.Notes {
		diagnosticLine(w, "abcd %s", note)
	}
	return res.Root
}

// rulesRootContext is rulesRoot with its git call bound to ctx
// (rules.ResolveContext). When git does not answer before ctx ends, it prints
// nothing and returns the error, for the caller to say what it could not do.
func rulesRootContext(ctx context.Context, cwd string, w io.Writer) (string, error) {
	res, err := rules.ResolveContext(ctx, cwd)
	if err != nil {
		return cwd, err
	}
	for _, note := range res.Notes {
		diagnosticLine(w, "abcd %s", note)
	}
	return res.Root, nil
}

func repoRootSHA() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	det, err := ahoy.Detect(cwd)
	if err != nil {
		return "", err
	}
	if rerr := det.RepoIdentity.RootErr(); rerr != nil {
		return "", fmt.Errorf("history: cannot read the repo's root-commit SHA: %w", rerr)
	}
	if det.RootSHA == "" {
		return "", fmt.Errorf("history: cannot resolve the repo's root-commit SHA (not a git repo with commits)")
	}
	return det.RootSHA, nil
}

// Execute runs the root command; main sets the process exit code on error.
// Run builds the command tree, executes it against args, and renders any error
// as a single diagnostic line — the one place that maps a command error to a
// process exit code, so main stays a thin shell. stdout/stderr are injected so
// the whole front door (including its error surface) is testable.
func Run(args []string, stdout, stderr io.Writer) int {
	return run(args, os.Stdin, stdout, stderr)
}

// run is Run with stdin injected, so a test can hand a hook its payload
// through the same front door the binary uses.
// writeRefusal draws a refusal for the terminal, its message and then its
// code's line when it has one, each line a field, so no line or wrapped row
// of it opens with blanks and the Run line's word. The --json envelope keeps
// the message as it is.
func writeRefusal(w io.Writer, msg, line string) {
	f := summaryFrame(w, false)
	// A drive's refusal opens with the prefix every line the drive says carries,
	// so it takes no second one (iss-2612071554438056).
	if strings.HasPrefix(msg, driveLine) {
		fmt.Fprintln(w, wholeLines(f, msg))
	} else {
		fmt.Fprintln(w, "abcd:", wholeLines(f, msg))
	}
	if line != "" {
		fmt.Fprintln(w, "abcd:", wholeField(f, line))
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	root := NewRootCommand()
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetIn(stdin)

	// The old home stops everything before anything runs (homestop.go): no
	// verb, hook or status line executes while ~/.abcd stands, so none can
	// write into either folder.
	if stop := homeStop(); stop != nil {
		return renderHomeStop(root, args, stop, stdin, stdout, stderr)
	}
	// abcd keeps its home readable only by the account it belongs to: a home
	// made at the umask by an earlier abcd or by hand is narrowed here, once,
	// before any verb reads or writes in it (homestop.go, narrowHome).
	narrowHome()
	// A fresh holder id is told once, on stderr, by the run that minted it
	// (claim.RegisterMintNotice): the drain and build loops reserve inside
	// this same run, so their mint is told here too.
	claim.RegisterMintNotice(func(line string) { fmt.Fprintln(stderr, "abcd: "+wholeField(summaryFrame(stderr, false), line)) })
	defer claim.RegisterMintNotice(nil)

	// abcd's home ignores itself (itd-2610140858048004): laid before the
	// command for a home that already exists, and after it for a home the
	// command has just created. A failed lay is said once and never fails the
	// command (homestop.go). The status line is the one command it skips: it
	// writes nothing at all, by the product thinker's ruling of 2026-10-05
	// (iss-2610050556383525), and every other command lays the file soon enough.
	if !isStatusline(args) {
		quiet := jsonRequestedIn(args) || isHookCall(args)
		if layHomeIgnore(stderr, quiet) {
			defer layHomeIgnore(stderr, quiet)
		}
	}
	called, err := root.ExecuteC()
	// The embargo's rule for outsiders' reports goes out with every run of its
	// commands (embargo_rule.go). On the terminal it is said once, last.
	rule := outsiderRuleFor(called)
	if helpPrinted(called, err) {
		rule = ""
	}
	if rule != "" {
		asJSON, _ := root.PersistentFlags().GetBool("json")
		var parseErr *flagParseError
		if !asJSON && !(errors.As(err, &parseErr) && jsonRequestedIn(args)) {
			defer func() { fmt.Fprintln(stderr, "abcd:", wholeField(summaryFrame(stderr, false), rule)) }()
		}
	}
	if err == nil {
		checkNextStepsExit(called, 0)
		return 0
	}
	// A command may request a specific exit code (usage errors, the memory-lint
	// curator contract). An empty message means it already rendered its output
	// and only the exit code should propagate.
	code := 1
	var coded interface{ ExitCode() int }
	if errors.As(err, &coded) {
		code = coded.ExitCode()
	}
	// An error object follows on stdout under --json, or the code alone
	// ends the run: either way the command's document carries no next steps.
	checkNextStepsExit(called, code)
	msg := scrubPaths(err)
	if msg == "" {
		// A silent exit means the command already rendered its output. One
		// that carries a code (a refusal whose findings are its result, such
		// as embargo/embargoed-text) adds the code's line alone: the code, its
		// hint and its next, which the registry holds, and no message text, so
		// it repeats nothing the command chose not to print.
		if ref := silentRefusalCode(err); ref != refusal.None {
			if refusalCodeCheck != nil {
				refusalCodeCheck(code, ref, args)
			}
			env := newErrorEnvelope("", code)
			env.withRefusal(ref, called)
			env.OutsiderRule = ruleNotYetWritten(called, rule)
			if asJSON, _ := root.PersistentFlags().GetBool("json"); asJSON {
				enc := json.NewEncoder(stdout)
				enc.SetIndent("", "  ")
				_ = enc.Encode(env)
			} else if line := env.refusalLine(); line != "" {
				fmt.Fprintln(stderr, "abcd:", wholeField(summaryFrame(stderr, false), line))
			}
		}
		return code
	}
	{
		// The refusal's code, read before the message is reworded below, so
		// cobra's own wording is still there for the usage classifier
		// (spc-2610301431108175 approaches 2 and 3).
		ref := refusalCodeOf(err, msg, code)
		if refusalCodeCheck != nil {
			refusalCodeCheck(code, ref, args)
		}
		// An unknown command or flag on a binary that can prove it is stale
		// names the staleness and the way out, on a second line, from disk
		// alone; otherwise the refusal line stands alone (iss-2608230943088357,
		// staleusage.go). The note reads the operand from cobra's own wording;
		// the line itself then names the refused argument by its position
		// (usage_errors.go).
		note := staleUsageNote(root, args, msg)
		msg = withholdOperands(root, msg)
		// The backstop: whatever a verb's own wording still repeats of the
		// arguments is withheld here, for stderr and the --json object alike
		// (usage_errors.go). The note is added after it: it names a verb only
		// when the plugin surface on disk documents that verb.
		var own []string
		var next string
		if ee := (*exitError)(nil); errors.As(err, &ee) {
			own, next = ee.own, ee.next
		}
		msg = withholdAroundOwn(root, args, msg, own)
		if note != "" {
			msg += "\nabcd: " + note
		}
		// Masked once, here, for every verb: a refusal that echoes an operand or
		// repository text must not carry ESC, C1 or bidi runes to the terminal or
		// into the envelope (iss-2609012037438844). SanitizeBlock, not Sanitize,
		// because the refusal's own line breaks (the note above, joined errors)
		// are its structure.
		msg = termsafe.SanitizeBlock(msg)
		// Honour --json for the error surface too: a caller that asked for
		// machine output must get a JSON envelope, never raw Go text (iss-29) —
		// and it goes to STDOUT, where a machine-readable consumer reads
		// (iss-2609100519128005).
		// A flag-parse refusal stops before a later --json is read, so the
		// caller's own arguments decide there (iss-2609292352131344).
		asJSON, _ := root.PersistentFlags().GetBool("json")
		var parseErr *flagParseError
		if !asJSON && errors.As(err, &parseErr) {
			asJSON = jsonRequestedIn(args)
		}
		env := newErrorEnvelope(msg, code)
		env.withRefusal(ref, called)
		if next != "" {
			env.Next = next
		}
		env.OutsiderRule = ruleNotYetWritten(called, rule)
		if asJSON {
			enc := json.NewEncoder(stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(env)
		} else {
			writeRefusal(stderr, msg, env.refusalLine())
		}
	}
	return code
}

// errorEnvelope is the --json refusal shape, and it is written to STDOUT.
//
// Two things about it are the fix for iss-2609100519128005, and both come from
// one field report. An operator ran a `--json` capture that was refused, merged
// stderr into stdout, parsed the merged stream as JSON, never read the exit
// status, and concluded two captures had been silently lost. Nothing was lost:
// the refusal is atomic, wrote nothing, and DID reach them as a well-formed JSON
// object. The defect is that they could not tell it from a success.
//
//   - It is on STDOUT. A run invoked with --json is being read by a machine, and
//     a machine reads stdout; putting the outcome on the other stream means a
//     machine-readable invocation produced no machine-readable output. Nothing
//     is written to stderr in this mode, deliberately: a prose line there would
//     make the merged stream the report described stop being JSON, which trades
//     one unparseable shape for another.
//
//   - It ANNOUNCES ITSELF. `"abcd": "error"` is a self-describing discriminator —
//     no success envelope in the tree carries a top-level `abcd` key, and a
//     reader needs no foreknowledge of abcd's shapes to see what it is holding.
//     `exit_code` carries the status the stream merge discarded back INTO the
//     document, so the one fact the consumer threw away is recoverable from the
//     bytes they kept.
//
// Two verbs render a document and then fail: `history drain` reports what it
// stored before refusing the exit code for what it could not, and `reading
// assemble` hands out the data its refusal's remedy needs. Those runs put two
// JSON documents on stdout, which is what they already put across the two
// streams. Stdout under --json is therefore a STREAM of documents, and the
// refusal is always the LAST of them, because Run writes it after the command has
// returned. A consumer decoding a stream (encoding/json's Decoder, or jq) reads
// them all and finds the outcome at the end.
//
// A refusal that carries a code (spc-2610301431108175) adds three keys after
// those three, which stay exactly as they were: `code`, the registered refusal
// code; `hint`, its one-line summary; and `next`, the command to try next, or
// the word `none` where no command can help. A `next` holding a word in angle
// brackets is a template whose bracketed words the caller fills in
// (refusal.IsTemplate); any other runs as it stands. `abcd explain <code>` prints the
// code's explanation. A refusal not yet coded carries none of the three.
type errorEnvelope struct {
	// Abcd is always "error". It leads the struct so it leads the encoded
	// object, where a reader — human or machine — meets it first.
	Abcd     string `json:"abcd"`
	Error    string `json:"error"`
	ExitCode int    `json:"exit_code"`
	Code     string `json:"code,omitempty"`
	Hint     string `json:"hint,omitempty"`
	Next     string `json:"next,omitempty"`
	// OutsiderRule is carried by a refusal or failure of the embargo's
	// commands (embargo_rule.go).
	OutsiderRule string `json:"outsider_rule,omitempty"`
}

// newErrorEnvelope builds the refusal envelope, so the discriminator is stated
// in one place and cannot be forgotten at a call site.
func newErrorEnvelope(msg string, code int) errorEnvelope {
	return errorEnvelope{Abcd: "error", Error: msg, ExitCode: code}
}

// scrubPaths renders err for machine/stderr output with the DEVELOPER-IDENTITY
// portion of any local path removed. cli.Run routes every command error through
// the --json envelope and the stderr line, and an identity-bearing path reaches
// that surface three ways: an os.PathError/os.LinkError embeds one in Error();
// core fmt-formats one via %s (e.g. capture's ledger-path guards); a custom error
// type renders one (e.g. history's home-rooted StorePathError). All three are
// handled (iss-76 — the identity-scrub generalisation of the one branch iss-29
// fixed):
//
//   - the two roots that carry developer identity — the working directory and the
//     home directory — are redacted to "." and "~" wherever they appear, catching
//     fmt-formatted and custom-error-type paths a typed walk cannot see;
//   - any remaining absolute path embedded by os.PathError/os.LinkError (e.g. a
//     path argument outside both roots) is reduced to its base name.
//
// The home redaction and the base-name rule are fsutil.DisplayPathsIn, the one
// statement of how a surface prints a path it names (iss-2609281329007423); the
// working directory is redacted first so a path under it reads "./…", not "~/…".
//
// This is NOT a universal absolute-path scrub: a verb that echoes a user-supplied
// absolute path lying outside both roots (e.g. `library ingest /tmp/x`) still
// surfaces it — that path carries no developer identity, and sanitising such
// verb-level echoes is tracked separately (iss-81). Scrubbing here rather than by
// regex is deliberate: this error surface also carries URLs (fetch failures) that
// an absolute-path regex would mangle.
//
// The root redaction itself is fsutil.RedactRoot: it moved out of this file when
// the ahoy install receipt had to redact the same two roots (iss-177), so what
// counts as a developer-identity root is stated once and read by both the error
// surface here and the receipt in core.
func scrubPaths(err error) string {
	msg := err.Error()
	if cwd, e := os.Getwd(); e == nil {
		msg = fsutil.RedactRoot(msg, cwd, ".")
	}
	return fsutil.DisplayPathsIn(msg, embeddedPaths(err)...)
}

// embeddedPaths collects the filesystem paths carried by os.PathError/os.LinkError
// anywhere in err's Unwrap chain, including errors.Join fan-out.
func embeddedPaths(err error) []string {
	var paths []string
	var walk func(error)
	walk = func(e error) {
		for e != nil {
			switch t := e.(type) {
			case *os.PathError:
				paths = append(paths, t.Path)
			case *os.LinkError:
				paths = append(paths, t.Old, t.New)
			}
			switch u := e.(type) {
			case interface{ Unwrap() error }:
				e = u.Unwrap()
			case interface{ Unwrap() []error }:
				for _, sub := range u.Unwrap() {
					walk(sub)
				}
				return
			default:
				return
			}
		}
	}
	walk(err)
	return paths
}

// render writes v as indented JSON when asJSON is set, otherwise delegates to
// the text renderer. Keeping this one helper is what makes every command's
// --json behaviour uniform. Written to a visible command's stdout, the
// document carries the command's next steps as a top-level next_steps key,
// spliced in after every key it already has (next_steps.go); a streaming
// command's closing summary goes through renderFinal instead, and a document
// a refusal follows through renderRefused.
func render(w io.Writer, asJSON bool, v any, text func(io.Writer)) error {
	return renderAs(w, asJSON, v, text, docOne)
}

// enumHelp renders a closed enum's accepted values for a flag's help line. It
// reads the same slice the reader's membership test and its refusal message read,
// so a value added to core/issueschema reaches all three at once.
func enumHelp(vals []string) string { return strings.Join(vals, " | ") }

// allowedValuesAnnotation is the flag annotation enumFlag records a closed
// set under, which the command facts read (surface.go, flagAllowed).
const allowedValuesAnnotation = "abcd_allowed_values"

// enumFlag declares a string flag that takes one of a closed set of values:
// its help line is lead, the set through enumHelp, then tail, and the set is
// recorded on the flag as an annotation. So the help, the reader's membership
// check and the command facts all read the one slice the caller passes, and a
// value added to it reaches all three at once (spc-2610301431075964 step 1).
func enumFlag(fs *pflag.FlagSet, p *string, name, value, lead string, vals []string, tail string) {
	fs.StringVar(p, name, value, lead+enumHelp(vals)+tail)
	annotateClosedSet(fs, name, vals, "")
}

// allowedEachAnnotation is the flag annotation the list variants of enumFlag
// record beside the closed set, saying what in a list value the set applies
// to: surface.EachMember, or the name of one segment of each value. The
// command facts read it as FlagFact.Each (flagEach).
const allowedEachAnnotation = "abcd_allowed_each"

// enumListFlag declares a string flag that takes a comma-separated list, each
// member one of a closed set: its help line is lead, the set through enumHelp,
// then tail, and the set is recorded on the flag as applying to each member.
// The flag stays a string its reader splits, so the value is read as it was
// before the set was recorded (iss-2611162111195582).
func enumListFlag(fs *pflag.FlagSet, p *string, name, lead string, vals []string, tail string) {
	fs.StringVar(p, name, "", lead+enumHelp(vals)+tail)
	annotateClosedSet(fs, name, vals, surface.EachMember)
}

// enumSliceFlag declares a list flag, repeatable and split on commas as the
// flag library's string slice is, each member one of a closed set: the help
// line and the annotation as enumListFlag records them.
func enumSliceFlag(fs *pflag.FlagSet, p *[]string, name, lead string, vals []string, tail string) {
	fs.StringSliceVar(p, name, nil, lead+enumHelp(vals)+tail)
	annotateClosedSet(fs, name, vals, surface.EachMember)
}

// enumSegmentFlag declares a repeatable flag, never split on commas, whose
// closed set applies to one segment of each value, named by segment, as a
// --route's tier is: the help line is lead, the set through enumHelp, then
// tail, and the set is recorded on the flag with the segment it applies to.
func enumSegmentFlag(fs *pflag.FlagSet, p *[]string, name, segment, lead string, vals []string, tail string) {
	fs.StringArrayVar(p, name, nil, lead+enumHelp(vals)+tail)
	annotateClosedSet(fs, name, vals, segment)
}

// annotateClosedSet records vals on the flag just declared as its closed set,
// copied so a later write to the caller's backing array cannot change what
// the facts say, and each, when it is not empty, as what in a list value the
// set applies to.
func annotateClosedSet(fs *pflag.FlagSet, name string, vals []string, each string) {
	if err := fs.SetAnnotation(name, allowedValuesAnnotation, append([]string{}, vals...)); err != nil {
		panic(err) // the caller declared the flag on the line above
	}
	if each == "" {
		return
	}
	if err := fs.SetAnnotation(name, allowedEachAnnotation, []string{each}); err != nil {
		panic(err)
	}
}

// enumWords is a closed set of a string-kinded core type as the words
// enumFlag takes, in the set's own order, so a flag declares the core's list
// rather than a copy of it.
func enumWords[T ~string](vals []T) []string {
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		out = append(out, string(v))
	}
	return out
}

// flagAllowed is the closed set enumFlag recorded on f, or nil for a flag
// that takes any value.
func flagAllowed(f *pflag.Flag) []string {
	vals, ok := f.Annotations[allowedValuesAnnotation]
	if !ok {
		return nil
	}
	return append([]string{}, vals...)
}

// flagEach is what in a list value the closed set on f applies to, as a list
// variant of enumFlag recorded it, or "" for a flag that takes one value of
// its set, or any value.
func flagEach(f *pflag.Flag) string {
	if vals := f.Annotations[allowedEachAnnotation]; len(vals) == 1 {
		return vals[0]
	}
	return ""
}
