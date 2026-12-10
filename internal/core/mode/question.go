package mode

// The question marker: how the badge stays true across the two moments it must
// change (itd-2609212130146198).
//
// When the guard admits abcd's question on the host's question tool, it writes
// this marker and sets the state from the question's chip, naming whom the
// question is for (iss-2610100626211810). The answer resets the state to
// Managed and clears the marker: the question tool's PostToolUse hook runs the
// reset when the answer comes back, and the prompt hook runs it on the next
// human message, for a host that does not run PostToolUse. Without the marker
// neither hook changes anything, so a state the human set by hand to say which
// hat they wear is not clobbered by the message they type next.
//
// A session start runs the same reset (ResetAtSessionStart), once the session
// that asked is the one starting or is no longer live: the session file beside
// the marker names it (spc-2611281205023617 decisions 34 and 36). A question
// another live session holds stays, and so does a state set by hand.
//
// The marker lives beside the store, in the same local-ephemeral tier, and
// follows the store's rules: it is written only where the tier already is, the
// tier is never created on the way to a write, and every read and write goes
// through an os.Root so a symlinked ancestor cannot walk it out of the checkout.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/localtier"
)

// QuestionOpenRelPath is the marker, repo-relative and slash-separated. Its
// content is the state the question was admitted under, one word; only its
// presence is load-bearing.
const QuestionOpenRelPath = TierRelPath + "/question_open"

// QuestionSessionRelPath names the session whose question the guard admitted,
// one line, beside the marker (spc-2611281205023617 decision 36). The marker
// keeps its one word, so every reader of it, an older installed release's
// included, reads what it always read; only the session-start reset reads
// this file. It is written after the marker and removed after it, and it is
// honoured only beside a marker and only when it is not older than the
// marker, so one an older release's clear left behind never pairs with a
// later marker.
const QuestionSessionRelPath = TierRelPath + "/question_open_session"

// sessionIDRe is a session id the session file may hold: the host's ids, and
// the occupancy markers' own rule for them.
var sessionIDRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

func validSessionID(id string) bool {
	return sessionIDRe.MatchString(id) && id != "." && id != ".."
}

// HasTier reports whether repoRoot holds the local-ephemeral tier as a real
// directory — the same presence test SetAt applies before it writes. It says
// the tier is HERE, not that it can be written: a read-only tier passes it.
func HasTier(repoRoot string) bool {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return false
	}
	defer root.Close()
	return tierIn(root)
}

// tierIn is HasTier against an open root. Lstat, not Stat: a symlink standing in
// for the tier is not the tier.
func tierIn(root *os.Root) bool {
	fi, err := root.Lstat(TierRelPath)
	return err == nil && fi.IsDir()
}

// MarkQuestionOpen records that a question was admitted while the loop was
// parked on s, asked by the session sessionID. It refuses, writing nothing,
// where the tier is absent.
//
// The marker is written first and the session file after it, so a write cut
// between the two leaves a marker with no session file, which the
// session-start reset reads as a marker an older release wrote. A sessionID
// that is not a session id ("" among them) writes no session file and removes
// any left beside an earlier marker, so it cannot pair with this one.
func MarkQuestionOpen(repoRoot string, s State, sessionID string) error {
	if !s.Valid() {
		return unknown(s)
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return fmt.Errorf("opening the checkout to mark a question open: %w", err)
	}
	defer root.Close()
	if !tierIn(root) {
		return fmt.Errorf("%w: %s/ is not a directory in this checkout, so there is nowhere to mark a question open",
			ErrNoLocalTier, TierRelPath)
	}
	if err := fsutil.WriteFileAtomicInRoot(root, QuestionOpenRelPath, []byte(string(s)+"\n"), storePerm); err != nil {
		return fmt.Errorf("writing the question marker at %s: %w", QuestionOpenRelPath, err)
	}
	if !validSessionID(sessionID) {
		return removeSessionFile(root)
	}
	if err := fsutil.WriteFileAtomicInRoot(root, QuestionSessionRelPath, []byte(sessionID+"\n"), storePerm); err != nil {
		return fmt.Errorf("writing the question's session at %s: %w", QuestionSessionRelPath, err)
	}
	return nil
}

// removeSessionFile removes the session file as itself (a symlink is never
// followed); an absent one is not an error.
func removeSessionFile(root *os.Root) error {
	if err := root.Remove(QuestionSessionRelPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("clearing the question's session at %s: %w", QuestionSessionRelPath, err)
	}
	return nil
}

// honouredSession is the session the session file names, read beside the
// marker whose info is marker: a regular file within the store's cap, not
// older than the marker, holding one session id. ok is false for anything
// else, which reads as a marker with no session file.
//
// It asks git nothing: the session file pairs only with a marker the reset
// has already found untracked, and a session id it names decides no more
// than whether that marker's asker is still live.
func honouredSession(root *os.Root, marker fs.FileInfo) (string, bool) {
	fi, err := root.Lstat(QuestionSessionRelPath)
	if err != nil || !fi.Mode().IsRegular() || fi.ModTime().Before(marker.ModTime()) {
		return "", false
	}
	data, err := fsutil.ReadGuardedInRoot(root, QuestionSessionRelPath, maxStoreBytes)
	if err != nil {
		return "", false
	}
	id := strings.TrimSpace(string(data))
	return id, validSessionID(id)
}

// QuestionOpenForTest reports whether a question is marked open in repoRoot.
// It is a declared test seam: the mode tests read the marker through it, and
// no production path calls it.
func QuestionOpenForTest(repoRoot string) (bool, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return false, fmt.Errorf("opening the checkout to read the question marker: %w", err)
	}
	defer root.Close()
	return markerIn(root)
}

func markerIn(root *os.Root) (bool, error) {
	_, err := localtier.LstatInRoot(root, QuestionOpenRelPath)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	}
	return false, fmt.Errorf("reading the question marker at %s: %w", QuestionOpenRelPath, err)
}

// ResetOnAnswer is the reset the answer triggers: when a question
// is marked open it records Managed, then clears the marker, and reports true.
// With no question open it changes nothing and reports false.
//
// The state is written before the marker is removed, so a failure between the
// two leaves the marker in place and the next message retries the reset; the
// opposite order could clear the marker and leave the badge parked with nothing
// left to reset it.
//
// That ordering is only safe for a marker the reset CAN remove, so it refuses
// to act on one it cannot: a directory at the marker's path is nothing the gate
// wrote (the gate writes one file), and resetting on it would reset a hand-set
// state on every message that follows while the cause stayed put
// (iss-2609260100393814). The refusal changes nothing and names the path. A
// file, a symlink or a FIFO is removed as itself, as before.
//
// The reset applies only to the mode the question was asked under: the
// marker's word is that mode, and the state is reset only while it still
// reads the same. A marker left by a question that never reached an answer
// (one refused and abandoned) whose mode has since been set again, by
// `abcd mode` or by hand, is stale: it is cleared and the mode is left as it
// was set, so a stale marker never resets a state somebody set after it. A
// marker the reset cannot read as one word (a symlink, a FIFO, an oversize or
// unknown word) is nothing the gate wrote, and is cleared the same way.
//
// That comparison needs the store read. A store that cannot be read (an
// unknown word in it, a store git tracks, one that is not a regular file) is
// no evidence of a mode set since, so the reset goes ahead as it always did:
// it writes Managed, and a write that fails is returned, the marker kept, for
// the hook to name.
func ResetOnAnswer(repoRoot string) (bool, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return false, fmt.Errorf("opening the checkout to reset %s: %w", StoreName, err)
	}
	defer root.Close()
	// A marker git tracks came with a commit, not from a question asked here,
	// and resets nothing.
	fi, err := localtier.LstatInRoot(root, QuestionOpenRelPath)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		// A session file with no marker pairs with nothing: it is removed.
		removeOrphanSession(root)
		return false, nil
	case err != nil:
		return false, fmt.Errorf("reading the question marker at %s, so the mode was not reset: %w", QuestionOpenRelPath, err)
	case fi.IsDir():
		return false, fmt.Errorf("a directory stands at the question marker's path %s, which the gate never writes and the reset cannot clear, so the mode was not reset; remove it by hand", QuestionOpenRelPath)
	}
	if markerStale(root, repoRoot) {
		return false, clearStaleMarker(root)
	}
	return resetAndClear(root, repoRoot)
}

// clearStaleMarker removes a marker left under a mode since set again, and
// the session file after it.
func clearStaleMarker(root *os.Root) error {
	if err := root.Remove(QuestionOpenRelPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("a stale question marker at %s, left under a mode since set again, could not be cleared: %w", QuestionOpenRelPath, err)
	}
	return removeSessionFile(root)
}

// resetAndClear records Managed, then removes the marker, then the session
// file: the state first, so a failure between them leaves the marker for the
// next reset to retry.
func resetAndClear(root *os.Root, repoRoot string) (bool, error) {
	if err := SetAt(repoRoot, Managed); err != nil {
		return false, fmt.Errorf("the mode was not reset: %w", err)
	}
	if err := root.Remove(QuestionOpenRelPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return true, fmt.Errorf("the mode was reset to managed, but the question marker at %s could not be cleared, so the next message resets it again: %w", QuestionOpenRelPath, err)
	}
	if err := removeSessionFile(root); err != nil {
		return true, fmt.Errorf("the mode was reset to managed, but %w", err)
	}
	return true, nil
}

// removeOrphanSession removes a session file standing with no marker beside
// it, where the tier is a real directory. Every reader ignores a session file
// alone, so one that cannot be removed changes nothing and is not said.
func removeOrphanSession(root *os.Root) {
	if !tierIn(root) {
		return
	}
	if fi, err := root.Lstat(QuestionSessionRelPath); err != nil || fi.IsDir() {
		return
	}
	_ = removeSessionFile(root)
}

// LiveSessions is what the session-start reset knows of the sessions running
// on the machine: every live session's id, and the ids of those that started
// in this checkout (internal/core/occupancy's Live, read by the front door).
type LiveSessions struct {
	IDs        []string
	InCheckout []string
}

// ResetAtSessionStart is the reset a session start runs (spc-2611281205023617
// decisions 34 and 36; iss-2609291032194222): the answer's reset, through
// the same marker, acting only where no live session still holds the
// question open. It sets the mode back to managed, clearing the marker and
// the session file, only when the marker is present, names the stored word,
// and names a session that is either the one starting (a resume: its
// question tool call is gone) or no longer among the live sessions (a crash,
// a killed terminal, or a clear, which gives the host a new id). A marker
// naming another live session is left, mode and marker both, so a second
// session's start never says nobody is waited on while an answer is owed.
//
// A marker with no honoured session file (one an older release wrote, or one
// whose session write was cut) resets only when no live session other than
// the starting one started in this checkout. live is asked only where the
// answer turns on it; where it cannot answer, nothing is reset. A mode set by
// hand (no marker, or a marker naming another word) survives every start
// with its age, and so does a store that cannot be read, which leaves nothing
// for the marker to name. A session file with no marker is removed.
//
// A live list that does not name the starting session is incomplete and
// resets nothing. live can take seconds, so the marker and the session file
// are read again after it, and nothing is reset unless both are as they were.
// Every git question (whether the marker or the store is tracked) is bound to
// ctx, the hook's budget; live is the caller's to bind.
func ResetAtSessionStart(ctx context.Context, repoRoot, starting string, live func() (LiveSessions, error)) (bool, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return false, fmt.Errorf("opening the checkout to reset %s at the session start: %w", StoreName, err)
	}
	defer root.Close()
	if !tierIn(root) {
		return false, nil
	}
	fi, err := root.Lstat(QuestionOpenRelPath)
	if err == nil {
		// A marker git tracks came with a commit, not from a question
		// asked here, and resets nothing.
		err = localtier.UntrackedContext(ctx, repoRoot, QuestionOpenRelPath)
	}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		removeOrphanSession(root)
		return false, nil
	case err != nil:
		return false, fmt.Errorf("reading the question marker at %s, so the mode was not reset: %w", QuestionOpenRelPath, err)
	case !fi.Mode().IsRegular():
		// Nothing the gate wrote; the answer's reset names it.
		return false, nil
	}
	current, err := readAtContext(ctx, repoRoot)
	if err != nil {
		return false, nil
	}
	if marked, ok := markerWord(root); !ok || marked != current {
		return false, nil
	}
	asker, named := honouredSession(root, fi)
	if named && asker == starting {
		return resetAndClear(root, repoRoot)
	}
	sessions, err := live()
	if err != nil {
		return false, nil
	}
	// The starting session's own start noted it before this reset ran, so
	// a list without it is incomplete (its note failed, or the table was
	// read before it): an asker missing from it may still be live.
	if !slices.Contains(sessions.IDs, starting) {
		return false, nil
	}
	if named {
		if slices.Contains(sessions.IDs, asker) {
			return false, nil
		}
	} else {
		for _, id := range sessions.InCheckout {
			if id != starting {
				return false, nil
			}
		}
	}
	// live can take seconds, and a live session may have asked a question
	// meanwhile: the reset acts only on the marker and session file it
	// judged, read again unchanged.
	if !questionUnchanged(root, fi, asker, named) {
		return false, nil
	}
	return resetAndClear(root, repoRoot)
}

// questionUnchanged reports whether the marker is still the file marker
// describes, the same file with the same time and size, and the session file
// beside it still names asker (or, where named is false, still names none).
// A marker the gate wrote again is a new file, so a question asked since the
// first read answers false.
func questionUnchanged(root *os.Root, marker fs.FileInfo, asker string, named bool) bool {
	fi, err := root.Lstat(QuestionOpenRelPath)
	if err != nil || !os.SameFile(fi, marker) || !fi.ModTime().Equal(marker.ModTime()) || fi.Size() != marker.Size() {
		return false
	}
	again, ok := honouredSession(root, fi)
	return ok == named && again == asker
}

// markerStale reports whether the marker is stale: the store reads, and the
// marker is not one word naming the state it reads. A store that cannot be
// read leaves nothing to compare against, so the marker is not stale and the
// reset goes ahead.
func markerStale(root *os.Root, repoRoot string) bool {
	current, err := ReadAt(repoRoot)
	if err != nil {
		return false
	}
	marked, ok := markerWord(root)
	return !ok || marked != current
}

// markerWord is the marker's one word, read as a regular file within the
// store's cap; ok is false for anything else (no marker, a symlink, a FIFO,
// an oversize file or a word outside the vocabulary).
func markerWord(root *os.Root) (State, bool) {
	data, err := fsutil.ReadGuardedInRoot(root, QuestionOpenRelPath, maxStoreBytes)
	if err != nil {
		return "", false
	}
	marked, err := ParseState(string(data))
	return marked, err == nil
}

// ClearQuestionOpenOtherThan removes the open-question marker unless it names
// s, and changes no mode. An explicit `abcd mode <state>` calls it with the
// state it set: a state set by hand supersedes a question still marked open
// under another, so the next message's reset never undoes it, while a marker
// naming the state just set is kept, since it then matches at the reset (a
// retry that sets the mode again in the same batch as the question it asks
// still resets on the answer).
//
// It acts only where the tier is a real directory, the test MarkQuestionOpen
// writes behind: a missing tier, or a symlink standing in for it, holds no
// marker the gate wrote and is left as it is. At the marker's path it removes
// only a regular file or a symlink (the symlink as itself, never what it
// points at); anything else there, a directory among them, is nothing the gate
// wrote, and is named and left, as is a marker git tracks.
func ClearQuestionOpenOtherThan(repoRoot string, s State) error {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return fmt.Errorf("opening the checkout to clear the question marker: %w", err)
	}
	defer root.Close()
	if !tierIn(root) {
		return nil
	}
	// A marker git tracks came with a commit, and is named, never removed.
	fi, err := localtier.LstatInRoot(root, QuestionOpenRelPath)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return fmt.Errorf("reading the question marker at %s, so it was left: %w", QuestionOpenRelPath, err)
	case fi.Mode().IsRegular():
		if marked, ok := markerWord(root); ok && marked == s {
			return nil
		}
	case fi.Mode()&fs.ModeSymlink == 0:
		return fmt.Errorf("something other than a file stands at the question marker's path %s, which the gate never writes, so it was left; remove it by hand", QuestionOpenRelPath)
	}
	if err := root.Remove(QuestionOpenRelPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("clearing the question marker at %s: %w", QuestionOpenRelPath, err)
	}
	return removeSessionFile(root)
}
