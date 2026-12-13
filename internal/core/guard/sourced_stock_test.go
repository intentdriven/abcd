package guard

import (
	"io/fs"
	"sort"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// TestStockActivateTemplatesAreKeptWhole: every template stockTemplates
// names compiles, the test's list of pinned templates is the same list, and
// the only other file in stockactivate/ is LICENSES.txt, which no template
// names. The quote each placeholder stands inside is pinned: five virtualenv
// templates write the folder inside double quotes too, where an apostrophe's
// spelling is not read.
func TestStockActivateTemplatesAreKeptWhole(t *testing.T) {
	if got := len(stockMatchers()); got != len(stockTemplates) {
		t.Fatalf("%d of %d stock templates compiled", got, len(stockTemplates))
	}
	var named, pinned []string
	for _, st := range stockTemplates {
		named = append(named, st.file)
		if st.file == "LICENSES.txt" {
			t.Error("LICENSES.txt is read as a template")
		}
	}
	for _, p := range pinnedActivate {
		pinned = append(pinned, p.file)
	}
	sort.Strings(named)
	sort.Strings(pinned)
	if strings.Join(named, " ") != strings.Join(pinned, " ") {
		t.Errorf("stockTemplates names %v; the test pins %v", named, pinned)
	}
	entries, err := fs.ReadDir(stockActivateFiles, "stockactivate")
	if err != nil {
		t.Fatal(err)
	}
	var embedded []string
	for _, e := range entries {
		if e.Name() != "LICENSES.txt" {
			embedded = append(embedded, e.Name())
		}
	}
	sort.Strings(embedded)
	if strings.Join(embedded, " ") != strings.Join(named, " ") {
		t.Errorf("stockactivate/ holds %v besides LICENSES.txt; stockTemplates names %v", embedded, named)
	}
	for _, st := range stockTemplates {
		data, err := stockActivateFiles.ReadFile("stockactivate/" + st.file)
		if err != nil {
			t.Fatal(err)
		}
		q := stockQuoting(string(data), st.fill.placeholder)
		names := st.fill.placeholder.FindAllStringSubmatch(string(data), -1)
		inDouble := map[string]bool{}
		for i, n := range names {
			if q[i] == '"' {
				inDouble[n[1]] = true
			}
		}
		want := map[string]bool{}
		switch {
		case st.fill == stockUV:
			want = map[string]bool{"BIN_NAME": true, "VIRTUAL_PROMPT": true}
		case virtualenvApostropheBreaks[st.file]:
			want = map[string]bool{"VIRTUAL_ENV": true}
		}
		if len(inDouble) != len(want) {
			t.Errorf("%s: placeholders inside double quotes %v; want %v", st.file, inDouble, want)
		}
		for n := range want {
			if !inDouble[n] {
				t.Errorf("%s: %s is not read inside double quotes", st.file, n)
			}
		}
	}
}

// TestStockActivateFixturesAreFilledAsTheToolFillsThem: the test's own
// filling of a pinned template reproduces each script a tool wrote, byte for
// byte, and each is read as stock (sourcedTextCanCd false, PATH set) but the
// two uv releases whose templates are not kept and a virtualenv 20.39.1
// script for a folder with an apostrophe, whose quotes no longer pair.
func TestStockActivateFixturesAreFilledAsTheToolFillsThem(t *testing.T) {
	for _, c := range []struct{ fixture, file, fill, folder string }{
		{"virtualenv-20.39.1", "virtualenv-20.38.0.activate.sh", fillShlex, "/tmp/proj/.venv"},
		{"virtualenv-20.39.1-apostrophe", "virtualenv-20.38.0.activate.sh", fillShlex, "/tmp/bob's proj/.venv"},
		{"virtualenv-21.15.9-nonascii", "virtualenv-21.15.9.activate.sh", fillShlex, "/tmp/café/.venv"},
		{"virtualenv-21.17.5", "virtualenv-21.17.0.activate.sh", fillPrintfEqual, "/tmp/proj/.venv"},
		{"virtualenv-21.17.5-apostrophe", "virtualenv-21.17.0.activate.sh", fillPrintfEqual, "/tmp/bob's proj/.venv"},
		{"virtualenv-21.17.5-nonascii", "virtualenv-21.17.0.activate.sh", fillPrintfEqual, "/tmp/café/.venv"},
		{"uv-0.5.17", "uv-0.5.17.activate", fillUV, "/tmp/proj/.venv"},
	} {
		if got := fillPinnedActivate(readPinnedActivate(t, c.file), c.fill, c.folder, "", false); got != readStockActivate(t, c.fixture) {
			t.Errorf("filling %s for %q does not give %s", c.file, c.folder, c.fixture)
		}
	}
	for _, name := range stockActivateFixtures {
		text := readStockActivate(t, name)
		want := name != "uv-0.11.29" && name != "uv-0.13.15" && name != "virtualenv-20.39.1-apostrophe"
		if got := stockActivate(text); got != want {
			t.Errorf("stockActivate(%s) = %v; want %v", name, got, want)
		}
		if !want {
			continue
		}
		if can, setsPath := sourcedTextCanCd(text); can || !setsPath {
			t.Errorf("%s: sourcedTextCanCd = %v, %v; want false, true", name, can, setsPath)
		}
	}
}

// TestAnEditedStockActivateScriptCanCd: a copy of each kept template, filled
// for a plain folder, edited to cd, to set CDPATH, to define an alias, to
// make pydoc a cd, or with a folder whose value assigns, can change the
// shell's directory (sourcedTextCanCd); so can a copy whose folder differs
// between two places the tool writes it, or whose printf of a character
// outside ASCII prints a byte of ASCII.
func TestAnEditedStockActivateScriptCanCd(t *testing.T) {
	for _, p := range pinnedActivate {
		text := fillPinnedActivate(readPinnedActivate(t, p.file), p.fills[0], "/tmp/proj/.venv", "", false)
		for how, tampered := range stockActivateTampered(text, abcdhome.Path("/h", "lab", "s", "lab-1")) {
			if can, _ := sourcedTextCanCd(tampered); !can {
				t.Errorf("%s edited (%s): sourcedTextCanCd = false; want true", p.file, how)
			}
		}
	}
	mixed := strings.Replace(readStockActivate(t, "virtualenv-21.17.5"), "VIRTUAL_ENV=/tmp/proj/.venv",
		"VIRTUAL_ENV=/tmp/other/.venv", 1)
	if stockActivate(mixed) {
		t.Error("stockActivate read a virtualenv script whose folder differs between its places as stock")
	}
	ascii := strings.ReplaceAll(readStockActivate(t, "virtualenv-21.17.5-nonascii"), `\0303\0251`, `\0143\0144`)
	if stockActivate(ascii) {
		t.Error("stockActivate read a printf of ASCII bytes as stock")
	}
}
