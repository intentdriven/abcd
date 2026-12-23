package guard

import (
	"strconv"
	"strings"
)

// The text of a word as the shell puts it together, for the rules that guard a
// file in abcd's home folder (the settings file, the spend ledger): an
// ANSI-C quote ($'\x2e') is decoded and a brace expansion (.abcd.noinde{x,})
// is expanded, so a name spelled in parts reads as the name it makes. A
// variable's value is the tokenizer's to place, not this reading's.

// maxBraceTexts bounds the texts one word is expanded to.
const maxBraceTexts = 64

// decodeANSICQuotes replaces each $'...' in text with what the shell makes of it:
// the escapes \xHH, \NNN (octal), \uHHHH, \UHHHHHHHH and the single-character
// ones, the rest read as written.
func decodeANSICQuotes(text string) string {
	if !strings.Contains(text, "$'") {
		return text
	}
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] != '$' || i+1 >= len(text) || text[i+1] != '\'' {
			b.WriteByte(text[i])
			continue
		}
		j := i + 2
		var body strings.Builder
		for j < len(text) && text[j] != '\'' {
			if text[j] == '\\' && j+1 < len(text) {
				n, s := ansiCEscape(text[j+1:])
				body.WriteString(s)
				j += 1 + n
				continue
			}
			body.WriteByte(text[j])
			j++
		}
		if j >= len(text) {
			b.WriteString(text[i:])
			return b.String()
		}
		b.WriteString(body.String())
		i = j
	}
	return b.String()
}

// ansiCEscape reads one escape's text after its backslash: how many bytes it
// takes and what it stands for.
func ansiCEscape(s string) (int, string) {
	num := func(digits string, base, max int) (int, string) {
		n := 0
		valid := "01234567"
		if base == 16 {
			valid = "0123456789abcdefABCDEF"
		}
		for n < max && n < len(digits) && strings.IndexByte(valid, digits[n]) >= 0 {
			n++
		}
		if n == 0 {
			return 0, ""
		}
		v, err := strconv.ParseUint(digits[:n], base, 32)
		if err != nil {
			return n, ""
		}
		return n, string(rune(v))
	}
	switch c := s[0]; {
	case c == 'x':
		n, r := num(s[1:], 16, 2)
		if n == 0 {
			return 1, "\\x"
		}
		return 1 + n, r
	case c == 'u':
		n, r := num(s[1:], 16, 4)
		return 1 + n, r
	case c == 'U':
		n, r := num(s[1:], 16, 8)
		return 1 + n, r
	case c >= '0' && c <= '7':
		n, r := num(s, 8, 3)
		return n, r
	case c == 'n':
		return 1, "\n"
	case c == 't':
		return 1, "\t"
	case c == '\\' || c == '\'' || c == '"':
		return 1, string(c)
	}
	return 1, "\\" + string(s[0])
}

// braceTexts is the texts word stands for with its brace expansions applied
// ({x,} is x and nothing; {a,b}c is ac and bc), at most maxBraceTexts of
// them; a word with none is itself.
func braceTexts(word string) []string {
	out := []string{word}
	for round := 0; round < 8; round++ {
		var next []string
		changed := false
		for _, w := range out {
			parts, ok := braceTextsOnce(w)
			if !ok {
				next = append(next, w)
				continue
			}
			changed = true
			next = append(next, parts...)
			if len(next) > maxBraceTexts {
				return next[:maxBraceTexts]
			}
		}
		out = next
		if !changed {
			break
		}
	}
	return out
}

// braceTextsOnce expands the first brace group of w that holds a top-level comma.
func braceTextsOnce(w string) ([]string, bool) {
	for i := 0; i < len(w); i++ {
		if w[i] != '{' {
			continue
		}
		depth, last := 0, i+1
		var alts []string
		for j := i; j < len(w); j++ {
			switch w[j] {
			case '{':
				depth++
			case '}':
				depth--
				if depth == 0 {
					if len(alts) == 0 {
						goto next
					}
					alts = append(alts, w[last:j])
					out := make([]string, 0, len(alts))
					for _, a := range alts {
						out = append(out, w[:i]+a+w[j+1:])
					}
					return out, true
				}
			case ',':
				if depth == 1 {
					alts = append(alts, w[last:j])
					last = j + 1
				}
			}
		}
	next:
	}
	return nil, false
}

// expandAssigned is a folded line with each variable the line itself sets to a
// plain text (a=.abcd.noin) replaced, where it is used (a dollar sign and the
// name, or with braces), by that text, so a name built from a variable and a
// rest reads as the name it makes. A value that holds a substitution or
// another variable is left.
func expandAssigned(folded string) string {
	return applyAssigned(folded, assignedValues(folded))
}

// assignedValues is the plain texts a line sets its variables to (name=value
// as a word of its own), a value holding a substitution or a variable left out.
func assignedValues(folded string) map[string]string {
	assigns := map[string]string{}
	text := lineText(decodeANSICQuotes(folded))
	for _, w := range strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune(" \t\n;&|()", r) }) {
		i := strings.IndexByte(w, '=')
		if i <= 0 || strings.ContainsAny(w[i+1:], "$`") {
			continue
		}
		valid := true
		for j := 0; j < i; j++ {
			valid = valid && isNameByte(w[j])
		}
		if valid {
			assigns[w[:i]] = w[i+1:]
		}
	}
	return assigns
}

// applyAssigned is text with each variable in assigns replaced by its value.
func applyAssigned(folded string, assigns map[string]string) string {
	for name, val := range assigns {
		folded = strings.ReplaceAll(folded, "${"+name+"}", val)
		var b strings.Builder
		for i := 0; i < len(folded); i++ {
			rest := folded[i:]
			if strings.HasPrefix(rest, "$"+name) && (len(rest) == len(name)+1 || !isNameByte(rest[len(name)+1])) {
				b.WriteString(val)
				i += len(name)
				continue
			}
			b.WriteByte(folded[i])
		}
		folded = b.String()
	}
	return folded
}

// nameWords is the words of a folded line as the shell reads them for a
// name: ANSI-C quotes decoded, quotes and backslashes dropped, split at blanks
// and operators, each word with its brace expansions applied.
func nameWords(folded string) []string {
	var out []string
	for _, w := range lineWords(lineText(decodeANSICQuotes(folded))) {
		out = append(out, braceTexts(w)...)
	}
	return out
}
