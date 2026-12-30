package writewall

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// placesLeftOut are the places below a home that abcd's source names and the
// list does not refuse, each with why.
var placesLeftOut = map[string]string{
	".local/bin":      "where programs on PATH are installed",
	".local/bin/abcd": "a program on PATH; the copy abcd records as the one it runs is listed from that record",
	".cache":          "a cache that tools fill as they work; opencode's folder in it is listed",
	".local/share":    "the folder many tools share; each listed tool's own in it is listed",
	".local/state":    "the folder many tools share; each listed tool's own in it is listed",
}

// variablesLeftOut are the variables of a tool abcd starts that its source
// names and the list does not follow, each with why.
var variablesLeftOut = map[string]string{
	"XDG_BIN_HOME":                        "moves where programs on PATH are installed",
	"OPENCODE_CONFIG_CONTENT":             "holds settings as text and names no file",
	"OPENCODE_PERMISSION":                 "holds permission rules as text and names no file",
	"OPENCODE_AUTH_CONTENT":               "holds credentials as text and names no file",
	"OPENCODE_MODELS_URL":                 "holds an address and names no file",
	"ANTHROPIC_BASE_URL":                  "holds an address and names no file",
	"OPENCODE_REPO_CLONE_GITHUB_BASE_URL": "holds an address and names no file",
	"CLAUDE_PLUGIN_ROOT":                  "names a plugin's folder to its own hooks; the host's record of installed plugins names each",
	"CLAUDE_PROJECT_DIR":                  "names the project folder a session was opened on, set by the host for its hooks; no tool's settings move with it",
}

// toolSettings is what the source under internal/ and cmd/ names of the tools
// abcd starts: places below a home, and variables that move one, each with a
// file that names it.
type toolSettings struct{ places, variables map[string]string }

var (
	homeSpelled = regexp.MustCompile(`~/(\.[A-Za-z0-9._/-]+|Library/[A-Za-z0-9._/ -]+)`)
	toolFolder  = regexp.MustCompile(`^\.(claude|codex|opencode|agents|config|local|cache)(/|$)|^\.claude\.json$`)
	movesName   = regexp.MustCompile(`^(OPENCODE|CLAUDE|ANTHROPIC|CODEX|XDG)_([A-Z_]*_)?(DIR|HOME|FILE|PATH|CONFIG|DB|ROOT|CONTENT|PERMISSION|URL)$`)
)

func readToolSettings(t *testing.T) toolSettings {
	t.Helper()
	found := toolSettings{places: map[string]string{}, variables: map[string]string{}}
	root := filepath.Join("..", "..", "..")
	for _, top := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				// The list itself, the guard's lists, which other tests hold
				// the list to, and what tests alone run.
				if slices.Contains([]string{"internal/core/writewall", "internal/core/guard", "internal/gittest"}, rel) ||
					d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			found.read(rel, file)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return found
}

// read adds what file names: a path joined to a home or to a tool's folder, a
// path spelt from ~, a variable, and the fence's credential stores.
func (s toolSettings) read(where string, file *ast.File) {
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			s.join(where, n)
		case *ast.ValueSpec:
			if len(n.Names) == 1 && n.Names[0].Name == "homeStores" {
				ast.Inspect(n, func(m ast.Node) bool {
					if v, ok := stringOf(m); ok {
						s.places[v] = where
					}
					return true
				})
			}
		case *ast.BasicLit:
			v, ok := stringOf(n)
			if !ok {
				return true
			}
			if movesName.MatchString(v) {
				s.variables[v] = where
			}
			if toolFolder.MatchString(v) && strings.Contains(v, "/") {
				s.places[strings.TrimSuffix(v, "/")] = where
			}
			for _, m := range homeSpelled.FindAllStringSubmatch(v, -1) {
				// A bare ~/... in a sentence names no place.
				if p := strings.TrimRight(m[1], "/. "); p != "" {
					s.places[p] = where
				}
			}
		}
		return true
	})
}

// join adds the path a Join call spells out: its literal parts from the first
// that follows a home or names a tool's folder.
func (s toolSettings) join(where string, call *ast.CallExpr) {
	fn, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || fn.Sel.Name != "Join" || len(call.Args) < 2 {
		return
	}
	home := false
	ast.Inspect(call.Args[0], func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == "home" {
			home = true
		}
		if v, ok := stringOf(n); ok && v == "HOME" {
			home = true
		}
		return true
	})
	var parts []string
	for i, arg := range call.Args {
		v, ok := stringOf(arg)
		if !ok {
			// What follows a part that is not spelt out lies below it.
			if len(parts) > 0 {
				break
			}
			continue
		}
		if len(parts) > 0 || i == 1 && home || toolFolder.MatchString(v) {
			parts = append(parts, v)
		}
	}
	if len(parts) > 0 && (strings.HasPrefix(parts[0], ".") || parts[0] == "Library") {
		s.places[strings.Join(parts, "/")] = where
	}
}

func stringOf(n ast.Node) (string, bool) {
	lit, ok := n.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	v, err := strconv.Unquote(lit.Value)
	return v, err == nil
}

// TestEveryPlaceTheSourceNamesForAToolIsListedOrLeftOut: a place below a home,
// or a variable that moves one, that abcd's source comes to name for a tool it
// starts is refused to a run, or is named here with why not.
func TestEveryPlaceTheSourceNamesForAToolIsListedOrLeftOut(t *testing.T) {
	found := readToolSettings(t)
	// What the reading is known to reach, so that one that reads little fails.
	for _, place := range []string{".claude", ".local/share/opencode/auth.json", ".opencode/opencode.json", ".aws"} {
		if _, ok := found.places[place]; !ok {
			t.Fatalf("the source was not read: %s is not among %q", place, slices.Sorted(maps.Keys(found.places)))
		}
	}
	for _, name := range []string{"CLAUDE_CONFIG_DIR", "OPENCODE_CONFIG", "OPENCODE_DB"} {
		if _, ok := found.variables[name]; !ok {
			t.Fatalf("the source was not read: %s is not among %q", name, slices.Sorted(maps.Keys(found.variables)))
		}
	}

	home := standIn(t)
	files, folders := listedByKind(Request{Homes: []string{home}})
	refused := func(path string) bool {
		return slices.Contains(files, path) || slices.ContainsFunc(folders, func(f string) bool {
			return path == f || strings.HasPrefix(path, f+string(filepath.Separator))
		})
	}
	for _, place := range slices.Sorted(maps.Keys(found.places)) {
		// abcd's own folder is held by the tests of its two lists.
		if first, _, _ := strings.Cut(place, "/"); first == abcdhome.Rel() {
			continue
		}
		listed := refused(filepath.Join(home, filepath.FromSlash(place)))
		switch _, left := placesLeftOut[place]; {
		case listed && left:
			t.Errorf("%s is listed and left out too", place)
		case !listed && !left:
			t.Errorf("%s names %s below a home, which is neither refused to a run nor left out by name", found.places[place], place)
		}
	}

	// A row for what the source no longer names would let it back in unread.
	for name := range placesLeftOut {
		if _, ok := found.places[name]; !ok {
			t.Errorf("placesLeftOut holds %s, which the source does not name", name)
		}
	}
	for name := range variablesLeftOut {
		if _, ok := found.variables[name]; !ok {
			t.Errorf("variablesLeftOut holds %s, which the source does not name", name)
		}
	}

	moved := filepath.Join(filepath.Dir(home), "moved")
	for _, name := range slices.Sorted(maps.Keys(found.variables)) {
		files, folders := listedByKind(Request{Homes: []string{home}, Getenv: vars(map[string]string{name: moved})})
		followed := slices.ContainsFunc(slices.Concat(files, folders), func(p string) bool {
			return p == moved || strings.HasPrefix(p, moved+string(os.PathSeparator))
		})
		switch _, left := variablesLeftOut[name]; {
		case followed && left:
			t.Errorf("%s is followed and left out too", name)
		case !followed && !left:
			t.Errorf("%s names %s, which the list neither follows nor leaves out by name", found.variables[name], name)
		}
	}
}
