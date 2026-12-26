package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A recursive delete of the home named by the folder's own path is the delete
// `~` names, and is refused by the same entry. Every line here is judged as
// text and none is run; the home is an invented folder of the test's own.

const rootOrHomeEntryID = "rm-rf-root-or-home"

// inventedHome is an existing home folder two levels below a folder of the
// test's own, so the folder that holds it is the test's own as well.
func inventedHome(t *testing.T) (users, home string) {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	users = filepath.Join(base, "users")
	home = filepath.Join(users, "anna-example")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	return users, home
}

// homeLines checks each line, with HOME, USERS and SWAPPED filled in.
func homeLines(t *testing.T, reg Registry, users, home string, refused bool, lines []string) {
	t.Helper()
	r := strings.NewReplacer("SWAPPED", users+"/ANNA-Example", "USERS", users, "HOME_", home)
	for _, line := range lines {
		cmd := r.Replace(line)
		d, err := reg.Check(cmd)
		if err != nil {
			t.Errorf("Check(%q): %v", cmd, err)
			continue
		}
		hit := d.Verdict == VerdictBlock && containsString(d.Matches, rootOrHomeEntryID)
		if refused && !hit {
			t.Errorf("%q: %q via %q (matches %v), want a block that matches %s", line, d.Verdict, d.EntryID, d.Matches, rootOrHomeEntryID)
		}
		if !refused && containsString(d.Matches, rootOrHomeEntryID) {
			t.Errorf("%q: %q via %q (matches %v), want %s not to match", line, d.Verdict, d.EntryID, d.Matches, rootOrHomeEntryID)
		}
	}
}

func TestRecursiveDeleteOfTheHomeByItsOwnPathIsRefused(t *testing.T) {
	users, home := inventedHome(t)
	session := t.TempDir()
	reg := Defaults().ReadingFrom(NewFiles(session))
	homeLines(t, reg, users, home, true, []string{
		"rm -rf HOME_",
		"rm -rf HOME_/",
		"rm -rf HOME_/*",
		"rm -rf HOME_/*/",
		"rm -rf HOME_/.*",
		"rm -rf HOME_/.*/",
		"rm -rf HOME_/**",
		"rm -rf 'HOME_'",
		`rm -rf "HOME_"/*`,
		"rm -r HOME_",
		"rm --recursive HOME_",
		"rm -rf HOME_ /scratch/build",
		"sudo rm -rf HOME_",
		"bash -c 'rm -rf HOME_'",
		"rm -rf USERS//anna-example",
		"rm -rf /HOME_//",
		"rm -rf HOME_/scratch/..",
		"rm -rf USERS/other/../anna-example",
		"rm -rf USERS",
		"rm -rf USERS/",
		"rm -rf USERS/*",
		"rm -rf USERS/anna-*",
		"rm -rf USERS/anna-exampl?/.*",
		"D=HOME_; rm -rf \"$D\"",
		"D=HOME_; rm -rf $D/*",
		"D=USERS; rm -rf \"$D/anna-example\"",
	})
	// From a repository inside the home, the dot files are the home's too.
	repo := filepath.Join(home, "projects", "site")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	homeLines(t, Defaults().ReadingFrom(NewFiles(repo)), users, home, true, []string{
		"rm -rf HOME_/.*",
		"rm -rf HOME_",
	})
	homeLines(t, reg, users, home, false, []string{
		"rm -rf HOME_/scratch/build",
		"rm -rf HOME_/.cache/x",
		"rm -rf HOME_/scratch/*",
		"rm -rf USERS/anna-example2",
		"rm -rf USERS/anna-example2/*",
		"rm -rf USERS/bert-*",
		"rm -rf USERS/*/build",
		"rm -f HOME_",
		"ls HOME_",
	})
}

// A registry as Load returns it, which `guard check` judges with, reads the
// home by its path before a front door names the folder the line runs in.
func TestARegistryAsLoadedReadsTheHomeByItsPath(t *testing.T) {
	users, home := inventedHome(t)
	reg, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	homeLines(t, reg, users, home, true, []string{"rm -rf HOME_", "rm -rf HOME_/*"})
}

func TestTheHomeIsComparedAsGivenAndWhereItLeads(t *testing.T) {
	users, home := inventedHome(t)
	link := filepath.Join(filepath.Dir(users), "link-home")
	if err := os.Symlink(home, link); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", link)
	reg := Defaults().ReadingFrom(NewFiles(t.TempDir()))
	homeLines(t, reg, users, home, true, []string{"rm -rf HOME_", "rm -rf HOME_/*"})
	homeLines(t, reg, users, link, true, []string{"rm -rf HOME_", "rm -rf HOME_/*"})
}

func TestTheHomeByItsPathInAWalledStageIsEitherHome(t *testing.T) {
	users, home := inventedHome(t)
	stage := filepath.Join(filepath.Dir(users), "stages", "lane-home")
	files := NewFiles(t.TempDir()).WithStage(stage, nil, nil)
	reg := Defaults().ReadingFrom(files)
	homeLines(t, reg, users, home, true, []string{"rm -rf HOME_"})
	homeLines(t, reg, users, stage, true, []string{"rm -rf HOME_"})
}

func TestTheHomeByItsPathFoldsAsTheFileSystemDoes(t *testing.T) {
	users, home := inventedHome(t)
	folding := approveFoldsCase
	t.Cleanup(func() { approveFoldsCase = folding })
	for _, fold := range []bool{true, false} {
		approveFoldsCase = func() bool { return fold }
		reg := Defaults().ReadingFrom(NewFiles(t.TempDir()))
		homeLines(t, reg, users, home, fold, []string{"rm -rf SWAPPED", "rm -rf SWAPPED/*"})
	}
}

// With no home, or one the line cannot place, a path is read as it was.
func TestAnEmptyOrRelativeHomeNamesNoPath(t *testing.T) {
	users, home := inventedHome(t)
	for _, value := range []string{"", "anna-example", "users/anna-example"} {
		t.Setenv("HOME", value)
		reg := Defaults().ReadingFrom(NewFiles(t.TempDir()))
		homeLines(t, reg, users, home, false, []string{"rm -rf HOME_", "rm -rf HOME_/*", "rm -rf USERS", "rm -rf anna-example"})
	}
}
