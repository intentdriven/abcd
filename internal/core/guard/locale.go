package guard

import (
	"regexp"
	"strings"
)

// bash reads its own text by the locale's character set (zsh 5.9 does not):
// under a multibyte set that is not UTF-8 (Shift-JIS, Big5, GBK), a byte of
// 0x80 or more can begin a two-byte character whose second byte is a
// backslash or a quote, so the backslash escapes nothing and the quote ends a
// string the guard read as running on. The guard reads every line as UTF-8,
// so a line that sets the locale to another character set for a bash it then
// runs can hide a command behind a character (dcn-2612112130439811). It is
// refused under localeEntryID wherever it sets LC_ALL, LC_CTYPE or LANG
// (localeSignals). An assignment word to a UTF-8 locale, C, POSIX or the
// empty value passes; any other value, and any other way of setting one,
// is refused.

// localeEntryID is the reserved id a line that sets the locale to a
// character set other than UTF-8 is refused under. No registry entry may
// claim it.
const localeEntryID = "locale-not-utf8"

const familyLocale = "locale set on the line"

// localeNames are the variables that choose the character set a shell reads
// its text by.
var localeNames = map[string]bool{"LC_ALL": true, "LC_CTYPE": true, "LANG": true}

// utf8Locale matches a locale name whose character set is UTF-8, with or
// without a language and territory before it and a modifier after it
// (`en_US.UTF-8`, `C.UTF-8`, `UTF-8`, `de_DE.utf8@euro`).
var utf8Locale = regexp.MustCompile(`(?i)^(?:[a-z0-9_+-]+\.)?utf-?8(?:@[a-z0-9_+-]+)?$`)

// localeValueReadsAlike reports whether v, a value the line assigns to one of
// localeNames, leaves the character set one the guard reads alike: UTF-8, C,
// POSIX, or no value. A value holding an expansion the line does not fix
// reads as any locale.
func localeValueReadsAlike(v string) bool {
	if strings.IndexFunc(v, func(r rune) bool { return r < 0x20 }) >= 0 {
		return false
	}
	return v == "" || v == "C" || v == "POSIX" || utf8Locale.MatchString(v)
}

// localeDeclarers are the builtins whose bare operand names a variable
// without giving it a value: `export LANG` hands on the value it has.
var localeDeclarers = []string{"export", "readonly", "declare", "typeset", "local"}

// localeOrder is localeNames in the order a refusal names them.
var localeOrder = []string{"LC_ALL", "LC_CTYPE", "LANG"}

// declaresOnly reports whether every command s can run, past the wrappers
// the walk steps through, is a localeDeclarer the line fixes: a word no
// line fixes (isUnknown) can run any program, so its operands assign.
func declaresOnly(s segment) bool {
	sites := commandSites(s)
	for _, a := range sites {
		tok := s.tokens[a.idx]
		if isUnknown(tok) || !nameCouldBeAny(tok, localeDeclarers) {
			return false
		}
	}
	return len(sites) > 0
}

// localeSignals refuses a line that sets one of localeNames other than by
// an assignment word with a value localeValueReadsAlike accepts. Every word
// that assigns one, wherever it stands (before the command, after env,
// sudo or a declarer), is read for its value; then the guard's own
// enumeration of what a line can assign (namesAssigned) is asked with those
// words and a declarer's bare operands set aside, so a name set by read,
// mapfile, printf -v, a for or select loop, `${NAME:=w}`, or a command the
// line does not fix is refused too: the guard cannot read the value it
// gets (dcn-2612112130439811).
func localeSignals(segs []segment) []payloadSignal {
	rest := make([]segment, len(segs))
	for i, s := range segs {
		toks := append([]string(nil), s.tokens...)
		declarer := declaresOnly(s)
		for j, tok := range toks {
			if name, eq, appends, _, ok := splitAssignment(tok); ok && localeNames[name] {
				if appends || !localeValueReadsAlike(tok[eq+1:]) {
					return localeRefusal(name)
				}
				// Read and passed: kept an assignment word of another
				// name, so the walk over the segment is unchanged.
				toks[j] = "_" + tok[eq:]
			} else if declarer && localeNames[tok] {
				toks[j] = "_"
			}
		}
		s.tokens = toks
		rest[i] = s
	}
	assigned := namesAssigned(rest)
	for _, name := range localeOrder {
		if assigned[name] {
			return localeRefusal(name)
		}
	}
	return nil
}

// localeRefusal is the refusal of a line that sets name.
func localeRefusal(name string) []payloadSignal {
	return []payloadSignal{{
		id:      localeEntryID,
		verdict: VerdictBlock,
		family:  familyLocale,
		reason: "The command line sets " + name + " to a locale whose character set is not UTF-8, or in a way whose value it does not fix. " +
			"Under such a character set bash reads a byte of 0x80 or more and the backslash or quote after it as one character (zsh 5.9 does not), " +
			"so a string the guard read as quoted can end early and run the rest as commands.",
		successor: "Leave the locale as it is, or set " + name + " with an assignment word to a UTF-8 locale (`C.UTF-8`, `en_US.UTF-8`), `C` or `POSIX`.",
	}}
}
