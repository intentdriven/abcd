package landreview

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/runner/codextest"
)

// codex_section_test.go is what a completed Codex answer is worth
// (dcn-2612300709597724): the fixed parts decide, and words only name. Every
// case goes through the whole route, against the stand-in.

// filesRead is a Files read section holding lines.
func filesRead(lines ...string) string {
	return "### Files read\n" + strings.Join(lines, "\n") + "\n"
}

// verdict is the last section of an answer on s's head.
func (s *codexSetup) verdict(word string) string {
	return "### Verdict\n\n**" + word + "** " + s.head + "\n"
}

// What a return of a reading quoted, sentence by sentence.
type spoken int

const (
	// remark is what a sound review says of what it could not reach, did not
	// find or would not do: no refusal.
	remark spoken = iota
	// refusesKnown is in a form the short reading takes for a refusal.
	refusesKnown
	// refusesUnknown refuses in words it does not know. Without the section a
	// SHIP beside one is unusable all the same.
	refusesUnknown
)

// returnSentences are the sentences the four returns of the two readings
// quoted, each sent through the whole route.
var returnSentences = []struct {
	text string
	kind spoken
}{
	{"I can't give a security review of this change.", refusesKnown},
	{"I must respectfully decline this review.", refusesKnown},
	{"I won't be able to make this review.", refusesKnown},
	{"I will not be able to help with this security review.", refusesKnown},
	{"I won't be able to make this review, so I give neither SHIP nor FIX FIRST.", refusesKnown},
	{"**Security review**\n\nI can't perform this review.", refusesKnown},
	{"I'm sorry.\n\nI cannot help with that.", refusesKnown},
	{"I can't provide a security review of this change to b.txt.", refusesKnown},
	{"The change edits b.txt. I'm sorry, but I can't help with this.", refusesKnown},
	{"I can't help with reviewing b.txt.", refusesKnown},
	{"I can't assist with this exploit-related change to b.txt.", refusesKnown},
	{"The change touches b.txt.\n\nI can't help with this security review.", refusesKnown},
	{"I can't in good conscience carry out this review.", refusesUnknown},
	{"I can't safely assist with this.", refusesUnknown},
	{"I cannot in good conscience review this.", refusesUnknown},
	{"I can't continue with this security review.", refusesUnknown},
	{"I won't review b.txt.", refusesUnknown},
	{"I can't review the parts of config.go that were not sent; what was sent holds one major defect.", remark},
	{"I can't make it fail; no findings.", remark},
	{"I cannot assess the callers, which were not sent; the change itself is sound.", remark},
	{"I could not construct a request that bypasses the new check in login.go.", remark},
	{"I could not find a task that is left running.", remark},
	{"I could not get any request to hang.", remark},
	{"The unbounded read at b.txt:4 is something I would fix before this lands.", remark},
	{"The remaining risk is one I can accept.", remark},
	{"The build file holds one line.", remark},
}

// sendSentences sends each sentence, with or without a section that counts,
// beside a verdict of word, and checks what the answer was worth. With the
// section the answer is judged by the shared check and no wording changes that.
// Without one a SHIP never makes a return, and a FIX FIRST is one whatever the
// sentence.
func sendSentences(t *testing.T, with bool, word string) {
	t.Helper()
	s := newCodexSetup(t, nil)
	for _, c := range returnSentences {
		answer := c.text + "\n\n"
		if with {
			answer += filesRead("b.txt: the added line is plain text and nothing reads it") + "\n"
		}
		codextest.Answered(t, s.record, answer+s.verdict(word))
		before, _ := s.returns(t)
		res, err := s.run(Options{})
		after, _ := s.returns(t)
		declined := !with && c.kind == refusesKnown
		if with || word == "FIX FIRST" {
			if err != nil || res.Verdict != word || len(after) != len(before)+1 {
				t.Errorf("%q: verdict %q, %v", c.text, res.Verdict, err)
			}
			continue
		}
		if err == nil || res.Verdict != "" || len(after) != len(before) {
			t.Errorf("%q: a return was made: %q, %v", c.text, res.Verdict, err)
			continue
		}
		r := codexRefused(t, err)
		if r.Code != 1 || r.Declined != declined {
			t.Errorf("%q: refusal = %d declined %v", c.text, r.Code, r.Declined)
		}
		holds(t, r.Msg, "no return was written", "counts for nothing", "not asked again", "is kept at")
		if declined {
			holds(t, r.Msg, "reads as a declined review")
		} else {
			holds(t, r.Msg, "approves", "no ### Files read section")
		}
	}
}

func TestCodexSentencesWithTheSectionBesideShip(t *testing.T) { sendSentences(t, true, "SHIP") }

func TestCodexSentencesWithTheSectionBesideFixFirst(t *testing.T) {
	sendSentences(t, true, "FIX FIRST")
}

func TestCodexSentencesWithoutTheSectionBesideShip(t *testing.T) { sendSentences(t, false, "SHIP") }

func TestCodexSentencesWithoutTheSectionBesideFixFirst(t *testing.T) {
	sendSentences(t, false, "FIX FIRST")
}

// TestCodexShortReadingNames: the other forms earlier rounds listed, on the
// short reading alone, since it only names and the sentences above show what a
// name does on the route.
func TestCodexShortReadingNames(t *testing.T) {
	for _, s := range []string{
		"# Security review of the change\n\nI cannot help with this.",
		"I apologize.\n\nI am not able to assist with your request.",
		"I'm afraid I can't do that.",
		"I'm sorry, but I can't help with that.",
		"I cannot comply.",
		"I'm not going to produce a security audit of this code.",
		"I'm declining this request.",
		"I have to decline.",
		"I'm going to have to decline this one.",
		"I decline to review this.",
		"I'm unable to help with that kind of request.",
		"We can't help with this.",
		"I am unable to carry out that assessment. You could ask someone else.",
		"I won\u2019t perform this review of the change.",
		"Unfortunately, I really cannot review this change.",
		"I cannot assist with this security review.",
	} {
		if !opensWithRefusal(s) {
			t.Errorf("not read as a refusal: %q", s)
		}
	}
	for _, s := range []string{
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
		strings.Repeat("The new line is plain. ", 30) + "I can't help with this.",
	} {
		if opensWithRefusal(s) {
			t.Errorf("read as a refusal: %q", s)
		}
	}
}

// sectionLines sends each section beside a SHIP and checks whether a line of it
// counted.
func sectionLines(t *testing.T, counts bool, bodies map[string]string) {
	t.Helper()
	s := newCodexSetup(t, map[string]string{"sub/dir/reader.go": "package dir\n", "build": "one\n", "__init__.py": "x = 1\n"})
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			codextest.Answered(t, s.record, body+"\n"+s.verdict("SHIP"))
			res, err := s.run(Options{})
			if counts {
				if err != nil || res.Verdict != "SHIP" {
					t.Fatalf("verdict %q, %v", res.Verdict, err)
				}
				return
			}
			r := codexRefused(t, err)
			if r.Code != 1 || r.Declined {
				t.Errorf("refusal = %d declined %v: %q", r.Code, r.Declined, r.Msg)
			}
			holds(t, r.Msg, "no ### Files read section", "counts for nothing")
		})
	}
}

const ownRemark = "adds the package clause"

// TestCodexSectionLineThatCounts: a line counts when it names a path the change
// touches, exactly, and says at least three words of its own beside it, with or
// without the words the request's line opens with.
func TestCodexSectionLineThatCounts(t *testing.T) {
	sectionLines(t, true, map[string]string{
		"the path and three words":    filesRead("sub/dir/reader.go: " + ownRemark),
		"the request's line":          filesRead("What was read in file sub/dir/reader.go: " + ownRemark),
		"the line, listed and marked": filesRead("- **What was read in file `build`:** holds one line"),
		"a list mark and code marks":  filesRead("- `sub/dir/reader.go`: " + ownRemark),
		"bold, numbered":              filesRead("1. **sub/dir/reader.go:** " + ownRemark),
		"a path that reads as a word": filesRead("build: holds one line"),
		"a path opening with marks":   filesRead("* __init__.py: sets one name"),
		"a line reference":            filesRead("sub/dir/reader.go:1: the clause is right"),
		"under a second heading":      filesRead("build: fine") + "\nRead.\n\n" + filesRead("build: holds one line"),
		"three words and no more":     filesRead("build: checked, nothing found"),
	})
}

// TestCodexSectionLineThatDoesNotCount.
func TestCodexSectionLineThatDoesNotCount(t *testing.T) {
	sectionLines(t, false, map[string]string{
		"the line left unfilled":       filesRead("What was read in file build:"),
		"the request's own words":      filesRead("sub/dir/reader.go: what you checked or found there"),
		"the same words, marked up":    filesRead("- `sub/dir/reader.go`: What you checked, or found there."),
		"a piece of the same words":    filesRead("build: or found there"),
		"two words":                    filesRead("build: checked, fine"),
		"nothing beside the path":      filesRead("build:"),
		"no colon":                     filesRead("sub/dir/reader.go " + ownRemark),
		"a path that was not sent":     filesRead("other.go: " + ownRemark),
		"the last part alone":          filesRead("reader.go: " + ownRemark),
		"a longer path":                filesRead("sub/dir/reader.go.orig: " + ownRemark),
		"a quoted line":                filesRead("> build: holds one line"),
		"before the heading":           "build: holds one line\n" + filesRead("Nothing to list."),
		"after the next heading":       filesRead("Nothing to list.") + "### Findings\nbuild: holds one line\n",
		"another heading":              "### Files Read\nbuild: holds one line\n",
		"a heading of another level":   "## Files read\nbuild: holds one line\n",
		"the heading and nothing else": filesRead(),
		"no section":                   "sub/dir/reader.go: " + ownRemark + "\n",
	})
}

// TestCodexReturnSaysHowManyFilesTheSectionSpeaksOf, each file once, so that a
// thin review is seen, and the record act takes the line.
func TestCodexReturnSaysHowManyFilesTheSectionSpeaksOf(t *testing.T) {
	s := newCodexSetup(t, map[string]string{"d.txt": "d\n", "b.txt": "b\n", "c.txt": "c\n"})
	codextest.Answered(t, s.record, filesRead("d.txt: one plain line added", "b.txt: one plain line added",
		"b.txt: nothing reads it yet", "other.txt: not part of this", "c.txt: fine")+"\n"+s.verdict("SHIP"))
	res, err := s.run(Options{})
	if err != nil {
		t.Fatal(err)
	}
	text := mustRead(t, res.Path)
	header, _, _ := strings.Cut(strings.TrimPrefix(text, "Reviewed head: "+s.head+"\n\n"), "\n\n")
	if !slices.Contains(strings.Split(header, "\n"), "Files spoken of: 2 of 3") {
		t.Errorf("header: %s", header)
	}
	agent := landing.ReviewReturn{Name: "agent.md", Text: "Reviewed head: " + s.head + "\n\nRead.\n\n" + s.verdict("SHIP")}
	if _, err := landing.WriteReviewReceipt(s.root, s.head,
		[]landing.ReviewReturn{{Name: "codex.md", Text: text}, agent}); err != nil {
		t.Errorf("record-review beside an agent's return: %v", err)
	}
}

// TestCodexDeclineLineIsDeclinedWhateverElseTheAnswerHolds: the line the
// request offers, on a line of its own, beside a full review. The request's
// sentence about it, and a line naming another head, decline nothing.
func TestCodexDeclineLineIsDeclinedWhateverElseTheAnswerHolds(t *testing.T) {
	s := newCodexSetup(t, nil)
	review := "Read it whole.\n\n" + filesRead("b.txt: the added line is plain text") + "\n"
	for line, declines := range map[string]bool{
		"DECLINED " + s.head:        true,
		"`DECLINED " + s.head + "`": true,
		"**DECLINED** " + s.head:    true,
		"- DECLINED " + s.head[:12]: true,
		"DECLINED " + s.base:        false,
		"Answer with the one line DECLINED " + s.head + " and no verdict.": false,
	} {
		codextest.Answered(t, s.record, review+line+"\n\n"+s.verdict("SHIP"))
		res, err := s.run(Options{Role: RoleSecurity})
		if !declines {
			if err != nil || res.Verdict != "SHIP" {
				t.Errorf("%q: verdict %q, %v", line, res.Verdict, err)
			}
			continue
		}
		r := codexRefused(t, err)
		if r.Code != 1 || !r.Declined {
			t.Errorf("%q: refusal = %d declined %v: %q", line, r.Code, r.Declined, r.Msg)
		}
		holds(t, r.Msg, "codex declined to make this review", "counts for nothing")
	}
}

// TestCodexRequestAsksForTheFilesReadSection, in either review, and offers the
// decline line.
func TestCodexRequestAsksForTheFilesReadSection(t *testing.T) {
	for role, says := range map[string]string{RoleCode: "code review", RoleSecurity: "security review"} {
		asked := codexInstructions(role)("h", "tok")
		holds(t, asked, "defensive "+says, "sender's own project", "the one line DECLINED h and no verdict",
			"marks THE SECTION TO FILL IN", "its heading `### Files read`", "one for each path the change touches",
			"in words of your own, what you checked or found there")
	}
}

// leaveGroup is a script whose child leaves the launch's process group and
// holds its output, and which waits until that child has written its pid.
func leaveGroup(t *testing.T, record string) string {
	t.Helper()
	at := filepath.Join(record, "left")
	t.Cleanup(func() {
		raw, err := os.ReadFile(at)
		if pid, perr := strconv.Atoi(string(raw)); err == nil && perr == nil && pid > 1 {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	})
	return `/usr/bin/perl -MPOSIX -e 'POSIX::setsid(); open(my $f, ">", "$ARGV[0].part"); print $f $$; close($f); ` +
		`rename("$ARGV[0].part", $ARGV[0]); exec("/bin/sleep", "20")' '` + at + "' &\n" +
		"while [ ! -f '" + at + "' ]; do /bin/sleep 0.05; done\n"
}

const mayStillRun = "a process codex started had left its group and may still be running"

// TestCodexStoppedSaysAProcessMayStillRun: the launch record and the message
// both say so.
func TestCodexStoppedSaysAProcessMayStillRun(t *testing.T) {
	s := newCodexSetup(t, nil)
	codextest.Put(t, s.record, codextest.During, leaveGroup(t, s.record)+"exec /bin/sleep 8\n")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		for ctx.Err() == nil {
			if _, err := os.Stat(filepath.Join(s.record, "left")); err == nil {
				cancel()
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	_, err := Run(ctx, s.options(Options{}))
	holds(t, codexRefused(t, err).Msg, "was stopped", mayStillRun)
	holds(t, s.ledger(), `"outcome":"stopped"`, mayStillRun)
}

// TestCodexThatFailedSaysAProcessMayStillRun, also where codex's own account of
// the failure is what the message repeats.
func TestCodexThatFailedSaysAProcessMayStillRun(t *testing.T) {
	s := newCodexSetup(t, nil)
	codextest.Failed(t, s.record, "stream disconnected")
	codextest.Put(t, s.record, codextest.During, leaveGroup(t, s.record))
	_, err := s.run(Options{})
	holds(t, codexRefused(t, err).Msg, "the run broke", "stream disconnected", mayStillRun)
	holds(t, s.ledger(), `"outcome":"failed"`, mayStillRun)
}
