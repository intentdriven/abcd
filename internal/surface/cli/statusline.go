package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/core/statusline"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/procgroup"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// statuslineStore is the noun the checkout-root refusal is phrased with, for
// the board's resolution of the same checkout (board.go). The status verb
// resolves through statusline.CheckoutRoot, which is bounded and phrases no
// refusal: no checkout is simply "not managed".
const statuslineStore = "the status line"

// statuslineFallbackEnv marks the environment of the previous status command
// while this verb runs it. A run that finds it already set IS that previous
// command, or something it ran: the recorded command reaches abcd's own
// status verb — a hand-wired `abcd statusline`, a path detection did not
// recognise as abcd's — and running the previous command again from here
// would run this verb again, without end (871 nested processes in four
// seconds, measured 2026-09-15). Install refuses to record such a command
// (ahoy's statusVerbRe); this is the guard for a setting written by hand or
// by an older abcd, and it fails closed: the recursion is refused at depth
// one, whatever the previous command would have printed.
const statuslineFallbackEnv = "ABCD_STATUSLINE_FALLBACK"

// The status line's time bounds (iss-2610050556383525). The harness waits on
// this verb on every refresh of every session, so nothing it waits for may be
// unbounded: a hung git, a stalled filesystem or a stdin the harness never
// closes would otherwise freeze the person's status line for as long as the
// hang lasts.
//
// statuslineBudget is the hard ceiling on abcd's OWN work — reading the
// payload and the setting, resolving the checkout, deciding whether it is
// managed, composing the row. Half a second: the work is a few small file
// reads, a handful of directory listings and a few git questions, measured in
// tens of milliseconds, so the ceiling is never the cost of an ordinary
// refresh, only the cap on an extraordinary one. It is enforced by a
// watchdog: the work runs in a goroutine that never touches the streams, and
// at the ceiling the verb stops waiting for it, prints nothing and exits 0.
// What the goroutine was blocked in ends with the process.
//
// statuslineGitBudget is the share of that ceiling git may take, spent across
// all of the row's git questions (statusline.CheckoutRoot, the root commit
// ahoy.ManagedContext asks for when a checkout carries no marker block, and
// the branch). A git still running at it is KILLED rather than abandoned, and
// it ends early enough that the rest of the row still renders inside the
// ceiling: a slow branch costs the row its branch, not the row.
//
// previousCommandBudget bounds the person's own previous status command, run
// outside managed checkouts. It is the person's command, not abcd's work, so
// it gets its own and far more generous bound: five seconds lets a slow but
// working command (a package runner's first start) keep its line, and still
// ends a hang. At it the command's whole process group is killed, the output
// it already printed stands, and the verb exits 0.
//
// The three are variables only so a test can resize them: a test that proves
// a bound STOPS slow work widens them past what a loaded machine's real git
// can outrun. TestStatuslineBudgetIsUnderASecond pins the values below, so a
// changed production value fails a test.
var (
	statuslineBudget      = 500 * time.Millisecond
	statuslineGitBudget   = 300 * time.Millisecond
	previousCommandBudget = 5 * time.Second
)

// statuslineGitContext derives the context every git question of one refresh
// runs under from abcd's own: it ends at the git budget. It is a variable only
// so a test can end git's share when the git it is about has started, rather
// than on a clock that the test's other gits race on a loaded machine
// (iss-2610230814127624); the verb reads it once, with the budgets.
var statuslineGitContext = func(parent context.Context, gitBudget time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, gitBudget)
}

// The row's merging element reads the kept facilitator.mode, through landing,
// which core/statusline cannot import (landing reaches ahoy, and ahoy reads
// statusline: the import would close a cycle). The bare board composes the same
// row with the live reading instead (board.go).
func init() { statusline.MergingMode = landing.KeptMerging }

// The row's prompts element reads the away store's prompt record, which
// core/statusline cannot import either (autonomy reaches ahoy); the verb and
// the board count it through this reader alike (iss-2611300053442453).
func init() { statusline.PromptsRecorded = statusPrompts }

// statusPrompts counts the approval prompts recorded for the repository at
// root within the window bare `abcd mode` lists (promptsWithin), read through
// the away store's own guarded reader: a regular file this account owns that
// no one else can write, within its 64 KiB cap. It never fails the row. The
// root commit that keys the store is asked of git under ctx, the row's git
// share, so a git that does not answer in time costs the element alone; no
// home, no root commit or no record is zero, silently; a record the store
// refuses is zero and one note naming it, masked, with no local path.
func statusPrompts(ctx context.Context, root string) (statusline.PromptCounts, string) {
	var c statusline.PromptCounts
	home, err := os.UserHomeDir()
	if err != nil {
		return c, ""
	}
	sha, err := gitutil.RootCommitContext(ctx, root)
	if err != nil || !gitutil.IsFullSHA(sha) {
		return c, ""
	}
	st, err := autonomy.StoreAt(home, sha)
	if err != nil {
		return c, ""
	}
	all, err := st.Prompts()
	if err != nil {
		if errors.Is(err, autonomy.ErrUnsafe) {
			return c, "statusline: DROPPED the prompts count — " + strings.TrimPrefix(scrubPaths(err), "autonomy: ")
		}
		return c, ""
	}
	for _, p := range promptsWithin(all, time.Now()) {
		switch p.Outcome {
		case autonomy.PromptWaiting:
			c.Waiting++
		case autonomy.PromptRefused:
			c.Refused++
		}
	}
	return c, ""
}

// previousCommandWaitDelay is how long the verb waits, after killing the
// previous command's group, for the command to exit. The verb's own streams
// are files, which the command writes to directly; any other writer (a test's
// buffer) is read to EOF before the command is waited for
// (procgroup.RunToEOF), so a command that answered is never reported as a
// wait that ran out.
const previousCommandWaitDelay = 100 * time.Millisecond

// newStatuslineCommand builds the `statusline` verb — the harness-facing shell
// around internal/core/statusline's one render (spc-70). The harness runs it
// on every status refresh with its JSON status payload on stdin, and shows
// whatever it prints on the status line.
//
// In a managed checkout it prints abcd's row: the badge first, then the
// repository, the branch, and the payload and record elements the setting
// leaves on. Anywhere else, or with the setting's off switch thrown, it runs
// the user's PREVIOUS status command — recorded at install — with the same
// stdin, and its output and exit code are this verb's (ac-5, ac-6). That is
// how one harness-wide setting yields abcd's line in managed repositories and
// the user's own line everywhere else. With nothing recorded it prints
// nothing and exits 0.
//
// It never prompts, never reads a terminal, never touches the network, and
// writes one file only: when it renders abcd's own row for a payload carrying
// the session id and the context percentage, it records that percentage in the
// session's fill file, ~/.abcd.noindex/fill/<sha256 of the session id>.json,
// for the prompt hook to read how full the session is, with the rest of the
// last payload beside it (the model, its effort, the usage windows and when
// each starts again, the checkout's root commit and the time), and only into
// a fill directory the session-start hook already made (recordStatusFill; the product
// thinker's ruling of 2026-10-11 on iss-2610050556383525). It writes nothing
// else, creates no directory, and the pass-through path writes nothing at all
// (TestStatuslineWritesOnlyTheFillFile and TestStatusVerbReachesNoWritePrimitive
// hold it). Every step it waits on is
// bounded (statuslineBudget and its siblings above): at a bound it prints
// what it has — a row without the element that did not answer, the previous
// command's output so far, or nothing — says why on stderr, and exits 0. A payload that does not parse, or is over the cap, is
// named on stderr and the row still renders without its payload elements: a
// status surface that goes blank on a bad payload hides the parked stop the
// badge exists to show.
func newStatuslineCommand(asJSON *bool) *cobra.Command {
	return &cobra.Command{
		Use: "statusline",
		Long: "Render abcd's row for the host harness's status line.\n\n" +
			"The harness runs this on every status refresh, with its JSON status\n" +
			"payload on stdin, and shows what it prints. In a checkout abcd manages the\n" +
			"row is abcd's own: the presence badge first — `abcd-managed`, `waiting on\n" +
			"the technical facilitator` or `waiting on the product thinker`, from the state\n" +
			"`abcd mode` stores, its colour ending at the badge — then the session's\n" +
			"name when the harness supplies one; then, while approval prompts met\n" +
			"nobody at the terminal in the last 24 hours (the ones bare `abcd mode`\n" +
			"lists), the count recorded as waiting and as refused (`2 prompts\n" +
			"waited, 1 refused`; abcd does not see a prompt answered), and nothing at\n" +
			"zero; then the repository name, the branch,\n" +
			"`facilitator:` naming the repository's facilitator.mode, human or auto, and\n" +
			"whose setting decides it (`facilitator: auto (project)`, `facilitator: human\n" +
			"(computer)`, `facilitator: human (not set)`), as last read: the default\n" +
			"branch's committed `.abcd/config.json` as the prompt hook last read it and\n" +
			"kept it, with `, read 14:02` once that branch has moved, and the machine\n" +
			"layer as it is now; `facilitator: not read` with no reading kept. The merge\n" +
			"gate does not rely on it, and it is not the state `abcd mode` keeps. Then the\n" +
			"model, the context\n" +
			"percentage, the five-hour and seven-day usage percentages, and the record's\n" +
			"counts of intents not yet shipped and open issues. Each element after the\n" +
			"session name is switchable in\n" +
			"`" + abcdhome.Display("statusline.json") + "`; a payload field the harness did not\n" +
			"supply drops its element with no placeholder.\n\n" +
			"Outside a managed checkout, or with `disabled` set in the user-level\n" +
			"setting, it runs the status command recorded there at install time with the\n" +
			"same stdin and passes its output and exit code through unchanged, so the\n" +
			"user's own line is untouched everywhere abcd does not manage. With none\n" +
			"recorded it prints nothing and exits 0.\n\n" +
			"The checkout is resolved from the payload's `cwd` (falling back to the\n" +
			"working directory). Empty stdin is an empty payload. It writes one file\n" +
			"only: when it renders abcd's own row for a payload carrying the session id\n" +
			"and the context percentage, it records that percentage and the time in the\n" +
			"session's fill file, `" + rules.FillDirDisplay + "<sha256 of the session id>.json`,\n" +
			"where abcd's prompt hook reads how full the session is, and beside them the\n" +
			"rest of the last payload: the model, its effort, the five-hour and seven-day\n" +
			"usage with when each starts again, and the checkout's root commit, which the\n" +
			"dashboard reads. No path and no project text is kept. It writes there only\n" +
			"when that folder already exists (abcd's session-start hook makes it), creates\n" +
			"no folder, and writes nothing else, nor anything at all when it runs the\n" +
			"recorded command. Nothing here prompts, reads a terminal, or touches the\n" +
			"network.\n\n" +
			"It is time-bounded, because the harness waits on it at every refresh: abcd's\n" +
			"own work stops at " + statuslineBudget.String() + " and the recorded status command at " +
			previousCommandBudget.String() + ".\n" +
			"At either bound it prints what it has (a row without the element that did\n" +
			"not answer, the command's output so far, or nothing), says why on stderr and\n" +
			"exits 0. With --json the row is emitted as its ordered elements, each with a\n" +
			"key, a rendered and a plain form.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			stderr := cmd.ErrOrStderr()
			note := func(format string, a ...any) {
				fmt.Fprintf(stderr, "abcd statusline: "+format+"\n", a...)
			}

			// The budgets are read once, here: a decision abandoned at the
			// ceiling runs on, and it must not read them again later.
			budget, gitBudget, gitContext := statuslineBudget, statuslineGitBudget, statuslineGitContext
			ctx, cancel := context.WithTimeout(context.Background(), budget)
			defer cancel()
			gitCtx, cancelGit := gitContext(ctx, gitBudget)
			defer cancelGit()

			// The watchdog. The decision is made in a goroutine that returns a
			// value and never writes a stream, so a decision abandoned at the
			// ceiling cannot print over the verb's answer afterwards; the
			// channel is buffered so the goroutine never blocks on a send
			// nobody is waiting for.
			done := make(chan statusDecision, 1)
			stdin := cmd.InOrStdin()
			go func() { done <- decideStatus(gitCtx, gitBudget, stdin) }()
			var d statusDecision
			select {
			case d = <-done:
			case <-ctx.Done():
				note("abcd's own work did not finish within %s, so the status line is empty for this refresh", budget)
				return nil
			}

			for _, n := range d.notes {
				note("%s", termsafe.Sanitize(n))
			}
			switch {
			case d.err != nil:
				return d.err
			case d.blank:
				return nil
			case d.previous:
				return runPreviousStatusCommand(cmd, d.set.PreviousCommand, d.raw, note)
			}
			return render(cmd.OutOrStdout(), *asJSON, d.row, func(w io.Writer) {
				fmt.Fprintln(w, d.row.String())
			})
		},
	}
}

// statusDecision is what one refresh decided, before anything is printed:
// abcd's row, or the previous command, or nothing, and the notes to put on
// stderr on the way.
type statusDecision struct {
	// raw is the payload exactly as read: the previous command gets the SAME
	// stdin.
	raw []byte
	set statusline.Settings
	// notes are already phrased; the caller prefixes and sanitises them.
	notes []string
	// previous: run the person's previous status command.
	previous bool
	// blank: print nothing. Git did not answer for the checkout in time, so
	// whether abcd manages it is unknown, and neither abcd's row nor the
	// previous command can be vouched for.
	blank bool
	row   statusline.Row
	err   error
}

// decideStatus is the whole of abcd's own work for one refresh: read the
// payload, load the setting, resolve the checkout, decide whether it is
// managed, and compose the row. It runs under the watchdog, so it writes no
// stream; everything it would say is returned as notes. Git is bounded by
// gitCtx, which ends at gitBudget.
func decideStatus(gitCtx context.Context, gitBudget time.Duration, stdin io.Reader) statusDecision {
	var d statusDecision
	raw, payload, notes := readStatusPayload(stdin)
	d.raw = raw
	d.notes = append(d.notes, notes...)

	cwd := payload.Cwd
	if cwd == "" {
		wd, err := os.Getwd()
		if err != nil {
			d.err = err
			return d
		}
		cwd = wd
	}

	set, setNotes, err := statusline.Load()
	if err != nil {
		// A setting that IS the caller's word and is malformed: named, and
		// the bundled defaults render rather than the row going blank.
		d.notes = append(d.notes, err.Error()+"; the bundled defaults render")
		set = statusline.Defaults()
	}
	d.notes = append(d.notes, setNotes...)
	d.set = set

	root, rootErr := statusline.CheckoutRoot(gitCtx, cwd)
	if rootErr != nil && !errors.Is(rootErr, statusline.ErrNoCheckout) {
		d.notes = append(d.notes, fmt.Sprintf("git did not name the checkout within %s, so the status line is empty for this refresh", gitBudget))
		d.blank = true
		return d
	}
	managed := false
	if rootErr == nil {
		var mErr error
		if managed, mErr = ahoy.ManagedContext(gitCtx, root); mErr != nil {
			note := fmt.Sprintf("git did not say within %s whether abcd manages this checkout, so the status line is empty for this refresh", gitBudget)
			if errors.Is(mErr, gitutil.ErrNoRootAnswer) {
				note = "git gave no root commit for this checkout, so whether abcd manages it is unknown and the status line is empty for this refresh"
			}
			d.notes = append(d.notes, note)
			d.blank = true
			return d
		}
	}
	if !managed || set.Disabled {
		d.previous = true
		return d
	}

	res, err := statusline.ComposeContext(gitCtx, root, payload, set)
	if err != nil {
		d.err = fmt.Errorf("abcd statusline: %w", err)
		return d
	}
	d.notes = append(d.notes, res.Notes...)
	d.row = res.Row
	if n := recordStatusFill(gitCtx, root, payload); n != "" {
		d.notes = append(d.notes, n)
	}
	return d
}

// statusFillClock is the clock the fill's `at` is read from; a variable so a
// test can fix it.
var statusFillClock = time.Now

// statusRootCommit is how the fill's root commit is asked of git; a variable
// so a test counts the questions a refresh asks.
var statusRootCommit = gitutil.RootCommitContext

// recordStatusFill is the status line's one write (spc-2610111627213138 step
// 5; the product thinker's ruling of 2026-10-11, "Allow one fill file"): the
// payload's context percentage, recorded for its session in the session's
// fill file under ~/.abcd.noindex/fill/, where the prompt hook reads how full
// the session is, with the rest of the last payload beside it — the model,
// its effort, both usage windows with when each starts again, the root commit
// of the checkout at root and the time (statusline.LastPayloadOf;
// spc-2610040741034208 step 3), which the dashboard reads. It runs only on the
// path that renders abcd's own row, never when the person's previous status
// command runs, and only when the payload carries both the session id and the
// context percentage, and the fill directory is there. The root commit is
// asked of git under gitCtx, the row's git share; a git that does not answer
// in time leaves the root commit the session's record already held, and one
// that answers with a failure or no root commit leaves none.
//
// It is the only call of rules.WriteFillRecord on the verb's path, and the
// only write there at all (TestStatusVerbReachesNoWritePrimitive holds both).
// A fill directory that is not there, the session-start hook not installed or
// the folder swept, is skipped with no notice, since a stateless verb cannot
// say it once; any other failed write is returned as a note for stderr, and
// the row renders either way.
func recordStatusFill(gitCtx context.Context, root string, p statusline.Payload) string {
	if p.SessionID == "" || p.ContextPct == nil {
		return ""
	}
	home := rules.UserHome()
	// No fill directory, no write: asked before git, so a machine without
	// the session-start hook pays no git question for a record it skips.
	if !rules.HasFillDirectory(home) {
		return ""
	}
	sha, err := statusRootCommit(gitCtx, root)
	switch {
	case err != nil && (errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || gitCtx.Err() != nil):
		// Git did not answer in time: the session keeps the root commit its
		// record already holds, so a slow refresh does not drop the session
		// from its project. A record with none keeps none.
		sha = ""
		if prev, ok := rules.ReadFillRecord(home, p.SessionID); ok {
			sha = prev.RootCommit
		}
	case err != nil || !gitutil.IsFullSHA(sha):
		// Git answered, and not with a root commit: the session has left
		// the checkout, or never had one, and the record keeps none rather
		// than the project it was in before.
		sha = ""
	}
	rec, ok := statusline.LastPayloadOf(p, sha, statusFillClock())
	if !ok {
		return ""
	}
	err = rules.WriteFillRecord(home, p.SessionID, rec)
	if err == nil || errors.Is(err, rules.ErrNoFillDirectory) {
		return ""
	}
	return "the session's context fill was not recorded (" + strings.TrimPrefix(err.Error(), "rules: ") + "); the row renders without it"
}

// readStatusPayload reads the harness payload under the hook cap and parses
// it. It returns the raw bytes — the previous command gets the SAME stdin —
// the parsed payload, which is the zero Payload wherever the read or the parse
// failed, and the notes it had to make. Nothing here is fatal: empty stdin is
// the ordinary case for a human running the verb by hand and for the smoke
// harness, so it is silent; an over-cap or unparseable payload is named and
// the row renders without its payload elements. The cap is read one byte past
// so an over-cap payload is discarded whole rather than truncated into a
// severed prefix the parser would misblame as malformed (readHookInput's
// reason). It writes no stream: it runs under the watchdog.
func readStatusPayload(stdin io.Reader) ([]byte, statusline.Payload, []string) {
	raw, err := io.ReadAll(io.LimitReader(stdin, maxHookStdinBytes+1))
	if err != nil {
		return nil, statusline.Payload{}, []string{fmt.Sprintf("unreadable stdin (%s); rendering without the payload", err.Error())}
	}
	if len(raw) > maxHookStdinBytes {
		return nil, statusline.Payload{}, []string{fmt.Sprintf("payload is over the %d-byte cap; it was discarded unparsed", maxHookStdinBytes)}
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return raw, statusline.Payload{}, nil
	}
	p, err := statusline.ParsePayload(raw)
	if err != nil {
		return raw, statusline.Payload{}, []string{err.Error() + "; rendering without the payload"}
	}
	return raw, p, nil
}

// systemShell is the shell a command line the person wrote runs under (the
// previous status command, the report editor): the system's own, by its
// absolute path, which every supported platform has, so the sh first on PATH
// is never what runs it. The command line itself still finds its programs on
// the PATH it is given.
const systemShell = "/bin/sh"

// runPreviousStatusCommand is the ac-5/ac-6 fallback: the user's own status
// command, recorded at install from the harness's configuration, runs through
// `/bin/sh -c` exactly as the harness would have run it, with the payload abcd
// received on its stdin, and its streams and exit code are passed through
// unchanged. The command is the caller's own word — the setting is a
// trust-boundary read that refuses a file the caller does not own or that
// others can write — and it is the command the harness was running before
// abcd took the row, so running it is restoring the user's line, not
// executing configuration abcd chose. With nothing recorded there is nothing
// to restore: print nothing, exit 0.
//
// The one thing it will not do is run itself. The child's environment carries
// statuslineFallbackEnv, and a run that finds the marker already set is a
// previous command that reached abcd's own status verb: it prints nothing,
// says so once through note, and exits 0 — the status line goes blank rather
// than the machine forking, and the note names what to fix.
//
// It runs under previousCommandBudget. At the bound its process group is
// killed, the output it already printed stands, one note says so, and the
// exit is 0: the line the person sees is what their command managed to say,
// never a frozen status line and never abcd's error in its place.
func runPreviousStatusCommand(cmd *cobra.Command, previous string, stdin []byte, note func(string, ...any)) error {
	if previous == "" {
		return nil
	}
	if os.Getenv(statuslineFallbackEnv) != "" {
		note("the previous status command recorded in %s reaches abcd's own status verb, so abcd refused to recurse; "+
			"remove it from the setting (or from the harness setting it was recorded from) to restore the line",
			statusline.SettingsDisplay)
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), previousCommandBudget)
	defer cancel()
	sh := exec.CommandContext(ctx, systemShell, "-c", previous)
	sh.Env = append(os.Environ(), statuslineFallbackEnv+"=1")
	sh.Stdin = bytes.NewReader(stdin)
	// The command leads its own process group, and the bound kills the group
	// through the pid this handle holds — never a pattern, never another
	// process — so a pipeline or a background child it started ends with it
	// rather than outliving the refresh.
	procgroup.Bound(sh, previousCommandWaitDelay)
	err := procgroup.RunToEOF(ctx, sh, cmd.OutOrStdout(), cmd.ErrOrStderr())
	var exit *exec.ExitError
	switch {
	case err == nil:
		return nil
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		// Whatever it printed before the bound has already reached the
		// harness and stands; the line is that, not an error.
		note("the previous status command recorded in %s did not finish within %s and was stopped; its output so far stands",
			statusline.SettingsDisplay, previousCommandBudget)
		return nil
	case errors.As(err, &exit):
		// Its exit code is ours, and it has already said whatever it had to say.
		return &exitError{Code: exit.ExitCode(), Msg: ""}
	default:
		return fmt.Errorf("abcd statusline: the previous status command could not be run: %s", termsafe.Sanitize(err.Error()))
	}
}
