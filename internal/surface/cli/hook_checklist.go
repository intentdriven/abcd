package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// hook_checklist.go — the checklist re-injected at every session start
// (spc-2610230805429429 step 3, "Re-injection"). SessionStart's hooks entry
// has no matcher, so `abcd hook session-start` runs for every source:
// startup, resume, clear and compact. Each of them ends its one output with
// the checklist's render.
//
// The host caps a hook's whole output at 10,000 characters and swaps a longer
// one for a preview, so the checklist shares that cap with everything else
// the hook prints (the away block, the update notices, the inbox greeting and
// the notice count). The hook composes all of that first; the checklist gets
// what it leaves, less a margin, and is the one part that yields.

const (
	// sessionStartOutputCap is the host's cap on a hook's whole output, in
	// characters. The hook measures in bytes, which never undercounts characters.
	sessionStartOutputCap = rules.HostOutputCap
	// sessionStartMargin is kept free under the cap (the spec's margin).
	sessionStartMargin = 500
	// checklistRenderBudget is the checklist's budget when nothing else is
	// printed: the one `abcd checklist render` uses, so the verb shows what a
	// session start with nothing else to say would inject.
	checklistRenderBudget = sessionStartOutputCap - sessionStartMargin
)

// sessionStartBudget is the deadline the session-start hook sets at its start
// for its checklist part. These reads run under it: the checkout root's
// lookup, the read's tracked check and the scanner's identity probe. A
// deadline spent before or during them leaves the checklist out of this
// start, said on stderr in a checkout abcd manages. The hook's other reads are
// not yet bound to it (iss-2611100548341325).
// The host gives the hook's shell 240 seconds, a first run's download of the
// binary among them, so a minute keeps the read well inside what the host
// allows.
//
// A var only so a test can spend it.
var sessionStartBudget = time.Minute

// emitSessionStart writes the session-start hook's one output: composed, the
// text the hook gathered, then the checklist within what composed leaves of
// the cap, read under the hook's deadline (ctx). The rest is never cut; a
// checklist that cannot be read becomes the reader's one line, never an error
// or a non-zero exit. With a line for the person, the output is instead one
// object: the line as systemMessage, which the host shows the person and not
// the model, beside the same text as the additional context.
func emitSessionStart(ctx context.Context, cmd *cobra.Command, composed, person, cwd string) {
	budget := checklistRenderBudget - len(composed) - len(person)
	text := composed + sessionStartChecklist(ctx, cmd.ErrOrStderr(), cwd, budget)
	if person == "" {
		if text != "" {
			io.WriteString(cmd.OutOrStdout(), text)
		}
		return
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	err := enc.Encode(sessionStartOutput{
		SystemMessage:      termsafe.CleanProseLine(person, 1024),
		HookSpecificOutput: sessionStartFields{HookEventName: "SessionStart", AdditionalContext: text},
	})
	if err == nil {
		_, err = io.Copy(cmd.OutOrStdout(), &b)
	}
	if err != nil {
		diagnosticLine(cmd.ErrOrStderr(), "abcd: the session-start output was not written (%s)", err.Error())
	}
}

// sessionStartOutput is the session-start hook's object when it shows the
// person a line.
type sessionStartOutput struct {
	SystemMessage      string             `json:"systemMessage"`
	HookSpecificOutput sessionStartFields `json:"hookSpecificOutput"`
}

type sessionStartFields struct {
	HookEventName     string `json:"hookEventName"`
	AdditionalContext string `json:"additionalContext"`
}

// sessionStartCopiesLine is the person's line about the copies of abcd: the
// copy answering is older than another installed one, or this project's copy
// is older than the user-scope copy, with abcd update, or with what the copies
// wait for while the release is on record as held (heldRelease); "" otherwise,
// on a walled stage, and wherever the copies could not be read. It reads the
// disk and writes nothing, and a panic in it is no line rather than a failed start.
var sessionStartCopiesLine = func(ctx context.Context, cwd string) (line string) {
	defer func() {
		if recover() != nil {
			line = ""
		}
	}()
	if stageActive() || cwd == "" {
		return ""
	}
	inv := ahoy.CopiesContext(ctx, cwd)
	return copies.StartLine(inv, heldRelease(inv), time.Now())
}

// sessionStartChecklist is the checklist's render for the managed checkout at
// cwd within budget bytes: nothing outside a managed checkout, nothing for a
// working copy that has never had a checklist (the intent re-injects "a
// session with a checklist"), and otherwise checklist.Render of what the
// reader returns, which carries its own line when it fell back or found
// nothing usable. It reads no network and writes nothing. Its git calls, the
// root's lookup and the read's (the tracked check and the scanner's identity
// probe), run under the hook's deadline (ctx): a
// deadline spent before or during them leaves the checklist out and says so on
// stderr, so a checklist git did not answer for in time is never shown as one
// git could not judge, and a spent deadline runs no git at all.
func sessionStartChecklist(ctx context.Context, stderr io.Writer, cwd string, budget int) (text string) {
	// A start is never failed for the checklist: a panic in the read or the
	// render is the line, not a crash of the hook.
	defer func() {
		if recover() != nil {
			text = checklist.Render(checklist.Result{Source: checklist.FromNothing, Unread: true,
				Reason: "No checklist to show: it could not be read at this start; `abcd checklist` says why."}, budget)
		}
	}()
	if stageActive() {
		return ""
	}
	// A spent deadline is named only where abcd manages the checkout, asked
	// with no git (looksManaged): any other checkout hears nothing.
	spent := func() bool {
		if ctx.Err() == nil {
			return false
		}
		if looksManaged(cwd) {
			diagnosticLine(stderr, "abcd checklist: the checklist was not read at this start, the hook's time being spent; `abcd checklist` shows it")
		}
		return true
	}
	// A deadline already spent runs no git at all, not even the root's.
	if spent() {
		return ""
	}
	root, ok := managedRootContext(ctx, cwd)
	if !ok {
		spent()
		return ""
	}
	if !checklistFilesExist(root) {
		return ""
	}
	res := checklist.ReadContext(ctx, root)
	if spent() {
		return ""
	}
	return checklist.Render(res, budget)
}

// recordCompaction is the PreCompact event sidecar (spc-2610230805429429
// step 6): the compaction's time and trigger are appended to the managed
// checkout's checklist.events.jsonl. It never blocks the compaction: the
// hook's exit and its stdout are the reset's alone, and a compaction that
// could not be recorded is one line on stderr saying so. Outside a managed
// checkout, and on a walled stage, it records nothing and says nothing, as the
// other checklist hooks stand aside there.
func recordCompaction(w io.Writer, cwd, trigger string) {
	defer func() {
		if recover() != nil {
			fmt.Fprintln(w, "abcd checklist: the compaction was not recorded in "+checklist.EventsRelPath+" (the record failed); the compaction goes ahead")
		}
	}()
	if stageActive() {
		return
	}
	if cwd == "" {
		if wd, err := os.Getwd(); err == nil {
			cwd = wd
		}
	}
	root, ok := managedRoot(cwd)
	if !ok {
		return
	}
	if err := checklist.RecordCompaction(root, trigger, time.Now()); err != nil {
		fmt.Fprintf(w, "abcd checklist: the compaction was not recorded in %s (%s); the compaction goes ahead\n",
			checklist.EventsRelPath, termsafe.Sanitize(fsutil.RedactHome(strings.ReplaceAll(err.Error(), root, "<checkout>"))))
	}
}

// checklistPromptNote is the behind note a present session's last stop left
// for this prompt (spc-2610230805429429 step 4): the stop hook's message
// reaches the person, not the model, so the next prompt carries the same note
// into the session's context, once, outside the rules loader's dedup ledger.
// It reads the session's state in the working copy the session acts from, and
// nothing else: no owed reading, no network. Outside a managed checkout, on a
// drive's stage, or with a session id the store cannot key, it adds nothing;
// a state that cannot be read adds nothing and is named on stderr. Its git
// calls, naming the checkout and the session's copy, run under the prompt
// hook's one deadline (ctx); a deadline spent first leaves the note waiting in
// the state for a later prompt.
func checklistPromptNote(ctx context.Context, stderr io.Writer, cwd, sessionID string) string {
	if stageActive() || !autonomy.ValidSessionID(sessionID) || ctx.Err() != nil {
		return ""
	}
	if _, ok := managedRootContext(ctx, cwd); !ok {
		return ""
	}
	copyRoot, _, err := autonomy.ResolveCopyContext(ctx, cwd, sessionID, autonomy.Options{})
	if err != nil {
		return ""
	}
	note, err := autonomy.TakeChecklistNote(ctx, copyRoot, sessionID)
	if err != nil {
		// A deadline spent leaves the note waiting, and is no fault to name.
		if ctx.Err() != nil {
			return ""
		}
		diagnosticLine(stderr, "abcd checklist: no behind note is shown (%s)", fsutil.RedactHome(err.Error()))
		return ""
	}
	if note == "" {
		return ""
	}
	return "## CHECKLIST\n\n" + note + "\n"
}
