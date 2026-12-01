package autonomy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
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
// It writes only into a local tier that is a plain directory, never creating
// the tier (ErrNoLocalTier): a checkout abcd does not manage gets no record. It
// goes through the checkout's os.Root, creating the file 0600, and appends one
// line in one O_APPEND write, so two hooks at once each add a whole line; a
// record that is a link or anything but a plain file is refused unwritten
// (fsutil.AppendLineIn).
func RecordPermissionPrompt(repoRoot string, p PermissionPrompt, now time.Time) error {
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
	p.Command, p.Truncated = cutCommand(redactCommand(repoRoot, p.Command))
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(p); err != nil {
		return fmt.Errorf("encoding the prompt: %w", err)
	}
	if err := fsutil.AppendLineIn(root, PermissionPromptsRelPath, bytes.TrimSuffix(buf.Bytes(), []byte("\n")), 0o600); err != nil {
		return fmt.Errorf("appending to %s: %w", PermissionPromptsRelPath, err)
	}
	return nil
}

// redactCommand is text through the repository's redactor, the scanner's two
// stages as the store-before-commit records run them: the rewrite, then the
// native re-scan of the result and the findings checked by their bytes. Then
// the caller's home is swept, and each line is made inert on a terminal, its
// line breaks kept. It fails closed: a scanner that cannot be built, runs
// degraded, cannot match the person's identity, or leaves a span unsealed
// leaves the command described by its length, never quoted.
func redactCommand(repoRoot, text string) string {
	sc, err := scanner.New(repoRoot)
	if err != nil {
		return termsafe.DescribeRefused(text)
	}
	if unavail, _ := sc.Unavailable(); unavail || sc.IdentityUnmatchable() != "" {
		return termsafe.DescribeRefused(text)
	}
	findings := sc.ScanText(text, permissionPromptLabel)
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
