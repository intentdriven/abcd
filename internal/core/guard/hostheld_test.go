package guard

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestHostHeldShapes: each shape the host holds for a person is found, and
// named, in the commands that show it; the commands an unattended session runs
// every day hold none (iss-2612011407194598).
func TestHostHeldShapes(t *testing.T) {
	held := []struct {
		name, command, shape string
	}{
		// sh -c / bash -c strings the host cannot read whole.
		{"bash -c with a substitution", `bash -c 'p=$(type -P git); echo "$p"'`, heldShellString},
		{"sh -c with a parameter expansion", `sh -c 'echo ${HOME}'`, heldShellString},
		{"bash -lc whose string is a variable", `bash -lc "$CMD"`, heldShellString},
		{"zsh -c with a here-document", "zsh -c 'cat <<EOF\nx\nEOF'", heldShellString},
		{"bash -c with nothing after it", `bash -c`, heldShellString},
		{"bash -c whose string sets IFS", `bash -c 'IFS=: read -r a b <<< "x:y"; IFS=,; echo $a'`, heldShellString},
		// Setting IFS.
		{"IFS assigned", `IFS=:; for d in $PATH; do ls "$d"; done`, heldIFS},
		{"IFS exported", `export IFS=,`, heldIFS},
		{"IFS in front of a command", `IFS=, set -- a,b`, heldIFS},
		// A delete beside a substitution or a path built from variables.
		{"rm of a variable", `rm -rf $D`, heldDelete},
		{"rm of a quoted variable path", `rm -f "$TMP/out.txt"`, heldDelete},
		{"rmdir of a substitution", `rmdir "$(mktemp -d)"`, heldDelete},
		{"unlink beside a substitution", `unlink build/x.o; echo $(date)`, heldDelete},
		{"find -delete under a variable", `find "$DIR" -name '*.tmp' -delete`, heldDelete},
		{"rm in a loop over a substitution", "for f in $(ls build); do\n  rm build/$f\ndone", heldDelete},
		{"rm through xargs beside a substitution", `echo $(ls) | xargs rm -f`, heldDelete},
		// A heredoc or printf body holding $(, $${ or a backtick that writes a
		// file or feeds an interpreter.
		{"cat heredoc with $( into a file", "cat > Makefile <<'EOF'\nall:\n\techo $(shell true)\nEOF", heldBody},
		{"cat heredoc with $${ appended to a file", "cat >> notes.md <<'EOF'\nuse $${X-unset} here\nEOF", heldBody},
		{"heredoc with a backtick through tee", "cat <<'EOF' | tee out.md\nrun `date` first\nEOF", heldBody},
		{"heredoc with $( into python3 -", "python3 - <<'EOF'\nprint('$(x)')\nEOF", heldBody},
		{"heredoc of escaped backslashes into python3 -", "python3 - <<'EOF'\nprint(\"a\\\\b\")\nEOF", heldBody},
		{"heredoc with $( into make -f -", "make -f - <<'EOF'\nall:\n\techo $(shell true)\nEOF", heldBody},
		{"printf with $( into a file", `printf 'all:\n\t@echo $(shell true)\n' > Makefile`, heldBody},
		{"printf with $${ piped into sh", `printf 'echo $${X}\n' | sh`, heldBody},
		{"echo with a backtick into a file", "echo 'run `date`' >> notes.md", heldBody},
		// A string the shell runs holds a shape of its own.
		{"bash -c string that deletes a variable", `bash -c 'rm -rf "$D"'`, heldShellString},
		// A here-document inside a substitution is data up to its delimiter:
		// an apostrophe in its body hides nothing after it (round 2, item 1).
		{"a commit body with one apostrophe, then a variable delete",
			"git commit -m \"$(cat <<'EOF'\nfix: it's done\nEOF\n)\" && rm -rf \"$TMP\"", heldDelete},
		{"a pr body with one apostrophe, then a variable delete on the next line",
			"gh pr create --body \"$(cat <<'EOF'\nthe guard's reason\nEOF\n)\"\nrm -rf \"$TMP\"", heldDelete},
		// A `<<` in arithmetic opens no here-document (item 2).
		{"an arithmetic shift, then a variable delete", "(( n = 1 << 4 ))\nrm -rf \"$D\"", heldDelete},
		// A redirection between the shell and -c (item 3).
		{"bash with a redirection before -c", `bash 2>/dev/null -c "echo $(date)"`, heldShellString},
		// A shell string started by a word after the command's name (item 4).
		{"find -exec sh -c deleting its argument", `find . -name '*.tmp' -exec sh -c 'rm "$1"' _ {} \;`, heldShellString},
		{"find -execdir bash -c with a substitution", `find . -execdir bash -c 'echo $(pwd)' \;`, heldShellString},
		{"xargs sh -c with a substitution", `ls | xargs -n1 sh -c 'echo $(basename "$1")' _`, heldShellString},
		{"env bash -c with an expansion", `env FOO=1 bash -c 'echo ${FOO}'`, heldShellString},
		{"nice bash -c with a substitution", `nice -n 5 bash -c 'x=$(date)'`, heldShellString},
		{"timeout sh -c with a substitution", `timeout 5 sh -c 'echo $(date)'`, heldShellString},
		{"$SHELL -c with a substitution", `"$SHELL" -c 'echo $(date)'`, heldShellString},
		{"eval of a string setting IFS", `eval 'IFS=:; set -- $PATH'`, heldShellString},
		// A redirection on a group writes what the printer inside prints (item 5).
		{"a brace group printing into a file", `{ echo 'all: $(shell true)'; } > Makefile`, heldBody},
		{"a subshell printing into a file", `( printf 'x $(y)\n' ) > out.txt`, heldBody},
		// Round 3. A here-string in a multi-line substitution opens no
		// here-document (B1), nor does a shift in an arithmetic expansion
		// there (B2).
		{"a here-string inside a multi-line substitution, then a shell string",
			"x=$(tr a-z A-Z <<< \"hi\"\necho done)\nbash -c 'echo $(date)'", heldShellString},
		{"a shift in an arithmetic expansion inside a multi-line substitution, then a shell string",
			"x=$(echo $(( 1 << 2 ))\necho done)\nbash -c 'echo $(date)'", heldShellString},
		// A `((` that does not close with `))` is two subshells, and a
		// substitution inside arithmetic runs (B3).
		{"nested subshells opening with two parens", `((rm -rf $D); true)`, heldDelete},
		// One holding a double quote is unsure (round 10): zsh may have
		// counted what bash quoted when it judged the parens no arithmetic.
		{"nested subshells opening with two parens around a double-quoted word", `((rm -rf "$D"); true)`, heldUnreadable},
		{"a substitution inside an arithmetic command", `(( n = $(rm -rf "$D") ))`, heldDelete},
		// An unquoted here-document's body expands (B4).
		{"a substitution in an unquoted here-document body", "cat <<EOF\n$(rm -rf \"$D\")\nEOF", heldDelete},
		// A delimiter line ending in `)` is read differently by different
		// shells, so it is refused rather than guessed at (B5).
		{"a delimiter line closing the substitution", "x=$(cat <<'EOF'\nhi\nEOF)", heldDocParen},
		{"a delimiter line with a blank before the paren, then prose and a shell string",
			"x=$(cat <<'EOF'\nEOF )\nit's data\nEOF\nbash -c 'echo $(date)'\n)", heldDocParen},
		// find -exec steps the same wrappers as a command does (B6).
		{"find -exec env sh -c with a substitution", `find . -exec env sh -c 'echo $(pwd)' \;`, heldShellString},
		{"find -exec nice bash -c with a substitution", `find . -exec nice -n 5 bash -c 'echo $(pwd)' \;`, heldShellString},
		// The shell's pid before a brace in double quotes, held 14 Dec (C).
		{"git grep for the pid before a brace in double quotes",
			"git grep -n -F \"$${\" -- .abcd/work/issues/open/iss-1-held.md", heldPidBrace},
		{"echo of the pid before a brace in double quotes", "echo \"$${HOME}\"", heldPidBrace},
		// Round 4. A substitution in double quotes inside arithmetic runs
		// (LOW 1); an arithmetic expansion ends where its arithmetic ends,
		// so what follows it is read (LOW 2).
		{"a quoted substitution inside an arithmetic command", `(( n = "$(rm -rf "$D")" ))`, heldDelete},
		{"an arithmetic expansion with a paren in a quoted substitution, then a variable delete",
			"echo $(( \"$(echo \"(\")\" ))\nrm -rf \"$D\"", heldDelete},
		{"an arithmetic expansion with a paren in a backtick, then a variable delete",
			"x=$(( `echo (` + 1 ))\nrm -rf \"$D\"", heldDelete},
		// Every shape inside a substitution counts (LOW 3).
		{"a shell string inside a substitution", `out=$(bash -c 'rm -rf "$D"')`, heldShellString},
		{"a shell string beside an IFS setting inside a substitution", `x=$(bash -c 'echo $(date)'; IFS=:)`, heldShellString},
		{"an expanding body inside a substitution", `x=$(printf 'a $(b)' > out.txt)`, heldBody},
		// Nesting past the depth the guard reads is refused, not read as
		// clean (LOW 4).
		{"substitutions nested three deep around a variable delete", `echo $(echo $(echo $(rm -rf "$D")))`, heldUnreadable},
		{"shell strings nested three deep", `bash -c "bash -c 'bash -c ls'"`, heldShellString},
		// A `${…}` expansion runs the substitutions in it, and a quote in it
		// quotes (round 5).
		{"a substitution in an expansion's default", `echo ${X:-$(rm -rf "$D")}`, heldDelete},
		{"a quoted brace in an expansion's default, then a variable delete", `echo ${X:-"}"}; rm -rf "$D"`, heldDelete},
		// Inside double quotes an apostrophe in a `${…}` or a `$((…))` is
		// read one way by zsh and may be read another by bash, so the reading
		// refuses it as unreadable rather than choose a shell's reading, and
		// nothing it hides is read as clean (round 7).
		{"an apostrophe in a double-quoted expansion's default, then a variable delete", `echo "${X:-it's}"; rm -rf "$D"`, heldUnreadable},
		{"a quoted pair of apostrophes in a double-quoted expansion's default", `echo "${X:-'a'}"`, heldUnreadable},
		{"an apostrophe in a double-quoted arithmetic expansion, then a variable delete", `echo "$(( 1 ' 2 ))"; rm -rf "$D"`, heldUnreadable},
		{"a quoted pair of apostrophes in a double-quoted arithmetic expansion", `echo "$(( '1' + 2 ))"`, heldUnreadable},
		{"an apostrophe in an expansion inside a double-quoted arithmetic expansion", `echo "$(( ${X:-it's} ))"`, heldUnreadable},
		// Shells read arithmetic as if double-quoted whether or not it stands
		// in double quotes, and so the body of an unquoted here-document: an
		// apostrophe there is no quote, and a substitution between two of them
		// runs (round 8).
		{"a delete between two apostrophes in an unquoted arithmetic expansion",
			`echo $(( 0 ' + $(rm -rf "$D") + ' 0 ))`, heldUnreadable},
		{"a delete between two apostrophes in an arithmetic command",
			`(( 0 ' + $(rm -rf "$D") + ' 0 ))`, heldUnreadable},
		{"a delete between two apostrophes in arithmetic in an unquoted here-document body",
			"cat <<EOF\n$(( 0 ' + $(rm -rf \"$D\") + ' 0 ))\nEOF", heldUnreadable},
		{"an apostrophe in an expansion inside an unquoted arithmetic expansion, a delete after it",
			`X=1; echo $(( ${X:-'} + $(rm -rf "$D"; echo 1) )) "'" #"`, heldUnreadable},
		// A double quote in arithmetic is a character to zsh and opens a
		// string to bash; one whose string would run over a close paren or a
		// command separator hides what zsh runs (round 9).
		{"a double quote in an unquoted arithmetic expansion running over a delete",
			`echo $(( 0 " + 1 )); rm -rf $D/x; echo " )) '" \'`, heldUnreadable},
		{"a double quote in an arithmetic command running over a delete",
			`(( 0 " + 1 )); rm -rf $D/x; echo " )) '" \'`, heldUnreadable},
		{"a double quote after two hashes in arithmetic running over a delete",
			`echo $(( ##" )); rm -rf $D; echo $(( ##" ))`, heldUnreadable},
		// Square-bracket arithmetic, deprecated in both shells, is refused
		// outright (round 9).
		{"a delete between two apostrophes in square-bracket arithmetic",
			`echo $[ 0 ' + $(rm -rf "$D") + ' 0 ]`, heldUnreadable},
		// Round 10: arithmetic is an allowlist (dcn-2612160929506311). A
		// double-quoted span in it reads on only when it holds word
		// characters, spaces and parameters; an open paren in one is a
		// subshell to zsh.
		{"an open paren in a double-quoted span in an arithmetic command",
			`((rm -rf $D " ( " ))`, heldUnreadable},
		{"an open paren in a double-quoted span in an arithmetic expansion",
			`echo $((rm -rf $D " ( " ))`, heldUnreadable},
		{"a bare open paren in a double-quoted span in an arithmetic expansion",
			`echo $((rm -rf $D "(" ))`, heldUnreadable},
		{"an open paren in a double-quoted span in arithmetic in a here-document body",
			"cat <<EOF\n$((rm -rf $D \" ( \" ))\nEOF", heldUnreadable},
		{"an open paren in a double-quoted span in an arithmetic if condition",
			`if ((rm -rf $D " ( " )); then echo T; fi`, heldUnreadable},
		{"an open paren in a hash-pair span before a substitution in arithmetic",
			`echo $(( ##"(" ) + $(rm -rf "$D") ))`, heldUnreadable},
		// A backslash directly in arithmetic: zsh counts an escaped open
		// paren and runs a subshell.
		{"an escaped open paren in an arithmetic expansion",
			`echo $((rm -rf $D \( ))`, heldUnreadable},
		{"an escaped open paren in an arithmetic command",
			`((rm -rf $D \( ))`, heldUnreadable},
		// Square-bracket arithmetic is refused where a reader meets it live,
		// at every depth, a line continuation after its dollar included.
		{"square-bracket arithmetic behind a line continuation",
			"echo $\\\n[ 0 ' + $(rm -rf \"$D\") + ' 0 ]", heldUnreadable},
		{"square-bracket arithmetic in double quotes", `echo "total: $[ 1 + 1 ]"`, heldUnreadable},
		{"square-bracket arithmetic split across quoted pieces of an eval",
			`eval '$''[ 1 + 1 ]'`, heldUnreadable},
		{"square-bracket arithmetic split across quoted pieces of a shell string",
			`bash -c 'echo $''[ 1 + 1 ]'`, heldUnreadable},
		// A line continuation after a live dollar hides an opener.
		{"a substitution behind a line continuation in a here-document body",
			"cat <<EOF\n$\\\n(rm -rf \"$D\")\nEOF", heldUnreadable},
		{"a substitution behind a line continuation in double quotes",
			"echo \"$\\\n(rm -rf $D)\"", heldUnreadable},
		// Round 11. Inside backticks the shell takes the backslash off a
		// dollar, a backtick and a backslash before it reads the text, so an
		// escaped dollar there is live.
		{"escaped square-bracket arithmetic inside backticks",
			"echo `echo \\$[ 0 ' + $(rm -rf \"$D\") + ' 0 ]`", heldUnreadable},
		{"escaped square-bracket arithmetic inside double-quoted backticks",
			"echo \"`echo \\$[ 0 ' + $(rm -rf x/$D) + ' 0 ]`\"", heldUnreadable},
		{"an escaped variable delete inside backticks", "echo `rm -rf \\$D`", heldDelete},
		{"an escaped substitution deleting an escaped variable inside backticks",
			"echo `echo \\$(rm -rf \\$D)`", heldDelete},
		// A line continuation straight after a live open paren hides
		// arithmetic from a reader that does not join it.
		{"a continuation between the parens of an arithmetic expansion",
			"echo $(\\\n( 0 ' + $(rm -rf \"$D\") + ' 0 ))", heldUnreadable},
		{"a continuation between the parens of a double-quoted arithmetic expansion",
			"echo \"$(\\\n( 0 ' + $(rm -rf \"$D\") + ' 0 ))\"", heldUnreadable},
		{"a continuation between the parens of an arithmetic command",
			"(\\\n( 0 ' + $(rm -rf \"$D\") + ' 0 ))", heldUnreadable},
		// A subscript in a brace expansion is arithmetic to zsh, unquoted
		// too: an apostrophe in it quotes nothing.
		{"an apostrophe in a subscript of an unquoted brace expansion",
			`echo ${x[ ' $(rm -rf "$D") ' ]}`, heldUnreadable},
		// The process id before an open paren: a shell matching the text
		// reads a substitution there, the reading the pid and a paren.
		{"the process id before a paren in arithmetic, apostrophes around a delete",
			`echo $(( $$(')+$(rm -rf "$D")+(') ))`, heldUnreadable},
		{"the process id before a paren in double quotes, a delete after",
			`echo "$$("'")"; rm -rf $D; echo ' '`, heldUnreadable},
		{"the process id before a paren in a brace expansion", `echo ${x:-$$(rm -rf $D)}`, heldUnreadable},
		{"the process id before a paren, unquoted", `echo $$(rm -rf $D)`, heldUnreadable},
		// Round 12. Inside backticks that open directly in double quotes the
		// shell also takes the backslash off a double quote.
		{"an escaped quoted apostrophe in double-quoted backticks, then a delete",
			"x=\"`echo \\\"it's\\\"; rm -rf $D`\"", heldDelete},
		{"an escaped quoted apostrophe pair around a substitution in double-quoted backticks",
			"echo \"`echo \\\" ' $(rm -rf $D) ' \\\"`\"", heldDelete},
		// In a brace expansion within double quotes zsh takes it off and bash
		// does not.
		{"an escaped double quote in backticks in a double-quoted brace expansion",
			"echo \"${x:-`echo \\\"a\\\"`}\"", heldUnreadable},
		// The process id before a bracket in double quotes: bash, finding the
		// string's end, matches the bracket as it matches a paren.
		{"the process id before a bracket in double quotes, a delete after",
			`echo "$$['"']"; rm -rf $D; echo ' '`, heldUnreadable},
		{"the process id before a bracket in double quotes", `echo "pid $$[x]"`, heldUnreadable},
		// Round 13. A double-quoted span in arithmetic is a string to bash
		// and characters to zsh, which keeps the backslash before a double
		// quote between backticks in it and runs what follows.
		{"an escaped double quote in quoted backticks in an arithmetic command",
			"(( \"`echo \\\"; rm -rf $D; \\\"`\" ))", heldUnreadable},
		{"an escaped double quote in quoted backticks in an arithmetic expansion",
			"echo $(( \"`echo \\\"; rm -rf $D; \\\"`\" ))", heldUnreadable},
		// A string in a brace expansion in double quotes: zsh takes the
		// backslash off a double quote between backticks, bash keeps it.
		{"an escaped double quote in backticks in a string in a double-quoted brace expansion",
			"echo \"${u:-\"`echo \\\"it's\\\"; rm -rf $D`\"}\"", heldUnreadable},
		// zsh reads a subscript after a nested expansion, after `@` and `*`,
		// and after flags, wherever their text ends.
		{"an apostrophe in a subscript after a nested expansion",
			`echo ${${a}[' $(rm -rf "$D") ']}`, heldUnreadable},
		{"an apostrophe in a subscript after the at-sign",
			`echo ${@[' $(rm -rf "$D") ']}`, heldUnreadable},
		{"an apostrophe in a subscript after the star",
			`echo ${*[' $(rm -rf "$D") ']}`, heldUnreadable},
		{"an apostrophe in a subscript after a join flag delimited by a close paren",
			`echo ${(j:):)a[' $(rm -rf "$D") ']}`, heldUnreadable},
		// A subscript opens at the bracket straight after the name, past
		// zsh's flags and prefixes.
		{"an apostrophe in a subscript after zsh's flags",
			`echo ${(k)m[' $(rm -rf "$D") ']}`, heldUnreadable},
		{"an apostrophe in a subscript after a length prefix",
			`echo ${#m[' $(rm -rf "$D") ']}`, heldUnreadable},
		// Round 14. A subscript is arithmetic to zsh, unquoted too: a
		// double-quoted string in one is read by the arithmetic rules, so an
		// escaped double quote between backticks in it, which zsh keeps and
		// bash takes off, is refused, and so is a span holding more than word
		// characters, spaces, parameters and substitutions.
		{"an escaped double quote in quoted backticks in a subscript of an unquoted brace expansion",
			"a=(x y); echo ${a[ \"`echo \\\"; echo RAN >&2; \\\"`\" ]}", heldUnreadable},
		{"an escaped double quote in quoted backticks in an unquoted subscript, a delete inside",
			"a=(x y); echo ${a[ \"`echo \\\"; rm -rf $D; \\\"`\" ]}", heldUnreadable},
		{"an escaped double quote in quoted backticks in a second subscript",
			"echo ${a[1][\"`echo \\\"; rm -rf $D; \\\"`\"]}", heldUnreadable},
		{"an escaped double quote in quoted backticks in a subscript after a nested expansion",
			"echo ${${a}[ \"`echo \\\"; rm -rf $D; \\\"`\" ]}", heldUnreadable},
		{"an escaped double quote in quoted backticks in a subscript after zsh's flags",
			"echo ${(@)a[ \"`echo \\\"; rm -rf $D; \\\"`\" ]}", heldUnreadable},
		{"an escaped double quote in quoted backticks in a subscript after a length prefix",
			"echo ${#a[ \"`echo \\\"; rm -rf $D; \\\"`\" ]}", heldUnreadable},
		{"an escaped double quote in quoted backticks in a subscript after a join flag",
			"echo ${(j:):)a[\"`echo \\\"; rm -rf $D; \\\"`\"]}", heldUnreadable},
		{"a double-quoted span holding punctuation in a subscript", `echo ${a["x;y"]}`, heldUnreadable},
		// zsh reads every subscript in a chain as arithmetic.
		{"an apostrophe in a second subscript", `a=(x y); echo ${a[1][' $(rm -rf "$D") ']}`, heldUnreadable},
		{"an apostrophe in a third subscript", `echo ${a[1][2][' $(rm -rf "$D") ']}`, heldUnreadable},
		{"an apostrophe in a subscript after the at-sign subscript", `echo ${a[@][' $(rm -rf "$D") ']}`, heldUnreadable},
		{"an apostrophe in a subscript after a range subscript", `echo ${a[1,2][' $(rm -rf "$D") ']}`, heldUnreadable},
		{"an apostrophe in a second subscript after a length prefix", `echo ${#a[1][' $(rm -rf "$D") ']}`, heldUnreadable},
		// The offset and length of `${x:offset:length}` are arithmetic to
		// every shell: an apostrophe there quotes nothing, and zsh keeps the
		// backslash of an escaped double quote between backticks.
		{"an apostrophe in an offset", `a=abcdef; echo ${a:' $(rm -rf "$D") '}`, heldUnreadable},
		{"an apostrophe in a length", `echo ${a:1:' $(rm -rf "$D") '}`, heldUnreadable},
		{"an apostrophe in an offset of the positional parameters", `echo ${@:' $(rm -rf "$D") '}`, heldUnreadable},
		{"an apostrophe in a bracket in an offset after a subscript", `echo ${a[@]:[' $(rm -rf "$D") ']}`, heldUnreadable},
		{"an escaped double quote in quoted backticks in an offset",
			"echo ${x:\"`echo \\\"; rm -rf $D; \\\"`\"}", heldUnreadable},
		{"an escaped double quote in quoted backticks in a length",
			"echo ${x:1:\"`echo \\\"; rm -rf $D; \\\"`\"}", heldUnreadable},
		{"an escaped double quote in quoted backticks in an offset with spaces",
			"echo ${x: \"`echo \\\"; rm -rf $D; \\\"`\" : 1}", heldUnreadable},
		{"an escaped double quote in quoted backticks in an offset after a subscript",
			"echo ${a[1]:\"`echo \\\"; rm -rf $D; \\\"`\"}", heldUnreadable},
		// zsh reads a subscript straight after a parameter with no braces,
		// `$a[…]`, where bash reads a pattern's bracket; in double quotes zsh
		// reads a double quote in it as opening a string, bash as closing one.
		{"an apostrophe in a subscript of a bare parameter", `echo $a[' $(rm -rf "$D") ']`, heldUnreadable},
		{"an apostrophe in a subscript of the process id", `echo $$[' $(rm -rf "$D") ']`, heldUnreadable},
		{"an escaped double quote in quoted backticks in a subscript of a bare parameter",
			"echo $a[\"`echo \\\"; rm -rf $D; \\\"`\"]", heldUnreadable},
		{"an escaped double quote in backticks in a subscript of a parameter in double quotes",
			"echo \"$a[`echo \\\"; rm -rf $D; \\\"`]\"", heldUnreadable},
		{"a double quote in a subscript of a parameter in double quotes",
			`echo "$a["' $(rm -rf "$D") '"]"`, heldUnreadable},
		{"a double quote after a space in a subscript of a parameter in double quotes",
			`echo "$a[ "' $(rm -rf "$D") '" ]"`, heldUnreadable},
		{"an apostrophe in a subscript of a bare parameter in an expansion's default",
			`echo ${u:-$a[' $(rm -rf "$D") ']}`, heldUnreadable},
		// A subscript in an assignment is arithmetic to both shells, and
		// bash reads it across spaces.
		{"an apostrophe in an assignment's subscript", `a[' $(rm -rf "$D") ']=1`, heldUnreadable},
		{"an apostrophe after a space in an assignment's subscript", `a[ ' $(rm -rf "$D") ' ]=v`, heldUnreadable},
		{"an apostrophe in a declared assignment's subscript", `typeset a[' $(rm -rf "$D") ']=v`, heldUnreadable},
		{"an escaped double quote in quoted backticks in an assignment's subscript",
			"a[\"`echo \\\"; rm -rf $D; \\\"`\"]=1", heldUnreadable},
		// Round 15. A nested expansion in a subscript or an offset is read
		// by zsh, and by bash 5 in most of these places, under the
		// arithmetic rules, so an apostrophe in its word quotes nothing and
		// the substitution between two runs. One holding a quote, a
		// backslash, a backtick or a `$(` there is refused.
		{"an apostrophe in a nested expansion's default in a subscript",
			`a=(x y); echo ${a[${b:-' $(rm -rf "$D") '}]}`, heldUnreadable},
		{"an apostrophe in a nested expansion's default in an offset",
			`x=abcdef; echo ${x:${b:-' $(rm -rf "$D") '}}`, heldUnreadable},
		{"an apostrophe in a nested expansion's default in a length",
			`echo ${x:1:${b:-' $(rm -rf "$D") '}}`, heldUnreadable},
		{"an apostrophe in a nested expansion's default in a bare parameter's subscript",
			`echo $a[${b:-' $(rm -rf "$D") '}]`, heldUnreadable},
		{"an apostrophe in a nested expansion's default in an assignment's subscript",
			`a[${b:-' $(rm -rf "$D") '}]=1`, heldUnreadable},
		{"an apostrophe in a nested expansion's default in a declared assignment's subscript",
			`typeset a[${b:-' $(rm -rf "$D") '}]=v`, heldUnreadable},
		{"an apostrophe in a nested expansion's default in a second subscript",
			`echo ${a[1][${b:-' $(rm -rf "$D") '}]}`, heldUnreadable},
		{"an apostrophe in a nested expansion's default in a subscript after flags",
			`echo ${(@)a[${b:-' $(rm -rf "$D") '}]}`, heldUnreadable},
		{"an apostrophe in a nested expansion's unset default in a subscript",
			`echo ${a[${b-' $(rm -rf "$D") '}]}`, heldUnreadable},
		{"an apostrophe in a nested expansion's alternative in a subscript",
			`echo ${a[${b:+' $(rm -rf "$D") '}]}`, heldUnreadable},
		{"an apostrophe in a nested expansion's assigned default in a subscript",
			`echo ${a[${b:=' $(rm -rf "$D") '}]}`, heldUnreadable},
		{"an apostrophe in a nested expansion's replacement in a subscript",
			`echo ${a[${b/x/' $(rm -rf "$D") '}]}`, heldUnreadable},
		{"an apostrophe in a nested expansion's pattern in a subscript",
			`echo ${a[${b#' $(rm -rf "$D") '}]}`, heldUnreadable},
		{"an apostrophe two expansions deep in a subscript",
			`echo ${a[${b:-${c:-' $(rm -rf "$D") '}}]}`, heldUnreadable},
		{"an apostrophe in a nested expansion in a bare parameter's subscript in a default",
			`echo ${u:-$a[${b:-' $(rm -rf "$D") '}]}`, heldUnreadable},
		{"a double quote in a nested expansion in a subscript", `echo ${a[${b:-"x"}]}`, heldUnreadable},
		{"a backslash in a nested expansion in a subscript", `echo ${a[${b:-\$(echo x)}]}`, heldUnreadable},
		{"a backtick in a nested expansion in an offset", "echo ${x:${b:-`echo 1`}}", heldUnreadable},
		{"a substitution in a nested expansion in an assignment's subscript", `a[${b:-$(echo 1)}]=1`, heldUnreadable},
		// bash evaluates an indexed array's key in a compound assignment once
		// more, so a substitution a quote or a backslash hid from the first
		// expansion runs; zsh does not.
		{"a single-quoted substitution in an array assignment's key", `a=(['$(rm -rf "$D")']=1)`, heldUnreadable},
		{"a single-quoted substitution in a later array key", `a=(x [' $(rm -rf "$D") ']=1)`, heldUnreadable},
		{"a single-quoted substitution in an appended array key", `a+=(['$(rm -rf "$D")']=1)`, heldUnreadable},
		{"a single-quoted substitution in a declared array key", `declare -a a=(['$(rm -rf "$D")']=1)`, heldUnreadable},
		{"an escaped substitution in an array key", `a=([\$(echo RAN)]=1)`, heldUnreadable},
		{"an escaped substitution in a double-quoted array key", `a=(["\$(echo RAN)"]=1)`, heldUnreadable},
		{"a single-quoted backtick in an array key", "a=(['`echo RAN`']=1)", heldUnreadable},
		// zsh subscripts a bare parameter written with a prefix, and drops a
		// line continuation between the name and the bracket.
		{"an apostrophe in a subscript of a split-prefixed parameter", `a=(x y); echo $=a[' $(rm -rf "$D") ']`, heldUnreadable},
		{"an apostrophe in a subscript of a length-prefixed parameter", `echo $#a[' $(rm -rf "$D") ']`, heldUnreadable},
		{"an apostrophe in a subscript of a set-prefixed parameter", `echo $+a[' $(rm -rf "$D") ']`, heldUnreadable},
		{"an apostrophe in a subscript of a glob-prefixed parameter", `echo $~a[' $(rm -rf "$D") ']`, heldUnreadable},
		{"an apostrophe in a subscript of a join-prefixed parameter", `echo $^a[' $(rm -rf "$D") ']`, heldUnreadable},
		{"an apostrophe in a subscript of a twice-prefixed parameter", `echo $==a[' $(rm -rf "$D") ']`, heldUnreadable},
		{"a double quote in a subscript of a prefixed parameter in double quotes",
			`echo "$#a["' $(rm -rf "$D") '"]"`, heldUnreadable},
		{"an apostrophe in a subscript of a prefixed parameter in a default",
			`echo ${u:-$=a[' $(rm -rf "$D") ']}`, heldUnreadable},
		{"an apostrophe in a subscript after a continuation", "a=(x y); echo $a\\\n[' $(rm -rf \"$D\") ']", heldUnreadable},
		// bash 5.3 reads an assignment's subscript through a semicolon, a
		// pipe, an ampersand and a newline.
		{"an apostrophe after a semicolon in an assignment's subscript", `a[1;' $(rm -rf "$D") ']=1`, heldUnreadable},
		{"an apostrophe after a pipe in an assignment's subscript", `a[1|' $(rm -rf "$D") ']=1`, heldUnreadable},
		{"an apostrophe after an ampersand in an assignment's subscript", `a[1&' $(rm -rf "$D") ']=1`, heldUnreadable},
		{"an apostrophe after a newline in an assignment's subscript", "a[1\n' $(rm -rf \"$D\") ']=1", heldUnreadable},
		// bash 3.2 subscripts again after a string that follows a subscript.
		{"an apostrophe in a subscript after a string after a subscript",
			`echo ${a[1]"${b}"[' $(rm -rf "$D") ']}`, heldUnreadable},
		// bash 5.3 runs a command in `${ …; }` and `${| …; }`.
		{"a delete in a brace command substitution", `echo ${ rm -rf "$D"; }`, heldDelete},
		{"a delete in a brace value substitution", `echo ${| rm -rf "$D"; }`, heldDelete},
		// A body's apostrophe quotes nothing, so the delete after it is read.
		{"an apostrophe in an expansion in an unquoted here-document body, a delete after it",
			"X=1; cat <<EOF\n${X:-'} $(rm -rf \"$D\") '\nEOF", heldDelete},
		// zsh closes a brace group at a `}` that does not start a command,
		// bash reads it as a word; the reading does not choose (round 8).
		{"a brace group closed mid-command in zsh's reading, printing into a file",
			"{ printf 'x $(y)\\n'; echo b } > out.txt", heldUnreadable},
		{"a brace group closed mid-command after an inner group, printing into a file",
			"{ printf 'x $(y)\\n'; { echo b; } 2>&1 } > out.txt", heldUnreadable},
		// A closing brace inside an array's parentheses closes no brace
		// group (round 8).
		{"an array holding a closing brace inside a brace group printing into a file",
			"{ a=( } ); printf 'x $(y)\\n'; } > out.txt", heldBody},
		// A brace group closed straight after an inner group's closing brace
		// keeps its redirection, and so does one opened straight before an
		// inner group (round 7).
		{"a brace group closed after an inner group, printing into a file", "{ printf 'x $(y)\\n'; { echo b; } } > out.txt", heldBody},
		{"a brace group opened before an inner group, printing into a file", "{ { echo b; }; printf 'x $(y)\\n'; } > out.txt", heldBody},
		{"brace groups opened and closed together, printing into a file", "{ { printf 'x $(y)\\n'; } } > out.txt", heldBody},
		// A bare `{` in a `${…}` is nesting to zsh outside double quotes and
		// a character to bash, and to zsh in double quotes, which close the
		// expansion at the first `}`: a delete after that close runs in every
		// shell that closes there (round 10).
		{"an open brace in a quoted default, then a delete on the next line",
			"echo \"${x:-{}\"\nrm -rf \"$D\"", heldDelete},
		{"an open brace in a quoted default, then a delete and a quoted closing brace",
			`echo "${x:-{}"; rm -rf "$D"; echo "}"`, heldDelete},
		{"an open brace in a default, then a delete and a closing brace",
			`echo ${x:-{}; rm -rf "$D"; echo }`, heldUnreadable},
		{"an open brace and a blank in a default, then a delete on the next line",
			"echo ${x:-{ }\nrm -rf \"$D\"\n: }", heldUnreadable},
		{"an open brace in an assigned default, then a delete on the next line",
			"payload=\"${1:-{}\"\nrm -rf \"$D\"\necho \"{\\\"a\\\": 1}\"", heldDelete},
		{"an open brace in an alternative word, then a delete",
			`x=1; echo "${x:+{a}"; rm -rf "$D"; echo "}"`, heldDelete},
		{"an open brace in a brace command substitution in double quotes, then a delete",
			"echo \"${ { }\"\nrm -rf \"$D\"\n: \"}\"", heldUnreadable},
		// An array key after a brace word in the array (round 10).
		{"a single-quoted substitution in an array key after a brace word", `a=( { [' $(rm -rf "$D") ']=1 )`, heldUnreadable},
		{"a single-quoted substitution in a declared array key after a brace word", `declare -a a=( { ['$(rm -rf "$D")']=1 )`, heldUnreadable},
		// A nested expansion holding a backslash in a double-quoted span of a
		// subscript, an offset or a key, or in arithmetic (round 10).
		{"a backslash in a nested expansion in a quoted assignment subscript",
			`x=(1 2); a["${b:-x[\$(rm -rf "$D")]}"]=1`, heldUnreadable},
		{"a backslash in a nested expansion in a quoted subscript",
			`x=(1 2); a=(x y); echo ${a["${b:-x[\$(rm -rf "$D")]}"]}`, heldUnreadable},
		{"a backslash in a nested expansion in a quoted offset",
			`x=(1 2); s=abcdef; echo ${s:"${b:-x[\$(rm -rf "$D")]}"}`, heldUnreadable},
		{"a backslash in a nested expansion in arithmetic",
			`x=(1 2); echo $(( ${b:-x[\$(rm -rf "$D")]} ))`, heldUnreadable},
		{"a backslash in a nested expansion in a quoted operand in arithmetic",
			`x=(1 2); echo $(( "${b:-x[\$(rm -rf "$D")]}" ))`, heldUnreadable},
		{"a backslash in a nested expansion in a quoted array key",
			`x=(1 2); a=(["${b:-x[\$(rm -rf "$D")]}"]=1)`, heldUnreadable},
		// zsh's prefixes before a special parameter, and a continuation inside
		// the name or after the prefix (round 10).
		{"an apostrophe in a subscript of a length-prefixed at", `set -- x y; echo $#@[' $(rm -rf "$D") ']`, heldUnreadable},
		{"an apostrophe in a subscript of a split-prefixed at", `set -- x y; echo $=@[' $(rm -rf "$D") ']`, heldUnreadable},
		{"an apostrophe in a subscript of a join-prefixed at", `set -- x y; echo $^@[' $(rm -rf "$D") ']`, heldUnreadable},
		{"an apostrophe in a subscript of a glob-prefixed star", `set -- x y; echo $~*[' $(rm -rf "$D") ']`, heldUnreadable},
		{"an apostrophe in a subscript of a length-prefixed question mark", `echo $#?[' $(rm -rf "$D") ']`, heldUnreadable},
		{"an apostrophe in a subscript of a split-prefixed question mark", `echo $=?[' $(rm -rf "$D") ']`, heldUnreadable},
		{"a double quote in a subscript of a split-prefixed at in double quotes",
			`set -- x y; echo "$=@["' $(rm -rf "$D") '"]"`, heldUnreadable},
		{"an apostrophe in a subscript after a continuation inside the name",
			"ab=(x y); echo $a\\\nb[' $(rm -rf \"$D\") ']", heldUnreadable},
		{"an apostrophe in a subscript after a continuation after the prefix",
			"a=(x y); echo $=\\\na[' $(rm -rf \"$D\") ']", heldUnreadable},
		// zsh parses the text of the e flag and the first argument of the l,
		// r and I flags again, where an apostrophe quotes nothing (round 10).
		{"an apostrophe in the l flag's argument", `x=abc; echo ${(l.' $(rm -rf "$D") '.)x}`, heldUnreadable},
		{"an apostrophe after a sign in the l flag's argument", `x=abc; echo ${(l:-' $(rm -rf "$D") ':)x}`, heldUnreadable},
		{"an apostrophe in the r flag's argument", `x=abc; echo ${(r.' $(rm -rf "$D") '.)x}`, heldUnreadable},
		{"an apostrophe in the I flag's argument", `x=abc; echo ${(I.' $(rm -rf "$D") '.)x}`, heldUnreadable},
		{"a single-quoted substitution under the e flag", `echo ${(e):-'$(rm -rf "$D")'}`, heldUnreadable},
		// zsh runs code from a value under the `%` flag (with promptsubst,
		// which an option set anywhere before may turn on), `P`, `#` and the
		// `~` prefix, and from a glob qualifier's `e` (round 11).
		{"a single-quoted substitution under the doubled prompt flag", `setopt promptsubst; echo ${(%%):-'$(rm -rf "$D")'}`, heldUnreadable},
		{"a single-quoted substitution under the prompt flag", `setopt promptsubst; echo ${(%):-'$(rm -rf "$D")'}`, heldUnreadable},
		{"a single-quoted substitution under the prompt flag among others", `echo ${(U%%):-'$(rm -rf "$D")'}`, heldUnreadable},
		{"a subscript holding a substitution under the indirection flag", `a=(x y); echo ${(P)${:-'a[$(rm -rf "$D")]'}}`, heldUnreadable},
		{"a subscript holding a substitution under the character flag", `a=(65 66); echo ${(#):-'a[$(rm -rf "$D")]'}`, heldUnreadable},
		{"a glob qualifier running a delete under the tilde prefix", `echo ${~:-'*(e:rm -rf "$D":)'}`, heldUnreadable},
		{"a glob qualifier under the tilde prefix with a name", `echo ${~x:-'*(e:rm -rf "$D":)'}`, heldUnreadable},
		{"a glob qualifier under the tilde prefix on a nested word", `echo ${~${:-'*(e:rm -rf "$D":)'}}`, heldUnreadable},
		{"a glob qualifier in a value read with the bare tilde prefix", `x='*(e:rm -rf "$D":)'; echo $~x`, heldUnreadable},
		{"a glob qualifier in a value read with the bare tilde prefix in a default", `z='*(e:rm -rf "$D":)'; echo ${x:-$~z}`, heldUnreadable},
		{"a glob qualifier running a quoted delete", `echo *(e:'rm -rf "$D"':)`, heldUnreadable},
		{"a glob qualifier after a dot running a quoted delete", `echo ./*(.e:'rm -rf "$D"':)`, heldUnreadable},
		{"an extended glob qualifier running a quoted delete", `setopt extendedglob; echo *(#qe:'rm -rf "$D"':)`, heldUnreadable},
		{"a glob qualifier in a default word running a quoted delete", `echo ${x:-*(e:'rm -rf "$D"':)}`, heldUnreadable},
		{"a glob qualifier after a partial name under the tilde prefix", `echo ${~:-'/dev/nul*(e:rm -rf $D:)'}`, heldUnreadable},
		// The code review of 70cbb1f1a2 (round 11): a process substitution
		// in a double-quoted expansion, where bash 3.2 and zsh close at the
		// first `}`; an evaluating flag after an argument the reading cannot
		// place, or behind a continuation; and a continuation between the
		// name and a subscript or an offset.
		{"a process substitution opened in a quoted default, then a delete", `echo "${b:-<(}"; rm -rf "$D"; echo ")}"`, heldUnreadable},
		{"a process substitution opened in a quoted default, then a delete on the next line",
			"echo \"${b:-<(}\"\nrm -rf \"$D\"\necho \")}\"", heldUnreadable},
		{"an output process substitution opened in a quoted assigned default, then a delete", `x="${1:->(}"; rm -rf "$D"; : ")}"`, heldUnreadable},
		{"a process substitution holding a closing brace in a default", `echo ${b:-<(echo })}; rm -rf "$D"; echo )}`, heldUnreadable},
		{"the e flag after a join argument holding a dollar", `echo ${(j.$.e):-'$(rm -rf "$D")'}`, heldUnreadable},
		{"the l flag after a join argument holding a dollar", `x=abc; echo ${(j.$.l.' $(rm -rf "$D") '.)x}`, heldUnreadable},
		{"the e flag behind a continuation after the brace", "echo ${\\\n(e):-'$(rm -rf \"$D\")'}", heldUnreadable},
		{"the e flag behind a continuation inside the flags", "echo ${(\\\ne):-'$(rm -rf \"$D\")'}", heldUnreadable},
		{"an apostrophe in an offset after a continuation", "s=abcdef; echo ${s\\\n:' $(rm -rf \"$D\") '}", heldUnreadable},
		{"an apostrophe in a subscript after a continuation in a brace expansion", "a=(x y); echo ${a\\\n[' $(rm -rf \"$D\") ']}", heldUnreadable},
		// A process substitution in an expansion's word or subscript, which
		// bash runs (round 10).
		{"a delete in a process substitution in a default", `echo ${b:-<(rm -rf $D)}`, heldDelete},
		{"a delete in an output process substitution in a default", `echo ${b:->(rm -rf $D)}`, heldDelete},
		{"a delete in a process substitution in a subscript", `a=(x y); echo ${a[<(rm -rf $D)]}`, heldDelete},
		{"a quoted delete in a process substitution in a default", `echo ${b:-<(rm -rf "$D")}`, heldUnreadable},
		// The code review of dcae37ab27 (round 12): a qualifier group straight
		// after a pattern group, which a conditional's brackets in glob text
		// or as a word do not hide, and the `+` qualifier.
		{"a glob qualifier after a pattern group", `echo /de(v)(e:'rm -rf $D':)`, heldUnreadable},
		{"a glob qualifier after an alternation group", `echo /dev/(null|sda)(e:'rm -rf $D':)`, heldUnreadable},
		{"a glob qualifier after a group opening a conditional in glob text", `echo /x([[)(e:'rm -rf $D':)`, heldUnreadable},
		{"a glob qualifier after a conditional's brackets used as a word", `echo [[ /dev/null(e:'rm -rf $D':) ]]`, heldUnreadable},
		{"a glob qualifier after a closed conditional", `[[ -n x ]] && echo /dev/null(e:'rm -rf $D':)`, heldUnreadable},
		{"a glob qualifier after a case pattern of two brackets", `case x in x) ;; [[) ;; esac; echo /dev/null(e:'rm -rf $D':)`, heldUnreadable},
		{"a glob qualifier after a spaced case pattern of two brackets", `case x in x) ;; [[ ) ;; esac; echo /dev/null(e:'rm -rf $D':)`, heldUnreadable},
		{"a command qualifier", `echo /dev/null(+sync)`, heldUnreadable},
		{"a command qualifier after a sort", `echo /dev/null(o+sync)`, heldUnreadable},
		{"a command qualifier in a default", `echo ${x:-/dev/null(+sync)}`, heldUnreadable},
		// zsh's `=(…)` at the start of an expansion's word, and a comment in
		// a substitution there (round 12).
		{"a delete in zsh's process substitution in a default", `echo ${b:-=(rm -rf $D)}`, heldDelete},
		{"a delete in zsh's process substitution in an alternate", `x=1; echo ${x:+=(rm -rf $D)}`, heldDelete},
		{"a delete in zsh's process substitution after an assigning operator", `echo ${x:==(rm -rf $D)}`, heldDelete},
		{"a delete in zsh's process substitution after a subscript", `a=(x); echo ${a[2]:-=(rm -rf $D)}`, heldDelete},
		{"zsh's process substitution in a default with no plain name", `echo ${@:-=(rm -rf $D)}`, heldUnreadable},
		{"a delete after a comment in a substitution in a default", "echo ${x:-$(echo a # )\n rm -rf $D )}", heldDelete},
		{"a delete after a comment in a substitution in a quoted default", "echo \"${x:-$(echo a # )\n rm -rf $D )}\"", heldDelete},
		{"a delete after a comment opened after a semicolon in a substitution in a default", "echo ${x:-$(echo a;# )\n rm -rf $D )}", heldDelete},
		// What still reads as qualifiers beside the forms that now read on
		// (round 12): a default opening with a paren glued to text before it,
		// and zsh's reading of bash's negated extended glob.
		{"a glob qualifier glued after a default opening with a paren", `echo /dev/null${x:-(e:'rm -rf $D':)}`, heldUnreadable},
		{"zsh's extended glob negation read as qualifiers", `ls !(node_modules)`, heldUnreadable},
		// The reviews of dfc1ec46cc (round 13): where the reading cannot be
		// sure, it refuses (dcn-2612170501579827). A comment mark in a
		// substitution after an escaped separator or inside a word.
		{"a comment mark after an escaped semicolon in a substitution", `echo "$(echo a\;#b)"; rm -rf $D`, heldUnreadable},
		{"a comment mark after an escaped blank in a substitution", `echo "$(echo a\ #b)"; rm -rf $D`, heldUnreadable},
		{"a comment mark in a glob group in a substitution", `echo "$(echo /dev/nul(#|l))"; rm -rf $D`, heldUnreadable},
		// A comment mark inside a conditional, and a `#q` group in one.
		{"a comment mark in a conditional's pattern group", "[[ x == (#i)abc ]]\necho /dev/null(e:'rm -rf $D':)", heldUnreadable},
		{"a comment mark after an alternative in a conditional", "[[ x == (a|#b) ]]\necho /dev/null(e:'rm -rf $D':)", heldUnreadable},
		{"a qualifier group opening with #q in a conditional", "setopt extendedglob\n[[ -n /dev/null(#qe:'rm -rf $D':) ]]", heldUnreadable},
		{"a qualifier group opening with #q in a file test", "setopt extendedglob\n[[ -f /dev/null(#qe:'rm -rf $D':) ]]", heldUnreadable},
		// A line continuation before an expansion or a paren, and an escaped
		// separator before an expansion.
		{"a continuation before a default opening with a paren", "echo /dev/null\\\n${x:-(e:'rm -rf $D':)}", heldUnreadable},
		{"a continuation between a group and qualifiers", "echo /de(v)\\\n(e:'rm -rf $D':)", heldUnreadable},
		{"an escaped semicolon before a default opening with a paren", `echo ./a\;${x:-(e:'rm -rf $D':)}`, heldUnreadable},
		// zsh's `=(…)` after an assigning operator's offset colon and in a
		// replacement, and an assigning default opening with a paren.
		{"zsh's process substitution after an offset colon", `echo ${b::==(rm -rf $D)}`, heldUnreadable},
		{"zsh's process substitution in a replacement", `b=a; echo ${b/a/=(rm -rf $D)}`, heldUnreadable},
		{"zsh's process substitution in a global replacement", `b=a; echo ${b//a/=(rm -rf $D)}`, heldUnreadable},
		{"zsh's process substitution in a colon replacement", `b=a; echo ${b:/a/=(rm -rf $D)}`, heldUnreadable},
		{"an assigning default opening with a paren", `echo ${x:=(unset)}`, heldUnreadable},
		// A comment mark straight after a glob group's paren.
		{"a comment mark in a glob group", `echo /dev/nul(#|l); rm -rf $D`, heldUnreadable},
		// The same in a paren after a command's words, which zsh reads as a
		// pattern and runs the rest of the line after under nonomatch
		// (probed in round 13).
		{"a comment mark straight after a paren in argument position", "setopt nonomatch\necho (#i)x; rm -rf $D", heldUnreadable},
		{"a comment mark after an alternative in argument position", "setopt nonomatch\necho (a|#b); rm -rf $D", heldUnreadable},
		// Two brackets after a glob group's close, and in an array.
		{"two brackets after a glob group's close", "setopt nobadpattern\necho /de(v|x) [[ x; echo /dev/null(e:'rm -rf $D':)", heldUnreadable},
		{"two brackets opening an array", "unsetopt bad_pattern nomatch\na=([[ /dev/null(e:'rm -rf $D':) ]])", heldUnreadable},
		// A command qualifier whose name opens with a digit or a byte past
		// ASCII, or follows a sort's letter.
		{"a command qualifier whose name opens with a digit", `echo /dev/null(+7z)`, heldUnreadable},
		{"a command qualifier whose name opens past ASCII", `echo /dev/null(+é)`, heldUnreadable},
		{"a command qualifier after a sort by modification time", `echo /dev/null(om+1f)`, heldUnreadable},
		// The reviews of d5fce0b270 (round 14). zsh's numeric range glob,
		// which the reading took for two redirections.
		{"a numeric range glob before qualifiers", `echo /dev/fd/<0-2>(e:'rm -rf $D':)`, heldUnreadable},
		{"an open numeric range glob before qualifiers", `echo /dev/fd/<->(e:'rm -rf $D':)`, heldUnreadable},
		// A qualifier span whose letters or name an expansion or a quote
		// supplies.
		{"a parameter supplying a qualifier's e", `y=e; echo /dev/null($y:'rm -rf $D':)`, heldUnreadable},
		{"a braced parameter supplying a qualifier's e", `y=e; echo /dev/null(${y}:'rm -rf $D':)`, heldUnreadable},
		{"an ANSI-C string supplying a qualifier's e", `echo /dev/null($'\145':'rm -rf $D':)`, heldUnreadable},
		{"a parameter supplying a command qualifier's name", `x=pw; echo /dev/null(+$x)`, heldUnreadable},
		{"a parameter supplying a qualifier's e in a default", `y=e; echo ${x:-/dev/null($y:'rm -rf $D':)}`, heldUnreadable},
		{"a double-quoted command qualifier's name", `echo a(+"id")`, heldUnreadable},
		{"a single-quoted command qualifier's name", `echo a(+'id')`, heldUnreadable},
		{"an escaped command qualifier's name", `echo a(+\id)`, heldUnreadable},
		{"a quoted command qualifier's name after a sort", `echo a(o+"id")`, heldUnreadable},
		{"a command qualifier's name in two quoted halves", `echo a(+"i""d")`, heldUnreadable},
		{"a continuation before a command qualifier's name", "echo a(+\\\nid)", heldUnreadable},
		// A paren nested in a glob group, a list or an array, where a `#`
		// after a blank is a pattern's, not a comment.
		{"a comment mark in a paren nested in a glob group", `echo /dev/nul(l|(x #b)); rm -rf $D`, heldUnreadable},
		{"a comment mark in a paren nested in an array", `a=( (Makefile| #b)); rm -rf $D`, heldUnreadable},
		{"a comment mark in a paren nested in an argument's group", "setopt nonomatch\necho (a|(b #c)); rm -rf $D", heldUnreadable},
		// A `#` straight after a glob group's close continues the word.
		{"a closure mark after a glob group", "setopt extendedglob\necho /dev/nul(l)#; rm -rf $D", heldUnreadable},
		{"a closure mark after a glob group with alternatives", "setopt extendedglob\necho /dev/nul(l|x)#; rm -rf $D", heldUnreadable},
		{"a mark after a glob group under nonomatch", "setopt nonomatch\necho /dev/nul(l)#; rm -rf $D", heldUnreadable},
		// Two brackets opening the short for's list.
		{"two brackets opening a short for list", "unsetopt bad_pattern nomatch\nfor x ( [[ /dev/null(e:'rm -rf $D':) ]] ) echo $x", heldUnreadable},
		// `name=(` after a command's words is a glob group, not an array.
		{"an assignment-shaped glob group after a file is made", `touch a=; echo a=(e:id:)`, heldUnreadable},
		{"an assignment-shaped glob group after ls", `ls a=(e:id:)`, heldUnreadable},
		{"an assignment-shaped glob group with a flag before e", `print a=(.e:id:)`, heldUnreadable},
		{"an assignment-shaped glob group after a wrapper", `command echo a=(e:id:)`, heldUnreadable},
		{"an assignment-shaped glob group after an assignment and a command", `foo=1 echo a=(e:id:)`, heldUnreadable},
		{"an assignment-shaped glob group with a quoted command qualifier", `echo a=(+"id")`, heldUnreadable},
		{"an appending assignment-shaped glob group", `echo a+=(e:id:)`, heldUnreadable},
		// A function whose body is a subshell, opened with the keyword: zsh
		// runs it, and the reading still refuses it (commands/guard.md).
		{"a function keyword with a subshell body", `function build()(cd x; make)`, heldUnreadable},
		// The reviews of 4d783b0d06 (round 15). A redirection's target is
		// never an array, so its qualifiers are checked.
		{"an assignment-shaped redirection target after the file is made", ": >a=\n<a=(e:'rm -rf $D':) :", heldUnreadable},
		{"an assignment-shaped input redirection target", `<a=(e:'rm -rf $D':) cat`, heldUnreadable},
		{"an assignment-shaped target after a numbered redirection", `2>a=(e:'rm -rf $D':) echo x`, heldUnreadable},
		{"an assignment-shaped redirection target after a separator", `echo x; >a=(e:'rm -rf $D':)`, heldUnreadable},
		// A paren after a blank, after a group closed in the same command,
		// is a pattern word, not a subshell.
		{"a comment mark in a paren after a glob group's close", `echo a(.) (a|x #y); rm -rf $D`, heldUnreadable},
		{"a comment mark in a paren after a glob star's qualifiers", `ls *(.) (a|x #y); rm -rf $D`, heldUnreadable},
		{"a comment mark in a paren after an argument's group", "setopt nonomatch\necho (a) (b #c); rm -rf $D", heldUnreadable},
		{"two brackets in a paren after a glob group's close", `echo a(.) (a| [[ y])(e:'rm -rf $D':)`, heldUnreadable},
		{"two brackets left open in a paren after a glob group's close", `echo a(.) (a| [[ y)(e:'rm -rf $D':)`, heldUnreadable},
		// A brace in a qualifier span, whose expansion may make the `e` or
		// the `+`, or take a pattern's `|` away.
		{"a brace range making a qualifier's e", `echo a({f..d}:a-x:)`, heldUnreadable},
		{"a brace range making a command qualifier's plus", `N() { touch m; }; echo a({-..*}N)`, heldUnreadable},
		{"a brace list taking a pattern's bar away", `echo {a(e:id:,|}x)`, heldUnreadable},
		{"a brace list inside a group with a bar", `echo a({e:id:,|})`, heldUnreadable},
		// A budget spent inside a shell's string is unreadable, not a shell
		// string (round 5).
		{"a shell string that spends the budget", "bash -c '" + strings.Repeat("((", 2000) + "true" + strings.Repeat(" )", 4000) + "'", heldUnreadable},
		// Text that spends the reading's budget is refused as unreadable
		// (round 4): four thousand subshells, each `((` of which is tried as
		// arithmetic and walked to its close.
		{"subshells nested four thousand deep, no two closes adjacent",
			strings.Repeat("((", 2000) + "true" + strings.Repeat(" )", 4000), heldUnreadable},
	}
	for _, tc := range held {
		t.Run(tc.name, func(t *testing.T) {
			shape, ok := hostHeldShapeOf(tc.command)
			if !ok {
				t.Fatalf("no held shape found in %q", tc.command)
			}
			if shape.id != tc.shape {
				t.Errorf("shape = %s, want %s", shape.id, tc.shape)
			}
			dec, ok := HostHeld(tc.command)
			if !ok || dec.Verdict != VerdictBlock || dec.EntryID != hostHeldEntryID {
				t.Fatalf("HostHeld = %+v, %v; want a block under %s", dec, ok, hostHeldEntryID)
			}
			for _, want := range []string{shape.name, "nobody", "editor tool", "separate plain commands"} {
				if !strings.Contains(dec.Message, want) {
					t.Errorf("the message does not say %q:\n%s", want, dec.Message)
				}
			}
		})
	}

	if !containsString(reservedEntryIDs, hostHeldEntryID) {
		t.Errorf("reservedEntryIDs = %v, want %q listed", reservedEntryIDs, hostHeldEntryID)
	}

	plain := []string{
		`git status`,
		`git log --oneline -5`,
		`git add internal/core/guard/hostheld.go && git commit -m "fix(guard): a plain message"`,
		`make build`,
		`make precheck-gates`,
		`scripts/abcd.sh implement load --wait --narrow --timeout 90m -- go test -count=1 -run 'TestHostHeld' ./internal/core/guard/`,
		"git commit -F - <<'EOF'\nfix: a plain message\n\nA body with no substitution.\nEOF",
		"cat > notes.txt <<'EOF'\nplain text, a $HOME and a \\n escape\nEOF",
		"python3 - <<'EOF'\nprint('hello')\nEOF",
		`git commit -m "$(cat msg.txt)"`,
		`echo "$(date)"`,
		`printf '%s\n' "$(git rev-parse HEAD)"`,
		`rm -f build/out.o`,
		`git rm --cached old.txt`,
		`bash -c 'go vet ./...'`,
		`bash scripts/check.sh`,
		`while IFS= read -r line; do echo "$line"; done < list.txt`,
		`go test ./... 2>&1 | tee test.log`,
		`echo "IFS=: is a setting" > notes.txt`,
		`grep -rn 'rm -rf $D' internal/`,
		"cat <<'EOF'\nprinted only: $(not run)\nEOF",
		// The everyday pull-request and commit bodies (round 2, item 1): a
		// close paren and backticked prose in the body are data.
		"gh pr create --title \"guard: held shapes\" --body \"$(cat <<'EOF'\n## Summary\n1) the guard refuses `rm -rf $D` in a sub-agent\n2) attended sessions keep their verdict\nEOF\n)\"",
		"git commit -m \"$(cat <<'EOF'\nfix(guard): refuse held shapes\n\n1) a `bash -c` string it cannot read, and it's refused\nEOF\n)\"",
		"git commit -m \"$(cat <<-EOF\n\tfix: tabs stripped (see `x`)\n\tEOF\n)\"",
		`eval "$(ssh-agent -s)"`,
		"(( n = 1 << 4 ))",
		`echo $(( 1 << 4 ))`,
		`{ echo hi; echo there; } > out.txt`,
		`( cd sub && make )`,
		`find . -name '*.go' -exec gofmt -l {} +`,
		`xargs -n1 echo < list.txt`,
		// Round 3: a literal pattern, the pid alone, and single quotes.
		`git grep -n -F 'host-held-shape' -- internal/`,
		`grep -rn "literal text" docs/`,
		`echo "pid $$"`,
		"git grep -n -F '$${' -- internal/",
		"x=$(tr a-z A-Z <<< \"hi\")",
		"(( n = 1 << 2 )) && echo ok",
		// Round 7: an apostrophe outside the expansion, or in a substitution,
		// which opens quoting afresh, is read as it always was.
		`echo "${HOME}/it's"`,
		`echo "$(echo 'a')"`,
		`echo "$(( 1 + 2 ))"`,
		`{ { echo hi; } }`,
		`{ echo hi; { echo there; } } > out.txt`,
		// Round 8: a quoted brace, a brace in an array, and a subshell opened
		// with two parentheses holding no apostrophe read as before.
		`{ echo a; echo "}"; } > out.txt`,
		`{ a=( } ); echo "${a[0]}"; } > out.txt`,
		`((cd sub && make); true)`,
		"cat <<EOF\nhome is ${HOME}, it's here\nEOF",
		// Round 9: a quoted operand in arithmetic reads as before.
		`(( "$n" > 0 ))`,
		`echo $(( "$a" + 1 ))`,
		// Round 10: the quoted operands the allowlist keeps.
		`(( "$#" > 1 ))`,
		`echo $(( "${#arr[@]}" - 1 ))`,
		`(( "$x" == "$y" ))`,
		`for ((i=0; i<"$n"; i++)); do echo "$i"; done`,
		`if (( "$#" < 2 )); then echo "usage: x (a|b)"; fi`,
		`(( "$(wc -l < f)" > 0 )) && echo yes`,
		`x=$(( "$a" > "$b" ? "$a" : "$b" ))`,
		`(( "${x:-0}" > 0 && "${y:-0}" > 0 )) && echo "both; ok"`,
		// A dollar and a bracket that no shell expands: single-quoted,
		// escaped, or in a quoted delimiter's body.
		`grep -E '\$[0-9]+' prices.txt`,
		`grep -n '\$[A-Z_]' script.sh`,
		`sed -e 's/\$[0-9]*//' f`,
		`perl -ne 'print if /\$[a-z]/' f`,
		`grep -F '$[' file`,
		`grep '[$[]' f`,
		`echo '$[x]'`,
		`jq -r --arg p '$[0]' '.x' f`,
		`sqlite3 db 'select json_extract(j, "$[0]") from t'`,
		`git log --format='%h $[%an]'`,
		"cat <<'EOF'\nprice \\$[5]\nEOF",
		"cat <<EOF\nprice \\$[5]\nEOF",
		// Round 11: the process id in arithmetic, and a backtick whose
		// escapes hide nothing.
		`echo $(( $$ % 10 ))`,
		"echo `git rev-parse \\`echo HEAD\\``",
		"echo `printf '%s' \\\\n`",
		// Round 12: escaped double quotes in double-quoted backticks, and a
		// bracket in a brace expansion that is no subscript.
		"echo \"a `echo \\\"b c\\\"`\"",
		`echo ${v//['"]/}`,
		`echo ${x:-['a']}`,
		// Round 13: a double-quoted backtick operand with no escaped quote
		// in arithmetic.
		"echo $(( \"`echo 1`\" + 1 ))",
		// Round 14: subscripts, offsets and assignments that hide nothing.
		`echo "${m["key"]}"`,
		`echo ${m["$k"]} ${m["${k}"]}`,
		`echo ${a[1]} ${a[1][2]} "${a[@]}" ${#a[@]}`,
		`echo ${x:1:2} ${x: -1} ${x:(-2)} ${@:2}`,
		`echo ${x:-'default'} ${x:+"it is"} ${f:t}`,
		`echo "$a[1] ok" $a[2] "$HOME/x"`,
		`a[1]=v; m[key]=1; a["$k"]=v`,
		`echo x['a'] "price: $5"`,
		// Round 15: nested expansions in subscripts and offsets, and array
		// keys, that hide nothing.
		`echo ${a[${i}]} ${a[${#a[@]}-1]} ${x:${n}:${len:-2}} ${a[i+${j:-0}]}`,
		`a[${i}]=v; echo $a[${i}] "${a[${i:-0}]}"`,
		`declare -A m=(['my key']=1 [other]=2 ["$k"]=3 ["${k}"]=4)`,
		`a=([0]=x [1]="$y" [2]='z'); a+=([3]=w)`,
		`echo ${x:-'$(not run)'} ${a[1]:-'it is'}`,
		// A quoted key holding nothing a shell runs, zsh's flag delimiters
		// and modifiers, and a bracket after a parameter in prose.
		`m['key']=v; m["a-b"]=1; seen["$d/$f"]=1; urls["https://x"]=1`,
		`echo ${m["a.b"]} "${colors["dark-red"]}" ${m["$a.$b"]} ${m['key']} $x['a']`,
		`echo "$json[\"k\"]"; jq ".$field[\"x\"]" f; awk "{print $1[\"x\"]}" f`,
		`sed -E "s/$pat[\"']//" f`,
		`echo "$dir["`,
		`echo ${(ps:\t:)x} ${(pj:\0:)arr} ${(j:\t:)a} ${(ps:\n:)"$(cat f)"}`,
		`echo ${PWD:gs/\//_/} ${arr:#*\.go} ${a[1]:-[x]}`,
		// Round 16: a balanced brace in a default, a backslash before inert
		// punctuation in a nested expansion in a subscript, an ampersand in
		// a quoted key, the l and r flags' plain widths, and a brace word in
		// an array.
		`echo "${JSON:-{}}" ${x:-{}} "${x:-{a}}"`,
		`data="${DATA:-{\"a\": 1}}"`,
		`echo ${m[${k//\//_}]} ${m[${f%\.go}]} ${m[${k:-\ x}]}`,
		`m["${f%.*}"]=1; m["${f//\//_}"]=1`,
		`m=( ["key:1"]=a ["http://x?y=1&z"]=b ); echo "${m["http://x?y=1&z"]}"`,
		`echo ${(l:10::0:)n} ${(r:20:: :)x} ${(l:2:)x} ${(I:2:)x}`,
		`a=( {1..3} ); b=( x y ); c=( { } )`,
		`echo $(( ${#arr[@]} - 1 )) $(( ${x:-0} + 1 ))`,
		// Round 17: the flags that run nothing, glob qualifiers holding no
		// `e`, and a function definition.
		`echo ${(q)x} ${(Q)x} ${(z)x} ${(j:,:)a} ${(s: :)x} ${(f)"$(cat f)"} ${(U)x} ${(o)a} ${(k)m}`,
		`print -l *(.om[1,3]) **/*.go(.N) ${x:(-2)}`,
		`cleanup() { echo done; }; cleanup`,
		`echo "${json#{}" "${x:-{a} b}" $(( ${start:-$(date +%s)} )) ${(pj:$sep:)arr}`,
		// Round 18: regular expressions and patterns in a conditional, a
		// function with a subshell body, and a size qualifier.
		`[[ $branch =~ ^(feature|release)/ ]] && echo yes`,
		`[[ $1 =~ ^(--help|-h)$ ]] && usage`,
		`[[ $file =~ \.(jpe?g|png)$ ]]`,
		`if [[ $1 =~ ^(--help|-h)$ ]]; then usage; fi`,
		`[[ $x == @(release|beta) ]] || echo other`,
		`[[ ( $1 =~ ^(-h|--help)$ ) ]] && usage`,
		`f()(echo hello); f`,
		`print -l *(Lk+10)`,
		// A comment in a substitution.
		"x=$(git log -1 --format=%h # the last\n)",
		// bash's extended globs with alternatives, a default in parentheses
		// and an unclosed paren in a pattern.
		`ls *.@(jpeg|png)`,
		`echo ${VERSION:-(none)}`,
		`echo ${x//(/} ${y:-e}`,
		// Round 13: a size, link-count or time qualifier's range, a comment
		// after a blank in a substitution, and a conditional in a function
		// opened with the keyword.
		`print -l *(Lk+10) *(mh-2) *(.Lm-1) *(l+1)`,
		"x=$(echo a; # the last\n)",
		`function f { [[ $1 =~ \.(jpeg)$ ]]; }`,
		// Round 14: arrays in assignment position, after a declarator or a
		// keyword, a comment between an array's elements, range and sort
		// qualifiers, and a plain input redirection.
		`typeset -a a=(x y)`,
		`local a=(x)`,
		`a=(x y); echo $a`,
		`for f in *.go; do files+=("$f"); done`,
		"arr=(\n  a # one\n  b\n)",
		`ls *(Lk+10)`,
		`ls *(om[1,3])`,
		`ls <file`,
		// Round 15: a function written with a blank before its parentheses,
		// whose body opens with two brackets or an array, a conditional
		// after `name()`, redirections that look like ranges, and commands
		// that follow a group's close after a separator.
		`f () { [[ -n $1 ]] && echo y; }`,
		`cleanup () { [[ -d $tmp ]] && echo gone; }; trap cleanup EXIT`,
		`check () { if [[ -n $1 ]]; then echo y; fi; }`,
		`f () { local a=("$@"); echo ${#a}; }`,
		`foo () { arr=("$@"); }`,
		`f () { a=(one); }`,
		`f() { [[ $1 =~ \.(jpeg)$ ]]; }`,
		`f() { local a=("$@"); [[ -n $1 ]] && echo y; }`,
		`greet () { echo hi; }; greet`,
		`die () { echo "$*" >&2; exit 1; }`,
		"f ()\n{\n  [[ -n $1 ]]\n}",
		`cmd <1-in.txt >out`,
		`[[ $a < -1 && $b > 2 ]]`,
		`if true; then a=(x $y); else b=("$z"); fi`,
		`ls *(.) | (cat); a=(x y); (cd sub && make)`,
		// The rewrites commands/guard.md names for the forms that stay
		// refused.
		`f() { arr=(one two); }`,
		`local a; local b=(x $y)`,
	}
	for _, command := range plain {
		t.Run("plain "+command, func(t *testing.T) {
			if shape, ok := hostHeldShapeOf(command); ok {
				t.Errorf("held shape %s found in a plain command %q", shape.id, command)
			}
			if _, ok := HostHeld(command); ok {
				t.Errorf("HostHeld refused a plain command %q", command)
			}
		})
	}
}

// TestHostHeldDeepNestingReturnsPromptly: the reading is bounded, so text
// nested deep returns rather than doubling its work at each level, and
// nesting past what the guard reads is held (round 4: the substitution and arithmetic readers called each other
// with no memo, doubling the work at each level).
func TestHostHeldDeepNestingReturnsPromptly(t *testing.T) {
	cases := []struct {
		name, command string
		held          bool
	}{
		{"64 substitution and double-paren units", strings.Repeat("$( ((", 64), true},
		{"64 balanced units of valid shell", strings.Repeat("$( ((", 64) + "true" + strings.Repeat(") ) )", 64), true},
		{"60 nested subshells each opening with a double paren", strings.Repeat("((", 60) + "true" + strings.Repeat(") )", 60), false},
		{"500 nested subshells each opening with a double paren", strings.Repeat("((", 500) + "true" + strings.Repeat(") )", 500), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			done := make(chan bool, 1)
			go func() {
				_, ok := HostHeld(tc.command)
				done <- ok
			}()
			select {
			case ok := <-done:
				if tc.held && !ok {
					t.Errorf("HostHeld read %d bytes nested this deep as clean", len(tc.command))
				}
			case <-time.After(heldHangGuard):
				t.Fatalf("HostHeld did not return at all on %d bytes", len(tc.command))
			}
		})
	}
}

// heldNestedArith is the round 4 review's nested arithmetic: d arithmetic
// expansions, each inside the last, around one substitution.
func heldNestedArith(d int) string {
	return strings.Repeat("$(( ", d) + "$(true)" + strings.Repeat(" ))", d)
}

// heldFindExecEnv is find followed by n repeats of `-exec env`.
func heldFindExecEnv(n int) string {
	return "find ." + strings.Repeat(" -exec env", n)
}

// heldHangGuard is how long a test waits on a reading before calling it hung:
// far past any bounded reading, under -race and load included, and far short
// of an unbounded one (the round-4 doubling took 2^64 steps).
const heldHangGuard = time.Minute

// heldWithin runs f and reports whether it returned within d.
func heldWithin(d time.Duration, f func()) bool {
	done := make(chan struct{})
	go func() {
		f()
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-time.After(d):
		return false
	}
}

// TestHostHeldBoundedOnHostileText (round 5): text built to make the reading
// slow or large is held as unreadable, whether the length cap stops it or,
// under the cap, the reader's own bounds do. The bound is the assertion; the
// clock only catches a reading that never returns.
func TestHostHeldBoundedOnHostileText(t *testing.T) {
	cases := []struct{ name, command string }{
		{"nested arithmetic at D = 20000", heldNestedArith(20000)},
		{"find with 50000 repeats of -exec env", heldFindExecEnv(50000)},
		{"nested arithmetic at D = 8000, under the length cap", heldNestedArith(8000)},
		{"find with 6000 repeats of -exec env, under the length cap", heldFindExecEnv(6000)},
		{"a plain command of 70 KiB", "echo " + strings.Repeat("a", 70*1024)},
		{"2500 nested brace groups, each writing a file, around 2500 commands",
			strings.Repeat("{\n", 2500) + strings.Repeat("echo a\n", 2500) + strings.Repeat("} > out.txt\n", 2500)},
		{"2500 nested subshells, each writing a file, around 2500 commands",
			strings.Repeat("( ", 2500) + strings.Repeat("echo a; ", 2500) + strings.Repeat(") > out.txt ", 2500)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var shape hostHeldShape
			var ok bool
			if !heldWithin(heldHangGuard, func() { shape, ok = hostHeldShapeOf(tc.command) }) {
				t.Fatalf("the reading did not return at all on %d bytes", len(tc.command))
			}
			if !ok || shape.id != heldUnreadable {
				t.Errorf("shape = %q, %v; want %s on %d bytes", shape.id, ok, heldUnreadable, len(tc.command))
			}
		})
	}
}

// TestHeldReaderBoundedPastTheCap (round 5): the reader's own bounds, its
// nesting limit and the budget every word-step draws on, hold without the
// length cap in front of them.
func TestHeldReaderBoundedPastTheCap(t *testing.T) {
	for name, command := range map[string]string{
		"nested arithmetic at D = 20000":       heldNestedArith(20000),
		"find with 50000 repeats of -exec env": heldFindExecEnv(50000),
	} {
		t.Run(name, func(t *testing.T) {
			// The bound is asserted, not the clock: the reading stopped
			// because its budget was spent, and said so.
			r := &heldRead{left: heldBudget(len(command))}
			var found map[string]bool
			if !heldWithin(heldHangGuard, func() { found = heldShapesIn(r, command, 0) }) {
				t.Fatalf("the reader did not return at all on %d bytes", len(command))
			}
			if !r.over() {
				t.Errorf("the reading finished with %d of its budget left; want it spent", r.left)
			}
			if !found[heldUnreadable] {
				t.Errorf("found = %v; want %s", found, heldUnreadable)
			}
		})
	}
}

// TestHostHeldKeepsARegistryBlock: a registry block keeps its own reason and
// adds the held shape's after it; any other verdict becomes the held block,
// with its matches and notes kept; no one-shot allow passes either.
func TestHostHeldKeepsARegistryBlock(t *testing.T) {
	held, ok := HostHeld(`bash -c 'git push --force origin $(git branch --show-current)'`)
	if !ok {
		t.Fatal("no held shape")
	}
	block := Decision{Verdict: VerdictBlock, EntryID: "git-force-push", Message: "Blocked by the abcd guard (git-force-push): no.",
		Matches: []string{"git-force-push"}, AllowableOnce: true}
	got := WithHostHeld(block, held)
	if got.EntryID != "git-force-push" || !strings.HasPrefix(got.Message, block.Message) ||
		!strings.Contains(got.Message, hostHeldEntryID) || got.AllowableOnce {
		t.Errorf("a registry block held = %+v", got)
	}
	warn := Decision{Verdict: VerdictWarn, EntryID: syntheticEntryID, Matches: []string{syntheticEntryID}, Diagnostics: []string{"note"}}
	got = WithHostHeld(warn, held)
	if got.Verdict != VerdictBlock || got.EntryID != hostHeldEntryID || len(got.Diagnostics) != 1 ||
		len(got.Matches) != 2 || got.Matches[0] != hostHeldEntryID || got.Matches[1] != syntheticEntryID {
		t.Errorf("a warn held = %+v", got)
	}
}

// TestHostHeldRepoCorpus reads the repository's mined corpus of everyday
// commands for the held shapes and reports how many an unattended session would
// now be refused. The registry's verdicts are not touched by the shapes (Check
// never reads them); the count is the change an unattended session sees.
func TestHostHeldRepoCorpus(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "corpus", "repo-mined.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	total, longest, hits := 0, 0, map[string]int{}
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		total++
		longest = max(longest, len(line))
		if shape, ok := hostHeldShapeOf(line); ok {
			hits[shape.id]++
			t.Logf("held (%s): %s", shape.id, line)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range hits {
		n += c
	}
	t.Logf("repo corpus: %d lines, %d would be refused unattended %v; the longest is %d bytes, under the %d-byte cap",
		total, n, hits, longest, heldMaxText)
	if longest > heldMaxText {
		t.Errorf("a corpus line of %d bytes is past the %d-byte cap", longest, heldMaxText)
	}
	if total == 0 {
		t.Fatal("the corpus is empty")
	}
}
