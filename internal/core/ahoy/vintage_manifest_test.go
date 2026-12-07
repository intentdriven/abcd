package ahoy

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/vintage"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// TestOneRootGivesOneStalenessAnswer is iss-2611251806207803: one plugin root
// and its binary gave three answers about its own staleness, by the plugin
// data folder the environment named, because the reference was the download
// record in that folder. The root is now judged against the version its own
// manifest names, whichever folder the environment names, and the download
// record is never the reference while the manifest answers.
func TestOneRootGivesOneStalenessAnswer(t *testing.T) {
	_, root := setupHermetic(t)
	if err := os.MkdirAll(filepath.Join(root, ".claude-plugin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".claude-plugin", "plugin.json"),
		[]byte(`{"name": "abcd", "version": "0.17.1"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	// A marketplace install's data folder whose download record names an
	// older release, and an install loaded by path whose folder has none.
	market, byPath := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(market, "cache"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(market, "cache", "binary-meta"), []byte("release_tag=v0.16.0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	restore := SetCurrentVintageForTest(func() vintage.Current { return vintage.Current{Revision: "v0.17.1", Known: true} })
	defer restore()
	prev := core.Version
	core.Version = "v0.17.1"
	defer func() { core.Version = prev }()

	cwd := t.TempDir()
	var answers []string
	for _, data := range []string{"", market, byPath} {
		t.Setenv("CLAUDE_PLUGIN_DATA", data)
		v := Vintage(cwd)
		answers = append(answers, v.Staleness())
		if v.Report.Outcome != vintage.Fresh || v.Source != "plugin manifest" {
			t.Errorf("data folder %q: outcome %q source %q, want fresh against the plugin manifest", data, v.Report.Outcome, v.Source)
		}
	}
	for _, a := range answers[1:] {
		if a != answers[0] {
			t.Fatalf("one root gave different answers: %q", answers)
		}
	}
	if strings.Contains(answers[0], "pin") {
		t.Errorf("staleness = %q: the manifest's version is no pin", answers[0])
	}

	// With no manifest, the root's own download record answers, called what
	// it is; the environment's folder still does not.
	if err := os.Remove(filepath.Join(root, ".claude-plugin", "plugin.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".binary-meta"), []byte("release_tag=v0.17.1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_PLUGIN_DATA", market)
	v := Vintage(cwd)
	if v.Source != "download record" || v.Report.Outcome != vintage.Fresh {
		t.Fatalf("no manifest: source %q outcome %q, want fresh against the download record", v.Source, v.Report.Outcome)
	}
}

// TestAnUnlinkedExecutableIsStillTheOneThatStarted: on Linux, once an update
// has unlinked the file that started the process, os.Executable names it with
// " (deleted)" appended; the copies still know it as the binary that started.
func TestAnUnlinkedExecutableIsStillTheOneThatStarted(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("only Linux names an unlinked binary so; copies tests the trim itself")
	}
	if startExecutable.path == "" || startExecutable.info == nil {
		t.Skip("this process's own binary could not be read")
	}
	saved := osExecutable
	t.Cleanup(func() { osExecutable = saved })
	osExecutable = func() (string, error) { return startExecutable.path + " (deleted)", nil }
	src := copySources(context.Background(), t.TempDir())
	if src.Executable != startExecutable.path || src.ExecutableInfo == nil {
		t.Fatalf("executable = %q, identity kept = %v; want %q and its identity", src.Executable, src.ExecutableInfo != nil, startExecutable.path)
	}
}

// TestHostGuardsDropTheAccountHomeOnly: the account's home, as the account
// database names it, is dropped from the host's guards even as the working
// folder; a HOME planted in the environment strips nothing.
func TestHostGuardsDropTheAccountHomeOnly(t *testing.T) {
	home, planted := t.TempDir(), t.TempDir()
	restore := gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil })
	defer restore()
	t.Setenv("HOME", planted)
	if g := HostGuards(home); len(g) != 0 {
		t.Fatalf("guards from the account home = %q, want none", g)
	}
	if g := HostGuards(planted); len(g) != 1 || g[0] != planted {
		t.Fatalf("guards from a planted HOME = %q, want it kept", g)
	}
}

// TestHostGuardsKeepARootLevelHome: an account whose home is the root sets
// nothing aside; "/" stays a guard.
func TestHostGuardsKeepARootLevelHome(t *testing.T) {
	restore := gitutil.SwapAccountHomeForTest(func() (string, error) { return "/", nil })
	defer restore()
	if g := HostGuards("/"); len(g) == 0 || g[0] != "/" {
		t.Fatalf("guards = %q, want / kept", g)
	}
}

// TestHostGuardsKeepAHomeThatIsTheRootByALink: a home that is a link to the
// root is the root, and "/" stays a guard.
func TestHostGuardsKeepAHomeThatIsTheRootByALink(t *testing.T) {
	link := filepath.Join(t.TempDir(), "home")
	if err := os.Symlink("/", link); err != nil {
		t.Fatal(err)
	}
	defer gitutil.SwapAccountHomeForTest(func() (string, error) { return link, nil })()
	if g := HostGuards("/"); len(g) == 0 || g[0] != "/" {
		t.Fatalf("guards = %q, want / kept", g)
	}
}
