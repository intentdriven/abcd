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
	// Summary is, for a refused prompt, the command's program and sub-command
	// words alone (commandSummary), and for a waiting prompt the
	// notification's message when it has the host's known shape
	// (hostPromptMessage), "" otherwise.
	Summary string `json:"summary"`
	Reason  string `json:"reason"`
	Outcome string `json:"outcome"`
}

type promptList struct {
	SchemaVersion int      `json:"schema_version"`
	Prompts       []Prompt `json:"prompts"`
}

// maxCommandWords is how many words after the program a command's summary
// keeps.
const maxCommandWords = 2

// commandWord is a word a command's summary may keep: a plain word, never a
// flag, a path, a quoted string or an assignment.
var commandWord = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9._-]*$`)

// assignment is a NAME=value word ahead of a command.
var assignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)

// commandPrefixes run the command that follows them.
var commandPrefixes = map[string]bool{"env": true, "sudo": true, "command": true}

// dataCommands are programs whose every following word is data they print: a
// command's summary keeps no word after one, whether it is the program or a
// kept word after it.
var dataCommands = map[string]bool{"echo": true, "printf": true, "print": true, "yes": true}

// credentialWords name a credential, compared lower-cased with each part of a
// word split on "-", "_" and ".": a command's summary keeps no word after a
// word holding one.
var credentialWords = map[string]bool{
	"auth": true, "pass": true, "passwd": true, "password": true,
	"token": true, "secret": true, "key": true, "login": true,
	"apikey": true, "credentials": true, "authtoken": true, "privatekey": true,
	"accesskey": true, "passphrase": true, "credential": true,
}

// endsKeptWords reports whether a command's summary keeps no word after w: w
// is a dataCommands program, or a part of w split on "-", "_" and "." is a
// credentialWords word, ignoring case.
func endsKeptWords(w string) bool {
	w = strings.ToLower(w)
	if dataCommands[w] {
		return true
	}
	for _, part := range strings.FieldsFunc(w, func(r rune) bool { return r == '-' || r == '_' || r == '.' }) {
		if credentialWords[part] {
			return true
		}
	}
	return false
}

// commandSummary is the summary kept of a refused shell command: the program
// and up to maxCommandWords plain words after it, nothing else. Leading
// NAME=value assignments are skipped, and so is an env, sudo or command
// prefix, but only when no flag follows it (otherwise the prefix is kept as
// the program). The program is taken as its base name. The words after it
// are kept while each is a commandWord, the first that is not ending them;
// none is kept after a kept word endsKeptWords reports (a data command, or a
// word holding a credential word). The command is the first line up to its first "&&", ";"
// or "|"; the split does not read quotes, so a separator inside quotes, as in
// grep -E 'foo|bar', ends it too. The words kept go through the repository's
// redactor, scanner.RedactRefusal, for the checkout at repoRoot, which seals
// a token shaped as a plain word and describes the words rather than keep
// them when it cannot vouch for them. " …" follows when any word of the
// command was left out or more lines follow, and " (and more)" when the
// first line holds "&&", ";" or "|", inside quotes or not.
func commandSummary(repoRoot, text string) string {
	line, rest, _ := strings.Cut(strings.TrimSpace(text), "\n")
	end := len(line)
	for _, sep := range []string{"&&", ";", "|"} {
		if i := strings.Index(line, sep); i >= 0 && i < end {
			end = i
		}
	}
	chained := end < len(line)
	words := strings.Fields(line[:end])
	i := 0
	for i < len(words) {
		w := words[i]
		if assignment.MatchString(w) ||
			(commandPrefixes[w] && i+1 < len(words) && !strings.HasPrefix(words[i+1], "-")) {
			i++
			continue
		}
		break
	}
	var kept []string
	if i < len(words) {
		prog := words[i]
		if j := strings.LastIndexByte(prog, '/'); j >= 0 {
			prog = prog[j+1:]
		}
		if commandWord.MatchString(prog) {
			kept = append(kept, prog)
			for _, w := range words[i+1:] {
				if len(kept) > maxCommandWords || endsKeptWords(kept[len(kept)-1]) || !commandWord.MatchString(w) {
					break
				}
				kept = append(kept, w)
			}
		}
	}
	s, capped := "", false
	if len(kept) > 0 {
		s, capped = capLine(termsafe.SanitizeLine(scanner.RedactRefusal(repoRoot, strings.Join(kept, " "))), MaxPromptSummary)
	}
	if capped || len(kept) < len(words) || strings.TrimSpace(rest) != "" {
		s = strings.TrimSpace(s + " " + promptCut)
	}
	if chained {
		s = strings.TrimSpace(s + " (and more)")
	}
	return s
}

// hostPromptMessage is the host's permission_prompt message in its known
// shape, "<name> needs your permission to use <tool>", the tool one plain
// word, as the first group. A waiting prompt keeps its message only in this
// shape.
var hostPromptMessage = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9 ._-]{0,31} needs your permission to use ([A-Za-z][A-Za-z0-9_.-]{0,63})$`)

// messageSummary is the summary kept of the host's notification message: its
// first line only, through the repository's redactor, scanner.RedactRefusal,
// for the checkout at repoRoot, which describes the line rather than keep it
// when it cannot vouch for it, the home directories named replaced by "~",
// credentials in a URL taken out, control bytes masked, whitespace collapsed,
// and capped at MaxPromptSummary bytes on a rune boundary, ending in "…" when
// anything was left out.
func messageSummary(repoRoot, text string, homes ...string) string {
	first, rest, multi := strings.Cut(strings.TrimSpace(text), "\n")
	cut := multi && strings.TrimSpace(rest) != ""
	first = scanner.RedactRefusal(repoRoot, first)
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
// only as the checkout at repoRoot makes it: commandSummary for a refused
// prompt's command (its program and sub-command words alone), messageSummary
// for a waiting prompt's message in hostPromptMessage's shape (the store's
// home redacted, and the tool it names kept when p names none), and no
// summary for a waiting prompt's message in any other shape, and a session
// id only when
// ValidSessionID passes it. Entries past PromptKeep, and the oldest past
// MaxPrompts, are dropped. An outcome or reason outside the closed words is
// ErrPromptField, with nothing written.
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
	if p.Outcome == PromptRefused {
		p.Summary = commandSummary(repoRoot, p.Summary)
	} else if m := hostPromptMessage.FindStringSubmatch(strings.TrimSpace(p.Summary)); m != nil {
		p.Summary = messageSummary(repoRoot, m[0], s.home)
		if p.Tool == "" {
			p.Tool = m[1]
		}
	} else {
		p.Summary = ""
	}
	return s.WithLock(func() error {
		l, err := s.readPrompts()
		if err != nil {
			return err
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
