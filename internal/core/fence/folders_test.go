package fence

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

func mode(t *testing.T, p string) os.FileMode {
	t.Helper()
	fi, err := os.Lstat(p)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Mode()
}

func owner(t *testing.T, dir string) (o struct {
	Run     string    `json:"run"`
	PID     int       `json:"pid"`
	Started time.Time `json:"started"`
}) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "owner"))
	if err == nil {
		err = json.Unmarshal(raw, &o)
	}
	if err != nil {
		t.Fatal(err)
	}
	return o
}

// TestEachWrapsFoldersAreNewAndItsOwn: a folder is made under a random name,
// for this account alone, never over one that is there, and says whose it is.
func TestEachWrapsFoldersAreNewAndItsOwn(t *testing.T) {
	home := t.TempDir()
	fences := abcdhome.Path(home, "fence")

	temp, err := NewTempFolder(home, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	wrap := filepath.Dir(temp)
	if filepath.Dir(wrap) != filepath.Join(fences, "t") || len(filepath.Base(wrap)) != 8 || filepath.Base(temp) != "t" {
		t.Errorf("the temporary folder is %s", temp)
	}
	check, err := NewCheckFolder(home, "")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(check) != filepath.Join(fences, "checks") {
		t.Errorf("the check folder is %s", check)
	}
	for _, d := range []string{wrap, temp, filepath.Join(wrap, "s"), check} {
		if m := mode(t, d); !m.IsDir() || m.Perm() != 0o700 {
			t.Errorf("%s has mode %v", d, m)
		}
	}
	for d, run := range map[string]string{wrap: "run-1", check: ""} {
		o := owner(t, d)
		if o.Run != run || o.PID != os.Getpid() || !o.Started.Equal(started) {
			t.Errorf("%s says it is owned by %+v", d, o)
		}
	}

	was := drawName
	t.Cleanup(func() { drawName = was })
	names := []string{filepath.Base(wrap), filepath.Base(wrap), "freshone"}
	drawName = func(int) string { n := names[0]; names = names[1:]; return n }
	before := owner(t, wrap)
	again, err := NewTempFolder(home, "run-2")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(filepath.Dir(again)) != "freshone" || owner(t, wrap) != before {
		t.Errorf("a taken name gave %s", again)
	}
}

// TestAFolderBehindALinkIsNotMadeInto: the fence's folder is reached through no
// link.
func TestAFolderBehindALinkIsNotMadeInto(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), abcdhome.Path(home, "fence")); err != nil {
		t.Fatal(err)
	}
	if _, err := NewTempFolder(home, ""); err == nil {
		t.Error("a folder was made behind a link")
	}
	if _, err := NewCheckFolder(home, ""); err == nil {
		t.Error("a folder was made behind a link")
	}
}

// TestALinkInADeniedFolderThatLeadsWhereTheLaunchWritesRefuses.
func TestALinkInADeniedFolderThatLeadsWhereTheLaunchWritesRefuses(t *testing.T) {
	top, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	at := func(n string) string { return filepath.Join(top, n) }
	for _, d := range []string{"w/held/sub", "w/open", "w/kept", "outside"} {
		if err := os.MkdirAll(at(d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	p := Policy{Write: []string{at("w")}, WriteDeny: []string{at("w/held"), at("w/kept"), at("w/absent")}}
	if err := LinksOut(p); err != nil {
		t.Fatalf("no link: %v", err)
	}
	for name, c := range map[string]struct {
		target  string
		refused bool
	}{
		"to a folder the launch may write":    {at("w/open"), true},
		"to a place not yet there":            {at("w/open/later/on"), true},
		"by a relative path":                  {"../../open", true},
		"outside every writable folder":       {at("outside"), false},
		"into another denied folder":          {at("w/kept"), false},
		"to nothing outside what is writable": {at("outside/later"), false},
	} {
		link := at("w/held/sub/x")
		if err := os.Symlink(c.target, link); err != nil {
			t.Fatal(err)
		}
		err := LinksOut(p)
		if (err != nil) != c.refused {
			t.Errorf("a link %s: %v", name, err)
		}
		if err := os.Remove(link); err != nil {
			t.Fatal(err)
		}
	}
}
