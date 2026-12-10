package mode_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/mode"
)

func markerPath(root string) string {
	return filepath.Join(root, filepath.FromSlash(mode.QuestionOpenRelPath))
}

// TestHasTierIsTheWritersOwnTest: the tier is present only as a real directory
// in this checkout. A symlink standing in for it is not the tier, for the same
// reason SetAt refuses one.
func TestHasTierIsTheWritersOwnTest(t *testing.T) {
	root := newRepo(t)
	if mode.HasTier(root) {
		t.Fatal("HasTier is true in a checkout with no tier")
	}
	makeTier(t, root)
	if !mode.HasTier(root) {
		t.Fatal("HasTier is false in a checkout that has the tier")
	}

	linked := newRepo(t)
	elsewhere := t.TempDir()
	if err := os.MkdirAll(filepath.Join(linked, ".abcd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, filepath.Join(linked, filepath.FromSlash(mode.TierRelPath))); err != nil {
		t.Fatal(err)
	}
	if mode.HasTier(linked) {
		t.Fatal("HasTier accepted a symlink standing in for the tier")
	}
}

// TestMarkQuestionOpenWritesTheMarkerInTheTier: the marker is one file in the
// local tier, and it is never created on the way to a write — a checkout with
// no tier is refused with the tier's own error and nothing is minted.
func TestMarkQuestionOpenWritesTheMarkerInTheTier(t *testing.T) {
	root := newRepo(t)
	if err := mode.MarkQuestionOpen(root, mode.ProductThinker, ""); !errors.Is(err, mode.ErrNoLocalTier) {
		t.Fatalf("MarkQuestionOpen without the tier = %v, want ErrNoLocalTier", err)
	}
	if _, err := os.Lstat(filepath.Join(root, ".abcd")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a refused mark created .abcd/: %v", err)
	}

	makeTier(t, root)
	if err := mode.MarkQuestionOpen(root, mode.ProductThinker, ""); err != nil {
		t.Fatalf("MarkQuestionOpen: %v", err)
	}
	data, err := os.ReadFile(markerPath(root))
	if err != nil {
		t.Fatalf("the marker was not written: %v", err)
	}
	if string(data) != "product-thinker\n" {
		t.Fatalf("marker = %q, want the addressed state", data)
	}
	if open, err := mode.QuestionOpenForTest(root); err != nil || !open {
		t.Fatalf("QuestionOpenForTest = %v, %v; want true, nil", open, err)
	}
}

// TestResetOnAnswerResetsAndClears is criterion 4 at the store: with a
// question open, the answer resets the mode to managed and clears the marker,
// and says it did; with none open it changes nothing, so a state the human set
// by hand survives their next message.
func TestResetOnAnswerResetsAndClears(t *testing.T) {
	root := newRepo(t)
	makeTier(t, root)
	if err := mode.SetAt(root, mode.Facilitator); err != nil {
		t.Fatal(err)
	}

	reset, err := mode.ResetOnAnswer(root)
	if err != nil || reset {
		t.Fatalf("ResetOnAnswer with no question open = %v, %v; want false, nil", reset, err)
	}
	if got, _ := mode.ReadAt(root); got != mode.Facilitator {
		t.Fatalf("no question was open, yet the mode moved to %q", got)
	}

	if err := mode.MarkQuestionOpen(root, mode.Facilitator, ""); err != nil {
		t.Fatal(err)
	}
	reset, err = mode.ResetOnAnswer(root)
	if err != nil || !reset {
		t.Fatalf("ResetOnAnswer with a question open = %v, %v; want true, nil", reset, err)
	}
	if got, _ := mode.ReadAt(root); got != mode.Managed {
		t.Fatalf("mode after the answer = %q, want managed", got)
	}
	if _, err := os.Lstat(markerPath(root)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the marker survived the reset: %v", err)
	}

	// A second message is not a second answer.
	if reset, err := mode.ResetOnAnswer(root); err != nil || reset {
		t.Fatalf("second ResetOnAnswer = %v, %v; want false, nil", reset, err)
	}
}

// TestResetOnAnswerOutsideAManagedTree: a checkout with no tier has no marker
// and nothing to reset, and the reset creates nothing there.
func TestResetOnAnswerOutsideAManagedTree(t *testing.T) {
	root := newRepo(t)
	if reset, err := mode.ResetOnAnswer(root); err != nil || reset {
		t.Fatalf("ResetOnAnswer without a tier = %v, %v; want false, nil", reset, err)
	}
	if _, err := os.Lstat(filepath.Join(root, ".abcd")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the reset created .abcd/: %v", err)
	}
}

// TestResetOnAnswerRefusesAMarkerItCannotRemove (iss-2609260100393814): a
// directory planted at the marker's path is nothing the gate wrote and nothing
// the reset can clear, so resetting on it would reset a hand-set mode on every
// message that follows and never clear the cause. The reset refuses it, names
// it, and leaves the mode as it was, on every message.
func TestResetOnAnswerRefusesAMarkerItCannotRemove(t *testing.T) {
	root := newRepo(t)
	makeTier(t, root)
	if err := os.MkdirAll(filepath.Join(markerPath(root), "planted"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := mode.SetAt(root, mode.Facilitator); err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		reset, err := mode.ResetOnAnswer(root)
		if err == nil || reset {
			t.Fatalf("message %d: ResetOnAnswer on a planted directory = %v, %v; want false and an error", i+1, reset, err)
		}
		if got, _ := mode.ReadAt(root); got != mode.Facilitator {
			t.Fatalf("message %d: the hand-set mode moved to %q", i+1, got)
		}
	}
}

// TestResetOnAnswerClearsAStaleMarker: the reset applies only to the mode the
// question was asked under. A question refused under the product thinker and
// abandoned leaves its marker; the mode is then set to managed and later to
// the facilitator by hand. The next message must not reset that hand-set
// mode: the marker names another mode, so it is stale, and is cleared with
// the mode left as set. A marker that is not a regular file is nothing the
// gate wrote, and is cleared the same way.
func TestResetOnAnswerClearsAStaleMarker(t *testing.T) {
	root := newRepo(t)
	makeTier(t, root)
	if err := mode.SetAt(root, mode.ProductThinker); err != nil {
		t.Fatal(err)
	}
	if err := mode.MarkQuestionOpen(root, mode.ProductThinker, ""); err != nil {
		t.Fatal(err)
	}
	for _, st := range []mode.State{mode.Managed, mode.Facilitator} {
		if err := mode.SetAt(root, st); err != nil {
			t.Fatal(err)
		}
	}
	reset, err := mode.ResetOnAnswer(root)
	if err != nil || reset {
		t.Fatalf("ResetOnAnswer over a stale marker = %v, %v; want false, nil", reset, err)
	}
	if got, _ := mode.ReadAt(root); got != mode.Facilitator {
		t.Errorf("a stale marker reset the hand-set mode to %q", got)
	}
	if _, err := os.Lstat(markerPath(root)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the stale marker survived: %v", err)
	}

	if err := os.Symlink(filepath.Join(root, "elsewhere"), markerPath(root)); err != nil {
		t.Fatal(err)
	}
	reset, err = mode.ResetOnAnswer(root)
	if err != nil || reset {
		t.Fatalf("ResetOnAnswer over a symlinked marker = %v, %v; want false, nil", reset, err)
	}
	if got, _ := mode.ReadAt(root); got != mode.Facilitator {
		t.Errorf("a symlinked marker reset the mode to %q", got)
	}
	if _, err := os.Lstat(markerPath(root)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the symlinked marker survived: %v", err)
	}
}

// TestResetOnAnswerResetsOverAnUnreadableStore: a store that cannot be read
// is no evidence of a mode set since the question, so the marker is not
// stale: the reset writes managed and clears the marker, as it did before the
// marker's word was compared. Where the store cannot be written either, the
// reset says so and keeps the marker for the next message, never clearing it
// silently with the mode left parked.
func TestResetOnAnswerResetsOverAnUnreadableStore(t *testing.T) {
	root := newRepo(t)
	makeTier(t, root)
	if err := mode.MarkQuestionOpen(root, mode.ProductThinker, ""); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(storePath(root), []byte("bogus\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := mode.ReadAt(root); err == nil {
		t.Fatal("the fixture's store reads; want an unknown word it refuses")
	}
	reset, err := mode.ResetOnAnswer(root)
	if err != nil || !reset {
		t.Fatalf("ResetOnAnswer over a store holding an unknown word = %v, %v; want true, nil", reset, err)
	}
	if got, err := mode.ReadAt(root); err != nil || got != mode.Managed {
		t.Errorf("mode after the reset = %q, %v; want managed", got, err)
	}
	if _, err := os.Lstat(markerPath(root)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the marker survived the reset: %v", err)
	}

	if err := os.Remove(storePath(root)); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(storePath(root), "planted"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := mode.MarkQuestionOpen(root, mode.ProductThinker, ""); err != nil {
		t.Fatal(err)
	}
	reset, err = mode.ResetOnAnswer(root)
	if err == nil || reset {
		t.Fatalf("ResetOnAnswer over a store it can neither read nor write = %v, %v; want false and an error", reset, err)
	}
	if _, err := os.Lstat(markerPath(root)); err != nil {
		t.Errorf("the marker was cleared with the mode not reset: %v", err)
	}
}

// TestClearQuestionOpenOtherThanKeepsAMarkerForTheStateSet: an explicit mode
// set clears a marker naming another state, and changes no mode; a marker
// naming the state being set is kept, so a retry that sets the mode again
// beside the question it asks still resets on the answer.
func TestClearQuestionOpenOtherThanKeepsAMarkerForTheStateSet(t *testing.T) {
	root := newRepo(t)
	if err := mode.ClearQuestionOpenOtherThan(root, mode.Managed); err != nil {
		t.Fatalf("with no tier: %v", err)
	}
	makeTier(t, root)
	if err := mode.SetAt(root, mode.ProductThinker); err != nil {
		t.Fatal(err)
	}
	if err := mode.ClearQuestionOpenOtherThan(root, mode.ProductThinker); err != nil {
		t.Fatalf("with no marker: %v", err)
	}
	if err := mode.MarkQuestionOpen(root, mode.ProductThinker, ""); err != nil {
		t.Fatal(err)
	}
	if err := mode.ClearQuestionOpenOtherThan(root, mode.ProductThinker); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(markerPath(root)); err != nil {
		t.Errorf("a marker naming the state being set was cleared: %v", err)
	}
	if err := mode.ClearQuestionOpenOtherThan(root, mode.Facilitator); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(markerPath(root)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a marker naming another state survived: %v", err)
	}
	if got, _ := mode.ReadAt(root); got != mode.ProductThinker {
		t.Errorf("clearing the marker moved the mode to %q", got)
	}
}

// TestClearQuestionOpenOtherThanChecksItsTarget: like MarkQuestionOpen, the
// clear acts only where the tier is a real directory, so a tier symlinked to
// another directory of the checkout has that directory's question_open left
// alone. At the marker's path it removes a symlink as itself, and names and
// leaves a directory, which the gate never writes.
func TestClearQuestionOpenOtherThanChecksItsTarget(t *testing.T) {
	root := newRepo(t)
	if err := os.MkdirAll(filepath.Join(root, ".abcd"), 0o700); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(root, "other")
	if err := os.MkdirAll(other, 0o700); err != nil {
		t.Fatal(err)
	}
	bystander := filepath.Join(other, "question_open")
	if err := os.WriteFile(bystander, []byte("facilitator\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tier := filepath.Join(root, filepath.FromSlash(mode.TierRelPath))
	if err := os.Symlink(other, tier); err != nil {
		t.Fatal(err)
	}
	if err := mode.ClearQuestionOpenOtherThan(root, mode.Managed); err != nil {
		t.Fatalf("behind a symlinked tier: %v", err)
	}
	if _, err := os.Lstat(bystander); err != nil {
		t.Errorf("the clear removed a file behind a symlinked tier: %v", err)
	}
	if err := os.Remove(tier); err != nil {
		t.Fatal(err)
	}

	makeTier(t, root)
	target := filepath.Join(root, "kept")
	if err := os.WriteFile(target, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, markerPath(root)); err != nil {
		t.Fatal(err)
	}
	if err := mode.ClearQuestionOpenOtherThan(root, mode.Managed); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(markerPath(root)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a symlink at the marker's path survived: %v", err)
	}
	if _, err := os.Stat(target); err != nil {
		t.Errorf("the clear removed what the symlink pointed at: %v", err)
	}

	if err := os.Mkdir(markerPath(root), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := mode.ClearQuestionOpenOtherThan(root, mode.Managed); err == nil {
		t.Error("a directory at the marker's path was not named")
	}
	if fi, err := os.Lstat(markerPath(root)); err != nil || !fi.IsDir() {
		t.Errorf("the directory at the marker's path was removed: %v", err)
	}
}

func sessionFilePath(root string) string {
	return filepath.Join(root, filepath.FromSlash(mode.QuestionSessionRelPath))
}

// parkedByAgent is a checkout whose mode an agent's admitted question set:
// the stored word, the marker naming it and, unless asker is "", the session
// file naming the asking session. The store and the marker are dated two
// hours back, so a test can see whether the age held.
func parkedByAgent(t *testing.T, s mode.State, asker string) (root string, since time.Time) {
	t.Helper()
	root = newRepo(t)
	makeTier(t, root)
	if err := mode.MarkQuestionOpen(root, s, asker); err != nil {
		t.Fatal(err)
	}
	if err := mode.SetAt(root, s); err != nil {
		t.Fatal(err)
	}
	since = time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	for _, p := range []string{storePath(root), markerPath(root), sessionFilePath(root)} {
		if err := os.Chtimes(p, since, since); err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
	}
	return root, since
}

func liveAs(l mode.LiveSessions) func() (mode.LiveSessions, error) {
	return func() (mode.LiveSessions, error) { return l, nil }
}

func liveUnread() (mode.LiveSessions, error) {
	return mode.LiveSessions{}, errors.New("no process table")
}

// assertUntouched holds that a start changed nothing: the mode, its age, the
// marker and the session file.
func assertUntouched(t *testing.T, root string, s mode.State, since time.Time, withSession bool) {
	t.Helper()
	got, at, err := mode.ReadSinceAtContext(context.Background(), root)
	if err != nil || got != s || !at.Equal(since) {
		t.Errorf("mode = %q since %v (%v); want %q since %v, untouched", got, at, err, s, since)
	}
	if _, err := os.Lstat(markerPath(root)); err != nil {
		t.Errorf("the marker went: %v", err)
	}
	if _, err := os.Lstat(sessionFilePath(root)); withSession && err != nil {
		t.Errorf("the session file went: %v", err)
	}
}

// assertReset holds that a start reset the mode to managed and cleared the
// marker and the session file beside it.
func assertReset(t *testing.T, root string) {
	t.Helper()
	if got, _ := mode.ReadAt(root); got != mode.Managed {
		t.Errorf("mode = %q; want managed after the reset", got)
	}
	for _, p := range []string{markerPath(root), sessionFilePath(root)} {
		if _, err := os.Lstat(p); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s survived the reset: %v", p, err)
		}
	}
}

// TestMarkQuestionOpenWritesTheSessionAfterTheMarker is decision 36: the
// marker's bytes are what they are today, one word, so every reader of it,
// an older release's included, reads what it read; the asking session's id
// goes in a file of its own beside it, written after it.
func TestMarkQuestionOpenWritesTheSessionAfterTheMarker(t *testing.T) {
	root := newRepo(t)
	makeTier(t, root)
	if err := mode.MarkQuestionOpen(root, mode.ProductThinker, "s-asker"); err != nil {
		t.Fatal(err)
	}
	marker, err := os.ReadFile(markerPath(root))
	if err != nil || string(marker) != "product-thinker\n" {
		t.Fatalf("marker = %q (%v); want the one word it always held", marker, err)
	}
	session, err := os.ReadFile(sessionFilePath(root))
	if err != nil || string(session) != "s-asker\n" {
		t.Fatalf("session file = %q (%v); want the asking session's id", session, err)
	}
	mi, _ := os.Stat(markerPath(root))
	si, _ := os.Stat(sessionFilePath(root))
	if si.ModTime().Before(mi.ModTime()) {
		t.Errorf("the session file (%v) is older than the marker (%v); it is written after it", si.ModTime(), mi.ModTime())
	}

	// A question with no session id leaves no session file, so an earlier
	// one cannot pair with the new marker.
	if err := mode.MarkQuestionOpen(root, mode.ProductThinker, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(sessionFilePath(root)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a question with no session kept the earlier session file: %v", err)
	}
	// An id that is not one is not written.
	if err := mode.MarkQuestionOpen(root, mode.ProductThinker, "../x\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(sessionFilePath(root)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a malformed session id was written: %v", err)
	}
}

// TestResetAtSessionStart is decisions 34 and 36: a session start resets a
// mode an agent's admitted question set when the asking session is the one
// starting or is no longer live, and leaves it, with its age, while another
// live session holds the question; a marker with no honoured session file
// resets only with no other live session in the checkout, and nothing resets
// where the live sessions cannot be read.
func TestResetAtSessionStart(t *testing.T) {
	cases := []struct {
		name  string
		asker string
		live  func() (mode.LiveSessions, error)
		reset bool
	}{
		{name: "the asking session resumes", asker: "s-me", live: liveUnread, reset: true},
		{name: "the asking session ended", asker: "s-gone", live: liveAs(mode.LiveSessions{IDs: []string{"s-me"}, InCheckout: []string{"s-me"}}), reset: true},
		{name: "another live session holds it", asker: "s-other", live: liveAs(mode.LiveSessions{IDs: []string{"s-me", "s-other"}, InCheckout: []string{"s-me", "s-other"}})},
		{name: "another live session elsewhere holds it", asker: "s-other", live: liveAs(mode.LiveSessions{IDs: []string{"s-me", "s-other"}, InCheckout: []string{"s-me"}})},
		{name: "the live sessions cannot be read", asker: "s-other", live: liveUnread},
		{name: "no session file, no other live session here", live: liveAs(mode.LiveSessions{IDs: []string{"s-me", "s-far"}, InCheckout: []string{"s-me"}}), reset: true},
		{name: "no session file, another live session here", live: liveAs(mode.LiveSessions{IDs: []string{"s-me", "s-other"}, InCheckout: []string{"s-me", "s-other"}})},
		{name: "no session file, live sessions unread", live: liveUnread},
		// A live list without the starting session, whose own start noted
		// it, is incomplete: an asker missing from it may still be live.
		{name: "a live list without the starting session", asker: "s-other", live: liveAs(mode.LiveSessions{})},
		{name: "no session file, a live list without the starting session", live: liveAs(mode.LiveSessions{IDs: []string{"s-far"}})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, since := parkedByAgent(t, mode.Facilitator, tc.asker)
			reset, err := mode.ResetAtSessionStart(context.Background(), root, "s-me", tc.live)
			if err != nil || reset != tc.reset {
				t.Fatalf("ResetAtSessionStart = %v, %v; want %v, nil", reset, err, tc.reset)
			}
			if tc.reset {
				assertReset(t, root)
			} else {
				assertUntouched(t, root, mode.Facilitator, since, tc.asker != "")
			}
		})
	}
}

// TestResetAtSessionStartLeavesAQuestionAskedWhileItRead: the live sessions
// take a while to read, and a live session may ask a question meanwhile. The
// reset acts only on the marker and the session file it read before; where
// either changed while live was read, nothing is reset and the new question
// keeps its marker and its session.
func TestResetAtSessionStartLeavesAQuestionAskedWhileItRead(t *testing.T) {
	cases := []struct {
		name   string
		asker  string
		during func(t *testing.T, root string)
		holder string
	}{
		{name: "a new question over a named asker", asker: "s-gone", holder: "s-new", during: func(t *testing.T, root string) {
			if err := mode.MarkQuestionOpen(root, mode.Facilitator, "s-new"); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "a new question over a marker with no session file", holder: "s-new", during: func(t *testing.T, root string) {
			if err := mode.MarkQuestionOpen(root, mode.Facilitator, "s-new"); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "the session file rewritten beside the same marker", asker: "s-gone", holder: "s-new", during: func(t *testing.T, root string) {
			if err := os.WriteFile(sessionFilePath(root), []byte("s-new\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, _ := parkedByAgent(t, mode.Facilitator, tc.asker)
			live := func() (mode.LiveSessions, error) {
				tc.during(t, root)
				return mode.LiveSessions{IDs: []string{"s-me", "s-new"}, InCheckout: []string{"s-me"}}, nil
			}
			reset, err := mode.ResetAtSessionStart(context.Background(), root, "s-me", live)
			if err != nil || reset {
				t.Fatalf("ResetAtSessionStart = %v, %v; want false, nil: the question asked while it read is not the one it read", reset, err)
			}
			if got, _ := mode.ReadAt(root); got != mode.Facilitator {
				t.Errorf("mode = %q; want the new question's facilitator", got)
			}
			if _, err := os.Lstat(markerPath(root)); err != nil {
				t.Errorf("the new question's marker went: %v", err)
			}
			if b, err := os.ReadFile(sessionFilePath(root)); err != nil || string(b) != tc.holder+"\n" {
				t.Errorf("session file = %q (%v); want the new question's %q", b, err, tc.holder)
			}
		})
	}
}

// TestResetAtSessionStartIgnoresASessionFileOlderThanTheMarker: a session
// file an older release's clear left behind never pairs with a later
// marker, which then reads as a marker with no session file.
func TestResetAtSessionStartIgnoresASessionFileOlderThanTheMarker(t *testing.T) {
	root, since := parkedByAgent(t, mode.ProductThinker, "s-me")
	older := since.Add(-time.Hour)
	if err := os.Chtimes(sessionFilePath(root), older, older); err != nil {
		t.Fatal(err)
	}
	// It names the starting session, which would reset; read as absent, the
	// other live session in the checkout holds it.
	reset, err := mode.ResetAtSessionStart(context.Background(), root, "s-me", liveAs(mode.LiveSessions{IDs: []string{"s-me", "s-other"}, InCheckout: []string{"s-me", "s-other"}}))
	if err != nil || reset {
		t.Fatalf("ResetAtSessionStart over a stale session file = %v, %v; want false, nil", reset, err)
	}
	reset, err = mode.ResetAtSessionStart(context.Background(), root, "s-me", liveAs(mode.LiveSessions{IDs: []string{"s-me"}, InCheckout: []string{"s-me"}}))
	if err != nil || !reset {
		t.Fatalf("with no other live session = %v, %v; want true, nil", reset, err)
	}
	assertReset(t, root)
}

// TestResetAtSessionStartKeepsAModeSetByHand: no marker, or a marker naming
// another word, is a mode a person set; the start changes nothing and the age
// holds.
func TestResetAtSessionStartKeepsAModeSetByHand(t *testing.T) {
	root := newRepo(t)
	makeTier(t, root)
	if err := mode.SetAt(root, mode.ProductThinker); err != nil {
		t.Fatal(err)
	}
	since := time.Now().Add(-3 * time.Hour).Truncate(time.Second)
	if err := os.Chtimes(storePath(root), since, since); err != nil {
		t.Fatal(err)
	}
	none := liveAs(mode.LiveSessions{IDs: []string{"s-me"}, InCheckout: []string{"s-me"}})
	if reset, err := mode.ResetAtSessionStart(context.Background(), root, "s-me", none); err != nil || reset {
		t.Fatalf("no marker: %v, %v; want false, nil", reset, err)
	}
	if got, at, _ := mode.ReadSinceAtContext(context.Background(), root); got != mode.ProductThinker || !at.Equal(since) {
		t.Errorf("a hand-set mode moved: %q since %v", got, at)
	}
	if err := mode.MarkQuestionOpen(root, mode.Facilitator, "s-me"); err != nil {
		t.Fatal(err)
	}
	if reset, err := mode.ResetAtSessionStart(context.Background(), root, "s-me", none); err != nil || reset {
		t.Fatalf("a marker naming another word: %v, %v; want false, nil", reset, err)
	}
	assertUntouched(t, root, mode.ProductThinker, since, true)
}

// TestASessionFileWithNoMarkerIsRemovedByTheNextReset: it is ignored, so it
// resets nothing, and removed.
func TestASessionFileWithNoMarkerIsRemovedByTheNextReset(t *testing.T) {
	for name, reset := range map[string]func(string) (bool, error){
		"session start": func(root string) (bool, error) {
			return mode.ResetAtSessionStart(context.Background(), root, "s-me", liveAs(mode.LiveSessions{}))
		},
		"answer": mode.ResetOnAnswer,
	} {
		t.Run(name, func(t *testing.T) {
			root := newRepo(t)
			makeTier(t, root)
			if err := mode.SetAt(root, mode.Facilitator); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(sessionFilePath(root), []byte("s-me\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if did, err := reset(root); err != nil || did {
				t.Fatalf("reset = %v, %v; want false, nil", did, err)
			}
			if got, _ := mode.ReadAt(root); got != mode.Facilitator {
				t.Errorf("a session file with no marker moved the mode to %q", got)
			}
			if _, err := os.Lstat(sessionFilePath(root)); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("the orphaned session file was kept: %v", err)
			}
		})
	}
}

// TestEveryMarkerClearRemovesTheSessionFile: the answer's reset, the stale
// clear and an explicit mode's clear each remove the session file after the
// marker, and over a marker with a session file beside it behave exactly as
// over a marker alone.
func TestEveryMarkerClearRemovesTheSessionFile(t *testing.T) {
	gone := func(t *testing.T, root string) {
		t.Helper()
		for _, p := range []string{markerPath(root), sessionFilePath(root)} {
			if _, err := os.Lstat(p); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("%s survived: %v", p, err)
			}
		}
	}
	t.Run("answer", func(t *testing.T) {
		root, _ := parkedByAgent(t, mode.Facilitator, "s-asker")
		if reset, err := mode.ResetOnAnswer(root); err != nil || !reset {
			t.Fatalf("ResetOnAnswer = %v, %v; want true, nil", reset, err)
		}
		if got, _ := mode.ReadAt(root); got != mode.Managed {
			t.Errorf("mode = %q, want managed", got)
		}
		gone(t, root)
	})
	t.Run("stale", func(t *testing.T) {
		root, _ := parkedByAgent(t, mode.Facilitator, "s-asker")
		if err := mode.SetAt(root, mode.ProductThinker); err != nil {
			t.Fatal(err)
		}
		if reset, err := mode.ResetOnAnswer(root); err != nil || reset {
			t.Fatalf("ResetOnAnswer over a stale marker = %v, %v; want false, nil", reset, err)
		}
		if got, _ := mode.ReadAt(root); got != mode.ProductThinker {
			t.Errorf("mode = %q, want the word set since", got)
		}
		gone(t, root)
	})
	t.Run("explicit mode", func(t *testing.T) {
		root, _ := parkedByAgent(t, mode.Facilitator, "s-asker")
		if err := mode.ClearQuestionOpenOtherThan(root, mode.Facilitator); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(sessionFilePath(root)); err != nil {
			t.Errorf("a marker kept for the word set lost its session file: %v", err)
		}
		if err := mode.ClearQuestionOpenOtherThan(root, mode.Managed); err != nil {
			t.Fatal(err)
		}
		gone(t, root)
	})
}
