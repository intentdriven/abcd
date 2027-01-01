package cli

import (
	"fmt"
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
		{"a paste mode that needs a clipboard read", "\x1b[?2004;5522h", ""},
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
	for env, want := range map[string]bool{"en_US.ISO8859-1": true, "de_DE.iso-8859-15": true, "ru_RU.KOI8-R": true, "ru_RU.CP1251": true,
		"en_US.UTF-8": false, "en_GB.utf8": false, "UTF-8": false, "C.UTF-8": false, "C": false, "de_DE": false, "": false} {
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
		"a notice of two lines":                       "\x1b]9;\n\nhost:\nwaiting\x07",
		"the kitty notice's three parts":              "\x1b]99;i=7:d=0:p=title;t\x1b\\\x1b]99;i=7:p=body;b\x1b\\\x1b]99;i=7:d=1:a=focus;\x1b\\",
		"underline styles":                            "\x1b[4:3m\x1b[58:2::1:2:3m\x1b[59m\x1b[m",
		"movement, erasing and scrolling":             "\x1b[A\x1b[2B\x1b[C\x1b[D\x1b[E\x1b[F\x1b[9G\x1b[H\x1b[;5f\x1b[2d\x1b[J\x1b[3J\x1b[2K\x1b[L\x1b[M\x1b[P\x1b[@\x1b[X\x1b[S\x1b[2T\x1b[3b\x1b[1;20r\x1b[r\x1b[s\x1b[u\x1bD\x1bE\x1bM\x1b)0\x0e\x0f",
		// Recorded from three harnesses as each started, drew and left.
		"recorded: one":                       "\x1b7\x1b[r\x1b8\x1b[?25h\x1b[?25l\x1b[?2004h\x1b[?2031h\x1b[?1004h\x1b[<u\x1b[>5u\x1b[>4;2m\x1b[?2026h\x1b[9G\x1b[?2026l\x1b]11;?\x07\x1b[c\x1b[>0q\x1b[?u\x1b(B\x1b[?1016l\x1b[?7h",
		"recorded: two":                       "\x1b[>4;0m\x1b[8$p\x1b[?1007$p\x1b[6n\x1b]10;?\x1b\\\x1b]11;?\x1b\\\x1b[?1049h\x1b[?1007l\x1b[?1000h\x1b[?1002h\x1b[?1003h\x1b[?1006h\x1b[1;1H\x1b[J\x1b[?1015l\x1b[?1007h\x1b[<1u\x1b[?1049l",
		"recorded: three":                     "\x1bP+q4d73\x1b\\\x1b[?1016$p\x1b[?2027$p\x1b[?2031$p\x1b[?2004$p\x1b[?2026$p\x1b[>4;1m\x1b[?2027h\x1b[14t\x1b]22;default\x1b\\\x1b]22;\x1b\\\x1b]0;a title\x07\x1b]12;#ffffff\x07\x1b[1 q\x1b]12;default\x07\x1b]112\x07\x1b[0 q\x1b[2H",
		"colours and links":                   "\x1b]4;0;?\x07\x1b]4;1;#ff0000;2;?\x1b\\\x1b]104\x07\x1b]8;;https://example.invalid/?a=1;b\x07\x1b]8;;\x07",
		"counts and places at their bounds":   "\x1b[9999b\x1b[9999L\x1b[9999S\x1b[32767B\x1b[99999;99999H",
		"sixteen colours and sixteen modes":   "\x1b]4" + strings.Repeat(";1;?", 16) + "\x07\x1b[?" + strings.Repeat("25;", 15) + "25h",
		"links to the web and to mail":        "\x1b]8;;HTTPS://example.invalid/\x07\x1b]8;;http://example.invalid/\x07\x1b]8;;mailto:a@example.invalid\x07\x1b]8;;\x07",
		"prompt marks":                        "\x1b]133;A\x07\x1b]133;B\x07\x1b]133;C\x07\x1b]133;D;130\x07\x1b]133;D\x07",
		"left and right margins":              "\x1b[?69$p\x1b[?69h\x1b[5;70s\x1b[s\x1b[?69l",
		"sixteen capabilities in one request": "\x1bP+q544e" + strings.Repeat(";544e", 15) + "\x1b\\",
		"an image with a repeat":              "\x1bPq#0!99999~\x1b\\",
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
		"\x1b[?1003h\x1b)0\x1b]8;;https://example.invalid/\x07\x1b]22;pointer\x07")
	for _, want := range []string{"\x1b[?1049l", "\x1b[<1u", "\x1b[?1000l", "\x1b[?1002l", "\x1b[?1003l", "\x1b[?1006l", "\x1b[?1004l", "\x1b[?2004l",
		"\x1b[?2026l", "\x1b[?25h", "\x1b[?7h", "\x1b[>4m", "\x1b[?1l", "\x1b>", "\x1b7\x1b[r\x1b8", "\x1b[4l", "\x1b[0 q",
		"\x1b(B", "\x1b)B", "\x0f", "\x1b]110\x07", "\x1b]104\x07", "\x1b]9;4;0;\x07", "\x1b]8;;\x07", "\x1b]22;default\x07", "\x1b[0m"} {
		if !strings.Contains(left, want) {
			t.Errorf("left on, the reset lacks %q; it is %q", want, left)
		}
	}
	// Keys and screen as found: the kitty flags are popped on the screen
	// that pushed them, before that screen is left.
	if i, j := strings.Index(left, "\x1b[<1u"), strings.Index(left, "\x1b[?1049l"); i < 0 || j < 0 || i > j {
		t.Errorf("the alternate screen's keyboard flags are not popped before it is left: %q", left)
	}
	// What the child never turned on is not turned off: there is nothing to
	// undo, and some of these would move the cursor.
	untouched := string(newHostTermFilter(false).reset())
	for name, in := range map[string]string{
		"text":             "text",
		"only turned off":  "\x1b[?1049l\x1b[?1000;6;2004l\x1b[?7h\x1b[?25h\x1b[?1l\x1b>\x1b[r\x1b(B\x1b)B\x0f\x1b[4l\x1b[<u\x1b[=0u\x1b[>4m\x1b[0 q\x1b]104\x07\x1b]110\x07\x1b]8;;\x07\x1b]22;default\x07",
		"only asked about": "\x1b]10;?\x07\x1b]4;1;?\x07\x1b[?u\x1b[?2004$p",
	} {
		if got := reset(in); got != untouched {
			t.Errorf("%s: the reset is %q, want %q", name, got, untouched)
		}
	}
}

// TestHostTermFilterResetsEveryModeTheChildChanged: what the child turned on
// at any time is put back at the end, whatever it said about it since.
func TestHostTermFilterResetsEveryModeTheChildChanged(t *testing.T) {
	reset := func(in string) string {
		f := newHostTermFilter(false)
		f.filter([]byte(in))
		return string(f.reset())
	}
	got := reset("\x1b[?1049h\x1b[?1049l\x1b[?1000h\x1b[?1000l\x1b[?6h\x1b[?6l\x1b[?25l\x1b[?25h\x1b[?7l\x1b[?7h" +
		"\x1b[>5u\x1b[<u\x1b[>4;2m\x1b[>4m\x1b=\x1b>\x1b[5;10r\x1b[r\x1b[4h\x1b[4l\x1b[5 q\x1b[0 q" +
		"\x1b(0\x1b(B\x1b)0\x1b)B\x0e\x0f\x1b]10;#000000\x07\x1b]110\x07\x1b]4;1;#ff0000\x07\x1b]104\x07" +
		"\x1b]9;4;3\x07\x1b]9;4;0;\x07\x1b]8;;https://example.invalid/\x07\x1b]8;;\x07\x1b]22;pointer\x07\x1b]22;default\x07" +
		"\x1b[?69h\x1b[5;70s\x1b[?69l")
	for _, want := range []string{"\x1b[?47l", "\x1b[?1000l", "\x1b[?6l", "\x1b[?25h", "\x1b[?7h", "\x1b[=0u", "\x1b[>4m", "\x1b>",
		"\x1b7\x1b[r\x1b8", "\x1b[4l", "\x1b[0 q", "\x1b(B", "\x1b)B", "\x0f", "\x1b]110\x07", "\x1b]104\x07", "\x1b]9;4;0;\x07",
		"\x1b]8;;\x07", "\x1b]22;default\x07", "\x1b[?69l"} {
		if !strings.Contains(got, want) {
			t.Errorf("the reset lacks %q; it is %q", want, got)
		}
	}
	// The alternate screen the child left is left again without the cursor
	// being moved, and no keyboard flags of another program's are popped.
	for _, not := range []string{"\x1b[?1049l", "\x1b[<"} {
		if strings.Contains(got, not) {
			t.Errorf("the reset holds %q: %q", not, got)
		}
	}
	// Each screen keeps its own keyboard flags, so those the child set on the
	// alternate screen are cleared there.
	// It is entered and left by the number the child used, which a terminal
	// that does not know that number ignores as it ignored the child's.
	for name, c := range map[string][2]string{
		"left and popped since": {"\x1b[?1049h\x1b[>5u\x1b[?1049l\x1b[<u", "1049"},
		"set without a push":    {"\x1b[?1047h\x1b[=5u\x1b[?1047l", "1047"},
		"the oldest number":     {"\x1b[?47h\x1b[=5u\x1b[?47l", "47"},
	} {
		got := reset(c[0])
		i, j, k := strings.Index(got, "\x1b[?"+c[1]+"h"), strings.Index(got, "\x1b[=0u"), strings.LastIndex(got, "\x1b[?"+c[1]+"l")
		if i < 0 || j < i || k < j {
			t.Errorf("%s: the alternate screen's flags are not cleared on it: %q", name, got)
		}
	}
	// Flags once set are cleared at the end, whatever form a later setting takes.
	for name, in := range map[string]string{
		"added to":   "\x1b[=5u\x1b[=0;2u",
		"taken from": "\x1b[=5u\x1b[=0;3u",
	} {
		if got := reset(in); !strings.Contains(got, "\x1b[=0u") {
			t.Errorf("%s: the reset lacks the flags' clearing: %q", name, got)
		}
	}
	// Keyboard flags pushed count one down for each popped, and a pop of none
	// counts none.
	if got := reset("\x1b[>1u\x1b[>1u\x1b[<0u"); !strings.Contains(got, "\x1b[<2u") {
		t.Errorf("a pop of none was counted: %q", got)
	}
	if got := reset("\x1b[>1u\x1b[>1u\x1b[<u"); !strings.Contains(got, "\x1b[<1u") {
		t.Errorf("a pop without a count was not counted as one: %q", got)
	}
}

// TestHostTermFilterOwesEachScreenItsOwnReset: the alternate screen is taken
// as left only by the number that entered it, since terminals differ in which
// of its three numbers they know.
func TestHostTermFilterOwesEachScreenItsOwnReset(t *testing.T) {
	reset := func(in string) string {
		f := newHostTermFilter(false)
		f.filter([]byte(in))
		return string(f.reset())
	}
	// In order: each of want after the one before it.
	holds := func(got string, want ...string) {
		t.Helper()
		rest, ok := got, false
		for _, w := range want {
			if _, rest, ok = strings.Cut(rest, w); !ok {
				t.Errorf("the reset lacks %q in its place: %q", w, got)
				return
			}
		}
	}
	// Entered and left again around the reset, so the cursor stays where the
	// child left it.
	for _, other := range []string{"47", "1047"} {
		holds(reset("\x1b[?1049h\x1b[?"+other+"l"), "\x1b[?1049h", "\x1b[?1049l")
		holds(reset("\x1b[?"+other+"h\x1b[?1049l"), "\x1b[?"+other+"l")
	}
	// Still on it: left by the number that entered, whatever was set since.
	holds(reset("\x1b[?1049h\x1b[?47h"), "\x1b[?1049l")
	holds(reset("\x1b[?1049h\x1b[?47l\x1b[?47h"), "\x1b[?1049l")
	// Where the two numbers leave it open which screen is on, keyboard flags
	// are undone on both.
	holds(reset("\x1b[?1049h\x1b[?47l\x1b[>1u"), "\x1b[?1049h", "\x1b[<1u", "\x1b[?1049l", "\x1b[<1u")
	// Origin mode turned on there is turned off there, before the cursor of
	// the screen under it is put back; turned on before, it is turned off after.
	got := reset("\x1b[?1049h\x1b[?6h")
	holds(got, "\x1b[?6l", "\x1b[?1049l")
	if strings.Count(got, "\x1b[?6l") != 1 {
		t.Errorf("origin mode is turned off more than once: %q", got)
	}
	holds(reset("\x1b[?6h\x1b[?1049h"), "\x1b[?1049l", "\x1b[?6l")
	// Output read and never written may have held what the child undid, so it
	// is undone again.
	f := newHostTermFilter(false)
	f.filter([]byte("\x1b[?1049h\x1b[>1u\x1b[<u\x1b[?1049l"))
	f.modes.dropped()
	holds(string(f.reset()), "\x1b[?1049h", "\x1b[<1u", "\x1b[?1049l", "\x1b[<1u")
}

// TestHostTermFilterDropsWhatIsNotListed: a sequence the list does not name
// does not reach the window, bare or wrapped, and leaves the reset as it was.
// Among them are those that have a terminal type back what a title or the
// screen holds, print, or ask for a report that can come at any time.
func TestHostTermFilterDropsWhatIsNotListed(t *testing.T) {
	untouched := string(newHostTermFilter(false).reset())
	cases := map[string][2]string{
		"the title typed back":             {"\x1b[21t", ""},
		"the icon name typed back":         {"\x1b[20t", ""},
		"a title stacked":                  {"\x1b[22;0t", ""},
		"the window resized":               {"\x1b[8;100;200t", ""},
		"the window moved":                 {"\x1b[3;0;0t", ""},
		"a checksum of the screen":         {"\x1b[1;1;1;1;1;1*y", ""},
		"printing the screen":              {"\x1b[i", ""},
		"the printer switched on":          {"\x1b[5i\x1b[?5i", ""},
		"a setting echoed back":            {"\x1bP$qfoo;ls\x1b\\", ""},
		"an answerback":                    {"\x05", ""},
		"an old identify request":          {"\x1bZ", ""},
		"a full reset":                     {"\x1bc", ""},
		"eight-bit answers":                {"\x1b G", ""},
		"a locator report":                 {"\x1b[1'z\x1b['|", ""},
		"a locked keyboard":                {"\x1b[2h\x1b[20h", ""},
		"other private modes":              {"\x1b[?2h\x1b[?3h\x1b[?8l\x1b[?1001h\x1b[?9001h", ""},
		"a listed mode beside another":     {"\x1b[?1000;3h", ""},
		"an 8-bit control sequence":        {"\x9b?1049h", "?1049h"},
		"a mode behind leading zeros":      {"\x1b[?" + strings.Repeat("0", 300) + "1049h", ""},
		"mouse tracking by five numbers":   {"\x1b[1;2;3;4;5T", ""},
		"a text colour past the cursor's":  {"\x1b]13;#fff\x07\x1b]17;#fff\x07", ""},
		"a second colour in one command":   {"\x1b]10;#fff;#000\x07", ""},
		"a command of one terminal's":      {"\x1b]9;6;x\x07\x1b]9;7;x\x07\x1b]9;4\x07", ""},
		"a notice asking a click report":   {"\x1b]99;a=report;x\x1b\\\x1b]99;a=focus,report;x\x1b\\", ""},
		"a notice asking a close report":   {"\x1b]99;c=1;x\x1b\\\x1b]99;p=alive;\x1b\\", ""},
		"a question about notices":         {"\x1b]99;i=x:p=?;\x1b\\", ""},
		"a shell's command line":           {"\x1b]633;E;rm\x07\x1b]133;P;k=v\x07", ""},
		"a screen window's name":           {"\x1bkname\x1b\\", ""},
		"wrapped: the title typed back":    {tmuxWrap("\x1b[21t"), ""},
		"wrapped: a question":              {tmuxWrap("\x1b[c") + tmuxWrap("\x1b]11;?\x07"), ""},
		"wrapped: a mode":                  {screenWrap("\x1b[?1049h") + tmuxWrap("\x1b[?5522h"), ""},
		"wrapped: a full reset and a mode": {tmuxWrap("\x1bc\x1b[?1000h"), ""},
		"wrapped: a colour":                {tmuxWrap("\x1b]10;#000\x07"), ""},
		"wrapped twice":                    {tmuxWrap(tmuxWrap("\x1b]9;hi\x07")), ""},
		"wrapped: a notice then a mode":    {tmuxWrap("\x1b]9;4;1;1\x07\x1b[?25l"), ""},
		"a mode not named by digits alone": {"\x1b[?+1000h", ""},
		"more modes than one may name":     {"\x1b[?" + strings.Repeat("1000;", 16) + "1000h", ""},
		"a repeat count too long":          {"\x1b[10000b\x1b[" + strings.Repeat("9", 200) + "b", ""},
		"a count of lines too long":        {"\x1b[10000L\x1b[10000S\x1b[10000@", ""},
		"a place past five digits":         {"\x1b[100000;1H\x1b[100000C", ""},
		"more colours than one may name":   {"\x1b]4" + strings.Repeat(";1;?", 17) + "\x07", ""},
		"an image repeating too far":       {"\x1bPq#0!100000~\x1b\\", ""},
		"a tab stop set or cleared":        {"\x1bH\x1b[g\x1b[3g", ""},
		// A link that does not pass is written as a link's end, so the text
		// after it stands under no link.
		"a link of another scheme":      {"\x1b]8;;x-example:run\x07\x1b]8;id=1;ssh://host\x1b\\\x1b]8;;relative/path\x07", strings.Repeat("\x1b]8;;\x07", 3)},
		"a link to a file":              {"\x1b]8;;file:///etc/hosts\x07x\x1b]8;;\x07", "\x1b]8;;\x07x\x1b]8;;\x07"},
		"a folder reported":             {"\x1b]7;file://host/a\x07\x1b]7;kitty-shell-cwd://host/a\x1b\\\x1b]7;\x07", ""},
		"seventeen capabilities asked":  {"\x1bP+q544e" + strings.Repeat(";544e", 16) + "\x1b\\", ""},
		"a prompt mark with settings":   {"\x1b]133;A;k=v\x07\x1b]133;C;x\x07\x1b]133;D;x=y\x07", ""},
		"a folder that is no address":   {"\x1b]7;/tmp\x07", ""},
		"a question about another mode": {"\x1b[?3$p\x1b[?5522$p\x1b[?25;69$p", ""},
	}
	for name, c := range cases {
		f := newHostTermFilter(false)
		if got, want := string(f.filter([]byte("a"+c[0]+"b"))), "a"+c[1]+"b"; got != want {
			t.Errorf("%s: the window got %q, want %q", name, got, want)
		}
		if got := string(f.reset()); got != untouched {
			t.Errorf("%s: the reset is %q, though nothing passed that leaves anything on", name, got)
		}
	}
}

// TestHostTermFilterEndsALinkItRefuses: a link that does not pass ends the
// one open before it, and leaves the text.
func TestHostTermFilterEndsALinkItRefuses(t *testing.T) {
	const web, end = "\x1b]8;;https://example.invalid/\x07", "\x1b]8;;\x07"
	for name, refused := range map[string]string{
		"another scheme": "\x1b]8;;x-example:b\x1b\\",
		"a file":         "\x1b]8;;file:///b\x07",
		"not characters": "\x1b]8;;https://\xff\x07",
		"too long":       "\x1b]8;;https://" + strings.Repeat("a", hostTermStringMax) + "\x07",
	} {
		f := newHostTermFilter(false)
		if got, want := string(f.filter([]byte(web+"A"+refused+"B"))), web+"A"+end+"B"; got != want {
			t.Errorf("%s: the window got %q, want %q", name, got, want)
		}
	}
}

// TestHostTermFilterKeepsTheResetShort: the reset puts back what the list lets
// a child set, so no output can make it long, and what one colour's reset does
// not put back is still owed.
func TestHostTermFilterKeepsTheResetShort(t *testing.T) {
	f := newHostTermFilter(false)
	var in strings.Builder
	for i := range 20000 {
		fmt.Fprintf(&in, "\x1b[?%dh\x1b]8;;https://example.invalid/%d\x07", i, i)
	}
	f.filter([]byte(in.String()))
	if got := f.reset(); len(got) > 1024 {
		t.Errorf("the reset is %d bytes long", len(got))
	}
	f = newHostTermFilter(false)
	f.filter([]byte("\x1b]4;1;#ff0000;2;#00ff00\x07\x1b]104;1\x07"))
	if got := string(f.reset()); !strings.Contains(got, "\x1b]104\x07") {
		t.Errorf("putting one colour back cleared the debt for all: %q", got)
	}
	// Progress shown through a wrapping is ended through one.
	f = newHostTermFilter(false)
	f.filter([]byte(tmuxWrap("\x1b]9;4;3\x07")))
	if got := string(f.reset()); !strings.Contains(got, tmuxWrap("\x1b]9;4;0;\x07")) {
		t.Errorf("progress shown through a wrapping is not ended through one: %q", got)
	}
}
