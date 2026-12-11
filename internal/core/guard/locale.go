package guard

import (
	"path/filepath"
	"regexp"
	"strings"
)

// A shell reads its own text by the locale's character set: under a
// multibyte set that is not UTF-8 (Shift-JIS, Big5, GBK), a byte of 0x80 or
// more can begin a two-byte character whose second byte is a backslash or a
// quote, so the backslash escapes nothing and the quote ends a string the
// guard read as running on. The guard reads every line as UTF-8, so a line
// that sets the locale to another character set for a shell it then runs
// can hide a command behind a character (dcn-2612112130439811). It is refused under
// localeEntryID wherever it sets LC_ALL, LC_CTYPE or LANG: before a command,
// as a plain assignment, or as an operand of export, declare, env and the
// like (localeAssignments). A UTF-8 locale, C, POSIX and the empty value
// pass; a value the line does not fix is refused.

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

// localeSetters are the commands whose operands assign: the builtins that
// declare a variable, and env, which sets one for the command it runs.
var localeSetters = map[string]bool{
	"export": true, "declare": true, "typeset": true, "local": true, "readonly": true, "env": true,
}

// localeAssignments are the words of tokens that assign a variable: those
// before the command, and every operand after a localeSetter, wherever it
// stands, so `sudo env LANG=…` is read as `env LANG=…` is.
func localeAssignments(tokens []string) []string {
	var out []string
	i := assignmentStart(tokens)
	for ; i < len(tokens) && isAssignment(tokens[i]); i++ {
		out = append(out, tokens[i])
	}
	setter := false
	for ; i < len(tokens); i++ {
		if localeSetters[filepath.Base(tokens[i])] {
			setter = true
			continue
		}
		if setter && isAssignment(tokens[i]) {
			out = append(out, tokens[i])
		}
	}
	return out
}

// localeSignals is the refusal of the first word in segs that sets one of
// localeNames to a value off localeValueReadsAlike, none when no word does.
func localeSignals(segs []segment) []payloadSignal {
	for _, s := range segs {
		for _, tok := range localeAssignments(s.tokens) {
			name, eq, appends, _, ok := splitAssignment(tok)
			if !ok || !localeNames[name] {
				continue
			}
			if !appends && localeValueReadsAlike(tok[eq+1:]) {
				continue
			}
			return []payloadSignal{{
				id:      localeEntryID,
				verdict: VerdictBlock,
				family:  familyLocale,
				reason: "The command line sets " + name + " to a locale whose character set is not UTF-8, or to a value it does not fix. " +
					"Under such a character set a shell reads a byte of 0x80 or more and the backslash or quote after it as one character, " +
					"so a string the guard read as quoted can end early and run the rest as commands.",
				successor: "Leave the locale as it is, or set " + name + " to a UTF-8 locale (`C.UTF-8`, `en_US.UTF-8`), `C` or `POSIX`.",
			}}
		}
	}
	return nil
}
