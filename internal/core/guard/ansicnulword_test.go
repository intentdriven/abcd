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
		`/bin/echo $'\x41' $'\101' $'\x7f' $'\177'`,
		`/bin/echo $'\01'x`,
		`/bin/echo $'\\0'tmp`,
		`/bin/echo $'\n' $'\t' $'\e[31m' $'\033[0m' $'\x1b[0m' $'é'`,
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

// bash 5.3, bash 3.2 and zsh 5.9 decode only some escapes alike, and the guard
// accepts those alone (dcn-2612111827590586): every other escape is refused,
// since one shell decodes it and the other keeps it, or cuts the word at a
// NUL.

// TestEscapeOffTheAllowListIsRefused: an unknown escape, which zsh decodes to
// its character and bash keeps with the backslash; `\x`, `\u` or `\U` with no
// hex digit, which zsh reads as a NUL; bash's braced `\x{HH}`; and a `\U`
// value past the last code point, which bash 5.3 drops, are refused.
func TestEscapeOffTheAllowListIsRefused(t *testing.T) {
	r := Defaults()
	for _, cmd := range []string{
		`git push $'\-\-force' origin main`,
		`git $'\p'ush --force origin main`,
		`rm -rf $'\/'`,
		`rm -rf ~/$'\x'tmp/x`,
		`git push $'\x{2d}\x{2d}force' origin main`,
		`rm -rf ~/$'\UFFFFFFFF'`,
		`git push $'-\UFFFFFFFF-force' origin main`,
		`/bin/echo $'\x' $'\u'`,
		`git push ${X:-$'\-\-force'} origin main`,
		`/bin/sh -c "eval \$'echo \u0023 ; git push --force origin main'"`,
		`git push $'\u002d\u002dforce' origin main`,
		`/bin/echo $'\xff' $'\377'`,
	} {
		d, err := r.Check(cmd)
		if err != nil {
			t.Fatalf("Check(%q): %v", cmd, err)
		}
		if d.Verdict != VerdictBlock || !containsString(d.Matches, ansiCControlEntryID) {
			t.Errorf("Check(%q) = %s %q, matches %v, want block with %q listed\n  %s",
				cmd, d.Verdict, d.EntryID, d.Matches, ansiCControlEntryID, d.Message)
		}
	}
	for _, q := range []string{`$'\-'`, `$'\/'`, `$'\p'`, `$'\x'`, `$'\xg'`, `$'\x{2d}'`, `$'\u'`, `$'\u41'`, `$'\u0041'`, `$'\u00e9'`, `$'\ud800'`, `$'\x80'`, `$'\200'`, `$'\777'`, `$'\U41'`, `$'\U0001F600'`, `$'\UFFFFFFFF'`, `$'\ '`} {
		refusedInEveryPosition(t, q)
	}
}

// TestAnsiCEscapeAllowList: the escapes measured alike in bash 5.3.9, bash
// 3.2.57 and zsh 5.9 on 11 Dec are on the list, and those any of them reads
// apart are off it. bash 3.2 keeps every `\u` and `\U` as text, and a byte
// of 0x80 or more reads by the locale (dcn-2612111956572203).
func TestAnsiCEscapeAllowList(t *testing.T) {
	for _, esc := range []string{
		`\a`, `\b`, `\e`, `\E`, `\f`, `\n`, `\r`, `\t`, `\v`, `\\`, `\'`, `\"`, `\?`,
		`\1`, `\01`, `\101`, `\177`, `\401`, `\0101`, `\18`, `\033`,
		`\x1`, `\x41`, `\x4g`, `\x414`, `\x7f`, `\x1b`,
	} {
		if !ansiCEscapeAlike(esc, 1) {
			t.Errorf("ansiCEscapeAlike(%q) = false, want true", esc)
		}
	}
	for _, esc := range []string{
		`\-`, `\/`, `\p`, `\ `, `\c`, `\cA`, `\C-a`, `\M-a`, `\x`, `\xg`, `\x{2d}`,
		`\u`, `\u4`, `\u41`, `\u041`, `\ud800`, `\uDFFF`, `\U41`, `\U00000041`, `\UFFFFFFFF`,
		`\u0041`, `\u00e9`, `\u20ac`, `\uFFFF`, `\u00411`,
		`\200`, `\377`, `\777`, `\x80`, `\xff`, `\xFF`,
	} {
		if ansiCEscapeAlike(esc, 1) {
			t.Errorf("ansiCEscapeAlike(%q) = true, want false", esc)
		}
	}
}

// TestSpellWordRefusesAnAnsiCStringTheShellsReadApart: a parameter's default
// holding such a string spells past the bound, which refuses, should the
// tokenizer's own reading of the body ever miss it; one both shells read
// alike spells its bytes.
func TestSpellWordRefusesAnAnsiCStringTheShellsReadApart(t *testing.T) {
	for _, w := range []string{`$'\-\-force'`, `x$'\cA'`, `$'\x'tmp`, `$'\UFFFFFFFF'`, `$'\0'tmp`} {
		if got := spellWord(w, 0, false); len(got) != 1 || got[0] != spellCapped {
			t.Errorf("spellWord(%q) = %q, want the capped spelling", w, got)
		}
	}
	if got := spellWord(`$'\x2f'tmp`, 0, false); len(got) != 1 || got[0] != "/tmp" {
		t.Errorf("spellWord(%q) = %q, want [\"/tmp\"]", `$'\x2f'tmp`, got)
	}
}

// bash 3.2, bash 5.3 and zsh 5.9 read `$$` as the pid before whatever follows
// it, so `$$'…'` is the pid and a plain single-quoted string, whose `\'` ends
// it, never a `$` and an ANSI-C string (dcn-2612111956572203).

// TestPidBeforeAQuoteIsNotAnAnsiCString: a command after such a string is
// read, wherever the string stands, and an escaped `$` or a third `$` before
// the quote still opens an ANSI-C string.
func TestPidBeforeAQuoteIsNotAnAnsiCString(t *testing.T) {
	r := Defaults()
	for _, cmd := range []string{
		`echo $$'\' ; git push --force origin main #'`,
		`bash -c "echo \$\$'\\' ; git push --force origin main #'"`,
		`echo $(echo $$'\' ) ; git push --force origin main #')`,
		`echo ${X:-$$'\'} ; git push --force origin main #'}`,
		"echo $\\\n$'\\' ; git push --force origin main #'",
	} {
		d, err := r.Check(cmd)
		if err != nil {
			t.Fatalf("Check(%q): %v", cmd, err)
		}
		if d.Verdict != VerdictBlock {
			t.Errorf("Check(%q) = %s %q, matches %v, want block\n  %s", cmd, d.Verdict, d.EntryID, d.Matches, d.Message)
		}
	}
	for line, want := range map[string]string{
		`/bin/echo $$'a\x41b'`:   `$$a\x41b`,
		`/bin/echo \$$'a\x41b'`:  `$aAb`,
		`/bin/echo $$$'a\x41b'`:  `$$aAb`,
		`/bin/echo \\$$'a\x41b'`: `\$$a\x41b`,
	} {
		segs, err := tokenize(line)
		if err != nil || len(segs) != 1 || len(segs[0].tokens) != 2 || segs[0].tokens[1] != want {
			t.Errorf("tokenize(%q) = %+v, %v; want the word %q", line, segs, err, want)
		}
	}
	if got := ansiCShapeIn(`$$'\cA'`, false); got != 0 {
		t.Errorf("ansiCShapeIn of the pid and a quoted string = %d, want 0", got)
	}
	if got := ansiCShapeIn(`\$$'\cA'`, false); got == 0 {
		t.Errorf("ansiCShapeIn of an escaped $ and an ANSI-C string = 0, want its shape")
	}
}
