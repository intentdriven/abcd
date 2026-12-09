package drivekeys_test

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
)

// t0 is the fixture clock's start.
var t0 = time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)

// newReader is the reader as the drive builds it: ask's byte decoder under
// the drive's key reader.
func newReader() *drivekeys.Reader { return drivekeys.NewReader(ask.NewKeyStream()) }

// keysOf feeds b in one read and, when the reader then waits, lets the wait
// run out, returning every key name the bytes came to.
func keysOf(b string) []string {
	r := newReader()
	got := r.Feed([]byte(b), t0).Keys
	if at, ok := r.Deadline(); ok {
		got = append(got, r.Expire(at).Keys...)
	}
	return got
}

// TestEveryKeyNameComesFromItsBytes holds the vocabulary the views take: every
// name is produced from the bytes a terminal sends for it, in the plain form
// and in the keyboard protocol's form, Ctrl-C included. C-i, C-j and C-m have
// no plain form of their own (the terminal sends TAB and RET for them), so only
// the protocol form names them. C-x is the stop chord's prefix and shows as
// the reader's Prefix.
func TestEveryKeyNameComesFromItsBytes(t *testing.T) {
	type forms struct{ plain, protocol []string }
	want := map[string]forms{
		"RET":   {[]string{"\r", "\n"}, []string{"\x1b[13u"}},
		"TAB":   {[]string{"\t"}, []string{"\x1b[9u"}},
		"ESC":   {[]string{"\x1b"}, []string{"\x1b[27u", "\x1b[27;5u"}},
		"DEL":   {[]string{"\x7f"}, []string{"\x1b[127u"}},
		"up":    {[]string{"\x1b[A", "\x1bOA"}, []string{"\x1b[A"}},
		"down":  {[]string{"\x1b[B", "\x1bOB"}, []string{"\x1b[B"}},
		"right": {[]string{"\x1b[C", "\x1bOC"}, []string{"\x1b[C"}},
		"left":  {[]string{"\x1b[D", "\x1bOD"}, []string{"\x1b[D"}},
		"home":  {[]string{"\x1b[H", "\x1bOH", "\x1b[1~", "\x1b[7~"}, []string{"\x1b[H"}},
		"end":   {[]string{"\x1b[F", "\x1bOF", "\x1b[4~", "\x1b[8~"}, []string{"\x1b[F"}},
		"pgup":  {[]string{"\x1b[5~"}, []string{"\x1b[5~"}},
		"pgdn":  {[]string{"\x1b[6~"}, []string{"\x1b[6~"}},
		"M-<":   {[]string{"\x1b<"}, []string{"\x1b[44;4u", "\x1b[60;3u", "\x1b[44:60;4u"}},
		"M->":   {[]string{"\x1b>"}, []string{"\x1b[46;4u", "\x1b[62;3u"}},
		"M-v":   {[]string{"\x1bv"}, []string{"\x1b[118;3u"}},
		"M-w":   {[]string{"\x1bw"}, []string{"\x1b[119;3u", "\x1b[119;35u"}},
		"q":     {[]string{"q"}, []string{"\x1b[113u"}},
		"?":     {[]string{"?"}, []string{"\x1b[47;2u"}},
		"é":     {[]string{"é"}, []string{"\x1b[233u"}},
		" ":     {[]string{" "}, []string{"\x1b[32u"}},
	}
	for c := 'a'; c <= 'z'; c++ {
		name := "C-" + string(c)
		f := forms{protocol: []string{"\x1b[" + strconv.Itoa(int(c)) + ";5u", "\x1b[" + strconv.Itoa(int(c)) + ";69u"}}
		if c == 'h' {
			f.protocol = append(f.protocol, "\x1b[8u") // the protocol's code for the byte 0x08
		}
		if c != 'i' && c != 'j' && c != 'm' {
			f.plain = []string{string(rune(c - 'a' + 1))}
		}
		want[name] = f
	}
	for name, f := range want {
		for _, b := range append(append([]string(nil), f.plain...), f.protocol...) {
			if name == "C-x" {
				// C-x opens the stop chord: the reader holds it and the key bar
				// shows it, and only the key after it decides what it was.
				r := newReader()
				if got := r.Feed([]byte(b), t0); len(got.Keys) != 0 || r.Prefix() != "C-x-" {
					t.Errorf("%q came to %q with prefix %q, want the C-x prefix", b, got.Keys, r.Prefix())
				}
				continue
			}
			if got := keysOf(b); !slices.Equal(got, []string{name}) {
				t.Errorf("%q came to %q, want %q", b, got, name)
			}
		}
	}
	for _, name := range vocabulary() {
		if name == drivekeys.StopChord {
			continue
		}
		if _, ok := want[name]; !ok {
			t.Errorf("the vocabulary names %q, which this test produces from no bytes", name)
		}
	}
}

// TestNameKeepsToTheVocabulary: a key outside the vocabulary has no name, so
// a view never sees it: a modified arrow, Meta on a key the views do not take,
// Ctrl on a key that is not a letter, a character that is not printable.
func TestNameKeepsToTheVocabulary(t *testing.T) {
	none := []drivekeys.Key{
		{Kind: drivekeys.Up, Mod: drivekeys.ModCtrl},
		{Kind: drivekeys.Char, Rune: 'x', Mod: drivekeys.ModMeta},
		{Kind: drivekeys.Char, Rune: 'q', Mod: drivekeys.ModCtrl},
		{Kind: drivekeys.Ctrl, Rune: '1'},
		{Kind: drivekeys.Ctrl, Rune: 'a', Mod: drivekeys.ModMeta},
		{Kind: drivekeys.Char, Rune: '‮'},
		{Kind: drivekeys.Char, Rune: '​'},
		{Kind: drivekeys.Char, Rune: '\x07'},
		{Kind: drivekeys.Enter, Mod: drivekeys.ModShift},
		{Kind: drivekeys.PasteStart},
		{},
	}
	for _, k := range none {
		if name, ok := drivekeys.Name(k); ok {
			t.Errorf("%+v is named %q, want no name", k, name)
		}
	}
	for _, name := range vocabulary() {
		if !known(name) {
			t.Errorf("the vocabulary's %q is not Known", name)
		}
	}
	for _, name := range []string{"q", "é", " "} {
		if !known(name) {
			t.Errorf("the printable %q is not Known", name)
		}
	}
	for _, name := range []string{"", "M-x", "C-1", "S-TAB", "‮", "ab", "\x1b"} {
		if known(name) {
			t.Errorf("%q is Known, want it outside the vocabulary", name)
		}
	}
}

// TestTheKeyPackageImportsNothingOfTheDriveOrTheInterviews holds the layering:
// drivekeys is the shared piece, so its own files import the standard library
// alone, nothing of ask, the drive, the loop or the cli, and ask can adopt it
// without a cycle.
func TestTheKeyPackageImportsNothingOfTheDriveOrTheInterviews(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	read := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		read++
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			if first, _, _ := strings.Cut(path, "/"); strings.Contains(first, ".") {
				t.Errorf("%s imports %s; drivekeys imports the standard library alone", name, path)
			}
		}
	}
	if read < 2 {
		t.Fatalf("read %d of the package's files, want names.go and reader.go at least", read)
	}
}

// vocabulary is every name in the vocabulary but the printable characters, and the
// stop chord, in a fixed order: for a test that presses every key.
func vocabulary() []string {
	out := make([]string, 0, 44)
	for c := 'a'; c <= 'z'; c++ {
		out = append(out, "C-"+string(c))
	}
	out = append(out, "M-<", "M->", "M-v", "M-w", drivekeys.RET, drivekeys.TAB, drivekeys.ESC, drivekeys.DEL,
		"up", "down", "left", "right", "home", "end", "pgup", "pgdn", drivekeys.StopChord)
	return out
}

// known reports whether name is in the vocabulary: one of vocabulary, or a single
// printable character.
func known(name string) bool {
	if r, n := utf8.DecodeRuneInString(name); n == len(name) && n > 0 && r != utf8.RuneError {
		return unicode.IsPrint(r)
	}
	if c, ok := strings.CutPrefix(name, "C-"); ok && len(c) == 1 && c[0] >= 'a' && c[0] <= 'z' {
		return true
	}
	for _, n := range vocabulary() {
		if n == name {
			return true
		}
	}
	return false
}
