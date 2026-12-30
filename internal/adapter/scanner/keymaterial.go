package scanner

import (
	"regexp"
	"strings"
	"unicode"
)

// keymaterial.go — the line at which a text holds what looks like part of a
// private key, for a caller that sends nothing from such a text
// (capture.TextRedactor.Secrets). It gives a line and nothing else: no finding,
// count or redaction comes of it.
//
// Beside the BEGIN marker the bundled pattern reports, these look like part of
// a key:
//
//   - a base64 run that decodes to the opening of a private key, anywhere on a
//     line (keyopening.go);
//   - a base64 run whose decoded text holds the opening or closing marker of a
//     private key, the run on one line or broken over several (keyencoded.go);
//   - the END marker of a private key with key material above it, on an earlier
//     line or earlier on its own, whatever lines stand between them;
//   - two or more lines in a row that hold key material;
//   - a full line of key material with a shorter line of the same alphabet, one
//     that holds a letter, directly under it.
//
// The lines of the last two stand each in a frame pem.go knows, or behind a
// comment sign, and a comment that holds other text with the run is not one of
// them. Key material is long base64 data that does not read as words. A path or
// a long identifier is judged by that: it is none where words make up more than
// half of it. A hexadecimal digest and a list of words are none either
// (keyMaterialAt). Nor, but for the two rules of base64 runs, are the lines of a
// whole block whose markers name a kind that is no private key
// (pemPublicKindRe): BEGIN and END of one kind with only body-shaped lines
// between them, the BEGIN marker alone on its line or directly behind the quote
// that opens a string in source code. A kind not named there, and a block not
// whole, leave its lines to be read like any others.

const (
	// keyComments is the comment signs of more than one byte: "//", "///",
	// "//!", "/*" and "<!--" ("--" is in pemGutter already, and "/**" is "/*"
	// and "*").
	keyComments = `//[/!]?|/\*|<!--`
	// keyGutter is pemGutter with every comment sign among it.
	keyGutter = `[\s\d+\-|>:"'` + "`" + `│(#*;%!]|` + keyComments
	// keyFrame is what follows the gutter before a line's content: a comment sign
	// may stand behind a log prefix too.
	keyFrame     = pemPrefix + `(?:[\s"'` + "`" + `(#*;%!]|` + keyComments + `)*` + pemOpenTag
	keyFrameHead = `^(?:` + keyGutter + `)*` + keyFrame
	// keyClosers is what closes a comment behind a line's content.
	keyClosers = `\*/|-->`
	// keyLineTail is pemFrameTail with keyClosers; its group is the trailing
	// comment.
	keyLineTail = pemEndTag + pemTrailer + `(?:(?:` + keyClosers + `)` + pemTrailer + `)?(\s+(?:#|//).*)?$`
	// keyAfterMarker is what may follow a marker on its line: pemTrailer with
	// keyClosers and the backtick and brackets that close a string or a list in
	// source code.
	keyAfterMarker = `(?:\\[nr]|` + keyClosers + `|[\s"'` + "`" + `,;\\+&.|(){}\[\]>])*`
	keyBeginTail   = pemEndTag + keyAfterMarker + pemComment + `$`
	// keyEndTail takes any code behind the quote that closes a string, too: the
	// block's lines are above it.
	keyEndTail = pemEndTag + keyAfterMarker + `(?:["'` + "`" + `].*)?` + pemComment + `$`
	// keyFullWidth is the width a key body is wrapped at, or the least of them.
	keyFullWidth = 64
)

var (
	// keyBodyLineRe is pemBodyLineRe in the frame above.
	keyBodyLineRe = regexp.MustCompile(keyFrameHead + `(?:[A-Za-z0-9+/=]+|` + pemArmourTags + `.*)?` + keyLineTail)
	// keyShortLineRe takes the base64 run of a line that holds one and nothing
	// else. Its gutter takes as little as it can, so the run is read whole.
	keyShortLineRe = regexp.MustCompile(`^(?:` + keyGutter + `)*?` + keyFrame + `([A-Za-z0-9+/=]{4,})` + keyLineTail)
	// keyMergeMarkerRe is a merge's marker that a gutter would read as quoting.
	keyMergeMarkerRe = regexp.MustCompile(`^[ +\-]{0,2}(?:>{7}|\|{7})(?:\s|$)`)
	// keyBeginLineRe is the opening marker of a block of any kind, in the frame
	// or directly behind a quote; keyEndLineRe is its closing marker. Group 1 is
	// the five-dash form's kind, group 2 the four-dash form's.
	keyBeginLineRe = regexp.MustCompile(`(?:` + keyFrameHead + `|^.*["'` + "`" + `])` +
		`(?i:-----BEGIN ([A-Z0-9 ]+)-----|---- BEGIN ([A-Z0-9 ]+) ----)` + keyBeginTail)
	keyEndLineRe = regexp.MustCompile(keyFrameHead +
		`(?i:-----END ([A-Z0-9 ]+)-----|---- END ([A-Z0-9 ]+) ----)` + keyEndTail)
	// pemPublicKindRe is the kinds of block whose body is not key material.
	pemPublicKindRe = regexp.MustCompile(`(?i)^(?:[A-Z0-9]+ )*(?:CERTIFICATE(?: REQUEST)?|PUBLIC KEY(?: BLOCK)?|SIGNATURE|MESSAGE|X509 CRL|PKCS7|CMS|DH PARAMETERS|EC PARAMETERS|AGE ENCRYPTED FILE)$`)
	// pemWordRe is a stretch of a run that reads as a word.
	pemWordRe = regexp.MustCompile(`[A-Z]?[a-z]{3,}`)
)

// minKeyRun is the shortest run pemOpenerRunRe matches.
const minKeyRun = 40

// KeyMaterialLine is the lowest line, 1-based, at which text holds what looks
// like part of a private key by the rules above, or 0. A line of the END
// marker's rule is the first that holds the material, not the marker's; that of
// a marker in a decoded text is the one the marker's characters start on. A
// slash written with a backslash before it is read as the slash. Reading time is
// linear in the text.
func KeyMaterialLine(text string) int {
	lines := strings.Split(strings.ReplaceAll(text, `\/`, "/"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], "\r")
	}
	at, above := keyStretchLine(lines), lines
	if at > 0 {
		// Only an opening above that line changes the answer.
		above = lines[:at-1]
	}
	if opening := keyOpeningLine(above); opening > 0 {
		at = opening
	}
	// A run broken over lines may start above a line already found and end below
	// it, so every line is read.
	if marker := keyEncodedLine(lines); marker > 0 && (at == 0 || marker < at) {
		at = marker
	}
	return at
}

// keyStretchLine is the lowest line at which the rules that read lines together
// find part of a key, or 0.
func keyStretchLine(lines []string) int {
	public := publicBlockLines(lines)
	// material is the first line holding key material, pair the first line of
	// the first two that stand together, both 1-based; above is the length of
	// the run on the line before, where that line is key material in the frame.
	material, pair, above := 0, 0, 0
	for i, line := range lines {
		scanMeter.charge(stagePEM, len(line))
		at, end := -1, -1
		if !public[i] {
			at, end = keyMaterialAt(line)
		}
		// Every marker of either form holds four dashes.
		if strings.Contains(line, "----") {
			if ends := pemEndRe.FindAllStringIndex(line, -1); len(ends) > 0 {
				// Nothing below can be lower than the first material.
				if material > 0 {
					return material
				}
				if at >= 0 && at < ends[len(ends)-1][0] {
					return i + 1
				}
			}
		}
		if at >= 0 && material == 0 {
			material = i + 1
		}
		run := 0
		if at >= 0 && keyOwnContent(line, at) {
			run = end - at
		}
		if pair == 0 && above > 0 && (run > 0 || above >= keyFullWidth && shorterRun(line, above)) {
			pair = i // the line before, 1-based
		}
		above = run
	}
	return pair
}

// keyOwnContent reports whether line is body-shaped with the run at line[at]
// outside its trailing comment.
func keyOwnContent(line string, at int) bool {
	m := keyBodyLineRe.FindStringSubmatchIndex(line)
	return m != nil && (m[2] < 0 || at < m[2])
}

// shorterRun reports whether line holds one base64 run and nothing else in the
// frame, shorter than n and with a letter in it.
func shorterRun(line string, n int) bool {
	m := keyShortLineRe.FindStringSubmatch(line)
	return m != nil && len(m[1]) < n && strings.ContainsFunc(m[1], unicode.IsLetter) &&
		!keyMergeMarkerRe.MatchString(line)
}

// publicBlockLines marks the lines inside each whole block of a public kind. A
// marker line of another kind, and a line that is not body-shaped, end the
// block before it is whole.
func publicBlockLines(lines []string) []bool {
	public := make([]bool, len(lines))
	open, kind := -1, ""
	for i, line := range lines {
		scanMeter.charge(stagePEM, len(line))
		if strings.Contains(line, "----") {
			if m := keyBeginLineRe.FindStringSubmatch(line); m != nil {
				open, kind = -1, strings.TrimSpace(m[1]+m[2])
				if pemPublicKindRe.MatchString(kind) {
					open = i
				}
				continue
			}
			if m := keyEndLineRe.FindStringSubmatch(line); m != nil {
				if open >= 0 && strings.EqualFold(strings.TrimSpace(m[1]+m[2]), kind) {
					scanMeter.charge(stagePEM, i-open-1)
					for j := open + 1; j < i; j++ {
						public[j] = true
					}
				}
				open = -1
				continue
			}
		}
		if open >= 0 && !keyBodyLineRe.MatchString(line) {
			open = -1
		}
	}
	return public
}

// keyMaterialAt is where the first run of key material in line begins and ends,
// or -1, -1.
func keyMaterialAt(line string) (int, int) {
	if len(line) < minKeyRun {
		return -1, -1
	}
	for _, m := range pemOpenerRunRe.FindAllStringIndex(line, -1) {
		run := line[m[0]:m[1]]
		if strings.ContainsFunc(run, unicode.IsUpper) && strings.ContainsFunc(run, unicode.IsLower) &&
			strings.ContainsAny(run, "0123456789+=") && !readsAsWords(run) {
			return m[0], m[1]
		}
	}
	return -1, -1
}

// readsAsWords reports whether words make up more than half of run, as they do
// in a path or an identifier and do not in encoded bytes.
func readsAsWords(run string) bool {
	n := 0
	for _, w := range pemWordRe.FindAllStringIndex(run, -1) {
		n += w[1] - w[0]
	}
	return 2*n > len(run)
}
