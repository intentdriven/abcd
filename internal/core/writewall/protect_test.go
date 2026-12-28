package writewall

// Every home here is a stand-in under the test's own temporary folder, and
// every Request names only stand-ins: no test reads the list for the person's
// home.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"time"
)

// standIn is a stand-in home, resolved as the system names it.
func standIn(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(dir, "home")
	mkdir(t, home)
	return home
}

func mkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
}

func put(t *testing.T, path, content string) {
	t.Helper()
	mkdir(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func link(t *testing.T, to, path string) {
	t.Helper()
	mkdir(t, filepath.Dir(path))
	if err := os.Symlink(to, path); err != nil {
		t.Fatal(err)
	}
}

// vars answers Getenv from m and nothing else.
func vars(m map[string]string) func(string) string {
	return func(name string) string { return m[name] }
}

func wantAll(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !slices.Contains(got, w) {
			t.Errorf("%s lack %s:\n%s", what, w, strings.Join(got, "\n"))
		}
	}
}

func TestTheListNamesEachPathUnderEveryHome(t *testing.T) {
	first, second := standIn(t), standIn(t)
	moved := filepath.Join(filepath.Dir(first), "moved")
	list := protectedList(Request{Homes: []string{first, second, first, ""}, Getenv: vars(map[string]string{
		"XDG_CONFIG_HOME": filepath.Join(moved, "xdg"),
		"GOENV":           filepath.Join(moved, "goenv"),
	})})
	var files, folders, personal []string
	for _, l := range list {
		switch l.Kind {
		case File:
			files = append(files, l.Path)
		case Folder:
			folders = append(folders, l.Path)
		default:
			personal = append(personal, l.Path)
		}
	}
	for _, home := range []string{first, second} {
		wantAll(t, "files", files, filepath.Join(home, ".gitconfig"), filepath.Join(home, ".npmrc"),
			abcdhome.Path(home, "config.json"), abcdhome.Path(home, "credentials.json"))
		wantAll(t, "folders", folders, filepath.Join(home, ".ssh"), filepath.Join(home, ".config", "git"),
			abcdhome.Path(home, "transcripts"))
		wantAll(t, "personal folders", personal, filepath.Join(home, "Documents"), filepath.Join(home, "Library", "Mail"))
	}
	wantAll(t, "folders", folders, filepath.Join(moved, "xdg", "git"))
	wantAll(t, "files", files, filepath.Join(moved, "goenv"))
	for _, l := range list {
		if l.Path == first || l.Path == abcdhome.Path(first) {
			t.Errorf("%s is listed whole, which would refuse what a run writes", l.Path)
		}
	}
}

func TestTheListFollowsGitsOwnSettings(t *testing.T) {
	home := standIn(t)
	put(t, filepath.Join(home, ".gitconfig"), "[include]\n\tpath = extra\n[includeIf \"gitdir:/nowhere/\"]\n\tpath = ~/only-there\n"+
		"[core]\n\texcludesfile = ~/ignore-me\n\thooksPath = ~/hooks\n")
	put(t, filepath.Join(home, "extra"), "[core]\n\tattributesfile = "+home+"/attributes\n")
	list := protectedList(Request{Homes: []string{home}})
	for _, want := range []Listed{
		{filepath.Join(home, "extra"), File},
		{filepath.Join(home, "only-there"), File},
		{filepath.Join(home, "ignore-me"), File},
		{filepath.Join(home, "attributes"), File},
		{filepath.Join(home, "hooks"), Folder},
	} {
		if !slices.Contains(list, want) {
			t.Errorf("git's settings name %v, and the list lacks it", want)
		}
	}

	put(t, filepath.Join(home, ".gitconfig"), "[core]\n\thooksPath = "+home+"\n")
	if slices.Contains(protectedList(Request{Homes: []string{home}}), Listed{home, Folder}) {
		t.Error("a hooksPath naming the home refuses the whole of it")
	}
}

func TestProtectRefusesALinkAndWhatItLeadsTo(t *testing.T) {
	home := standIn(t)
	// A settings file that is a link, and a folder on the way to one that is.
	put(t, filepath.Join(home, "dotfiles", "zshrc"), "keep")
	link(t, "dotfiles/zshrc", filepath.Join(home, ".zshrc"))
	mkdir(t, filepath.Join(home, "dotfiles", "config", "git"))
	link(t, filepath.Join(home, "dotfiles", "config"), filepath.Join(home, ".config"))

	p := Protect(Request{Homes: []string{home}})
	wantAll(t, "files", p.Files, filepath.Join(home, ".zshrc"), filepath.Join(home, "dotfiles", "zshrc"))
	wantAll(t, "folders", p.Folders, filepath.Join(home, "dotfiles", "config", "git"))
	wantAll(t, "anchors", p.Anchors, home, filepath.Join(home, ".config"),
		filepath.Join(home, "dotfiles"), filepath.Join(home, "dotfiles", "config"))
}

func TestProtectOpensOnlyACheckoutInsideAPersonalFolder(t *testing.T) {
	home := standIn(t)
	repo := filepath.Join(home, "Documents", "code", "repo")
	mkdir(t, filepath.Join(repo, ".git"))
	p := Protect(Request{Homes: []string{home}, Checkout: repo, GitFolders: []string{filepath.Join(repo, ".git")}})
	if want := []string{repo, filepath.Join(repo, ".git")}; !slices.Equal(p.Open, want) {
		t.Errorf("open = %q, want %q", p.Open, want)
	}
	elsewhere := filepath.Join(home, "code", "repo")
	mkdir(t, elsewhere)
	for _, checkout := range []string{elsewhere, filepath.Join(home, "Documents"), home} {
		if p := Protect(Request{Homes: []string{home}, Checkout: checkout}); len(p.Open) != 0 {
			t.Errorf("a checkout at %s opens %q", checkout, p.Open)
		}
	}
}

func TestTheProfileNamesEveryPathByItsParameterAlone(t *testing.T) {
	odd := `/h/a "b" (c)`
	text, params := profile(Protection{Personal: []string{odd}, Open: []string{odd + "/repo"},
		Folders: []string{"/h/.ssh"}, Files: []string{"/h/.zshrc"}, Anchors: []string{"/h"}, Labs: []string{"/h/a.b"}})
	if strings.Contains(text, "/h") {
		t.Errorf("a path is written into the profile:\n%s", text)
	}
	// The lab store's two expressions are parameters too, each letter in
	// either case and the store's own marks taken as they are.
	wantAll(t, "parameters", params, "P0="+odd, "P1="+odd+"/repo", "P2=/h/.ssh", "P3=/h/.zshrc", "P4=/h",
		`P5=^/[hH]/[aA]\.[bB]/[^/]+/[^/]+/[sS][tT][aA][tT][eE]/[mM][aA][tT][rR][iI][xX](/|$)`,
		`P6=^/[hH]/[aA]\.[bB](/[^/]+(/[^/]+(/[sS][tT][aA][tT][eE])?)?)?$`)
	rules := []string{
		`(deny file-write* (subpath (param "P0")))`,
		`(allow file-write* (subpath (param "P1")))`,
		`(deny file-write* (subpath (param "P2")) (literal (param "P3")))`,
		`(deny file-write-unlink (literal (param "P4")))`,
		`(deny file-write* (regex (param "P5")))`,
		`(deny file-write* (require-all (require-not (vnode-type REGULAR-FILE)) (regex (param "P6"))))`,
	}
	at := 0
	for _, rule := range rules {
		i := strings.Index(text[at:], rule)
		if i < 0 {
			t.Fatalf("the profile lacks %s, or has it out of order:\n%s", rule, text)
		}
		at += i
	}
}

// TestAWallThatCannotStartIsToldFromOneThatIsBroken holds Wrap's two errors
// apart with stand-in programs for sandbox-exec, so it runs anywhere.
func TestAWallThatCannotStartIsToldFromOneThatIsBroken(t *testing.T) {
	dir := t.TempDir()
	program := func(name, body string) seatbelt {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		return seatbelt{program: path}
	}
	argv := []string{"/bin/echo", "x"}
	_, err := program("nested", "echo 'sandbox_apply: Operation not permitted' >&2; exit 71").Wrap(context.Background(), Protection{}, argv)
	var cannot *CannotError
	if !errors.As(err, &cannot) || !strings.Contains(cannot.Reason, "sandbox_apply") {
		t.Errorf("no sandbox at all = %v, want a CannotError naming what was said", err)
	}
	// The empty rules load and the real ones do not: the second argument after
	// -p is the empty profile only in the first trial.
	_, err = program("broken", `case "$*" in *-D*) echo 'bad profile' >&2; exit 65 ;; esac`).Wrap(context.Background(),
		Protection{Files: []string{"/h/x"}}, argv)
	if err == nil || errors.As(err, &cannot) || !strings.Contains(err.Error(), "bad profile") {
		t.Errorf("rules that do not load = %v, want an error that is no CannotError", err)
	}
	wrapped, err := program("good", "exit 0").Wrap(context.Background(), Protection{Files: []string{"/h/x"}}, argv)
	if err != nil || !slices.Equal(wrapped[len(wrapped)-2:], argv) || wrapped[0] != filepath.Join(dir, "good") {
		t.Errorf("wrapped = %q, %v", wrapped, err)
	}
}

// standInProgram writes a shell script named name into dir.
func standInProgram(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestOnlyARefusalToNestIsReadAsASandboxAround: a command runs without the
// wall only where the sandbox program itself says it cannot start inside
// another. Any other failure of the first trial stops the run.
func TestOnlyARefusalToNestIsReadAsASandboxAround(t *testing.T) {
	prev := trialTimeout
	trialTimeout = 2 * time.Second
	t.Cleanup(func() { trialTimeout = prev })
	dir := t.TempDir()
	shut := filepath.Join(dir, "shut")
	put(t, shut, "#!/bin/sh\n")
	for name, program := range map[string]string{
		"a program that is missing":     filepath.Join(dir, "none"),
		"a program that cannot start":   shut,
		"a trial that fails otherwise":  standInProgram(t, dir, "other", "echo 'sandbox-exec: no such thing' >&2; exit 64"),
		"a trial that fails in silence": standInProgram(t, dir, "silent", "exit 1"),
		"a trial that does not end":     standInProgram(t, dir, "slow", "exec /bin/sleep 20"),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := seatbelt{program: program}.Wrap(context.Background(), Protection{}, []string{"/bin/echo"})
			var cannot *CannotError
			if err == nil || errors.As(err, &cannot) {
				t.Errorf("err = %v (cannot %v), want a fault that stops the run", err, cannot != nil)
			}
			if name == "a trial that does not end" && (err == nil || !strings.Contains(err.Error(), "did not end within")) {
				t.Errorf("the limit is not named as the cause: %v", err)
			}
			if ended := errors.Is(err, ErrTrialTimedOut); ended != (name == "a trial that does not end") {
				t.Errorf("read as a trial that did not end: %v (%v)", ended, err)
			}
		})
	}
}

// protectedPaths is every path p refuses as such.
func protectedPaths(p Protection) []string {
	return slices.Concat(p.Personal, p.Folders, p.Files)
}

// TestNoDeviceIsEverRefused: git and Go are told to use the null device to
// switch a file off, and every command must still write there.
func TestNoDeviceIsEverRefused(t *testing.T) {
	home := standIn(t)
	nullSettings(t, home)
	p := Protect(Request{Homes: []string{home}, Getenv: vars(map[string]string{"GOENV": "/dev/null"})})
	for _, path := range protectedPaths(p) {
		if path == "/dev" || strings.HasPrefix(path, "/dev/") {
			t.Errorf("%s is refused", path)
		}
	}
	// The link to the device stays refused as a link: it is not to be replaced.
	wantAll(t, "files", p.Files, filepath.Join(home, ".netrc"))
}

// nullSettings points every setting git reads a path from at the null device,
// and one listed file at it by a link.
func nullSettings(t *testing.T, home string) {
	t.Helper()
	put(t, filepath.Join(home, ".gitconfig"), "[core]\n\thooksPath = /dev/null\n\texcludesfile = /dev/null\n"+
		"\tattributesfile = /dev/null\n[commit]\n\ttemplate = /dev/null\n[include]\n\tpath = /dev/null\n")
	link(t, "/dev/null", filepath.Join(home, ".netrc"))
}

// TestAFolderHoldingAHomeIsNeverRefused: the root of the disk holds every
// home, and a link can lead a listed folder to one.
func TestAFolderHoldingAHomeIsNeverRefused(t *testing.T) {
	for name, setup := range map[string]func(t *testing.T, home string){
		"a hooks path naming the root of the disk": func(t *testing.T, home string) {
			put(t, filepath.Join(home, ".gitconfig"), "[core]\n\thooksPath = /\n")
		},
		"a listed folder that is a link to the home": func(t *testing.T, home string) {
			link(t, home, filepath.Join(home, ".kube"))
		},
		"a personal folder that is a link above the home": func(t *testing.T, home string) {
			link(t, filepath.Dir(home), filepath.Join(home, "Documents"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			home := standIn(t)
			setup(t, home)
			var said []string
			p := Protect(Request{Homes: []string{home}, Note: func(n string, _ bool) { said = append(said, n) }})
			for _, path := range slices.Concat(p.Personal, p.Folders) {
				if path == "/" || path == home || path == filepath.Dir(home) {
					t.Errorf("%s is refused whole", path)
				}
			}
			if len(said) == 0 {
				t.Error("the folder left off the list is not said")
			}
		})
	}
}

// TestALinksDotsAreFollowedThroughASecondLink: `..` after a link names the
// parent of what the link leads to, not of where the link stands.
func TestALinksDotsAreFollowedThroughASecondLink(t *testing.T) {
	home := standIn(t)
	put(t, filepath.Join(home, "far", "npmrc"), "keep")
	mkdir(t, filepath.Join(home, "far", "deep"))
	link(t, "far/deep", filepath.Join(home, "near"))
	link(t, "near/../npmrc", filepath.Join(home, ".npmrc"))
	p := Protect(Request{Homes: []string{home}})
	wantAll(t, "files", p.Files, filepath.Join(home, "far", "npmrc"))
}

// TestTheListFollowsWhereTheEnvironmentMovesAFile: XDG_CONFIG_HOME moves every
// listed folder under .config, and ZDOTDIR the shell's start files.
func TestTheListFollowsWhereTheEnvironmentMovesAFile(t *testing.T) {
	home := standIn(t)
	moved := filepath.Join(filepath.Dir(home), "moved")
	p := Protect(Request{Homes: []string{home}, Getenv: vars(map[string]string{
		"XDG_CONFIG_HOME": filepath.Join(moved, "xdg"),
		"ZDOTDIR":         filepath.Join(moved, "zsh"),
	})})
	for _, name := range []string{"git", "gh", "fish", "opencode", "gcloud"} {
		wantAll(t, "folders", p.Folders, filepath.Join(moved, "xdg", name))
	}
	for _, name := range []string{".zshenv", ".zprofile", ".zshrc", ".zlogin", ".zlogout"} {
		wantAll(t, "files", p.Files, filepath.Join(moved, "zsh", name), filepath.Join(home, name))
	}
}

// standInGit puts a git with body first on PATH, so the list's one read of
// git's settings goes to it.
func standInGit(t *testing.T, body string) {
	t.Helper()
	dir := t.TempDir()
	standInProgram(t, dir, "git", body)
	t.Setenv("PATH", dir)
}

// TestASettingsReadThatFailsIsSaid: where git cannot say what its settings
// name, the list is shorter, and whoever builds it is told.
func TestASettingsReadThatFailsIsSaid(t *testing.T) {
	prev := gitTimeout
	gitTimeout = 2 * time.Second
	t.Cleanup(func() { gitTimeout = prev })
	for _, c := range []struct {
		name, body string
		config     bool
		said       int
	}{
		{"git fails", "exit 128", true, 1},
		{"git does not answer", "exec /bin/sleep 20", true, 1},
		{"there is no settings file to read", "exit 128", false, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			home := standIn(t)
			if c.config {
				put(t, filepath.Join(home, ".gitconfig"), "")
			}
			standInGit(t, c.body)
			var said []string
			protectedList(Request{Homes: []string{home}, Note: func(n string, unread bool) {
				if unread {
					said = append(said, n)
				}
			}})
			if len(said) != c.said {
				t.Errorf("told %q, want %d", said, c.said)
			}
		})
	}
}

// TestAListedPathIsReadAsTheSystemReadsIt: each place a path comes from, spelt
// here by way of a link and back again.
func TestAListedPathIsReadAsTheSystemReadsIt(t *testing.T) {
	home := standIn(t)
	far := filepath.Join(filepath.Dir(home), "far")
	mkdir(t, filepath.Join(far, "tool"))
	link(t, filepath.Join(far, "tool"), filepath.Join(home, "tool"))
	link(t, "/dev", filepath.Join(home, "devices"))
	// Put together by hand, since filepath.Join would respell it.
	by := home + "/tool/.."
	put(t, filepath.Join(home, ".gitconfig"), "[core]\n\thooksPath = ~/tool/../hooks\n"+
		"[init]\n\ttemplateDir = ~/unmade/../tool/templates\n"+
		"[gpg \"ssh\"]\n\trevocationFile = ~/devices/../dev/null\n"+
		"[includeIf \"gitdir:/nowhere/\"]\n\tpath = ~/tool/../first\n")
	put(t, filepath.Join(far, "first"), "[core]\n\texcludesfile = "+by+"/ignore\n"+
		"[includeIf \"gitdir:/nowhere/\"]\n\tpath = second\n")
	// Includes itself by another spelling each time round: it is read once.
	put(t, filepath.Join(far, "second"), "[core]\n\tattributesfile = ~/tool/../attributes\n"+
		"[includeIf \"gitdir:/nowhere/\"]\n\tpath = ../far/second\n")
	put(t, filepath.Join(far, "xdg", "git", "config"), "[commit]\n\ttemplate = ~/tool/../template\n")
	mkdir(t, abcdhome.Path(filepath.Join(far, "other"), "worktrees", "key", "embargo"))
	put(t, filepath.Join(far, "other", ".gitconfig"), "[core]\n\texcludesfile = ~/mine\n")

	noNote := func(n string, _ bool) { t.Errorf("told %q", n) }
	own := func(name string) string { return "other/" + abcdhome.Rel(name) }
	for name, c := range map[string]struct {
		request        Request
		files, folders []string
	}{
		"what git's settings and the variables name": {
			Request{Homes: []string{home}, Note: noNote, Getenv: vars(map[string]string{
				"GH_CONFIG_DIR": by + "/gh", "CLAUDE_CONFIG_DIR": by + "/claude",
				"XDG_CONFIG_HOME": by + "/xdg", "ZDOTDIR": by + "/zsh",
			})},
			[]string{"first", "second", "ignore", "attributes", "template", "claude/settings.json", "zsh/.zshrc"},
			[]string{"hooks", "tool/templates", "gh", "xdg/git"},
		},
		"the home itself": {
			Request{Homes: []string{by + "/other"}, Note: noNote},
			[]string{"other/.npmrc", "other/mine", own("config.json")},
			[]string{"other/.ssh", own("transcripts"), own("worktrees/key/embargo")},
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := Protect(c.request)
			for _, rel := range c.files {
				wantAll(t, "files", p.Files, filepath.Join(far, rel))
			}
			for _, rel := range c.folders {
				wantAll(t, "folders", p.Folders, filepath.Join(far, rel))
			}
			// The link the path goes by is kept where it is.
			wantAll(t, "anchors", p.Anchors, filepath.Join(home, "tool"))
			for _, l := range protectedList(c.request) {
				if end, _ := follow(l.Path); device(end) {
					t.Errorf("a device is listed, as %s", l.Path)
				}
			}
		})
	}
}
