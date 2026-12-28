package scanner

import (
	"bytes"
	"encoding/base64"
	"regexp"
	"strings"
)

// keyopening.go — a base64 run that decodes to the opening of a private key is
// key material on its own, wherever it stands on a line. The openings:
//
//   - PKCS#1 (RFC 8017), and DSA's old form, which opens the same way: SEQUENCE,
//     INTEGER 0 (1 for an RSA key of several primes), INTEGER;
//   - PKCS#8 (RFC 5958): SEQUENCE, INTEGER 0 or 1, a SEQUENCE that opens with an
//     object identifier;
//   - PKCS#8 encrypted (RFC 5958): SEQUENCE, a SEQUENCE that opens with a
//     password-based object identifier of PKCS#5 or PKCS#12;
//   - SEC 1 (RFC 5915): SEQUENCE, INTEGER 1, OCTET STRING;
//   - OpenSSH (its PROTOCOL.key): "openssh-key-v1" and a zero byte;
//   - a block's text: the BEGIN marker of a private key (pemBegin), behind white
//     space or a byte order mark at most, or the BEGIN marker of another block
//     with a private key's further on in the same run.
//
// Curve parameters written out in full are no key, though they open with a
// version and a SEQUENCE. The run may be of the standard or the URL-safe
// alphabet.

const (
	// keyOpeningChars is how much of a run is read for a structure: enough for
	// the longest of the openings. A shorter run is none.
	keyOpeningChars = minKeyRun
	// keyMarkerBytes is how much of a run's text is read for a marker: room for
	// the marker (the four-dash encrypted one is 42 bytes) and some white space
	// before it. keyMarkerChars is that much in base64.
	keyMarkerBytes = 66
	keyMarkerChars = keyMarkerBytes / 3 * 4

	derInteger     = 0x02
	derOctetString = 0x04
	derOID         = 0x06
	derSequence    = 0x30
)

var (
	opensSSHKey = []byte("openssh-key-v1\x00")
	// The arcs under which PKCS#5 and PKCS#12 name their password-based schemes.
	oidPKCS5     = []byte{0x2a, 0x86, 0x48, 0x86, 0xf7, 0x0d, 0x01, 0x05}
	oidPKCS12PBE = []byte{0x2a, 0x86, 0x48, 0x86, 0xf7, 0x0d, 0x01, 0x0c, 0x01}
	// The arc of a curve's field types, 1.2.840.10045.1.
	oidECFieldType = []byte{0x2a, 0x86, 0x48, 0xce, 0x3d, 0x01}

	// keyEncodedBlockRe is a text that opens with the marker of a block of any
	// kind; keyEncodedKeyRe finds a private key's marker in it.
	keyEncodedBlockRe = regexp.MustCompile(`^[\x{FEFF}\s]*(?i:-----BEGIN |---- BEGIN )`)
	keyEncodedKeyRe   = regexp.MustCompile(pemBegin)
)

// keyOpeningLine is the first of lines, 1-based, that holds a run opening as a
// private key, or 0.
func keyOpeningLine(lines []string) int {
	var chars [keyMarkerChars]byte
	for i, line := range lines {
		scanMeter.charge(stagePEM, len(line))
		// walked is how far the line has been read as a block's text.
		walked := 0
		for j := 0; j+keyOpeningChars <= len(line); j++ {
			// In base64 a SEQUENCE starts "M", OpenSSH's magic "b", a marker
			// "L", and white space or a byte order mark "I", "C", "D" or "7".
			c := line[j]
			structure := c == 'M' || c == 'b'
			text := j >= walked && (c == 'L' || c == 'I' || c == 'C' || c == 'D' || c == '7')
			if !structure && !text || !startsKeyRun(line, j) {
				continue
			}
			want := chars[:]
			if structure {
				want = chars[:keyOpeningChars]
			}
			n := runChars(want, line[j:])
			scanMeter.charge(stagePEM, n)
			if n < keyOpeningChars {
				continue
			}
			if structure {
				if opensKeyStructure(want) {
					return i + 1
				}
				continue
			}
			found, read := encodedKeyBlock(line[j:])
			if found {
				return i + 1
			}
			walked = j + read
		}
	}
	return 0
}

// startsKeyRun reports whether a run may start at line[j]: at the head of the
// line, behind anything but a letter or a digit, or behind a written-out line
// break or tab, a percent escape or a written-out unicode escape.
func startsKeyRun(line string, j int) bool {
	if j == 0 || !isBase64Alnum(rune(line[j-1])) {
		return true
	}
	if j >= 2 && line[j-2] == '\\' && strings.IndexByte("nrt", line[j-1]) >= 0 {
		return true
	}
	if j >= 3 && line[j-3] == '%' && isHexDigits(line[j-2:j]) {
		return true
	}
	return j >= 6 && line[j-6] == '\\' && line[j-5] == 'u' && isHexDigits(line[j-4:j])
}

func isHexDigits(s string) bool { return strings.Trim(s, "0123456789abcdefABCDEF") == "" }

// runChars copies into dst the base64 run at the head of s, as far as dst holds
// it, in the standard alphabet, and gives its length.
func runChars(dst []byte, s string) int {
	n := 0
	for ; n < len(dst) && n < len(s); n++ {
		switch c := s[n]; {
		case isBase64Alnum(rune(c)) || c == '+' || c == '/':
			dst[n] = c
		case c == '-': // the URL-safe alphabet
			dst[n] = '+'
		case c == '_':
			dst[n] = '/'
		default:
			return n
		}
	}
	return n
}

// decodeRun decodes chars, as runChars gives them, into dst and gives the number
// of bytes. A lone last character holds no byte.
func decodeRun(dst, chars []byte) int {
	if len(chars)%4 == 1 {
		chars = chars[:len(chars)-1]
	}
	n, err := base64.RawStdEncoding.Decode(dst, chars)
	if err != nil {
		return 0
	}
	return n
}

// opensKeyStructure decodes chars, keyOpeningChars of a run, and reports whether
// they open as a private key does.
func opensKeyStructure(chars []byte) bool {
	var head [keyOpeningChars / 4 * 3]byte
	if decodeRun(head[:], chars) < len(head) {
		return false
	}
	return bytes.HasPrefix(head[:], opensSSHKey) || opensDERKey(head[:])
}

// encodedKeyBlock reports whether the run at the head of s is the base64 of a
// block's text that is a private key's, or holds one's marker further on. read
// is how much of the run it has been through: 0 where the text opens as no
// block. The run is read keyMarkerChars at a time, each piece beside the one
// before it, so a marker across two of them is whole in one look.
func encodedKeyBlock(s string) (found bool, read int) {
	var chars [keyMarkerChars]byte
	var text [2 * keyMarkerBytes]byte
	kept := 0
	for {
		n := runChars(chars[:], s[read:])
		scanMeter.charge(stagePEM, n)
		seen := text[:kept+decodeRun(text[kept:], chars[:n])]
		if read == 0 && !keyEncodedBlockRe.Match(seen) {
			return false, 0
		}
		read += n
		if keyEncodedKeyRe.Match(seen) {
			return true, read
		}
		if n < len(chars) {
			return false, read
		}
		kept = copy(text[:], seen[len(seen)-keyMarkerBytes:])
	}
}

// opensDERKey reports whether b, the first 30 bytes of a structure, opens one of
// the DER forms above. Each element read must fit in the one that holds it.
func opensDERKey(b []byte) bool {
	h, size, ok := derElement(b, derSequence)
	if !ok {
		return false
	}
	body := b[h:]
	// Encrypted PKCS#8: the scheme, and after it the data it encrypted.
	if ah, alg, ok := derElement(body, derSequence); ok {
		oh, oid, ok := derElement(body[ah:], derOID)
		if !ok || ah+alg >= size || oh+oid > alg {
			return false
		}
		name := body[ah+oh:]
		return oid > len(oidPKCS5) && bytes.HasPrefix(name, oidPKCS5) ||
			oid > len(oidPKCS12PBE) && bytes.HasPrefix(name, oidPKCS12PBE)
	}
	// Every other form opens with a version, INTEGER 0 or 1.
	if body[0] != derInteger || body[1] != 1 || body[2] > 1 {
		return false
	}
	version, next := body[2], body[3:]
	fits := func(header, length int) bool { return length > 0 && header+length <= size-3 }
	if nh, n, ok := derElement(next, derInteger); ok { // PKCS#1 and DSA
		return fits(nh, n)
	}
	if nh, n, ok := derElement(next, derSequence); ok { // PKCS#8
		oh, oid, ok := derElement(next[nh:], derOID)
		// Curve parameters in full: version 1, then the field's type.
		parameters := version == 1 && oid > len(oidECFieldType) && bytes.HasPrefix(next[nh+oh:], oidECFieldType)
		return ok && !parameters && fits(nh, n) && oid > 0 && oh+oid <= n
	}
	nh, n, ok := derElement(next, derOctetString) // SEC 1
	return ok && version == 1 && fits(nh, n)
}

// derElement reads the head of the element of the given tag at the start of b:
// the head's own size and the content's length, which DER states outright.
func derElement(b []byte, tag byte) (head, length int, ok bool) {
	if len(b) < 2 || b[0] != tag {
		return 0, 0, false
	}
	if b[1] < 0x80 {
		return 2, int(b[1]), true
	}
	n := int(b[1] & 0x7f)
	if n < 1 || n > 3 || len(b) < 2+n {
		return 0, 0, false
	}
	for _, c := range b[2 : 2+n] {
		length = length<<8 | int(c)
	}
	return 2 + n, length, true
}
