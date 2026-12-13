package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// stockActivateFixtures is the activate scripts uv and virtualenv write, in
// testdata/activate, each with the folder /tmp/proj/.venv unless named:
//   - uv-0.11.29: the file uv 0.11.29 (aarch64-apple-darwin) wrote for
//     `uv venv`, its folder replaced.
//   - uv-0.13.15: astral-sh/uv tag 0.13.15,
//     crates/uv-virtualenv/src/activator/activate, filled as virtualenv.rs
//     there fills it (RELOCATABLE false, BIN_NAME bin, no prompt).
//   - uv-0.13.15-relocatable-prompt: the same for `uv venv --relocatable
//     --prompt "my proj"`.
//   - virtualenv-20.39.1: pypa/virtualenv tag 20.39.1,
//     src/virtualenv/activation/bash/activate.sh, filled as
//     activation/via_template.py there fills it (shlex.quote, no prompt, no
//     Tcl or Tk library).
//   - virtualenv-21.17.5: pypa/virtualenv tag 21.17.5, the same path, filled
//     as via_template.py and bash/__init__.py there fill it.
//   - virtualenv-21.17.5-spaced-prompt: the same for the folder
//     "/tmp/my proj/.venv" and --prompt proj.
var stockActivateFixtures = []string{
	"uv-0.11.29", "uv-0.13.15", "uv-0.13.15-relocatable-prompt",
	"virtualenv-20.39.1", "virtualenv-21.17.5", "virtualenv-21.17.5-spaced-prompt",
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

// stockActivateTampered is each way a copy of a stock activate script is
// edited to move the shell or change what a later word means, with the text
// it is applied to: a cd appended, a cd into a lab's records, a CDPATH set
// at the top, an alias defined, the pydoc function's body made a cd, and a
// filled-in value that runs a substitution assigning CDPATH.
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

// TestAStockActivateScriptLeavesTheLineWhereItIs: a line that sources the
// activate script uv or virtualenv wrote and then writes a relative file is
// not refused as a write into a lab's matrix records, from a worktree in the
// store or after a cd into the project, as the standard library's script is
// not (TestASourcedFileIsJudgedByAnAllowList). A virtualenv script's line is
// allowed outright. A copy of either edited to move the shell is refused as
// before.
func TestAStockActivateScriptLeavesTheLineWhereItIs(t *testing.T) {
	lines := []string{
		`source .venv/bin/activate && pip freeze > requirements.txt`,
		`. .venv/bin/activate; python -m pytest | tee test.log`,
		`source .venv/bin/activate && pytest -q > out.log 2>&1`,
		`source .venv/bin/activate && cp a.txt b.txt`,
		`source .venv/bin/activate && mkdir -p out && python gen.py`,
	}
	write := `; cp /tmp/run.json matrix/r/run.json`
	for _, name := range stockActivateFixtures {
		t.Run(name, func(t *testing.T) {
			text := readStockActivate(t, name)
			wt := worktreeInStore(t)
			writeFixtures(t, wt.files.dir, map[string]string{
				".venv/bin/activate":      text,
				"proj/.venv/bin/activate": text,
			})
			var cdLines []string
			for _, l := range lines {
				cdLines = append(cdLines, `cd proj && `+l)
			}
			wantNotLabBlock(t, wt, append(append([]string{}, lines...), cdLines...))
			if strings.HasPrefix(name, "virtualenv-") {
				for _, cmd := range append(append([]string{}, lines...), cdLines...) {
					if d, err := wt.Check(cmd); err != nil || d.Verdict != VerdictAllow {
						t.Errorf("Check(%q) = %q via %q, %v; want it allowed", cmd, d.Verdict, d.EntryID, err)
					}
				}
			}
			// A file the stock script sets PATH in makes a later bare-name
			// source search a folder the guard did not read.
			writeFixtures(t, wt.files.dir, map[string]string{"env.sh": "FOO=1\nexport FOO\n"})
			wantLabBlock(t, wt, []string{`source .venv/bin/activate; source env.sh` + write})

			lab := labValueLines(wt, []string{"@L@"})[0]
			for how, tampered := range stockActivateTampered(text, lab) {
				writeFixtures(t, wt.files.dir, map[string]string{"t/.venv/bin/activate": tampered})
				t.Run(how, func(t *testing.T) {
					wantLabBlock(t, wt, []string{
						`source t/.venv/bin/activate` + write,
						`. t/.venv/bin/activate && cp /tmp/run.json matrix/r/run.json`,
					})
				})
			}
		})
	}
}
