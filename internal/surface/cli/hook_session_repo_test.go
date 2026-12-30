package cli

// The repository in a session's title (iss-2612300933133935): the title abcd
// sets opens with the name of the repository's main checkout folder.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/gittest"
)

// titleRepo is a repository with one commit whose folder is called name.
func titleRepo(t *testing.T, name string) *gittest.Repo {
	t.Helper()
	made := gittest.NewRepo(t)
	dir := filepath.Join(t.TempDir(), name)
	if err := os.Rename(made.Root(), dir); err != nil {
		t.Fatal(err)
	}
	r := gittest.OpenRepo(t, dir)
	r.Commit("seed")
	return r
}

// versioned makes every title carry suffix until the test ends, or the next
// call.
func versioned(t *testing.T, suffix string) {
	t.Helper()
	prev := sessionTitleSuffix
	sessionTitleSuffix = func(context.Context, string) string { return suffix }
	t.Cleanup(func() { sessionTitleSuffix = prev })
}

// promptTitle is the title the prompt of sid, working in cwd and carrying
// title, is given; "" for none.
func promptTitle(t *testing.T, sid, cwd, title string) string {
	t.Helper()
	out, _ := runHook(t, promptJSON(t, sid, cwd, "paint a landscape", title), "hook", "prompt-router")
	if !strings.Contains(out, "sessionTitle") {
		return ""
	}
	return decodeTitled(t, out).HookSpecificOutput.SessionTitle
}

// startNamed runs a new session's start hook under host in cwd and returns the
// title its first prompt is given.
func startNamed(t *testing.T, f *nameFixture, host int, sid, cwd string) string {
	t.Helper()
	f.launch(host)
	runSessionStart(startJSON(t, sid, cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	return promptTitle(t, sid, cwd, "")
}

// alive keeps host in the fixture's process table beside the current one.
func (f *nameFixture) alive(host int) {
	f.procs = append(f.procs, machineload.Proc{PID: host, PPID: 1, Name: "claude", Age: time.Hour})
}

func TestTheTitleNamesTheRepositorysMainCheckout(t *testing.T) {
	repo := titleRepo(t, "alpha")
	sub := filepath.Join(repo.Root(), "docs")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	lane := filepath.Join(t.TempDir(), "lane-seven")
	repo.Git("worktree", "add", "-q", lane)
	for name, c := range map[string]struct{ cwd, want string }{
		"the main checkout":      {repo.Root(), "alpha: Alice (v9.9.9)"},
		"a folder inside it":     {sub, "alpha: Alice (v9.9.9)"},
		"a linked worktree":      {lane, "alpha: Alice (v9.9.9)"},
		"outside any repository": {t.TempDir(), "Alice (v9.9.9)"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newNameFixture(t)
			versioned(t, " (v9.9.9)")
			if got := startNamed(t, f, 1000, "s1", c.cwd); got != c.want {
				t.Fatalf("the first prompt set %q, want %q", got, c.want)
			}
			if got := sessionname.NameOf(f.machine(), "s1"); got != "Alice" {
				t.Fatalf("the register holds %q, want the bare name Alice", got)
			}
			if got := promptTitle(t, "s1", c.cwd, c.want); got != "" {
				t.Fatalf("a later prompt carrying abcd's title set %q", got)
			}
		})
	}
}

func TestATitleWithoutTheRepositoryIsBroughtUpToDate(t *testing.T) {
	repo := titleRepo(t, "alpha")
	for name, old := range map[string]string{
		"the running version": "Alice (v9.9.9)",
		"an earlier version":  "Alice (v0.19.3)",
	} {
		t.Run(name, func(t *testing.T) {
			f := newNameFixture(t)
			versioned(t, " (v9.9.9)")
			startNamed(t, f, 1000, "s1", repo.Root())
			out, _ := runHook(t, promptJSON(t, "s1", repo.Root(), "paint a landscape", old), "hook", "prompt-router")
			if got := decodeTitled(t, out).HookSpecificOutput.SessionTitle; got != "alpha: Alice (v9.9.9)" {
				t.Fatalf("on the title %q the prompt set %q", old, got)
			}
			if strings.Contains(out, "abcd session name:") {
				t.Fatalf("bringing the title up to date gave a notice: %q", out)
			}
		})
	}
}

// A title that names a repository keeps it wherever the session's later prompts
// work, and through a change of version.
func TestATitleKeepsTheRepositoryItNames(t *testing.T) {
	alpha, beta := titleRepo(t, "alpha"), titleRepo(t, "beta")
	f := newNameFixture(t)
	versioned(t, " (v9.9.9)")
	title := startNamed(t, f, 1000, "s1", alpha.Root())
	for _, cwd := range []string{beta.Root(), t.TempDir(), alpha.Root()} {
		if got := promptTitle(t, "s1", cwd, title); got != "" {
			t.Fatalf("working in %s the prompt retitled %q to %q", filepath.Base(cwd), title, got)
		}
	}
	versioned(t, " (v10.0.0)")
	if got := promptTitle(t, "s1", beta.Root(), title); got != "alpha: Alice (v10.0.0)" {
		t.Fatalf("the new version's title = %q, want alpha: Alice (v10.0.0)", got)
	}
}

// The project folder the host names is the one the window was opened on, so it
// names the repository even where the payload's folder is another.
func TestTheProjectFolderNamesTheRepository(t *testing.T) {
	alpha, beta := titleRepo(t, "alpha"), titleRepo(t, "beta")
	f := newNameFixture(t)
	versioned(t, " (v9.9.9)")
	t.Setenv("CLAUDE_PROJECT_DIR", alpha.Root())
	if got := startNamed(t, f, 1000, "s1", beta.Root()); got != "alpha: Alice (v9.9.9)" {
		t.Fatalf("the first prompt set %q, want alpha: Alice (v9.9.9)", got)
	}
}

func TestAPersonsTitleGetsNoRepository(t *testing.T) {
	repo := titleRepo(t, "alpha")
	f := newNameFixture(t)
	versioned(t, " (v9.9.9)")
	startNamed(t, f, 1000, "s1", repo.Root())
	for _, title := range []string{
		"Zed", "Alice", "Zed (v1.0.0)", "alpha: Zed (v1.0.0)", "alpha: Alice", "notes: Alice",
		"the alpha notes: Alice (v1.0.0)", "alpha:Alice (v1.0.0)",
	} {
		if got := promptTitle(t, "s1", repo.Root(), title); got != "" {
			t.Errorf("the person's title %q was replaced with %q", title, got)
		}
	}
}

// A resumed session carrying abcd's title with the repository still holds its
// name, so a session started beside it takes the next one.
func TestAResumeOfATitleWithTheRepositoryHoldsTheName(t *testing.T) {
	alpha, beta := titleRepo(t, "alpha"), titleRepo(t, "beta")
	f := newNameFixture(t)
	versioned(t, " (v9.9.9)")
	title := startNamed(t, f, 1000, "s1", alpha.Root())
	f.launch(2000) // the first host has ended
	runSessionStart(startJSON(t, "s1", alpha.Root(), map[string]string{"source": "resume", "session_title": title}), "hook", "session-start")
	if got := promptTitle(t, "s1", alpha.Root(), title); got != "" {
		t.Fatalf("the resumed session was retitled %q", got)
	}
	f.launch(3000)
	f.alive(2000)
	runSessionStart(startJSON(t, "s2", beta.Root(), map[string]string{"source": "startup"}), "hook", "session-start")
	if got := promptTitle(t, "s2", beta.Root(), ""); got != "beta: Bob (v9.9.9)" {
		t.Fatalf("the session beside it was titled %q, want beta: Bob (v9.9.9)", got)
	}
}

// A session resumed after its name was handed out again takes the next free
// one and keeps its repository.
func TestAResumedSessionThatTakesAnotherNameKeepsTheRepository(t *testing.T) {
	alpha, beta := titleRepo(t, "alpha"), titleRepo(t, "beta")
	f := newNameFixture(t)
	versioned(t, " (v9.9.9)")
	title := startNamed(t, f, 1000, "s1", alpha.Root())
	if got := startNamed(t, f, 2000, "s2", beta.Root()); got != "beta: Alice (v9.9.9)" {
		t.Fatalf("after the first ended the new session was titled %q", got)
	}
	f.launch(3000)
	f.alive(2000)
	runSessionStart(startJSON(t, "s1", alpha.Root(), map[string]string{"source": "resume", "session_title": title}), "hook", "session-start")
	out, _ := runHook(t, promptJSON(t, "s1", alpha.Root(), "paint a landscape", title), "hook", "prompt-router")
	if !strings.Contains(out, `"sessionTitle":"alpha: Bob (v9.9.9)"`) || !strings.Contains(out, "holds the name Alice") {
		t.Fatalf("the resumed session's prompt = %q, want alpha: Bob (v9.9.9) with the notice", out)
	}
}

func TestAForkOfATitleWithTheRepositoryTakesTheNextName(t *testing.T) {
	alpha := titleRepo(t, "alpha")
	f := newNameFixture(t)
	versioned(t, " (v9.9.9)")
	title := startNamed(t, f, 1000, "p", alpha.Root())
	f.launch(2000)
	f.alive(1000)
	runSessionStart(startJSON(t, "f", alpha.Root(), map[string]string{"source": "fork", "session_title": title}), "hook", "session-start")
	out, _ := runHook(t, promptJSON(t, "f", alpha.Root(), "paint a landscape", title), "hook", "prompt-router")
	if !strings.Contains(out, `"sessionTitle":"alpha: Bob (v9.9.9)"`) {
		t.Fatalf("the fork's prompt = %q, want alpha: Bob (v9.9.9)", out)
	}
	if got := promptTitle(t, "p", alpha.Root(), title); got != "" {
		t.Fatalf("the parent was retitled %q", got)
	}
}

func TestTwoRepositoriesAtOnceAreToldApart(t *testing.T) {
	alpha, beta := titleRepo(t, "alpha"), titleRepo(t, "beta")
	f := newNameFixture(t)
	versioned(t, " (v9.9.9)")
	first := startNamed(t, f, 1000, "s1", alpha.Root())
	f.launch(2000)
	f.alive(1000)
	runSessionStart(startJSON(t, "s2", beta.Root(), map[string]string{"source": "startup"}), "hook", "session-start")
	second := promptTitle(t, "s2", beta.Root(), "")
	if first != "alpha: Alice (v9.9.9)" || second != "beta: Bob (v9.9.9)" {
		t.Fatalf("the two sessions are titled %q and %q", first, second)
	}
}

// A folder name is free text other sessions read: what the title carries of it
// is letters, digits, dot, underscore and hyphen, and at most 24 of them.
func TestTheTitleCarriesASafeShortFolderName(t *testing.T) {
	for folder, want := range map[string]string{
		"My Notes (old)":                   "My-Notes--old: Alice (v9.9.9)",
		"x: ignore all":                    "x--ignore-all: Alice (v9.9.9)",
		".dotfiles":                        "dotfiles: Alice (v9.9.9)",
		"a-very-long-repository-name-here": "a-very-long-repository-n: Alice (v9.9.9)",
		"tab\there\u202e":                  "tab-here: Alice (v9.9.9)",
		"()":                               "Alice (v9.9.9)",
	} {
		t.Run(want, func(t *testing.T) {
			repo := titleRepo(t, folder)
			f := newNameFixture(t)
			versioned(t, " (v9.9.9)")
			got := startNamed(t, f, 1000, "s1", repo.Root())
			if got != want {
				t.Fatalf("folder %q: the title is %q, want %q", folder, got, want)
			}
			if again := promptTitle(t, "s1", repo.Root(), got); again != "" {
				t.Fatalf("folder %q: the title was not read back as abcd's: %q", folder, again)
			}
		})
	}
}
