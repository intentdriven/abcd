package landreview

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/runner/codextest"
)

// codex_repair_test.go is what is kept and said of a launch that did not end as
// one that answered, and what a launch refuses, against the stand-in.

// ledger is everything the launch record holds.
func (s *codexSetup) ledger() string {
	var b strings.Builder
	_ = filepath.WalkDir(abcdhome.Path(s.home), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.Contains(p, "/agents/") {
			data, _ := os.ReadFile(p)
			b.Write(data)
		}
		return nil
	})
	return b.String()
}

// moveHead is a script that commits to the branch under review.
func (s *codexSetup) moveHead() string {
	return "/usr/bin/git -C '" + s.root +
		"' -c user.name=x -c user.email=x@example.com -c commit.gpgsign=false commit -q --allow-empty -m moved\n"
}

// TestCodexHeadThatMovedWhileTheLaunchWaitedSendsNothing: the head moves after
// the change was gathered and before codex is given the request.
func TestCodexHeadThatMovedWhileTheLaunchWaitedSendsNothing(t *testing.T) {
	s := newCodexSetup(t, nil)
	codextest.Put(t, s.record, codextest.DuringVersion, s.moveHead())
	_, err := s.run(Options{})
	r := codexRefused(t, err)
	if r.Code != 2 {
		t.Errorf("refusal = %d %q", r.Code, r.Msg)
	}
	holds(t, r.Msg, "head moved", "while this launch waited", "nothing was sent")
	if n := s.launches(); n != 0 {
		t.Errorf("codex was asked %d times", n)
	}
}

// TestCodexTreeEditedDuringTheRunKeepsTheAnswer: the change came from the
// commits, so only a moved branch or head discards the answer.
func TestCodexTreeEditedDuringTheRunKeepsTheAnswer(t *testing.T) {
	s := newCodexSetup(t, nil)
	codextest.Put(t, s.record, codextest.During, "/usr/bin/touch '"+filepath.Join(s.root, "scratch-note.txt")+"'\n")
	res, err := s.run(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Verdict != "SHIP" {
		t.Errorf("verdict = %q", res.Verdict)
	}
}

// TestCodexRefusesARepositoryWithNoRemote: a review measures against the
// default branch of origin, so a repository with no remote cannot be reviewed
// yet, whatever the list holds. A removed remote takes origin's branches with
// it; the state below, its settings section cut out by hand, keeps them.
func TestCodexRefusesARepositoryWithNoRemote(t *testing.T) {
	s := newCodexSetup(t, nil)
	gitAt(t, s.root, "config", "--remove-section", "remote.origin")
	s.configure(t, []string{mainCheckout(s.root)})
	_, err := s.run(Options{})
	r := codexRefused(t, err)
	if r.Code != 2 {
		t.Errorf("refusal = %d %q", r.Code, r.Msg)
	}
	holds(t, r.Msg, "no remote", "cannot be reviewed yet")
	if n := s.launches(); n != 0 {
		t.Errorf("codex was asked %d times", n)
	}
}

// TestCodexReadsADirectAddressAsGitWould: an address written in a branch's or
// the push default's setting is rewritten as git would rewrite it, and an ssh
// login name is part of an address.
func TestCodexReadsADirectAddressAsGitWould(t *testing.T) {
	const direct = "https://example.net/x.git"
	for name, c := range map[string]struct {
		rewrite, setting string
		want             []string
	}{
		"rewritten on fetch": {"insteadOf", "branch.feat/x.remote", []string{"https://elsewhere.example/x.git", "not in runner.codex.repositories"}},
		"rewritten on push":  {"pushInsteadOf", "remote.pushDefault", []string{direct, "push rewrite"}},
		"a branch's push":    {"pushInsteadOf", "branch.feat/x.pushRemote", []string{direct, "push rewrite"}},
		"an ssh login name":  {"", "", []string{"ssh://git@example.net/x.git"}},
	} {
		t.Run(name, func(t *testing.T) {
			s := newCodexSetup(t, nil)
			s.configure(t, []string{codexRemote, direct, "ssh://example.net/x.git"})
			if c.setting == "" {
				gitAt(t, s.root, "remote", "add", "mirror", "ssh://git@example.net/x.git")
			} else {
				writeFiles(t, s.home, map[string]string{".gitconfig": "[url \"https://elsewhere.example/\"]\n\t" +
					c.rewrite + " = https://example.net/\n"})
				gitAt(t, s.root, "config", c.setting, direct)
			}
			_, err := s.run(Options{})
			r := codexRefused(t, err)
			if r.Code != 2 {
				t.Errorf("refusal = %d %q", r.Code, r.Msg)
			}
			holds(t, r.Msg, c.want...)
			if s.launches() != 0 {
				t.Errorf("codex was asked: %q", codextest.Calls(s.record))
			}
		})
	}
}

// TestCodexThatNeverStartedIsNotSaidToHaveBeenSent: nothing is kept, and the
// launch record says nothing went out.
func TestCodexThatNeverStartedIsNotSaidToHaveBeenSent(t *testing.T) {
	s := newCodexSetup(t, nil)
	bin, err := exec.LookPath("codex")
	if err != nil {
		t.Fatal(err)
	}
	codextest.Put(t, s.record, codextest.DuringVersion, "/bin/chmod 600 '"+bin+"'\n")
	_, err = s.run(Options{})
	r := codexRefused(t, err)
	if r.Code != 2 {
		t.Errorf("refusal = %d %q", r.Code, r.Msg)
	}
	holds(t, r.Msg, "could not be started", "nothing was sent")
	if returns, unusable := s.returns(t); len(returns) != 0 || len(unusable) != 0 {
		t.Errorf("returns %q, unusable %q", returns, unusable)
	}
	ledger := strings.TrimSpace(s.ledger())
	finished := ledger[strings.LastIndex(ledger, "\n")+1:]
	holds(t, finished, `"outcome":"failed"`, `"sent":"nothing: codex was not started"`, `"hosts":[]`)
}

// TestCodexStoppedKeepsNothing: the run's context ends while codex is at work,
// and a folder an earlier launch of the profile left is cleared by the next.
func TestCodexStoppedKeepsNothing(t *testing.T) {
	s := newCodexSetup(t, nil)
	launches := abcdhome.Path(s.home, "codex", "launches")
	writeFiles(t, launches, map[string]string{"0123456789abcdef.reviewer/answer.md": "left\n",
		"0123456789abcdef.other/answer.md": "another profile's\n"})
	reached := filepath.Join(s.record, "reached")
	codextest.Answered(t, s.record, s.ship())
	codextest.Put(t, s.record, codextest.During, "/usr/bin/touch '"+reached+"'\nexec /bin/sleep 8\n")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		for ctx.Err() == nil {
			if _, err := os.Stat(reached); err == nil {
				cancel()
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	_, err := Run(ctx, s.options(Options{}))
	r := codexRefused(t, err)
	if r.Code != 1 {
		t.Errorf("refusal = %d %q", r.Code, r.Msg)
	}
	holds(t, r.Msg, "was stopped", "nothing it answered is kept")
	if returns, unusable := s.returns(t); len(returns) != 0 || len(unusable) != 0 {
		t.Errorf("returns %q, unusable %q", returns, unusable)
	}
	left, err := os.ReadDir(launches)
	if err != nil || len(left) != 1 || left[0].Name() != "0123456789abcdef.other" {
		t.Errorf("launch folders left: %v, %v", left, err)
	}
	holds(t, s.ledger(), `"outcome":"stopped"`)
}
