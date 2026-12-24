package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/decisions"
	"github.com/intentdriven/abcd/internal/core/history"
	"github.com/intentdriven/abcd/internal/core/needs"
	"github.com/intentdriven/abcd/internal/core/update"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/term/ptytest"
)

// confirmGrace is how long a question that should still be waiting is watched
// for an answer after everything typed at it has been read.
const confirmGrace = 30 * time.Millisecond

// hearReady makes every question asked from here on write enterReadyMarker,
// which draws nothing, on tty once it takes an answer.
func hearReady(t *testing.T, tty *ptytest.Pty) {
	t.Helper()
	old := term.EnterReadyHook
	term.EnterReadyHook = func() { _, _ = io.WriteString(tty.Terminal, enterReadyMarker) }
	t.Cleanup(func() { term.EnterReadyHook = old })
}

// typeRead types k and returns once the terminal has shown something for it:
// a question redraws, and a line is echoed, only when its read is done.
func typeRead(t *testing.T, tty *ptytest.Pty, k string) {
	t.Helper()
	shown := len(tty.Output())
	tty.Type(t, k)
	for deadline := time.Now().Add(ptyWait); len(tty.Output()) == shown; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("nothing was drawn for %q:\n%q", k, tty.Output())
		}
	}
}

// confirmSite is one question whose yes installs, replaces, starts or
// switches something on, put on a pseudo-terminal.
type confirmSite struct {
	name string
	// prompt is on the screen once the question can be answered.
	prompt string
	// early are the keys typed before the question is put: each must leave it
	// unanswered.
	early []string
	// no is what is then typed to decline.
	no string
	// yes is what is typed to agree, a key or a line at a time.
	yes []string
	// ask puts the question and reports a yes.
	ask func(t *testing.T, tty *ptytest.Pty) bool
}

// ttyCommand is a command whose input and error stream are the terminal; its
// output is the terminal too where drawn, so the question is drawn there, and
// a buffer elsewhere, so it is asked on a line.
func ttyCommand(tty *ptytest.Pty, drawn bool) *cobra.Command {
	cmd := &cobra.Command{}
	cmd.SetIn(tty.Terminal)
	cmd.SetErr(tty.Terminal)
	if drawn {
		cmd.SetOut(tty.Terminal)
	} else {
		cmd.SetOut(&bytes.Buffer{})
	}
	return cmd
}

// confirmSites is every such question the front door puts.
func confirmSites() []confirmSite {
	early := []string{"\r", "y", "y\r", "\ry\r"}
	line := func(name, prompt string, ask func(*testing.T, *ptytest.Pty) bool) confirmSite {
		return confirmSite{name: name, prompt: prompt, early: early, no: "\r", yes: []string{"y\r"}, ask: ask}
	}
	drawn := func(name string, ask func(*testing.T, *ptytest.Pty) bool) confirmSite {
		return confirmSite{name: name, prompt: "3. Decide later", early: early, no: "\r", yes: []string{"\x1b[A", "\r"}, ask: ask}
	}
	plan := func(p ahoy.Prompter) bool {
		c, _ := p.(ahoy.PlanPrompter).Plan(ahoy.SetupPlan{})
		return c == ahoy.PlanProceed
	}
	planDrawn := drawn("plan, drawn", func(_ *testing.T, tty *ptytest.Pty) bool { return plan(newPrompter(ttyCommand(tty, true))) })
	planDrawn.prompt, planDrawn.yes = "4. Decide later", []string{"1", "\r"}
	planLine := line("plan, on a line", "[proceed/customise/cancel]", func(_ *testing.T, tty *ptytest.Pty) bool {
		return plan(newPrompter(ttyCommand(tty, false)))
	})
	planLine.early, planLine.no, planLine.yes = []string{"proceed\r"}, "cancel\r", []string{"proceed\r"}
	numbered := drawn("setup, numbered", func(t *testing.T, tty *ptytest.Pty) bool {
		t.Setenv("ABCD_ACCESSIBLE", "1")
		return newPrompter(ttyCommand(tty, true)).Confirm("Make the change?")
	})
	numbered.prompt, numbered.early, numbered.no, numbered.yes = "then Enter.", []string{"1\r"}, "2\r", []string{"1\r"}
	return []confirmSite{
		{name: "experiment's failed check", prompt: "Go on anyway? (y/N)", early: early, no: "\r", yes: []string{"y"},
			ask: func(_ *testing.T, tty *ptytest.Pty) bool {
				yes, _ := goOnAnyway(tty.Terminal, tty.Terminal)
				return yes
			}},
		drawn("setup, drawn", func(_ *testing.T, tty *ptytest.Pty) bool {
			return newPrompter(ttyCommand(tty, true)).Confirm("Make the change?")
		}),
		numbered,
		drawn("tool, drawn", func(_ *testing.T, tty *ptytest.Pty) bool {
			return toolConfirm(newPrompter(ttyCommand(tty, true)), nil, false, io.Discard)(gitleaksExplained()).Yes
		}),
		planDrawn,
		line("setup, on a line", "Make the change? [y/N]", func(_ *testing.T, tty *ptytest.Pty) bool {
			return newPrompter(ttyCommand(tty, false)).Confirm("Make the change?")
		}),
		line("tool, on a line", "[y/N]", func(_ *testing.T, tty *ptytest.Pty) bool {
			return toolConfirm(newPrompter(ttyCommand(tty, false)), nil, false, tty.Terminal)(gitleaksExplained()).Yes
		}),
		planLine,
		line("update", "Update v0.18.0 to v0.18.1? [y/N]", func(t *testing.T, tty *ptytest.Pty) bool {
			fake := &checkingUpdater{latest: "v0.18.1", check: update.Report{
				TargetPath: "~/.local/bin/abcd", OldVersion: "v0.18.0", Ownership: update.OwnedByManifest}}
			updateAtTerminal(t, fake)
			run([]string{"update"}, tty.Terminal, io.Discard, tty.Terminal)
			return fake.applied
		}),
		line("plugin level", "to v0.18.1? [y/N]", func(t *testing.T, tty *ptytest.Pty) bool {
			updateWithCopies(t, "0.17.1", false, true)
			var out bytes.Buffer
			run([]string{"update"}, tty.Terminal, &out, tty.Terminal)
			return strings.Contains(out.String(), "Plugin, user scope: v0.18.1")
		}),
		line("needs register", "Register go as shown? [y/N]", func(t *testing.T, tty *ptytest.Pty) bool {
			home := t.TempDir()
			_, goBin := needsRepo(t)
			t.Setenv("HOME", home)
			old := needsTerminal
			needsTerminal = func() bool { return true }
			defer func() { needsTerminal = old }()
			run([]string{"needs", "register", "go", goBin}, tty.Terminal, io.Discard, tty.Terminal)
			h, err := needs.ReadHome(home)
			return err == nil && len(h.Registrations) > 0
		}),
		line("history adopt", "transcripts)? [y/N]", func(_ *testing.T, tty *ptytest.Pty) bool {
			return len(askAdoptions(ttyCommand(tty, false), []history.Orphan{{Project: "a"}})) > 0
		}),
		line("drive, on a line", "anything else cancels", func(t *testing.T, tty *ptytest.Pty) bool {
			w := newDriveWorld(t)
			w.passWalls(t)
			withTerminal(t)
			// A writer that is no file: the start is asked on a line.
			run([]string{"drain", "--drive"}, tty.Terminal, io.MultiWriter(tty.Terminal), io.Discard)
			return w.terminalCalls > 0
		}),
		{name: "key replace", prompt: "Replace it? (y/N)", early: early, no: "\r", yes: []string{"y"},
			ask: func(_ *testing.T, tty *ptytest.Pty) bool {
				yes, _ := terminalConfirm(ttyCommand(tty, false), "Replace it?")
				return yes
			}},
		{name: "an experiment's plan", prompt: "y start", early: early, no: "\x1b", yes: []string{"y"},
			ask: func(_ *testing.T, tty *ptytest.Pty) bool {
				return ask.Terminal{In: tty.Terminal, Out: tty.Terminal, Getenv: os.Getenv}.PutPlan("Start the experiment?", []ask.PlanRow{{Label: "Tries", Value: "24"}}, "start") == nil
			}},
	}
}

// putConfirm types early at a fresh terminal, puts s's question there, and
// returns the terminal once the question takes an answer, and the channel its
// answer arrives on.
func putConfirm(t *testing.T, s confirmSite, early string) (*ptytest.Pty, <-chan bool) {
	t.Helper()
	for k, v := range map[string]string{"HOME": t.TempDir(), "TERM": "xterm", "NO_COLOR": "1", "LANG": "en_US.UTF-8",
		"ABCD_ACCESSIBLE": "", "ACCESSIBLE": ""} {
		t.Setenv(k, v)
	}
	tty := ptytest.Open(t, 80, 40)
	hearReady(t, tty)
	if early != "" {
		tty.Type(t, early)
	}
	got := make(chan bool, 1)
	go func() {
		defer func() {
			// A question the closing terminal ended stops the verb by a panic.
			if r := recover(); r != nil {
				if _, stop := r.(*setupStop); !stop {
					panic(r)
				}
				got <- false
			}
		}()
		got <- s.ask(t, tty)
	}()
	tty.WaitFor(t, tty.WaitFor(t, 0, s.prompt, ptyWait), enterReadyMarker, ptyWait)
	return tty, got
}

// stillAsking fails t when the question was answered.
func stillAsking(t *testing.T, tty *ptytest.Pty, got <-chan bool, after string) {
	t.Helper()
	select {
	case yes := <-got:
		t.Fatalf("%s answered the question (yes %v); the terminal shows:\n%q", after, yes, tty.Output())
	case <-time.After(confirmGrace):
	}
}

func answered(t *testing.T, tty *ptytest.Pty, got <-chan bool) bool {
	t.Helper()
	select {
	case yes := <-got:
		return yes
	case <-time.After(ptyWait):
		t.Fatalf("no answer; the terminal shows:\n%q", tty.Output())
		return false
	}
}

// TestAConfirmIsAnsweredOnlyByKeysTypedAtIt: at every confirm, what was typed
// before the question appeared leaves it waiting, ENTER (a typed no at the
// numbered list) then declines, and the keys that agree, typed at it, agree.
func TestAConfirmIsAnsweredOnlyByKeysTypedAtIt(t *testing.T) {
	for _, s := range confirmSites() {
		for _, early := range s.early {
			t.Run(s.name+"/early "+strings.ReplaceAll(early, "\r", "ENTER"), func(t *testing.T) {
				tty, got := putConfirm(t, s, early)
				stillAsking(t, tty, got, "a key typed early")
				tty.Type(t, s.no)
				if answered(t, tty, got) {
					t.Fatalf("%q agreed; the terminal shows:\n%q", s.no, tty.Output())
				}
			})
		}
		t.Run(s.name+"/yes", func(t *testing.T) {
			tty, got := putConfirm(t, s, "")
			for _, k := range s.yes {
				stillAsking(t, tty, got, "nothing")
				typeRead(t, tty, k)
			}
			if !answered(t, tty, got) {
				t.Fatalf("%q did not agree; the terminal shows:\n%q", s.yes, tty.Output())
			}
		})
	}
}

// TestKeysThatComeTogetherAnswerNoConfirm: at a confirm read a key at a time,
// a read that carries several keys, as a paste's does, is no answer, and the
// question says the keys were not used.
func TestKeysThatComeTogetherAnswerNoConfirm(t *testing.T) {
	for _, s := range confirmSites() {
		if strings.HasSuffix(s.yes[0], "\r") {
			continue // read a line at a time
		}
		t.Run(s.name, func(t *testing.T) {
			tty, got := putConfirm(t, s, "")
			typeRead(t, tty, s.yes[0]+"\r")
			tty.WaitFor(t, 0, "were not used", ptyWait)
			stillAsking(t, tty, got, "keys that came together")
			tty.Type(t, s.no)
			if answered(t, tty, got) {
				t.Fatalf("a bare ENTER agreed; the terminal shows:\n%q", tty.Output())
			}
		})
	}
}

// TestTheEndOfInputAtAConfirmIsANo: at a terminal, input that ends before
// ENTER, with a y typed or without, agrees to nothing.
func TestTheEndOfInputAtAConfirmIsANo(t *testing.T) {
	for _, s := range confirmSites() {
		if !strings.HasSuffix(s.yes[0], "\r") {
			continue // read a key at a time: ^D is a key
		}
		t.Run(s.name, func(t *testing.T) {
			tty, got := putConfirm(t, s, "")
			tty.Type(t, strings.TrimSuffix(s.yes[0], "\r")+"\x04\x04")
			if answered(t, tty, got) {
				t.Fatalf("the end of input agreed; the terminal shows:\n%q", tty.Output())
			}
		})
	}
}

// TestTheCommitChecksLineNamesEveryHook: asked on a line, where there is no ?
// to type, the commit-checks question follows the whole list of hooks, at a
// terminal and off one; no other question has that list.
func TestTheCommitChecksLineNamesEveryHook(t *testing.T) {
	repo := gittest.NewRepo(t).Root()
	hooks := []string{"pre-commit", "prepare-commit-msg", "commit-msg", "pre-merge-commit", "pre-push", "post-checkout"}
	for _, name := range hooks {
		file := filepath.Join(repo, ".githooks", name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, tty := range []bool{true, false} {
		var w bytes.Buffer
		p := &stdinPrompter{r: ask.NewLines(strings.NewReader("n\n\n")), w: &w, tty: tty, cwd: repo}
		p.Confirm(commitChecksText)
		list, _, asked := strings.Cut(w.String(), "Run the commit checks")
		if !asked || !strings.Contains(list, hooksInFullHeading) {
			t.Fatalf("at a terminal %v, the list is not above the question:\n%s", tty, w.String())
		}
		for _, name := range hooks {
			if !strings.Contains(list, "  - "+name+"\n") {
				t.Errorf("at a terminal %v, the list lacks %s:\n%s", tty, name, list)
			}
		}
		w.Reset()
		p.Confirm("Make the change?")
		if strings.Contains(w.String(), hooksInFullHeading) {
			t.Errorf("another question has the hooks' list:\n%s", w.String())
		}
	}
}

// commitChecksText is the commit-checks question as the prompters are given it.
const commitChecksText = "A yes lets git run these hooks.\nRun the commit checks that come from this repository: set core.hooksPath to .githooks in .git/config?"

// TestALetterAndEnterAgreeToNothing: at every approval drawn as a list, a
// letter typed and then ENTER takes the answer the list started on. Three
// letters stand for the rest, which package ask's own test of the list covers:
// the one that opens yes, the one that opens no and one that opens neither.
func TestALetterAndEnterAgreeToNothing(t *testing.T) {
	if id := ahoy.SetupConfirmQuestion(1, commitChecksText).ID; id != ahoy.HooksArmGapID {
		t.Fatalf("the commit-checks question is read as %q", id)
	}
	commitChecks := func(_ *testing.T, tty *ptytest.Pty) bool {
		return newPrompter(ttyCommand(tty, true)).Confirm(commitChecksText)
	}
	sites := []confirmSite{{name: "commit checks, drawn", prompt: "3. Decide later", ask: commitChecks}}
	for _, s := range confirmSites() {
		if strings.HasSuffix(s.name, ", drawn") {
			sites = append(sites, s)
		}
	}
	if len(sites) != 4 {
		t.Fatalf("%d drawn approvals", len(sites))
	}
	for _, s := range sites {
		t.Run(s.name, func(t *testing.T) {
			for _, letter := range "ync" {
				tty, got := putConfirm(t, s, "")
				typeRead(t, tty, string(letter))
				stillAsking(t, tty, got, string(letter))
				tty.Type(t, "\r")
				if answered(t, tty, got) {
					t.Errorf("%c and ENTER agreed; the terminal shows:\n%q", letter, tty.Output())
				}
			}
		})
	}
}

// TestTheReviewedIdIsTypedAtTheQuestion: the id that marks a decision reviewed
// counts only when it is typed once the question is on screen.
func TestTheReviewedIdIsTypedAtTheQuestion(t *testing.T) {
	root := gapRepo(t)
	d := decideJSON(t, "Keep the reader strict")
	t.Setenv("GIT_AUTHOR_NAME", "Ada Example")
	atPersonsTerminal(t, true, true)
	tty := ptytest.Open(t, 80, 40)
	hearReady(t, tty)
	tty.Type(t, d.ID+"\r")
	code := make(chan int, 1)
	go func() {
		code <- run([]string{"decide", "--reviewed", d.ID}, tty.Terminal, tty.Terminal, tty.Terminal)
	}()
	tty.WaitFor(t, tty.WaitFor(t, 0, "press Enter:", ptyWait), enterReadyMarker, ptyWait)
	select {
	case c := <-code:
		t.Fatalf("the id typed before the question answered it (exit %d):\n%q", c, tty.Output())
	case <-time.After(confirmGrace):
	}
	tty.Type(t, "no\r")
	if c := <-code; c != 2 {
		t.Errorf("exit %d, want 2:\n%q", c, tty.Output())
	}
	if again, err := decisions.Find(root, d.ID); err != nil || again.ReviewedBy != "" {
		t.Errorf("the decision reads as reviewed by %q (%v)", again.ReviewedBy, err)
	}
}
