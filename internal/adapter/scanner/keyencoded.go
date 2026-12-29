package scanner

import (
	"bytes"
	"regexp"
	"strings"
	"unicode/utf8"
)

// keyencoded.go — a base64 run is read by the text it decodes to: the opening or
// closing marker of a private key (pemBegin, pemEnd) counts wherever it stands
// in that text.
//
// A run is base64 characters of the standard or the URL-safe alphabet. A
// marker's encoding is written in letters and digits alone, so the other signs
// of the two alphabets are passed over, and with them a '+' that joins two
// strings. A run carries on over line ends, blanks, quotes, commas, backslashes
// and written line breaks and tabs (keyBreakRe). Each text is read five ways at
// once (keyLineWays), so that what frames a line does not come between the
// pieces of a run:
//
//   - every line as it stands;
//   - a line that ends in one run, in a frame keymaterial.go knows (a log prefix,
//     or a CSV cell before the run), as that run alone, its trailing comment
//     left off first;
//   - such a line with nothing left off, since a comment sign that belongs to the
//     frame can look like a trailing comment's;
//   - every line without the signs a quote, a diff or a comment puts at its head,
//     a line's number, what closes a comment and a trailing comment;
//   - a line with a '#' or "//" comment sign at its head or behind a blank as
//     what follows the first one, so that pieces in comments behind code are
//     read.
//
// Whatever letters run into the front of a run, one of the four places its
// first group of four characters may begin is the right one, so all four are
// decoded; three zero characters stand in front of every run, so that none of
// the four begins too late for a marker at its head. Each place holds a window
// of what it has decoded and keeps the end of it for the next look, so that a
// marker lying across two looks is found.

const (
	// keyMarkerMax is how much of a place's decoded text is kept for the next
	// look.
	keyMarkerMax = 256
	// keyWindow is how much decoded text is held for one of the four places.
	keyWindow = 4096
	// keyRecent is how many characters have their line remembered: more than
	// the window's bytes came from.
	keyRecent = 2 * keyWindow
	// keyWays is how many ways a text is read.
	keyWays = 5
)

var (
	keyMarkerRe = regexp.MustCompile(pemBegin + `|` + pemEnd)
	// keyBreakRe is a line break or a tab written out: an escape, once or more
	// times over, a percent escape, a break element or a newline entity.
	keyBreakRe = regexp.MustCompile(`\\+(?:[nrt]|u000[9aAdD])|%0[9aAdD]|<br\s*/?>|&#(?:1[03]|[xX]0?[aAdD]);`)
	// keyRunLineRe is keyShortLineRe for either alphabet, a run of any length,
	// and whatever closes a string or a list behind it.
	keyRunLineRe = regexp.MustCompile(`^(?:` + keyGutter + `)*?` + keyFrame + `([A-Za-z0-9+/=_-]+)` +
		pemEndTag + keyAfterMarker + pemComment + `$`)
	// keyHeadRe is the signs a quote, a diff or a comment puts at the head of a
	// line, and a line's number with what sets it off.
	keyHeadRe = regexp.MustCompile(`^(?:\d+[ \t]*[|:]|[\s+\-|>:"'` + "`" + `│(#*;%!]|` + keyComments + `)*`)
	// keyTailRe is what closes a comment, and a trailing comment.
	keyTailRe = regexp.MustCompile(`(?:\s*(?:` + keyClosers + `))?(?:\s+(?:#|//).*)?\s*$`)
	// keyCommentRe is a comment sign at the head of a line or behind a blank.
	keyCommentRe = regexp.MustCompile(`(?:^|\s)(?:#+|//[/!]?)`)
)

// keyDecoded is what one of the four places has decoded and not yet let go of.
type keyDecoded struct {
	text [keyWindow]byte
	n    int // bytes held
	gone int // bytes let go of before them
}

// keyReading decodes the runs of one way of reading a text.
type keyReading struct {
	bits  uint32           // the last four characters, six bits each
	chars int              // characters of the run so far
	lines [keyRecent]int32 // the line of each of the last characters
	at    [4]keyDecoded
	found int // the lowest line a marker starts on, or 0
}

// keyOtherSigns is the characters of the two alphabets that are no letter or
// digit. No marker's encoding holds one, so none is decoded.
const keyOtherSigns = "+/-_"

// keySextet is the six bits a letter or a digit stands for in base64.
func keySextet(c byte) (uint32, bool) {
	switch {
	case c >= 'A' && c <= 'Z':
		return uint32(c - 'A'), true
	case c >= 'a' && c <= 'z':
		return uint32(c-'a') + 26, true
	case c >= '0' && c <= '9':
		return uint32(c-'0') + 52, true
	}
	return 0, false
}

// keyOutsideRun reports whether c is neither a run's character nor its pad.
func keyOutsideRun(c rune) bool {
	if c >= utf8.RuneSelf {
		return true
	}
	_, ok := keySextet(byte(c))
	return !ok && c != '=' && !strings.ContainsRune(keyOtherSigns, c)
}

// read takes one line, or what one way of reading leaves of it. The run goes on
// into the next line unless something in this one ends it.
func (r *keyReading) read(s string, line int) {
	scanMeter.charge(stagePEM, len(s))
	if strings.ContainsAny(s, `\%<&`) {
		for m := keyBreakRe.FindStringIndex(s); m != nil; m = keyBreakRe.FindStringIndex(s) {
			r.feed(s[:m[0]], line)
			s = s[m[1]:]
		}
	}
	r.feed(s, line)
}

func (r *keyReading) feed(s string, line int) {
	for i := 0; i < len(s); i++ {
		c := s[i]
		v, ok := keySextet(c)
		if !ok {
			// What may stand between the pieces of a run, and the signs no
			// marker is written with, are passed over.
			if strings.IndexByte(" \t\r\"'`,\\"+keyOtherSigns, c) < 0 {
				r.end()
			}
			continue
		}
		if r.chars == 0 {
			// A sign passed over among the first characters can leave a marker's
			// first byte in a group that would begin before the run, so a run
			// starts as if three zero characters stood in front of it.
			r.lines[0], r.lines[1], r.lines[2] = int32(line), int32(line), int32(line)
			r.chars = 3
		}
		r.lines[r.chars%keyRecent] = int32(line)
		r.bits = r.bits<<6 | v
		r.chars++
		place := r.chars % 4
		d := &r.at[place]
		d.text[d.n], d.text[d.n+1], d.text[d.n+2] = byte(r.bits>>16), byte(r.bits>>8), byte(r.bits)
		d.n += 3
		if d.n+3 > keyWindow {
			r.look(place)
			d.gone += d.n - keyMarkerMax
			d.n = copy(d.text[:], d.text[d.n-keyMarkerMax:d.n])
		}
	}
}

// end decodes what is left over of the run and starts another.
func (r *keyReading) end() {
	if r.chars == 0 {
		return
	}
	for place := range r.at {
		d := &r.at[place]
		// Two characters left over hold one byte, three hold two.
		switch (r.chars - place) % 4 {
		case 2:
			d.text[d.n] = byte(r.bits >> 4)
			d.n++
		case 3:
			d.text[d.n], d.text[d.n+1] = byte(r.bits>>10), byte(r.bits>>2)
			d.n += 2
		}
		r.look(place)
		d.n, d.gone = 0, 0
	}
	r.bits, r.chars = 0, 0
}

// look searches what one place holds for a marker.
func (r *keyReading) look(place int) {
	d := &r.at[place]
	seen := d.text[:d.n]
	scanMeter.charge(stagePEM, len(seen))
	// Every marker of either form holds four dashes.
	if !bytes.Contains(seen, []byte("----")) {
		return
	}
	m := keyMarkerRe.FindIndex(seen)
	if m == nil {
		return
	}
	// Byte b of a place's text begins in character b%3 of group b/3.
	b := d.gone + m[0]
	line := int(r.lines[(place+4*(b/3)+b%3)%keyRecent])
	if r.found == 0 || line < r.found {
		r.found = line
	}
}

// keyUncommented is s without what closes a comment and without a trailing one.
func keyUncommented(s string) string {
	// Every closer and every trailing comment holds one of these.
	if !strings.ContainsAny(s, "#/>") {
		return s
	}
	return s[:keyTailRe.FindStringIndex(s)[0]]
}

// keyFramedRun is the run keyRunLineRe takes from line, or line itself.
func keyFramedRun(line string) string {
	if m := keyRunLineRe.FindStringSubmatch(line); m != nil {
		return m[1]
	}
	return line
}

// keyLineWays is what each way of reading a text makes of line, in the order
// the ways are listed above.
func keyLineWays(line string) [keyWays]string {
	// A line of run characters and pads alone stands in no frame.
	if strings.IndexFunc(line, keyOutsideRun) < 0 {
		return [keyWays]string{line, line, line, line, line}
	}
	head := len(keyHeadRe.FindString(line))
	bare := keyUncommented(line[head:])
	cut := line[:head+len(bare)]
	framed := keyFramedRun(cut)
	uncut := framed
	if len(cut) < len(line) {
		uncut = keyFramedRun(line)
	}
	behind := line
	if m := keyCommentRe.FindStringIndex(line); m != nil {
		behind = keyUncommented(line[m[1]:])
	}
	return [keyWays]string{line, framed, uncut, bare, behind}
}

// keyEncodedLine is the lowest of lines, 1-based, on which the marker of a
// private key written in base64 starts, or 0.
func keyEncodedLine(lines []string) int {
	readings := new([keyWays]keyReading)
	for i, line := range lines {
		for way, text := range keyLineWays(line) {
			readings[way].read(text, i+1)
		}
	}
	found := 0
	for i := range readings {
		readings[i].end()
		if at := readings[i].found; at > 0 && (found == 0 || at < found) {
			found = at
		}
	}
	return found
}
