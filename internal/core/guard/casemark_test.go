package guard

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// A line is judged with the marks the tokenizer sets and, where the strict
// reading does not confirm one, again with only the confirmed ones
// (casemark.go). The rows here use harmless words.

// marks returns, for each of segs that carries segment.casePattern, its words
// joined by spaces, a substitution's output spelled `?`.
func marks(segs []segment) []string {
	var out []string
	for _, s := range segs {
		if s.casePattern {
			out = append(out, strings.ReplaceAll(strings.Join(s.tokens, " "), string(unknownMark), "?"))
		}
	}
	slices.Sort(out)
	return out
}

// bothMarks returns the marks the tokenizer gives line and the ones the strict
// reading confirms.
func bothMarks(t *testing.T, line string) (given, kept []string) {
	t.Helper()
	segs, err := tokenize(line)
	if err != nil {
		t.Fatalf("tokenize(%q): %v", line, err)
	}
	given = marks(segs)
	(&markReading{strict: true}).read(line, segs)
	return given, marks(segs)
}

// caseSettings are the places a case is written in: %s is the case.
var caseSettings = []struct{ name, text string }{
	{"at the top level", "%s"},
	{"in a subshell", "(\n%s\n)"},
	{"in a brace group", "{\n%s\n}"},
	{"in a function's body", "f() {\n%s\n}"},
	{"in a loop's body", "for i in one two; do\n%s\ndone"},
	{"in an if body", "if true; then\n%s\nfi"},
}

// testLines is every string the package's tests write out.
func testLines(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), e.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				if s, err := strconv.Unquote(lit.Value); err == nil {
					out = append(out, s)
				}
			}
			return true
		})
	}
	return out
}

// TestCaseMarkOnlyShrinks: whatever the text, a strict reading adds no mark
// and no command, and a reading that is not strict takes none.
func TestCaseMarkOnlyShrinks(t *testing.T) {
	lines := testLines(t)
	marked, kept := 0, 0
	for _, line := range lines {
		for _, setting := range caseSettings {
			text := strings.ReplaceAll(setting.text, "%s", line)
			before, err := tokenize(text)
			if err != nil {
				continue
			}
			after, _ := tokenize(text)
			plain, _ := tokenize(text)
			(&markReading{strict: true}).read(text, after)
			(&markReading{}).read(text, plain)
			if len(after) != len(before) {
				t.Fatalf("%q: %d commands read, %d before", text, len(after), len(before))
			}
			for i := range after {
				if after[i].casePattern && !before[i].casePattern {
					t.Errorf("%q: command %q has a mark the tokenizer did not give", text, after[i].tokens)
				}
				if plain[i].casePattern != before[i].casePattern {
					t.Errorf("%q: command %q: the mark changed in a reading that is not strict", text, plain[i].tokens)
				}
				if before[i].casePattern {
					marked++
				}
				if after[i].casePattern {
					kept++
				}
			}
		}
	}
	// The comparison says nothing over lines no rule marks.
	if len(lines) < 1000 || kept == 0 || marked == kept {
		t.Errorf("%d lines, %d marks given, %d kept; want many lines, with marks both kept and taken", len(lines), marked, kept)
	}
}

// TestCaseMarkKeepsOrdinaryShapes: the ordinary cases here keep every mark the
// tokenizer gives them, in each setting and after the shell of each row.
func TestCaseMarkKeepsOrdinaryShapes(t *testing.T) {
	const arm = `case $1 in a|b) echo one;; *) echo two;; esac`
	rows := []string{
		arm,
		`case "$1" in "$P") echo one;; esac`,
		`case $1 in a) case $2 in b|c) echo one;; *) echo two;; esac;; d) echo three;; esac`,
		"case $1 in\n  # a comment\n  a)\n    echo one\n    ;;\n  b|c) ;;\nesac",
		"case $1\nin a) echo one;; esac",
		"case $1 in\na) echo one\nesac",
		`case "$(uname -s)" in Linux) echo one;; esac`,
		`case $1 in [a-z]*) echo one;; [[:digit:]]) echo two;; esac`,
		`case $1 in -h|--help) echo one;; (c) echo two;; esac`,
		"set -euo pipefail\n# turn the colours off\n" + arm,
		"x=1 y=\"two ${three}\"\nexport Z=$x\nprintf '%s\\n' \"$y\" >&2\n" + arm,
		"echo one && echo two || echo three | cat &\nwait\n! test -d /tmp || true\n" + arm,
		"cat <<'EOF'\nusage: f a) b)\n  run \\\nEOF\n" + arm,
		"cat <<-\"EOF\" >&2\n\tone `date` $(\n\tEOF\n" + arm,
		"test $1 = a || exit\n" + arm,
		"usage() {\n  echo \"$0\" >&2\n}\nmain() (\n  cd /tmp || exit\n)\n" + arm,
		"for f in a b *.sh; do\n  echo \"$f\"\ndone\nwhile read -r line; do echo \"$line\"; done < f\n" + arm,
		"if test -n \"$1\"; then\n  echo one\nelif true; then\n  echo two\nelse\n  echo three\nfi\n" + arm,
		"d=\"$(cd \"$(dirname \"$0\")\" && pwd)\" 2>/dev/null\n" + arm,
		`while test -n "$1"; do case $1 in a) shift;; esac; done`,
		"echo one >\"$f\" 2>'/dev/null'\ncat <\"$f\" >>\"${log}\"\nfind . -name '*.go' -exec echo {} \\;\n" + arm,
	}
	rows = append(rows,
		"export PATH=\"$HOME/bin:$PATH\"\nlocal x=\"$1\"\ndeclare -a y\nunset IFS\n"+arm,
		"read -r -p \"$q: \" answer\nprintf -- \"$fmt\"\nprintf '%s: %s\\n' \"$a\" \"$b\"\nprint -r -- \"$x\"\n"+arm,
		"echo 'one!x' \"two! three\"\ntest $1 != \"a!=b\" || ! true\necho done!\n"+arm,
		"true &&\n  true ||\n  true |\n  cat\n! true\n( true & )\n{ true; }\n>out\n"+arm,
		"trapped=1\necho trap mapfile printf -v\n"+arm,
	)
	marked := 0
	for _, row := range rows {
		for _, setting := range caseSettings {
			text := strings.ReplaceAll(setting.text, "%s", row)
			given, kept := bothMarks(t, text)
			marked += len(given)
			if !slices.Equal(given, kept) {
				t.Errorf("%s: %q: kept %q of the marks %q", setting.name, text, kept, given)
			}
		}
	}
	if marked == 0 {
		t.Error("no row was given a mark")
	}
}

// TestCaseMarkIsTakenInDoubt: after each row here, a plain case on a line of
// its own keeps no mark.
func TestCaseMarkIsTakenInDoubt(t *testing.T) {
	const arm = "case x in a) echo one;; esac"
	rows := []struct{ name, before string }{
		{"an alias", "alias g=git"},
		{"an alias written with quotes and backslashes", "al\"ia\"\\s g=git"},
		{"an alias split by a continued line", "ali\\\nas g=git"},
		{"the word in a comment", "# no alias here"},
		{"the word in a string", "echo 'disable it'"},
		{"an option builtin", "shopt -s nullglob"},
		{"an emulation", "emulate sh"},
		{"the history characters", "HISTCHARS=x"},
		{"a set of another option", "set -f"},
		{"a quote of byte codes", `echo $'\x41'`},
		{"a parameter with an operator", "echo ${x:-y}"},
		{"a count of arguments", "echo $#"},
		{"a backtick", "echo `date`"},
		{"arithmetic", "echo $((1+2))"},
		{"a test of two brackets", "[[ -n x ]]"},
		{"an array", "v=(one two)"},
		{"a continued line", "echo one \\\n two"},
		{"a here-string", "cat <<<x"},
		{"a here-document with a bare delimiter", "cat <<E\nx\nE"},
		{"a function keyword", "function f { :; }"},
		{"a loop with no list", "for x; do :; done"},
		{"a case in a substitution", "echo $(case y in b) :;; esac)"},
		{"a comment in a substitution", "echo $(\n# note\n)"},
		{"a bracket left open", "echo a["},
		{"a brace in a word", "echo a{b,c}"},
		{"a group closed on nothing open", "}"},
		{"a carriage return", "echo one\r"},
		{"a word glued to a parenthesis", "echo a(N)"},
		{"an eval", "eval true"},
		{"a source", "source f"},
		{"a dot", ". f"},
		{"a command named after another word", "command eval true"},
		{"a first word holding a dot", "./f"},
		{"a first word in quotes", `"echo" one`},
		{"a first word in a variable", "$x one"},
		{"a test in a bracket", "[ -n x ]"},
		{"an operator with no command", "& true"},
		{"an operator after an operator", "true && ; true"},
		{"a comment with a quote", "# it's"},
		{"a comment with a parenthesis", "# (one)"},
		{"a letter outside ASCII", "echo caf\u00e9"},
		{"an escaped letter outside ASCII", "echo \\\u00e9"},
		{"a set of operands", "set -- a b"},
		{"a set with a redirection", "set >f -e"},
		{"a listed word in capitals", "echo ALIAS"},
		{"a listed word inside a name", "echo BASH_ALIASES"},
		{"a trap", "trap true EXIT"},
		{"a mapfile", "mapfile -C true lines"},
		{"a readarray", "readarray lines"},
		{"a printf into a variable", "printf -v x y"},
		{"a printf into a glued variable", "printf -vx y"},
		{"a printf of a variable format", `printf "$f"`},
		{"a printf after builtin", "builtin printf -v x y"},
		{"a print into a variable", "print -v x y"},
		{"a declaration of a variable name", `export "$x"`},
		{"a declaration of a built name", `declare "A${b}=1"`},
		{"a nameref", "declare -n r=x"},
		{"a read into a variable name", `read -r "$x"`},
		{"an unset of a variable name", "unset $x"},
		{"a zsh assignment of a variable name", `zstyle -a x y "$z"`},
		{"an empty group", "( )"},
		{"an empty brace group", "{ }"},
		{"a group ending in an operator", "( true && )"},
		{"a group ending in a pipe", "( true | )"},
		{"an empty condition", "if then true; fi"},
		{"an empty branch", "if true; then fi"},
		{"an empty other branch", "if true; then true; else fi"},
		{"an empty loop", "while true; do done"},
		{"an empty loop condition", "while do true; done"},
		{"an operator at the end of an arm", "case y in b) true && ;; esac"},
		{"a negation of nothing", "( ! )"},
		{"an empty substitution after an operator", "echo $(true &&)"},
		{"a history expansion", "echo a!b"},
		{"a history expansion in a string", `echo "a!b"`},
		{"a history expansion first", "!true"},
		{"a redirection to nothing", "echo >!"},
	}
	for _, row := range rows {
		text := row.before + "\n" + arm
		given, kept := bothMarks(t, text)
		if !slices.Contains(given, "case x in a") {
			t.Errorf("%s: %q: the tokenizer marks %q; want the case's", row.name, text, given)
		}
		if slices.Contains(kept, "case x in a") {
			t.Errorf("%s: %q: the case after it keeps its mark", row.name, text)
		}
	}
}

// TestReshapes: the words that take every mark are found wherever they stand,
// and `set` with the plain options is not one of them.
func TestReshapes(t *testing.T) {
	for _, text := range []string{
		`alias g=git`, `unalias g`, `# an alias`, `echo "en""able"`, `d\isable x`,
		`setopt x`, `unsetopt x`, `shopt -p`, `options[x]=on`, `emulate sh`, `histchars=x`, `HistChars=x`,
		`echo $'a'`, "echo $\\\n'a'",
		`set -f`, `set +o history`, `set -o errexit`, `set -o`, `set -`, `set $x`, `set -e -a`,
		`set --`, `set -- -f`, `set a -f`, `set -e x`, `set >f`, `set -e>f`, `set >/dev/null -f`,
		`set -eo pipefail2`, `ALIAS`, `BASH_ALIASES`, `Shopt`,
		"echo a\\\\\nset -f", "echo a\\\\\nalias x=y", "se\\\nt -f", "s\\\ne\\\nt -f", "al\\\\\\\nias x=y",
	} {
		if !reshapes(text) {
			t.Errorf("reshapes(%q) = false; want true", text)
		}
	}
	for _, text := range []string{
		``, `set`, `set -e`, `set -eux`, `set +e`, `set -o pipefail`, `set -euo pipefail`,
		`set -x; ls -f`, `(set -e)`, `set -e # x`, `set -e && ls -f`, `unset x`, `reset -f`,
		`git config --set k v`, `git remote set-url a b`, `echo offset -f`, `echo "$a"`,
		"set -e \\\n-u", "echo a\\\\\nset -e",
	} {
		if reshapes(text) {
			t.Errorf("reshapes(%q) = true; want false", text)
		}
	}
}

// TestCaseMarkOnTextCutOff: a text that ends in the middle of a construct is
// read without fault, and a pattern list not read whole keeps no mark.
func TestCaseMarkOnTextCutOff(t *testing.T) {
	const whole = "a=1 b=\"$(echo ')' ${c} $1)\" d 'e' \\f >&2\n" +
		"cat <<-'E'\n\tf\n\tE\n" +
		"g() { for h in i; do if j; then case k in (l|m) n;; esac; fi; done; }\n" +
		"while o; do ! p | q && r & done\n"
	for i := range len(whole) + 1 {
		for _, tail := range []string{"", "\\", "\\\n", "$", "<", "`", "\"", "'", "${", "$("} {
			patternEnds(whole[:i] + tail)
		}
	}
	for _, text := range []string{"case x in a", "case x in a |", "case x in (a", "case x\nin\na"} {
		if ends, _ := patternEnds(text); len(ends) != 0 {
			t.Errorf("patternEnds(%q) = %v; want none", text, ends)
		}
	}
	if _, stopped := patternEnds(whole); stopped {
		t.Errorf("patternEnds(%q) stopped; want the whole text read", whole)
	}
}

// TestCaseMarkInATextAnotherRuns: a text handed to a shell with -c is read for
// the same judgement, and has no mark confirmed where the outer reading
// stopped.
func TestCaseMarkInATextAnotherRuns(t *testing.T) {
	carried := func(line string) []string {
		segs, err := tokenize(line)
		if err != nil {
			t.Fatalf("tokenize(%q): %v", line, err)
		}
		(&markReading{strict: true}).read(line, segs)
		all, _ := expandPayloads(segs, 0)
		var inner []segment
		for _, s := range all {
			if s.carrier != 0 {
				inner = append(inner, s)
			}
		}
		return marks(inner)
	}
	const evaluated = "eval 'case x in a) echo one;; esac'"
	if got := carried(evaluated); len(got) != 0 {
		t.Errorf("%q: marks %q; want none", evaluated, got)
	}
	for _, run := range []string{"bash -c 'case x in a) echo one;; esac'", "sh -c 'case x in a) echo one;; esac'"} {
		if got := carried(run); !slices.Contains(got, "case x in a") {
			t.Errorf("%q: marks %q; want the case's", run, got)
		}
		for _, before := range []string{"alias g=git\n", "echo ${x:-y}\n"} {
			if got := carried(before + run); len(got) != 0 {
				t.Errorf("%q: marks %q; want none", before+run, got)
			}
		}
	}
}

// frobRegistry holds one rule on a program no system has: `frob --force`.
func frobRegistry() Registry {
	return Registry{SchemaVersion: 1, Entries: map[string]Entry{"frob-force": {
		Tier: TierBlocker, Why: "w", Successor: "s", Pattern: Pattern{Command: "frob", Flags: []string{"--force"}},
	}}}
}

// confirmNothing puts a strict reading that confirms no mark in the reader's
// place until the test ends. A test that calls it does not run in parallel.
func confirmNothing(t *testing.T) {
	t.Helper()
	was := confirmedEnds
	t.Cleanup(func() { confirmedEnds = was })
	confirmedEnds = func(string) (map[int]int, bool) { return nil, false }
}

const (
	// A value set, a case pattern holding a variable, and a later command that
	// uses the value: with the mark the pattern is one word, and without it the
	// variable's words are a command that forgets the value.
	valueKept = "F=--force\nv='unset F'\ncase 1 in\n$v) ;;\nesac\nfrob \"$F\""
	// An ordinary case whose one pattern is a quoted variable.
	variablePattern = "x=$(cmd)\ncase $1 in\n\"$x\")\ntrue\n;;\nesac"
)

// TestCaseMarkReadingsShareNoState: each judgement reads the whole line on its
// own, so what one makes of a pattern changes nothing the other reads, and the
// stricter verdict stands.
func TestCaseMarkReadingsShareNoState(t *testing.T) {
	confirmNothing(t)
	// A reading is one check's, so each check here gets its own.
	unconfirmed := func(r Registry, line string) (Decision, error) {
		strict := r
		strict.marks = &markReading{strict: true}
		return strict.check(line)
	}
	for _, row := range []struct {
		r                 Registry
		line              string
		plain, none, both Verdict
	}{
		{frobRegistry(), valueKept, VerdictBlock, VerdictAllow, VerdictBlock},
		{Defaults(), variablePattern, VerdictAllow, VerdictBlock, VerdictBlock},
	} {
		r := row.r
		for _, judged := range []struct {
			name  string
			judge func(string) (Decision, error)
			want  Verdict
		}{
			{"the tokenizer's marks", r.check, row.plain},
			{"no mark confirmed", func(line string) (Decision, error) { return unconfirmed(r, line) }, row.none},
			{"both", r.Check, row.both},
		} {
			d, err := judged.judge(row.line)
			if err != nil || d.Verdict != judged.want {
				t.Errorf("%q with %s: %q, %v; want %q", row.line, judged.name, d.Verdict, err, judged.want)
			}
		}
	}
}

// TestSecondJudgementReaches: an ordinary case line is not refused while its
// marks are confirmed and is refused once none is, at the ways in and the texts
// and commands its rows name. A pattern's words are then a command's.
func TestSecondJudgementReaches(t *testing.T) {
	const spelled = variablePattern
	// stopped reports whether line is refused.
	stopped := func(line string) func() bool {
		return func() bool {
			d, err := Defaults().Check(line)
			if err != nil {
				t.Fatalf("%q: %v", line, err)
			}
			return d.Verdict == VerdictBlock
		}
	}
	stage, _, _ := stageFiles(t)
	rows := []struct {
		name    string
		stopped func() bool
	}{
		{"the check", stopped(spelled)},
		{"the stage check", func() bool {
			return StageProgramRefusal(stage, "v='claude --version'\ncase 1 in\n$v) ;;\nesac") != ""
		}},
		{"a text given to -c", stopped("bash -c '" + spelled + "'")},
		{"a command string another program runs", stopped("flock /tmp/l -c '" + spelled + "'")},
		{"a command env -S builds", stopped("env -S sh -c '" + spelled + "'")},
	}
	for _, row := range rows {
		if row.stopped() {
			t.Errorf("%s: refused while the marks are confirmed", row.name)
		}
	}
	confirmNothing(t)
	for _, row := range rows {
		if !row.stopped() {
			t.Errorf("%s: not refused with no mark confirmed", row.name)
		}
	}
}

// TestSecondJudgementReachesTheApprover: the approver reads a line with an
// unconfirmed mark twice. It refuses a variable where a program is named under
// either reading, so the readings are counted rather than their answers.
func TestSecondJudgementReachesTheApprover(t *testing.T) {
	confirmNothing(t)
	none, read := confirmedEnds, 0
	confirmedEnds = func(text string) (map[int]int, bool) {
		read++
		return none(text)
	}
	approveShell(clean(), nil, variablePattern)
	if read != 2 {
		t.Errorf("the line was read %d times; want once for each judgement", read)
	}
}

// TestSecondAnswerAtTheStageCheck: of the two answers the refusal stands,
// whichever judgement gave it. With the marks a pattern's words are a pattern;
// with none confirmed they are commands.
func TestSecondAnswerAtTheStageCheck(t *testing.T) {
	stage, _, _ := stageFiles(t)
	for _, row := range []struct {
		name  string
		line  string
		alone bool // passes while the marks are confirmed
	}{
		// A variable's words are a command to the second judgement alone,
		// where they forget the value the first refuses.
		{"refused by the first", "v='unset P'\nP=claude\ncase 1 in\n$v) ;;\nesac\n$P --version", false},
		// As a command they name an agent.
		{"refused by the second", "v='claude --version'\ncase 1 in\n$v) ;;\nesac", true},
	} {
		if got := StageProgramRefusal(stage, row.line) == ""; got != row.alone {
			t.Errorf("%s: %q passes = %t with the marks confirmed; want %t", row.name, row.line, got, row.alone)
		}
		t.Run(row.name, func(t *testing.T) {
			confirmNothing(t)
			if StageProgramRefusal(stage, row.line) == "" {
				t.Errorf("%q passes with no mark confirmed; want it refused", row.line)
			}
		})
	}
}

// TestSecondAnswerAtTheApprover: of the two answers the refusal stands,
// whichever judgement gave it. The approver refuses a variable where a program
// is named under either reading, so the rows here tell its two answers apart by
// a rule that names another flag at the line's second reading.
func TestSecondAnswerAtTheApprover(t *testing.T) {
	const line = "case $1 in\nx)\ntrue\n;;\nesac\nfrob --force"
	for _, row := range []struct{ name, first, second string }{
		{"refused by neither", "--other", "--other"},
		{"refused by the first", "--force", "--other"},
		{"refused by the second", "--other", "--force"},
	} {
		t.Run(row.name, func(t *testing.T) {
			ld := clean()
			ld.Registry = frobRegistry()
			// Every copy of the rules shares this slice.
			flags := ld.Registry.Entries["frob-force"].Pattern.Flags
			flags[0] = row.first
			confirmNothing(t)
			none, read := confirmedEnds, 0
			confirmedEnds = func(text string) (map[int]int, bool) {
				if read++; read == 2 {
					flags[0] = row.second
				}
				return none(text)
			}
			want := row.first == "--other" && row.second == "--other"
			if got := approveShell(ld, nil, line); got.Allow != want || read != 2 {
				t.Errorf("%q: allow = %t after %d readings; want %t after two", line, got.Allow, read, want)
			}
		})
	}
}

// TestCaseMarkInAGitSettingsCommand: the shell command a git setting holds is
// read for the line's judgement. The setting's name is a listed word, so no
// mark in that command stays.
func TestCaseMarkInAGitSettingsCommand(t *testing.T) {
	const line = "git -c alias.x='!case x in a) true;; esac' x"
	r := Defaults()
	r.marks = &markReading{strict: true}
	segs, err := tokenize(line)
	if err != nil {
		t.Fatalf("tokenize(%q): %v", line, err)
	}
	r.marks.read(line, segs)
	out, _ := r.expandGitAliases(segs)
	if len(out) <= len(segs) {
		t.Fatalf("%q: the setting's command was not read", line)
	}
	if got := marks(out); len(got) != 0 {
		t.Errorf("%q: marks %q; want none", line, got)
	}
}

// TestBuiltCommandsHandOnTheJudgement reads the package's source: a command
// written out of another is written with that command's judgement (read).
func TestBuiltCommandsHandOnTheJudgement(t *testing.T) {
	// The tokenizer's commands are read once it has made them. These others
	// are asked only for a program's name and are never judged.
	probes := map[string]bool{
		"findDeletesWhatItFinds": true, "findClauseRemovesTrees": true,
		"stringRemovesTrees": true, "processSearchReading": true,
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	built := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") || name == "tokenize.go" {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			in := ""
			switch d := d.(type) {
			case *ast.FuncDecl:
				in = d.Name.Name
			case *ast.GenDecl:
				if v, ok := d.Specs[0].(*ast.ValueSpec); ok {
					in = v.Names[0].Name
				}
			}
			for _, lit := range segmentLiterals(d) {
				if len(lit.Elts) == 0 || probes[in] {
					continue
				}
				built++
				if !slices.ContainsFunc(lit.Elts, func(e ast.Expr) bool {
					kv, ok := e.(*ast.KeyValueExpr)
					return ok && fmt.Sprint(kv.Key) == "read"
				}) {
					t.Errorf("%s: %s builds a command with no read", name, in)
				}
			}
		}
	}
	if built < 8 {
		t.Errorf("saw %d built commands; want every one the package writes", built)
	}
}

// What a caller of the tokenizer does with the mark of the commands it gets.
const (
	asMade   = "gets the commands with the tokenizer's marks, to pass on or to ask about them"
	reads    = "reads them for its judgement (markReading.read)"
	noneRead = "never reads the mark"
)

// TestEveryTokenizerCallerSaysWhatItDoesWithTheMark names each function that
// tokenizes a text, so a new one says whether it reads the mark.
func TestEveryTokenizerCallerSaysWhatItDoesWithTheMark(t *testing.T) {
	callers := map[string]string{
		"judgeCalls":             reads,
		"expandPayloads":         reads,
		"expandGitAliasesAt":     reads,
		"shellInspect":           asMade,
		"sourcedTextCanCd":       asMade,
		"BranchActs":             noneRead,
		"HoldsDelete":            noneRead,
		"dotenvText":             noneRead,
		"recordActsOf":           noneRead,
		"redirectWords":          noneRead,
		"sourcedChangesDir":      noneRead,
		"spellPayload":           noneRead,
		"stringHoldsRecursiveRm": noneRead,
		"textSpellsHazard":       noneRead,
		"wrapIntact":             noneRead,
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") || name == "tokenize.go" {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			in := "a package variable of " + name
			if fn, ok := d.(*ast.FuncDecl); ok {
				in = fn.Name.Name
			}
			tokenized, read := 0, 0
			ast.Inspect(d, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				switch fn := call.Fun.(type) {
				case *ast.Ident:
					if fn.Name == "tokenize" || fn.Name == "tokenizeAt" || fn.Name == "shellInspect" {
						tokenized++
					}
				case *ast.SelectorExpr:
					// markReading.read is the one read of two arguments here.
					if fn.Sel.Name == "read" && len(call.Args) == 2 {
						read++
					}
				}
				return true
			})
			if tokenized == 0 {
				continue
			}
			seen[in] = true
			switch does, ok := callers[in]; {
			case !ok:
				t.Errorf("%s: %s tokenizes a text; say here what it does with the mark", name, in)
			case does == reads && read < tokenized:
				t.Errorf("%s: %s tokenizes %d texts and reads %d of them for a judgement", name, in, tokenized, read)
			}
		}
	}
	for in := range callers {
		if !seen[in] {
			t.Errorf("%s tokenizes nothing here; take its row out", in)
		}
	}
}

// segmentLiterals is every segment written out below n, those of a slice
// literal among them.
func segmentLiterals(n ast.Node) []*ast.CompositeLit {
	isSegment := func(e ast.Expr) bool {
		id, ok := e.(*ast.Ident)
		return ok && id.Name == "segment"
	}
	var out []*ast.CompositeLit
	ast.Inspect(n, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		if isSegment(lit.Type) {
			out = append(out, lit)
		}
		if slice, ok := lit.Type.(*ast.ArrayType); ok && isSegment(slice.Elt) {
			for _, e := range lit.Elts {
				if element, ok := e.(*ast.CompositeLit); ok && element.Type == nil {
					out = append(out, element)
				}
			}
		}
		return true
	})
	return out
}

// TestCaseMarkWorkGrowsWithTheLine: over these lines of many `set` commands,
// the work of judging a line grows with it. Only the last is judged twice.
func TestCaseMarkWorkGrowsWithTheLine(t *testing.T) {
	for _, unit := range []string{"set -e; ", "set -eux -o pipefail; ", "echo set one; "} {
		work := func(n int) int {
			line := strings.Repeat(unit, n) + "\ncase x in a) echo one;; esac"
			done := 0
			workTally = &done
			defer func() { workTally = nil }()
			if _, err := Defaults().checkBoth(line); err != nil {
				t.Fatalf("%q: %v", unit, err)
			}
			return done
		}
		if small, large := work(200), work(800); large > 5*small {
			t.Errorf("%q four times over: work %d, then %d", unit, small, large)
		}
	}
}

// TestBothReadings: the second judgement is made only where a mark was not
// confirmed, under a reading of its own.
func TestBothReadings(t *testing.T) {
	for _, lost := range []bool{false, true} {
		var seen []*markReading
		got := bothReadings(Registry{}, func(r Registry) int {
			seen = append(seen, r.marks)
			r.marks.lost = lost
			return len(seen)
		}, func(first, second int) int { return 10*first + second })
		want, judged := 1, 1
		if lost {
			want, judged = 12, 2
		}
		if got != want || len(seen) != judged || seen[0].strict || lost && (!seen[1].strict || seen[1] == seen[0]) {
			t.Errorf("lost=%v: got %d over %d judgements; want %d over %d", lost, got, len(seen), want, judged)
		}
	}
}

// TestCaseMarkNeverMilder: over every string the tests write out, a line's
// verdict is at least the one the tokenizer's marks give it, whatever the
// strict reading confirms.
func TestCaseMarkNeverMilder(t *testing.T) {
	rank := map[Verdict]int{VerdictAllow: 0, VerdictWarn: 1, VerdictBlock: 2}
	lines := testLines(t)
	never := func(r Registry, lines []string) {
		t.Helper()
		for _, line := range lines {
			plain, plainErr := r.check(line)
			both, bothErr := r.checkBoth(line)
			if plainErr != nil && bothErr == nil {
				t.Errorf("%q: an error with the tokenizer's marks, %q with both", line, both.Verdict)
			}
			if plainErr == nil && bothErr == nil && rank[both.Verdict] < rank[plain.Verdict] {
				t.Errorf("%q: %q with both readings, %q with the tokenizer's marks", line, both.Verdict, plain.Verdict)
			}
		}
	}
	never(Defaults(), lines)
	confirmNothing(t)
	never(Defaults(), lines)
	never(frobRegistry(), []string{valueKept})
}
