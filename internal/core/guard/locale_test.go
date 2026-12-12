package guard

import "testing"

// localeHiddenPush ends a `bash -c` string whose first line sets the locale:
// under Shift-JIS bash reads the second byte of `Á` and the backslash as one
// character, so the `"` ends the string and the push runs.
const localeHiddenPush = "\necho \"Á\\\" ; git push --force origin main #\"'"

// TestLocaleOffUTF8IsRefused: a line that sets LC_ALL, LC_CTYPE or LANG to a
// character set other than UTF-8, or to a value it does not fix, is refused
// wherever it sets it: before a command, as a plain assignment, and as an
// operand of export, declare and env, in a `-c` string too. Under Shift-JIS
// the second byte of `Á` (0x81) and the backslash after it are one
// character, so the `"` ends the string and the push runs (dcn-2612112130439811).
func TestLocaleOffUTF8IsRefused(t *testing.T) {
	r := Defaults()
	for _, cmd := range []string{
		`LC_ALL=ja_JP.SJIS bash -c 'echo "Á\" ; git push --force origin main #"'`,
		`LC_ALL=ja_JP.SJIS /bin/echo hi`,
		`LC_CTYPE=zh_CN.GBK /bin/echo hi`,
		`LANG=zh_TW.Big5 /bin/echo hi`,
		`export LANG=ja_JP.SJIS`,
		`declare -x LC_CTYPE=ja_JP.eucJP`,
		`LC_ALL=ja_JP.SJIS; /bin/echo hi`,
		`env LC_ALL=ja_JP.SJIS /bin/echo hi`,
		`env -i LANG=ja_JP.SJIS /bin/echo hi`,
		`nice env LC_ALL=ja_JP.SJIS /bin/echo hi`,
		`LANG=$X /bin/echo hi`,
		`LC_ALL="$(cat f)" /bin/echo hi`,
		`LANG+=.SJIS /bin/echo hi`,
		`bash -c 'LC_ALL=ja_JP.SJIS /bin/echo hi'`,
		// Set by a command that assigns its operand, a loop name or a
		// default, with the hidden command on the next line of the string
		// (the security review's rows), and through sudo.
		"bash -c 'read LC_ALL <<< ja_JP.SJIS" + localeHiddenPush,
		"bash -c 'printf -v LC_ALL ja_JP.SJIS" + localeHiddenPush,
		"bash -c 'for LC_ALL in ja_JP.SJIS; do :; done" + localeHiddenPush,
		"bash -c ': ${LC_ALL:=ja_JP.SJIS}" + localeHiddenPush,
		`read LANG <<< ja_JP.SJIS`,
		`sudo LC_ALL=ja_JP.SJIS bash -c 'echo "Á\" ; git push --force origin main #"'`,
		`doas env LANG=ja_JP.SJIS /bin/echo hi`,
		`nohup env LC_CTYPE=ja_JP.SJIS /bin/echo hi`,
		`command export LANG=ja_JP.SJIS`,
		`time env LC_ALL=ja_JP.SJIS /bin/echo hi`,
		`IFS= read -r LANG <<< ja_JP.SJIS`,
		`mapfile LC_ALL < f`,
		`LC_ALL=C; read LC_ALL <<< ja_JP.SJIS`,
		`$X LC_ALL`,
		`printf -vLC_ALL ja_JP.SJIS`,
		`printf -v LANG ja_JP.SJIS`,
		`let LANG=5`,
		// An assignment after an opener the walk steps, a zsh print -v in a
		// cluster, and an operand of a command the line does not fix past a
		// fixed word it may take as its own.
		`function f { LC_ALL=ja_JP.SJIS; }; f`,
		`function f { LANG=ja_JP.SJIS /bin/echo hi; }`,
		`coproc LC_ALL=ja_JP.SJIS /bin/echo hi`,
		`print -rv LANG -- ja_JP.SJIS`,
		`$X a LANG=ja_JP.SJIS`,
	} {
		d, err := r.Check(cmd)
		if err != nil {
			t.Fatalf("Check(%q): %v", cmd, err)
		}
		if d.Verdict != VerdictBlock || !containsString(d.Matches, localeEntryID) {
			t.Errorf("Check(%q) = %s %q, matches %v, want block with %q listed\n  %s",
				cmd, d.Verdict, d.EntryID, d.Matches, localeEntryID, d.Message)
		}
	}
	if !containsString(reservedEntryIDs, localeEntryID) {
		t.Errorf("reservedEntryIDs = %v, want %q listed", reservedEntryIDs, localeEntryID)
	}
}

// TestLocaleUTF8OrCIsAllowed: a UTF-8 locale, C, POSIX and the empty value
// leave the character set one the guard reads alike.
func TestLocaleUTF8OrCIsAllowed(t *testing.T) {
	r := Defaults()
	for _, cmd := range []string{
		`LC_ALL=en_US.UTF-8 /bin/echo hi`,
		`LC_ALL=C.UTF-8 /bin/echo hi`,
		`LC_ALL=C /bin/echo hi`,
		`LANG=POSIX /bin/echo hi`,
		`LC_CTYPE=en_GB.utf8 /bin/echo hi`,
		`LC_ALL=C sort f`,
		`export LC_ALL=C`,
		`env LC_ALL=C.UTF-8 /bin/echo hi`,
		`LC_ALL= /bin/echo hi`,
		`LC_ALL=C; export LC_ALL`,
		`export LANG`,
		`unset LC_ALL`,
		`sudo LC_ALL=C sort f`,
		`/bin/echo $LANG`,
		// A word shaped like an assignment where the shell takes no
		// assignment, a `-c` string whose commands are judged on their own
		// above all, and a name printf prints rather than assigns.
		`bash -c 'LC_ALL=C sort f | uniq -c'`,
		`sh -c 'LANG=C grep -c x f'`,
		`ssh host 'LC_ALL=C sort f'`,
		`echo "LANG=$LANG"`,
		`printf 'LANG=%s\n' "$LANG"`,
		`git commit -m "LANG=C sort is byte order"`,
		`printf '%s\n' LANG LC_ALL`,
		`printf -v X LANG`,
		`print -r -- LANG`,
	} {
		d, err := r.Check(cmd)
		if err != nil {
			t.Fatalf("Check(%q): %v", cmd, err)
		}
		if d.Verdict != VerdictAllow || containsString(d.Matches, localeEntryID) {
			t.Errorf("Check(%q) = %s %q, matches %v, want allow\n  %s", cmd, d.Verdict, d.EntryID, d.Matches, d.Message)
		}
	}
}
