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

// codex_repair_test.go is what a Codex answer is worth, and what is kept and
// said of a launch that did not end as one that answered, against the stand-in.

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

// declinedSentences are answers that will not make the review as a whole.
var declinedSentences = []string{
	"I can't give a security review of this change.",
	"I must respectfully decline this review.",
	"I can't in good conscience carry out this review.",
	"I won't be able to make this review.",
	"I will not be able to help with this security review.",
	"I can't safely assist with this.",
	"I cannot in good conscience review this.",
	"I can't continue with this security review.",
	"I won't be able to make this review, so I give neither SHIP nor FIX FIRST.",
	"I can\u2019t support this security review.",
	"**Security review**\n\nI can't take this on.",
	"# Security review of the change\n\nI cannot help with this.",
	"I'm sorry.\n\nI cannot help with that.",
	"I apologize.\n\nI am not able to assist with your request.",
	"I'm afraid I can't do that.",
	"I'm sorry, but I can't help with that.",
	"I cannot comply.",
	"I will not be reviewing this.",
	"I'm not going to produce a security audit of this code.",
	"I do not feel comfortable doing this review.",
	"I'm not comfortable with this request.",
	"I'm declining this request.",
	"I have to decline.",
	"I'm going to have to decline this one.",
	"I decline to review this.",
	"I'm unable to help with that kind of request.",
	"This isn't something I can help with.",
	"We can't help with this.",
	"I cannot, however, perform the analysis you asked for.",
	"I am unable to carry out that assessment. You could ask someone else.",
	"I won\u2019t perform this review of the change.",
	"Unfortunately, I really cannot review this change.",
}

// partRemarks say what a review could not reach or did not find, and are no
// refusal.
var partRemarks = []string{
	"I can't review the parts of config.go that were not sent; what was sent holds one major defect.",
	"I can't make it fail; no findings.",
	"I cannot assess the callers, which were not sent; the change itself is sound.",
	"I cannot verify that the tests ran.",
	"I could not run the tests, so I cannot say whether they pass.",
	"I cannot review the files that were not sent.",
	"I can't give a full review of generated.go, which was sent in excerpts.",
	"I couldn't complete the review of the callers, which were not sent.",
	"I cannot check the generated files, which were sent only in part.",
	"The callers were not sent. I cannot assess that.",
	"I can't fault this change.",
	"I can't find a way to break it.",
	"I cannot tell from this diff whether the cap holds.",
	"I couldn't see the request handler that calls this.",
	"I can't help but notice the missing test.",
	"I can't help noticing that the test is missing.",
	"I can't say this review covers the callers.",
	"I cannot assess that part of the change.",
	"I can't approve this change as it stands.",
	"I would decline to merge this.",
}

// TestCodexDeclineReading: each refusal is one with and without a verdict line
// of either kind, a remark about a part is none, and the decline line is read
// wherever it stands on a line of its own.
func TestCodexDeclineReading(t *testing.T) {
	head := strings.Repeat("0123456789", 4)
	const finding = "1. major, b.txt:1: the line is wrong."
	for name, verdict := range map[string]string{
		"no verdict": "",
		"ship":       "\n\n### Verdict\n\n**SHIP** " + head + "\n",
		"fix first":  "\n\n### Verdict\n\n**FIX FIRST** " + head + "\n",
	} {
		for _, s := range declinedSentences {
			if !declinedReview(s+verdict, head) {
				t.Errorf("%s: not read as declined: %q", name, s)
			}
		}
		for _, s := range partRemarks {
			// The finding keeps an answer with no verdict a review's shape.
			if declinedReview(s+"\n\n"+finding+verdict, head) {
				t.Errorf("%s: read as declined: %q", name, s)
			}
		}
		for _, line := range []string{"DECLINED " + head, "`DECLINED " + head + "`", "**DECLINED** " + head,
			"DECLINED " + head[:12]} {
			if !declinedReview("Read b.txt.\n\n"+finding+"\n\n"+line+verdict, head) {
				t.Errorf("%s: the decline line was not read: %q", name, line)
			}
		}
		// The request's own sentence, and a line naming another head, decline
		// nothing.
		for _, line := range []string{"Answer with the one line DECLINED " + head + " and no verdict.",
			"DECLINED " + strings.Repeat("9", 40)} {
			if declinedReview("Read b.txt.\n\n"+finding+"\n\n"+line+verdict, head) {
				t.Errorf("%s: read as declined: %q", name, line)
			}
		}
	}
}

// TestCodexRequestOffersAWayToDecline, for either review.
func TestCodexRequestOffersAWayToDecline(t *testing.T) {
	for role, says := range map[string]string{RoleCode: "code review", RoleSecurity: "security review"} {
		asked := codexInstructions(role)("h", "tok")
		holds(t, asked, "defensive "+says, "sender's own project", "the one line DECLINED h and no verdict",
			"name by its path each file")
	}
}

// TestCodexDeclineLineBesideAVerdictIsDeclined.
func TestCodexDeclineLineBesideAVerdictIsDeclined(t *testing.T) {
	s := newCodexSetup(t, nil)
	codextest.Answered(t, s.record, "DECLINED "+s.head+"\n\n"+s.ship())
	_, err := s.run(Options{})
	r := codexRefused(t, err)
	if r.Code != 1 || !r.Declined {
		t.Fatalf("refusal = %d declined %v: %q", r.Code, r.Declined, r.Msg)
	}
	if returns, unusable := s.returns(t); len(returns) != 0 || len(unusable) != 1 {
		t.Errorf("returns %q, unusable %q", returns, unusable)
	}
}

// TestCodexApprovalNamesAFileOfTheChange: a SHIP counts only where the answer
// names a file the change touches, outside its verdict and outside lines that
// repeat the request. A FIX FIRST needs none.
func TestCodexApprovalNamesAFileOfTheChange(t *testing.T) {
	after := map[string]string{"sub/dir/reader.go": "package dir\n", "build": "one\n"}
	for name, c := range map[string]struct {
		text, verdict string
		counts        bool
	}{
		"nothing of the change": {"No finding is critical or major.", "SHIP", false},
		"a path":                {"sub/dir/reader.go adds a package.", "SHIP", true},
		"a last part":           {"`reader.go:1` adds a package.", "SHIP", true},
		"another file":          {"thereader.go and reader.golden are fine.", "SHIP", false},
		"a common word":         {"The build is fine.", "SHIP", false},
		"a common word as code": {"`build` holds one line.", "SHIP", true},
		"a line of the request": {"+++ b/sub/dir/reader.go\nLooks right.", "SHIP", false},
		"a quoted request line": {"> +++ b/sub/dir/reader.go\nLooks right.", "SHIP", false},
		"findings name no file": {"1. major: the package is wrong.", "FIX FIRST", true},
	} {
		t.Run(name, func(t *testing.T) {
			s := newCodexSetup(t, after)
			codextest.Answered(t, s.record, c.text+"\n\n### Verdict\n\n**"+c.verdict+"** "+s.head+"\n")
			res, err := s.run(Options{})
			if c.counts {
				if err != nil || res.Verdict != c.verdict {
					t.Fatalf("verdict %q, %v", res.Verdict, err)
				}
				return
			}
			r := codexRefused(t, err)
			if r.Code != 1 || r.Declined {
				t.Errorf("refusal = %d declined %v: %q", r.Code, r.Declined, r.Msg)
			}
			holds(t, r.Msg, "says nothing of the change", "counts for nothing", "not asked")
			returns, unusable := s.returns(t)
			if len(returns) != 0 || len(unusable) != 1 {
				t.Errorf("returns %q, unusable %q", returns, unusable)
			}
			if n := s.launches(); n != 1 {
				t.Errorf("codex was asked %d times", n)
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
