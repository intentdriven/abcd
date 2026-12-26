package autonomy

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/localtier"
)

// owedread_notes_test.go — where a read fails of the runs' lanes, of the
// release holds, of the release reservations' listing, or of what git says a
// branch shares with a queued pull request, what the note says of that failure
// takes nothing from the error.

// spaced stands in these tests for a file's name and for an error's text.
const spaced = "a name of several words"

// noteTexts returns, by name, texts the stop check builds from owed.
func noteTexts(t *testing.T, rec *Record, owed Owed, now time.Time) map[string]string {
	t.Helper()
	more := owed
	more.Items = append([]OwedItem{behindPR}, owed.Items...)
	st := SessionState{Under: rec.Start}
	capped := SessionState{Under: rec.Start, Blocks: 1}
	past := StopInput{StopHookActive: true, Cap: 1}
	return map[string]string{
		"the owed text":         judgeAt(t, rec, more, StopInput{}, st, now).Reason,
		"the row 7 block":       judgeAt(t, rec, owed, StopInput{}, st, now).Reason,
		"the line of a let-go":  judgeAt(t, rec, owed, StopInput{SessionCrons: wakeTen}, st, now).SystemMessage,
		"owed, past the cap":    judgeAt(t, rec, more, past, capped, now).SystemMessage,
		"nothing, past the cap": judgeAt(t, rec, owed, past, capped, now).SystemMessage,
		"the present line":      judgeAt(t, nil, more, StopInput{}, SessionState{}, now).SystemMessage,
	}
}

// TestLaneNoteIsInAbcdsWords: where the runs' lanes are not read, the note says
// so and why in general terms, and neither it nor any text made from it names
// what git tracks or repeats what git said.
func TestLaneNoteIsInAbcdsWords(t *testing.T) {
	const run = "run-0000000000000001"
	const gitSaid = "fatal: " + spaced
	for name, c := range map[string]struct {
		lay  func(f *fx)
		want string
	}{
		"git tracks a file there": {
			lay: func(f *fx) {
				rel := runRelDir + "/" + run + "/" + spaced + ".md"
				if err := os.WriteFile(filepath.Join(f.root, filepath.FromSlash(rel)), []byte("x\n"), 0o600); err != nil {
					f.t.Fatal(err)
				}
				f.git("add", "-f", "--", rel)
				f.git("commit", "-q", "-m", "carry a file under a run")
			},
			want: "the runs' lanes were not read: git tracks something where abcd keeps local state",
		},
		"git cannot say": {
			lay: func(f *fx) {
				arm, _ := gitFailing(f.t, "*ls-files*", gitSaid)
				arm(true)
			},
			want: "the runs' lanes were not read: git could not say what it tracks",
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFx(t)
			o := f.opts()
			o.Record = f.awayRecord(false)
			if err := os.MkdirAll(filepath.Join(f.root, filepath.FromSlash(runRelDir), run), 0o700); err != nil {
				t.Fatal(err)
			}
			c.lay(f)
			owed := f.readWith(o)
			notes := strings.Join(owed.Notes, "\n")
			texts := noteTexts(t, o.Record, owed, f.now)
			texts["the notes"] = notes
			for where, text := range texts {
				if strings.Contains(text, spaced) || strings.Contains(text, "exit status") {
					t.Errorf("%s repeats a name or an error: %q", where, text)
				}
			}
			if !slices.Contains(owed.Notes, c.want) || !slices.Contains(owed.Unread, c.want) {
				t.Errorf("notes %q unread %q; want the note %q in both", notes, owed.Unread, c.want)
			}
			if !strings.Contains(texts["the row 7 block"], "the runs' lanes were not read") {
				t.Errorf("the row 7 block does not say the lanes were not read: %q", texts["the row 7 block"])
			}
		})
	}
}

// TestReleaseHoldNotesAreInAbcdsWords: a release hold that cannot be read, here
// or for a worktree, and a listing of the release reservations that fails, are
// each said with no error's text.
func TestReleaseHoldNotesAreInAbcdsWords(t *testing.T) {
	tracked := &localtier.Refused{Rel: "x", Paths: []string{spaced}}
	other := errors.New("reading the reservations: " + spaced)
	failing := func(f *fx, only string, err error) ReadOptions {
		o := f.opts()
		o.Record = f.awayRecord(false)
		o.MergeHold = func(ctx context.Context, root string, now time.Time) (claim.MergeHold, error) {
			if only == "" || sameDir(root, only) {
				return claim.MergeHold{}, err
			}
			return claim.MergeHoldsContext(ctx, root, now, claim.Options{Home: f.home, Now: func() time.Time { return now }})
		}
		return o
	}
	check := func(t *testing.T, owed Owed, want string) {
		t.Helper()
		notes := strings.Join(owed.Notes, " | ")
		if !strings.Contains(notes, want) || strings.Contains(notes, spaced) {
			t.Errorf("want %q and no error's text: %s", want, describe(owed))
		}
	}
	for name, c := range map[string]struct {
		err  error
		want string
	}{
		"a tracked file":  {tracked, "could not be read (git tracks something where abcd keeps local state)"},
		"any other error": {other, "could not be read (the read failed)"},
	} {
		t.Run(name, func(t *testing.T) {
			f := heldFx(t)
			f.cutByQuinn()
			check(t, f.readWith(failing(f, "", c.err)), "the release holds as last fetched "+c.want)
		})
		t.Run(name+", for a worktree", func(t *testing.T) {
			f, w := storeArmingFx(t)
			f.cutByQuinn()
			owed := f.readWith(failing(f, w, c.err))
			check(t, owed, "for the worktree ")
			check(t, owed, strings.TrimPrefix(c.want, "could not be read "))
		})
	}
	t.Run("the reservations not listed", func(t *testing.T) {
		f := heldFx(t)
		f.cutByQuinn()
		arm, failed := gitFailing(t, "*for-each-ref\\ --count=*", "fatal: "+spaced)
		o := f.opts()
		o.Record = f.awayRecord(false)
		arm(true)
		owed := f.readWith(o)
		if failed() == 0 {
			t.Fatal("the count of release reservations was never failed; the test proves nothing")
		}
		check(t, owed, "the release reservations as last fetched could not be listed, so the arming of #2 (feat/a)")
	})
}

// TestQueueNotesAreInAbcdsWords: a shared-commit read git fails is said with no
// error's text, and the default branch's name is one word where the armed
// listing's answer does not read.
func TestQueueNotesAreInAbcdsWords(t *testing.T) {
	t.Run("the shared commits", func(t *testing.T) {
		f := newFx(t)
		f.forge.rules = queueRules
		f.stack()
		base := pr(1, "feat/base", "main", "alice")
		base.HeadRefOid = f.head("feat/base")
		top := pr(2, "feat/top", "main", "alice")
		top.HeadRefOid = f.head("feat/top")
		top.MergeStateStatus = "BEHIND"
		f.forge.prs = []fakePR{base, top}
		f.forge.queued = []int{1}
		f.forge.queuedHeads = map[int]string{1: f.head("feat/base")}
		f.forge.defHead = f.head("main")
		o := f.opts()
		o.Record = f.awayRecord(false)
		arm, failed := gitFailing(t, "*merge-base\\ --all*", "fatal: "+spaced)
		arm(true)
		owed := f.readWith(o)
		if failed() == 0 {
			t.Fatal("the shared-commit read was never failed; the test proves nothing")
		}
		notes := strings.Join(owed.Notes, " | ")
		if !strings.Contains(notes, "what it shares with #1, which git could not say") || strings.Contains(notes, spaced) {
			t.Errorf("want the share said unread with no error's text: %s", describe(owed))
		}
	})

	t.Run("the armed listing", func(t *testing.T) {
		// The space in this name is a Unicode one.
		base := "two\u2003words"
		forge := func(context.Context, string, ...string) (string, error) { return "{}", nil }
		got := readArmedInto(context.Background(), forge, t.TempDir(), base, time.Second)
		if !strings.HasSuffix(got.unread, "into two?words") {
			t.Errorf("the default branch's name is not one word: %q", got.unread)
		}
	})
}
