package scanner

import (
	"slices"
	"strings"
	"testing"
)

// pem_reach_test.go — how far a private key block reaches past the pattern's
// own match and the run of body lines: to the END line over other lines, and
// to the END marker on the marker's own line. Markers are assembled
// from halves at run time and every body is a repeated pattern, so nothing in
// this file is, or scans as, a private key.

// pemLabelled is the two markers of a block with the given label before
// "PRIVATE KEY".
func pemLabelled(label string) (begin, end string) {
	mark := "PRIVATE" + " KEY-----"
	return "-----BEGIN " + label + mark, "-----END " + label + mark
}

func assertGone(t *testing.T, out string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if strings.Contains(out, part) {
			t.Errorf("%q survived:\n%s", part, out)
		}
	}
}

// writtenBreaks are the line breaks a key written into one line may carry.
var writtenBreaks = map[string]string{
	"escaped newline": `\n`, "escaped return and newline": `\r\n`, "escaped return": `\r`,
	"twice escaped": `\\n`, "break element": `<br>`, "character reference": `&#10;`,
}

// Every usual form of a key is masked, the text around it kept.
func TestPEMUsualKeyForms(t *testing.T) {
	_, _, wide, other, short := pemKeyFixture()
	framed := func(label, prefix, suffix string, middle ...string) []string {
		begin, end := pemLabelled(label)
		lines := append(append([]string{begin}, middle...), end)
		for i := range lines {
			lines[i] = prefix + lines[i] + suffix
		}
		return lines
	}
	begin, end := pemLabelled("RSA ")
	forms := map[string][]string{
		"PKCS#1":  framed("RSA ", "", "", wide, other, short),
		"PKCS#8":  framed("", "", "", wide, other, short),
		"EC":      framed("EC ", "", "", wide, short),
		"OpenSSH": framed("OPENSSH ", "", "", wide+"Qq7Zqq", other+"Rr3+rr", short),
		"encrypted with headers": framed("RSA ", "", "", "Proc-Type: 4,ENCRYPTED",
			"DEK-Info: AES-128-CBC,0123456789ABCDEF0123456789ABCDEF", "", wide, other, short),
		"carriage returns": framed("RSA ", "", "\r", wide, other, short),
		"indented":         framed("RSA ", "        ", "", wide, other, short),
		"quoted":           framed("RSA ", "> ", "", wide, other, short),
		"added in a diff":  framed("RSA ", "+", "", wide, other, short),
		"a Go literal":     {"const k = `" + begin, wide, other, short, end + "`"},
		"a Go concatenation": {`const k = "` + begin + `\n" +`, "\t\"" + wide + `\n" +`,
			"\t\"" + other + `\n" +`, "\t\"" + short + `\n" +`, "\t\"" + end + `\n"`},
		"a Python literal": {`K = """` + begin, wide, other, short, end + `"""`},
		"two in a row":     append(framed("RSA ", "", "", wide, short), framed("EC ", "", "", other, short)...),
		"a note in a closed block": {begin, "# exported for the fixture", wide, "a note in plain words",
			other, "", short, end},
		"a note in a diff":       {"+" + begin, "+" + wide, "@@ -1 +1 @@ a note", "+" + other, "+" + end},
		"a note in a quote":      {"> " + begin, "> a note", "> " + wide, "> " + end},
		"a note, a full line":    {begin, "a note in plain words", wide, end},
		"a note, then a literal": {`const k = "` + begin + `\n" +`, "// a note", "\t\"" + wide + `\n" +`, "\t\"" + end + `\n"`},
	}
	for name, lines := range forms {
		t.Run(name, func(t *testing.T) {
			out := redactKeys("before the key\n" + strings.Join(lines, "\n") + "\nafter the key")
			assertGone(t, out, wide, other, short, "a note", "END ")
			if !strings.HasPrefix(out, "before the key\n") || !strings.HasSuffix(out, "\nafter the key") {
				t.Errorf("the text around the key was disturbed:\n%s", out)
			}
		})
	}
	for name, br := range writtenBreaks {
		for place, parts := range map[string][]string{
			"one line":         {begin, wide, other, short, end},
			"one line, a note": {begin, "# a note", wide, "a note", other, short, end},
		} {
			t.Run(place+", "+name, func(t *testing.T) {
				head, tail := `const k = "`, `"; rotate()`
				out := redactKeys(head + strings.Join(parts, br) + tail)
				assertGone(t, out, wide, other, short, "a note", "END ")
				if !strings.HasPrefix(out, head) || !strings.HasSuffix(out, tail) {
					t.Errorf("the text around the key was disturbed: %q", out)
				}
			})
		}
	}
}

// Body lines standing right under a marker are masked whatever else the
// marker's line holds, an END marker and other text included.
func TestPEMNothingLessThanTheRunOfBodyLines(t *testing.T) {
	_, _, wide, other, _ := pemKeyFixture()
	begin, end := pemLabelled("RSA ")
	// A path and a name that each hold a run as a key body does.
	path := "src/Keys/Testdata0/Server9PrivateKeyFixtureForTheLoader.pem"
	name := "bodyOfTheServerPrivateKeyUsedByTest1Fixture"
	heads := map[string]string{
		"both markers and a path":  "see " + begin + " in " + path + " " + end,
		"a body variable":          `s := "` + begin + `\n" + body + "\n` + end + `\n"`,
		"a long body variable":     `s := "` + begin + `\n" + ` + name + ` + "\n` + end + `\n"`,
		"a name joined between":    `s := "` + begin + `" + ` + name + ` + "` + end + `"`,
		"two sed expressions":      `sed -e 's/` + begin + `\n//' -e 's/\n` + end + `//'`,
		"a sed with a long path":   `sed -e 's/` + begin + `\n//' ` + path + ` -e 's/\n` + end + `//'`,
		"dots between the markers": "A key reads " + begin + `\n...\n` + end + ":",
		"a marker alone":           begin,
		"a marker in a comment":    "# " + begin,
		"a marker and a full run":  begin + " " + name,
		"a named marker":           "here is the key " + begin,
	}
	for label, head := range heads {
		t.Run(label, func(t *testing.T) {
			out := redactKeys(head + "\n" + wide + "\n" + other + "\nand a line after it.")
			assertGone(t, out, wide, other)
			if !strings.HasSuffix(out, "\nand a line after it.") {
				t.Errorf("the line after the body was disturbed:\n%s", out)
			}
		})
	}
}

// Layouts that mix keys written into one line, comments and further headers
// into one another. Each run listed has to be masked.
func TestPEMNothingLessOnOverlappingForms(t *testing.T) {
	begin, end, wide, other, short := pemKeyFixture()
	mark := "PRIVATE" + " KEY ----"
	ssh2Begin, ssh2End := "---- BEGIN SSH2 ENCRYPTED "+mark, "---- END SSH2 ENCRYPTED "+mark
	written := func(br string, lines ...string) string {
		return `"key": "` + ssh2Begin + br + `Comment: "a fixture key"` + br + strings.Join(lines, br) + br + ssh2End + `"`
	}
	log := "2026-01-02T10:00:00Z INFO "
	cases := map[string]struct{ lines, gone []string }{
		"a comment naming the opening inside a cut key": {
			lines: []string{"    " + begin, "    " + wide, "    # see " + begin + " above", "    " + other},
			gone:  []string{wide, other},
		},
		"a key in one line under a cut one, written backslashes": {
			lines: []string{"> " + begin, "> " + wide, "", written(`\\n`, other, "// done")},
			gone:  []string{wide, other},
		},
		"a key in one line under a cut one, entities": {
			lines: []string{begin, wide, "", written("&#10;", other)},
			gone:  []string{wide, other},
		},
		"a key in one line under a numbered one, HTML breaks": {
			lines: []string{"     1\t" + begin, "     2\t" + wide, "", "the key is " + written("<br>", other)},
			gone:  []string{wide, other},
		},
		"a body joined to the next text's line": {
			lines: []string{" " + begin, " " + wide + written("&#10;", other)},
			gone:  []string{wide, other},
		},
		"a last line under a note naming the opening": {
			lines: []string{begin, wide, "the format is " + begin, short,
				"the key is " + begin + `\n` + other + `\n` + end + `",`},
			gone: []string{wide, short, other},
		},
		// Listed: the runs that belong to the first marker's block.
		"a body running into a header with key text before its marker": {
			lines: []string{log + begin, log + wide, log + "a note in plain words",
				log + other + "     1\t" + begin, "     2\t" + wide, "     3\t" + end},
			gone: []string{wide},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			out := redactKeys("before the key\n" + strings.Join(c.lines, "\n"))
			assertGone(t, out, c.gone...)
			if !strings.HasPrefix(out, "before the key\n") {
				t.Errorf("the text above the block was disturbed:\n%s", out)
			}
		})
	}
}

// Ordinary text around a marker that is only named stays as it was.
func TestPEMOrdinaryTextStays(t *testing.T) {
	_, _, wide, other, _ := pemKeyFixture()
	begin, end := pemLabelled("RSA ")
	goSum := "example.com/mod v1.2.3 h1:" + strings.Repeat("Ab3+", 10) + "Ab3="
	sshKey := "ssh-ed25519 AAAA" + strings.Repeat("C3Nz", 16)
	hash := strings.Repeat("ab12", 16)
	prose := slices.Repeat([]string{"An ordinary sentence of the document."}, 30)
	named := "The first line of such a file is " + begin
	// The first line of each case names a marker and may be rewritten; every
	// line after it that holds none of the key stays.
	cases := map[string][]string{
		"a mention far above a key": slices.Concat([]string{named}, prose, []string{begin, wide, end}, prose),
		"a go.sum line":             {named, "A note.", goSum, "and the last line of it is " + end, "Done."},
		"a long hash":               {named, "A note.", hash, "and the last line of it is " + end, "Done."},
		"a public key":              {named, "A note.", sshKey, "and the last line of it is " + end, "Done."},
		"a go.sum line, END first":  {named, "A note.", goSum, end, "Done."},
		"a long hash, END first":    {named, "A note.", hash, end, "Done."},
		"a public key, END first":   {named, "A note.", sshKey, end, "Done."},
		"a run among words":         {named, "A note.", "the run " + wide + " is quoted here", end, "Done."},
		"a run past another marker": {named, "A note.", wide, "-----BEGIN " + "CERTIFICATE-----", end, "Done."},
		"words, then a public key":  {named, "a line of words", sshKey, "Done."},
		"words, then a go.sum line": {named, "a line of words", goSum, "Done."},
		"a record of a transcript":  {named, `{"text":"a note"}`, other, end, `{"text":"done"}`},
	}
	for label, lines := range cases {
		t.Run(label, func(t *testing.T) {
			out := redactKeys(strings.Join(lines, "\n"))
			for i, line := range lines {
				if i > 0 && line != begin && line != wide && line != end && !strings.Contains(out, line) {
					t.Errorf("line %d, %q, was taken:\n%s", i+1, line, out)
				}
			}
			if label == "a mention far above a key" {
				assertGone(t, out, wide)
			} else if got := strings.Count(out, "\n"); got != len(lines)-1 {
				t.Errorf("%d lines of %d remain:\n%s", got+1, len(lines), out)
			}
		})
	}
	t.Run("an END line past the bound", func(t *testing.T) {
		lines := slices.Concat([]string{begin, "a note", wide}, slices.Repeat([]string{""}, maxPEMBodyLines), []string{end})
		out := redactKeys(strings.Join(lines, "\n"))
		if !strings.Contains(out, "a note\n"+wide) || !strings.HasSuffix(out, "\n"+end) {
			t.Errorf("a block reached past the bound:\n%.200s", out)
		}
	})
	t.Run("one line, no run between", func(t *testing.T) {
		line := "A key opens " + begin + " with a line and closes " + end + "."
		if got := redactKeys(line); !strings.HasSuffix(got, " with a line and closes "+end+".") {
			t.Errorf("the sentence was taken: %q", got)
		}
	})
}
