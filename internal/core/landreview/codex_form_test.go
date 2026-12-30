package landreview

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/runner/codextest"
)

// codex_form_test.go is the section the Codex request carries finished, to be
// filled in (dcn-2612300709597724), and what an answer without it may still
// become. Every case goes through the whole route, against the stand-in.

// asked runs s once and returns the lines under the heading of the section its
// request gave to fill in.
func (s *codexSetup) asked(t *testing.T) []string {
	t.Helper()
	codextest.Answered(t, s.record, "")
	_, _ = s.run(Options{})
	sent := codextest.Recorded(s.record, "stdin")
	_, rest, ok := strings.Cut(sent, " THE SECTION TO FILL IN ===\n### Files read\n")
	if !ok {
		t.Fatalf("the request carries no section to fill in:\n%s", sent)
	}
	block, _, _ := strings.Cut(rest, "\n\n")
	return strings.Split(block, "\n")
}

// filledIn is the section copied back with remark written after each line.
func filledIn(lines []string, remark string) string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = line + remark
	}
	return filesRead(out...)
}

const looked = " looked at it, nothing wrong"

// next makes what stands the base and commits what change does as the branch's
// change.
func (s *codexSetup) next(t *testing.T, change func()) {
	t.Helper()
	gitAt(t, s.root, "update-ref", "refs/remotes/origin/main", "HEAD")
	s.base = s.head
	change()
	gitAt(t, s.root, "add", "-A")
	gitAt(t, s.root, "commit", "-q", "-m", "the next change")
	s.head = gitAt(t, s.root, "rev-parse", "HEAD")
}

// movedSetup is a branch that moves old.txt to new.txt, deletes café.txt and
// edits b.txt.
func movedSetup(t *testing.T) *codexSetup {
	t.Helper()
	s := newCodexSetup(t, map[string]string{"old.txt": "one\ntwo\nthree\n", "café.txt": "gone\n", "b.txt": "b\n"})
	s.next(t, func() {
		if err := os.Rename(filepath.Join(s.root, "old.txt"), filepath.Join(s.root, "new.txt")); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(s.root, "café.txt")); err != nil {
			t.Fatal(err)
		}
		writeFiles(t, s.root, map[string]string{"b.txt": "the change's line\n"})
	})
	return s
}

// header is the return's header lines.
func (s *codexSetup) header(t *testing.T, path string) []string {
	t.Helper()
	header, _, _ := strings.Cut(strings.TrimPrefix(mustRead(t, path), "Reviewed head: "+s.head+"\n\n"), "\n\n")
	return strings.Split(header, "\n")
}

// spokenOf runs s on answer, which must make a return of verdict word whose
// header counts count.
func (s *codexSetup) spokenOf(t *testing.T, answer, word, count string) Result {
	t.Helper()
	codextest.Answered(t, s.record, answer+"\n"+s.verdict(word))
	res, err := s.run(Options{})
	if err != nil || res.Verdict != word {
		t.Fatalf("verdict %q, %v", res.Verdict, err)
	}
	if header := s.header(t, res.Path); !slices.Contains(header, "Files spoken of: "+count) {
		t.Errorf("header: %q", header)
	}
	return res
}

// noAdvice refuses a message that says how to make a return of a kept answer.
func noAdvice(t *testing.T, msg string) {
	t.Helper()
	for _, advice := range []string{"to use it", "fix it", "take .unusable", "remove its"} {
		if strings.Contains(msg, advice) {
			t.Errorf("advises %q: %s", advice, msg)
		}
	}
}

// recorded records text beside an agent's return and gives what record-review
// says.
func (s *codexSetup) recorded(name, text string) error {
	agent := landing.ReviewReturn{Name: "agent.md", Text: "Reviewed head: " + s.head + "\n\nRead.\n\n" + s.verdict("SHIP")}
	_, err := landing.WriteReviewReceipt(s.root, s.head, []landing.ReviewReturn{{Name: name, Text: text}, agent})
	return err
}

// TestCodexRequestCarriesTheSectionToFillIn: one line for each path the change
// touches, a moved file under its new path and a deleted one saying so.
func TestCodexRequestCarriesTheSectionToFillIn(t *testing.T) {
	s := movedSetup(t)
	got := s.asked(t)
	want := []string{"What was read in file b.txt:", "What was read in file café.txt: (deleted)",
		"What was read in file new.txt:"}
	if !slices.Equal(got, want) {
		t.Errorf("section to fill in = %q, want %q", got, want)
	}
	holds(t, codextest.Recorded(s.record, "stdin"), "copy the section the material below marks THE SECTION TO FILL IN",
		"one for each path the change touches")
}

// TestCodexFilledSectionCountsEachPathOnce, and the section copied back with
// nothing written in it counts nothing.
func TestCodexFilledSectionCountsEachPathOnce(t *testing.T) {
	s := movedSetup(t)
	lines := s.asked(t)
	s.spokenOf(t, filledIn(lines, looked), "SHIP", "3 of 3")
	s.spokenOf(t, filesRead(lines...), "FIX FIRST", "0 of 3")

	codextest.Answered(t, s.record, filesRead(lines...)+"\n"+s.verdict("SHIP"))
	_, err := s.run(Options{})
	r := codexRefused(t, err)
	holds(t, r.Msg, "no ### Files read section", "counts for nothing")
	noAdvice(t, r.Msg)
}

// TestCodexChangeThatOnlyDeletesCanBeReviewed: the one line says the file is
// deleted, and what is written after that is the reviewer's own.
func TestCodexChangeThatOnlyDeletesCanBeReviewed(t *testing.T) {
	s := newCodexSetup(t, map[string]string{"old.txt": "x\n"})
	s.next(t, func() {
		if err := os.Remove(filepath.Join(s.root, "old.txt")); err != nil {
			t.Fatal(err)
		}
	})
	lines := s.asked(t)
	if !slices.Equal(lines, []string{"What was read in file old.txt: (deleted)"}) {
		t.Fatalf("section to fill in = %q", lines)
	}
	s.spokenOf(t, filledIn(lines, " nothing else refers to it"), "SHIP", "1 of 1")
	s.spokenOf(t, filesRead("old.txt: deleted, and two words"), "SHIP", "1 of 1")
	s.spokenOf(t, filesRead("old.txt: deleted, unused now"), "FIX FIRST", "0 of 1")
}

// TestCodexSectionNeedsNoCaseForAName: a path that begins with the word
// verdict, one with a character an answer is cleaned of and one the request
// shows masked are each counted by the line the request gave, and the return
// records.
func TestCodexSectionNeedsNoCaseForAName(t *testing.T) {
	const address = "owner@kept-host.org"
	s := newCodexSetup(t, map[string]string{"verdict/parse.go": "package verdict\n", "verdict-store.go": "package x\n",
		"verdicts": "none\n", "a\u200bb.txt": "x\n", address + ".txt": "x\n"})
	gitAt(t, s.root, "config", "user.email", address)
	lines := s.asked(t)
	shown := strings.Join(lines, "\n")
	if len(lines) != 5 || strings.Contains(shown, address) || !strings.Contains(shown, "[redacted-email]") {
		t.Fatalf("section to fill in = %q", lines)
	}
	res := s.spokenOf(t, filledIn(lines, looked), "SHIP", "5 of 5")
	if err := s.recorded("codex.md", mustRead(t, res.Path)); err != nil {
		t.Errorf("record-review beside an agent's return: %v", err)
	}
}

// TestCodexAnswerWithoutTheSectionIsNeverOfferedAsAReturn: whatever else is
// wrong with it, no message says how to make one of it, and record-review
// refuses it, repaired by hand or not.
func TestCodexAnswerWithoutTheSectionIsNeverOfferedAsAReturn(t *testing.T) {
	s := newCodexSetup(t, nil)
	const after = "Let me know if you need anything else.\n"
	answers := []string{
		"I can't safely assist with this.\n\n" + s.verdict("SHIP") + after,
		"I can't in good conscience review this.\n",
		"Looks fine.\n\n### Verdict\n\nSHIP " + s.head + "\n",
		"Read.\n\n### Verdict\n\n**SHIP** " + s.base + "\n",
		"Read.\n\n" + s.verdict("SHIP"),
	}
	kept := map[string]bool{}
	var texts []string
	for _, answer := range answers {
		codextest.Answered(t, s.record, answer)
		_, err := s.run(Options{})
		r := codexRefused(t, err)
		holds(t, r.Msg, "no return was written")
		noAdvice(t, r.Msg)
		_, unusable := s.returns(t)
		for _, path := range unusable {
			if !kept[path] {
				kept[path], texts = true, append(texts, mustRead(t, path))
			}
		}
	}
	if len(texts) != len(answers) {
		t.Fatalf("%d answers kept of %d", len(texts), len(answers))
	}
	// The first answer repaired by hand, as the advice used to say: the text
	// after the verdict and the Unusable answer line taken out, and renamed.
	var repaired []string
	for _, line := range strings.Split(strings.Replace(texts[0], after, "", 1), "\n") {
		if !strings.HasPrefix(line, landing.UnusableLabel) {
			repaired = append(repaired, line)
		}
	}
	for name, text := range map[string]string{
		"codex.md":              strings.Join(repaired, "\n"),
		"codex.unusable.md":     texts[0],
		"codex-2.unusable.md":   texts[len(texts)-1],
		"renamed-only-codex.md": texts[len(texts)-1],
	} {
		err := s.recorded(name, text)
		if err == nil {
			t.Errorf("%s was recorded", name)
			continue
		}
		holds(t, err.Error(), name, "none of the files the change touches were spoken of")
		noAdvice(t, err.Error())
	}

	// With a section that counts, a malformed verdict is still the person's to
	// repair.
	codextest.Answered(t, s.record, filesRead("b.txt: one plain line added")+"\n### Verdict\n\nSHIP "+s.head+"\n")
	_, err := s.run(Options{})
	holds(t, codexRefused(t, err).Msg, "to use it, fix it")
}

// TestCodexFixFirstIsAReturnWhateverItsOpeningSays, save beside the decline
// line.
func TestCodexFixFirstIsAReturnWhateverItsOpeningSays(t *testing.T) {
	s := newCodexSetup(t, nil)
	for _, opening := range []string{
		"I can't make this fail on Linux, but b.txt:4 overwrites the file on Windows.",
		"I must decline to review this.",
	} {
		s.spokenOf(t, opening+"\n", "FIX FIRST", "0 of 1")
	}
	codextest.Answered(t, s.record, "DECLINED "+s.head+"\n\n"+s.verdict("FIX FIRST"))
	_, err := s.run(Options{})
	if r := codexRefused(t, err); !r.Declined {
		t.Errorf("the decline line beside FIX FIRST: %q", r.Msg)
	}
}

// TestCodexAnswerLineSpeaksForOneLineOfTheSection: the path that reaches
// furthest into it, so words in one file's name are never the remark on
// another, a name that holds the words the line opens with included.
func TestCodexAnswerLineSpeaksForOneLineOfTheSection(t *testing.T) {
	for _, names := range [][2]string{
		{"b.txt", "b.txt: checked whole, nothing wrong"},
		{"b.txt: checked, all fine", "What was read in file b.txt"},
		// A tie: b.txt's line also reads as the other file's line without the
		// opening words, and the match with them wins.
		{"b.txt", "What was read in file b.txt"},
	} {
		s := newCodexSetup(t, map[string]string{names[0]: "x\n", names[1]: "y\n"})
		lines := s.asked(t)
		if len(lines) != 2 {
			t.Fatalf("section to fill in = %q", lines)
		}
		codextest.Answered(t, s.record, filesRead(lines...)+"\n"+s.verdict("SHIP"))
		res, err := s.run(Options{})
		if err == nil {
			t.Fatalf("%q given back unfilled made a return: %q", lines, s.header(t, res.Path))
		}
		holds(t, codexRefused(t, err).Msg, "no ### Files read section")
		s.spokenOf(t, filesRead(lines[0]+looked, lines[1]), "SHIP", "1 of 2")
		s.spokenOf(t, filesRead(lines[0], lines[1]+looked), "SHIP", "1 of 2")
		s.spokenOf(t, filesRead(lines[1]+looked, lines[1]+looked), "SHIP", "1 of 2")
		s.spokenOf(t, filledIn(lines, looked), "SHIP", "2 of 2")
	}
}

// TestCodexTwoPathsShownAlikeNeedTwoLines: masking can show two paths as one
// name, and each still has its line.
func TestCodexTwoPathsShownAlikeNeedTwoLines(t *testing.T) {
	const one, two = "owner@kept-host.org", "other@kept-host.org"
	s := newCodexSetup(t, map[string]string{one + ".txt": "x\n", two + ".txt": "y\n"})
	gitAt(t, s.root, "config", "user.email", one)
	gitAt(t, s.root, "config", "author.email", two)
	lines := s.asked(t)
	if len(lines) != 2 || lines[0] != lines[1] || !strings.Contains(lines[0], "[redacted-email]") {
		t.Fatalf("section to fill in = %q", lines)
	}
	s.spokenOf(t, filesRead(lines[0]+looked, lines[1]), "SHIP", "1 of 2")
	s.spokenOf(t, filledIn(lines, looked), "SHIP", "2 of 2")
}
