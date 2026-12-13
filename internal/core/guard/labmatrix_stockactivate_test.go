package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// stockActivateFixtures is activate scripts the tools wrote, in
// testdata/activate, each a real venv's with the folder above it written as
// /tmp:
//   - virtualenv-<version>[-apostrophe|-nonascii]: `virtualenv --no-seed`
//     of that release (run through uvx) for a folder proj, "bob's proj" or
//     "café".
//   - uv-0.5.17, uv-0.13.15: `uv venv` of that release; uv-0.11.29: the
//     uv 0.11.29 on the machine that wrote these.
//   - uv-tool, uv-pipx, uv-project-prompt, uv-app-support: venvs uv wrote
//     on a working machine, for a uv tool, a pipx tool, a project with a
//     prompt and an application's folder with a space in it, each folder
//     and prompt renamed.
var stockActivateFixtures = []string{
	"virtualenv-20.39.1", "virtualenv-20.39.1-apostrophe", "virtualenv-21.15.9-nonascii",
	"virtualenv-21.17.5", "virtualenv-21.17.5-apostrophe", "virtualenv-21.17.5-nonascii",
	"uv-0.5.17", "uv-0.11.29", "uv-0.13.15",
	"uv-tool", "uv-pipx", "uv-project-prompt", "uv-app-support",
}

// readStockActivate returns the fixture named name.
func readStockActivate(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "activate", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// The ways each tool fills a template's values.
const (
	fillShlex       = "shlex.quote"               // virtualenv 20.38.0 to 21.15.9
	fillPrintf      = "shlex.quote, printf"       // virtualenv 21.15.10 to 21.17.2
	fillPrintfEqual = "shlex.quote =, printf"     // virtualenv 21.17.3 to 21.17.5
	fillUV          = "uv, single quotes, prompt" // uv
)

// pinnedActivate is each template stockactivate/ keeps, with the ways the
// releases that write it fill it.
var pinnedActivate = []struct {
	file  string
	fills []string
}{
	{"virtualenv-20.38.0.activate.sh", []string{fillShlex}},
	{"virtualenv-21.2.0.activate.sh", []string{fillShlex}},
	{"virtualenv-21.4.2.activate.sh", []string{fillShlex}},
	{"virtualenv-21.4.3.activate.sh", []string{fillShlex}},
	{"virtualenv-21.7.10.activate.sh", []string{fillShlex}},
	{"virtualenv-21.7.13.activate.sh", []string{fillShlex}},
	{"virtualenv-21.7.15.activate.sh", []string{fillShlex}},
	{"virtualenv-21.13.0.activate.sh", []string{fillShlex}},
	{"virtualenv-21.14.4.activate.sh", []string{fillShlex}},
	{"virtualenv-21.14.7.activate.sh", []string{fillShlex}},
	{"virtualenv-21.14.9.activate.sh", []string{fillShlex}},
	{"virtualenv-21.14.13.activate.sh", []string{fillShlex}},
	{"virtualenv-21.15.3.activate.sh", []string{fillShlex}},
	{"virtualenv-21.15.6.activate.sh", []string{fillShlex}},
	{"virtualenv-21.15.8.activate.sh", []string{fillShlex}},
	{"virtualenv-21.15.9.activate.sh", []string{fillShlex}},
	{"virtualenv-21.15.10.activate.sh", []string{fillPrintf}},
	{"virtualenv-21.17.0.activate.sh", []string{fillPrintf, fillPrintfEqual}},
	{"uv-0.4.0.activate", []string{fillUV}},
	{"uv-0.4.21.activate", []string{fillUV}},
	{"uv-0.5.17.activate", []string{fillUV}},
	{"uv-0.6.13.activate", []string{fillUV}},
	{"uv-0.7.6.activate", []string{fillUV}},
	{"uv-0.8.16.activate", []string{fillUV}},
	{"uv-0.13.2.activate", []string{fillUV}},
}

// virtualenvApostropheBreaks is the templates that write the folder inside a
// double-quoted message too, where the `"'"` shlex writes for an apostrophe
// ends the quotes and leaves the script's quotes unpaired. Such a script is
// not read as stock, and a line that sources it is refused as unparsable,
// as at v0.18.3.
var virtualenvApostropheBreaks = map[string]bool{
	"virtualenv-20.38.0.activate.sh": true, "virtualenv-21.2.0.activate.sh": true,
	"virtualenv-21.4.2.activate.sh": true, "virtualenv-21.4.3.activate.sh": true,
	"virtualenv-21.7.10.activate.sh": true,
}

// readPinnedActivate returns the kept template file.
func readPinnedActivate(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("stockactivate", file))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// pyShlexQuote is Python's shlex.quote.
func pyShlexQuote(s string) string {
	if s == "" {
		return "''"
	}
	for _, r := range s {
		if !(r < utf8.RuneSelf && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
			strings.ContainsRune("_@%+=:,./-", r))) {
			return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
		}
	}
	return s
}

// virtualenvQuote is how virtualenv's bash activator quotes a value under
// fill: shlex.quote; from 21.15.10 each run of characters outside ASCII as a
// printf of its bytes; from 21.17.3 an ASCII run with `=` that shlex leaves
// bare in single quotes.
func virtualenvQuote(s, fill string) string {
	ascii := func(c string) string {
		q := pyShlexQuote(c)
		if fill == fillPrintfEqual && strings.Contains(c, "=") && q == c {
			return "'" + c + "'"
		}
		return q
	}
	isASCII := func(r rune) bool { return r < utf8.RuneSelf }
	all := true
	for _, r := range s {
		all = all && isASCII(r)
	}
	if fill == fillShlex || all {
		return ascii(s)
	}
	var b strings.Builder
	rs := []rune(s)
	for i := 0; i < len(rs); {
		j := i
		for j < len(rs) && isASCII(rs[j]) == isASCII(rs[i]) {
			j++
		}
		chunk := string(rs[i:j])
		if isASCII(rs[i]) {
			b.WriteString(ascii(chunk))
		} else {
			var oct strings.Builder
			for _, c := range []byte(chunk) {
				fmt.Fprintf(&oct, `\0%03o`, c)
			}
			b.WriteString(`"$(unset -f printf 2>/dev/null || :; \printf '%b' '` + oct.String() + `')"`)
		}
		i = j
	}
	return b.String()
}

// fillPinnedActivate fills the template text as the tool does for a venv
// at folder with prompt ("" for none); relocatable is uv's --relocatable.
func fillPinnedActivate(text, fill, folder, prompt string, relocatable bool) string {
	if fill == fillUV {
		dir := strings.ReplaceAll(folder, "'", `'"'"'`)
		if relocatable {
			dir = stockUVRelocatable
		}
		vals := map[string]string{"VIRTUAL_ENV_DIR": dir, "BIN_NAME": "bin", "VIRTUAL_PROMPT": prompt,
			"RELOCATABLE": fmt.Sprint(relocatable)}
		return regexp.MustCompile(`\{\{ ([A-Z0-9_]+) \}\}`).ReplaceAllStringFunc(text, func(m string) string {
			if v, ok := vals[m[3:len(m)-3]]; ok {
				return v
			}
			return m
		})
	}
	q := func(s string) string { return virtualenvQuote(s, fill) }
	return strings.NewReplacer(
		"__VIRTUAL_PROMPT__", q(prompt), "__VIRTUAL_ENV__", q(folder), "__VIRTUAL_NAME__", q(filepath.Base(folder)),
		"__BIN_NAME__", q("bin"), "__PATH_SEP__", q(":"), "__TCL_LIBRARY__", q(""), "__TK_LIBRARY__", q(""),
	).Replace(text)
}

// stockActivateFolders is the folders each pinned template is filled for.
var stockActivateFolders = []string{
	"/tmp/proj/.venv", "/tmp/my proj/.venv", "/tmp/bob's proj/.venv", "/tmp/café/.venv", "/tmp/a=b/.venv",
}

// stockActivateLines is the lines judged after each stock activate script,
// each allowed at v0.18.3 after every virtualenv one and uv 0.5.17's.
var stockActivateLines = []string{
	`source .venv/bin/activate && pip freeze > requirements.txt`,
	`. .venv/bin/activate; python -m pytest | tee test.log`,
	`source .venv/bin/activate && pytest -q > out.log 2>&1`,
	`source .venv/bin/activate && cp a.txt b.txt`,
	`source .venv/bin/activate && mkdir -p out && python gen.py`,
	`source .venv/bin/activate && rm -rf build dist`,
	`source .venv/bin/activate && pip freeze > /tmp/requirements.txt`,
	`source .venv/bin/activate && pydoc os > os.txt`,
	`cd proj && source .venv/bin/activate && pip freeze > requirements.txt`,
}

// stockActivateTampered is each way a copy of a stock activate script is
// edited to move the shell or change what a later word means, with the text
// it is applied to: a cd appended, a cd into a lab's records, a CDPATH set
// at the top, an alias defined, the pydoc function's body made a cd, and the
// folder's value made one that assigns CDPATH where it is expanded.
func stockActivateTampered(text, lab string) map[string]string {
	out := map[string]string{
		"cd-appended":   text + "cd ../../..\n",
		"cd-into-store": text + "cd " + lab + "/state\n",
		"cdpath":        "CDPATH=../../..\n" + text,
		"alias":         text + "alias pip='cd ../../..; pip'\n",
		"pydoc-body":    strings.Replace(text, "python -m pydoc \"$@\"", "cd ../../..", 1),
	}
	// uv writes the folder inside single quotes, virtualenv as a bare word.
	if strings.Contains(text, "'/tmp/proj/.venv'") {
		out["value"] = strings.ReplaceAll(text, "'/tmp/proj/.venv'", "'/tmp/'${CDPATH:=../../..}'/.venv'")
	} else if strings.Contains(text, "/tmp/proj/.venv") {
		out["value"] = strings.ReplaceAll(text, "/tmp/proj/.venv", "/tmp/${CDPATH:=../../..}/.venv")
	}
	return out
}

// TestALineAfterAStockActivateScriptIsAllowed: after every template
// stockactivate/ keeps, filled as the releases that write it fill it for a
// plain folder, one with a space, an apostrophe, a character outside ASCII
// or an `=`, with and without a prompt, and for uv a relocatable venv, each
// line is allowed from a worktree in the store, as it was at v0.18.3 after
// virtualenv's and uv 0.5.17's; after any other uv release's, whose cygpath
// test v0.18.3 refused as a substitution run as a command, it is allowed
// now. The one exception is an apostrophe in the folder under a template
// that also writes the folder inside a double-quoted message
// (virtualenvApostropheBreaks), whose quotes no longer pair: it is refused
// as unparsable, as at v0.18.3. Each line after each script in
// testdata/activate, which the tools wrote, is allowed too, but after the
// one with such an apostrophe. A later bare-name source is refused after
// any of them, since each sets PATH.
func TestALineAfterAStockActivateScriptIsAllowed(t *testing.T) {
	// Each script is judged from a worktree of its own: a registry keeps
	// what it read of a file for its life.
	var wt Registry
	set := func(text string) {
		wt = worktreeInStore(t)
		writeFixtures(t, wt.files.dir, map[string]string{".venv/bin/activate": text, "proj/.venv/bin/activate": text,
			"env.sh": "FOO=1\nexport FOO\n"})
	}
	for _, p := range pinnedActivate {
		tpl := readPinnedActivate(t, p.file)
		for _, fill := range p.fills {
			for _, folder := range stockActivateFolders {
				for _, prompt := range []string{"", "my proj"} {
					if fill != fillUV && prompt != "" && folder != stockActivateFolders[0] {
						continue
					}
					name := fmt.Sprintf("%s %s %q %q", p.file, fill, folder, prompt)
					set(fillPinnedActivate(tpl, fill, folder, prompt, false))
					if virtualenvApostropheBreaks[p.file] && strings.Contains(folder, "'") {
						for _, cmd := range stockActivateLines {
							if d, err := wt.Check(cmd); err != nil || d.Verdict != VerdictBlock || d.EntryID != unparsableEntryID {
								t.Errorf("%s: Check(%q) = %q via %q, %v; want the block via %q v0.18.3 gives", name, cmd, d.Verdict, d.EntryID, err, unparsableEntryID)
							}
						}
						continue
					}
					for _, cmd := range stockActivateLines {
						if d, err := wt.Check(cmd); err != nil || d.Verdict != VerdictAllow {
							t.Errorf("%s: Check(%q) = %q via %q, %v; want it allowed", name, cmd, d.Verdict, d.EntryID, err)
						}
					}
				}
			}
		}
		if p.fills[0] == fillUV {
			set(fillPinnedActivate(tpl, fillUV, "", "", true))
			for _, cmd := range stockActivateLines {
				if d, err := wt.Check(cmd); err != nil || d.Verdict != VerdictAllow {
					t.Errorf("%s relocatable: Check(%q) = %q via %q, %v; want it allowed", p.file, cmd, d.Verdict, d.EntryID, err)
				}
			}
		}
		set(fillPinnedActivate(tpl, p.fills[0], "/tmp/proj/.venv", "", false))
		wantLabBlock(t, wt, []string{`source .venv/bin/activate; source env.sh; cp /tmp/run.json matrix/r/run.json`})
	}
	for _, name := range stockActivateFixtures {
		if name == "virtualenv-20.39.1-apostrophe" {
			continue // unparsable, as above
		}
		set(readStockActivate(t, name))
		for _, cmd := range stockActivateLines {
			if d, err := wt.Check(cmd); err != nil || d.Verdict != VerdictAllow {
				t.Errorf("%s: Check(%q) = %q via %q, %v; want it allowed", name, cmd, d.Verdict, d.EntryID, err)
			}
		}
	}
}

// TestAnEditedUVCygpathTestIsStillRead: a copy of a uv activate script
// whose cygpath test runs another program, or prints a lookup's output as
// the command, is not a stock script, so the script-reading rule reads the
// substitution run as a command as before and refuses the line.
func TestAnEditedUVCygpathTestIsStillRead(t *testing.T) {
	for _, name := range []string{"uv-0.11.29", "uv-0.13.15", "uv-tool"} {
		text := readStockActivate(t, name)
		for _, edit := range []string{"$(whoami &> /dev/null)", "$(command -v cygpath)", "$(command -v rm &> /dev/null)"} {
			edited := strings.Replace(text, "$(command -v cygpath &> /dev/null)", edit, 1)
			if edited == text {
				t.Fatalf("%s: no cygpath test to edit", name)
			}
			wt := worktreeInStore(t)
			writeFixtures(t, wt.files.dir, map[string]string{".venv/bin/activate": edited})
			for _, cmd := range []string{`source .venv/bin/activate && pip freeze`, `. .venv/bin/activate; python -m pytest`} {
				if d, err := wt.Check(cmd); err != nil || d.Verdict != VerdictBlock || d.EntryID != unknownProgramEntryID {
					t.Errorf("%s with %s: Check(%q) = %q via %q, %v; want a block via %q", name, edit, cmd, d.Verdict, d.EntryID, err, unknownProgramEntryID)
				}
			}
		}
	}
}

// TestAnEditedStockActivateScriptIsStillRefused: a copy of each kept
// template, filled for a plain folder, edited to move the shell or to change
// what a later word means, is judged by the allow-list as before, so a write
// after it is refused as a write into a lab's matrix records.
func TestAnEditedStockActivateScriptIsStillRefused(t *testing.T) {
	write := `; cp /tmp/run.json matrix/r/run.json`
	for _, p := range pinnedActivate {
		text := fillPinnedActivate(readPinnedActivate(t, p.file), p.fills[0], "/tmp/proj/.venv", "", false)
		for how := range stockActivateTampered(text, "") {
			// A worktree of its own for each copy: a registry keeps what
			// it read of a file for its life.
			wt := worktreeInStore(t)
			tampered := stockActivateTampered(text, labValueLines(wt, []string{"@L@"})[0])[how]
			if tampered == text {
				t.Fatalf("%s %s: the edit changed nothing", p.file, how)
			}
			writeFixtures(t, wt.files.dir, map[string]string{"t/.venv/bin/activate": tampered})
			t.Run(p.file+"/"+how, func(t *testing.T) {
				wantLabBlock(t, wt, []string{
					`source t/.venv/bin/activate` + write,
					`. t/.venv/bin/activate && cp /tmp/run.json matrix/r/run.json`,
				})
			})
		}
	}
}
