package docfidelity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const falseLine = "Capture prints YAML."

func holdWithDraft() fixedReviewer {
	return fixedReviewer{Status: ReviewHold, Commit: "c1", Findings: []Sentence{{
		Doc: DocBrief, Chapter: "06-capture.md", Sentence: falseLine,
		Replacement: "Capture prints JSON.", Evidence: "cli.go:1 prints JSON",
	}}}
}

func lagging() Inputs {
	in := fixture()
	in.Chapters["06-capture.md"] += falseLine + "\n"
	return in
}

// The judge proposes the reviewer's drafted edit and never applies it.
func TestJudgeProposesTheDraftedEditAndStillRefuses(t *testing.T) {
	v := judge(lagging(), holdWithDraft(), false)
	if !v.Refuse {
		t.Fatal("a confirmed false sentence with a draft did not refuse before it was applied")
	}
	if len(v.Proposed) != 1 || v.Proposed[0].Replacement != "Capture prints JSON." {
		t.Fatalf("the drafted edit is not proposed: %+v", v.Proposed)
	}
}

// ac-5: applied and flagged, the change proceeds and says what was applied.
func TestAnAppliedAndFlaggedEditLetsTheChangeProceed(t *testing.T) {
	in := lagging()
	in.Chapters["06-capture.md"] = strings.Replace(in.Chapters["06-capture.md"], falseLine, "Capture prints JSON.", 1)
	in.Flags = []Flag{{Chapter: "06-capture.md", Sentence: falseLine, Replacement: "Capture prints JSON."}}
	v := judge(in, holdWithDraft(), false)
	if v.Refuse {
		t.Fatalf("an applied and flagged edit still refused: %v", v.Reasons)
	}
	if len(v.Applied) != 1 {
		t.Fatalf("the applied edit is not reported for review: %+v", v)
	}
}

// ac-5's other half: no path completes with the brief lagging and no flag.
func TestAnEditWithoutAFlagStillRefuses(t *testing.T) {
	in := lagging()
	in.Chapters["06-capture.md"] = strings.Replace(in.Chapters["06-capture.md"], falseLine, "Capture prints JSON.", 1)
	if v := judge(in, holdWithDraft(), false); !v.Refuse {
		t.Fatal("an unflagged edit let the change proceed")
	}
	flagged := lagging() // flagged, but the chapter still carries the sentence
	flagged.Flags = []Flag{{Chapter: "06-capture.md", Sentence: falseLine, Replacement: "Capture prints JSON."}}
	if v := judge(flagged, holdWithDraft(), false); !v.Refuse {
		t.Fatal("a flag with the sentence still in the chapter let the change proceed")
	}
}

func TestApplyWritesTheChapterAndTheFlag(t *testing.T) {
	root := armedRepo(t)
	write(t, root, ChaptersDir+"/06-capture.md", "### `abcd capture`\n\n"+falseLine+" It lists.\n")
	edits := []Edit{{Chapter: "06-capture.md", Sentence: falseLine, Replacement: "Capture prints JSON.", Evidence: "cli.go:1"}}
	flags, err := Apply(root, edits, "c1", at)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(root, ChaptersDir, "06-capture.md"))
	if strings.Contains(string(data), falseLine) || !strings.Contains(string(data), "Capture prints JSON. It lists.") {
		t.Fatalf("the chapter was not edited:\n%s", data)
	}
	if len(flags) != 1 {
		t.Fatalf("flags = %+v", flags)
	}
	in, err := ReadInputs(root, tree, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(in.Flags) != 1 || in.Flags[0].Sentence != falseLine || in.Flags[0].Commit != "c1" {
		t.Fatalf("the flag was not recorded: %+v", in.Flags)
	}
}

// TestApplyTwiceAppliesOnce: a replacement that begins with the sentence it
// replaces still carries that sentence once applied, so a second apply of the
// same edits must read the edit as applied and write nothing, rather than
// doubling the clause and the flag (iss-2611040337050157).
func TestApplyTwiceAppliesOnce(t *testing.T) {
	root := armedRepo(t)
	write(t, root, ChaptersDir+"/06-capture.md", "### `abcd capture`\n\n"+falseLine+" It lists.\n")
	replacement := falseLine + " It also prints JSON."
	edits := []Edit{{Chapter: "06-capture.md", Sentence: falseLine, Replacement: replacement, Evidence: "cli.go:1"}}
	if flags, err := Apply(root, edits, "c1", at); err != nil || len(flags) != 1 {
		t.Fatalf("first apply: flags %+v, err %v", flags, err)
	}
	first, _ := os.ReadFile(filepath.Join(root, ChaptersDir, "06-capture.md"))
	firstFlags, _ := os.ReadFile(filepath.Join(root, FlagsPath))
	flags, err := Apply(root, edits, "c1", at)
	if err != nil {
		t.Fatalf("second apply: %v", err)
	}
	if len(flags) != 0 {
		t.Fatalf("the second apply reported new flags: %+v", flags)
	}
	data, _ := os.ReadFile(filepath.Join(root, ChaptersDir, "06-capture.md"))
	if n := strings.Count(string(data), replacement); n != 1 || string(data) != string(first) {
		t.Fatalf("the chapter carries the replacement %d times after a second apply:\n%s", n, data)
	}
	if got, _ := os.ReadFile(filepath.Join(root, FlagsPath)); string(got) != string(firstFlags) {
		t.Fatalf("the second apply rewrote the flags file:\n%s", got)
	}
	in, err := ReadInputs(root, tree, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(in.Flags) != 1 {
		t.Fatalf("the flags file holds %d flags after two applies, want 1: %+v", len(in.Flags), in.Flags)
	}
}

// TestApplyFlagsEveryEditItWrites: a flag names the edit's replacement as well
// as its sentence and commit, so a second, different edit to the same sentence
// at the same commit is flagged too, whether it comes in the same apply or in a
// later one.
func TestApplyFlagsEveryEditItWrites(t *testing.T) {
	body := "### `abcd capture`\n\n" + falseLine + " It lists.\n"
	before := Edit{Chapter: "06-capture.md", Sentence: falseLine, Replacement: "Before. " + falseLine, Evidence: "cli.go:1"}
	after := Edit{Chapter: "06-capture.md", Sentence: falseLine, Replacement: falseLine + " After.", Evidence: "cli.go:2"}
	check := func(t *testing.T, root string, want int) {
		t.Helper()
		in, err := ReadInputs(root, tree, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(in.Flags) != want {
			t.Fatalf("the flags file holds %d flags, want %d: %+v", len(in.Flags), want, in.Flags)
		}
		for _, e := range []Edit{before, after} {
			named := false
			for _, f := range in.Flags {
				named = named || (f.Sentence == e.Sentence && f.Replacement == e.Replacement && f.Commit == "c1")
			}
			if !named {
				t.Fatalf("no flag names the written edit %q: %+v", e.Replacement, in.Flags)
			}
		}
	}
	t.Run("one apply", func(t *testing.T) {
		root := armedRepo(t)
		write(t, root, ChaptersDir+"/06-capture.md", body)
		flags, err := Apply(root, []Edit{before, after}, "c1", at)
		if err != nil {
			t.Fatal(err)
		}
		if len(flags) != 2 {
			t.Fatalf("Apply reported %d flags for two written edits: %+v", len(flags), flags)
		}
		check(t, root, 2)
	})
	t.Run("two applies at one commit", func(t *testing.T) {
		root := armedRepo(t)
		write(t, root, ChaptersDir+"/06-capture.md", body)
		if _, err := Apply(root, []Edit{before}, "c1", at); err != nil {
			t.Fatal(err)
		}
		flags, err := Apply(root, []Edit{after}, "c1", at)
		if err != nil {
			t.Fatal(err)
		}
		if len(flags) != 1 {
			t.Fatalf("the second apply wrote a new edit and reported %d flags: %+v", len(flags), flags)
		}
		check(t, root, 2)
	})
}

// TestTheGateReadsAnAppliedPrefixReplacementAsApplied: once Apply has written
// a replacement that begins with its sentence, the gate reads the finding as
// applied and lets the change proceed, by the same rule Apply skips it by, so
// the gate never points at an --apply that has nothing left to do.
func TestTheGateReadsAnAppliedPrefixReplacementAsApplied(t *testing.T) {
	root := armedRepo(t)
	write(t, root, ChaptersDir+"/06-capture.md", "### `abcd capture`\n\n"+falseLine+" It lists.\n")
	replacement := falseLine + " It also prints JSON."
	review := fixedReviewer{Status: ReviewHold, Commit: "c1", Findings: []Sentence{{
		Doc: DocBrief, Chapter: "06-capture.md", Sentence: falseLine, Replacement: replacement, Evidence: "cli.go:1",
	}}}
	in, err := ReadInputs(root, tree, nil)
	if err != nil {
		t.Fatal(err)
	}
	v := judge(in, review, false)
	if !v.Refuse || len(v.Proposed) != 1 {
		t.Fatalf("before the apply the gate did not refuse and propose the edit: %+v", v)
	}
	if _, err := Apply(root, v.Proposed, "c1", at); err != nil {
		t.Fatal(err)
	}
	if in, err = ReadInputs(root, tree, nil); err != nil {
		t.Fatal(err)
	}
	v = judge(in, review, false)
	if v.Refuse || len(v.Applied) != 1 || len(v.Proposed) != 0 {
		t.Fatalf("after the apply the gate still reads the edit as unapplied: refuse=%v applied=%d proposed=%d %v",
			v.Refuse, len(v.Applied), len(v.Proposed), v.Reasons)
	}
	// The sentence standing again outside the replacement is a lagging brief.
	write(t, root, ChaptersDir+"/06-capture.md", "### `abcd capture`\n\n"+replacement+" It lists.\n\n"+falseLine+"\n")
	if in, err = ReadInputs(root, tree, nil); err != nil {
		t.Fatal(err)
	}
	if v = judge(in, review, false); !v.Refuse || len(v.Applied) != 0 {
		t.Fatalf("the sentence standing outside the replacement read as applied: %+v", v)
	}
}

// TestApplyRefusesASentenceStandingOutsideItsReplacement: a chapter that
// carries the replacement and, on another line, the sentence on its own is not
// read as applied; the apply refuses (the sentence stands twice) and writes
// nothing.
func TestApplyRefusesASentenceStandingOutsideItsReplacement(t *testing.T) {
	root := armedRepo(t)
	replacement := falseLine + " It also prints JSON."
	body := "### `abcd capture`\n\n" + replacement + "\n\n" + falseLine + "\n"
	write(t, root, ChaptersDir+"/06-capture.md", body)
	edits := []Edit{{Chapter: "06-capture.md", Sentence: falseLine, Replacement: replacement, Evidence: "cli.go:1"}}
	if flags, err := Apply(root, edits, "c1", at); err == nil {
		t.Fatalf("applied over a sentence standing outside its replacement: flags %+v", flags)
	}
	if got, _ := os.ReadFile(filepath.Join(root, ChaptersDir, "06-capture.md")); string(got) != body {
		t.Fatalf("the chapter changed: %q", got)
	}
	if _, err := os.Stat(filepath.Join(root, FlagsPath)); !os.IsNotExist(err) {
		t.Fatal("a refused apply recorded a flag")
	}
}

func TestApplyRefusesAnAmbiguousOrAbsentSentenceAndWritesNothing(t *testing.T) {
	for name, body := range map[string]string{
		"absent":    "### `abcd capture`\n",
		"ambiguous": falseLine + "\n" + falseLine + "\n",
	} {
		t.Run(name, func(t *testing.T) {
			root := armedRepo(t)
			write(t, root, ChaptersDir+"/06-capture.md", body)
			edits := []Edit{{Chapter: "06-capture.md", Sentence: falseLine, Replacement: "x."}}
			if _, err := Apply(root, edits, "c1", at); err == nil {
				t.Fatal("applied")
			}
			if _, err := os.Stat(filepath.Join(root, FlagsPath)); !os.IsNotExist(err) {
				t.Fatal("a refused apply recorded a flag")
			}
		})
	}
	t.Run("sentence spanning lines", func(t *testing.T) {
		root := armedRepo(t)
		body := "# Capture\n\n### `abcd capture`\n\nBody line one.\nBody line two.\n"
		write(t, root, ChaptersDir+"/06-capture.md", body)
		edits := []Edit{{Chapter: "06-capture.md", Sentence: "### `abcd capture`\n\nBody line one.\nBody line two.\n", Replacement: "gone"}}
		if _, err := Apply(root, edits, "c1", at); err == nil {
			t.Fatal("applied a sentence spanning lines")
		}
		if got, _ := os.ReadFile(filepath.Join(root, ChaptersDir, "06-capture.md")); string(got) != body {
			t.Fatalf("the chapter changed: %q", got)
		}
		if _, err := os.Stat(filepath.Join(root, FlagsPath)); !os.IsNotExist(err) {
			t.Fatal("a refused apply recorded a flag")
		}
	})
	t.Run("chapter outside the surfaces directory", func(t *testing.T) {
		root := armedRepo(t)
		if _, err := Apply(root, []Edit{{Chapter: "../../../README.md", Sentence: "a", Replacement: "b"}}, "c1", at); err == nil {
			t.Fatal("applied outside the chapters")
		}
	})
}

// TestApplyWritesNothingThroughALinkedDirectory: with the shared working tier
// a symlink to a directory outside the repository, the apply refuses before
// any write, so neither the flag ledger lands there nor the chapter is edited
// without its flag; with the chapters directory linked out, the chapter there
// is neither read nor rewritten.
func TestApplyWritesNothingThroughALinkedDirectory(t *testing.T) {
	edits := []Edit{{Chapter: "06-capture.md", Sentence: falseLine, Replacement: "Capture prints JSON.", Evidence: "cli.go:1"}}
	body := "### `abcd capture`\n\n" + falseLine + " It lists.\n"

	t.Run("the working tier", func(t *testing.T) {
		root, outside := armedRepo(t), t.TempDir()
		write(t, root, ChaptersDir+"/06-capture.md", body)
		if err := os.Symlink(outside, filepath.Join(root, ".abcd", "work")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		if _, err := Apply(root, edits, "c1", at); err == nil {
			t.Fatal("the apply wrote its flag through a linked working tier")
		}
		if entries, _ := os.ReadDir(outside); len(entries) != 0 {
			t.Fatalf("the apply created %d entries outside the repository", len(entries))
		}
		if data, _ := os.ReadFile(filepath.Join(root, ChaptersDir, "06-capture.md")); string(data) != body {
			t.Fatalf("the chapter was edited without its flag:\n%s", data)
		}
	})
	t.Run("the chapters directory", func(t *testing.T) {
		root, outside := armedRepo(t), t.TempDir()
		write(t, outside, "06-capture.md", body)
		chapters := filepath.Join(root, filepath.FromSlash(ChaptersDir))
		if err := os.RemoveAll(chapters); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, chapters); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		if _, err := Apply(root, edits, "c1", at); err == nil {
			t.Fatal("the apply edited a chapter through a linked chapters directory")
		}
		if data, _ := os.ReadFile(filepath.Join(outside, "06-capture.md")); string(data) != body {
			t.Fatalf("the chapter outside the repository was rewritten:\n%s", data)
		}
	})
}
