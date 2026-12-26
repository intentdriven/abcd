package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// hook_stop.go — `abcd hook stop` and `abcd hook stop-failure`, the front
// doors onto the away mode's stop check (spc-2610180914469489 step 5).
//
// Every path is fail-open and loud, the guard's contract: a malformed
// payload, an unreadable record or session state, an owed set that could not
// be read, or the away store's lock not had within its two seconds allows the
// stop and says so on stderr. A stop is never blocked on abcd's own fault.

// stopOwedReader is the seam onto the owed reader (spc-2610180914469489 step
// 4): autonomy.ReadOwed, asked with the session's working copy (its start
// copy, from the session-start note), the away record (not holding, the
// reader reads disk only and never calls the forge), the home the away store
// lives under, the clock, and the session's id, by which the reader leaves
// out what another live session holds. While away its forge listing runs
// under its own ten-second deadline. A test replaces it with constructed sets.
var stopOwedReader = autonomy.ReadOwed

// stopClock is the seam onto the hook's clock and the zone it reads the
// session's task schedules in: the machine's own, time.Now and nil (the
// local zone, as the host reads its tasks). A test pins both, so a wake it
// asserts reads the same minutes whatever the machine's zone and whatever
// hour the test runs in, a daylight-saving change's included
// (iss-2610250107576049).
var stopClock = func() (time.Time, *time.Location) { return time.Now(), nil }

// stopReadBudget bounds the owed read, counted from the hook's start (the
// checkout's root and root commit included), its forge listing's own
// ten-second deadline inside it, and moved out by the time the session's
// state and the findings part took before it. Judging and at most a few
// store writes under their two-second lock follow, so the hook ends within
// about 20 seconds, well inside the host's 30-second timeout. A read
// the budget cuts short is incomplete, and the stop is allowed, naming what
// was not read (spc-2610180914469489, "Diff review round 1", major 6).
//
// A var only so a test can spend it.
var stopReadBudget = 14 * time.Second

// stopStateBudget bounds the session's state read, the one git call it makes
// (the tracked check) included, which comes before the findings part and the
// owed read; the owed read's deadline is moved out by the time it took, and
// by this budget at most.
var stopStateBudget = 2 * time.Second

// stopStateLoader is the session's state read as the stop runs it before the
// findings part. A var only so a test can make it slow.
var stopStateLoader = autonomy.LoadSession

// stopBlockCapEnv names the host's setting that raises its continuation cap.
const stopBlockCapEnv = "CLAUDE_CODE_STOP_HOOK_BLOCK_CAP"

// stopPayload is the Stop and StopFailure payload, the fields the stop check
// reads.
type stopPayload struct {
	SessionID            string                    `json:"session_id"`
	Cwd                  string                    `json:"cwd"`
	StopHookActive       bool                      `json:"stop_hook_active"`
	LastAssistantMessage string                    `json:"last_assistant_message"`
	TranscriptPath       string                    `json:"transcript_path"`
	BackgroundTasks      []autonomy.BackgroundTask `json:"background_tasks"`
	SessionCrons         []autonomy.SessionCron    `json:"session_crons"`
	// Error is StopFailure's error type (rate_limit, overloaded, …).
	Error string `json:"error"`
}

func readStopPayload(cmd *cobra.Command) (stopPayload, error) {
	raw, err := io.ReadAll(io.LimitReader(cmd.InOrStdin(), maxHookStdinBytes+1))
	if err != nil {
		return stopPayload{}, err
	}
	if len(raw) > maxHookStdinBytes {
		return stopPayload{}, fmt.Errorf("payload is over the %d-byte cap; it was discarded unparsed", maxHookStdinBytes)
	}
	var p stopPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return stopPayload{}, err
	}
	if p.Cwd == "" {
		if wd, err := os.Getwd(); err == nil {
			p.Cwd = wd
		}
	}
	return p, nil
}

// stopAllow names on stderr why the stop is allowed, and allows it.
func stopAllow(cmd *cobra.Command, format string, a ...any) error {
	diagnosticLine(cmd.ErrOrStderr(), "abcd stop: "+format+"; the stop is allowed", a...)
	return nil
}

func newHookStopCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Stop: keep a session working while the person is away and work is owed",
		Long: `The Stop hook's front door onto the away mode's stop check.

While the away record holds (abcd mode autonomous), a turn's end is blocked
while work is owed, naming the next item, one that can move. The first block
for an owed set also says that a declined tool call stays declined, the session
taking other work, and gives the reading's notes and the other owed items. That
owed text is kept within 2000 bytes, saying how many parts were left out; what
a block carries besides it (the checklist, the findings list) is not counted in
them. A block over a set whose whole text an earlier block gave has only the
count, the next item with what to do about it, and at most one closing
sentence, two once a wait on one preflight has passed 18 hours. A set no block
has given whole is held with that text, a wake held or not; a compaction or a
new away record forgets that it was given. One exception: where a hold earlier
in the same chain of held stops already gave the set's text and a wake is
held, the stop is let go without it, and the next chain's first hold gives it
whole. A stop is allowed with a session
cron whose latest fire time, the host's lateness included, falls before the
deadline: within half an hour while work is owed (an hour when none is) and
before the session's reservations need renewing. While such a wake is held, the
owed text is given once in a chain of held stops: the chain's next stops over
the same set are allowed, print nothing about the owed work, and count as no
wake. A new chain starts when stop_hook_active is false. A wake releases an
unchanged set of work the session can do itself at most twice in a row, unless
each item of it has the preflight's whole test run of this account (a full
preflight, at the load gate or running; a records-only one
writes no marker) live in the worktree its branch is checked out in, its
waiter's marker naming the preflight's stages and the item's head as the
commit it was queued or started at (the commit the stages test is not
known), with no receipt for that head: then every wake releases it, for at
most 18 hours from the first check that found it (restarting when the set
changes), and a stop with no wake names the branch, the run and since when.
An item has such a run too when it rides another branch's: its next step is
its preflight, it has no open pull request, and its head is inside the commit
that run was queued or started at, in the worktree of a branch that lands
into the default branch.
A process of this account can write a marker and run under abcd's name, so
this holds against other accounts and stale state, not against this
account's own agent; nothing enforces more. A last message ending on a
question is blocked once. Plain stdout is then the host's non-error Stop
feedback,
{"hookSpecificOutput":{"hookEventName":"Stop","additionalContext":...}},
which continues the session as a block does. A block that would pass the
host's cap of consecutive continuations (eight, or
CLAUDE_CODE_STOP_HOOK_BLOCK_CAP) is not made: the hook lets the stop go
itself, rather than leave the release to the host, with a systemMessage
giving the person the owed reason, and records it in the away record as a
stop possibly forced by the cap. The one exception is a question past the
cap with nothing owed and a qualifying look scheduled: it waits on that look
as an ordinary waiting stop does, with no record, and the away check gives a
line there only where a source of owed work was not read or a branch was left
out as possibly another session's. The count
starts again at one once
stop_hook_active is false, or, after a stop the cap let go, once the owed
set moves. While the person is present the check reads disk
only and, with work owed, allows the stop with a systemMessage naming it.
With the away record holding, a missing sentinel or watched directory (part of
the home folder may have been deleted) takes over the check. It blocks a
session's turn end one time for it, giving the alarm as the only reason. Stops
after that, and any it cannot block, go through and are recorded, the person's
line carrying the alarm. Findings in the closing text still go on the list and
block nothing.
Work another live session holds (the lanes of a run it drives, a branch it
created, a branch checked out in the worktree it started in) is not owed to
this one: the holders are counted in one sentence, with no session id or branch
name. The owed work is read within
14 seconds of the hook's start, so the hook ends well inside the host's
30-second timeout; a reading cut short allows the stop with a systemMessage
naming what was not read, recorded in the away record while the person is
away.

A prompt the person typed in the session while away (abcd mode, the person
talking while away) has its stops read as present ones for 15 minutes after
it, under the record it was typed under: allowed when nothing is owed or the
session holds a qualifying wake, and otherwise blocked, naming the window, so
the session is read again once the window ends. Every stop the check reads,
present or away, keeps the session's wakes' prompts in its state, so the
prompt hook can tell a wake firing from the person typing; a stop allowed
before they are read (the checkout not named in time, the session's state
unreadable) keeps none. The prompt hook and this one read and
write that state as any process of this account can, so the window holds
against other accounts and stale state, not against this account's own agent;
nothing enforces more.

The same work is compared with the working copy's checklist: a branch or
reservation of the session's own that no item's owner_refs names, or one
that moved after the checklist was last written, is the checklist behind.
While away, a stop is blocked once per consecutive set, naming it, never past
the host's cap; while present the stop is not blocked, and the next prompt
carries the note to the session (abcd hook prompt-router).

The closing text is read for findings first (abcd capture owed): the
abcd-findings block it ends with, and, outside fences, quotes and code spans,
its words. What they find is put on the list under abcd's home, and the stop
is held once for each entry of the session not yet held for, present or away,
naming each by handle, kind and its text, at most four times in one chain of
held stops; an entry the words alone made holds nothing while the person is
present. While away the hold is one answer with the away check's and counts
toward the same cap. Which entries a stop was held for is kept per session
under the findings list's held/ folder. A list or a mark that cannot be read
or written holds nothing, and the person's line says so. In a drive's
implementer stage only this is read; any other stage is left alone.

The session's state is kept per session id in its start copy's local tier,
.abcd/.work.local/autonomy/sessions/<session-id>.json. A malformed payload,
an unreadable record or a lock not had allows the stop, naming why on
stderr; every outcome exits 0. Outside a checkout abcd manages (no .abcd/
at its root, nor at its main worktree's) it reads nothing and prints
nothing.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) (ret error) {
			// An agent of a drive's ends its turn when its stage does: the
			// away check returns at once. An implementer's stage alone has
			// its closing text read and its stop held for the findings list
			// (spc-2611252115253843 step 2); any other role's is left alone.
			if stageActive() {
				if os.Getenv(runner.StageRoleEnv) != loop.RoleImplementer {
					return nil
				}
				return stopStageFindings(cmd)
			}
			// The findings list's hold, once judged: every exit after it goes
			// through it, so an owed read that fails or is cut short does not
			// drop it.
			var fh *autonomy.FindingsHold
			var in autonomy.StopInput
			// The away sentinel's alarm, once read (iss-2612170710530084):
			// every exit after it carries it, the early allows included, so a
			// stop let go on abcd's own fault still tells the person.
			var sentinelAlarm string
			// recordAlarm records the stop as let go under the alarm, set
			// while the alarm stands on a record that holds: every way out
			// that does not hold the stop records it (iss-2612222340007263).
			var recordAlarm func()
			allow := func(format string, a ...any) error {
				if recordAlarm != nil {
					recordAlarm()
				}
				if fh == nil {
					if sentinelAlarm == "" {
						return stopAllow(cmd, format, a...)
					}
					diagnosticLine(cmd.ErrOrStderr(), "abcd stop: "+format+"; the stop is allowed", a...)
					return emitStop(cmd, autonomy.FoldSentinelAlarm(autonomy.Verdict{}, sentinelAlarm))
				}
				tail := "; the stop is allowed"
				if fh.Hold {
					tail = "; the away check allows the stop"
				}
				diagnosticLine(cmd.ErrOrStderr(), "abcd stop: "+format+tail, a...)
				return emitStop(cmd, autonomy.FoldSentinelAlarm(autonomy.JudgeFindings(autonomy.Verdict{}, *fh, in, autonomy.SessionState{}, false), sentinelAlarm))
			}
			// A panic allows the stop: exit 2 is the host's block on this
			// event, and a stop is never blocked on abcd's own fault.
			defer func() {
				if r := recover(); r != nil {
					ret = allow("the stop check failed (%s)", termsafe.CleanProseLine(fsutil.RedactHome(fmt.Sprint(r)), 256))
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), stopReadBudget)
			defer cancel()
			p, err := readStopPayload(cmd)
			if err != nil {
				return stopAllow(cmd, "unreadable Stop payload (%s)", termsafe.Sanitize(err.Error()))
			}
			// Naming the checkout and the session's copy run under the one
			// deadline too. So, in the owed read, do the identity and holder,
			// the default branch, the last-fetch stamp, the landing receipt,
			// this copy's key and the reservations' view as last fetched;
			// its other reads are not yet bound (iss-2611100548341325).
			root, ok := managedRootContext(ctx, p.Cwd)
			if !ok {
				if ctx.Err() != nil && looksManaged(p.Cwd) {
					return stopAllow(cmd, "the checkout was not named in the stop check's time")
				}
				return nil // not a checkout abcd manages: nothing to check, and no git spent
			}
			copyRoot, st, err := autonomy.ResolveCopyContext(ctx, root, p.SessionID, autonomy.Options{})
			if err != nil {
				if ctx.Err() != nil {
					return stopAllow(cmd, "the away store was not found in the stop check's time")
				}
				return nil // not a checkout abcd can key a store on: nothing to check
			}
			now, loc := stopClock()
			rec, away, awayErr := st.Away(now)
			// The away sentinel and the home folder's watched directories
			// (iss-2612201912320408): one Lstat each while the record holds,
			// or shows the person an agent's close they have not acknowledged
			// (Record.Watched), named on stderr at once, and put first in the
			// answer every exit below gives, allow's included. On a record
			// that holds it is judged alone (autonomy.JudgeAlarm).
			if awayErr == nil {
				if sentinelAlarm = st.AwayAlarm(rec, now); sentinelAlarm != "" {
					diagnosticLine(cmd.ErrOrStderr(), "abcd stop: %s", sentinelAlarm)
				}
			}
			underAlarm := away && sentinelAlarm != ""
			record := func(stop autonomy.Stop) {
				if _, err := st.RecordStop(stop, now); err != nil {
					diagnosticLine(cmd.ErrOrStderr(), "abcd stop: the stop was not recorded (%s)", stopStoreWords(err))
				}
			}
			if underAlarm {
				recordAlarm = func() { record(autonomy.Stop{Kind: autonomy.StopAlarm}) }
			}
			in = autonomy.StopInput{
				SessionID: p.SessionID, StopHookActive: p.StopHookActive, LastAssistantMessage: p.LastAssistantMessage,
				SessionCrons: p.SessionCrons, BackgroundTasks: p.BackgroundTasks, Cap: stopBlockCap(cmd.ErrOrStderr()),
				Location: loc,
			}
			// The facilitator's mode, while away: under auto the question
			// reason's route grants the agent's own landing
			// (iss-2612080902589719). A failed read is human.
			if away && awayErr == nil {
				in.FacilitatorAuto = facilitatorAuto(ctx, cmd.ErrOrStderr(), root)
			}
			// The session's state is read first, under a short bound of its
			// own: the findings part needs it to know whether the person is
			// talking to this session. It is read while present too, so the
			// stop keeps the session's wakes for the prompt hook
			// (iss-2611260602137306); a present state that cannot be read is
			// named by the checklist's read below and left as it is, and an
			// away one allows the stop once the owed read has run.
			began := time.Now()
			var prev autonomy.SessionState
			var stateErr error
			stateRead := false
			if autonomy.ValidSessionID(p.SessionID) {
				sctx, scancel := context.WithTimeout(context.Background(), stopStateBudget)
				prev, stateErr = stopStateLoader(sctx, copyRoot, p.SessionID)
				scancel()
				stateRead = stateErr == nil
				if !stateRead {
					prev = autonomy.SessionState{}
				}
			}
			// A session the person is talking to reads as present, inside the
			// conversation window (iss-2611260602137306), for the list's hold
			// as for the checklist: an entry the words alone made holds it not.
			awayNow := away && awayErr == nil && !prev.Conversing(rec, now)
			stateTook := time.Since(began)
			// The closing text is read and the list's hold judged as soon as
			// the session's copy is known, before the owed read. The owed
			// read's deadline is moved out by the time the state's read and
			// this took, each up to its own budget and no further, so a part
			// that overruns its budget never takes the hook past the host's
			// timeout.
			judging := time.Now()
			judged := stopFindingsJudge(cmd, stopFindingsInput{payload: p, root: root, copyRoot: copyRoot, rootSHA: st.RootSHA(), all: awayNow, putOnly: underAlarm})
			fh = &judged
			if dl, ok := ctx.Deadline(); ok {
				var later context.CancelFunc
				shift := min(stateTook, stopStateBudget) + min(time.Since(judging), stopFindingsBudget)
				ctx, later = context.WithDeadline(context.Background(), dl.Add(shift))
				defer later()
			}
			if awayErr != nil {
				stopKeepWakes(copyRoot, p, now)
				return allow("%s; read as not away", fsutil.RedactHome(awayErr.Error()))
			}
			if away && !autonomy.ValidSessionID(p.SessionID) {
				return allow("the session id %q is not [A-Za-z0-9_-]{1,128}", termsafe.CleanProseLine(p.SessionID, 64))
			}
			if underAlarm {
				// The alarm is the only instruction: no owed work is read, and
				// nothing but the alarm is held for or marked as shown.
				if stateErr != nil {
					return allow("the session's state could not be read (%s)", fsutil.RedactHome(stateErr.Error()))
				}
				v := autonomy.JudgeAlarm(sentinelAlarm, rec, in, prev, now)
				if err := autonomy.SaveSession(copyRoot, p.SessionID, v.State); err != nil {
					if v.Block {
						return allow("the session's state could not be saved (%s)", fsutil.RedactHome(err.Error()))
					}
					diagnosticLine(cmd.ErrOrStderr(), "abcd stop: the session's state could not be saved (%s)", fsutil.RedactHome(err.Error()))
				}
				if v.Stop != nil {
					record(*v.Stop)
				}
				if v.Block {
					v.Beside = judged.Line
				} else {
					v = autonomy.JudgeFindings(v, judged, in, prev, false)
				}
				return emitStop(cmd, v)
			}
			home, _ := os.UserHomeDir()
			owed, err := stopOwedReader(ctx, autonomy.ReadOptions{Root: copyRoot, Record: rec, Home: home, Now: func() time.Time { return now }, SessionID: p.SessionID})
			if err != nil {
				stopKeepWakes(copyRoot, p, now)
				return allow("owed work could not be read (%s)", fsutil.RedactHome(err.Error()))
			}
			if stateErr != nil && away {
				return allow("the session's state could not be read (%s)", fsutil.RedactHome(stateErr.Error()))
			}
			v := autonomy.Judge(rec, owed, in, prev, now)
			if !stateRead {
				v.Save = false
			}
			v = stopChecklistBehind(ctx, cmd, copyRoot, p.SessionID, owed, in, prev, stateRead, v, awayNow)
			// The list's hold joins the away check's answer as one, and
			// counts toward the same cap; no other hold changes.
			v = autonomy.JudgeFindings(v, judged, in, prev, awayNow)
			// The hand-backs are recorded before the state is saved, since one
			// that fails replaces the answer with allow's, which holds the
			// stop only for the findings list: what v's block said leaves no
			// mark that it was shown (iss-2612242131384760).
			for _, h := range v.HandBacks {
				if _, err := st.RecordHandBack(h.Branch, h.Head, handBackNote(h), now); err != nil {
					if v.Save {
						kept := v.Replaced(prev, p.StopHookActive, judged.Hold)
						if serr := autonomy.SaveSession(copyRoot, p.SessionID, kept); serr != nil {
							diagnosticLine(cmd.ErrOrStderr(), "abcd stop: the session's state could not be saved (%s)", fsutil.RedactHome(serr.Error()))
						}
					}
					return allow("the hand-back of %s was not recorded (%s)", autonomy.BranchWord(h.Branch, 128), stopStoreWords(err))
				}
			}
			if v.Save {
				if err := autonomy.SaveSession(copyRoot, p.SessionID, v.State); err != nil {
					if v.Block {
						return allow("the session's state could not be saved (%s)", fsutil.RedactHome(err.Error()))
					}
					// An allowed stop goes as judged, its line shown and its
					// stop recorded: only the state it would have kept, the
					// wakes among it, is lost, and that is named.
					diagnosticLine(cmd.ErrOrStderr(), "abcd stop: the session's state could not be saved (%s)", fsutil.RedactHome(err.Error()))
				}
			}
			if v.Stop != nil {
				if _, err := st.RecordStop(*v.Stop, now); err != nil {
					return allow("the stop was not recorded (%s)", stopStoreWords(err))
				}
			}
			return emitStop(cmd, autonomy.FoldSentinelAlarm(v, sentinelAlarm))
		},
	}
}

// stopStageFindings is the stop of a drive's implementer stage: no away
// check, only its closing text read, put and held, every open entry of its
// session counting. Every fault allows the stop.
func stopStageFindings(cmd *cobra.Command) (ret error) {
	defer func() {
		if r := recover(); r != nil {
			ret = stopAllow(cmd, "the findings check failed (%s)", termsafe.CleanProseLine(fsutil.RedactHome(fmt.Sprint(r)), 256))
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), stopReadBudget)
	defer cancel()
	p, err := readStopPayload(cmd)
	if err != nil {
		return stopAllow(cmd, "unreadable Stop payload (%s)", termsafe.Sanitize(err.Error()))
	}
	root, ok := managedRootContext(ctx, p.Cwd)
	if !ok {
		return nil
	}
	copyRoot, st, err := autonomy.ResolveCopyContext(ctx, root, p.SessionID, autonomy.Options{})
	if err != nil {
		return nil
	}
	h := stopFindings(cmd, stopFindingsInput{payload: p, root: root, copyRoot: copyRoot, rootSHA: st.RootSHA(), all: true})
	in := autonomy.StopInput{SessionID: p.SessionID, StopHookActive: p.StopHookActive, Cap: stopBlockCap(cmd.ErrOrStderr())}
	return emitStop(cmd, autonomy.JudgeFindings(autonomy.Verdict{}, h, in, autonomy.SessionState{}, false))
}

// sessionStartForgetWhole forgets, after a compaction, that the session was
// given an owed set's whole text: the compaction dropped it, so the stop
// check's next hold gives it whole again (autonomy.ForgetWhole). The state is
// the one in the session's start copy, as the stop reads it.
func sessionStartForgetWhole(ctx context.Context, stderr io.Writer, in hookInput, cwd string) {
	if in.Source != "compact" || in.AgentID != "" || stageActive() || !autonomy.ValidSessionID(in.SessionID) {
		return
	}
	root, ok := managedRootContext(ctx, cwd)
	if !ok {
		return
	}
	copyRoot, _, err := autonomy.ResolveCopyContext(ctx, root, in.SessionID, autonomy.Options{})
	if err != nil {
		return
	}
	sctx, cancel := context.WithTimeout(ctx, stopStateBudget)
	defer cancel()
	if err := autonomy.ForgetWhole(sctx, copyRoot, in.SessionID); err != nil {
		diagnosticLine(stderr, "abcd stop: the session's state was not updated after the compaction (%s), so a later hold may give the short text", fsutil.RedactHome(err.Error()))
	}
}

// stopKeepWakes keeps the payload's wakes in the session's state on a stop
// allowed before the check could judge it, so a wake set then is still known
// to the prompt hook (autonomy.KeepWakes), and, where the stop opens a new
// chain, forgets the owed text the last one gave (autonomy.NewChain): another
// hold may still continue this stop. A state that cannot be read or
// written is left as it is, unnamed: the stop is allowed already, and its
// reason named.
func stopKeepWakes(copyRoot string, p stopPayload, now time.Time) {
	if !autonomy.ValidSessionID(p.SessionID) || p.SessionCrons == nil && p.StopHookActive {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), stopStateBudget)
	defer cancel()
	st, err := autonomy.LoadSession(ctx, copyRoot, p.SessionID)
	if err != nil {
		return
	}
	next, changed := autonomy.KeepWakes(st, p.SessionCrons, now)
	next, ended := autonomy.NewChain(next, p.StopHookActive)
	if changed || ended {
		_ = autonomy.SaveSession(copyRoot, p.SessionID, next)
	}
}

// stopChecklistBehind folds the checklist's behind check into the verdict
// (spc-2610230805429429 step 4): the owned work the reading found is compared
// with the working copy's checklist, read only when the session owns any.
// While away a set blocks once per consecutive set; while present the stop is
// not blocked, and the note is left in the session's state for the next
// prompt. A session id the store cannot key, or a reading cut short, leaves
// the verdict as it was, and a present state that cannot be read or saved
// leaves no note, naming why on stderr. The checklist's read runs under the
// hook's one deadline (ctx): a deadline spent before or during it leaves the
// verdict as it was, so a checklist git did not answer for in time is never
// read as one that lists nothing.
func stopChecklistBehind(ctx context.Context, cmd *cobra.Command, copyRoot, sessionID string, owed autonomy.Owed, in autonomy.StopInput, prev autonomy.SessionState, prevRead bool, v autonomy.Verdict, away bool) autonomy.Verdict {
	if !autonomy.ValidSessionID(sessionID) || owed.Incomplete {
		return v
	}
	spent := func() bool {
		if ctx.Err() == nil {
			return false
		}
		diagnosticLine(cmd.ErrOrStderr(), "abcd stop: the checklist was not read, the stop check's time being spent; the stop goes as judged without it")
		return true
	}
	if spent() {
		return v
	}
	if !away {
		// A verdict that already holds the state to save (Judge kept the
		// wakes' prompts) has the note folded into it, so one write keeps
		// both; a state the hook could not read is read once more here, and
		// named when it still cannot be.
		switch {
		case v.Save:
			prev = v.State
		case !prevRead:
			st, err := autonomy.LoadSession(ctx, copyRoot, sessionID)
			if err != nil {
				diagnosticLine(cmd.ErrOrStderr(), "abcd stop: the session's state could not be read (%s); no checklist note is left", fsutil.RedactHome(err.Error()))
				return v
			}
			prev = st
		}
	}
	res := checklist.Result{Source: checklist.FromNothing}
	switch {
	case len(owed.Owned) == 0:
	case owed.Checklist != nil:
		// The owed reading read it already, to leave out what it dropped.
		res = *owed.Checklist
	default:
		if res = checklist.ReadContext(ctx, copyRoot); spent() {
			return v
		}
	}
	v, present, save := autonomy.JudgeChecklist(v, autonomy.CheckBehind(owed.Owned, res), in, prev, away)
	if save && !away && v.Save {
		v.State = present
		return v
	}
	if save {
		if err := autonomy.SaveSession(copyRoot, sessionID, present); err != nil {
			diagnosticLine(cmd.ErrOrStderr(), "abcd stop: the checklist note was not left for the next prompt (%s)", fsutil.RedactHome(err.Error()))
		}
	}
	return v
}

// stopStoreWords names an away-store failure, the lock's included.
func stopStoreWords(err error) string {
	if errors.Is(err, autonomy.ErrLockBusy) {
		return "the away store's lock was not had in time: " + fsutil.RedactHome(err.Error())
	}
	return fsutil.RedactHome(err.Error())
}

// stopBlockCap is the host's continuation cap as the environment sets it;
// 0 (the default of eight) when it is unset or not a positive number.
func stopBlockCap(stderr io.Writer) int {
	raw := os.Getenv(stopBlockCapEnv)
	if raw == "" {
		return 0
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		diagnosticLine(stderr, "abcd stop: %s is set to %s, which is not a positive number; counting to the host's default of %d",
			stopBlockCapEnv, termsafe.DescribeRefused(raw), autonomy.DefaultBlockCap)
		return 0
	}
	return n
}

// stopBlockOutput is a block written as the host's non-error feedback for a
// Stop hook: hookSpecificOutput.additionalContext keeps the session going
// under the same loop protections as {"decision":"block"} (stop_hook_active
// and the continuation cap), and the host labels it "Stop hook feedback"
// rather than showing a hook error, its documented form for a hook working as
// designed (code.claude.com/docs/en/hooks, "Stop decision control").
type stopBlockOutput struct {
	HookSpecificOutput stopBlockFields `json:"hookSpecificOutput"`
	// SystemMessage is the person's line beside the block (Verdict.Beside),
	// which the host shows on a Stop as on any event.
	SystemMessage string `json:"systemMessage,omitempty"`
}

type stopBlockFields struct {
	HookEventName     string `json:"hookEventName"`
	AdditionalContext string `json:"additionalContext"`
}

type stopMessageOutput struct {
	SystemMessage string `json:"systemMessage"`
}

// emitStop writes the host's answer: the block object, the person's line, or
// nothing.
func emitStop(cmd *cobra.Command, v autonomy.Verdict) error {
	var obj any
	switch {
	case v.Block:
		obj = stopBlockOutput{HookSpecificOutput: stopBlockFields{HookEventName: "Stop", AdditionalContext: v.Reason},
			SystemMessage: termsafe.CleanProseLine(v.Beside, 1024)}
	case v.SystemMessage != "":
		obj = stopMessageOutput{SystemMessage: termsafe.CleanProseLine(v.SystemMessage, 1024)}
	default:
		return nil
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(obj); err != nil {
		return stopAllow(cmd, "the answer could not be written (%s)", err.Error())
	}
	if _, err := io.Copy(cmd.OutOrStdout(), &b); err != nil {
		diagnosticLine(cmd.ErrOrStderr(), "abcd stop: the answer could not be written (%s)", err.Error())
	}
	return nil
}

// stopErrorRe is the shape of the host's error types; anything else is
// recorded as unknown.
var stopErrorRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

func newHookStopFailureCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "stop-failure",
		Short: "StopFailure: record a turn the host ended on an API error while the person is away",
		Long: `The StopFailure hook's front door. While the away record holds, a turn the
host ended on an API error is recorded in it as "stopped on an API error"
with the error type, under the store's lock; abcd mode back prints it. The
host ignores this hook's output and it cannot continue the session. While
the person is present, or outside a checkout abcd manages, nothing is
written. Every outcome exits 0.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) (ret error) {
			defer func() {
				if r := recover(); r != nil {
					diagnosticLine(cmd.ErrOrStderr(), "abcd stop: the API-error stop was not recorded (%s)", termsafe.CleanProseLine(fsutil.RedactHome(fmt.Sprint(r)), 256))
					ret = nil
				}
			}()
			p, err := readStopPayload(cmd)
			if err != nil {
				diagnosticLine(cmd.ErrOrStderr(), "abcd stop: unreadable StopFailure payload (%s); nothing recorded", termsafe.Sanitize(err.Error()))
				return nil
			}
			root, ok := managedRoot(p.Cwd)
			if !ok {
				return nil
			}
			_, st, err := autonomy.ResolveCopy(root, p.SessionID, autonomy.Options{})
			if err != nil {
				return nil
			}
			now, _ := stopClock()
			_, away, err := st.Away(now)
			if err != nil {
				diagnosticLine(cmd.ErrOrStderr(), "abcd stop: %s; read as not away, nothing recorded", fsutil.RedactHome(err.Error()))
				return nil
			}
			if !away {
				return nil
			}
			kind := p.Error
			if !stopErrorRe.MatchString(kind) {
				kind = "unknown"
			}
			if _, err := st.RecordStop(autonomy.Stop{Kind: autonomy.StopAPIError, ErrorType: kind}, now); err != nil {
				diagnosticLine(cmd.ErrOrStderr(), "abcd stop: the API-error stop was not recorded (%s)", stopStoreWords(err))
			}
			return nil
		},
	}
}

// handBackNote is what a hand-back says beyond its branch and head: for an
// item that replaced the forge's conflict, its reason.
func handBackNote(h autonomy.OwedItem) string {
	if h.ReplacedConflictPR == 0 {
		return ""
	}
	return h.Reason
}
