package guard

import (
	"os"
	"path/filepath"
	"testing"
)

// TestAnEvalWhoseTextIsNotPlainCanRunACd: the text an eval runs leads the
// shell nowhere only where every word of it is plain and none is a cd, a
// source, an eval or a builtin that runs a command. A cd spelled with a
// quote, a backslash or a value inside the text is still a cd to the shell,
// and so is the text zsh's `emulate … -c` runs, so a relative write after
// either is refused; an eval of plain text that names none is not.
func TestAnEvalWhoseTextIsNotPlainCanRunACd(t *testing.T) {
	wt := worktreeInStore(t)
	here := "worktrees/" + labTestSHA + "/wt"
	write := ` && mkdir -p matrix/r && cp /tmp/run.json matrix/r/run.json`
	wantLabBlock(t, wt, []string{
		`eval 'c\d ` + here + ` @S@'` + write,
		`eval 'c"d" ` + here + ` @S@'` + write,
		`eval "c''d ` + here + ` @S@"` + write,
		`eval 'x=cd; $x ` + here + ` @S@'` + write,
		`builtin eval 'c\d ` + here + ` @S@'` + write,
		`eval 'pu\shd ` + here + ` @S@'` + write,
		`eval c\\d ` + here + ` @S@` + write,
		`eval 'sour\ce ./f'; cp /tmp/run.json matrix/r/run.json`,
		`eval 'builtin cd ` + here + ` @S@'` + write,
		`eval 'command cd ` + here + ` @S@'` + write,
		`eval '{c,}d ` + here + ` @S@'` + write,
		`emulate zsh -c 'cd ` + here + ` @S@'` + write,
		`emulate -L zsh -c 'cd ` + here + ` @S@'` + write,
		`emulate zsh -c 'c\d ` + here + ` @S@'` + write,
		`emulate -Lc zsh 'cd ` + here + ` @S@'` + write,
		`eval 'c\d ../../..'; cd lab/` + labTestSHA + `/lab-261210101010-abcdef1/state && cp /tmp/run.json matrix/r/run.json`,
		`emulate zsh -c 'cd ../../..'; cd lab/` + labTestSHA + `/lab-261210101010-abcdef1/state && cp /tmp/run.json matrix/r/run.json`,
	})
	_, regs := labWalkRegistries(t)
	for _, r := range regs {
		wantNotLabBlock(t, r, []string{
			`eval make build; cp /tmp/run.json out.json`,
			`eval true && tar -xf /tmp/a.tar`,
			`emulate zsh; cp /tmp/run.json out.json`,
			`emulate -L zsh && mkdir -p build`,
		})
	}
}

// TestASourcedFileIsReadForACd: the file a source runs is read where the
// line fixes it, and leads the shell anywhere only where it can change the
// directory: its text runs a cd, an eval, a source or a builtin that runs a
// command, or the guard cannot read it, or the line can have written it
// first. A virtualenv's activate script, or a file that is not there, leaves
// the directory where it was, so a relative write after it is not refused.
func TestASourcedFileIsReadForACd(t *testing.T) {
	wt := worktreeInStore(t)
	dir := wt.files.dir
	for name, text := range map[string]string{
		".venv/bin/activate": "export VIRTUAL_ENV=/tmp/v\nexport PATH=\"$VIRTUAL_ENV/bin:$PATH\"\nhash -r 2>/dev/null\n",
		"env.sh":             "FOO=1\nexport FOO\n",
		"two.sh":             "cd worktrees/" + labTestSHA + "/wt lab/" + labTestSHA + "/lab-261210101010-abcdef1/state\n",
		"esc.sh":             "c\\d worktrees/" + labTestSHA + "/wt lab/" + labTestSHA + "/lab-261210101010-abcdef1/state\n",
		"evals.sh":           "eval \"$X\"\n",
		"var.sh":             "x=cd\n$x a b\n",
		"nested.sh":          ". ./two.sh\n",
	} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write := ` && mkdir -p matrix/r && cp /tmp/run.json matrix/r/run.json`
	wantLabBlock(t, wt, []string{
		`source ./two.sh` + write,
		`. ./two.sh; cp /tmp/run.json matrix/r/run.json`,
		`source ./esc.sh` + write,
		`source ./evals.sh` + write,
		`source ./var.sh` + write,
		`source ./nested.sh` + write,
		`source $f` + write,
		`source "$f"` + write,
	})
	wantNotLabBlock(t, wt, []string{
		`source .venv/bin/activate && pip freeze > requirements.txt`,
		`source .venv/bin/activate && pytest -q | tee test.log`,
		`. ./env.sh && echo "$FOO" > out.txt`,
		`. ./env.sh; cp a.txt b.txt`,
		`source ./env.sh && mkdir -p build`,
		`source ./absent.sh && touch stamp`,
	})
	_, regs := labWalkRegistries(t)
	for _, r := range regs {
		wantNotLabBlock(t, r, []string{
			`source .venv/bin/activate && pip freeze > requirements.txt`,
			`source .venv/bin/activate && python build.py > build.log 2>&1`,
			`. ./env.sh; cp a.txt b.txt`,
			`source ./env.sh && mkdir -p build`,
		})
	}
}

// TestAQuotedExpansionOfOneValueIsOneOperand: a quoted expansion that prints
// one value (a default, a pattern removed, a replacement, a zsh modifier) is
// one cd operand that cannot split or vanish, so the directory after it is
// placed as its value is, and a relative write there is not refused. One
// that can yield several words is not.
func TestAQuotedExpansionOfOneValueIsOneOperand(t *testing.T) {
	_, regs := labWalkRegistries(t)
	for _, r := range regs {
		wantNotLabBlock(t, r, []string{
			`cd "${REPO:-.}" && touch y`,
			`cd "${PWD%/*}/sibling" && touch x.txt`,
			`cd "${PWD%/*}/sibling" && cp -R /tmp/site .`,
			`cd "${0%/*}" && touch y`,
			`cd "${BASH_SOURCE%/*}" && touch y`,
			`cd "${x%/}" && touch y`,
			`cd "${x/a/b}" && touch y`,
			`cd "$x:h" && touch y`,
			`cd "${WORKSPACE:-.}" && tar -czf out.tgz dist && mv out.tgz artifacts/`,
		})
		wantLabBlock(t, r, []string{
			`cd "${a[@]}" && cp /tmp/run.json matrix/r/run.json`,
			`cd "${@:2}" && cp /tmp/run.json matrix/r/run.json`,
			`cd "${x:-$@}" && cp /tmp/run.json matrix/r/run.json`,
			`cd "$a[2]" && cp /tmp/run.json matrix/r/run.json`,
		})
	}
}

// TestADollarBeforeAClosingQuoteIsTheCharacter: inside double quotes a `$`
// directly before the closing quote is the character itself, not zsh's
// `$"…"` string, so the value reader goes on reading the line.
func TestADollarBeforeAClosingQuoteIsTheCharacter(t *testing.T) {
	_, regs := labWalkRegistries(t)
	for _, r := range regs {
		wantNotLabBlock(t, r, []string{
			`v=harvest; grep -c "x$" notes.md; cp notes.md @L@/$v/notes.md`,
			`v=harvest; echo "cost: $"; cp notes.md @L@/$v/notes.md`,
		})
	}
}
