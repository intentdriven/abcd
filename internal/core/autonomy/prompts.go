package autonomy

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// PromptsFile is the away store's list of the host's approval prompts that met
// nobody at the terminal (iss-2611290852012305): each one abcd's
// PermissionRequest hook refused, and each one the host's permission_prompt
// notification said was waiting, while the person was away or a build or
// drain ran. It sits beside the away record, under the same lock and checks,
// so every working copy of the repository on this machine reads one list.
const PromptsFile = "prompts.json"

// MaxPrompts bounds the entries kept; the oldest go first.
const MaxPrompts = 50

// PromptKeep is how long an entry is kept: the away mode's longest window.
const PromptKeep = MaxWindow

// MaxPromptSummary caps an entry's summary in bytes, before the mark a cut
// summary ends with.
const MaxPromptSummary = 160

// PromptEchoWindow is how soon after a session's refused prompt a waiting
// prompt from the same session is taken for the host's notice of that
// refusal, and not recorded.
const PromptEchoWindow = 10 * time.Second

// maxPromptTool caps an entry's tool name in bytes.
const maxPromptTool = 64

// The outcomes an entry records.
const (
	// PromptRefused is a prompt abcd's hook refused: the agent was told to
	// rewrite the command and went on.
	PromptRefused = "refused"
	// PromptWaiting is a prompt the host showed and said was waiting for an
	// answer. abcd does not see the answer.
	PromptWaiting = "waiting"
)

// The reasons nobody was at the terminal to answer.
const (
	// PromptReasonAway is the away mode holding.
	PromptReasonAway = "away"
	// PromptReasonUnattended is a build or drain running for the checkout.
	PromptReasonUnattended = "unattended"
)

// promptCut ends a summary that was cut: a longer command, or one of more
// than one line.
const promptCut = "…"

// ErrPromptField is an entry whose outcome or reason is not one of the
// closed words.
var ErrPromptField = errors.New("autonomy: a prompt's outcome or reason is not one abcd records")

// Prompt is one approval prompt that met nobody at the terminal.
type Prompt struct {
	At time.Time `json:"at"`
	// Session is the host session's id, "" when the payload carried none
	// abcd keys anything on.
	Session string `json:"session,omitempty"`
	// Tool is the tool the prompt was for, "" when the host did not say.
	Tool string `json:"tool,omitempty"`
	// Summary is the command's first line, or the notification's message,
	// redacted, sanitised and capped: never the whole command.
	Summary string `json:"summary"`
	Reason  string `json:"reason"`
	Outcome string `json:"outcome"`
}

type promptList struct {
	SchemaVersion int      `json:"schema_version"`
	Prompts       []Prompt `json:"prompts"`
}

// credentialWord is a name that marks the value after it as a credential.
const credentialWord = `(?:token|secret|passw(?:or)?d|pwd|api[_-]?key|access[_-]?key|private[_-]?key|credential)`

// credentialRes match a credential's value on a command line, the part
// before it kept as the first group: an Authorization header's value, a
// bearer token, a NAME=value assignment or --flag=value whose name holds a
// credential word, and such a flag followed by its value.
var credentialRes = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(authorization\s*:\s*(?:(?:bearer|basic|token|digest)\s+)?)[^\s"']+`),
	regexp.MustCompile(`(?i)\b(bearer\s+)[^\s"']+`),
	regexp.MustCompile(`(?i)\b([A-Za-z0-9_-]*` + credentialWord + `[A-Za-z0-9_-]*=)(?:"[^"]*"|'[^']*'|[^\s"']+)`),
	regexp.MustCompile(`(?i)(--?[A-Za-z0-9-]*` + credentialWord + `[A-Za-z0-9-]*\s+)(?:"[^"]*"|'[^']*'|[^\s"'-][^\s"']*)`),
}

// credentialMask stands where a scrubbed value was.
const credentialMask = "[redacted]"

// scrubCredentials replaces each value credentialRes match with credentialMask.
func scrubCredentials(s string) string {
	for _, re := range credentialRes {
		s = re.ReplaceAllString(s, "${1}"+credentialMask)
	}
	return s
}

// promptSummary is the summary kept of text: its first line only, with
// credentials scrubbed (scrubCredentials, then the repository's redactor,
// scanner.RedactRefusal, for the checkout at repoRoot, which describes the
// line rather than keep it when it cannot vouch for it), the home directories
// named replaced by "~", credentials in a URL taken out, control bytes
// masked, whitespace collapsed, and capped at MaxPromptSummary bytes on a
// rune boundary, ending in "…" when anything was left out.
func promptSummary(repoRoot, text string, homes ...string) string {
	first, rest, multi := strings.Cut(strings.TrimSpace(text), "\n")
	cut := multi && strings.TrimSpace(rest) != ""
	first = scanner.RedactRefusal(repoRoot, scrubCredentials(first))
	first = gitutil.ScrubURLCredentials(fsutil.RedactHomeAt(first, homes...))
	s, capped := capLine(termsafe.SanitizeLine(first), MaxPromptSummary)
	if cut || capped {
		s += promptCut
	}
	return s
}

// capLine collapses s's whitespace runs to one space and cuts it to at most
// max bytes, on a rune boundary; it reports whether it cut.
func capLine(s string, max int) (string, bool) {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) <= max {
		return s, false
	}
	n := 0
	for i := range s {
		if i > max {
			break
		}
		n = i
	}
	return strings.TrimSpace(s[:n]), true
}

func (s Store) readPrompts() (promptList, error) {
	raw, err := s.ReadFile(PromptsFile)
	if errors.Is(err, fs.ErrNotExist) && !errors.Is(err, ErrUnsafe) {
		return promptList{SchemaVersion: SchemaVersion}, nil
	}
	if err != nil {
		return promptList{}, err
	}
	var l promptList
	if err := json.Unmarshal(raw, &l); err != nil || l.SchemaVersion != SchemaVersion {
		return promptList{}, fmt.Errorf("%w: %s does not parse", ErrUnsafe, s.Display(PromptsFile))
	}
	return l, nil
}

// RecordPrompt appends p at now under the store's lock, keeping the summary
// only as promptSummary makes it for the checkout at repoRoot (credentials
// scrubbed, the store's home redacted) and a session id only when
// ValidSessionID passes it. Entries past PromptKeep, and the oldest past
// MaxPrompts, are dropped. A waiting prompt that echoes the same session's
// refusal (echoesRefusal) is not recorded. An outcome or reason outside the
// closed words is ErrPromptField, with nothing written.
func (s Store) RecordPrompt(repoRoot string, p Prompt, now time.Time) error {
	if (p.Outcome != PromptRefused && p.Outcome != PromptWaiting) ||
		(p.Reason != PromptReasonAway && p.Reason != PromptReasonUnattended) {
		return ErrPromptField
	}
	p.At = now.UTC().Truncate(time.Second)
	if !ValidSessionID(p.Session) {
		p.Session = ""
	}
	p.Tool, _ = capLine(termsafe.SanitizeLine(p.Tool), maxPromptTool)
	p.Summary = promptSummary(repoRoot, p.Summary, s.home)
	return s.WithLock(func() error {
		l, err := s.readPrompts()
		if err != nil {
			return err
		}
		if p.Outcome == PromptWaiting && echoesRefusal(l.Prompts, p, now) {
			return nil
		}
		kept := l.Prompts[:0]
		for _, e := range l.Prompts {
			if now.Sub(e.At) < PromptKeep {
				kept = append(kept, e)
			}
		}
		kept = append(kept, p)
		if len(kept) > MaxPrompts {
			kept = kept[len(kept)-MaxPrompts:]
		}
		l.SchemaVersion, l.Prompts = SchemaVersion, kept
		raw, err := json.MarshalIndent(l, "", "  ")
		if err != nil {
			return err
		}
		return s.WriteFile(PromptsFile, append(raw, '\n'))
	})
}

// echoesRefusal reports whether the waiting prompt p, from a named session,
// comes within PromptEchoWindow after that session's last refused prompt in
// kept: the host's notice of the prompt abcd already refused, which the host
// is not known to hold back.
func echoesRefusal(kept []Prompt, p Prompt, now time.Time) bool {
	if p.Session == "" {
		return false
	}
	for _, e := range kept {
		if e.Session != p.Session || e.Outcome != PromptRefused {
			continue
		}
		if d := now.Sub(e.At); d >= 0 && d < PromptEchoWindow {
			return true
		}
	}
	return false
}

// Prompts is the kept entries, newest first; none when there is no file. A
// file the store's checks refuse, or one that does not parse, is ErrUnsafe
// naming it. It takes no lock: the file is only ever replaced whole.
func (s Store) Prompts() ([]Prompt, error) {
	l, err := s.readPrompts()
	if err != nil {
		return nil, err
	}
	out := slices.Clone(l.Prompts)
	slices.SortStableFunc(out, func(a, b Prompt) int { return b.At.Compare(a.At) })
	return out, nil
}
