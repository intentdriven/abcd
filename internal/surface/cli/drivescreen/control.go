package drivescreen

// control.go composes every control string the drive writes to its terminal
// beyond drawing (spc-2611251808081374, "What the terminal is asked" and "The
// terminal is a trust boundary"; step 9). The terminal also shows text an
// issue or an agent wrote, so each kind of string has one function here, and
// each is composed from typed values alone: a number, a RecordID checked
// against the record-id shape, a Command rebuilt from one, a Forge rebuilt
// from a remote's host and path, a bool, or a word of a closed list. No
// function takes a ready-made string and writes it; the one string taken, a
// notification's title, is masked and loses the string's separator first.
//
// The forms written: the private modes 2026 (frames), 2048 (in-band size
// reports), 1004 (focus) and 2004 (bracketed paste); the keyboard protocol's
// push of the disambiguating flag and its pop; OSC 8 for a link, OSC 9 for a
// notification, OSC 9;4 for a progress report, OSC 2 with xterm's title stack
// (CSI 22 and 23 t) for the window's title, and OSC 52 for a copy. Every OSC
// string ends with ST (ESC \).

import (
	"encoding/base64"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/termsafe"
)

const (
	csi = "\x1b["
	osc = "\x1b]"
	st  = "\x1b\\"
)

// maxRecordIDBytes bounds a record id: the longest the allocator mints is
// twenty digits after its family, and nothing longer is taken.
const maxRecordIDBytes = 32

// maxNotificationRunes bounds a notification's body, the drive's words and the
// masked title together.
const maxNotificationRunes = 120

// RecordID is a whole record id of the shape every ingest boundary checks
// (recordid.CitedIDRe: itd, spc, iss, adr or dcn, a hyphen, digits), within
// maxRecordIDBytes. The zero value is no id, and every function given it
// writes nothing.
type RecordID struct{ s string }

// ParseRecordID is s as a RecordID, or false where s is not exactly one.
func ParseRecordID(s string) (RecordID, bool) {
	if len(s) > maxRecordIDBytes || !recordid.CitedIDRe.MatchString(s) {
		return RecordID{}, false
	}
	return RecordID{s: s}, true
}

// String is the id.
func (id RecordID) String() string { return id.s }

// Command is a command the loop composed: the one shape it composes for a
// person to read an issue or a draft by, "abcd <id>" (loop's issueCommand and
// handBackAsk). A caller marks a command as composed by building it from a
// RecordID with ShowCommand, or by handing the model's command to
// ParseCommand, which takes only that shape and rebuilds it from the id; a
// string an agent wrote is refused. The zero value is no command.
type Command struct{ id RecordID }

// ShowCommand is the command that shows id's state and next move.
func ShowCommand(id RecordID) Command { return Command{id: id} }

// ParseCommand is s as a Command, or false where s is not exactly "abcd "
// followed by a RecordID.
func ParseCommand(s string) (Command, bool) {
	rest, ok := strings.CutPrefix(s, "abcd ")
	if !ok {
		return Command{}, false
	}
	id, ok := ParseRecordID(rest)
	if !ok {
		return Command{}, false
	}
	return Command{id: id}, true
}

// String is the command, "" for none.
func (c Command) String() string {
	if c.id.s == "" {
		return ""
	}
	return "abcd " + c.id.s
}

// FrameBegin opens a frame the terminal draws as one (mode 2026).
func FrameBegin() string { return csi + "?2026h" }

// FrameEnd closes it. It is also the undo of frames, since a frame left open
// holds the terminal's drawing.
func FrameEnd() string { return csi + "?2026l" }

// SizeReports switches in-band size reports (mode 2048) on or off.
func SizeReports(on bool) string { return privateMode(2048, on) }

// KeyboardPush pushes the keyboard protocol with the disambiguating flag (1)
// alone: Esc, the control letters and the Meta keys arrive as their own
// sequences, and no release, alternate or plain key is reported.
func KeyboardPush() string { return csi + ">1u" }

// KeyboardPop pops the one entry KeyboardPush pushed.
func KeyboardPop() string { return csi + "<1u" }

// FocusEvents switches focus events (mode 1004) on or off.
func FocusEvents(on bool) string { return privateMode(1004, on) }

// BracketedPaste switches bracketed paste (mode 2004) on or off.
func BracketedPaste(on bool) string { return privateMode(2004, on) }

// TitlePush saves the window's and the icon's titles on the terminal's stack.
func TitlePush() string { return csi + "22;0t" }

// TitlePop restores what TitlePush saved.
func TitlePop() string { return csi + "23;0t" }

// privateMode sets or resets private mode n.
func privateMode(n int, on bool) string {
	end := "l"
	if on {
		end = "h"
	}
	return csi + "?" + strconv.Itoa(n) + end
}

// WindowTitle sets the window's title to the drive's own words and, where id
// is one, the id of the issue in hand. Nothing an issue or an agent wrote is
// in it.
func WindowTitle(id RecordID) string {
	t := "abcd drive"
	if id.s != "" {
		t += " " + id.s
	}
	return osc + "2;" + t + st
}

// Progress is a progress report's state, a closed list.
type Progress uint8

// The progress states. ProgressCleared is the zero value.
const (
	ProgressCleared Progress = iota // no report: the bar is taken away
	ProgressWorking                 // at work, with no measure of how far
	ProgressPaused                  // paused in a wait
	ProgressError                   // something new is the person's
)

// progressStates are the OSC 9;4 states, by Progress.
var progressStates = [...]string{
	ProgressCleared: "0",
	ProgressWorking: "3",
	ProgressPaused:  "4",
	ProgressError:   "2",
}

// ProgressReport reports p to the terminal (OSC 9;4), or nothing for a value
// off the list.
func ProgressReport(p Progress) string {
	if int(p) >= len(progressStates) {
		return ""
	}
	return osc + "9;4;" + progressStates[p] + st
}

// Notification asks the terminal to notify the person that id has become
// theirs (OSC 9). Its body starts with the drive's own words, so it can never
// read as one of OSC 9's numbered subcommands; title follows, masked as a
// terminal line, with the string's separator, ';', removed, and the body is
// cut to maxNotificationRunes. Masking turns every byte that could end or
// split the string (ESC, BEL, the C1 string terminator) into '?'. A zero id
// writes nothing.
func Notification(id RecordID, title string) string {
	if id.s == "" {
		return ""
	}
	body := "abcd " + id.s + " needs you"
	if t := strings.TrimSpace(strings.ReplaceAll(termsafe.SanitizeLine(strings.ToValidUTF8(title, "?")), ";", "")); t != "" {
		body += ": " + t
	}
	if utf8.RuneCountInString(body) > maxNotificationRunes {
		body = string([]rune(body)[:maxNotificationRunes])
	}
	return osc + "9;" + body + st
}

// CopyID puts id on the clipboard (OSC 52), or writes nothing for no id.
func CopyID(id RecordID) string { return clipboard(id.s) }

// CopyCommand puts c on the clipboard (OSC 52), or writes nothing for none.
func CopyCommand(c Command) string { return clipboard(c.String()) }

// clipboard is the OSC 52 string carrying s, base64-encoded.
func clipboard(s string) string {
	if s == "" {
		return ""
	}
	return osc + "52;c;" + base64.StdEncoding.EncodeToString([]byte(s)) + st
}

// Forge is a checkout's https forge address, rebuilt from its host and path
// alone. The zero value is none, and links nothing.
type Forge struct{ host, path string }

// maxForgeHost and maxForgePath bound a forge's host (a DNS name's limit) and
// path, so no frame carries an address of unbounded length.
const (
	maxForgeHost = 253
	maxForgePath = 200
)

// ParseForge reads remote as an https forge address, or false. Only
// "https://" followed by a host and a path is taken: the user and password
// before an '@' and the query and fragment after the path are dropped, never
// carried. The host is letters, digits, '.' and '-', with no port; the path
// is letters, digits, '.', '_', '-' and '/', in segments none of which is
// empty, '.' or '..', with one trailing '/' and a trailing ".git" dropped. A
// remote holding a control byte or a byte past ASCII anywhere, in a part
// dropped or not, is refused.
func ParseForge(remote string) (Forge, bool) {
	for i := 0; i < len(remote); i++ {
		if c := remote[i]; c < 0x21 || c > 0x7e {
			return Forge{}, false
		}
	}
	rest, ok := strings.CutPrefix(remote, "https://")
	if !ok {
		return Forge{}, false
	}
	if i := strings.IndexAny(rest, "?#"); i >= 0 {
		rest = rest[:i]
	}
	authority, path, ok := strings.Cut(rest, "/")
	if !ok {
		return Forge{}, false
	}
	if i := strings.LastIndexByte(authority, '@'); i >= 0 {
		authority = authority[i+1:]
	}
	if len(authority) > maxForgeHost || !validHost(authority) {
		return Forge{}, false
	}
	path = strings.TrimSuffix(path, "/")
	path = strings.TrimSuffix(path, ".git")
	if len(path) > maxForgePath || !validPath(path) {
		return Forge{}, false
	}
	return Forge{host: authority, path: path}, true
}

// validHost reports whether h is a host of the closed set: a port, an
// address in brackets, or any other byte fails, as does an empty label.
func validHost(h string) bool {
	if h == "" {
		return false
	}
	for _, label := range strings.Split(h, ".") {
		if label == "" {
			return false
		}
	}
	for i := 0; i < len(h); i++ {
		if !hostByte(h[i]) {
			return false
		}
	}
	return true
}

// validPath reports whether p is a path of the closed set, in segments none
// of which is empty, '.' or '..'.
func validPath(p string) bool {
	if p == "" {
		return false
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
		for i := 0; i < len(seg); i++ {
			if !pathByte(seg[i]) {
				return false
			}
		}
	}
	return true
}

func hostByte(c byte) bool { return asciiAlnum(c) || c == '.' || c == '-' }

func pathByte(c byte) bool { return asciiAlnum(c) || c == '.' || c == '_' || c == '-' }

func asciiAlnum(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// PullLink is the number of pull request n as "#n" with a link (OSC 8) to its
// page on f, https://<host>/<path>/pull/<n>. It writes nothing for no forge or
// a number below 1. An id carries no link: only this function makes one.
func PullLink(f Forge, n int) string {
	if f.host == "" || n < 1 {
		return ""
	}
	num := strconv.Itoa(n)
	return osc + "8;;https://" + f.host + "/" + f.path + "/pull/" + num + st + "#" + num + osc + "8;;" + st
}

// Feature is one thing the drive switches on at its terminal and must switch
// off on every way out, a closed list.
type Feature uint8

// The features, in the order Switched undoes them: the frame is ended first
// so the terminal draws what follows, the input modes go back next, and the
// title last.
const (
	FeatureFrames      Feature = iota // frames written as one; undone by ending any frame left open
	FeatureKeyboard                   // the keyboard protocol, pushed
	FeatureFocus                      // focus events
	FeatureSizeReports                // in-band size reports
	FeaturePaste                      // bracketed paste
	FeatureProgress                   // a progress report shown; undone by clearing it
	FeatureTitle                      // the window's title, pushed

	featureCount
)

var featureNames = [featureCount]string{
	FeatureFrames:      "frames",
	FeatureKeyboard:    "keyboard protocol",
	FeatureFocus:       "focus events",
	FeatureSizeReports: "size reports",
	FeaturePaste:       "bracketed paste",
	FeatureProgress:    "progress",
	FeatureTitle:       "window title",
}

// String is the feature's name, as the help window's foot lists it.
func (f Feature) String() string {
	if f >= featureCount {
		return ""
	}
	return featureNames[f]
}

// on is what switches f on: nothing for frames and progress, which are
// written per frame and per report and only need undoing.
func (f Feature) on() string {
	switch f {
	case FeatureKeyboard:
		return KeyboardPush()
	case FeatureFocus:
		return FocusEvents(true)
	case FeatureSizeReports:
		return SizeReports(true)
	case FeaturePaste:
		return BracketedPaste(true)
	case FeatureTitle:
		return TitlePush()
	}
	return ""
}

// off is what switches f off.
func (f Feature) off() string {
	switch f {
	case FeatureFrames:
		return FrameEnd()
	case FeatureKeyboard:
		return KeyboardPop()
	case FeatureFocus:
		return FocusEvents(false)
	case FeatureSizeReports:
		return SizeReports(false)
	case FeaturePaste:
		return BracketedPaste(false)
	case FeatureProgress:
		return ProgressReport(ProgressCleared)
	case FeatureTitle:
		return TitlePop()
	}
	return ""
}

// Switched is the one list of what the drive has switched on at its
// terminal, and the one composer of its undo. Every way out writes Undo: the
// end, a stop, a signal, a panic, the kill, a re-execution and a suspend (the
// continue switches each on again). Its zero value is empty, and it is safe
// for use from several goroutines, so a signal or a panic may undo what the
// drawing goroutine switched on.
type Switched struct {
	mu sync.Mutex
	on [featureCount]bool
}

// On marks f on and returns what switches it on, written by the caller in the
// same write; nothing where f is already on or off the list.
func (s *Switched) On(f Feature) string {
	if f >= featureCount {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.on[f] {
		return ""
	}
	s.on[f] = true
	return f.on()
}

// Off marks f off and returns what switches it off; nothing where it was not
// on.
func (s *Switched) Off(f Feature) string {
	if f >= featureCount {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.on[f] {
		return ""
	}
	s.on[f] = false
	return f.off()
}

// Has reports whether f is on.
func (s *Switched) Has(f Feature) bool {
	if f >= featureCount {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.on[f]
}

// List is what is on, in the order Undo takes it.
func (s *Switched) List() []Feature {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Feature
	for f := Feature(0); f < featureCount; f++ {
		if s.on[f] {
			out = append(out, f)
		}
	}
	return out
}

// Undo marks everything off and returns what switches it all off, in the
// fixed order of the features; a second Undo returns nothing.
func (s *Switched) Undo() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var b strings.Builder
	for f := Feature(0); f < featureCount; f++ {
		if s.on[f] {
			b.WriteString(f.off())
			s.on[f] = false
		}
	}
	return b.String()
}
