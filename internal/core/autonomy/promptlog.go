package autonomy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/mode"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// PermissionPromptsRelPath is the record of every approval prompt for a shell
// command the PermissionRequest hook sees, whatever it decides
// (iss-2612010917136757): one JSON line each, in the checkout's local tier, so
// the command shapes that still reach a person can be counted and the guard
// taught to refuse them before the host asks. It is the checkout's own and
// never committed; the away store's prompts.json keeps only the prompts that
// met nobody, as a few words each.
const PermissionPromptsRelPath = mode.TierRelPath + "/permission-prompts.jsonl"

// PermissionPromptsSchema names each line's shape.
const PermissionPromptsSchema = "abcd/permission-prompts/v1"

// MaxPermissionPromptCommand is how many characters of a command a line
// keeps, after redaction.
const MaxPermissionPromptCommand = 2000

// MaxPermissionPromptsBytes bounds the record's size: a line that takes it
// past this cuts it back to its newest lines within keepPermissionPromptsBytes.
const MaxPermissionPromptsBytes = 1 << 20

// keepPermissionPromptsBytes is what a cut keeps: half the cap, so the record
// is rewritten once per half a mebibyte of prompts rather than on every line
// once it is full.
const keepPermissionPromptsBytes = MaxPermissionPromptsBytes / 2

// ErrRedactionBudget reports that the redactor had not finished when the
// record's context ended: the line was written, with the command described by
// its length alone.
var ErrRedactionBudget = errors.New("the redactor did not finish in time, so the command was recorded by its length alone")

// ErrPromptsNotCut reports that the line was written but the record, past its
// cap, could not be cut back to its newest lines; the next line tries again.
var ErrPromptsNotCut = errors.New("the line was written, but the record could not be cut back to its newest lines")

// The decisions a line records.
const (
	// PermissionDecisionDeny is a prompt the hook refused.
	PermissionDecisionDeny = "deny"
	// PermissionDecisionNone is a prompt the hook left to the host, whose
	// own prompt then showed.
	PermissionDecisionNone = "none"
)

// permissionPromptLabel is the name the redactor's findings carry.
const permissionPromptLabel = "permission prompt"

// PermissionPrompt is one line of the record.
type PermissionPrompt struct {
	Schema string `json:"schema"`
	// At is when the hook saw the prompt, in UTC, to the second.
	At time.Time `json:"at"`
	// Session is the host session's id, "" when the payload carried none
	// abcd keys anything on.
	Session string `json:"session,omitempty"`
	// AgentType is the sub-agent's type when the payload names one.
	AgentType string `json:"agent_type,omitempty"`
	// Decision is PermissionDecisionDeny or PermissionDecisionNone, and
	// Reason, on a refusal, why nobody was there (PromptReasonAway or
	// PromptReasonUnattended).
	Decision string `json:"decision"`
	Reason   string `json:"reason,omitempty"`
	// Command is the command, redacted, at most MaxPermissionPromptCommand
	// characters; Truncated reports that it was cut.
	Command   string `json:"command"`
	Truncated bool   `json:"truncated,omitempty"`
}

// RecordPermissionPrompt appends p, seen at now, to the record in the checkout
// at repoRoot. The decision and the reason must be the closed words
// (ErrPromptField). The command goes through the repository's redactor before
// any byte is written, the one store-before-commit records go through, and is
// then cut to MaxPermissionPromptCommand characters; a session id abcd would
// not key on is dropped, and the agent type made plain text.
//
// ctx bounds the redaction, the repository's augmenter run included: a run
// still going redactionReapMargin before ctx ends is told to stop and waited
// for while ctx lasts (redactWithin), the command is recorded by its length
// alone, and the line is still written, with ErrRedactionBudget returned.
// After the line, a record past MaxPermissionPromptsBytes is cut back to its
// newest lines whatever the redaction did, a cut bounded by the
// keepPermissionPromptsBytes it reads and rewrites (cutPermissionPrompts).
//
// It writes only into a local tier that is a plain directory, never creating
// the tier (ErrNoLocalTier): a checkout abcd does not manage gets no record. It
// goes through the checkout's os.Root, creating the file 0600, and appends one
// line in one O_APPEND write, so two hooks at once each add a whole line; a
// record that is a link or anything but a plain file is refused unwritten
// (fsutil.AppendLineIn).
func RecordPermissionPrompt(ctx context.Context, repoRoot string, p PermissionPrompt, now time.Time) error {
	switch p.Decision {
	case PermissionDecisionDeny, PermissionDecisionNone:
	default:
		return ErrPromptField
	}
	switch p.Reason {
	case "", PromptReasonAway, PromptReasonUnattended:
	default:
		return ErrPromptField
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return fmt.Errorf("opening the checkout to record the prompt: %w", err)
	}
	defer root.Close()
	if fi, err := root.Lstat(mode.TierRelPath); err != nil || !fi.IsDir() {
		return fmt.Errorf("%w: %s/ is not a directory in this checkout", ErrNoLocalTier, mode.TierRelPath)
	}
	p.Schema = PermissionPromptsSchema
	p.At = now.UTC().Truncate(time.Second)
	if !ValidSessionID(p.Session) {
		p.Session = ""
	}
	p.AgentType, _ = capLine(termsafe.SanitizeLine(p.AgentType), maxPromptTool)
	redacted, late := redactWithin(ctx, repoRoot, p.Command)
	p.Command, p.Truncated = cutCommand(redacted)
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(p); err != nil {
		return fmt.Errorf("encoding the prompt: %w", err)
	}
	if err := fsutil.AppendLineIn(root, PermissionPromptsRelPath, bytes.TrimSuffix(buf.Bytes(), []byte("\n")), 0o600); err != nil {
		return fmt.Errorf("appending to %s: %w", PermissionPromptsRelPath, err)
	}
	var cutErr error
	if err := cutPermissionPrompts(root); err != nil {
		cutErr = fmt.Errorf("%w: %w", ErrPromptsNotCut, err)
	}
	if late {
		return errors.Join(ErrRedactionBudget, cutErr)
	}
	return cutErr
}

// redactionReapMargin is how long before the record's deadline the
// redaction's scan is told to stop: the time a stopped scan has to finish
// stopping, its process reaped and its scratch files removed, before the line
// is written and the hook exits.
const redactionReapMargin = 500 * time.Millisecond

// scanContext is the context the redaction's scan runs under: ctx's deadline
// brought forward by redactionReapMargin, or by half the time left when less
// than twice the margin is left, and ctx itself, cancellable, when it has no
// deadline.
func scanContext(ctx context.Context) (context.Context, context.CancelFunc) {
	d, ok := ctx.Deadline()
	if !ok {
		return context.WithCancel(ctx)
	}
	margin := redactionReapMargin
	if left := time.Until(d); left < 2*margin {
		margin = left / 2
	}
	return context.WithDeadline(ctx, d.Add(-margin))
}

// redactWithin is redactCommand bounded by ctx. The redaction runs on its own
// goroutine, its scanner and augmenter bound to a context that ends before ctx
// does (scanContext), and the caller waits for it until ctx itself ends, so a
// scan told to stop has finished stopping before the line is written. late
// reports that the command is described by its length because the scan ran
// out of time: it was stopped, or it had not returned when ctx ended. A run
// that outlives ctx is left to finish unread and never delays the caller.
func redactWithin(ctx context.Context, repoRoot, text string) (out string, late bool) {
	scanCtx, cancel := scanContext(ctx)
	defer cancel()
	done := make(chan string, 1)
	go func() { done <- redactCommand(scanCtx, repoRoot, text) }()
	select {
	case out = <-done:
		return out, scanCtx.Err() != nil && out == termsafe.DescribeRefused(text)
	case <-ctx.Done():
		return termsafe.DescribeRefused(text), true
	}
}

// redactCommand is text through the repository's redactor, the scanner's two
// stages as the store-before-commit records run them: the rewrite, then the
// native re-scan of the result and the findings checked by their bytes. Then
// the caller's home is swept, and each line is made inert on a terminal, its
// line breaks kept. It fails closed: a scanner that cannot be built, runs
// degraded before or after the scan (its augmenter's run failed or was
// stopped by ctx), cannot match the person's identity, or leaves a span
// unsealed leaves the command described by its length, never quoted.
func redactCommand(ctx context.Context, repoRoot, text string) string {
	sc, err := scanner.NewContext(ctx, repoRoot, scanner.WithRunContext(ctx))
	if err != nil {
		return termsafe.DescribeRefused(text)
	}
	if unavail, _ := sc.Unavailable(); unavail || sc.IdentityUnmatchable() != "" {
		return termsafe.DescribeRefused(text)
	}
	findings := sc.ScanText(text, permissionPromptLabel)
	if unavail, _ := sc.Unavailable(); unavail {
		return termsafe.DescribeRefused(text)
	}
	out, _ := scanner.Redact(text, findings)
	if len(scanner.BlockingResidual(sc.ScanTextNative(out, permissionPromptLabel))) > 0 ||
		len(scanner.UnsealedAugmented(out, findings)) > 0 {
		return termsafe.DescribeRefused(text)
	}
	lines := strings.Split(scanner.SweepCallerHome(out, scanner.CallerHome()), "\n")
	for i, l := range lines {
		lines[i] = termsafe.SanitizeLine(l)
	}
	return strings.Join(lines, "\n")
}

// cutCommand keeps the first MaxPermissionPromptCommand characters of s,
// never part of one, and reports whether it cut.
func cutCommand(s string) (string, bool) {
	n := 0
	for i := range s {
		if n == MaxPermissionPromptCommand {
			return s[:i], true
		}
		n++
	}
	return s, false
}

// cutPermissionPrompts cuts the record back to its newest whole lines within
// keepPermissionPromptsBytes once it has passed MaxPermissionPromptsBytes. It
// reads only that tail, whatever the file's size, from the plain file it
// checked (a link, or a file swapped in after the check, is refused), and
// replaces the record whole through one rename at 0600
// (fsutil.WriteFileAtomicInRoot), so a reader sees the old record or the cut
// one. It takes no lock, so that it never waits: a line another hook appends
// between the read and the rename is lost, which a record kept for counting
// can bear, and the next cut is half the cap of lines away.
func cutPermissionPrompts(root *os.Root) error {
	pre, err := root.Lstat(PermissionPromptsRelPath)
	if err != nil {
		return err
	}
	if !pre.Mode().IsRegular() {
		return fsutil.ErrNotRegular
	}
	if pre.Size() <= MaxPermissionPromptsBytes {
		return nil
	}
	f, err := root.OpenFile(PermissionPromptsRelPath, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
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
	from := fi.Size() - keepPermissionPromptsBytes - 1
	tail := make([]byte, keepPermissionPromptsBytes+1)
	n, err := f.ReadAt(tail, from)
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
	return fsutil.WriteFileAtomicInRoot(root, PermissionPromptsRelPath, tail, 0o600)
}
