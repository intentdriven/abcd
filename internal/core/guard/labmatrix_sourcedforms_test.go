package guard

import (
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// TestASourcedFileSetsOnlyListedNames: a sourced file that does more than
// plain literal assignments may assign, export or unset only the names the
// activate scripts in practice set (sourcedNames and its families) and PATH. Any other name can be one the shell reads to
// move or to run (histchars makes a comment code, NULLCMD and READNULLCMD
// run for a bare redirection, CDPATH reached through arithmetic), so the
// source leads anywhere and a relative write after it is refused.
func TestASourcedFileSetsOnlyListedNames(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{
		"f_histchars":   "histchars='!^@'\n# ; cd ../../..\n",
		"f_nullcmd":     "NULLCMD=cd\n> /dev/null\n",
		"f_readnullcmd": "READNULLCMD=cd\n< /dev/null\n",
		"f_foo":         "FOO=1\nexport FOO\n",
		"f_ifs":         "IFS=/\n",
		"f_exportfoo":   "export FOO=1\n",
		"f_unsetfoo":    "unset FOO\n",
		"f_typesetfoo":  "typeset -g FOO=1\n",
		"f_localfoo":    "local FOO=1\n",
		"f_readonly":    "readonly FOO=1\n",
		"f_declare":     "declare FOO=1\n",
		"f_prefix":      "FOO=1 echo hi\n",
		"f_unsetf":      "unset -f cd\n",
		"f_ok":          "VIRTUAL_ENV=/tmp/v\nexport VIRTUAL_ENV\n_OLD_VIRTUAL_PS1=x\nX_CONDA_BACKUP=1\nCONDA_PREFIX=/tmp/c\nunset X_CONDA_BACKUP\n",
	})
	write := `; cd @S@ && cp /tmp/run.json matrix/r/run.json`
	var lines []string
	for _, f := range []string{"f_histchars", "f_nullcmd", "f_readnullcmd", "f_ifs",
		"f_unsetfoo", "f_typesetfoo", "f_localfoo", "f_readonly", "f_declare", "f_prefix", "f_unsetf"} {
		lines = append(lines, `source ./`+f+write, `. ./`+f+write)
	}
	wantLabBlock(t, wt, lines)
	// A file of plain literal assignments alone (a .env file) may set any
	// name but the shells' own (dotenvForbidden).
	wantNotLabBlock(t, wt, []string{`source ./f_ok && touch stamp`, `source ./f_foo && touch stamp`,
		`. ./f_exportfoo && touch stamp`})
}

// TestASourcedFileThatSpellsAnUnreadFormCanCd: a sourced file holding a
// form the reader does not follow can cd: zsh's `$~` and `${~…}` (a value
// read as a pattern, whose qualifier runs code), a flag group (`(P)`
// assigns the name a value holds), an indirect `${!…}`, an expansion that
// assigns, a subscript holding `=`, the arithmetic forms (`[[`, `((`,
// `$((`, `$[`, let, an integer's -i, return's operand) and any segment the
// tokenizer marks as a shape the host does not read.
func TestASourcedFileThatSpellsAnUnreadFormCanCd(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{
		"f_tildex":    "x='*(e{cd ../../..})'\necho ${~x} > /dev/null\n",
		"f_tildex2":   "x='*(e{cd ../../..})'\necho $~x > /dev/null\n",
		"f_pflag":     "n=CDPATH\n: ${(P)n::=../../..}\n",
		"f_sflag":     ": ${(s:):)CDPATH::=../../..}\n",
		"f_bang":      "n=CDPATH\n: ${!n:=../../..}\n",
		"f_assign":    ": ${VIRTUAL_ENV:=/tmp}\n",
		"f_assign2":   ": ${VIRTUAL_ENV::=/tmp}\n",
		"f_assign3":   ": ${VIRTUAL_ENV=/tmp}\n",
		"f_dbl":       "[[ CDPATH=5 -eq 0 ]]\n",
		"f_arithsub":  ": ${arr[CDPATH=7]}\n",
		"f_typeseti":  "typeset -i k='CDPATH=9'\n",
		"f_declarei":  "declare -i n=CDPATH=5\n",
		"f_subscript": "VIRTUAL_ENV[CDPATH=5]=1\n",
		"f_return":    "return CDPATH=5\n",
		"f_paren":     "(( CDPATH = 5 ))\n",
		"f_dollar":    "echo $(( CDPATH = 5 ))\n",
		"f_bracket":   "echo $[ CDPATH = 5 ]\n",
		"f_let":       "let CDPATH=5\n",
	})
	write := `; cd @S@ && cp /tmp/run.json matrix/r/run.json`
	var lines []string
	for _, f := range []string{"f_tildex", "f_tildex2", "f_pflag", "f_sflag", "f_bang", "f_assign", "f_assign2",
		"f_assign3", "f_dbl", "f_arithsub", "f_typeseti", "f_declarei", "f_subscript", "f_return", "f_paren",
		"f_dollar", "f_bracket", "f_let"} {
		lines = append(lines, `source ./`+f+write)
	}
	wantLabBlock(t, wt, lines)
	for _, text := range []string{"${~x}", "$~x", "${(P)n}", "${!n}", "${n=1}", "${n:=1}", "${n::=1}",
		"${a[k=1]}", "[[ x ]]", "(( 1 ))", "$(( 1 ))", "$[ 1 ]", "${^x}"} {
		if !sourcedTextShapes(text) {
			t.Errorf("sourcedTextShapes(%q) = false, want true", text)
		}
	}
	for _, text := range []string{"${1:-}", "${PS1-}", "${#x}", "${#}", "${x:-a=b}", "${_OLD_VIRTUAL_PATH:-}", "[ -n x ]"} {
		if sourcedTextShapes(text) {
			t.Errorf("sourcedTextShapes(%q) = true, want false", text)
		}
	}
}

// TestReservedWordsInASourcedFileAreRead: a cd inside an if's condition,
// after `!`, in a then branch, or between two case statements in one frame
// is a command of the file, so the source leads anywhere.
func TestReservedWordsInASourcedFileAreRead(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{
		"r_ifcond":  "if cd ../../..; then :; fi\n",
		"r_bang":    "! cd ../../..\n",
		"r_then":    "if true; then cd ../../..; fi\n",
		"r_else":    "if false; then :; else cd ../../..; fi\n",
		"r_case":    "case x in y) :;; esac; cd ../../..; case y in b) :;; esac\n",
		"r_bracecs": "{ case x in y) :;; esac; cd ../../..; case y in b) :;; esac; }\n",
		"r_substcs": "X=$(case x in y) :;; esac; cd ../../..; case y in b) :;; esac)\n",
		"r_casearm": "case x in\n  x) cd ../../.. ;;\nesac\n",
	})
	write := `; cd @S@ && cp /tmp/run.json matrix/r/run.json`
	var lines []string
	for _, f := range []string{"r_ifcond", "r_bang", "r_then", "r_else", "r_case", "r_casearm"} {
		lines = append(lines, `source ./`+f+write)
	}
	wantLabBlock(t, wt, lines)
	// Another rule may refuse these first; the line is refused all the same.
	wantBlock(t, wt, []string{`source ./r_bracecs` + write, `source ./r_substcs` + write})
}

// TestAFunctionNamedForAListedCommandLeadsAnywhere: a function defined
// under cd, pushd, popd, builtin, command or a command the sourced-file
// lists allow, in a sourced file or on the line, stands for that command
// from there on: the line's cd may move nothing, so a later relative write
// is refused.
func TestAFunctionNamedForAListedCommandLeadsAnywhere(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{
		"g_cdfn":    "cd() { echo hi; }\n",
		"g_cdfn2":   "function cd { :; }\n",
		"g_echofn":  "echo() { :; }\n",
		"g_builtin": "builtin() { :; }\n",
		"g_export":  "export() { :; }\n",
	})
	up := ` && cp r.json ../../../@S@/matrix/r/run.json`
	wantLabBlock(t, wt, []string{
		`cd() { :; }; cd /tmp` + up,
		`function cd { :; }; cd /tmp` + up,
		`pushd() { :; }; pushd /tmp` + up,
		`echo() { :; }; cd /tmp` + up,
		`source ./g_cdfn; cd /tmp` + up,
		`source ./g_cdfn2; cd /tmp` + up,
		`source ./g_echofn; cd /tmp` + up,
		`source ./g_builtin; cd /tmp` + up,
		`. ./g_export; cd /tmp` + up,
	})
	wantNotLabBlock(t, wt, []string{
		`build() { go build ./...; }; build && touch stamp`,
		`cd /tmp && cp r.json x.json`,
	})
}

// TestAnAliasBeforeASourceLeadsAnywhere: an alias the line defines is
// expanded in a file a later source runs, so a listed command there can
// stand for a cd.
func TestAnAliasBeforeASourceLeadsAnywhere(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{"g_ok": "VIRTUAL_ENV=1\nexport VIRTUAL_ENV\n"})
	wantLabBlock(t, wt, []string{
		`alias export='cd ../../..;:'; source ./g_ok; cd @S@ && cp r.json matrix/r/run.json`,
		`alias export='cd ../../..;:'; source ./g_ok; cd @S@ && cp r.json run.json`,
		`alias unset='cd ../../..;:'; . ./g_ok; cd @S@ && cp r.json run.json`,
	})
	wantNotLabBlock(t, wt, []string{`source ./g_ok; cd @S@/.. && echo hi`, `source ./g_ok && touch stamp`})
}

// TestAnAssigningExpansionBeforeASourceCounts: a search name an expansion
// assigns (`${PATH::=…}`) is recorded on a segment of its own after the
// line's last command, and it counts as set before the source wherever it
// stands.
func TestAnAssigningExpansionBeforeASourceCounts(t *testing.T) {
	wt := worktreeInStore(t)
	dir := wt.files.dir
	writeFixtures(t, dir, map[string]string{"sub/fcd2": "cd ../../..\n"})
	write := `; cd @S@ && cp r.json matrix/r/run.json`
	wantLabBlock(t, wt, []string{
		`: ${PATH::=` + dir + `/sub}; source fcd2` + write,
		`: ${PATH::=` + dir + `/sub}; . fcd2` + write,
		`x=${PATH::=` + dir + `/sub}; source fcd2` + write,
		`: ${path::=` + dir + `/sub}; source fcd2` + write,
		`: ${HOME::=` + dir + `/sub}; source ~/fcd2` + write,
	})
}

// TestANamedDirectoryCdLeadsAnywhere: zsh reads `~name` as a named
// directory or the value of a parameter that opens with `/`, which the
// line or a file it sourced can set, so a cd to one leads anywhere.
func TestANamedDirectoryCdLeadsAnywhere(t *testing.T) {
	wt := worktreeInStore(t)
	home := abcdhome.Path(wt.files.home)
	writeFixtures(t, wt.files.dir, map[string]string{"g_named": "tmpd=" + home + "\n"})
	wantLabBlock(t, wt, []string{
		`tmpd=@H@; cd ~tmpd/@S@ && cp r.json matrix/r/run.json`,
		`cd ~tmpd/@S@ && cp r.json matrix/r/run.json`,
		`source ./g_named; cd ~tmpd/@S@ && cp r.json matrix/r/run.json`,
		`pushd ~tmpd && cp r.json @S@/matrix/r/run.json`,
	})
	wantNotLabBlock(t, wt, []string{
		`cd ~/proj && touch stamp`,
		`cd ~+/sub && touch stamp`,
	})
}

// TestACdPathWordThatOnlyPrintsSetsNothing: the word cdpath printed by echo
// or printf sets nothing, so a cd after it is read as written; a CDPATH in
// the session's environment still makes a relative cd lead anywhere
// (dcn-2612111827173727).
func TestACdPathWordThatOnlyPrintsSetsNothing(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{"proj/x": ""})
	wantNotLabBlock(t, wt, []string{
		`echo cdpath; cd proj && touch stamp`,
		`printf '%s\n' cdpath CDPATH; cd proj && touch stamp`,
		`echo CDPATH; cd @S@/.. && echo hi`,
	})
	home := t.TempDir()
	dir := abcdhome.Path(home, "worktrees", labTestSHA, "wt")
	writeFixtures(t, dir, map[string]string{"proj/x": ""})
	writeFixtures(t, abcdhome.Path(home, "lab", labTestSHA, "lab-261210101010-abcdef1", "state"), map[string]string{"x": ""})
	files := NewFiles(dir)
	files.home = home
	files.cdpath = "/opt/src"
	env := Defaults().ReadingFrom(files)
	wantLabBlock(t, env, []string{`cd proj && touch stamp`, `cd proj && cp r.json matrix/r/run.json`})
}

// TestARedirectionAloneAfterNullCmdLeadsAnywhere: a command of
// redirections alone runs NULLCMD or READNULLCMD, so on a line that can
// set either it can cd; on a line that sets neither it moves nothing.
func TestARedirectionAloneAfterNullCmdLeadsAnywhere(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{"sub/x": ""})
	wantLabBlock(t, wt, []string{
		`NULLCMD=cd; > /dev/null; cd @S@ && cp r.json matrix/r/run.json`,
		`READNULLCMD=cd; < /dev/null; cd @S@ && cp r.json matrix/r/run.json`,
		`NULLCMD=cd; > /dev/null; cp r.json @S@/matrix/r/run.json`,
	})
	wantNotLabBlock(t, wt, []string{`> log.txt; cd sub && touch stamp`})
}
