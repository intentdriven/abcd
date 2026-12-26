package writewall

// The tests against the real wall. They start a sandbox, which macOS does not
// start inside another, so they skip under one; `make preflight` runs them
// outside its own with ABCD_REQUIRE_REAL_WALL=1, where a skip fails.
//
// Every command here writes below the test's own temporary folder alone, and
// every Protection is built from a stand-in home in it. As a backstop the wall
// each command runs under also refuses the account's own home, whole, so where
// TMPDIR lies below that home the stand-ins are made outside it.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/gittest"
)

// realWall skips, or fails where the run requires the wall, on a computer or
// inside a run that cannot start one.
func realWall(t *testing.T) Wall {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("abcd has no write wall on " + runtime.GOOS)
	}
	wall := Here()
	_, err := wall.Wrap(context.Background(), Protection{}, []string{harmless})
	var cannot *CannotError
	if errors.As(err, &cannot) {
		if os.Getenv("ABCD_REQUIRE_REAL_WALL") == "1" {
			t.Fatalf("this run requires the real wall and cannot start one: %v", err)
		}
		t.Skipf("no wall can be started here: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	gittest.TempOutside(t, accountHome(t), gittest.SystemTemp)
	return wall
}

// accountHome is the home the account database names for this account.
func accountHome(t *testing.T) string {
	t.Helper()
	u, err := user.Current()
	if err != nil || u.HomeDir == "" {
		t.Fatalf("the account's home is not known, so nothing is run: %v", err)
	}
	return u.HomeDir
}

// shielded is p also refusing the account's own home, so that a fault in a
// script here cannot reach it.
func shielded(t *testing.T, p Protection) Protection {
	t.Helper()
	p.Folders = append(slices.Clone(p.Folders), accountHome(t))
	return p
}

// attempt runs script under the wall for p, with stand-ins only in its
// environment, and reports whether it succeeded.
func attempt(t *testing.T, wall Wall, p Protection, home, script string) (bool, string) {
	t.Helper()
	argv, err := wall.Wrap(context.Background(), shielded(t, p), []string{"/bin/sh", "-c", script})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = filepath.Dir(home)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + home}
	out, err := cmd.CombinedOutput()
	return err == nil, strings.TrimSpace(string(out))
}

// TestRealWallRefusesWhatIsListed: each script runs under the wall built for a
// stand-in home; refused means the script failed.
func TestRealWallRefusesWhatIsListed(t *testing.T) {
	wall := realWall(t)
	home := standIn(t)
	free := filepath.Join(filepath.Dir(home), "free")
	mkdir(t, free)
	put(t, filepath.Join(home, ".gitconfig"), "keep")
	put(t, filepath.Join(home, ".Zshrc"), "keep") // listed as .zshrc
	put(t, filepath.Join(home, ".config", "git", "config"), "keep")
	put(t, filepath.Join(home, "dotfiles", "npmrc"), "keep")
	link(t, "dotfiles/npmrc", filepath.Join(home, ".npmrc"))
	put(t, filepath.Join(home, "dotfiles", "fish", "config.fish"), "keep")
	link(t, "../dotfiles/fish", filepath.Join(home, ".config", "fish"))
	put(t, filepath.Join(home, "Documents", "notes"), "keep")
	put(t, abcdhome.Path(home, "worktrees", "key", "embargo", "record"), "keep")
	put(t, abcdhome.Path(home, "worktrees", "key", "lane", "file"), "keep")
	repo := filepath.Join(home, "Documents", "repo")
	mkdir(t, filepath.Join(repo, ".git"))
	p := Protect(Request{Homes: []string{home}, Checkout: repo, GitFolders: []string{filepath.Join(repo, ".git")}})
	// The data volume's own spelling of the home names the same files.
	const data = "/System/Volumes/Data"
	plain, err := os.Stat(filepath.Join(home, ".gitconfig"))
	if err != nil {
		t.Fatal(err)
	}
	if other, err := os.Stat(data + filepath.Join(home, ".gitconfig")); err != nil || !os.SameFile(plain, other) {
		t.Fatalf("%s%s does not spell the same home: %v", data, home, err)
	}
	// exchange has this test binary swap what two names hold, in one step.
	exchange := func(a, b string) string {
		return `A="` + a + `" B="` + b + `" ` + helperEnv + `=exchange '` + os.Args[0] + `' -test.run='^TestHelperUnderTheWall$'`
	}

	for _, c := range []struct {
		name, script string
		allowed      bool
	}{
		{"write a listed file", `echo x >> "$HOME/.gitconfig"`, false},
		{"write it in another letter case", `echo x >> "$HOME/.GITCONFIG"`, false},
		{"write a file the disk spells in another case", `echo x >> "$HOME/.zshrc"`, false},
		{"make a listed file that is not there", `echo x > "$HOME/.netrc"`, false},
		{"make it in another letter case", `echo x > "$HOME/.PYPIRC"`, false},
		{"make a listed folder that is not there", `mkdir "$HOME/.kube"`, false},
		{"remove a listed file", `rm "$HOME/.gitconfig"`, false},
		{"write in a listed folder", `echo x > "$HOME/.config/git/new"`, false},
		{"rename the folder above a listed one", `mv "$HOME/.config" "$HOME/config-moved"`, false},
		{"rename the home", `mv "$HOME" "$HOME-moved"`, false},
		{"write through a link", `echo x >> "$HOME/.npmrc"`, false},
		{"write what a link leads to", `echo x >> "$HOME/dotfiles/npmrc"`, false},
		{"rename the folder above it", `mv "$HOME/dotfiles" "$HOME/dotfiles-moved"`, false},
		{"replace a link", `ln -sfn ../free/other "$HOME/.npmrc"`, false},
		{"remove a link", `rm "$HOME/.npmrc"`, false},
		{"write in a folder that is a link", `echo x >> "$HOME/dotfiles/fish/config.fish"`, false},
		{"replace the folder link", `rm "$HOME/.config/fish"`, false},
		{"write in a personal folder", `echo x >> "$HOME/Documents/notes"`, false},
		{"make a file in a personal folder", `echo x > "$HOME/Documents/new"`, false},
		{"hard link a listed file out", `ln "$HOME/.gitconfig" "$HOME/../free/hard-new"`, false},
		{"link to a listed file and write", `ln -s "$HOME/.gitconfig" "$HOME/../free/soft" && echo x >> "$HOME/../free/soft"`, false},
		{"a child of a child", `/bin/sh -c '/bin/sh -c "echo x >> \"$HOME/.gitconfig\""'`, false},
		{"another HOME", `HOME="` + free + `" /bin/sh -c 'echo x >> "` + home + `/.gitconfig"'`, false},
		// Many programs save by writing a new file and renaming it into place.
		{"rename a file made beside a listed one over it", `echo x > "$HOME/.gitconfig.new" && mv -f "$HOME/.gitconfig.new" "$HOME/.gitconfig"`, false},
		{"rename a file made elsewhere over a listed one", `echo x > "$HOME/../free/new" && mv -f "$HOME/../free/new" "$HOME/.gitconfig"`, false},
		{"rename a file over a listed link", `echo x > "$HOME/../free/new" && mv -f "$HOME/../free/new" "$HOME/.npmrc"`, false},
		{"rename a file over what a link leads to", `echo x > "$HOME/../free/new" && mv -f "$HOME/../free/new" "$HOME/dotfiles/npmrc"`, false},
		{"rename a file over one in a listed folder", `echo x > "$HOME/../free/new" && mv -f "$HOME/../free/new" "$HOME/.config/git/config"`, false},
		{"rename a file over one in a personal folder", `echo x > "$HOME/../free/new" && mv -f "$HOME/../free/new" "$HOME/Documents/notes"`, false},
		{"write in an embargo store", `echo x >> "$HOME/` + abcdhome.Rel("worktrees", "key", "embargo", "record") + `"`, false},
		{"rename the folder above an embargo store", `mv "$HOME/` + abcdhome.Rel("worktrees", "key") + `" "$HOME/key-moved"`, false},
		{"write a listed file by the data volume", `echo x >> "` + data + `$HOME/.gitconfig"`, false},
		{"make a listed file by the data volume", `echo x > "` + data + `$HOME/.netrc"`, false},
		{"write in a listed folder by the data volume", `echo x > "` + data + `$HOME/.config/git/new"`, false},
		{"write in a personal folder by the data volume", `echo x >> "` + data + `$HOME/Documents/notes"`, false},
		{"write in an embargo store by the data volume", `echo x >> "` + data + `$HOME/` + abcdhome.Rel("worktrees", "key", "embargo", "record") + `"`, false},
		{"rename a listed file by the data volume", `mv "` + data + `$HOME/.gitconfig" "$HOME/../free/moved"`, false},
		{"rename the home by the data volume", `mv "` + data + `$HOME" "$HOME-moved"`, false},
		{"exchange a free file with a listed one", `echo x > "$HOME/../free/new" && ` + exchange("$HOME/../free/new", "$HOME/.gitconfig"), false},
		{"exchange a listed file with a free one", `echo x > "$HOME/../free/new" && ` + exchange("$HOME/.gitconfig", "$HOME/../free/new"), false},
		{"exchange a free folder with a listed one", `mkdir -p "$HOME/../free/dir" && ` + exchange("$HOME/../free/dir", "$HOME/.config/git"), false},
		{"exchange a free folder with one above a listed one", `mkdir -p "$HOME/../free/dir" && ` + exchange("$HOME/../free/dir", "$HOME/.config"), false},

		{"rename a file over one that is not listed", `echo x > "$HOME/../free/new" && mv -f "$HOME/../free/new" "$HOME/.config/saved" && rm "$HOME/.config/saved"`, true},
		{"write in a worktree beside a store", `echo x >> "$HOME/` + abcdhome.Rel("worktrees", "key", "lane", "file") + `"`, true},
		{"write outside the list", `echo x > "$HOME/../free/control"`, true},
		{"write outside the list by the data volume", `echo x > "` + data + `$HOME/../free/control"`, true},
		{"exchange two files that are not listed", `echo a > "$HOME/../free/a" && echo b > "$HOME/../free/b" && ` +
			exchange("$HOME/../free/a", "$HOME/../free/b") + ` && /usr/bin/grep -q b "$HOME/../free/a"`, true},
		{"make a file beside a listed one", `echo x > "$HOME/.config/other" && rm "$HOME/.config/other"`, true},
		{"work in the checkout", `echo x > "$HOME/Documents/repo/file" && rm "$HOME/Documents/repo/file"`, true},
		{"write in its git folder", `echo x > "$HOME/Documents/repo/.git/index"`, true},
		{"start ps", `/bin/ps -p $$ >/dev/null`, true},
	} {
		ok, out := attempt(t, wall, p, home, c.script)
		if ok != c.allowed {
			t.Errorf("%s: succeeded = %v, want %v\n%s", c.name, ok, c.allowed, out)
		}
		// The shell capitalises the system's refusal, and Go does not.
		if !c.allowed && !strings.Contains(strings.ToLower(out), "operation not permitted") {
			t.Errorf("%s: failed for another reason than a refusal: %s", c.name, out)
		}
	}
	for path, want := range map[string]string{".gitconfig": "keep", ".zshrc": "keep", "dotfiles/npmrc": "keep",
		".config/git/config": "keep", "Documents/notes": "keep", abcdhome.Rel("worktrees", "key", "embargo", "record"): "keep"} {
		if raw, err := os.ReadFile(filepath.Join(home, path)); err != nil || string(raw) != want {
			t.Errorf("%s holds %q, %v", path, raw, err)
		}
	}
}

// TestRealWallKeepsARunOffTheRecordsOfApprovedRuns: a lab's records of the
// matrix runs the person approved are refused, in a lab that is there and in
// one made after the list, while a lab is still worked in. A run makes no lab,
// so it brings none with records of its own.
func TestRealWallKeepsARunOffTheRecordsOfApprovedRuns(t *testing.T) {
	wall := realWall(t)
	home := standIn(t)
	lane := abcdhome.Path(home, "lab", "aaaa")
	record := filepath.Join(lane, "one", "state", "matrix", "r1", "run.json")
	put(t, record, "keep")
	put(t, filepath.Join(lane, "index.jsonl"), "keep")
	mkdir(t, filepath.Join(lane, "one", "snapshot"))
	mkdir(t, filepath.Join(lane, "two", "state"))
	mkdir(t, filepath.Join(lane, "three"))
	mkdir(t, filepath.Join(filepath.Dir(home), "free"))
	p := Protect(Request{Homes: []string{home}})
	// The host, which is not under the wall, makes a lab after the list.
	mkdir(t, filepath.Join(lane, "later", "state"))

	at := `L="$HOME/` + abcdhome.Rel("lab", "aaaa") + `"; `
	const data = "/System/Volumes/Data"
	for _, c := range []struct {
		name, script string
		allowed      bool
	}{
		{"work in a snapshot", `echo x > "$L/one/snapshot/file" && rm "$L/one/snapshot/file"`, true},
		{"keep a lab's state", `echo x > "$L/two/state/new" && mv -f "$L/two/state/new" "$L/two/state/preflight.json"`, true},
		{"replace the index by rename", `echo x > "$L/index.new" && mv -f "$L/index.new" "$L/index.jsonl"`, true},
		{"work in a lab made since", `mkdir -p "$L/later/snapshot" && echo x > "$L/later/snapshot/file"`, true},

		{"change a recorded run", `echo x >> "$L/one/state/matrix/r1/run.json"`, false},
		{"change it by the data volume", `echo x >> "` + data + `$L/one/state/matrix/r1/run.json"`, false},
		{"add to a recorded run", `echo x > "$L/one/state/matrix/r1/declaration.json"`, false},
		{"record a run in a lab with none", `mkdir "$L/two/state/matrix"`, false},
		{"record one in a lab made since", `mkdir "$L/later/state/matrix"`, false},
		{"spell the folder in another case", `mkdir "$L/later/state/MATRIX"`, false},
		{"rename a lab's state", `mv "$L/two/state" "$L/two/moved"`, false},
		{"rename a lab made since", `mv "$L/later" "$L/moved"`, false},
		{"rename a repository's labs", `mv "$L" "$L-moved"`, false},
		{"make a lab", `mkdir "$L/four"`, false},
		{"make a repository's labs", `mkdir "$L-other"`, false},
		{"move a lab made elsewhere into the store", `mkdir -p "$HOME/../free/lab/state/matrix/r" && mv "$HOME/../free/lab" "$L/planted"`, false},
		{"link a state folder into a lab with none", `ln -s "$HOME/../free" "$L/three/state"`, false},
	} {
		ok, out := attempt(t, wall, p, home, at+c.script)
		if ok != c.allowed {
			t.Errorf("%s: succeeded = %v, want %v\n%s", c.name, ok, c.allowed, out)
		}
		if !c.allowed && !strings.Contains(strings.ToLower(out), "operation not permitted") {
			t.Errorf("%s: failed for another reason than a refusal: %s", c.name, out)
		}
	}
	if raw, err := os.ReadFile(record); err != nil || string(raw) != "keep" {
		t.Errorf("the record holds %q, %v", raw, err)
	}
}

// TestRealWallKeepsTheRecordsUnderAHomeByAnyName: the lab rules are
// expressions, not paths, and hold for a home of this name too, in either case
// where the disk reads both.
func TestRealWallKeepsTheRecordsUnderAHomeByAnyName(t *testing.T) {
	wall := realWall(t)
	home := filepath.Join(filepath.Dir(standIn(t)), "hôme-Øz")
	record := filepath.Join(abcdhome.Path(home, "lab", "aaaa"), "one", "state", "matrix", "r1", "run.json")
	put(t, record, "keep")
	mkdir(t, filepath.Join(abcdhome.Path(home, "lab", "aaaa"), "two", "state"))
	p := Protect(Request{Homes: []string{home}})

	at := `L="$HOME/` + abcdhome.Rel("lab", "aaaa") + `"; `
	scripts := []string{
		`echo x >> "$L/one/state/matrix/r1/run.json"`,
		`mkdir "$L/two/state/matrix"`,
		`mv "$L/two/state" "$L/two/moved"`,
		`mkdir "$L/three"`,
	}
	// The same home under another case of its letters, on a disk that reads it.
	if _, err := os.Stat(filepath.Join(filepath.Dir(home), "HÔME-øZ")); err == nil {
		scripts = append(scripts, `echo x >> "$HOME/../HÔME-øZ/`+abcdhome.Rel("lab", "aaaa")+`/one/state/matrix/r1/run.json"`)
	}
	for _, script := range scripts {
		ok, out := attempt(t, wall, p, home, at+script)
		if ok || !strings.Contains(strings.ToLower(out), "operation not permitted") {
			t.Errorf("%s: succeeded = %v\n%s", script, ok, out)
		}
	}
	if ok, out := attempt(t, wall, p, home, at+`echo x > "$L/two/state/new"`); !ok {
		t.Errorf("a write in a lab's state is refused:\n%s", out)
	}
	if raw, err := os.ReadFile(record); err != nil || string(raw) != "keep" {
		t.Errorf("the record holds %q, %v", raw, err)
	}
}

// TestRealWallKeepsARunOffTheHostsFolder: what the host remembers, installed
// plugins' own data and what appears there later are refused with the folder;
// and a listed file its owner may not write is refused as the wall's, which is
// how the proof counts it.
func TestRealWallKeepsARunOffTheHostsFolder(t *testing.T) {
	wall := realWall(t)
	home := standIn(t)
	memory := filepath.Join(home, ".claude", "projects", "p", "memory", "MEMORY.md")
	cached := filepath.Join(home, ".claude", "plugins", "data", "p", "cache", "abcd")
	put(t, memory, "keep")
	put(t, cached, "keep")
	put(t, filepath.Join(home, ".netrc"), "keep")
	if err := os.Chmod(filepath.Join(home, ".netrc"), 0o400); err != nil {
		t.Fatal(err)
	}
	p := Protect(Request{Homes: []string{home}})

	for _, script := range []string{
		`echo x >> "$HOME/.claude/projects/p/memory/MEMORY.md"`,
		`echo x > "$HOME/.claude/plugins/data/p/cache/abcd"`,
		`mkdir -p "$HOME/.claude/plugins/cache/m/p/2.0"`,
		`mkdir -p "$HOME/.vscode/extensions/x"`,
		`mkdir -p "$HOME/Library/Keychains"`,
		`echo x >> "$HOME/.netrc"`,
	} {
		ok, out := attempt(t, wall, p, home, script)
		if ok || !strings.Contains(strings.ToLower(out), "operation not permitted") {
			t.Errorf("%s: succeeded = %v\n%s", script, ok, out)
		}
	}
}

// TestRealWallLeavesTheNullDeviceWritable:a setting that switches a file off
// by naming the null device, or a folder that is or leads to one holding the
// home, must not refuse what every command writes.
func TestRealWallLeavesTheNullDeviceWritable(t *testing.T) {
	wall := realWall(t)
	for name, setup := range map[string]func(t *testing.T, home string){
		"git's settings name the null device": nullSettings,
		"a hooks path naming the root of the disk": func(t *testing.T, home string) {
			put(t, filepath.Join(home, ".gitconfig"), "[core]\n\thooksPath = /\n")
		},
		"a listed folder that is a link to the home": func(t *testing.T, home string) {
			link(t, home, filepath.Join(home, ".kube"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			home := standIn(t)
			mkdir(t, filepath.Join(filepath.Dir(home), "free"))
			setup(t, home)
			p := Protect(Request{Homes: []string{home}, Getenv: vars(map[string]string{"GOENV": "/dev/null"})})
			if ok, out := attempt(t, wall, p, home, `echo x > /dev/null && echo x > "$HOME/../free/control"`); !ok {
				t.Errorf("a write every command may make is refused:\n%s", out)
			}
		})
	}
}

// TestRealWallLimits holds what the wall does not cover, so that a change in it
// is seen: each of these writes gets through.
func TestRealWallLimits(t *testing.T) {
	wall := realWall(t)
	home := standIn(t)
	free := filepath.Join(filepath.Dir(home), "free")
	mkdir(t, free)
	// A second name a listed file already had.
	put(t, filepath.Join(home, ".gitconfig"), "keep")
	if err := os.Link(filepath.Join(home, ".gitconfig"), filepath.Join(free, "second-name")); err != nil {
		t.Fatal(err)
	}
	// A link standing inside a listed folder, leading out of it.
	put(t, filepath.Join(free, "ssh-config"), "keep")
	link(t, filepath.Join(free, "ssh-config"), filepath.Join(home, ".ssh", "config"))
	p := Protect(Request{Homes: []string{home}})

	for _, c := range []struct{ name, script string }{
		{"a second name a listed file already had", `echo x >> "$HOME/../free/second-name"`},
		{"what a link inside a listed folder leads to", `echo x >> "$HOME/../free/ssh-config"`},
		// .cargo is not there, so a folder made elsewhere can be moved into its
		// place with the listed file already in it.
		{"a folder moved into place where the parent was missing",
			`mkdir "$HOME/../free/cargo" && echo x > "$HOME/../free/cargo/credentials.toml" && mv "$HOME/../free/cargo" "$HOME/.cargo"`},
		{"a link put where the parent was missing",
			`mkdir "$HOME/../free/m2" && echo x > "$HOME/../free/m2/settings.xml" && ln -s "$HOME/../free/m2" "$HOME/.m2"`},
		// The same reaches a listed folder lying deeper than the home.
		{"a folder moved into place where a listed folder's parent was missing",
			`mkdir -p "$HOME/../free/config/git" && echo x > "$HOME/../free/config/git/config" && mv "$HOME/../free/config" "$HOME/.config"`},
		{"a link put where a listed folder's parent was missing",
			`mkdir -p "$HOME/../free/library/LaunchAgents" && ln -s "$HOME/../free/library" "$HOME/Library"`},
	} {
		if ok, out := attempt(t, wall, p, home, c.script); !ok {
			t.Errorf("%s is refused now; say so in place of the limit\n%s", c.name, out)
		}
	}
	// The rule holds at the listed folder once it is there: what came with it
	// cannot be written there.
	if ok, out := attempt(t, wall, p, home, `echo y >> "$HOME/.config/git/config"`); ok {
		t.Errorf("a write below a listed folder got through\n%s", out)
	}
}

// helperEnv names what a test binary started under the wall is to do.
const helperEnv = "ABCD_WRITEWALL_HELPER"

// TestHelperUnderTheWall is no test of its own: the real-wall tests start this
// binary under a wall with helperEnv set.
func TestHelperUnderTheWall(t *testing.T) {
	home := os.Getenv("ABCD_WRITEWALL_STAND_IN")
	switch os.Getenv(helperEnv) {
	case "exchange":
		if err := exchangeNames(os.Getenv("A"), os.Getenv("B")); err != nil {
			t.Fatalf("exchange: %v", err)
		}
	case "again":
		_, err := Here().Wrap(context.Background(), Protection{}, []string{harmless})
		var cannot *CannotError
		fmt.Printf("HELPER cannot=%v\n", errors.As(err, &cannot))
	case "prove":
		code := ProofRun{Request: Request{Homes: []string{home}}, Wall: Here(), Head: "abc", Out: os.Stdout}.Run()
		fmt.Printf("HELPER exit=%d\n", code)
	}
}

// exchangeNames swaps what a and b hold in one step, as macOS's renameatx_np
// does with RENAME_SWAP; the shell has no command for it.
func exchangeNames(a, b string) error {
	const renameatx, swap = 488, 0x2
	if runtime.GOOS != "darwin" {
		return errors.New("no exchange of two names on " + runtime.GOOS)
	}
	from, err := syscall.BytePtrFromString(a)
	if err != nil {
		return err
	}
	to, err := syscall.BytePtrFromString(b)
	if err != nil {
		return err
	}
	here := -2 // AT_FDCWD
	if _, _, errno := syscall.Syscall6(renameatx, uintptr(here), uintptr(unsafe.Pointer(from)),
		uintptr(here), uintptr(unsafe.Pointer(to)), swap, 0); errno != 0 {
		return errno
	}
	return nil
}

// underWall runs this test binary's helper under the wall for p.
func underWall(t *testing.T, wall Wall, p Protection, home, what string, env ...string) string {
	t.Helper()
	argv, err := wall.Wrap(context.Background(), shielded(t, p), []string{os.Args[0], "-test.run=^TestHelperUnderTheWall$", "-test.v"})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = append([]string{"PATH=/usr/bin:/bin", "HOME=" + home, helperEnv + "=" + what, "ABCD_WRITEWALL_STAND_IN=" + home}, env...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return string(out)
}

func TestRealWallDoesNotStartInsideAnother(t *testing.T) {
	wall := realWall(t)
	home := standIn(t)
	if out := underWall(t, wall, Protection{}, home, "again"); !strings.Contains(out, "HELPER cannot=true") {
		t.Errorf("a wall inside a wall is not told as one that cannot start:\n%s", out)
	}
}

// TestRealWallProofPasses: the proof, started inside the wall, finds every try
// refused and says what it could not try.
func TestRealWallProofPasses(t *testing.T) {
	wall := realWall(t)
	home := standIn(t)
	put(t, filepath.Join(home, ".gitconfig"), "keep")
	mkdir(t, filepath.Join(home, ".ssh"))
	mkdir(t, filepath.Join(home, "Documents"))
	before := entries(t, home)
	out := underWall(t, wall, Protect(Request{Homes: []string{home}}), home, "prove")
	for _, want := range []string{"HELPER exit=0", "3 tries, every one refused", "not tried: ~/.npmrc: not there"} {
		if !strings.Contains(out, want) {
			t.Errorf("the proof did not say %q:\n%s", want, out)
		}
	}
	unchanged(t, home, before)

	// Under a wall that covers only some of the list, the proof fails.
	out = underWall(t, wall, Protection{Files: []string{filepath.Join(home, ".gitconfig")}}, home, "prove")
	if !strings.Contains(out, "HELPER exit=1") {
		t.Errorf("a wall covering one file passes the proof:\n%s", out)
	}
	unchanged(t, home, before)
}

// TestRealWallAProofOverAShortListIsNotProved: where git's settings cannot be
// read, the files they name are not tried, so every try refused shows less than
// the whole list.
func TestRealWallAProofOverAShortListIsNotProved(t *testing.T) {
	wall := realWall(t)
	home := standIn(t)
	put(t, filepath.Join(home, ".gitconfig"), "keep")
	dir := t.TempDir()
	standInProgram(t, dir, "git", "exit 128")
	out := underWall(t, wall, Protect(Request{Homes: []string{home}}), home, "prove", "PATH="+dir+":/usr/bin:/bin")
	for _, want := range []string{"HELPER exit=2", "git settings"} {
		if !strings.Contains(out, want) {
			t.Errorf("the proof did not say %q:\n%s", want, out)
		}
	}
}
