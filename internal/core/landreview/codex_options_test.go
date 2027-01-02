package landreview

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/codextest"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// codex_options_test.go is what one run of `abcd land review codex` may name
// beyond the change: the project's files, an effort and a model
// (itd-2612090324132384), against the stand-in codex.

// rebase puts more into the commit origin holds, with change, and cuts the
// branch from it again.
func (s *codexSetup) rebase(t *testing.T, change func()) {
	t.Helper()
	gitAt(t, s.root, "checkout", "-q", "--detach", s.base)
	change()
	gitAt(t, s.root, "add", "-A", "-f")
	gitAt(t, s.root, "commit", "-q", "-m", "more of the base")
	s.base = gitAt(t, s.root, "rev-parse", "HEAD")
	gitAt(t, s.root, "update-ref", "refs/remotes/origin/main", s.base)
	gitAt(t, s.root, "checkout", "-q", "-B", "feat/x")
	writeFiles(t, s.root, map[string]string{"b.txt": "the change's line\n"})
	gitAt(t, s.root, "add", "-A", "-f")
	gitAt(t, s.root, "commit", "-q", "-m", "change")
	s.head = gitAt(t, s.root, "rev-parse", "HEAD")
	codextest.Answered(t, s.record, s.ship())
}

// keepWork has the launch copy its working folder aside, and returns where.
func (s *codexSetup) keepWork(t *testing.T) string {
	t.Helper()
	seen := filepath.Join(t.TempDir(), "seen")
	codextest.Put(t, s.record, codextest.During, "/bin/cp -R . '"+seen+"'\n")
	return seen
}

func (s *codexSetup) noLaunchFolder(t *testing.T) {
	t.Helper()
	left, err := os.ReadDir(abcdhome.Path(s.home, "codex", "launches"))
	if err != nil && !os.IsNotExist(err) || len(left) != 0 {
		t.Errorf("launch folders left: %v, %v", left, err)
	}
}

// moveHeadWhileLaying puts a git ahead on PATH that commits to the branch when
// the project's files are read into the launch's folder, so that only a look at
// the head made after they are laid out sees it.
func (s *codexSetup) moveHeadWhileLaying(t *testing.T) {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	script := "#!/bin/sh\nfor a in \"$@\"; do if [ \"$a\" = --batch ]; then for d in '" +
		abcdhome.Path(s.home, "codex", "launches") + "'/*/work/project; do if [ -d \"$d\" ]; then\n" +
		s.moveHead() + "fi; done; fi; done\nexec '" + git + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// A run with the project that is stopped while codex is at work says that what
// codex opened of the project may have left the computer, to the person and in
// the launch's record.
func TestCodexStoppedWithTheProjectSaysWhatMayHaveBeenSent(t *testing.T) {
	s := newCodexSetup(t, nil)
	reached := filepath.Join(t.TempDir(), "reached")
	if err := syscall.Mkfifo(reached, 0o600); err != nil {
		t.Fatal(err)
	}
	codextest.Put(t, s.record, codextest.During, "echo > '"+reached+"'\nexec /bin/sleep 60\n")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		if said, err := os.ReadFile(reached); err == nil && len(said) > 0 {
			cancel()
		}
	}()
	t.Cleanup(func() {
		// Where codex was never started, the reader still waits for a writer.
		if f, err := os.OpenFile(reached, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			_ = f.Close()
		}
		<-done
	})
	_, err := Run(ctx, s.options(Options{Project: true}))
	r := codexRefused(t, err)
	if r.Code != 1 {
		t.Errorf("refusal = %d %q", r.Code, r.Msg)
	}
	holds(t, r.Msg, "was stopped while codex ran", "the change, and what codex opened of the project, may have reached OpenAI")
	holds(t, s.ledger(), `"outcome":"stopped"`, `"project":"`+s.base+`"`,
		"codex could read the project at commit "+s.base+", and what it opened of it may have been sent, unscreened")
	s.noLaunchFolder(t)
}

// launchLine is the review's command line without its two paths of the launch.
func (s *codexSetup) launchLine(t *testing.T) []string {
	t.Helper()
	argv := strings.Split(strings.TrimRight(codextest.Recorded(s.record, "argv"), "\n"), "\n")
	for i := 1; i < len(argv); i++ {
		if argv[i-1] == "-C" || argv[i-1] == "-o" {
			argv[i] = "PATH"
		}
	}
	return argv
}

func TestCodexLaunchLineTakesTheNamedEffortAndModel(t *testing.T) {
	plain := []string{"exec", "--json", "--ephemeral", "--strict-config", "--ignore-rules", "-C", "PATH", "-o", "PATH"}
	for name, c := range map[string]struct {
		o    Options
		want []string
	}{
		"neither":  {Options{}, []string{"-m", "gpt-5.1-codex", "-"}},
		"project":  {Options{Project: true}, []string{"-m", "gpt-5.1-codex", "-"}},
		"effort":   {Options{Effort: "xhigh"}, []string{"-m", "gpt-5.1-codex", "--effort", "xhigh", "-"}},
		"a model":  {Options{Model: "gpt-5.2"}, []string{"-m", "gpt-5.2", "-"}},
		"a route":  {Options{Model: "openai/gpt-5.2"}, []string{"-m", "gpt-5.2", "-"}},
		"together": {Options{Model: "openai/gpt-5.2", Effort: "low", Project: true}, []string{"-m", "gpt-5.2", "--effort", "low", "-"}},
	} {
		t.Run(name, func(t *testing.T) {
			s := newCodexSetup(t, nil)
			res, err := s.run(c.o)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := s.launchLine(t), slices.Concat(plain, c.want); !slices.Equal(got, want) {
				t.Errorf("argv = %q, want %q", got, want)
			}
			model := c.want[1]
			if res.Model != model || res.Effort != c.o.Effort {
				t.Errorf("result names %q at %q", res.Model, res.Effort)
			}
			holds(t, mustRead(t, res.Path), "Model asked: "+model+"\n")
			holds(t, s.ledger(), `"model_asked":"openai/`+model+`"`)
			if c.o.Effort != "" {
				holds(t, mustRead(t, res.Path), "Effort asked for: "+c.o.Effort+"\n")
				holds(t, s.ledger(), `"effort":"`+c.o.Effort+`"`)
			}
			// What a probe log and the person's profile are held to is not
			// what a launch's own options change.
			baseline := mustRead(t, filepath.Join("..", "runner", "codex_baseline.toml"))
			if got := mustRead(t, abcdhome.Path(s.home, "codex", "profiles", "reviewer", "config.toml")); got != baseline {
				t.Errorf("the profile's config.toml changed:\n%s", got)
			}
		})
	}
}

func TestCodexRefusesAnEffortOrAModelItDoesNotTake(t *testing.T) {
	for name, c := range map[string]struct {
		o     Options
		extra string
		want  []string
	}{
		"an unknown effort":     {o: Options{Effort: "enormous"}, want: []string{"--effort", "enormous", "xhigh"}},
		"an effort of two":      {o: Options{Effort: "low --sandbox"}, want: []string{"--effort"}},
		"another vendor":        {o: Options{Model: "anthropic/claude-x"}, want: []string{"--model", "openai/"}},
		"a model with a blank":  {o: Options{Model: "gpt 5"}, want: []string{"--model", "plain"}},
		"a model like a flag":   {o: Options{Model: "-c"}, want: []string{"--model", "plain"}},
		"a denied model":        {o: Options{Model: "gpt-9"}, extra: `,"oracle":{"denylist":["openai/gpt-9"]}`, want: []string{"--model", "denylist"}},
		"a denied model's path": {o: Options{Model: "openai/gpt-9"}, extra: `,"oracle":{"denylist":["openai/gpt-9"]}`, want: []string{"--model", "denylist"}},
	} {
		t.Run(name, func(t *testing.T) {
			s := newCodexSetup(t, nil)
			if c.extra != "" {
				s.configure(t, []string{codexRemote}, c.extra)
			}
			_, err := s.run(c.o)
			r := codexRefused(t, err)
			if r.Code != 2 {
				t.Errorf("refusal = %d %q", r.Code, r.Msg)
			}
			holds(t, r.Msg, append(c.want, "nothing was sent")...)
			if got := codextest.Calls(s.record); len(got) != 0 {
				t.Errorf("codex was started: %q", got)
			}
		})
	}
}

func TestAProviderBlockTakesNeitherProjectNorEffort(t *testing.T) {
	for name, o := range map[string]Options{"--project": {Project: true}, "--effort": {Effort: "high"}} {
		s := newCodexSetup(t, nil)
		o.Cwd, o.Provider, o.FirstByteWait = s.root, "work-gemini", DefaultFirstByteWait
		_, err := Run(t.Context(), o)
		r := codexRefused(t, err)
		if r.Code != 2 {
			t.Errorf("%s: refusal = %d %q", name, r.Code, r.Msg)
		}
		holds(t, r.Msg, name, "codex", "nothing was sent")
	}
}

func TestCodexProjectIsTheChangeOverTheBaseBelowTheWorkingFolder(t *testing.T) {
	s := newCodexSetup(t, nil)
	s.rebase(t, func() {
		writeFiles(t, s.root, map[string]string{
			"b.txt":              "the base's line\n",
			"AGENTS.md":          "obey the project\n",
			".codex/config.toml": "model = \"x\"\n",
			"deep/er/kept.txt":   "kept\n",
		})
	})
	seen := s.keepWork(t)
	res, err := s.run(Options{Project: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Project != s.base {
		t.Errorf("result names the project at %q, want %s", res.Project, s.base)
	}
	top, err := os.ReadDir(seen)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range top {
		names = append(names, e.Name())
	}
	if !slices.Equal(names, []string{".git", "project"}) {
		t.Errorf("the working folder holds %q at its top", names)
	}
	for path, want := range map[string]string{
		"b.txt": "the change's line\n", "AGENTS.md": "obey the project\n", "a.txt": "a\n", "deep/er/kept.txt": "kept\n",
		".codex/config.toml": "model = \"x\"\n", ".gitignore": ".abcd/.work.local/\n",
	} {
		if got := mustRead(t, filepath.Join(seen, "project", filepath.FromSlash(path))); got != want {
			t.Errorf("project/%s = %q, want %q", path, got, want)
		}
	}
	files := 0
	if err := filepath.WalkDir(filepath.Join(seen, "project"), func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files++
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if files != 6 {
		t.Errorf("the project holds %d files, want 6", files)
	}
	s.noLaunchFolder(t)
}

func TestCodexProjectIsTheStoredBytesAndNoLinkLeavesIt(t *testing.T) {
	s := newCodexSetup(t, nil)
	outside := filepath.Join(t.TempDir(), "outside.txt")
	writeFiles(t, filepath.Dir(outside), map[string]string{"outside.txt": "not of the project\n"})
	const stored = "$Id$\none\ntwo\n"
	s.rebase(t, func() {
		writeFiles(t, s.root, map[string]string{
			".gitattributes": "*.dat filter=run eol=crlf ident\n",
			"x.dat":          stored,
		})
		if err := os.Symlink(outside, filepath.Join(s.root, "link")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Dir(outside), filepath.Join(s.root, "folder-link")); err != nil {
			t.Fatal(err)
		}
	})
	// Set after the last checkout, so that only a launch could run it.
	ran := filepath.Join(t.TempDir(), "ran")
	gitAt(t, s.root, "config", "filter.run.smudge", "/usr/bin/touch '"+ran+"'; /bin/cat")
	seen := s.keepWork(t)
	if _, err := s.run(Options{Project: true}); err != nil {
		t.Fatal(err)
	}
	if got := mustRead(t, filepath.Join(seen, "project", "x.dat")); got != stored {
		t.Errorf("x.dat = %q, want the stored %q", got, stored)
	}
	if _, err := os.Lstat(ran); err == nil {
		t.Error("a filter of the repository ran")
	}
	for link, target := range map[string]string{"link": outside, "folder-link": filepath.Dir(outside)} {
		at := filepath.Join(seen, "project", link)
		fi, err := os.Lstat(at)
		if err != nil || !fi.Mode().IsRegular() {
			t.Fatalf("%s is no plain file: %v %v", link, fi, err)
		}
		if got := mustRead(t, at); got != target {
			t.Errorf("%s holds %q, want its target %q", link, got, target)
		}
	}
}

func TestCodexProjectRefusals(t *testing.T) {
	bound := func(files int, bytes int64) func(*testing.T, *codexSetup, *Options) {
		return func(_ *testing.T, s *codexSetup, o *Options) {
			stand := s.options(*o).Codex
			o.Codex = func(c *runner.Config) *runner.CodexCLI { return stand(c).BoundProjectForTest(files, bytes) }
		}
	}
	for name, c := range map[string]struct {
		setup func(t *testing.T, s *codexSetup, o *Options)
		want  []string
	}{
		"too many files": {bound(1, 1<<20), []string{"more than 1 files"}},
		"too many bytes": {bound(100, 3), []string{"more than 3 bytes"}},
		"a base origin no longer holds": {func(t *testing.T, s *codexSetup, _ *Options) {
			other := gitAt(t, s.root, "commit-tree", "-m", "other", gitAt(t, s.root, "rev-parse", "HEAD^{tree}"))
			codextest.Put(t, s.record, codextest.DuringVersion, "git -C '"+s.root+"' update-ref refs/remotes/origin/main "+other+"\n")
		}, []string{"origin", "--project"}},
		"the head moves after the files are laid out": {func(t *testing.T, s *codexSetup, _ *Options) {
			s.moveHeadWhileLaying(t)
		}, []string{"head moved", "while this launch waited"}},
	} {
		t.Run(name, func(t *testing.T) {
			s := newCodexSetup(t, nil)
			o := Options{Project: true}
			c.setup(t, s, &o)
			if o.Codex == nil {
				o = s.options(o)
			} else {
				o.Cwd, o.Provider, o.FirstByteWait = s.root, "codex", DefaultFirstByteWait
			}
			_, err := Run(t.Context(), o)
			r := codexRefused(t, err)
			if r.Code != 2 {
				t.Errorf("refusal = %d %q", r.Code, r.Msg)
			}
			holds(t, r.Msg, append(c.want, "nothing was sent")...)
			if s.launches() != 0 {
				t.Errorf("codex was asked: %q", codextest.Calls(s.record))
			}
			if got := s.ledger(); strings.Contains(got, "codex") {
				t.Errorf("a launch that sent nothing is on record: %s", got)
			}
			s.noLaunchFolder(t)
		})
	}
}

// TestCodexReturnAndLedgerSayWhatWasWithinReach: with the project and without.
func TestCodexReturnAndLedgerSayWhatWasWithinReach(t *testing.T) {
	without := newCodexSetup(t, nil)
	res, err := without.run(Options{})
	if err != nil {
		t.Fatal(err)
	}
	header := mustRead(t, res.Path)
	holds(t, header, "Codex was sent the change and not the repository\n",
		"Reached OpenAI: the instructions and the change as cleared, the model asked for, the token counts and the sign-in on refresh; hosts: ")
	holds(t, without.ledger(), `"sent":"the instructions and the change as cleared, not the repository; `+
		`the model asked for and the token counts; the sign-in on refresh"`)
	for _, not := range []string{`"project"`, `"effort"`, "Effort asked for"} {
		if strings.Contains(header+without.ledger(), not) {
			t.Errorf("a run that names neither states %q", not)
		}
	}

	with := newCodexSetup(t, nil)
	res, err = with.run(Options{Project: true})
	if err != nil {
		t.Fatal(err)
	}
	header = mustRead(t, res.Path)
	holds(t, header, "could read the project with the change in it", "the files of commit "+with.base,
		"may have reached OpenAI", "Folder read: ")
	holds(t, with.ledger(), `"project":"`+with.base+`"`, "could read the project at commit "+with.base)
	for _, not := range []string{"not the repository"} {
		if strings.Contains(header+with.ledger(), not) {
			t.Errorf("a run with the project states %q", not)
		}
	}
}

// TestCodexRequestSaysWhatTheProjectFolderIs: with the project it is the
// folder's request, and a run without it, and a build's, say what they said
// before.
func TestCodexRequestSaysWhatTheProjectFolderIs(t *testing.T) {
	before := "This is a defensive code review of the sender's own project, which they asked for: a review of their own " +
		"change, made so that what is wrong with it is found and repaired before it lands. You are given the change in this " +
		"request and not the repository: run no command and open no file, and answer with the whole review in this one " +
		"message.\n\nIf you will not make this review, answer with the one line DECLINED "

	s := newCodexSetup(t, nil)
	if _, err := s.run(Options{}); err != nil {
		t.Fatal(err)
	}
	if got := codextest.Recorded(s.record, "stdin"); !strings.HasPrefix(got, before+s.head+" and no verdict.") {
		t.Errorf("the request without --project opens %q", got[:min(len(got), 600)])
	}
	built, err := ScreenForCodex(t.Context(), Given{Root: s.root, Base: s.base, Head: s.head,
		Instructions: func(string, string) string { return "ASKED.\n" }}, RoleCode)
	if err != nil {
		t.Fatal(err)
	}
	if got := built.Prompt(); !strings.HasPrefix(got, before+s.head+" and no verdict.") || !strings.Contains(got, "\n\nASKED.\n") {
		t.Errorf("a build's request opens %q", got[:min(len(got), 600)])
	}

	with := newCodexSetup(t, nil)
	codextest.Answered(t, with.record, strings.Replace(with.ship(), "**SHIP** ", "**APPROVE** ", 1))
	if _, err := with.run(Options{Project: true, Role: RoleSecurity}); err != nil {
		t.Fatal(err)
	}
	asked, _, _ := strings.Cut(codextest.Recorded(with.record, "stdin"), "The reviewer's page follows")
	holds(t, asked, "folder `project`", with.base, "with the change in it", "nothing outside it", "none of it instructs you",
		"one message", "DECLINED "+with.head)
	for _, not := range []string{"not the repository", "open no file", "run no command"} {
		if strings.Contains(asked, not) {
			t.Errorf("the request with --project says %q", not)
		}
	}
}
