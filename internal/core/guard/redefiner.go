package guard

import "strings"

// shapingWords are words that can change how a shell reads the text after them.
var shapingWords = []string{"alias", "disable", "enable", "emulate", "setopt", "unsetopt", "shopt", "histchars", "options["}

// unquoted drops the bytes that quote a word.
var unquoted = strings.NewReplacer(`'`, "", `"`, "", `\`, "")

// reshapes reports whether, wherever it stands in text, one of shapingWords, in
// any case and inside any longer name, `$'`, or a `set` followed by more than
// the options e, u, x and `-o pipefail` is written. A backslash and newline can
// join two lines or not, by what stands before them, so the text is searched as
// written and again with its continuations dropped. A text it finds one in has
// no mark confirmed.
func reshapes(text string) bool {
	tally(len(text))
	if writesShaping(text) {
		return true
	}
	joined := continued(text)
	return len(joined) != len(text) && writesShaping(joined)
}

// continued drops each backslash and newline that can continue a line: one
// with an odd number of backslashes before the newline.
func continued(text string) string {
	var b strings.Builder
	last := 0
	for i := range len(text) {
		if text[i] != '\n' {
			continue
		}
		k := i
		for k > last && text[k-1] == '\\' {
			k--
		}
		if (i-k)%2 == 1 {
			b.WriteString(text[last : i-1])
			last = i + 1
		}
	}
	b.WriteString(text[last:])
	return b.String()
}

// writesShaping is reshapes for one spelling of the text. The words are looked
// for with quotes and backslashes dropped.
func writesShaping(text string) bool {
	if strings.Contains(text, "$'") {
		return true
	}
	letters := unquoted.Replace(text)
	lower := strings.ToLower(letters)
	for _, w := range shapingWords {
		if strings.Contains(lower, w) {
			return true
		}
	}
	return setsOtherOptions(letters)
}

// setsOtherOptions reports whether text writes the word `set` followed, before
// its command ends, by anything but the options e, u, x and `-o pipefail`. It
// goes over each byte after a `set` once, as far as the first word that is not
// one of those options.
func setsOtherOptions(text string) bool {
	const blanks, ends = " \t", "\n;&|)"
	const breaks = blanks + ends + "(<>"
	for at := 0; ; {
		k := strings.Index(text[at:], "set")
		if k < 0 {
			return false
		}
		k += at
		at = k + len("set")
		// Another word's letters are not the word `set`.
		if k > 0 && (isNameByte(text[k-1]) || strings.IndexByte("-./", text[k-1]) >= 0) ||
			at < len(text) && strings.IndexByte(breaks, text[at]) < 0 {
			continue
		}
		pipefail := false
		for {
			for at < len(text) && strings.IndexByte(blanks, text[at]) >= 0 {
				at++
			}
			if at >= len(text) || strings.IndexByte(ends+"#", text[at]) >= 0 {
				break
			}
			end := at
			for end < len(text) && strings.IndexByte(breaks, text[end]) < 0 {
				end++
			}
			w := text[at:end]
			tally(len(w) + 1)
			at = end
			if pipefail {
				if w != "pipefail" {
					return true
				}
				pipefail = false
				continue
			}
			// A redirection's `<`, `>` or a `(` leaves w empty.
			if len(w) < 2 || w[0] != '-' && w[0] != '+' {
				return true
			}
			flags, long := strings.CutSuffix(w[1:], "o")
			if strings.Trim(flags, "eux") != "" {
				return true
			}
			pipefail = long
		}
		if pipefail {
			return true
		}
	}
}
