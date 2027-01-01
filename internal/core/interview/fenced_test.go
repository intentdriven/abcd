package interview

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	fencing "github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// fencedMachine is routedToClaude on a machine that asked for the fence.
const fencedMachine = `{"roles":{"reflection-composer":{"runner":"claude"}},"runner":{"claude":{},"sandbox":{"off":false}}}`

// plainFence stands in for the fence: it keeps each policy and hands the
// command back as it was.
type plainFence struct{ policies []fencing.Policy }

func (f *plainFence) Check(context.Context, fencing.Admit, fencing.Policy) (fencing.Evidence, error) {
	return fencing.Evidence{}, nil
}

func (f *plainFence) Wrap(p fencing.Policy, argv, env []string) (fencing.Command, error) {
	f.policies = append(f.policies, p)
	// A fenced launch is given the walled list alone, so the stand-in harness
	// is told where its replies are here.
	env = append(env, stubScriptEnv+"="+os.Getenv(stubScriptEnv))
	return fencing.Command{Argv: argv, Env: env, Up: func() bool { return true }}, nil
}

func (f *plainFence) Refusals(_, _ []byte) []fencing.Refusal { return nil }

func resolved(t *testing.T, dir string) string {
	t.Helper()
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

// standAccount stands a home of the test's in for the account's own.
func standAccount(t *testing.T) string {
	t.Helper()
	home := resolved(t, t.TempDir())
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil }))
	t.Setenv("CODEX_HOME", "")
	return home
}

// TestAFencedTurnLiesInItsLaunchsOwnFolder: its brief and receipt are in turn/
// of a folder of checks, the launch may write that and not the local tier, and
// both are kept in the local tier afterwards.
func TestAFencedTurnLiesInItsLaunchsOwnFolder(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("abcd derives a fence's policy for macOS alone")
	}
	stubOnPath(t, stubAsk("Product Q1", "Is that answer complete?"), stubDone)
	r := newWrittenRun(t, fencedMachine)
	r.w.Repo = resolved(t, r.repo)
	home := standAccount(t)
	stand := &plainFence{}
	r.w.Config = r.w.Config.WithFence(stand, fencing.Evidence{})
	if _, err := r.w.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(stand.policies) != 2 {
		t.Fatalf("%d turns were wrapped, want 2", len(stand.policies))
	}
	checks := abcdhome.Path(home, "fence", "checks")
	for _, p := range stand.policies {
		i := slices.IndexFunc(p.Write, func(w string) bool { return filepath.Base(w) == "turn" })
		if i < 0 || filepath.Dir(filepath.Dir(p.Write[i])) != checks {
			t.Fatalf("the turn's folder is not turn/ of a folder of checks: %q", p.Write)
		}
		for _, w := range p.Write {
			if strings.HasPrefix(w, r.w.Repo+string(filepath.Separator)) {
				t.Errorf("the launch may write %s in the checkout", w)
			}
		}
		if _, err := os.Lstat(filepath.Dir(p.Write[i])); !os.IsNotExist(err) {
			t.Errorf("the turn's folder is left behind: %v", err)
		}
	}
	for _, n := range []string{"turn-1.brief.md", "turn-1.receipt.json", "turn-2.brief.md", "turn-2.receipt.json"} {
		found, err := filepath.Glob(filepath.Join(r.w.Repo, filepath.FromSlash(TurnsRel), "*", n))
		if err != nil || len(found) != 1 {
			t.Errorf("%s is not kept in the local tier: %q %v", n, found, err)
		}
	}
}

// TestAFencedTurnsFilesAreBelievedOnlyAsPlainFiles: a turn/ replaced by a
// link, and a receipt that is a link, has a second hard link or is no plain
// file, are read from nowhere.
func TestAFencedTurnsFilesAreBelievedOnlyAsPlainFiles(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.WriteFile(outside, []byte(stubDone), 0o600); err != nil {
		t.Fatal(err)
	}
	const name = "turn-1.receipt.json"
	for what, change := range map[string]func(at *fencedTurn) error{
		"a link":   func(at *fencedTurn) error { return os.Symlink(outside, filepath.Join(at.dir, name)) },
		"a folder": func(at *fencedTurn) error { return os.Mkdir(filepath.Join(at.dir, name), 0o700) },
		"a second hard link": func(at *fencedTurn) error {
			if err := os.WriteFile(filepath.Join(at.dir, name), []byte(stubDone), 0o600); err != nil {
				return err
			}
			return os.Link(filepath.Join(at.dir, name), filepath.Join(at.folder, "second"))
		},
		"turn/ replaced by a link": func(at *fencedTurn) error {
			elsewhere := filepath.Join(at.folder, "other")
			if err := os.Rename(at.dir, elsewhere); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(elsewhere, name), []byte(stubDone), 0o600); err != nil {
				return err
			}
			return os.Symlink(elsewhere, at.dir)
		},
		"a second name given after the look": func(at *fencedTurn) error {
			receiptLooked = func() {
				_ = os.Link(filepath.Join(at.dir, name), filepath.Join(at.folder, "second"))
			}
			return os.WriteFile(filepath.Join(at.dir, name), []byte(stubDone), 0o600)
		},
		"a plain file": func(at *fencedTurn) error {
			return os.WriteFile(filepath.Join(at.dir, name), []byte(stubDone), 0o600)
		},
	} {
		t.Run(what, func(t *testing.T) {
			standAccount(t)
			was := receiptLooked
			t.Cleanup(func() { receiptLooked = was })
			at, err := newFencedTurn("run")
			if err != nil {
				t.Fatal(err)
			}
			defer at.remove()
			keep, err := os.OpenRoot(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer keep.Close()
			if err := change(at); err != nil {
				t.Fatal(err)
			}
			err = at.keep(name, keep)
			_, kept := keep.Lstat(name)
			if what == "a plain file" {
				if err != nil || kept != nil {
					t.Errorf("a plain receipt: %v, kept %v", err, kept)
				}
				return
			}
			if err == nil || kept == nil {
				t.Errorf("it was believed: %v, kept %v", err, kept)
			}
		})
	}
}

// TestAPrivateListWithASecondNameRefusesAFencedInterview, naming it.
func TestAPrivateListWithASecondNameRefusesAFencedInterview(t *testing.T) {
	r := newWrittenRun(t, fencedMachine)
	list := filepath.Join(r.repo, filepath.FromSlash(privateNames))
	if err := os.WriteFile(list, []byte("a name\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := refuseLinkedPrivateNames(r.repo); err != nil {
		t.Fatalf("a list with one name: %v", err)
	}
	if err := os.Link(list, filepath.Join(r.repo, "second")); err != nil {
		t.Fatal(err)
	}
	stand := &plainFence{}
	r.w.Config = r.w.Config.WithFence(stand, fencing.Evidence{})
	_, err := r.w.Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "private-names.txt") || !strings.Contains(err.Error(), "second hard link") || len(stand.policies) != 0 {
		t.Errorf("the interview: %v, %d launches", err, len(stand.policies))
	}
}
