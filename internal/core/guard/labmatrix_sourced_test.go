package guard

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// stockVenvActivate is the activate script python3 -m venv (3.14) writes,
// with its folder replaced.
const stockVenvActivate = `# This file must be used with "source bin/activate" *from bash*
# You cannot run it directly

deactivate () {
    # reset old environment variables
    if [ -n "${_OLD_VIRTUAL_PATH:-}" ] ; then
        PATH="${_OLD_VIRTUAL_PATH:-}"
        export PATH
        unset _OLD_VIRTUAL_PATH
    fi
    if [ -n "${_OLD_VIRTUAL_PYTHONHOME:-}" ] ; then
        PYTHONHOME="${_OLD_VIRTUAL_PYTHONHOME:-}"
        export PYTHONHOME
        unset _OLD_VIRTUAL_PYTHONHOME
    fi

    # Call hash to forget past locations. Without forgetting
    # past locations the $PATH changes we made may not be respected.
    # See "man bash" for more details. hash is usually a builtin of your shell
    hash -r 2> /dev/null || true

    if [ -n "${_OLD_VIRTUAL_PS1:-}" ] ; then
        PS1="${_OLD_VIRTUAL_PS1:-}"
        export PS1
        unset _OLD_VIRTUAL_PS1
    fi

    unset VIRTUAL_ENV
    unset VIRTUAL_ENV_PROMPT
    if [ ! "${1:-}" = "nondestructive" ] ; then
    # Self destruct!
        unset -f deactivate
    fi
}

# unset irrelevant variables
deactivate nondestructive

# on Windows, a path can contain colons and backslashes and has to be converted:
case "$(uname)" in
    CYGWIN*|MSYS*|MINGW*)
        # transform D:\path\to\venv to /d/path/to/venv on MSYS and MINGW
        # and to /cygdrive/d/path/to/venv on Cygwin
        VIRTUAL_ENV=$(cygpath /tmp/proj/.venv)
        export VIRTUAL_ENV
        ;;
    *)
        # use the path as-is
        export VIRTUAL_ENV=/tmp/proj/.venv
        ;;
esac

_OLD_VIRTUAL_PATH="$PATH"
PATH="$VIRTUAL_ENV/"bin":$PATH"
export PATH

VIRTUAL_ENV_PROMPT=.venv
export VIRTUAL_ENV_PROMPT

# unset PYTHONHOME if set
# this will fail if PYTHONHOME is set to the empty string (which is bad anyway)
# could use ` + "`if (set -u; : $PYTHONHOME) ;`" + ` in bash
if [ -n "${PYTHONHOME:-}" ] ; then
    _OLD_VIRTUAL_PYTHONHOME="${PYTHONHOME:-}"
    unset PYTHONHOME
fi

if [ -z "${VIRTUAL_ENV_DISABLE_PROMPT:-}" ] ; then
    _OLD_VIRTUAL_PS1="${PS1:-}"
    PS1="(".venv") ${PS1:-}"
    export PS1
fi

# Call hash to forget past commands. Without forgetting
# past commands the $PATH changes we made may not be respected
hash -r 2> /dev/null || true
`

// writeFixtures writes each text at its path below dir.
func writeFixtures(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// wantBlock fails t for each line Check does not refuse, by whichever rule:
// a line another rule refuses first is refused all the same.
func wantBlock(t *testing.T, reg Registry, lines []string) {
	t.Helper()
	for _, cmd := range labValueLines(reg, lines) {
		if d, err := reg.Check(cmd); err != nil || d.Verdict != VerdictBlock {
			t.Errorf("Check(%q) = %q via %q, %v; want a block", cmd, d.Verdict, d.EntryID, err)
		}
	}
}

// TestASourcedFileIsJudgedByAnAllowList: a file a source runs can change the
// shell's directory unless every command in it is one the allow-list names
// (sourcedTextCanCd). A file that defines an alias, sets a trap, autoloads,
// disables a builtin, sets a cd's search path or the home folder, sets an
// option, prints with print, loops, defines a function whose body cds, or
// assigns a special array leads anywhere, so a relative write after it is
// refused. The stock virtualenv activate script and a conda activate hook
// do not.
func TestASourcedFileIsJudgedByAnAllowList(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{
		"f_alias":     "alias x='cd ../../..'\nx\n",
		"f_aliasdef":  "alias x=cd\n",
		"f_trap":      "trap 'cd ../../..' USR1\nkill -USR1 $$\n",
		"f_debug":     "trap 'cd ../../..' DEBUG\n",
		"f_autoload":  "FPATH=$PWD/fn\nautoload g\ng\n",
		"f_disable":   "disable cd\n",
		"f_cdpath":    "CDPATH=../../..\n",
		"f_cdpatharr": "cdpath=(../../..)\n",
		"f_cdpathexp": "export CD\\PATH=../../..\n",
		"f_home":      "HOME=/tmp\n",
		"f_setopt":    "setopt autocd\n",
		"f_print":     "print -P x\n",
		"f_loop":      "for d in a; do :; done\n",
		"f_subst":     "X=$(cd /; pwd)\n",
		"f_fn":        "g() { cd ../../..; }\n",
		"f_shadow":    "echo() { cd ../../..; }\necho hi\n",
		"f_aliases":   "aliases[x]='cd ../../..'\n",
		"f_nameref":   "typeset -n r=CDPATH\nr=../../..\n",
		"f_write":     "echo x > other.sh\n",
		"f_emulate":   "emulate zsh\n",
		"f_unknown":   "$X\n",
		"f_prog":      "make\n",
	})
	write := `; cp /tmp/run.json matrix/r/run.json`
	var lines []string
	for _, f := range []string{"f_alias", "f_aliasdef", "f_trap", "f_debug", "f_disable", "f_cdpath",
		"f_cdpatharr", "f_cdpathexp", "f_home", "f_setopt", "f_print", "f_loop", "f_subst", "f_fn", "f_shadow",
		"f_nameref", "f_write", "f_emulate", "f_unknown", "f_prog"} {
		lines = append(lines, `source ./`+f+write, `. ./`+f+write)
	}
	wantLabBlock(t, wt, lines)
	// Another rule refuses these first (an unread script, an unread
	// function form); the line is refused all the same.
	wantBlock(t, wt, []string{`source ./f_autoload` + write, `. ./f_aliases` + write})

	writeFixtures(t, wt.files.dir, map[string]string{
		".venv/bin/activate": stockVenvActivate,
		"conda/glib.sh":      "export GSETTINGS_SCHEMA_DIR_CONDA_BACKUP=\"${GSETTINGS_SCHEMA_DIR:-}\"\nexport GSETTINGS_SCHEMA_DIR=\"$CONDA_PREFIX/share/glib-2.0/schemas\"\n",
		"conda/unglib.sh":    "export GSETTINGS_SCHEMA_DIR=${GSETTINGS_SCHEMA_DIR_CONDA_BACKUP:-}\nunset GSETTINGS_SCHEMA_DIR_CONDA_BACKUP\nif [ -z $GSETTINGS_SCHEMA_DIR ]; then\n    unset GSETTINGS_SCHEMA_DIR\nfi\n",
		"env.sh":             "FOO=1\nexport FOO\n",
	})
	wantNotLabBlock(t, wt, []string{
		`source .venv/bin/activate && pip freeze > requirements.txt`,
		`. .venv/bin/activate && python -m pytest > test.log`,
		`source conda/glib.sh && touch stamp`,
		`source conda/unglib.sh && touch stamp`,
		`. ./env.sh` + write,
	})
	// A file a stock activate script sets PATH in makes a later bare-name
	// source search a folder the guard did not read.
	wantLabBlock(t, wt, []string{
		`source .venv/bin/activate; source env.sh` + write,
	})
}

// TestASourceAfterACdOrACommandIsRead: a source after a cd is read under
// each directory the walk may stand in, and a command before it counts as
// writing the file only where it can name it: `git pull`, `npm ci` and
// `mkdir -p build` do not; a copy into the folder, print and an archive do.
func TestASourceAfterACdOrACommandIsRead(t *testing.T) {
	wt := worktreeInStore(t)
	dir := wt.files.dir
	writeFixtures(t, dir, map[string]string{
		"proj/.venv/bin/activate": stockVenvActivate,
		"proj/env.sh":             "FOO=1\nexport FOO\n",
		"tpl/env.sh":              "cd ../../..\n",
	})
	wantNotLabBlock(t, wt, []string{
		`cd proj && source .venv/bin/activate && pip freeze > requirements.txt`,
		`cd ` + dir + `/proj && source .venv/bin/activate && pip freeze > requirements.txt`,
		`cd proj && . ./env.sh && echo "$FOO" > out.txt`,
		`pushd proj && source ./env.sh && touch stamp`,
		`git pull && source proj/env.sh && touch stamp`,
		`mkdir -p build && source proj/env.sh && touch build/stamp`,
		`npm ci; source proj/env.sh; touch stamp`,
		`if [ -f proj/env.sh ]; then source proj/env.sh; fi; touch stamp`,
		`source proj/env.sh; for d in */; do (cd "$d" && go build -o bin/app .); done`,
	})
	write := `; cp /tmp/run.json matrix/r/run.json`
	wantLabBlock(t, wt, []string{
		`setopt promptsubst; print -P "\$(cp ./tpl/env.sh ./new.sh)"; source ./new.sh` + write,
	})
	wantBlock(t, wt, []string{
		`ln -sf /tmp/x proj; source proj/env.sh` + write,
		`cp -R tpl/. proj; source proj/env.sh` + write,
		`cd proj; cp -R ../tpl/. .; source ./env.sh` + write,
		`tar -xf /tmp/a.tar; source proj/env.sh` + write,
		`for i in 1 2; do source proj/env.sh; cp -R tpl/. proj; done` + write,
	})
}

// TestASourceSearchedThroughALineSetPathIsUnread: a PATH, path, HOME,
// FPATH or fpath the line sets before a source, in any spelling, decides
// which file runs, so the source leads anywhere; and a file that is there
// but is not a regular file (a pipe, a folder, a descriptor) can cd. Only a
// missing file runs nothing.
func TestASourceSearchedThroughALineSetPathIsUnread(t *testing.T) {
	wt := worktreeInStore(t)
	dir := wt.files.dir
	writeFixtures(t, dir, map[string]string{"sub/fcd2": "cd ../../..\n"})
	if err := syscall.Mkfifo(filepath.Join(dir, "p"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "adir"), 0o700); err != nil {
		t.Fatal(err)
	}
	write := `; cp /tmp/run.json matrix/r/run.json`
	wantLabBlock(t, wt, []string{
		`PATH=` + dir + `/sub; source fcd2` + write,
		`export PATH=` + dir + `/sub; . fcd2` + write,
		`PA\TH=` + dir + `/sub; source fcd2` + write,
		`path=(` + dir + `/sub); source fcd2` + write,
		`HOME=` + dir + `/sub; source ~/fcd2` + write,
		`source ./p` + write,
		`source ./adir` + write,
		`source /dev/fd/3 3<<<'cd ../../..'` + write,
	})
	wantBlock(t, wt, []string{`x=PATH; export $x=` + dir + `/sub; source fcd2` + write})
	wantNotLabBlock(t, wt, []string{
		`source ./absent.sh && touch stamp`,
		`export FOO=1; source ./absent.sh && touch stamp`,
	})
}

// TestACdPathTheLineSetsLeadsAnywhere: a line that can set CDPATH or cdpath,
// however it spells the name or through a name it does not fix, makes a cd
// with a relative operand both shells search lead anywhere, so a relative
// write after it is refused. A cd that opens with `./` is searched through
// no CDPATH.
func TestACdPathTheLineSetsLeadsAnywhere(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{"sub/x": ""})
	write := ` && cp /tmp/run.json matrix/r/run.json`
	wantLabBlock(t, wt, []string{
		`CDPATH=@H@; cd @S@` + write,
		`export CDPATH=@H@; cd @S@` + write,
		`cdpath=(@H@); cd @S@` + write,
		`export CD\PATH=../../..; cd @S@` + write,
		`export 'CD''PATH'=../../..; cd @S@` + write,
		`eval CDPATH=@H@; cd @S@` + write,
		`CDPATH=/tmp cd sub` + write,
		`eval alias x=cd; eval x ../../..; cd @S@` + write,
		`eval alias x=cd; eval x ../../..; cp /tmp/run.json run.json`,
		`eval trap cd DEBUG; cp /tmp/run.json matrix/r/run.json`,
	})
	wantBlock(t, wt, []string{`x=PATH; export CD$x=../../..; cd @S@` + write})
	wantNotLabBlock(t, wt, []string{
		`export CDPATH=/tmp; cd ./sub && touch stamp`,
		`cd sub && touch stamp`,
		`eval make CFLAGS=-O2 && touch stamp`,
	})
}
