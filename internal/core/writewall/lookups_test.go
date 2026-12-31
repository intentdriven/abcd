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
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/core/runstop"
)

// TestMain stands in for the computer's own git system settings and its shared
// folder: a test that means to read either names its own.
func TestMain(m *testing.M) {
	systemSettings = func(context.Context, []string) (string, error) { return "", nil }
	runstop.WellKnownFolder = func() string { return "" }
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

// TestASystemSettingsFileIsListedWhoeverOwnsIt: owner and mode do not say that
// this account cannot write it, since an access list can allow it. Nothing is
// made or opened there.
func TestASystemSettingsFileIsListedWhoeverOwnsIt(t *testing.T) {
	home := standIn(t)
	const theirs = "/etc/abcd-test-no-such-folder/gitconfig"
	gitKeepsItsSystemFile(t, answersVar(theirs))
	files, _, _, _ := listedWith(Request{Homes: []string{home}})
	wantAll(t, "files", files, theirs)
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
	// The host is not under the wall, so its folder is refused whole, and
	// codex's with it.
	wantAll(t, "folders", folders, filepath.Join(home, ".claude"), moved, filepath.Join(home, ".codex"))
	// The old name is the one abcdhome stops on.
	old := filepath.Join(home, strings.TrimSuffix(abcdhome.Rel(), ".noindex"))
	wantAll(t, "files", files, old)
	mkdir(t, old)
	if abcdhome.Check(home) == nil {
		t.Errorf("%s is not the folder abcd stops on", old)
	}
}

// TestAFolderTheRunWorksInIsRefusedByItsListedNamesOnly: a checkout or git
// folder inside one of the folders refused whole keeps it writable, but for the
// names listed below it.
func TestAFolderTheRunWorksInIsRefusedByItsListedNamesOnly(t *testing.T) {
	home := standIn(t)
	work := filepath.Join(home, ".claude", "plugins", "mine")
	gitFolder := filepath.Join(home, ".git")
	mkdir(t, work)
	mkdir(t, gitFolder)
	mkdir(t, filepath.Join(home, ".codex"))
	files, folders, notes, unread := listedWith(Request{Homes: []string{home}, Checkout: work, GitFolders: []string{gitFolder}})
	wantAll(t, "files", files, filepath.Join(home, ".claude", "settings.json"))
	wantAll(t, "folders", folders, filepath.Join(home, ".claude", "hooks"), filepath.Join(home, ".codex"))
	for _, path := range []string{filepath.Join(home, ".claude"), gitFolder} {
		if slices.Contains(folders, path) {
			t.Errorf("%s is refused, though the run works there", path)
		}
		if !strings.Contains(notes, path+" lies inside, or holds, the checkout") {
			t.Errorf("%s is left writable and not said: %q", path, notes)
		}
	}
	if unread {
		t.Errorf("said as unread: %q", notes)
	}
}

// guardList is the string values of the guard's variable name, read from its
// source.
func guardList(t *testing.T, name string) (out []string) {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join("..", "guard", "approvepaths.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(f, func(n ast.Node) bool {
		v, ok := n.(*ast.ValueSpec)
		if !ok || len(v.Names) != 1 || v.Names[0].Name != name || len(v.Values) != 1 {
			return true
		}
		c, ok := v.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		for _, e := range c.Elts {
			if l, ok := e.(*ast.BasicLit); ok && l.Kind == token.STRING {
				s, err := strconv.Unquote(l.Value)
				if err != nil {
					t.Fatal(err)
				}
				out = append(out, s)
			}
		}
		return true
	})
	return out
}

// TestEveryNameTheShellGuardProtectsIsRefusedInAHome: the guard keeps an agent
// off these names; each is refused to a run in a home, or named here with why
// not.
func TestEveryNameTheShellGuardProtectsIsRefusedInAHome(t *testing.T) {
	names := guardList(t, "protectedNames")
	if len(names) < 30 || !slices.Contains(names, ".envrc") {
		t.Fatalf("the guard's list was not read: %q", names)
	}
	home := standIn(t)
	files, folders := listedByKind(Request{Homes: []string{home}})
	listed := slices.Concat(files, folders)
	// The folder is a cache that builds write; its settings files are listed.
	settingsOf := map[string][]string{
		".cargo": {".cargo/config.toml", ".cargo/config", ".cargo/credentials.toml"},
		".yarn":  {".yarnrc", ".yarnrc.yml"},
	}
	for _, name := range names {
		under, cache := settingsOf[name]
		if !cache {
			under = []string{name}
		}
		for _, rel := range under {
			if !slices.Contains(listed, filepath.Join(home, rel)) {
				t.Errorf("the guard protects %s, and %s is not refused in a home", name, rel)
			}
		}
	}
}

// TestEveryStoreTheShellGuardKeepsFromAnAgentIsRefusedOrNamed: a new store in
// the guard is a new row here.
func TestEveryStoreTheShellGuardKeepsFromAnAgentIsRefusedOrNamed(t *testing.T) {
	home := standIn(t)
	shared := filepath.Join(filepath.Dir(home), "shared")
	mkdir(t, shared)
	put(t, abcdhome.Path(home, "shared-folder.json"),
		`{"schema_version":1,"folder":"`+shared+`","person":"p","person_uid":4242}`)
	record := abcdhome.Path(home, "lab", "repo", "one", "state", "matrix", "run", "run.json")
	put(t, record, "{}")
	checklist := filepath.Join(filepath.Dir(home), "work", ".abcd", ".work.local", "checklist.json")
	stores := map[string]struct {
		guarded func(string) bool
		paths   []string
		leftOff string
	}{
		"StopStorePath": {guard.StopStorePath, []string{abcdhome.Path(home, "stop.json"), abcdhome.Path(home, "shared-folder.json"),
			filepath.Join(shared, "abcd-stop-4242", "abcd-stop.json")}, ""},
		"FacilitatorStorePath": {guard.FacilitatorStorePath, []string{abcdhome.Path(home, "config.json")}, ""},
		"NeedsStorePath":       {guard.NeedsStorePath, []string{abcdhome.Path(home, "needs.json")}, ""},
		"SpendStorePath":       {guard.SpendStorePath, []string{abcdhome.Path(home, "spend", "ledger.json")}, ""},
		"CodexProfileStorePath": {guard.CodexProfileStorePath,
			[]string{abcdhome.Path(home, "codex", "profiles", "reviewer", "auth.json")}, ""},
		"LabMatrixStorePath": {guard.LabMatrixStorePath, []string{record}, ""},
		"ChecklistStorePath": {guard.ChecklistStorePath, []string{checklist},
			"it lies in a working copy, which a run works in; the guard holds it against mistakes"},
	}
	declared := guardStores(t)
	if len(declared) != len(stores) {
		t.Errorf("the guard's stores are %q, and this table has %d", declared, len(stores))
	}
	files, folders := listedByKind(Request{Homes: []string{home}})
	refused := func(path string) bool {
		return slices.Contains(files, path) ||
			slices.ContainsFunc(folders, func(f string) bool { return within(path, f) })
	}
	for _, name := range declared {
		store, ok := stores[name]
		if !ok {
			t.Errorf("the guard's %s is in no row here", name)
			continue
		}
		for _, path := range store.paths {
			if !store.guarded(path) {
				t.Errorf("%s does not take %s for its store", name, path)
			}
			if refused(path) == (store.leftOff != "") {
				t.Errorf("%s: %s refused = %v", name, path, refused(path))
			}
		}
	}
}

// guardStores names the guard's exported store predicates, read from its source.
func guardStores(t *testing.T) (out []string) {
	t.Helper()
	sources, err := filepath.Glob(filepath.Join("..", "guard", "*.go"))
	if err != nil || len(sources) == 0 {
		t.Fatalf("no source of the guard was found: %v", err)
	}
	for _, source := range sources {
		if strings.HasSuffix(source, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), source, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.IsExported() && strings.HasSuffix(fn.Name.Name, "StorePath") {
				out = append(out, fn.Name.Name)
			}
		}
	}
	return out
}

// TestEveryNameAHookReadsInAbcdsHomeIsRefused: a hook starts a program, or
// takes a rule, from what these say. The worktree store is where runs work.
func TestEveryNameAHookReadsInAbcdsHomeIsRefused(t *testing.T) {
	scripts, err := filepath.Glob(filepath.Join("..", "..", "..", "hooks", "*.sh"))
	if err != nil || len(scripts) == 0 {
		t.Fatalf("no hook script was found: %v", err)
	}
	spelt := regexp.MustCompile(regexp.QuoteMeta(abcdhome.Rel()+"/") + `([a-z][a-z.-]*[a-z])`)
	read := map[string]bool{}
	for _, script := range scripts {
		raw, err := os.ReadFile(script)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range spelt.FindAllStringSubmatch(string(raw), -1) {
			read[m[1]] = true
		}
	}
	if !read["path-entry"] || !read["dogfood-roots"] {
		t.Fatalf("the hooks' names were not read: %v", read)
	}
	delete(read, "worktrees")
	home := standIn(t)
	files, _ := listedByKind(Request{Homes: []string{home}})
	for name := range read {
		if !slices.Contains(files, abcdhome.Path(home, name)) {
			t.Errorf("a hook reads %s, and it is not refused", name)
		}
	}
}

// TestTheRunStopIsRefusedWhereItIsReadFrom: a run that could take the person's
// stop away would read as one they lifted.
func TestTheRunStopIsRefusedWhereItIsReadFrom(t *testing.T) {
	home := standIn(t)
	base := filepath.Dir(home)
	chosen, platform := filepath.Join(base, "chosen"), filepath.Join(base, "platform")
	mkdir(t, chosen)
	mkdir(t, platform)
	prev := runstop.WellKnownFolder
	runstop.WellKnownFolder = func() string { return platform }
	t.Cleanup(func() { runstop.WellKnownFolder = prev })
	put(t, abcdhome.Path(home, "shared-folder.json"),
		`{"schema_version":1,"folder":"`+chosen+`","person":"p","person_uid":4242}`)
	own := "abcd-stop-" + strconv.Itoa(os.Getuid())
	_, folders, notes, unread := listedWith(Request{Homes: []string{home}})
	for _, folder := range []string{chosen, platform} {
		wantAll(t, "folders", folders, filepath.Join(folder, "abcd-stop-4242"), filepath.Join(folder, own))
	}
	if unread {
		t.Errorf("said %q", notes)
	}

	// A link there holds no stop, and refusing what it leads to would refuse
	// what another account chose.
	link(t, base, filepath.Join(platform, own))
	_, folders, _, _ = listedWith(Request{Homes: []string{home}})
	if slices.Contains(folders, filepath.Join(platform, own)) {
		t.Errorf("a link in the shared folder is listed")
	}

	put(t, abcdhome.Path(home, "shared-folder.json"), "not a setting")
	_, _, notes, unread = listedWith(Request{Homes: []string{home}})
	if !unread || !strings.Contains(notes, "shared-folder setting") {
		t.Errorf("unread %v, said %q", unread, notes)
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
// read at start-up in a home is refused there.
func TestTheListAndTheShellGuardsStartUpFilesDoNotDrift(t *testing.T) {
	shell, all := guardStartups(t)
	if len(shell) < 10 || !slices.Contains(all, ".claude.json") {
		t.Fatalf("the guard's lists were not read: %q", all)
	}
	home := standIn(t)
	files, folders := listedByKind(Request{Homes: []string{home}})
	listed := slices.Concat(files, folders)
	for _, name := range all {
		if !slices.Contains(listed, filepath.Join(home, name)) {
			t.Errorf("the guard takes %s for a start-up file, and it is not refused in a home", name)
		}
	}
	// The guard's list names no compiled form, completion dump or completion
	// file, so those are not held against it.
	beside := []string{".bash_completion", ".zcompdump", ".zcompdump.zwc"}
	for _, name := range shell {
		if strings.HasPrefix(name, ".z") {
			beside = append(beside, name+".zwc")
		}
	}
	for _, name := range listedFiles {
		startUp := strings.HasPrefix(name, ".z") || strings.HasPrefix(name, ".bash") || name == ".profile"
		if startUp && !slices.Contains(shell, name) && !slices.Contains(beside, name) {
			t.Errorf("the list takes %s for a shell's start-up file, and the guard's does not hold it", name)
		}
	}
}
