package writewall

// The places looked up on the computer, and the list held to the shell guard's.
// Every home, settings file and record here is a stand-in under the test's own
// temporary folder, and git's system settings file is one the test names.

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// TestMain stands in for the computer's own git system settings: a test that
// means to read such a file names its own.
func TestMain(m *testing.M) {
	systemSettings = func(context.Context, []string) (string, error) { return "", nil }
	os.Exit(m.Run())
}

// gitKeepsItsSystemFile puts the real question to a git that answers it with
// file, and reads every settings file with the real git.
func gitKeepsItsSystemFile(t *testing.T, body string) {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	prev := systemSettings
	systemSettings = askGitForSystemSettings
	t.Cleanup(func() { systemSettings = prev })
	standInGit(t, body+"\nexec '"+real+"' \"$@\"")
}

func answersVar(file string) string {
	return `[ "$1" = var ] && { echo '` + file + `'; exit 0; }`
}

// listedWith is the list for r with every note it gave, and whether any said a
// part could not be read.
func listedWith(r Request) (files, folders []string, notes string, unread bool) {
	var said []string
	r.Note = func(n string, u bool) { said, unread = append(said, n), unread || u }
	files, folders = listedByKind(r)
	return files, folders, strings.Join(said, "\n"), unread
}

func TestTheListHoldsTheSystemSettingsGitNames(t *testing.T) {
	home := standIn(t)
	etc := filepath.Join(filepath.Dir(home), "prefix", "etc")
	system := filepath.Join(etc, "gitconfig")
	put(t, system, "[core]\n\thooksPath = "+filepath.Join(etc, "hooks")+"\n\tattributesFile = ~/attributes\n[include]\n\tpath = more\n")
	put(t, filepath.Join(etc, "more"), "[core]\n\texcludesFile = "+filepath.Join(etc, "ignore")+"\n")
	gitKeepsItsSystemFile(t, answersVar(system))
	files, folders, notes, _ := listedWith(Request{Homes: []string{home}})
	wantAll(t, "files", files, system, filepath.Join(etc, "more"), filepath.Join(etc, "ignore"), filepath.Join(home, "attributes"))
	wantAll(t, "folders", folders, filepath.Join(etc, "hooks"))
	if notes != "" {
		t.Errorf("said %q", notes)
	}
}

// TestASystemSettingsFileNotYetThereIsListed: a run could make it.
func TestASystemSettingsFileNotYetThereIsListed(t *testing.T) {
	home := standIn(t)
	system := filepath.Join(filepath.Dir(home), "prefix", "etc", "gitconfig")
	gitKeepsItsSystemFile(t, answersVar(system))
	files, _, notes, _ := listedWith(Request{Homes: []string{home}})
	wantAll(t, "files", files, system)
	if notes != "" {
		t.Errorf("said %q", notes)
	}
}

func TestTheSystemFileAVariableNamesIsListedAsWell(t *testing.T) {
	home := standIn(t)
	dir := filepath.Dir(home)
	usual, other := filepath.Join(dir, "usual"), filepath.Join(dir, "other")
	put(t, other, "[core]\n\thooksPath = "+filepath.Join(dir, "other-hooks")+"\n")
	gitKeepsItsSystemFile(t, answersVar(usual))
	files, folders, _, _ := listedWith(Request{Homes: []string{home}, Getenv: vars(map[string]string{"GIT_CONFIG_SYSTEM": other})})
	wantAll(t, "files", files, usual, other)
	wantAll(t, "folders", folders, filepath.Join(dir, "other-hooks"))
}

// TestASystemSettingsFileAnotherOwnsNeedsNoRule: nothing is made or opened
// there; the folder is only looked at.
func TestASystemSettingsFileAnotherOwnsNeedsNoRule(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write everywhere")
	}
	home := standIn(t)
	const theirs = "/etc/abcd-test-no-such-folder/gitconfig"
	gitKeepsItsSystemFile(t, answersVar(theirs))
	files, _, _, _ := listedWith(Request{Homes: []string{home}})
	if slices.Contains(files, theirs) {
		t.Errorf("%s is listed", theirs)
	}
	if writable(theirs) || !writable(filepath.Join(home, "new", "deeper")) {
		t.Errorf("writable(%s) = %v, writable below a folder of this account's = %v",
			theirs, writable(theirs), writable(filepath.Join(home, "new", "deeper")))
	}
}

// TestAnOlderGitSaysWhereItsSystemFileIsWhenAskedToEditIt: it has no variable
// for it, and hands the path to the editor it is given.
func TestAnOlderGitSaysWhereItsSystemFileIsWhenAskedToEditIt(t *testing.T) {
	home := standIn(t)
	system := filepath.Join(filepath.Dir(home), "etc", "gitconfig")
	gitKeepsItsSystemFile(t, `[ "$1" = var ] && exit 129
[ "$1 $2 $3" = "config --system --edit" ] && [ "$GIT_EDITOR" = echo ] && { echo '`+system+`'; exit 0; }`)
	files, _, notes, _ := listedWith(Request{Homes: []string{home}})
	wantAll(t, "files", files, system)
	if notes != "" {
		t.Errorf("said %q", notes)
	}
}

func TestAGitThatDoesNotSayWhereItsSystemFileIsIsSaid(t *testing.T) {
	home := standIn(t)
	gitKeepsItsSystemFile(t, `[ "$1" = var ] && exit 1`)
	_, _, notes, unread := listedWith(Request{Homes: []string{home}})
	if !unread || !strings.Contains(notes, "where its system settings file is") {
		t.Errorf("unread %v, said %q", unread, notes)
	}
}

func TestTheListHoldsTheAbcdAPathEntryRecordNames(t *testing.T) {
	home := standIn(t)
	bin := filepath.Join(filepath.Dir(home), "bin", "abcd")
	put(t, abcdhome.Path(home, "path-entry"), "path="+bin+"\nbinary_sha256=0\npath=relative\n")
	files, _, notes, _ := listedWith(Request{Homes: []string{home}})
	wantAll(t, "files", files, bin)
	if slices.Contains(files, "relative") || notes != "" {
		t.Errorf("files %q, said %q", files, notes)
	}
}

func TestAPathEntryRecordThatCannotBeReadIsSaid(t *testing.T) {
	home := standIn(t)
	mkdir(t, abcdhome.Path(home, "path-entry"))
	_, _, notes, unread := listedWith(Request{Homes: []string{home}})
	if !unread || !strings.Contains(notes, "path-entry record") {
		t.Errorf("unread %v, said %q", unread, notes)
	}
}

// installed writes the host's record of plugins under configDir.
func installed(t *testing.T, configDir string, version int, folders ...string) {
	t.Helper()
	var entries []string
	for _, f := range folders {
		entries = append(entries, `{"scope":"user","installPath":`+strconv.Quote(f)+`}`)
	}
	put(t, filepath.Join(configDir, "plugins", "installed_plugins.json"),
		`{"version":`+strconv.Itoa(version)+`,"plugins":{"a@b":[`+strings.Join(entries, ",")+`]}}`)
}

func TestTheListHoldsEachInstalledPluginsFolder(t *testing.T) {
	home := standIn(t)
	dir := filepath.Dir(home)
	moved := filepath.Join(dir, "moved")
	one, two, three := filepath.Join(dir, "cache", "one", "1.0.0"), filepath.Join(dir, "cache", "two", "2"), filepath.Join(dir, "cache", "three", "3")
	installed(t, filepath.Join(home, ".claude"), 2, one, two)
	installed(t, moved, 2, three)
	_, folders, notes, _ := listedWith(Request{Homes: []string{home}, Getenv: vars(map[string]string{"CLAUDE_CONFIG_DIR": moved})})
	wantAll(t, "folders", folders, one, two, three)
	if notes != "" {
		t.Errorf("said %q", notes)
	}
}

func TestAPluginRecordThatCannotBeReadIsSaid(t *testing.T) {
	for name, content := range map[string]string{
		"not json":        "{",
		"another version": `{"version":3,"plugins":{}}`,
		"no plugins":      `{"version":2}`,
	} {
		t.Run(name, func(t *testing.T) {
			home := standIn(t)
			put(t, filepath.Join(home, ".claude", "plugins", "installed_plugins.json"), content)
			_, _, notes, unread := listedWith(Request{Homes: []string{home}})
			if !unread || !strings.Contains(notes, "record of installed plugins") {
				t.Errorf("unread %v, said %q", unread, notes)
			}
		})
	}
}

// TestAPlaceThatMeetsTheCheckoutIsLeftWritableAndSaid: a run writes in its
// checkout.
func TestAPlaceThatMeetsTheCheckoutIsLeftWritableAndSaid(t *testing.T) {
	home := standIn(t)
	work := filepath.Join(filepath.Dir(home), "work")
	checkout, other := filepath.Join(work, "repo"), filepath.Join(work, "other")
	mkdir(t, checkout)
	inside, holding, told := filepath.Join(checkout, "plugin"), work, filepath.Join(other, "plugin")
	installed(t, filepath.Join(home, ".claude"), 2, inside, holding, told)
	built := filepath.Join(checkout, "bin", "abcd")
	put(t, abcdhome.Path(home, "path-entry"), "path="+built+"\n")
	for name, r := range map[string]Request{
		"the gate's own":            {Homes: []string{home}, Checkout: checkout},
		"the one the command names": {Homes: []string{home}, Also: []string{checkout}},
	} {
		files, folders, notes, unread := listedWith(r)
		if slices.Contains(folders, inside) || slices.Contains(folders, holding) || slices.Contains(files, built) {
			t.Errorf("%s: refused what the run writes: files %q folders %q", name, files, folders)
		}
		wantAll(t, "folders", folders, told)
		if unread || strings.Count(notes, "the checkout this run works in") != 3 {
			t.Errorf("%s: unread %v, said %q", name, unread, notes)
		}
	}
}

func TestTheListHoldsTheHostsOwnFilesAndTheOldFolder(t *testing.T) {
	home := standIn(t)
	moved := filepath.Join(filepath.Dir(home), "moved")
	files, folders := listedByKind(Request{Homes: []string{home}, Getenv: vars(map[string]string{"CLAUDE_CONFIG_DIR": moved})})
	for _, under := range []string{filepath.Join(home, ".claude"), moved} {
		wantAll(t, "files", files, filepath.Join(under, "CLAUDE.md"), filepath.Join(under, "plugins", "installed_plugins.json"),
			filepath.Join(under, "plugins", "known_marketplaces.json"))
		for _, name := range []string{"agents", "commands", "skills", "hooks", "output-styles", "rules"} {
			wantAll(t, "folders", folders, filepath.Join(under, name))
		}
	}
	for _, path := range folders {
		if path == filepath.Join(home, ".claude") || path == moved {
			t.Errorf("the host's folder is refused whole: %s", path)
		}
	}
	// The old name is the one abcdhome stops on.
	old := filepath.Join(home, strings.TrimSuffix(abcdhome.Rel(), ".noindex"))
	wantAll(t, "files", files, old)
	mkdir(t, old)
	if abcdhome.Check(home) == nil {
		t.Errorf("%s is not the folder abcd stops on", old)
	}
}

// guardStartups reads the shell guard's lists of start-up files from its
// source: homeStartupFiles, and what is appended to it for a home.
func guardStartups(t *testing.T) (shell, all []string) {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join("..", "guard", "approvepaths.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	literals := func(exprs []ast.Expr) (out []string) {
		for _, e := range exprs {
			if l, ok := e.(*ast.BasicLit); ok && l.Kind == token.STRING {
				s, err := strconv.Unquote(l.Value)
				if err != nil {
					t.Fatal(err)
				}
				out = append(out, s)
			}
		}
		return out
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ValueSpec:
			if len(n.Names) == 1 && n.Names[0].Name == "homeStartupFiles" && len(n.Values) == 1 {
				if c, ok := n.Values[0].(*ast.CompositeLit); ok {
					shell = literals(c.Elts)
				}
			}
		case *ast.CallExpr:
			if fn, ok := n.Fun.(*ast.Ident); !ok || fn.Name != "append" || len(n.Args) < 2 {
				break
			}
			if inner, ok := n.Args[0].(*ast.CallExpr); ok && len(inner.Args) == 2 {
				if id, ok := inner.Args[1].(*ast.Ident); ok && id.Name == "homeStartupFiles" {
					all = append(all, literals(n.Args[1:])...)
				}
			}
		}
		return true
	})
	all = append(all, shell...)
	return shell, all
}

// TestTheListAndTheShellGuardsStartUpFilesDoNotDrift: what the guard takes for
// read at start-up in a home is on this list, or named here as left off.
func TestTheListAndTheShellGuardsStartUpFilesDoNotDrift(t *testing.T) {
	shell, all := guardStartups(t)
	if len(shell) < 10 || !slices.Contains(all, ".claude.json") {
		t.Fatalf("the guard's lists were not read: %q", all)
	}
	leftOff := map[string]string{
		".claude": "the host works in it while a run is on; what it is told by or runs there is listed piece by piece (hostDir)",
	}
	listed := slices.Concat(listedFiles, listedFolders)
	for _, name := range all {
		if !slices.Contains(listed, name) && leftOff[name] == "" {
			t.Errorf("the guard takes %s for a start-up file, and the list neither holds it nor says why not", name)
		}
	}
	for _, name := range listedFiles {
		startUp := strings.HasPrefix(name, ".z") || strings.HasPrefix(name, ".bash") || name == ".profile"
		if startUp && !slices.Contains(shell, name) {
			t.Errorf("the list takes %s for a shell's start-up file, and the guard's does not hold it", name)
		}
	}
}
