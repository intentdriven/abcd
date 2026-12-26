package autonomy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/intentdriven/abcd/internal/core/mode"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/localtier"
)

// SessionsDir is the session-state folder below a working copy's root: one
// file per session id, in the copy's local tier.
const SessionsDir = mode.TierRelPath + "/autonomy/sessions"

// SessionState is one session's stop-check state, kept between hook runs in
// SessionsDir/<session-id>.json.
type SessionState struct {
	SchemaVersion int `json:"schema_version"`
	// State is working, waiting or stopped, as the last verdict left it.
	State string `json:"state,omitempty"`
	// NextLook is the qualifying wake's next fire time while waiting.
	NextLook time.Time `json:"next_look,omitzero"`
	// Fingerprint is the owed set's at the last check (Owed.Fingerprint).
	Fingerprint string `json:"fingerprint,omitempty"`
	// QuestionHash is the last prose question blocked, hashed.
	QuestionHash string `json:"question_hash,omitempty"`
	// OwedSaid is the owed set's fingerprint as the last hold for owed work
	// gave its text, in the chain of held stops running now; "" before one.
	// A stop the host does not continue opens a new chain and forgets it
	// (NewChain). A build that does not know the field ignores it and drops it
	// on its next save, so the text is only given again.
	OwedSaid string `json:"owed_said,omitempty"`
	// WholeSaid is the owed set's fingerprint as the last block that was made
	// with the set's whole text; "" before one. Only for that set does a hold
	// give the short text, in this chain or a later one; any other set is
	// held, a look scheduled or not. Fingerprint records a set as seen, which
	// it also is where the cap let its first hold go. A build that does not
	// know the field ignores it and drops it on its next save, so the set is
	// held with the whole text once more.
	WholeSaid string `json:"whole_said,omitempty"`
	// Under is the Start of the away record the state was last judged under
	// while away: a whole text given under another record is given again
	// (Judge).
	Under time.Time `json:"under,omitzero"`
	// AlarmHeldFor is the home-folder alarm, under the away record it was
	// raised on, that a stop of this session was held for (JudgeAlarm); ""
	// before one.
	AlarmHeldFor string `json:"alarm_held_for,omitempty"`
	// Blocks is the count of consecutive blocks, which stop_hook_active
	// drives (dcn-2610181003484631), but for a restart at one once the owed
	// set moves after a stop the cap let go (iss-2611291415429473).
	Blocks int `json:"blocks"`
	// Wakes is how many times in a row a wake released an unchanged set of
	// capped items, and WakeFingerprint those items' fingerprint
	// (dcn-2610181035361997). A wake that releases a set waiting on live work
	// does not add to it.
	Wakes           int    `json:"wakes"`
	WakeFingerprint string `json:"wake_fingerprint,omitempty"`
	// WaitingSince is the first check that found live work standing for
	// every capped item of the set WakeFingerprint names (Owed.CappedAllLive),
	// zero before one; reset with WakeFingerprint. The wait it starts is
	// bounded by LiveWorkBound, measured from it rather than from the run's
	// age, so a run restarted at each wake cannot renew it. It restarts when
	// the capped set changes, so the bound does not hold against a set that
	// keeps changing (nor does the wake count). A new commit changes the set,
	// but a run whose marker was written at the old head does not count for
	// the new one (TestLiveWholeRunHeadMovedUnderIt), so committing does not
	// keep a hung run counted. A value later than now, the clock having
	// stepped back, is moved to now, the earlier of the two
	// (TestLiveWorkClockSteppedBack).
	WaitingSince time.Time `json:"waiting_since,omitzero"`
	// ChecklistBlocked is the behind set (Behind.Fingerprint) a stop was
	// last blocked on while away, so a set blocks once per consecutive run of
	// stops on it; "" once the
	// checklist caught up.
	ChecklistBlocked string `json:"checklist_blocked,omitempty"`
	// ChecklistNoted is the behind set last left for the prompt hook while the
	// person was present, and ChecklistNote that note, until the next prompt
	// takes it into the session's context.
	ChecklistNoted string `json:"checklist_noted,omitempty"`
	ChecklistNote  string `json:"checklist_note,omitempty"`
	// PersonPromptAt is when the person last typed a prompt in this session
	// while the away record held (NotePrompt), zero before one; for
	// ConversationWindow after it, under the record it was typed under, the
	// session reads as present (iss-2611260602137306, Conversing).
	PersonPromptAt time.Time `json:"person_prompt_at,omitzero"`
	// CronPrompts are the hashed prompts (wakeKey) of the session's wakes the
	// stop checks have seen, present or away (KeepWakes), newest last and at
	// most maxCronPrompts, so the prompt hook can tell a wake firing from the
	// person typing.
	CronPrompts []string `json:"cron_prompts,omitempty"`
	// CronPromptsUnmatched marks a session whose stop listed wakes that
	// cannot all be told from the person typing (unmatchableWakes): no prompt
	// opens its window while it holds.
	CronPromptsUnmatched bool `json:"cron_prompts_unmatched,omitempty"`
	// CronPromptsUnmatchedGone says the last listing of wakes held none such
	// and the mark stands anyway: the first prompt nothing else accounts for
	// ends it (NotePrompt).
	CronPromptsUnmatchedGone bool `json:"cron_prompts_unmatched_gone,omitempty"`
}

// NewChain is st with what the last chain of held stops was told forgotten,
// where stop_hook_active false says the stop opens a new one; changed reports
// whether anything was. While the host continues the session st is unchanged.
func NewChain(st SessionState, stopHookActive bool) (next SessionState, changed bool) {
	if stopHookActive || st.OwedSaid == "" {
		return st, false
	}
	st.OwedSaid = ""
	return st, true
}

// Unmade is next with the marks of a block that was not made after all put
// back as prev had them in this stop's chain, since what it said reached no
// session: the owed text, the question and the checklist set. A checklist set
// next cleared, the list having caught up, stays cleared.
func Unmade(next, prev SessionState, stopHookActive bool) SessionState {
	before, _ := NewChain(prev, stopHookActive)
	next.OwedSaid, next.WholeSaid, next.Under = before.OwedSaid, before.WholeSaid, before.Under
	next.QuestionHash = before.QuestionHash
	if next.ChecklistBlocked != "" {
		next.ChecklistBlocked = before.ChecklistBlocked
	}
	return next
}

// sessionStatePath is the session's state file below the working copy at
// copyRoot; an id outside [A-Za-z0-9_-]{1,128} is ErrSessionID.
func sessionStatePath(copyRoot, sessionID string) (string, error) {
	if !ValidSessionID(sessionID) {
		return "", ErrSessionID
	}
	return filepath.Join(copyRoot, filepath.FromSlash(SessionsDir), sessionID+".json"), nil
}

// ForgetWhole forgets that a session was given an owed set's whole text
// (SessionState.WholeSaid), as after a compaction, which drops that text from
// the session's context (iss-2612242131400579). A state with no such mark is
// left as it is.
func ForgetWhole(ctx context.Context, copyRoot, sessionID string) error {
	st, err := LoadSession(ctx, copyRoot, sessionID)
	if err != nil || st.WholeSaid == "" {
		return err
	}
	st.WholeSaid = ""
	return SaveSession(copyRoot, sessionID, st)
}

// LoadSession reads the session's state below copyRoot, through an os.Root at
// copyRoot so nothing outside the copy is read; an absent file is the zero
// state. A file over MaxFileBytes, one that is not a regular file (a symlink,
// a pipe or a device stands there), or one that does not parse, is an error.
// Its one git call, the tracked check, is bound to ctx: a hook reads it under
// its own deadline, and a ctx that ends first refuses, as git not answering
// does.
func LoadSession(ctx context.Context, copyRoot, sessionID string) (SessionState, error) {
	if !ValidSessionID(sessionID) {
		return SessionState{}, ErrSessionID
	}
	root, err := os.OpenRoot(copyRoot)
	if err != nil {
		return SessionState{}, err
	}
	defer root.Close()
	// A state a commit carries was written by whoever made the commit, not by
	// this copy's session, and is refused rather than read as its wake state.
	if err := localtier.UntrackedContext(ctx, copyRoot, path.Join(SessionsDir, sessionID+".json")); err != nil {
		return SessionState{}, err
	}
	// The read never waits on what stands at the path: a pipe or device there
	// is refused at once rather than opened and waited on, which no ctx could
	// end.
	raw, err := fsutil.ReadGuardedInRoot(root, path.Join(SessionsDir, sessionID+".json"), MaxFileBytes)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return SessionState{SchemaVersion: SchemaVersion}, nil
	case errors.Is(err, fsutil.ErrNotRegular):
		return SessionState{}, fmt.Errorf("the session state %s is not a regular file", sessionID)
	case errors.Is(err, fsutil.ErrTooBig):
		return SessionState{}, fmt.Errorf("the session state %s is over %d KiB", sessionID, MaxFileBytes>>10)
	case err != nil:
		return SessionState{}, err
	}
	var st SessionState
	if err := json.Unmarshal(raw, &st); err != nil || st.SchemaVersion != SchemaVersion {
		return SessionState{}, fmt.Errorf("the session state %s does not parse", sessionID)
	}
	return st, nil
}

// SaveSession writes the session's state below copyRoot through fsutil's
// atomic writer, making the folders owner-only on the way.
func SaveSession(copyRoot, sessionID string, st SessionState) error {
	if !ValidSessionID(sessionID) {
		return ErrSessionID
	}
	root, err := os.OpenRoot(copyRoot)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.MkdirAll(SessionsDir, 0o700); err != nil {
		return err
	}
	st.SchemaVersion = SchemaVersion
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomicInRoot(root, path.Join(SessionsDir, sessionID+".json"), append(raw, '\n'), 0o600)
}
