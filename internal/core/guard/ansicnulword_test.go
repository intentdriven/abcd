package guard

import (
	"strings"
	"testing"
)

// bash ends an ANSI-C `$'…'` string at the first byte an escape decodes to
// NUL and goes on with the word after the closing quote; zsh keeps the NUL in
// the word, and a command it runs receives the word cut at the NUL. The two
// shells hand on different words, so the guard refuses the string and names
// the form both read alike: the word without the escape.

// TestDecodedNulInAnsiCStringIsRefused: every escape that decodes to NUL,
// wherever a shell decodes the string (a word, an assignment, a substitution,
// a `-c` string, a parameter's default), is refused under the guard's own id,
// and where no other refusal speaks first the refusal is this one, naming the
// shape and the portable form.
func TestDecodedNulInAnsiCStringIsRefused(t *testing.T) {
	r := Defaults()
	for _, c := range []struct {
		cmd    string
		speaks bool // no other refusal of the line speaks first
	}{
		{`rm -rf ~/$'\0'tmp/x`, false},
		{`/bin/echo /$'\0'tmp/scratch`, true},
		{`/bin/echo /$'\x00'tmp`, true},
		{`/bin/echo /$'\x0'tmp`, true},
		{`/bin/echo /$'\00'tmp`, true},
		{`/bin/echo /$'\000'tmp`, true},
		{`/bin/echo /$'\u0000'tmp`, true},
		{`/bin/echo /$'\u0'tmp`, true},
		{`/bin/echo /$'\U00000000'tmp`, true},
		// More of the word after the NUL, inside the quote or after it.
		{`/bin/echo $'a\0b'`, true},
		{`/bin/echo $'a\0'b`, true},
		{`/bin/echo $'\0'"x"`, true},
		// A NUL that ends the word: an assignment keeps it in zsh, and a
		// later expansion of the value reads differently.
		{`/bin/echo x$'\0'`, true},
		{`v=$'\0'; /bin/echo ~/"$v"tmp`, true},
		{`read -r -d $'\0' line`, true},
		// Wherever a shell decodes the string.
		{`echo "$(/bin/echo /$'\0'tmp)"`, true},
		{`bash -c "/bin/echo /$'\0'tmp"`, true},
		{`/bin/echo ${X:-$'\0'tmp}`, true},
		{`/bin/echo "${X:-$'\0'tmp}"`, true},
		{`/bin/echo hi > out$'\0'x`, true},
		{`/bin/cat <<< $'\0'x`, true},
		{`[[ $'\0'x == x ]] && /bin/echo y`, true},
	} {
		d, err := r.Check(c.cmd)
		if err != nil {
			t.Fatalf("Check(%q): %v", c.cmd, err)
		}
		if d.Verdict != VerdictBlock || !containsString(d.Matches, ansiCNulEntryID) {
			t.Errorf("Check(%q) = %s %q, matches %v, want block with %q listed\n  %s",
				c.cmd, d.Verdict, d.EntryID, d.Matches, ansiCNulEntryID, d.Message)
			continue
		}
		if !c.speaks {
			continue
		}
		if d.EntryID != ansiCNulEntryID {
			t.Errorf("Check(%q) speaks as %q, want %q\n  %s", c.cmd, d.EntryID, ansiCNulEntryID, d.Message)
			continue
		}
		for _, want := range []string{"`$'…'`", "NUL", "bash", "zsh", "without the escape"} {
			if !strings.Contains(d.Message, want) {
				t.Errorf("Check(%q) refusal does not carry %q:\n  %s", c.cmd, want, d.Message)
			}
		}
	}
	if !containsString(reservedEntryIDs, ansiCNulEntryID) {
		t.Errorf("reservedEntryIDs = %v, want %q listed", reservedEntryIDs, ansiCNulEntryID)
	}
}

// TestAnsiCStringWithoutNulIsAllowed: an ANSI-C string whose escapes decode
// no NUL, and a NUL escape no shell decodes (single quotes, double quotes, an
// escaped backslash, a here-document's body), are not refused.
func TestAnsiCStringWithoutNulIsAllowed(t *testing.T) {
	r := Defaults()
	for _, cmd := range []string{
		`/bin/echo $'a\tb'`,
		`printf $'%s\n' x`,
		`/bin/echo $'\x41' $'\101' $'\u00e9'`,
		`/bin/echo $'\01'x`,
		`/bin/echo $'\\0'tmp`,
		`/bin/echo $'\x' $'\u'`,
		`git commit -m $'subject\n\nbody'`,
		`printf '\0' | od -c`,
		`/bin/echo '$'"'"'\0'"'"'tmp'`,
		`/bin/echo "$'\0'tmp"`,
		"cat <<EOF\n$'\\0'tmp\nEOF",
		`find . -name '*.go' -print0 | xargs -0 wc -l`,
	} {
		d, err := r.Check(cmd)
		if err != nil {
			t.Fatalf("Check(%q): %v", cmd, err)
		}
		if containsString(d.Matches, ansiCNulEntryID) || d.Verdict != VerdictAllow {
			t.Errorf("Check(%q) = %s %q, matches %v, want allow\n  %s", cmd, d.Verdict, d.EntryID, d.Matches, d.Message)
		}
	}
}

// zsh 5.9 does not decode a control escape in an ANSI-C string: it keeps the
// text `cX`, where bash hands on the control byte (dcn-2612100008022246).

// TestControlEscapeInAnsiCStringIsRefused: a `\cX` escape, `\c@` included,
// is refused under its own id wherever a shell decodes the string, and the
// refusal names the shape and printf's octal escape in its place.
func TestControlEscapeInAnsiCStringIsRefused(t *testing.T) {
	for _, esc := range []string{`\cA`, `\c@`, `\c/`, `\c?`} {
		refusedInEveryPosition(t, "$'"+esc+"'")
	}
	if !containsString(reservedEntryIDs, ansiCControlEntryID) {
		t.Errorf("reservedEntryIDs = %v, want %q listed", reservedEntryIDs, ansiCControlEntryID)
	}
}

// bash keeps a `\c` that ends the string as the text `\c`, where zsh keeps
// `c`; zsh decodes its key escapes, `\C-x` and `\M-x` (and `\Cx`, `\Mx`
// without the dash), where bash keeps the text (dcn-2612100107381500).

// TestTrailingCAndKeyEscapesInAnsiCStringAreRefused: each is refused under
// the control escape's id in the same positions, with the same rewrite.
func TestTrailingCAndKeyEscapesInAnsiCStringAreRefused(t *testing.T) {
	for _, q := range []string{`$'a\c'`, `$'\c'`, `$'\C-a'`, `$'\M-a'`, `$'\M-\C-a'`, `$'\Cx'`, `$'\Mx'`, `$'\C-@'`, `$'\C-'`} {
		refusedInEveryPosition(t, q)
	}
}

// TestTrailingCDecodesAsBashReadsIt: bash 5.3 keeps a `\c` that ends an
// ANSI-C string as the two bytes `\c`.
func TestTrailingCDecodesAsBashReadsIt(t *testing.T) {
	for line, want := range map[string]string{`$'a\c'`: `a\c`, `$'\c'`: `\c`} {
		segs, err := tokenize(line)
		if err != nil || len(segs) != 1 || len(segs[0].tokens) != 1 || segs[0].tokens[0] != want {
			t.Errorf("tokenize(%q) = %+v, %v; want the one word %q", line, segs, err, want)
		}
	}
}

// refusedInEveryPosition checks that the ANSI-C string q is refused under
// ansiCControlEntryID wherever a shell decodes it, naming printf's octal
// escape.
func refusedInEveryPosition(t *testing.T, q string) {
	t.Helper()
	r := Defaults()
	for _, cmd := range []string{
		"/bin/echo /" + q + "tmp",
		"/bin/echo " + q,
		"v=" + q + "x; /bin/echo \"$v\"",
		"/bin/echo \"$(/bin/echo " + q + "x)\"",
		"bash -c \"/bin/echo /" + q + "tmp\"",
		"/bin/echo hi > out" + q + "x",
		"/bin/cat <<< " + q + "x",
		"[[ " + q + "x == x ]] && /bin/echo y",
		"/bin/echo ${X:-" + q + "tmp}",
		"/bin/echo \"${X:-" + q + "tmp}\"",
	} {
		d, err := r.Check(cmd)
		if err != nil {
			t.Fatalf("Check(%q): %v", cmd, err)
		}
		if d.Verdict != VerdictBlock || d.EntryID != ansiCControlEntryID {
			t.Errorf("Check(%q) = %s %q, matches %v, want block %q\n  %s",
				cmd, d.Verdict, d.EntryID, d.Matches, ansiCControlEntryID, d.Message)
			continue
		}
		for _, want := range []string{"`$'…'`", "`\\cX`", "bash", "zsh", "`printf '\\001'`"} {
			if !strings.Contains(d.Message, want) {
				t.Errorf("Check(%q) refusal does not carry %q:\n  %s", cmd, want, d.Message)
			}
		}
	}
}
