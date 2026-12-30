package scanner

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/testsecret"
)

// keyencoded_test.go — a base64 run is read by the text it decodes to. Every
// marker is assembled from halves at run time and every body is synthetic:
// nothing in this file is, or scans as, a private key.

func toBase64(text string) string { return base64.StdEncoding.EncodeToString([]byte(text)) }

// wrapped cuts s into pieces of width characters.
func wrapped(s string, width int) []string {
	var out []string
	for len(s) > width {
		out, s = append(out, s[:width]), s[width:]
	}
	return append(out, s)
}

// charAt is the base64 character that holds the first bits of byte off.
func charAt(off int) int { return 4*(off/3) + off%3 }

func TestKeyMaterialLineReportsAMarkerAnywhereInDecodedText(t *testing.T) {
	begin, end := keyMarker("BEGIN"), keyMarker("END")
	body := testsecret.Synthetic(2612283000, 64)
	fourDash := "---- END SSH2 ENCRYPTED " + "PRIVATE" + " KEY ----"
	pgp := marker("END", "PGP "+"PRIVATE"+" KEY BLOCK")
	for name, text := range map[string]string{
		"a settings file in JSON": `{"name": "deploy", "retries": 3, "key": "` + begin + `\n` + body + `\n` + end + `\n"}`,
		"words above the opening": "exported for the new machine\nkeep this somewhere safe\n\n" + begin + "\n" + body + "\n",
		"words about a marker":    "the file must open with " + begin + " on its own line",
		"a closing marker alone":  end + "\nand the rest of the notes",
		"a closing marker below":  body + "\n" + end + "\n",
		"a closing marker after":  "the block ends with " + end,
		"a four-dash closing":     "the last line:\n" + fourDash + "\n",
		"a closing in lower case": "the last line:\n" + strings.ToLower(end),
		"a PGP closing":           "the last line:\n" + pgp,
	} {
		for alphabet, run := range map[string]string{
			"standard": toBase64(text),
			"URL-safe": base64.RawURLEncoding.EncodeToString([]byte(text)),
		} {
			// Whatever letters run into the front of it.
			for _, before := range []string{"", "a", "ab", "abc", "dir/", "key: ", "+"} {
				if got := KeyMaterialLine("a value:\n" + before + run + "\nand no more\n"); got != 2 {
					t.Errorf("%s, %s, behind %q: line %d, want 2", name, alphabet, before, got)
				}
			}
		}
	}
}

// A run's decoded text is held a window at a time, and the windows end near
// these bytes: a marker that lies across one is found wherever it starts.
func TestKeyMaterialLineReportsAMarkerAcrossAWindowsEdge(t *testing.T) {
	for _, edge := range []int{4095, 7935, 65535} {
		for n := edge - 60; n <= edge+1; n++ {
			for _, which := range []string{"BEGIN", "END"} {
				text := strings.Repeat("x", n) + keyMarker(which) + " and after"
				if got := KeyMaterialLine(toBase64(text)); got != 1 {
					t.Fatalf("%s after %d bytes: line %d, want 1", which, n, got)
				}
			}
		}
	}
}

// The line named is right however far into a run over many lines the marker
// starts.
func TestKeyMaterialLineGivesTheLineFarIntoARunOverManyLines(t *testing.T) {
	above := strings.Repeat("a line of an export of the day\n", 400)
	for _, which := range []string{"BEGIN", "END"} {
		run := toBase64(above + keyMarker(which) + "\n")
		text := "a value:\n" + strings.Join(wrapped(run, 16), "\n") + "\n"
		if got, want := KeyMaterialLine(text), 2+charAt(len(above))/16; got != want {
			t.Errorf("%s: line %d, want %d", which, got, want)
		}
	}
}

// The reader passes over the two alphabets' last two signs, which holds up while
// no marker's encoding is written with one.
func TestKeyMaterialLineMarkersEncodeInLettersAndDigits(t *testing.T) {
	for _, which := range []string{"BEGIN", "END"} {
		fourDash := "---- " + which + " SSH2 ENCRYPTED " + "PRIVATE" + " KEY ----"
		markers := []string{fourDash, marker(which, "PGP "+"PRIVATE"+" KEY BLOCK")}
		for _, kind := range encodedKinds {
			markers = append(markers, marker(which, kind+"PRIVATE"+" KEY"))
		}
		for _, m := range markers {
			for _, m := range []string{m, strings.ToLower(m)} {
				// Every place in a group, and the bytes on either side of it.
				for _, around := range []string{"\x00", "\xff", "~", "?"} {
					for off := 1; off <= 3; off++ {
						run := toBase64(strings.Repeat(around, off) + m + strings.Repeat(around, 3))
						span := run[charAt(off) : charAt(off+len(m)-1)+2]
						if strings.ContainsAny(span, "+/") {
							t.Errorf("a marker's encoding holds a sign: %q at %d", which, off)
						}
					}
				}
			}
		}
	}
}

// quotedPieces is run cut into pieces of width characters, each in quotes.
func quotedPieces(run string, width int) []string {
	out := wrapped(run, width)
	for i := range out {
		out[i] = `"` + out[i] + `"`
	}
	return out
}

// Pieces joined as source strings are: what joins them is no part of the marker,
// whatever stands before the first.
func TestKeyMaterialLineReportsAMarkerInARunOfJoinedStrings(t *testing.T) {
	run, at := brokenText()
	if !strings.Contains(run, "+") || !strings.Contains(run, "/") {
		t.Fatal("the fixture's run holds no sign of its own")
	}
	for _, width := range []int{5, 10, 12, 19, 36} {
		pieces := quotedPieces(run, width)
		over := 2 + at/width
		for name, c := range map[string]struct {
			value string
			want  int
		}{
			"a sign ending each line":   {"const k = " + strings.Join(pieces, " +\n  "), over},
			"a sign opening each line":  {"k := " + strings.Join(pieces, "\n    + "), over},
			"a comment after each sign": {"const k = " + strings.Join(pieces, " + // a part\n\t"), over},
			"on one line":               {"const k = " + strings.Join(pieces, " + "), 2},
			"on one line, no gaps":      {"k=" + strings.Join(pieces, "+"), 2},
		} {
			if got := KeyMaterialLine("a value:\n" + c.value + "\n"); got != c.want {
				t.Errorf("%s, %d wide: line %d, want %d", name, width, got, c.want)
			}
		}
	}
}

// The marker lies across the first two pieces, and code stands before the first.
func TestKeyMaterialLineReportsAMarkerAcrossTheFirstJoin(t *testing.T) {
	run := toBase64(keyMarker("BEGIN") + "\n" + testsecret.Synthetic(2612283400, 64) + "\n")
	for _, width := range []int{5, 10, 19, 31} {
		pieces := quotedPieces(run, width)
		for name, value := range map[string]string{
			"over lines":  "const k = " + strings.Join(pieces, " +\n  "),
			"on one line": "const k = " + strings.Join(pieces, " + "),
		} {
			if got := KeyMaterialLine("a value:\n" + value + "\n"); got != 2 {
				t.Errorf("%s, %d wide: line %d, want 2", name, width, got)
			}
		}
	}
}

// Elements with a comment behind them, and commented lines of two elements.
func TestKeyMaterialLineReportsAMarkerInElementsAmongComments(t *testing.T) {
	run, at := brokenText()
	for _, width := range []int{5, 10, 12, 19} {
		pieces := quotedPieces(run, width)
		var pairs []string
		for i := 0; i < len(pieces); i += 2 {
			pairs = append(pairs, strings.Join(pieces[i:min(i+2, len(pieces))], ", ")+",")
		}
		one, two := 2+at/width, 2+at/width/2
		for name, c := range map[string]struct {
			lines         []string
			before, after string
			want          int
		}{
			"a comment behind, no indent":   {pieces, "", ", // one", one},
			"a hash comment behind":         {pieces, "", ", # one", one},
			"indented with a comment":       {pieces, "    ", ", // one", one},
			"a log line with a comment":     {pieces, "2026-12-28T10:11:12Z INFO ", ", // one", one},
			"two behind slashes":            {pairs, "// ", "", two},
			"two behind hashes":             {pairs, "# ", "", two},
			"two behind indented hashes":    {pairs, "\t# ", "", two},
			"two behind semicolons":         {pairs, ";; ", "", two},
			"two commented in a diff":       {pairs, "+# ", "", two},
			"two numbered":                  {pairs, "  41 | ", "", two},
			"two with a comment behind":     {pairs, "", " // some of it", two},
			"two commented, each commented": {pairs, "# ", " # some of it", two},
			"two in a markup comment":       {pairs, "<!-- ", " -->", two},
			"two in a block comment":        {pairs, "/* ", " */", two},
		} {
			lines := append([]string(nil), c.lines...)
			for i := range lines {
				lines[i] = c.before + lines[i] + c.after
			}
			if got := KeyMaterialLine("a value:\n" + strings.Join(lines, "\n") + "\n"); got != c.want {
				t.Errorf("%s, %d wide: line %d, want %d", name, width, got, c.want)
			}
		}
	}
}

// brokenText is a text with words above its marker, and where the marker's
// first character stands in the text's base64.
func brokenText() (run string, at int) {
	above := "an export of the day ~~~???>>>\nfor the new machine\n"
	return toBase64(above + keyMarker("BEGIN") + "\n" + testsecret.Synthetic(2612283100, 64) + "\n"), charAt(len(above))
}

func TestKeyMaterialLineReportsAMarkerInARunBrokenOverLines(t *testing.T) {
	run, at := brokenText()
	urlSafe := strings.NewReplacer("+", "-", "/", "_", "=", "").Replace(run)
	if urlSafe == strings.TrimRight(run, "=") {
		t.Fatal("the URL-safe fixture holds neither of that alphabet's signs")
	}
	// Every width puts the breaks elsewhere in the marker's characters.
	for _, width := range []int{5, 10, 12, 19, 36} {
		want := 2 + at/width
		for name, frame := range map[string]struct{ before, after string }{
			"as it stands":            {"", ""},
			"indented":                {"\t    ", ""},
			"quoted":                  {"> > ", ""},
			"added in a diff":         {"+", ""},
			"removed in a diff":       {"-", ""},
			"context in a diff":       {" ", ""},
			"behind slashes":          {"// ", ""},
			"behind slashes, no gap":  {"//", ""},
			"added behind slashes":    {"+//", ""},
			"behind hashes":           {"# ", ""},
			"behind stars":            {" * ", ""},
			"behind dashes":           {"-- ", ""},
			"behind semicolons":       {";; ", ""},
			"log lines":               {"2026-12-28T10:11:12Z INFO ", ""},
			"bracketed log lines":     {"[main] [WARN] ", ""},
			"a box's side":            {"│ ", ""},
			"array elements":          {`  "`, `",`},
			"joined strings":          {`  "`, `\n" +`},
			"joined strings, no gap":  {`  "`, `"+`},
			"one element per line":    {"<d>", "</d>"},
			"before trailing comment": {"", "  // part two"},
			"markup comments":         {"<!-- ", " -->"},
			"windows line ends":       {"", "\r"},
		} {
			for alphabet, encoded := range map[string]string{"standard": run, "URL-safe": urlSafe} {
				lines := wrapped(encoded, width)
				for i := range lines {
					lines[i] = frame.before + lines[i] + frame.after
				}
				if got := KeyMaterialLine("a value:\n" + strings.Join(lines, "\n") + "\n"); got != want {
					t.Errorf("%s, %s, %d wide: line %d, want %d", name, alphabet, width, got, want)
				}
			}
		}
		numbered := wrapped(run, width)
		for i := range numbered {
			numbered[i] = fmt.Sprintf("  %d | %s", 40+i, numbered[i])
		}
		if got := KeyMaterialLine("a value:\n" + strings.Join(numbered, "\n")); got != want {
			t.Errorf("numbered, %d wide: line %d, want %d", width, got, want)
		}
		first := wrapped(run, width)
		first[0] = `{"export": "` + first[0]
		first[len(first)-1] += `"}`
		if got := KeyMaterialLine("a value:\n" + strings.Join(first, "\n")); got != want {
			t.Errorf("inside a value's quotes, %d wide: line %d, want %d", width, got, want)
		}
	}
}

func TestKeyMaterialLineReportsAMarkerInARunWithWrittenLineEnds(t *testing.T) {
	run, _ := brokenText()
	for _, width := range []int{5, 12, 19, 64} {
		for name, br := range map[string]string{
			"a written line feed":      `\n`,
			"written twice over":       `\\n`,
			"a written return as well": `\r\n`,
			"a unicode escape":         `\u000a`,
			"a percent escape":         "%0A",
			"a percent pair":           "%0D%0A",
			"a break element":          "<br>",
			"a closed break element":   "<br />",
			"a newline entity":         "&#10;",
			"a hexadecimal entity":     "&#x0A;",
			"a blank":                  " ",
			"array elements":           `", "`,
			"escaped array elements":   `\", \"`,
		} {
			line := `"data": "` + strings.Join(wrapped(run, width), br) + `"`
			if got := KeyMaterialLine("a value:\n" + line + "\n"); got != 2 {
				t.Errorf("%s, %d wide: line %d, want 2", name, width, got)
			}
		}
	}
}

// The lowest line is given: where the marker's characters start, not where the
// run does, whichever rule finds the lowest.
func TestKeyMaterialLineGivesTheLineAnEncodedMarkerStartsOn(t *testing.T) {
	run, at := brokenText()
	lines := wrapped(run, 16)
	b := madeUpBody(2)
	for name, c := range map[string]struct {
		text string
		want int
	}{
		"a pair below it":  {joinLines(lines, []string{"a note."}, b), 1 + at/16},
		"a pair above it":  {joinLines(b, []string{"a note."}, lines), 1},
		"two such exports": {joinLines(lines, []string{"a note."}, lines), 1 + at/16},
	} {
		if got := KeyMaterialLine(c.text); got != c.want {
			t.Errorf("%s: line %d, want %d", name, got, c.want)
		}
	}
}

// A comment sign that is no trailing comment's: behind a log prefix, or behind
// code on the line of the first piece.
func TestKeyMaterialLineReportsAMarkerBehindALaterCommentSign(t *testing.T) {
	run := toBase64(keyMarker("BEGIN") + "\n" + testsecret.Synthetic(2612283500, 64) + "\n")
	for _, width := range []int{5, 10, 19} {
		for form, pieces := range map[string][]string{"bare": wrapped(run, width), "quoted": quotedPieces(run, width)} {
			for name, c := range map[string]struct{ first, rest string }{
				"behind a bracketed field": {"[main] # ", "[main] # "},
				"behind a level":           {"2026-12-28T10:11:12Z INFO // ", "2026-12-28T10:11:12Z INFO // "},
				"behind a time":            {"10:11:12 # ", "10:11:12 # "},
				"behind code":              {"x = load()  # ", "# "},
				"behind code and slashes":  {"x := load() // ", "// "},
				"behind code, every line":  {"a = 1  # ", "b = 2  # "},
				"behind two comment signs": {"[main] # // ", "[main] # // "},
				"a sign before the prefix": {"# [main] # ", "# [main] # "},
				"behind a sign and a star": {"[main] # * ", "[main] # * "},
				"behind code, in a diff":   {"+x = load()  # ", "+# "},
			} {
				lines := make([]string, len(pieces))
				for i, p := range pieces {
					lines[i] = c.rest + p
				}
				lines[0] = c.first + pieces[0]
				if got := KeyMaterialLine("a value:\n" + strings.Join(lines, "\n") + "\n"); got != 2 {
					t.Errorf("%s, %s, %d wide: line %d, want 2", name, form, width, got)
				}
			}
		}
	}
}

// A sign passed over among a run's first characters leaves the marker's first
// byte in a group of four that would begin before the run does.
func TestKeyMaterialLineReportsAMarkerBehindSignsAtTheHeadOfARun(t *testing.T) {
	for name, before := range map[string]string{
		"the second byte, one sign":   "\xfb",
		"the third byte, one sign":    "\x03\xe8",
		"the third byte, two signs":   "\xfb\xef",
		"the third byte, two slashes": "\xff\xf0",
		"a later group, second byte":  "\xfb\xef\xbe\xfb",
		"a later group, third byte":   "\xfb\xef\xbe\xfb\xef",
	} {
		text := before + keyMarker("BEGIN") + "\n" + testsecret.Synthetic(2612283600, 64) + "\n"
		at := charAt(len(before))
		std := toBase64(text)
		if signs := strings.Count(std[:at], "+") + strings.Count(std[:at], "/"); signs <= 4*(len(before)/3) {
			t.Fatalf("%s: %d signs before the marker, too few to lose its first byte", name, signs)
		}
		for alphabet, run := range map[string]string{
			"standard": std,
			"URL-safe": base64.RawURLEncoding.EncodeToString([]byte(text)),
		} {
			if got := KeyMaterialLine("a value:\n" + run + "\n"); got != 2 {
				t.Errorf("%s, %s: line %d, want 2", name, alphabet, got)
			}
			broken := "a value:\n" + strings.Join(wrapped(run, 3), "\n") + "\n"
			if got, want := KeyMaterialLine(broken), 2+at/3; got != want {
				t.Errorf("%s, %s, broken over lines: line %d, want %d", name, alphabet, got, want)
			}
		}
	}
}

func TestKeyMaterialLinePassesEncodedTextWithoutAMarker(t *testing.T) {
	cert := blockText("CERTIFICATE", 2612283200)
	for name, text := range map[string]string{
		"a chain of certificates": cert + cert + cert,
		"a public key":            blockText("PUBLIC KEY", 2612283201),
		"words about keys":        strings.Repeat("the private key is kept elsewhere, ---- not here ----\n", 400),
		"a marker without dashes": "BEGIN " + "PRIVATE" + " KEY and END " + "PRIVATE" + " KEY",
		"a public key's closing":  marker("END", "RSA PUBLIC KEY"),
	} {
		run := toBase64(text)
		for how, value := range map[string]string{
			"on one line":         run,
			"broken over lines":   strings.Join(wrapped(run, 36), "\n"),
			"in a diff":           "+" + strings.Join(wrapped(run, 36), "\n+"),
			"with written breaks": strings.Join(wrapped(run, 36), `\n`),
		} {
			if got := KeyMaterialLine("a value:\n" + value + "\n"); got != 0 {
				t.Errorf("%s, %s: line %d, want none", name, how, got)
			}
		}
	}
}
