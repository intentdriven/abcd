package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// hook_away.go — the away record told to the agent and shown to the
// person (spc-2610180914469489 step 2). The session-start hook, on every
// source (`compact` included), adds the away block to the agent's context
// while the record holds. So does the prompt hook, outside the rules loader's
// dedup ledger, on a session's first prompt and whenever the block it last
// sent may no longer stand; on the other prompts it adds one line naming that
// block (iss-2612230853209315). The prompt hook also shows the person one
// line (a systemMessage) saying so, or, once the window has lapsed unclosed
// with anything unread, one line naming `abcd mode back`, and the agent one
// line saying the away checks no longer hold (iss-2611211733085834). While a
// record an agent's session closed waits for the person, it shows them who
// ended the mode and tells the agent the same (iss-2612222328489228). A session
// sent the block is told once when the mode has ended, and a record that cannot
// be read is said to both.
//
// The block's words come from the away record, which lives in the away store
// under the home folder (owner-only, checked as rules.json is), never from a
// tracked file, and every interpolated value is cleaned to one line.

// awayBlock is the agent-facing block for a record that holds. auto is
// whether facilitator.mode resolves to auto, which grants the agent's own
// landing in the question route (iss-2612080902589719).
func awayBlock(rec *autonomy.Record, auto bool) string {
	var b strings.Builder
	b.WriteString("## AWAY\n\n")
	for _, l := range rec.Terms() {
		b.WriteString(l + "\n")
	}
	b.WriteString("\nThe mode is never permission for anything. While it holds, a turn's end is checked: while work is owed the session keeps working, and it waits only with a scheduled wake that fires soon enough.\n\n")
	b.WriteString("Never ask the person a question while they are away.\n")
	b.WriteString(autonomy.QuestionRoute(auto) + "\n")
	b.WriteString("An intent's open planning question is never a reason to stop: settle it " + intent.OpenQuestionsAwayRoute + " (iss-2611260602175153).\n")
	b.WriteString(autonomy.DeclinedCallLine() + "\n")
	b.WriteString("\nRun `abcd mode back` only on the person's word in this session. A record this session closes stays in front of the person (bare `abcd mode` and `abcd mode queue` show what it held, and setting the mode again carries it) until the person runs `abcd mode back --ack` at their own terminal.\n")
	return b.String()
}

// awayView is what the away record adds to one prompt: the block for the
// agent and the line for the person, either possibly empty.
type awayView struct {
	Block   string
	Message string
	// Holds is whether the away record holds at this prompt, and Record is
	// that record when it does.
	Holds  bool
	Record *autonomy.Record
	// Read is whether the record was read, so that one which does not hold
	// is known not to.
	Read bool
	// Repo is the root commit of the repository whose record was asked for,
	// "" where none was: what the session's away mark is kept by.
	Repo string
}

// readPromptAway reads the away record for the repository whose root commit
// the live drain already looked up for this prompt, so the router still makes
// one root-commit lookup a prompt, and only when abcd manages the checkout at
// root (the loader's root for this prompt). It fails open: a record that cannot be read
// safely is named on stderr and adds nothing; with no root commit (outside a
// checkout, or git not answering in time) it adds nothing silently.
func readPromptAway(stderr io.Writer, drained rootLookup, root string, auto bool) awayView {
	if stageActive() || !autonomy.Managed(root) || !drained.asked || drained.err != nil || drained.sha == "" {
		return awayView{}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return awayView{}
	}
	st, err := autonomy.StoreAt(home, drained.sha)
	if err != nil {
		return awayView{}
	}
	now := time.Now()
	rec, holds, err := st.Away(now)
	if err != nil {
		diagnosticLine(stderr, "abcd mode: %s; read as not away", fsutil.RedactHome(err.Error()))
		person, session := autonomy.UnreadLines()
		return awayView{Block: asBlock(session), Message: person, Repo: drained.sha}
	}
	switch {
	case holds:
		return awayView{Block: awayBlock(rec, auto), Message: rec.PersonLine(), Holds: true, Record: rec, Read: true, Repo: drained.sha}
	case rec.Lapsed(now):
		// The stop check no longer looks, so a watched home-folder directory
		// gone is told here (iss-2612201912320408).
		dirs := st.ShownHomeDirsAlarm(rec, now) != ""
		return awayView{Block: asBlock(rec.LapsedSessionLine(dirs)), Message: rec.LapsedLine(dirs), Read: true, Repo: drained.sha}
	case rec.Unacknowledged():
		return awayView{Block: asBlock(rec.EndedSessionLine()), Message: rec.EndedLine(), Read: true, Repo: drained.sha}
	}
	return awayView{Read: true, Repo: drained.sha}
}

// promptConversation opens the session's conversation window when the away
// record holds and the prompt is one the person typed
// (iss-2611260602137306), and returns the agent's line saying so, or "". It
// reads and writes only the session's state in its start copy, under ctx, the
// hook's deadline: a deadline spent before the prompt is judged, like any
// other failure, is named in one line on stderr and opens nothing, so the
// session stays away, as it was.
func promptConversation(ctx context.Context, stderr io.Writer, cwd, sessionID, prompt, source string, rec *autonomy.Record) string {
	if stageActive() || !autonomy.ValidSessionID(sessionID) {
		return ""
	}
	opened, err := false, ctx.Err()
	if err == nil {
		var copyRoot string
		if copyRoot, _, err = autonomy.ResolveCopyContext(ctx, cwd, sessionID, autonomy.Options{}); err == nil {
			opened, err = autonomy.NotePrompt(ctx, copyRoot, sessionID, prompt, source, rec, time.Now())
		}
	}
	if err != nil {
		why := err.Error()
		if ctx.Err() != nil {
			why = "the hook's time was spent before the prompt was judged"
		}
		diagnosticLine(stderr, "abcd mode: the prompt did not open the conversation window (%s)", fsutil.RedactHome(why))
		return ""
	}
	if !opened {
		return ""
	}
	return asBlock(autonomy.ConversationLine())
}

// asBlock ends a one-line block with its newline, as every block the prompt
// hook joins ends; an empty line stays empty.
func asBlock(line string) string {
	if line == "" {
		return ""
	}
	return line + "\n"
}

// promptFacilitator is facilitator.mode as one prompt reads it
// (landing.AutoForSessions), the zero Facilitator, read as human, where it is
// not read. Only in a checkout abcd manages at root, and never on a drive's
// stage, as the away record is read. Its git questions are bounded by ctx, the
// hook's one deadline: a deadline spent reads nothing and names nothing, and
// any other failed read is named on stderr and reads as human, as every other
// reader of it does.
func promptFacilitator(ctx context.Context, stderr io.Writer, root string) landing.Facilitator {
	if root == "" || stageActive() || ctx.Err() != nil || !autonomy.Managed(root) {
		return landing.Facilitator{}
	}
	f, err := landing.AutoForSessions(ctx, root)
	if err != nil {
		if ctx.Err() == nil {
			msg := strings.ReplaceAll(fsutil.RedactHome(err.Error()), root, ".")
			diagnosticLine(stderr, "abcd: %s; %s reads as %s", termsafe.CleanProseLine(msg, 300), landing.KeyFacilitatorMode, landing.ModeHuman)
		}
		return landing.Facilitator{}
	}
	return f
}

// facilitatorAuto reports whether facilitator.mode resolves to auto for the
// checkout at root (promptFacilitator): what the away block, the guard's away
// refusal and the stop check's question reason ask, so that under auto their
// route grants the agent's own landing (iss-2612080902589719).
func facilitatorAuto(ctx context.Context, stderr io.Writer, root string) bool {
	return promptFacilitator(ctx, stderr, root).Mode == landing.ModeAuto
}

// promptFacilitatorLine is what facilitator.mode adds to one prompt: while it
// resolves to auto, one line saying what that means for a session and whose
// setting it is (landing.AutoSessionLine, iss-2611211700231699), sent beside the away
// block on every prompt and outside the rules loader's dedup ledger, and ""
// otherwise.
func promptFacilitatorLine(f landing.Facilitator) string {
	return asBlock(landing.AutoSessionLine(f))
}

// readAwayFailOpen is the hooks' read of the away record: ok false when there
// is nothing to read here (no checkout, no root commit, no home) or the
// record failed the store's checks, which is named on stderr.
func readAwayFailOpen(stderr io.Writer, cwd string) (*autonomy.Record, bool, bool) {
	if cwd == "" {
		return nil, false, false
	}
	_, st, err := autonomy.Resolve(cwd, autonomy.Options{})
	if err != nil {
		return nil, false, false
	}
	rec, holds, err := st.Away(time.Now())
	if err != nil {
		diagnosticLine(stderr, "abcd mode: %s; read as not away", fsutil.RedactHome(err.Error()))
		return nil, false, false
	}
	return rec, holds, true
}

// managedRoot is the root of the checkout cwd stands in, and whether abcd
// manages it (autonomy.Managed). Every away hook and the branch recorder ask
// it first: outside a managed checkout they read nothing, write nothing and
// say nothing, and run no git at all where the checkout's .git is a folder.
func managedRoot(cwd string) (string, bool) { return managedRootContext(context.Background(), cwd) }

// looksManaged reports, running no git, whether cwd stands in a checkout whose
// root holds a .abcd/ folder: what a hook whose deadline was spent before it
// could name the checkout asks before it says so, so a checkout abcd does not
// manage hears nothing. A linked worktree whose .abcd/ is only in its main
// worktree cannot be told without git, and stays silent.
func looksManaged(cwd string) bool {
	if cwd == "" {
		return false
	}
	shaped := gitutil.RepoShapedRoot(cwd)
	if shaped == "" {
		return false
	}
	fi, err := os.Lstat(filepath.Join(shaped, ".abcd"))
	return err == nil && fi.IsDir()
}

// managedRootContext is managedRoot with its git calls bound to ctx, for a
// hook on a deadline: a call ctx ended answers false, and the caller tells a
// spent deadline from an unmanaged checkout by ctx.Err.
func managedRootContext(ctx context.Context, cwd string) (string, bool) {
	if cwd == "" {
		return "", false
	}
	// The marker first, with no git at all: the nearest folder holding a
	// .git entry. A plain .git folder with no .abcd/ beside it is a
	// checkout abcd does not manage, and the hooks leave it untouched; only
	// a managed-looking one, or a linked worktree's .git file, is asked of
	// git.
	shaped := gitutil.RepoShapedRoot(cwd)
	if shaped == "" {
		return "", false
	}
	if fi, err := os.Lstat(filepath.Join(shaped, ".git")); err == nil && fi.IsDir() && !autonomy.ManagedContext(ctx, shaped) {
		return "", false
	}
	root, err := gitutil.CheckoutRootContext(ctx, cwd, autonomy.StoreName)
	if err != nil || !autonomy.ManagedContext(ctx, root) {
		return "", false
	}
	return root, true
}

// sessionStartAway notes the session's start copy and returns the away block
// when the record holds, with the root commit the session's mark for it is kept
// by, "" where the session's id is not one to keep it under. Both happen only in a checkout abcd manages (one with
// `.abcd/` at its root), and the note only the first time for a session, so a
// compaction or resume run from a worktree the session made keeps the start.
func sessionStartAway(stderr io.Writer, in hookInput, cwd string) (block, repo string) {
	if stageActive() {
		return "", ""
	}
	root, ok := managedRoot(cwd)
	if !ok {
		return "", ""
	}
	if autonomy.ValidSessionID(in.SessionID) {
		if _, st, err := autonomy.Resolve(root, autonomy.Options{}); err == nil {
			repo = st.RootSHA()
			if _, err := st.NoteSessionCopy(in.SessionID, root, time.Now()); err != nil {
				diagnosticLine(stderr, "abcd mode: the session's start copy was not noted (%s)", fsutil.RedactHome(err.Error()))
			}
		}
	}
	rec, holds, ok := readAwayFailOpen(stderr, root)
	if !ok || !holds {
		return "", ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), hookBudget)
	defer cancel()
	return awayBlock(rec, facilitatorAuto(ctx, stderr, root)), repo
}

// promptOutput is the prompt hook's object when it shows the person a line:
// systemMessage for the person, the additional context for the agent, and
// the session's title when this prompt sets it.
type promptOutput struct {
	SystemMessage      string             `json:"systemMessage,omitempty"`
	HookSpecificOutput promptOutputFields `json:"hookSpecificOutput"`
}

type promptOutputFields struct {
	HookEventName     string `json:"hookEventName"`
	AdditionalContext string `json:"additionalContext"`
	SessionTitle      string `json:"sessionTitle,omitempty"`
}

// emitPrompt writes the prompt hook's plain output: the text alone when there
// is no title and no line for the person, the titled object when only a title
// is owed, and otherwise one object carrying the person's line beside the
// context (and the title). A write that fails is named on stderr; the hook
// still exits 0.
func emitPrompt(cmd *cobra.Command, text, title, message string) {
	switch {
	case message == "" && title == "":
		if text != "" {
			io.WriteString(cmd.OutOrStdout(), text)
		}
		return
	case message == "":
		emitTitled(cmd, text, title)
		return
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	err := enc.Encode(promptOutput{
		SystemMessage: termsafe.CleanProseLine(message, 1024),
		HookSpecificOutput: promptOutputFields{
			HookEventName: "UserPromptSubmit", AdditionalContext: text, SessionTitle: title,
		},
	})
	if err == nil {
		_, err = io.Copy(cmd.OutOrStdout(), &b)
	}
	if err != nil && !errors.Is(err, io.EOF) {
		diagnosticLine(cmd.ErrOrStderr(), "abcd mode: the prompt hook's output was not written (%s)", err.Error())
	}
}

// modeEndedBlock is the line a session sent the away block is given once the
// mode has ended.
func modeEndedBlock() string { return asBlock(autonomy.ModeEndedLine()) }
