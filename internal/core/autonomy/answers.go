package autonomy

// answers.go is the answers log (spc-2610040741034208 step 8): one line per
// answer a verb takes, `abcd mode back` for each queued step it hands back
// and `abcd drain` for its answer over a hand-back, kept in the MAIN
// checkout's local tier, so every working copy of the repository on this
// machine adds to one log and a linked worktree's removal takes none of it.
// A line names what was answered by its record id or a key, the role whose
// answer it was, when, and the outcome in closed words, a chosen wording by
// its number, the hand-back's routed time and a digest of the wording's
// stored text: it carries no free text, so nothing a person or a model wrote
// is copied into it. It is the source of the dashboard's Answered
// today: readAnswers, the read-only reader, and queuedStepKey are exported by
// the dashboard step that first calls them, since no exported core function
// may stand unreached (internal/reachaudit).

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/core/banlist"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/mode"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/localtier"
)

// AnswersRelPath is the answers log, relative to the main checkout's root.
const AnswersRelPath = mode.TierRelPath + "/answers.jsonl"

// AnswersSchema names each line's shape.
const AnswersSchema = "abcd/answers/v1"

// AnswersStoreName is the noun the log's root refusals are phrased with.
const AnswersStoreName = "the answers log"

// MaxAnswersBytes bounds the log: a line that takes it past this cuts it
// back to its newest whole lines within keepAnswersBytes.
const MaxAnswersBytes = 256 << 10

// keepAnswersBytes is what a cut keeps: half the cap, so the log is
// rewritten once per half its size of answers rather than on every line.
const keepAnswersBytes = MaxAnswersBytes / 2

// answersReadCap is the most the reader reads: a log a failed cut left past
// its cap still reads, up to twice it.
const answersReadCap = 2 * MaxAnswersBytes

// MaxWordingChoices is the most wordings a hand-back offers, so the highest
// number a chosen wording is recorded by.
const MaxWordingChoices = 3

// The verbs whose answers the log records.
const (
	// AnswerVerbModeBack is `abcd mode back`, for each queued step it hands
	// back to the person.
	AnswerVerbModeBack = "mode-back"
	// AnswerVerbDrain is `abcd drain`, for its answer over a hand-back.
	AnswerVerbDrain = "drain"
)

// The outcomes a line records.
const (
	// AnswerHandedBack is an item handed back to the person: a queued step
	// `abcd mode back` printed, or an issue a drain's judgement handed back
	// before any lane opened.
	AnswerHandedBack = "handed-back"
	// AnswerNotHandedBack is a drain's judgement that hands nothing back:
	// the issue's lane may open.
	AnswerNotHandedBack = "not-handed-back"
	// AnswerDecidedNothing is a drain's answer over an issue that had left
	// the eligible set before it was taken.
	AnswerDecidedNothing = "decided-nothing"
	// AnswerChoseWording is a hand-back answered by choosing one of the
	// wordings it offered, recorded by the wording's number (Answer.Wording).
	AnswerChoseWording = "chose-wording"
)

var (
	// ErrAnswerField is an answer whose verb, subject, role, outcome or
	// wording is not one the log records; nothing is written.
	ErrAnswerField = errors.New("autonomy: an answer's verb, subject, role, outcome or wording is not one the answers log records")
	// ErrNoMainCheckout is a linked worktree whose main checkout git could
	// not confirm; nothing is written.
	ErrNoMainCheckout = errors.New("autonomy: the repository's main checkout could not be confirmed for the answers log")
)

// Answer is one line of the answers log.
type Answer struct {
	Schema string `json:"schema"`
	// At is when the verb took the answer, in UTC, to the second.
	At time.Time `json:"at"`
	// Verb is AnswerVerbModeBack or AnswerVerbDrain.
	Verb string `json:"verb"`
	// Subject is what was answered: a record id (an issue's, for a drain) or
	// a key (queuedStepKey, for a queued step), never its words.
	Subject string `json:"subject"`
	// Role is whose answer it was: mode.Facilitator or mode.ProductThinker.
	Role string `json:"role"`
	// Outcome is one of the closed outcomes.
	Outcome string `json:"outcome"`
	// Wording is the number, 1 to MaxWordingChoices, of the wording an
	// AnswerChoseWording answer chose among those the hand-back offered, in
	// the order it offered them; 0 for every other outcome.
	Wording int `json:"wording,omitempty"`
	// HandBack is the routed time of the hand-back whose wording was chosen
	// (the drain's hand_backs[].at), and Digest the first 16 hex digits of
	// the SHA-256 of that wording's stored text; both are set on an
	// AnswerChoseWording answer and on no other, so a reader can refuse a
	// number whose wording changed, or that the hand-back never offered.
	HandBack time.Time `json:"hand_back,omitzero"`
	Digest   string    `json:"digest,omitempty"`
}

// answerDigest is a chosen wording's digest: 16 lower-case hex digits.
var answerDigest = regexp.MustCompile(`^[0-9a-f]{16}$`)

// answerSubject is a record id or a key: a short lower-case prefix, a hyphen
// and letters or digits, so no free text can stand as one.
var answerSubject = regexp.MustCompile(`^[a-z]{2,8}-[0-9a-z]{1,40}$`)

// valid reports whether a holds only what the log records.
func (a Answer) valid() bool {
	if !answerSubject.MatchString(a.Subject) {
		return false
	}
	if a.Role != string(mode.Facilitator) && a.Role != string(mode.ProductThinker) {
		return false
	}
	chose := a.Outcome == AnswerChoseWording
	if chose != (a.Wording != 0) || a.Wording < 0 || a.Wording > MaxWordingChoices {
		return false
	}
	if chose != !a.HandBack.IsZero() || chose != (a.Digest != "") || (chose && !answerDigest.MatchString(a.Digest)) {
		return false
	}
	switch a.Verb {
	case AnswerVerbModeBack:
		return a.Outcome == AnswerHandedBack
	case AnswerVerbDrain:
		switch a.Outcome {
		case AnswerHandedBack, AnswerNotHandedBack, AnswerDecidedNothing, AnswerChoseWording:
			return true
		}
	}
	return false
}

// queuedStepKey is the key the answers log names a queued step by: "step-"
// and the first 16 hex digits of the SHA-256 of its time and its words, so
// the step is matched to its line without the line carrying its words.
func queuedStepKey(q QueuedStep) string {
	sum := sha256.Sum256([]byte(q.At.UTC().Format(time.RFC3339Nano) + "\n" + q.Step))
	return "step-" + hex.EncodeToString(sum[:8])
}

// HandedAnswers are the answers for steps handed to the person, one per
// step: each handed back to the person at the terminal, the facilitator's to
// answer. Back and Acknowledge append them for the steps their write first
// shows the person (BackResult.Queued, read before the record kept is
// fitted, and AckResult.Shown), before that write; a back that ends nothing,
// and an agent's session's back, hand nothing to the person
// (iss-2612222328489228).
func HandedAnswers(steps []QueuedStep) []Answer {
	out := make([]Answer, 0, len(steps))
	for _, q := range steps {
		out = append(out, Answer{Verb: AnswerVerbModeBack, Subject: queuedStepKey(q), Role: string(mode.Facilitator), Outcome: AnswerHandedBack})
	}
	return out
}

// mainCheckout is the main checkout of the repository whose working copy is
// at root: root itself when it is the main checkout, and for a linked
// worktree the main checkout git confirms from its own side
// (banlist.PrimaryWorktreeRoot), ErrNoMainCheckout when it does not.
func mainCheckout(root string) (string, error) {
	gitDir, err := gitutil.RevParseAbsPath(root, "--git-dir")
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrNoMainCheckout, err)
	}
	commonDir, err := gitutil.RevParseAbsPath(root, "--git-common-dir")
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrNoMainCheckout, err)
	}
	if gitDir == commonDir {
		return root, nil
	}
	if main, ok := banlist.PrimaryWorktreeRoot(root); ok {
		return main, nil
	}
	return "", ErrNoMainCheckout
}

// openAnswersRoot opens the main checkout of the repository at cwd.
func openAnswersRoot(cwd string) (*os.Root, error) {
	root, err := gitutil.CheckoutRoot(cwd, AnswersStoreName)
	if err != nil {
		return nil, err
	}
	main, err := mainCheckout(root)
	if err != nil {
		return nil, err
	}
	r, err := os.OpenRoot(main)
	if err != nil {
		return nil, fmt.Errorf("opening the main checkout for the answers log: %w", err)
	}
	return r, nil
}

// RecordAnswers appends answers, taken at now, to the answers log of the
// repository whose working copy is at cwd, one line each. Every answer is
// checked first, and one outside the closed words is ErrAnswerField with
// nothing written. The log is the main checkout's (mainCheckout), and is
// written only into a local tier there that is a plain directory, never
// creating it (ErrNoLocalTier): a repository abcd does not manage keeps no
// log. The append and the cut hold the log's lock (appendAnswers). Each line
// is one O_APPEND write through the checkout's os.Root, the
// file created 0600, and a log that is a link or anything but a plain file is
// refused unwritten (fsutil.AppendLineIn). After the lines, a log past
// MaxAnswersBytes is cut back to its newest whole lines. No answers writes
// nothing.
func RecordAnswers(cwd string, now time.Time, answers ...Answer) error {
	if len(answers) == 0 {
		return nil
	}
	at := now.UTC().Truncate(time.Second)
	lines := make([][]byte, 0, len(answers))
	for _, a := range answers {
		a.Schema, a.At = AnswersSchema, at
		if !a.valid() {
			return ErrAnswerField
		}
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(a); err != nil {
			return fmt.Errorf("encoding the answer: %w", err)
		}
		lines = append(lines, bytes.TrimSuffix(buf.Bytes(), []byte("\n")))
	}
	root, err := openAnswersRoot(cwd)
	if err != nil {
		return err
	}
	defer root.Close()
	if fi, err := root.Lstat(mode.TierRelPath); err != nil || !fi.IsDir() {
		return fmt.Errorf("%w: %s/ is not a directory in the main checkout", ErrNoLocalTier, mode.TierRelPath)
	}
	return appendAnswers(root, lines, answersLockTimeout)
}

// answersLockTimeout is how long a verb waits for another's append and cut.
// A verb appends once, so it waits behind at most the few verbs running
// beside it, each holding the lock for one append and at most one cut.
const answersLockTimeout = 5 * time.Second

// appendAnswers appends lines to the log in root and cuts it, holding the
// log's lock file throughout, so a line another verb appends cannot land in
// the file a cut is replacing and be lost. It waits up to wait for the lock.
func appendAnswers(root *os.Root, lines [][]byte, wait time.Duration) error {
	lock := filepath.Join(root.Name(), filepath.FromSlash(AnswersRelPath+".lock"))
	return fsutil.WithFileLock(lock, wait, func() error {
		for _, l := range lines {
			if err := fsutil.AppendLineIn(root, AnswersRelPath, l, 0o600); err != nil {
				return fmt.Errorf("appending to %s: %w", AnswersRelPath, err)
			}
		}
		return cutAnswers(root)
	})
}

// cutAnswers cuts the log back to its newest whole lines within
// keepAnswersBytes once it has passed MaxAnswersBytes, reading only that tail
// from the plain file it checked, and replaces it whole through one rename at
// 0600, so a reader sees the old log or the cut one.
func cutAnswers(root *os.Root) error {
	pre, err := root.Lstat(AnswersRelPath)
	if err != nil {
		return err
	}
	if !pre.Mode().IsRegular() {
		return fsutil.ErrNotRegular
	}
	if pre.Size() <= MaxAnswersBytes {
		return nil
	}
	f, err := root.OpenFile(AnswersRelPath, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() || !os.SameFile(pre, fi) {
		return fsutil.ErrNotRegular
	}
	// One byte before the tail is read too, so a tail that opens on a line's
	// first byte keeps that line.
	tail := make([]byte, keepAnswersBytes+1)
	n, err := f.ReadAt(tail, fi.Size()-keepAnswersBytes-1)
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	tail = tail[:n]
	if i := bytes.IndexByte(tail, '\n'); i >= 0 {
		tail = tail[i+1:]
	} else {
		tail = nil
	}
	if j := bytes.LastIndexByte(tail, '\n'); j >= 0 {
		tail = tail[:j+1]
	} else {
		tail = nil
	}
	return fsutil.WriteFileAtomicInRoot(root, AnswersRelPath, tail, 0o600)
}

// AnswersRead is the answers log as readAnswers gives it.
type AnswersRead struct {
	// Entries are the lines read, newest first.
	Entries []Answer
	// Unread counts the lines not read: one that does not parse strictly as
	// an answer of AnswersSchema, or holds anything outside the closed words.
	// None of their text is given.
	Unread int
}

// readAnswers is the answers log of the repository whose working copy is at
// cwd, read from its main checkout and writing nothing: none when there is
// no log. A log git tracks, or one that is not a plain file within
// answersReadCap, is an error.
func readAnswers(cwd string) (AnswersRead, error) {
	root, err := openAnswersRoot(cwd)
	if err != nil {
		return AnswersRead{}, err
	}
	defer root.Close()
	raw, err := localtier.ReadInRoot(root, AnswersRelPath, answersReadCap)
	if errors.Is(err, os.ErrNotExist) {
		return AnswersRead{Entries: []Answer{}}, nil
	}
	if err != nil {
		return AnswersRead{}, fmt.Errorf("reading %s: %w", AnswersRelPath, err)
	}
	out := AnswersRead{Entries: []Answer{}}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(make([]byte, 0, 4096), answersReadCap)
	for sc.Scan() {
		line := sc.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var a Answer
		if err := jsonstrict.Decode(line, &a); err != nil || a.Schema != AnswersSchema || !a.valid() || a.At.IsZero() {
			out.Unread++
			continue
		}
		out.Entries = append(out.Entries, a)
	}
	if err := sc.Err(); err != nil {
		return AnswersRead{}, fmt.Errorf("reading %s: %w", AnswersRelPath, err)
	}
	slices.Reverse(out.Entries)
	slices.SortStableFunc(out.Entries, func(a, b Answer) int { return b.At.Compare(a.At) })
	return out, nil
}
