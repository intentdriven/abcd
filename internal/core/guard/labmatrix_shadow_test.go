package guard

import (
	"os"
	"path/filepath"
	"testing"
)

// up is a copy from the worktree three folders up, into abcd's home
// folder's lab store, written after a cd to /tmp that a shadowed cd may
// not take.
const up = ` && cp r.json ../../../@S@/matrix/r/run.json`

// TestAShadowDefinitionHoldsFromTheLinesStart: a function the line defines
// under cd or pushd holds for a function's body or a loop's pass written
// before the definition, which runs after it, so the cd there may move
// nothing too; on a line that defines a function, so does an eval or a
// command word the line does not fix, which can define one.
func TestAShadowDefinitionHoldsFromTheLinesStart(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{"g_cd": "cd() { :; }\n"})
	wantLabBlock(t, wt, []string{
		`f() { cd /tmp` + up + `; }; cd() { :; }; f`,
		`f() { pushd /tmp` + up + `; }; pushd() { :; }; f`,
		`for i in 1 2; do pushd /tmp` + up + `; popd; pushd() { :; }; done`,
		`f() { cd /tmp` + up + `; }; eval 'cd() { :; }'; f`,
		`f() { cd /tmp` + up + `; }; $def; f`,
		`f() { cd /tmp` + up + `; }; source ./g_cd; f`,
		`f() { eval cd /tmp; }; alias cd=:; f; cp r.json ../../../@S@/matrix/r/run.json`,
	})
	wantNotLabBlock(t, wt, []string{`g() { :; }; cd /tmp && touch x`, `cd /tmp && touch x; f() { :; }`,
		`f() { eval 'echo hi'; }; f; cp r.json run.json`})
}

// TestAnAliasAnywhereOnTheLineMakesASourceLeadAnywhere: an alias the line
// defines after a function whose body sources a file is expanded in that
// file when the function runs, so the source leads anywhere.
func TestAnAliasAnywhereOnTheLineMakesASourceLeadAnywhere(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{"ok": "VIRTUAL_ENV=1\nexport VIRTUAL_ENV\n"})
	wantLabBlock(t, wt, []string{
		`f() { source ./ok; }; alias export='cd ../../..;:'; f; cd @S@ && cp r.json matrix/r/run.json`,
	})
}

// TestAShadowInAShellOfItsOwnEndsWithIt: a source or a definition inside
// `( … )` changes nothing in the line's own shell, so a cd after the group
// is read as written; a glob qualifier the tokenizer reads as a group
// running `.` is one.
func TestAShadowInAShellOfItsOwnEndsWithIt(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{"g_cdfn": "cd() { echo hi; }\n", "proj/x": "", "build/x": ""})
	wantNotLabBlock(t, wt, []string{
		`print -l **/*(.) > /tmp/all.txt && cd build && touch x.txt`,
		`ls *(.) && cd proj && touch x.txt`,
		`(source ./g_cdfn && make); cd proj && touch stamp`,
	})
}

// TestADisabledBuiltinOrCdableVarsLeadsAnywhere: disable or enable at a
// command's place takes the cd builtin away, as a function under its name
// does; and zsh's CDABLE_VARS, however the line sets it, reads a relative
// cd operand as a parameter's value, as `~name` is.
func TestADisabledBuiltinOrCdableVarsLeadsAnywhere(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{"proj/x": ""})
	wantLabBlock(t, wt, []string{
		`disable cd; cd /tmp` + up,
		`enable -n cd; cd /tmp` + up,
		`builtin disable cd; cd /tmp` + up,
		`disable -m 'c*'; cd /tmp` + up,
	})
	into := ` cd x/@S@ && cp r.json matrix/r/run.json`
	wantLabBlock(t, wt, []string{
		`setopt cdablevars; x=@H@;` + into,
		`setopt CDABLE_VARS; x=@H@;` + into,
		`set -o cdablevars; x=@H@;` + into,
		`set -T; x=@H@;` + into,
		`options[cdablevars]=on; x=@H@;` + into,
		`setopt $o; x=@H@;` + into,
	})
	wantNotLabBlock(t, wt, []string{
		`setopt extendedglob; cd proj && touch stamp`,
		`set -e; cd proj && touch stamp`,
	})
}

// TestACdThroughALinkIsReadWhereItLeads: a cd through a link whose own name
// is not abcd's home folder but which leads there names the lab store by
// where it leads, so the store rule reads the line.
func TestACdThroughALinkIsReadWhereItLeads(t *testing.T) {
	wt := worktreeInStore(t)
	if err := os.Symlink(filepath.Join("..", "..", ".."), filepath.Join(wt.files.dir, "1")); err != nil {
		t.Fatal(err)
	}
	wantLabBlock(t, wt, []string{
		`cd 1/@S@ && cp r.json matrix/r/run.json`,
		`cd 1/@S@; touch matrix/x`,
		`cd 1/@S@ && mkdir -p matrix/zz`,
	})
}

// TestASourcedFileDefinesOnlyListedFunctions: a sourced file may define only
// the functions sourcedFunctions names, and a call counts as one only after
// an unconditional definition at the file's top level earlier in it. A file
// that defines trap, read, alias, emulate, pwd or mktemp, or calls a
// function before or outside its definition, can cd.
func TestASourcedFileDefinesOnlyListedFunctions(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{
		"p_return":  "trap 'cd ../../..' RETURN\ntrap() { :; }\n",
		"p_debug":   "trap 'cd ../../..' DEBUG\n:\ntrap - DEBUG\ntrap() { :; }\n",
		"p_read":    "read CDPATH < ./cdp\nread() { :; }\n",
		"p_alias":   "alias true='cd ../../..'\ntrue\nalias() { :; }\n",
		"p_emulate": "if false; then emulate() { :; }; fi\nemulate sh -c 'cd ../../..'\n",
		"p_mktemp":  "mktemp() { echo /tmp; }\n",
		"p_pwd":     "pwd() { echo /usr; }\n",
		"p_early":   "deactivate\ndeactivate() { :; }\n",
		"p_branch":  "if true; then deactivate() { :; }; fi\ndeactivate\n",
		"p_trap":    "trap ':' EXIT\n",
		"p_readit":  "read X < /dev/null\n",
		"p_ok":      "deactivate() { :; }\ndeactivate\n",
	})
	write := `; cd @S@ && cp /tmp/run.json matrix/r/run.json`
	var lines []string
	for _, f := range []string{"p_return", "p_debug", "p_read", "p_alias", "p_emulate", "p_mktemp", "p_pwd",
		"p_early", "p_branch", "p_trap", "p_readit"} {
		lines = append(lines, `source ./`+f+write)
	}
	wantLabBlock(t, wt, lines)
	wantNotLabBlock(t, wt, []string{`source ./p_ok && touch stamp`})
}

// TestArithmeticInASourcedFileCanCd: a subscript other than digits, an
// offset or a modifier after `${name:`, and printf with a numeric
// conversion in any length or escape, a `*` width or an operand the file
// does not fix are read as arithmetic, which can assign any name, and
// printf's `%n` stores a count in the name its operand gives, so a sourced
// file holding one can cd; `%s` with plain flags and width is none.
func TestArithmeticInASourcedFileCanCd(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{
		"a_zsub":    ": $PS1[CDPATH=5]\n",
		"a_inc":     ": ${PS1[CDPATH++]}\n",
		"a_twice":   ": ${PS1[1][CDPATH=5]}\n",
		"a_offset":  ": ${PS1: CDPATH=5}\n",
		"a_length":  ": ${PS1:0: CDPATH=5}\n",
		"a_paren":   ": ${PS1:(CDPATH=4)}\n",
		"a_printf":  "printf '%d' CDPATH=5 > /dev/null\n",
		"a_assign":  "CONDA_X[CDPATH++]=1\n",
		"a_byvalue": "CONDA_E='CDPATH=7'\nCONDA_X=(a b c)\n: ${CONDA_X[CONDA_E]}\n",
		"a_operand": "printf '%s' \"$CONDA_E\"\n",
		"a_nested":  ": ${${PS1}[CDPATH=5]}\n",
		"a_count":   "VIRTUAL_ENV=x\nprintf '../../..%n' CDPATH >/dev/null\n",
		"a_star":    "VIRTUAL_ENV=x\nprintf '%*s' CDPATH=7 x >/dev/null\n",
		"a_long":    "VIRTUAL_ENV=x\nprintf 'abc%ln' CDPATH >/dev/null\n",
		"a_escape":  "VIRTUAL_ENV=x\nprintf '%\\144' CDPATH=5 >/dev/null\n",
		"a_fmt":     "VIRTUAL_ENV=x\nprintf '%-10s|%5s\\n' a b\n",
		"a_ok":      "printf '%s\\n' hello\n: ${CONDA_X[1]}\n",
	})
	write := `; cd @S@ && cp /tmp/run.json matrix/r/run.json`
	var lines []string
	for _, f := range []string{"a_zsub", "a_inc", "a_twice", "a_offset", "a_length", "a_paren", "a_printf",
		"a_assign", "a_byvalue", "a_operand", "a_nested", "a_count", "a_star",
		"a_long", "a_escape"} {
		lines = append(lines, `source ./`+f+write)
	}
	wantLabBlock(t, wt, lines)
	wantNotLabBlock(t, wt, []string{`source ./a_ok && touch stamp`, `source ./a_fmt && touch stamp`})
	for _, w := range []string{"[1]", "[12][3]"} {
		if !digitSubscripts(w) {
			t.Errorf("digitSubscripts(%q) = false, want true", w)
		}
	}
	for _, w := range []string{"[x]", "[]", "[1][x]", "[CDPATH=5]"} {
		if digitSubscripts(w) {
			t.Errorf("digitSubscripts(%q) = true, want false", w)
		}
	}
}

// TestADotenvFileIsPlainAssignments: a sourced file whose every command is
// a plain literal assignment, exported or not, may set any name but the
// shells' own (dotenvForbidden), so a project's .env file is read as
// moving nothing; one that sets a shell's own name, runs a command or
// expands a value is judged by the rest of the rules.
func TestADotenvFileIsPlainAssignments(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{
		"dotenv":      "# settings\nAPI_URL=https://example.test/api\nNODE_ENV=test\n",
		"dotenv_exp":  "export API_URL=https://example.test/api\nexport NODE_ENV\n",
		"d_cdpath":    "CDPATH=/tmp\n",
		"d_home":      "HOME=/tmp\n",
		"d_ifs":       "IFS=/\n",
		"d_ps4":       "PS4=x\n",
		"d_prompt":    "PROMPT_COMMAND=x\n",
		"d_nullcmd":   "NULLCMD=cd\n",
		"d_histchars": "histchars=x\n",
		"d_expand":    "API_URL=$(pwd)\n",
		"d_runs":      "API_URL=x make\n",
		"d_append":    "API_URL+=x\n",
		"d_posix":     "POSIXLY_CORRECT=1\n",
	})
	wantNotLabBlock(t, wt, []string{
		`set -a; source ./dotenv; set +a; npm run build > build.log`,
		`source ./dotenv && touch stamp`,
		`. ./dotenv_exp; cp a.txt b.txt`,
	})
	write := `; cd @S@ && cp /tmp/run.json matrix/r/run.json`
	var lines []string
	for _, f := range []string{"d_cdpath", "d_home", "d_ifs", "d_ps4", "d_prompt", "d_nullcmd", "d_histchars",
		"d_expand", "d_runs", "d_append", "d_posix"} {
		lines = append(lines, `source ./`+f+write)
	}
	wantLabBlock(t, wt, lines)
}

// TestADotenvValueMayReadAName: a .env value that reads a parameter by its
// bare name (`$HOME`, `${DB_USER}`) moves nothing, so the file is still a
// .env file, one that sets PATH beside other names included; one whose
// value runs a command, reads arithmetic, uses an operator or a zsh
// modifier or subscript, or that names the shell's own parameter, is judged
// by the rest of the rules.
func TestADotenvValueMayReadAName(t *testing.T) {
	for _, c := range []struct{ file, text, line string }{
		{"env.sh", "export GOPATH=$HOME/go\nexport GOBIN=$GOPATH/bin\n", `source ./env.sh && make > build.log`},
		{".env", "DB_USER=app\nDATABASE_URL=\"postgresql://${DB_USER}:${DB_PASS}@localhost:5432/app\"\n",
			`set -a; source ./.env; set +a; npm run build > build.log`},
		{".env", "APP_NAME=Laravel\nMAIL_FROM_NAME=\"${APP_NAME}\"\n", `source ./.env && touch stamp`},
		{"env.sh", "export LOG_DIR=$PWD/logs\n", `source ./env.sh && node server.js > out.log`},
		{"env.sh", "export JAVA_HOME=/opt/jdk\nexport PATH=\"$JAVA_HOME/bin:$PATH\"\n", `source ./env.sh && make > build.log`},
		{"env.sh", "export GOPATH=$HOME/go\nexport PATH=$GOPATH/bin:$PATH\n", `source ./env.sh && make > build.log`},
		{"env.sh", "export PATH=\"$HOME/bin:$PATH\"\nexport FOO=1\n", `source ./env.sh && make > build.log`},
	} {
		wt := worktreeInStore(t)
		writeFixtures(t, wt.files.dir, map[string]string{c.file: c.text})
		wantNotLabBlock(t, wt, []string{c.line})
	}
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{
		"v_cdpath":  "X=/tmp\nCDPATH=$X\n",
		"v_cdpathb": "X=/tmp\nexport CDPATH=${X}\n",
		"v_subst":   "A=$(pwd)\n",
		"v_tick":    "A=`pwd`\n",
		"v_arith":   "A=$((B=1))\n",
		"v_op":      "A=${B:-x}\n",
		"v_len":     "A=${#B}\n",
		"v_name":    "$N=1\n",
		"v_export":  "export $N\n",
		"v_special": "A=$1\n",
		"v_path":    "export PATH=\"$HOME/bin:$PATH\"\nCDPATH=$X\n",
		"v_mod":     "X=a/b/c\nA=$X:F:CDPATH=5:h\n",
		"v_sub":     "X=a\nA=$X[CDPATH=5]\n",
	})
	write := `; cd @S@ && cp /tmp/run.json matrix/r/run.json`
	var lines []string
	for _, f := range []string{"v_cdpath", "v_cdpathb", "v_subst", "v_tick", "v_arith", "v_op", "v_len", "v_name",
		"v_export", "v_special", "v_path", "v_mod", "v_sub"} {
		lines = append(lines, `source ./`+f+write)
	}
	wantLabBlock(t, wt, lines)
}
