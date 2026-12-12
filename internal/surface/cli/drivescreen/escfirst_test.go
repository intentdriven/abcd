package drivescreen

import (
	"strings"
	"testing"
	"time"
)

// keysOf are the keys a line names, by the spans drawn as keys: none for a
// line that names no key. The search prompt's `/`, with what is typed after
// it, is the prompt and no key.
func keysOf(f Frame, l Line) []string {
	var keys []string
	for i, s := range l {
		if s.Style != KeyStyle && s.Style != Faint {
			continue
		}
		name := strings.TrimSpace(s.Text)
		if name == "" || (s.Style == Faint && !hintKeyName(f, name)) {
			continue
		}
		if name == "/" && i+1 < len(l) && l[i+1].Style == (Style{}) {
			continue
		}
		keys = append(keys, name)
	}
	return keys
}

// hintKeyName reports whether a faint span is a key's name rather than what
// a key does.
func hintKeyName(f Frame, name string) bool {
	for _, k := range []string{"ESC", "ENTER", f.keyName("↑↓"), f.keyName("↑↓ j k")} {
		if name == k {
			return true
		}
	}
	return false
}

// On every key line the board draws, ESC, where it is a key, comes first: the
// lanes list, a lane, both stop questions, the log and its search, the help,
// the ended and yours lists, and the start's own keys.
func TestEveryKeyLineLeadsWithESC(t *testing.T) {
	f := mockFrame
	at := mockAt
	var lines []Line
	m := mockModel(false, false)
	var b Board
	walk := func(keys ...string) {
		for _, k := range keys {
			b.Key(m, k, at)
			at = at.Add(2 * time.Second)
			lines = append(lines, b.Lines(f, m, mockHead(25), at, 0)...)
		}
	}
	lines = append(lines, b.Lines(f, m, mockHead(25), at, 0)...)
	walk("RET", "s", "ESC", "q", "ESC", "l", "/", "ESC", "ESC", "ESC", "?", "ESC", "e", "ESC", "y", "ESC")
	b.ShowLog([]string{"run 1048"}, mockLog())
	lines = append(lines, b.Lines(f, m, mockHead(25), at, 0)...)
	lines = append(lines, LaunchKeys(f), f.StopQuestion(m).Keys)
	lines = append(lines, f.runStopPrompt()...)
	lines = append(lines, f.YoursLines(m, 0)...)
	lines = append(lines, f.EndedLines(m, "", at)...)
	lines = append(lines, f.HelpLines(mockHead(25))...)
	led := map[string]bool{}
	for _, l := range lines {
		keys := keysOf(f, l)
		for i, k := range keys {
			if k == "ESC" && i != 0 {
				t.Errorf("ESC is not the first key of %q", l.text())
			}
		}
		if len(keys) > 1 && keys[0] == "ESC" {
			led[l.text()] = true
		}
	}
	// The walk reached the lines it was meant to: the lane's, the log's, the
	// search's, both stop questions', the ended list's, yours and the start's.
	if len(led) < 7 {
		t.Errorf("the walk saw %d key lines led by ESC, want at least 7: %v", len(led), led)
	}
}
