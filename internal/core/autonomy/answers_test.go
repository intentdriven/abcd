package autonomy

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/mode"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gittest"
)

// answersCopies is a managed main checkout and a linked worktree of it, each
// with its own local tier.
func answersCopies(t *testing.T) (main, linked string) {
	t.Helper()
	main, _ = managedCopy(t)
	linked = filepath.Join(t.TempDir(), "lane")
	gittest.OpenRepo(t, main).Git("worktree", "add", "-q", "-b", "lane", linked)
	linked, err := filepath.EvalSymlinks(linked)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(linked, ".abcd", ".work.local"), 0o700); err != nil {
		t.Fatal(err)
	}
	return main, linked
}

// TestAnswersLogRecordsModeBack (spc-2610040741034208 step 8): the queued
// steps `abcd mode back` hands back are each one line of the answers log in
// the main checkout's local tier, whichever working copy ends the mode, named
// by a key and never by the step's words; the reader gives them back,
// newest first, and writes nothing.
func TestAnswersLogRecordsModeBack(t *testing.T) {
	main, linked := answersCopies(t)
	now := time.Date(2026, 12, 4, 21, 30, 0, 0, time.UTC)
	words := []string{"push the release branch", "merge the docs pull request"}
	rec := &Record{Queue: []QueuedStep{{Step: words[0], At: now.Add(-time.Hour)}, {Step: words[1], At: now.Add(-time.Minute)}}}
	answers := ModeBackAnswers(BackResult{State: "away", Record: rec, Queued: rec.Queue})
	if len(answers) != 2 {
		t.Fatalf("mode back hands back %d answers, want one per queued step: %+v", len(answers), answers)
	}
	// A record kept fitted lets its oldest queued step go after back printed
	// it: that step is still handed back, so it still has its line.
	fitted := ModeBackAnswers(BackResult{State: "lapsed", Record: &Record{Queue: rec.Queue[1:]}, Queued: rec.Queue})
	if len(fitted) != 2 || fitted[0].Subject != queuedStepKey(rec.Queue[0]) {
		t.Errorf("a step the fitted record let go has no line: %+v", fitted)
	}
	if err := RecordAnswers(linked, now, answers...); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(main, filepath.FromSlash(AnswersRelPath)))
	if err != nil {
		t.Fatalf("the answers log is not in the main checkout's local tier: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(linked, filepath.FromSlash(AnswersRelPath))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the linked worktree's own tier holds an answers log: %v", err)
	}
	if n := bytes.Count(raw, []byte("\n")); n != 2 {
		t.Fatalf("the log holds %d lines, want 2:\n%s", n, raw)
	}
	for _, w := range words {
		if bytes.Contains(raw, []byte(w)) || bytes.Contains(raw, []byte(strings.Fields(w)[0])) {
			t.Errorf("the log carries the step's words %q:\n%s", w, raw)
		}
	}
	got, err := readAnswers(linked)
	if err != nil {
		t.Fatal(err)
	}
	if got.Unread != 0 || len(got.Entries) != 2 {
		t.Fatalf("the reader gives %d entries, %d unread: %+v", len(got.Entries), got.Unread, got)
	}
	for i, a := range got.Entries {
		if a.Verb != AnswerVerbModeBack || a.Role != string(mode.Facilitator) || a.Outcome != AnswerHandedBack ||
			!a.At.Equal(now) || a.Wording != 0 || !strings.HasPrefix(a.Subject, "step-") {
			t.Errorf("entry %d = %+v", i, a)
		}
	}
	keys := map[string]bool{queuedStepKey(rec.Queue[0]): true, queuedStepKey(rec.Queue[1]): true}
	if len(keys) != 2 || !keys[got.Entries[0].Subject] || !keys[got.Entries[1].Subject] || got.Entries[0].Subject == got.Entries[1].Subject {
		t.Errorf("each line names its queued step by the step's own key: %+v, keys %v", got.Entries, keys)
	}
	if k := queuedStepKey(rec.Queue[0]); k != queuedStepKey(QueuedStep{Step: words[0], At: now.Add(-time.Hour)}) {
		t.Errorf("a queued step's key is not stable: %s", k)
	}
	// Nothing ended, nothing handed back: no line.
	if a := ModeBackAnswers(BackResult{State: "none", Record: rec}); len(a) != 0 {
		t.Errorf("a back that ended nothing hands back %d answers", len(a))
	}
	after, _ := os.ReadFile(filepath.Join(main, filepath.FromSlash(AnswersRelPath)))
	if !bytes.Equal(after, raw) {
		t.Errorf("the reader changed the log")
	}
	// A checkout abcd does not manage gets no log and no tier.
	bare := gittest.NewRepo(t)
	bare.Commit("seed")
	if err := RecordAnswers(bare.Root(), now, answers...); !errors.Is(err, ErrNoLocalTier) {
		t.Errorf("an unmanaged checkout = %v, want ErrNoLocalTier", err)
	}
	if _, err := os.Lstat(filepath.Join(bare.Root(), ".abcd")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused log created .abcd/: %v", err)
	}
}

// TestAnswersLogRecordsAHandBackAnswer: a drain's answer over a hand-back is
// one line naming the issue, the role, the time and the outcome in closed
// words, a chosen wording by its number alone; anything outside the closed
// words, free text included, is refused with nothing written, and a line the
// reader cannot vouch for is counted, never shown.
func TestAnswersLogRecordsAHandBackAnswer(t *testing.T) {
	main, _ := answersCopies(t)
	now := time.Date(2026, 12, 4, 22, 0, 0, 0, time.UTC)
	const issue = "iss-2612042200001234"
	handed := Answer{Verb: AnswerVerbDrain, Subject: issue, Role: string(mode.Facilitator), Outcome: AnswerHandedBack}
	routed := time.Date(2026, 12, 4, 21, 59, 30, 123456789, time.UTC)
	const digest = "0123456789abcdef"
	chose := Answer{Verb: AnswerVerbDrain, Subject: issue, Role: string(mode.ProductThinker), Outcome: AnswerChoseWording, Wording: 2, HandBack: routed, Digest: digest}
	if err := RecordAnswers(main, now, handed); err != nil {
		t.Fatal(err)
	}
	if err := RecordAnswers(main, now.Add(time.Minute), chose); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(main, filepath.FromSlash(AnswersRelPath))
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string]Answer{
		"free text as the subject":        {Verb: AnswerVerbDrain, Subject: "use the shorter wording", Role: string(mode.Facilitator), Outcome: AnswerHandedBack},
		"an unknown role":                 {Verb: AnswerVerbDrain, Subject: issue, Role: "reviewer", Outcome: AnswerHandedBack},
		"an unknown outcome":              {Verb: AnswerVerbDrain, Subject: issue, Role: string(mode.Facilitator), Outcome: "the second one"},
		"an unknown verb":                 {Verb: "dashboard", Subject: issue, Role: string(mode.Facilitator), Outcome: AnswerHandedBack},
		"a wording past the cap":          {Verb: AnswerVerbDrain, Subject: issue, Role: string(mode.ProductThinker), Outcome: AnswerChoseWording, Wording: MaxWordingChoices + 1, HandBack: routed, Digest: digest},
		"a choice with no wording":        {Verb: AnswerVerbDrain, Subject: issue, Role: string(mode.ProductThinker), Outcome: AnswerChoseWording, HandBack: routed, Digest: digest},
		"a wording with another outcome":  {Verb: AnswerVerbDrain, Subject: issue, Role: string(mode.Facilitator), Outcome: AnswerHandedBack, Wording: 1},
		"mode back choosing a wording":    {Verb: AnswerVerbModeBack, Subject: "step-0123456789abcdef", Role: string(mode.Facilitator), Outcome: AnswerChoseWording, Wording: 1, HandBack: routed, Digest: digest},
		"a choice with no hand-back":      {Verb: AnswerVerbDrain, Subject: issue, Role: string(mode.ProductThinker), Outcome: AnswerChoseWording, Wording: 1, Digest: digest},
		"a choice with no digest":         {Verb: AnswerVerbDrain, Subject: issue, Role: string(mode.ProductThinker), Outcome: AnswerChoseWording, Wording: 1, HandBack: routed},
		"a digest of free text":           {Verb: AnswerVerbDrain, Subject: issue, Role: string(mode.ProductThinker), Outcome: AnswerChoseWording, Wording: 1, HandBack: routed, Digest: "the second one"},
		"a short digest":                  {Verb: AnswerVerbDrain, Subject: issue, Role: string(mode.ProductThinker), Outcome: AnswerChoseWording, Wording: 1, HandBack: routed, Digest: digest[:15]},
		"a hand-back time with no choice": {Verb: AnswerVerbDrain, Subject: issue, Role: string(mode.Facilitator), Outcome: AnswerHandedBack, HandBack: routed},
		"a digest with no choice":         {Verb: AnswerVerbDrain, Subject: issue, Role: string(mode.Facilitator), Outcome: AnswerHandedBack, Digest: digest},
	} {
		if err := RecordAnswers(main, now, handed, bad); !errors.Is(err, ErrAnswerField) {
			t.Errorf("%s = %v, want ErrAnswerField", name, err)
		}
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(after, before) {
		t.Errorf("a refused answer wrote to the log:\n%s", after)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(`{"schema":"` + AnswersSchema + `","at":"2026-12-04T22:05:00Z","verb":"drain","subject":"iss-1","role":"facilitator","outcome":"handed-back","note":"words"}` + "\n" + "not json\n"); err != nil {
		t.Fatal(err)
	}
	f.Close()
	got, err := readAnswers(main)
	if err != nil {
		t.Fatal(err)
	}
	if got.Unread != 2 || len(got.Entries) != 2 {
		t.Fatalf("the reader gives %d entries and %d unread, want 2 and 2: %+v", len(got.Entries), got.Unread, got)
	}
	if e := got.Entries[0]; e.Outcome != AnswerChoseWording || e.Wording != 2 || e.Role != string(mode.ProductThinker) || e.Subject != issue || !e.At.Equal(now.Add(time.Minute)) ||
		!e.HandBack.Equal(routed) || e.Digest != digest {
		t.Errorf("the newest entry is the choice, by its number, bound to its hand-back and wording: %+v", e)
	}
	if e := got.Entries[1]; e.Outcome != AnswerHandedBack || e.Subject != issue || e.Verb != AnswerVerbDrain || !e.HandBack.IsZero() || e.Digest != "" {
		t.Errorf("the older entry is the hand-back: %+v", e)
	}
	// A log past its cap keeps its newest whole lines.
	big := bytes.Repeat(append(bytes.TrimSuffix(before, []byte("\n")), '\n'), MaxAnswersBytes/len(before)+1)
	if err := os.WriteFile(path, big, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RecordAnswers(main, now.Add(2*time.Minute), handed); err != nil {
		t.Fatal(err)
	}
	cut, _ := os.ReadFile(path)
	if len(cut) > MaxAnswersBytes || !bytes.HasSuffix(cut, []byte("\n")) {
		t.Fatalf("the log past its cap was not cut to whole lines within it: %d bytes", len(cut))
	}
	if got, err := readAnswers(main); err != nil || got.Unread != 0 || !got.Entries[0].At.Equal(now.Add(2*time.Minute)) {
		t.Errorf("the cut log reads whole, the newest line kept: %v %+v", err, got.Entries[:1])
	}
}

// TestAnswersLogRefusesHostileFiles: the log is written only into a local
// tier that is a plain directory and only to a plain file, never through a
// link, even one that stays inside the checkout, and the reader refuses a log
// past its read cap rather than reading it.
func TestAnswersLogRefusesHostileFiles(t *testing.T) {
	now := time.Date(2026, 12, 4, 23, 0, 0, 0, time.UTC)
	a := Answer{Verb: AnswerVerbDrain, Subject: "iss-2612042300001234", Role: string(mode.Facilitator), Outcome: AnswerHandedBack}

	// A tier that is a link to another directory in the checkout.
	main, _ := answersCopies(t)
	tier := filepath.Join(main, filepath.FromSlash(mode.TierRelPath))
	elsewhere := filepath.Join(main, ".abcd", "elsewhere")
	if err := os.Rename(tier, elsewhere); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("elsewhere", tier); err != nil {
		t.Fatal(err)
	}
	if err := RecordAnswers(main, now, a); !errors.Is(err, ErrNoLocalTier) {
		t.Errorf("a linked tier = %v, want ErrNoLocalTier", err)
	}
	if _, err := os.Lstat(filepath.Join(elsewhere, "answers.jsonl")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the log was written through the linked tier: %v", err)
	}

	// A log that is a link to another file in the checkout.
	main, _ = answersCopies(t)
	target := filepath.Join(main, "README.target")
	if err := os.WriteFile(target, []byte("kept\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(main, filepath.FromSlash(AnswersRelPath))
	if err := os.Symlink(filepath.Join("..", "..", "README.target"), logPath); err != nil {
		t.Fatal(err)
	}
	if err := RecordAnswers(main, now, a); err == nil {
		t.Errorf("a log that is a link was written")
	}
	if got, _ := os.ReadFile(target); string(got) != "kept\n" {
		t.Errorf("the link's target was written: %q", got)
	}

	// A log past the read cap is refused, though every line is an answer.
	main, _ = answersCopies(t)
	if err := RecordAnswers(main, now, a); err != nil {
		t.Fatal(err)
	}
	logPath = filepath.Join(main, filepath.FromSlash(AnswersRelPath))
	line, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := readAnswers(main); err != nil || len(got.Entries) != 1 {
		t.Fatalf("the one-line log reads: %v %+v", err, got)
	}
	if err := os.WriteFile(logPath, bytes.Repeat(line, answersReadCap/len(line)+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := readAnswers(main); err == nil {
		t.Errorf("a log past the read cap is read: %d entries", len(got.Entries))
	}
}

// TestAnswersLogKeepsConcurrentAnswersThroughACut: answers several verbs
// append at once, across the cuts the cap forces, are each kept until a cut
// lets them go oldest first: every writer's lines left in the log are its
// newest, with no gap, so no line landed in a file a cut was replacing.
//
// The writers append in a tight loop, and the lock is polled, not queued: a
// writer that lets it go takes it again before a sleeping waiter wakes, so one
// writer can wait out most of the run. That wait grows with the machine's
// load, and verbs never append this way, so each writer here waits for the
// lock up to testLockWait, not the verbs' answersLockTimeout: far above the
// longest wait a correct run was seen to take, so a correct run does not fail
// on it, and short enough that a writer starved by a broken lock fails the
// test by name rather than by go test's timeout.
func TestAnswersLogKeepsConcurrentAnswersThroughACut(t *testing.T) {
	wait := testLockWait(t)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(mode.TierRelPath)), 0o700); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	const writers, each = 8, 1500
	line := func(w, i int) []byte {
		return []byte(fmt.Sprintf(`{"schema":%q,"at":"2026-12-04T23:00:00Z","verb":"drain","subject":"iss-w%dn%05d","role":"facilitator","outcome":"handed-back"}`, AnswersSchema, w, i))
	}
	var wg sync.WaitGroup
	errs := make(chan error, writers)
	for w := range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range each {
				if err := appendAnswers(root, [][]byte{line(w, i)}, wait); err != nil {
					if errors.Is(err, fsutil.ErrLockContention) {
						err = fmt.Errorf("writer %d starved: line %d waited %s for the answers log's lock: %w", w, i, wait, err)
					} else {
						err = fmt.Errorf("writer %d, line %d: %w", w, i, err)
					}
					errs <- err
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(AnswersRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) > MaxAnswersBytes {
		t.Fatalf("the log is past its cap: %d bytes", len(raw))
	}
	seen := make([][]int, writers)
	for _, l := range strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n") {
		var a Answer
		var w, i int
		if err := jsonstrict.Decode([]byte(l), &a); err != nil {
			t.Fatalf("a torn line: %q", l)
		}
		if _, err := fmt.Sscanf(a.Subject, "iss-w%dn%d", &w, &i); err != nil || w < 0 || w >= writers {
			t.Fatalf("a line no writer wrote: %q", l)
		}
		seen[w] = append(seen[w], i)
	}
	for w, got := range seen {
		for k, i := range got {
			if want := each - len(got) + k; i != want {
				t.Errorf("writer %d: the log keeps %d of its lines but line %d is %d, want %d: a line was lost", w, len(got), k, i, want)
				break
			}
		}
	}
}

// testLockCeiling bounds testLockWait: about twenty times the longest single
// wait for the answers log's lock seen in a correct run of the concurrent test
// at moderate load (under 3 s).
const testLockCeiling = 60 * time.Second

// testLockWait is how long a test's writer waits for a lock: testLockCeiling,
// or, when the test's deadline (go test's -timeout) is sooner, up to a second
// before that deadline as measured at this call; never less than the verbs'
// answersLockTimeout. Taken once at the start of a test, it keeps a starved
// writer's failure inside the test's deadline.
func testLockWait(t *testing.T) time.Duration {
	wait := testLockCeiling
	if d, ok := t.Deadline(); ok {
		wait = min(wait, time.Until(d)-time.Second)
	}
	return max(wait, answersLockTimeout)
}
