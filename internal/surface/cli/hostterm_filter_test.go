package cli

import (
	"strings"
	"testing"
)

// hostTermChunks runs in through a fresh filter in the pieces given.
func hostTermChunks(eightBit bool, pieces ...string) string {
	f := newHostTermFilter(eightBit)
	var out strings.Builder
	for _, p := range pieces {
		out.Write(f.filter([]byte(p)))
	}
	return out.String()
}

// hostTermEverySplit holds want for in read whole, split in two at every
// position, and one byte a read.
func hostTermEverySplit(t *testing.T, eightBit bool, in, want string) {
	t.Helper()
	if got := hostTermChunks(eightBit, in); got != want {
		t.Errorf("read whole: the window got %q, want %q", got, want)
		return
	}
	for i := 1; i < len(in); i++ {
		if got := hostTermChunks(eightBit, in[:i], in[i:]); got != want {
			t.Errorf("split at %d of %q: the window got %q, want %q", i, in, got, want)
			return
		}
	}
	single := make([]string, len(in))
	for i := range len(in) {
		single[i] = in[i : i+1]
	}
	if got := hostTermChunks(eightBit, single...); got != want {
		t.Errorf("one byte a read: the window got %q, want %q", got, want)
	}
}

// tmuxWrap wraps s as a tmux passthrough, every ESC doubled; screenWrap as a
// GNU screen passthrough.
func tmuxWrap(s string) string {
	return "\x1bPtmux;" + strings.ReplaceAll(s, "\x1b", "\x1b\x1b") + "\x1b\\"
}

func screenWrap(s string) string { return "\x1bP" + s + "\x1b\\" }

// TestHostTermFilterDropsTheClipboard: no sequence that sets the clipboard or
// asks what it holds reaches the window, in any form a terminal reads, however
// the reads split it (itd-2612261012278427, criterion 7).
func TestHostTermFilterDropsTheClipboard(t *testing.T) {
	const write = "\x1b]52;c;bWFkZS11cA==\x07"
	const writeST = "\x1b]52;c;bWFkZS11cA==\x1b\\"
	const query = "\x1b]52;c;?\x07"
	cases := []struct{ name, in, want string }{
		{"write ended by BEL", write, ""},
		{"write ended by ST", writeST, ""},
		{"query", query, ""},
		{"empty selection and the primary one", "\x1b]52;;eA==\x07\x1b]52;p;?\x1b\\", ""},
		{"leading zeros", "\x1b]052;c;eA==\x07", ""},
		{"a number past 32 bits", "\x1b]4294967348;c;eA==\x07", ""},
		{"a control inside the number", "\x1b]5\x012;c;eA==\x07", ""},
		{"a control between ESC and the bracket", "\x1b\n]52;c;eA==\x07", "\n"},
		{"DEL between ESC and the bracket", "\x1b\x7f]52;c;eA==\x07", ""},
		{"8-bit introducer and terminator", "\x9d52;c;eA==\x9c", ""},
		{"8-bit introducer in UTF-8", "\u009d52;c;eA==\u009c\x07", "\x07"},
		{"a title ended early by an 8-bit ST", "\x1b]0;t\u009c\u009d52;c;eA==\x07", ""},
		{"a title holding a raw 8-bit ST", "\x1b]0;t\x9c\x9d52;c;eA==\x07", ""},
		{"ended by another sequence", "\x1b]52;c;eA==\x1b[m", "\x1b[m"},
		{"cancelled", "\x1b]52;c;eA\x18", ""},
		{"a lone ESC before a dropped string", "\x1b\x1bPzz\x1b\\]52;c;eA==\x07", "]52;c;eA==\x07"},
		{"a lone ESC before a dropped OSC", "\x1b" + write + "]52;c;x\x07", "]52;c;x\x07"},
		{"a half UTF-8 introducer before a dropped string", "\xc2" + write + "\x9d52;c;x\x07", ""},
		{"iTerm2 copy", "\x1b]1337;Copy=:eA==\x07", ""},
		{"iTerm2 copy to clipboard", "\x1b]1337;CopyToClipboard=general\x07\x1b]1337;EndCopy\x07", ""},
		{"kitty clipboard protocol", "\x1b]5522;type=read;dGV4dC9wbGFpbg==\x1b\\", ""},
		{"urxvt extension", "\x1b]777;clipboard;eA==\x07", ""},
		{"kitty remote control", "\x1bP@kitty-cmd{\"cmd\":\"x\"}\x1b\\", ""},
		{"wrapped for tmux", tmuxWrap(write), ""},
		{"a query wrapped for tmux", tmuxWrap(query), ""},
		{"wrapped for tmux twice", tmuxWrap(tmuxWrap(writeST)), ""},
		{"wrapped for screen", screenWrap(write), ""},
		{"a query wrapped for screen", screenWrap(query), ""},
		{"screen wrapping split inside the number", screenWrap("\x1b]5") + screenWrap("2;c;eA==\x07"), ""},
		{"screen wrapping split after ESC", screenWrap("\x1b") + screenWrap("]52;c;eA==\x07"), ""},
		{"screen wrapping split after the number", screenWrap("\x1b]52;c;") + screenWrap("eA==\x07"), ""},
		{"an 8-bit introducer wrapped for screen", screenWrap("\x1b[m\x9d52;c;eA==\x07"), ""},
		{"inside a title string of another kind", "\x1b_x" + write + "\x1b^y" + write, ""},
		{"inside a device string", "\x1bPq#0" + write, ""},
		{"a character set switched out of UTF-8", "\x1b%@", ""},
		{"a paste mode that needs a clipboard read", "\x1b[?2004;5522h", "\x1b[?2004;5522h\x1b[?5522l"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hostTermEverySplit(t, false, "a"+c.in+"b", "a"+c.want+"b")
		})
	}
	t.Run("an 8-bit window reads every C1 byte as a control", func(t *testing.T) {
		// 0xc3 0x9d is one UTF-8 letter, and in an 8-bit terminal a letter
		// followed by an OSC introducer.
		hostTermEverySplit(t, true, "a\xc3\x9d52;c;eA==\x07b", "a\xc3b")
	})
	for env, want := range map[string]bool{"en_US.ISO8859-1": true, "de_DE.iso-8859-15": true, "en_US.UTF-8": false, "C": false, "": false} {
		if got := hostTermEightBit(func(k string) string {
			if k == "LANG" {
				return env
			}
			return ""
		}); got != want {
			t.Errorf("LANG=%q: eight-bit %v, want %v", env, got, want)
		}
	}
}

// TestHostTermFilterPassesTheHostsOwnOutput: what a host draws with every day
// reaches the window byte for byte, however the reads split it.
func TestHostTermFilterPassesTheHostsOwnOutput(t *testing.T) {
	for name, in := range map[string]string{
		"text and UTF-8 with C1-valued continuations": "plain ❯ ❝ ✳ ─│ é Ý 𝔸 🙂\r\n",
		"colour and cursor":                           "\x1b[38;2;1;2;3mx\x1b[0m\x1b[2J\x1b[10;4H\x1b7\x1b8\x1b=\x1b>\x1b(B\x1bM",
		"private modes":                               "\x1b[?1049h\x1b[?2004h\x1b[>1u\x1b[<u\x1b[?25l\x1b[c\x1b[6n",
		"titles":                                      "\x1b]0;✳ a title\x07\x1b]2;two\x1b\\",
		"hyperlink":                                   "\x1b]8;id=1;https://example.invalid/a\x1b\\x\x1b]8;;\x1b\\",
		"colour query, notify, progress, marks":       "\x1b]11;?\x07\x1b]9;done\x07\x1b]9;4;1;50\x07\x1b]777;notify;t;b\x07\x1b]133;A\x07\x1b]99;;hi\x1b\\",
		"status and capability requests":              "\x1bP$qm\x1b\\\x1bP+q544e\x1b\\",
		"an image":                                    "\x1bP0;1;0q#0;2;0;0;0#0~~-\r\n~~\x1b\\",
		"a notification wrapped for tmux":             tmuxWrap("\x1b]9;done ✳\x07"),
		"a progress mark wrapped for screen":          screenWrap("\x1b]9;4;0;\x07"),
	} {
		t.Run(name, func(t *testing.T) {
			hostTermEverySplit(t, false, in, in)
		})
	}
}

// TestHostTermFilterResetsTheModesLeftOn: what is turned on and left on is
// turned off again, and what the child turned off itself, or never touched,
// is left alone where turning it off would move or erase something.
func TestHostTermFilterResetsTheModesLeftOn(t *testing.T) {
	reset := func(in string) string {
		f := newHostTermFilter(false)
		f.filter([]byte(in))
		return string(f.reset())
	}
	left := reset("\x1b[?1049h\x1b[>5u\x1b[?1000;1002;1006h\x1b[?1004h\x1b[?2004h\x1b[?2026h\x1b[?25l\x1b[?7l" +
		"\x1b[>4;2m\x1b[?1h\x1b=\x1b[5;10r\x1b[4h\x1b[5 q\x1b(0\x0e\x1b]10;#000000\x07\x1b]4;1;#ff0000\x07\x1b]9;4;3\x07" +
		tmuxWrap("\x1b[?1003h"))
	for _, want := range []string{"\x1b[?1049l", "\x1b[<1u", "\x1b[?1000l", "\x1b[?1002l", "\x1b[?1003l", "\x1b[?1006l", "\x1b[?1004l", "\x1b[?2004l",
		"\x1b[?2026l", "\x1b[?25h", "\x1b[?7h", "\x1b[>4m", "\x1b[?1l", "\x1b>", "\x1b7\x1b[r\x1b8", "\x1b[4l", "\x1b[0 q",
		"\x1b(B", "\x0f", "\x1b]110\x07", "\x1b]104\x07", "\x1b]9;4;0;\x07", "\x1b[0m"} {
		if !strings.Contains(left, want) {
			t.Errorf("left on, the reset lacks %q; it is %q", want, left)
		}
	}
	// Keys and screen as found: the kitty flags are popped on the screen
	// that pushed them, before that screen is left.
	if i, j := strings.Index(left, "\x1b[<1u"), strings.Index(left, "\x1b[?1049l"); i < 0 || j < 0 || i > j {
		t.Errorf("the alternate screen's keyboard flags are not popped before it is left: %q", left)
	}
	for name, quiet := range map[string]string{
		"nothing":                 reset("text"),
		"turned on and off again": reset("\x1b[?1049h\x1b[>5u\x1b[<u\x1b[?1049l\x1b[?1h\x1b[?1l\x1b=\x1b>\x1b[5;10r\x1b[r\x1b(0\x1b(B\x0e\x0f\x1b]10;?\x07"),
		"a full reset":            reset("\x1b[?1049h\x1b[>5u\x1b[5;10r\x1bc"),
	} {
		for _, not := range []string{"\x1b[?1049l", "\x1b[<", "\x1b[?1l", "\x1b>", "\x1b[r", "\x1b(B", "\x0f", "\x1b]1"} {
			if strings.Contains(quiet, not) {
				t.Errorf("%s: the reset holds %q, which nothing left on: %q", name, not, quiet)
			}
		}
	}
}
