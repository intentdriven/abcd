package guard

import "testing"

// TestQuotedDefaultWordsTheWrittenCompareReads — review-guardSet MAJOR-1. A
// default's or an alternative's word written as an ANSI-C string (`$'/'`,
// `$'\x2f'`, `$'\57'`, `$'/'`) or a locale string (`$"/"`) prints what
// it decodes to: bash 3.2, /bin/sh and bash 5.3 print `/` for
// `${X:-$'/'}` and `${X:-$"/"}` with X unset, as they do for the bare
// `rm -rf $'/'`. A `$` that opens nothing is the `$` it is (`${X:-$/}`
// prints `$/`), and `$!` can print nothing, which leaves the text beside it
// (`${X:-$!/}` is `/` with no background job).
func TestQuotedDefaultWordsTheWrittenCompareReads(t *testing.T) {
	const home = "rm-rf-root-or-home"
	const all = shellBare | shellSQ | shellDQ
	checkSpellingCases(t, []spellingCase{
		{`rm -rf ${X:-$'/'}`, shellBare, VerdictBlock, home},
		{`rm -rf "${X:-$'/'}"`, shellBare, VerdictBlock, home},
		{`rm -rf ${X-$'/'}`, shellBare, VerdictBlock, home},
		{`rm -rf ${X:=$'/'}`, shellBare, VerdictBlock, home},
		{`rm -rf ${X:+$'/'}`, shellBare, VerdictBlock, home},
		{`rm -rf ${X:-$'\x2f'}`, shellBare, VerdictBlock, home},
		{`rm -rf ${X:-$'\57'}`, shellBare, VerdictBlock, home},
		{`rm -rf ${X:-$'/'}`, shellBare, VerdictBlock, home},
		{`rm -rf ${X:-$'\x2f\x00zz'}`, shellBare, VerdictBlock, home},
		{`rm -rf ${X:-"$HOME"$'/'}`, shellBare, VerdictBlock, home},
		{`rm -rf ${X:-$"/"}`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf ${X:+$"/"}`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf ${X:-$"$HOME"}`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf ${X:-$!/}`, all, VerdictBlock, home},
		// The look-alikes: a word that decodes to a path of its own, a
		// quoted `$'` that stays text, and a `$` that opens nothing.
		{`rm -rf ${X:-$'./build'}`, shellBare, VerdictAllow, ""},
		{`rm -rf ${X:-"$'/'"}`, shellBare, VerdictAllow, ""},
		{`rm -rf ${X:-$}`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf ${X:-$/}`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf ${X:-$$}`, shellBare | shellSQ, VerdictAllow, ""},
	})
}

// TestDefaultWordsSplitOnANamedIFSTheWrittenCompareReads — review-guardSet
// MAJOR-2. An unquoted default's or alternative's word is split into fields
// on the IFS the shell holds when it expands it, and an assignment in a
// command of its own changes that IFS: `IFS=x; rm -rf ${U:-x/x}` hands rm
// `""` and `/` on bash 3.2, /bin/sh, dash and bash 5.3. So is an unquoted
// `$HOME` (`IFS=Uv; rm -rf $HOME/x` hands rm `/` when HOME is a macOS home
// whose account name holds a v, the U of Users and that v both splitting). On a
// line that names IFS such a word refuses: the guard reads the split on the
// default IFS only. A quoted word is not split, and a variable of unknown
// value splits into text no more known than its value, so `while IFS= read
// -r d; do rm -rf $d; done` stays allowed.
func TestDefaultWordsSplitOnANamedIFSTheWrittenCompareReads(t *testing.T) {
	const home = "rm-rf-root-or-home"
	checkSpellingCases(t, []spellingCase{
		{`IFS=x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`IFS=x; rm -rf ${U:+x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`IFS=x; rm -rf ${U-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`export IFS=x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`read IFS; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`IFS=x; rm -rf ${U:-${V:-x/x}}`, shellBare | shellSQ, VerdictBlock, home},
		{`IFS=x; eval rm -rf ${U:-x/x}`, shellBare, VerdictBlock, home},
		{`IFS=x; eval 'rm -rf ${U:-x/x}'`, shellBare, VerdictBlock, home},
		{`IFS=Uv; rm -rf $HOME/x`, shellBare | shellSQ, VerdictBlock, home},
		{`IFS=Uv; rm -rf ${HOME%/}/x`, shellBare | shellSQ, VerdictBlock, home},
		// The look-alikes: a quoted word, a variable of unknown value, and a
		// line that names no IFS.
		{`IFS=x; rm -rf "${U:-x/x}"`, shellBare, VerdictAllow, ""},
		{`while IFS= read -r d; do rm -rf "$d"; done`, shellBare | shellSQ, VerdictAllow, ""},
		{`while IFS= read -r d; do rm -rf $d; done`, shellBare | shellSQ, VerdictAllow, ""},
		{`while IFS= read -r d; do rm -rf ${d%/}; done`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf ${TMPDIR:-/tmp}/abcd-x`, shellBare | shellSQ, VerdictAllow, ""},
	})
}

// TestQuotedSlashReplacementsTheWrittenCompareReads — review-guardSet
// MAJOR-3. bash 5 reads a quoted `/` as part of a replacement's pattern,
// where bash 3.2 ends the pattern there: `${X/"/"*/$HOME}` prints the home on
// bash 5.3 and the value on bash 3.2. Both readings are the expansion's.
// A `$""` or `$"…"` in a pattern is the quoted text it holds
// (`${X%%$""*}/` is `/`).
func TestQuotedSlashReplacementsTheWrittenCompareReads(t *testing.T) {
	const home = "rm-rf-root-or-home"
	checkSpellingCases(t, []spellingCase{
		{`rm -rf ${X/"/"*/$HOME}`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf ${X//"/"*/$HOME}`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf "${X/"/"*/$HOME}"`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf ${X/'/'*/$HOME}`, shellBare, VerdictBlock, home},
		{`rm -rf ${X/$"/"*/$HOME}`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf ${X/$""*/$HOME}`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf ${X%%$""*}/`, shellBare | shellSQ, VerdictBlock, home},
		// The look-alikes: a quoted `/` that replaces one byte, and a bracket.
		{`rm -rf ./${X/"/"/_}`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf ${X/[/]*/$HOME}`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf "./${X//"/"/_}"`, shellBare | shellSQ, VerdictAllow, ""},
	})
}

// TestIndirectAndSpecialDefaultsTheWrittenCompareReads — review-guardSet
// MAJOR-4. bash 3.2 and /bin/sh read `${!X:-/}` as X's indirection with a
// default, and print `/` with X unset. The value an indirection names is not
// in the line, so its spelling past an operator reads as every value. A
// positional or special parameter takes the same operators (`${1:-/}`,
// `${@:-/}`, `${!:-/}` and `${#:+/}` print `/` on bash 3.2, /bin/sh, dash and
// bash 5.3), and its value is the parameter as written.
func TestIndirectAndSpecialDefaultsTheWrittenCompareReads(t *testing.T) {
	const home = "rm-rf-root-or-home"
	const all = shellBare | shellSQ | shellDQ
	checkSpellingCases(t, []spellingCase{
		{`rm -rf ${!X:-/}`, all, VerdictBlock, home},
		{`rm -rf ${!X-/}`, all, VerdictBlock, home},
		{`rm -rf ${!X:-$HOME}`, all, VerdictBlock, home},
		{`rm -rf ${!X:+/}`, all, VerdictBlock, home},
		{`rm -rf ${1:-/}`, all, VerdictBlock, home},
		{`rm -rf ${1-$HOME}`, all, VerdictBlock, home},
		{`rm -rf ${10:-/}`, all, VerdictBlock, home},
		{`rm -rf ${@:-/}`, all, VerdictBlock, home},
		{`rm -rf ${*:-/}`, all, VerdictBlock, home},
		{`rm -rf ${!:-/}`, all, VerdictBlock, home},
		{`rm -rf ${#:+/}`, all, VerdictBlock, home},
		{`rm -rf ${?:+/}`, all, VerdictBlock, home},
		// The look-alikes: an indirection alone, a name list, a length, and
		// a positional default naming a path of its own.
		{`rm -rf ${!X}`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf ${!X*}`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf ${#X}`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf ${1:-dist}`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf "${1:-./build}"`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf ${1%/}`, shellBare | shellSQ, VerdictAllow, ""},
	})
}

// TestEverydayExpansionsStayAllowed pins the everyday idioms review-guardSet
// held allowed at the base and the head.
func TestEverydayExpansionsStayAllowed(t *testing.T) {
	cases := []string{
		`rm -rf "${TMPDIR:-/tmp}/abcd-x"`,
		`rm -rf "${XDG_CACHE_HOME:-$HOME/.cache}/abcd"`,
		`rm -rf ${DIR:-./build}`,
		`rm -rf ${f%.*}`,
		`rm -rf ${p##*/}`,
		`rm -rf "${DIR/#\~/$HOME}"`,
		`rm -rf ${name//[^a-z]/}`,
		`rm -rf ${1:-dist}`,
		`rm -rf "./${X//\//_}"`,
		`rm -rf ${X/foo/$HOME}`,
		`rm -rf "${DIR%/}/build"`,
		`rm -rf "$HOME/${d##*/}"`,
	}
	var sc []spellingCase
	for _, c := range cases {
		sc = append(sc, spellingCase{c, shellBare | shellSQ, VerdictAllow, ""})
	}
	checkSpellingCases(t, sc)
}

// TestSeparatorsBeforeTheHomeTheWrittenCompareReads — iss-2609300057462186.
// The home and the working directory are absolute paths, and a run of `/`
// written before one names the same directory: `rm -rf /$HOME` deletes the
// home. A separator after the name is a path beneath it.
func TestSeparatorsBeforeTheHomeTheWrittenCompareReads(t *testing.T) {
	const home = "rm-rf-root-or-home"
	checkSpellingCases(t, []spellingCase{
		{`rm -rf /$HOME`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf //${HOME}/`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf "/$HOME"/*`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf /$HOME/build`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf /$HOMEDIR`, shellBare | shellSQ, VerdictAllow, ""},
	})
}

// TestParametersThatPrintNothingTheWrittenCompareReads — iss-2609300057467536.
// A parameter that can print nothing at the top of a fresh shell leaves the
// text beside it: bash 3.2, /bin/sh, dash and bash 5.3 print `/` for
// `$!/` (no background job ran), `$@/`, `$*/` and `$1/` (no argument),
// `$_/` after `x=` or `true ""`, and dash for `$-/` (no option letter),
// braced or not, quoted or not. A number that is never empty (`$$`, `$?`,
// `$#`) and the shell's name (`$0`) name no path, and the job's number
// stays the operand `kill` and `wait` take.
func TestParametersThatPrintNothingTheWrittenCompareReads(t *testing.T) {
	const home = "rm-rf-root-or-home"
	const all = shellBare | shellSQ | shellDQ
	checkSpellingCases(t, []spellingCase{
		{`rm -rf $!/`, all, VerdictBlock, home},
		{`rm -rf "$!"/`, all, VerdictBlock, home},
		{`rm -rf "$!/"`, all, VerdictBlock, home},
		{`rm -rf /$!`, all, VerdictBlock, home},
		{`rm -rf ~$!`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf $!/*`, all, VerdictBlock, home},
		{`rm -rf $(true)$!/`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf {$!,x}/`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf ${!}/`, all, VerdictBlock, home},
		{`rm -rf "${!}"/`, all, VerdictBlock, home},
		{`rm -rf $-/`, all, VerdictBlock, home},
		{`rm -rf "${-}/"`, all, VerdictBlock, home},
		{`rm -rf $_/`, all, VerdictBlock, home},
		{`rm -rf "${_}"/`, all, VerdictBlock, home},
		{`rm -rf $@/`, all, VerdictBlock, home},
		{`rm -rf "$@"/`, all, VerdictBlock, home},
		{`rm -rf "${@}/"`, all, VerdictBlock, home},
		{`rm -rf $*/`, all, VerdictBlock, home},
		{`rm -rf "$*/"`, all, VerdictBlock, home},
		{`rm -rf ${*}/`, all, VerdictBlock, home},
		{`rm -rf $1/`, all, VerdictBlock, home},
		{`rm -rf "${1}"/`, all, VerdictBlock, home},
		{`rm -rf ${10}/`, all, VerdictBlock, home},
		{`rm -rf ${X:-$@/}`, all, VerdictBlock, home},
		{`rm -rf ${X:-$_/}`, all, VerdictBlock, home},
		{`rm -rf ${@%x}/`, all, VerdictBlock, home},
		// In a pattern too: `$!*` can be `*`, which takes all of PWD.
		{`rm -rf ${PWD%%$!*}/`, all, VerdictBlock, home},
		{`rm -rf "${X%%"$!"*}"/`, shellBare | shellSQ, VerdictBlock, home},
		// The look-alikes: a parameter that is never empty, a name that runs
		// on past the `_`, and the job's number where it names no path.
		{`rm -rf $$/`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf $?/`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf $#/`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf $0/`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf ${0}/`, shellBare | shellSQ, VerdictAllow, ""},
		// `$_x` is the variable `_x`, not `$_`: no delete of the root as
		// written, and a path from the root when it is empty, which its own
		// entry refuses (iss-2610091942156774).
		{`rm -rf $_x/`, shellBare | shellSQ, VerdictBlock, "rm-unguarded-variable-path"},
		{`rm -rf $!`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf "$1"`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -f "$tmp.$!"`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf "$d/$!"`, shellBare | shellSQ, VerdictBlock, "rm-unguarded-variable-path"},
		{`kill $!`, shellBare | shellSQ, VerdictAllow, ""},
		{`wait $!`, shellBare | shellSQ, VerdictAllow, ""},
		{`echo $!`, shellBare | shellSQ, VerdictAllow, ""},
		// The empty reading splits into no field: a line that names IFS
		// reads these as it did before it (ifsSplits).
		{`IFS=, ; rm -rf $1`, shellBare | shellSQ, VerdictAllow, ""},
		{`IFS=, ; rm -rf ${1}`, shellBare | shellSQ, VerdictAllow, ""},
		{`IFS=, ; rm -rf ${1%/}`, shellBare | shellSQ, VerdictAllow, ""},
		{`IFS=, ; rm -rf $_`, shellBare | shellSQ, VerdictAllow, ""},
	})
}

// TestIFSNamedThroughAMarkTheWrittenCompareReads — reverify-guardSet finding
// 1. An IFS can be named through a word that holds an expansion:
// `export ${I}FS=x`, `declare I${F}FS=x`, `read -r ${I}FS`,
// `printf -v ${I}FS x`, and `eval "I${F:-F}S=x"`, whose string the eval
// runs as an assignment. With I=I and F=F each gives IFS the value x, and
// `rm -rf ${U:-x/x}` then hands rm `""` and `/` on bash 3.2, /bin/sh, dash
// and bash 5.3. The guard does not spell the name, so a declaration's word,
// a `read` or `printf -v` target, and an assignment word whose name holds an
// expansion count as naming IFS, and so does an arithmetic expression that
// names IFS or assigns through an expansion (`: $((IFS=1))`).
func TestIFSNamedThroughAMarkTheWrittenCompareReads(t *testing.T) {
	const home = "rm-rf-root-or-home"
	checkSpellingCases(t, []spellingCase{
		{`I=I; export ${I}FS=x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`export I${F}FS=x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`export "${I}FS"=x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`declare ${I}FS=x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`declare -x ${I}FS=x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`typeset ${I}FS=x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`readonly ${I}FS=x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`local ${I}FS=x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`declare $(echo I)FS=x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`read -r ${I}FS <<< x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`printf -v ${I}FS x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`printf -v "$n" x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`eval "I${F:-F}S=x"; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`eval I${F}FS=x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`I${F:-F}S=x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`eval "${I}FS=x"; eval rm -rf ${U:-x/x}`, shellBare, VerdictBlock, home},
		{`let ${I}FS=1; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`getopts a ${I}FS; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`mapfile -t ${I}FS < f; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`wait -p ${I}FS; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		// An arithmetic assignment leaves no word to read the name in.
		{`: $((IFS=1)); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`(( IFS=1 )); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`: $((${I}FS=1)); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf ${U:-1/1}; echo "$((IFS=1))"`, shellBare | shellSQ, VerdictBlock, home},
		{`: $((${I}FS<<=1)); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		// The look-alikes: a declaration, a read and a printf whose names are
		// written, an assignment whose value (not its name) holds an
		// expansion, and the everyday reads with a quoted operand.
		{`export PATH=$HOME/bin:$PATH; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`declare -a files; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`read -r f; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`printf '%s\n' "$x"; rm -rf ${U:-x/x}`, shellBare, VerdictAllow, ""},
		{`printf -v out '%s' "$x"; rm -rf ${U:-x/x}`, shellBare, VerdictAllow, ""},
		{`OUT=$x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`n=$((n+1)); rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`(( $n == 1 )) && rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`: $(($n <= 1)); rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`IFS= read -r f; rm -rf "$f"`, shellBare | shellSQ, VerdictAllow, ""},
		{`IFS=, read -ra arr <<< "$x"; rm -rf "${arr[0]}"`, shellBare | shellSQ, VerdictAllow, ""},
	})
}

// TestIFSAssignedPastABackslashNewlineTheWrittenCompareReads: bash drops a
// backslash-newline before it reads, so `: $((I\⏎FS=1))`, `(( I\⏎FS=1 ))`,
// `: $(( a[I\⏎FS=1] ))`, `"$((I\⏎FS=1))"` and `: $((I\⏎FS+=1))` assign IFS
// as their joined spellings do. A name in single quotes stays the text it
// is. A word that spells IFS only once its quotes or escapes are read stands
// for no IFS the text assigns.
func TestIFSAssignedPastABackslashNewlineTheWrittenCompareReads(t *testing.T) {
	const home = "rm-rf-root-or-home"
	checkSpellingCases(t, []spellingCase{
		{": $((I\\\nFS=1)); rm -rf ${U:-1/}", shellBare, VerdictBlock, home},
		{"(( I\\\nFS=1 )); rm -rf ${U:-1/}", shellBare, VerdictBlock, home},
		{": $(( a[I\\\nFS=1] )); rm -rf ${U:-1/}", shellBare, VerdictBlock, home},
		{"echo \"$((I\\\nFS=1))\"; rm -rf ${U:-1/}", shellBare, VerdictBlock, home},
		{": $((I\\\nFS+=1)); rm -rf ${U:-1/}", shellBare, VerdictBlock, home},
		{": $((IFS\\\n=1)); rm -rf ${U:-1/}", shellBare, VerdictBlock, home},
		{"rm -rf ${U:-1/}", shellBare, VerdictAllow, ""},
		{"echo 'I\\\nFS'; rm -rf ${U:-1/}", shellBare, VerdictAllow, ""},
		{`echo I\FS; : $((IFS=1)); rm -rf ${U:-1/}`, shellBare, VerdictBlock, home},
		{`echo "I""FS"; : $((IFS=1)); rm -rf ${U:-1/}`, shellBare, VerdictBlock, home},
		{`echo I''FS; : $((IFS=1)); rm -rf ${U:-1/}`, shellBare, VerdictBlock, home},
		{`echo $'I\x46S'; : $((IFS=1)); rm -rf ${U:-1/}`, shellBare, VerdictBlock, home},
		{`echo "IFS""=1"; : $((IFS=1)); rm -rf ${U:-1/}`, shellBare, VerdictBlock, home},
		{"echo `echo I\\\\\nFS`; : $((IFS=1)); rm -rf ${U:-1/}", shellBare, VerdictBlock, home},
	})
}

// TestANameBuiltFromAnExpansionTheWrittenCompareReads — reverify3-guardSet
// finding 2, closed by one rule rather than one more context: a line that
// assigns through a target holding an expansion anywhere reads its IFS as
// unknown (targetsAnExpansion). Every form sets IFS in bash 3.2,
// /bin/sh and bash 5.3, which then hand rm `""` and `/` for `${U:-1/1}`.
func TestANameBuiltFromAnExpansionTheWrittenCompareReads(t *testing.T) {
	const home = "rm-rf-root-or-home"
	checkSpellingCases(t, []spellingCase{
		// The four forms the round-3 reading never reached.
		{`I=I; : $[${I}FS=1]; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`I=I; a[${I}FS=1]=x; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`I=I; : ${a[${I}FS=1]}; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`declare -i n; I=I; n=${I}FS=1; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		// Their siblings: an integer attribute by typeset, an increment,
		// two expansions side by side, a substring offset, and a value an
		// arithmetic reference evaluates.
		{`typeset -i n; I=I; n=${I}FS=1; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`I=I; (( ${I}FS++ )); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`a=I; b=FS; export ${a}${b}=1; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`X=abc; I=I; : ${X:${I}FS=1}; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`I=I; x=${I}FS=1; : $((x)); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		// A whole expansion that is the target of an assignment.
		{`x=$(cat f); (( $x=1 )); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`x=$(cat f); (( ++$x )); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`x=$(cat f); (( $x += 1 )); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		// An element of IFS leaves the split alone in bash, but the name is
		// read all the same: an over-read on the fail-closed side.
		{`I=I; eval "${I}FS[0]=x"; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		// The contexts the round-3 reading reached keep their verdict.
		{`I=I; : $((x[${I}FS=1])); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`I=I; [[ 1 -eq ${I}FS=1 ]]; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`I=I; for (( ${I}FS=1; 0; )); do :; done; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`I=I; while (( ${I}FS=1 )); do break; done; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`I=I; let "${I}FS=1"; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`I=I; printf -v${I}FS x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`I=I; env ${I}FS=x true; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`f() { local ${I}FS=x; rm -rf ${U:-x/x}; }; f`, shellBare | shellSQ, VerdictBlock, home},
		{`eval "export I${F:-F}S=x"; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`I=I; rm -rf $HOME/x; export ${I}FS=U`, shellBare | shellSQ, VerdictBlock, home},
		// The look-alikes: a name the line writes, a plain subscript, a
		// value the line spells, and an expansion beside text no name the
		// shell splits on can be built from.
		{`IFS= read -r f; rm -rf "$f"`, shellBare | shellSQ, VerdictAllow, ""},
		{`IFS=, read -ra arr <<< "$x"; rm -rf "${arr[0]}"`, shellBare | shellSQ, VerdictAllow, ""},
		{`n=$((n+1)); rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`a[$i]=x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`export PATH=$HOME/bin:$PATH; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`mkdir -p build_${V}; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf $HOME/.cache/app_${V}`, shellBare | shellSQ, VerdictAllow, ""},
		{`(( $n == 1 )) && rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`: $(($n <= 1)); rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`[ $a = b ] && rm -rf ${TMPDIR:-/tmp}/x`, shellBare | shellSQ, VerdictAllow, ""},
		{`git log --$fmt; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf ${A:-x}${B:-$HOME}/x`, shellBare | shellSQ, VerdictAllow, ""},
	})
}

// TestAnAssignmentTargetHoldingAnExpansionTheWrittenCompareReads —
// reverify4-guardSet finding 1. bash sets IFS from an assignment target's
// VALUE, so a target the line writes as expansions alone names IFS with no
// byte of the name written: `a=I; b=FS; (( ${a}${b} = 1 ))` sets IFS to 1,
// and `rm -rf ${U:-1/1}` then hands rm `""` and `/` on bash 3.2, /bin/sh
// and bash 5.3. The rule reads the target, not its bytes: a line where any
// assignment target holds an expansion reads its IFS as unknown.
func TestAnAssignmentTargetHoldingAnExpansionTheWrittenCompareReads(t *testing.T) {
	const home = "rm-rf-root-or-home"
	checkSpellingCases(t, []spellingCase{
		// The forms the round-4 byte rule let through.
		{`a=I; b=FS; (( ${a}${b} = 1 )); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`a=I; b=FS; x=$a$b; (( $x = 1 )); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`x=ifs; (( ${x^^} = 1 )); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`(( ${x@P} = 1 )); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`let "$x=1"; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`declare -- "$x=1"; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`printf -v "$x" 1; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`read -r "$x" <<< 1; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`export "$x"=1; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		// Every other position a target can take: a spaced operator in a
		// string arithmetic reads (let, an integer's value), a substring
		// offset, a ternary's arm, a for header, a subscript, a value an
		// arithmetic reference evaluates, a decrement let reads, an
		// indirect default, and a nameref, whose value is the name a plain
		// assignment later sets (bash 5.3).
		{`let "$x = 1"; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`declare -i n; n="$y = 1"; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`: ${X:$y = 1}; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`(( 1 ? $x = 1 : 0 )); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`for (( $x = 1; 0; )); do :; done; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`a["$x = 1"]=y; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`: $(( a[$x = 1] )); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`y=$x=1; : $((y)); rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`let --$x; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`unset "$y"; : ${!x:=1}; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`declare -n r=$x; r=1; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		{`local -n r; r=$x; r=1; rm -rf ${U:-1/1}`, shellBare | shellSQ, VerdictBlock, home},
		// The over-block the rule keeps: a flag's word read as a target,
		// and a spaced `=` in a string.
		{`read -p "$prompt" f; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`echo "$k = $v"; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		{`[ ! $a = b ]; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictBlock, home},
		// The look-alikes: each target is a literal name, the expansion in
		// the value or the subscript.
		{`n=$((n+1)); rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`a[$i]=x; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`(( i++ )); rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`(( n += $k )); rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`(( a[$i] = 1 )); rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`IFS= read -r f; rm -rf "$f"`, shellBare | shellSQ, VerdictAllow, ""},
		{`IFS=, read -ra arr <<< "$x"; rm -rf "${arr[0]}"`, shellBare | shellSQ, VerdictAllow, ""},
		{`export PATH=$HOME/bin:$PATH; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`git log --$fmt; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`mkdir ${V}S; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`[ $a = b ] && rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`[ "$a" = "$b" ] && rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`: ${X:=1}; rm -rf ${U:-x/x}`, shellBare | shellSQ, VerdictAllow, ""},
		{`declare -n r=arr; rm -rf "$f"`, shellBare | shellSQ, VerdictAllow, ""},
	})
}

// TestColonDefaultsOfAnEmptyParameterTheWrittenCompareReads —
// reverify-guardSet finding 2. With the colon, a default, an assignment and
// an error message treat an empty parameter as unset, so `${1:-dist}` with
// no argument, or an empty one, prints `dist`, never nothing: bash 3.2,
// /bin/sh, dash and bash 5.3 hand rm `dist/` for `${1:-dist}/`. Without the
// colon a set but empty parameter prints its value, nothing (`${1-dist}/` is
// `/` after `set -- ""`).
func TestColonDefaultsOfAnEmptyParameterTheWrittenCompareReads(t *testing.T) {
	const home = "rm-rf-root-or-home"
	const all = shellBare | shellSQ | shellDQ
	checkSpellingCases(t, []spellingCase{
		{`rm -rf "${1:-build}"/*`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf ${1:-dist}/`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf "${1:-dist}/"*`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf ${1:=dist}/`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf ${1:?}/`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf ./${1:-dist}`, shellBare | shellSQ, VerdictAllow, ""},
		// In a string the outer shell expands, `${1:-dist}` hands the inner
		// shell `${1}`'s text, which it reads as a parameter of its own that
		// can print nothing: `sh -c "rm -rf ${1:-dist}/"` refuses, a
		// fail-closed over-read.
		// The block forms: a default that is the root, an empty or
		// colonless default, and an error message without the colon.
		{`rm -rf ${1:-/}`, all, VerdictBlock, home},
		{`rm -rf ${1-}/`, all, VerdictBlock, home},
		{`rm -rf ${1-dist}/`, all, VerdictBlock, home},
		{`rm -rf ${1=dist}/`, all, VerdictBlock, home},
		{`rm -rf ${@-x}/`, all, VerdictBlock, home},
		// `@` and `*` take the colon test on the parameter COUNT, not on a
		// joined value: with `set -- "" ""` there are two parameters, so
		// `${@:-x}` prints the two empty ones and `${@:?}` does not stop
		// (reverify3-guardSet finding 1).
		{`rm -rf ${@:-x}/`, all, VerdictBlock, home},
		{`rm -rf ${@:-x}/*`, all, VerdictBlock, home},
		{`rm -rf ${*:-x}/`, all, VerdictBlock, home},
		{`rm -rf ${@:?}/`, all, VerdictBlock, home},
		{`rm -rf ${*:=x}/`, all, VerdictBlock, home},
		{`rm -rf $HOME${@:-x}`, all, VerdictBlock, home},
		{`rm -rf $HOME${*:?}`, all, VerdictBlock, home},
		{`rm -rf ${1?}/`, all, VerdictBlock, home},
		// An indirection past a colon default still reads as every value.
		{`rm -rf ${!X:-dist}/`, all, VerdictBlock, home},
		{`rm -rf ${!X:?}/`, all, VerdictBlock, home},
	})
}

// TestExpansionsThatCanPrintNothingTheWrittenCompareReads —
// reverify-guardSet finding 5. An empty default's word prints the empty
// text (`${X:-}/` and `${X-}/` are `/` with X unset), a subscript can name
// an element that is not set (`${A[0]}/`, `${A[@]}/` with A unset or a
// scalar's `${A[1]}`), and a case change or a transform prints nothing for
// a value it maps to nothing (`${X^}/`, `${X@P}/` on bash 5.3 with X
// empty). bash 3.2, /bin/sh and bash 5.3 hand rm `/` for each.
func TestExpansionsThatCanPrintNothingTheWrittenCompareReads(t *testing.T) {
	const home = "rm-rf-root-or-home"
	const all = shellBare | shellSQ | shellDQ
	checkSpellingCases(t, []spellingCase{
		{`rm -rf ${X:-}/`, all, VerdictBlock, home},
		{`rm -rf ${X-}/`, all, VerdictBlock, home},
		{`rm -rf ${X:=}/`, all, VerdictBlock, home},
		{`rm -rf ${X:+}/`, all, VerdictBlock, home},
		{`rm -rf ${X:-""}/`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf ${X:-''}/`, shellBare, VerdictBlock, home},
		{`rm -rf $HOME${X:-}`, all, VerdictBlock, home},
		{`rm -rf ${A[0]}/`, all, VerdictBlock, home},
		{`rm -rf ${A[@]}/`, all, VerdictBlock, home},
		{`rm -rf "${A[1]}"/*`, shellBare | shellSQ, VerdictBlock, home},
		{`rm -rf ${X^}/`, all, VerdictBlock, home},
		{`rm -rf ${X^^}/`, all, VerdictBlock, home},
		{`rm -rf ${X,,}/`, all, VerdictBlock, home},
		{`rm -rf ${X@P}/`, all, VerdictBlock, home},
		{`rm -rf ${X@U}/`, all, VerdictBlock, home},
		// The look-alikes: text after the empty text, a quoted array, and
		// an error message.
		// Neither is the root or the home as written; each is a path from
		// the root when it prints nothing, which its own entry refuses
		// (iss-2610091942156774).
		{`rm -rf "${TMPDIR:-}/abcd-x"`, shellBare | shellSQ, VerdictBlock, "rm-unguarded-variable-path"},
		{`rm -rf "${A[0]}/build"`, shellBare | shellSQ, VerdictBlock, "rm-unguarded-variable-path"},
		{`rm -rf "${files[@]}"`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf ${X^^}.txt`, shellBare | shellSQ, VerdictAllow, ""},
		{`rm -rf "${BUILD_DIR:?}/"*`, shellBare | shellSQ, VerdictAllow, ""},
		{`while IFS= read -r f; do rm -rf ${f:-}; done`, shellBare | shellSQ, VerdictAllow, ""},
		{`IFS=, ; rm -rf ${A[0]}`, shellBare | shellSQ, VerdictAllow, ""},
	})
}

// TestPositionalSlicesReadAsTheParameters — reverify-guardSet finding 3.
// `${@:2}` and `${*:2}` are the arguments from the second on, and
// `${1:2}` a part of the first: each prints what the parameters hold, as
// `"$2"` and `"$1"` do, or nothing, which leaves the text beside it
// (`"${@:2}"/` is `/` with no argument).
func TestPositionalSlicesReadAsTheParameters(t *testing.T) {
	const home = "rm-rf-root-or-home"
	const all = shellBare | shellSQ | shellDQ
	checkSpellingCases(t, []spellingCase{
		{`rm -rf "${@:2}"`, all, VerdictAllow, ""},
		{`rm -rf "${@:1}"`, all, VerdictAllow, ""},
		{`rm -rf ${@:2}`, all, VerdictAllow, ""},
		{`rm -rf "${*:2}"`, all, VerdictAllow, ""},
		{`rm -rf "${1:2}"`, all, VerdictAllow, ""},
		{`rm -rf "${@:2}"/`, all, VerdictBlock, home},
		{`rm -rf ${1:2}/`, all, VerdictBlock, home},
		{`rm -rf ${X:0:1}/`, all, VerdictBlock, home},
	})
}
