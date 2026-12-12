package guard

import (
	"strings"
	"testing"
)

// The shells read a `'` straight after `$$` apart: bash 5.3 reads the pid and
// a plain single-quoted string, whose `\'` ends it; zsh 5.9 the pid and an
// ANSI-C string, whose `\'` does not; and bash 3.2 the first at the top level
// and the second inside `$(…)` and `${…}` (dcn-2612112130439811, correcting
// dcn-2612111956572203). No one reading is right for all three, so the guard
// refuses the quote, and `"$$"'…'` is the rewrite.

// TestQuoteStraightAfterThePidIsRefused: wherever such a quote stands, and
// however many `$`s pair before it, the line is refused, the command one of
// the shells runs after it included; an escaped `$` or a third `$` before
// the quote still opens an ANSI-C string, and the pid before any other byte
// is read as before.
func TestQuoteStraightAfterThePidIsRefused(t *testing.T) {
	r := Defaults()
	for _, cmd := range []string{
		`echo $$'\' ; git push --force origin main #'`,
		`bash -c "echo \$\$'\\' ; git push --force origin main #'"`,
		`echo $(echo $$'\' ) ; git push --force origin main #')`,
		`echo ${X:-$$'\'} ; git push --force origin main #'}`,
		"echo $\\\n$'\\' ; git push --force origin main #'",
		`echo $$'a\'' ; git push --force origin main \'`,
		`echo $(echo $$'a\'' ; git push --force origin main \')`,
		`echo ${X:-$$'a\''} ; git push --force origin main \'}`,
		`echo $$$$'a\'' ; git push --force origin main \'`,
		`echo $$'\'' ; git push --force origin main ; echo '\'`,
		`echo $$$$'\'' ; git push --force origin main ; echo '\'`,
		`echo $#$$'\'' ; git push --force origin main ; echo '\'`,
		`echo ${X:-$$'\''} ; git push --force origin main ; echo '\'}`,
		`echo $(echo $$'\'' ) ; git push --force origin main #'\')`,
	} {
		d, err := r.Check(cmd)
		if err != nil {
			t.Fatalf("Check(%q): %v", cmd, err)
		}
		if d.Verdict != VerdictBlock {
			t.Errorf("Check(%q) = %s %q, matches %v, want block\n  %s", cmd, d.Verdict, d.EntryID, d.Matches, d.Message)
		}
	}
	for _, cmd := range []string{
		`/bin/echo $$'a\x41b'`,
		`/bin/echo \\$$'a\x41b'`,
		`/bin/echo $$$$'x'`,
		`/bin/echo $#$$'x'`,
		`/bin/echo ${X:-$$'x'}`,
		`/bin/echo "${X:-$$'x'}"`,
		`/bin/echo "$(/bin/echo $$'x')"`,
		`/bin/echo hi > out$$'x'`,
		`/bin/echo ${X#$$'x'}`,
		"/bin/echo $$\\\n'x'",
	} {
		d, err := r.Check(cmd)
		if err != nil {
			t.Fatalf("Check(%q): %v", cmd, err)
		}
		if d.Verdict != VerdictBlock || !containsString(d.Matches, pidQuoteEntryID) && !containsString(d.Matches, substitutionEntryID) {
			t.Errorf("Check(%q) = %s %q, matches %v, want block with %q listed\n  %s",
				cmd, d.Verdict, d.EntryID, d.Matches, pidQuoteEntryID, d.Message)
		}
	}
	d, err := r.Check(`/bin/echo $$'x'`)
	if err != nil || d.EntryID != pidQuoteEntryID || !strings.Contains(d.Message, "`\"$$\"'…'`") {
		t.Errorf("Check of the pid and a quote = %+v, %v; want %q naming `\"$$\"'…'`", d, err, pidQuoteEntryID)
	}
	for _, cmd := range []string{
		`/bin/echo "$$"'x'`, `/bin/echo "$$'x'"`, `/bin/echo $${X}`, `/bin/echo $$"x"`, `/bin/echo \$$'x'`, `/bin/echo $$$'x'`,
	} {
		if d, err := r.Check(cmd); err != nil || d.Verdict != VerdictAllow {
			t.Errorf("Check(%q) = %s %q, %v; want allow\n  %s", cmd, d.Verdict, d.EntryID, err, d.Message)
		}
	}
	for line, want := range map[string]string{
		`/bin/echo \$$'a\x41b'`: `$aAb`,
		`/bin/echo $$$'a\x41b'`: `$$aAb`,
	} {
		segs, err := tokenize(line)
		if err != nil || len(segs) != 1 || len(segs[0].tokens) != 2 || segs[0].tokens[1] != want {
			t.Errorf("tokenize(%q) = %+v, %v; want the word %q", line, segs, err, want)
		}
	}
}

// TestEveryScannerFindsAQuoteStraightAfterThePid: the shape is found by each
// reader that recognises an ANSI-C string, and the id is reserved.
func TestEveryScannerFindsAQuoteStraightAfterThePid(t *testing.T) {
	if got, want := ansiCShapeIn(`$$'x'`, false), ansiCShape(ansiCPidQuote); got != want {
		t.Errorf("ansiCShapeIn of the pid and a quote = %d, want %d", got, want)
	}
	if got := ansiCShapeIn(`\$$'\cA'`, false); got != ansiCShape(ansiCControl) {
		t.Errorf("ansiCShapeIn of an escaped $ and an ANSI-C string = %d, want the control escape's shape", got)
	}
	if got := hostUnreadableInWord(`out$$'x'`); got != ansiCShape(ansiCPidQuote) {
		t.Errorf("hostUnreadableInWord of the pid and a quote = %d, want its shape", got)
	}
	if got := spellWord(`$$'x'`, 0, false); len(got) != 1 || got[0] != spellCapped {
		t.Errorf("spellWord of the pid and a quote = %q, want the capped spelling", got)
	}
	if !containsString(reservedEntryIDs, pidQuoteEntryID) {
		t.Errorf("reservedEntryIDs = %v, want %q listed", reservedEntryIDs, pidQuoteEntryID)
	}
}
