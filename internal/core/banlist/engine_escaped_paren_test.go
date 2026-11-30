package banlist

import "testing"

// TestAnEscapedParenthesisBeforeAQuestionMarkIsNoPerlGroup: the static screen
// for a Perl-style `(?…)` group reads the backslashes before the parenthesis.
// An odd count escapes it, so `\(?` is an optional literal parenthesis and the
// pattern is usable; an even count escapes only backslashes, so `\\(?i)` is
// still a group and still flagged (iss-2610241424131241).
func TestAnEscapedParenthesisBeforeAQuestionMarkIsNoPerlGroup(t *testing.T) {
	cases := []struct {
		pattern string
		group   bool
	}{
		{`\(?ar\)?`, false},     // one backslash: an escaped parenthesis
		{`\\\(?x`, false},       // three: an escaped backslash, then an escaped parenthesis
		{`a\\\\\(?b`, false},    // five
		{`(?i)x`, true},         // none: a group
		{`\\(?i)x`, true},       // two: an escaped backslash, then a group
		{`\\\\(?i)x`, true},     // four
		{`\.(?i)x`, true},       // an escaped dot does not carry over to the parenthesis
		{`\(?ar\)?(?:x)`, true}, // an escaped one, then a real group further on
		{`x\(`, false},          // an escaped parenthesis at the end
		{`(`, false},            // a parenthesis at the end, no question mark
	}
	for _, c := range cases {
		if got := hasPerlGroup(c.pattern); got != c.group {
			t.Errorf("hasPerlGroup(%#q) = %v, want %v", c.pattern, got, c.group)
		}
		fault, _ := checkPattern(c.pattern)
		switch {
		case c.group && fault == faultNone:
			t.Errorf("checkPattern(%#q) = faultNone, want the group flagged", c.pattern)
		case !c.group && c.pattern != `(` && fault != faultNone:
			t.Errorf("checkPattern(%#q) = %v, want faultNone", c.pattern, fault)
		}
	}
}
