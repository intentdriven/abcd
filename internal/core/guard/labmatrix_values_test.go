package guard

import (
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// labValueLines is lines with @H@ for abcd's home folder, @L@ for the lab in
// it the tests hold, and @S@ for that lab's state directory below its home.
func labValueLines(reg Registry, lines []string) []string {
	home := abcdhome.Path(reg.files.home)
	lab := "lab-261210101010-abcdef1"
	r := strings.NewReplacer(
		"@L@", home+"/lab/"+labTestSHA+"/"+lab,
		"@H@", home,
		"@S@", "lab/"+labTestSHA+"/"+lab+"/state",
	)
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = r.Replace(l)
	}
	return out
}

// wantLabBlock fails t for each line Check does not refuse through the lab
// matrix store's rule.
func wantLabBlock(t *testing.T, reg Registry, lines []string) {
	t.Helper()
	for _, cmd := range labValueLines(reg, lines) {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
}

// TestAZshValueIsAValueNotItsBytes: zsh reads more than a name after a `$`:
// every digit of a positional (`$10`), a modifier (`$x:l`, `$x:h`, `:t`,
// `:r`), a subscript (`$a[1]`, `$argv[1]`, `$@[2]`), and a value inside a
// bracket expression (`sta[$x]e`). Each is a value whose bytes the line does
// not fix, so a component holding one can be state or matrix as its braced
// twin can, and the write is refused.
func TestAZshValueIsAValueNotItsBytes(t *testing.T) {
	reg, _, _ := labWithState(t)
	wantLabBlock(t, reg, []string{
		`set -- 1 2 3 4 5 6 7 8 9 state matrix; cp /tmp/r/run.json @L@/$10/$11/r/run.json`,
		`cp /tmp/r/run.json @L@/$10/matrix/r/run.json`,
		`cp /tmp/r/run.json @L@/state/$12/r/run.json`,
		`cp -R /tmp/prep/matrix @L@/$10/`,
		`cp /tmp/r/run.json @L@/$x:l/matrix/r/run.json`,
		`cp /tmp/r/run.json @L@/$x:h/matrix/r/run.json`,
		`cp /tmp/r/run.json @L@/$x:h:t/matrix/r/run.json`,
		`cp /tmp/r/run.json @L@/$x:t/matrix/r/run.json`,
		`cp /tmp/r/run.json @L@/$x:r/matrix/r/run.json`,
		`mkdir -p @L@/$x:l/matrix/r6`,
		`a=(state matrix); cp /tmp/r/run.json @L@/$a[1]/$a[2]/r/run.json`,
		`cp /tmp/r/run.json @L@/s$a[1]e/m$a[2]x/r/run.json`,
		`cp /tmp/r/run.json @L@/$argv[1]/matrix/r/run.json`,
		`cp /tmp/r/run.json @L@/state/$@[2]/r/run.json`,
		`cp /tmp/r/run.json @L@/sta[$x]e/matrix/r/`,
		`cp -R /tmp/prep/matrix @L@/sta[$x]e/`,
		`cp /tmp/r/run.json @L@/state/matri[$x]/r/`,
		`cd @L@; cp /tmp/r/run.json $x:l/matrix/r/run.json`,
		`cd @L@; cp /tmp/r/run.json $10/matrix/r/run.json`,
		`cd $D; cp /tmp/r/run.json $x:l/matrix/r/run.json`,
		`cd $D; cp /tmp/r/run.json state/$a[2]/r/run.json`,
	})
}

// TestAValueThatCanHoldASlashStandsForAnyComponents: where a word otherwise
// names abcd's home folder and its lab store, a value whose expansion can
// hold a `/` (a whole-component `$e`, `${x:-…}`, `${x:+…}`, `${x/…/…}`, a
// substitution, `$OLDPWD`) can stand for any number of components, so the
// write it may place in the matrix records is refused; only the trims `%`,
// `%%`, `#` and `##` add no `/` of their own.
func TestAValueThatCanHoldASlashStandsForAnyComponents(t *testing.T) {
	reg, _, _ := labWithState(t)
	wantLabBlock(t, reg, []string{
		`cp /tmp/r/run.json @H@/lab/$e/@S@/matrix/r/run.json`,
		`cp /tmp/r/run.json @L@/${x:-state/matrix}/r/run.json`,
		`cp /tmp/r/run.json @H@/${x:-lab/` + labTestSHA + `/lab-261210101010-abcdef1/state}/matrix/r/run.json`,
		`echo x > @L@/${nope:-state/matrix}/r.json`,
		`x=1; echo x > @L@/state${x:+/}matrix/r.json`,
		`echo x > @L@/state${x:+/}matrix/r.json`,
		"echo x > @L@/state`echo /`matrix/r.json",
		`echo x > @L@/state$(echo /)matrix/r.json`,
		`echo x > @L@/state${x/a/\/}matrix/r.json`,
		`cd @H@; cd /tmp; cd $OLDPWD/@S@ && cp /tmp/r/run.json matrix/r/run.json`,
		`cp /tmp/r/run.json @L@/$e/state/matrix/r/run.json`,
		`cp /tmp/r/run.json @L@/state/$e/matrix/r/run.json`,
		`cp /tmp/r/run.json @H@/lab/$OLDPWD/@S@/matrix/r/run.json`,
		`cp /tmp/r/run.json @H@/lab/${x:+a/b}/lab-261210101010-abcdef1/state/matrix/r/run.json`,
	})
}

// TestACaseAfterCoprocRepeatOrAlwaysKeepsItsGroupOpen: a case at a command's
// start after coproc (with or without its NAME), after zsh's `repeat N` and
// inside an `always` block is a case too, so its arm's `)` closes no group,
// and the group's cd into abcd's home folder holds for the relative cd and the
// plant after it.
func TestACaseAfterCoprocRepeatOrAlwaysKeepsItsGroupOpen(t *testing.T) {
	reg, _, _ := labWithState(t)
	tail := `cd @S@; cp /tmp/r/run.json matrix/r/run.json )`
	var lines []string
	for _, c := range []string{
		`coproc case x in x) :;; esac`,
		`coproc { case x in x) :;; esac; }`,
		`time coproc case x in x) :;; esac`,
		`coproc NAME case x in x) :;; esac`,
		`repeat 1 case x in x) :;; esac`,
		`{ : } always { case x in x) :;; esac }`,
	} {
		lines = append(lines, `( cd @H@; `+c+`; `+tail)
	}
	wantLabBlock(t, reg, lines)
}

// TestAGroupTheLineCannotCloseSwallowsNoCd: a `(` glued inside a word
// (`echo a(b`) opens no group to bash and is a pattern to zsh, which ends the
// word at the `;` under noglob; a reading that cannot balance such a group
// reads the rest of the line with every place unfixed, so the cd into abcd's
// home folder after it is not lost and the plant is refused.
func TestAGroupTheLineCannotCloseSwallowsNoCd(t *testing.T) {
	reg, _, _ := labWithState(t)
	wantLabBlock(t, reg, []string{
		`setopt noglob; echo a(b ; cd @H@; case y in y) : ;; esac ; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`echo a(b ; cd @H@; case y in y) : ;; esac ; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`setopt noglob; echo a(b ; cd @H@; case y in y) : ;; esac ; cd @S@; mkdir -p matrix/r8`,
	})
	for _, cmd := range []string{`echo a(b)`, `ls *(.)`, `echo a(b|c)d > out.txt`} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err)
		}
	}
}

// TestAWriteThroughValuesThatSpellNoStoreIsNotRefused: a value followed by a
// bare `*` cannot spell state then matrix, and two values glued in one
// component (`$DESTDIR$PREFIX`) name neither abcd's home folder nor its lab
// store, as their braced twins do not. So the everyday chmod of a folder's
// files and an install into a prefix are not refused as writes into the
// matrix records, from a repository, a worktree in the store or the
// temporary folder.
func TestAWriteThroughValuesThatSpellNoStoreIsNotRefused(t *testing.T) {
	_, regs := labWalkRegistries(t)
	for _, r := range regs {
		for _, cmd := range []string{
			`chmod +x "$BIN"/*`,
			`chown -R "$USER" "$DATA"/*`,
			`touch "$DIR"/*`,
			`for d in */; do chmod +x "$d"/*; done`,
			`chmod +x "$ROOT"/*/bin/*`,
			`d=build; chmod +x "$d"/*`,
			`cp app "$DESTDIR$PREFIX/$NAME$EXT"`,
			`cat "$a$b/$c$d" > "$out"`,
			`install -m 755 app "$DESTDIR$bindir/$name$EXEEXT"`,
			`mkdir -p "$DESTDIR$PREFIX/$NAME$VER"`,
			`mv "$f" "$dir$sub/$base$ext"`,
			`diff "$a$b/$c$d" "$e" > "$out.diff"`,
			`mv "$f" "${dir}${sub}/${base}${ext}"`,
		} {
			if d, err := r.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
				t.Errorf("from %s: Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", r.files.dir, cmd, d.Verdict, d.EntryID, err, d.Why)
			}
		}
	}
}

// TestAComponentWithBytesOfItsOwnIsNoBareValue: a glob beside a value
// (`$a*`), a quoted `$'…'` and `$PWD` with zsh's `:h` modifiers spell bytes
// or a place of their own, so they are not read as two values alone, or as a
// value alone that names nothing: a write their components can spell into
// the matrix records is refused, from a worktree in the store as well.
func TestAComponentWithBytesOfItsOwnIsNoBareValue(t *testing.T) {
	reg, _, _ := labWithState(t)
	wantLabBlock(t, reg, []string{
		`cd $D; cp /tmp/r/run.json $a*/$b*/r/`,
		`cp -R /tmp/prep/matrix ~/$'.abcd.noinde\170'/lab/` + labTestSHA + `/lab-261210101010-abcdef1/state`,
	})
	wt := worktreeInStore(t)
	wantLabBlock(t, wt, []string{
		`cp -R /tmp/prep $PWD:h:h:h/lab/` + labTestSHA + `/lab-new`,
		`cp -R /tmp/prep/matrix $PWD:h:h:h/lab/` + labTestSHA + `/lab-261210101010-abcdef1/state`,
	})
}

// TestReadingALineOfValuesClosesEachValueOnce: a backtick that closes one
// opened inside a substitution opens none of its own, so the substitution
// closes where its `)` stands and the line is read to its end, however the
// values in it nest and close.
func TestReadingALineOfValuesClosesEachValueOnce(t *testing.T) {
	for line, want := range map[string][]string{
		"echo $( `a`)x":                         {"echo", "a", "\x00x"},
		"echo $( `a`b`c`)x > y":                 {"echo", "a", "c", "b\x00", "\x00x", "y"},
		"echo ${x:- `a`}/y; echo $( `a` `b`)/z": {"echo", "x:-", "a", "\x00/y", "echo", "a", "b", "\x00/z"},
		"echo $(a `b` c`d` e)/state/matrix":     {"echo", "a", "b", "d", "c\x00", "e", "\x00/state/matrix"},
		"echo `a $(b`c`) d`/e":                  {"echo", "a", "c", "b\x00", "\x00", "/e", "d\x00"},
		"echo $( ) ) ) `` ${ } } }":             {"echo", "\x00", "\x00", "}", "}"},
	} {
		if got := lineWords(line); !slices.Equal(got, want) {
			t.Errorf("lineWords(%q) = %q; want %q", line, got, want)
		}
	}
	reg, _, _ := labWithState(t)
	for _, cmd := range []string{"echo $( `a`)x > out.txt", "x=$( `a`b`c`); echo hi > y.txt"} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err)
		}
	}
}

// TestAValueTheLineSetsToANameIsThatName: a value the line itself sets to a
// plain name (an assignment, a for list), before any use and in its own
// shell, stands for exactly that name in a write's target, as the same name
// written there does: so writing a lab's own folders through it is not
// refused, from a repository, a worktree in the store or the temporary
// folder. A value set to state, or to a text holding a `/`, is still read
// as what it holds, and one the line may not have set where it is used (a
// prefix to a command, a use before the assignment, an assignment behind
// `&&` the use does not follow by `&&` alone, in a pipe, a group or the
// background, one a builtin, an eval or a loop's body may change, or one a
// string another shell runs reads) is read as any value.
func TestAValueTheLineSetsToANameIsThatName(t *testing.T) {
	reg, regs := labWalkRegistries(t)
	for _, r := range regs {
		for _, cmd := range labValueLines(r, []string{
			`v=harvest; cp notes.md @L@/$v/notes.md`,
			`name=draft; cp report.html @L@/$name/report.html`,
			`name=draft; echo x > @L@/$name/report.html`,
			`for v in v1 v2; do cp out.html @L@/$v/index.html; done`,
			`for v in v1 v2; do echo x > @L@/$v/index.html; done`,
			`name=draft; cp report.html "@L@/${name}/report.html"`,
			`v=harvest; w=x; cp notes.md @L@/$v$w/matrix/notes.md`,
		}) {
			if d, err := r.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
				t.Errorf("from %s: Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", r.files.dir, cmd, d.Verdict, d.EntryID, err, d.Why)
			}
		}
	}
	wantLabBlock(t, reg, []string{
		`v=state/matrix/r; cp r.json @L@/$v/run.json`,
		`v=state; cp r.json @L@/$v/matrix/r/run.json`,
		`v=state; echo x > @L@/$v/matrix/r/run.json`,
		`export v=state; echo x > @L@/$v/matrix/r/run.json`,
		`export name=draft; echo x > @L@/$name/report.html`,
		`for v in harvest state; do cp r.json @L@/$v/matrix/r/run.json; done`,
		`v=state; w=matrix; cp F @L@/$v/$w/r/run.json`,
		`v=harvest cp F @L@/$v/r/run.json`,
		`cp F @L@/$v/r/run.json; v=harvest`,
		`false && v=harvest; cp F @L@/$v/r/run.json`,
		`v=harvest; for i in 1 2; do cp F @L@/$v/r/run.json; v=state/matrix; done`,
		`v=harvest; for i in 1 2; do v=state/matrix; cp F @L@/$v/r/run.json; done`,
		`v=harvest; read v; cp F @L@/$v/r/run.json`,
		`v=harvest; printf -v v %s state/matrix; cp F @L@/$v/r/run.json`,
		`v=harvest; eval 'v=state/matrix'; cp F @L@/$v/r/run.json`,
		`v=harvest; sh -c 'cp F @L@/$v/r/run.json'`,
		`v=harvest; cp F @L@/$v:h/r/run.json`,
		`v=harvest; cp F @L@/${v:-state/matrix}/r/run.json`,
		`v=harvest | true; cp F @L@/$v/r/run.json`,
		`(v=harvest); cp F @L@/$v/r/run.json`,
		`v=harvest & cp F @L@/$v/r/run.json`,
		`v=harvest; cp F @L@/$v/$w/r/run.json`,
	})
}

// TestAPlacedValueHoldsAcrossTheCommandList: a value the line sets to a plain
// name stands for that name across the whole ordinary command list, a `;`, a
// newline, `&&`, `||`, a pipe, if/then/fi and the bodies of for and
// while loops, and after a leading `cd …&&`: the write is not refused, from a
// repository, a worktree in the store or the temporary folder.
func TestAPlacedValueHoldsAcrossTheCommandList(t *testing.T) {
	_, regs := labWalkRegistries(t)
	for _, r := range regs {
		wantNotLabBlock(t, r, []string{
			`v=harvest; cp notes.md @L@/$v/notes.md || echo failed`,
			`v=harvest; cp notes.md @L@/$v/notes.md | tee /tmp/log`,
			`for v in v1 v2; do cp out.html @L@/$v/index.html || exit 1; done`,
			`for v in v1 v2; do if [ -f out.html ]; then cp out.html @L@/$v/index.html; fi; done`,
			`cd /tmp/site && for v in v1 v2; do cp out.html @L@/$v/index.html; done`,
			`make build && for v in v1 v2; do cp out.html @L@/$v/index.html; done`,
			`set -e; for v in v1 v2; do cp out.html @L@/$v/index.html; done`,
			`mkdir -p /tmp/o && name=draft && cp report.html @L@/$name/report.html`,
			`cd @L@ && for v in v1 v2; do mkdir -p $v; done`,
			`set -euo pipefail; for v in v1 v2; do cp out.html @L@/$v/index.html; done`,
			`for v in v1 v2; do while [ ! -f out-$v.html ]; do make $v; done; cp out-$v.html @L@/$v/index.html; done`,
			"v=harvest\ncp notes.md @L@/$v/notes.md",
		})
	}
}

// TestAPlacedValueFailsClosed: a value the line sets stands for its text only
// where nothing else on the line could change it, so a line holding a
// command word that is not a plain unquoted literal (a quote inside it, a
// value), any builtin that sets a variable or runs text in this shell however
// it is spelled, an arithmetic assignment or one inside `${…}`, a branch or a
// loop that may set it otherwise, or a use the line is not sure follows the
// assignment places nothing: the value is read as any value, and the write
// into the records is refused.
func TestAPlacedValueFailsClosed(t *testing.T) {
	reg, _ := labWalkRegistries(t)
	wantLabBlock(t, reg, []string{
		`v=harvest; e'v'al v=state/matrix/r; cp r.json @L@/$v/run.json`,
		`v=harvest; ev""al v=state/matrix/r; cp r.json @L@/$v/run.json`,
		`v=harvest; re'a'd v < /tmp/x; cp r.json @L@/$v/run.json`,
		`v=harvest; pr''intf -v v state/matrix/r; cp r.json @L@/$v/run.json`,
		`v=harvest; s'o'urce /tmp/x.sh; cp r.json @L@/$v/run.json`,
		`c=eval; v=harvest; $c v=state/matrix/r; cp r.json @L@/$v/run.json`,
		`export name=draft; cp report.html @L@/$name/report.html`,
	})
	for _, line := range []string{
		`v=harvest; "eval" v=x; cp a $v`, `v=harvest; '.' /tmp/x.sh; cp a $v`, `v=harvest; . /tmp/x.sh; cp a $v`,
		`v=harvest; ev?l v=x; cp a $v`, `v=harvest; [e]val v=x; cp a $v`, `v=harvest; - eval v=x; cp a $v`,
		`v=harvest; builtin eval v=x; cp a $v`, `v=harvest; command eval v=x; cp a $v`,
		`v=harvest; declare v=x; cp a $v`, `v=harvest; typeset v=x; cp a $v`, `v=harvest; local v=x; cp a $v`,
		`v=harvest; export v; cp a $v`, `v=harvest; readonly v; cp a $v`, `v=harvest; mapfile v < x; cp a $v`,
		`v=harvest; readarray v < x; cp a $v`, `v=harvest; let v=1; cp a $v`, `v=harvest; unset v; cp a $v`,
		`v=harvest; set -A v x; cp a $v`, `v=harvest; set -- x; cp a $v`, `v=harvest; alias cp=x; cp a $v`,
		`v=harvest; trap 'v=x' DEBUG; cp a $v`, `v=harvest; getopts a v; cp a $v`, `v=harvest; exec 3<x; cp a $v`,
		`v=harvest; print -v v x; cp a $v`, `v=harvest; : ${v:=x}; cp a $v`, `v=harvest; (( v = 1 )); cp a $v`,
		`v=harvest; : $[v=1]; cp a $v`, `v=harvest; coproc cat; cp a $v`, `v=harvest; function f { v=x; }; cp a $v`,
		`v=harvest; if [[ -n x ]] eval v=x; cp a $v`, `v=harvest; IFS=r; cp a $v`,
		`if true; then v=harvest; fi; cp a $v`, `true || v=harvest; cp a $v`, `false && v=harvest || cp a $v`,
		`true && v=harvest; cp a $v`, `v=harvest | cat; cp a $v`, `true | v=harvest; cp a $v`,
		`for x in a; do v=harvest; done; cp a $v`, `for v in; do :; done; cp a $v`, `cp a $v; v=harvest`,
		`v=harvest cp a $v`, "v=harvest && # x\ncp a $v", `v=harvest; cp a $v # don't`, `v=harvest; cp a $v & v=x`,
	} {
		if got := linePlacedValues(line); got["v"] != nil {
			t.Errorf("linePlacedValues(%q) = %q; want no value placed for v", line, got)
		}
	}
	if got := linePlacedValues(strings.Repeat("if true; then :; fi; ", 300) + "v=harvest; cp a $v"); got != nil {
		t.Errorf("linePlacedValues of a line opening 300 blocks = %q; want nothing placed", got)
	}
	for line, want := range map[string][]string{
		`v=harvest; if true; then v=draft; fi; cp a $v`:          {"harvest", "draft"},
		`for v in a b; do for w in c; do cp x $v/$w; done; done`: {"a", "b"},
		`v=harvest >/dev/null; cp a $v`:                          {"harvest"},
	} {
		if got := linePlacedValues(line)["v"]; !slices.Equal(got, want) {
			t.Errorf("linePlacedValues(%q)[v] = %q; want %q", line, got, want)
		}
	}
}

// TestAPlacedValueIsLeftByWhatAssignsNothing: on a line of constructs the
// reading models, only a command word that can set a variable, or syntax
// that starts a subshell, a function or an assignment, keeps a line's values
// from being placed. printf and print without -v, stat, time, wait without
// -p, hash, a word such as read or exec handed to a command, a `(` inside
// quotes, a `$(…)` whose body assigns nothing and a brace expansion change
// no variable, so a loop writing each of a lab's own folders is left
// alone from a repository, a worktree in the store or the temporary folder.
func TestAPlacedValueIsLeftByWhatAssignsNothing(t *testing.T) {
	_, regs := labWalkRegistries(t)
	for _, r := range regs {
		wantNotLabBlock(t, r, []string{
			`for v in v1 v2; do printf 'copying %s\n' $v; cp out.html @L@/$v/index.html; done`,
			`v=harvest; cp notes.md @L@/$v/notes.md; echo "copied at $(date)"`,
			`for v in v1 v2; do cp "$(git rev-parse --show-toplevel)/out.html" @L@/$v/index.html; done`,
			`v=harvest; cp notes.md @L@/$v/notes.md; stat @L@/$v/notes.md`,
			`v=harvest; grep -n read notes.md; cp notes.md @L@/$v/notes.md`,
			`v=harvest; cp notes.md @L@/$v/notes.md; docker exec c ls`,
			`v=harvest; cp notes.md @L@/$v/notes.md; time ls`,
			`v=harvest; time cp notes.md @L@/$v/notes.md`,
			`v=harvest; cp notes.md @L@/$v/notes.md; wait`,
			`v=harvest; echo "a (b) c"; cp notes.md @L@/$v/notes.md`,
			`v=harvest; print -r -- copying $v; cp notes.md @L@/$v/notes.md`,
			`v=harvest; mkdir -p /tmp/{a,b}; cp notes.md @L@/$v/notes.md`,
			"v=harvest; cat > /tmp/n.md <<'EOF'\n(x) `y` ${z:=w}\nEOF\ncp /tmp/n.md @L@/$v/notes.md",
		})
		// A comment and a backslash-newline are not modelled, so on a line
		// holding one no value is placed; a here-document whose body cannot
		// expand is input and is (above).
		wantLabBlock(t, r, []string{
			`v=harvest; cp notes.md @L@/$v/notes.md # copy the notes`,
			"for v in v1 v2; do \\\ncp out.html @L@/$v/index.html; \\\ndone",
			"v=harvest; cat > /tmp/n.md <<EOF\n(x) `y` ${z:=w}\nEOF\ncp /tmp/n.md @L@/$v/notes.md",
		})
	}
	for _, line := range []string{
		`v=harvest; printf -v v x; cp a $v`, `v=harvest; printf -vv x; cp a $v`, `v=harvest; printf $o v x; cp a $v`,
		`v=harvest; printf \-v v x; cp a $v`, `v=harvest; print -rv v x; cp a $v`, `v=harvest; print -f %s -v v x; cp a $v`,
		`v=harvest; printf "$o" v x; cp a $v`, `v=harvest; printf {-v,v} x; cp a $v`, `v=harvest; printf -? v x; cp a $v`,
		`v=harvest; wait -p v; cp a $v`, `v=harvest; time read v; cp a $v`, `v=harvest; time -p read v; cp a $v`,
		`v=harvest; ! read v; cp a $v`, `v=harvest; nameref r=v; cp a $v`, `v=harvest; (v=x); cp a $v`,
		`v=harvest; f() { v=x; }; f; cp a $v`, `v=harvest; f () { v=x; }; cp a $v`, `v=harvest; { v=x; }; cp a $v`,
		`v=harvest; : "${v=x}"; cp a $v`, `v=harvest; echo "$(read v)"; cp a $v`, `v=harvest; x=$(v=1); cp a $v`,
		"v=harvest; echo `read v`; cp a $v", `v=harvest; echo $((v=1)); cp a $v`, `v=harvest; {fd}>/tmp/x; cp a $v`,
		`v=harvest; ls *(e:'v=x':); cp a $v`, `v=harvest; e\val v=x; cp a $v`, `v=harvest; echo ${ v=x; }; cp a $v`,
		`v=harvest; echo "${x:-$(read v)}"; cp a $v`, `v=harvest; echo ${a[i++]}; cp a $v`,
		"v=harvest; cat <<E\n${v:=x}\nE\ncp a $v", "v=harvest; cat <<E\n$(read v)\nE\ncp a $v",
		"v=harvest; cat <<E\nx\ncp a $v", "v=harvest; read v <<E\nx\nE\ncp a $v",
		`v=harvest; echo $(echo $(echo $(echo $(echo $(echo $(echo $(echo $(echo $(echo x))))))))); cp a $v`,
		`v=harvest; stat -A v /tmp; cp a $v`, `v=harvest; stat -nA v /tmp; cp a $v`, `v=harvest; stat +link -A v l; cp a $v`,
		`v=harvest; stat -H v /tmp; cp a $v`, `v=harvest; stat -f %z -A v /tmp; cp a $v`, `v=harvest; stat $o v /tmp; cp a $v`,
		`v=harvest; time stat -A v /tmp; cp a $v`,
	} {
		if got := linePlacedValues(line); got["v"] != nil {
			t.Errorf("linePlacedValues(%q) = %q; want no value placed for v", line, got)
		}
	}
	for _, line := range []string{
		`v=harvest; printf 'copying %s\n' $v; cp a $v`, `v=harvest; echo "$(date)"; cp a $v`,
		`v=harvest; grep -n read x; cp a $v`, `v=harvest; time ls; cp a $v`,
		`v=harvest; echo "${x%/*}" '(x)'; cp a $v`,
		`v=harvest; stat -f %z a; cp a $v`, `v=harvest; stat -L a; cp a $v`, `v=harvest; stat a -A; cp a $v`,
	} {
		if got := linePlacedValues(line)["v"]; !slices.Equal(got, []string{"harvest"}) {
			t.Errorf("linePlacedValues(%q)[v] = %q; want [harvest]", line, got)
		}
	}
}

// TestADelimiterOrQuotingTheLexerCannotReadPlacesNothing: the shell ends a
// here-document at a line equal to its delimiter with the quotes taken out
// and a backslash's byte kept (`<<true\ x` ends at `true x`, `<<E\"F` at
// `E"F`), a `$'…'` string at the first quote no backslash escapes, and zsh
// reads a `'` inside a double-quoted `${…}` as a byte while bash pairs it. A
// line whose delimiter is not a plain name, alone or wholly inside one pair
// of quotes or after one backslash, whose `$'…'` holds a backslash, or whose
// double-quoted `${…}` holds a `'`, could hide a command from the reading that places
// values, so it places none: every value is read as any value, and a write
// through one into the records is refused from a repository, a worktree in
// the store or the temporary folder. The reading models no `$'…'` string at
// all, so the `$'…'` with no backslash places nothing either
// (TestTheValueReaderPlacesValuesOnlyOnALineItFullyModels). A here-document
// whose delimiter is one plain word, alone, quoted or after one backslash,
// and whose body cannot expand (its delimiter quoted, or no `$`, backtick or
// backslash in it) is input, so the values around it are placed.
func TestADelimiterOrQuotingTheLexerCannotReadPlacesNothing(t *testing.T) {
	hidden := []string{
		"v=harvest; cat <<true\\ x\nx\ntrue x\nread v < f\ntrue\ncp r.json @L@/$v/run.json",
		"v=harvest; cat <<E\\ OF\nx\nE OF\nread v < f\nE\ncp r.json @L@/$v/run.json",
		"v=harvest; cat <<E\\\"F\nE\"F\nread v < f\nEF\ncp r.json @L@/$v/run.json",
		"v=harvest; : $'\\'' ; read v < f #'\ncp r.json @L@/$v/run.json",
		`v=harvest; : $'\''; read v < f; : $'\''; cp r.json @L@/$v/run.json`,
		`v=harvest; echo "${x:-'}"; read v < f; echo "'}"; cp r.json @L@/$v/run.json`,
	}
	_, regs := labWalkRegistries(t)
	for _, r := range regs {
		wantLabBlock(t, r, hidden)
	}
	for _, line := range []string{
		"v=harvest; cat <<true\\ x\nx\ntrue x\nread v < f\ntrue\ncp a $v",
		"v=harvest; cat <<E\\ OF\nx\nE OF\nv=x\nE\ncp a $v",
		"v=harvest; cat <<E\\\"F\nE\"F\nv=x\nEF\ncp a $v",
		"v=harvest; cat <<E\\'F\nE'F\nv=x\nEF\ncp a $v",
		"v=harvest; cat <<\"E\\\\F\"\nE\\F\nv=x\nEF\ncp a $v",
		"v=harvest; cat <<\"true x\"\nx\ntrue x\nv=x\ntrue\ncp a $v",
		"v=harvest; cat <<\"E\"F\nx\nEF\ncp a $v",
		"v=harvest; : $'\\'' ; v=x #'\ncp a $v",
		`v=harvest; echo $'it\'s'; cp a $v`,
		`v=harvest; echo "${x:-'a'}"; cp a $v`,
		`v=harvest; echo $(echo ${x:-$'\''}); cp a $v`,
		"v=harvest; \\\ncp a $v",
		`v=harvest; echo $'a b'; cp a $v`,
	} {
		if got := linePlacedValues(line); got["v"] != nil {
			t.Errorf("linePlacedValues(%q) = %q; want no value placed for v", line, got)
		}
	}
	for _, line := range []string{
		`v=harvest; echo "it's ${x:-y}"; cp a $v`,
		"v=harvest; cat <<'E'\n${v:=x} $(read v)\nE\ncp a $v",
		"v=harvest; cat <<EOF\nx\nEOF\ncp a $v",
		"v=harvest; cat <<'EOF'\n$(read v)\nEOF\ncp a $v",
		"v=harvest; cat <<\"EOF\"\nx\nEOF\ncp a $v",
		"v=harvest; cat <<\\EOF\nx\nEOF\ncp a $v",
		"v=harvest; cat <<-END_1\n\tx\n\tEND_1\ncp a $v",
	} {
		if got := linePlacedValues(line)["v"]; !slices.Equal(got, []string{"harvest"}) {
			t.Errorf("linePlacedValues(%q)[v] = %q; want [harvest]", line, got)
		}
	}
}

// TestTheValueReaderPlacesValuesOnlyOnALineItFullyModels: the reading that
// places a variable's values is an allow-list. A here-document whose body
// can expand (an unquoted delimiter and a `$`, a backtick or a backslash in
// it) or whose delimiter is not one plain word, a `#` that begins a word (at the top, inside a `$(…)`, a backtick or a
// `${…}`), a carriage return, a backslash-newline, eval, source or `.`, a
// `$'…'` or `$"…"` string, a quote inside a `${…}`, and a `$(…)` or backtick
// body holding a quote, a `$(`, a backtick, a `#`, a `<<` or a newline each
// make every value on the line unknown, so a write through one into a lab's
// records is refused from a repository, a worktree in the store or the
// temporary folder. A line of constructs it models, a here-string among
// them, still places its values.
func TestTheValueReaderPlacesValuesOnlyOnALineItFullyModels(t *testing.T) {
	hidden := []string{
		"cat <<EOF\nx\\\nEOF\nv=x\nEOF\ncp r.json @L@/state$v/matrix/r/run.json",
		"cat <<EOF\nx\\\nEOF\nv=x\nEOF\nmkdir -p @L@/state$v/matrix/r",
		"cat <<EOF\nx\\\nEOF\nv=x\nEOF\necho hi > @L@/state$v/matrix/r/run.json",
		"cat <<EOF\nx\\\nEOF\nv=x\nEOF\ncp r.json @L@/state/matrix$v/r/run.json",
		"v=harvest; cat <<EOF\r\nx\nEOF\r\nread v < f\nEOF\ncp r.json @L@/$v/run.json",
		"v=harvest; cat <<'EOF'\r\nx\nEOF\r\nread v < f\nEOF\ncp r.json @L@/$v/run.json",
		"v=harvest; cat <<EOF\r\nx\nEOF\r\neval v=x\nEOF\ncp r.json @L@/$v/run.json",
		"v=harvest; : $(echo x # )\"\n); read v < f #\"\ncp r.json @L@/$v/run.json",
		"v=harvest; : $(echo x # )'\n); read v < f #'\ncp r.json @L@/$v/run.json",
		"v=harvest; : $(echo x # )\"\n); eval v=state/matrix/r #\"\ncp r.json @L@/$v/run.json",
	}
	_, regs := labWalkRegistries(t)
	for _, r := range regs {
		wantLabBlock(t, r, hidden)
	}
	// zsh reads the `'` in this `${…}` as a byte and runs the read, which
	// empties v; the tokenizer pairs it as bash does, finds the line
	// unparsable, and the hook refuses it (UnparsableDecision). The value
	// reader places nothing on it either.
	quoted := `v=harvest; echo "$(echo "${y:-'}")"; read v < f; echo "'}"; cp r.json @L@/$v/run.json`
	for _, r := range regs {
		for _, cmd := range labValueLines(r, []string{quoted}) {
			if d, err := r.Check(cmd); err == nil {
				t.Errorf("Check(%q) = %q via %q; want the line unparsable", cmd, d.Verdict, d.EntryID)
			}
			if got := linePlacedValues(cmd); got["v"] != nil {
				t.Errorf("linePlacedValues(%q) = %q; want no value placed for v", cmd, got)
			}
		}
	}
	for _, line := range []string{
		"v=harvest; cat <<EOF\n$x\nEOF\ncp a $v",
		"v=harvest; cat <<EOF\n`x`\nEOF\ncp a $v",
		"v=harvest; cat <<EOF\nx\\\nEOF\nv=x\nEOF\ncp a $v",
		"v=harvest; cat <<\"E\"F\nx\nEF\ncp a $v",
		"v=harvest; cp a $v # copy",
		"v=harvest; echo $(echo x #y); cp a $v",
		"v=harvest; echo `echo x #y`; cp a $v",
		"v=harvest; echo ${x:- #}; cp a $v",
		"v=harvest; echo x\r; cp a $v",
		"v=harvest; echo x \\\n y; cp a $v",
		"v=harvest; echo \"x\\\ny\"; cp a $v",
		`v=harvest; eval true; cp a $v`,
		`v=harvest; source /tmp/env.sh; cp a $v`,
		`v=harvest; . /tmp/env.sh; cp a $v`,
		`v=harvest; echo $'a b'; cp a $v`,
		`v=harvest; echo $"a b"; cp a $v`,
		`v=harvest; echo ${x:-'a'}; cp a $v`,
		`v=harvest; echo "${x:-"a"}"; cp a $v`,
		`v=harvest; echo $(echo 'a'); cp a $v`,
		`v=harvest; echo "$(echo "a")"; cp a $v`,
		`v=harvest; echo $(echo $(date)); cp a $v`,
		"v=harvest; echo $(echo `date`); cp a $v",
		"v=harvest; echo $(echo a\necho b); cp a $v",
		`v=harvest; echo $(cat <<<x); cp a $v`,
		"v=harvest; echo `echo 'a'`; cp a $v",
		"v=harvest; echo `echo \\`date\\``; cp a $v",
		"v=harvest; echo `echo $(date)`; cp a $v",
	} {
		if got := linePlacedValues(line); got["v"] != nil {
			t.Errorf("linePlacedValues(%q) = %q; want no value placed for v", line, got)
		}
	}
	for _, line := range []string{
		`v=harvest; cat <<< x; cp a $v`,
		`v=harvest; cat <<< "$x y"; cp a $v`,
		`v=harvest; echo "it's ${x:-y}"; cp a $v`,
		`v=harvest; echo "$(date)"; cp a $v`,
		"v=harvest; echo `date`; cp a $v",
		`v=harvest; echo ${#x} "a#b" x#y; cp a $v`,
		`v=harvest; echo "${x%/*}" '(x)'; cp a $v`,
		`v=harvest; printf 'copying %s\n' $v; cp a $v`,
		// Inside double quotes a `$` before a quote is the character.
		`v=harvest; echo "$'a'"; cp a $v`,
		`v=harvest; echo "x$"; cp a $v`,
	} {
		if got := linePlacedValues(line)["v"]; !slices.Equal(got, []string{"harvest"}) {
			t.Errorf("linePlacedValues(%q)[v] = %q; want [harvest]", line, got)
		}
	}
}
