package scanner

import (
	"bytes"
	"encoding/base64"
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
//   - OpenSSH (its PROTOCOL.key): "openssh-key-v1" and a zero byte.
//
// Curve parameters written out in full are no key, though they open with a
// version and a SEQUENCE. The run may be of the standard or the URL-safe
// alphabet. A key block's text written in base64 is known by its markers
// (keyencoded.go).

const (
	// keyOpeningChars is how much of a run is read for a structure: enough for
	// the longest of the openings. A shorter run is none.
	keyOpeningChars = minKeyRun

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
)

// keyOpeningLine is the first of lines, 1-based, that holds a run opening as a
// private key, or 0.
func keyOpeningLine(lines []string) int {
	var chars [keyOpeningChars]byte
	for i, line := range lines {
		scanMeter.charge(stagePEM, len(line))
		for j := 0; j+keyOpeningChars <= len(line); j++ {
			// In base64 a SEQUENCE starts "M" and OpenSSH's magic "b".
			if c := line[j]; c != 'M' && c != 'b' || !startsKeyRun(line, j) {
				continue
			}
			n := runChars(chars[:], line[j:])
			scanMeter.charge(stagePEM, n)
			if n == keyOpeningChars && opensKeyStructure(chars[:]) {
				return i + 1
			}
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

// opensKeyStructure decodes chars, keyOpeningChars of a run as runChars gives
// them, and reports whether they open as a private key does.
func opensKeyStructure(chars []byte) bool {
	var head [keyOpeningChars / 4 * 3]byte
	if n, err := base64.RawStdEncoding.Decode(head[:], chars); err != nil || n < len(head) {
		return false
	}
	return bytes.HasPrefix(head[:], opensSSHKey) || opensDERKey(head[:])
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
